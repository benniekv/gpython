// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Int objects

package pytypes

import (
	"fmt"
	"math"
	"math/big"
	"math/bits"
	"strconv"
	"strings"
)

var IntType = ObjectType.NewType("int", `
int(x=0) -> integer
int(x, base=10) -> integer

Convert a number or string to an integer, or return 0 if no arguments
are given.  If x is a number, return x.__int__().  For floating point
numbers, this truncates towards zero.

If x is not a number or if base is given, then x must be a string,
bytes, or bytearray instance representing an integer literal in the
given base.  The literal can be preceded by '+' or '-' and be surrounded
by whitespace.  The base defaults to 10.  Valid bases are 0 and 2-36.
Base 0 means to interpret the base from the string as an integer literal.
>>> int('0b100', base=0)
4`, IntNew, nil)

type Int int64

const (
	// Maximum possible Int
	IntMax = math.MaxInt64
	// Minimum possible Int
	IntMin = math.MinInt64
	// The largest number such that sqrtIntMax**2 < IntMax
	sqrtIntMax = 3037000499
	// Go integer limits
	GoUintMax = ^uint(0)
	GoUintMin = 0
	GoIntMax  = int(GoUintMax >> 1)
	GoIntMin  = -GoIntMax - 1
)

// Type of this Int object
func (o Int) Type() *Type {
	return IntType
}

// IntNew
func IntNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var xObj Object = Int(0)
	var baseObj Object
	base := 10
	err := ParseTupleAndKeywords(args, kwargs, "|OO:int", []string{"x", "base"}, &xObj, &baseObj)
	if err != nil {
		return nil, err
	}
	if baseObj != nil {
		base, err = MakeGoInt(baseObj)
		if err != nil {
			return nil, err
		}
		if base != 0 && (base < 2 || base > 36) {
			return nil, ExceptionNewf(ValueError, "int() base must be >= 2 and <= 36")
		}
	}
	// Special case converting string types
	switch x := xObj.(type) {
	// FIXME Bytearray
	case Bytes:
		return IntFromString(string(x), base)
	case String:
		return IntFromString(string(x), base)
	}
	if baseObj != nil {
		return nil, ExceptionNewf(TypeError, "int() can't convert non-string with explicit base")
	}
	return MakeInt(xObj)
}

// Create an Int (or BigInt) from the string passed in
//
// FIXME check this is 100% python compatible
func IntFromString(str string, base int) (Object, error) {
	var x *big.Int
	var ok bool
	s := str
	negative := false
	convertBase := base

	// Get rid of padding
	s = strings.TrimSpace(s)
	if len(s) == 0 {
		goto error
	}

	// Get rid of sign
	if s[0] == '+' || s[0] == '-' {
		if s[0] == '-' {
			negative = true
		}
		s = s[1:]
		if len(s) == 0 {
			goto error
		}
	}

	// Get rid of leading sigils and set convertBase
	if len(s) > 1 && s[0] == '0' {
		switch s[1] {
		case 'x', 'X':
			convertBase = 16
		case 'o', 'O':
			convertBase = 8
		case 'b', 'B':
			convertBase = 2
		default:
			goto nosigil
		}
		if base != 0 && base != convertBase {
			// int("0xFF", 10)
			// int("0b", 16)
			convertBase = base // ignore sigil
			goto nosigil
		}
		s = s[2:]
		if len(s) == 0 {
			goto error
		}
	nosigil:
	}
	if convertBase == 0 {
		convertBase = 10
	}

	// Detect leading zeros which Python doesn't allow using base 0
	if base == 0 {
		if len(s) > 1 && s[0] == '0' && (s[1] >= '0' && s[1] <= '9') {
			goto error
		}
	}

	// Use int64 conversion for short strings since 12**36 < IntMax
	// and 10**18 < IntMax
	if len(s) <= 12 || (convertBase <= 10 && len(s) <= 18) {
		i, err := strconv.ParseInt(s, convertBase, 64)
		if err != nil {
			goto error
		}
		if negative {
			i = -i
		}
		return Int(i), nil
	}

	// The base argument must be 0 or a value from 2 through
	// 36. If the base is 0, the string prefix determines the
	// actual conversion base. A prefix of “0x” or “0X” selects
	// base 16; the “0” prefix selects base 8, and a “0b” or “0B”
	// prefix selects base 2. Otherwise the selected base is 10.
	x, ok = new(big.Int).SetString(s, convertBase)
	if !ok {
		goto error
	}
	if negative {
		x.Neg(x)
	}
	return (*BigInt)(x).MaybeInt(), nil
error:
	return nil, ExceptionNewf(ValueError, "invalid literal for int() with base %d: '%s'", convertBase, str)
}

