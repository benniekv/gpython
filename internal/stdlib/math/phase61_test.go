// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 61 math additions and helpers.

package math

import (
	"math"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// callMath calls a math function directly.
func callMath(t *testing.T, fn mathOneFunc, args ...pytypes.Object) (pytypes.Object, error) {
	t.Helper()
	return fn(nil, pytypes.Tuple(args), pytypes.StringDict{})
}

// TestVectorNormAndDist checks hypot and dist helpers.
func TestVectorNormAndDist(t *testing.T) {
	if got := vectorNorm([]float64{3, 4}, 4, false); got != 5 {
		t.Errorf("vectorNorm = %v", got)
	}
	if got := vectorNorm(nil, 0, false); got != 0 {
		t.Errorf("vectorNorm(empty) = %v", got)
	}
	if got := vectorNorm([]float64{1, math.Inf(1)}, math.Inf(1), false); !math.IsInf(got, 1) {
		t.Errorf("vectorNorm(inf) = %v", got)
	}
	res, err := callMath(t, mathDist, pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(0), pytypes.Int(0)}),
		pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(3), pytypes.Int(4)}))
	if err != nil || res != pytypes.Object(pytypes.Float(5)) {
		t.Errorf("dist = %v, %v", res, err)
	}
}

// TestSumprodProd checks prod and sumprod exact paths.
func TestSumprodProd(t *testing.T) {
	res, err := callMath(t, mathProd, pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(2), pytypes.Int(3), pytypes.Int(4)}))
	if err != nil || res != pytypes.Object(pytypes.Int(24)) {
		t.Errorf("prod = %v, %v", res, err)
	}
	res, err = mathProd(nil, pytypes.Tuple{pytypes.NewListFromItems(nil)}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "start", Value: pytypes.Int(7)}))
	if err != nil || res != pytypes.Object(pytypes.Int(7)) {
		t.Errorf("prod start = %v, %v", res, err)
	}
	res, err = callMath(t, mathSumprod,
		pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1), pytypes.Int(2), pytypes.Int(3)}),
		pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(4), pytypes.Int(5), pytypes.Int(6)}))
	if err != nil || res != pytypes.Object(pytypes.Int(32)) {
		t.Errorf("sumprod = %v, %v", res, err)
	}
	if _, err := callMath(t, mathSumprod, pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1)}),
		pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1), pytypes.Int(2)})); err == nil {
		t.Error("sumprod length mismatch did not fail")
	}
}

// TestFmaFmaxFmin checks the 3.15 additions fma, fmax and fmin.
func TestFmaFmaxFmin(t *testing.T) {
	res, err := callMath(t, mathFma, pytypes.Float(2), pytypes.Float(3), pytypes.Float(4))
	if err != nil || res != pytypes.Object(pytypes.Float(10)) {
		t.Errorf("fma = %v, %v", res, err)
	}
	if _, err := callMath(t, mathFma, pytypes.Float(math.Inf(1)), pytypes.Float(0), pytypes.Float(2)); err == nil {
		t.Error("fma(inf,0,2) did not fail")
	}
	res, err = callMath(t, mathFmax, pytypes.Float(math.NaN()), pytypes.Float(2))
	if err != nil || res != pytypes.Object(pytypes.Float(2)) {
		t.Errorf("fmax(nan,2) = %v, %v", res, err)
	}
	res, err = callMath(t, mathFmin, pytypes.Float(math.NaN()), pytypes.Float(2))
	if err != nil || res != pytypes.Object(pytypes.Float(2)) {
		t.Errorf("fmin(nan,2) = %v, %v", res, err)
	}
}

// TestNextafterUlp checks nextafter and ulp.
func TestNextafterUlp(t *testing.T) {
	res, err := callMath(t, mathNextafter, pytypes.Float(1), pytypes.Float(2))
	if err != nil || res != pytypes.Object(pytypes.Float(math.Nextafter(1, 2))) {
		t.Errorf("nextafter = %v, %v", res, err)
	}
	res, err = callMath(t, mathUlp, pytypes.Float(0))
	if err != nil || res != pytypes.Object(pytypes.Float(math.SmallestNonzeroFloat64)) {
		t.Errorf("ulp(0) = %v, %v", res, err)
	}
}

// TestLogBaseOne checks the zero-denominator log branch.
func TestLogBaseOne(t *testing.T) {
	_, err := callMath(t, mathLog, pytypes.Float(8), pytypes.Float(1))
	if err == nil {
		t.Fatal("log(8, 1) did not fail")
	}
	if !pytypes.IsException(pytypes.ZeroDivisionError, err) {
		t.Errorf("log(8, 1) error = %v", err)
	}
	if !strings.Contains(err.Error(), "division by zero") {
		t.Errorf("log(8, 1) message = %q", err.Error())
	}
}

// TestRemainderAndIntegral checks remainder and trunc helpers.
func TestRemainderAndIntegral(t *testing.T) {
	if got := mRemainder(6.5, 2.0); got != 0.5 {
		t.Errorf("mRemainder = %v", got)
	}
	if got := mRemainder(7.5, 2.0); got != -0.5 {
		t.Errorf("mRemainder = %v", got)
	}
	res, err := floatToIntegral(2.0)
	if err != nil || res != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("floatToIntegral = %v, %v", res, err)
	}
	if _, err := floatToIntegral(math.Inf(1)); err == nil {
		t.Error("floatToIntegral(inf) did not fail")
	}
}

// TestDoubleLength checks the double-length helpers underlying fsum.
func TestDoubleLength(t *testing.T) {
	d := dlFastSum(1e100, 1.0)
	if d.hi != 1e100 || d.lo != 1.0 {
		t.Errorf("dlFastSum = %+v", d)
	}
	p := dlMul(0.1, 0.1)
	if p.lo == 0 {
		t.Errorf("dlMul lost the low part: %+v", p)
	}
	tl := tlFma(0.1, 0.1, tripleLength{})
	if got := tlToD(tl); math.Abs(got-0.01) > 1e-15 {
		t.Errorf("tlFma = %v", got)
	}
}
