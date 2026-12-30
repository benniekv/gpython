// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package compile

// This file holds the PEP 810 lazy import compile-time validation and the
// statement end-position scanner used by its SyntaxError ranges.
//
// Spec disagreement: specs/01-module-system/03-import-bytecodes.md lists the
// compile-time errors as "lazy imports only allowed in module scope" and
// "cannot lazy import *".  Both oracle interpreters measured on this host
// (CPython 3.15.2 at /home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15
// and 3.15.3 at /home/linuxbrew/.linuxbrew/bin/python3.15) disagree and give
// more specific messages:
//   - "lazy import not allowed inside functions" (Also inside an async def.)
//   - "lazy import not allowed inside classes"
//   - "lazy import not allowed inside try/except blocks" (Also try/finally,
//     try/else, try* and their handlers and finally bodies.)
//   - "lazy from ... import not allowed inside ..." for the same three places
//     when the statement is an ImportFrom.
//   - "lazy from ... import * is not allowed" for a module-scope lazy star
//     import once the placement validation passes.
// The measured messages and the full-statement range [lineno:offset,
// end_lineno:end_offset] are implemented here; the spec text is left
// untouched as the historical record.

import (
	"strings"
	"unicode/utf8"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// validateLazyImport rejects a PEP 810 lazy import outside module scope or
// inside an exception handler, with CPython 3.15.2's exact message. The
// exception handler check comes first (a lazy import inside a try in a
// function reports the try/except message), then the compiler scope: class
// bodies report classes, function and lambda bodies report functions. A
// nested function or class body starts a new compiler with an empty loop
// stack, so a try that encloses a def or class reports the inner scope's
// message, matching CPython.
func (c *compiler) validateLazyImport(node ast.Ast, isFrom bool) {
	kind := "lazy import"
	if isFrom {
		kind = "lazy from ... import"
	}
	var where string
	switch {
	case c.inExceptionHandler() || c.inTryElse:
		where = "try/except blocks"
	case c.scopeType == compilerScopeClass:
		where = "classes"
	case c.scopeType != compilerScopeModule:
		where = "functions"
	default:
		return
	}
	c.panicLazySyntaxError(node, kind+" not allowed inside "+where)
}

// panicLazySyntaxError reports a compile-time lazy import SyntaxError whose
// range is the whole statement node, matching CPython's LOC(s): the error
// starts at the statement's first character (1-based offset) and ends after
// its last token, with end_lineno and end_offset in the exception dictionary.
func (c *compiler) panicLazySyntaxError(node ast.Ast, msg string) {
	err := pytypes.ExceptionNewf(pytypes.SyntaxError, "%s", msg)
	startLine := node.GetLineno()
	startCol := node.GetColOffset() + 1
	endLine, endCol := c.lazyStmtEnd(node)
	err = pytypes.MakeSyntaxError(err, c.Filename, startLine, startCol, "")
	err.Dict.Set("end_lineno", pytypes.Int(endLine))
	err.Dict.Set("end_offset", pytypes.Int(endCol))
	panic(err)
}

// lazyStmtEnd returns the 1-based end line and exclusive 1-based end column
// of node's statement in the compiler's source text, matching CPython's
// LOC(s) end position. The scan starts at the node's (line, 0-based column)
// and stops at the first top-level semicolon, an unescaped newline, or the
// end of the source; trailing whitespace and comments do not extend the end,
// and brackets, backslash continuations and comments inside brackets extend
// the statement across lines. Import statements cannot contain string
// literals, so quote handling is not needed. When no source was recorded (a
// compiler built directly by a test), the end falls back to the start.
func (c *compiler) lazyStmtEnd(node ast.Ast) (int, int) {
	startLine := node.GetLineno()
	startCol0 := node.GetColOffset()
	if c.source == "" {
		return startLine, startCol0 + 1
	}
	idx, ok := lazySourceIndex(c.source, startLine, startCol0)
	if !ok {
		return startLine, startCol0 + 1
	}
	curLine := startLine
	curCol := startCol0 + 1 // 1-based column of the character at idx
	endLine, endCol := curLine, curCol
	depth := 0
	for idx < len(c.source) {
		ch := c.source[idx]
		switch {
		case ch == '\r':
			// A carriage return is whitespace; the following newline decides
			// whether the statement continues.
			idx++
		case ch == '#':
			// A comment runs to (but not including) the newline.
			for idx < len(c.source) && c.source[idx] != '\n' {
				idx++
			}
		case ch == '\\' && idx+1 < len(c.source) && c.source[idx+1] == '\n':
			// Backslash continuation extends the statement to the next line.
			idx += 2
			curLine++
			curCol = 1
		case ch == '\\' && idx+2 < len(c.source) && c.source[idx+1] == '\r' && c.source[idx+2] == '\n':
			// Backslash continuation with CRLF line endings.
			idx += 3
			curLine++
			curCol = 1
		case ch == '\n':
			if depth == 0 {
				return endLine, endCol
			}
			idx++
			curLine++
			curCol = 1
		case depth == 0 && ch == ';':
			return endLine, endCol
		case ch == '(' || ch == '[' || ch == '{':
			depth++
			_, size := utf8.DecodeRuneInString(c.source[idx:])
			idx += size
			curCol++
			endLine, endCol = curLine, curCol
		case ch == ')' || ch == ']' || ch == '}':
			if depth > 0 {
				depth--
			}
			_, size := utf8.DecodeRuneInString(c.source[idx:])
			idx += size
			curCol++
			endLine, endCol = curLine, curCol
		case ch == ' ' || ch == '\t' || ch == '\f':
			idx++
			curCol++
		default:
			_, size := utf8.DecodeRuneInString(c.source[idx:])
			idx += size
			curCol++
			endLine, endCol = curLine, curCol
		}
	}
	return endLine, endCol
}

// lazySourceIndex converts a 1-based line and 0-based character column to a
// byte index into src, reporting false when the line or column is past the
// end of the source.
func lazySourceIndex(src string, line, col0 int) (int, bool) {
	idx := 0
	curLine := 1
	for curLine < line {
		nl := strings.IndexByte(src[idx:], '\n')
		if nl < 0 {
			return 0, false
		}
		idx += nl + 1
		curLine++
	}
	for i := 0; i < col0; i++ {
		if idx >= len(src) || src[idx] == '\n' {
			return 0, false
		}
		_, size := utf8.DecodeRuneInString(src[idx:])
		idx += size
	}
	return idx, true
}
