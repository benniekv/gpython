// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegen

import (
	"os"
	"testing"
)

// benchSources loads the two carried grammars, the inputs the phase 88
// metagrammar parser can parse.
func benchSources(b *testing.B) (meta, py []byte) {
	b.Helper()
	var err error
	meta, err = os.ReadFile("../../Grammar/metagrammar.gram")
	if err != nil {
		b.Fatal(err)
	}
	py, err = os.ReadFile("../../Grammar/python.gram")
	if err != nil {
		b.Fatal(err)
	}
	return meta, py
}

// BenchmarkParseMetagrammarSlice measures the single-source slice path on the
// metagrammar.
func BenchmarkParseMetagrammarSlice(b *testing.B) {
	meta, _ := benchSources(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, ok, err := pegenParseSlice(meta); err != nil || !ok {
			b.Fatalf("parse failed: ok=%v err=%v", ok, err)
		}
	}
}

// BenchmarkParseMetagrammarPipeline measures the scanner-parser pipeline on
// the metagrammar.
func BenchmarkParseMetagrammarPipeline(b *testing.B) {
	meta, _ := benchSources(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, ok, err := pegenParseStream(meta); err != nil || !ok {
			b.Fatalf("parse failed: ok=%v err=%v", ok, err)
		}
	}
}

// BenchmarkParsePythonGrammarSlice measures the slice path on python.gram,
// the largest grammar carried in the repository.
func BenchmarkParsePythonGrammarSlice(b *testing.B) {
	_, py := benchSources(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, ok, err := pegenParseSlice(py); err != nil || !ok {
			b.Fatalf("parse failed: ok=%v err=%v", ok, err)
		}
	}
}

// BenchmarkParsePythonGrammarPipeline measures the scanner-parser pipeline on
// python.gram.
func BenchmarkParsePythonGrammarPipeline(b *testing.B) {
	_, py := benchSources(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, ok, err := pegenParseStream(py); err != nil || !ok {
			b.Fatalf("parse failed: ok=%v err=%v", ok, err)
		}
	}
}

// BenchmarkParsePythonGrammarSingle measures Parse, the default single-source
// entry point the threshold dispatches.
func BenchmarkParsePythonGrammarSingle(b *testing.B) {
	_, py := benchSources(b)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, _, ok, err := pegenParseSource(py); err != nil || !ok {
			b.Fatalf("parse failed: ok=%v err=%v", ok, err)
		}
	}
}

// BenchmarkParseParallel measures the batch entry point on eight copies of
// python.gram at 1, 2, 4 and 8 workers.
func BenchmarkParseParallel(b *testing.B) {
	_, py := benchSources(b)
	const copies = 8
	sources := make([][]byte, copies)
	for i := range sources {
		sources[i] = py
	}
	for _, workers := range []int{1, 2, 4, 8} {
		b.Run(workerName(workers), func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				results := ParseParallel(sources, workers)
				for j, r := range results {
					if !r.OK || r.Err != nil {
						b.Fatalf("source %d failed: %v", j, r.Err)
					}
				}
			}
		})
	}
}

// workerName returns the sub-benchmark name for a worker count.
func workerName(workers int) string {
	switch workers {
	case 1:
		return "workers_1"
	case 2:
		return "workers_2"
	case 4:
		return "workers_4"
	default:
		return "workers_8"
	}
}
