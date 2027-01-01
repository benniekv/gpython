// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Float objects

package pytypes

import (
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

var FloatType = ObjectType.NewType("float", "float(x) -> floating point number\n\nConvert a string or number to a floating point number, if possible.", FloatNew, nil)

// Bits of precision in a float64
const (
	float64precision   = 53
	float64MaxExponent = 1023
)

type Float float64

// Type of this Float64 object
func (o Float) Type() *Type {
	return FloatType
}

// FloatNew
func FloatNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var xObj Object = Float(0)
	err := ParseTupleAndKeywords(args, kwargs, "|O", []string{"x"}, &xObj)
	if err != nil {
		return nil, err
	}
	// Special case converting string types
	switch x := xObj.(type) {
	// FIXME Bytearray
	case Bytes:
		return FloatFromString(string(x))
	case String:
		return FloatFromString(string(x))
	}
	return MakeFloat(xObj)
}

func (a Float) M__str__() (Object, error) {
	if i := int64(a); Float(i) == a {
		return String(fmt.Sprintf("%d.0", i)), nil
	}
	return String(fmt.Sprintf("%g", a)), nil
}

func (a Float) M__repr__() (Object, error) {
	return a.M__str__()
}

// FloatFromString turns a string into a Float
func FloatFromString(str string) (Object, error) {
	str = strings.TrimSpace(str)
	f, err := strconv.ParseFloat(str, 64)
	if err != nil {
		if numErr, ok := err.(*strconv.NumError); ok {
			if numErr.Err == strconv.ErrRange {
				if str[0] == '-' {
					return Float(math.Inf(-1)), nil
				} else {
					return Float(math.Inf(1)), nil
				}
			}
		}
		return nil, ExceptionNewf(ValueError, "invalid literal for float: '%s'", str)
	}
	return Float(f), nil
}

var expectingFloat = ExceptionNewf(TypeError, "a float is required")

// Returns the float value of obj if it is exactly a float
func FloatCheckExact(obj Object) (Float, error) {
	f, ok := obj.(Float)
	if !ok {
		return 0, expectingFloat
	}
	return f, nil
}

// Returns the float value of obj if it is a float subclass
func FloatCheck(obj Object) (Float, error) {
	// FIXME should be checking subclasses
	return FloatCheckExact(obj)
}

// PyFloat_AsDouble
func FloatAsFloat64(obj Object) (float64, error) {
	f, err := FloatCheck(obj)
	if err == nil {
		return float64(f), nil
	}
	fObj, err := MakeFloat(obj)
	if err != nil {
		return 0, err
	}
	f, err = FloatCheck(fObj)
	if err == nil {
		return float64(f), nil
	}
	return float64(f), err
}

// Arithmetic

// Errors
var floatDivisionByZero = ExceptionNewf(ZeroDivisionError, "float division by zero")

// Convert an Object to an Float
//
// Returns ok as to whether the conversion worked or not
func convertToFloat(other Object) (Float, bool) {
	switch b := other.(type) {
	case Float:
		return b, true
	case Int:
		return Float(b), true
	case *BigInt:
		x, err := b.Float()
		return x, err == nil
	case Bool:
		if b {
			return Float(1), true
		} else {
			return Float(0), true
		}
	}
	return 0, false
}

func (a Float) M__neg__() (Object, error) {
	return -a, nil
}

func (a Float) M__pos__() (Object, error) {
	return a, nil
}

func (a Float) M__abs__() (Object, error) {
	return Float(math.Abs(float64(a))), nil
}

func (a Float) M__add__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return Float(a + b), nil
	}
	return NotImplemented, nil
}

func (a Float) M__radd__(other Object) (Object, error) {
	return a.M__add__(other)
}

func (a Float) M__iadd__(other Object) (Object, error) {
	return a.M__add__(other)
}

func (a Float) M__sub__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return Float(a - b), nil
	}
	return NotImplemented, nil
}

