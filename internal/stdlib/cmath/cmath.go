// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package cmath implements the CPython 3.15 cmath module: the C99 Annex G
// complex functions with CPython's special-value tables, argument-clinic
// error texts and domain/range errors.
//
// FIXME phase 61: Go's math.Sin/Cos/Hypot/Log differ from CPython 3.15's libm
// by 1-2 ulp on some arguments, so a few transcendental results differ in the
// last bit (for example polar(2+3j) and exp(i*pi)); the differential probe
// checks exact values and formats transcendental results to 12 significant
// digits. No later phase owns a libm port.

package cmath

import (
	"math"
	"math/big"

	"github.com/go-python/gpython/internal/pytypes"
)

// moduleDoc is CPython 3.15.3's cmath.__doc__.
const moduleDoc = "This module provides access to mathematical functions for complex\nnumbers."

// Constants mirroring CPython's cmathmodule.c.
const (
	cmScaleUp   = 53
	cmScaleDown = -27
	dblMin      = 2.2250738585072014e-308
)

// Values derived at init like CPython's CM_* macros.
var (
	cmLargeDouble     = math.MaxFloat64 / 4.0
	cmSqrtLargeDouble = math.Sqrt(cmLargeDouble)
	cmLogLargeDouble  = math.Log(cmLargeDouble)
	cmSqrtDblMin      = math.Sqrt(dblMin)
)

// cErr is the errno-like result of a C99 complex function.
type cErr int

const (
	noErr cErr = iota
	domainErrC
	rangeErrC
)

// specialType classifies a double for the 7x7 C99 special-value tables.
func specialType(d float64) int {
	if !math.IsInf(d, 0) && !math.IsNaN(d) {
		if d != 0 {
			if !math.Signbit(d) {
				return 4 // ST_POS
			}
			return 1 // ST_NEG
		}
		if !math.Signbit(d) {
			return 3 // ST_PZERO
		}
		return 2 // ST_NZERO
	}
	if math.IsNaN(d) {
		return 6 // ST_NAN
	}
	if math.Signbit(d) {
		return 0 // ST_NINF
	}
	return 5 // ST_PINF
}

// specialValue returns the C99 special-value entry when either component is
// non-finite.
func specialValue(table *[7][7][2]float64, z complex128) (complex128, bool) {
	re, im := real(z), imag(z)
	if !math.IsInf(re, 0) && !math.IsNaN(re) && !math.IsInf(im, 0) && !math.IsNaN(im) {
		return 0, false
	}
	v := table[specialType(re)][specialType(im)]
	return complex(v[0], v[1]), true
}

// cSqrt implements cmath_sqrt_impl.
func cSqrt(z complex128) complex128 {
	if v, ok := specialValue(&sqrtSpecialValues, z); ok {
		return v
	}
	re, im := real(z), imag(z)
	if re == 0 && im == 0 {
		return complex(0, im)
	}
	ax, ay := math.Abs(re), math.Abs(im)
	var s float64
	if ax < dblMin && ay < dblMin {
		ax = math.Ldexp(ax, cmScaleUp)
		s = math.Ldexp(math.Sqrt(ax+math.Hypot(ax, math.Ldexp(ay, cmScaleUp))), cmScaleDown)
	} else {
		ax /= 8
		s = 2 * math.Sqrt(ax+math.Hypot(ax, ay/8))
	}
	d := ay / (2 * s)
	if re >= 0 {
		return complex(s, math.Copysign(d, im))
	}
	return complex(d, math.Copysign(s, im))
}

// cLog implements c_log.
func cLog(z complex128) (complex128, cErr) {
	if v, ok := specialValue(&logSpecialValues, z); ok {
		return v, noErr
	}
	re, im := real(z), imag(z)
	ax, ay := math.Abs(re), math.Abs(im)
	var rr, ri float64
	if ax > cmLargeDouble || ay > cmLargeDouble {
		rr = math.Log(math.Hypot(ax/2, ay/2)) + math.Ln2
	} else if ax < dblMin && ay < dblMin {
		if ax > 0 || ay > 0 {
			rr = math.Log(math.Hypot(math.Ldexp(ax, 53), math.Ldexp(ay, 53))) - 53*math.Ln2
		} else {
			return complex(math.Inf(-1), math.Atan2(im, re)), domainErrC
		}
	} else {
		h := math.Hypot(ax, ay)
		if h >= 0.71 && h <= 1.73 {
			am, an := ax, ay
			if ay > ax {
				am, an = ay, ax
			}
			rr = math.Log1p((am-1)*(am+1)+an*an) / 2
		} else {
			rr = math.Log(h)
		}
	}
	ri = math.Atan2(im, re)
	return complex(rr, ri), noErr
}

