// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegen

import (
	"bytes"
	"go/format"
	"go/parser"
	"go/token"
	"regexp"
	"strings"
	"testing"
)

// generateFor parses src and generates a Go parser for it, failing the test
// on either error.
func generateFor(t *testing.T, src string, opts GenerateOptions) string {
	t.Helper()
	g, err := Parse([]byte(src))
	if err != nil {
		t.Fatalf("Parse(%q): %v", src, err)
	}
	var buf bytes.Buffer
	if err := Generate(&buf, g, nil, opts); err != nil {
		t.Fatalf("Generate(%q): %v", src, err)
	}
	return buf.String()
}

// checkGoSource checks that out is valid Go and already gofmt-clean, which
// is what go:generate relies on for byte-for-byte reproduction.
func checkGoSource(t *testing.T, out string) {
	t.Helper()
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, "generated.go", out, parser.ParseComments); err != nil {
		t.Fatalf("generated source does not parse: %v", err)
	}
	formatted, err := format.Source([]byte(out))
	if err != nil {
		t.Fatalf("format.Source: %v", err)
	}
	if string(formatted) != out {
		t.Error("generated source is not gofmt-clean")
	}
}

// TestGenerateGroupLowering checks that a parenthesized group with more than
// one item becomes an artificial _tmp rule, and a single-item group is
// inlined.
func TestGenerateGroupLowering(t *testing.T) {
	out := generateFor(t, "start: 'x' (NAME STRING | NUMBER)\n", GenerateOptions{SkipActions: true})
	if !strings.Contains(out, "parseTmp1") {
		t.Error("multi-item group did not become a _tmp rule")
	}
	if !strings.Contains(out, "func (p *PegParser) parseTmp1() (") {
		t.Error("_tmp_1 rule method missing")
	}
	if !strings.Contains(out, "p.parseTmp1()") {
		t.Error("group call site missing")
	}
	checkGoSource(t, out)

	inlined := generateFor(t, "start: 'x' (NAME)\n", GenerateOptions{SkipActions: true})
	if strings.Contains(inlined, "_tmp_") {
		t.Error("single-item group was not inlined")
	}
	if !strings.Contains(inlined, `p.ExpectKind("NAME")`) {
		t.Error("inlined group did not emit the item match")
	}
	checkGoSource(t, inlined)

	// A group whose alternative has an action cannot be inlined.
	withAction := generateFor(t, "start: 'x' (NAME { f })\n", GenerateOptions{})
	if !strings.Contains(withAction, "parseTmp1") {
		t.Error("group with an action was inlined")
	}
	checkGoSource(t, withAction)
}

// TestGenerateRepeatAndGatherLowering checks the artificial _loop0, _loop1
// and _gather rules and the _loop1 empty check and gather default action.
func TestGenerateRepeatAndGatherLowering(t *testing.T) {
	out := generateFor(t, "start: NAME* STRING+ ','.NUMBER+\n", GenerateOptions{})
	for _, want := range []string{
		"parseLoop01", "parseLoop12", "parseGather4",
		"_loop0_1", "_loop1_2", "_gather_4",
		"if len(children) == 0 {",
		"append([]any{elem}, seq...)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("generated source does not contain %q", want)
		}
	}
	checkGoSource(t, out)

	two := generateFor(t, "start: NAME*\nother: STRING*\n", GenerateOptions{SkipActions: true})
	if !strings.Contains(two, "parseLoop01") || !strings.Contains(two, "parseLoop02") {
		t.Error("two repeat rules did not get separate _loop rules")
	}
	checkGoSource(t, two)
}