func (a Float) M__rsub__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return Float(b - a), nil
	}
	return NotImplemented, nil
}

func (a Float) M__isub__(other Object) (Object, error) {
	return a.M__sub__(other)
}

func (a Float) M__mul__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return Float(a * b), nil
	}
	return NotImplemented, nil
}

func (a Float) M__rmul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

func (a Float) M__imul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

func (a Float) M__truediv__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		if b == 0 {
			return nil, floatDivisionByZero
		}
		return Float(a / b), nil
	}
	return NotImplemented, nil
}

func (a Float) M__rtruediv__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		if a == 0 {
			return nil, floatDivisionByZero
		}
		return Float(b / a), nil
	}
	return NotImplemented, nil
}

func (a Float) M__itruediv__(other Object) (Object, error) {
	return Float(a).M__truediv__(other)
}

func (a Float) M__floordiv__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return Float(math.Floor(float64(a / b))), nil
	}
	return NotImplemented, nil
}

func (a Float) M__rfloordiv__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return Float(math.Floor(float64(b / a))), nil
	}
	return NotImplemented, nil
}

func (a Float) M__ifloordiv__(other Object) (Object, error) {
	return a.M__floordiv__(other)
}

// Does DivMod of two floating point numbers
func floatDivMod(a, b Float) (Float, Float, error) {
	if b == 0 {
		return 0, 0, floatDivisionByZero
	}
	q := Float(math.Floor(float64(a / b)))
	r := a - q*b
	return q, Float(r), nil
}

func (a Float) M__mod__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		_, r, err := floatDivMod(a, b)
		return r, err
	}
	return NotImplemented, nil
}

func (a Float) M__rmod__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		_, r, err := floatDivMod(b, a)
		return r, err
	}
	return NotImplemented, nil
}

func (a Float) M__imod__(other Object) (Object, error) {
	return a.M__mod__(other)
}

func (a Float) M__divmod__(other Object) (Object, Object, error) {
	if b, ok := convertToFloat(other); ok {
		return floatDivMod(a, b)
	}
	return NotImplemented, None, nil
}

func (a Float) M__rdivmod__(other Object) (Object, Object, error) {
	if b, ok := convertToFloat(other); ok {
		return floatDivMod(b, a)
	}
	return NotImplemented, None, nil
}

func (a Float) M__pow__(other, modulus Object) (Object, error) {
	if modulus != None {
		return NotImplemented, nil
	}
	if b, ok := convertToFloat(other); ok {
		return Float(math.Pow(float64(a), float64(b))), nil
	}
	return NotImplemented, nil
}

func (a Float) M__rpow__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return Float(math.Pow(float64(b), float64(a))), nil
	}
	return NotImplemented, nil
}

func (a Float) M__ipow__(other, modulus Object) (Object, error) {
	return a.M__pow__(other, modulus)
}

func (a Float) M__bool__() (Object, error) {
	return NewBool(a != 0), nil
}

func (a Float) M__int__() (Object, error) {
	if a >= IntMin && a <= IntMax {
		return Int(a), nil
	}
	frac, exp := math.Frexp(float64(a))              // x = frac << exp; 0.5 <= abs(x) < 1
	fracInt := int64(frac * (1 << float64precision)) // x = frac << (exp - float64precision)
	res := big.NewInt(fracInt)
	shift := exp - float64precision
	switch {
	case shift > 0:
		res.Lsh(res, uint(shift))
	case shift < 0:
		res.Rsh(res, uint(-shift))
	}
	return (*BigInt)(res), nil
}

func (a Float) M__float__() (Object, error) {
	return a, nil
}

func (a Float) M__complex__() (Object, error) {
	if r, ok := convertToComplex(a); ok {
		return r, nil
	}
	return CantConvert(a, "complex")
}

