// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file is the phase 92 performance gate harness.  It parses the same
// repository corpus the phase 89/90 comparators use with both parsers (the
// goyacc parser and the pegen-generated action parser) in the same process,
// with the same pytypes.CompileMode, plus Grammar/python.gram as the stress case.
// It provides the three benchmarks the spec names, a per-file timing table
// and the gate check whose constants are the pass condition of
// 09-hand-written-parser-plan.md Part 10.

import (
	"bytes"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/go-python/gpython/internal/pytypes"
)

// parseBenchFile is one input of the parser benchmark.
type parseBenchFile struct {
	// rel is the corpus-relative path used as the table row name.
	rel string
	// src is the file contents loaded once before timing.
	src []byte
}

// parseBenchCorpus loads the 85-file comparator corpus plus Grammar/python.gram
// as the stress case.  The corpus roots match corpusFiles in
// pegen_compare_test.go; TestParseBenchCorpusMatchesComparator pins the two
// lists equal so the benchmark cannot drift from the equivalence test.
func parseBenchCorpus(tb testing.TB) []parseBenchFile {
	tb.Helper()
	roots := []string{
		filepath.Join("..", "..", "internal", "pytypes", "tests"),
		filepath.Join("..", "..", "internal", "vm", "tests"),
		filepath.Join("..", "..", "internal", "stdlib"),
		filepath.Join("..", "..", "testdata"),
		filepath.Join("..", "..", "examples"),
	}
	var paths []string
	for _, root := range roots {
		if _, err := os.Stat(root); err != nil {
			tb.Fatalf("corpus root %s: %v", root, err)
		}
		err := filepath.Walk(root, func(path string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !fi.IsDir() && strings.HasSuffix(path, ".py") {
				paths = append(paths, path)
			}
			return nil
		})
		if err != nil {
			tb.Fatalf("walk %s: %v", root, err)
		}
	}
	sort.Strings(paths)
	files := make([]parseBenchFile, 0, len(paths)+1)
	for _, path := range paths {
		src, err := os.ReadFile(path)
		if err != nil {
			tb.Fatalf("read %s: %v", path, err)
		}
		files = append(files, parseBenchFile{
			rel: strings.TrimPrefix(filepath.ToSlash(path), "../../"),
			src: src,
		})
	}
	// Grammar/python.gram is not Python source: both parsers (and CPython's
	// parser) reject it at line 3.  It is kept as the stress case the spec
	// names; the table reports its rejection-path time separately from the
	// 85-file gate.
	gram, err := os.ReadFile(filepath.Join("..", "..", "Grammar", "python.gram"))
	if err != nil {
		tb.Fatalf("read Grammar/python.gram: %v", err)
	}
	files = append(files, parseBenchFile{rel: "Grammar/python.gram", src: gram})
	return files
}

// parseBenchGoyacc parses src with the goyacc parser in pytypes.ExecMode, the
// compressor mode the equivalence tests use, and fails tb on a parse error
// for a corpus file.
func parseBenchGoyacc(tb testing.TB, f parseBenchFile) {
	tb.Helper()
	if _, err := ParseGoyacc(bytes.NewReader(f.src), f.rel, pytypes.ExecMode); err != nil {
		tb.Fatalf("goyacc parse %s: %v", f.rel, err)
	}
}

// parseBenchPegen parses src with the pegen-generated action parser and fails
// tb when the file is not accepted without error.
func parseBenchPegen(tb testing.TB, f parseBenchFile) {
	tb.Helper()
	_, _, ok, err := ParsePegAST(f.src)
	if err != nil || !ok {
		tb.Fatalf("pegen parse %s: ok=%v err=%v", f.rel, ok, err)
	}
}

// BenchmarkParseGoyacc parses the whole 85-file corpus once per iteration
// with the goyacc parser.  The per-op figure is the corpus total.
func BenchmarkParseGoyacc(b *testing.B) {
	files := parseBenchCorpus(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, f := range files[:len(files)-1] {
			parseBenchGoyacc(b, f)
		}
	}
}

