// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegen

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"runtime"
	"testing"
	"time"

	"github.com/go-python/gpython/internal/pegenrt"
)

// loadCarried returns the carried grammar sources used by the self-host
// tests: the metagrammar, and python.gram with its Tokens file.
func loadCarried(t *testing.T) (metaSrc, pySrc []byte) {
	t.Helper()
	var err error
	metaSrc, err = os.ReadFile("../../Grammar/metagrammar.gram")
	if err != nil {
		t.Fatal(err)
	}
	pySrc, err = os.ReadFile("../../Grammar/python.gram")
	if err != nil {
		t.Fatal(err)
	}
	return metaSrc, pySrc
}

// TestSelfHostMatchesOracle checks that the generated metagrammar parser and
// the hand-written oracle of phase 87 produce the same grammar model for both
// carried grammars: the clean and full dumps compare equal and the models
// are deeply equal, positions included.
func TestSelfHostMatchesOracle(t *testing.T) {
	metaSrc, pySrc := loadCarried(t)
	for _, tc := range []struct {
		name string
		src  []byte
	}{
		{"metagrammar", metaSrc},
		{"python.gram", pySrc},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(tc.src)
			if err != nil {
				t.Fatalf("generated Parse: %v", err)
			}
			want, err := oracleParse(tc.src)
			if err != nil {
				t.Fatalf("oracle parse: %v", err)
			}
			if got.String() != want.String() {
				t.Errorf("clean dump differs between generated parser and oracle")
			}
			if got.StringFull() != want.StringFull() {
				t.Errorf("full dump differs between generated parser and oracle")
			}
			if !reflect.DeepEqual(got, want) {
				t.Errorf("generated model is not deeply equal to the oracle model")
			}
		})
	}
}

// TestSelfHostMatchesGoldens checks the generated parser's clean and full
// dumps against the CPython-generated goldens in testdata.
func TestSelfHostMatchesGoldens(t *testing.T) {
	metaSrc, pySrc := loadCarried(t)
	g, err := Parse(pySrc)
	if err != nil {
		t.Fatal(err)
	}
	wantClean, err := os.ReadFile("testdata/clean_grammar.txt")
	if err != nil {
		t.Fatal(err)
	}
	if g.DumpClean() != string(wantClean) {
		t.Error("python.gram clean dump differs from the CPython pegen golden")
	}
	wantFull, err := os.ReadFile("testdata/full_grammar.txt")
	if err != nil {
		t.Fatal(err)
	}
	if g.StringFull()+"\n" != string(wantFull) {
		t.Error("python.gram full dump differs from the CPython pegen golden")
	}
	mg, err := Parse(metaSrc)
	if err != nil {
		t.Fatal(err)
	}
	wantMeta, err := os.ReadFile("testdata/clean_metagrammar.txt")
	if err != nil {
		t.Fatal(err)
	}
	if mg.DumpClean() != string(wantMeta) {
		t.Error("metagrammar clean dump differs from the CPython pegen golden")
	}
}

// TestMetagrammarGeneratorIsReproducible regenerates the metagrammar parser
// from the carried grammar with the options the go:generate entry uses and
// requires the result to be byte for byte the committed metagrammar_gen.go.
func TestMetagrammarGeneratorIsReproducible(t *testing.T) {
	src, err := os.ReadFile("../../Grammar/metagrammar.gram")
	if err != nil {
		t.Fatal(err)
	}
	g, err := Parse(src)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	opts := GenerateOptions{
		Pkg:         "pegen",
		Source:      "metagrammar.gram",
		MemoAll:     true,
		Concurrency: "ab",
		TypeMap:     MetaTypes(),
		RuleTypes:   MetaRuleTypes(),
	}
	if err := Generate(&buf, g, nil, opts); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	committed, err := os.ReadFile("metagrammar_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), committed) {
		t.Fatalf("regenerated metagrammar_gen.go differs from the committed file (%d bytes vs %d bytes)",
			buf.Len(), len(committed))
	}
}

// TestMetagrammarGeneratedParserCompiles checks that the package holding the
// generated metagrammar parser builds: the generated file is the production
// parser of package pegen, so building the package compiles it.
func TestMetagrammarGeneratedParserCompiles(t *testing.T) {
	cmd := exec.Command("go", "build", "./internal/pegen/")
	cmd.Dir = filepath.Join("..", "..")
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build ./internal/pegen/: %v\n%s", err, out)
	}
}

// TestScanSourceMatchesTokenize checks that the streaming scanner hook emits
// exactly the token stream Tokenize returns, and that it stops early and
// returns nil when emit returns false.
func TestScanSourceMatchesTokenize(t *testing.T) {
	src, err := os.ReadFile("../../Grammar/metagrammar.gram")
	if err != nil {
		t.Fatal(err)
	}
	want, err := Tokenize(src)
	if err != nil {
		t.Fatal(err)
	}
	var got []pegenrt.Token
	if err := scanSource(src, func(tok pegenrt.Token) bool {
		got = append(got, tok)
		return true
	}); err != nil {
		t.Fatalf("scanSource: %v", err)
	}
	if len(got) != len(want) {
		t.Fatalf("scanSource emitted %d tokens, Tokenize %d", len(got), len(want))
	}
	for i := range want {
		w := want[i]
		g := got[i]
		if g.Kind != w.Type.String() || g.Text != w.String || g.Line != w.Pos.Line || g.Col != w.Pos.Col {
			t.Fatalf("token %d: scanSource %+v, Tokenize %+v", i, g, w)
		}
	}
	count := 0
	if err := scanSource(src, func(pegenrt.Token) bool {
		count++
		return count < 3
	}); err != nil {
		t.Fatalf("scanSource with early stop: %v", err)
	}
	if count != 3 {
		t.Errorf("early stop delivered %d tokens, want 3", count)
	}
}

