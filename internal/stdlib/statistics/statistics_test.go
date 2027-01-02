// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the _statistics accelerator internals.

package statistics

import (
	"math"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestNormalInvCDF checks AS241 quantiles against the CPython 3.15.3 values.
func TestNormalInvCDF(t *testing.T) {
	for _, tc := range []struct {
		p, mu, sigma float64
		want         float64
	}{
		{0.5, 0.0, 1.0, 0.0},
		{0.5, 2.0, 3.0, 2.0},
		{0.975, 0.0, 1.0, 1.959963984540054},
		{0.01, 0.0, 1.0, -2.3263478740408408},
		{0.25, -1.0, 0.5, -1.3372448750980408},
	} {
		got := normalInvCDF(tc.p, tc.mu, tc.sigma)
		if math.Abs(got-tc.want) > 1e-12*math.Max(1, math.Abs(tc.want)) {
			t.Errorf("normalInvCDF(%v,%v,%v) = %.17g, want %.17g", tc.p, tc.mu, tc.sigma, got, tc.want)
		}
	}
}

// TestNormalDistInvCdf checks argument conversion and the parameter guard.
func TestNormalDistInvCdf(t *testing.T) {
	res, err := normalDistInvCdf(nil, pytypes.Tuple{pytypes.Float(0.5), pytypes.Int(1), pytypes.Float(2)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("normalDistInvCdf: %v", err)
	}
	if f, ok := res.(pytypes.Float); !ok || f != 1 {
		t.Errorf("normalDistInvCdf result = %#v", res)
	}
	if _, err := normalDistInvCdf(nil, pytypes.Tuple{pytypes.Float(0), pytypes.Int(0), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("p=0 did not fail")
	} else if !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("p=0 error = %v", err)
	}
	if _, err := normalDistInvCdf(nil, pytypes.Tuple{pytypes.Float(0.5), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("two arguments did not fail")
	}
	if _, err := normalDistInvCdf(nil, pytypes.Tuple{pytypes.Float(0.5), pytypes.Int(0), pytypes.Int(1)}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "p", Value: pytypes.Float(0.5)})); err == nil {
		t.Error("keyword argument did not fail")
	}
	if _, err := realNumber(pytypes.String("x")); err == nil {
		t.Error("realNumber(str) did not fail")
	}
}

// TestStatisticsModuleRegistration checks module registration and the public
// function surface.
func TestStatisticsModuleRegistration(t *testing.T) {
	impl := pytypes.GetModuleImpl("_statistics")
	if impl == nil {
		t.Fatal("_statistics is not registered")
	}
	if impl.Info.Doc != "Accelerators for the statistics module.\n" {
		t.Errorf("_statistics doc = %q", impl.Info.Doc)
	}
	if len(impl.Methods) != 1 || impl.Methods[0].Name != "_normal_dist_inv_cdf" {
		t.Errorf("_statistics methods = %d, want _normal_dist_inv_cdf", len(impl.Methods))
	}
}
