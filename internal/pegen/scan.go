// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package pegen is a Go port of the grammar front end of CPython's pegen
// parser generator.  It scans a .gram file, parses it with a recursive
// descent parser for metagrammar.gram, builds the grammar model, validates
// the grammar and computes the first-set and left-recursion analysis.
//
// The scanner follows the shape of https://blog.gopheracademy.com/advent-2014/parsers-lexers/:
// explicit character-class helpers, one scan method per token kind, and a
// Scan method that returns the token and its literal.
package pegen

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

// TokenType is the type of a token in the .gram meta-language.
type TokenType int

// The token types produced by the .gram scanner.  They mirror the Python
// token names used by pegen's tokenizer.py after its filter removes NL,
// COMMENT, whitespace ERRORTOKEN and duplicate NEWLINE tokens.
const (
	// TokenError marks a scanner error; Err reports the error.
	TokenError TokenType = iota
	// TokenName is a Python NAME token.
	TokenName
	// TokenNumber is a Python NUMBER token.
	TokenNumber
	// TokenString is a Python STRING token (including its prefix and quotes).
	TokenString
	// TokenNewline ends a logical line.
	TokenNewline
	// TokenIndent opens an indented block.
	TokenIndent
	// TokenDedent closes an indented block.
	TokenDedent
	// TokenOp is an operator or punctuation token.
	TokenOp
	// TokenEndMarker marks the end of the token stream.
	TokenEndMarker
	// TokenFStringStart marks the start of an f-string literal.
	TokenFStringStart
	// TokenFStringMiddle is literal text inside an f-string.
	TokenFStringMiddle
	// TokenFStringEnd marks the end of an f-string literal.
	TokenFStringEnd
)

// String returns the Python token name of t.
func (t TokenType) String() string {
	switch t {
	case TokenError:
		return "ERRORTOKEN"
	case TokenName:
		return "NAME"
	case TokenNumber:
		return "NUMBER"
	case TokenString:
		return "STRING"
	case TokenNewline:
		return "NEWLINE"
	case TokenIndent:
		return "INDENT"
	case TokenDedent:
		return "DEDENT"
	case TokenOp:
		return "OP"
	case TokenEndMarker:
		return "ENDMARKER"
	case TokenFStringStart:
		return "FSTRING_START"
	case TokenFStringMiddle:
		return "FSTRING_MIDDLE"
	case TokenFStringEnd:
		return "FSTRING_END"
	default:
		return "UNKNOWN"
	}
}

// Position is a 1-based line and 1-based column in a source file.
type Position struct {
	// Line is the 1-based line number.
	Line int
	// Col is the 1-based column number.
	Col int
}

// String returns the position as "line:column".
func (p Position) String() string {
	return fmt.Sprintf("%d:%d", p.Line, p.Col)
}

// Token is a token together with its literal and its start position.
type Token struct {
	// Type is the token type.
	Type TokenType
	// String is the token's literal text.
	String string
	// Pos is the token's start position.
	Pos Position
}

// ParseError is a scanner or parser error with a source position.
type ParseError struct {
	// Line is the 1-based line of the error.
	Line int
	// Col is the 1-based column of the error.
	Col int
	// Message describes the error.
	Message string
}

// Error implements the error interface, reporting "line:column: message".
func (e *ParseError) Error() string {
	return fmt.Sprintf("%d:%d: %s", e.Line, e.Col, e.Message)
}

// maxIndent is the visual column width of a tab, matching tokenize.tabsize.
const maxIndent = 8

// Scanner scans Python source in the .gram meta-language.
//
// It produces the token stream of pegen's tokenizer.py: NL, COMMENT,
// whitespace ERRORTOKEN and consecutive NEWLINE tokens are removed.  The
// scanner tracks INDENT and DEDENT with a stack of visual indentation widths
// and suppresses NEWLINE and indentation inside brackets, matching Python's
// tokenizer.
//
// Deviation from CPython 3.15: f-string and t-string prefixes scan as one
// TokenString literal instead of FSTRING_START/FSTRING_MIDDLE/FSTRING_END
// (or TSTRING_*) tokens.  The carried Grammar files contain no f-string or
// t-string literals, so the token stream is identical for them.  A second
// deviation is that malformed numeric literals (for example "1_" or "1e+")
// are scanned permissively rather than rejected with CPython's
// "invalid decimal literal" TokenError; all valid Python numbers scan
// identically.
type Scanner struct {
	src         []byte
	off         int
	line        int
	col         int
	indents     []int
	paren       int
	atLineStart bool
	pending     []Token
	lastType    TokenType
	hasLast     bool
	tokenPos    Position
	done        bool
	continued   bool
	err         error
}

