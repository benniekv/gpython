// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the cmath module internals and registration.

package cmath

import (
	"math"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestSpecialTables checks C99 special-value table entries and log(0).
func TestSpecialTables(t *testing.T) {
	if got := cSqrt(complex(math.Inf(1), 0)); !math.IsInf(real(got), 1) || imag(got) != 0 {
		t.Errorf("cSqrt(+inf) = %v", got)
	}
	nz := math.Copysign(0, -1)
	if got := cSqrt(complex(nz, nz)); !math.Signbit(imag(got)) {
		t.Errorf("cSqrt(-0.0-0.0j) = %v", got)
	}
	if got, err := cLog(complex(0, 0)); err != domainErrC || !math.IsInf(real(got), -1) {
		t.Errorf("cLog(0) = %v, err %v", got, err)
	}
	if got, ok := specialValue(&sqrtSpecialValues, complex(math.Inf(1), 0)); !ok || got != complex(math.Inf(1), 0) {
		t.Errorf("specialValue sqrt(+inf) = %v, %v", got, ok)
	}
}

// TestComplexHelpers checks phase, quotient, abs and rect helpers directly.
func TestComplexHelpers(t *testing.T) {
	phase, err := cPhase(1 + 1i)
	if err != noErr || math.Abs(phase-math.Pi/4) > 1e-15 {
		t.Errorf("cPhase(1+1j) = %v, %v", phase, err)
	}
	phase, err = cPhase(-1)
	if err != noErr || math.Abs(phase-math.Pi) > 1e-15 {
		t.Errorf("cPhase(-1) = %v, %v", phase, err)
	}
	q, qerr := cQuot(1+1i, 1-1i)
	if qerr != noErr || math.Abs(real(q)) > 1e-15 || math.Abs(imag(q)-1) > 1e-15 {
		t.Errorf("cQuot = %v, %v", q, qerr)
	}
	if _, qerr := cQuot(1, 0); qerr != domainErrC {
		t.Errorf("cQuot(1, 0) err = %v", qerr)
	}
	r, rerr := cAbs(3 + 4i)
	if rerr != noErr || r != 5 {
		t.Errorf("cAbs(3+4j) = %v, %v", r, rerr)
	}
	rect := cmathRectMethod()
	res, cerr := pytypes.Call(rect, pytypes.Tuple{pytypes.Int(2), pytypes.Float(math.Pi / 2)}, pytypes.StringDict{})
	if cerr != nil {
		t.Fatalf("cmath.rect: %v", cerr)
	}
	z := complex128(res.(pytypes.Complex))
	if math.Abs(real(z)) > 1e-15 || math.Abs(imag(z)-2) > 1e-15 {
		t.Errorf("cmath.rect(2, pi/2) = %v", z)
	}
}

// TestPredicates checks the finite, infinite and NaN predicates.
func TestPredicates(t *testing.T) {
	if !cIsFinite(1+2i) || cIsFinite(complex(math.Inf(1), 0)) {
		t.Error("cIsFinite wrong")
	}
	if !cIsInf(complex(math.Inf(1), 0)) || cIsInf(1+2i) {
		t.Error("cIsInf wrong")
	}
	if !cIsNaN(complex(math.NaN(), 0)) || cIsNaN(1+2i) {
		t.Error("cIsNaN wrong")
	}
}

// TestConversion checks real/complex argument conversion and errors.
func TestConversion(t *testing.T) {
	z, err := asComplex(pytypes.Float(1.5))
	if err != nil || z != 1.5+0i {
		t.Errorf("asComplex(float) = %v, %v", z, err)
	}
	z, err = asComplex(pytypes.Complex(1 + 2i))
	if err != nil || z != 1+2i {
		t.Errorf("asComplex(complex) = %v, %v", z, err)
	}
	z, err = asComplex(pytypes.Bool(true))
	if err != nil || z != 1 {
		t.Errorf("asComplex(bool) = %v, %v", z, err)
	}
	if _, err := asComplex(pytypes.String("x")); err == nil {
		t.Error("asComplex(str) did not fail")
	}
	if _, err := realNumberC(pytypes.String("x")); err == nil {
		t.Error("realNumberC(str) did not fail")
	}
	if !isFiniteD(1.0) || isFiniteD(math.Inf(1)) || isFiniteD(math.NaN()) {
		t.Error("isFiniteD wrong")
	}
}

// TestCMathModuleRegistration checks the module name, doc and surface.
func TestCMathModuleRegistration(t *testing.T) {
	impl := pytypes.GetModuleImpl("cmath")
	if impl == nil {
		t.Fatal("cmath is not registered")
	}
	if impl.Info.Name != "cmath" {
		t.Errorf("module name = %q", impl.Info.Name)
	}
	if total := impl.Globals.Len() + len(impl.Methods); total != 30 {
		t.Errorf("cmath surface = %d, want 30 explicit names", total)
	}
}