func (a Float) M__round__(digitsObj Object) (Object, error) {
	digits := 0
	if digitsObj != None {
		var err error
		digits, err = MakeGoInt(digitsObj)
		if err != nil {
			return nil, err
		}
	}
	// SMOKE-FIX: round(3.14159, 2) returned 0.0 and Lib/_pydatetime.py's
	// timedelta construction hit an AssertionError because the old formula
	// divided by the scale before flooring; round with negative digits also
	// works now.
	if digits >= 0 {
		scale := math.Pow(10, float64(digits))
		return Float(math.RoundToEven(float64(a)*scale) / scale), nil
	}
	scale := math.Pow(10, float64(-digits))
	return Float(math.RoundToEven(float64(a)/scale) * scale), nil
}

// Rich comparison

func (a Float) M__lt__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return NewBool(a < b), nil
	}
	return NotImplemented, nil
}

func (a Float) M__le__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return NewBool(a <= b), nil
	}
	return NotImplemented, nil
}

func (a Float) M__eq__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return NewBool(a == b), nil
	}
	return NotImplemented, nil
}

func (a Float) M__ne__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return NewBool(a != b), nil
	}
	return NotImplemented, nil
}

func (a Float) M__gt__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return NewBool(a > b), nil
	}
	return NotImplemented, nil
}

func (a Float) M__ge__(other Object) (Object, error) {
	if b, ok := convertToFloat(other); ok {
		return NewBool(a >= b), nil
	}
	return NotImplemented, nil
}

// The float surface added in phase 7. CPython 3.15's dir(float) has 7 members
// gpython lacked: as_integer_ratio, conjugate, from_number, fromhex, hex, imag
// and real. is_integer already existed and is registered in init below.
//
// Deviation from CPython 3.15: unbound calls through the type of the members
// that use their receiver, such as float.hex(1.5), fail in gpython because a
// method bound to the type is called with the type as self. The classmethods
// fromhex and from_number ignore their receiver and work in both forms, as in
// CPython. Calls through a float instance are complete.

// floatReceiver returns the receiver of a float member, with CPython 3.15's
// descriptor TypeError when the member is called on a non-float receiver.
func floatReceiver(name string, self Object) (Float, error) {
	if f, ok := self.(Float); ok {
		return f, nil
	}
	return 0, ExceptionNewf(TypeError, "descriptor '%s' for 'float' objects doesn't apply to a '%s' object", name, self.Type().Name)
}

// floatNoArgs rejects positional and keyword arguments for a float member that
// takes none, with CPython 3.15's "float.<name>() takes ..." wording.
func floatNoArgs(name string, args Tuple, kwargs StringDict) error {
	if kwargs.Len() != 0 {
		return ExceptionNewf(TypeError, "float.%s() takes no keyword arguments", name)
	}
	if len(args) != 0 {
		return ExceptionNewf(TypeError, "float.%s() takes no arguments (%d given)", name, len(args))
	}
	return nil
}

// floatIntegerRatio computes float.as_integer_ratio() exactly: the ratio of
// the 53-bit significand to a power of two, in lowest terms. Infinities raise
// OverflowError and NaN raises ValueError with CPython 3.15's messages; both
// zeros return (0, 1).
func floatIntegerRatio(a Float) (Object, error) {
	f := float64(a)
	if math.IsNaN(f) {
		return nil, ExceptionNewf(ValueError, "cannot convert NaN to integer ratio")
	}
	if math.IsInf(f, 0) {
		return nil, ExceptionNewf(OverflowError, "cannot convert Infinity to integer ratio")
	}
	if f == 0 {
		return Tuple{Int(0), Int(1)}, nil
	}
	negative := math.Signbit(f)
	// |f| = frac * 2**exp with frac in [0.5, 1); frac * 2**53 is the exact
	// integer significand.
	frac, exp := math.Frexp(math.Abs(f))
	mantissa := int64(frac * (1 << 53))
	exponent := exp - 53
	// Remove the trailing zero bits so numerator and denominator are coprime.
	for mantissa%2 == 0 {
		mantissa /= 2
		exponent++
	}
	numerator := big.NewInt(mantissa)
	if negative {
		numerator.Neg(numerator)
	}
	denominator := big.NewInt(1)
	if exponent > 0 {
		numerator.Lsh(numerator, uint(exponent))
	} else if exponent < 0 {
		denominator.Lsh(denominator, uint(-exponent))
	}
	return Tuple{(*BigInt)(numerator).MaybeInt(), (*BigInt)(denominator).MaybeInt()}, nil
}

