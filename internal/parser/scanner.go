// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file implements the scanner for the hand-written parser.
//
// The scanner follows the structure described in
// https://blog.gopheracademy.com/advent-2014/parsers-lexers/ : a
// character-class test dispatches to one scan method per token kind.
//
// It differs from that article in one deliberate way: it reads whole
// lines rather than individual runes. Python's lexer is line-oriented.
// The indentation at the start of a logical line produces the INDENT
// and DEDENT tokens, and a backslash or bracket continuation spans
// lines. A rune-at-a-time scanner cannot produce those tokens without a
// separate buffering layer.
//
// See specs/02-language-upgrade/09-hand-written-parser-plan.md.

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// Scanner is a lexical scanner for Python source.
//
// It produces a stream of tokens. The scanner is deliberately separate
// from the parser, so that the tokens can be tested on their own.
type Scanner struct {
	// r reads the source.
	r *bufio.Reader
	// filename is the name of the source, for error messages.
	filename string
	// mode is the compile mode, which decides whether the input is a
	// file, an eval or a single interactive statement.
	mode pytypes.CompileMode
	// eofNewlineQueued reports that the single-mode trailing NEWLINE has
	// already been queued at EOF.
	eofNewlineQueued bool

	// pos is the position of the next character to read.
	pos ast.Pos
	// line is the remainder of the current line.
	line string
	// lineNo is the line number of the line most recently read.
	lineNo int
	// eof is set when the source is exhausted.
	eof bool

	// indentStack holds the indentation level of each open block.
	indentStack []int
	// pending is the queue of tokens to return before scanning more.
	// Each entry carries the source text of its token, because the
	// scanner's own lastText is only correct for the token that was
	// scanned most recently, not for a token that was queued.
	pending []queuedToken
	// bracketDepth counts the open brackets, so that a newline inside
	// brackets is not significant.
	bracketDepth int
	// bracketStack holds the spelling of each open bracket, so an unmatched
	// or mismatched closing bracket can be reported like CPython's tokenizer.
	bracketStack []byte
	// lastValue is the value of the last token, for the tokens that
	// carry one.
	lastValue pytypes.Object
	// lastText is the source text of the last token. It is empty for
	// the tokens that have no text, such as NEWLINE and INDENT.
	lastText string
	// lastPos is the start position of the last token returned by
	// Scan. Pos reports the scanner's read cursor instead.
	lastPos ast.Pos
	// lastRaw reports that the last token returned by Scan is an
	// FSTRING_MIDDLE token from a raw (r/R) f-string.
	lastRaw bool
	// lastMetadata is the metadata attached to the last token returned by
	// Scan (see queuedToken.metadata).
	lastMetadata string
	// source holds every physical line read so far (with '\n' terminators
	// normalised), and lineStarts maps a 1-based line number to its byte
	// offset in source.  The f-string scanner uses it to recover the raw
	// expression segment CPython takes from its input buffer for debug
	// metadata.
	source     []byte
	lineStarts []int
	// fstringModes is the stack of active f-string tokenizer modes, the
	// counterpart of CPython's tok_mode_stack.  The top entry is either a
	// literal (middle) mode or an expression mode inside braces.
	fstringModes []fstringMode
	// lineHasNewline reports whether the line most recently read ended
	// with a line terminator. Multi-line strings need it to keep the
	// newline that fill strips.
	lineHasNewline bool
	// lineHasToken reports whether the current logical line has produced
	// a token, so a trailing comment still ends it with NEWLINE.
	lineHasToken bool
	// continuation is set after a backslash line continuation, so the
	// following physical line is not treated as a new indented line.
	continuation bool
}

// NewScanner returns a new Scanner reading Python source from r.
func NewScanner(r io.Reader, filename string, mode pytypes.CompileMode) *Scanner {
	return &Scanner{
		r:           bufio.NewReader(r),
		filename:    filename,
		mode:        mode,
		indentStack: []int{0},
	}
}

// Pos returns the position of the next character to be read.
func (s *Scanner) Pos() ast.Pos {
	return s.pos
}

