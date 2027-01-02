// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// prod, sumprod, nextafter and ulp: the iterable and bit-level functions of
// the math module.

package math

import (
	"math"
	"math/big"

	"github.com/go-python/gpython/internal/pytypes"
)

// nextItem returns the next item of iter, with stopped true at StopIteration.
func nextItem(iter pytypes.Object) (pytypes.Object, bool, error) {
	item, err := pytypes.Next(iter)
	if err != nil {
		if pytypes.IsException(pytypes.StopIteration, err) {
			return nil, true, nil
		}
		return nil, false, err
	}
	return item, false, nil
}

// mathProd implements math.prod(iterable, *, start=1).
func mathProd(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args)+kwargs.Len() > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "prod() takes at most 2 arguments (%d given)", len(args)+kwargs.Len())
	}
	if len(args) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "prod() takes exactly 1 positional argument (0 given)")
	}
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "prod() takes exactly 1 positional argument (%d given)", len(args))
	}
	var result pytypes.Object = pytypes.Int(1)
	for _, item := range kwargs.Items() {
		if item.Key != "start" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "prod() got an unexpected keyword argument '%s'", item.Key)
		}
		result = item.Value
	}
	iter, err := pytypes.Iter(args[0])
	if err != nil {
		return nil, err
	}
	for {
		item, stopped, err := nextItem(iter)
		if err != nil {
			return nil, err
		}
		if stopped {
			return result, nil
		}
		result, err = pytypes.Mul(result, item)
		if err != nil {
			return nil, err
		}
	}
}

// intObjectValue returns the integer value of a Python int or bool object.
func intObjectValue(obj pytypes.Object) (*big.Int, bool) {
	switch v := obj.(type) {
	case pytypes.Int:
		return big.NewInt(int64(v)), true
	case pytypes.Bool:
		if v {
			return big.NewInt(1), true
		}
		return big.NewInt(0), true
	case *pytypes.BigInt:
		return new(big.Int).Set((*big.Int)(v)), true
	}
	return nil, false
}

// floatObjectValue converts an int/bool/float object to float64 for the
// sumprod float fast path. exactFloat reports whether obj was a float.
func floatObjectValue(obj pytypes.Object) (f float64, exactFloat, ok bool) {
	switch v := obj.(type) {
	case pytypes.Float:
		return float64(v), true, true
	case pytypes.Int:
		return float64(v), false, true
	case pytypes.Bool:
		if v {
			return 1, false, true
		}
		return 0, false, true
	case *pytypes.BigInt:
		f, err := bigIntToFloat((*big.Int)(v))
		if err != nil {
			return 0, false, false
		}
		return f, false, true
	}
	return 0, false, false
}

// mathSumprod implements math.sumprod(p, q).
func mathSumprod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "math.sumprod() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sumprod expected 2 arguments, got %d", len(args))
	}
	pIt, err := pytypes.Iter(args[0])
	if err != nil {
		return nil, err
	}
	qIt, err := pytypes.Iter(args[1])
	if err != nil {
		return nil, err
	}
	var total pytypes.Object = pytypes.Int(0)
	intPathEnabled := true
	intInUse := false
	intTotal := big.NewInt(0)
	fltPathEnabled := true
	fltInUse := false
	var fltTotal tripleLength
	for {
		pObj, pStop, err := nextItem(pIt)
		if err != nil {
			return nil, err
		}
		qObj, qStop, err := nextItem(qIt)
		if err != nil {
			return nil, err
		}
		if pStop != qStop {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "Inputs are not the same length")
		}
		finished := pStop && qStop

		if intPathEnabled {
			if !finished {
				pv, okP := intObjectValue(pObj)
				qv, okQ := intObjectValue(qObj)
				if okP && okQ {
					intTotal.Add(intTotal, new(big.Int).Mul(pv, qv))
					intInUse = true
					continue
				}
			}
			intPathEnabled = false
			if intInUse {
				total, err = pytypes.Add(total, (*pytypes.BigInt)(intTotal).MaybeInt())
				if err != nil {
					return nil, err
				}
				intTotal = big.NewInt(0)
				intInUse = false
			}
		}

		if fltPathEnabled {
			if !finished {
				pf, pFloat, okP := floatObjectValue(pObj)
				qf, qFloat, okQ := floatObjectValue(qObj)
				if (pFloat || qFloat) && okP && okQ {
					newTotal := tlFma(pf, qf, fltTotal)
					if isFinite(newTotal.hi) {
						fltTotal = newTotal
						fltInUse = true
						continue
					}
				}
			}
			fltPathEnabled = false
			if fltInUse {
				total, err = pytypes.Add(total, pytypes.Float(tlToD(fltTotal)))
				if err != nil {
					return nil, err
				}
				fltTotal = tripleLength{}
				fltInUse = false
			}
		}

		if finished {
			return total, nil
		}
		term, err := pytypes.Mul(pObj, qObj)
		if err != nil {
			return nil, err
		}
		total, err = pytypes.Add(total, term)
		if err != nil {
			return nil, err
		}
	}
}

