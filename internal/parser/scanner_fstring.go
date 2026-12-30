// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file implements PEP 701 f-string tokenisation and PEP 750 t-string
// tokenisation in the hand-written scanner.  It is the counterpart of CPython
// 3.15's tok_get_fstring_mode and the f-string branch of tok_get_normal_mode
// in Parser/lexer/lexer.c: a stack of f-string modes, each either scanning
// literal text (FSTRING_START, FSTRING_MIDDLE, FSTRING_END for an f-string;
// TSTRING_START, TSTRING_MIDDLE, TSTRING_END for a t-string) or scanning the
// ordinary Python tokens of a replacement field between '{' and '}', with ':'
// switching back to literal mode for the format specification and '}' closing
// the field.  The literal text is emitted raw, as CPython's tokenizer emits
// it; escape decoding is the parser action's job (Fstring0, Tstring0 and the
// format-spec actions).
//
// A t-string shares the whole state machine with an f-string; the tstring flag
// of the mode selects the TSTRING_* token kinds, the "t-string:" error prefix
// and CPython's rule that the tokenizer records the expression text after
// every top-level field delimiter so Interpolation.str is available without a
// debug '='.

import (
	"bytes"
	"strconv"
	"strings"

	"github.com/go-python/gpython/ast"
)

// fstringModeKind is the tokenizer mode of one active f-string.
type fstringModeKind int

const (
	// fstringLiteralMode scans literal (middle) text and the closing quote.
	fstringLiteralMode fstringModeKind = iota
	// fstringExprMode scans ordinary Python tokens inside a replacement
	// field (or inside a replacement field in a format specification).
	fstringExprMode
)

// maxExprNesting is CPython 3.15's MAX_EXPR_NESTING: the maximum depth of
// replacement fields nested in format specifications.
const maxExprNesting = 3

// maxFStringLevel is CPython 3.15's MAXFSTRINGLEVEL: the maximum number of
// nested f-strings (the stack check rejects the 150th start).
const maxFStringLevel = 150

// fstringMode is one entry of the active f-string stack, the counterpart of
// CPython's tokenizer_mode in Parser/lexer/state.h.
type fstringMode struct {
	// kind is the current tokenizer mode of this f-string.
	kind fstringModeKind
	// quote is the delimiter quote character.
	quote byte
	// quoteSize is 1 for a single-quoted and 3 for a triple-quoted f-string.
	quoteSize int
	// raw reports an r/R prefix, which suppresses escape decoding and the
	// \N{...} named-escape special case of the literal scanner.
	raw bool
	// tstring reports a t/T prefix (with an optional r/R), so this mode is
	// a PEP 750 template string rather than an f-string: it emits the
	// TSTRING_* token kinds and the "t-string:" error texts.
	tstring bool
	// startPos is the start of the FSTRING_START token (the prefix), used
	// for CPython's unterminated-literal error location.
	startPos ast.Pos
	// firstLine is the line of startPos.
	firstLine int
	// curlyBracketDepth counts the brackets opened inside the current
	// replacement expression, including the field's own '{' (this is
	// CPython's tokenizer_mode.curly_bracket_depth, which counts all
	// brackets, despite the name).
	curlyBracketDepth int
	// curlyExprStartDepth is the depth the current replacement field
	// started at, or -1 at the top level of the literal (CPython's
	// curly_bracket_expr_start_depth).
	curlyExprStartDepth int
	// inFormatSpec reports that literal scanning is a format
	// specification after a top-level ':'.
	inFormatSpec bool
	// inDebug reports that a top-level '=' was seen in the current
	// replacement expression (CPython's in_debug).
	inDebug bool
	// lastExprStart is the position just after the '{' opening the
	// current replacement field; its line is CPython's
	// parenlinenostack entry for the "expecting '}' to close '{' on line
	// %d" message.
	lastExprStart ast.Pos
}

// isFStringPrefix reports whether prefix is an f-string prefix: an optional r
// or R combined with one f or F.  Bytes, unicode and t-string prefixes answer
// false.
func isFStringPrefix(prefix string) bool {
	hasF := false
	for i := 0; i < len(prefix); i++ {
		switch prefix[i] {
		case 'f', 'F':
			hasF = true
		case 'r', 'R':
		default:
			return false
		}
	}
	return hasF
}

