// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package codecs implements Python's _codecs accelerator and the codec
// registry surface.
//
// CPython's extension module is _codecs (Modules/_codecsmodule.c). A Go
// directory starting with an underscore is skipped by the go tool's ./...
// patterns, so the Go package is called codecs and lives in
// internal/stdlib/codecs; the Python module is registered under the name
// _codecs. The carried pure-Python Lib/codecs.py and the Lib/encodings/ package
// run on top of it and are never duplicated in Go.
//
// The package exposes the registry (register, unregister, lookup,
// lookup_error, register_error, _unregister_error), encode and decode, the
// _normalize_encoding helper, the ASCII, latin-1, UTF-8, UTF-16, UTF-32 and
// UTF-7 stateless codecs, the charmap primitives and the escape codecs.
// str.encode and bytes.decode reach the same registry through the hooks
// pytypes.CodecEncodeHook and pytypes.CodecDecodeHook installed here.
//
// Recorded deviations from CPython 3.15.2:
//   - gpython's str is a Go string of valid UTF-8, so lone surrogates cannot be
//     represented. Inputs that CPython decodes to a lone surrogate (UTF-7
//     overlong forms, surrogateescape, \uD800 escapes, UTF-16 unpaired
//     surrogates accepted with errors="surrogatepass") become U+FFFD here.
//   - EncodingMap.size() returns the number of mapped characters; CPython
//     3.15's internal method returns an implementation detail (63, 207, 335 for
//     different table sizes) that no Python code uses.
//   - The command-line `_codecs` module has no `_is_text_encoding` attribute in
//     CPython 3.15.2 or 3.15.3 (measured); it is not exposed.
//   - CodecInfo.__repr__ calls the still-missing id() builtin (Gap 4), so
//     repr(codecs.lookup(name)) raises NameError until that builtin lands.
package codecs

import "github.com/go-python/gpython/internal/pytypes"

// codecsModule is the _codecs ModuleImpl registered at package init.
var codecsModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_codecs"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.None},
	),
	Methods: []*pytypes.Method{
		ctxMethod("register", codecRegisterMethod, registerDoc),
		ctxMethod("unregister", codecUnregisterMethod, ""),
		ctxMethod("lookup", codecLookupMethod, lookupDoc),
		ctxMethod("lookup_error", codecLookupErrorMethod, lookupErrorDoc),
		ctxMethod("register_error", codecRegisterErrorMethod, registerErrorDoc),
		ctxMethod("_unregister_error", codecUnregisterErrorMethod, ""),
		ctxMethod("_normalize_encoding", normalizeEncodingMethod, normalizeEncodingDoc),
		ctxMethod("encode", codecEncodeFunc, ""),
		ctxMethod("decode", codecDecodeFunc, ""),
		ctxMethod("ascii_encode", asciiEncodeMethod, ""),
		ctxMethod("ascii_decode", asciiDecodeMethod, ""),
		ctxMethod("latin_1_encode", latin1EncodeMethod, ""),
		ctxMethod("latin_1_decode", latin1DecodeMethod, ""),
		ctxMethod("utf_8_encode", utf8EncodeMethod, ""),
		ctxMethod("utf_8_decode", utf8DecodeMethod, ""),
		ctxMethod("utf_16_encode", utf16EncodeMethod, ""),
		ctxMethod("utf_16_decode", utf16DecodeMethod, ""),
		ctxMethod("utf_16_le_encode", utf16LEEncodeMethod, ""),
		ctxMethod("utf_16_le_decode", utf16LEDecodeMethod, ""),
		ctxMethod("utf_16_be_encode", utf16BEEncodeMethod, ""),
		ctxMethod("utf_16_be_decode", utf16BEDecodeMethod, ""),
		ctxMethod("utf_16_ex_decode", utf16ExDecodeMethod, ""),
		ctxMethod("utf_32_encode", utf32EncodeMethod, ""),
		ctxMethod("utf_32_decode", utf32DecodeMethod, ""),
		ctxMethod("utf_32_le_encode", utf32LEEncodeMethod, ""),
		ctxMethod("utf_32_le_decode", utf32LEDecodeMethod, ""),
		ctxMethod("utf_32_be_encode", utf32BEEncodeMethod, ""),
		ctxMethod("utf_32_be_decode", utf32BEDecodeMethod, ""),
		ctxMethod("utf_32_ex_decode", utf32ExDecodeMethod, ""),
		ctxMethod("utf_7_encode", utf7EncodeMethod, ""),
		ctxMethod("utf_7_decode", utf7DecodeMethod, ""),
		ctxMethod("charmap_build", charmapBuildMethod, ""),
		ctxMethod("charmap_encode", charmapEncodeMethod, ""),
		ctxMethod("charmap_decode", charmapDecodeMethod, ""),
		ctxMethod("escape_encode", escapeEncodeMethod, ""),
		ctxMethod("escape_decode", escapeDecodeMethod, ""),
		ctxMethod("unicode_escape_encode", unicodeEscapeEncodeMethod, ""),
		ctxMethod("unicode_escape_decode", unicodeEscapeDecodeMethod, ""),
		ctxMethod("raw_unicode_escape_encode", rawUnicodeEscapeEncodeMethod, ""),
		ctxMethod("raw_unicode_escape_decode", rawUnicodeEscapeDecodeMethod, ""),
		ctxMethod("readbuffer_encode", readbufferEncodeMethod, ""),
	},
}

