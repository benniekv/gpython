// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The remaining cmath functions: log with a base, polar/rect conversions,
// phase, the predicates and isclose.

package cmath

import (
	"math"

	"github.com/go-python/gpython/internal/pytypes"
)

// cQuot implements CPython's _Py_c_quot Smith division with C99 recovery.
func cQuot(a, b complex128) (complex128, cErr) {
	ar, ai := real(a), imag(a)
	br, bi := real(b), imag(b)
	absBr, absBi := math.Abs(br), math.Abs(bi)
	var rr, ri float64
	e := noErr
	switch {
	case absBr >= absBi:
		if absBr == 0 {
			e = domainErrC
			rr, ri = 0, 0
		} else {
			ratio := bi / br
			denom := br + bi*ratio
			rr = (ar + ai*ratio) / denom
			ri = (ai - ar*ratio) / denom
		}
	case absBi >= absBr:
		ratio := br / bi
		denom := br*ratio + bi
		rr = (ar*ratio + ai) / denom
		ri = (ai*ratio - ar) / denom
	default:
		rr, ri = math.NaN(), math.NaN()
	}
	if math.IsNaN(rr) && math.IsNaN(ri) {
		if (math.IsInf(ar, 0) || math.IsInf(ai, 0)) && isFiniteD(br) && isFiniteD(bi) {
			x := math.Copysign(boolToFloat(math.IsInf(ar, 0)), ar)
			y := math.Copysign(boolToFloat(math.IsInf(ai, 0)), ai)
			rr = math.Inf(1) * (x*br + y*bi)
			ri = math.Inf(1) * (y*br - x*bi)
		} else if (math.IsInf(absBr, 0) || math.IsInf(absBi, 0)) && isFiniteD(ar) && isFiniteD(ai) {
			x := math.Copysign(boolToFloat(math.IsInf(br, 0)), br)
			y := math.Copysign(boolToFloat(math.IsInf(bi, 0)), bi)
			rr = 0 * (ar*x + ai*y)
			ri = 0 * (ai*x - ar*y)
		}
	}
	return complex(rr, ri), e
}

// boolToFloat returns 1 for true and 0 for false.
func boolToFloat(b bool) float64 {
	if b {
		return 1
	}
	return 0
}

// cAbs implements CPython's _Py_c_abs and its ERANGE condition.
func cAbs(z complex128) (float64, cErr) {
	zr, zi := real(z), imag(z)
	if !isFiniteD(zr) || !isFiniteD(zi) {
		if math.IsInf(zr, 0) {
			return math.Abs(zr), noErr
		}
		if math.IsInf(zi, 0) {
			return math.Abs(zi), noErr
		}
		return math.NaN(), noErr
	}
	r := math.Hypot(zr, zi)
	if !isFiniteD(r) {
		return r, rangeErrC
	}
	return r, noErr
}

// cmathLogMethod builds cmath.log(z[, base]).
func cmathLogMethod() *pytypes.Method {
	fn := func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if kwargs.Len() != 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cmath.log() takes no keyword arguments")
		}
		if len(args) < 1 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "log expected at least 1 argument, got %d", len(args))
		}
		if len(args) > 2 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "log expected at most 2 arguments, got %d", len(args))
		}
		x, err := asComplex(args[0])
		if err != nil {
			return nil, err
		}
		r, e := cLog(x)
		if len(args) == 2 {
			yObj, err := asComplex(args[1])
			if err != nil {
				return nil, err
			}
			y, e2 := cLog(yObj)
			e = e2
			r, e3 := cQuot(r, y)
			if e3 != noErr {
				e = e3
			}
			if err := errResult(e); err != nil {
				return nil, err
			}
			return pytypes.Complex(r), nil
		}
		if err := errResult(e); err != nil {
			return nil, err
		}
		return pytypes.Complex(r), nil
	}
	return pytypes.MustNewMethod("log", fn, 0, cmathDocs["log"])
}

// cPhase implements cmath.phase.
func cPhase(z complex128) (float64, cErr) {
	return math.Atan2(imag(z), real(z)), noErr
}

// cmathPolarMethod builds cmath.polar(z).
func cmathPolarMethod() *pytypes.Method {
	fn := func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if err := checkUnaryC("polar", args, kwargs); err != nil {
			return nil, err
		}
		z, err := asComplex(args[0])
		if err != nil {
			return nil, err
		}
		phi := math.Atan2(imag(z), real(z))
		r, e := cAbs(z)
		if err := errResult(e); err != nil {
			return nil, err
		}
		return pytypes.Tuple{pytypes.Float(r), pytypes.Float(phi)}, nil
	}
	return pytypes.MustNewMethod("polar", fn, 0, cmathDocs["polar"])
}

