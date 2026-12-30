// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

import (
	"math"
	"math/big"
	"strings"
	"testing"
)

// intFloatErrText returns Python's str() of an exception returned by an int or
// float member, or the Go error string if it is not a Python exception.
func intFloatErrText(err error) string {
	var exc *Exception
	switch e := err.(type) {
	case *Exception:
		exc = e
	case ExceptionInfo:
		if v, ok := e.Value.(*Exception); ok {
			exc = v
		}
	}
	if exc == nil {
		return err.Error()
	}
	if msg, err := StrAsString(exc); err == nil {
		return msg
	}
	return exc.Error()
}

// assertIntFloatError checks the exception class and text of an int or float
// member failure against CPython 3.15's type and message.
func assertIntFloatError(t *testing.T, err error, wantType *Type, wantMsg string) {
	t.Helper()
	if err == nil {
		t.Fatalf("got nil error, want %s(%q)", wantType.Name, wantMsg)
	}
	if !IsException(wantType, err) {
		t.Fatalf("got exception %v, want %s", err, wantType.Name)
	}
	if got := intFloatErrText(err); got != wantMsg {
		t.Errorf("exception message = %q, want %q", got, wantMsg)
	}
}

// callMember looks a member up on self the way Python code does and calls it
// with args and kwargs, covering both the registration and the Go function.
// A property has no call step, so its value is returned directly when no
// arguments were passed.
func callMember(t *testing.T, self Object, name string, args Tuple, kwargs StringDict) (Object, error) {
	t.Helper()
	fn, err := GetAttrString(self, name)
	if err != nil {
		t.Fatalf("GetAttrString(%s, %q) failed: %v", DebugRepr(self), name, err)
	}
	if _, callable := fn.(I__call__); !callable && len(args) == 0 && kwargs.IsZero() {
		return fn, nil
	}
	return Call(fn, args, kwargs)
}

// memberText renders a member result for table comparison: strings without
// quotes, everything else through Repr.
func memberText(t *testing.T, obj Object) string {
	t.Helper()
	if s, ok := obj.(String); ok {
		return string(s)
	}
	text, err := ReprAsString(obj)
	if err != nil {
		t.Fatalf("ReprAsString(%v) failed: %v", obj, err)
	}
	return text
}

// intMemberNames is CPython 3.15.3's dir(int) without the dunder names and
// without the names contributed by int's bases. It is a hard-coded oracle
// because gpython has no dir() builtin yet.
var intMemberNames = []string{
	"as_integer_ratio", "bit_count", "bit_length", "conjugate", "denominator",
	"from_bytes", "imag", "is_integer", "numerator", "real", "to_bytes",
}

// floatMemberNames is CPython 3.15.3's dir(float) without the dunder names:
// the 7 members of phase 7 plus the pre-existing is_integer.
var floatMemberNames = []string{
	"as_integer_ratio", "conjugate", "from_number", "fromhex", "hex", "imag",
	"is_integer", "real",
}

// publicDictNames returns the non-dunder keys of a type dictionary in
// insertion order.
func publicDictNames(t *Type) []string {
	var names []string
	for _, item := range t.Dict.Items() {
		if !strings.HasPrefix(item.Key, "__") {
			names = append(names, item.Key)
		}
	}
	return names
}

// TestIntFloatMemberSurface checks that IntType exposes exactly the 11 public
// names CPython 3.15's dir(int) adds and FloatType exactly the 8 public names
// of dir(float), so dir(int) and dir(float) minus gpython's are empty; that
// the same int surface is registered on BigIntType and BoolType; and that
// TypeType carries the __name__, __qualname__ and __doc__ properties.
func TestIntFloatMemberSurface(t *testing.T) {
	for _, name := range intMemberNames {
		if _, ok := IntType.Dict.Get(name); !ok {
			t.Errorf("int.%s is missing from IntType.Dict", name)
		}
	}
	gotInt := publicDictNames(IntType)
	if len(gotInt) != len(intMemberNames) {
		t.Errorf("IntType public names = %v, want exactly %v", gotInt, intMemberNames)
	}

	for _, name := range floatMemberNames {
		if _, ok := FloatType.Dict.Get(name); !ok {
			t.Errorf("float.%s is missing from FloatType.Dict", name)
		}
	}
	gotFloat := publicDictNames(FloatType)
	if len(gotFloat) != len(floatMemberNames) {
		t.Errorf("FloatType public names = %v, want exactly %v", gotFloat, floatMemberNames)
	}

	// BigIntType and BoolType carry the int surface directly because gpython
	// has no bool-to-int base relationship and BigIntType is not IntType.
	for _, typ := range []*Type{BigIntType, BoolType} {
		for _, name := range intMemberNames {
			if _, ok := typ.Dict.Get(name); !ok {
				t.Errorf("%s.%s is missing from %s.Dict", typ.Name, name, typ.Name)
			}
		}
	}

	for _, name := range []string{"__name__", "__qualname__", "__doc__"} {
		if _, ok := TypeType.Dict.Get(name); !ok {
			t.Errorf("type.%s is missing from TypeType.Dict", name)
		}
	}
}

