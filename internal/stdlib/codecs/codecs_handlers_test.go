// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the charmap primitives, the built-in error handlers and the
// _codecs module methods' argument handling.

package codecs

import (
	"math/big"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// constantHandler returns a callable Method that always returns result, err.
func constantHandler(result pytypes.Object, err error) *pytypes.Method {
	fn := func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return result, err
	}
	return pytypes.MustNewMethod("handler", fn, 0, "")
}

func TestCharmapPrimitives(t *testing.T) {
	em := charmapBuild("\x00abc?")
	if em.size != 5 {
		t.Errorf("charmapBuild size = %d, want 5", em.size)
	}
	if got, ok := em.mapping['b']; !ok || got != 2 {
		t.Errorf("map['b'] = %d, %v", got, ok)
	}
	sk := charmapBuild("\x00a\ufffeb")
	if sk.size != 3 {
		t.Errorf("charmapBuild U+FFFE size = %d, want 3", sk.size)
	}
	if got, ok := sk.mapping['b']; !ok || got != 3 {
		t.Errorf("map['b'] after U+FFFE = %d, %v", got, ok)
	}
	if _, ok := sk.mapping[0xFFFE]; ok {
		t.Error("map contains U+FFFE")
	}
	long := charmapBuild(string(make([]rune, 300)))
	if len(long.mapping) != 1 {
		t.Errorf("charmapBuild >256 mapped %d runes, want 1", len(long.mapping))
	}
	if obj, err := encodingMapSize(em, nil); err != nil || obj != pytypes.Object(pytypes.Int(5)) {
		t.Errorf("encodingMapSize = %v, %v", obj, err)
	}
	if _, err := encodingMapSize(pytypes.Int(1), nil); err == nil {
		t.Error("encodingMapSize(non-map) succeeded")
	}
	if rep, err := em.M__repr__(); err != nil || !stringsHasPrefix(string(rep.(pytypes.String)), "<EncodingMap object at 0x") {
		t.Errorf("M__repr__ = %v, %v", rep, err)
	}

	if got, err := charmapEncode(nil, "abcé", "strict", em); err == nil {
		t.Errorf("charmapEncode missing succeeded: %q", got)
	}
	if got, err := charmapEncode(nil, "abcé", "replace", em); err != nil || string(got) != "\x01\x02\x03\x04" {
		t.Errorf("charmapEncode replace = %q, %v", got, err)
	}
	if got, err := charmapEncode(nil, "€x", "ignore", nil); err != nil || string(got) != "x" {
		t.Errorf("charmapEncode default ignore = %q, %v", got, err)
	}
	// A str table used as a mapping goes through mapLookup and yields a str
	// value, which charmapEncodeValue rejects.
	if _, err := charmapEncode(nil, "a", "strict", pytypes.String("\x00a")); err == nil {
		t.Error("charmapEncode str mapping succeeded")
	}
	// Non-mapping objects surface their TypeError from mapLookup.
	if _, err := charmapEncode(nil, "a", "strict", pytypes.Int(1)); err == nil {
		t.Error("charmapEncode int mapping succeeded")
	}
	// A str replacement returned by a custom handler is re-encoded through
	// the map (and rejected when it is unmapped).
	badRepl := constantHandler(pytypes.Tuple{pytypes.String("z"), pytypes.Int(1)}, nil)
	ctx := &fakeContext{}
	registryFor(ctx).errors["replz"] = badRepl
	if _, err := charmapEncode(ctx, "é", "replz", em); err == nil {
		t.Error("charmapEncode unmappable replacement succeeded")
	}
	goodRepl := constantHandler(pytypes.Tuple{pytypes.String("a"), pytypes.Int(1)}, nil)
	registryFor(ctx).errors["repla"] = goodRepl
	if got, err := charmapEncode(ctx, "é", "repla", em); err != nil || string(got) != "\x01" {
		t.Errorf("charmapEncode mapped replacement = %q, %v", got, err)
	}
	bytesRepl := constantHandler(pytypes.Tuple{pytypes.Bytes("Z"), pytypes.Int(1)}, nil)
	registryFor(ctx).errors["replb"] = bytesRepl
	if got, err := charmapEncode(ctx, "é", "replb", em); err != nil || string(got) != "Z" {
		t.Errorf("charmapEncode bytes replacement = %q, %v", got, err)
	}
	if _, err := charmapEncode(ctx, "é", "bogus", em); err == nil {
		t.Error("charmapEncode bogus handler succeeded")
	}

	if _, _, err := charmapEncodeValue(pytypes.Int(256)); err == nil {
		t.Error("charmapEncodeValue(256) succeeded")
	}
	if got, ok, err := charmapEncodeValue(pytypes.Bool(true)); err != nil || !ok || string(got) != "\x01" {
		t.Errorf("charmapEncodeValue(True) = %q, %v, %v", got, ok, err)
	}
	if got, ok, err := charmapEncodeValue(pytypes.Bool(false)); err != nil || !ok || string(got) != "\x00" {
		t.Errorf("charmapEncodeValue(False) = %q, %v, %v", got, ok, err)
	}
	if got, ok, err := charmapEncodeValue(pytypes.Bytes("xy")); err != nil || !ok || string(got) != "xy" {
		t.Errorf("charmapEncodeValue(bytes) = %q, %v, %v", got, ok, err)
	}
	if _, _, err := charmapEncodeValue(pytypes.Int(1)); err != nil {
		t.Errorf("charmapEncodeValue(1) failed: %v", err)
	}
	if _, ok, err := charmapEncodeValue(pytypes.None); err != nil || ok {
		t.Errorf("charmapEncodeValue(None) = %v, %v", ok, err)
	}

	if got, err := charmapDecode(nil, []byte{0, 1, 2, 3}, "strict", pytypes.String("\x00abc")); err != nil || got != "\x00abc" {
		t.Errorf("charmapDecode table = %q, %v", got, err)
	}
	if got, err := charmapDecode(nil, []byte{0, 1}, "replace", pytypes.String("\x00a")); err != nil || got != "\x00a" {
		t.Errorf("charmapDecode = %q, %v", got, err)
	}
	if got, err := charmapDecode(nil, []byte{0, 255}, "replace", pytypes.String("\x00a")); err != nil || got != "\x00\ufffd" {
		t.Errorf("charmapDecode replace = %q, %v", got, err)
	}
	if _, err := charmapDecode(nil, []byte{255}, "bogus", pytypes.String("\x00a")); err == nil {
		t.Error("charmapDecode bogus succeeded")
	}
	if _, err := charmapDecode(nil, []byte{97}, "strict", pytypes.Int(1)); err == nil {
		t.Error("charmapDecode int mapping succeeded")
	}
	if got, ok, err := charmapDecodeValue(pytypes.Int('é')); err != nil || !ok || got != "é" {
		t.Errorf("charmapDecodeValue(int) = %q, %v, %v", got, ok, err)
	}
	if got, ok, err := charmapDecodeValue(pytypes.String("xy")); err != nil || !ok || got != "xy" {
		t.Errorf("charmapDecodeValue(str) = %q, %v, %v", got, ok, err)
	}
	if _, _, err := charmapDecodeValue(pytypes.Int(0x110000)); err == nil {
		t.Error("charmapDecodeValue(0x110000) succeeded")
	}
	if _, _, err := charmapDecodeValue(pytypes.Bytes("x")); err == nil {
		t.Error("charmapDecodeValue(bytes) succeeded")
	}
	if _, ok, err := charmapDecodeValue(pytypes.None); err != nil || ok {
		t.Errorf("charmapDecodeValue(None) = %v, %v", ok, err)
	}
}