// floatAsIntegerRatio implements float.as_integer_ratio(). The pair is a
// tuple of ints; a value too large for int64 becomes a BigInt in gpython, as
// every large integer does.
func floatAsIntegerRatio(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := floatNoArgs("as_integer_ratio", args, kwargs); err != nil {
		return nil, err
	}
	value, err := floatReceiver("as_integer_ratio", self)
	if err != nil {
		return nil, err
	}
	return floatIntegerRatio(value)
}

// floatConjugate implements float.conjugate(), which returns self.
func floatConjugate(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := floatNoArgs("conjugate", args, kwargs); err != nil {
		return nil, err
	}
	return floatReceiver("conjugate", self)
}

// floatHexString formats a float as CPython's float.hex() does: one leading
// hex digit, 13 fractional hex digits (the 52 mantissa bits) and the exponent
// in a p+/-d field. A subnormal has a leading 0 and exponent -1022, both zeros
// print as 0x0.0p+0, and the sign of a NaN is dropped because CPython prints
// "nan" for a negative NaN too.
func floatHexString(a Float) string {
	f := float64(a)
	if math.IsNaN(f) {
		return "nan"
	}
	sign := ""
	if math.Signbit(f) {
		sign = "-"
	}
	if math.IsInf(f, 0) {
		return sign + "inf"
	}
	bitPattern := math.Float64bits(f)
	rawExponent := int((bitPattern >> 52) & 0x7ff)
	mantissa := bitPattern & ((1 << 52) - 1)
	if rawExponent == 0 && mantissa == 0 {
		return sign + "0x0.0p+0"
	}
	leading := "1"
	exponent := rawExponent - 1023
	if rawExponent == 0 {
		// Subnormal numbers are printed with a zero leading digit and the
		// smallest normal exponent, as CPython does.
		leading = "0"
		exponent = -1022
	}
	return fmt.Sprintf("%s0x%s.%013xp%+d", sign, leading, mantissa, exponent)
}

// floatHex implements float.hex().
func floatHex(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := floatNoArgs("hex", args, kwargs); err != nil {
		return nil, err
	}
	value, err := floatReceiver("hex", self)
	if err != nil {
		return nil, err
	}
	return String(floatHexString(value)), nil
}

