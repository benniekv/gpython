// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegen

import (
	"errors"
	"reflect"
	"testing"

	"github.com/go-python/gpython/internal/pegenrt"
)

// TestSyntheticGrammarsMatchOracle parses a set of small grammars with both
// the generated metagrammar parser and the hand-written oracle and requires
// the same model.  The grammars cover every action of metagrammar.gram that
// the carried grammars do not reach on their own.
func TestSyntheticGrammarsMatchOracle(t *testing.T) {
	grammars := map[string]string{
		"one rule":                    "start: NAME\n",
		"one rule with type":          "start[mod_ty]: NAME\n",
		"two rules":                   "start: a\na: NUMBER\n",
		"meta subheader":              "@subheader \"x\"\nstart: NAME\n",
		"meta three forms":            "@a\n@b c\n@d \"e\\n\"\nstart: NAME\n",
		"no action alt":               "start: NAME\nother: NUMBER | STRING\n",
		"dollar alt":                  "start: NAME $\n",
		"action alt":                  "start: NAME { x }\n",
		"dollar action alt":           "start: NAME $ { x }\n",
		"flags":                       "start (memo, other): NAME\n",
		"typed bindings":              "start[mod_ty]: a=NAME b[NUMBER]=NUMBER { f ( a , b ) }\n",
		"annotated rule":              "r[ty]: NAME\nstart: r\n",
		"items":                       "start: NAME ? NAME * NAME + ','.NAME+ [ NAME ] ( NAME | STRING )\n",
		"lookaheads":                  "start: !NAME &STRING NAME\n",
		"forced":                      "start: &&NAME\n",
		"cut":                         "start: NAME ~ STRING | NUMBER\n",
		"multiline alts":              "start:\n    | NAME\n    | NUMBER\n",
		"indented only":               "start:\n    | NAME STRING\n    | STRING\n",
		"first line and continuation": "start: a\n    | b\na: NAME\nb: NUMBER\n",
		"action atoms":                "start: NAME { f ( a ) a * b [ c ] { d } ? : 42 \"s\" + }\n",
		"action nesting":              "start: NAME { {{ x }} }\n",
		"gather sep rule":             "start: ','.NAME+\n",
		"comment and blank":           "# c\n\nstart: NAME\n\n",
	}
	for name, src := range grammars {
		t.Run(name, func(t *testing.T) {
			got, err := Parse([]byte(src))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			want, err := oracleParse([]byte(src))
			if err != nil {
				t.Fatalf("oracleParse: %v", err)
			}
			if got.String() != want.String() {
				t.Errorf("clean dump: generated %q, oracle %q", got.String(), want.String())
			}
			if got.StringFull() != want.StringFull() {
				t.Errorf("full dump: generated %q, oracle %q", got.StringFull(), want.StringFull())
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("models differ:\n generated %+v\n oracle    %+v", got, want)
			}
		})
	}
}

// TestMetaStringDecodeError checks that a meta directive whose string value
// cannot be decoded reports a positioned parse error.
func TestMetaStringDecodeError(t *testing.T) {
	for _, src := range []string{
		"@subheader \"\\N{BULLET}\"\nstart: NAME\n",
		"@subheader f\"x\"\nstart: NAME\n",
	} {
		_, err := Parse([]byte(src))
		if err == nil {
			t.Fatalf("Parse(%q) succeeded, want error", src)
		}
		var pe *ParseError
		if !errors.As(err, &pe) {
			t.Fatalf("Parse(%q) error %T, want *ParseError: %v", src, err, err)
		}
		if pe.Line != 1 || pe.Col != 12 {
			t.Errorf("Parse(%q) error at %d:%d, want 1:12", src, pe.Line, pe.Col)
		}
	}
}

// TestFStringTargetAtomActions checks the three target_atom actions for the
// FSTRING_* tokens.  The carried scanner scans an f-string as a single STRING
// token, so these alternatives are unreachable from source; calling the
// actions directly covers them.
func TestFStringTargetAtomActions(t *testing.T) {
	p := pegenrt.New(nil)
	tok := pegenrt.Token{Kind: "FSTRING_START", Text: "f\"", Line: 1, Col: 1}
	if got := actionTargetAtom6(p, tok); got != "f\"" {
		t.Errorf("actionTargetAtom6 = %q, want %q", got, "f\"")
	}
	tok = pegenrt.Token{Kind: "FSTRING_MIDDLE", Text: "x", Line: 1, Col: 3}
	if got := actionTargetAtom7(p, tok); got != "x" {
		t.Errorf("actionTargetAtom7 = %q, want %q", got, "x")
	}
	tok = pegenrt.Token{Kind: "FSTRING_END", Text: "\"", Line: 1, Col: 4}
	if got := actionTargetAtom8(p, tok); got != "\"" {
		t.Errorf("actionTargetAtom8 = %q, want %q", got, "\"")
	}
	if p.Failed() {
		t.Error("f-string target atom actions set an error")
	}
}

// TestMetaActionsKeepTokenPositions checks that the actions keep the token
// positions in the model's Loc fields.
func TestMetaActionsKeepTokenPositions(t *testing.T) {
	src := "start[mod_ty]:\n    | a=NAME { f ( a ) }\n"
	g, err := Parse([]byte(src))
	if err != nil {
		t.Fatal(err)
	}
	rule, ok := g.Rule("start")
	if !ok {
		t.Fatal("start rule missing")
	}
	if rule.Loc != (Position{Line: 1, Col: 1}) {
		t.Errorf("rule Loc = %v, want 1:1", rule.Loc)
	}
	if rule.Type != "mod_ty" {
		t.Errorf("rule Type = %q, want mod_ty", rule.Type)
	}
	alt := rule.Rhs.Alts[0]
	if alt.Action == nil || alt.Action.Text != "f ( a )" {
		t.Errorf("action = %+v, want text %q", alt.Action, "f ( a )")
	}
	if alt.Action.Loc.Line != 2 {
		t.Errorf("action Loc line = %d, want 2", alt.Action.Loc.Line)
	}
	item := alt.Items[0]
	if item.Name != "a" {
		t.Errorf("item name = %q, want a", item.Name)
	}
	if item.Loc != (Position{Line: 2, Col: 7}) {
		t.Errorf("item Loc = %v, want 2:7", item.Loc)
	}
}