// BenchmarkParsePegen parses the whole 85-file corpus once per iteration with
// the pegen-generated action parser.
func BenchmarkParsePegen(b *testing.B) {
	files := parseBenchCorpus(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, f := range files[:len(files)-1] {
			parseBenchPegen(b, f)
		}
	}
}

// BenchmarkParseBoth interleaves the two parsers file by file inside one
// benchmark run so both see the same cache, CPU and machine conditions.  The
// ns/op figure is one full interleaved corpus pass (both parsers); the
// reported goyacc_ns and pegen_ns metrics split it per parser.
func BenchmarkParseBoth(b *testing.B) {
	files := parseBenchCorpus(b)
	files = files[:len(files)-1]
	var goyaccTotal, pegenTotal time.Duration
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, f := range files {
			t0 := time.Now()
			parseBenchGoyacc(b, f)
			goyaccTotal += time.Since(t0)
			t0 = time.Now()
			parseBenchPegen(b, f)
			pegenTotal += time.Since(t0)
		}
	}
	b.StopTimer()
	n := time.Duration(b.N * len(files))
	b.ReportMetric(float64(goyaccTotal.Nanoseconds())/float64(n), "goyacc-ns/file")
	b.ReportMetric(float64(pegenTotal.Nanoseconds())/float64(n), "pegen-ns/file")
	b.ReportMetric(float64(pegenTotal)/float64(goyaccTotal), "pegen/goyacc")
}

// parsePerFileTimings measures both parsers on one file and returns the
// average duration per parse for each.  It repeats until the faster parser
// has run for at least target so short files still get a stable number.
func parsePerFileTimings(tb testing.TB, f parseBenchFile, target time.Duration) (goyacc, pegen time.Duration) {
	tb.Helper()
	// One warm-up parse per parser.
	parseBenchGoyacc(tb, f)
	parseBenchPegen(tb, f)
	reps := 1
	for {
		t0 := time.Now()
		for i := 0; i < reps; i++ {
			parseBenchGoyacc(tb, f)
		}
		gd := time.Since(t0)
		t0 = time.Now()
		for i := 0; i < reps; i++ {
			parseBenchPegen(tb, f)
		}
		pd := time.Since(t0)
		if gd >= target && pd >= target || reps >= parseGateTableMaxReps {
			return gd / time.Duration(reps), pd / time.Duration(reps)
		}
		if gd < target || pd < target {
			reps *= 2
		}
	}
}

// The pass condition constants from 09-hand-written-parser-plan.md Part 10:
// the generated parser must be faster on the corpus total by at least 20%,
// lose on no more than 10% of corpus files, and the profile must show no
// single function dominating the loss.
const (
	parseGateMinMargin    = 0.20
	parseGateMaxLossFrac  = 0.10
	parseGateTableEnv     = "GPYTHON_PARSE_BENCH"
	parseGateTableTarget  = 20 * time.Millisecond
	parseGateTableMaxReps = 4096
)

