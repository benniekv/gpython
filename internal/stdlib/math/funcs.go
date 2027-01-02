// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Floating-point functions of the math module: fsum, frexp, ldexp, modf,
// pow, fmod, remainder and fma.

package math

import (
	"math"
	"math/big"

	"github.com/go-python/gpython/internal/pytypes"
)

// domainErr returns CPython's generic "math domain error".
func domainErr() error {
	return pytypes.ExceptionNewf(pytypes.ValueError, "math domain error")
}

// rangeErr returns CPython's generic "math range error".
func rangeErr() error {
	return pytypes.ExceptionNewf(pytypes.OverflowError, "math range error")
}

// mathFsum implements math.fsum(iterable).
func mathFsum(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkUnaryArgs("fsum", args, kwargs); err != nil {
		return nil, err
	}
	iter, err := pytypes.Iter(args[0])
	if err != nil {
		return nil, err
	}
	var (
		x, y, hi, yr, lo float64
		specialSum       float64
		infSum           float64
	)
	p := make([]float64, 0, 32)
	for {
		item, err := pytypes.Next(iter)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				break
			}
			return nil, err
		}
		x, err = realNumber(item)
		if err != nil {
			return nil, err
		}
		xsave := x
		i := 0
		for j := 0; j < len(p); j++ {
			y = p[j]
			if math.Abs(x) < math.Abs(y) {
				x, y = y, x
			}
			hi = x + y
			yr = hi - x
			lo = y - yr
			if lo != 0.0 {
				p[i] = lo
				i++
			}
			x = hi
		}
		p = p[:i]
		if x != 0.0 {
			if !isFinite(x) {
				if isFinite(xsave) {
					return nil, pytypes.ExceptionNewf(pytypes.OverflowError, "intermediate overflow in fsum")
				}
				if math.IsInf(xsave, 0) {
					infSum += xsave
				}
				specialSum += xsave
				p = p[:0]
			} else {
				p = append(p, x)
			}
		}
	}
	if specialSum != 0.0 {
		if math.IsNaN(infSum) {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "-inf + inf in fsum")
		}
		return pytypes.Float(specialSum), nil
	}
	hi = 0.0
	if len(p) > 0 {
		hi = p[len(p)-1]
		p = p[:len(p)-1]
		for len(p) > 0 {
			x = hi
			y = p[len(p)-1]
			p = p[:len(p)-1]
			hi = x + y
			yr = hi - x
			lo = y - yr
			if lo != 0.0 {
				break
			}
		}
		if len(p) > 0 && ((lo < 0.0 && p[len(p)-1] < 0.0) ||
			(lo > 0.0 && p[len(p)-1] > 0.0)) {
			y = lo * 2.0
			x = hi + y
			yr = x - hi
			if y == yr {
				hi = x
			}
		}
	}
	return pytypes.Float(hi), nil
}

