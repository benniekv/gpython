// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file checks that internal/parser/parser_gen.go is reproducible from
// Grammar/python.gram with the action layer enabled, the options the entry
// directive in parser.go uses.

import (
	"bytes"
	"os"
	"testing"

	"github.com/go-python/gpython/internal/pegen"
)

// TestParserGeneratorWithActionsIsReproducible regenerates
// internal/parser/parser_gen.go from the carried python.gram and Tokens
// without -skip-actions and requires the result to be byte for byte the
// committed file.
func TestParserGeneratorWithActionsIsReproducible(t *testing.T) {
	src, err := os.ReadFile("../../Grammar/python.gram")
	if err != nil {
		t.Fatal(err)
	}
	g, err := pegen.Parse(src)
	if err != nil {
		t.Fatalf("parse python.gram: %v", err)
	}
	tokData, err := os.ReadFile("../../Grammar/Tokens")
	if err != nil {
		t.Fatal(err)
	}
	tokens, err := pegen.ParseTokens(tokData)
	if err != nil {
		t.Fatalf("parse Tokens: %v", err)
	}
	var buf bytes.Buffer
	opts := pegen.GenerateOptions{
		Pkg:         "parser",
		Source:      "python.gram",
		Concurrency: "ab",
	}
	if err := pegen.Generate(&buf, g, tokens, opts); err != nil {
		t.Fatalf("Generate: %v", err)
	}
	committed, err := os.ReadFile("parser_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(buf.Bytes(), committed) {
		t.Fatalf("regenerated parser_gen.go differs from the committed file (%d bytes vs %d bytes)",
			buf.Len(), len(committed))
	}
}

// TestParsePegASTBuildsAst checks the action-parser entry point returns the
// ast.Mod of a small source and keeps the rule trace the structural tests
// read.
func TestParsePegASTBuildsAst(t *testing.T) {
	mod, p, ok, err := ParsePegAST([]byte("x = 1\n"))
	if err != nil || !ok {
		t.Fatalf("ParsePegAST: ok=%v err=%v", ok, err)
	}
	if mod == nil {
		t.Fatal("ParsePegAST returned a nil module")
	}
	if trace := p.Trace(); len(trace) == 0 || trace[len(trace)-1].Rule != "file" {
		t.Errorf("trace does not end with the file rule: %d spans", len(trace))
	}
}