// TestParsePerFileTable prints the per-file goyacc and pegen parse times,
// their ratio, the aggregate ratio and the gate verdict.  It runs only when
// GPYTHON_PARSE_BENCH=1 because it takes about a minute of wall time; the
// benchmark suite is the CI-facing measurement.  It fails when either parser
// rejects one of the 85 corpus files.
func TestParsePerFileTable(t *testing.T) {
	if os.Getenv(parseGateTableEnv) == "" {
		t.Skipf("set %s=1 to run the per-file parser timing table", parseGateTableEnv)
	}
	files := parseBenchCorpus(t)
	const target = parseGateTableTarget
	var totalG, totalP time.Duration
	pegenWins, pegenLosses := 0, 0
	t.Logf("%-58s %12s %12s %8s", "file", "goyacc_us", "pegen_us", "p/g")
	for i := range files {
		f := files[i]
		if f.rel == "Grammar/python.gram" {
			// Stress case: rejected by both parsers at line 3, timed separately.
			g, p := parsePerFileStressTimings(t, f)
			t.Logf("%-58s %12.1f %12.1f %8.2f (rejected by both)", f.rel,
				float64(g.Nanoseconds())/1000, float64(p.Nanoseconds())/1000,
				float64(p)/float64(g))
			continue
		}
		g, p := parsePerFileTimings(t, f, target)
		totalG += g
		totalP += p
		if p < g {
			pegenWins++
		} else {
			pegenLosses++
		}
		t.Logf("%-58s %12.1f %12.1f %8.2f", f.rel,
			float64(g.Nanoseconds())/1000, float64(p.Nanoseconds())/1000,
			float64(p)/float64(g))
	}
	ratio := float64(totalP) / float64(totalG)
	margin := 1 - ratio
	n := len(files) - 1
	lossFrac := float64(pegenLosses) / float64(n)
	verdict := "PASS"
	if margin < parseGateMinMargin || lossFrac > parseGateMaxLossFrac {
		verdict = "FAIL"
	}
	t.Logf("corpus: files=%d total_goyacc_us=%.1f total_pegen_us=%.1f aggregate_ratio=%.3f margin=%.1f%% pegen_wins=%d pegen_losses=%d loss_frac=%.1f%% gate=%s",
		n, float64(totalG.Nanoseconds())/1000, float64(totalP.Nanoseconds())/1000,
		ratio, margin*100, pegenWins, pegenLosses, lossFrac*100, verdict)
}

// parsePerFileStressTimings times the rejection path of the stress input on
// both parsers without failing when the parse fails.
func parsePerFileStressTimings(tb testing.TB, f parseBenchFile) (goyacc, pegen time.Duration) {
	tb.Helper()
	const reps = 200
	t0 := time.Now()
	for i := 0; i < reps; i++ {
		_, _ = ParseGoyacc(bytes.NewReader(f.src), f.rel, pytypes.ExecMode)
	}
	goyacc = time.Since(t0) / reps
	t0 = time.Now()
	for i := 0; i < reps; i++ {
		_, _, _, _ = ParsePegAST(f.src)
	}
	pegen = time.Since(t0) / reps
	return goyacc, pegen
}

// BenchmarkParsePerFile runs one sub-benchmark per corpus file for each
// parser so `go test -bench BenchmarkParsePerFile` prints the per-file ns/op
// and allocation counts under the standard benchmark harness.
func BenchmarkParsePerFile(b *testing.B) {
	files := parseBenchCorpus(b)
	for _, f := range files[:len(files)-1] {
		f := f
		base := strings.ReplaceAll(f.rel, "/", "_")
		b.Run("goyacc_"+base, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				parseBenchGoyacc(b, f)
			}
		})
		b.Run("pegen_"+base, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				parseBenchPegen(b, f)
			}
		})
	}
}

// TestParseBenchCorpusMatchesComparator checks the benchmark corpus is the
// same 85 files as the comparator corpus plus the one stress case.
func TestParseBenchCorpusMatchesComparator(t *testing.T) {
	comp := corpusFiles(t)
	bench := parseBenchCorpus(t)
	if len(comp) != 85 {
		t.Fatalf("comparator corpus has %d files, want 85", len(comp))
	}
	if len(bench) != len(comp)+1 {
		t.Fatalf("benchmark corpus has %d files, want %d", len(bench), len(comp)+1)
	}
	for i, path := range comp {
		want := strings.TrimPrefix(filepath.ToSlash(path), "../../")
		if bench[i].rel != want {
			t.Errorf("bench file %d = %q, comparator = %q", i, bench[i].rel, want)
		}
	}
	if bench[len(bench)-1].rel != "Grammar/python.gram" {
		t.Errorf("last bench file = %q, want Grammar/python.gram", bench[len(bench)-1].rel)
	}
}
