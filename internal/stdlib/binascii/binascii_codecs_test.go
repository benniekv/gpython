// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Table-driven Go tests for the binascii codec engines.

package binascii

import (
	"bytes"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// binErrText returns the message of an error from the codec helpers.
func binErrText(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if exc, ok := err.(*pytypes.Exception); ok {
		s, _ := pytypes.StrAsString(exc)
		return s
	}
	return err.Error()
}

// TestBase64Engine checks base64Encode and base64Decode.
func TestBase64Engine(t *testing.T) {
	alpha := base64Alphabet
	encCases := []struct {
		in      string
		padded  bool
		wrap    int
		newline bool
		want    string
	}{
		{"hello world!", true, 0, true, "aGVsbG8gd29ybGQh\n"},
		{"hello world!", true, 0, false, "aGVsbG8gd29ybGQh"},
		{"abc", false, 0, false, "YWJj"},
		{"ab", false, 0, false, "YWI"},
		{"a", true, 0, false, "YQ=="},
		{"hello world!", true, 4, true, "aGVs\nbG8g\nd29y\nbGQh\n"},
		{"hello world!", true, 4, false, "aGVs\nbG8g\nd29y\nbGQh"},
		{"", true, 0, false, ""},
	}
	for _, tc := range encCases {
		got := base64Encode([]byte(tc.in), alpha, tc.padded, tc.wrap, tc.newline)
		if string(got) != tc.want {
			t.Errorf("base64Encode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	decCases := []struct {
		in        string
		alphabet  []byte
		strict    bool
		padded    bool
		canonical bool
		ignore    string
		want      string
		wantErr   string
	}{
		{"aGVsbG8gd29ybGQh", alpha, false, true, false, "", "hello world!", ""},
		{"aGVsbG8=", alpha, false, true, true, "", "hello", ""},
		{"aGVsbG9=", alpha, false, true, true, "", "", "Non-zero padding bits"},
		{"aGVsbG8", alpha, false, true, false, "", "", "Incorrect padding"},
		{"aA", alpha, false, false, false, "", "h", ""},
		{"a", alpha, false, false, false, "", "", "cannot be 1 more than a multiple of 4"},
		{"====", alpha, false, true, false, "", "", ""},
		{"aGVs!bG8=", alpha, false, true, false, "", "hello", ""},
		{"aGVs!bG8=", alpha, true, true, false, "", "", "Only base64 data is allowed"},
		{"aGVs\nbG8=", alpha, true, true, false, "\n", "hello", ""},
		{"aGVs bG8=", alpha, false, true, false, " ", "hello", ""},
		{"-_8=", urlsafeAlphabet, false, true, false, "", "\xfb\xff", ""},
	}
	for _, tc := range decCases {
		var ign [256]bool
		for i := 0; i < len(tc.ignore); i++ {
			ign[tc.ignore[i]] = true
		}
		got, err := base64Decode([]byte(tc.in), tc.alphabet, tc.strict, tc.padded, tc.canonical, ign)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(binErrText(t, err), tc.wantErr) {
				t.Errorf("base64Decode(%q) error = %v, want %q", tc.in, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("base64Decode(%q): %v", tc.in, err)
			continue
		}
		if string(got) != tc.want {
			t.Errorf("base64Decode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestBase32Engine checks base32Encode and base32Decode.
func TestBase32Engine(t *testing.T) {
	encCases := []struct {
		in     string
		alpha  []byte
		padded bool
		wrap   int
		want   string
	}{
		{"hello world!", base32Alphabet, true, 0, "NBSWY3DPEB3W64TMMQQQ===="},
		{"hello", base32Alphabet, false, 0, "NBSWY3DP"},
		{"hello world!", base32Alphabet, true, 4, "NBSWY3DP\nEB3W64TM\nMQQQ===="},
		{"hello", base32HexAlphabet, true, 0, "D1IMOR3F"},
	}
	for _, tc := range encCases {
		got := base32Encode([]byte(tc.in), tc.alpha, tc.padded, tc.wrap)
		if string(got) != tc.want {
			t.Errorf("base32Encode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	decCases := []struct {
		in        string
		alpha     []byte
		padded    bool
		canonical bool
		ignore    string
		want      string
		wantErr   string
	}{
		{"NBSWY3DPEB3W64TMMQQQ====", base32Alphabet, true, false, "", "hello world!", ""},
		{"NBSWY3DP", base32Alphabet, true, false, "", "hello", ""},
		{"NBSWY3DPE", base32Alphabet, false, false, "", "", "cannot be 1, 3, or 6 more"},
		{"MZXW6YQ=", base32Alphabet, true, true, "", "foob", ""},
		{"MZXW6YR=", base32Alphabet, true, true, "", "", "Non-zero padding bits"},
		{"MZXW6YQ=", base32Alphabet, false, false, "", "", "Padding not allowed"},
		{"NB SWY3DP", base32Alphabet, false, false, " ", "hello", ""},
		{"NBSWY3DP!", base32Alphabet, false, false, "", "", "bad character"},
		{"NBS=WY3DP", base32Alphabet, false, false, "", "", "data after padding"},
		{"D1IMOR3F", base32HexAlphabet, true, false, "", "hello", ""},
	}
	for _, tc := range decCases {
		var ign [256]bool
		for i := 0; i < len(tc.ignore); i++ {
			ign[tc.ignore[i]] = true
		}
		got, err := base32Decode([]byte(tc.in), tc.alpha, tc.padded, tc.canonical, ign)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(binErrText(t, err), tc.wantErr) {
				t.Errorf("base32Decode(%q) error = %v, want %q", tc.in, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("base32Decode(%q): %v", tc.in, err)
			continue
		}
		if string(got) != tc.want {
			t.Errorf("base32Decode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestBase85Engine checks generic base85 encode/decode.
func TestBase85Engine(t *testing.T) {
	if got := base85Encode([]byte("hello world!"), base85Alphabet, false, 0); string(got) != "Xk~0{Zy<MXa%^NF" {
		t.Errorf("base85Encode = %q", got)
	}
	if got := base85Encode([]byte("hello"), base85Alphabet, true, 0); string(got) != "Xk~0{ZvX%Q" {
		t.Errorf("base85Encode pad = %q", got)
	}
	if got := base85Encode([]byte("hello world!"), base85Alphabet, false, 4); string(got) != "Xk~0{\nZy<MX\na%^NF" {
		t.Errorf("base85Encode wrap = %q", got)
	}
	if got := base85Encode([]byte("hello"), z85Alphabet, true, 0); string(got) != "xK#0@zVx+q" {
		t.Errorf("z85Encode = %q", got)
	}
	decCases := []struct {
		in        string
		alpha     []byte
		ignore    string
		canonical bool
		want      string
		wantErr   string
	}{
		{"Xk~0{Zy<MXa%^NF", base85Alphabet, "", false, "hello world!", ""},
		{"Xk~0{Zv", base85Alphabet, "", true, "hello", ""},
		{"Xk~0{Zw", base85Alphabet, "", true, "", "Non-zero padding bits"},
		{"000", base85Alphabet, "", false, "\x00\x00", ""},
		{"0", base85Alphabet, "", false, "", "Incomplete Base85 group"},
		{"~~~~~", base85Alphabet, "", false, "", "Base85 overflow"},
		{"Xk~ 0{Zv", base85Alphabet, " ", false, "hello", ""},
		{"Xk~0{Zv", base85Alphabet, "", false, "hello", ""},
		{"[", base85Alphabet, "", false, "", "Non-base85 digit"},
		{"xK#0@zV", z85Alphabet, "", false, "hello", ""},
	}
	for _, tc := range decCases {
		var ign [256]bool
		for i := 0; i < len(tc.ignore); i++ {
			ign[tc.ignore[i]] = true
		}
		got, err := base85Decode([]byte(tc.in), tc.alpha, ign, tc.canonical)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(binErrText(t, err), tc.wantErr) {
				t.Errorf("base85Decode(%q) error = %v, want %q", tc.in, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("base85Decode(%q): %v", tc.in, err)
			continue
		}
		if string(got) != tc.want {
			t.Errorf("base85Decode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestAscii85Engine checks ascii85 encode/decode options.
func TestAscii85Engine(t *testing.T) {
	encCases := []struct {
		in    string
		fold  bool
		adobe bool
		pad   bool
		wrap  int
		want  string
	}{
		{"hello world!", false, false, false, 0, "BOu!rD]j7BEbo80"},
		{"hello world!", false, true, false, 0, "<~BOu!rD]j7BEbo80~>"},
		{"    ", true, false, false, 0, "y"},
		{"\x00\x00\x00\x00", false, false, false, 0, "z"},
		{"hello", false, false, true, 0, "BOu!rDZBb;"},
		{"hello world!", false, false, false, 4, "BOu!\nrD]j\n7BEb\no80"},
		{"hello", false, false, false, 0, "BOu!rDZ"},
	}
	for _, tc := range encCases {
		got := ascii85Encode([]byte(tc.in), tc.fold, tc.adobe, tc.pad, tc.wrap)
		if string(got) != tc.want {
			t.Errorf("ascii85Encode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	decCases := []struct {
		in        string
		fold      bool
		adobe     bool
		canonical bool
		ignore    string
		want      string
		wantErr   string
	}{
		{"BOu!rDZ", false, false, false, "", "hello", ""},
		{"BOu!rDZ", false, false, true, "", "hello", ""},
		{"BOu!rD]", false, false, true, "", "", "Non-zero padding bits"},
		{"<~BOu!rDZ~>", false, true, false, "", "hello", ""},
		{"<~BOu!rDZ", false, true, false, "", "", "must end with b'~>'"},
		{"y", true, false, false, "", "    ", ""},
		{"y", false, false, false, "", "", "Non-Ascii85 digit found"},
		{"z", false, false, false, "", "\x00\x00\x00\x00", ""},
		{"uuuuuu", false, false, false, "", "", "Ascii85 overflow"},
		{"BOu!\nrDZ", false, false, false, "\n", "hello", ""},
		{"BOu!", false, false, false, "", "hel", ""},
		{"", false, false, false, "", "", ""},
	}
	for _, tc := range decCases {
		var ign [256]bool
		for i := 0; i < len(tc.ignore); i++ {
			ign[tc.ignore[i]] = true
		}
		got, err := ascii85Decode([]byte(tc.in), tc.fold, tc.adobe, tc.canonical, ign)
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(binErrText(t, err), tc.wantErr) {
				t.Errorf("ascii85Decode(%q) error = %v, want %q", tc.in, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("ascii85Decode(%q): %v", tc.in, err)
			continue
		}
		if string(got) != tc.want {
			t.Errorf("ascii85Decode(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// Invalid state transitions inside a group.
	for _, in := range []string{"!z", "!y", "!!a!z"} {
		_, err := ascii85Decode([]byte(in), true, false, false, [256]bool{})
		if err == nil {
			t.Errorf("ascii85Decode(%q) accepted", in)
		}
	}
}

// TestUuEngine checks uuencoding and uudecoding.
func TestUuEngine(t *testing.T) {
	encCases := []struct {
		in       string
		backtick bool
		want     string
	}{
		{"", false, " \n"},
		{"", true, "`\n"},
		{"h", false, "!:   \n"},
		{"hello", false, "%:&5L;&\\ \n"},
		{"hello", true, "%:&5L;&\\`\n"},
		{"he", true, "\":&4`\n"},
	}
	for _, tc := range encCases {
		got, err := b2aUu([]byte(tc.in), tc.backtick)
		if err != nil {
			t.Fatalf("b2aUu(%q): %v", tc.in, err)
		}
		if string(got) != tc.want {
			t.Errorf("b2aUu(%q,%v) = %q, want %q", tc.in, tc.backtick, got, tc.want)
		}
	}
	if _, err := b2aUu(bytes.Repeat([]byte("a"), 46), false); err == nil ||
		binErrText(t, err) != "At most 45 bytes at once" {
		t.Errorf("b2aUu long error = %v", err)
	}
	decCases := []struct {
		in      string
		want    string
		wantErr string
	}{
		{"%:&5L;&\\ ", "hello", ""},
		{"%:&5L;&\\ \n", "hello", ""},
		{"\x7f", strings.Repeat("\x00", 31), ""},
		{"\x80", strings.Repeat("\x00", 32), ""},
		{"\xff", strings.Repeat("\x00", 31), ""},
		{"\xff\x00", "", "Illegal char"},
		{"#86)C", "abc", ""},
		{"$`$-A=```\n", "\x00Cat", ""},
		{" \n", "", ""},
		{"`\n", "", ""},
		{"%:&5L;&\\x\n", "", "Trailing garbage"},
		{"%:&5L;&\\ a", "", "Trailing garbage"},
		{"!", "\x00", ""},
		{"!a", "", "Illegal char"},
		{"!a", "", "Illegal char"},
		{"", "", "Missing length byte"},
	}
	for _, tc := range decCases {
		got, err := a2bUu([]byte(tc.in))
		if tc.wantErr != "" {
			if err == nil || !strings.Contains(binErrText(t, err), tc.wantErr) {
				t.Errorf("a2bUu(%q) error = %v, want %q", tc.in, err, tc.wantErr)
			}
			continue
		}
		if err != nil {
			t.Errorf("a2bUu(%q): %v", tc.in, err)
			continue
		}
		if string(got) != tc.want {
			t.Errorf("a2bUu(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

// TestQpEngine checks quoted-printable encoding and decoding.
func TestQpEngine(t *testing.T) {
	encCases := []struct {
		in                        string
		quotetabs, istext, header bool
		want                      string
	}{
		{"hello world", false, true, false, "hello world"},
		{"a=b", false, true, false, "a=3Db"},
		{"a b\tc", false, true, false, "a b\tc"},
		{"a b\tc", true, true, false, "a=20b=09c"},
		{"a b\t", false, true, false, "a b=09"},
		{"line \n", false, true, false, "line=20\n"},
		{"a\nb", false, false, false, "a=0Ab"},
		{"a\r\nb", false, false, false, "a=0D=0Ab"},
		{"a b", false, true, true, "a_b"},
		{"a_b", false, true, true, "a=5Fb"},
		{"line\n", false, true, false, "line\n"},
		{"\x00\xc3\xa9", false, true, false, "=00=C3=A9"},
		{".", false, true, false, "=2E"},
		{strings.Repeat("a", 77), false, true, false, strings.Repeat("a", 75) + "=\n" + strings.Repeat("a", 2)},
		{strings.Repeat("=", 26), false, true, false, strings.Repeat("=3D", 25) + "=\n=3D"},
	}
	for _, tc := range encCases {
		got := b2aQp([]byte(tc.in), tc.quotetabs, tc.istext, tc.header)
		if string(got) != tc.want {
			t.Errorf("b2aQp(%q,%v,%v,%v) = %q, want %q", tc.in, tc.quotetabs, tc.istext, tc.header, got, tc.want)
		}
	}
	decCases := []struct {
		in     string
		header bool
		want   string
	}{
		{"a=20b=3Dc", false, "a b=c"},
		{"a_b", true, "a b"},
		{"a=5Fb", true, "a_b"},
		{"a=\nb", false, "ab"},
		{"a=\r\nb", false, "ab"},
		{"a=\rb", false, "a"},
		{"a=", false, "a"},
		{"a=2", false, "a=2"},
		{"a=ZZb", false, "a=ZZb"},
		{"a=G1", false, "a=G1"},
		{"", false, ""},
	}
	for _, tc := range decCases {
		got := a2bQp([]byte(tc.in), tc.header)
		if string(got) != tc.want {
			t.Errorf("a2bQp(%q,%v) = %q, want %q", tc.in, tc.header, got, tc.want)
		}
	}
}

// TestHexCrcEngine checks hex decoding/encoding and the checksums.
func TestHexCrcEngine(t *testing.T) {
	out, err := a2bHex(pytypes.Bytes("616263"), pytypes.Bytes(""))
	if err != nil || string(out) != "abc" {
		t.Errorf("a2bHex = %q, %v", out, err)
	}
	if _, err := a2bHex(pytypes.Bytes("123"), pytypes.Bytes("")); err == nil ||
		!strings.Contains(binErrText(t, err), "Odd number of hexadecimal digits") {
		t.Errorf("a2bHex odd error = %v", err)
	}
	if _, err := a2bHex(pytypes.Bytes("61g2"), pytypes.Bytes("")); err == nil {
		t.Error("a2bHex invalid digit accepted")
	}
	if _, err := a2bHex(pytypes.Bytes("12"), pytypes.String("x")); err == nil {
		t.Error("a2bHex accepted bad ignorechars")
	}
	if crc := crcHqx([]byte("hello"), 0); crc != 50018 {
		t.Errorf("crcHqx = %d, want 50018", crc)
	}
	if crc := crcHqx([]byte("hello"), 0x1234); crc != 26019 {
		t.Errorf("crcHqx init = %d, want 26019", crc)
	}
	// Method wrappers for crc.
	if _, err := crc32Method(nil, pytypes.Tuple{pytypes.Bytes("hello")}, pytypes.StringDict{}); err != nil {
		t.Errorf("crc32Method: %v", err)
	}
	if _, err := crc32Method(nil, pytypes.Tuple{pytypes.Bytes("hello"), pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("crc32 accepted non-int crc")
	}
	if _, err := crc32Method(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("crc32 accepted no args")
	}
	if _, err := crc32Method(nil, pytypes.Tuple{pytypes.Bytes("x")},
		pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("crc32 accepted keyword")
	}
	if _, err := crcHqxMethod(nil, pytypes.Tuple{pytypes.Bytes("hello"), pytypes.Int(0)}, pytypes.StringDict{}); err != nil {
		t.Errorf("crcHqxMethod: %v", err)
	}
	if _, err := crcHqxMethod(nil, pytypes.Tuple{pytypes.Bytes("hello")}, pytypes.StringDict{}); err == nil {
		t.Error("crc_hqx accepted one arg")
	}
}