// TestIntMemberResults checks the results and return types of the 11 int
// members against python3.15's answers, through the Python attribute path.
func TestIntMemberResults(t *testing.T) {
	big70 := (*BigInt)(new(big.Int).Lsh(big.NewInt(1), 70))
	negBig70 := (*BigInt)(new(big.Int).Neg(new(big.Int).Lsh(big.NewInt(1), 70)))
	cases := []struct {
		name   string
		self   Object
		member string
		args   Tuple
		kwargs StringDict
		want   string
	}{
		{name: "ratio-pos", self: Int(5), member: "as_integer_ratio", want: "(5, 1)"},
		{name: "ratio-neg", self: Int(-5), member: "as_integer_ratio", want: "(-5, 1)"},
		{name: "ratio-zero", self: Int(0), member: "as_integer_ratio", want: "(0, 1)"},
		{name: "ratio-bool", self: True, member: "as_integer_ratio", want: "(1, 1)"},
		{name: "ratio-big", self: big70, member: "as_integer_ratio", want: "(1180591620717411303424, 1)"},

		{name: "bitcount-7", self: Int(7), member: "bit_count", want: "3"},
		{name: "bitcount-zero", self: Int(0), member: "bit_count", want: "0"},
		{name: "bitcount-neg", self: Int(-7), member: "bit_count", want: "3"},
		{name: "bitcount-bool", self: True, member: "bit_count", want: "1"},
		{name: "bitcount-big", self: big70, member: "bit_count", want: "1"},
		{name: "bitcount-negbig", self: negBig70, member: "bit_count", want: "1"},

		{name: "bitlen-zero", self: Int(0), member: "bit_length", want: "0"},
		{name: "bitlen-one", self: Int(1), member: "bit_length", want: "1"},
		{name: "bitlen-neg", self: Int(-1), member: "bit_length", want: "1"},
		{name: "bitlen-255", self: Int(255), member: "bit_length", want: "8"},
		{name: "bitlen-256", self: Int(256), member: "bit_length", want: "9"},
		{name: "bitlen-neg256", self: Int(-256), member: "bit_length", want: "9"},
		{name: "bitlen-big", self: big70, member: "bit_length", want: "71"},
		{name: "bitlen-negbig", self: negBig70, member: "bit_length", want: "71"},
		{name: "bitlen-bool", self: True, member: "bit_length", want: "1"},

		{name: "conjugate-pos", self: Int(5), member: "conjugate", want: "5"},
		{name: "conjugate-neg", self: Int(-5), member: "conjugate", want: "-5"},
		{name: "conjugate-zero", self: Int(0), member: "conjugate", want: "0"},
		{name: "conjugate-big", self: big70, member: "conjugate", want: "1180591620717411303424"},
		{name: "conjugate-bool", self: True, member: "conjugate", want: "1"},

		{name: "is-integer", self: Int(5), member: "is_integer", want: "True"},
		{name: "is-integer-bool", self: False, member: "is_integer", want: "True"},

		{name: "numerator", self: Int(-5), member: "numerator", want: "-5"},
		{name: "denominator", self: Int(5), member: "denominator", want: "1"},
		{name: "real", self: big70, member: "real", want: "1180591620717411303424"},
		{name: "imag", self: Int(5), member: "imag", want: "0"},
		{name: "real-bool", self: True, member: "real", want: "1"},

		{name: "to-bytes-default", self: Int(5), member: "to_bytes", want: "b'\\x05'"},
		{name: "to-bytes-len", self: Int(5), member: "to_bytes", args: Tuple{Int(2)}, want: "b'\\x00\\x05'"},
		{name: "to-bytes-little", self: Int(5), member: "to_bytes", args: Tuple{Int(2), String("little")}, want: "b'\\x05\\x00'"},
		{name: "to-bytes-kw-length", self: Int(5), member: "to_bytes", kwargs: NewStringDictFromItems(DictItem{Key: "length", Value: Int(2)}), want: "b'\\x00\\x05'"},
		{name: "to-bytes-kw-byteorder", self: Int(5), member: "to_bytes", kwargs: NewStringDictFromItems(DictItem{Key: "byteorder", Value: String("little")}), want: "b'\\x05'"},
		{name: "to-bytes-signed-neg", self: Int(-5), member: "to_bytes", args: Tuple{Int(2), String("big")}, kwargs: NewStringDictFromItems(DictItem{Key: "signed", Value: True}), want: "b'\\xff\\xfb'"},
		{name: "to-bytes-signed-neg-little", self: Int(-5), member: "to_bytes", args: Tuple{Int(2), String("little")}, kwargs: NewStringDictFromItems(DictItem{Key: "signed", Value: True}), want: "b'\\xfb\\xff'"},
		{name: "to-bytes-zero-len0", self: Int(0), member: "to_bytes", args: Tuple{Int(0)}, want: "b''"},
		{name: "to-bytes-big", self: big70, member: "to_bytes", args: Tuple{Int(10), String("big")}, want: "b'\\x00@\\x00\\x00\\x00\\x00\\x00\\x00\\x00\\x00'"},
		{name: "to-bytes-signed-min", self: Int(-128), member: "to_bytes", args: Tuple{Int(1)}, kwargs: NewStringDictFromItems(DictItem{Key: "signed", Value: True}), want: "b'\\x80'"},
		{name: "to-bytes-bool", self: True, member: "to_bytes", want: "b'\\x01'"},
		{name: "to-bytes-signed-truthy", self: Int(-5), member: "to_bytes", args: Tuple{Int(2)}, kwargs: NewStringDictFromItems(DictItem{Key: "signed", Value: Int(1)}), want: "b'\\xff\\xfb'"},

		{name: "from-bytes-default", self: IntType, member: "from_bytes", args: Tuple{Bytes("\x00\x05")}, want: "5"},
		{name: "from-bytes-big", self: IntType, member: "from_bytes", args: Tuple{Bytes("\x00\x05"), String("big")}, want: "5"},
		{name: "from-bytes-little", self: IntType, member: "from_bytes", args: Tuple{Bytes("\x05\x00"), String("little")}, want: "5"},
		{name: "from-bytes-empty", self: IntType, member: "from_bytes", args: Tuple{Bytes("")}, want: "0"},
		{name: "from-bytes-signed-neg", self: IntType, member: "from_bytes", args: Tuple{Bytes("\xff\xfb"), String("big")}, kwargs: NewStringDictFromItems(DictItem{Key: "signed", Value: True}), want: "-5"},
		{name: "from-bytes-signed-little", self: IntType, member: "from_bytes", args: Tuple{Bytes("\xfb\xff"), String("little")}, kwargs: NewStringDictFromItems(DictItem{Key: "signed", Value: True}), want: "-5"},
		{name: "from-bytes-signed-pos", self: IntType, member: "from_bytes", args: Tuple{Bytes("\x01"), String("big")}, kwargs: NewStringDictFromItems(DictItem{Key: "signed", Value: True}), want: "1"},
		{name: "from-bytes-tuple", self: IntType, member: "from_bytes", args: Tuple{Tuple{Int(1), Int(2)}, String("big")}, want: "258"},
		{name: "from-bytes-list", self: IntType, member: "from_bytes", args: Tuple{NewListFromItems([]Object{Int(1), Int(2)}), String("big")}, want: "258"},
		{name: "from-bytes-kw", self: IntType, member: "from_bytes", kwargs: NewStringDictFromItems(DictItem{Key: "bytes", Value: Bytes("\x05")}, DictItem{Key: "byteorder", Value: String("little")}), want: "5"},
		{name: "from-bytes-instance", self: Int(5), member: "from_bytes", args: Tuple{Bytes("\x05"), String("big")}, want: "5"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := callMember(t, tc.self, tc.member, tc.args, tc.kwargs)
			if err != nil {
				t.Fatalf("%s failed: %v", tc.member, err)
			}
			if text := memberText(t, got); text != tc.want {
				t.Errorf("%s = %s, want %s", tc.member, text, tc.want)
			}
		})
	}
}

