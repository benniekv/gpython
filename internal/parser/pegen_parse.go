// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file wires the production parse entry points to the pegen-generated
// parser.  Parse and ParseString dispatch to the pegen start rule of the
// requested compile mode (file, eval or interactive), run CPython's two-pass
// error protocol, and convert a pegenrt.SyntaxError into the pytypes.SyntaxError,
// IndentationError or TabError exception that python.Compile and the REPL expect.
// The goyacc parser stays in the tree as ParseGoyacc/ParseStringGoyacc, the
// oracle the comparators measure against.

import (
	"bytes"
	"io"
	"strings"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// ParsePegASTMode parses src with the pegen-generated action parser for the
// compile mode: exec uses the file start rule, eval uses eval and single uses
// interactive.  It returns the ast.Mod of the matched start rule, the parser
// (for its furthest-failure position, rule trace and AltSpan), whether the
// grammar matched, and any error.  When the grammar rejects src without an
// action error it runs CPython's second pass with the invalid_* rules enabled
// and returns a *pegenrt.SyntaxError with the specific message and range, or
// the generic "invalid syntax" fallback located at the token the first pass
// stopped at.
func ParsePegASTMode(src []byte, mode pytypes.CompileMode) (mod ast.Mod, p *PegParser, ok bool, err error) {
	v, p, ok, err := pegenParseSourceMode(src, mode)
	if err != nil {
		if p != nil {
			if override := unclosedParenError(p, err, src); override != nil {
				return nil, p, false, override
			}
		}
		return nil, p, false, finalizePegError(err, src)
	}
	if ok {
		mod, _ = v.(ast.Mod)
		return mod, p, ok, nil
	}
	// First pass failed without an error.  CPython saves the last filled
	// token, resets the parser with the invalid_* rules enabled and parses
	// again; a rule that matches raises its specific error, otherwise the
	// generic error is located at the saved token.
	if mode != pytypes.ExecMode && mode != pytypes.EvalMode && mode != pytypes.SingleMode {
		return nil, p, false, pytypes.ExceptionNewf(pytypes.ValueError, "compile mode must be 'exec', 'eval' or 'single'")
	}
	lastToken, hasLast := p.ErrorToken(false)
	if !p.CanSpeculate() {
		// A streaming parser has stopped its scanner; rebuild a complete
		// token slice for the error pass.
		toks, serr := scanAllPegTokensMode(src, mode)
		if serr != nil {
			return nil, p, false, finalizePegError(serr, src)
		}
		p = NewPegParser(toks)
	}
	p.Parser.SetSource(src)
	p.Parser.ResetForErrorPass()
	pegenRunStart(p, mode)
	if perr := p.Err(); perr != nil {
		if override := unclosedParenError(p, perr, src); override != nil {
			return nil, p, false, override
		}
		return nil, p, false, finalizePegError(perr, src)
	}
	gerr := genericPegError(p, lastToken, hasLast, src)
	if se, ok := gerr.(*pegenrt.SyntaxError); ok {
		if override := unclosedParenError(p, se, src); override != nil {
			return nil, p, false, override
		}
	}
	return nil, p, false, gerr
}

// pegenParseSourceMode parses src with the start rule of mode.  The exec mode
// keeps the generated pegenParseSource path (including its scanner-parser
// pipeline for large sources); eval and single scan into a token slice and
// call the generated parseEval/parseInteractive methods.
func pegenParseSourceMode(src []byte, mode pytypes.CompileMode) (any, *PegParser, bool, error) {
	switch mode {
	case pytypes.ExecMode:
		return pegenParseSource(src)
	case pytypes.EvalMode, pytypes.SingleMode:
		toks, err := scanAllPegTokensMode(src, mode)
		if err != nil {
			return nil, nil, false, err
		}
		p := NewPegParser(toks)
		p.Parser.SetSource(src)
		v, ok := pegenRunStart(p, mode)
		if err := p.Err(); err != nil {
			return nil, p, false, err
		}
		return v, p, ok, nil
	default:
		return nil, nil, false, pytypes.ExceptionNewf(pytypes.ValueError, "compile mode must be 'exec', 'eval' or 'single'")
	}
}

// pegenRunStart calls the generated start rule method for mode.
func pegenRunStart(p *PegParser, mode pytypes.CompileMode) (any, bool) {
	switch mode {
	case pytypes.EvalMode:
		return p.parseEval()
	case pytypes.SingleMode:
		return p.parseInteractive()
	default:
		return p.Parse()
	}
}

// Parse parses Python source from in with the pegen-generated parser in the
// requested compile mode and returns the ast.Mod of the file, eval or
// interactive start rule.  A syntax error becomes a *pytypes.Exception of the
// SyntaxError, IndentationError or TabError class carrying CPython 3.15.2's
// message and the filename, lineno, offset, end_lineno and end_offset
// attributes.
func Parse(in io.Reader, filename string, mode pytypes.CompileMode) (mod ast.Mod, err error) {
	src, err := io.ReadAll(in)
	if err != nil {
		return nil, err
	}
	mod, _, ok, perr := ParsePegASTMode(src, mode)
	if perr != nil {
		return nil, pegenErrorToPy(perr, filename, src)
	}
	if !ok {
		return nil, pegenErrorToPy(
			&pegenrt.SyntaxError{Type: pegenrt.SyntaxErr, Line: 1, Col: 1, EndLine: 1, EndCol: 1, Message: "invalid syntax"},
			filename, src)
	}
	return mod, nil
}

// ParseString parses Python source from a string with the pegen-generated
// parser in the requested compile mode.  It is Parse with the virtual
// filename "<string>".
func ParseString(in string, mode pytypes.CompileMode) (ast.Ast, error) {
	mod, err := Parse(bytes.NewBufferString(in), "<string>", mode)
	if err != nil {
		return nil, err
	}
	return mod, nil
}

// pegenErrorToPy converts a parser error to the Python exception python.Compile
// and the REPL surface.  A *pegenrt.SyntaxError becomes a pytypes.SyntaxError,
// pytypes.IndentationError or pytypes.TabError with the message as the exception
// argument and filename, lineno, offset, line, end_lineno and end_offset in
// its dictionary, following pytypes.MakeSyntaxError's contract.
func pegenErrorToPy(err error, filename string, src []byte) error {
	if exc, ok := err.(*pytypes.Exception); ok {
		return exc
	}
	se, ok := err.(*pegenrt.SyntaxError)
	if !ok {
		return err
	}
	se.Finalize(src)
	typ := pytypes.SyntaxError
	switch se.Type {
	case pegenrt.IndentationErr:
		typ = pytypes.IndentationError
	case pegenrt.TabErr:
		typ = pytypes.TabError
	}
	exc := pytypes.ExceptionNewf(typ, "%s", se.Message)
	lineNo := se.Line
	if lineNo == 0 {
		lineNo = 1
	}
	exc = pytypes.MakeSyntaxError(exc, filename, lineNo, se.Col, sourceLineText(src, lineNo))
	exc.Dict.Set("end_lineno", pytypes.Int(se.EndLine))
	exc.Dict.Set("end_offset", pytypes.Int(se.EndCol))
	return exc
}

// sourceLineText returns the 1-based source line including its newline, or the
// line with an implicit newline appended when the input has none, matching
// CPython's SyntaxError.text convention.
func sourceLineText(src []byte, lineno int) string {
	if lineno <= 0 {
		return ""
	}
	lines := strings.SplitAfter(string(src), "\n")
	if lineno > len(lines) {
		return ""
	}
	line := lines[lineno-1]
	if line != "" && !strings.HasSuffix(line, "\n") {
		line += "\n"
	}
	if line == "" && lineno == len(lines) {
		return "\n"
	}
	return line
}