// TestGenerateLookaheadAndCut checks that lookaheads become inline
// mark/reset blocks and cuts become the runtime Cut flag.
func TestGenerateLookaheadAndCut(t *testing.T) {
	out := generateFor(t, "start: !NAME &STRING ~ NUMBER\n", GenerateOptions{SkipActions: true})
	if !regexp.MustCompile(`ok = !lok\d+`).MatchString(out) {
		t.Error("negative lookahead did not emit ok = !lok")
	}
	if !regexp.MustCompile(`ok = lok\d+`).MatchString(out) {
		t.Error("positive lookahead did not emit ok = lok")
	}
	for _, want := range []string{"var cut pegenrt.Cut", "cut.Reset()", "cut.Trigger()", "if cut.Triggered() {"} {
		if !strings.Contains(out, want) {
			t.Errorf("generated source does not contain %q", want)
		}
	}
	checkGoSource(t, out)

	// A forced item emits the error path.
	forced := generateFor(t, "start: &&NAME\n", GenerateOptions{SkipActions: true})
	if !strings.Contains(forced, "p.ForcedError(") {
		t.Error("forced item did not emit ForcedError")
	}
	checkGoSource(t, forced)

	// A cut inside a group is rejected by the validator.
	g, err := Parse([]byte("start: (NAME ~ STRING)\n"))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Generate(&buf, g, nil, GenerateOptions{}); err == nil {
		t.Error("Generate accepted a nested cut")
	}
}

// TestGenerateLeftRecursion checks the seed-growing leader wrapper and that
// non-leaders in a cycle are not memoized.
func TestGenerateLeftRecursion(t *testing.T) {
	out := generateFor(t, "start: start 'x' | 'y'\n", GenerateOptions{SkipActions: true})
	for _, want := range []string{
		"func (p *PegParser) parseStart() (any, bool)",
		"parseStartBody",
		"p.MemoStore(ruleID, mark, zero, false, mark)",
		"if !ok || end <= resmark {",
		"p.MemoStore(ruleID, mark, best, bestOK, resmark)",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("generated source does not contain %q", want)
		}
	}
	checkGoSource(t, out)

	cycle := generateFor(t, "@trailer \"T\"\na: b 'x' | 'y'\nb: a 'z' | 'w'\n", GenerateOptions{SkipActions: true})
	if !strings.Contains(cycle, "parseABody") && !strings.Contains(cycle, "parseBBody") {
		t.Error("no leader of the cycle got the seed-growing wrapper")
	}
	checkGoSource(t, cycle)

	// An SCC with no leader is an error from the analysis, reported by
	// Generate.
	g, err := Parse([]byte("@trailer \"T\"\na: b\nb: a | c\nc: d\nd: c | a\n"))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Generate(&buf, g, nil, GenerateOptions{}); err == nil {
		t.Error("Generate accepted an SCC with no leader")
	}
}

// TestGenerateMemoization checks that the default memoizes only rules with
// the (memo) flag, that MemoAll memoizes every rule, and that loop and
// left-recursive rules are not memoized twice.
func TestGenerateMemoization(t *testing.T) {
	out := generateFor(t, "start (memo): NAME\nother: STRING\n", GenerateOptions{SkipActions: true})
	if got := strings.Count(out, "MemoLookup"); got != 1 {
		t.Errorf("MemoLookup count = %d, want 1 (only the (memo) rule)", got)
	}
	checkGoSource(t, out)

	all := generateFor(t, "start (memo): NAME\nother: STRING\n", GenerateOptions{SkipActions: true, MemoAll: true})
	if got := strings.Count(all, "MemoLookup"); got != 2 {
		t.Errorf("MemoLookup count with MemoAll = %d, want 2", got)
	}
	checkGoSource(t, all)

	loop := generateFor(t, "start: NAME*\n", GenerateOptions{SkipActions: true, MemoAll: true})
	if got := strings.Count(loop, "MemoLookup"); got != 1 {
		t.Errorf("MemoLookup count for a loop rule = %d, want 1 (loop rules stay unmemoized)", got)
	}

	leader := generateFor(t, "start (memo): start 'x' | 'y'\n", GenerateOptions{SkipActions: true})
	if strings.Contains(leader, "parseStartBody() (any, bool) {\n") && strings.Count(leader, "MemoLookup") != 1 {
		t.Errorf("MemoLookup count for a left-recursive leader = %d, want 1", strings.Count(leader, "MemoLookup"))
	}
	checkGoSource(t, leader)
}

