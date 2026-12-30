// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the _codecs module methods' argument handling and errors.

package codecs

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

func TestModuleMethodErrors(t *testing.T) {
	mod, _ := testModule()
	bad := pytypes.Int(1)
	cases := []struct {
		name string
		call func() (pytypes.Object, error)
		cls  string
		text string
	}{
		{"ascii_encode missing", func() (pytypes.Object, error) { return asciiEncodeMethod(mod, nil, pytypes.StringDict{}) }, "TypeError", "requires a str"},
		{"ascii_encode type", func() (pytypes.Object, error) {
			return asciiEncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be str, not int"},
		{"ascii_encode errors", func() (pytypes.Object, error) {
			return asciiEncodeMethod(mod, pytypes.Tuple{pytypes.String("x"), bad}, pytypes.StringDict{})
		}, "TypeError", "must be str or None"},
		{"ascii_decode type", func() (pytypes.Object, error) {
			return asciiDecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"ascii_decode ok", func() (pytypes.Object, error) {
			return asciiDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("ab")}, pytypes.StringDict{})
		}, "", ""},
		{"latin1_encode type", func() (pytypes.Object, error) {
			return latin1EncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be str"},
		{"latin1_decode type", func() (pytypes.Object, error) {
			return latin1DecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"utf8_encode type", func() (pytypes.Object, error) { return utf8EncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{}) }, "TypeError", "argument 1 must be str"},
		{"utf8_encode errors", func() (pytypes.Object, error) {
			return utf8EncodeMethod(mod, pytypes.Tuple{pytypes.String("x"), bad}, pytypes.StringDict{})
		}, "TypeError", "must be str or None"},
		{"utf8_decode type", func() (pytypes.Object, error) { return utf8DecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{}) }, "TypeError", "bytes-like object"},
		{"utf8_decode final", func() (pytypes.Object, error) {
			return utf8DecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict"), pytypes.String("x")}, pytypes.StringDict{})
		}, "TypeError", "must be bool"},
		{"utf16_encode type", func() (pytypes.Object, error) {
			return utf16EncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be str"},
		{"utf16_decode type", func() (pytypes.Object, error) {
			return utf16DecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"utf16_le_encode type", func() (pytypes.Object, error) {
			return utf16LEEncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be str"},
		{"utf16_le_encode ok", func() (pytypes.Object, error) {
			return utf16LEEncodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		}, "", ""},
		{"utf16_be_encode type", func() (pytypes.Object, error) {
			return utf16BEEncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be str"},
		{"utf16_le_decode type", func() (pytypes.Object, error) {
			return utf16LEDecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"utf16_be_decode type", func() (pytypes.Object, error) {
			return utf16BEDecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"utf16_be_decode ok", func() (pytypes.Object, error) {
			return utf16BEDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("\x00a")}, pytypes.StringDict{})
		}, "", ""},
		{"utf16_ex byteorder", func() (pytypes.Object, error) {
			return utf16ExDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict"), pytypes.String("x")}, pytypes.StringDict{})
		}, "TypeError", "argument 3 must be int"},
		{"utf16_ex byteorder kw", func() (pytypes.Object, error) {
			return utf16ExDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a")}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "byteorder", Value: pytypes.String("x")}))
		}, "TypeError", "argument 'byteorder' must be int"},
		{"utf16_ex ok", func() (pytypes.Object, error) {
			return utf16ExDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a\x00")}, pytypes.StringDict{})
		}, "", ""},
		{"utf32_encode type", func() (pytypes.Object, error) {
			return utf32EncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be str"},
		{"utf32_decode type", func() (pytypes.Object, error) {
			return utf32DecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"utf32_le_encode type", func() (pytypes.Object, error) {
			return utf32LEEncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be str"},
		{"utf32_le_encode ok", func() (pytypes.Object, error) {
			return utf32LEEncodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		}, "", ""},
		{"utf32_be_encode type", func() (pytypes.Object, error) {
			return utf32BEEncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be str"},
		{"utf32_le_decode type", func() (pytypes.Object, error) {
			return utf32LEDecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"utf32_be_decode type", func() (pytypes.Object, error) {
			return utf32BEDecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"utf32_be_decode ok", func() (pytypes.Object, error) {
			return utf32BEDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("\x00\x00\x00a")}, pytypes.StringDict{})
		}, "", ""},
		{"utf32_ex byteorder", func() (pytypes.Object, error) {
			return utf32ExDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict"), pytypes.String("x")}, pytypes.StringDict{})
		}, "TypeError", "argument 3 must be int"},
		{"utf32_ex byteorder kw", func() (pytypes.Object, error) {
			return utf32ExDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a")}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "byteorder", Value: pytypes.String("x")}))
		}, "TypeError", "argument 'byteorder' must be int"},
		{"utf32_ex ok", func() (pytypes.Object, error) {
			return utf32ExDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a\x00\x00\x00")}, pytypes.StringDict{})
		}, "", ""},
		{"utf7_encode type", func() (pytypes.Object, error) { return utf7EncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{}) }, "TypeError", "argument 1 must be str"},
		{"utf7_decode type", func() (pytypes.Object, error) { return utf7DecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{}) }, "TypeError", "bytes-like object"},
		{"escape_encode arity", func() (pytypes.Object, error) { return escapeEncodeMethod(mod, nil, pytypes.StringDict{}) }, "TypeError", "expected at least 1 argument"},
		{"escape_encode type", func() (pytypes.Object, error) {
			return escapeEncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be bytes"},
		{"escape_encode errors", func() (pytypes.Object, error) {
			return escapeEncodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), bad}, pytypes.StringDict{})
		}, "TypeError", "must be str or None"},
		{"escape_encode ok", func() (pytypes.Object, error) {
			return escapeEncodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict")}, pytypes.StringDict{})
		}, "", ""},
		{"escape_decode arity", func() (pytypes.Object, error) {
			return escapeDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict"), pytypes.String("x")}, pytypes.StringDict{})
		}, "TypeError", "expected at most 2"},
		{"escape_decode data", func() (pytypes.Object, error) {
			return escapeDecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"escape_decode ok", func() (pytypes.Object, error) {
			return escapeDecodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		}, "", ""},
		{"unicode_escape_encode type", func() (pytypes.Object, error) {
			return unicodeEscapeEncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be str"},
		{"unicode_escape_encode ok", func() (pytypes.Object, error) {
			return unicodeEscapeEncodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		}, "", ""},
		{"raw_unicode_escape_encode type", func() (pytypes.Object, error) {
			return rawUnicodeEscapeEncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be str"},
		{"raw_unicode_escape_encode ok", func() (pytypes.Object, error) {
			return rawUnicodeEscapeEncodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		}, "", ""},
		{"unicode_escape_decode data", func() (pytypes.Object, error) {
			return unicodeEscapeDecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"unicode_escape_decode ok", func() (pytypes.Object, error) {
			return unicodeEscapeDecodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		}, "", ""},
		{"raw_unicode_escape_decode data", func() (pytypes.Object, error) {
			return rawUnicodeEscapeDecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"raw_unicode_escape_decode ok", func() (pytypes.Object, error) {
			return rawUnicodeEscapeDecodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		}, "", ""},
		{"readbuffer arity", func() (pytypes.Object, error) { return readbufferEncodeMethod(mod, nil, pytypes.StringDict{}) }, "TypeError", "expected at least 1 argument"},
		{"readbuffer type", func() (pytypes.Object, error) {
			return readbufferEncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"readbuffer bytes", func() (pytypes.Object, error) {
			return readbufferEncodeMethod(mod, pytypes.Tuple{pytypes.Bytes("ab")}, pytypes.StringDict{})
		}, "", ""},
		{"readbuffer str", func() (pytypes.Object, error) {
			return readbufferEncodeMethod(mod, pytypes.Tuple{pytypes.String("é")}, pytypes.StringDict{})
		}, "", ""},
		{"charmap_build arity", func() (pytypes.Object, error) { return charmapBuildMethod(mod, nil, pytypes.StringDict{}) }, "TypeError", "takes exactly one argument"},
		{"charmap_build type", func() (pytypes.Object, error) {
			return charmapBuildMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument must be str"},
		{"charmap_build empty", func() (pytypes.Object, error) {
			return charmapBuildMethod(mod, pytypes.Tuple{pytypes.String("")}, pytypes.StringDict{})
		}, "TypeError", "bad argument type"},
		{"charmap_build ok", func() (pytypes.Object, error) {
			return charmapBuildMethod(mod, pytypes.Tuple{pytypes.String("\x00a")}, pytypes.StringDict{})
		}, "", ""},
		{"charmap_encode type", func() (pytypes.Object, error) {
			return charmapEncodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 1 must be str"},
		{"charmap_encode ok", func() (pytypes.Object, error) {
			return charmapEncodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		}, "", ""},
		{"charmap_decode type", func() (pytypes.Object, error) {
			return charmapDecodeMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "bytes-like object"},
		{"charmap_decode ok", func() (pytypes.Object, error) {
			return charmapDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a")}, pytypes.StringDict{})
		}, "", ""},
		{"charmap_decode kw map", func() (pytypes.Object, error) {
			return charmapDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("\x00")}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "mapping", Value: pytypes.String("\x00a")}))
		}, "", ""},
		{"charmap_encode kw map", func() (pytypes.Object, error) {
			return charmapEncodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "mapping", Value: pytypes.String("\x00a")}))
		}, "UnicodeEncodeError", "character maps to <undefined>"},
		{"register arity", func() (pytypes.Object, error) { return codecRegisterMethod(mod, nil, pytypes.StringDict{}) }, "TypeError", "takes exactly one argument"},
		{"register noncallable", func() (pytypes.Object, error) {
			return codecRegisterMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument must be callable"},
		{"register ok", func() (pytypes.Object, error) {
			return codecRegisterMethod(mod, pytypes.Tuple{pytypes.MustNewMethod("s", func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error) {
				return pytypes.None, nil
			}, 0, "")}, pytypes.StringDict{})
		}, "", ""},
		{"unregister arity", func() (pytypes.Object, error) { return codecUnregisterMethod(mod, nil, pytypes.StringDict{}) }, "TypeError", "takes exactly one argument"},
		{"unregister ok", func() (pytypes.Object, error) {
			return codecUnregisterMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "", ""},
		{"lookup arity", func() (pytypes.Object, error) { return codecLookupMethod(mod, nil, pytypes.StringDict{}) }, "TypeError", "takes exactly one argument"},
		{"lookup type", func() (pytypes.Object, error) {
			return codecLookupMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "must be str, not int"},
		{"lookup none", func() (pytypes.Object, error) {
			return codecLookupMethod(mod, pytypes.Tuple{pytypes.None}, pytypes.StringDict{})
		}, "TypeError", "must be str, not None"},
		{"lookup unknown", func() (pytypes.Object, error) {
			return codecLookupMethod(mod, pytypes.Tuple{pytypes.String("nope")}, pytypes.StringDict{})
		}, "LookupError", "unknown encoding: nope"},
		{"lookup_error arity", func() (pytypes.Object, error) { return codecLookupErrorMethod(mod, nil, pytypes.StringDict{}) }, "TypeError", "takes exactly one argument"},
		{"lookup_error type", func() (pytypes.Object, error) {
			return codecLookupErrorMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "must be str, not int"},
		{"lookup_error ok", func() (pytypes.Object, error) {
			return codecLookupErrorMethod(mod, pytypes.Tuple{pytypes.String("strict")}, pytypes.StringDict{})
		}, "", ""},
		{"lookup_error unknown", func() (pytypes.Object, error) {
			return codecLookupErrorMethod(mod, pytypes.Tuple{pytypes.String("bogus")}, pytypes.StringDict{})
		}, "LookupError", "unknown error handler name 'bogus'"},
		{"register_error arity", func() (pytypes.Object, error) { return codecRegisterErrorMethod(mod, nil, pytypes.StringDict{}) }, "TypeError", "expected 2 arguments"},
		{"register_error name type", func() (pytypes.Object, error) {
			return codecRegisterErrorMethod(mod, pytypes.Tuple{bad, bad}, pytypes.StringDict{})
		}, "TypeError", "argument 'name' must be str"},
		{"register_error handler", func() (pytypes.Object, error) {
			return codecRegisterErrorMethod(mod, pytypes.Tuple{pytypes.String("n"), bad}, pytypes.StringDict{})
		}, "TypeError", "handler must be callable"},
		{"register_error ok", func() (pytypes.Object, error) {
			h := pytypes.MustNewMethod("h", func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error) {
				return pytypes.None, nil
			}, 0, "")
			return codecRegisterErrorMethod(mod, pytypes.Tuple{pytypes.String("tmp2"), h}, pytypes.StringDict{})
		}, "", ""},
		{"unregister_error arity", func() (pytypes.Object, error) { return codecUnregisterErrorMethod(mod, nil, pytypes.StringDict{}) }, "TypeError", "takes exactly one argument"},
		{"unregister_error type", func() (pytypes.Object, error) {
			return codecUnregisterErrorMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "must be str, not int"},
		{"unregister_error builtin", func() (pytypes.Object, error) {
			return codecUnregisterErrorMethod(mod, pytypes.Tuple{pytypes.String("strict")}, pytypes.StringDict{})
		}, "ValueError", "cannot un-register built-in error handler 'strict'"},
		{"unregister_error missing", func() (pytypes.Object, error) {
			return codecUnregisterErrorMethod(mod, pytypes.Tuple{pytypes.String("nothere")}, pytypes.StringDict{})
		}, "", ""},
		{"unregister_error custom", func() (pytypes.Object, error) {
			h := pytypes.MustNewMethod("h", func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error) {
				return pytypes.None, nil
			}, 0, "")
			_, _ = codecRegisterErrorMethod(mod, pytypes.Tuple{pytypes.String("gone"), h}, pytypes.StringDict{})
			return codecUnregisterErrorMethod(mod, pytypes.Tuple{pytypes.String("gone")}, pytypes.StringDict{})
		}, "", ""},
		{"normalize missing", func() (pytypes.Object, error) { return normalizeEncodingMethod(mod, nil, pytypes.StringDict{}) }, "TypeError", "missing required argument 'encoding'"},
		{"normalize type", func() (pytypes.Object, error) {
			return normalizeEncodingMethod(mod, pytypes.Tuple{bad}, pytypes.StringDict{})
		}, "TypeError", "argument 'encoding' must be str"},
		{"normalize kwarg", func() (pytypes.Object, error) {
			return normalizeEncodingMethod(mod, nil, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "encoding", Value: pytypes.String("UTF-8")}))
		}, "", ""},
		{"encode missing obj", func() (pytypes.Object, error) { return codecEncodeFunc(mod, nil, pytypes.StringDict{}) }, "TypeError", "missing required argument 'obj'"},
		{"encode bad encoding", func() (pytypes.Object, error) {
			return codecEncodeFunc(mod, pytypes.Tuple{pytypes.String("x"), bad}, pytypes.StringDict{})
		}, "TypeError", "argument 'encoding' must be str"},
		{"encode bad encoding kw", func() (pytypes.Object, error) {
			return codecEncodeFunc(mod, pytypes.Tuple{pytypes.String("x")}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "encoding", Value: bad}))
		}, "TypeError", "argument 'encoding' must be str"},
		{"encode bad errors", func() (pytypes.Object, error) {
			return codecEncodeFunc(mod, pytypes.Tuple{pytypes.String("x"), pytypes.String("utf-8"), bad}, pytypes.StringDict{})
		}, "TypeError", "argument 'errors' must be str"},
		{"encode bad errors kw", func() (pytypes.Object, error) {
			return codecEncodeFunc(mod, pytypes.Tuple{pytypes.String("x")}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "errors", Value: bad}))
		}, "TypeError", "argument 'errors' must be str"},
		{"encode ok parse", func() (pytypes.Object, error) {
			_, _, _, err := parseEncodeDecodeArgs("encode", pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{})
			return nil, err
		}, "", ""},
		{"decode kw obj", func() (pytypes.Object, error) {
			return codecDecodeFunc(mod, nil, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "obj", Value: pytypes.Bytes("x")}))
		}, "LookupError", "unknown encoding: utf-8"},
		{"encode unknown", func() (pytypes.Object, error) {
			return codecEncodeFunc(mod, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{})
		}, "LookupError", "unknown encoding: utf-8"},
		{"module context nil", func() (pytypes.Object, error) {
			return asciiEncodeMethod(nil, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		}, "SystemError", "codec registry has no context"},
	}
	for _, tc := range cases {
		got, err := tc.call()
		if tc.cls == "" {
			if err != nil {
				t.Errorf("%s: unexpected error %v", tc.name, err)
			}
			_ = got
			continue
		}
		wantPyErr(t, err, tc.cls, tc.text)
	}
}

func TestHelperArgumentParsing(t *testing.T) {
	if _, err := wantString("f", nil, 0); err == nil {
		t.Error("wantString missing succeeded")
	}
	if _, err := wantString("f", pytypes.Tuple{pytypes.Int(1)}, 0); err == nil {
		t.Error("wantString type succeeded")
	}
	if s, err := wantString("f", pytypes.Tuple{pytypes.String("x")}, 0); err != nil || s != "x" {
		t.Errorf("wantString = %q, %v", s, err)
	}
	if _, err := wantBytes(nil, 0); err == nil {
		t.Error("wantBytes missing succeeded")
	}
	if _, err := wantBytes(pytypes.Tuple{pytypes.Int(1)}, 0); err == nil {
		t.Error("wantBytes type succeeded")
	}
	if b, err := wantBytes(pytypes.Tuple{pytypes.Bytes("a")}, 0); err != nil || string(b) != "a" {
		t.Errorf("wantBytes = %q, %v", b, err)
	}
	if _, _, err := decodeData(nil, 0); err == nil {
		t.Error("decodeData missing succeeded")
	}
	if _, isStr, err := decodeData(pytypes.Tuple{pytypes.String("a")}, 0); err != nil || !isStr {
		t.Errorf("decodeData str = %v, %v", isStr, err)
	}
	if _, _, err := decodeData(pytypes.Tuple{pytypes.Int(1)}, 0); err == nil {
		t.Error("decodeData type succeeded")
	}
	kw := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "errors", Value: pytypes.Int(1)})
	if _, err := optionalStringArg("f", nil, kw, 1, "errors", "strict"); err == nil {
		t.Error("optionalStringArg kw type succeeded")
	}
	if s, err := optionalStringArg("f", nil, pytypes.StringDict{}, 1, "errors", "strict"); err != nil || s != "strict" {
		t.Errorf("optionalStringArg default = %q, %v", s, err)
	}
	if b, err := optionalBoolArg(nil, pytypes.StringDict{}, 0, "final"); err != nil || b {
		t.Errorf("optionalBoolArg absent = %v, %v", b, err)
	}
	if b, err := optionalBoolArg(pytypes.Tuple{pytypes.Bool(true)}, pytypes.StringDict{}, 0, "final"); err != nil || !b {
		t.Errorf("optionalBoolArg bool = %v, %v", b, err)
	}
	if b, err := optionalBoolArg(nil, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "final", Value: pytypes.Int(1)}), 0, "final"); err != nil || !b {
		t.Errorf("optionalBoolArg int kw = %v, %v", b, err)
	}
	if _, err := optionalBoolArg(pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}, 0, "final"); err == nil {
		t.Error("optionalBoolArg string succeeded")
	}
	if argTypeName(pytypes.None) != "None" || argTypeName(pytypes.Int(1)) != "int" {
		t.Error("argTypeName wrong")
	}
	if br := bytesResult(nil, 0).(pytypes.Tuple); string(br[0].(pytypes.Bytes)) != "" {
		t.Errorf("bytesResult(nil) = %v", br)
	}
	if sr := strResult("s", 2).(pytypes.Tuple); sr[0] != pytypes.Object(pytypes.String("s")) || sr[1] != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("strResult = %v", sr)
	}
}

func TestRegistryHelpers(t *testing.T) {
	if !sameObject(nil, nil) || sameObject(nil, pytypes.Int(1)) {
		t.Error("sameObject nil cases wrong")
	}
	if !sameObject(pytypes.Int(1), pytypes.Int(1)) || sameObject(pytypes.Int(1), pytypes.Int(2)) {
		t.Error("sameObject int cases wrong")
	}
	if sameObject(pytypes.Tuple{}, pytypes.Tuple{}) {
		t.Error("sameObject tuple should be false")
	}
	if isCallable(nil) || isCallable(pytypes.None) || isCallable(pytypes.Int(1)) {
		t.Error("isCallable non-callable accepted")
	}
	if !isCallable(pytypes.MustNewMethod("m", func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error) {
		return pytypes.None, nil
	}, 0, "")) {
		t.Error("isCallable method rejected")
	}
	if !tupleLike(pytypes.Tuple{}) || tupleLike(pytypes.Int(1)) {
		t.Error("tupleLike wrong")
	}
	if tupleLike(pytypes.None) {
		t.Error("tupleLike(None) true")
	}
	ctx := &fakeContext{}
	if _, err := encodeWithRegistry(ctx, "é", "nope", "strict"); err == nil {
		t.Error("encodeWithRegistry unknown encoding succeeded")
	}
	if _, err := decodeWithRegistry(ctx, pytypes.Bytes("x"), "nope", "strict"); err == nil {
		t.Error("decodeWithRegistry unknown encoding succeeded")
	}
	if _, err := lookupCodec(ctx, "nope"); err == nil {
		t.Error("lookupCodec unknown succeeded")
	}
	// Built-in handler lookup without a Context.
	if h, err := lookupErrorHandler(nil, "strict"); err != nil || h == nil {
		t.Errorf("lookupErrorHandler(nil, strict) = %v, %v", h, err)
	}
	if _, err := lookupErrorHandler(nil, "bogus"); err == nil {
		t.Error("lookupErrorHandler(nil, bogus) succeeded")
	}
	if !isBuiltinErrorHandlerName("namereplace") || isBuiltinErrorHandlerName("x") {
		t.Error("isBuiltinErrorHandlerName wrong")
	}
}
