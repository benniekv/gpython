// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the Go codec engine: low-level encoders and decoders, the
// name tables, the native text helpers and the module argument parsers.

package codecs

import (
	"errors"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// fakeContext is a pytypes.Context that fails every compile/import request;
// it lets tests exercise _codecs methods that only need a Context identity.
type fakeContext struct {
	store *pytypes.ModuleStore
}

func (f *fakeContext) ResolveAndCompile(string, pytypes.CompileOpts) (pytypes.CompileOut, error) {
	return pytypes.CompileOut{}, errors.New("fake context")
}
func (f *fakeContext) ModuleInit(*pytypes.ModuleImpl) (*pytypes.Module, error) {
	return nil, errors.New("fake context")
}
func (f *fakeContext) RunCode(*pytypes.Code, pytypes.StringDict, pytypes.StringDict, pytypes.Tuple) (pytypes.Object, error) {
	return nil, errors.New("fake context")
}
func (f *fakeContext) GetModule(string) (*pytypes.Module, error) {
	return nil, errors.New("fake context")
}
func (f *fakeContext) Store() *pytypes.ModuleStore {
	if f.store == nil {
		f.store = pytypes.NewModuleStore()
	}
	return f.store
}
func (f *fakeContext) Close() error { return nil }
func (f *fakeContext) Done() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

// testModule returns a _codecs module instance bound to a fake Context.
func testModule() (*pytypes.Module, *fakeContext) {
	ctx := &fakeContext{}
	return &pytypes.Module{ModuleImpl: codecsModule, Globals: pytypes.NewStringDict(), Context: ctx}, ctx
}

// wantPyErr checks an exception class name and message substring.
func wantPyErr(t *testing.T, err error, class, contains string) {
	t.Helper()
	if err == nil {
		t.Fatalf("got nil error, want %s(%q)", class, contains)
	}
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		t.Fatalf("error is %T (%v), want *pytypes.Exception", err, err)
	}
	if exc.Base.Name != class {
		t.Fatalf("exception = %s (%v), want %s", exc.Base.Name, err, class)
	}
	if !strings.Contains(exc.Error(), contains) {
		t.Fatalf("exception text = %q, want substring %q", exc.Error(), contains)
	}
}

func TestTransformAndNormalize(t *testing.T) {
	cases := []struct{ in, transformed, normalized string }{
		{"UTF-8", "utf-8", "UTF_8"},
		{"  Foo Bar ", "--foo-bar-", "Foo_Bar"},
		{"A_B-C", "a_b-c", "A_B_C"},
		{"A.B", "a.b", "A.B"},
		{"\tX\n", "\tx\n", "X"},
		{"É", "É", ""},
		{"a\x00b", "a\x00b", "a"},
		{"_a_", "_a_", "a"},
		{"a..b", "a..b", "a..b"},
	}
	for _, tc := range cases {
		if got := transformEncodingName(tc.in); got != tc.transformed {
			t.Errorf("transformEncodingName(%q) = %q, want %q", tc.in, got, tc.transformed)
		}
		if got := normalizeEncoding(tc.in); got != tc.normalized {
			t.Errorf("normalizeEncoding(%q) = %q, want %q", tc.in, got, tc.normalized)
		}
	}
}

