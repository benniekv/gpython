// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package math implements the CPython 3.15 math module surface: the C99
// floating-point functions, the integer functions shared with _math_integer,
// and the 3.15 additions (cbrt, exp2, sumprod, dist, prod, fma, ulp, ...).
//
// CPython 3.15 wraps almost every function with argument clinic or one of its
// FUNC1/FUNC2 templates; the error texts and special-value rules here were
// measured from CPython 3.15.3 and follow Modules/mathmodule.c.

package math

import (
	"fmt"
	"math"
	"math/big"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// mathModuleDoc is CPython 3.15.3's math.__doc__.
const mathModuleDoc = "This module provides access to the mathematical functions\ndefined by the C standard."

// mathOneFunc is the signature of every math module function.
type mathOneFunc = func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error)

// bigIntToFloat converts a Python big integer to float64, raising CPython's
// integer-too-large OverflowError when the value does not fit.
func bigIntToFloat(n *big.Int) (float64, error) {
	f, _ := new(big.Float).SetInt(n).Float64()
	if math.IsInf(f, 0) {
		return 0, pytypes.ExceptionNewf(pytypes.OverflowError, "int too large to convert to float")
	}
	return f, nil
}

// realNumber converts obj to a float64 with CPython 3.15's PyFloat_AsDouble
// conversion rules and error texts.
func realNumber(obj pytypes.Object) (float64, error) {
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
		return bigIntToFloat((*big.Int)(v))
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
	if idx, ok := obj.(pytypes.I__index__); ok {
		res, err := idx.M__index__()
		if err != nil {
			return 0, err
		}
		return float64(res), nil
	}
	if res, ok, err := pytypes.TypeCall0(obj, "__index__"); ok {
		if err != nil {
			return 0, err
		}
		if res != pytypes.NotImplemented {
			if iv, ok := res.(pytypes.Int); ok {
				return float64(iv), nil
			}
			return 0, pytypes.ExceptionNewf(pytypes.TypeError, "%s.__index__() must return an int, not %s",
				obj.Type().Name, res.Type().Name)
		}
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError, "must be real number, not %s", obj.Type().Name)
}

// floatRepr formats a float the way CPython's repr does.
func floatRepr(x float64) string {
	s, err := pytypes.Float(x).M__repr__()
	if err != nil {
		return fmt.Sprintf("%v", x)
	}
	if str, ok := s.(pytypes.String); ok {
		return string(str)
	}
	return fmt.Sprintf("%v", x)
}

// domainError builds CPython's ValueError for a domain error, using errMsg
// with the input's repr when the function supplies one.
func domainError(x float64, errMsg string) error {
	if errMsg == "" {
		return pytypes.ExceptionNewf(pytypes.ValueError, "math domain error")
	}
	msg := errMsg
	if strings.Contains(msg, "%s") {
		msg = fmt.Sprintf(msg, floatRepr(x))
	}
	return pytypes.ExceptionNewf(pytypes.ValueError, "%s", msg)
}

// mathOneResult applies CPython's math_1 result checks to r from input x.
func mathOneResult(x, r float64, canOverflow bool, errMsg string) (pytypes.Object, error) {
	if math.IsNaN(r) && !math.IsNaN(x) {
		return nil, domainError(x, errMsg)
	}
	if math.IsInf(r, 0) && isFinite(x) {
		if canOverflow {
			return nil, pytypes.ExceptionNewf(pytypes.OverflowError, "math range error")
		}
		return nil, domainError(x, errMsg)
	}
	return pytypes.Float(r), nil
}

// isFinite reports whether x is neither infinite nor NaN.
func isFinite(x float64) bool {
	return !math.IsInf(x, 0) && !math.IsNaN(x)
}

// isSubnormal reports whether x is a nonzero subnormal float64.
func isSubnormal(x float64) bool {
	return isFinite(x) && x != 0 && math.Abs(x) < math.SmallestNonzeroFloat64*float64(1<<52)
}

// checkUnaryArgs enforces CPython's one-argument, no-keyword contract.
func checkUnaryArgs(name string, args pytypes.Tuple, kwargs pytypes.StringDict) error {
	if kwargs.Len() != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "math.%s() takes no keyword arguments", name)
	}
	if len(args) != 1 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "math.%s() takes exactly one argument (%d given)", name, len(args))
	}
	return nil
}

// checkTwoArgs enforces FUNC2's two-argument, no-keyword contract.
func checkTwoArgs(name string, args pytypes.Tuple, kwargs pytypes.StringDict) error {
	if kwargs.Len() != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "math.%s() takes no keyword arguments", name)
	}
	if len(args) != 2 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "%s expected 2 arguments, got %d", name, len(args))
	}
	return nil
}

// unaryMethod builds a FUNC1/FUNC1D-style method for fn.
func unaryMethod(name string, canOverflow bool, errMsg string, fn func(float64) float64) mathOneFunc {
	return func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if err := checkUnaryArgs(name, args, kwargs); err != nil {
			return nil, err
		}
		x, err := realNumber(args[0])
		if err != nil {
			return nil, err
		}
		return mathOneResult(x, fn(x), canOverflow, errMsg)
	}
}