// NewScanner returns a scanner over src.
func NewScanner(src []byte) *Scanner {
	return &Scanner{
		src:         src,
		line:        1,
		indents:     []int{0},
		atLineStart: true,
	}
}

// Position returns the start position of the token most recently returned by
// Scan.
func (s *Scanner) Position() Position {
	return s.tokenPos
}

// Err returns the scanner error, if any.
func (s *Scanner) Err() error {
	return s.err
}

// Tokenize scans src into the complete token stream, ending with an
// ENDMARKER token.  It returns a *ParseError if the source is malformed.
func Tokenize(src []byte) ([]Token, error) {
	sc := NewScanner(src)
	var toks []Token
	for {
		typ, lit := sc.Scan()
		if err := sc.Err(); err != nil {
			return nil, err
		}
		toks = append(toks, Token{Type: typ, String: lit, Pos: sc.Position()})
		if typ == TokenEndMarker {
			return toks, nil
		}
	}
}

// fail records a scanner error at line and 1-based col and returns TokenError.
func (s *Scanner) fail(line, col int, msg string) (TokenType, string) {
	s.err = &ParseError{Line: line, Col: col, Message: msg}
	return TokenError, ""
}

// emit returns tok after recording it as the most recent token.
func (s *Scanner) emit(tok Token) (TokenType, string) {
	s.tokenPos = tok.Pos
	s.lastType = tok.Type
	s.hasLast = true
	return tok.Type, tok.String
}

// scanNewline consumes a line break and updates the scan position.  It
// returns the consumed break literal ("\n", "\r\n" or "\r").
func (s *Scanner) scanNewline() string {
	start := s.off
	if s.src[s.off] == '\r' {
		s.off++
		if s.off < len(s.src) && s.src[s.off] == '\n' {
			s.off++
		}
	} else {
		s.off++
	}
	s.line++
	s.col = 0
	return string(s.src[start:s.off])
}

// scanComment consumes a comment up to, but not including, the line break.
func (s *Scanner) scanComment() {
	for s.off < len(s.src) {
		c := s.src[s.off]
		if c == '\n' || c == '\r' {
			return
		}
		_, size := utf8.DecodeRune(s.src[s.off:])
		s.off += size
		s.col++
	}
}

// handleLineStart consumes the indentation of a physical line and queues the
// INDENT or DEDENT tokens it implies.  It returns true when the caller should
// keep scanning; consumed is true when a blank or comment-only line was
// consumed.
func (s *Scanner) handleLineStart() (consumed bool, ok bool) {
	startOff := s.off
	width := 0
	chars := 0
	for s.off < len(s.src) {
		switch s.src[s.off] {
		case ' ':
			width++
			chars++
			s.off++
			s.col++
		case '\t':
			width = (width/maxIndent + 1) * maxIndent
			chars++
			s.off++
			s.col++
		case '\f':
			width = 0
			chars++
			s.off++
			s.col++
		default:
			goto done
		}
	}
done:
	if s.off >= len(s.src) {
		// Trailing whitespace at EOF: no INDENT or DEDENT yet.
		return true, true
	}
	c := s.src[s.off]
	if c == '#' || c == '\n' || c == '\r' {
		// Blank or comment-only line: tokenize emits NL, which pegen
		// filters out.  Indentation does not change.
		if c == '#' {
			s.scanComment()
		}
		if s.off < len(s.src) && (s.src[s.off] == '\n' || s.src[s.off] == '\r') {
			s.scanNewline()
		}
		return true, true
	}

	indentLit := string(s.src[startOff:s.off])
	top := s.indents[len(s.indents)-1]
	switch {
	case width > top:
		s.indents = append(s.indents, width)
		s.pending = append(s.pending, Token{
			Type:   TokenIndent,
			String: indentLit,
			Pos:    Position{Line: s.line, Col: 1},
		})
	case width < top:
		for len(s.indents) > 1 && width < s.indents[len(s.indents)-1] {
			s.indents = s.indents[:len(s.indents)-1]
			s.pending = append(s.pending, Token{
				Type:   TokenDedent,
				String: "",
				Pos:    Position{Line: s.line, Col: chars + 1},
			})
		}
		if width != s.indents[len(s.indents)-1] {
			s.err = &ParseError{
				Line:    s.line,
				Col:     chars + 1,
				Message: "unindent does not match any outer indentation level",
			}
			return false, false
		}
	}
	s.atLineStart = false
	return false, true
}