// init registers _codecs and installs the str.encode/bytes.decode codec hooks
// and the DAWG name lookup tables used by namereplace and \N{...}.
func init() {
	pytypes.RegisterModule(codecsModule)
	installCodecHooks()
}

// Doc strings matching CPython 3.15's _codecs module.
const (
	lookupDoc   = "Looks up a codec tuple in the Python codec registry and returns a CodecInfo object."
	registerDoc = "Register a codec search function.\n\n" +
		"Search functions are expected to take one argument, the encoding\n" +
		"name in all lower case letters, and either return None, or a tuple\n" +
		"of functions (encoder, decoder, stream_reader, stream_writer) (or\n" +
		"a CodecInfo object)."
	lookupErrorDoc = "lookup_error(errors) -> handler\n\n" +
		"Return the error handler for the specified error handling name or raise a\n" +
		"LookupError, if no handler exists under this name."
	registerErrorDoc = "Register the specified error handler under the name errors.\n\n" +
		"handler must be a callable object, that will be called with an exception\n" +
		"instance containing information about the location of the\n" +
		"encoding/decoding error and must return a (replacement, new position)\n" +
		"tuple."
	normalizeEncodingDoc = "Normalize an encoding name *encoding*.\n\n" +
		"Used for encodings.normalize_encoding. Does not convert to lower case."
)

// ctxMethod registers a _codecs method as a ContextPyCFunction. The VM passes
// the calling frame's Context, so a method used as a Python class attribute
// (Lib/encodings/utf_8.py sets StreamWriter.encode = codecs.utf_8_encode) still
// finds the per-context registry even though its bound self is the stream
// writer instance; the wrapper substitutes the context's _codecs module
// instance for self.
func ctxMethod(name string, fn func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error), doc string) *pytypes.Method {
	wrapper := pytypes.ContextPyCFunction(func(ctx pytypes.Context, self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if ctx != nil {
			if m, err := ctx.Store().GetModule("_codecs"); err == nil && m != nil {
				self = m
			}
		}
		return fn(self, args, kwargs)
	})
	return pytypes.MustNewMethod(name, wrapper, 0, doc)
}

// moduleContext returns the Context that owns the _codecs module instance self.
// Every _codecs method is bound to the module instance by NewBareModule, and
// the instance's Context owns the per-interpreter codec registry.
func moduleContext(self pytypes.Object) (pytypes.Context, error) {
	if m, ok := self.(*pytypes.Module); ok && m != nil && m.Context != nil {
		return m.Context, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.SystemError, "codec registry has no context")
}

