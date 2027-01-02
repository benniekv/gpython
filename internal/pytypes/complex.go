// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Complex objects

package pytypes

import (
	"fmt"
	"math"
	"math/cmplx"
	"strconv"
	"strings"
)

var ComplexType = ObjectType.NewType("complex", "complex(real[, imag]) -> complex number\n\nCreate a complex number from a real part and an optional imaginary part.\nThis is equivalent to (real + imag*1j) where imag defaults to 0.", ComplexNew, nil)

type Complex complex128

// Type of this Complex object
func (o Complex) Type() *Type {
	return ComplexType
}

// ComplexNew implements complex([real[, imag]]). A str first argument is
// parsed as a Python complex literal ("1", "1+2j", "(3-4j)", "j"); this form
// is pulled forward because Lib/csv.py's Sniffer.has_header calls
// complex(cell) to probe numeric columns.
// SMOKE-FIX: csv.Sniffer().has_header('a,b\n1,2\n3,4\n') failed with
// TypeError "unsupported operand type(s) for float: 'str'" because
// complex('1') was unsupported (the try/except catches ValueError only).
func ComplexNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var realObj Object = Float(0)
	var imagObj Object = Float(0)
	err := ParseTupleAndKeywords(args, kwargs, "|OO", []string{"real", "imag"}, &realObj, &imagObj)
	if err != nil {
		return nil, err
	}
	if s, ok := realObj.(String); ok {
		if imagObj != Float(0) {
			return nil, ExceptionNewf(TypeError, "complex() can't take second arg if first is a string")
		}
		return complexFromString(string(s))
	}
	if b, ok := realObj.(Bytes); ok {
		if imagObj != Float(0) {
			return nil, ExceptionNewf(TypeError, "complex() can't take second arg if first is a string")
		}
		return complexFromString(string(b))
	}
	real, err := MakeFloat(realObj)
	if err != nil {
		return nil, err
	}
	imag, err := MakeFloat(imagObj)
	if err != nil {
		return nil, err
	}
	return Complex(complex(real.(Float), imag.(Float))), nil
}

// complexFromString parses a Python complex() string argument.
func complexFromString(text string) (Object, error) {
	s := strings.TrimSpace(text)
	if len(s) >= 2 && s[0] == '(' && s[len(s)-1] == ')' {
		s = strings.TrimSpace(s[1 : len(s)-1])
	}
	if s == "" {
		return nil, ExceptionNewf(ValueError, "complex() arg is a malformed string")
	}
	malformed := func() (Object, error) {
		return nil, ExceptionNewf(ValueError, "complex() arg is a malformed string")
	}
	lower := strings.ToLower(s)
	if !strings.HasSuffix(lower, "j") {
		f, err := strconv.ParseFloat(strings.ReplaceAll(s, " ", ""), 64)
		if err != nil {
			return malformed()
		}
		return Complex(complex(f, 0)), nil
	}
	body := s[:len(s)-1]
	// Find the last sign separating the real and imaginary parts, skipping
	// an exponent sign.
	split := -1
	for i := len(body) - 1; i > 0; i-- {
		c := body[i]
		if (c == '+' || c == '-') && body[i-1] != 'e' && body[i-1] != 'E' {
			split = i
			break
		}
	}
	var realPart, imagPart string
	if split < 0 {
		realPart = ""
		imagPart = body
	} else {
		realPart = body[:split]
		imagPart = body[split:]
	}
	real := 0.0
	if realPart != "" {
		f, err := strconv.ParseFloat(strings.ReplaceAll(realPart, " ", ""), 64)
		if err != nil {
			return malformed()
		}
		real = f
	}
	imag := 1.0
	switch strings.TrimSpace(imagPart) {
	case "":
		imag = 1.0
	case "+":
		imag = 1.0
	case "-":
		imag = -1.0
	default:
		f, err := strconv.ParseFloat(strings.ReplaceAll(imagPart, " ", ""), 64)
		if err != nil {
			return malformed()
		}
		imag = f
	}
	return Complex(complex(real, imag)), nil
}

// Convert an Object to an Complex
//
// Returns ok as to whether the conversion worked or not
func convertToComplex(other Object) (Complex, bool) {
	switch b := other.(type) {
	case Complex:
		return b, true
	case Float:
		return Complex(complex(b, 0)), true
	case Int:
		return Complex(complex(float64(b), 0)), true
	case Bool:
		if b {
			return Complex(1), true
		} else {
			return Complex(0), true
		}
	}
	return 0, false
}

// formatComplexPart formats one component of a complex number the way
// CPython 3.15's complex_repr does: short float repr with a trailing ".0"
// removed, inf/nan spelled lowercase.
func formatComplexPart(f float64) string {
	switch {
	case math.IsNaN(f):
		return "nan"
	case math.IsInf(f, 1):
		return "inf"
	case math.IsInf(f, -1):
		return "-inf"
	}
	s, err := Float(f).M__repr__()
	if err != nil {
		return fmt.Sprintf("%v", f)
	}
	text := string(s.(String))
	text = strings.TrimSuffix(text, ".0")
	return text
}

// M__str__ returns CPython's complex repr text.
func (a Complex) M__str__() (Object, error) {
	return a.M__repr__()
}