// Truncates to go int
//
// If it is outside the range of an go int it will return an error
func (x Int) GoInt() (int, error) {
	r := int(x)
	if Int(r) != x {
		return 0, overflowErrorGo
	}
	return int(r), nil
}

// Truncates to go int64
//
// If it is outside the range of an go int64 it will return an error
func (x Int) GoInt64() (int64, error) {
	return int64(x), nil
}

func (a Int) M__str__() (Object, error) {
	return String(fmt.Sprintf("%d", a)), nil
}

func (a Int) M__repr__() (Object, error) {
	return a.M__str__()
}

// Arithmetic

// Errors
var (
	divisionByZero     = ExceptionNewf(ZeroDivisionError, "division by zero")
	negativeShiftCount = ExceptionNewf(ValueError, "negative shift count")
)

// Constructs a TypeError
func CantConvert(a Object, to string) (Object, error) {
	return nil, ExceptionNewf(TypeError, "cant convert %s to %s", a.Type().Name, to)
}

// Convert an Object to an Int
//
// Returns ok as to whether the conversion worked or not
func convertToInt(other Object) (Int, bool) {
	switch b := other.(type) {
	case Int:
		return b, true
	case Bool:
		if b {
			return Int(1), true
		} else {
			return Int(0), true
		}
		// case Float:
		// 	ib := Int(b)
		// 	if Float(ib) == b {
		// 		return ib, true
		// 	}
	}
	return 0, false
}

// FIXME overflow should promote to BigInt in all these functions

func (a Int) M__neg__() (Object, error) {
	if a == IntMin {
		// Upconvert overflowing case
		r := big.NewInt(IntMin)
		r.Neg(r)
		return (*BigInt)(r), nil
	}
	return -a, nil
}

func (a Int) M__pos__() (Object, error) {
	return a, nil
}

func (a Int) M__abs__() (Object, error) {
	if a == IntMin {
		return a.M__neg__()
	}
	if a < 0 {
		return -a, nil
	}
	return a, nil
}

func (a Int) M__invert__() (Object, error) {
	return ^a, nil
}

// Integer add with overflow detection
func intAdd(a, b Int) Object {
	if a >= 0 {
		// Overflow when a + b > IntMax
		// b > IntMax - a
		// IntMax - a can't overflow since
		// IntMax = 7FFF, a = 0..7FFF
		if b > IntMax-a {
			goto overflow
		}
	} else {
		// Underflow when a + b < IntMin
		// => b < IntMin-a
		// IntMin-a can't overflow since
		// IntMin=-8000, a = -8000..-1
		if b < IntMin-a {
			goto overflow
		}
	}
	return Int(a + b)

overflow:
	aBig := big.NewInt(int64(a))
	bBig := big.NewInt(int64(b))
	aBig.Add(aBig, bBig)
	return (*BigInt)(aBig).MaybeInt()
}

// Integer subtract with overflow detection
func intSub(a, b Int) Object {
	if b >= 0 {
		// Underflow when a - b < IntMin
		// a < IntMin + b
		// IntMin + b can't overflow since
		// IntMin = -8000, b 0..7FFF
		if a < IntMin+b {
			goto overflow
		}
	} else {
		// Overflow when a - b > IntMax
		// a < IntMax + b
		// IntMax + b can't overflow since
		// IntMax=7FFF, b = -8000..-1, IntMax + b = -1..0x7FFE
		if a < IntMax+b {
			goto overflow
		}
	}
	return Int(a - b)

overflow:
	aBig := big.NewInt(int64(a))
	bBig := big.NewInt(int64(b))
	aBig.Sub(aBig, bBig)
	return (*BigInt)(aBig).MaybeInt()
}

// Integer multiplication with overflow detection
func intMul(a, b Int) Object {
	absA := a
	if a < 0 {
		absA = -a
	}
	absB := b
	if b < 0 {
		absB = -b
	}
	// A crude but effective test!
	if absA <= sqrtIntMax && absB <= sqrtIntMax {
		return Int(a * b)
	}
	aBig := big.NewInt(int64(a))
	bBig := big.NewInt(int64(b))
	aBig.Mul(aBig, bBig)
	return (*BigInt)(aBig).MaybeInt()
}

// Left shift a << b
func intLshift(a, b Int) (Object, error) {
	if b < 0 {
		return nil, negativeShiftCount
	}
	shift := uint(b)
	r := a << shift
	if r>>shift != a {
		aBig := big.NewInt(int64(a))
		aBig.Lsh(aBig, shift)
		return (*BigInt)(aBig), nil
	}
	return Int(r), nil
}

