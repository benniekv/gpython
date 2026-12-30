// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The codec registry: per-context search functions, codec cache, error handler
// table, lookup and the module-level encode/decode helpers.

package codecs

import (
	"reflect"
	"strings"
	"sync"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
)

// registry is one interpreter's codec state: registered search functions, the
// codec lookup cache and the error handler table.
type registry struct {
	mu       sync.Mutex
	searches []pytypes.Object
	errors   map[string]pytypes.Object
	cache    map[string]pytypes.Object
}

var (
	registryMu sync.Mutex
	registries = map[pytypes.Context]*registry{}
)

// registryFor returns the registry of ctx, creating it with the built-in error
// handlers seeded on first use.
func registryFor(ctx pytypes.Context) *registry {
	registryMu.Lock()
	defer registryMu.Unlock()
	reg := registries[ctx]
	if reg == nil {
		reg = &registry{
			errors: builtinErrorHandlerMap(),
			cache:  make(map[string]pytypes.Object),
		}
		registries[ctx] = reg
	}
	return reg
}

// sameObject reports whether a and b are the same Python object without
// panicking on uncomparable Go values such as tuples.
func sameObject(a, b pytypes.Object) bool {
	if a == nil || b == nil {
		return a == b
	}
	ta, tb := reflect.TypeOf(a), reflect.TypeOf(b)
	if ta != tb || !ta.Comparable() {
		return false
	}
	return a == b
}

// isCallable reports whether obj can be called from Python.
func isCallable(obj pytypes.Object) bool {
	if obj == nil || obj == pytypes.None {
		return false
	}
	if _, ok := obj.(pytypes.I__call__); ok {
		return true
	}
	if t := obj.Type(); t != nil {
		return t.GetAttrOrNil("__call__") != nil
	}
	return false
}

// transformEncodingName is the transformation codecs.lookup applies before it
// calls search functions: ASCII letters are lowercased and spaces become '-'.
// Everything else, non-ASCII letters included, is left unchanged (measured on
// CPython 3.15.2: 'É' stays 'É' and '\tX\n' stays '\tx\n').
func transformEncodingName(s string) string {
	runes := []rune(s)
	for i, r := range runes {
		switch {
		case r >= 'A' && r <= 'Z':
			runes[i] = r + ('a' - 'A')
		case r == ' ':
			runes[i] = '-'
		}
	}
	return string(runes)
}

// ensureEncodings imports the encodings package in ctx when it is not loaded
// yet. CPython has encodings imported during interpreter startup because its
// stdio uses it; gpython's stdio is Go code, so the first registry lookup
// imports it explicitly.
func ensureEncodings(ctx pytypes.Context) error {
	if ctx == nil {
		return nil
	}
	if mod, ok := ctx.Store().LookupSysModule("encodings"); ok && mod != nil && mod != pytypes.None {
		return nil
	}
	return importbootstrap.Import(ctx, "encodings")
}

// lookupCodec implements the codec registry lookup used by _codecs.lookup,
// str.encode and bytes.decode.
func lookupCodec(ctx pytypes.Context, encoding string) (pytypes.Object, error) {
	transformed := transformEncodingName(encoding)
	reg := registryFor(ctx)
	reg.mu.Lock()
	if hit, ok := reg.cache[transformed]; ok && hit != nil {
		reg.mu.Unlock()
		return hit, nil
	}
	reg.mu.Unlock()

	if err := ensureEncodings(ctx); err != nil {
		// An import failure surfaces as the lookup failure CPython raises.
		return nil, pytypes.ExceptionNewf(pytypes.LookupError, "unknown encoding: %s", encoding)
	}

	reg.mu.Lock()
	searches := append([]pytypes.Object(nil), reg.searches...)
	reg.mu.Unlock()
	for _, search := range searches {
		res, err := pytypes.Call(search, pytypes.Tuple{pytypes.String(transformed)}, pytypes.StringDict{})
		if err != nil {
			return nil, err
		}
		if res == nil || res == pytypes.None {
			continue
		}
		if !tupleLike(res) {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "codec search functions must return 4-tuples")
		}
		items, err := pytypes.SequenceTuple(res)
		if err != nil {
			return nil, err
		}
		if len(items) != 4 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "codec search functions must return 4-tuples")
		}
		reg.mu.Lock()
		reg.cache[transformed] = res
		reg.mu.Unlock()
		return res, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.LookupError, "unknown encoding: %s", encoding)
}

