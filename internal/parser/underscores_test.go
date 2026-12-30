// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for PEP 515 numeric underscores in the goyacc lexer.
//
// The accepted forms must tokenise to a NUMBER with the CPython 3.15 value,
// the rejected forms must raise a SyntaxError with CPython 3.15's exact
// message, and identifiers containing underscores must be unaffected.
//
// Recorded deviations from CPython 3.15:
//   - `._5` is not a numeric literal in either interpreter: CPython reports
//     "invalid syntax" while the goyacc parser reports "unexpected EOF while
//     parsing" for the same input (the existing EOF parser-error deviation).
//   - A literal without an underscore that is a decimal integer followed by
//     letters (`1234d`, `1abc`) keeps the 3.4 grammar golden error text; the
//     same is true for the legacy leading-zero text of `01`, which is fixed
//     by a later parser error-message phase.
//   - CPython emits a SyntaxWarning when a number is immediately followed by
//     a keyword such as `if` or `and`; gpython has no warnings module yet.

package parser

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// lexOneNumber lexes src in eval mode and returns the single NUMBER value,
// failing when src does not tokenise to exactly one number.
func lexOneNumber(t *testing.T, src string) pytypes.Object {
	t.Helper()
	tokens, err := LexString(src, pytypes.EvalMode)
	if err != nil {
		t.Fatalf("LexString(%q) failed: %v", src, err)
	}
	var values []pytypes.Object
	for _, token := range tokens {
		switch token.token {
		case NUMBER:
			values = append(values, token.value)
		case EVAL_INPUT, NEWLINE, ENDMARKER:
		default:
			t.Fatalf("LexString(%q) produced unexpected token %s", src, tokens.String())
		}
	}
	if len(values) != 1 {
		t.Fatalf("LexString(%q) produced %d NUMBER tokens, want 1: %s", src, len(values), tokens.String())
	}
	return values[0]
}

// sameNumber compares two numeric values directly or by their Python repr,
// which covers BigInt pointers and the struct numeric types alike.
func sameNumber(got, want pytypes.Object) bool {
	if got == want {
		return true
	}
	gotRepr, err := pytypes.ReprAsString(got)
	if err != nil {
		return false
	}
	wantRepr, err := pytypes.ReprAsString(want)
	if err != nil {
		return false
	}
	return gotRepr == wantRepr
}

// TestUnderscoreAcceptedForms checks every PEP 515 accepted form tokenises
// to a NUMBER with the CPython 3.15 value.
func TestUnderscoreAcceptedForms(t *testing.T) {
	bigInt, err := pytypes.IntFromString("1000000000000000000000", 10)
	if err != nil {
		t.Fatalf("IntFromString(big) failed: %v", err)
	}
	accepted := []struct {
		src  string
		want pytypes.Object
	}{
		{"1_000", pytypes.Int(1000)},
		{"1_0", pytypes.Int(10)},
		{"0_0", pytypes.Int(0)},
		{"00_0", pytypes.Int(0)},
		{"1_000_000_000_000_000_000_000", bigInt},
		{"0x_FF", pytypes.Int(255)},
		{"0xFF_FF", pytypes.Int(65535)},
		{"0x_f_f", pytypes.Int(255)},
		{"0X_1", pytypes.Int(1)},
		{"0x1_2", pytypes.Int(18)},
		{"0o_7", pytypes.Int(7)},
		{"0o7_7", pytypes.Int(63)},
		{"0o_7_7", pytypes.Int(63)},
		{"0o1_2", pytypes.Int(10)},
		{"0b_1010", pytypes.Int(10)},
		{"0b1_010", pytypes.Int(10)},
		{"0b_1_0", pytypes.Int(2)},
		{"1_000.5", pytypes.Float(1000.5)},
		{"1_0e1_0", pytypes.Float(1e11)},
		{"1_000.", pytypes.Float(1000)},
		{"1_0.5_5", pytypes.Float(10.55)},
		{"1_0_0.5_5", pytypes.Float(100.55)},
		{".1_5", pytypes.Float(0.15)},
		{"1_0j", pytypes.Complex(complex(0, 10))},
		{"1_0.5_5j", pytypes.Complex(complex(0, 10.55))},
		{"1_0e1_0j", pytypes.Complex(complex(0, 1e11))},
		{"1_0J", pytypes.Complex(complex(0, 10))},
		{"1.5_5j", pytypes.Complex(complex(0, 1.55))},
	}
	for _, test := range accepted {
		got := lexOneNumber(t, test.src)
		if !sameNumber(got, test.want) {
			t.Errorf("LexString(%q) value = %#v, want %#v", test.src, got, test.want)
		}
	}
}

