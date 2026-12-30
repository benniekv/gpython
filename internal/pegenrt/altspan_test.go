// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegenrt

// This file tests the AltSpan position record that carries EXTRA to an
// action: the start of the alternative's first token and the start of its
// last consumed token.

import "testing"

// TestAltSpan checks SetAltSpan and AltSpan over non-empty and empty token
// ranges.
func TestAltSpan(t *testing.T) {
	p := New([]Token{
		{Kind: "NAME", Text: "a", Line: 1, Col: 1},
		{Kind: "OP", Text: "=", Line: 1, Col: 3},
		{Kind: "NUMBER", Text: "1", Line: 1, Col: 5},
		{Kind: "NEWLINE", Line: 1, Col: 6},
	})
	if got := p.AltSpan(); got != (AltSpan{}) {
		t.Errorf("initial AltSpan = %+v, want zero", got)
	}
	p.SetAltSpan(0, 3)
	want := AltSpan{StartLine: 1, StartCol: 1, EndLine: 1, EndCol: 5}
	if got := p.AltSpan(); got != want {
		t.Errorf("AltSpan(0,3) = %+v, want %+v", got, want)
	}
	// A range spanning two lines ends at the last token's start position.
	p2 := New([]Token{
		{Kind: "NAME", Text: "a", Line: 2, Col: 1},
		{Kind: "NUMBER", Text: "1", Line: 3, Col: 7},
	})
	p2.SetAltSpan(0, 1)
	want = AltSpan{StartLine: 2, StartCol: 1, EndLine: 2, EndCol: 1}
	if got := p2.AltSpan(); got != want {
		t.Errorf("single-token AltSpan = %+v, want %+v", got, want)
	}
	p2.SetAltSpan(0, 2)
	want = AltSpan{StartLine: 2, StartCol: 1, EndLine: 3, EndCol: 7}
	if got := p2.AltSpan(); got != want {
		t.Errorf("two-token AltSpan = %+v, want %+v", got, want)
	}
	// An empty range reports the start token for both ends.
	p2.SetAltSpan(1, 1)
	want = AltSpan{StartLine: 3, StartCol: 7, EndLine: 3, EndCol: 7}
	if got := p2.AltSpan(); got != want {
		t.Errorf("empty AltSpan = %+v, want %+v", got, want)
	}
}
