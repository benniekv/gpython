// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 61 pytypes prerequisites.

package pytypes

import (
	"math/big"
	"testing"
)

// TestIntOfBool checks int(True), int(False) and the bool unary conversions
// added because Lib/_pydecimal.py does int(bool) and abs(bigint/bool).
func TestIntOfBool(t *testing.T) {
	if res, err := True.M__int__(); err != nil || res != Object(Int(1)) {
		t.Errorf("int(True) = %v, %v", res, err)
	}
	if res, err := False.M__int__(); err != nil || res != Object(Int(0)) {
		t.Errorf("int(False) = %v, %v", res, err)
	}
	if res, err := True.M__abs__(); err != nil || res != Object(Int(1)) {
		t.Errorf("abs(True) = %v, %v", res, err)
	}
	if res, err := False.M__abs__(); err != nil || res != Object(Int(0)) {
		t.Errorf("abs(False) = %v, %v", res, err)
	}
	if res, err := True.M__neg__(); err != nil || res != Object(Int(-1)) {
		t.Errorf("-True = %v, %v", res, err)
	}
	if res, err := False.M__neg__(); err != nil || res != Object(Int(0)) {
		t.Errorf("-False = %v, %v", res, err)
	}
	if res, err := True.M__pos__(); err != nil || res != Object(Int(1)) {
		t.Errorf("+True = %v, %v", res, err)
	}
}

// TestIsinstanceIntCoverage checks the gpython bool/bigint coverage of int in
// both the default type hooks and the isinstance fast path helpers.
func TestIsinstanceIntCoverage(t *testing.T) {
	if !builtinIntCovers(IntType, BoolType) || !builtinIntCovers(IntType, BigIntType) {
		t.Error("builtinIntCovers missing bool/bigint")
	}
	if builtinIntCovers(IntType, IntType) || builtinIntCovers(StringType, BoolType) {
		t.Error("builtinIntCovers too broad")
	}
	res, err := typeDunderInstancecheck(IntType, Tuple{True}, StringDict{})
	if err != nil || res != True {
		t.Errorf("isinstance(True, int) = %v, %v", res, err)
	}
	big := (*BigInt)(new(big.Int).Lsh(big.NewInt(1), 100))
	res, err = typeDunderInstancecheck(IntType, Tuple{big}, StringDict{})
	if err != nil || res != True {
		t.Errorf("isinstance(2**100, int) = %v, %v", res, err)
	}
	ok, err := typeSubclassCheckOne(IntType, BoolType)
	if err != nil || !ok {
		t.Errorf("issubclass(bool, int) = %v, %v", ok, err)
	}
}

// TestMakeBoolHonoursPythonBool checks MakeBool now goes through
// ObjectIsTrue so a value whose Go __bool__ returns false is false.
func TestMakeBoolHonoursPythonBool(t *testing.T) {
	for _, tc := range []struct {
		obj  Object
		want bool
	}{
		{True, true},
		{False, false},
		{Int(0), false},
		{Int(2), true},
		{String(""), false},
		{String("x"), true},
		{None, false},
	} {
		res, err := MakeBool(tc.obj)
		if err != nil {
			t.Errorf("MakeBool(%#v): %v", tc.obj, err)
			continue
		}
		if res != NewBool(tc.want) {
			t.Errorf("MakeBool(%#v) = %v, want %v", tc.obj, res, tc.want)
		}
	}
}

// TestPowModInverse checks the modular inverse path added for Fraction hash.
func TestPowModInverse(t *testing.T) {
	for _, tc := range []struct {
		a, b, m int64
		want    int64
	}{
		{3, -1, 7, 5},
		{3, -2, 7, 4},
		{-3, -1, 7, 2},
		{3, -1, -7, -2},
		{2, -2, 7, 2},
	} {
		got, err := int64ToBig(tc.a).M__pow__(int64ToBig(tc.b), int64ToBig(tc.m))
		if err != nil {
			t.Errorf("pow(%d,%d,%d): %v", tc.a, tc.b, tc.m, err)
			continue
		}
		if got != Object(Int(tc.want)) {
			t.Errorf("pow(%d,%d,%d) = %v, want %d", tc.a, tc.b, tc.m, got, tc.want)
		}
	}
	if _, err := int64ToBig(4).M__pow__(int64ToBig(-1), int64ToBig(6)); err == nil {
		t.Error("pow(4,-1,6) did not fail")
	}
	if _, err := int64ToBig(3).M__pow__(int64ToBig(2), Int(0)); err == nil {
		t.Error("pow(3,2,0) did not fail")
	}
}

// int64ToBig builds a BigInt from an int64.
func int64ToBig(v int64) *BigInt {
	return (*BigInt)(big.NewInt(v))
}

// TestComplexHash checks CPython's deterministic complex hash formula.
func TestComplexHash(t *testing.T) {
	if got := hashComplex(complex(-1.5, 2.5)); got != 2305843009215693957 {
		t.Errorf("hash(complex(-1.5,2.5)) = %d", got)
	}
	if got := hashComplex(complex(1e300, 1e-300)); got != -3889407508137364311 {
		t.Errorf("hash(complex(1e300,1e-300)) = %d", got)
	}
}

// TestBoolScalarHelpers checks the class-object truthiness guard and scalar
// string extraction fixed for the decimal import.
func TestBoolScalarHelpers(t *testing.T) {
	if truth, err := ObjectIsTrue(IntType); err != nil || !truth {
		t.Errorf("bool(int) = %v, %v", truth, err)
	}
	if got := scalarValue(&Type{ObjectType: StringType, StrVal: ""}); got != String("") {
		t.Errorf("scalarValue(empty str subclass) = %v", got)
	}
}
