// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the binascii argument helpers and module method wrappers.

package binascii

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// bkw builds a keyword dictionary for the binascii tests.
func bkw(k string, v pytypes.Object) pytypes.StringDict {
	return pytypes.NewStringDictFromItems(pytypes.DictItem{Key: k, Value: v})
}

// TestHelpers checks the shared argument and wrapping helpers.
func TestHelpers(t *testing.T) {
	if _, err := boolArg(pytypes.True); err != nil {
		t.Errorf("boolArg: %v", err)
	}
	if _, err := boolArg(pytypes.Int(1)); err != nil {
		t.Errorf("boolArg(int): %v", err)
	}
	for _, o := range []pytypes.Object{pytypes.Int(3), pytypes.Bool(true)} {
		if _, err := intArg(o); err != nil {
			t.Errorf("intArg(%v): %v", o, err)
		}
	}
	if _, err := intArg(pytypes.String("x")); err == nil {
		t.Error("intArg(str) accepted")
	}
	if _, err := wrapArg(pytypes.Int(-1)); err == nil ||
		binErrText(t, err) != "Cannot convert negative int" {
		t.Errorf("wrapArg negative error = %v", err)
	}
	if n, err := wrapArg(pytypes.Int(4)); err != nil || n != 4 {
		t.Errorf("wrapArg(4) = %d, %v", n, err)
	}
	if _, err := bytesArg(pytypes.String("abc"), true); err != nil {
		t.Errorf("bytesArg ascii str: %v", err)
	}
	if _, err := bytesArg(pytypes.String("é"), true); err == nil {
		t.Error("bytesArg non-ascii str accepted")
	}
	if _, err := bytesArg(pytypes.String("abc"), false); err == nil {
		t.Error("bytesArg str rejected flag accepted")
	}
	if _, err := bytesArg(pytypes.Bytes("ab"), false); err != nil {
		t.Errorf("bytesArg bytes: %v", err)
	}
	if _, err := bytesArg(&pytypes.ByteArray{}, false); err != nil {
		t.Errorf("bytesArg bytearray: %v", err)
	}
	if _, err := bytesArg(&pytypes.MemoryView{}, false); err != nil {
		t.Errorf("bytesArg memoryview: %v", err)
	}
	if _, err := alphabetArg(pytypes.Bytes("abc"), 4); err == nil ||
		!strings.Contains(binErrText(t, err), "alphabet must have length 4") {
		t.Errorf("alphabetArg length error = %v", err)
	}
	if _, err := ignoreSet(pytypes.Bytes("ab")); err != nil {
		t.Errorf("ignoreSet: %v", err)
	}
	if _, err := ignoreSet(pytypes.String("ab")); err == nil {
		t.Error("ignoreSet(str) accepted")
	}
	if got := wrapLines([]byte("abcdef"), 4, 0); string(got) != "abcd\nef" {
		t.Errorf("wrapLines = %q", got)
	}
	if got := wrapLines([]byte("abcdef"), 4, 2); string(got) != "ab\ncdef" {
		t.Errorf("wrapLines prefix = %q", got)
	}
	if got := wrapLines([]byte("abcdef"), 0, 0); string(got) != "abcdef" {
		t.Errorf("wrapLines disabled = %q", got)
	}
	if got := wrapChunks([]byte("abcdefghij"), 5, 4); string(got) != "abcde\nfghij" {
		t.Errorf("wrapChunks = %q", got)
	}
	if got := wrapChunks([]byte("abcdefghij"), 5, 0); string(got) != "abcdefghij" {
		t.Errorf("wrapChunks disabled = %q", got)
	}
	if _, _, err := parseArgs("f", pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.StringDict{}, 1, nil, nil); err == nil {
		t.Error("parseArgs accepted too many positional args")
	}
	if _, _, err := parseArgs("f", pytypes.Tuple{}, bkw("x", pytypes.Int(1)), 0, []string{"y"}, []pytypes.Object{pytypes.Int(0)}); err == nil {
		t.Error("parseArgs accepted unknown keyword")
	}
}