// Scan returns the next token and its literal.  On error it records the error
// (see Err) and returns TokenError.
func (s *Scanner) Scan() (TokenType, string) {
	if s.err != nil {
		return TokenError, ""
	}
	for {
		if len(s.pending) > 0 {
			tok := s.pending[0]
			s.pending = s.pending[1:]
			return s.emit(tok)
		}
		if s.done {
			return s.emit(Token{Type: TokenEndMarker, String: "", Pos: s.tokenPos})
		}
		if s.off >= len(s.src) {
			return s.scanEOF()
		}
		if s.atLineStart {
			consumed, ok := s.handleLineStart()
			if !ok {
				return TokenError, ""
			}
			if consumed {
				continue
			}
			// Queued INDENT/DEDENT tokens (if any) are emitted at
			// the top of the loop.
			if len(s.pending) > 0 {
				continue
			}
		}

		c := s.src[s.off]
		switch {
		case c == ' ' || c == '\t' || c == '\f':
			s.off++
			s.col++
		case c == '\\':
			if s.off+1 < len(s.src) && s.src[s.off+1] == '\n' {
				s.off += 2
				s.line++
				s.col = 0
				s.continued = true
				continue
			}
			if s.off+2 < len(s.src) && s.src[s.off+1] == '\r' && s.src[s.off+2] == '\n' {
				s.off += 3
				s.line++
				s.col = 0
				s.continued = true
				continue
			}
			return s.fail(s.line, s.col+1, "unexpected character after line continuation character")
		case c == '#':
			s.scanComment()
			if s.off >= len(s.src) {
				continue
			}
			nlPos := Position{Line: s.line, Col: s.col + 1}
			lit := s.scanNewline()
			if s.atLineStart {
				// Comment-only line: NL is filtered.
				continue
			}
			if s.paren > 0 {
				continue
			}
			s.atLineStart = true
			if s.hasLast && s.lastType == TokenNewline {
				continue
			}
			return s.emit(Token{Type: TokenNewline, String: lit, Pos: nlPos})
		case c == '\n' || c == '\r':
			pos := Position{Line: s.line, Col: s.col + 1}
			lit := s.scanNewline()
			if s.paren > 0 {
				continue
			}
			s.atLineStart = true
			s.continued = false
			if s.hasLast && s.lastType == TokenNewline {
				continue
			}
			return s.emit(Token{Type: TokenNewline, String: lit, Pos: pos})
		case c == '\'' || c == '"':
			return s.scanString(s.off, s.line, s.col)
		case isIdentStart(c):
			return s.scanName()
		case isDigit(c) || (c == '.' && s.off+1 < len(s.src) && isDigit(s.src[s.off+1])):
			return s.scanNumber()
		default:
			return s.scanOp()
		}
	}
}

// scanEOF emits the end of a file: a final NEWLINE if a logical line is open,
// the pending DEDENTs and the ENDMARKER.
func (s *Scanner) scanEOF() (TokenType, string) {
	if s.continued {
		return s.fail(s.line, s.col+1, "unexpected EOF in multi-line statement")
	}
	if s.paren > 0 {
		return s.fail(s.line, s.col+1, "unexpected EOF in multi-line statement")
	}
	if !s.atLineStart {
		s.atLineStart = true
		pos := Position{Line: s.line, Col: s.col + 1}
		// The C tokenizer places ENDMARKER on the next line after an
		// implicit final NEWLINE.
		s.line++
		s.col = 0
		if s.hasLast && s.lastType == TokenNewline {
			return s.scanEOF()
		}
		return s.emit(Token{Type: TokenNewline, String: "", Pos: pos})
	}
	if len(s.indents) > 1 {
		s.indents = s.indents[:len(s.indents)-1]
		return s.emit(Token{
			Type:   TokenDedent,
			String: "",
			Pos:    Position{Line: s.line, Col: s.col + 1},
		})
	}
	s.done = true
	return s.emit(Token{Type: TokenEndMarker, String: "", Pos: Position{Line: s.line, Col: s.col + 1}})
}

// isIdentStart reports whether b is the first byte of a Python identifier.
func isIdentStart(b byte) bool {
	return b == '_' || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || b >= utf8.RuneSelf
}