// TestIntMemberErrors checks the exception classes and messages of the int
// members against CPython 3.15's wording, including the to_bytes() and
// from_bytes() argument-clinic messages and the documented MemoryError guard.
func TestIntMemberErrors(t *testing.T) {
	signedKw := func() StringDict {
		return NewStringDictFromItems(DictItem{Key: "signed", Value: True})
	}
	lengthKw := func() StringDict {
		return NewStringDictFromItems(DictItem{Key: "length", Value: Int(2)})
	}
	cases := []struct {
		name string
		run  func() (Object, error)
		typ  *Type
		msg  string
	}{
		{
			name: "conjugate-arg",
			run:  func() (Object, error) { return intConjugate(Int(5), Tuple{Int(1)}, StringDict{}) },
			typ:  TypeError, msg: "int.conjugate() takes no arguments (1 given)",
		},
		{
			name: "conjugate-kw",
			run: func() (Object, error) {
				return intConjugate(Int(5), Tuple{}, NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)}))
			},
			typ: TypeError, msg: "int.conjugate() takes no keyword arguments",
		},
		{
			name: "bit-count-arg",
			run:  func() (Object, error) { return intBitCount(Int(5), Tuple{Int(1)}, StringDict{}) },
			typ:  TypeError, msg: "int.bit_count() takes no arguments (1 given)",
		},
		{
			name: "wrong-receiver",
			run:  func() (Object, error) { return intBitCount(String("x"), Tuple{}, StringDict{}) },
			typ:  TypeError, msg: "descriptor 'bit_count' for 'int' objects doesn't apply to a 'str' object",
		},
		{
			name: "to-bytes-neg",
			run:  func() (Object, error) { return intToBytes(Int(-5), Tuple{Int(3)}, StringDict{}) },
			typ:  OverflowError, msg: "can't convert negative int to unsigned",
		},
		{
			name: "to-bytes-too-big",
			run:  func() (Object, error) { return intToBytes(Int(300), Tuple{Int(1)}, StringDict{}) },
			typ:  OverflowError, msg: "int too big to convert",
		},
		{
			name: "to-bytes-signed-too-big",
			run:  func() (Object, error) { return intToBytes(Int(128), Tuple{Int(1)}, signedKw()) },
			typ:  OverflowError, msg: "int too big to convert",
		},
		{
			name: "to-bytes-signed-neg-too-small",
			run:  func() (Object, error) { return intToBytes(Int(-129), Tuple{Int(1)}, signedKw()) },
			typ:  OverflowError, msg: "int too big to convert",
		},
		{
			name: "to-bytes-len0-nonzero",
			run:  func() (Object, error) { return intToBytes(Int(1), Tuple{Int(0)}, StringDict{}) },
			typ:  OverflowError, msg: "int too big to convert",
		},
		{
			name: "to-bytes-bad-byteorder",
			run:  func() (Object, error) { return intToBytes(Int(5), Tuple{Int(1), String("middle")}, StringDict{}) },
			typ:  ValueError, msg: "byteorder must be either 'little' or 'big'",
		},
		{
			name: "to-bytes-byteorder-type",
			run:  func() (Object, error) { return intToBytes(Int(5), Tuple{Int(1), Int(5)}, StringDict{}) },
			typ:  TypeError, msg: "to_bytes() argument 'byteorder' must be str, not int",
		},
		{
			name: "to-bytes-neg-length",
			run:  func() (Object, error) { return intToBytes(Int(5), Tuple{Int(-1)}, StringDict{}) },
			typ:  ValueError, msg: "length cannot be negative",
		},
		{
			name: "to-bytes-length-type",
			run:  func() (Object, error) { return intToBytes(Int(5), Tuple{String("x")}, StringDict{}) },
			typ:  TypeError, msg: "'str' object cannot be interpreted as an integer",
		},
		{
			name: "to-bytes-length-ssize",
			run: func() (Object, error) {
				huge := (*BigInt)(new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil))
				return intToBytes(Int(5), Tuple{huge}, StringDict{})
			},
			typ: OverflowError, msg: "Python int too large to convert to C ssize_t",
		},
		{
			name: "to-bytes-unknown-kw",
			run: func() (Object, error) {
				return intToBytes(Int(5), Tuple{}, NewStringDictFromItems(DictItem{Key: "foo", Value: Int(2)}))
			},
			typ: TypeError, msg: "to_bytes() got an unexpected keyword argument 'foo'",
		},
		{
			name: "to-bytes-dup-length",
			run:  func() (Object, error) { return intToBytes(Int(5), Tuple{Int(1)}, lengthKw()) },
			typ:  TypeError, msg: "argument for to_bytes() given by name ('length') and position (1)",
		},
		{
			name: "to-bytes-3-positional",
			run:  func() (Object, error) { return intToBytes(Int(5), Tuple{Int(1), String("big"), False}, StringDict{}) },
			typ:  TypeError, msg: "to_bytes() takes at most 2 positional arguments (3 given)",
		},
		{
			name: "to-bytes-4-positional",
			run: func() (Object, error) {
				return intToBytes(Int(5), Tuple{Int(1), String("big"), False, Int(1)}, StringDict{})
			},
			typ: TypeError, msg: "to_bytes() takes at most 3 arguments (4 given)",
		},
		{
			name: "to-bytes-oversized-length",
			run:  func() (Object, error) { return intToBytes(Int(5), Tuple{Int(1 << 27)}, StringDict{}) },
			typ:  MemoryError, msg: "out of memory",
		},
		{
			name: "from-bytes-missing",
			run:  func() (Object, error) { return intFromBytes(IntType, Tuple{}, StringDict{}) },
			typ:  TypeError, msg: "from_bytes() missing required argument 'bytes' (pos 1)",
		},
		{
			name: "from-bytes-str",
			run:  func() (Object, error) { return intFromBytes(IntType, Tuple{String("x"), String("big")}, StringDict{}) },
			typ:  TypeError, msg: "cannot convert 'str' object to bytes",
		},
		{
			name: "from-bytes-int",
			run:  func() (Object, error) { return intFromBytes(IntType, Tuple{Int(5), String("big")}, StringDict{}) },
			typ:  TypeError, msg: "cannot convert 'int' object to bytes",
		},
		{
			name: "from-bytes-bad-byteorder",
			run: func() (Object, error) {
				return intFromBytes(IntType, Tuple{Bytes("x"), String("middle")}, StringDict{})
			},
			typ: ValueError, msg: "byteorder must be either 'little' or 'big'",
		},
		{
			name: "from-bytes-byteorder-type",
			run:  func() (Object, error) { return intFromBytes(IntType, Tuple{Bytes("x"), Int(5)}, StringDict{}) },
			typ:  TypeError, msg: "from_bytes() argument 'byteorder' must be str, not int",
		},
		{
			name: "from-bytes-list-range",
			run: func() (Object, error) {
				return intFromBytes(IntType, Tuple{NewListFromItems([]Object{Int(256)}), String("big")}, StringDict{})
			},
			typ: ValueError, msg: "bytes must be in range(0, 256)",
		},
		{
			name: "from-bytes-list-item-type",
			run: func() (Object, error) {
				return intFromBytes(IntType, Tuple{NewListFromItems([]Object{String("a")}), String("big")}, StringDict{})
			},
			typ: TypeError, msg: "'str' object cannot be interpreted as an integer",
		},
		{
			name: "from-bytes-unknown-kw",
			run: func() (Object, error) {
				return intFromBytes(IntType, Tuple{Bytes("x")}, NewStringDictFromItems(DictItem{Key: "foo", Value: Int(1)}))
			},
			typ: TypeError, msg: "from_bytes() got an unexpected keyword argument 'foo'",
		},
		{
			name: "from-bytes-3-positional",
			run: func() (Object, error) {
				return intFromBytes(IntType, Tuple{Bytes("x"), String("big"), False}, StringDict{})
			},
			typ: TypeError, msg: "from_bytes() takes at most 2 positional arguments (3 given)",
		},
		{
			name: "from-bytes-4-positional",
			run: func() (Object, error) {
				return intFromBytes(IntType, Tuple{Bytes("x"), String("big"), False, Int(1)}, StringDict{})
			},
			typ: TypeError, msg: "from_bytes() takes at most 3 arguments (4 given)",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.run()
			assertIntFloatError(t, err, tc.typ, tc.msg)
		})
	}
}