// TestBase64Methods checks the base64 method wrappers.
func TestBase64Methods(t *testing.T) {
	if _, err := b2aBase64Method(nil, pytypes.Tuple{pytypes.Bytes("hello")}, pytypes.StringDict{}); err != nil {
		t.Errorf("b2a_base64: %v", err)
	}
	if _, err := b2aBase64Method(nil, pytypes.Tuple{pytypes.Bytes("hello")},
		pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "padded", Value: pytypes.False},
			pytypes.DictItem{Key: "wrapcol", Value: pytypes.Int(4)},
			pytypes.DictItem{Key: "newline", Value: pytypes.False},
			pytypes.DictItem{Key: "alphabet", Value: pytypes.Bytes(urlsafeAlphabet)},
		)); err != nil {
		t.Errorf("b2a_base64 kwargs: %v", err)
	}
	if _, err := b2aBase64Method(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_base64() accepted no args")
	}
	if _, err := b2aBase64Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("wrapcol", pytypes.Int(-1))); err == nil {
		t.Error("b2a_base64 negative wrapcol accepted")
	}
	if _, err := b2aBase64Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("alphabet", pytypes.Bytes("abc"))); err == nil {
		t.Error("b2a_base64 bad alphabet accepted")
	}
	if _, err := b2aBase64Method(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_base64(str) accepted")
	}
	if _, err := a2bBase64Method(nil, pytypes.Tuple{pytypes.String("aGVsbG8=")}, pytypes.StringDict{}); err != nil {
		t.Errorf("a2b_base64: %v", err)
	}
	if _, err := a2bBase64Method(nil, pytypes.Tuple{pytypes.Bytes("aGVsbG8=")},
		pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "strict_mode", Value: pytypes.True},
			pytypes.DictItem{Key: "alphabet", Value: pytypes.Bytes(base64Alphabet)},
			pytypes.DictItem{Key: "padded", Value: pytypes.True},
			pytypes.DictItem{Key: "ignorechars", Value: pytypes.Bytes("")},
			pytypes.DictItem{Key: "canonical", Value: pytypes.True},
		)); err != nil {
		t.Errorf("a2b_base64 kwargs: %v", err)
	}
	if _, err := a2bBase64Method(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("a2b_base64() accepted no args")
	}
	if _, err := a2bBase64Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("alphabet", pytypes.Bytes("ab"))); err == nil {
		t.Error("a2b_base64 bad alphabet accepted")
	}
	if _, err := a2bBase64Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("ignorechars", pytypes.String("x"))); err == nil {
		t.Error("a2b_base64 bad ignorechars accepted")
	}
	// strict_mode defaults to true when ignorechars is given and false
	// otherwise; non-strict mode ignores all non-alphabet bytes.
	got, err := a2bBase64Method(nil, pytypes.Tuple{pytypes.Bytes("ab:==")}, pytypes.StringDict{})
	if err != nil || string(got.(pytypes.Bytes)) != "i" {
		t.Errorf("a2b_base64 default ab:== = %v, %v", got, err)
	}
	if _, err := a2bBase64Method(nil, pytypes.Tuple{pytypes.Bytes("ab")}, bkw("strict_mode", pytypes.True)); err == nil {
		t.Error("a2b_base64 strict_mode on unpadded ab accepted")
	}
	if _, err := a2bBase64Method(nil, pytypes.Tuple{pytypes.Bytes("ab:==")}, bkw("ignorechars", pytypes.Bytes(""))); err == nil {
		t.Error("a2b_base64(ignorechars=b'') did not default strict_mode to true")
	}
	got, err = a2bBase64Method(nil, pytypes.Tuple{pytypes.Bytes("ab:==")}, bkw("ignorechars", pytypes.Bytes(":")))
	if err != nil || string(got.(pytypes.Bytes)) != "i" {
		t.Errorf("a2b_base64(ignorechars=':') = %v, %v", got, err)
	}
	// ignorechars never suppresses a valid alphabet character.
	got, err = a2bBase64Method(nil, pytypes.Tuple{pytypes.Bytes("+A-/B_")}, bkw("ignorechars", pytypes.Bytes("+/-_")))
	if err != nil || string(got.(pytypes.Bytes)) != "\xf8\x0f\xc1" {
		t.Errorf("a2b_base64(ignorechars='+/-_') = %v, %v", got, err)
	}
	if _, err := a2bBase64Method(nil, pytypes.Tuple{pytypes.Bytes("YQ==junk")}, bkw("strict_mode", pytypes.True)); err == nil ||
		binErrText(t, err) != "Excess data after padding" {
		t.Errorf("a2b_base64 strict excess error = %v", err)
	}
}

