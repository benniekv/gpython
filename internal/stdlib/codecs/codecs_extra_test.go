// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Additional coverage for UTF-7 base64, handler argument errors and the
// remaining module encode/decode paths.

package codecs

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

func TestBase64ValueAndHelpers(t *testing.T) {
	for _, c := range []struct {
		ch  byte
		val uint32
		ok  bool
	}{
		{'A', 0, true}, {'Z', 25, true}, {'a', 26, true}, {'z', 51, true},
		{'0', 52, true}, {'9', 61, true}, {'+', 62, true}, {'/', 63, true},
		{'-', 0, false}, {'=', 0, false}, {'!', 0, false},
	} {
		v, ok := base64Value(c.ch)
		if ok != c.ok || (ok && v != c.val) {
			t.Errorf("base64Value(%q) = %d, %v; want %d, %v", c.ch, v, ok, c.val, c.ok)
		}
	}
	if got := string(encodeTextUTF8("aé")); got != "a\xc3\xa9" {
		t.Errorf("encodeTextUTF8 = %q", got)
	}
	if errDawgMissing.Error() == "" {
		t.Error("dawgError.Error empty")
	}
	if got := errTruncated.Error(); got != "truncated" {
		t.Errorf("errTruncated = %q", got)
	}
}

func TestHandlerArgumentErrors(t *testing.T) {
	exc := pytypes.NewUnicodeEncodeError("ascii", "é", 0, 1, "bad")
	handlers := []func(pytypes.Object, pytypes.Tuple) (pytypes.Object, error){
		strictErrorsMethod, ignoreErrorsMethod, replaceErrorsMethod,
		backslashreplaceErrorsMethod, xmlcharrefreplaceErrorsMethod,
		namereplaceErrorsMethod, surrogateescapeMethod, surrogatepassMethod,
	}
	for i, h := range handlers {
		if _, err := h(nil, pytypes.Tuple{}); err == nil {
			t.Errorf("handler %d accepted no args", i)
		}
		if _, err := h(nil, pytypes.Tuple{pytypes.Int(1)}); err == nil {
			t.Errorf("handler %d accepted non-exception", i)
		}
	}
	// A valid exception passes to every handler (strict returns it).
	for _, h := range handlers {
		_, _ = h(nil, pytypes.Tuple{exc})
	}
	if _, err := xmlcharrefreplaceErrorsMethod(nil, pytypes.Tuple{exc}); err != nil {
		t.Errorf("xml handler valid encode: %v", err)
	}
	// A one-character span at the end of the object clamps correctly.
	edge := pytypes.NewUnicodeEncodeError("ascii", "aé", 1, 2, "bad")
	if _, err := backslashreplaceErrorsMethod(nil, pytypes.Tuple{edge}); err != nil {
		t.Errorf("backslash edge: %v", err)
	}
	// out of range spans are clamped in the handlers.
	oor := pytypes.NewUnicodeEncodeError("ascii", "é", 5, 6, "bad")
	if _, err := backslashreplaceErrorsMethod(nil, pytypes.Tuple{oor}); err != nil {
		t.Errorf("backslash out of range: %v", err)
	}
	if _, err := xmlcharrefreplaceErrorsMethod(nil, pytypes.Tuple{oor}); err != nil {
		t.Errorf("xml out of range: %v", err)
	}
	if _, err := namereplaceErrorsMethod(nil, pytypes.Tuple{oor}); err != nil {
		t.Errorf("namereplace out of range: %v", err)
	}
	dec := pytypes.NewUnicodeDecodeError("ascii", pytypes.Bytes("a\xff"), 1, 2, "bad")
	if _, err := surrogateescapeMethod(nil, pytypes.Tuple{dec}); err != nil {
		t.Errorf("surrogateescape decode: %v", err)
	}
	// surrogateescape encode error with a valid lone-surrogate text is
	// unreachable from a Go string, but the out-of-range span re-raises.
	badEnc := pytypes.NewUnicodeEncodeError("ascii", "é", 5, 6, "bad")
	if _, err := surrogateescapeMethod(nil, pytypes.Tuple{badEnc}); err == nil {
		t.Error("surrogateescape bad span did not re-raise")
	}
}

func TestRemainingModuleMethods(t *testing.T) {
	mod, _ := testModule()
	okCalls := []func() (pytypes.Object, error){
		func() (pytypes.Object, error) {
			return utf16EncodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return utf32EncodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return utf7EncodeMethod(mod, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return utf7DecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return utf16EncodeMethod(mod, pytypes.Tuple{pytypes.String("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return utf32EncodeMethod(mod, pytypes.Tuple{pytypes.String("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return utf7EncodeMethod(mod, pytypes.Tuple{pytypes.String("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return utf7DecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return escapeDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return unicodeEscapeEncodeMethod(mod, pytypes.Tuple{pytypes.String("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return rawUnicodeEscapeEncodeMethod(mod, pytypes.Tuple{pytypes.String("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return unicodeEscapeDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return rawUnicodeEscapeDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return readbufferEncodeMethod(mod, pytypes.Tuple{pytypes.String("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return latin1EncodeMethod(mod, pytypes.Tuple{pytypes.String("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return latin1DecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return asciiEncodeMethod(mod, pytypes.Tuple{pytypes.String("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return asciiDecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return utf8EncodeMethod(mod, pytypes.Tuple{pytypes.String("a"), pytypes.String("strict")}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return utf8DecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a"), pytypes.String("strict"), pytypes.Bool(true)}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return utf16DecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a\x00"), pytypes.String("strict"), pytypes.Bool(false)}, pytypes.StringDict{})
		},
		func() (pytypes.Object, error) {
			return utf32DecodeMethod(mod, pytypes.Tuple{pytypes.Bytes("a\x00\x00\x00"), pytypes.String("strict"), pytypes.Bool(false)}, pytypes.StringDict{})
		},
	}
	for i, call := range okCalls {
		if _, err := call(); err != nil {
			t.Errorf("ok call %d: %v", i, err)
		}
	}
	// Encode/decode with valid args on the fake context reaches lookup and
	// reports the unknown encoding.
	if _, err := codecDecodeFunc(mod, pytypes.Tuple{pytypes.Bytes("x")}, pytypes.StringDict{}); err == nil {
		t.Error("codecDecodeFunc on fake context succeeded")
	}
	if _, err := codecEncodeFunc(mod, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("codecEncodeFunc on fake context succeeded")
	}
	// encode/decode kwargs error paths.
	kw := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "errors", Value: pytypes.String("strict")})
	if _, err := codecEncodeFunc(mod, pytypes.Tuple{pytypes.String("x")}, kw); err == nil {
		t.Error("encode kwargs encoding succeeded")
	}
	if _, err := codecDecodeFunc(nil, pytypes.Tuple{pytypes.Bytes("x")}, pytypes.StringDict{}); err == nil {
		t.Error("decode nil self succeeded")
	}
	// A named Go type's __call__ attribute makes isCallable true.
	if !isCallable(pytypes.IntType) {
		t.Error("isCallable(IntType) false")
	}
	// tupleLike on a heap tuple subclass instance.
	inst := pytypes.TupleType.Alloc()
	inst.TupleVal = pytypes.Tuple{pytypes.Int(1)}
	if !tupleLike(inst) {
		t.Error("tupleLike(tuple subclass instance) false")
	}
}