func (a Int) M__add__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return intAdd(a, b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__radd__(other Object) (Object, error) {
	return a.M__add__(other)
}

func (a Int) M__iadd__(other Object) (Object, error) {
	return a.M__add__(other)
}

func (a Int) M__sub__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return intSub(a, b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__rsub__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return intSub(b, a), nil
	}
	return NotImplemented, nil
}

func (a Int) M__isub__(other Object) (Object, error) {
	return a.M__sub__(other)
}

func (a Int) M__mul__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return intMul(a, b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__rmul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

func (a Int) M__imul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

func (a Int) M__truediv__(other Object) (Object, error) {
	b, err := MakeFloat(other)
	if err != nil {
		return nil, err
	}
	fa := Float(a)
	fb := b.(Float)
	if fb == 0 {
		return nil, divisionByZero
	}
	return Float(fa / fb), nil
}

func (a Int) M__rtruediv__(other Object) (Object, error) {
	b, err := MakeFloat(other)
	if err != nil {
		return nil, err
	}
	fa := Float(a)
	fb := b.(Float)
	if fa == 0 {
		return nil, divisionByZero
	}
	return Float(fb / fa), nil
}

func (a Int) M__itruediv__(other Object) (Object, error) {
	return a.M__truediv__(other)
}

func (a Int) M__floordiv__(other Object) (Object, error) {
	result, _, err := a.M__divmod__(other)
	return result, err
}

func (a Int) M__rfloordiv__(other Object) (Object, error) {
	result, _, err := a.M__rdivmod__(other)
	return result, err
}

func (a Int) M__ifloordiv__(other Object) (Object, error) {
	result, _, err := a.M__divmod__(other)
	return result, err
}

func (a Int) M__mod__(other Object) (Object, error) {
	_, result, err := a.M__divmod__(other)
	return result, err
}

func (a Int) M__rmod__(other Object) (Object, error) {
	_, result, err := a.M__rdivmod__(other)
	return result, err
}

func (a Int) M__imod__(other Object) (Object, error) {
	_, result, err := a.M__divmod__(other)
	return result, err
}

func (a Int) divMod(b Int) (Object, Object, error) {
	if b == 0 {
		return nil, nil, divisionByZero
	}
	// Can't overflow
	result, remainder := Int(a/b), Int(a%b)
	// Implement floor division
	negativeResult := (a < 0)
	if b < 0 {
		negativeResult = !negativeResult
	}
	if negativeResult && remainder != 0 {
		result -= 1
		remainder += b
	}
	return result, remainder, nil
}

func (a Int) M__divmod__(other Object) (Object, Object, error) {
	if b, ok := convertToInt(other); ok {
		return a.divMod(b)
	}
	return NotImplemented, NotImplemented, nil
}

func (a Int) M__rdivmod__(other Object) (Object, Object, error) {
	if b, ok := convertToInt(other); ok {
		return b.divMod(a)
	}
	return NotImplemented, NotImplemented, nil
}

func (a Int) M__pow__(other, modulus Object) (Object, error) {
	return (*BigInt)(big.NewInt(int64(a))).M__pow__(other, modulus)
}

func (a Int) M__rpow__(other Object) (Object, error) {
	return (*BigInt)(big.NewInt(int64(a))).M__rpow__(other)
}

func (a Int) M__ipow__(other, modulus Object) (Object, error) {
	return a.M__pow__(other, modulus)
}

func (a Int) M__lshift__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return intLshift(a, b)
	}
	return NotImplemented, nil
}

func (a Int) M__rlshift__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return intLshift(b, a)
	}
	return NotImplemented, nil
}

func (a Int) M__ilshift__(other Object) (Object, error) {
	return a.M__lshift__(other)
}

func (a Int) M__rshift__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		if b < 0 {
			return nil, negativeShiftCount
		}
		// Can't overflow
		return Int(a >> uint64(b)), nil
	}
	return NotImplemented, nil
}

func (a Int) M__rrshift__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		if b < 0 {
			return nil, negativeShiftCount
		}
		// Can't overflow
		return Int(b >> uint64(a)), nil
	}
	return NotImplemented, nil
}

func (a Int) M__irshift__(other Object) (Object, error) {
	return a.M__rshift__(other)
}

