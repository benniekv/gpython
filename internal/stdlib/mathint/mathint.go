// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package mathint implements the _math_integer accelerator module:
// factorial, isqrt, gcd, lcm, comb and perm. The math module exposes the same
// Go functions as its integer functions, as CPython 3.15's math does.

package mathint

import (
	"math/big"

	"github.com/go-python/gpython/internal/pytypes"
)

// Module docstrings measured from CPython 3.15.3.
const (
	factorialDoc = "Find n!."
	isqrtDoc     = "Return the integer part of the square root of the input."
	gcdDoc       = "Greatest Common Divisor."
	lcmDoc       = "Least Common Multiple."
	combDoc      = "Number of ways to choose k items from n items without repetition and without order.\n\nEvaluates to n! / (k! * (n - k)!) when k <= n and evaluates\nto zero when k > n.\n\nAlso called the binomial coefficient because it is equivalent\nto the coefficient of k-th term in polynomial expansion of the\nexpression (1 + x)**n.\n\nRaises ValueError if either of the arguments are negative."
	permDoc      = "Number of ways to choose k items from n items without repetition and with order.\n\nEvaluates to n! / (n - k)! when k <= n and evaluates\nto zero when k > n.\n\nIf k is not specified or is None, then k defaults to n\nand the function returns n!.\n\nRaises ValueError if either of the arguments are negative."
)

// maxCInt64 is the largest factorial/permutation argument CPython accepts.
const maxCInt64 = int64(9223372036854775807)

// asBigInt converts obj to a Go big.Int using Python's index protocol.
func asBigInt(obj pytypes.Object) (*big.Int, error) {
	switch v := obj.(type) {
	case pytypes.Int:
		return big.NewInt(int64(v)), nil
	case *pytypes.BigInt:
		return new(big.Int).Set((*big.Int)(v)), nil
	case pytypes.Bool:
		if v {
			return big.NewInt(1), nil
		}
		return big.NewInt(0), nil
	}
	if _, ok := obj.(pytypes.I__index__); ok {
		i, err := pytypes.Index(obj)
		if err != nil {
			return nil, err
		}
		return big.NewInt(int64(i)), nil
	}
	if _, ok, err := pytypes.TypeCall0(obj, "__index__"); ok {
		if err != nil {
			return nil, err
		}
		i, err := pytypes.Index(obj)
		if err != nil {
			return nil, err
		}
		return big.NewInt(int64(i)), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", obj.Type().Name)
}

// asObject returns n as an Int when it fits, or a BigInt otherwise.
func asObject(n *big.Int) pytypes.Object {
	return (*pytypes.BigInt)(n).MaybeInt()
}

// checkNoKeywords rejects keyword arguments with CPython's function name.
func checkNoKeywords(name string, kwargs pytypes.StringDict) error {
	if kwargs.Len() != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "math.integer.%s() takes no keyword arguments", name)
	}
	return nil
}

// factorialBig computes n! for a non-negative n.
func factorialBig(n *big.Int) *big.Int {
	if n.IsInt64() {
		return factorialRange(1, n.Int64())
	}
	// n does not fit int64; the caller has already checked the C size limit.
	return big.NewInt(0)
}

// factorialRange computes the product lo*(lo+1)*...*hi with binary splitting.
func factorialRange(lo, hi int64) *big.Int {
	if lo > hi {
		return big.NewInt(1)
	}
	if lo == hi {
		return big.NewInt(lo)
	}
	if hi-lo == 1 {
		return new(big.Int).Mul(big.NewInt(lo), big.NewInt(hi))
	}
	mid := lo + (hi-lo)/2
	left := factorialRange(lo, mid)
	right := factorialRange(mid+1, hi)
	return left.Mul(left, right)
}

// Factorial implements _math_integer.factorial(n).
func Factorial(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkNoKeywords("factorial", kwargs); err != nil {
		return nil, err
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "math.integer.factorial() takes exactly one argument (%d given)", len(args))
	}
	n, err := asBigInt(args[0])
	if err != nil {
		return nil, err
	}
	if n.Sign() < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "factorial() not defined for negative values")
	}
	if !n.IsInt64() || n.Int64() > maxCInt64 {
		return nil, pytypes.ExceptionNewf(pytypes.OverflowError, "factorial() argument should not exceed 9223372036854775807")
	}
	return asObject(factorialBig(n)), nil
}

// Isqrt implements _math_integer.isqrt(n).
func Isqrt(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkNoKeywords("isqrt", kwargs); err != nil {
		return nil, err
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "math.integer.isqrt() takes exactly one argument (%d given)", len(args))
	}
	n, err := asBigInt(args[0])
	if err != nil {
		return nil, err
	}
	if n.Sign() < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "isqrt() argument must be nonnegative")
	}
	return asObject(new(big.Int).Sqrt(n)), nil
}