// TestUnderscoreRejectedForms checks malformed numeric literals raise a
// SyntaxError with the CPython 3.15 message.
func TestUnderscoreRejectedForms(t *testing.T) {
	rejected := []struct {
		src string
		msg string
	}{
		{"1_", "invalid decimal literal"},
		{"1__0", "invalid decimal literal"},
		{"1_.5", "invalid decimal literal"},
		{"1._5", "invalid decimal literal"},
		{"1_e5", "invalid decimal literal"},
		{"1e_5", "invalid decimal literal"},
		{"1e+_5", "invalid decimal literal"},
		{"1e1__0", "invalid decimal literal"},
		{"1_0_", "invalid decimal literal"},
		{"1_0__0", "invalid decimal literal"},
		{"1_0.5_", "invalid decimal literal"},
		{"1_0._5", "invalid decimal literal"},
		{".5_", "invalid decimal literal"},
		{"1_j", "invalid decimal literal"},
		{"1_j0", "invalid decimal literal"},
		{"1_j_", "invalid decimal literal"},
		{"1_jj", "invalid decimal literal"},
		{"1.5_j", "invalid decimal literal"},
		{"1._5j", "invalid decimal literal"},
		{"1_0j_", "invalid imaginary literal"},
		{"1_0j0", "invalid imaginary literal"},
		{"1_000abc", "invalid decimal literal"},
		{"1_0abc", "invalid decimal literal"},
		{"0x_", "invalid hexadecimal literal"},
		{"0x1_", "invalid hexadecimal literal"},
		{"0x__1", "invalid hexadecimal literal"},
		{"0x1__2", "invalid hexadecimal literal"},
		{"0x1_2_", "invalid hexadecimal literal"},
		{"0x_1_", "invalid hexadecimal literal"},
		{"0x1_G", "invalid hexadecimal literal"},
		{"0xG", "invalid hexadecimal literal"},
		{"0x1G", "invalid hexadecimal literal"},
		{"0x1j", "invalid hexadecimal literal"},
		{"0o_", "invalid octal literal"},
		{"0o7_", "invalid octal literal"},
		{"0o__7", "invalid octal literal"},
		{"0o_8", "invalid digit '8' in octal literal"},
		{"0o1_8", "invalid digit '8' in octal literal"},
		{"0o1_2_", "invalid octal literal"},
		{"0o8", "invalid digit '8' in octal literal"},
		{"0o1j", "invalid octal literal"},
		{"0b_", "invalid binary literal"},
		{"0b1_", "invalid binary literal"},
		{"0b__1", "invalid binary literal"},
		{"0b_2", "invalid digit '2' in binary literal"},
		{"0b1_2", "invalid digit '2' in binary literal"},
		{"0b1_0_", "invalid binary literal"},
		{"0b2", "invalid digit '2' in binary literal"},
		{"0b1j", "invalid binary literal"},
		{"1.5abc", "invalid decimal literal"},
		{"1e5abc", "invalid decimal literal"},
		{"1jabc", "invalid imaginary literal"},
		{"1e", "invalid decimal literal"},
		{"0_1", "leading zeros in decimal integer literals are not permitted; use an 0o prefix for octal integers"},
		{"01_0", "leading zeros in decimal integer literals are not permitted; use an 0o prefix for octal integers"},
		{"0_01", "leading zeros in decimal integer literals are not permitted; use an 0o prefix for octal integers"},
		{"0_10", "leading zeros in decimal integer literals are not permitted; use an 0o prefix for octal integers"},
	}
	for _, test := range rejected {
		_, err := ParseString(test.src, pytypes.EvalMode)
		if err == nil {
			t.Errorf("ParseString(%q) succeeded, want SyntaxError %q", test.src, test.msg)
			continue
		}
		exc, ok := err.(*pytypes.Exception)
		if !ok {
			t.Errorf("ParseString(%q) error is %T, want *pytypes.Exception", test.src, err)
			continue
		}
		if exc.Type() != pytypes.SyntaxError {
			t.Errorf("ParseString(%q) error type = %v, want SyntaxError", test.src, exc.Type())
			continue
		}
		args, ok := exc.Args.(pytypes.Tuple)
		if !ok || len(args) == 0 {
			t.Errorf("ParseString(%q) exception args = %#v, want a message", test.src, exc.Args)
			continue
		}
		msg, ok := args[0].(pytypes.String)
		if !ok {
			t.Errorf("ParseString(%q) exception message is %T, want pytypes.String", test.src, args[0])
			continue
		}
		if string(msg) != test.msg {
			t.Errorf("ParseString(%q) error = %q, want %q", test.src, string(msg), test.msg)
		}
	}
}

// TestUnderscoreIdentifiersUnaffected checks identifiers containing
// underscores still tokenise as NAME and are not read as numbers.
func TestUnderscoreIdentifiersUnaffected(t *testing.T) {
	for _, src := range []string{"_1", "a_1", "_", "__"} {
		tokens, err := LexString(src, pytypes.EvalMode)
		if err != nil {
			t.Errorf("LexString(%q) failed: %v", src, err)
			continue
		}
		var names []string
		for _, token := range tokens {
			switch token.token {
			case NAME:
				name, ok := token.value.(pytypes.String)
				if !ok {
					t.Errorf("LexString(%q) NAME value is %T, want pytypes.String", src, token.value)
					continue
				}
				names = append(names, string(name))
			case EVAL_INPUT, NEWLINE, ENDMARKER:
			default:
				t.Errorf("LexString(%q) produced unexpected token %s", src, tokens.String())
			}
		}
		if len(names) != 1 || names[0] != src {
			t.Errorf("LexString(%q) names = %q, want [%q]", src, names, src)
		}
	}
}