func TestHooksNativeText(t *testing.T) {
	aliases := map[string]string{
		"utf-8": "utf-8", "UTF8": "utf-8", "cp65001": "utf-8",
		"ascii": "ascii", "US-ASCII": "ascii", "ANSI_X3.4-1968": "ascii",
		"latin-1": "latin-1", "iso-8859-1": "latin-1", "cp819": "latin-1",
	}
	for name, want := range aliases {
		got, err := resolveNativeEncoding(name)
		if err != nil || got != want {
			t.Errorf("resolveNativeEncoding(%q) = %q, %v; want %q", name, got, err, want)
		}
	}
	if _, err := resolveNativeEncoding("cp1252"); err == nil {
		t.Error("resolveNativeEncoding(cp1252) succeeded")
	}
	if b, err := EncodeText("hé", "utf-8", "strict"); err != nil || string(b) != "h\xc3\xa9" {
		t.Errorf("EncodeText utf-8 = %q, %v", b, err)
	}
	if b, err := EncodeText("aé€", "ascii", "replace"); err != nil || string(b) != "a??" {
		t.Errorf("EncodeText ascii = %q, %v", b, err)
	}
	if b, err := EncodeText("é€", "latin-1", "ignore"); err != nil || string(b) != "\xe9" {
		t.Errorf("EncodeText latin-1 = %q, %v", b, err)
	}
	if _, err := EncodeText("aé€", "ascii", "backslashreplace"); err != nil {
		t.Errorf("EncodeText backslash: %v", err)
	}
	if _, err := EncodeText("aé€", "ascii", "xmlcharrefreplace"); err != nil {
		t.Errorf("EncodeText xml: %v", err)
	}
	if _, err := EncodeText("aé€", "ascii", "namereplace"); err != nil {
		t.Errorf("EncodeText namereplace: %v", err)
	}
	if _, err := EncodeText("aé€", "ascii", "surrogateescape"); err == nil {
		t.Error("EncodeText surrogateescape did not re-raise")
	}
	if b, err := EncodeText("x", "ascii", "bogus"); err != nil || string(b) != "x" {
		t.Errorf("EncodeText bogus clean input = %q, %v", b, err)
	}
	if _, err := EncodeText("é", "ascii", "bogus"); err == nil {
		t.Error("EncodeText bogus bad input did not error")
	}
	if _, err := EncodeText("x", "bogus", "strict"); err == nil {
		t.Error("EncodeText unknown encoding succeeded")
	}
	if s, err := DecodeText([]byte("h\xc3\xa9"), "utf-8", "strict"); err != nil || string(s) != "hé" {
		t.Errorf("DecodeText utf-8 = %q, %v", s, err)
	}
	if s, err := DecodeText([]byte("a\xff"), "ascii", "replace"); err != nil || string(s) != "a\ufffd" {
		t.Errorf("DecodeText ascii = %q, %v", s, err)
	}
	if s, err := DecodeText([]byte("\xe9"), "latin-1", "strict"); err != nil || string(s) != "é" {
		t.Errorf("DecodeText latin-1 = %q, %v", s, err)
	}
	if _, err := DecodeText([]byte("a\xc3"), "utf-8", "strict"); err == nil {
		t.Error("DecodeText invalid utf-8 succeeded")
	}
	if _, err := DecodeText([]byte("x"), "bogus", "strict"); err == nil {
		t.Error("DecodeText unknown encoding succeeded")
	}
}