// TestGenerateSkipActions checks that --skip-actions emits no action calls
// and returns zero values.
func TestGenerateSkipActions(t *testing.T) {
	out := generateFor(t, "start: NAME NUMBER { f ( x ) }\n", GenerateOptions{SkipActions: true})
	if strings.Contains(out, "actionStart") {
		t.Error("skip-actions emitted an action call")
	}
	if !strings.Contains(out, "return zero, true") {
		t.Error("skip-actions did not return the zero value")
	}
	checkGoSource(t, out)
}

// TestGenerateActions checks the action call naming and argument order, the
// pass-through and default actions, and binding name deduplication.
func TestGenerateActions(t *testing.T) {
	out := generateFor(t, "start: NAME NUMBER { f ( x ) }\n", GenerateOptions{})
	if !strings.Contains(out, "actionStart0(p.Parser, name, number)") {
		t.Error("action call not emitted with the bindings in grammar order")
	}
	checkGoSource(t, out)

	pass := generateFor(t, "start: NAME { name }\n", GenerateOptions{})
	if strings.Contains(pass, "actionStart0") {
		t.Error("pass-through action emitted an action call")
	}
	if !strings.Contains(pass, "return name, true") {
		t.Error("pass-through action did not return the binding")
	}

	typed := generateFor(t, "start[plain]: NAME\n", GenerateOptions{
		SkipActions: true,
		TypeMap:     map[string]string{"plain": "pegenrt.Token"},
	})
	if !strings.Contains(typed, "func (p *PegParser) parseStart() (pegenrt.Token, bool)") {
		t.Error("rule signature did not use the TypeMap")
	}
	checkGoSource(t, typed)

	single := generateFor(t, "start[plain]: NAME\n", GenerateOptions{TypeMap: map[string]string{"plain": "pegenrt.Token"}})
	if !strings.Contains(single, "return name, true") {
		t.Error("single-binding default action did not return the binding")
	}

	zero := generateFor(t, "start: !NAME\n", GenerateOptions{})
	if !strings.Contains(zero, "return zero, true") {
		t.Error("zero-binding default action did not return zero")
	}
	checkGoSource(t, zero)

	multi := generateFor(t, "start: NAME NUMBER\n", GenerateOptions{})
	if !strings.Contains(multi, "return []any{name, number}, true") {
		t.Error("multi-binding default action did not return a list")
	}

	dedup := generateFor(t, "start: NAME NAME NAME\n", GenerateOptions{})
	if !strings.Contains(dedup, "[]any{name, name1, name2}") {
		t.Error("repeated bindings were not deduplicated")
	}

	opt := generateFor(t, "start: a=NAME b=NAME? c=NAME\n", GenerateOptions{})
	for _, want := range []string{"var b pegenrt.Token", "p.Reset(om"} {
		if !strings.Contains(opt, want) {
			t.Errorf("optional binding code does not contain %q", want)
		}
	}
	checkGoSource(t, opt)

	annotated := generateFor(t, "start: x[tok]=NAME { f }\n", GenerateOptions{
		TypeMap: map[string]string{"tok": "pegenrt.Token"},
	})
	if !strings.Contains(annotated, "var x pegenrt.Token") {
		t.Error("binding annotation did not use the TypeMap")
	}
	checkGoSource(t, annotated)

	override := generateFor(t, "start: NAME\n", GenerateOptions{
		RuleTypes:   map[string]string{"start": "*Foo"},
		SkipActions: true,
	})
	if !strings.Contains(override, "func (p *PegParser) parseStart() (*Foo, bool)") {
		t.Error("RuleTypes override was not applied")
	}
}

// TestGenerateActionErrors checks the errors for alternatives whose
// bindings cannot be the rule's result without an action.
func TestGenerateActionErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		opts GenerateOptions
		want string
	}{
		{
			name: "multi binding typed",
			src:  "start[s]: NAME NUMBER\n",
			opts: GenerateOptions{TypeMap: map[string]string{"s": "string"}},
			want: "binds 2 values",
		},
		{
			name: "single binding type mismatch",
			src:  "start[s]: NAME\n",
			opts: GenerateOptions{TypeMap: map[string]string{"s": "string"}},
			want: "has no action",
		},
		{
			name: "unknown concurrency",
			src:  "start: NAME\n",
			opts: GenerateOptions{Concurrency: "xyz"},
			want: "unknown concurrency mode",
		},
		{
			name: "bad string literal",
			src:  "start: '\\N{BULLET}'\n",
			opts: GenerateOptions{},
			want: "unsupported",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, err := Parse([]byte(tc.src))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			var buf bytes.Buffer
			err = Generate(&buf, g, nil, tc.opts)
			if err == nil {
				t.Fatalf("Generate succeeded, want error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to contain %q", err, tc.want)
			}
		})
	}
}