func stringsHasPrefix(s, prefix string) bool {
	return len(s) >= len(prefix) && s[:len(prefix)] == prefix
}

func TestBuiltinErrorHandlers(t *testing.T) {
	enc := pytypes.NewUnicodeEncodeError("ascii", pytypes.String("aé€😀\t\n\r\\\x01"), 1, 6, "bad")
	dec := pytypes.NewUnicodeDecodeError("ascii", pytypes.Bytes("a\xff\xfe"), 1, 3, "bad")
	if _, err := strictErrorsMethod(nil, pytypes.Tuple{enc}); err != enc {
		t.Errorf("strictErrorsMethod = %v", err)
	}
	if got, err := ignoreErrorsMethod(nil, pytypes.Tuple{enc}); err != nil || got.(pytypes.Tuple)[1] != pytypes.Object(pytypes.Int(6)) {
		t.Errorf("ignoreErrorsMethod = %v, %v", got, err)
	}
	if got, err := replaceErrorsMethod(nil, pytypes.Tuple{enc}); err != nil || got.(pytypes.Tuple)[0] != pytypes.Object(pytypes.String("?")) {
		t.Errorf("replaceErrorsMethod encode = %v, %v", got, err)
	}
	if got, err := replaceErrorsMethod(nil, pytypes.Tuple{dec}); err != nil || got.(pytypes.Tuple)[0] != pytypes.Object(pytypes.String("\ufffd")) {
		t.Errorf("replaceErrorsMethod decode = %v, %v", got, err)
	}
	if got, err := backslashreplaceErrorsMethod(nil, pytypes.Tuple{enc}); err != nil {
		t.Errorf("backslashreplaceErrorsMethod encode: %v", err)
	} else if s := got.(pytypes.Tuple)[0].(pytypes.String); s != `\xe9\u20ac\U0001f600\t\n` {
		t.Errorf("backslashreplace encode = %q", s)
	}
	if got, err := backslashreplaceErrorsMethod(nil, pytypes.Tuple{dec}); err != nil || got.(pytypes.Tuple)[0] != pytypes.Object(pytypes.String(`\xff\xfe`)) {
		t.Errorf("backslashreplace decode = %v, %v", got, err)
	}
	if got, err := xmlcharrefreplaceErrorsMethod(nil, pytypes.Tuple{enc}); err != nil || got.(pytypes.Tuple)[0] != pytypes.Object(pytypes.String("&#233;&#8364;&#128512;&#9;&#10;")) {
		t.Errorf("xmlcharrefreplace encode = %v, %v", got, err)
	}
	if _, err := xmlcharrefreplaceErrorsMethod(nil, pytypes.Tuple{dec}); err == nil {
		t.Error("xmlcharrefreplace decode succeeded")
	}
	if got, err := namereplaceErrorsMethod(nil, pytypes.Tuple{enc}); err != nil {
		t.Errorf("namereplace encode: %v", err)
	} else if s := got.(pytypes.Tuple)[0].(pytypes.String); s != `\N{LATIN SMALL LETTER E WITH ACUTE}\N{EURO SIGN}\N{GRINNING FACE}\t\n` {
		t.Errorf("namereplace = %q", s)
	}
	if _, err := namereplaceErrorsMethod(nil, pytypes.Tuple{dec}); err == nil {
		t.Error("namereplace decode succeeded")
	}
	if _, err := surrogateescapeMethod(nil, pytypes.Tuple{enc}); err != enc {
		t.Errorf("surrogateescape encode should re-raise, got %v", err)
	}
	if got, err := surrogateescapeMethod(nil, pytypes.Tuple{dec}); err != nil || got.(pytypes.Tuple)[0] != pytypes.Object(pytypes.String("\ufffd\ufffd")) {
		t.Errorf("surrogateescape decode = %v, %v", got, err)
	}
	if got, err := surrogatepassMethod(nil, pytypes.Tuple{dec}); err != nil || got.(pytypes.Tuple)[0] != pytypes.Object(pytypes.String("\ufffd\ufffd")) {
		t.Errorf("surrogatepass decode = %v, %v", got, err)
	}
	if _, err := surrogatepassMethod(nil, pytypes.Tuple{enc}); err != enc {
		t.Errorf("surrogatepass encode should re-raise, got %v", err)
	}

	// parseHandlerException rejects kwargs, wrong arity and non-exceptions.
	if _, err := parseHandlerException("x", pytypes.Tuple{enc}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "a", Value: pytypes.Int(1)})); err == nil {
		t.Error("parseHandlerException kwargs succeeded")
	}
	if _, err := parseHandlerException("x", pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("parseHandlerException arity succeeded")
	}
	if _, err := parseHandlerException("x", pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("parseHandlerException non-exception succeeded")
	}

	// backslashEscapeRune with shortEscapes false keeps a backslash literal.
	if got := backslashEscapeRune('\\', false); got != `\` {
		t.Errorf("backslashEscapeRune(backslash, false) = %q", got)
	}
	if got := backslashEscapeRune(0x7f, true); got != `\x7f` {
		t.Errorf("backslashEscapeRune(0x7f) = %q", got)
	}

	// error helpers handle malformed exceptions.
	if k := errorKind(nil); k != "" {
		t.Errorf("errorKind(nil) = %q", k)
	}
	if k := errorKind(&pytypes.Exception{}); k != "" {
		t.Errorf("errorKind(empty) = %q", k)
	}
	if s, e := errorSpan(&pytypes.Exception{Base: pytypes.UnicodeError}); s != 0 || e != 0 {
		t.Errorf("errorSpan(bad args) = %d, %d", s, e)
	}
	tr := pytypes.ExceptionNewf(pytypes.UnicodeTranslateError, "x") // args are not a 4-tuple
	if s, e := errorSpan(tr); s != 0 || e != 0 {
		t.Errorf("errorSpan(translate bad) = %d, %d", s, e)
	}
	if got := errorObjectText(pytypes.ExceptionNewf(pytypes.ValueError, "x")); got != "" {
		t.Errorf("errorObjectText(non-unicode) = %q", got)
	}
	if got := errorObjectText(&pytypes.Exception{Base: pytypes.UnicodeTranslateError, Args: pytypes.Tuple{pytypes.String("abc")}}); got != "abc" {
		t.Errorf("errorObjectText(translate) = %q", got)
	}
	if got := errorObjectBytes(&pytypes.Exception{Base: pytypes.UnicodeDecodeError, Args: pytypes.Tuple{pytypes.String("x")}}); got != nil {
		t.Errorf("errorObjectBytes(no bytes) = %q", got)
	}
}

func TestCallErrorHandler(t *testing.T) {
	exc := pytypes.NewUnicodeEncodeError("ascii", pytypes.String("aé"), 1, 2, "bad")
	ctx := &fakeContext{}
	for _, c := range []struct {
		name      string
		reply     pytypes.Object
		replyErr  error
		decode    bool
		inputLen  int
		wantClass string
	}{
		{"notuple", pytypes.Int(1), nil, false, 2, "TypeError"},
		{"shorttuple", pytypes.Tuple{pytypes.String("x")}, nil, false, 2, "TypeError"},
		{"nonintpos", pytypes.Tuple{pytypes.String("x"), pytypes.String("1")}, nil, false, 2, "TypeError"},
		{"negpos", pytypes.Tuple{pytypes.String("x"), pytypes.Int(-1)}, nil, false, 2, "IndexError"},
		{"bigpos", pytypes.Tuple{pytypes.String("x"), pytypes.Int(5)}, nil, false, 2, "IndexError"},
		{"badrepl", pytypes.Tuple{pytypes.Int(1), pytypes.Int(1)}, nil, false, 2, "TypeError"},
		{"bytesdecode", pytypes.Tuple{pytypes.Bytes("x"), pytypes.Int(1)}, nil, true, 2, "TypeError"},
		{"callbackerr", nil, exc, false, 2, "UnicodeEncodeError"},
	} {
		reg := registryFor(ctx)
		reg.errors[c.name] = constantHandler(c.reply, c.replyErr)
		_, err := callErrorHandler(reg.errors[c.name], exc, c.decode, c.inputLen)
		wantPyErr(t, err, c.wantClass, "")
	}
	// BigInt positions are accepted.
	big := pytypes.MustNewMethod("bigh", func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		n := (*pytypes.BigInt)(big.NewInt(2))
		return pytypes.Tuple{pytypes.Bytes("ab"), n}, nil
	}, 0, "")
	if rep, err := callErrorHandler(big, exc, false, 2); err != nil || rep.pos != 2 || string(rep.raw) != "ab" {
		t.Errorf("callErrorHandler BigInt = %+v, %v", rep, err)
	}
}