// indexBigInt converts obj with Python's index protocol for nextafter steps.
func indexBigInt(obj pytypes.Object) (*big.Int, error) {
	if v, ok := intObjectValue(obj); ok {
		return v, nil
	}
	if idx, ok := obj.(pytypes.I__index__); ok {
		res, err := idx.M__index__()
		if err != nil {
			return nil, err
		}
		return big.NewInt(int64(res)), nil
	}
	if res, ok, err := pytypes.TypeCall0(obj, "__index__"); ok {
		if err != nil {
			return nil, err
		}
		if iv, ok := res.(pytypes.Int); ok {
			return big.NewInt(int64(iv)), nil
		}
		if bv, ok := res.(*pytypes.BigInt); ok {
			return new(big.Int).Set((*big.Int)(bv)), nil
		}
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "__index__ returned non-int")
	}
	return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", obj.Type().Name)
}

// mathNextafter implements math.nextafter(x, y, *, steps=None).
func mathNextafter(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "nextafter() takes exactly 2 positional arguments (%d given)", len(args))
	}
	var stepsObj pytypes.Object = pytypes.None
	for _, item := range kwargs.Items() {
		if item.Key != "steps" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "nextafter() got an unexpected keyword argument '%s'", item.Key)
		}
		stepsObj = item.Value
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	y, err := realNumber(args[1])
	if err != nil {
		return nil, err
	}
	if stepsObj == pytypes.None {
		return pytypes.Float(math.Nextafter(x, y)), nil
	}
	stepsBig, err := indexBigInt(stepsObj)
	if err != nil {
		return nil, err
	}
	if stepsBig.Sign() < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "steps must be a non-negative integer")
	}
	var usteps uint64 = math.MaxUint64
	if stepsBig.IsUint64() {
		usteps = stepsBig.Uint64()
	}
	if usteps == 0 {
		return pytypes.Float(x), nil
	}
	if math.IsNaN(x) {
		return pytypes.Float(x), nil
	}
	if math.IsNaN(y) {
		return pytypes.Float(y), nil
	}
	ux := math.Float64bits(x)
	uy := math.Float64bits(y)
	if ux == uy {
		return pytypes.Float(x), nil
	}
	const signBit = uint64(1) << 63
	ax := ux &^ signBit
	ay := uy &^ signBit
	if (ux^uy)&signBit != 0 {
		if ax+ay <= usteps {
			return pytypes.Float(math.Float64frombits(uy)), nil
		} else if ax < usteps {
			return pytypes.Float(math.Float64frombits((uy & signBit) | (usteps - ax))), nil
		}
		return pytypes.Float(math.Float64frombits(ux - usteps)), nil
	} else if ax > ay {
		if ax-ay >= usteps {
			return pytypes.Float(math.Float64frombits(ux - usteps)), nil
		}
		return pytypes.Float(math.Float64frombits(uy)), nil
	}
	if ay-ax >= usteps {
		return pytypes.Float(math.Float64frombits(ux + usteps)), nil
	}
	return pytypes.Float(math.Float64frombits(uy)), nil
}

// mathUlp implements math.ulp(x).
func mathUlp(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkUnaryArgs("ulp", args, kwargs); err != nil {
		return nil, err
	}
	x, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	if math.IsNaN(x) {
		return pytypes.Float(x), nil
	}
	x = math.Abs(x)
	if math.IsInf(x, 0) {
		return pytypes.Float(x), nil
	}
	inf := math.Inf(1)
	x2 := math.Nextafter(x, inf)
	if math.IsInf(x2, 0) {
		x2 = math.Nextafter(x, math.Inf(-1))
		return pytypes.Float(x - x2), nil
	}
	return pytypes.Float(x2 - x), nil
}