// mathFrexp implements math.frexp(x).
func mathFrexp(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkUnaryArgs("frexp", args, kwargs); err != nil {
		return nil, err
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	exp := 0
	if !(math.IsNaN(x) || math.IsInf(x, 0) || x == 0) {
		x, exp = math.Frexp(x)
	}
	return pytypes.Tuple{pytypes.Float(x), pytypes.Int(exp)}, nil
}

// ldexpExp extracts the integer exponent argument of ldexp. It reports
// whether the argument is a Python int at all and clamps huge values like
// CPython's PyLong_AsLongAndOverflow.
func ldexpExp(obj pytypes.Object) (exp int64, ok bool) {
	switch v := obj.(type) {
	case pytypes.Int:
		return int64(v), true
	case pytypes.Bool:
		if v {
			return 1, true
		}
		return 0, true
	case *pytypes.BigInt:
		n := (*big.Int)(v)
		if n.IsInt64() {
			return n.Int64(), true
		}
		if n.Sign() < 0 {
			return math.MinInt64, true
		}
		return math.MaxInt64, true
	}
	return 0, false
}

// mathLdexp implements math.ldexp(x, i).
func mathLdexp(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkTwoArgs("ldexp", args, kwargs); err != nil {
		return nil, err
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	exp, ok := ldexpExp(args[1])
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Expected an int as second argument to ldexp.")
	}
	if x == 0 || !isFinite(x) {
		return pytypes.Float(x), nil
	}
	if exp > math.MaxInt32 {
		return nil, rangeErr()
	}
	if exp < math.MinInt32 {
		return pytypes.Float(math.Copysign(0, x)), nil
	}
	r := math.Ldexp(x, int(exp))
	if math.IsInf(r, 0) {
		return nil, rangeErr()
	}
	return pytypes.Float(r), nil
}

// mathModf implements math.modf(x).
func mathModf(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkUnaryArgs("modf", args, kwargs); err != nil {
		return nil, err
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	if math.IsInf(x, 0) {
		return pytypes.Tuple{pytypes.Float(math.Copysign(0, x)), pytypes.Float(x)}, nil
	}
	if math.IsNaN(x) {
		return pytypes.Tuple{pytypes.Float(x), pytypes.Float(x)}, nil
	}
	integer, frac := math.Modf(x)
	return pytypes.Tuple{pytypes.Float(frac), pytypes.Float(integer)}, nil
}

// mathFmod implements math.fmod(x, y).
func mathFmod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkTwoArgs("fmod", args, kwargs); err != nil {
		return nil, err
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	y, err := realNumber(args[1])
	if err != nil {
		return nil, err
	}
	if math.IsInf(y, 0) && isFinite(x) {
		return pytypes.Float(x), nil
	}
	r := math.Mod(x, y)
	if math.IsNaN(r) && !math.IsNaN(x) && !math.IsNaN(y) {
		return nil, domainErr()
	}
	return pytypes.Float(r), nil
}

// mathPow implements math.pow(x, y).
func mathPow(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkTwoArgs("pow", args, kwargs); err != nil {
		return nil, err
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	y, err := realNumber(args[1])
	if err != nil {
		return nil, err
	}
	var r float64
	if !isFinite(x) || !isFinite(y) {
		switch {
		case math.IsNaN(x):
			if y == 0 {
				r = 1
			} else {
				r = x
			}
		case math.IsNaN(y):
			if x == 1 {
				r = 1
			} else {
				r = y
			}
		case math.IsInf(x, 0):
			oddY := isFinite(y) && math.Mod(math.Abs(y), 2.0) == 1.0
			switch {
			case y > 0:
				if oddY {
					r = x
				} else {
					r = math.Abs(x)
				}
			case y == 0:
				r = 1
			default:
				if oddY {
					r = math.Copysign(0, x)
				} else {
					r = 0
				}
			}
		default:
			if math.Abs(x) == 1.0 {
				r = 1
			} else if y > 0 && math.Abs(x) > 1.0 {
				r = y
			} else if y < 0 && math.Abs(x) < 1.0 {
				r = -y
			} else {
				r = 0
			}
		}
		return pytypes.Float(r), nil
	}
	r = math.Pow(x, y)
	if !isFinite(r) {
		if math.IsNaN(r) {
			return nil, domainErr()
		}
		if math.IsInf(r, 0) {
			if x == 0 {
				return nil, domainErr()
			}
			return nil, rangeErr()
		}
	}
	return pytypes.Float(r), nil
}

// mRemainder implements CPython's IEEE-754 remainder.
func mRemainder(x, y float64) float64 {
	if isFinite(x) && isFinite(y) {
		if y == 0.0 {
			return math.NaN()
		}
		absx := math.Abs(x)
		absy := math.Abs(y)
		m := math.Mod(absx, absy)
		c := absy - m
		var r float64
		switch {
		case m < c:
			r = m
		case m > c:
			r = -c
		default:
			r = m - 2.0*math.Mod(0.5*(absx-m), absy)
		}
		return math.Copysign(1.0, x) * r
	}
	switch {
	case math.IsNaN(x):
		return x
	case math.IsNaN(y):
		return y
	case math.IsInf(x, 0):
		return math.NaN()
	default:
		return x
	}
}

// mathFma implements math.fma(x, y, z).
func mathFma(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "math.fma() takes no keyword arguments")
	}
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "fma expected 3 arguments, got %d", len(args))
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	y, err := realNumber(args[1])
	if err != nil {
		return nil, err
	}
	z, err := realNumber(args[2])
	if err != nil {
		return nil, err
	}
	r := math.FMA(x, y, z)
	if isFinite(r) {
		return pytypes.Float(r), nil
	}
	if math.IsNaN(r) {
		if !math.IsNaN(x) && !math.IsNaN(y) && !math.IsNaN(z) {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "invalid operation in fma")
		}
	} else if isFinite(x) && isFinite(y) && isFinite(z) {
		return nil, pytypes.ExceptionNewf(pytypes.OverflowError, "overflow in fma")
	}
	return pytypes.Float(r), nil
}

// mathFmax implements math.fmax(x, y).
func mathFmax(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "math.fmax() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "fmax expected 2 arguments, got %d", len(args))
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	y, err := realNumber(args[1])
	if err != nil {
		return nil, err
	}
	if math.IsNaN(x) {
		return pytypes.Float(y), nil
	}
	if math.IsNaN(y) {
		return pytypes.Float(x), nil
	}
	if x == 0 && y == 0 {
		// fmax(+0, -0) is +0.
		if !math.Signbit(x) {
			return pytypes.Float(x), nil
		}
		return pytypes.Float(y), nil
	}
	if x > y {
		return pytypes.Float(x), nil
	}
	return pytypes.Float(y), nil
}

// mathFmin implements math.fmin(x, y).
func mathFmin(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "math.fmin() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "fmin expected 2 arguments, got %d", len(args))
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	y, err := realNumber(args[1])
	if err != nil {
		return nil, err
	}
	if math.IsNaN(x) {
		return pytypes.Float(y), nil
	}
	if math.IsNaN(y) {
		return pytypes.Float(x), nil
	}
	if x == 0 && y == 0 {
		// fmin(+0, -0) is -0.
		if math.Signbit(x) {
			return pytypes.Float(x), nil
		}
		return pytypes.Float(y), nil
	}
	if x < y {
		return pytypes.Float(x), nil
	}
	return pytypes.Float(y), nil
}