// Gcd implements _math_integer.gcd(*integers).
func Gcd(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkNoKeywords("gcd", kwargs); err != nil {
		return nil, err
	}
	result := big.NewInt(0)
	for _, arg := range args {
		n, err := asBigInt(arg)
		if err != nil {
			return nil, err
		}
		n.Abs(n)
		result.GCD(nil, nil, result, n)
	}
	return asObject(result), nil
}

// Lcm implements _math_integer.lcm(*integers).
func Lcm(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkNoKeywords("lcm", kwargs); err != nil {
		return nil, err
	}
	result := big.NewInt(1)
	for _, arg := range args {
		n, err := asBigInt(arg)
		if err != nil {
			return nil, err
		}
		n.Abs(n)
		if n.Sign() == 0 || result.Sign() == 0 {
			result.SetInt64(0)
			continue
		}
		g := new(big.Int).GCD(nil, nil, result, n)
		result.Quo(result, g)
		result.Mul(result, n)
	}
	return asObject(result), nil
}

// Comb implements _math_integer.comb(n, k).
func Comb(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkNoKeywords("comb", kwargs); err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "comb expected 2 arguments, got %d", len(args))
	}
	n, err := asBigInt(args[0])
	if err != nil {
		return nil, err
	}
	k, err := asBigInt(args[1])
	if err != nil {
		return nil, err
	}
	if n.Sign() < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "n must be a non-negative integer")
	}
	if k.Sign() < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "k must be a non-negative integer")
	}
	if k.Cmp(n) > 0 {
		return pytypes.Int(0), nil
	}
	// Use the shorter side of the symmetric binomial coefficient.
	other := new(big.Int).Sub(n, k)
	if other.Cmp(k) < 0 {
		k = other
	}
	result := big.NewInt(1)
	term := new(big.Int)
	i := big.NewInt(1)
	one := big.NewInt(1)
	start := new(big.Int).Sub(n, k)
	for i.Cmp(k) <= 0 {
		term.Add(start, i)
		result.Mul(result, term)
		result.Quo(result, i)
		i.Add(i, one)
	}
	return asObject(result), nil
}

// Perm implements _math_integer.perm(n, k=None).
func Perm(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := checkNoKeywords("perm", kwargs); err != nil {
		return nil, err
	}
	if len(args) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "perm expected at least 1 argument, got 0")
	}
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "perm expected at most 2 arguments, got %d", len(args))
	}
	if len(args) == 1 || (len(args) == 2 && args[1] == pytypes.None) {
		// CPython's one-argument perm (or k=None) is factorial with
		// factorial's errors.
		return Factorial(self, args[:1], pytypes.NewStringDict())
	}
	n, err := asBigInt(args[0])
	if err != nil {
		return nil, err
	}
	k, err := asBigInt(args[1])
	if err != nil {
		return nil, err
	}
	if n.Sign() < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "n must be a non-negative integer")
	}
	if k.Sign() < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "k must be a non-negative integer")
	}
	if k.Cmp(n) > 0 {
		return pytypes.Int(0), nil
	}
	if !k.IsInt64() || k.Int64() > maxCInt64 {
		return nil, pytypes.ExceptionNewf(pytypes.OverflowError, "k must not exceed 9223372036854775807")
	}
	result := big.NewInt(1)
	term := new(big.Int)
	i := big.NewInt(0)
	one := big.NewInt(1)
	for i.Cmp(k) < 0 {
		term.Sub(n, i)
		result.Mul(result, term)
		i.Add(i, one)
	}
	return asObject(result), nil
}

// mathintModule is the _math_integer ModuleImpl.
var mathintModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_math_integer",
		Doc:  "This module provides access to integer related mathematical functions.",
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.String("This module provides access to integer related mathematical functions.")},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("comb", Comb, 0, combDoc),
		pytypes.MustNewMethod("factorial", Factorial, 0, factorialDoc),
		pytypes.MustNewMethod("gcd", Gcd, 0, gcdDoc),
		pytypes.MustNewMethod("isqrt", Isqrt, 0, isqrtDoc),
		pytypes.MustNewMethod("lcm", Lcm, 0, lcmDoc),
		pytypes.MustNewMethod("perm", Perm, 0, permDoc),
	},
	// CPython's _math_integer reports __name__ "math.integer"; math aliases
	// it as math.integer in sys.modules when the math module initializes.
	CodeSrc: "__name__ = 'math.integer'\n",
}

// init registers the _math_integer module.
func init() {
	pytypes.RegisterModule(mathintModule)
}