// realNumberC converts a real object with CPython's float conversion errors.
func realNumberC(obj pytypes.Object) (float64, error) {
	switch v := obj.(type) {
	case pytypes.Float:
		return float64(v), nil
	case pytypes.Int:
		return float64(v), nil
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case *pytypes.BigInt:
		f, _ := new(big.Float).SetInt((*big.Int)(v)).Float64()
		if math.IsInf(f, 0) {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError, "int too large to convert to float")
		}
		return f, nil
	case pytypes.Complex:
		return 0, pytypes.ExceptionNewf(pytypes.TypeError, "must be real number, not %s", obj.Type().Name)
	}
	if f, ok := obj.(pytypes.I__float__); ok {
		res, err := f.M__float__()
		if err == nil && res != pytypes.NotImplemented {
			if fv, ok := res.(pytypes.Float); ok {
				return float64(fv), nil
			}
			return 0, pytypes.ExceptionNewf(pytypes.TypeError, "%s.__float__() must return a float, not %s",
				obj.Type().Name, res.Type().Name)
		}
		if err != nil {
			return 0, err
		}
	}
	if res, ok, err := pytypes.TypeCall0(obj, "__float__"); ok {
		if err != nil {
			return 0, err
		}
		if res != pytypes.NotImplemented {
			if fv, ok := res.(pytypes.Float); ok {
				return float64(fv), nil
			}
			return 0, pytypes.ExceptionNewf(pytypes.TypeError, "%s.__float__() must return a float, not %s",
				obj.Type().Name, res.Type().Name)
		}
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError, "must be real number, not %s", obj.Type().Name)
}

// asComplex converts obj to a complex128 like PyComplex_AsCComplex.
func asComplex(obj pytypes.Object) (complex128, error) {
	if c, ok := obj.(pytypes.Complex); ok {
		return complex128(c), nil
	}
	// SMOKE-FIX: cmath.sqrt(BadComplexReturn()) said "must be real number,
	// not BadComplexReturn" when __complex__ returned a str; CPython reports
	// the __complex__ return type error instead of falling through.
	if c, ok := obj.(pytypes.I__complex__); ok {
		res, err := c.M__complex__()
		if err != nil {
			return 0, err
		}
		if res != pytypes.NotImplemented {
			if cv, ok := res.(pytypes.Complex); ok {
				return complex128(cv), nil
			}
			return 0, pytypes.ExceptionNewf(pytypes.TypeError, "%s.__complex__() must return a complex, not %s", obj.Type().Name, res.Type().Name)
		}
	}
	if res, ok, err := pytypes.TypeCall0(obj, "__complex__"); ok {
		if err != nil {
			return 0, err
		}
		if res != pytypes.NotImplemented {
			if cv, ok := res.(pytypes.Complex); ok {
				return complex128(cv), nil
			}
			return 0, pytypes.ExceptionNewf(pytypes.TypeError, "%s.__complex__() must return a complex, not %s", obj.Type().Name, res.Type().Name)
		}
	}
	f, err := realNumberC(obj)
	if err != nil {
		return 0, err
	}
	return complex(f, 0), nil
}

// errResult converts a cErr into the Python exception CPython raises.
func errResult(e cErr) error {
	switch e {
	case domainErrC:
		return pytypes.ExceptionNewf(pytypes.ValueError, "math domain error")
	case rangeErrC:
		return pytypes.ExceptionNewf(pytypes.OverflowError, "math range error")
	}
	return nil
}

// checkUnaryC enforces the one-argument, no-keyword contract.
func checkUnaryC(name string, args pytypes.Tuple, kwargs pytypes.StringDict) error {
	if kwargs.Len() != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "cmath.%s() takes no keyword arguments", name)
	}
	if len(args) != 1 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "cmath.%s() takes exactly one argument (%d given)", name, len(args))
	}
	return nil
}