// TestIntReadOnlyProperties checks that the int properties are read-only
// through the Python attribute path and report CPython 3.15's message.
func TestIntReadOnlyProperties(t *testing.T) {
	for _, name := range []string{"real", "imag", "numerator", "denominator"} {
		t.Run(name, func(t *testing.T) {
			_, err := SetAttrString(Int(5), name, Int(6))
			assertIntFloatError(t, err, AttributeError,
				"attribute '"+name+"' of 'int' objects is not writable")
			_, err = SetAttrString(True, name, Int(6))
			assertIntFloatError(t, err, AttributeError,
				"attribute '"+name+"' of 'int' objects is not writable")
		})
	}
}

// TestFloatMemberResults checks the results and return formats of the 7 float
// members against python3.15's answers.
func TestFloatMemberResults(t *testing.T) {
	negZero := Float(math.Copysign(0, -1))
	smallest := Float(math.SmallestNonzeroFloat64)
	cases := []struct {
		name   string
		self   Object
		member string
		args   Tuple
		kwargs StringDict
		want   string
	}{
		{name: "ratio-half", self: Float(0.5), member: "as_integer_ratio", want: "(1, 2)"},
		{name: "ratio-zero", self: Float(0), member: "as_integer_ratio", want: "(0, 1)"},
		{name: "ratio-neg-zero", self: negZero, member: "as_integer_ratio", want: "(0, 1)"},
		{name: "ratio-three", self: Float(3), member: "as_integer_ratio", want: "(3, 1)"},
		{name: "ratio-neg-three", self: Float(-3), member: "as_integer_ratio", want: "(-3, 1)"},
		{name: "ratio-one-half", self: Float(1.5), member: "as_integer_ratio", want: "(3, 2)"},
		{name: "ratio-tenth", self: Float(0.1), member: "as_integer_ratio", want: "(3602879701896397, 36028797018963968)"},
		{name: "ratio-subnormal", self: smallest, member: "as_integer_ratio",
			want: "(1, 202402253307310618352495346718917307049556649764142118356901358027430339567995346891960383701437124495187077864316811911389808737385793476867013399940738509921517424276566361364466907742093216341239767678472745068562007483424692698618103355649159556340810056512358769552333414615230502532186327508646006263307707741093494784)"},

		{name: "conjugate", self: Float(1.5), member: "conjugate", want: "1.5"},
		{name: "real", self: Float(1.5), member: "real", want: "1.5"},
		{name: "imag", self: Float(1.5), member: "imag", want: "0.0"},
		{name: "hex-one-half", self: Float(1.5), member: "hex", want: "0x1.8000000000000p+0"},
		{name: "hex-zero", self: Float(0), member: "hex", want: "0x0.0p+0"},
		{name: "hex-neg-zero", self: negZero, member: "hex", want: "-0x0.0p+0"},
		{name: "hex-one", self: Float(1), member: "hex", want: "0x1.0000000000000p+0"},
		{name: "hex-neg-one", self: Float(-1), member: "hex", want: "-0x1.0000000000000p+0"},
		{name: "hex-half", self: Float(0.5), member: "hex", want: "0x1.0000000000000p-1"},
		{name: "hex-tenth", self: Float(0.1), member: "hex", want: "0x1.999999999999ap-4"},
		{name: "hex-255", self: Float(255), member: "hex", want: "0x1.fe00000000000p+7"},
		{name: "hex-subnormal", self: smallest, member: "hex", want: "0x0.0000000000001p-1022"},
		{name: "hex-min-normal", self: Float(math.SmallestNonzeroFloat64 * (1 << 52)), member: "hex", want: "0x1.0000000000000p-1022"},
		{name: "hex-inf", self: Float(math.Inf(1)), member: "hex", want: "inf"},
		{name: "hex-neg-inf", self: Float(math.Inf(-1)), member: "hex", want: "-inf"},
		{name: "hex-nan", self: Float(math.NaN()), member: "hex", want: "nan"},

		{name: "fromhex", self: FloatType, member: "fromhex", args: Tuple{String("0x1.8p+0")}, want: "1.5"},
		{name: "fromhex-no-prefix", self: FloatType, member: "fromhex", args: Tuple{String("1.8p+1")}, want: "3.0"},
		{name: "fromhex-no-exponent", self: FloatType, member: "fromhex", args: Tuple{String("0.5")}, want: "0.3125"},
		{name: "fromhex-spaces", self: FloatType, member: "fromhex", args: Tuple{String(" 0x1.8p+0 ")}, want: "1.5"},
		{name: "fromhex-neg", self: FloatType, member: "fromhex", args: Tuple{String("-0x1.8p+0")}, want: "-1.5"},
		{name: "fromhex-point-only", self: FloatType, member: "fromhex", args: Tuple{String("0x.8p0")}, want: "0.5"},
		{name: "fromhex-upper", self: FloatType, member: "fromhex", args: Tuple{String("0X1.8P+0")}, want: "1.5"},
		{name: "fromhex-hex-letters", self: FloatType, member: "fromhex", args: Tuple{String("1e5")}, want: "485.0"},
		{name: "fromhex-round-even", self: FloatType, member: "fromhex", args: Tuple{String("0x1.00000000000008p0")}, want: "1.0"},
		{name: "fromhex-round-up", self: FloatType, member: "fromhex", args: Tuple{String("0x1.00000000000018p0")}, want: "1.0000000000000004"},

		{name: "from-number-int", self: FloatType, member: "from_number", args: Tuple{Int(3)}, want: "3.0"},
		{name: "from-number-float", self: FloatType, member: "from_number", args: Tuple{Float(3.5)}, want: "3.5"},
		{name: "from-number-bool", self: FloatType, member: "from_number", args: Tuple{True}, want: "1.0"},
		{name: "from-number-big", self: FloatType, member: "from_number",
			args: Tuple{(*BigInt)(new(big.Int).Lsh(big.NewInt(1), 100))}, want: "1.2676506002282294e+30"},
		{name: "from-number-instance", self: Float(1), member: "from_number", args: Tuple{Int(3)}, want: "3.0"},
		{name: "from-number-go-float", self: FloatType, member: "from_number", args: Tuple{intFloatTestFloat{Float(2.5)}}, want: "2.5"},
		{name: "from-number-go-index", self: FloatType, member: "from_number", args: Tuple{intFloatTestIndex{7}}, want: "7.0"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := callMember(t, tc.self, tc.member, tc.args, tc.kwargs)
			if err != nil {
				t.Fatalf("%s failed: %v", tc.member, err)
			}
			if text := memberText(t, got); text != tc.want {
				t.Errorf("%s = %s, want %s", tc.member, text, tc.want)
			}
		})
	}

	// An underflowed hexadecimal literal keeps its sign, and "inf" parses to
	// an infinity; the checks look at the IEEE bits because gpython's float
	// repr loses the sign of -0.0 and prints "+Inf" (a pre-existing deviation
	// outside phase 7).
	under, err := floatFromHex(FloatType, Tuple{String("-0x1p-1075")}, StringDict{})
	if err != nil {
		t.Fatalf("fromhex underflow failed: %v", err)
	}
	if f, ok := under.(Float); !ok || !math.Signbit(float64(f)) || float64(f) != 0 {
		t.Errorf("fromhex(-0x1p-1075) = %v, want negative zero", under)
	}
	inf, err := floatFromHex(FloatType, Tuple{String("inf")}, StringDict{})
	if err != nil {
		t.Fatalf("fromhex inf failed: %v", err)
	}
	if f, ok := inf.(Float); !ok || !math.IsInf(float64(f), 1) {
		t.Errorf("fromhex(inf) = %v, want +inf", inf)
	}
	negInf, err := floatFromHex(FloatType, Tuple{String("-infinity")}, StringDict{})
	if err != nil {
		t.Fatalf("fromhex -infinity failed: %v", err)
	}
	if f, ok := negInf.(Float); !ok || !math.IsInf(float64(f), -1) {
		t.Errorf("fromhex(-infinity) = %v, want -inf", negInf)
	}
	nan, err := floatFromHex(FloatType, Tuple{String("NaN")}, StringDict{})
	if err != nil {
		t.Fatalf("fromhex NaN failed: %v", err)
	}
	if f, ok := nan.(Float); !ok || !math.IsNaN(float64(f)) {
		t.Errorf("fromhex(NaN) = %v, want NaN", nan)
	}
}