// TestBase32Methods checks the base32 method wrappers.
func TestBase32Methods(t *testing.T) {
	if _, err := b2aBase32Method(nil, pytypes.Tuple{pytypes.Bytes("hello")},
		pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "padded", Value: pytypes.False},
			pytypes.DictItem{Key: "wrapcol", Value: pytypes.Int(4)},
			pytypes.DictItem{Key: "alphabet", Value: pytypes.Bytes(base32HexAlphabet)},
		)); err != nil {
		t.Errorf("b2a_base32: %v", err)
	}
	if _, err := b2aBase32Method(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_base32() accepted no args")
	}
	if _, err := b2aBase32Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("alphabet", pytypes.Bytes("ab"))); err == nil {
		t.Error("b2a_base32 bad alphabet accepted")
	}
	if _, err := a2bBase32Method(nil, pytypes.Tuple{pytypes.Bytes("NBSWY3DP")},
		pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "padded", Value: pytypes.True},
			pytypes.DictItem{Key: "alphabet", Value: pytypes.Bytes(base32Alphabet)},
			pytypes.DictItem{Key: "ignorechars", Value: pytypes.Bytes("")},
			pytypes.DictItem{Key: "canonical", Value: pytypes.False},
		)); err != nil {
		t.Errorf("a2b_base32: %v", err)
	}
	if _, err := a2bBase32Method(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("a2b_base32() accepted no args")
	}
	if _, err := a2bBase32Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("alphabet", pytypes.Bytes("ab"))); err == nil {
		t.Error("a2b_base32 bad alphabet accepted")
	}
	if _, err := a2bBase32Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("ignorechars", pytypes.String("x"))); err == nil {
		t.Error("a2b_base32 bad ignorechars accepted")
	}
}

// TestBase85Methods checks the base85 and ascii85 method wrappers.
func TestBase85Methods(t *testing.T) {
	if _, err := b2aBase85Method(nil, pytypes.Tuple{pytypes.Bytes("hello")},
		pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "pad", Value: pytypes.True},
			pytypes.DictItem{Key: "wrapcol", Value: pytypes.Int(3)},
			pytypes.DictItem{Key: "alphabet", Value: pytypes.Bytes(z85Alphabet)},
		)); err != nil {
		t.Errorf("b2a_base85: %v", err)
	}
	if _, err := b2aBase85Method(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_base85() accepted no args")
	}
	if _, err := b2aBase85Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("alphabet", pytypes.Bytes("ab"))); err == nil {
		t.Error("b2a_base85 bad alphabet accepted")
	}
	if _, err := a2bBase85Method(nil, pytypes.Tuple{pytypes.Bytes("Xk~0{Zv")},
		pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "alphabet", Value: pytypes.Bytes(base85Alphabet)},
			pytypes.DictItem{Key: "ignorechars", Value: pytypes.Bytes("")},
			pytypes.DictItem{Key: "canonical", Value: pytypes.False},
		)); err != nil {
		t.Errorf("a2b_base85: %v", err)
	}
	if _, err := a2bBase85Method(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("a2b_base85() accepted no args")
	}
	if _, err := a2bBase85Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("alphabet", pytypes.Bytes("ab"))); err == nil {
		t.Error("a2b_base85 bad alphabet accepted")
	}
	if _, err := a2bBase85Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("ignorechars", pytypes.String("x"))); err == nil {
		t.Error("a2b_base85 bad ignorechars accepted")
	}
	if _, err := b2aAscii85Method(nil, pytypes.Tuple{pytypes.Bytes("hello")},
		pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "foldspaces", Value: pytypes.True},
			pytypes.DictItem{Key: "wrapcol", Value: pytypes.Int(4)},
			pytypes.DictItem{Key: "pad", Value: pytypes.False},
			pytypes.DictItem{Key: "adobe", Value: pytypes.True},
		)); err != nil {
		t.Errorf("b2a_ascii85: %v", err)
	}
	if _, err := b2aAscii85Method(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_ascii85() accepted no args")
	}
	if _, err := b2aAscii85Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("wrapcol", pytypes.Int(-1))); err == nil {
		t.Error("b2a_ascii85 negative wrapcol accepted")
	}
	if _, err := a2bAscii85Method(nil, pytypes.Tuple{pytypes.Bytes("BOu!rDZ")},
		pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "foldspaces", Value: pytypes.True},
			pytypes.DictItem{Key: "adobe", Value: pytypes.False},
			pytypes.DictItem{Key: "ignorechars", Value: pytypes.Bytes("\n")},
			pytypes.DictItem{Key: "canonical", Value: pytypes.False},
		)); err != nil {
		t.Errorf("a2b_ascii85: %v", err)
	}
	if _, err := a2bAscii85Method(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("a2b_ascii85() accepted no args")
	}
	if _, err := a2bAscii85Method(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("ignorechars", pytypes.String("x"))); err == nil {
		t.Error("a2b_ascii85 bad ignorechars accepted")
	}
}