// TestGenerateTokensAndTypes checks literal matching (keyword, soft keyword,
// operator), token matching, the soft keyword set and typed rule names.
func TestGenerateTokensAndTypes(t *testing.T) {
	out := generateFor(t, "start: 'if' \"match\" '+' NAME NUMBER STRING\n", GenerateOptions{SkipActions: true})
	for _, want := range []string{
		`p.ExpectKeyword("if")`,
		`p.ExpectSoftKeyword("match")`,
		`p.ExpectLiteral("+")`,
		`p.ExpectKind("NAME")`,
		`p.ExpectKind("NUMBER")`,
		`p.ExpectKind("STRING")`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("generated source does not contain %q", want)
		}
	}
	checkGoSource(t, out)

	soft := generateFor(t, "start: SOFT_KEYWORD\nother: \"match\"\n", GenerateOptions{SkipActions: true})
	if !strings.Contains(soft, "p.ExpectSoftKeywordSet(pegenSoftKeywords)") {
		t.Error("SOFT_KEYWORD token did not use the soft keyword set")
	}
	if !strings.Contains(soft, `"match": {}`) {
		t.Error("soft keyword set missing match")
	}
	checkGoSource(t, soft)

	fstr := generateFor(t, "start: FSTRING_START FSTRING_MIDDLE FSTRING_END\n", GenerateOptions{SkipActions: true})
	for _, want := range []string{
		`p.ExpectKind("FSTRING_START")`,
		`p.ExpectKind("FSTRING_MIDDLE")`,
		`p.ExpectKind("FSTRING_END")`,
	} {
		if !strings.Contains(fstr, want) {
			t.Errorf("generated source does not contain %q", want)
		}
	}

	names := generateFor(t, "start: type { f }\nmore_alts: NUMBER\ntype: NAME\n", GenerateOptions{})
	for _, want := range []string{"parseMoreAlts", "parseType", "var typeVal any", "actionStart0(p.Parser, typeVal)"} {
		if !strings.Contains(names, want) {
			t.Errorf("generated source does not contain %q", want)
		}
	}
	checkGoSource(t, names)

	act := generateFor(t, "start: named_item\nnamed_item: NAME { x }\n", GenerateOptions{})
	if !strings.Contains(act, "actionNamedItem0(p.Parser, name)") {
		t.Error("action function name for named_item is not actionNamedItem0")
	}

	escaped := generateFor(t, `start: '\n'`, GenerateOptions{SkipActions: true})
	if !strings.Contains(escaped, `p.ExpectLiteral("\n")`) {
		t.Error("escaped literal was not decoded into the expect call")
	}
	checkGoSource(t, escaped)
}