// isTStringPrefix reports whether prefix is a t-string prefix: an optional r
// or R combined with one t or T.  Bytes, unicode and f-string prefixes answer
// false.
func isTStringPrefix(prefix string) bool {
	hasT := false
	for i := 0; i < len(prefix); i++ {
		switch prefix[i] {
		case 't', 'T':
			hasT = true
		case 'r', 'R':
		default:
			return false
		}
	}
	return hasT
}

// stringKind is CPython's "%c-string" word for the mode: "t-string" for a
// template string and "f-string" for an f-string.  The tokenizer errors use
// this text regardless of the prefix letter's case.
func (m *fstringMode) stringKind() string {
	if m.tstring {
		return "t-string"
	}
	return "f-string"
}

// fsSkipNewline consumes the line break at the current position and reads the
// next physical line.  The caller has already checked that a line break is
// present.
func (s *Scanner) fsSkipNewline() {
	if s.lineHasNewline && !s.eof {
		_ = s.fill() // fill records EOF; a false return here is the end of input.
	}
}

// topFStringExpr returns the top f-string mode when it is scanning a
// replacement expression.
func (s *Scanner) topFStringExpr() (*fstringMode, bool) {
	if len(s.fstringModes) == 0 {
		return nil, false
	}
	mode := &s.fstringModes[len(s.fstringModes)-1]
	if mode.kind != fstringExprMode {
		return nil, false
	}
	return mode, true
}

// startFString consumes an f-string or t-string prefix and opening quote and
// pushes a literal mode.  tstring selects a PEP 750 template string.  It
// returns the FSTRING_START or TSTRING_START text (prefix plus quote) and
// reports CPython's nesting-limit error when the stack is full.
func (s *Scanner) startFString(prefix string, raw, tstring bool, startPos ast.Pos) (string, error) {
	// stringPrefix guarantees that the byte after the prefix is a quote.
	rest := s.line[len(prefix):]
	quote := rest[0]
	quoteSize := 1
	if len(rest) >= 3 && rest[1] == quote && rest[2] == quote {
		quoteSize = 3
	}
	if len(s.fstringModes)+1 >= maxFStringLevel {
		s.cut(len(prefix) + quoteSize)
		return "", &scanError{
			msg:         "too many nested f-strings or t-strings",
			pos:         s.pos,
			filename:    s.filename,
			rangeSet:    true,
			startOffset: s.pos.ColOffset,
			endOffset:   s.pos.ColOffset,
			endLine:     s.lineNo,
		}
	}
	s.cut(len(prefix) + quoteSize)
	s.fstringModes = append(s.fstringModes, fstringMode{
		kind:                fstringLiteralMode,
		quote:               quote,
		quoteSize:           quoteSize,
		raw:                 raw,
		tstring:             tstring,
		startPos:            startPos,
		firstLine:           startPos.Lineno,
		curlyExprStartDepth: -1,
	})
	return prefix + strings.Repeat(string(quote), quoteSize), nil
}

// fsErrorOffset returns a scanner error at the measured CPython SyntaxError
// location: line and a 1-based character column, which the scanner's
// scanError convention stores in startOffset/endOffset (end is the same
// single-point range CPython's tokenizer errors report).
func (s *Scanner) fsErrorOffset(line, off int, msg string) error {
	return &scanError{
		msg:         msg,
		pos:         ast.Pos{Lineno: line, ColOffset: off - 1},
		filename:    s.filename,
		rangeSet:    true,
		startOffset: off,
		endOffset:   off,
		endLine:     line,
	}
}

// fsUnterminatedError is CPython's unterminated f-string or t-string error:
// the message names the line where the end was detected, while the location
// is the start of the FSTRING_START/TSTRING_START token (prefix) on the
// string's first line.
func (s *Scanner) fsUnterminatedError(mode *fstringMode, detectedLine int) error {
	kind := mode.stringKind()
	if mode.quoteSize == 3 {
		kind = "triple-quoted " + kind
	}
	msg := "unterminated " + kind + " literal (detected at line " + strconv.Itoa(detectedLine) + ")"
	off := mode.startPos.ColOffset + 1
	return &scanError{
		msg:         msg,
		pos:         ast.Pos{Lineno: mode.firstLine, ColOffset: off - 1},
		filename:    s.filename,
		rangeSet:    true,
		startOffset: off,
		endOffset:   off,
		endLine:     mode.firstLine,
	}
}