// TestUuQpMethods checks the uu and qp method wrappers.
func TestUuQpMethods(t *testing.T) {
	if _, err := b2aUuMethod(nil, pytypes.Tuple{pytypes.Bytes("hello")}, bkw("backtick", pytypes.True)); err != nil {
		t.Errorf("b2a_uu: %v", err)
	}
	if _, err := b2aUuMethod(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_uu() accepted no args")
	}
	if _, err := b2aUuMethod(nil, pytypes.Tuple{pytypes.Bytes("x")}, bkw("backtick", pytypes.Int(1))); err != nil {
		t.Errorf("b2a_uu bool: %v", err)
	}
	if _, err := a2bUuMethod(nil, pytypes.Tuple{pytypes.String("%:&5L;&\\ ")}, pytypes.StringDict{}); err != nil {
		t.Errorf("a2b_uu: %v", err)
	}
	if _, err := a2bUuMethod(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("a2b_uu() accepted no args")
	}
	if _, err := b2aQpMethod(nil, pytypes.Tuple{pytypes.Bytes("a b=")}, pytypes.StringDict{}); err != nil {
		t.Errorf("b2a_qp: %v", err)
	}
	if _, err := b2aQpMethod(nil, pytypes.Tuple{pytypes.Bytes("a b=")},
		pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "quotetabs", Value: pytypes.True},
			pytypes.DictItem{Key: "istext", Value: pytypes.False},
			pytypes.DictItem{Key: "header", Value: pytypes.True},
		)); err != nil {
		t.Errorf("b2a_qp kwargs: %v", err)
	}
	if _, err := b2aQpMethod(nil, pytypes.Tuple{pytypes.Bytes("x"), pytypes.True, pytypes.False, pytypes.True}, pytypes.StringDict{}); err != nil {
		t.Errorf("b2a_qp positional options: %v", err)
	}
	if _, err := b2aQpMethod(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_qp() accepted no args")
	}
	if _, err := a2bQpMethod(nil, pytypes.Tuple{pytypes.Bytes("a=20b")}, pytypes.StringDict{}); err != nil {
		t.Errorf("a2b_qp: %v", err)
	}
	if _, err := a2bQpMethod(nil, pytypes.Tuple{pytypes.Bytes("a_b"), pytypes.True}, pytypes.StringDict{}); err != nil {
		t.Errorf("a2b_qp positional header: %v", err)
	}
	if _, err := a2bQpMethod(nil, pytypes.Tuple{pytypes.Bytes("a_b")}, bkw("header", pytypes.True)); err != nil {
		t.Errorf("a2b_qp header kw: %v", err)
	}
	if _, err := a2bQpMethod(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("a2b_qp() accepted no args")
	}
}

// TestHexMethods checks a2b_hex and b2a_hex method wrappers.
func TestHexMethods(t *testing.T) {
	if _, err := a2bHexMethod(nil, pytypes.Tuple{pytypes.Bytes("6869")}, bkw("ignorechars", pytypes.Bytes(" "))); err != nil {
		t.Errorf("a2b_hex: %v", err)
	}
	if _, err := a2bHexMethod(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("a2b_hex() accepted no args")
	}
	if _, err := a2bHexMethod(nil, pytypes.Tuple{pytypes.Bytes("68")}, bkw("ignorechars", pytypes.String("x"))); err == nil {
		t.Error("a2b_hex bad ignorechars accepted")
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("hello")},
		pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "sep", Value: pytypes.Bytes("-")},
			pytypes.DictItem{Key: "bytes_per_sep", Value: pytypes.Int(2)},
		)); err != nil {
		t.Errorf("b2a_hex kwargs: %v", err)
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("abc"), pytypes.Bytes("-"), pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Errorf("b2a_hex positional: %v", err)
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("abc"), pytypes.String("-")}, pytypes.StringDict{}); err != nil {
		t.Errorf("b2a_hex str sep: %v", err)
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.StringDict{}); err != nil {
		t.Errorf("b2a_hex: %v", err)
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_hex() accepted no args")
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("abc")}, bkw("sep", pytypes.Bytes(""))); err == nil {
		t.Error("b2a_hex empty sep accepted")
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("abc"), pytypes.Bytes("-")}, bkw("sep", pytypes.Bytes("-"))); err == nil {
		t.Error("b2a_hex duplicate sep accepted")
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("abc"), pytypes.Bytes("-"), pytypes.Int(1)}, bkw("bytes_per_sep", pytypes.Int(1))); err == nil {
		t.Error("b2a_hex duplicate bps accepted")
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("abc")}, bkw("bad", pytypes.Int(1))); err == nil {
		t.Error("b2a_hex unknown kw accepted")
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("abc"), pytypes.String("--")}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_hex long str sep accepted")
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("abc"), pytypes.String("é")}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_hex non-ascii sep accepted")
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("abc"), pytypes.None}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_hex None sep accepted")
	}
	if _, err := b2aHexMethod(nil, pytypes.Tuple{pytypes.Bytes("abc"), pytypes.Bytes("-"), pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("b2a_hex bad bps accepted")
	}
}