// TokenPos returns the start position of the last token returned by Scan.
//
// The position is 1-based for the line and 0-based for ColOffset, like the
// goyacc lexer's ast.Pos. Queued tokens such as DEDENT keep their own start
// position rather than the scanner's read cursor.
func (s *Scanner) TokenPos() ast.Pos {
	return s.lastPos
}

// Value returns the value of the last token returned by Scan. It is
// meaningful only for NUMBER and STRING tokens.
func (s *Scanner) Value() pytypes.Object {
	return s.lastValue
}

// Text returns the source text of the last token returned by Scan.
//
// It is empty for the tokens that have no source text, such as NEWLINE
// and INDENT. For a NAME it is the identifier. For a NUMBER it is the
// literal as it was written. For a STRING it is the literal from the
// opening quote to the closing quote, before any escape is decoded.
func (s *Scanner) Text() string {
	return s.lastText
}

// Raw reports whether the last token returned by Scan is an FSTRING_MIDDLE
// token from a raw (r/R) f-string.
func (s *Scanner) Raw() bool {
	return s.lastRaw
}

// Metadata returns the source metadata of the last token returned by Scan.
// It is set on the delimiter token of a debug f-string replacement field and
// on the delimiters of every t-string replacement field.
func (s *Scanner) Metadata() string {
	return s.lastMetadata
}

// StringPrefix returns CPython's TOK_GET_STRING_PREFIX for the scanner's
// current tokenizer mode: "t" while inside a t-string (literal text or a
// replacement field), "f" while inside an f-string, and "" outside both.  The
// pegen adapter copies it onto every token for the conversion check action.
func (s *Scanner) StringPrefix() string {
	if len(s.fstringModes) == 0 {
		return ""
	}
	if s.fstringModes[len(s.fstringModes)-1].tstring {
		return "t"
	}
	return "f"
}

// scanError is a lexical error.
type scanError struct {
	// msg describes the error.
	msg string
	// pos is where the error was detected.
	pos ast.Pos
	// filename is the source the error was found in.
	filename string
	// rangeSet reports that startOffset and endOffset carry CPython's
	// SyntaxError offsets (1-based character columns) and endLine its end
	// line.  The number and string scanners set it so the pegen error
	// comparator matches CPython's tokenizer locations.
	rangeSet    bool
	startOffset int
	endOffset   int
	endLine     int
	// errType selects the Python exception class; the zero value is
	// SyntaxError.
	errType pegenrt.ErrType
}

// Error returns the error message.
func (e *scanError) Error() string {
	return fmt.Sprintf("%s:%d:%d: %s", e.filename, e.pos.Lineno, e.pos.ColOffset, e.msg)
}

// errorf returns a lexical error at the current position.
func (s *Scanner) errorf(format string, a ...interface{}) error {
	return &scanError{
		msg:      fmt.Sprintf(format, a...),
		pos:      s.pos,
		filename: s.filename,
	}
}

// stringErrorf returns a string-literal error at pos with CPython's
// SyntaxError offsets: the opening quote is both the start and the end of the
// reported range.
func (s *Scanner) stringErrorf(pos ast.Pos, format string, a ...interface{}) error {
	return &scanError{
		msg:         fmt.Sprintf(format, a...),
		pos:         pos,
		filename:    s.filename,
		rangeSet:    true,
		startOffset: pos.ColOffset + 1,
		endOffset:   pos.ColOffset + 1,
		endLine:     pos.Lineno,
	}
}

// fill reads the next line into s.line, if the current line is
// exhausted. It returns false at the end of the input.
func (s *Scanner) fill() bool {
	if s.line != "" {
		return true
	}
	if s.eof {
		return false
	}
	line, err := s.r.ReadString('\n')
	if line == "" {
		s.eof = true
		return false
	}
	if err != nil {
		s.eof = true
	}
	// Strip the line terminator. Python treats "\r\n" and "\n" alike.
	hadNewline := strings.HasSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\n")
	line = strings.TrimSuffix(line, "\r")
	s.line = line
	s.lineHasNewline = hadNewline
	s.lineHasToken = false
	s.lineNo++
	// Keep the normalised source read so far, with line start offsets, for
	// the f-string debug metadata slice CPython takes from its input buffer.
	for len(s.lineStarts) <= s.lineNo {
		s.lineStarts = append(s.lineStarts, -1)
	}
	s.lineStarts[s.lineNo] = len(s.source)
	s.source = append(s.source, line...)
	if hadNewline {
		s.source = append(s.source, '\n')
	}
	s.pos.Lineno = s.lineNo
	s.pos.ColOffset = 0
	return true
}

