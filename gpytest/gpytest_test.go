// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gpytest

import (
	"strings"
	"testing"
)

// TestRunCaseAcceptsHoldingCases checks every operation of the harness on a
// case that holds, so the generated case tables can rely on it.
func TestRunCaseAcceptsHoldingCases(t *testing.T) {
	cases := []Case{
		{Case: "equal", Op: OpEqual, Expr: "'ab' + 'c'", Want: "'abc'"},
		{Case: "notequal", Op: OpNotEqual, Expr: "1", Want: "2"},
		{Case: "true", Op: OpTrue, Expr: "1 < 2"},
		{Case: "false", Op: OpFalse, Expr: "1 > 2"},
		{Case: "isnone", Op: OpIsNone, Expr: "None"},
		{Case: "isnotnone", Op: OpIsNotNone, Expr: "0"},
		{Case: "in", Op: OpIn, Expr: "'abc'", Want: "'b'"},
		{Case: "notin", Op: OpNotIn, Expr: "'abc'", Want: "'z'"},
		{Case: "raises", Op: OpRaises, Expr: "no_such_name_xyz", Raises: "NameError"},
		{Case: "imports", Op: OpEqual, Imports: []string{"import math"},
			Expr: "math.floor(1.5)", Want: "1"},
	}
	for _, c := range cases {
		if err := RunCase(c); err != nil {
			t.Errorf("%s: %v", c.Case, err)
		}
	}
}

// TestRunCaseRejectsFailingCases checks that a case which does not hold is
// reported with the reason, not hidden.
func TestRunCaseRejectsFailingCases(t *testing.T) {
	cases := []struct {
		name string
		c    Case
		want string
	}{
		{"equal", Case{Op: OpEqual, Expr: "'a'", Want: "'b'"}, "assert equal failed"},
		{"true", Case{Op: OpTrue, Expr: "0"}, "assert true failed"},
		{"wrong exception", Case{Op: OpRaises, Expr: "no_such_name_xyz", Raises: "TypeError"}, "did not raise TypeError"},
		{"no exception", Case{Op: OpRaises, Expr: "1", Raises: "NameError"}, "did not raise NameError"},
		{"missing import", Case{Op: OpEqual, Imports: []string{"import gpytest_no_such_module"},
			Expr: "1", Want: "1"}, "run:"},
	}
	for _, tc := range cases {
		err := RunCase(tc.c)
		if err == nil {
			t.Errorf("%s: RunCase accepted a failing case", tc.name)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error %q does not contain %q", tc.name, err, tc.want)
		}
	}
}

// TestScriptRecordsTheOutcome checks the generated script shape.
func TestScriptRecordsTheOutcome(t *testing.T) {
	c := Case{Op: OpEqual, Imports: []string{"import math"}, Expr: "1", Want: "1"}
	script := c.Script()
	for _, want := range []string{"import math\n", "__gpytest_ok__ = not not (", "== (1)"} {
		if !strings.Contains(script, want) {
			t.Errorf("script does not contain %q:\n%s", want, script)
		}
	}
	r := Case{Op: OpRaises, Expr: "1 // 0", Raises: "ZeroDivisionError"}
	rscript := r.Script()
	for _, want := range []string{"__gpytest_ok__ = False", "try:", "except ZeroDivisionError:", "except BaseException:"} {
		if !strings.Contains(rscript, want) {
			t.Errorf("raises script does not contain %q:\n%s", want, rscript)
		}
	}
}