// TestParsePipelineMatchesSlice checks that the scanner-parser pipeline path
// produces the same model as the slice path, and that it stops cleanly on a
// failing source without leaking the scanner goroutine.
func TestParsePipelineMatchesSlice(t *testing.T) {
	metaSrc, pySrc := loadCarried(t)
	for _, tc := range []struct {
		name string
		src  []byte
	}{
		{"metagrammar", metaSrc},
		{"python.gram", pySrc},
	} {
		t.Run(tc.name, func(t *testing.T) {
			want, err := Parse(tc.src)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			got, p, ok, err := pegenParseStream(tc.src)
			if err != nil {
				t.Fatalf("pegenParseStream: %v", err)
			}
			if !ok {
				t.Fatalf("pegenParseStream did not match (furthest %d)", p.Furthest())
			}
			if got.String() != want.String() || got.StringFull() != want.StringFull() {
				t.Error("pipeline parse model differs from the slice parse model")
			}
		})
	}
	// A source that fails early must stop the scanner goroutine.
	base := runtime.NumGoroutine()
	bad := []byte("start:\n    | a\n    |\n")
	for i := 0; i < 20; i++ {
		_, _, ok, err := pegenParseStream(bad)
		if ok || err != nil {
			t.Fatalf("bad source: ok=%v err=%v, want a plain mismatch", ok, err)
		}
	}
	for i := 0; i < 1000 && runtime.NumGoroutine() > base; i++ {
		time.Sleep(time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > base {
		t.Errorf("goroutines after pipeline errors = %d, want at most %d", got, base)
	}
}

// TestParseParallel checks the batch entry point: one result per source in
// input order, failures contained in their own result, and no leaked
// goroutines.
func TestParseParallel(t *testing.T) {
	metaSrc, pySrc := loadCarried(t)
	bad := []byte("start:\n    | a\n    |\n")
	sources := [][]byte{metaSrc, bad, pySrc, metaSrc, pySrc}
	wantClean, err := Parse(pySrc)
	if err != nil {
		t.Fatal(err)
	}
	metaClean, err := Parse(metaSrc)
	if err != nil {
		t.Fatal(err)
	}
	base := runtime.NumGoroutine()
	for _, workers := range []int{0, 1, 2, 4, 8} {
		results := ParseParallel(sources, workers)
		if len(results) != len(sources) {
			t.Fatalf("workers=%d: results = %d, want %d", workers, len(results), len(sources))
		}
		for i, r := range results {
			switch i {
			case 1:
				if r.OK {
					t.Errorf("workers=%d: bad source %d matched", workers, i)
				}
				if r.Err != nil {
					t.Errorf("workers=%d: bad source %d err = %v, want a plain mismatch", workers, i, r.Err)
				}
			default:
				if !r.OK || r.Err != nil {
					t.Fatalf("workers=%d: source %d: OK=%v err=%v", workers, i, r.OK, r.Err)
				}
				want := metaClean
				switch i {
				case 2, 4:
					want = wantClean
				}
				if r.Value.String() != want.String() {
					t.Errorf("workers=%d: source %d value differs", workers, i)
				}
			}
		}
	}
	for i := 0; i < 1000 && runtime.NumGoroutine() > base; i++ {
		time.Sleep(time.Millisecond)
	}
	if got := runtime.NumGoroutine(); got > base {
		t.Errorf("goroutines after ParseParallel = %d, want at most %d", got, base)
	}
}

// TestParseParallelEmpty checks the empty and nil batch cases.
func TestParseParallelEmpty(t *testing.T) {
	if got := ParseParallel(nil, 4); len(got) != 0 {
		t.Errorf("ParseParallel(nil) returned %d results", len(got))
	}
	if got := ParseParallel([][]byte{}, 0); len(got) != 0 {
		t.Errorf("ParseParallel(empty) returned %d results", len(got))
	}
}

// TestParseParallelScannerError checks that a scanner error is contained in
// its own source's result and does not stop the other sources.
func TestParseParallelScannerError(t *testing.T) {
	good, err := os.ReadFile("../../Grammar/metagrammar.gram")
	if err != nil {
		t.Fatal(err)
	}
	badScan := []byte("start:\n    | a\n   | b\n")
	results := ParseParallel([][]byte{good, badScan, good}, 2)
	if !results[0].OK || !results[2].OK {
		t.Fatalf("good sources failed: %+v", results)
	}
	if results[1].OK || results[1].Err == nil {
		t.Fatalf("bad scan result = OK %v err %v, want an error", results[1].OK, results[1].Err)
	}
}