func TestEncodeDecodePrimitives(t *testing.T) {
	if got := string(escapeEncodeBytes([]byte("a\\b\n\t\r'\x00\x7f\xff"))); got != `a\\b\n\t\r\'\x00\x7f\xff` {
		t.Errorf("escapeEncodeBytes = %q", got)
	}
	for _, c := range []struct{ in, want string }{
		{`\x41\n\t\r\a\b\f\v\\\'\"`, "A\n\t\r\a\b\f\v\\'\""},
		{`\0\7\77\377`, "\x00\x07?\xff"},
		{`\400\777`, "\x00\xff"},
		{`\z`, `\z`},
		{"a\\\nb", "ab"},
		{"abc\\", `abc\`},
	} {
		got, err := escapeDecodeBytes([]byte(c.in))
		if err != nil || string(got) != c.want {
			t.Errorf("escapeDecodeBytes(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	if _, err := escapeDecodeBytes([]byte(`\x4`)); err == nil {
		t.Error("escapeDecodeBytes short hex succeeded")
	}
	if _, err := escapeDecodeBytes([]byte(`\xzz`)); err == nil {
		t.Error("escapeDecodeBytes bad hex succeeded")
	}
	if got := string(unicodeEscapeEncodeString("aé\n\r\t\\\x00\u20ac\U0001f600")); got != `a\xe9\n\r\t\\\x00\u20ac\U0001f600` {
		t.Errorf("unicodeEscapeEncodeString = %q", got)
	}
	if got := string(rawUnicodeEscapeEncodeString("aé\n\x00\u20ac\U0001f600")); got != "a\xe9\n\x00"+`\u20ac\U0001f600` {
		t.Errorf("rawUnicodeEscapeEncodeString = %q", got)
	}
	for _, c := range []struct{ in, want string }{
		{`a\xe9\u00e9\U0001f600\n\t\r\a\b\f\v\\\'\"\101\77\N{SPACE}`, "aéé\U0001f600\n\t\r\a\b\f\v\\'\"A?\u0020"},
		{"a\\\nb", "ab"},
		{`\q\N`, `\q\N`},
		{"abc\\", `abc\`},
	} {
		got, err := unicodeEscapeDecodeBytes([]byte(c.in))
		if err != nil || got != c.want {
			t.Errorf("unicodeEscapeDecodeBytes(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
	for _, in := range []string{`\x4`, `\xzz`, `\u00`, `\U0001`, `\U00110000`, `\N{BOGUS}`, `\N{UNCLOSED`} {
		if _, err := unicodeEscapeDecodeBytes([]byte(in)); err == nil {
			t.Errorf("unicodeEscapeDecodeBytes(%q) succeeded", in)
		}
	}
	for _, c := range []struct{ in, want string }{
		{`a\xe9\u00e9\U0001f600\n`, "a\\xe9é\U0001f600\\n"},
		{"abc\\", `abc\`},
		{`\u00`, ``},
		{`\U00110000`, ``},
	} {
		got, err := rawUnicodeEscapeDecodeBytes([]byte(c.in))
		if c.want == "" {
			if err == nil {
				t.Errorf("rawUnicodeEscapeDecodeBytes(%q) succeeded", c.in)
			}
			continue
		}
		if err != nil || got != c.want {
			t.Errorf("rawUnicodeEscapeDecodeBytes(%q) = %q, %v; want %q", c.in, got, err, c.want)
		}
	}
}

func TestNames(t *testing.T) {
	for _, c := range []struct {
		cp   rune
		name string
	}{
		{'A', "LATIN CAPITAL LETTER A"},
		{'é', "LATIN SMALL LETTER E WITH ACUTE"},
		{'€', "EURO SIGN"},
		{'😀', "GRINNING FACE"},
		{0xAC00, "HANGUL SYLLABLE GA"},
		{0xAC01, "HANGUL SYLLABLE GAG"},
		{0x4E00, "CJK UNIFIED IDEOGRAPH-4E00"},
		{0x17000, "TANGUT IDEOGRAPH-17000"},
	} {
		if got, ok := codepointToName(c.cp); !ok || got != c.name {
			t.Errorf("codepointToName(%U) = %q, %v; want %q", c.cp, got, ok, c.name)
		}
		if got, ok := nameToText(c.name); !ok || got != string(c.cp) {
			t.Errorf("nameToText(%q) = %q, %v; want %U", c.name, got, ok, c.cp)
		}
	}
	if got, ok := nameToText("LINE FEED"); !ok || got != "\n" {
		t.Errorf("nameToText(LINE FEED) = %q, %v", got, ok)
	}
	for _, name := range []string{"LATIN SMALL LETTER A", "SPACE", "LATIN CAPITAL LETTER A"} {
		if _, ok := nameToText(name); !ok {
			t.Errorf("nameToText(%q) failed", name)
		}
	}
	for _, bad := range []string{"BOGUS NAME", "latin small letter a", "HANGUL SYLLABLE", "CJK UNIFIED IDEOGRAPH-ZZZZ", ""} {
		if _, ok := nameToText(bad); ok {
			t.Errorf("nameToText(%q) unexpectedly succeeded", bad)
		}
	}
	for _, cp := range []rune{-1, 0x110000, 0x378, 0xE000, 0x10FFFF} {
		if got, ok := codepointToName(cp); ok && (cp < 0 || cp > 0x10FFFF) {
			t.Errorf("codepointToName(%U) = %q, want false", cp, got)
		}
	}
	if got := upperHex(0); got != "0000" {
		t.Errorf("upperHex(0) = %q", got)
	}
	if got := upperHex(0x1F600); got != "1F600" {
		t.Errorf("upperHex = %q", got)
	}
	if _, ok := derivedNameRune(0xE000); ok {
		t.Error("derivedNameRune(E000) succeeded")
	}
	// The DAWG decoder errors on malformed input.
	if _, _, err := decodeVarintUnsigned(nil, 0); err == nil {
		t.Error("decodeVarintUnsigned(nil) succeeded")
	}
	if _, err := lookupPackedIndex([]byte{0}, "A"); err == nil {
		t.Error("lookupPackedIndex(truncated) succeeded")
	}
	if _, err := inverseLookupPackedPos([]byte{0}, 0); err == nil {
		t.Error("inverseLookupPackedPos(truncated) succeeded")
	}
}

func TestUTFDecoders(t *testing.T) {
	for _, c := range []struct {
		in       []byte
		errors   string
		final    bool
		want     string
		consumed int
	}{
		{[]byte("a\xc3\xa9"), "strict", true, "aé", 3},
		{[]byte("a\xc3"), "strict", false, "a", 1},
		{[]byte("a\xe0\x80\x80"), "replace", true, "a\ufffd\ufffd\ufffd", 4},
		{[]byte("a\xffb"), "ignore", true, "ab", 3},
		{[]byte("a\xffb"), "backslashreplace", true, `a\xffb`, 3},
	} {
		got, n, err := utf8DecodeData(nil, c.in, c.errors, c.final)
		if err != nil || got != c.want || n != c.consumed {
			t.Errorf("utf8DecodeData(%q, %q, %v) = %q, %d, %v; want %q, %d",
				c.in, c.errors, c.final, got, n, err, c.want, c.consumed)
		}
	}
	if _, _, err := utf8DecodeData(nil, []byte("a\xc3"), "strict", true); err == nil {
		t.Error("utf8DecodeData unexpected end succeeded")
	}
	if _, _, err := utf8DecodeData(nil, []byte("a\xff"), "bogus", true); err == nil {
		t.Error("utf8DecodeData bogus handler succeeded")
	}
	if b, err := utf8Encode(nil, "hé", "strict"); err != nil || string(b) != "h\xc3\xa9" {
		t.Errorf("utf8Encode = %q, %v", b, err)
	}
	for _, c := range []struct {
		in     string
		errors string
		want   string
	}{
		{"aé€", "strict", ""},
		{"aé€", "replace", "a??"},
		{"aé€", "ignore", "a"},
		{"aé€", "backslashreplace", `a\xe9\u20ac`},
		{"aé€", "xmlcharrefreplace", "a&#233;&#8364;"},
		{"aé€", "namereplace", `a\N{LATIN SMALL LETTER E WITH ACUTE}\N{EURO SIGN}`},
		{"aé€", "surrogateescape", ""},
		{"aé€", "bogus", ""},
	} {
		got, err := asciiEncode(nil, pytypes.String(c.in), c.errors)
		if c.want == "" {
			if err == nil {
				t.Errorf("asciiEncode(%q, %q) succeeded", c.in, c.errors)
			}
			continue
		}
		if err != nil || string(got) != c.want {
			t.Errorf("asciiEncode(%q, %q) = %q, %v; want %q", c.in, c.errors, got, err, c.want)
		}
	}
	if _, err := asciiDecode(nil, []byte("a\xff"), "strict"); err == nil {
		t.Error("asciiDecode strict succeeded")
	}
	if got, err := asciiDecode(nil, []byte("a\xff"), "backslashreplace"); err != nil || got != `a\xff` {
		t.Errorf("asciiDecode backslash = %q, %v", got, err)
	}
	if got := latin1Decode([]byte("a\xe9")); got != "aé" {
		t.Errorf("latin1Decode = %q", got)
	}
	if _, err := latin1Encode(nil, "é€", "strict"); err == nil {
		t.Error("latin1Encode strict succeeded")
	}
}

func TestUTF16AndUTF32(t *testing.T) {
	if got := string(encodeUTF16Text("a😀", false)); got != "a\x00=\xd8\x00\xde" {
		t.Errorf("encodeUTF16Text LE = %q", got)
	}
	if got := string(encodeUTF16Text("a", true)); got != "\x00a" {
		t.Errorf("encodeUTF16Text BE = %q", got)
	}
	if got := string(encodeUTF32Text("a😀", true)); got != "\x00\x00\x00a\x00\x01\xf6\x00" {
		t.Errorf("encodeUTF32Text BE = %q", got)
	}
	if b, err := utf16EncodeData(nil, "a😀", "strict", false, true); err != nil || string(b) != "\xff\xfea\x00=\xd8\x00\xde" {
		t.Errorf("utf16EncodeData BOM = %q, %v", b, err)
	}
	if b, err := utf16EncodeData(nil, "a", "strict", true, true); err != nil || string(b) != "\xfe\xff\x00a" {
		t.Errorf("utf16EncodeData BE BOM = %q, %v", b, err)
	}
	if b, err := utf32EncodeData(nil, "a", "strict", false, true); err != nil || string(b) != "\xff\xfe\x00\x00a\x00\x00\x00" {
		t.Errorf("utf32EncodeData BOM = %q, %v", b, err)
	}
	if b, err := utf32EncodeData(nil, "a", "strict", true, true); err != nil || string(b) != "\x00\x00\xfe\xff\x00\x00\x00a" {
		t.Errorf("utf32EncodeData BE BOM = %q, %v", b, err)
	}

	for _, c := range []struct {
		in       []byte
		errors   string
		order    int
		final    bool
		want     string
		consumed int
		reported int
	}{
		{[]byte("\xff\xfea\x00b\x00"), "strict", 0, false, "ab", 6, -1},
		{[]byte("\xfe\xff\x00a\x00b"), "strict", 0, false, "ab", 6, 1},
		{[]byte("\x61\x00\x62\x00"), "strict", 0, false, "ab", 4, 0},
		{[]byte("a\x00"), "strict", -1, false, "a", 2, -1},
		{[]byte("\x00a"), "strict", 1, false, "a", 2, 1},
		{[]byte("\xff\xfea\x00b"), "strict", 0, false, "a", 4, -1},
		{[]byte("\xff\xfea\x00b"), "replace", 0, true, "a\ufffd", 5, -1},
		{[]byte("\xff\xfe\x00\xd8\x00\xdc"), "strict", 0, false, "\U00010000", 6, -1},
		{[]byte("\xfe\xff\xd8\x00\xdc\x00"), "strict", 0, false, "\U00010000", 6, 1},
		{[]byte("\xff\xfe\x00\xd8\x00\xd8"), "replace", 0, true, "\ufffd\ufffd", 6, -1},
		{[]byte("\xff\xfe\x00\xdc"), "ignore", 0, true, "", 4, -1},
		{[]byte("\xff\xfe\x00\xd8"), "ignore", 0, true, "", 4, -1},
		{[]byte("\xff\xfe\x00\xd8\x00"), "strict", 0, false, "", 2, -1},
	} {
		got, n, rep, err := utf16DecodeData(nil, c.in, c.errors, c.order, c.final)
		if err != nil || got != c.want || n != c.consumed || rep != c.reported {
			t.Errorf("utf16DecodeData(%q, %q, %d, %v) = %q, %d, %d, %v; want %q, %d, %d",
				c.in, c.errors, c.order, c.final, got, n, rep, err, c.want, c.consumed, c.reported)
		}
	}
	for _, c := range []struct {
		in     []byte
		errors string
		final  bool
		ok     bool
	}{
		{[]byte("a"), "strict", true, false},
		{[]byte("\x00\xd8"), "strict", true, false},
		{[]byte("\x00\xd8\x00\xd8"), "ignore", true, true},
		{[]byte("\x00\xdc"), "backslashreplace", true, true},
		{[]byte("\x00\xd8"), "bogus", true, false},
	} {
		_, _, _, err := utf16DecodeData(nil, c.in, c.errors, -1, c.final)
		if (err == nil) != c.ok {
			t.Errorf("utf16DecodeData(%q, %q) error = %v, want ok=%v", c.in, c.errors, err, c.ok)
		}
	}
	for _, c := range []struct {
		in       []byte
		errors   string
		order    int
		final    bool
		want     string
		consumed int
		reported int
	}{
		{[]byte("\xff\xfe\x00\x00a\x00\x00\x00"), "strict", 0, false, "a", 8, -1},
		{[]byte("\x00\x00\xfe\xff\x00\x00\x00a"), "strict", 0, false, "a", 8, 1},
		{[]byte("a\x00\x00\x00"), "strict", -1, false, "a", 4, -1},
		{[]byte("\x00\x00\x00a"), "strict", 1, false, "a", 4, 1},
		{[]byte("\xff\xfe\x00\x00a\x00\x00\x00b"), "strict", 0, false, "a", 8, -1},
		{[]byte("\xff\xfe\x00\x00a\x00\x00\x00b"), "replace", 0, true, "a\ufffd", 9, -1},
		{[]byte("\xff\xfe\x00\x00\x00\xd8\x00\x00"), "ignore", 0, true, "", 8, -1},
	} {
		got, n, rep, err := utf32DecodeData(nil, c.in, c.errors, c.order, c.final)
		if err != nil || got != c.want || n != c.consumed || rep != c.reported {
			t.Errorf("utf32DecodeData(%q, %q, %d, %v) = %q, %d, %d, %v; want %q, %d, %d",
				c.in, c.errors, c.order, c.final, got, n, rep, err, c.want, c.consumed, c.reported)
		}
	}
	for _, c := range []struct {
		in     []byte
		errors string
		final  bool
		ok     bool
	}{
		{[]byte("a"), "strict", true, false},
		{[]byte("\x00\x00\x11\x00"), "strict", false, false},
		{[]byte("\x00\x00\x11\x00"), "replace", false, true},
		{[]byte("\x00\xd8\x00\x00"), "ignore", false, true},
		{[]byte("\x00\xd8\x00\x00"), "bogus", false, false},
	} {
		_, _, _, err := utf32DecodeData(nil, c.in, c.errors, -1, c.final)
		if (err == nil) != c.ok {
			t.Errorf("utf32DecodeData(%q, %q) error = %v, want ok=%v", c.in, c.errors, err, c.ok)
		}
	}
	if _, err := utf16EncodeData(nil, "a", "strict", false, false); err != nil {
		t.Errorf("utf16EncodeData LE: %v", err)
	}
	if _, err := utf32EncodeData(nil, "a", "strict", false, false); err != nil {
		t.Errorf("utf32EncodeData LE: %v", err)
	}
}
