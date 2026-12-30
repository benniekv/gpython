// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the Unicode codec error argument validation and formatting.

package pytypes

import (
	"math/big"
	"strings"
	"testing"
)

func TestPrepareUnicodeErrorArgs(t *testing.T) {
	ok := Tuple{String("ascii"), String("aé"), Int(0), Int(2), String("bad")}
	if err := prepareUnicodeError(UnicodeEncodeError, ok); err != nil {
		t.Errorf("valid encode args: %v", err)
	}
	decOK := Tuple{String("ascii"), Bytes("ab"), Int(0), Int(2), String("bad")}
	if err := prepareUnicodeError(UnicodeDecodeError, decOK); err != nil {
		t.Errorf("valid decode args: %v", err)
	}
	trOK := Tuple{String("ab"), Int(0), Int(1), String("bad")}
	if err := prepareUnicodeError(UnicodeTranslateError, trOK); err != nil {
		t.Errorf("valid translate args: %v", err)
	}
	if err := prepareUnicodeError(ValueError, Tuple{String("x")}); err != nil {
		t.Errorf("non-unicode type: %v", err)
	}
	bad := []struct {
		typ  *Type
		args Tuple
		want string
	}{
		{UnicodeEncodeError, Tuple{String("a")}, "exactly 5 arguments"},
		{UnicodeEncodeError, Tuple{Int(1), String("x"), Int(0), Int(1), String("r")}, "must be str"},
		{UnicodeEncodeError, Tuple{String("ascii"), Int(1), Int(0), Int(1), String("r")}, "must be str"},
		{UnicodeEncodeError, Tuple{String("ascii"), String("x"), Int(0), Int(1), Int(9)}, "must be str"},
		{UnicodeEncodeError, Tuple{String("ascii"), String("x"), String("0"), Int(1), String("r")}, "cannot be interpreted as an integer"},
		{UnicodeDecodeError, Tuple{String("a")}, "exactly 5 arguments"},
		{UnicodeDecodeError, Tuple{Int(1), Bytes("x"), Int(0), Int(1), String("r")}, "must be str"},
		{UnicodeDecodeError, Tuple{String("ascii"), String("x"), Int(0), Int(1), String("r")}, "bytes-like object"},
		{UnicodeDecodeError, Tuple{String("ascii"), Bytes("x"), Int(0), Int(1), Int(9)}, "must be str"},
		{UnicodeDecodeError, Tuple{String("ascii"), Bytes("x"), Int(0), String("1"), String("r")}, "cannot be interpreted as an integer"},
		{UnicodeTranslateError, Tuple{String("x")}, "exactly 4 arguments"},
		{UnicodeTranslateError, Tuple{Int(1), Int(0), Int(1), String("r")}, "must be str"},
		{UnicodeTranslateError, Tuple{String("x"), Int(0), Int(1), Int(9)}, "must be str"},
		{UnicodeTranslateError, Tuple{String("x"), String("0"), Int(1), String("r")}, "cannot be interpreted as an integer"},
	}
	for _, tc := range bad {
		err := prepareUnicodeError(tc.typ, tc.args)
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("prepareUnicodeError(%s, %v) = %v, want %q", tc.typ.Name, tc.args, err, tc.want)
		}
	}
	// ExceptionNew applies prepareUnicodeError to Python construction.
	ctx := &hookContext{}
	_ = ctx
	obj, err := UnicodeEncodeError.New(UnicodeEncodeError, Tuple{String("ascii"), String("x"), Int(0), Int(1)}, StringDict{})
	if err == nil || obj != nil {
		t.Errorf("UnicodeEncodeError.New short args = %v, %v", obj, err)
	}
	obj, err = UnicodeEncodeError.New(UnicodeEncodeError, Tuple{String("ascii"), String("x"), Int(0), Int(1), String("r")}, StringDict{})
	if err != nil || obj == nil {
		t.Errorf("UnicodeEncodeError.New valid: %v, %v", obj, err)
	}
}

func TestUnicodeErrorEscapingAndBigInt(t *testing.T) {
	if got := escapeUnicodeErrorRune('A'); got != `\x41` {
		t.Errorf("escapeUnicodeErrorRune(A) = %q", got)
	}
	if got := escapeUnicodeErrorRune(0x20AC); got != `\u20ac` {
		t.Errorf("escapeUnicodeErrorRune(EURO) = %q", got)
	}
	if got := escapeUnicodeErrorRune(0x1F600); got != `\U0001f600` {
		t.Errorf("escapeUnicodeErrorRune(emoji) = %q", got)
	}
	if got := escapeUnicodeErrorRune('\n'); got != `\x0a` {
		t.Errorf("escapeUnicodeErrorRune(newline) = %q", got)
	}
	bigIdx := (*BigInt)(big.NewInt(1))
	if idx, ok := unicodeErrorIndex(bigIdx); !ok || idx != 1 {
		t.Errorf("unicodeErrorIndex(BigInt) = %d, %v", idx, ok)
	}
	// A single-character error whose index points outside the object falls
	// back to the range form.
	outOfRange := NewUnicodeEncodeError("ascii", "x", 5, 6, "bad")
	if got := outOfRange.Error(); !strings.Contains(got, "characters in position 5-5") {
		t.Errorf("out-of-range Error = %q", got)
	}
	badDec := NewUnicodeDecodeError("ascii", Bytes("x"), 5, 6, "bad")
	if got := badDec.Error(); !strings.Contains(got, "bytes in position 5-5") {
		t.Errorf("out-of-range decode Error = %q", got)
	}
	trOut := exceptionNew(UnicodeTranslateError, Tuple{String("x"), Int(5), Int(6), String("bad")})
	if got := trOut.Error(); !strings.Contains(got, "characters in position 5-5") {
		t.Errorf("out-of-range translate Error = %q", got)
	}
}