// isHexDigit reports whether c is an ASCII hexadecimal digit, the only digits
// float.fromhex() accepts. CPython 3.15 rejects underscores in hex strings.
func isHexDigit(c byte) bool {
	return (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')
}

// floatFromHexString parses the hexadecimal floating-point string forms that
// CPython 3.15's float.fromhex() accepts: surrounding whitespace, an optional
// sign, inf/infinity/nan in any case, an optional 0x prefix, hexadecimal
// digits with an optional point (at least one digit overall) and an optional
// p/P binary exponent in decimal. It rounds through strconv.ParseFloat, whose
// hexadecimal conversion is correctly rounded and matches CPython on the
// rounding and overflow boundaries. Overflow raises OverflowError; underflow
// returns a signed zero. Every invalid string raises the same ValueError.
func floatFromHexString(s string) (Object, error) {
	invalid := ExceptionNewf(ValueError, "invalid hexadecimal floating-point string")
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, invalid
	}
	negative := false
	if s[0] == '+' || s[0] == '-' {
		negative = s[0] == '-'
		s = s[1:]
	}
	switch strings.ToLower(s) {
	case "inf", "infinity":
		if negative {
			return Float(math.Inf(-1)), nil
		}
		return Float(math.Inf(1)), nil
	case "nan":
		return Float(math.NaN()), nil
	}
	if len(s) >= 2 && s[0] == '0' && (s[1] == 'x' || s[1] == 'X') {
		s = s[2:]
	}
	i := 0
	intStart := i
	for i < len(s) && isHexDigit(s[i]) {
		i++
	}
	intPart := s[intStart:i]
	fracPart := ""
	if i < len(s) && s[i] == '.' {
		i++
		fracStart := i
		for i < len(s) && isHexDigit(s[i]) {
			i++
		}
		fracPart = s[fracStart:i]
	}
	if intPart == "" && fracPart == "" {
		return nil, invalid
	}
	exponent := "0"
	if i < len(s) && (s[i] == 'p' || s[i] == 'P') {
		i++
		sign := ""
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			sign = string(s[i])
			i++
		}
		digitsStart := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == digitsStart {
			return nil, invalid
		}
		exponent = sign + s[digitsStart:i]
	}
	if i != len(s) {
		return nil, invalid
	}
	if intPart == "" {
		intPart = "0"
	}
	if fracPart == "" {
		fracPart = "0"
	}
	// Give strconv.ParseFloat a canonical hexadecimal float; its own parser
	// requires the p exponent and accepts at least one digit on either side.
	literal := "0x" + intPart + "." + fracPart + "p" + exponent
	parsed, err := strconv.ParseFloat(literal, 64)
	if err != nil {
		numErr, isNumErr := err.(*strconv.NumError)
		if !isNumErr || numErr.Err != strconv.ErrRange {
			return nil, invalid
		}
		if math.IsInf(parsed, 0) {
			return nil, ExceptionNewf(OverflowError, "hexadecimal value too large to represent as a float")
		}
		// An underflowed literal parses to zero (with its sign); fall through.
	}
	if negative {
		parsed = -parsed
	}
	return Float(parsed), nil
}

// floatFromHex implements float.fromhex(string). Like CPython's classmethod it
// ignores its receiver, so both float.fromhex(...) and (1.5).fromhex(...) work
// in gpython. CPython returns an instance of the subclass when called on one;
// gpython does not model builtin subclasses, so the result is always a float
// (recorded deviation).
func floatFromHex(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "float.fromhex() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "float.fromhex() takes exactly one argument (%d given)", len(args))
	}
	text, ok := args[0].(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "bad argument type for built-in operation")
	}
	return floatFromHexString(string(text))
}

// floatFromReal converts the argument of float.from_number() to a Float.
// Unlike float(), which also parses strings, from_number() accepts only real
// numbers: float, int and bool, or an object with __float__ or __index__.
// __float__ is tried first, as in CPython; an object defining only __int__ is
// rejected. The messages reproduce CPython 3.15's "must be real number, not
// <type>" and the __float__/__index__ return-type TypeErrors.
func floatFromReal(obj Object) (Object, error) {
	switch v := obj.(type) {
	case Float:
		return v, nil
	case Int:
		return Float(v), nil
	case Bool:
		if v {
			return Float(1), nil
		}
		return Float(0), nil
	case *BigInt:
		f, err := v.Float()
		if err != nil {
			// CPython 3.15 says "int too large to convert to float" for both
			// signs, where BigInt.Float returns gpython's older wording.
			return nil, ExceptionNewf(OverflowError, "int too large to convert to float")
		}
		return f, nil
	}
	// __float__ through the Go interface, then through a Python method.
	if I, ok := obj.(I__float__); ok {
		res, err := I.M__float__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			if f, ok := res.(Float); ok {
				return f, nil
			}
			return nil, ExceptionNewf(TypeError, "%s.__float__() must return a float, not %s", obj.Type().Name, res.Type().Name)
		}
	} else if res, ok, err := TypeCall0(obj, "__float__"); ok {
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			if f, ok := res.(Float); ok {
				return f, nil
			}
			return nil, ExceptionNewf(TypeError, "%s.__float__() must return a float, not %s", obj.Type().Name, res.Type().Name)
		}
	}
	if I, ok := obj.(I__index__); ok {
		index, err := I.M__index__()
		if err != nil {
			return nil, err
		}
		return Float(index), nil
	} else if res, ok, err := TypeCall0(obj, "__index__"); ok {
		if err != nil {
			return nil, err
		}
		if index, ok := res.(Int); ok {
			return Float(index), nil
		}
		return nil, ExceptionNewf(TypeError, "%s.__index__() must return an int, not %s", obj.Type().Name, res.Type().Name)
	}
	return nil, ExceptionNewf(TypeError, "must be real number, not %s", obj.Type().Name)
}

