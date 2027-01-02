// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Numeric argument conversion for the time module.

package time

import (
	"math"
	"math/big"

	"github.com/go-python/gpython/internal/pytypes"
)

// realArg converts obj to a float64 using CPython's PyFloat_AsDouble rules
// and error text ("must be real number, not <type>").
func realArg(obj pytypes.Object) (float64, error) {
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

// indexArg converts obj to an int using PyNumber_AsSsize_t/PyLong_AsLong
// integer coercion: bool and int are accepted, float and str raise CPython's
// "'<type>' object cannot be interpreted as an integer".
func indexArg(obj pytypes.Object) (int64, error) {
	switch v := obj.(type) {
	case pytypes.Int:
		return int64(v), nil
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case *pytypes.BigInt:
		n := (*big.Int)(v)
		if !n.IsInt64() {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError, "Python int too large to convert to C long")
		}
		return n.Int64(), nil
	}
	if ix, ok := obj.(pytypes.I__index__); ok {
		n, err := ix.M__index__()
		if err != nil {
			return 0, err
		}
		return int64(n), nil
	}
	if res, ok, err := pytypes.TypeCall0(obj, "__index__"); ok {
		if err != nil {
			return 0, err
		}
		if n, ok := res.(pytypes.Int); ok {
			return int64(n), nil
		}
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", obj.Type().Name)
}

// indexArgInt is indexArg narrowed to int.
func indexArgInt(obj pytypes.Object) (int, error) {
	n, err := indexArg(obj)
	if err != nil {
		return 0, err
	}
	return int(n), nil
}