// intFloatTestFloat is a minimal object with a Go __float__ method, used to
// exercise the I__float__ branch of float.from_number.
type intFloatTestFloat struct {
	result Object
}

func (o intFloatTestFloat) Type() *Type                 { return ObjectType }
func (o intFloatTestFloat) M__float__() (Object, error) { return o.result, nil }

// intFloatTestIndex is a minimal object with a Go __index__ method, used to
// exercise the I__index__ branch of float.from_number.
type intFloatTestIndex struct {
	result Int
}

func (o intFloatTestIndex) Type() *Type              { return ObjectType }
func (o intFloatTestIndex) M__index__() (Int, error) { return o.result, nil }

// TestFloatMemberErrors checks the exception classes and messages of the
// float members against CPython 3.15's wording.
func TestFloatMemberErrors(t *testing.T) {
	kwFoo := func() StringDict {
		return NewStringDictFromItems(DictItem{Key: "foo", Value: Int(1)})
	}
	cases := []struct {
		name string
		run  func() (Object, error)
		typ  *Type
		msg  string
	}{
		{
			name: "ratio-inf",
			run:  func() (Object, error) { return floatAsIntegerRatio(Float(math.Inf(1)), Tuple{}, StringDict{}) },
			typ:  OverflowError, msg: "cannot convert Infinity to integer ratio",
		},
		{
			name: "ratio-neg-inf",
			run:  func() (Object, error) { return floatAsIntegerRatio(Float(math.Inf(-1)), Tuple{}, StringDict{}) },
			typ:  OverflowError, msg: "cannot convert Infinity to integer ratio",
		},
		{
			name: "ratio-nan",
			run:  func() (Object, error) { return floatAsIntegerRatio(Float(math.NaN()), Tuple{}, StringDict{}) },
			typ:  ValueError, msg: "cannot convert NaN to integer ratio",
		},
		{
			name: "ratio-arg",
			run:  func() (Object, error) { return floatAsIntegerRatio(Float(1.5), Tuple{Int(1)}, StringDict{}) },
			typ:  TypeError, msg: "float.as_integer_ratio() takes no arguments (1 given)",
		},
		{
			name: "conjugate-kw",
			run:  func() (Object, error) { return floatConjugate(Float(1.5), Tuple{}, kwFoo()) },
			typ:  TypeError, msg: "float.conjugate() takes no keyword arguments",
		},
		{
			name: "hex-arg",
			run:  func() (Object, error) { return floatHex(Float(1.5), Tuple{Int(1)}, StringDict{}) },
			typ:  TypeError, msg: "float.hex() takes no arguments (1 given)",
		},
		{
			name: "hex-wrong-receiver",
			run:  func() (Object, error) { return floatHex(String("x"), Tuple{}, StringDict{}) },
			typ:  TypeError, msg: "descriptor 'hex' for 'float' objects doesn't apply to a 'str' object",
		},
		{
			name: "fromhex-invalid",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{String("")}, StringDict{}) },
			typ:  ValueError, msg: "invalid hexadecimal floating-point string",
		},
		{
			name: "fromhex-sign-only",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{String("-")}, StringDict{}) },
			typ:  ValueError, msg: "invalid hexadecimal floating-point string",
		},
		{
			name: "fromhex-prefix-only",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{String("0x")}, StringDict{}) },
			typ:  ValueError, msg: "invalid hexadecimal floating-point string",
		},
		{
			name: "fromhex-underscore",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{String("0x1_0p0")}, StringDict{}) },
			typ:  ValueError, msg: "invalid hexadecimal floating-point string",
		},
		{
			name: "fromhex-no-digits",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{String("p0")}, StringDict{}) },
			typ:  ValueError, msg: "invalid hexadecimal floating-point string",
		},
		{
			name: "fromhex-no-exponent-digits",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{String("0x1p+")}, StringDict{}) },
			typ:  ValueError, msg: "invalid hexadecimal floating-point string",
		},
		{
			name: "fromhex-trailing-junk",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{String("0x1.8p0x")}, StringDict{}) },
			typ:  ValueError, msg: "invalid hexadecimal floating-point string",
		},
		{
			name: "fromhex-overflow",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{String("0x1p1024")}, StringDict{}) },
			typ:  OverflowError, msg: "hexadecimal value too large to represent as a float",
		},
		{
			name: "fromhex-overflow-round",
			run: func() (Object, error) {
				return floatFromHex(FloatType, Tuple{String("0x1.fffffffffffff8p1023")}, StringDict{})
			},
			typ: OverflowError, msg: "hexadecimal value too large to represent as a float",
		},
		{
			name: "fromhex-type",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{Int(5)}, StringDict{}) },
			typ:  TypeError, msg: "bad argument type for built-in operation",
		},
		{
			name: "fromhex-no-args",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{}, StringDict{}) },
			typ:  TypeError, msg: "float.fromhex() takes exactly one argument (0 given)",
		},
		{
			name: "fromhex-two-args",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{String("1"), String("2")}, StringDict{}) },
			typ:  TypeError, msg: "float.fromhex() takes exactly one argument (2 given)",
		},
		{
			name: "fromhex-kw",
			run:  func() (Object, error) { return floatFromHex(FloatType, Tuple{String("0x1p0")}, kwFoo()) },
			typ:  TypeError, msg: "float.fromhex() takes no keyword arguments",
		},
		{
			name: "from-number-str",
			run:  func() (Object, error) { return floatFromNumber(FloatType, Tuple{String("1.5")}, StringDict{}) },
			typ:  TypeError, msg: "must be real number, not str",
		},
		{
			name: "from-number-none",
			run:  func() (Object, error) { return floatFromNumber(FloatType, Tuple{None}, StringDict{}) },
			typ:  TypeError, msg: "must be real number, not NoneType",
		},
		{
			name: "from-number-overflow",
			run: func() (Object, error) {
				huge := (*BigInt)(new(big.Int).Exp(big.NewInt(10), big.NewInt(400), nil))
				return floatFromNumber(FloatType, Tuple{huge}, StringDict{})
			},
			typ: OverflowError, msg: "int too large to convert to float",
		},
		{
			name: "from-number-bad-float",
			run: func() (Object, error) {
				return floatFromNumber(FloatType, Tuple{intFloatTestFloat{Int(1)}}, StringDict{})
			},
			typ: TypeError, msg: "object.__float__() must return a float, not int",
		},
		{
			name: "from-number-no-args",
			run:  func() (Object, error) { return floatFromNumber(FloatType, Tuple{}, StringDict{}) },
			typ:  TypeError, msg: "float.from_number() takes exactly one argument (0 given)",
		},
		{
			name: "from-number-two-args",
			run:  func() (Object, error) { return floatFromNumber(FloatType, Tuple{Int(1), Int(2)}, StringDict{}) },
			typ:  TypeError, msg: "float.from_number() takes exactly one argument (2 given)",
		},
		{
			name: "from-number-kw",
			run:  func() (Object, error) { return floatFromNumber(FloatType, Tuple{Int(3)}, kwFoo()) },
			typ:  TypeError, msg: "float.from_number() takes no keyword arguments",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := tc.run()
			assertIntFloatError(t, err, tc.typ, tc.msg)
		})
	}
}

