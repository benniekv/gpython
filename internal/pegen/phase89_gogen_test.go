// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegen

import (
	"strings"
	"testing"
)

// TestGenerateInvalidRulesGuard checks that invalid_* rules are guarded by
// the runtime's InvalidRules switch, so the first parse pass skips them.
func TestGenerateInvalidRulesGuard(t *testing.T) {
	out := generateFor(t, "start: NAME | invalid_start\ninvalid_start: NUMBER\n", GenerateOptions{SkipActions: true})
	if !strings.Contains(out, "if !p.InvalidRules() {") {
		t.Error("generated invalid_ rule has no InvalidRules guard")
	}
	if strings.Count(out, "if !p.InvalidRules() {") != 1 {
		t.Errorf("InvalidRules guard count = %d, want 1 (only the invalid_ rule)",
			strings.Count(out, "if !p.InvalidRules() {"))
	}
	checkGoSource(t, out)
}

// TestGenerateHardKeywordFilter checks that single-quoted identifier literals
// are emitted as the hard keyword set, and that NewPegParser and the stream
// entry point install it.
func TestGenerateHardKeywordFilter(t *testing.T) {
	out := generateFor(t, "start: 'if' NAME \"match\"\n", GenerateOptions{SkipActions: true})
	for _, want := range []string{
		`var pegenHardKeywords = map[string]struct{}{`,
		`"if": {},`,
		`p.SetHardKeywords(pegenHardKeywords)`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("generated source does not contain %q", want)
		}
	}
	if strings.Contains(out, `"match": {},`+"\n\t}") && !strings.Contains(out, "pegenSoftKeywords") {
		t.Error("soft keyword was treated as a hard keyword")
	}
	checkGoSource(t, out)

	// A grammar with no hard keywords keeps the original NewPegParser body.
	plain := generateFor(t, "start: NAME\n", GenerateOptions{SkipActions: true})
	if strings.Contains(plain, "pegenHardKeywords") {
		t.Error("hard keyword set emitted for a grammar without hard keywords")
	}
	checkGoSource(t, plain)
}
