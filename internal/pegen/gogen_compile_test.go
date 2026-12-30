// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegen

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// writeTempModule writes files into a temporary module that imports the
// repository's pegenrt package through a replace directive.  The module path
// sits under github.com/go-python/gpython so that the temporary module may
// import the internal pegenrt package.
func writeTempModule(t *testing.T, files map[string]string) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	gomod := "module github.com/go-python/gpython/pegentest\n\ngo 1.27\n\nrequire github.com/go-python/gpython v0.0.0\n\nreplace github.com/go-python/gpython => " + root + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(gomod), 0644); err != nil {
		t.Fatal(err)
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// runTempProgram builds and runs the main package in dir and returns its
// combined output.
func runTempProgram(t *testing.T, dir string) string {
	t.Helper()
	return runTempProgramArgs(t, dir, ".")
}

// runTempProgramArgs builds and runs the main package in dir with extra go
// run arguments, such as -race, and returns its combined output.
func runTempProgramArgs(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("go", append([]string{"run"}, args...)...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOFLAGS=-mod=mod")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go run %v in %s: %v\n%s", args, dir, err, out)
	}
	return string(out)
}

// TestGeneratedSmallGrammarCompilesAndRuns generates a parser for a grammar
// with actions, left recursion and memoization into a temporary module,
// compiles it with the Go toolchain and runs it over a token stream.  It
// exercises the default concurrency mode (a+b): the slice path, the pipeline
// and the ParseParallel batch entry point.
func TestGeneratedSmallGrammarCompilesAndRuns(t *testing.T) {
	src := strings.Join([]string{
		"start[str]: e=expr ENDMARKER { e }",
		"expr[str]: e=expr '+' t=term { plus ( e , t ) } | t=term { t }",
		"term[str] (memo): NAME { name.string }",
		"",
	}, "\n")
	out := generateFor(t, src, GenerateOptions{
		Pkg:         "main",
		Source:      "small.gram",
		Concurrency: "ab",
		TypeMap:     map[string]string{"str": "string"},
	})
	mainSrc := `package main

import (
	"fmt"
	"os"

	"github.com/go-python/gpython/internal/pegenrt"
)

// scanSource splits src into NAME words and single-byte OP tokens.
func scanSource(src []byte, emit func(pegenrt.Token) bool) error {
	line, col := 1, 1
	for i := 0; i < len(src); {
		c := src[i]
		if c == ' ' || c == '\n' {
			i++
			col++
			continue
		}
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			start := i
			for i < len(src) && ((src[i] >= 'a' && src[i] <= 'z') || (src[i] >= 'A' && src[i] <= 'Z')) {
				i++
			}
			if !emit(pegenrt.Token{Kind: "NAME", Text: string(src[start:i]), Line: line, Col: col}) {
				return nil
			}
			col += i - start
			continue
		}
		if !emit(pegenrt.Token{Kind: "OP", Text: string(c), Line: line, Col: col}) {
			return nil
		}
		i++
		col++
	}
	emit(pegenrt.Token{Kind: "ENDMARKER", Line: line, Col: col})
	return nil
}

func actionExpr0(p *pegenrt.Parser, e string, literal pegenrt.Token, t string) string {
	return e + "+" + t
}

func actionTerm0(p *pegenrt.Parser, name pegenrt.Token) string {
	return name.Text
}

func main() {
	v, p, ok, err := pegenParseSource([]byte("a + b + c"))
	if err != nil || !ok {
		fmt.Fprintln(os.Stderr, "parse failed:", err, "furthest", p.Furthest())
		os.Exit(1)
	}
	fmt.Println(v)
	res := ParseParallel([][]byte{[]byte("x + y"), []byte("z")}, 2)
	fmt.Println(len(res), res[0].OK, res[0].Value, res[1].OK, res[1].Value)
	big := []byte("a")
	for len(big) < 70000 {
		big = append(big, []byte(" + b")...)
	}
	v, p, ok, err = pegenParseSource(big)
	if err != nil || !ok {
		fmt.Fprintln(os.Stderr, "big parse failed:", err, "furthest", p.Furthest())
		os.Exit(1)
	}
	fmt.Println(len(v) > 1000)
}
`
	dir := writeTempModule(t, map[string]string{"parser.go": out, "main.go": mainSrc})
	got := runTempProgram(t, dir)
	lines := strings.Split(strings.TrimSpace(got), "\n")
	if len(lines) != 3 {
		t.Fatalf("program output = %q, want 3 lines", got)
	}
	if lines[0] != "a+b+c" {
		t.Errorf("left-recursive action result = %q, want a+b+c", lines[0])
	}
	if lines[1] != "2 true x+y true z" {
		t.Errorf("ParseParallel output = %q, want %q", lines[1], "2 true x+y true z")
	}
	if lines[2] != "true" {
		t.Errorf("pipeline result = %q, want true (a non-trivial left-recursive sum)", lines[2])
	}
}

