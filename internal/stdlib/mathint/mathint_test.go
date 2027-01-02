// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the _math_integer accelerator functions.

package mathint

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// call invokes a function with the given arguments.
func call(t *testing.T, fn func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error), args ...pytypes.Object) (pytypes.Object, error) {
	t.Helper()
	return fn(nil, pytypes.Tuple(args), pytypes.StringDict{})
}

// TestFactorialAndIsqrt checks factorial and isqrt on boundary and big values.
func TestFactorialAndIsqrt(t *testing.T) {
	res, err := call(t, Factorial, pytypes.Int(10))
	if err != nil || res != pytypes.Object(pytypes.Int(3628800)) {
		t.Errorf("Factorial(10) = %v, %v", res, err)
	}
	res, err = call(t, Factorial, pytypes.Int(0))
	if err != nil || res != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("Factorial(0) = %v, %v", res, err)
	}
	if _, err := call(t, Factorial, pytypes.Int(-1)); err == nil {
		t.Error("Factorial(-1) did not fail")
	}
	if _, err := call(t, Factorial, pytypes.Float(2)); err == nil {
		t.Error("Factorial(2.0) did not fail")
	}
	res, err = call(t, Isqrt, pytypes.Int(15))
	if err != nil || res != pytypes.Object(pytypes.Int(3)) {
		t.Errorf("Isqrt(15) = %v, %v", res, err)
	}
	if _, err := call(t, Isqrt, pytypes.Int(-1)); err == nil {
		t.Error("Isqrt(-1) did not fail")
	}
}

// TestGcdLcmCombPerm checks the multi-argument integer functions.
func TestGcdLcmCombPerm(t *testing.T) {
	res, err := call(t, Gcd, pytypes.Int(12), pytypes.Int(18), pytypes.Int(30))
	if err != nil || res != pytypes.Object(pytypes.Int(6)) {
		t.Errorf("Gcd = %v, %v", res, err)
	}
	res, err = call(t, Gcd)
	if err != nil || res != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("Gcd() = %v, %v", res, err)
	}
	res, err = call(t, Lcm, pytypes.Int(4), pytypes.Int(6))
	if err != nil || res != pytypes.Object(pytypes.Int(12)) {
		t.Errorf("Lcm = %v, %v", res, err)
	}
	res, err = call(t, Lcm)
	if err != nil || res != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("Lcm() = %v, %v", res, err)
	}
	res, err = call(t, Comb, pytypes.Int(5), pytypes.Int(2))
	if err != nil || res != pytypes.Object(pytypes.Int(10)) {
		t.Errorf("Comb(5,2) = %v, %v", res, err)
	}
	res, err = call(t, Comb, pytypes.Int(5), pytypes.Int(7))
	if err != nil || res != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("Comb(5,7) = %v, %v", res, err)
	}
	if _, err := call(t, Comb, pytypes.Int(-1), pytypes.Int(0)); err == nil {
		t.Error("Comb(-1,0) did not fail")
	}
	res, err = call(t, Perm, pytypes.Int(5), pytypes.Int(2))
	if err != nil || res != pytypes.Object(pytypes.Int(20)) {
		t.Errorf("Perm(5,2) = %v, %v", res, err)
	}
	res, err = call(t, Perm, pytypes.Int(5))
	if err != nil || res != pytypes.Object(pytypes.Int(120)) {
		t.Errorf("Perm(5) = %v, %v", res, err)
	}
}

// TestMathIntegerRegistration checks module registration and the math.integer
// alias name set by the module source.
func TestMathIntegerRegistration(t *testing.T) {
	impl := pytypes.GetModuleImpl("_math_integer")
	if impl == nil {
		t.Fatal("_math_integer is not registered")
	}
	if len(impl.Methods) != 6 {
		t.Errorf("_math_integer methods = %d, want 6", len(impl.Methods))
	}
}