// TestGenerateConcurrencyModes checks which entry points and imports each
// -concurrency mode emits.
func TestGenerateConcurrencyModes(t *testing.T) {
	src := "start: NAME | NUMBER\n"
	tests := []struct {
		mode                    string
		wantBatch, wantPipeline bool
		wantSpec                bool
	}{
		{mode: "off", wantBatch: false, wantPipeline: false},
		{mode: "a", wantBatch: true, wantPipeline: false},
		{mode: "ab", wantBatch: true, wantPipeline: true},
		{mode: "", wantBatch: true, wantPipeline: true},
		{mode: "abc", wantBatch: true, wantPipeline: true, wantSpec: true},
	}
	for _, tc := range tests {
		t.Run("mode "+tc.mode, func(t *testing.T) {
			out := generateFor(t, src, GenerateOptions{Concurrency: tc.mode, SkipActions: true})
			if got := strings.Contains(out, "func ParseParallel("); got != tc.wantBatch {
				t.Errorf("ParseParallel present = %v, want %v", got, tc.wantBatch)
			}
			if got := strings.Contains(out, "func ParseResult"); got && !tc.wantBatch {
				t.Error("ParseResult emitted without mode a")
			}
			if got := strings.Contains(out, "func pegenParseStream("); got != tc.wantPipeline {
				t.Errorf("pegenParseStream present = %v, want %v", got, tc.wantPipeline)
			}
			if got := strings.Contains(out, "var pegenPipelineThreshold"); got && !tc.wantPipeline {
				t.Error("pipeline threshold emitted without mode b")
			}
			if got := strings.Contains(out, `"runtime"`); got != tc.wantBatch {
				t.Errorf("runtime import present = %v, want %v", got, tc.wantBatch)
			}
			if !strings.Contains(out, "func pegenParseSource(") {
				t.Error("pegenParseSource missing in every mode")
			}
			if !strings.Contains(out, "scanSource(src,") {
				t.Error("scanSource hook not called")
			}
			if got := strings.Contains(out, "atomic.StoreInt32(&cancel, 1)"); got != tc.wantSpec {
				t.Errorf("speculation present = %v, want %v", got, tc.wantSpec)
			}
			if tc.wantSpec && !strings.Contains(out, "p.Parser.Clone(&cancel)") {
				t.Error("abc mode did not emit the parser clone")
			}
			if !tc.wantSpec && strings.Contains(out, "parseStartAlt0") {
				t.Error("speculative methods emitted without mode c")
			}
			checkGoSource(t, out)
		})
	}
}

// TestGenerateFirstRuleEntryPoint checks that a grammar with a trailer and no
// start rule gets the first rule as its Parse entry point.
func TestGenerateFirstRuleEntryPoint(t *testing.T) {
	out := generateFor(t, "@trailer \"T\"\nfile: NAME\nother: STRING\n", GenerateOptions{SkipActions: true})
	if !strings.Contains(out, "return p.parseFile()") {
		t.Error("Parse does not call the first rule")
	}
	if !strings.Contains(out, "func (p *PegParser) parseOther() (") {
		t.Error("second rule method missing")
	}
	checkGoSource(t, out)
}

// TestGenerateValidationErrors checks that Generate runs the validation
// checks pegen's ParserGenerator runs.
func TestGenerateValidationErrors(t *testing.T) {
	for _, tc := range []struct {
		name string
		src  string
		want string
	}{
		{"dangling reference", "start: BOGUS\n", "Dangling reference"},
		{"underscore rule", "_r: NAME\n", "Rule names cannot start with underscore"},
		{"no start rule", "a: NAME\n", "must have a 'start' rule"},
		{"unreachable alternative", "start: NAME | NAME STRING\n", "never be visited"},
		{"underscore binding", "start: _x=NAME\n", "Variable names cannot start with underscore"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, err := Parse([]byte(tc.src))
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			var buf bytes.Buffer
			err = Generate(&buf, g, nil, GenerateOptions{})
			if err == nil {
				t.Fatalf("Generate succeeded, want error containing %q", tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to contain %q", err, tc.want)
			}
		})
	}
}

// TestGenerateRuleMethodCollision checks that two rule names that map to the
// same Go method name are rejected instead of emitting duplicate methods.
func TestGenerateRuleMethodCollision(t *testing.T) {
	g := &Grammar{Rules: []*Rule{
		{Name: "start", Rhs: &Rhs{Alts: []*Alt{{Items: []*NamedItem{{Item: &NameLeaf{Value: "a_b"}}}, Cut: -1}}}},
		{Name: "a_b", Rhs: &Rhs{Alts: []*Alt{{Items: []*NamedItem{{Item: &NameLeaf{Value: "NAME"}}}, Cut: -1}}}},
		{Name: "aB", Rhs: &Rhs{Alts: []*Alt{{Items: []*NamedItem{{Item: &NameLeaf{Value: "NAME"}}}, Cut: -1}}}},
	}}
	var buf bytes.Buffer
	if err := Generate(&buf, g, nil, GenerateOptions{}); err == nil {
		t.Error("Generate accepted colliding Go method names")
	}
}
