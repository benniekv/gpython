// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Codec registry hooks for str.encode and bytes.decode and the context-aware
// method entry points the VM dispatches for them.

package pytypes

// CodecEncodeHook encodes s with the codec registry of ctx. internal/stdlib/codecs
// installs it at init; when it is nil (a pytypes-only program) String.Encode
// keeps its built-in UTF-8, ASCII and latin-1 fallback.
var CodecEncodeHook func(ctx Context, s String, encoding, errors string) (Object, error)

// CodecDecodeHook decodes b with the codec registry of ctx. internal/stdlib/codecs
// installs it at init; when it is nil (a pytypes-only program) Bytes.Decode
// keeps its built-in UTF-8, ASCII and latin-1 fallback.
var CodecDecodeHook func(ctx Context, b Bytes, encoding, errors string) (Object, error)

// codecArgTypeName is the type name CPython prints in str.encode/bytes.decode
// argument TypeErrors; None prints as "None", not "NoneType".
func codecArgTypeName(o Object) string {
	if o == None {
		return "None"
	}
	return o.Type().Name
}

// parseCodecArgs parses the optional encoding and errors string arguments of
// str.encode or bytes.decode with CPython 3.15's TypeError texts. name is
// "encode" or "decode".
func parseCodecArgs(name string, args Tuple, kwargs StringDict) (encoding, errors string, err error) {
	var encObj, errObj Object
	if err := ParseTupleAndKeywords(args, kwargs, "|OO:"+name,
		[]string{"encoding", "errors"}, &encObj, &errObj); err != nil {
		return "", "", err
	}
	encoding = "utf-8"
	if encObj != nil {
		s, ok := encObj.(String)
		if !ok {
			return "", "", ExceptionNewf(TypeError,
				"%s() argument 'encoding' must be str, not %s", name, codecArgTypeName(encObj))
		}
		encoding = string(s)
	}
	errors = "strict"
	if errObj != nil {
		s, ok := errObj.(String)
		if !ok {
			return "", "", ExceptionNewf(TypeError,
				"%s() argument 'errors' must be str, not %s", name, codecArgTypeName(errObj))
		}
		errors = string(s)
	}
	return encoding, errors, nil
}

// StringEncodeWithContext implements str.encode for the VM: it validates the
// encoding and errors arguments with CPython's messages and, when the codec
// registry hook is installed, routes the encoding through it. Without a hook
// (or context) it falls back to the built-in String.Encode implementation.
func StringEncodeWithContext(ctx Context, s String, args Tuple, kwargs StringDict) (Object, error) {
	encoding, errors, err := parseCodecArgs("encode", args, kwargs)
	if err != nil {
		return nil, err
	}
	if CodecEncodeHook != nil && ctx != nil {
		return CodecEncodeHook(ctx, s, encoding, errors)
	}
	return s.Encode(args, kwargs)
}

// BytesDecodeWithContext implements bytes.decode for the VM, routing it
// through the installed codec registry and falling back to Bytes.Decode when
// no hook is installed.
func BytesDecodeWithContext(ctx Context, b Bytes, args Tuple, kwargs StringDict) (Object, error) {
	encoding, errors, err := parseCodecArgs("decode", args, kwargs)
	if err != nil {
		return nil, err
	}
	if CodecDecodeHook != nil && ctx != nil {
		return CodecDecodeHook(ctx, b, encoding, errors)
	}
	return b.Decode(args, kwargs)
}

// codecEncodeMethod is the ContextPyCFunction registered as str.encode.
func codecEncodeMethod(ctx Context, self Object, args Tuple, kwargs StringDict) (Object, error) {
	s, ok := self.(String)
	if !ok {
		// An unbound call str.encode(s, ...) passes the receiver first.
		if len(args) > 0 {
			if s, ok = args[0].(String); ok {
				return StringEncodeWithContext(ctx, s, args[1:], kwargs)
			}
		}
		return nil, ExceptionNewf(TypeError, "descriptor 'encode' for 'str' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	return StringEncodeWithContext(ctx, s, args, kwargs)
}

// codecDecodeMethod is the ContextPyCFunction registered as bytes.decode.
func codecDecodeMethod(ctx Context, self Object, args Tuple, kwargs StringDict) (Object, error) {
	b, ok := self.(Bytes)
	if !ok {
		// An unbound call bytes.decode(b, ...) passes the receiver first.
		if len(args) > 0 {
			if b, ok = args[0].(Bytes); ok {
				return BytesDecodeWithContext(ctx, b, args[1:], kwargs)
			}
		}
		return nil, ExceptionNewf(TypeError, "descriptor 'decode' for 'bytes' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	return BytesDecodeWithContext(ctx, b, args, kwargs)
}
