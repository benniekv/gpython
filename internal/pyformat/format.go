// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package pyformat implements Python's format(value, format_spec) helper.
package pyformat

import (
	"github.com/go-python/gpython/internal/py"
)

// Format implements CPython 3.15's format(value, format_spec): it converts
// value according to format_spec by calling __format__ and checking that the
// result is a string. FORMAT_SIMPLE in the VM calls Format(value, ""),
// FORMAT_WITH_SPEC supplies the format spec string from the stack, and
// f-string conversions don't go through this function.
//
// Builtin str, bool, int and float use the format mini-language already
// implemented for str.format; other objects with an empty spec use str(value)
// and a non-empty spec raises CPython's
// "unsupported format string passed to <type>.__format__" TypeError.
//
// Deviation from CPython 3.15: gpython's str.format() still records the phase
// 5 NotImplementedError for a non-empty spec on other types, but f-strings
// use this function so they get CPython's TypeError. A Go type implementing
// I__format__ is also accepted, with the CPython message when it returns a
// non-string.
func Format(value py.Object, formatSpec py.Object) (py.Object, error) {
	spec, ok := formatSpec.(py.String)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "format() argument 2 must be str, not %s", formatSpec.Type().Name)
	}
	if I, ok := value.(py.I__format__); ok {
		res, err := I.M__format__(spec)
		if err != nil {
			return nil, err
		}
		if _, ok := res.(py.String); !ok {
			return nil, py.ExceptionNewf(py.TypeError, "%s.__format__() must return a str, not %s",
				value.Type().Name, res.Type().Name)
		}
		return res, nil
	}
	// Python-defined __format__ on a class instance.
	if res, ok, err := py.TypeCall1(value, "__format__", spec); ok {
		if err != nil {
			return nil, err
		}
		if _, ok := res.(py.String); !ok {
			return nil, py.ExceptionNewf(py.TypeError, "%s.__format__() must return a str, not %s",
				value.Type().Name, res.Type().Name)
		}
		return res, nil
	}
	switch value.(type) {
	case py.String, py.Bool, py.Int, *py.BigInt, py.Float:
		out, err := py.FormatStrValue(value, string(spec))
		if err != nil {
			return nil, err
		}
		return py.String(out), nil
	}
	if string(spec) == "" {
		res, err := py.Str(value)
		if err != nil {
			return nil, err
		}
		if _, ok := res.(py.String); !ok {
			return nil, py.ExceptionNewf(py.TypeError, "%s.__str__() must return a str, not %s",
				value.Type().Name, res.Type().Name)
		}
		return res, nil
	}
	return nil, py.ExceptionNewf(py.TypeError, "unsupported format string passed to %s.__format__", value.Type().Name)
}
