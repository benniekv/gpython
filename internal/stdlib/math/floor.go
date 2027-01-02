// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Integral conversions of the math module: ceil, floor and trunc.

package math

import (
	"math"
	"math/big"

	"github.com/go-python/gpython/internal/pytypes"
)

// floatToIntegral converts an already-integral float to a Python int with
// CPython's infinity and NaN errors.
func floatToIntegral(f float64) (pytypes.Object, error) {
	if math.IsInf(f, 0) {
		return nil, pytypes.ExceptionNewf(pytypes.OverflowError, "cannot convert float infinity to integer")
	}
	if math.IsNaN(f) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "cannot convert float NaN to integer")
	}
	i, _ := new(big.Float).SetFloat64(f).Int(nil)
	return (*pytypes.BigInt)(i).MaybeInt(), nil
}

// mathCeil implements math.ceil(x).
func mathCeil(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkUnaryArgs("ceil", args, kwargs); err != nil {
		return nil, err
	}
	obj := args[0]
	if f, ok := obj.(pytypes.Float); ok {
		return floatToIntegral(math.Ceil(float64(f)))
	}
	if c, ok := obj.(pytypes.I__ceil__); ok {
		return c.M__ceil__()
	}
	if res, ok, err := pytypes.TypeCall0(obj, "__ceil__"); ok {
		return res, err
	}
	x, err := realNumber(obj)
	if err != nil {
		return nil, err
	}
	return floatToIntegral(math.Ceil(x))
}

// mathFloor implements math.floor(x).
func mathFloor(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkUnaryArgs("floor", args, kwargs); err != nil {
		return nil, err
	}
	obj := args[0]
	if f, ok := obj.(pytypes.Float); ok {
		return floatToIntegral(math.Floor(float64(f)))
	}
	if f, ok := obj.(pytypes.I__floor__); ok {
		return f.M__floor__()
	}
	if res, ok, err := pytypes.TypeCall0(obj, "__floor__"); ok {
		return res, err
	}
	x, err := realNumber(obj)
	if err != nil {
		return nil, err
	}
	return floatToIntegral(math.Floor(x))
}

// mathTrunc implements math.trunc(x).
func mathTrunc(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkUnaryArgs("trunc", args, kwargs); err != nil {
		return nil, err
	}
	obj := args[0]
	if f, ok := obj.(pytypes.Float); ok {
		return floatToIntegral(math.Trunc(float64(f)))
	}
	if b, ok := obj.(pytypes.Bool); ok {
		if b {
			return pytypes.Int(1), nil
		}
		return pytypes.Int(0), nil
	}
	if t, ok := obj.(pytypes.I__trunc__); ok {
		return t.M__trunc__()
	}
	if res, ok, err := pytypes.TypeCall0(obj, "__trunc__"); ok {
		return res, err
	}
	return nil, pytypes.ExceptionNewf(pytypes.TypeError, "type %s doesn't define __trunc__ method", obj.Type().Name)
}