// fsNewlineFormatSpecError is CPython's error for a newline inside a
// single-quoted f-string or t-string format specification, located at the
// cursor after the newline.
func (s *Scanner) fsNewlineFormatSpecError(mode *fstringMode) error {
	off := s.pos.ColOffset + 1
	kind := mode.stringKind()
	return s.fsErrorOffset(s.lineNo, off,
		kind+": newlines are not allowed in format specifiers for single quoted "+kind+"s")
}

// unterminatedStringError reports CPython's special error for an unterminated
// string literal inside an f-string or t-string expression whose quote
// character and quote size match the enclosing literal: the tokenizer takes
// that as a missing '}' and reports it at the string's opening quote.  It
// returns nil when the string does not match the enclosing literal.
func (s *Scanner) unterminatedStringError(quotePos ast.Pos, quoteChar byte, quoteSize int) error {
	mode, ok := s.topFStringExpr()
	if !ok || mode.quote != quoteChar || mode.quoteSize != quoteSize {
		return nil
	}
	kind := mode.stringKind()
	msg := kind + ": expecting '}'"
	if mode.lastExprStart.Lineno != 0 && mode.lastExprStart.Lineno != quotePos.Lineno {
		msg = kind + ": expecting '}' to close '{' on line " + strconv.Itoa(mode.lastExprStart.Lineno)
	}
	return s.fsErrorOffset(quotePos.Lineno, quotePos.ColOffset+1, msg)
}

// fsPeekByte returns the byte after the current one, treating the end of a
// line that has a newline as the newline character (CPython's tok_nextc
// reads across lines).  ok is false at end of input.
func (s *Scanner) fsPeekByte() (byte, bool) {
	if len(s.line) > 1 {
		return s.line[1], true
	}
	if len(s.line) == 1 && s.lineHasNewline && !s.eof {
		return '\n', true
	}
	return 0, false
}

// fsEnterExpr switches mode to expression scanning for a replacement field
// whose '{' is at the current position (not yet consumed).  It is CPython's
// in_format_spec = 0, expr_start_depth++ and MAX_EXPR_NESTING check.
func (s *Scanner) fsEnterExpr(mode *fstringMode) error {
	pos := s.pos
	mode.kind = fstringExprMode
	mode.inFormatSpec = false
	mode.lastExprStart = ast.Pos{Lineno: pos.Lineno, ColOffset: pos.ColOffset + 1}
	mode.curlyExprStartDepth++
	if mode.curlyExprStartDepth >= maxExprNesting {
		return s.fsErrorOffset(pos.Lineno, pos.ColOffset,
			mode.stringKind()+": expressions nested too deeply")
	}
	return nil
}

// queueFStringMiddle queues an FSTRING_MIDDLE or TSTRING_MIDDLE token with
// the mode's raw flag.  Empty pieces are emitted: CPython's tokenizer emits an
// empty middle token before a '}' that closes an empty format spec or a field
// in a spec.
func (s *Scanner) queueFStringMiddle(mode *fstringMode, text string, pos ast.Pos) {
	tok := tokFstringMiddle
	if mode.tstring {
		tok = tokTstringMiddle
	}
	s.queueAt(tok, text, pos)
	s.pending[len(s.pending)-1].raw = mode.raw
}

// scanFStringLiteralStep scans one token or transition while the top
// f-string mode is literal.  emitted is true when it queued a token for the
// caller to drain; false means it switched the mode to expression scanning
// and the ordinary scanner loop should scan the '{' at the current position.
func (s *Scanner) scanFStringLiteralStep() (bool, error) {
	mode := &s.fstringModes[len(s.fstringModes)-1]
	if s.line == "" {
		if s.lineHasNewline && !s.eof {
			if mode.quoteSize == 1 {
				if mode.inFormatSpec {
					return false, s.fsNewlineFormatSpecError(mode)
				}
				return false, s.fsUnterminatedError(mode, s.lineNo)
			}
			// A triple-quoted f-string's newline is literal text; the
			// middle scanner consumes it below.
		} else {
			return false, s.fsUnterminatedError(mode, s.lineNo)
		}
	} else {
		quoteStr := strings.Repeat(string(mode.quote), mode.quoteSize)
		if strings.HasPrefix(s.line, quoteStr) {
			pos := s.pos
			s.cut(mode.quoteSize)
			s.fstringModes = s.fstringModes[:len(s.fstringModes)-1]
			s.lineHasToken = true
			endTok := tokFstringEnd
			if mode.tstring {
				endTok = tokTstringEnd
			}
			s.queueAt(endTok, quoteStr, pos)
			if s.line == "" && s.bracketDepth == 0 {
				s.queueAt(tokNewline, "", s.pos)
				s.lineHasToken = false
				s.continuation = false
			}
			return true, nil
		}
		if s.line[0] == '{' {
			peek, ok := s.fsPeekByte()
			if !ok || peek != '{' {
				if err := s.fsEnterExpr(mode); err != nil {
					return false, err
				}
				return false, nil
			}
		}
	}
	return s.scanFStringMiddle(mode)
}

