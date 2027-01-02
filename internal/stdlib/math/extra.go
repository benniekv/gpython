// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Vector norms and tolerance checks of the math module: hypot, dist,
// isclose, plus the compensated arithmetic they share.

package math

import (
	"math"

	"github.com/go-python/gpython/internal/pytypes"
)

// doubleLength is a double-double pair hi+lo as used by CPython's hypot.
type doubleLength struct {
	hi, lo float64
}

// dlFastSum is CPython's dl_fast_sum: a compensated sum assuming |a| >= |b|.
func dlFastSum(a, b float64) doubleLength {
	x := a + b
	y := (a - x) + b
	return doubleLength{x, y}
}

// dlSum is CPython's dl_sum: the error-free transformation of a sum.
func dlSum(a, b float64) doubleLength {
	x := a + b
	z := x - a
	y := (a - (x - z)) + (b - z)
	return doubleLength{x, y}
}

// dlMul is CPython's dl_mul using a single-rounding FMA.
func dlMul(x, y float64) doubleLength {
	z := x * y
	zz := math.FMA(x, y, -z)
	return doubleLength{z, zz}
}

// tripleLength is a triple-double accumulator used by sumprod.
type tripleLength struct {
	hi, lo, tiny float64
}

// tlFma is CPython's tl_fma: update a triple-length accumulator with x*y.
func tlFma(x, y float64, total tripleLength) tripleLength {
	pr := dlMul(x, y)
	sm := dlSum(total.hi, pr.hi)
	r1 := dlSum(total.lo, pr.lo)
	r2 := dlSum(r1.hi, sm.lo)
	return tripleLength{sm.hi, r2.hi, total.tiny + r1.lo + r2.lo}
}

// tlToD collapses a triple-length accumulator back to a float64.
func tlToD(total tripleLength) float64 {
	last := dlSum(total.lo, total.hi)
	return total.tiny + last.lo + last.hi
}

// dblMin is C DBL_MIN, the smallest positive normal float64.
const dblMin = 2.2250738585072014e-308

// vectorNorm implements CPython's vector_norm for a slice of magnitudes.
func vectorNorm(vec []float64, maxv float64, foundNaN bool) float64 {
	if math.IsInf(maxv, 0) {
		return maxv
	}
	if foundNaN {
		return math.NaN()
	}
	if maxv == 0 || len(vec) <= 1 {
		return maxv
	}
	_, maxE := math.Frexp(maxv)
	if maxE < -1023 {
		for i := range vec {
			vec[i] /= dblMin
		}
		return dblMin * vectorNorm(vec, maxv/dblMin, foundNaN)
	}
	scale := math.Ldexp(1.0, -maxE)
	csum := 1.0
	frac1, frac2 := 0.0, 0.0
	for _, v := range vec {
		x := v * scale
		pr := dlMul(x, x)
		sm := dlFastSum(csum, pr.hi)
		csum = sm.hi
		frac1 += pr.lo
		frac2 += sm.lo
	}
	h := math.Sqrt(csum - 1.0 + (frac1 + frac2))
	pr := dlMul(-h, h)
	sm := dlFastSum(csum, pr.hi)
	csum = sm.hi
	frac1 += pr.lo
	frac2 += sm.lo
	x := csum - 1.0 + (frac1 + frac2)
	h += x / (2.0 * h)
	return h / scale
}

// mathHypot implements math.hypot(*coordinates).
func mathHypot(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "math.hypot() takes no keyword arguments")
	}
	coords := make([]float64, len(args))
	maxv := 0.0
	foundNaN := false
	for i, arg := range args {
		x, err := realNumber(arg)
		if err != nil {
			return nil, err
		}
		x = math.Abs(x)
		coords[i] = x
		if math.IsNaN(x) {
			foundNaN = true
		}
		if x > maxv {
			maxv = x
		}
	}
	return pytypes.Float(vectorNorm(coords, maxv, foundNaN)), nil
}

// sequenceToTuple materializes an iterable like CPython's PySequence_Tuple.
func sequenceToTuple(obj pytypes.Object) (pytypes.Tuple, error) {
	if t, ok := obj.(pytypes.Tuple); ok {
		return t, nil
	}
	iter, err := pytypes.Iter(obj)
	if err != nil {
		return nil, err
	}
	var items pytypes.Tuple
	for {
		item, err := pytypes.Next(iter)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				return items, nil
			}
			return nil, err
		}
		items = append(items, item)
	}
}

// mathDist implements math.dist(p, q).
func mathDist(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "math.dist() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "dist expected 2 arguments, got %d", len(args))
	}
	p, err := sequenceToTuple(args[0])
	if err != nil {
		return nil, err
	}
	q, err := sequenceToTuple(args[1])
	if err != nil {
		return nil, err
	}
	if len(p) != len(q) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "both points must have the same number of dimensions")
	}
	diffs := make([]float64, len(p))
	maxv := 0.0
	foundNaN := false
	for i := range p {
		px, err := realNumber(p[i])
		if err != nil {
			return nil, err
		}
		qx, err := realNumber(q[i])
		if err != nil {
			return nil, err
		}
		x := math.Abs(px - qx)
		diffs[i] = x
		if math.IsNaN(x) {
			foundNaN = true
		}
		if x > maxv {
			maxv = x
		}
	}
	return pytypes.Float(vectorNorm(diffs, maxv, foundNaN)), nil
}

// mathIsclose implements math.isclose(a, b, *, rel_tol=1e-09, abs_tol=0.0).
func mathIsclose(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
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
	a, err := realNumber(aObj)
	if err != nil {
		return nil, err
	}
	b, err := realNumber(bObj)
	if err != nil {
		return nil, err
	}
	relTol := 1e-09
	if relObj != nil {
		relTol, err = realNumber(relObj)
		if err != nil {
			return nil, err
		}
	}
	absTol := 0.0
	if absObj != nil {
		absTol, err = realNumber(absObj)
		if err != nil {
			return nil, err
		}
	}
	if relTol < 0.0 || absTol < 0.0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "tolerances must be non-negative")
	}
	if a == b {
		return pytypes.True, nil
	}
	if math.IsInf(a, 0) || math.IsInf(b, 0) {
		return pytypes.False, nil
	}
	diff := math.Abs(b - a)
	ok := diff <= math.Abs(relTol*b) || diff <= math.Abs(relTol*a) || diff <= absTol
	return pytypes.NewBool(ok), nil
}