// isIdentContinue reports whether b can continue a Python identifier.
func isIdentContinue(b byte) bool {
	return isIdentStart(b) || isDigit(b)
}

// isDigit reports whether b is an ASCII decimal digit.
func isDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

// scanIdentRune advances over one identifier rune, returning the rune and
// whether it is a valid identifier character.
func (s *Scanner) scanIdentRune(start bool) (rune, bool) {
	r, size := utf8.DecodeRune(s.src[s.off:])
	if r == utf8.RuneError && size == 1 {
		return 0, false
	}
	ok := r == '_' || unicode.IsLetter(r) || (!start && (unicode.IsDigit(r) || unicode.IsMark(r)))
	if !ok {
		return r, false
	}
	s.off += size
	s.col++
	return r, true
}

// scanName scans a NAME token, or a prefixed string literal when the word is
// a valid string prefix followed immediately by a quote.
func (s *Scanner) scanName() (TokenType, string) {
	startOff := s.off
	startPos := Position{Line: s.line, Col: s.col + 1}
	if _, ok := s.scanIdentRune(true); !ok {
		return s.fail(s.line, s.col+1, "invalid identifier")
	}
	for s.off < len(s.src) && isIdentContinue(s.src[s.off]) {
		if _, ok := s.scanIdentRune(false); !ok {
			// A non-identifier rune after an ASCII prefix ends the name.
			if s.src[s.off] < utf8.RuneSelf {
				break
			}
			r, size := utf8.DecodeRune(s.src[s.off:])
			if r == utf8.RuneError && size == 1 {
				break
			}
			if !unicode.IsLetter(r) && !unicode.IsDigit(r) && !unicode.IsMark(r) {
				break
			}
			s.off += size
			s.col++
		}
	}
	word := string(s.src[startOff:s.off])
	if s.off < len(s.src) && (s.src[s.off] == '\'' || s.src[s.off] == '"') && isStringPrefix(word) {
		return s.scanStringFrom(startOff, startPos)
	}
	s.continued = false
	return s.emit(Token{Type: TokenName, String: word, Pos: startPos})
}

// isStringPrefix reports whether word is one of Python's valid string
// prefixes (b, r, u, f, t, br, fr, tr and their case and order variants).
func isStringPrefix(word string) bool {
	switch strings.ToLower(word) {
	case "b", "r", "u", "f", "t", "br", "rb", "fr", "rf", "tr", "rt":
		return true
	}
	return false
}

// scanString scans a string literal starting at the quote.
func (s *Scanner) scanString(startOff, startLine, startCol int) (TokenType, string) {
	return s.scanStringFrom(startOff, Position{Line: startLine, Col: startCol + 1})
}

// scanStringFrom scans a string literal whose token starts at startOff with
// the token start position startPos.  The current offset is at the opening
// quote.
func (s *Scanner) scanStringFrom(startOff int, startPos Position) (TokenType, string) {
	quote := s.src[s.off]
	triple := s.off+2 < len(s.src) && s.src[s.off+1] == quote && s.src[s.off+2] == quote
	if triple {
		s.off += 3
		s.col += 3
	} else {
		s.off++
		s.col++
	}
	for {
		if s.off >= len(s.src) {
			msg := "unterminated string literal"
			if triple {
				msg = "EOF in multi-line string"
			}
			return s.fail(startPos.Line, startPos.Col, msg)
		}
		c := s.src[s.off]
		if c == '\\' {
			s.off++
			s.col++
			if s.off >= len(s.src) {
				continue
			}
			if s.src[s.off] == '\r' || s.src[s.off] == '\n' {
				s.scanNewline()
			} else {
				_, size := utf8.DecodeRune(s.src[s.off:])
				s.off += size
				s.col++
			}
			continue
		}
		if triple {
			if c == quote && s.off+2 < len(s.src) && s.src[s.off+1] == quote && s.src[s.off+2] == quote {
				s.off += 3
				s.col += 3
				break
			}
			if c == '\r' || c == '\n' {
				s.scanNewline()
				continue
			}
			_, size := utf8.DecodeRune(s.src[s.off:])
			s.off += size
			s.col++
			continue
		}
		if c == quote {
			s.off++
			s.col++
			break
		}
		if c == '\r' || c == '\n' {
			return s.fail(startPos.Line, startPos.Col, "unterminated string literal")
		}
		_, size := utf8.DecodeRune(s.src[s.off:])
		s.off += size
		s.col++
	}
	s.continued = false
	return s.emit(Token{
		Type:   TokenString,
		String: string(s.src[startOff:s.off]),
		Pos:    startPos,
	})
}