func (a Int) M__and__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return Int(a & b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__rand__(other Object) (Object, error) {
	return a.M__and__(other)
}

func (a Int) M__iand__(other Object) (Object, error) {
	return a.M__and__(other)
}

func (a Int) M__xor__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return Int(a ^ b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__rxor__(other Object) (Object, error) {
	return a.M__xor__(other)
}

func (a Int) M__ixor__(other Object) (Object, error) {
	return a.M__xor__(other)
}

func (a Int) M__or__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return Int(a | b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__ror__(other Object) (Object, error) {
	return a.M__or__(other)
}

func (a Int) M__ior__(other Object) (Object, error) {
	return a.M__or__(other)
}

func (a Int) M__bool__() (Object, error) {
	return NewBool(a != 0), nil
}

func (a Int) M__index__() (Int, error) {
	return a, nil
}

func (a Int) M__int__() (Object, error) {
	return a, nil
}

func (a Int) M__float__() (Object, error) {
	if r, ok := convertToFloat(a); ok {
		return r, nil
	}
	return CantConvert(a, "float")
}

func (a Int) M__complex__() (Object, error) {
	if r, ok := convertToComplex(a); ok {
		return r, nil
	}
	return CantConvert(a, "complex")
}

func (a Int) M__round__(digits Object) (Object, error) {
	if b, ok := convertToInt(digits); ok {
		if b >= 0 {
			return a, nil
		}
		// Promote to BigInt if 10**-b > 2**63 or a == IntMin
		if b <= -19 || a == IntMin {
			return (*BigInt)(big.NewInt(int64(a))).M__round__(digits)
		}
		negative := false
		r := a
		if r < 0 {
			r = -r
			negative = true
		}
		scale := Int(math.Pow(10, float64(-b)))
		digits := r % scale
		r -= digits
		// Round
		if 2*digits >= scale {
			r += scale
		}
		if negative {
			r = -r
		}
		return r, nil
	}
	return CantConvert(digits, "int")
}

// Rich comparison

func (a Int) M__lt__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return NewBool(a < b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__le__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return NewBool(a <= b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__eq__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return NewBool(a == b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__ne__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return NewBool(a != b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__gt__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return NewBool(a > b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__ge__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		return NewBool(a >= b), nil
	}
	return NotImplemented, nil
}

func (a Int) M__ceil__() (Object, error) {
	return a, nil
}

func (a Int) M__floor__() (Object, error) {
	return a, nil
}

func (a Int) M__trunc__() (Object, error) {
	return a, nil
}

// Check interface is satisfied
var _ floatArithmetic = Int(0)
var _ booleanArithmetic = Int(0)
var _ conversionBetweenTypes = Int(0)
var _ I__bool__ = Int(0)
var _ I__index__ = Int(0)
var _ richComparison = Int(0)
var _ IGoInt = Int(0)
var _ IGoInt64 = Int(0)

// The int surface added in phase 7. CPython 3.15's dir(int) has 11 members
// gpython did not: as_integer_ratio, bit_count, bit_length, conjugate,
// denominator, from_bytes, imag, is_integer, numerator, real and to_bytes.
//
// The members are registered on IntType, BigIntType and BoolType. gpython
// keeps integers in two Go types (Int and *BigInt) and its BoolType derives
// from object rather than from IntType, unlike CPython's bool; registering
// the surface on all three makes True.bit_count() and a value beyond int64
// behave like CPython's int.
//
// Deviation from CPython 3.15: because gpython binds a method through its
// BoundMethod object without a descriptor's type check, unbound calls through
// the type such as int.bit_count(5) and int.to_bytes(5) do not work: self is
// the type (or nil), so the argument checks report a wrong receiver where
// CPython returns 2 and b"\x05". Calling through an int instance, which is the
// documented interface, is complete.

// intReceiver returns the receiver self of an int member as one of gpython's
// two integer objects (Int or *BigInt). A Bool receiver is converted to an Int
// so that True.real and True.conjugate() are int values, as in CPython where
// bool inherits from int. name is used in the descriptor TypeError CPython
// raises when the member is called on a non-integer receiver.
func intReceiver(name string, self Object) (Object, error) {
	switch v := self.(type) {
	case Int:
		return v, nil
	case *BigInt:
		return v, nil
	case Bool:
		if v {
			return Int(1), nil
		}
		return Int(0), nil
	}
	return nil, ExceptionNewf(TypeError, "descriptor '%s' for 'int' objects doesn't apply to a '%s' object", name, self.Type().Name)
}

// intBig returns a copy of an integer receiver as a *big.Int. The copy keeps
// the arithmetic of the callers from modifying an Int, a *BigInt or a Bool.
func intBig(name string, self Object) (*big.Int, error) {
	switch v := self.(type) {
	case Int:
		return big.NewInt(int64(v)), nil
	case *BigInt:
		return new(big.Int).Set((*big.Int)(v)), nil
	case Bool:
		if v {
			return big.NewInt(1), nil
		}
		return big.NewInt(0), nil
	}
	return nil, ExceptionNewf(TypeError, "descriptor '%s' for 'int' objects doesn't apply to a '%s' object", name, self.Type().Name)
}

// intNoArgs rejects positional and keyword arguments for an int member that
// takes none, with CPython 3.15's "int.<name>() takes ..." wording. The
// keyword check comes first, as it does in CPython's argument parsing.
func intNoArgs(name string, args Tuple, kwargs StringDict) error {
	if kwargs.Len() != 0 {
		return ExceptionNewf(TypeError, "int.%s() takes no keyword arguments", name)
	}
	if len(args) != 0 {
		return ExceptionNewf(TypeError, "int.%s() takes no arguments (%d given)", name, len(args))
	}
	return nil
}

// bindIntArgs assigns positional and keyword arguments of to_bytes() and
// from_bytes() to named slots: params are positional-or-keyword in order and
// kwonly are keyword-only. An unsupplied slot is nil. The error messages
// reproduce CPython 3.15's wording, including the odd "at most 3 arguments"
// report when a call passes even more positional arguments than the
// positional-or-keyword slots plus one.
func bindIntArgs(fn string, params, kwonly []string, args Tuple, kwargs StringDict) ([]Object, error) {
	nparams := len(params)
	slots := make([]Object, nparams+len(kwonly))
	if len(args) > nparams {
		if len(args) == nparams+1 {
			return nil, ExceptionNewf(TypeError, "%s() takes at most %d positional arguments (%d given)", fn, nparams, len(args))
		}
		return nil, ExceptionNewf(TypeError, "%s() takes at most %d arguments (%d given)", fn, nparams+len(kwonly), len(args))
	}
	copy(slots, args)
	for _, item := range kwargs.Items() {
		idx := -1
		for i, name := range params {
			if name == item.Key {
				idx = i
				break
			}
		}
		if idx < 0 {
			for i, name := range kwonly {
				if name == item.Key {
					idx = nparams + i
					break
				}
			}
		}
		if idx < 0 {
			return nil, ExceptionNewf(TypeError, "%s() got an unexpected keyword argument '%s'", fn, item.Key)
		}
		if idx < nparams && slots[idx] != nil {
			return nil, ExceptionNewf(TypeError, "argument for %s() given by name ('%s') and position (%d)", fn, item.Key, idx+1)
		}
		slots[idx] = item.Value
	}
	return slots, nil
}

// intAsIntegerRatio implements int.as_integer_ratio(). CPython returns the
// int itself and 1, a tuple of two ints; a bool receiver yields ints too.
func intAsIntegerRatio(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := intNoArgs("as_integer_ratio", args, kwargs); err != nil {
		return nil, err
	}
	value, err := intReceiver("as_integer_ratio", self)
	if err != nil {
		return nil, err
	}
	return Tuple{value, Int(1)}, nil
}

// intBitCount implements int.bit_count(): the number of ones in the binary
// representation of the absolute value, so -7 has a count of 3. CPython 3.10
// added it; the receiver is converted through *big.Int so Int, *BigInt and
// Bool share one implementation.
func intBitCount(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := intNoArgs("bit_count", args, kwargs); err != nil {
		return nil, err
	}
	value, err := intBig("bit_count", self)
	if err != nil {
		return nil, err
	}
	// (*big.Int).Bits returns the absolute value as little-endian words.
	count := 0
	for _, word := range value.Bits() {
		count += bits.OnesCount(uint(word))
	}
	return Int(count), nil
}

// intBitLength implements int.bit_length(): the number of bits necessary to
// represent the absolute value in binary, so 0 has a length of 0 and -1 a
// length of 1.
func intBitLength(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := intNoArgs("bit_length", args, kwargs); err != nil {
		return nil, err
	}
	value, err := intBig("bit_length", self)
	if err != nil {
		return nil, err
	}
	return Int(value.BitLen()), nil
}

// intConjugate implements int.conjugate(), which returns self. It exists for
// compatibility with the complex and float interfaces.
func intConjugate(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := intNoArgs("conjugate", args, kwargs); err != nil {
		return nil, err
	}
	return intReceiver("conjugate", self)
}

// intIsInteger implements int.is_integer(), which always returns True. It
// exists for duck-type compatibility with float.is_integer().
func intIsInteger(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := intNoArgs("is_integer", args, kwargs); err != nil {
		return nil, err
	}
	if _, err := intReceiver("is_integer", self); err != nil {
		return nil, err
	}
	return True, nil
}

// intAttrOwnerName returns the type name CPython 3.15 puts in its read-only
// AttributeError for an int member: "int" for an Int, a big int and a bool,
// because CPython's bool and big ints use int's descriptors.
func intAttrOwnerName(self Object) string {
	switch self.(type) {
	case Bool, *BigInt:
		return "int"
	}
	return self.Type().Name
}

// ReadOnlyAttrSetter returns the Property setter that raises CPython 3.15's
// "attribute '<name>' of '<type>' objects is not writable" AttributeError.
// owner maps the receiver to the type name CPython reports.
func ReadOnlyAttrSetter(name string, owner func(Object) string) func(self, value Object) error {
	return func(self, value Object) error {
		return ExceptionNewf(AttributeError, "attribute '%s' of '%s' objects is not writable", name, owner(self))
	}
}

// sameTypeName reports the receiver's own type name, which is what float
// properties and the type attributes use in the same AttributeError.
func sameTypeName(self Object) string {
	return self.Type().Name
}

// intSelfProperty returns a read-only property that yields the receiver as an
// int object. real and numerator both have this behaviour in CPython 3.15.
func intSelfProperty(name string) *Property {
	return &Property{
		Fget: func(self Object) (Object, error) {
			return intReceiver(name, self)
		},
		Fset: ReadOnlyAttrSetter(name, intAttrOwnerName),
	}
}

// intConstantProperty returns a read-only property that yields a fixed int:
// denominator is 1 and imag is 0.
func intConstantProperty(name string, value Int) *Property {
	return &Property{
		Fget: func(self Object) (Object, error) {
			if _, err := intReceiver(name, self); err != nil {
				return nil, err
			}
			return value, nil
		},
		Fset: ReadOnlyAttrSetter(name, intAttrOwnerName),
	}
}

// intToBytesLength converts the length argument of int.to_bytes() to a Go
// int. CPython 3.15 reports a non-index argument as "'<type>' object cannot
// be interpreted as an integer" and a value outside a C ssize_t as
// "Python int too large to convert to C ssize_t"; gpython's ssize_t is a Go
// int.
func intToBytesLength(obj Object) (int, error) {
	index, err := Index(obj)
	if err != nil {
		if IsException(OverflowError, err) {
			return 0, ExceptionNewf(OverflowError, "Python int too large to convert to C ssize_t")
		}
		if IsException(TypeError, err) {
			return 0, ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", obj.Type().Name)
		}
		return 0, err
	}
	length, err := index.GoInt()
	if err != nil {
		return 0, ExceptionNewf(OverflowError, "Python int too large to convert to C ssize_t")
	}
	return length, nil
}

// intBytesFromObject converts the first argument of int.from_bytes() to a
// byte slice. CPython accepts a bytes-like object or an iterable of integers
// in 0..255. gpython has no bytearray or memoryview type, so "bytes-like"
// means Bytes only, and a dict is rejected because gpython's dict is not
// iterable: int.from_bytes({}) raises TypeError here where CPython returns 0
// (recorded deviation until the dict phase).
func intBytesFromObject(obj Object) ([]byte, error) {
	if b, ok := obj.(Bytes); ok {
		return []byte(b), nil
	}
	// CPython rejects str explicitly with this message instead of iterating
	// its characters.
	if _, ok := obj.(String); ok {
		return nil, ExceptionNewf(TypeError, "cannot convert 'str' object to bytes")
	}
	iterable, err := Iter(obj)
	if err != nil {
		return nil, ExceptionNewf(TypeError, "cannot convert '%s' object to bytes", obj.Type().Name)
	}
	var out []byte
	for {
		item, err := Next(iterable)
		if err == StopIteration {
			break
		}
		if err != nil {
			return nil, err
		}
		index, err := Index(item)
		if err != nil {
			return nil, ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", item.Type().Name)
		}
		if index < 0 || index > 255 {
			return nil, ExceptionNewf(ValueError, "bytes must be in range(0, 256)")
		}
		out = append(out, byte(index))
	}
	return out, nil
}

// intFromBytesValue builds the int from already-collected bytes. big-endian
// "big" puts the most significant byte first; "little" reverses it. When
// signed is true the most significant bit is the sign bit, so an empty array
// is 0 and b"\xff" is -1 in both orders.
func intFromBytesValue(data []byte, byteorder string, signed bool) Object {
	bigEndian := data
	if byteorder == "little" {
		bigEndian = make([]byte, len(data))
		for i := range data {
			bigEndian[i] = data[len(data)-1-i]
		}
	}
	value := new(big.Int).SetBytes(bigEndian)
	if signed && len(bigEndian) > 0 && bigEndian[0]&0x80 != 0 {
		// Two's complement: subtract 2**(8*len).
		mod := new(big.Int).Lsh(big.NewInt(1), uint(8*len(bigEndian)))
		value.Sub(value, mod)
	}
	return (*BigInt)(value).MaybeInt()
}

// intFromBytes implements int.from_bytes(bytes, byteorder='big', *,
// signed=False). It ignores its receiver, like CPython's classmethod, so both
// int.from_bytes(...) and (5).from_bytes(...) work in gpython. CPython returns
// an instance of the subclass when called on one; gpython does not model
// builtin subclasses, so the result is always an int (recorded deviation).
func intFromBytes(self Object, args Tuple, kwargs StringDict) (Object, error) {
	slots, err := bindIntArgs("from_bytes", []string{"bytes", "byteorder"}, []string{"signed"}, args, kwargs)
	if err != nil {
		return nil, err
	}
	if slots[0] == nil {
		return nil, ExceptionNewf(TypeError, "from_bytes() missing required argument 'bytes' (pos 1)")
	}
	// byteorder is validated before the bytes argument is converted, as in
	// CPython 3.15.
	byteorder := "big"
	if slots[1] != nil {
		order, ok := slots[1].(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "from_bytes() argument 'byteorder' must be str, not %s", slots[1].Type().Name)
		}
		byteorder = string(order)
		if byteorder != "big" && byteorder != "little" {
			return nil, ExceptionNewf(ValueError, "byteorder must be either 'little' or 'big'")
		}
	}
	data, err := intBytesFromObject(slots[0])
	if err != nil {
		return nil, err
	}
	signed := false
	if slots[2] != nil {
		truth, err := MakeBool(slots[2])
		if err != nil {
			return nil, err
		}
		signed = truth == True
	}
	return intFromBytesValue(data, byteorder, signed), nil
}

// intToBytesValue encodes value into length bytes. signed uses two's
// complement and rejects a positive value whose sign bit would be set;
// unsigned rejects a negative value. The OverflowError texts are CPython
// 3.15's: "can't convert negative int to unsigned" and "int too big to
// convert".
func intToBytesValue(value *big.Int, length int, byteorder string, signed bool) (Object, error) {
	if !signed && value.Sign() < 0 {
		return nil, ExceptionNewf(OverflowError, "can't convert negative int to unsigned")
	}
	if length == 0 {
		if value.Sign() != 0 {
			return nil, ExceptionNewf(OverflowError, "int too big to convert")
		}
		return Bytes{}, nil
	}
	// Deviation: CPython attempts the allocation and leaves a MemoryError to
	// the allocator; gpython refuses a length over 64 MiB up front with the
	// same exception class instead of allocating gigabytes.
	if length > 1<<26 {
		return nil, ExceptionNewf(MemoryError, "out of memory")
	}
	width := uint(8 * length)
	if signed {
		// The representable range is [-2**(width-1), 2**(width-1)-1].
		bound := new(big.Int).Lsh(big.NewInt(1), width-1)
		if value.Sign() < 0 {
			low := new(big.Int).Neg(bound)
			if value.Cmp(low) < 0 {
				return nil, ExceptionNewf(OverflowError, "int too big to convert")
			}
		} else {
			high := new(big.Int).Sub(bound, big.NewInt(1))
			if value.Cmp(high) > 0 {
				return nil, ExceptionNewf(OverflowError, "int too big to convert")
			}
		}
	} else if value.BitLen() > int(width) {
		return nil, ExceptionNewf(OverflowError, "int too big to convert")
	}
	magnitude := new(big.Int).Set(value)
	if signed && magnitude.Sign() < 0 {
		// Two's complement: 2**width + value is the unsigned bit pattern.
		mod := new(big.Int).Lsh(big.NewInt(1), width)
		magnitude.Add(mod, magnitude)
	}
	// (*big.Int).Bytes is big-endian and minimal; right-align it.
	raw := magnitude.Bytes()
	if len(raw) > length {
		return nil, ExceptionNewf(OverflowError, "int too big to convert")
	}
	buf := make([]byte, length)
	copy(buf[length-len(raw):], raw)
	if byteorder == "little" {
		for i, j := 0, len(buf)-1; i < j; i, j = i+1, j-1 {
			buf[i], buf[j] = buf[j], buf[i]
		}
	}
	return Bytes(buf), nil
}

// intToBytes implements int.to_bytes(length=1, byteorder='big', *,
// signed=False), the 3.15 signature with the length default of 1. Validation
// order follows CPython 3.15: the length is converted and checked negative,
// then byteorder is checked and validated, then signed is tested for truth,
// and only then is the value's range checked.
func intToBytes(self Object, args Tuple, kwargs StringDict) (Object, error) {
	slots, err := bindIntArgs("to_bytes", []string{"length", "byteorder"}, []string{"signed"}, args, kwargs)
	if err != nil {
		return nil, err
	}
	length := 1
	if slots[0] != nil {
		n, err := intToBytesLength(slots[0])
		if err != nil {
			return nil, err
		}
		length = n
	}
	if length < 0 {
		return nil, ExceptionNewf(ValueError, "length cannot be negative")
	}
	byteorder := "big"
	if slots[1] != nil {
		order, ok := slots[1].(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "to_bytes() argument 'byteorder' must be str, not %s", slots[1].Type().Name)
		}
		byteorder = string(order)
		if byteorder != "big" && byteorder != "little" {
			return nil, ExceptionNewf(ValueError, "byteorder must be either 'little' or 'big'")
		}
	}
	signed := false
	if slots[2] != nil {
		truth, err := MakeBool(slots[2])
		if err != nil {
			return nil, err
		}
		signed = truth == True
	}
	value, err := intBig("to_bytes", self)
	if err != nil {
		return nil, err
	}
	return intToBytesValue(value, length, byteorder, signed)
}

// registerIntMembers installs the 11 phase 7 int members on one integer type.
// It is called for IntType, BigIntType and BoolType; see the comment above
// intReceiver for why all three carry the surface.
func registerIntMembers(t *Type) {
	t.Dict.Set("as_integer_ratio", MustNewMethod("as_integer_ratio", intAsIntegerRatio, 0,
		`Return a pair of integers, whose ratio is equal to the original int.

The ratio is in lowest terms and has a positive denominator.

>>> (10).as_integer_ratio()
(10, 1)
>>> (-10).as_integer_ratio()
(-10, 1)
>>> (0).as_integer_ratio()
(0, 1)`))
	t.Dict.Set("bit_count", MustNewMethod("bit_count", intBitCount, 0,
		`Number of ones in the binary representation of the absolute value of self.

Also known as the population count.

>>> bin(13)
'0b1101'
>>> (13).bit_count()
3`))
	t.Dict.Set("bit_length", MustNewMethod("bit_length", intBitLength, 0,
		`Number of bits necessary to represent self in binary.

>>> bin(37)
'0b100101'
>>> (37).bit_length()
6`))
	t.Dict.Set("conjugate", MustNewMethod("conjugate", intConjugate, 0,
		`Returns self, the complex conjugate of any int.`))
	t.Dict.Set("denominator", intConstantProperty("denominator", 1))
	t.Dict.Set("from_bytes", MustNewMethod("from_bytes", intFromBytes, 0,
		`Return the integer represented by the given array of bytes.

  bytes
    Holds the array of bytes to convert.  The argument must either
    support the buffer protocol or be an iterable object producing
    bytes.  Bytes and bytearray are examples of built-in objects that
    support the buffer protocol.
  byteorder
    The byte order used to represent the integer.  If byteorder is
    'big', the most significant byte is at the beginning of the byte
    array.  If byteorder is 'little', the most significant byte is at
    the end of the byte array.  To request the native byte order of
    the host system, use sys.byteorder as the byte order value.
    Default is to use 'big'.
  signed
    Indicates whether two's complement is used to represent the
    integer.`))
	t.Dict.Set("imag", intConstantProperty("imag", 0))
	t.Dict.Set("is_integer", MustNewMethod("is_integer", intIsInteger, 0,
		`Returns True. Exists for duck type compatibility with float.is_integer.`))
	t.Dict.Set("numerator", intSelfProperty("numerator"))
	t.Dict.Set("real", intSelfProperty("real"))
	t.Dict.Set("to_bytes", MustNewMethod("to_bytes", intToBytes, 0,
		`Return an array of bytes representing an integer.

  length
    Length of bytes object to use.  An OverflowError is raised if
    the integer is not representable with the given number of bytes.
    Default is length 1.
  byteorder
    The byte order used to represent the integer.  If byteorder is
    'big', the most significant byte is at the beginning of the byte
    array.  If byteorder is 'little', the most significant byte is at
    the end of the byte array.  To request the native byte order of
    the host system, use sys.byteorder as the byte order value.
    Default is to use 'big'.
  signed
    Determines whether two's complement is used to represent the
    integer.  If signed is False and a negative integer is given,
    an OverflowError is raised.`))
}

// init installs the int surface on IntType, BigIntType and BoolType. The type
// dictionaries exist before Ready, so Dict.Set is safe here.
func init() {
	registerIntMembers(IntType)
	registerIntMembers(BigIntType)
	registerIntMembers(BoolType)
}