// argTypeName is the type name CPython prints in argument TypeErrors: None
// prints as "None".
func argTypeName(o pytypes.Object) string {
	if o == pytypes.None {
		return "None"
	}
	return o.Type().Name
}

// wantString unpacks a str argument, reporting CPython's TypeError text.
func wantString(name string, args pytypes.Tuple, index int) (string, error) {
	if index >= len(args) {
		return "", pytypes.ExceptionNewf(pytypes.TypeError, "%s() requires a str argument", name)
	}
	s, ok := args[index].(pytypes.String)
	if !ok {
		return "", pytypes.ExceptionNewf(pytypes.TypeError, "%s() argument %d must be str, not %s",
			name, index+1, args[index].Type().Name)
	}
	return string(s), nil
}

// wantBytes unpacks a bytes argument using CPython's bytes-like wording for
// the decode codecs.
func wantBytes(args pytypes.Tuple, index int) (pytypes.Bytes, error) {
	if index >= len(args) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "a bytes-like object is required, not 'NoneType'")
	}
	b, ok := args[index].(pytypes.Bytes)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "a bytes-like object is required, not '%s'",
			args[index].Type().Name)
	}
	return b, nil
}

// decodeData unpacks bytes-or-str decode input. str input is encoded as UTF-8
// first, which is how CPython's escape decoders treat a str argument. The
// boolean reports whether the caller passed a str.
func decodeData(args pytypes.Tuple, index int) ([]byte, bool, error) {
	if index >= len(args) {
		return nil, false, pytypes.ExceptionNewf(pytypes.TypeError, "a bytes-like object is required, not 'NoneType'")
	}
	switch v := args[index].(type) {
	case pytypes.Bytes:
		return []byte(v), false, nil
	case pytypes.String:
		return []byte(string(v)), true, nil
	default:
		return nil, false, pytypes.ExceptionNewf(pytypes.TypeError, "a bytes-like object is required, not '%s'",
			args[index].Type().Name)
	}
}

// optionalStringArg parses an optional string argument (errors defaults to
// "strict").
func optionalStringArg(name string, args pytypes.Tuple, kwargs pytypes.StringDict,
	index int, key, def string) (string, error) {
	if index < len(args) {
		s, ok := args[index].(pytypes.String)
		if !ok {
			return "", pytypes.ExceptionNewf(pytypes.TypeError, "%s() argument %d must be str or None, not %s",
				name, index+1, args[index].Type().Name)
		}
		return string(s), nil
	}
	if v, ok := kwargs.Get(key); ok {
		s, ok := v.(pytypes.String)
		if !ok {
			return "", pytypes.ExceptionNewf(pytypes.TypeError, "%s() argument %d must be str or None, not %s",
				name, index+1, v.Type().Name)
		}
		return string(s), nil
	}
	return def, nil
}

// optionalBoolArg parses an optional bool-ish Python integer argument.
func optionalBoolArg(args pytypes.Tuple, kwargs pytypes.StringDict, index int, key string) (bool, error) {
	var obj pytypes.Object
	if index < len(args) {
		obj = args[index]
	} else if v, ok := kwargs.Get(key); ok {
		obj = v
	} else {
		return false, nil
	}
	switch v := obj.(type) {
	case pytypes.Int:
		return v != 0, nil
	case pytypes.Bool:
		return bool(v), nil
	default:
		return false, pytypes.ExceptionNewf(pytypes.TypeError, "argument must be bool, not %s", obj.Type().Name)
	}
}

// bytesResult builds the (bytes, count) tuple the encode functions return.
func bytesResult(b []byte, n int) pytypes.Object {
	if b == nil {
		b = []byte{}
	}
	return pytypes.Tuple{pytypes.Bytes(b), pytypes.Int(n)}
}

// strResult builds the (str, count) tuple the decode functions return.
func strResult(s string, n int) pytypes.Object {
	return pytypes.Tuple{pytypes.String(s), pytypes.Int(n)}
}