// M__repr__ returns CPython 3.15's complex number representation.
func (a Complex) M__repr__() (Object, error) {
	re := real(complex128(a))
	im := imag(complex128(a))
	reStr := formatComplexPart(re)
	imStr := formatComplexPart(im)
	negIm := math.Signbit(im) && !math.IsNaN(im)
	if re == 0 && !math.Signbit(re) {
		return String(imStr + "j"), nil
	}
	if negIm {
		return String("(" + reStr + imStr + "j)"), nil
	}
	return String("(" + reStr + "+" + imStr + "j)"), nil
}

func (a Complex) M__neg__() (Object, error) {
	return -a, nil
}

func (a Complex) M__pos__() (Object, error) {
	return a, nil
}

func (a Complex) M__abs__() (Object, error) {
	return Float(cmplx.Abs(complex128(a))), nil
}

func (a Complex) M__add__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		return Complex(a + b), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__radd__(other Object) (Object, error) {
	return a.M__add__(other)
}

func (a Complex) M__iadd__(other Object) (Object, error) {
	return a.M__add__(other)
}

func (a Complex) M__sub__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		return Complex(a - b), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__rsub__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		return Complex(b - a), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__isub__(other Object) (Object, error) {
	return a.M__sub__(other)
}

func (a Complex) M__mul__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		return Complex(a * b), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__rmul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

func (a Complex) M__imul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

func (a Complex) M__truediv__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		return Complex(a / b), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__rtruediv__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		return Complex(b / a), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__itruediv__(other Object) (Object, error) {
	return Complex(a).M__truediv__(other)
}

// Floor a complex number
func complexFloor(a Complex) Complex {
	return Complex(complex(math.Floor(real(a)), math.Floor(imag(a))))
}

func (a Complex) M__floordiv__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		return complexFloor(a / b), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__rfloordiv__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		return complexFloor(b / a), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__ifloordiv__(other Object) (Object, error) {
	return a.M__floordiv__(other)
}

// Does Mod of two floating point numbers
func complexDivMod(a, b Complex) (Complex, Complex) {
	q := complexFloor(a / b)
	r := a - Complex(q)*b
	return q, Complex(r)
}

func (a Complex) M__mod__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		_, r := complexDivMod(a, b)
		return r, nil
	}
	return NotImplemented, nil
}

func (a Complex) M__rmod__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		_, r := complexDivMod(b, a)
		return r, nil
	}
	return NotImplemented, nil
}

func (a Complex) M__imod__(other Object) (Object, error) {
	return a.M__mod__(other)
}

func (a Complex) M__divmod__(other Object) (Object, Object, error) {
	if b, ok := convertToComplex(other); ok {
		x, y := complexDivMod(a, b)
		return x, y, nil
	}
	return NotImplemented, None, nil
}

func (a Complex) M__rdivmod__(other Object) (Object, Object, error) {
	if b, ok := convertToComplex(other); ok {
		x, y := complexDivMod(b, a)
		return x, y, nil
	}
	return NotImplemented, None, nil
}

func (a Complex) M__pow__(other, modulus Object) (Object, error) {
	if modulus != None {
		return NotImplemented, nil
	}
	if b, ok := convertToComplex(other); ok {
		return Complex(cmplx.Pow(complex128(a), complex128(b))), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__rpow__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		return Complex(cmplx.Pow(complex128(b), complex128(a))), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__ipow__(other, modulus Object) (Object, error) {
	return a.M__pow__(other, modulus)
}

func (a Complex) M__int__() (Object, error) {
	if r, ok := convertToInt(a); ok {
		return r, nil
	}
	return CantConvert(a, "int")

}

func (a Complex) M__float__() (Object, error) {
	if r, ok := convertToFloat(a); ok {
		return r, nil
	}
	return CantConvert(a, "float")
}

func (a Complex) M__complex__() (Object, error) {
	return a, nil
}

// Rich comparison

func (a Complex) M__lt__(other Object) (Object, error) {
	if _, ok := convertToComplex(other); ok {
		return nil, ExceptionNewf(TypeError, "no ordering relation is defined for complex numbers")
	}
	return NotImplemented, nil
}

func (a Complex) M__le__(other Object) (Object, error) {
	return a.M__lt__(other)
}

func (a Complex) M__eq__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		return NewBool(a == b), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__ne__(other Object) (Object, error) {
	if b, ok := convertToComplex(other); ok {
		return NewBool(a != b), nil
	}
	return NotImplemented, nil
}

func (a Complex) M__gt__(other Object) (Object, error) {
	return a.M__lt__(other)
}

func (a Complex) M__ge__(other Object) (Object, error) {
	return a.M__lt__(other)
}

// Properties
func init() {
	ComplexType.Dict.Set("real", &Property{
		Fget: func(self Object) (Object, error) {
			return Float(real(self.(Complex))), nil
		},
	})
	ComplexType.Dict.Set("imag", &Property{
		Fget: func(self Object) (Object, error) {
			return Float(imag(self.(Complex))), nil
		},
	})
	ComplexType.Dict.Set("conjugate", MustNewMethod("conjugate", func(self Object) (Object, error) {
		cnj := cmplx.Conj(complex128(self.(Complex)))
		return Complex(cnj), nil
	}, 0, "conjugate() -> Returns the complex conjugate."))
	ComplexType.Dict.Set("__hash__", MustNewMethod("__hash__", func(self Object) (Object, error) {
		return Int(hashComplex(complex128(self.(Complex)))), nil
	}, 0, "Return hash(self)."))
}

// Check interface is satisfied
var _ floatArithmetic = Complex(complex(0, 0))
var _ richComparison = Complex(0)
