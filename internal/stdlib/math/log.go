// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Logarithms and the gamma functions of the math module.

package math

import (
	"math"
	"math/big"

	"github.com/go-python/gpython/internal/pytypes"
)

// positiveInputErr is CPython's integer-path log error.
func positiveInputErr() error {
	return pytypes.ExceptionNewf(pytypes.ValueError, "expected a positive input")
}

// logHelperInt computes fn(log) for a Python integer without converting to
// float when the value would overflow.
func logHelperInt(obj pytypes.Object, fn func(float64) float64) (float64, error) {
	switch v := obj.(type) {
	case pytypes.Int:
		if v <= 0 {
			return 0, positiveInputErr()
		}
		return fn(float64(v)), nil
	case pytypes.Bool:
		if !v {
			return 0, positiveInputErr()
		}
		return fn(1), nil
	case *pytypes.BigInt:
		n := (*big.Int)(v)
		if n.Sign() <= 0 {
			return 0, positiveInputErr()
		}
		f, err := bigIntToFloat(n)
		if err == nil {
			return fn(f), nil
		}
		// The integer is too large for a float: split it as m * 2**e.
		mant := new(big.Float).SetInt(n)
		frac := new(big.Float)
		e := mant.MantExp(frac)
		m, _ := frac.Float64()
		return math.FMA(fn(2.0), float64(e), fn(m)), nil
	}
	return 0, nil
}

// logHelper implements CPython's loghelper: integers use logHelperInt and
// everything else goes through math_1's checks with the positive-input
// message.
func logHelper(obj pytypes.Object, fn func(float64) float64) (float64, error) {
	switch obj.(type) {
	case pytypes.Int, pytypes.Bool, *pytypes.BigInt:
		return logHelperInt(obj, fn)
	}
	x, err := realNumber(obj)
	if err != nil {
		return 0, err
	}
	r := fn(x)
	if math.IsNaN(r) && !math.IsNaN(x) {
		return 0, domainError(x, "expected a positive input, got %s")
	}
	if math.IsInf(r, 0) && isFinite(x) {
		return 0, domainError(x, "expected a positive input, got %s")
	}
	return r, nil
}

// mathLog implements math.log(x[, base]).
func mathLog(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "math.log() takes no keyword arguments")
	}
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "log expected at least 1 argument, got %d", len(args))
	}
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "log expected at most 2 arguments, got %d", len(args))
	}
	num, err := logHelper(args[0], math.Log)
	if err != nil {
		return nil, err
	}
	if len(args) == 1 {
		return pytypes.Float(num), nil
	}
	den, err := logHelper(args[1], math.Log)
	if err != nil {
		return nil, err
	}
	// SMOKE-FIX: math.log(8.0, 1.0) raised ZeroDivisionError "float division
	// by zero" through TrueDiv; CPython's math_log checks for a zero
	// denominator and raises "division by zero".
	if den == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ZeroDivisionError, "division by zero")
	}
	return pytypes.Float(num / den), nil
}

// mathLog2 implements math.log2(x).
func mathLog2(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkUnaryArgs("log2", args, kwargs); err != nil {
		return nil, err
	}
	r, err := logHelper(args[0], math.Log2)
	if err != nil {
		return nil, err
	}
	return pytypes.Float(r), nil
}

// mathLog10 implements math.log10(x).
func mathLog10(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkUnaryArgs("log10", args, kwargs); err != nil {
		return nil, err
	}
	r, err := logHelper(args[0], math.Log10)
	if err != nil {
		return nil, err
	}
	return pytypes.Float(r), nil
}

// FIXME phase 61: math.gamma/lgamma use Go's math.Gamma/Lgamma, which differ
// from CPython 3.15's libm m_tgamma/m_lgamma by 1-2 ulp on some inputs (for
// example gamma(1.5) and lgamma(0.5)); the error paths and Oracle probe values
// match, the last-bit results do not have a later owning phase.
//
// gammaInvalid reports CPython's gamma/lgamma domain error for x.
func gammaInvalid(x float64) error {
	msg := "expected a noninteger or positive integer, got " + floatRepr(x)
	return pytypes.ExceptionNewf(pytypes.ValueError, "%s", msg)
}

// mathGamma implements math.gamma(x).
func mathGamma(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkUnaryArgs("gamma", args, kwargs); err != nil {
		return nil, err
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	if math.IsNaN(x) {
		return pytypes.Float(x), nil
	}
	if math.IsInf(x, 0) {
		if x > 0 {
			return pytypes.Float(x), nil
		}
		return nil, gammaInvalid(x)
	}
	if x == 0 || (x == math.Floor(x) && x < 0) {
		return nil, gammaInvalid(x)
	}
	if math.Abs(x) < 1e-20 {
		r := 1.0 / x
		if math.IsInf(r, 0) {
			return nil, rangeErr()
		}
		return pytypes.Float(r), nil
	}
	if math.Abs(x) > 200 {
		if x < 0 {
			return pytypes.Float(0.0 / mSinPi(x)), nil
		}
		return nil, rangeErr()
	}
	r := math.Gamma(x)
	if math.IsNaN(r) && !math.IsNaN(x) {
		return nil, gammaInvalid(x)
	}
	if math.IsInf(r, 0) && isFinite(x) {
		return nil, rangeErr()
	}
	return pytypes.Float(r), nil
}

// mSinPi computes sin(pi*x) for finite x, used by the large-argument gamma
// reflection path.
func mSinPi(x float64) float64 {
	y := math.Mod(math.Abs(x), 2.0)
	n := int(math.Round(2.0 * y))
	var r float64
	switch n {
	case 0:
		r = math.Sin(math.Pi * y)
	case 1:
		r = math.Cos(math.Pi * (y - 0.5))
	case 2:
		r = math.Sin(math.Pi * (1.0 - y))
	case 3:
		r = -math.Cos(math.Pi * (y - 1.5))
	default:
		r = math.Sin(math.Pi * (y - 2.0))
	}
	return math.Copysign(1.0, x) * r
}

// mathLgamma implements math.lgamma(x).
func mathLgamma(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkUnaryArgs("lgamma", args, kwargs); err != nil {
		return nil, err
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	if math.IsNaN(x) {
		return pytypes.Float(x), nil
	}
	if math.IsInf(x, 0) {
		return pytypes.Float(math.Inf(1)), nil
	}
	if x == math.Floor(x) && x <= 2.0 {
		if x <= 0 {
			return nil, gammaInvalid(x)
		}
		return pytypes.Float(0), nil
	}
	absx := math.Abs(x)
	if absx < 1e-20 {
		return pytypes.Float(-math.Log(absx)), nil
	}
	r, _ := math.Lgamma(x)
	if math.IsInf(r, 0) && isFinite(x) {
		return nil, rangeErr()
	}
	return pytypes.Float(r), nil
}