// cmathRectMethod builds cmath.rect(r, phi).
func cmathRectMethod() *pytypes.Method {
	fn := func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if kwargs.Len() != 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cmath.rect() takes no keyword arguments")
		}
		if len(args) != 2 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "rect expected 2 arguments, got %d", len(args))
		}
		r, err := realNumberC(args[0])
		if err != nil {
			return nil, err
		}
		phi, err := realNumberC(args[1])
		if err != nil {
			return nil, err
		}
		var zr, zi float64
		var e cErr
		if !isFiniteD(r) || !isFiniteD(phi) {
			if math.IsInf(r, 0) && isFiniteD(phi) && phi != 0 {
				if r > 0 {
					zr = math.Copysign(math.Inf(1), math.Cos(phi))
					zi = math.Copysign(math.Inf(1), math.Sin(phi))
				} else {
					zr = -math.Copysign(math.Inf(1), math.Cos(phi))
					zi = -math.Copysign(math.Inf(1), math.Sin(phi))
				}
			} else {
				v := rectSpecialValues[specialType(r)][specialType(phi)]
				zr, zi = v[0], v[1]
			}
			if r != 0 && !math.IsNaN(r) && math.IsInf(phi, 0) {
				e = domainErrC
			}
		} else if phi == 0.0 {
			zr = r
			zi = r * phi
		} else {
			zr = r * math.Cos(phi)
			zi = r * math.Sin(phi)
		}
		if err := errResult(e); err != nil {
			return nil, err
		}
		return pytypes.Complex(complex(zr, zi)), nil
	}
	return pytypes.MustNewMethod("rect", fn, 0, cmathDocs["rect"])
}

// cIsFinite implements cmath.isfinite.
func cIsFinite(z complex128) bool {
	return isFiniteD(real(z)) && isFiniteD(imag(z))
}

// cIsInf implements cmath.isinf.
func cIsInf(z complex128) bool {
	return math.IsInf(real(z), 0) || math.IsInf(imag(z), 0)
}

// cIsNaN implements cmath.isnan.
func cIsNaN(z complex128) bool {
	return math.IsNaN(real(z)) || math.IsNaN(imag(z))
}

// cmathIscloseMethod builds cmath.isclose(a, b, *, rel_tol=1e-09, abs_tol=0.0).
func cmathIscloseMethod() *pytypes.Method {
	fn := func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		// SMOKE-FIX: cmath.isclose with five arguments said "takes exactly 2
		// positional arguments (5 given)"; CPython's argument clinic reports
		// "takes at most 4 arguments (5 given)" once the total argument count
		// exceeds a, b, rel_tol, abs_tol.
		if len(args) > 4 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "isclose() takes at most 4 arguments (%d given)", len(args))
		}
		if len(args) > 2 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "isclose() takes exactly 2 positional arguments (%d given)", len(args))
		}
		var aObj, bObj, relObj, absObj pytypes.Object
		if len(args) >= 1 {
			aObj = args[0]
		}
		if len(args) >= 2 {
			bObj = args[1]
		}
		var unexpected string
		for _, item := range kwargs.Items() {
			switch item.Key {
			case "a":
				if aObj != nil {
					return nil, pytypes.ExceptionNewf(pytypes.TypeError, "argument for isclose() given by name ('a') and position (1)")
				}
				aObj = item.Value
			case "b":
				if bObj != nil {
					return nil, pytypes.ExceptionNewf(pytypes.TypeError, "argument for isclose() given by name ('b') and position (2)")
				}
				bObj = item.Value
			case "rel_tol":
				relObj = item.Value
			case "abs_tol":
				absObj = item.Value
			default:
				if unexpected == "" {
					unexpected = item.Key
				}
			}
		}
		if aObj == nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "isclose() missing required argument 'a' (pos 1)")
		}
		if bObj == nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "isclose() missing required argument 'b' (pos 2)")
		}
		if unexpected != "" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "isclose() got an unexpected keyword argument '%s'", unexpected)
		}
		a, err := asComplex(aObj)
		if err != nil {
			return nil, err
		}
		b, err := asComplex(bObj)
		if err != nil {
			return nil, err
		}
		relTol, absTol := 1e-09, 0.0
		if relObj != nil {
			relTol, err = realNumberC(relObj)
			if err != nil {
				return nil, err
			}
		}
		if absObj != nil {
			absTol, err = realNumberC(absObj)
			if err != nil {
				return nil, err
			}
		}
		if relTol < 0.0 || absTol < 0.0 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "tolerances must be non-negative")
		}
		if real(a) == real(b) && imag(a) == imag(b) {
			return pytypes.True, nil
		}
		if math.IsInf(real(a), 0) || math.IsInf(imag(a), 0) || math.IsInf(real(b), 0) || math.IsInf(imag(b), 0) {
			return pytypes.False, nil
		}
		diff := math.Hypot(real(a)-real(b), imag(a)-imag(b))
		absB := math.Hypot(real(b), imag(b))
		absA := math.Hypot(real(a), imag(a))
		ok := diff <= relTol*absB || diff <= relTol*absA || diff <= absTol
		return pytypes.NewBool(ok), nil
	}
	return pytypes.MustNewMethod("isclose", fn, 0, cmathDocs["isclose"])
}