// cut removes the first n bytes of the current line.
func (s *Scanner) cut(n int) {
	if n <= 0 {
		return
	}
	if n > len(s.line) {
		n = len(s.line)
	}
	s.line = s.line[n:]
	s.pos.ColOffset += n
}

// queuedToken is a token that the scanner has produced but not yet
// returned.
//
// The text is the source text of the token. It is empty for the tokens
// that have no source text, such as NEWLINE and INDENT.
type queuedToken struct {
	tok  Token
	text string
	pos  ast.Pos
	// raw marks an FSTRING_MIDDLE token from a raw (r/R) f-string.
	raw bool
	// metadata is the debug expression metadata of a delimiter token.
	metadata string
}

// Scan returns the next token.
//
// The token's value, for the tokens that carry one, is available from
// Value after the call.
func (s *Scanner) Scan() (Token, error) {
	for {
		// Return a queued token first. The INDENT and DEDENT tokens
		// are queued because a single line can produce several of
		// them.
		//
		// The queue is drained before the next line is read, so
		// that the tokens of a line come out before the tokens of
		// the line that follows it.
		if len(s.pending) > 0 {
			q := s.pending[0]
			s.pending = s.pending[1:]
			s.lastText = q.text
			s.lastPos = q.pos
			s.lastRaw = q.raw
			s.lastMetadata = q.metadata
			return q.tok, nil
		}
		// While the top f-string mode is literal, scan the literal
		// middle directly, the counterpart of tok_get_fstring_mode.
		if len(s.fstringModes) > 0 && s.fstringModes[len(s.fstringModes)-1].kind == fstringLiteralMode {
			emitted, err := s.scanFStringLiteralStep()
			if err != nil {
				return tokIllegal, err
			}
			if emitted {
				continue
			}
		}

		if !s.fill() {
			// The input is exhausted. Close the open blocks
			// with a DEDENT for each, and end the last logical
			// line.
			//
			// The final NEWLINE was already queued when the
			// last token ended its line, so it is not queued
			// again here. CPython emits exactly one NEWLINE
			// for a file with a trailing newline and for a
			// file without one, so the newline belongs to the
			// logical line and not to the input.
			for len(s.indentStack) > 1 {
				s.indentStack = s.indentStack[:len(s.indentStack)-1]
				s.queue(tokDedent, "")
			}
			// Single (interactive) input ends with a NEWLINE
			// after any DEDENTs, the token the interactive
			// grammar's single_compound_stmt NEWLINE expects.
			if s.mode == pytypes.SingleMode && !s.eofNewlineQueued {
				s.eofNewlineQueued = true
				s.queue(tokNewline, "")
			}
			if len(s.pending) > 0 {
				q := s.pending[0]
				s.pending = s.pending[1:]
				s.lastText = q.text
				s.lastPos = q.pos
				s.lastRaw = q.raw
				s.lastMetadata = q.metadata
				return q.tok, nil
			}
			s.lastPos = s.pos
			return tokEOF, nil
		}

		// At the start of a line, handle the indentation. The
		// indentation is only significant at the start of a logical
		// line, and only when no bracket is open.
		if s.pos.ColOffset == 0 && s.bracketDepth == 0 && !s.continuation && len(s.fstringModes) == 0 {
			indentPos := s.pos
			tok, ok, err := s.handleIndent()
			if err != nil {
				return tokIllegal, err
			}
			if ok {
				// The DEDENT tokens were queued, so the
				// queue is drained first. The queue is
				// empty here, because it is drained at the
				// top of this loop, so the token that was
				// queued is the one that is returned.
				if len(s.pending) > 0 {
					q := s.pending[0]
					s.pending = s.pending[1:]
					s.lastText = q.text
					s.lastPos = q.pos
					s.lastRaw = q.raw
					s.lastMetadata = q.metadata
					return q.tok, nil
				}
				s.lastPos = indentPos
				return tok, nil
			}
		}

		// Skip the whitespace at the start of the line.
		trimmed := strings.TrimLeft(s.line, " 	")
		s.cut(len(s.line) - len(trimmed))
		if s.line == "" {
			// The line was blank or all whitespace. A blank line does
			// not end a logical line, but trailing whitespace after a
			// token does: the logical line ends at the physical line end.
			if s.lineHasToken && s.bracketDepth == 0 {
				s.queueAt(tokNewline, "", s.pos)
				s.lineHasToken = false
				s.continuation = false
			}
			continue
		}

		// A comment runs to the end of the line.
		if s.line[0] == '#' {
			s.cut(len(s.line))
			// A trailing comment ends a logical line that already has
			// a token; a comment-only line does not.
			if s.lineHasToken && s.bracketDepth == 0 {
				s.queueAt(tokNewline, "", s.pos)
				s.lineHasToken = false
				s.continuation = false
			}
			continue
		}

		// A backslash at the end of the line joins it to the next one.
		// fill strips the newline, so the continuation is a line holding
		// just the backslash.
		if s.line == `\` {
			pos := s.pos
			size := len(s.line)
			s.line = ""
			s.continuation = true
			if !s.fill() {
				startOff := pos.ColOffset + size
				if s.lineHasNewline {
					startOff++
				}
				return tokIllegal, &scanError{
					msg:         "unexpected EOF while parsing",
					pos:         pos,
					filename:    s.filename,
					rangeSet:    true,
					startOffset: startOff,
					endOffset:   -1,
					endLine:     pos.Lineno,
				}
			}
			continue
		}

		// Now scan one token from the line.
		startPos := s.pos
		// An f-string or t-string starts a new tokenizer mode: emit
		// FSTRING_START or TSTRING_START and let the literal step scan
		// the middle next.
		if prefix, raw, _, ok := stringPrefix(s.line); ok && (isFStringPrefix(prefix) || isTStringPrefix(prefix)) {
			tstring := isTStringPrefix(prefix)
			text, err := s.startFString(prefix, raw, tstring, startPos)
			if err != nil {
				return tokIllegal, err
			}
			startTok := tokFstringStart
			if tstring {
				startTok = tokTstringStart
			}
			s.lineHasToken = true
			s.queueAt(startTok, text, startPos)
			continue
		}
		tok, err := s.scanToken()
		if err != nil {
			return tokIllegal, err
		}
		meta, err := s.afterExprToken(tok, startPos)
		if err != nil {
			return tokIllegal, err
		}
		s.lineHasToken = true
		// The token is queued rather than returned directly,
		// because a token may already be queued. The queue is
		// drained before the next line is read, so that the
		// tokens of a line come out before the tokens of the
		// line that follows it.
		s.queueAt(tok, s.lastText, startPos)
		if meta != "" {
			s.pending[len(s.pending)-1].metadata = meta
		}
		// The line ends after this token, so the newline comes
		// after the token, not before it.  A token in an f-string
		// expression never ends the logical line: the field brace
		// keeps the expression open and FSTRING_END is handled by
		// the literal step.
		if s.line == "" && s.bracketDepth == 0 && len(s.fstringModes) == 0 {
			s.queueAt(tokNewline, "", s.pos)
			s.lineHasToken = false
			s.continuation = false
		}
		continue
	}
}

// queue adds a token and its source text to the pending queue at the
// scanner's current read position.
func (s *Scanner) queue(tok Token, text string) {
	s.queueAt(tok, text, s.pos)
}

// queueAt adds a token, its source text and its start position to the
// pending queue.
func (s *Scanner) queueAt(tok Token, text string, pos ast.Pos) {
	s.pending = append(s.pending, queuedToken{tok: tok, text: text, pos: pos})
}

// handleIndent processes the indentation at the start of a line. It
// queues the INDENT and DEDENT tokens and reports whether the caller
// should return one.
func (s *Scanner) handleIndent() (Token, bool, error) {
	// Measure the indentation. Python uses a tab as 8 columns.
	// countIndent expects only the whitespace, so it gets the
	// indentation and not the whole line.
	trimmed := strings.TrimLeft(s.line, " \t")
	indent := countIndent(s.line[:len(s.line)-len(trimmed)])
	s.cut(len(s.line) - len(trimmed))

	// A line with only whitespace does not change the indentation.
	if strings.TrimSpace(s.line) == "" {
		return tokIllegal, false, nil
	}
	// A comment-only line never changes the indentation, even when it is
	// indented differently from the enclosing block (CPython's tokenizer
	// ignores such lines for indentation).
	if s.line[0] == '#' {
		return tokIllegal, false, nil
	}

	top := s.indentStack[len(s.indentStack)-1]
	switch {
	case indent > top:
		s.indentStack = append(s.indentStack, indent)
		return tokIndent, true, nil
	case indent < top:
		for len(s.indentStack) > 1 && s.indentStack[len(s.indentStack)-1] > indent {
			s.indentStack = s.indentStack[:len(s.indentStack)-1]
			s.queue(tokDedent, "")
		}
		if s.indentStack[len(s.indentStack)-1] != indent {
			startOff := s.pos.ColOffset + len(s.line)
			if s.lineHasNewline {
				startOff++
			}
			return tokIllegal, false, &scanError{
				msg:         "unindent does not match any outer indentation level",
				pos:         s.pos,
				filename:    s.filename,
				rangeSet:    true,
				startOffset: startOff,
				endOffset:   -1,
				endLine:     s.lineNo,
				errType:     pegenrt.IndentationErr,
			}
		}
		// The DEDENT tokens are queued. The caller drains the
		// queue.
		return tokDedent, true, nil
	}
	return tokIllegal, false, nil
}

// scanToken scans one token from the current line.
func (s *Scanner) scanToken() (Token, error) {
	ch := s.line[0]

	// A backslash that is not alone on the line is an invalid line
	// continuation.
	if ch == '\\' && s.line != `\` {
		startOff := s.pos.ColOffset + 2
		return tokIllegal, &scanError{
			msg:         "unexpected character after line continuation character",
			pos:         ast.Pos{Lineno: s.lineNo, ColOffset: startOff - 1},
			filename:    s.filename,
			rangeSet:    true,
			startOffset: startOff,
			endOffset:   0,
			endLine:     s.lineNo,
		}
	}

	// An f-string expression's format-spec colon is a single ':'
	// even when followed by '=' (CPython's f-string tokenizer checks
	// the punctuation before the two-character operator table).
	if ch == ':' {
		if mode, ok := s.topFStringExpr(); ok && mode.curlyBracketDepth-1 == mode.curlyExprStartDepth {
			s.cut(1)
			s.lastText = ":"
			return tokColon, nil
		}
	}
	// A single '}' at the top level of an f-string or t-string literal is a
	// tokenizer error in CPython, not the parser's unmatched bracket.
	if ch == '}' {
		if mode, ok := s.topFStringExpr(); ok && mode.curlyBracketDepth == 0 {
			s.cut(1)
			return tokIllegal, &scanError{
				msg:         mode.stringKind() + ": single '}' is not allowed",
				pos:         s.pos,
				filename:    s.filename,
				rangeSet:    true,
				startOffset: s.pos.ColOffset,
				endOffset:   s.pos.ColOffset,
				endLine:     s.lineNo,
			}
		}
	}

	// The string prefixes are checked before the identifier, because
	// "r" alone is a name but "r\"...\"" is a raw string.
	if prefix, raw, bytesStr, ok := stringPrefix(s.line); ok {
		s.cut(len(prefix))
		return s.scanString(prefix, raw, bytesStr)
	}

	switch {
	case isIdentStart(rune(ch)):
		return s.scanIdent()
	case ch >= '0' && ch <= '9':
		return s.scanNumber()
	case ch == '.' && len(s.line) > 1 && s.line[1] >= '0' && s.line[1] <= '9':
		return s.scanNumber()
	case ch == '"' || ch == '\'':
		return s.scanString("", false, false)
	}

	// The operators, longest match first.
	for _, op := range scannerOperators {
		if strings.HasPrefix(s.line, op.text) {
			s.cut(len(op.text))
			s.lastText = op.text
			switch op.tok {
			case tokLParen, tokLBracket, tokLBrace:
				s.bracketDepth++
				s.bracketStack = append(s.bracketStack, op.text[0])
			case tokRParen, tokRBracket, tokRBrace:
				if len(s.bracketStack) == 0 {
					return tokIllegal, &scanError{
						msg:         "unmatched '" + op.text + "'",
						pos:         s.pos,
						filename:    s.filename,
						rangeSet:    true,
						startOffset: s.pos.ColOffset,
						endOffset:   s.pos.ColOffset,
						endLine:     s.lineNo,
					}
				}
				top := s.bracketStack[len(s.bracketStack)-1]
				want := byte(')')
				switch top {
				case '[':
					want = ']'
				case '{':
					want = '}'
				}
				if op.text[0] != want {
					msg := "closing parenthesis '" + op.text + "' does not match opening parenthesis '" + string(top) + "'"
					if mode, ok := s.topFStringExpr(); ok && top == '{' && mode.curlyBracketDepth-1 == mode.curlyExprStartDepth {
						msg = mode.stringKind() + ": unmatched '" + op.text + "'"
					}
					return tokIllegal, &scanError{
						msg:         msg,
						pos:         s.pos,
						filename:    s.filename,
						rangeSet:    true,
						startOffset: s.pos.ColOffset,
						endOffset:   s.pos.ColOffset,
						endLine:     s.lineNo,
					}
				}
				s.bracketStack = s.bracketStack[:len(s.bracketStack)-1]
				if s.bracketDepth > 0 {
					s.bracketDepth--
				}
			}
			return op.tok, nil
		}
	}

	// Inside an f-string replacement expression a bare '!' is the
	// conversion marker; CPython's tokenizer emits it as OP '!' and the
	// parser validates the conversion NAME.
	if ch == '!' {
		if _, ok := s.topFStringExpr(); ok {
			s.cut(1)
			s.lastText = "!"
			return tokBang, nil
		}
	}

	startOff := s.pos.ColOffset + 1
	return tokIllegal, &scanError{
		msg:         "invalid syntax",
		pos:         ast.Pos{Lineno: s.lineNo, ColOffset: s.pos.ColOffset},
		filename:    s.filename,
		rangeSet:    true,
		startOffset: startOff,
		endOffset:   startOff + 1,
		endLine:     s.lineNo,
	}
}

// operator is an operator and the token it produces.
type operator struct {
	// text is the source spelling.
	text string
	// tok is the token it produces.
	tok Token
}

// scannerOperators are the operators, longest first so that the longest
// match wins. The name differs from the existing lexer's "operators"
// map, which holds the operator tokens used by the goyacc parser.
var scannerOperators = []operator{
	{"**=", tokPowAssign},
	{"//=", tokFloorDivAssign},
	{"<<=", tokLShiftAssign},
	{">>=", tokRShiftAssign},
	{":=", tokWalrus},
	{"...", tokEllipsis},
	{"**", tokPow},
	{"//", tokFloorDiv},
	{"<<", tokLShift},
	{">>", tokRShift},
	{"<=", tokLe},
	{">=", tokGe},
	{"==", tokEq},
	{"!=", tokNe},
	{"->", tokArrow},
	{"+=", tokAddAssign},
	{"-=", tokSubAssign},
	{"*=", tokMulAssign},
	{"/=", tokDivAssign},
	{"%=", tokModAssign},
	{"@=", tokMatMulAssign},
	{"&=", tokBitAndAssign},
	{"|=", tokBitOrAssign},
	{"^=", tokBitXorAssign},
	{"+", tokAdd},
	{"-", tokSub},
	{"*", tokMul},
	{"/", tokDiv},
	{"%", tokMod},
	{"@", tokMatMul},
	{"&", tokBitAnd},
	{"|", tokBitOr},
	{"^", tokBitXor},
	{"~", tokBitNot},
	{"<", tokLt},
	{">", tokGt},
	{"=", tokAssign},
	{":", tokColon},
	{",", tokComma},
	{";", tokSemi},
	{".", tokDot},
	{"(", tokLParen},
	{")", tokRParen},
	{"[", tokLBracket},
	{"]", tokRBracket},
	{"{", tokLBrace},
	{"}", tokRBrace},
}

// isIdentStart reports whether ch can start an identifier.
//
// Python 3 follows Unicode rules for identifiers.
func isIdentStart(ch rune) bool {
	return ch == '_' || unicode.IsLetter(ch)
}

// isIdentChar reports whether ch can appear in an identifier after the
// first character.
func isIdentChar(ch rune) bool {
	return ch == '_' || unicode.IsLetter(ch) || unicode.IsDigit(ch)
}

// scanIdent scans an identifier or a keyword.
//
// The soft keywords are not classified here. Whether "match" is a
// keyword depends on what follows it, which the scanner cannot know, so
// the scanner emits a name and the parser reclassifies it.
func (s *Scanner) scanIdent() (Token, error) {
	// The identifier text has to be taken from a copy of the line,
	// because cut removes the text as it goes.
	line := s.line
	n := 0
	for n < len(line) {
		r, size := utf8.DecodeRuneInString(line[n:])
		if r == utf8.RuneError && size <= 1 {
			break
		}
		if !isIdentChar(r) {
			break
		}
		n += size
	}
	lit := line[:n]
	s.cut(n)
	s.lastText = lit
	if tok, ok := keywords[lit]; ok {
		return tok, nil
	}
	return tokName, nil
}

// stringPrefix reports whether s begins with a string prefix that is
// followed by a quote.
//
// It is separate from splitStringPrefix because the caller needs to know
// whether the prefix was a string prefix at all, even when the quote
// does not follow. "rb" on its own is a name, but "rb\"..." is a raw
// bytes string.
func stringPrefix(s string) (prefix string, raw, bytesStr bool, ok bool) {
	// A prefix is at most two characters: the type and the raw marker.
	i := 0
	for i < len(s) && i < 2 {
		c := s[i]
		switch c {
		case 'b', 'B', 'r', 'R', 'u', 'U', 'f', 'F', 't', 'T':
			i++
			continue
		}
		// Not a prefix character. The prefix ends here.
		break
	}
	if i == 0 || i >= len(s) {
		return "", false, false, false
	}
	if s[i] != '"' && s[i] != '\'' {
		return "", false, false, false
	}
	return s[:i], strings.ContainsAny(s[:i], "rR"), strings.ContainsAny(s[:i], "bB"), true
}

// scanNumber scans a numeric literal using CPython 3.15's number scanner
// (scanPythonNumber) so the accepted syntax and the SyntaxError message and
// location match CPython.
func (s *Scanner) scanNumber() (Token, error) {
	line := s.line
	baseCol := s.pos.ColOffset
	end, errMsg, _ := scanPythonNumber(line)
	if errMsg != "" {
		startOff, endOff := baseCol+end, baseCol+end
		if strings.HasPrefix(errMsg, "leading zeros") {
			// CPython reports the range from the first byte to just past
			// the first non-zero digit (zeros_end).
			startOff = baseCol + 1
			endOff = baseCol + len(line)
			for i := 1; i < len(line); i++ {
				if line[i] != '0' && line[i] != '_' {
					endOff = baseCol + i + 1
					break
				}
			}
		}
		return tokIllegal, &scanError{
			msg:         errMsg,
			pos:         ast.Pos{Lineno: s.lineNo, ColOffset: startOff - 1},
			filename:    s.filename,
			rangeSet:    true,
			startOffset: startOff,
			endOffset:   endOff,
			endLine:     s.lineNo,
		}
	}
	lit := line[:end]
	s.cut(end)
	s.lastText = lit
	s.lastValue = new(yyLex).numberValue(lit)
	return tokNumber, nil
}

// scanString scans a string literal.
//
// The prefix is the string's prefix, such as "b" or "rb". It is empty
// for a string with no prefix. The raw and bytesStr flags come from
// the prefix. A raw string keeps its backslashes, and a bytes string
// produces a pytypes.Bytes rather than a pytypes.String.  Inside an f-string
// expression an unterminated string whose quote and quote size match the
// enclosing f-string is CPython's missing-'}' error, reported by
// unterminatedStringError.
func (s *Scanner) scanString(prefix string, raw, bytesStr bool) (Token, error) {
	// The quote characters. A triple-quoted string spans lines.
	quotePos := s.pos
	multiLine := false
	stringEnd := ""
	// rawText is the source text of the string, from the prefix to
	// the closing quote. It is what the token is spelled as in the
	// source, before any escape is decoded.
	rawText := new(bytes.Buffer)
	rawText.WriteString(prefix)
	switch {
	case strings.HasPrefix(s.line, `"""`):
		stringEnd = `"""`
		s.cut(3)
		rawText.WriteString(`"""`)
		multiLine = true
	case strings.HasPrefix(s.line, `'''`):
		stringEnd = `'''`
		s.cut(3)
		rawText.WriteString(`'''`)
		multiLine = true
	case strings.HasPrefix(s.line, `"`):
		stringEnd = `"`
		s.cut(1)
		rawText.WriteString(`"`)
	case strings.HasPrefix(s.line, `'`):
		stringEnd = `'`
		s.cut(1)
		rawText.WriteString(`'`)
	default:
		return tokIllegal, s.stringErrorf(quotePos, "unterminated string literal (detected at line %d)", quotePos.Lineno)
	}
	quoteChar := stringEnd[0]
	quoteSize := len(stringEnd)

	buf := new(bytes.Buffer)
	for {
		escape := false
		// consumed is the number of bytes taken from the current
		// line. The line is cut before the next one is read, so
		// that fill moves on to the following line instead of
		// returning the same line again.
		consumed := 0
		for i, c := range s.line {
			if escape {
				// A line continuation removes the backslash and
				// the newline.
				if c == '\n' {
					buf.Truncate(buf.Len() - 1)
					rawText.Truncate(rawText.Len() - 1)
					consumed = i + 1
					break
				}
				_, _ = buf.WriteRune(c)
				_, _ = rawText.WriteRune(c)
				escape = false
				continue
			}
			if strings.HasPrefix(s.line[i:], stringEnd) {
				rawText.WriteString(stringEnd)
				s.cut(i + len(stringEnd))
				goto foundEnd
			}
			if c == '\\' {
				escape = true
			}
			if !multiLine && c == '\n' {
				consumed = i
				break
			}
			_, _ = buf.WriteRune(c)
			_, _ = rawText.WriteRune(c)
		}
		if !multiLine {
			if err := s.unterminatedStringError(quotePos, quoteChar, quoteSize); err != nil {
				return tokIllegal, err
			}
			return tokIllegal, s.stringErrorf(quotePos, "unterminated string literal (detected at line %d)", quotePos.Lineno)
		}
		if consumed == 0 {
			consumed = len(s.line)
		}
		s.cut(consumed)
		if s.lineHasNewline {
			// The line terminator was stripped by fill, so put it back
			// into the literal. A trailing backslash continues the line
			// outside a raw string.
			if escape && !raw {
				buf.Truncate(buf.Len() - 1)
				rawText.Truncate(rawText.Len() - 1)
			} else {
				_ = buf.WriteByte('\n')
				_ = rawText.WriteByte('\n')
			}
		}
		if !s.fill() {
			if err := s.unterminatedStringError(quotePos, quoteChar, quoteSize); err != nil {
				return tokIllegal, err
			}
			return tokIllegal, s.stringErrorf(quotePos, "unterminated triple-quoted string literal (detected at line %d)", quotePos.Lineno)
		}
	}
foundEnd:
	s.lastText = rawText.String()
	if !raw {
		out, err := DecodeEscape(buf, bytesStr)
		if err != nil {
			return tokIllegal, s.errorf("decode error: %v", err)
		}
		buf = out
	}
	if bytesStr {
		s.lastValue = pytypes.Bytes(buf.Bytes())
	} else {
		s.lastValue = pytypes.String(buf.String())
	}
	return tokString, nil
}