// scanFStringMiddle scans literal text of an f-string mode until it flushes
// one FSTRING_MIDDLE token or switches to expression mode.  It mirrors the
// f_string_middle loop of CPython's tok_get_fstring_mode: doubled braces
// collapse to one brace and flush the token at the brace, single braces start
// replacement fields, '\N{...}' is kept as one escape in a non-raw f-string,
// and escapes consume their next character.
func (s *Scanner) scanFStringMiddle(mode *fstringMode) (bool, error) {
	tokenStart := s.pos
	var buf bytes.Buffer
	quoteStr := strings.Repeat(string(mode.quote), mode.quoteSize)
	unicodeEscape := false
	for {
		if s.line == "" {
			if s.lineHasNewline && !s.eof {
				if mode.quoteSize == 1 {
					if mode.inFormatSpec {
						return false, s.fsNewlineFormatSpecError(mode)
					}
					return false, s.fsUnterminatedError(mode, s.lineNo)
				}
				buf.WriteByte('\n')
				s.fsSkipNewline()
				continue
			}
			return false, s.fsUnterminatedError(mode, s.lineNo)
		}
		if strings.HasPrefix(s.line, quoteStr) {
			s.queueFStringMiddle(mode, buf.String(), tokenStart)
			return true, nil
		}
		c := s.line[0]
		switch c {
		case mode.quote:
			// Fewer than quoteSize consecutive quotes: literal text.
			buf.WriteByte(c)
			s.cut(1)
		case '{':
			peek, ok := s.fsPeekByte()
			if !ok || peek != '{' || mode.inFormatSpec {
				if err := s.fsEnterExpr(mode); err != nil {
					return false, err
				}
				s.queueFStringMiddle(mode, buf.String(), tokenStart)
				return true, nil
			}
			// '{{' is one literal brace and flushes the middle piece.
			buf.WriteByte('{')
			s.cut(2)
			s.queueFStringMiddle(mode, buf.String(), tokenStart)
			return true, nil
		case '}':
			if unicodeEscape {
				buf.WriteByte('}')
				s.cut(1)
				s.queueFStringMiddle(mode, buf.String(), tokenStart)
				return true, nil
			}
			peek, ok := s.fsPeekByte()
			if ok && peek == '}' && !mode.inFormatSpec && mode.curlyBracketDepth == 0 {
				// '}}' is one literal brace and flushes the piece.
				buf.WriteByte('}')
				s.cut(2)
				s.queueFStringMiddle(mode, buf.String(), tokenStart)
				return true, nil
			}
			// A single '}': return to normal mode for the '}' token,
			// flushing the literal text before it (which may be empty).
			mode.kind = fstringExprMode
			mode.inFormatSpec = false
			s.queueFStringMiddle(mode, buf.String(), tokenStart)
			return true, nil
		case '\\':
			buf.WriteByte('\\')
			s.cut(1)
			if s.line == "" {
				if s.lineHasNewline && !s.eof {
					// Backslash-newline is one escaped character in
					// the literal, including in a single-quoted
					// f-string.
					buf.WriteByte('\n')
					s.fsSkipNewline()
				}
				continue
			}
			nc := s.line[0]
			if nc == '{' || nc == '}' {
				// A backslash never escapes a brace: the brace is
				// processed on the next iteration.
				continue
			}
			if !mode.raw && nc == 'N' {
				buf.WriteByte('N')
				s.cut(1)
				if s.line == "" {
					continue
				}
				if s.line[0] == '{' {
					buf.WriteByte('{')
					s.cut(1)
					unicodeEscape = true
				}
				continue
			}
			buf.WriteByte(nc)
			s.cut(1)
		default:
			buf.WriteByte(c)
			s.cut(1)
		}
	}
}