// tupleLike reports whether o is a tuple or an instance of a tuple subclass
// such as codecs.CodecInfo.
func tupleLike(o pytypes.Object) bool {
	if _, ok := o.(pytypes.Tuple); ok {
		return true
	}
	t := o.Type()
	return t != nil && t.IsSubtype(pytypes.TupleType)
}

// runCodec calls a codec's encoder or decoder through the registry. textOnly
// applies CPython's _is_text_encoding check that str.encode and bytes.decode
// use to reject arbitrary codecs such as rot13.
func runCodec(ctx pytypes.Context, op string, input pytypes.Object, encoding, errors string, textOnly bool) (pytypes.Object, error) {
	codec, err := lookupCodec(ctx, encoding)
	if err != nil {
		return nil, err
	}
	if textOnly {
		if flag, attrErr := pytypes.GetAttrString(codec, "_is_text_encoding"); attrErr == nil && flag != nil && flag != pytypes.None {
			truth, boolErr := pytypes.ObjectIsTrue(flag)
			if boolErr != nil {
				return nil, boolErr
			}
			if !truth {
				return nil, pytypes.ExceptionNewf(pytypes.LookupError,
					"'%s' is not a text encoding; use codecs.%s() to handle arbitrary codecs", encoding, op)
			}
		}
	}
	fn, err := pytypes.GetAttrString(codec, op)
	if err != nil {
		return nil, err
	}
	res, err := pytypes.Call(fn, pytypes.Tuple{input, pytypes.String(errors)}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	var out pytypes.Object
	switch v := res.(type) {
	case pytypes.Tuple:
		if len(v) != 0 {
			out = v[0]
		}
	default:
		if tupleLike(res) {
			items, err := pytypes.SequenceTuple(res)
			if err != nil {
				return nil, err
			}
			if len(items) != 0 {
				out = items[0]
			}
		}
	}
	if out == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "codec %s function must return a tuple (object, integer)", op)
	}
	if textOnly {
		switch op {
		case "encode":
			if _, ok := out.(pytypes.Bytes); !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"'%s' encoder returned '%s' instead of 'bytes'; use codecs.encode() to encode to arbitrary types",
					encoding, out.Type().Name)
			}
		case "decode":
			if _, ok := out.(pytypes.String); !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"'%s' decoder returned '%s' instead of 'str'; use codecs.decode() to decode to arbitrary types",
					encoding, out.Type().Name)
			}
		}
	}
	return out, nil
}

// codecRegisterMethod implements _codecs.register(search_function).
func codecRegisterMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_codecs.register() takes exactly one argument (%d given)", len(args))
	}
	fn := args[0]
	if !isCallable(fn) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "argument must be callable")
	}
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	reg := registryFor(ctx)
	reg.mu.Lock()
	reg.searches = append(reg.searches, fn)
	reg.cache = make(map[string]pytypes.Object)
	reg.mu.Unlock()
	return pytypes.None, nil
}

// codecUnregisterMethod implements _codecs.unregister(search_function). It
// removes the search function when present and, like CPython 3.15, silently
// succeeds when it is absent or not even callable.
func codecUnregisterMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_codecs.unregister() takes exactly one argument (%d given)", len(args))
	}
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	reg := registryFor(ctx)
	reg.mu.Lock()
	out := reg.searches[:0]
	for _, fn := range reg.searches {
		if !sameObject(fn, args[0]) {
			out = append(out, fn)
		}
	}
	reg.searches = out
	reg.cache = make(map[string]pytypes.Object)
	reg.mu.Unlock()
	return pytypes.None, nil
}

// codecLookupMethod implements _codecs.lookup(encoding).
func codecLookupMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_codecs.lookup() takes exactly one argument (%d given)", len(args))
	}
	encoding, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "lookup() argument must be str, not %s", argTypeName(args[0]))
	}
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	return lookupCodec(ctx, string(encoding))
}

// codecLookupErrorMethod implements _codecs.lookup_error(errors).
func codecLookupErrorMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_codecs.lookup_error() takes exactly one argument (%d given)", len(args))
	}
	name, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "lookup_error() argument must be str, not %s", argTypeName(args[0]))
	}
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	return lookupErrorHandler(ctx, string(name))
}

// codecRegisterErrorMethod implements _codecs.register_error(name, handler).
func codecRegisterErrorMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "register_error expected 2 arguments, got %d", len(args))
	}
	name, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "register_error() argument 'name' must be str, not %s", args[0].Type().Name)
	}
	if !isCallable(args[1]) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "handler must be callable")
	}
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	reg := registryFor(ctx)
	reg.mu.Lock()
	reg.errors[string(name)] = args[1]
	reg.mu.Unlock()
	return pytypes.None, nil
}