// TestGeneratedFeatureGrammarCompiles generates a parser with groups, loops,
// a gather, optionals, lookaheads and a cut with actions skipped, compiles
// it in a temporary module and runs it on a matching and a failing input.
func TestGeneratedFeatureGrammarCompiles(t *testing.T) {
	src := strings.Join([]string{
		"start: NAME? NAME* ','.NUMBER+ ('x' | STRING) !DEDENT",
		"",
	}, "\n")
	out := generateFor(t, src, GenerateOptions{
		Pkg:         "main",
		Source:      "feature.gram",
		SkipActions: true,
		Concurrency: "off",
	})
	mainSrc := `package main

import (
	"fmt"
	"os"

	"github.com/go-python/gpython/internal/pegenrt"
)

// scanSource turns space separated words into NAME, NUMBER or OP tokens;
// "x" is an OP token, other words are NAME.
func scanSource(src []byte, emit func(pegenrt.Token) bool) error {
	toks := []pegenrt.Token{}
	col := 1
	for _, f := range splitFields(string(src)) {
		kind := "NAME"
		if f == "," {
			kind = "OP"
		}
		if len(f) > 0 && f[0] >= '0' && f[0] <= '9' {
			kind = "NUMBER"
		}
		toks = append(toks, pegenrt.Token{Kind: kind, Text: f, Line: 1, Col: col})
		col += len(f) + 1
	}
	toks = append(toks, pegenrt.Token{Kind: "ENDMARKER", Line: 1, Col: col})
	for _, tok := range toks {
		if !emit(tok) {
			return nil
		}
	}
	return nil
}

func splitFields(s string) []string {
	var out []string
	start := -1
	for i := 0; i < len(s); i++ {
		if s[i] == ' ' || s[i] == '\n' {
			if start >= 0 {
				out = append(out, s[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
	}
	if start >= 0 {
		out = append(out, s[start:])
	}
	return out
}

func main() {
	_, p, ok, err := pegenParseSource([]byte("a b 1 , 2 x"))
	if err != nil || !ok {
		fmt.Fprintln(os.Stderr, "valid input failed:", err, "furthest", p.Furthest())
		os.Exit(1)
	}
	_, _, ok, _ = pegenParseSource([]byte("a b , x"))
	if ok {
		fmt.Fprintln(os.Stderr, "invalid input matched")
		os.Exit(1)
	}
	fmt.Println("ok")
}
`
	dir := writeTempModule(t, map[string]string{"parser.go": out, "main.go": mainSrc})
	if got := strings.TrimSpace(runTempProgram(t, dir)); got != "ok" {
		t.Errorf("program output = %q, want ok", got)
	}
}

// TestGeneratedSourceParsesWithGoParser checks that generated files are
// syntactically valid Go for the smallest grammar and for the metagrammar.
func TestGeneratedSourceParsesWithGoParser(t *testing.T) {
	small := generateFor(t, "start: NAME\n", GenerateOptions{SkipActions: true})
	checkGoSource(t, small)

	src, err := os.ReadFile("../../Grammar/metagrammar.gram")
	if err != nil {
		t.Fatal(err)
	}
	g, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := Generate(&buf, g, nil, GenerateOptions{
		Pkg:         "pegen",
		Source:      "metagrammar.gram",
		MemoAll:     true,
		Concurrency: "ab",
		TypeMap:     MetaTypes(),
		RuleTypes:   MetaRuleTypes(),
	}); err != nil {
		t.Fatal(err)
	}
	checkGoSource(t, buf.String())
}