// sourceBetween returns the source text between two scanner positions
// (0-based byte columns, end exclusive) from the lines recorded by fill.
func (s *Scanner) sourceBetween(start, end ast.Pos) string {
	if start.Lineno < 1 || end.Lineno < 1 ||
		start.Lineno >= len(s.lineStarts) || end.Lineno >= len(s.lineStarts) {
		return ""
	}
	startOff := s.lineStarts[start.Lineno] + start.ColOffset
	endOff := s.lineStarts[end.Lineno] + end.ColOffset
	if startOff < 0 || endOff > len(s.source) || startOff > endOff {
		return ""
	}
	return string(s.source[startOff:endOff])
}

// fsStripDebugComments ports CPython's set_ftstring_expr comment stripping: a
// '#' outside a string literal drops the rest of the line and keeps the
// newline when there is one.
func fsStripDebugComments(expr string) string {
	hash := false
	inString := false
	var quote byte
	for i := 0; i < len(expr); i++ {
		ch := expr[i]
		if ch == '\\' {
			i++
			continue
		}
		if ch == '"' || ch == '\'' {
			if !inString {
				inString = true
				quote = ch
			} else if ch == quote {
				inString = false
			}
			continue
		}
		if ch == '#' && !inString {
			hash = true
			break
		}
	}
	if !hash {
		return expr
	}
	var sb strings.Builder
	i := 0
	for i < len(expr) {
		ch := expr[i]
		if ch == '\\' {
			sb.WriteByte(ch)
			i++
			if i < len(expr) {
				sb.WriteByte(expr[i])
			}
		} else if ch == '"' || ch == '\'' {
			if !inString {
				inString = true
				quote = ch
			} else if ch == quote {
				inString = false
			}
			sb.WriteByte(ch)
		} else if ch == '#' && !inString {
			for i < len(expr) && expr[i] != '\n' {
				i++
			}
			if i < len(expr) {
				sb.WriteByte('\n')
			}
		} else {
			sb.WriteByte(ch)
		}
		i++
	}
	return sb.String()
}

// afterExprToken updates the top f-string expression mode after the scanner
// emitted tok at startPos: it attaches CPython's debug metadata to the
// delimiter tokens ('!', ':' or '}'), switches to format-spec literal mode on
// a top-level ':', tracks bracket depth, closes the field on its matching
// '}', and records a top-level debug '='.  For a t-string the tokenizer
// records the expression text on every top-level delimiter, not only for a
// debug field (CPython's set_ftstring_expr keeps it when string_kind is
// TSTRING), because Interpolation.str is taken from that metadata.
func (s *Scanner) afterExprToken(tok Token, startPos ast.Pos) (string, error) {
	mode, ok := s.topFStringExpr()
	if !ok {
		return "", nil
	}
	meta := ""
	if (mode.inDebug || mode.tstring) && (tok == tokBang || tok == tokColon || tok == tokRBrace) {
		cursor := mode.curlyBracketDepth - 1
		valid := cursor == 0 || (cursor == 1 && (mode.inDebug || mode.inFormatSpec))
		if valid {
			meta = fsStripDebugComments(s.sourceBetween(mode.lastExprStart, startPos))
		}
	}
	if tok == tokColon && mode.curlyBracketDepth-1 == mode.curlyExprStartDepth {
		mode.kind = fstringLiteralMode
		mode.inFormatSpec = true
		return meta, nil
	}
	switch tok {
	case tokLParen, tokLBracket, tokLBrace:
		mode.curlyBracketDepth++
	case tokRParen, tokRBracket, tokRBrace:
		mode.curlyBracketDepth--
		if tok == tokRBrace && mode.curlyBracketDepth == mode.curlyExprStartDepth {
			mode.curlyExprStartDepth--
			mode.kind = fstringLiteralMode
			mode.inFormatSpec = false
			mode.inDebug = false
		}
	}
	if tok == tokAssign && mode.curlyBracketDepth-mode.curlyExprStartDepth == 1 {
		mode.inDebug = true
	}
	return meta, nil
}