// codecUnregisterErrorMethod implements _codecs._unregister_error(name).
func codecUnregisterErrorMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_unregister_error() takes exactly one argument (%d given)", len(args))
	}
	name, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_unregister_error() argument must be str, not %s", args[0].Type().Name)
	}
	if isBuiltinErrorHandlerName(string(name)) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"cannot un-register built-in error handler '%s'", string(name))
	}
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	reg := registryFor(ctx)
	reg.mu.Lock()
	_, existed := reg.errors[string(name)]
	delete(reg.errors, string(name))
	reg.mu.Unlock()
	if existed {
		return pytypes.True, nil
	}
	return pytypes.False, nil
}

// normalizeEncoding implements CPython's _normalize_encoding on the UTF-8
// bytes of the name up to a NUL byte: ASCII letters, digits and '.' are kept,
// every other byte run collapses to one '_', and leading/trailing underscores
// are dropped.
func normalizeEncoding(s string) string {
	if i := strings.IndexByte(s, 0); i >= 0 {
		s = s[:i]
	}
	var out strings.Builder
	lastUnderscore := false
	for i := 0; i < len(s); i++ {
		c := s[i]
		alnum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if alnum || c == '.' {
			out.WriteByte(c)
			lastUnderscore = false
			continue
		}
		if out.Len() > 0 && !lastUnderscore {
			out.WriteByte('_')
			lastUnderscore = true
		}
	}
	return strings.TrimRight(out.String(), "_")
}

// normalizeEncodingMethod implements _codecs._normalize_encoding(encoding).
func normalizeEncodingMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var encObj pytypes.Object
	if len(args) < 1 {
		encObj, _ = kwargs.Get("encoding")
	} else {
		encObj = args[0]
	}
	if encObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_normalize_encoding() missing required argument 'encoding' (pos 1)")
	}
	s, ok := encObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_normalize_encoding() argument 'encoding' must be str, not %s", encObj.Type().Name)
	}
	return pytypes.String(normalizeEncoding(string(s))), nil
}

// codecEncodeFunc implements _codecs.encode(obj, encoding='utf-8',
// errors='strict').
func codecEncodeFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	obj, encoding, errors, err := parseEncodeDecodeArgs("encode", args, kwargs)
	if err != nil {
		return nil, err
	}
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	return runCodec(ctx, "encode", obj, encoding, errors, false)
}

// codecDecodeFunc implements _codecs.decode(obj, encoding='utf-8',
// errors='strict').
func codecDecodeFunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	obj, encoding, errors, err := parseEncodeDecodeArgs("decode", args, kwargs)
	if err != nil {
		return nil, err
	}
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	return runCodec(ctx, "decode", obj, encoding, errors, false)
}

// parseEncodeDecodeArgs parses the three arguments of _codecs.encode and
// _codecs.decode.
func parseEncodeDecodeArgs(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, string, string, error) {
	var obj pytypes.Object
	if len(args) > 0 {
		obj = args[0]
	} else if v, ok := kwargs.Get("obj"); ok {
		obj = v
	}
	if obj == nil {
		return nil, "", "", pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() missing required argument 'obj' (pos 1)", name)
	}
	encoding := "utf-8"
	if len(args) > 1 {
		s, ok := args[1].(pytypes.String)
		if !ok {
			return nil, "", "", pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() argument 'encoding' must be str, not %s", name, argTypeName(args[1]))
		}
		encoding = string(s)
	} else if v, ok := kwargs.Get("encoding"); ok {
		s, ok := v.(pytypes.String)
		if !ok {
			return nil, "", "", pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() argument 'encoding' must be str, not %s", name, argTypeName(v))
		}
		encoding = string(s)
	}
	errors := "strict"
	if len(args) > 2 {
		s, ok := args[2].(pytypes.String)
		if !ok {
			return nil, "", "", pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() argument 'errors' must be str, not %s", name, argTypeName(args[2]))
		}
		errors = string(s)
	} else if v, ok := kwargs.Get("errors"); ok {
		s, ok := v.(pytypes.String)
		if !ok {
			return nil, "", "", pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() argument 'errors' must be str, not %s", name, argTypeName(v))
		}
		errors = string(s)
	}
	return obj, encoding, errors, nil
}