// TestGeneratedSpeculativeMatchesSequential generates the same grammar twice,
// once with concurrency off and once with abc (speculative alternatives) and
// runs both, under the race detector, over a set of inputs that exercise
// ordered choice, a cut and an action error.  The two must agree on accept,
// value and error for every input, and the speculative parser must not leak
// goroutines.
func TestGeneratedSpeculativeMatchesSequential(t *testing.T) {
	src := strings.Join([]string{
		"start[str]:",
		"    | a=NAME '=' ~ NUMBER { equal ( p , a , number ) }",
		"    | b=NAME ':' NUMBER { colon ( p , b , number ) }",
		"    | NAME { bare ( p , name ) }",
		"",
	}, "\n")
	support := func(pkg string) string {
		return `package ` + pkg + `

import (
	"errors"

	"github.com/go-python/gpython/internal/pegenrt"
)

// scanSource splits src into NAME words, numbers and single-byte OP tokens.
func scanSource(src []byte, emit func(pegenrt.Token) bool) error {
	col := 1
	for i := 0; i < len(src); {
		c := src[i]
		if c == ' ' || c == '\n' {
			i++
			col++
			continue
		}
		if c >= 'a' && c <= 'z' {
			start := i
			for i < len(src) && src[i] >= 'a' && src[i] <= 'z' {
				i++
			}
			if !emit(pegenrt.Token{Kind: "NAME", Text: string(src[start:i]), Line: 1, Col: col}) {
				return nil
			}
			col += i - start
			continue
		}
		if c >= '0' && c <= '9' {
			if !emit(pegenrt.Token{Kind: "NUMBER", Text: string(c), Line: 1, Col: col}) {
				return nil
			}
			i++
			col++
			continue
		}
		if !emit(pegenrt.Token{Kind: "OP", Text: string(c), Line: 1, Col: col}) {
			return nil
		}
		i++
		col++
	}
	emit(pegenrt.Token{Kind: "ENDMARKER", Line: 1, Col: col})
	return nil
}

func actionStart0(p *pegenrt.Parser, a pegenrt.Token, literal pegenrt.Token, number pegenrt.Token) string {
	if a.Text == "err" {
		p.SetError(errors.New("bad equal"))
		return ""
	}
	return a.Text + "=" + number.Text
}

func actionStart1(p *pegenrt.Parser, b pegenrt.Token, literal pegenrt.Token, number pegenrt.Token) string {
	return b.Text + ":" + number.Text
}

func actionStart2(p *pegenrt.Parser, name pegenrt.Token) string {
	return "bare:" + name.Text
}
`
	}
	seqSrc := generateFor(t, src, GenerateOptions{
		Pkg:         "seq",
		Source:      "cut.gram",
		Concurrency: "ab",
		TypeMap:     map[string]string{"str": "string"},
	})
	specSrc := generateFor(t, src, GenerateOptions{
		Pkg:         "spec",
		Source:      "cut.gram",
		Concurrency: "abc",
		TypeMap:     map[string]string{"str": "string"},
	})
	if !strings.Contains(specSrc, "parseStartAlt0") {
		t.Fatal("abc mode did not emit per-alternative methods")
	}
	if !strings.Contains(specSrc, "atomic.StoreInt32(&cancel, 1)") {
		t.Fatal("abc mode did not emit the cancellation store")
	}
	mainSrc := `package main

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/go-python/gpython/pegentest/seq"
	"github.com/go-python/gpython/pegentest/spec"
)

func main() {
	inputs := []string{"x = 1", "x : 2", "x", "x =", "err = 1", "x :", "", "y = 42"}
	sources := make([][]byte, len(inputs))
	for i, s := range inputs {
		sources[i] = []byte(s)
	}
	base := runtime.NumGoroutine()
	for iter := 0; iter < 20; iter++ {
		rs := seq.ParseParallel(sources, 3)
		rp := spec.ParseParallel(sources, 4)
		if len(rs) != len(rp) {
			fmt.Fprintln(os.Stderr, "result count differs")
			os.Exit(1)
		}
		for i := range sources {
			errs, errp := "", ""
			if rs[i].Err != nil {
				errs = rs[i].Err.Error()
			}
			if rp[i].Err != nil {
				errp = rp[i].Err.Error()
			}
			if rs[i].OK != rp[i].OK || rs[i].Value != rp[i].Value || errs != errp {
				fmt.Fprintf(os.Stderr, "input %q: seq=(%v,%q,%q) spec=(%v,%q,%q)\n",
					inputs[i], rs[i].OK, rs[i].Value, errs, rp[i].OK, rp[i].Value, errp)
				os.Exit(1)
			}
		}
	}
	// Pin the expected ordered-choice, cut and error results.
	want := []struct {
		ok  bool
		val string
		err string
	}{
		{true, "x=1", ""},
		{true, "x:2", ""},
		{true, "bare:x", ""},
		{false, "", ""},
		{false, "", "bad equal"},
		{true, "bare:x", ""},
		{false, "", ""},
		{true, "y=4", ""},
	}
	one := seq.ParseParallel(sources, 1)
	for i, w := range want {
		errs := ""
		if one[i].Err != nil {
			errs = one[i].Err.Error()
		}
		if one[i].OK != w.ok || one[i].Value != w.val || errs != w.err {
			fmt.Fprintf(os.Stderr, "unexpected result for %q: (%v,%q,%q), want (%v,%q,%q)\n",
				inputs[i], one[i].OK, one[i].Value, errs, w.ok, w.val, w.err)
			os.Exit(1)
		}
	}
	// Repeated single-source speculative parses exercise the slice path.
	single := [][]byte{[]byte("a = 9")}
	for iter := 0; iter < 200; iter++ {
		r1 := spec.ParseParallel(single, 1)
		r2 := seq.ParseParallel(single, 1)
		if !r1[0].OK || r1[0].Value != "a=9" || !r2[0].OK || r2[0].Value != "a=9" {
			fmt.Fprintln(os.Stderr, "single-source mismatch", r1[0], r2[0])
			os.Exit(1)
		}
	}
	for i := 0; i < 2000 && runtime.NumGoroutine() > base; i++ {
		time.Sleep(time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > base {
		fmt.Fprintf(os.Stderr, "goroutine leak: %d > %d\n", got, base)
		os.Exit(1)
	}
	fmt.Println("ok")
}
`
	dir := writeTempModule(t, map[string]string{
		"seq/parser.go":   seqSrc,
		"seq/support.go":  support("seq"),
		"spec/parser.go":  specSrc,
		"spec/support.go": support("spec"),
		"main.go":         mainSrc,
	})
	if got := strings.TrimSpace(runTempProgramArgs(t, dir, "-race", ".")); got != "ok" {
		t.Errorf("speculative runner output = %q, want ok", got)
	}
}
