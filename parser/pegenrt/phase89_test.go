// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegenrt

import "testing"

// TestHardKeywords checks that a NAME match rejects the hard keywords the
// generated parser installs, while keyword and soft keyword matches and
// non-keyword names still work.
func TestHardKeywords(t *testing.T) {
	p := New(toks("NAME", "if", "NAME", "lambda", "NAME", "match", "NAME", "x"))
	p.SetHardKeywords(map[string]struct{}{"if": {}, "lambda": {}})
	if _, ok := p.ExpectKind("NAME"); ok {
		t.Fatal("ExpectKind(NAME) matched the hard keyword if")
	}
	if p.Pos() != 0 {
		t.Errorf("failed NAME match moved the cursor to %d", p.Pos())
	}
	if tok, ok := p.ExpectKeyword("if"); !ok || tok.Text != "if" {
		t.Fatalf("ExpectKeyword(if) = %v, %v; want if", tok, ok)
	}
	if _, ok := p.ExpectKind("NAME"); ok {
		t.Fatal("ExpectKind(NAME) matched the hard keyword lambda")
	}
	if tok, ok := p.ExpectKeyword("lambda"); !ok || tok.Text != "lambda" {
		t.Fatalf("ExpectKeyword(lambda) = %v, %v; want lambda", tok, ok)
	}
	if tok, ok := p.ExpectKind("NAME"); !ok || tok.Text != "match" {
		t.Fatalf("ExpectKind(NAME) on soft keyword match = %v, %v; want match", tok, ok)
	}
	if tok, ok := p.ExpectKind("NAME"); !ok || tok.Text != "x" {
		t.Fatalf("ExpectKind(NAME) on x = %v, %v; want x", tok, ok)
	}
}

// TestInvalidRulesToggle checks that invalid rules are off by default and
// can be enabled for a second error-reporting pass.
func TestInvalidRulesToggle(t *testing.T) {
	p := New(toks("NAME", "x"))
	if p.InvalidRules() {
		t.Error("InvalidRules is on by default")
	}
	p.SetInvalidRules(true)
	if !p.InvalidRules() {
		t.Error("SetInvalidRules(true) did not enable invalid rules")
	}
	p.SetInvalidRules(false)
	if p.InvalidRules() {
		t.Error("SetInvalidRules(false) did not disable invalid rules")
	}
}

// TestTraceRecordsSpans checks that NoteRule appends rule spans in order and
// that Trace returns them unchanged.
func TestTraceRecordsSpans(t *testing.T) {
	p := New(toks("NAME", "x", "NUMBER", "1"))
	if got := p.Trace(); got != nil {
		t.Fatalf("fresh Trace = %v, want nil", got)
	}
	p.NoteRule("atom", 0, 1)
	p.NoteRule("file", 0, 3)
	got := p.Trace()
	if len(got) != 2 {
		t.Fatalf("Trace has %d spans, want 2", len(got))
	}
	if got[0].Rule != "atom" || got[0].Start != 0 || got[0].End != 1 {
		t.Errorf("span 0 = %+v", got[0])
	}
	if got[1].Rule != "file" || got[1].Start != 0 || got[1].End != 3 {
		t.Errorf("span 1 = %+v", got[1])
	}
}