// TestFloatReadOnlyProperties checks that the float real and imag properties
// are read-only with CPython 3.15's message.
func TestFloatReadOnlyProperties(t *testing.T) {
	for _, name := range []string{"real", "imag"} {
		t.Run(name, func(t *testing.T) {
			_, err := SetAttrString(Float(1.5), name, Float(2))
			assertIntFloatError(t, err, AttributeError,
				"attribute '"+name+"' of 'float' objects is not writable")
		})
	}
}

// TestTypeAttributeProperties checks the __name__, __qualname__ and __doc__
// properties added to TypeType: the builtin types report their names and docs,
// an exception instance reports its class name (the failure that motivated the
// fix), the builtin types reject assignment, and a heap type stays mutable.
func TestTypeAttributeProperties(t *testing.T) {
	cases := []struct {
		name   string
		typ    *Type
		want   string
		qual   string
		hasDoc bool
	}{
		{name: "int", typ: IntType, want: "int", qual: "int", hasDoc: true},
		{name: "float", typ: FloatType, want: "float", qual: "float", hasDoc: true},
		{name: "type", typ: TypeType, want: "type", qual: "type", hasDoc: true},
		{name: "object", typ: ObjectType, want: "object", qual: "object", hasDoc: true},
		{name: "exception", typ: AttributeError, want: "AttributeError", qual: "AttributeError", hasDoc: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			name, err := GetAttrString(tc.typ, "__name__")
			if err != nil {
				t.Fatalf("GetAttrString(%s, __name__) failed: %v", tc.want, err)
			}
			if string(name.(String)) != tc.want {
				t.Errorf("__name__ = %q, want %q", name, tc.want)
			}
			qual, err := GetAttrString(tc.typ, "__qualname__")
			if err != nil {
				t.Fatalf("GetAttrString(%s, __qualname__) failed: %v", tc.want, err)
			}
			if string(qual.(String)) != tc.qual {
				t.Errorf("__qualname__ = %q, want %q", qual, tc.qual)
			}
			docObj, err := GetAttrString(tc.typ, "__doc__")
			if err != nil {
				t.Fatalf("GetAttrString(%s, __doc__) failed: %v", tc.want, err)
			}
			doc, ok := docObj.(String)
			if tc.hasDoc && !ok {
				t.Errorf("__doc__ type = %s, want str", docObj.Type().Name)
			}
			if ok && string(doc) != tc.typ.Doc {
				t.Errorf("__doc__ = %q, want the type's Doc %q", doc, tc.typ.Doc)
			}
		})
	}

	// type(e).__name__ was `AttributeError: 'type' has no attribute '__name__'`
	// before the TypeType properties existed; it is the class of the instance.
	exc := ExceptionNewf(AttributeError, "boom")
	excType := exc.Type()
	name, getErr := GetAttrString(excType, "__name__")
	if getErr != nil {
		t.Fatalf("GetAttrString(AttributeError, __name__) failed: %v", getErr)
	}
	if string(name.(String)) != "AttributeError" {
		t.Errorf("type(AttributeError instance).__name__ = %q, want %q", name, "AttributeError")
	}

	// An empty Doc yields None for the property, as for a docless class.
	empty := &Type{ObjectType: TypeType, Name: "Empty", Dict: NewStringDict()}
	docObj, getErr := GetAttrString(empty, "__doc__")
	if getErr != nil {
		t.Fatalf("GetAttrString(Empty, __doc__) failed: %v", getErr)
	}
	if docObj != None {
		t.Errorf("empty type __doc__ = %v, want None", docObj)
	}

	// Builtin types are immutable.
	for _, attr := range []string{"__name__", "__qualname__", "__doc__"} {
		_, setErr := SetAttrString(IntType, attr, String("x"))
		assertIntFloatError(t, setErr, TypeError,
			"cannot set '"+attr+"' attribute of immutable type 'int'")
	}
	_, setErr := SetAttrString(TypeType, "__name__", String("x"))
	assertIntFloatError(t, setErr, TypeError,
		"cannot set '__name__' attribute of immutable type 'type'")

	// A heap type is mutable like a Python class.
	heap := &Type{
		ObjectType: TypeType,
		Name:       "Heap",
		Dict:       NewStringDict(),
		Flags:      TPFLAGS_HEAPTYPE,
		Base:       ObjectType,
	}
	if err := heap.Ready(); err != nil {
		t.Fatalf("heap.Ready failed: %v", err)
	}
	if _, err := SetAttrString(heap, "__name__", String("Renamed")); err != nil {
		t.Fatalf("Setting a heap type's __name__ failed: %v", err)
	}
	if heap.Name != "Renamed" {
		t.Errorf("heap.Name = %q, want %q", heap.Name, "Renamed")
	}
	if _, err := SetAttrString(heap, "__qualname__", String("Outer.Inner")); err != nil {
		t.Fatalf("Setting a heap type's __qualname__ failed: %v", err)
	}
	if heap.Qualname != "Outer.Inner" {
		t.Errorf("heap.Qualname = %q, want %q", heap.Qualname, "Outer.Inner")
	}
	qual, err := GetAttrString(heap, "__qualname__")
	if err != nil {
		t.Fatalf("GetAttrString(heap, __qualname__) failed: %v", err)
	}
	if string(qual.(String)) != "Outer.Inner" {
		t.Errorf("heap __qualname__ = %q, want %q", qual, "Outer.Inner")
	}
	if _, err := SetAttrString(heap, "__doc__", Int(5)); err != nil {
		t.Fatalf("Setting a heap type's __doc__ failed: %v", err)
	}
	docObj, err = GetAttrString(heap, "__doc__")
	if err != nil {
		t.Fatalf("GetAttrString(heap, __doc__) failed: %v", err)
	}
	if docObj != Int(5) {
		t.Errorf("heap __doc__ = %v, want 5", docObj)
	}
	_, err = SetAttrString(heap, "__name__", Int(5))
	assertIntFloatError(t, err, TypeError, "can only assign string to Renamed.__name__, not 'int'")

	// typeAttrError for a non-type receiver, and the nil-Dict guard in the
	// heap-type setter, cover the defensive branches of the two helpers.
	assertIntFloatError(t, typeAttrError("__name__", Int(1)), TypeError,
		"cannot set '__name__' attribute of 'int' object")
	prop, ok := TypeType.Dict.Get("__name__")
	if !ok {
		t.Fatal("TypeType.Dict has no __name__ property")
	}
	noDict := &Type{ObjectType: TypeType, Name: "NoDict", Flags: TPFLAGS_HEAPTYPE}
	assertIntFloatError(t, prop.(*Property).Fset(noDict, String("X")), SystemError,
		"nil Dict in type")
}