// floatFromNumber implements the 3.14 classmethod float.from_number(x). It
// ignores its receiver and returns a float; CPython returns an instance of the
// subclass when called on one (recorded deviation, as for fromhex).
func floatFromNumber(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "float.from_number() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "float.from_number() takes exactly one argument (%d given)", len(args))
	}
	return floatFromReal(args[0])
}

// Properties
func init() {
	FloatType.Dict.Set("is_integer", MustNewMethod("is_integer", func(self Object) (Object, error) {
		if a, ok := convertToFloat(self); ok {
			f, err := FloatAsFloat64(a)
			if err != nil {
				return nil, err
			}
			return NewBool(math.Floor(f) == f), nil
		}
		return CantConvert(self, "float")
	}, 0, "is_integer() -> Return True if the float instance is finite with integral value, and False otherwise."))

	FloatType.Dict.Set("as_integer_ratio", MustNewMethod("as_integer_ratio", floatAsIntegerRatio, 0,
		`Return a pair of integers, whose ratio is exactly equal to the original float.

The ratio is in lowest terms and has a positive denominator.  Raise
OverflowError on infinities and a ValueError on NaNs.

>>> (10.0).as_integer_ratio()
(10, 1)
>>> (0.0).as_integer_ratio()
(0, 1)
>>> (-.25).as_integer_ratio()
(-1, 4)`))
	FloatType.Dict.Set("conjugate", MustNewMethod("conjugate", floatConjugate, 0,
		`Return self, the complex conjugate of any float.`))
	FloatType.Dict.Set("from_number", MustNewMethod("from_number", floatFromNumber, 0,
		`Convert real number to a floating-point number.`))
	FloatType.Dict.Set("fromhex", MustNewMethod("fromhex", floatFromHex, 0,
		`Create a floating-point number from a hexadecimal string.

>>> float.fromhex('0x1.ffffp10')
2047.984375
>>> float.fromhex('-0x1p-1074')
-5e-324`))
	FloatType.Dict.Set("hex", MustNewMethod("hex", floatHex, 0,
		`Return a hexadecimal representation of a floating-point number.

>>> (-0.1).hex()
'-0x1.999999999999ap-4'
>>> 3.14159.hex()
'0x1.921f9f01b866ep+1'`))
	FloatType.Dict.Set("real", &Property{
		Fget: func(self Object) (Object, error) {
			return floatReceiver("real", self)
		},
		Fset: ReadOnlyAttrSetter("real", sameTypeName),
	})
	FloatType.Dict.Set("imag", &Property{
		Fget: func(self Object) (Object, error) {
			if _, err := floatReceiver("imag", self); err != nil {
				return nil, err
			}
			return Float(0), nil
		},
		Fset: ReadOnlyAttrSetter("imag", sameTypeName),
	})
}

// Check interface is satisfied
var _ floatArithmetic = Float(0)
var _ conversionBetweenTypes = Float(0)
var _ I__bool__ = Float(0)
var _ richComparison = Float(0)