// unaryPlainMethod builds a clinic-style METH_O float->float method.
func unaryPlainMethod(name string, fn func(float64) float64) mathOneFunc {
	return func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if err := checkUnaryArgs(name, args, kwargs); err != nil {
			return nil, err
		}
		x, err := realNumber(args[0])
		if err != nil {
			return nil, err
		}
		return pytypes.Float(fn(x)), nil
	}
}

// unaryBoolMethod builds a clinic-style METH_O float->bool method.
func unaryBoolMethod(name string, fn func(float64) bool) mathOneFunc {
	return func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if err := checkUnaryArgs(name, args, kwargs); err != nil {
			return nil, err
		}
		x, err := realNumber(args[0])
		if err != nil {
			return nil, err
		}
		return pytypes.NewBool(fn(x)), nil
	}
}

// twoArgMethod builds a FUNC2-style method for fn.
func twoArgMethod(name string, fn func(float64, float64) float64) mathOneFunc {
	return func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		if err := checkTwoArgs(name, args, kwargs); err != nil {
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
		r := fn(x, y)
		if math.IsNaN(r) && !math.IsNaN(x) && !math.IsNaN(y) {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "math domain error")
		}
		if math.IsInf(r, 0) && isFinite(x) && isFinite(y) {
			return nil, pytypes.ExceptionNewf(pytypes.OverflowError, "math range error")
		}
		return pytypes.Float(r), nil
	}
}

// intMethod adapts a _math_integer method into the math module's function
// table. The implementation is the same object in CPython, so the integer
// error texts name math.integer.
func intMethod(fn func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error)) mathOneFunc {
	return fn
}