// scanNumber scans a NUMBER literal following Python's number grammar.
func (s *Scanner) scanNumber() (TokenType, string) {
	startOff := s.off
	startPos := Position{Line: s.line, Col: s.col + 1}
	isHex := func(b byte) bool {
		return isDigit(b) || (b >= 'a' && b <= 'f') || (b >= 'A' && b <= 'F')
	}
	consumeDigits := func(pred func(byte) bool) bool {
		if s.off >= len(s.src) || !pred(s.src[s.off]) {
			return false
		}
		s.off++
		s.col++
		for s.off < len(s.src) {
			b := s.src[s.off]
			if pred(b) {
				s.off++
				s.col++
				continue
			}
			if b == '_' && s.off+1 < len(s.src) && pred(s.src[s.off+1]) {
				s.off += 2
				s.col += 2
				continue
			}
			break
		}
		return true
	}

	if s.src[s.off] == '0' && s.off+1 < len(s.src) &&
		(s.src[s.off+1] == 'x' || s.src[s.off+1] == 'X' ||
			s.src[s.off+1] == 'b' || s.src[s.off+1] == 'B' ||
			s.src[s.off+1] == 'o' || s.src[s.off+1] == 'O') {
		base := s.src[s.off+1]
		pred := isHex
		switch base {
		case 'b', 'B':
			pred = func(b byte) bool { return b == '0' || b == '1' }
		case 'o', 'O':
			pred = func(b byte) bool { return b >= '0' && b <= '7' }
		}
		if s.off+2 < len(s.src) && pred(s.src[s.off+2]) {
			s.off += 2
			s.col += 2
			consumeDigits(pred)
			s.continued = false
			return s.emit(Token{Type: TokenNumber, String: string(s.src[startOff:s.off]), Pos: startPos})
		}
	}

	// Decimal integer or float.  A leading dot is allowed before digits.
	if s.src[s.off] == '.' {
		s.off++
		s.col++
		consumeDigits(isDigit)
	} else {
		consumeDigits(isDigit)
		if s.off < len(s.src) && s.src[s.off] == '.' {
			s.off++
			s.col++
			consumeDigits(isDigit)
		}
	}
	// Exponent if it is complete.
	if s.off < len(s.src) && (s.src[s.off] == 'e' || s.src[s.off] == 'E') {
		j := s.off + 1
		if j < len(s.src) && (s.src[j] == '+' || s.src[j] == '-') {
			j++
		}
		if j < len(s.src) && isDigit(s.src[j]) {
			s.col += j - s.off
			s.off = j
			consumeDigits(isDigit)
		}
	}
	if s.off < len(s.src) && (s.src[s.off] == 'j' || s.src[s.off] == 'J') {
		s.off++
		s.col++
	}
	s.continued = false
	return s.emit(Token{Type: TokenNumber, String: string(s.src[startOff:s.off]), Pos: startPos})
}

// multiCharOps lists Python's multi-character operators, longest first.
var multiCharOps = []string{
	"**=", "//=", ">>=", "<<=", "...",
	"->", ":=", "!=", "==", "<=", ">=", "<<", ">>", "**", "//",
	"+=", "-=", "*=", "/=", "%=", "&=", "|=", "^=", "@=",
}

// scanOp scans an operator or punctuation token.
func (s *Scanner) scanOp() (TokenType, string) {
	startPos := Position{Line: s.line, Col: s.col + 1}
	rest := s.src[s.off:]
	for _, op := range multiCharOps {
		if len(rest) >= len(op) && string(rest[:len(op)]) == op {
			s.off += len(op)
			s.col += len(op)
			s.continued = false
			return s.emit(Token{Type: TokenOp, String: op, Pos: startPos})
		}
	}
	r, size := utf8.DecodeRune(rest)
	if r == utf8.RuneError && size == 1 {
		return s.fail(s.line, s.col+1, "invalid character")
	}
	op := string(rest[:size])
	s.off += size
	s.col++
	s.continued = false
	switch op {
	case "(", "[", "{":
		s.paren++
	case ")", "]", "}":
		if s.paren > 0 {
			s.paren--
		}
	}
	return s.emit(Token{Type: TokenOp, String: op, Pos: startPos})
}
