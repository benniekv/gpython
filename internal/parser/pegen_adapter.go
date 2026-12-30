// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file is the host adapter for the pegen-generated parser in
// parser_gen.go: it maps the hand-written scanner's tokens to the
// pegenrt.Token stream the generated parser consumes, and provides the
// structural entry point beside Parse.  The goyacc parser stays the build
// path; Parse's behaviour is unchanged.

import (
	"bytes"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/py"
)

// ParsePeg parses src with the pegen-generated parser from
// Grammar/python.gram and reports whether the file start rule matched, the
// parser (for its furthest-failure position, rule trace and AltSpan), and
// any scanner or runtime error.
//
// The generated parser builds the ast nodes through the action layer in
// pegen_actions*.go.  It is the competitor to Parse, which is the goyacc
// parser used by the build until the phase 92 switch.
func ParsePeg(src []byte) (ok bool, p *PegParser, err error) {
	_, p, ok, err = pegenParseSource(src)
	return ok, p, err
}

// ParsePegAST parses src with the pegen-generated action parser and returns
// the ast.Mod value of the file rule.  It exists for the AST comparator of
// phase 90; like ParsePeg it does not replace Parse until phase 92.
func ParsePegAST(src []byte) (mod ast.Mod, p *PegParser, ok bool, err error) {
	v, p, ok, err := pegenParseSource(src)
	if err != nil || !ok {
		return nil, p, ok, err
	}
	mod, _ = v.(ast.Mod)
	return mod, p, ok, nil
}

// scanSource scans src with the hand-written Scanner and hands every token,
// ending with ENDMARKER, to emit.  It stops early and returns nil when emit
// returns false.  A scanner error is returned directly.  It is the host
// hook the generated parser's slice path, pipeline and batch entry points
// call.
func scanSource(src []byte, emit func(pegenrt.Token) bool) error {
	sc := NewScanner(bytes.NewReader(src), "<pegen>", py.ExecMode)
	for {
		tok, err := sc.Scan()
		if err != nil {
			return err
		}
		pos := sc.TokenPos()
		line := pos.Lineno
		if line == 0 {
			line = 1
		}
		out := pegenrt.Token{
			Kind: pegenTokenKind(tok),
			Text: sc.Text(),
			Line: line,
			Col:  pos.ColOffset + 1,
		}
		if tok == tokEOF {
			out.Kind = "ENDMARKER"
			out.Text = ""
		}
		if !emit(out) {
			return nil
		}
		if tok == tokEOF {
			return nil
		}
	}
}

// pegenTokenKind maps a hand-written scanner token to the Python token kind
// name the pegen grammar expects.  Keywords are NAME tokens to pegen (the
// runtime matches them by text), operators and punctuation are OP, and the
// scanner's EOF stands for the grammar's ENDMARKER.
func pegenTokenKind(tok Token) string {
	switch tok {
	case tokName:
		return "NAME"
	case tokNumber:
		return "NUMBER"
	case tokString:
		return "STRING"
	case tokNewline:
		return "NEWLINE"
	case tokIndent:
		return "INDENT"
	case tokDedent:
		return "DEDENT"
	case tokEOF, tokEndMarker:
		return "ENDMARKER"
	case tokIllegal:
		return "ERRORTOKEN"
	}
	if _, ok := keywords[tok.String()]; ok {
		return "NAME"
	}
	if _, ok := softKeywords[tok.String()]; ok {
		return "NAME"
	}
	return "OP"
}