// init registers the math module.
func init() {
	methods := []*pytypes.Method{
		pytypes.MustNewMethod("acos", unaryMethod("acos", false, "expected a number in range from -1 up to 1, got %s", math.Acos), 0, mathDocs["acos"]),
		pytypes.MustNewMethod("acosh", unaryMethod("acosh", false, "expected argument value not less than 1, got %s", math.Acosh), 0, mathDocs["acosh"]),
		pytypes.MustNewMethod("asin", unaryMethod("asin", false, "expected a number in range from -1 up to 1, got %s", math.Asin), 0, mathDocs["asin"]),
		pytypes.MustNewMethod("asinh", unaryMethod("asinh", false, "", math.Asinh), 0, mathDocs["asinh"]),
		pytypes.MustNewMethod("atan", unaryMethod("atan", false, "", math.Atan), 0, mathDocs["atan"]),
		pytypes.MustNewMethod("atan2", twoArgMethod("atan2", math.Atan2), 0, mathDocs["atan2"]),
		pytypes.MustNewMethod("atanh", unaryMethod("atanh", false, "expected a number between -1 and 1, got %s", math.Atanh), 0, mathDocs["atanh"]),
		pytypes.MustNewMethod("cbrt", unaryMethod("cbrt", false, "", math.Cbrt), 0, mathDocs["cbrt"]),
		pytypes.MustNewMethod("ceil", mathCeil, 0, mathDocs["ceil"]),
		pytypes.MustNewMethod("copysign", twoArgMethod("copysign", math.Copysign), 0, mathDocs["copysign"]),
		pytypes.MustNewMethod("cos", unaryMethod("cos", false, "expected a finite input, got %s", math.Cos), 0, mathDocs["cos"]),
		pytypes.MustNewMethod("cosh", unaryMethod("cosh", true, "", math.Cosh), 0, mathDocs["cosh"]),
		pytypes.MustNewMethod("degrees", unaryPlainMethod("degrees", func(x float64) float64 { return x * (180.0 / math.Pi) }), 0, mathDocs["degrees"]),
		pytypes.MustNewMethod("dist", mathDist, 0, mathDocs["dist"]),
		pytypes.MustNewMethod("erf", unaryMethod("erf", false, "", math.Erf), 0, mathDocs["erf"]),
		pytypes.MustNewMethod("erfc", unaryMethod("erfc", false, "", math.Erfc), 0, mathDocs["erfc"]),
		pytypes.MustNewMethod("exp", unaryMethod("exp", true, "", math.Exp), 0, mathDocs["exp"]),
		pytypes.MustNewMethod("exp2", unaryMethod("exp2", true, "", math.Exp2), 0, mathDocs["exp2"]),
		pytypes.MustNewMethod("expm1", unaryMethod("expm1", true, "", math.Expm1), 0, mathDocs["expm1"]),
		pytypes.MustNewMethod("fabs", unaryMethod("fabs", false, "", math.Abs), 0, mathDocs["fabs"]),
		pytypes.MustNewMethod("floor", mathFloor, 0, mathDocs["floor"]),
		pytypes.MustNewMethod("fma", mathFma, 0, mathDocs["fma"]),
		pytypes.MustNewMethod("fmax", mathFmax, 0, mathDocs["fmax"]),
		pytypes.MustNewMethod("fmin", mathFmin, 0, mathDocs["fmin"]),
		pytypes.MustNewMethod("fmod", mathFmod, 0, mathDocs["fmod"]),
		pytypes.MustNewMethod("frexp", mathFrexp, 0, mathDocs["frexp"]),
		pytypes.MustNewMethod("fsum", mathFsum, 0, mathDocs["fsum"]),
		pytypes.MustNewMethod("gamma", mathGamma, 0, mathDocs["gamma"]),
		pytypes.MustNewMethod("hypot", mathHypot, 0, mathDocs["hypot"]),
		pytypes.MustNewMethod("isclose", mathIsclose, 0, mathDocs["isclose"]),
		pytypes.MustNewMethod("isfinite", unaryBoolMethod("isfinite", isFinite), 0, mathDocs["isfinite"]),
		pytypes.MustNewMethod("isinf", unaryBoolMethod("isinf", func(x float64) bool { return math.IsInf(x, 0) }), 0, mathDocs["isinf"]),
		pytypes.MustNewMethod("isnan", unaryBoolMethod("isnan", math.IsNaN), 0, mathDocs["isnan"]),
		pytypes.MustNewMethod("isnormal", unaryBoolMethod("isnormal", func(x float64) bool { return isFinite(x) && x != 0 && !isSubnormal(x) }), 0, mathDocs["isnormal"]),
		pytypes.MustNewMethod("issubnormal", unaryBoolMethod("issubnormal", isSubnormal), 0, mathDocs["issubnormal"]),
		pytypes.MustNewMethod("ldexp", mathLdexp, 0, mathDocs["ldexp"]),
		pytypes.MustNewMethod("lgamma", mathLgamma, 0, mathDocs["lgamma"]),
		pytypes.MustNewMethod("log", mathLog, 0, mathDocs["log"]),
		pytypes.MustNewMethod("log10", mathLog10, 0, mathDocs["log10"]),
		pytypes.MustNewMethod("log1p", unaryMethod("log1p", false, "expected argument value > -1, got %s", math.Log1p), 0, mathDocs["log1p"]),
		pytypes.MustNewMethod("log2", mathLog2, 0, mathDocs["log2"]),
		pytypes.MustNewMethod("modf", mathModf, 0, mathDocs["modf"]),
		pytypes.MustNewMethod("nextafter", mathNextafter, 0, mathDocs["nextafter"]),
		pytypes.MustNewMethod("pow", mathPow, 0, mathDocs["pow"]),
		pytypes.MustNewMethod("prod", mathProd, 0, mathDocs["prod"]),
		pytypes.MustNewMethod("radians", unaryPlainMethod("radians", func(x float64) float64 { return x * (math.Pi / 180.0) }), 0, mathDocs["radians"]),
		pytypes.MustNewMethod("remainder", twoArgMethod("remainder", mRemainder), 0, mathDocs["remainder"]),
		pytypes.MustNewMethod("signbit", unaryBoolMethod("signbit", func(x float64) bool { return math.Signbit(x) }), 0, mathDocs["signbit"]),
		pytypes.MustNewMethod("sin", unaryMethod("sin", false, "expected a finite input, got %s", math.Sin), 0, mathDocs["sin"]),
		pytypes.MustNewMethod("sinh", unaryMethod("sinh", true, "", math.Sinh), 0, mathDocs["sinh"]),
		pytypes.MustNewMethod("sqrt", unaryMethod("sqrt", false, "expected a nonnegative input, got %s", math.Sqrt), 0, mathDocs["sqrt"]),
		pytypes.MustNewMethod("sumprod", mathSumprod, 0, mathDocs["sumprod"]),
		pytypes.MustNewMethod("tan", unaryMethod("tan", false, "expected a finite input, got %s", math.Tan), 0, mathDocs["tan"]),
		pytypes.MustNewMethod("tanh", unaryMethod("tanh", false, "", math.Tanh), 0, mathDocs["tanh"]),
		pytypes.MustNewMethod("trunc", mathTrunc, 0, mathDocs["trunc"]),
		pytypes.MustNewMethod("ulp", mathUlp, 0, mathDocs["ulp"]),
	}

	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name:  "math",
			Doc:   mathModuleDoc,
			Flags: pytypes.ShareModule,
		},
		Globals: pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "pi", Value: pytypes.Float(math.Pi)},
			pytypes.DictItem{Key: "e", Value: pytypes.Float(math.E)},
			pytypes.DictItem{Key: "tau", Value: pytypes.Float(2 * math.Pi)},
			pytypes.DictItem{Key: "inf", Value: pytypes.Float(math.Inf(1))},
			pytypes.DictItem{Key: "nan", Value: pytypes.Float(math.NaN())},
		),
		Methods: methods,
		// math.integer is the _math_integer module object and is also aliased
		// as math.integer in sys.modules, as CPython 3.15's math_exec does.
		CodeSrc: "import _math_integer as integer\n" +
			"comb = integer.comb\nfactorial = integer.factorial\ngcd = integer.gcd\n" +
			"isqrt = integer.isqrt\nlcm = integer.lcm\nperm = integer.perm\n" +
			"import sys as _sys\n_sys.modules['math.integer'] = integer\ndel _sys\n",
	})
}
