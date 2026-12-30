// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"strings"
	"testing"
)

// TestSplitbinsReconstructs checks splitbins chooses a decomposition that
// reproduces every input value, for several table shapes.
func TestSplitbinsReconstructs(t *testing.T) {
	tables := [][]int{
		{0},
		{0, 1, 2, 3},
		{0, 0, 0, 0, 1, 1, 1, 1, 2, 2, 2, 2},
		{5, 5, 7, 7, 5, 5, 7, 7, 9, 9, 9, 9, 9, 9, 9, 9},
		make([]int, 300),
	}
	tables[4][100] = 3
	tables[4][299] = 4
	for n, table := range tables {
		t1, t2, shift, err := splitbins(table, 0, nil)
		if err != nil {
			t.Fatalf("case %d: splitbins failed: %v", n, err)
		}
		mask := (1 << shift) - 1
		for i, want := range table {
			got := t2[(t1[i>>shift]<<shift)+(i&mask)]
			if got != want {
				t.Fatalf("case %d: index %d = %d, want %d", n, i, got, want)
			}
		}
		if getSize(t1) < 1 || getSize(t1) > 4 {
			t.Errorf("getSize(%v) = %d", t1, getSize(t1))
		}
	}
}

// TestSplitbinsTrace checks trace output goes to the supplied writer.
func TestSplitbinsTrace(t *testing.T) {
	var buf bytes.Buffer
	table := []int{0, 1, 2, 3, 0, 1, 2, 3}
	if _, _, _, err := splitbins(table, 2, &buf); err != nil {
		t.Fatalf("splitbins failed: %v", err)
	}
	for _, want := range []string{"Size of original table:", "Best:"} {
		if !strings.Contains(buf.String(), want) {
			t.Errorf("trace output missing %q:\n%s", want, buf.String())
		}
	}
}

// TestGetSize checks the element-size thresholds.
func TestGetSize(t *testing.T) {
	cases := []struct {
		data []int
		want int
	}{
		{[]int{0, 255}, 1},
		{[]int{256}, 2},
		{[]int{65535}, 2},
		{[]int{65536}, 4},
	}
	for _, c := range cases {
		if got := getSize(c.data); got != c.want {
			t.Errorf("getSize(%v) = %d, want %d", c.data, got, c.want)
		}
	}
}