// unaryMethod builds a complex->complex method.
func unaryMethod(name string, doc string, impl func(complex128) (complex128, cErr)) *pytypes.Method {
	fn := func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if err := checkUnaryC(name, args, kwargs); err != nil {
			return nil, err
		}
		z, err := asComplex(args[0])
		if err != nil {
			return nil, err
		}
		r, e := impl(z)
		if err := errResult(e); err != nil {
			return nil, err
		}
		return pytypes.Complex(r), nil
	}
	return pytypes.MustNewMethod(name, fn, 0, doc)
}

// unaryFloatMethod builds a complex->float method.
func unaryFloatMethod(name string, doc string, impl func(complex128) (float64, cErr)) *pytypes.Method {
	fn := func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if err := checkUnaryC(name, args, kwargs); err != nil {
			return nil, err
		}
		z, err := asComplex(args[0])
		if err != nil {
			return nil, err
		}
		r, e := impl(z)
		if err := errResult(e); err != nil {
			return nil, err
		}
		return pytypes.Float(r), nil
	}
	return pytypes.MustNewMethod(name, fn, 0, doc)
}

// unaryBoolMethod builds a complex->bool method.
func unaryBoolMethod(name string, doc string, impl func(complex128) bool) *pytypes.Method {
	fn := func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if err := checkUnaryC(name, args, kwargs); err != nil {
			return nil, err
		}
		z, err := asComplex(args[0])
		if err != nil {
			return nil, err
		}
		return pytypes.NewBool(impl(z)), nil
	}
	return pytypes.MustNewMethod(name, fn, 0, doc)
}

// init registers the cmath module.
func init() {
	methods := []*pytypes.Method{
		unaryMethod("acos", cmathDocs["acos"], cAcos),
		unaryMethod("acosh", cmathDocs["acosh"], cAcosh),
		unaryMethod("asin", cmathDocs["asin"], cAsin),
		unaryMethod("asinh", cmathDocs["asinh"], cAsinh),
		unaryMethod("atan", cmathDocs["atan"], cAtan),
		unaryMethod("atanh", cmathDocs["atanh"], cAtanh),
		unaryMethod("cos", cmathDocs["cos"], cCos),
		unaryMethod("cosh", cmathDocs["cosh"], cCosh),
		unaryMethod("exp", cmathDocs["exp"], cExp),
		cmathLogMethod(),
		unaryMethod("log10", cmathDocs["log10"], cLog10),
		unaryMethod("sin", cmathDocs["sin"], cSin),
		unaryMethod("sinh", cmathDocs["sinh"], cSinh),
		unaryMethod("sqrt", cmathDocs["sqrt"], func(z complex128) (complex128, cErr) { return cSqrt(z), noErr }),
		unaryMethod("tan", cmathDocs["tan"], cTan),
		unaryMethod("tanh", cmathDocs["tanh"], cTanh),
		unaryFloatMethod("phase", cmathDocs["phase"], cPhase),
		cmathPolarMethod(),
		cmathRectMethod(),
		cmathIscloseMethod(),
		unaryBoolMethod("isfinite", cmathDocs["isfinite"], cIsFinite),
		unaryBoolMethod("isinf", cmathDocs["isinf"], cIsInf),
		unaryBoolMethod("isnan", cmathDocs["isnan"], cIsNaN),
	}
	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "cmath",
			Doc:  moduleDoc,
		},
		Globals: pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "pi", Value: pytypes.Float(math.Pi)},
			pytypes.DictItem{Key: "e", Value: pytypes.Float(math.E)},
			pytypes.DictItem{Key: "tau", Value: pytypes.Float(2 * math.Pi)},
			pytypes.DictItem{Key: "inf", Value: pytypes.Float(math.Inf(1))},
			pytypes.DictItem{Key: "infj", Value: pytypes.Complex(complex(0, math.Inf(1)))},
			pytypes.DictItem{Key: "nan", Value: pytypes.Float(math.NaN())},
			pytypes.DictItem{Key: "nanj", Value: pytypes.Complex(complex(0, math.NaN()))},
		),
		Methods: methods,
	})
}
