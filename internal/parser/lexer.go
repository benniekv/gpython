// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// FIXME need to implement formfeed

// Lexer should count line numbers too!

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"log"
	"regexp"
	"strings"
	"unicode"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

// The parser expects the lexer to return 0 on EOF.  Give it a name
// for clarity.
const eof = 0

// Signal eof with Error
const eofError = -1

// Standard python definition of a tab
const tabSize = 8

// The parser uses the type <prefix>Lex as a lexer.  It must provide
// the methods Lex(*<prefix>SymType) int and Error(string).
type yyLex struct {
	reader        *bufio.Reader
	filename      string         // name of the file being read
	line          string         // current line being parsed
	lastLine      string         // last line that was parsed
	pos           ast.Pos        // current position within file
	yylval        *yySymType     // last token
	eof           bool           // flag to show EOF was read
	error         bool           // set if an error has ocurred
	errorString   string         // the string of the error
	indentStack   []int          // indent stack to control INDENT / DEDENT tokens
	state         int            // current state of state machine
	currentIndent string         // whitespace at start of current line
	interactive   bool           // set if mode "single" reading interactive input
	exec          bool           // set if mode "exec" reading from file
	bracket       int            // number of open [ ]
	parenthesis   int            // number of open ( )
	brace         int            // number of open { }
	mod           ast.Mod        // output
	tokens        []int          // buffered tokens to output
	pending       []pendingToken // buffered tokens with values (f-string expansions)
}

// pendingToken is one queued token produced ahead of time, used by the
// f-string scanner to feed literal pieces, expression tokens and punctuation
// back to the grammar in order.
type pendingToken struct {
	token int
	obj   pytypes.Object
	str   string
	pos   ast.Pos
}

// Create a new lexer
//
// The mode argument specifies what kind of code must be compiled; it
// can be 'exec' if source consists of a sequence of statements,
// 'eval' if it consists of a single expression, or 'single' if it
// consists of a single interactive statement
func NewLex(r io.Reader, filename string, mode pytypes.CompileMode) (*yyLex, error) {
	x := &yyLex{
		reader:      bufio.NewReader(r),
		filename:    filename,
		indentStack: []int{0},
		state:       readString,
	}
	switch mode {
	case pytypes.ExecMode:
		x.queue(FILE_INPUT)
		x.exec = true
	case pytypes.EvalMode:
		x.queue(EVAL_INPUT)
	case pytypes.SingleMode:
		x.queue(SINGLE_INPUT)
		x.interactive = true
	default:
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "compile mode must be 'exec', 'eval' or 'single'")
	}
	return x, nil
}

// queue tokens for later return
func (x *yyLex) queue(tokens ...int) {
	x.tokens = append(x.tokens, tokens...)
}

// Return whether the token queue is empty
func (x *yyLex) queueEmpty() bool {
	return len(x.tokens) == 0
}

// dequeue a token for return
//
// panic if no token available
func (x *yyLex) dequeue() int {
	if x.queueEmpty() {
		panic("token queue empty")
	}
	token := x.tokens[0]
	x.tokens = x.tokens[1:]
	return token
}

// Refill line
func (x *yyLex) refill() {
	var err error
	x.line, err = x.reader.ReadString('\n')
	if strings.HasSuffix(x.line, "\r\n") {
		x.line = x.line[:len(x.line)-2] + "\n"
	}
	if yyDebug >= 2 {
		fmt.Printf("line = %q, err = %v\n", x.line, err)
	}
	x.pos.Lineno += 1
	x.pos.ColOffset = 0
	switch err {
	case nil:
	case io.EOF:
		x.eof = true
	default:
		x.eof = true
		x.SyntaxErrorf("Error reading input: %v", err)
	}
	// If this is exec input, add a newline to the end of the
	// string if there isn't one already.
	if x.eof && x.exec && len(x.line) > 0 && x.line[len(x.line)-1] != '\n' {
		x.line += "\n"
	}
	x.lastLine = x.line
}

// Finds the length of a space and tab seperated string
func countIndent(s string) int {
	if len(s) == 0 {
		return 0
	}
	// FIXME these rules don't actually implement the python3
	// lexing rules which state
	//
	// Indentation is rejected as inconsistent if a source file
	// mixes tabs and spaces in a way that makes the meaning
	// dependent on the worth of a tab in spaces; a TabError is
	// raised in that case
	indent := 0
	for _, c := range s {
		switch c {
		case ' ':
			indent++
		case '\t':
			// 012345678901234567
			// a       b
			//  a      b
			//   a     b
			//    a    b
			//     a   b
			//      a  b
			//       a b
			//        ab
			//         a       b
			indent += tabSize - (indent & (tabSize - 1))
		default:
			panic(pytypes.ExceptionNewf(pytypes.IndentationError, "unexpected indent"))
		}

	}
	return indent
}

var operators = map[string]int{
	// 1 Character operators
	"(": '(',
	")": ')',
	"[": '[',
	"]": ']',
	":": ':',
	",": ',',
	";": ';',
	"+": '+',
	"-": '-',
	"*": '*',
	"/": '/',
	"|": '|',
	"&": '&',
	"<": '<',
	">": '>',
	"=": '=',
	".": '.',
	"%": '%',
	"{": '{',
	"}": '}',
	"^": '^',
	"~": '~',
	"@": '@',

	// 2 Character operators
	":=": COLONEQUAL,
	"!=": PLINGEQ,
	"%=": PERCEQ,
	"&=": ANDEQ,
	"**": STARSTAR,
	"*=": STAREQ,
	"+=": PLUSEQ,
	"-=": MINUSEQ,
	"->": MINUSGT,
	"//": DIVDIV,
	"/=": DIVEQ,
	"<<": LTLT,
	"<=": LTEQ,
	"<>": LTGT,
	"==": EQEQ,
	">=": GTEQ,
	">>": GTGT,
	"^=": HATEQ,
	"|=": PIPEEQ,

	// 3 Character operators
	"**=": STARSTAREQ,
	"...": ELIPSIS,
	"//=": DIVDIVEQ,
	"<<=": LTLTEQ,
	">>=": GTGTEQ,
}

var tokens = map[string]int{
	// Reserved words
	"False":    FALSE,
	"None":     NONE,
	"True":     TRUE,
	"and":      AND,
	"as":       AS,
	"assert":   ASSERT,
	"break":    BREAK,
	"class":    CLASS,
	"continue": CONTINUE,
	"def":      DEF,
	"del":      DEL,
	"elif":     ELIF,
	"else":     ELSE,
	"except":   EXCEPT,
	"finally":  FINALLY,
	"for":      FOR,
	"from":     FROM,
	"global":   GLOBAL,
	"if":       IF,
	"import":   IMPORT,
	"in":       IN,
	"is":       IS,
	"lambda":   LAMBDA,
	"nonlocal": NONLOCAL,
	"not":      NOT,
	"or":       OR,
	"pass":     PASS,
	"raise":    RAISE,
	"return":   RETURN,
	"try":      TRY,
	"while":    WHILE,
	"with":     WITH,
	"yield":    YIELD,
}

var tokenToString map[int]string

// Make tokenToString map
func init() {
	tokenToString = make(map[int]string, len(operators)+len(tokens)+16)
	for k, v := range operators {
		tokenToString[v] = k
	}
	for k, v := range tokens {
		tokenToString[v] = k
	}
	tokenToString[eof] = "eof"
	tokenToString[eofError] = "eofError"
	tokenToString[NEWLINE] = "NEWLINE"
	tokenToString[ENDMARKER] = "ENDMARKER"
	tokenToString[NAME] = "NAME"
	tokenToString[INDENT] = "INDENT"
	tokenToString[DEDENT] = "DEDENT"
	tokenToString[STRING] = "STRING"
	tokenToString[NUMBER] = "NUMBER"
	tokenToString[FILE_INPUT] = "FILE_INPUT"
	tokenToString[SINGLE_INPUT] = "SINGLE_INPUT"
	tokenToString[EVAL_INPUT] = "EVAL_INPUT"
	tokenToString[FSTRING_START] = "FSTRING_START"
	tokenToString[FSTRING_MIDDLE] = "FSTRING_MIDDLE"
	tokenToString[FSTRING_CONVERSION] = "FSTRING_CONVERSION"
	tokenToString[FSTRING_END] = "FSTRING_END"
}

// True if there are any open brackets
func (x *yyLex) openBrackets() bool {
	return x.bracket != 0 || x.parenthesis != 0 || x.brace != 0
}

// States
const (
	readString = iota
	readIndent
	checkEmpty
	checkIndent
	parseTokens
	checkEof
	isEof
)

// A Token with value
type LexToken struct {
	token int
	value pytypes.Object
	pos   ast.Pos
}

// Convert the yySymType and token into a LexToken
func newLexToken(token int, yylval *yySymType) (lt LexToken) {
	lt.token = token
	lt.pos = yylval.pos
	if token == NAME || token == FSTRING_CONVERSION {
		lt.value = pytypes.String(yylval.str)
	} else if token == STRING || token == NUMBER || token == FSTRING_MIDDLE {
		lt.value = yylval.obj
	} else {
		lt.value = nil
	}
	return
}

// String a LexToken
func (lt *LexToken) String() string {
	name := tokenToString[lt.token]
	if lt.value == nil {
		return fmt.Sprintf("%q (%d) %d:%d", name, lt.token, lt.pos.Lineno, lt.pos.ColOffset)
	}
	return fmt.Sprintf("%q (%d) = %T{%v} %d:%d", name, lt.token, lt.value, lt.value, lt.pos.Lineno, lt.pos.ColOffset)
}

// An slice of LexToken~s
type LexTokens []LexToken

// Compare two LexTokens
func (as LexTokens) Eq(bs []LexToken) bool {
	if len(as) != len(bs) {
		return false
	}
	for i := range as {
		a := as[i]
		b := bs[i]
		if a != b {
			return false
		}
	}
	return true
}

// String a LexTokens
func (lts LexTokens) String() string {
	buf := new(bytes.Buffer)
	_, _ = buf.WriteString("[")
	for i := range lts {
		lt := lts[i]
		_, _ = buf.WriteString("{")
		_, _ = buf.WriteString(lt.String())
		_, _ = buf.WriteString("}, ")
	}
	_, _ = buf.WriteString("]")
	return buf.String()
}

// Queue any remaining DEDENTS
func (x *yyLex) queueDedents() {
	for i := len(x.indentStack) - 1; i >= 1; i-- {
		x.queue(DEDENT)
	}
	x.indentStack = x.indentStack[:1]
}

// The parser calls this method to get each new token.  This
// implementation returns operators and NUM.
//
// Tokens queued by an f-string expansion in pending are returned first, with
// their own values and positions, before the normal line scanner runs.
func (x *yyLex) Lex(yylval *yySymType) (ret int) {
	// Clear out the yySymType on each token (copied from rsc's cc)
	*yylval = yySymType{}
	x.yylval = yylval
	if yyDebug >= 2 {
		defer func() {
			lt := newLexToken(ret, yylval)
			fmt.Printf("LEX> %s\n", lt.String())
		}()
	}

	// Return pre-expanded tokens (an f-string's pieces) first.
	if len(x.pending) > 0 {
		p := x.pending[0]
		x.pending = x.pending[1:]
		yylval.pos = p.pos
		yylval.obj = p.obj
		yylval.str = p.str
		return p.token
	}

	// Return queued tokens if there are any
	if !x.queueEmpty() {
		yylval.pos = x.pos
		return x.dequeue()
	}

	for {
		yylval.pos = x.pos
		switch x.state {
		case readString:
			// Read x.line
			x.refill()
			yylval.pos = x.pos
			x.state++
			if x.line == "" && x.eof {
				x.state = checkEof
				// During interactive input of statements an entirely blank logical
				// line (i.e. one containing not even whitespace or a comment)
				// terminates a multi-line statement.
				if x.interactive && !x.openBrackets() {
					x.queueDedents()
					x.queue(NEWLINE)
					return x.dequeue()
				}
				continue
			}
		case readIndent:
			// Read the initial indent and get rid of it
			trimmed := strings.TrimLeft(x.line, " \t")
			removed := len(x.line) - len(trimmed)
			x.currentIndent = x.line[:removed]
			x.pos.ColOffset += removed
			x.line = trimmed
			x.state++
		case checkEmpty:
			despaced := strings.TrimSpace(x.line) // remove other whitespace other than " \t"
			// Ignore line if just white space or whitespace then comment
			if despaced == "" || despaced[0] == '#' {
				x.state = checkEof
				continue
			}
			x.state++
		case checkIndent:
			x.state++
			// Don't output INDENT or DEDENT if brackets are open
			if x.openBrackets() {
				continue
			}
			// See if indent has changed and issue INDENT / DEDENT
			indent := countIndent(x.currentIndent)
			i := len(x.indentStack) - 1
			indentStackTop := x.indentStack[i]
			if indent == indentStackTop {
				continue
			} else if indent > indentStackTop {
				x.indentStack = append(x.indentStack, indent)
				yylval.pos.ColOffset = 0 // Indents start at 0
				return INDENT
			} else {
				for ; i >= 0; i-- {
					if x.indentStack[i] == indent {
						goto foundIndent
					}
					x.queue(DEDENT)
				}
				x.SyntaxError("Inconsistent indent")
				return eof
			foundIndent:
				x.indentStack = x.indentStack[:i+1]
				return x.dequeue()
			}
		case parseTokens:
			// Skip white space
			trimmed := strings.TrimLeft(x.line, " \t")
			x.pos.ColOffset += len(x.line) - len(trimmed)
			x.line = trimmed

			// Peek next word
			if len(x.line) == 0 {
				x.state = checkEof
				continue
			}

			// Check if newline or comment reached
			if x.line[0] == '\n' || x.line[0] == '#' {
				x.state = checkEof
				// Don't output NEWLINE if brackets are open
				if x.openBrackets() {
					continue
				}
				return NEWLINE
			}

			// Check if continuation character
			if x.line[0] == '\\' && (len(x.line) <= 1 || x.line[1] == '\n') {
				if x.eof {
					x.state = checkEof
					continue
				}
				x.refill()
				x.state = parseTokens
				continue
			}

			// Note start of token for parser
			yylval.pos = x.pos

			// Read a number if available
			token, value := x.readNumber()
			if token != eof {
				if token == eofError {
					return eof
				}
				yylval.obj = value
				return token
			}

			// Read a string if available
			token, value = x.readString()
			if token != eof {
				if token == eofError {
					return eof
				}
				yylval.obj = value
				return token
			}

			// Read a keyword or identifier if available
			token, str := x.readIdentifierOrKeyword()
			if token != eof {
				yylval.str = str
				return token
			}

			// Read an operator if available
			token = x.readOperator()
			if token != eof {
				// implement implicit line joining rules
				switch token {
				case '[':
					x.bracket++
				case ']':
					x.bracket--
				case '(':
					x.parenthesis++
				case ')':
					x.parenthesis--
				case '{':
					x.brace++
				case '}':
					x.brace--
				}
				return token
			}

			// Nothing we recognise found
			x.SyntaxError("invalid syntax")
			return eof
		case checkEof:
			if x.eof {
				x.queueDedents()
				// then return ENDMARKER
				x.state = isEof
				if !x.interactive {
					x.queue(ENDMARKER)
				}
				if x.queueEmpty() {
					continue
				}
				return x.dequeue()
			}
			x.state = readString
		case isEof:
			return eof
		default:
			panic("Bad state")
		}
	}
}

// Can this rune start an identifier?
//
// identifier: `xid_start` `xid_continue`*
// id_start: <all characters in general categories Lu, Ll, Lt, Lm, Lo, Nl, the underscore, and characters with the Other_ID_Start property>
// id_continue: <all characters in `id_start`, plus characters in the categories Mn, Mc, Nd, Pc and others with the Other_ID_Continue property>
// xid_start: <all characters in `id_start` whose NFKC normalization is in "id_start xid_continue*">
// xid_continue: <all characters in `id_continue` whose NFKC normalization is in "id_continue*">
func isIdentifierStart(c rune) bool {
	switch {
	case c >= 'a' && c <= 'z':
		return true
	case c >= 'A' && c <= 'Z':
		return true
	case c == '_':
		return true
	case c < 128:
		return false
	case unicode.In(c, unicode.Lu, unicode.Ll, unicode.Lt, unicode.Lm, unicode.Lo, unicode.Nl):
		return true
	}
	return false
}

// Can this rune continue an identifier?
func isIdentifierChar(c rune) bool {
	switch {
	case c >= 'a' && c <= 'z':
		return true
	case c >= 'A' && c <= 'Z':
		return true
	case c >= '0' && c <= '9':
		return true
	case c == '_':
		return true
	case c < 128:
		return false
	case unicode.In(c, unicode.Lu, unicode.Ll, unicode.Lt, unicode.Lm, unicode.Lo, unicode.Nl, unicode.Mn, unicode.Mc, unicode.Nd, unicode.Pc):
		return true
	}
	return false
}

// Cut i characters off the start of the line
//
// returns the characters cut
func (x *yyLex) cut(i int) (cut string) {
	cut, x.line = x.line[:i], x.line[i:]
	x.pos.ColOffset += i
	return cut
}

// Read an identifier
func (x *yyLex) readIdentifier() string {
	var i int
	var c rune
	for i, c = range x.line {
		if i == 0 {
			if !isIdentifierStart(c) {
				goto found
			}
		} else {
			if !isIdentifierChar(c) {
				goto found
			}
		}
	}
	i = len(x.line)
found:
	return x.cut(i)
}

// Read an identifier or keyword
func (x *yyLex) readIdentifierOrKeyword() (int, string) {
	identifier := x.readIdentifier()
	if identifier == "" {
		return eof, ""
	}
	token, ok := tokens[identifier]
	if ok {
		return token, identifier
	}
	return NAME, identifier
}

// Read operator - returns token or eof for not found
func (x *yyLex) readOperator() int {
	// Look for length 3, 2, 1 operators
	for i := 3; i >= 1; i-- {
		if len(x.line) >= i {
			op := x.line[:i]
			if tok, ok := operators[op]; ok {
				x.cut(i)
				return tok
			}
		}
	}
	return eof
}

const pointFloat = `([0-9]*\.[0-9]+|[0-9]+\.)`

var (
	decimalInteger        = regexp.MustCompile(`^[0-9]+[jJ]?`)
	illegalDecimalInteger = regexp.MustCompile(`^0[0-9]*[1-9][0-9]*$`)
	octalInteger          = regexp.MustCompile(`^0[oO][0-7]+`)
	hexInteger            = regexp.MustCompile(`^0[xX][0-9a-fA-F]+`)
	binaryInteger         = regexp.MustCompile(`^0[bB][01]+`)
	floatNumber           = regexp.MustCompile(`^(([0-9]+|` + pointFloat + `)[eE][+-]?[0-9]+|` + pointFloat + `)[jJ]?`)
)

// numberScan is a cursor over one line of source for scanPythonNumber.
//
// It ports CPython 3.15's Parser/lexer/number.c number scanner so that PEP
// 515 underscore separators are accepted and rejected exactly as CPython
// does, including CPython's SyntaxError text for each invalid literal.
type numberScan struct {
	line          string
	pos           int
	sawUnderscore bool
	errMsg        string
}

// next returns the byte at the cursor and advances it.
//
// It returns 0 at the end of the line, matching the end-of-input sentinel
// CPython's scanner sees; NUL is not valid Python source, so 0 cannot be a
// real input byte here.
func (s *numberScan) next() byte {
	if s.pos >= len(s.line) {
		return 0
	}
	c := s.line[s.pos]
	s.pos++
	if c == '_' {
		s.sawUnderscore = true
	}
	return c
}

// backup puts back a byte returned by next.
//
// The 0 end-of-line sentinel was never consumed, so backing it up is a no-op.
func (s *numberScan) backup(c byte) {
	if c != 0 {
		s.pos--
	}
}

// isPotentialIdentifierChar reports whether c can continue an identifier.
//
// CPython's tokeniser uses the same ASCII test in verify_end_of_number and
// treats non-ASCII bytes as identifier characters.
func isPotentialIdentifierChar(c byte) bool {
	if c == '_' || c >= 128 {
		return true
	}
	return ('0' <= c && c <= '9') || ('a' <= c && c <= 'z') || ('A' <= c && c <= 'Z')
}

// isNumberDigit reports whether c is an ASCII decimal digit.
func isNumberDigit(c byte) bool {
	return '0' <= c && c <= '9'
}

// isHexNumberDigit reports whether c is an ASCII hexadecimal digit.
func isHexNumberDigit(c byte) bool {
	return isNumberDigit(c) || ('a' <= c && c <= 'f') || ('A' <= c && c <= 'F')
}

// lookahead reports whether the text at the cursor matches test and the
// character after it cannot continue an identifier.
//
// It restores the cursor and the underscore flag before returning, like the
// tok_backup calls in CPython's lookahead helper.
func (s *numberScan) lookahead(test string) bool {
	savePos := s.pos
	saveUnderscore := s.sawUnderscore
	matched := true
	for i := 0; i < len(test); i++ {
		if s.next() != test[i] {
			matched = false
			break
		}
	}
	res := false
	if matched {
		res = !isPotentialIdentifierChar(s.next())
	}
	s.pos = savePos
	s.sawUnderscore = saveUnderscore
	return res
}

// verifyEndOfNumber checks the byte after a number and sets errMsg when the
// literal is malformed, following CPython's verify_end_of_number.
//
// It returns true when the character ends the number or starts one of the
// keywords CPython allows directly after a number ("and", "else", "for",
// "if", "in", "is", "not" and "or"). CPython also emits a SyntaxWarning for
// those keyword-adjacent cases; gpython has no warnings module yet, so the
// warning is a recorded deviation and only the boundary is honoured.
func (s *numberScan) verifyEndOfNumber(c byte, kind string) bool {
	keywordFollows := false
	switch c {
	case 'a':
		keywordFollows = s.lookahead("nd")
	case 'e':
		keywordFollows = s.lookahead("lse")
	case 'f':
		keywordFollows = s.lookahead("or")
	case 'i':
		saveUnderscore := s.sawUnderscore
		c2 := s.next()
		if c2 == 'f' || c2 == 'n' || c2 == 's' {
			keywordFollows = true
		}
		s.backup(c2)
		s.sawUnderscore = saveUnderscore
	case 'o':
		keywordFollows = s.lookahead("r")
	case 'n':
		keywordFollows = s.lookahead("ot")
	}
	if keywordFollows {
		return true
	}
	if c < 128 && isPotentialIdentifierChar(c) {
		// CPython backs up the offending character before reporting, so the
		// tokenizer cursor (and the reported offset) is just before it.
		s.backup(c)
		s.errMsg = "invalid " + kind + " literal"
		return false
	}
	return true
}

// decimalTail consumes the rest of a decimal digit run, allowing an
// underscore only between two digits.
//
// The caller passes control after at least one digit has been consumed.
// It returns the terminating byte and false when an illegal underscore sets
// errMsg to CPython's "invalid decimal literal".
func (s *numberScan) decimalTail() (byte, bool) {
	var c byte
	for {
		for {
			c = s.next()
			if !isNumberDigit(c) {
				break
			}
		}
		if c != '_' {
			break
		}
		c = s.next()
		if !isNumberDigit(c) {
			s.backup(c)
			s.errMsg = "invalid decimal literal"
			return c, false
		}
	}
	return c, true
}

// scanPythonNumber scans one numeric literal at the start of line as
// CPython 3.15's number.c does.
//
// It returns the byte offset just past the literal, CPython's SyntaxError
// text when the literal is malformed, and whether the scan read an
// underscore. readNumber uses the underscore flag to keep the pre-PEP 515
// regex path for literals without underscores: those forms must keep the
// existing 3.4 error texts for the grammar golden data (for example "1234d"
// and "01234"), and matching CPython's newer messages for them belongs to
// the parser error-message phase.
//
// Deviations recorded here: CPython emits a SyntaxWarning when a number is
// directly followed by a keyword such as "if" or "and", which is not
// emitted because gpython has no warnings module yet; and the source-range
// fields on the SyntaxError are not set by the lexer.
func scanPythonNumber(line string) (end int, errMsg string, sawUnderscore bool) {
	s := &numberScan{line: line}
	var c, e byte
	var tailOK, nonzero bool
	fail := func(msg string) (int, string, bool) {
		return s.pos, msg, s.sawUnderscore
	}
	success := func() (int, string, bool) {
		s.backup(c)
		return s.pos, "", s.sawUnderscore
	}

	if line[0] == '.' {
		s.next() // consume the dot
		c = s.next()
		goto fraction
	}

	c = s.next() // first digit
	if c == '0' {
		c = s.next()
		if c == 'x' || c == 'X' {
			c = s.next()
			for {
				if c == '_' {
					c = s.next()
				}
				if !isHexNumberDigit(c) {
					s.backup(c)
					return fail("invalid hexadecimal literal")
				}
				for isHexNumberDigit(c) {
					c = s.next()
				}
				if c != '_' {
					break
				}
			}
			if !s.verifyEndOfNumber(c, "hexadecimal") {
				return fail(s.errMsg)
			}
			return success()
		}
		if c == 'o' || c == 'O' {
			c = s.next()
			for {
				if c == '_' {
					c = s.next()
				}
				if c < '0' || c >= '8' {
					if isNumberDigit(c) {
						return fail(fmt.Sprintf("invalid digit '%c' in octal literal", c))
					}
					s.backup(c)
					return fail("invalid octal literal")
				}
				for '0' <= c && c < '8' {
					c = s.next()
				}
				if c != '_' {
					break
				}
			}
			if isNumberDigit(c) {
				return fail(fmt.Sprintf("invalid digit '%c' in octal literal", c))
			}
			if !s.verifyEndOfNumber(c, "octal") {
				return fail(s.errMsg)
			}
			return success()
		}
		if c == 'b' || c == 'B' {
			c = s.next()
			for {
				if c == '_' {
					c = s.next()
				}
				if c != '0' && c != '1' {
					if isNumberDigit(c) {
						return fail(fmt.Sprintf("invalid digit '%c' in binary literal", c))
					}
					s.backup(c)
					return fail("invalid binary literal")
				}
				for c == '0' || c == '1' {
					c = s.next()
				}
				if c != '_' {
					break
				}
			}
			if isNumberDigit(c) {
				return fail(fmt.Sprintf("invalid digit '%c' in binary literal", c))
			}
			if !s.verifyEndOfNumber(c, "binary") {
				return fail(s.errMsg)
			}
			return success()
		}

		// A decimal literal starting with zero: leading zeros are only
		// allowed for zero itself or a float or imaginary literal.
		nonzero = false
		for {
			if c == '_' {
				c = s.next()
				if !isNumberDigit(c) {
					s.backup(c)
					return fail("invalid decimal literal")
				}
			}
			if c != '0' {
				break
			}
			c = s.next()
		}
		if isNumberDigit(c) {
			nonzero = true
			c, tailOK = s.decimalTail()
			if !tailOK {
				return fail(s.errMsg)
			}
		}
		if c == '.' {
			c = s.next()
			goto fraction
		}
		if c == 'e' || c == 'E' {
			goto exponent
		}
		if c == 'j' || c == 'J' {
			goto imaginary
		}
		if nonzero {
			return fail("leading zeros in decimal integer literals are not permitted; use an 0o prefix for octal integers")
		}
		goto finishDecimal
	}

	// A decimal literal whose first digit is not zero.
	c, tailOK = s.decimalTail()
	if !tailOK {
		return fail(s.errMsg)
	}
	if c == '.' {
		c = s.next()
		goto fraction
	}
	if c == 'e' || c == 'E' {
		goto exponent
	}
	if c == 'j' || c == 'J' {
		goto imaginary
	}
	goto finishDecimal

fraction:
	if isNumberDigit(c) {
		c, tailOK = s.decimalTail()
		if !tailOK {
			return fail(s.errMsg)
		}
	}
	if c == 'e' || c == 'E' {
		goto exponent
	}
	if c == 'j' || c == 'J' {
		goto imaginary
	}
	goto finishDecimal

exponent:
	e = c
	c = s.next()
	if c == '+' || c == '-' {
		c = s.next()
		if !isNumberDigit(c) {
			s.backup(c)
			return fail("invalid decimal literal")
		}
	} else if !isNumberDigit(c) {
		s.backup(c)
		if !s.verifyEndOfNumber(e, "decimal") {
			return fail(s.errMsg)
		}
		s.backup(e)
		return s.pos, "", s.sawUnderscore
	}
	c, tailOK = s.decimalTail()
	if !tailOK {
		return fail(s.errMsg)
	}
	if c == 'j' || c == 'J' {
		goto imaginary
	}
	goto finishDecimal

imaginary:
	c = s.next()
	if !s.verifyEndOfNumber(c, "imaginary") {
		return fail(s.errMsg)
	}
	return success()

finishDecimal:
	if !s.verifyEndOfNumber(c, "decimal") {
		return fail(s.errMsg)
	}
	return success()
}

// numberValue converts a numeric literal that scanPythonNumber accepted
// into its Python value.
//
// The scanner has already validated the syntax, so a conversion error is an
// internal invariant rather than user input and panics like the old lexer.
func (x *yyLex) numberValue(lit string) pytypes.Object {
	// Base-prefixed integer literal.
	if len(lit) > 2 && lit[0] == '0' {
		base := 0
		switch lit[1] {
		case 'x', 'X':
			base = 16
		case 'o', 'O':
			base = 8
		case 'b', 'B':
			base = 2
		}
		if base != 0 {
			digits := strings.ReplaceAll(lit[2:], "_", "")
			value, err := pytypes.IntFromString(digits, base)
			if err != nil {
				panic(err)
			}
			return value
		}
	}

	// Imaginary literal: a decimal float with a j/J suffix.
	last := lit[len(lit)-1]
	if last == 'j' || last == 'J' {
		toParse := strings.ReplaceAll(lit[:len(lit)-1], "_", "")
		value, err := pytypes.FloatFromString(toParse)
		if err != nil {
			panic(err)
		}
		return pytypes.Complex(complex(0, value.(pytypes.Float)))
	}

	clean := strings.ReplaceAll(lit, "_", "")
	if strings.ContainsAny(clean, ".eE") {
		value, err := pytypes.FloatFromString(clean)
		if err != nil {
			panic(err)
		}
		return value
	}
	value, err := pytypes.IntFromString(clean, 10)
	if err != nil {
		panic(err)
	}
	return value
}

// shouldReportCPythonNumberError reports whether CPython 3.15's SyntaxError
// text should be attached to a malformed literal that has no underscore.
//
// The grammar golden data was generated from CPython 3.4 and still expects
// "illegal decimal with leading zero" for 01234 and 007 and an
// "unexpected EOF while parsing" parser error for 1234d, so those pre-PEP
// 515 decimal-integer forms keep the legacy text. Every other malformed
// literal (a base prefix, an imaginary suffix, a float or an exponent)
// reports the CPython 3.15 message.
func shouldReportCPythonNumberError(line, errMsg string) bool {
	switch errMsg {
	case "invalid hexadecimal literal", "invalid octal literal",
		"invalid binary literal", "invalid imaginary literal":
		return true
	}
	if strings.HasPrefix(errMsg, "invalid digit ") {
		return true
	}
	if errMsg != "invalid decimal literal" {
		// Both "leading zeros in decimal integer literals..." and any
		// other text stay with the legacy path.
		return false
	}
	// A decimal float, exponent or leading-dot literal has a '.' or an
	// exponent marker before the first delimiter; a bare decimal integer
	// followed by letters (1234d, 1abc) does not.
	for i := 0; i < len(line); i++ {
		c := line[i]
		if c == '.' || c == 'e' || c == 'E' {
			return true
		}
		if !isPotentialIdentifierChar(c) {
			break
		}
	}
	return false
}

// Read one of the many types of python number
//
// Returns eof for couldn't read number or eofError on a bad read.
//
// Literals containing an underscore follow CPython 3.15's PEP 515 scanner
// and its SyntaxError messages. Literals without an underscore keep the
// existing regexp path so the pre-existing lexer unit tests and the 3.4
// grammar golden data do not change; shouldReportCPythonNumberError chooses
// which of their malformed forms still report the CPython 3.15 text.
func (x *yyLex) readNumber() (token int, value pytypes.Object) {
	// Quick check for this being a number
	if len(x.line) == 0 {
		return eof, nil
	}
	r0 := x.line[0]
	startsNumber := '0' <= r0 && r0 <= '9'
	if !startsNumber && len(x.line) > 1 && r0 == '.' {
		r1 := x.line[1]
		startsNumber = '0' <= r1 && r1 <= '9'
	}
	if !startsNumber {
		return eof, nil
	}

	end, errMsg, sawUnderscore := scanPythonNumber(x.line)
	if sawUnderscore {
		if errMsg != "" {
			x.SyntaxError(errMsg)
			return eofError, nil
		}
		lit := x.line[:end]
		value = x.numberValue(lit)
		x.cut(len(lit))
		return NUMBER, value
	}
	// For a malformed literal without an underscore whose legacy path
	// still produces a token (which TestLexerReadNumber asserts), record
	// CPython's error here. The parser and Lex callers still return this
	// message through ErrorReturn; only the token stream is legacy.
	if errMsg != "" && shouldReportCPythonNumberError(x.line, errMsg) {
		x.SyntaxError(errMsg)
	}

	// Legacy path for numeric literals without underscores.
	var s string
	var err error
	if s = octalInteger.FindString(x.line); s != "" {
		value, err = pytypes.IntFromString(s[2:], 8)
		if err != nil {
			panic(err)
		}
	} else if s = hexInteger.FindString(x.line); s != "" {
		value, err = pytypes.IntFromString(s[2:], 16)
		if err != nil {
			panic(err)
		}
	} else if s = binaryInteger.FindString(x.line); s != "" {
		value, err = pytypes.IntFromString(s[2:], 2)
		if err != nil {
			panic(err)
		}
	} else if s = floatNumber.FindString(x.line); s != "" {
		last := s[len(s)-1]
		imaginary := false
		toParse := s
		if last == 'j' || last == 'J' {
			imaginary = true
			toParse = s[:len(s)-1]
		}
		value, err = pytypes.FloatFromString(toParse)
		if err != nil {
			panic(err)
		}
		if imaginary {
			value = pytypes.Complex(complex(0, value.(pytypes.Float)))
		}
	} else if s = decimalInteger.FindString(x.line); s != "" {
		last := s[len(s)-1]
		if last == 'j' || last == 'J' {
			toParse := s[:len(s)-1]
			value, err = pytypes.FloatFromString(toParse)
			if err != nil {
				panic(err)
			}
			value = pytypes.Complex(complex(0, value.(pytypes.Float)))
		} else {
			// Discard numbers with leading 0 except all 0s
			if illegalDecimalInteger.FindString(s) != "" {
				// Keep CPython's error if scanPythonNumber already
				// recorded one for this literal.
				if x.errorString == "" {
					// FIXME where is this error going in the grammar?
					x.SyntaxError("illegal decimal with leading zero")
				}
				return eofError, nil
			}
			value, err = pytypes.IntFromString(s, 10)
			if err != nil {
				panic(err)
			}
		}
	} else {
		panic("Unparsed number")
	}
	x.cut(len(s))
	token = NUMBER
	return
}

// Read one of the many types of python string
//
// # May return eof to skip to next matcher, or eofError indicating there was a problem
//
// f-strings (f'...', F"..." and the fr/rf raw forms, including the
// triple-quoted forms) are scanned by scanFString, which expands the literal
// and replacement-field pieces into queued FSTRING_* tokens and expression
// tokens for the grammar.
func (x *yyLex) readString() (token int, value pytypes.Object) {
	// Quick check for this being a string
	if len(x.line) == 0 {
		return eof, nil
	}
	startPos := x.pos
	r0 := x.line[0]
	r1 := byte(0)
	r2 := byte(0)
	if len(x.line) >= 2 {
		r1 = x.line[1]
		if len(x.line) >= 3 {
			r2 = x.line[2]
		}
	}

	rawString := false  // whether we are parsing a r"" string
	byteString := false // whether we are parsing a b"" string
	fString := false    // whether we are parsing an f"" string
	// u"" strings are just normal strings so we ignore that qualifier

	// Start of string
	if r0 == '\'' || r0 == '"' {
		goto found
	}
	// Or start of f"", fr"", rf"" (checked before the other one-letter
	// prefixes because none of their second characters can collide)
	if (r0 == 'f' || r0 == 'F') && (r1 == '\'' || r1 == '"') {
		fString = true
		x.cut(1)
		goto found
	}
	if (r0 == 'f' || r0 == 'F') && (r1 == 'r' || r1 == 'R') && (r2 == '\'' || r2 == '"') {
		fString = true
		rawString = true
		x.cut(2)
		goto found
	}
	if (r0 == 'r' || r0 == 'R') && (r1 == 'f' || r1 == 'F') && (r2 == '\'' || r2 == '"') {
		fString = true
		rawString = true
		x.cut(2)
		goto found
	}
	// Or start of r"" u"" b""
	if (r0 == 'r' || r0 == 'R') && (r1 == '\'' || r1 == '"') {
		rawString = true
		x.cut(1)
		goto found
	}
	if (r0 == 'b' || r0 == 'B') && (r1 == '\'' || r1 == '"') {
		byteString = true
		x.cut(1)
		goto found
	}
	if (r0 == 'u' || r0 == 'U') && (r1 == '\'' || r1 == '"') {
		x.cut(1)
		goto found
	}
	// Or start of br"" Br"" bR"" BR"" rb"" rB"" Rb"" RB""
	if (r0 == 'r' || r0 == 'R') && (r1 == 'b' || r1 == 'B') && (r2 == '\'' || r2 == '"') {
		rawString = true
		byteString = true
		x.cut(2)
		goto found
	}
	if (r0 == 'b' || r0 == 'B') && (r1 == 'r' || r1 == 'R') && (r2 == '\'' || r2 == '"') {
		rawString = true
		byteString = true
		x.cut(2)
		goto found
	}
	return eof, nil
found:
	multiLineString := false
	stringEnd := ""

	// Use x.rawString and x.byteString flags
	// Parse "x" """"x"""" 'x' '''x'''
	if strings.HasPrefix(x.line, `"""`) {
		stringEnd = `"""`
		x.cut(3)
		multiLineString = true
	} else if strings.HasPrefix(x.line, `'''`) {
		stringEnd = `'''`
		x.cut(3)
		multiLineString = true
	} else if strings.HasPrefix(x.line, `"`) {
		stringEnd = `"`
		x.cut(1)
	} else if strings.HasPrefix(x.line, `'`) {
		stringEnd = `'`
		x.cut(1)
	} else {
		panic("Bad string start")
	}
	if fString {
		return x.scanFString(startPos, stringEnd, multiLineString, rawString)
	}
	buf := new(bytes.Buffer)
	for {
		escape := false
		for i, c := range x.line {
			if escape {
				// Continuation line - remove \ then continue
				if c == '\n' {
					buf.Truncate(buf.Len() - 1)
					goto readMore
				}
				_, _ = buf.WriteRune(c)
				escape = false
			} else {
				if strings.HasPrefix(x.line[i:], stringEnd) {
					x.cut(i + len(stringEnd))
					goto foundEndOfString
				}
				if c == '\\' {
					escape = true
				}
				if !multiLineString && c == '\n' {
					break
				}
				_, _ = buf.WriteRune(c)
			}
		}
		if !multiLineString {
			x.SyntaxErrorf("EOL while scanning string literal")
			return eofError, nil
		}
	readMore:
		if x.eof {
			if multiLineString {
				x.SyntaxErrorf("EOF while scanning triple-quoted string literal")
			} else {
				x.SyntaxErrorf("EOL while scanning string literal")
			}
			return eofError, nil
		}
		x.refill()
	}
foundEndOfString:
	if !rawString {
		var err error
		buf, err = DecodeEscape(buf, byteString)
		if err != nil {
			x.SyntaxErrorf("Decode error: %v", err)
			return eofError, nil
		}
	}
	if byteString {
		return STRING, pytypes.Bytes(buf.Bytes())
	}
	return STRING, pytypes.String(buf.String())
}

// fstringScan holds the state for one f-string being expanded into queued
// tokens by scanFString.
type fstringScan struct {
	x         *yyLex
	quote     string // opening/closing quote text, "..." or """...
	multiLine bool   // triple-quoted f-string
	raw       bool   // fr/rf prefix: literal pieces keep escapes
	startLine int
	toks      []pendingToken
}

// emit appends one token to the f-string's expansion.
func (s *fstringScan) emit(token int, obj pytypes.Object, str string, pos ast.Pos) {
	s.toks = append(s.toks, pendingToken{token: token, obj: obj, str: str, pos: pos})
}

// ensure refills the current line until it has input, returning false at EOF.
func (s *fstringScan) ensure() bool {
	for len(s.x.line) == 0 {
		if s.x.eof {
			return false
		}
		s.x.refill()
	}
	return true
}

// consume removes n bytes from the current line and returns them.
func (s *fstringScan) consume(n int) string {
	return s.x.cut(n)
}

// unterminatedMsg is CPython 3.15's message for an f-string that reaches EOF
// or the end of a single-quoted line before its closing quote.
func (s *fstringScan) unterminatedMsg() string {
	kind := "f-string"
	if s.multiLine {
		kind = "triple-quoted f-string"
	}
	return fmt.Sprintf("unterminated %s literal (detected at line %d)", kind, s.startLine)
}

// flushLiteral decodes and emits the accumulated literal text as one
// FSTRING_MIDDLE token. Escapes are decoded only for non-raw f-strings; a
// trailing odd backslash before a field is kept, matching CPython's handling
// of an invalid escape such as f"\{x}" (the warning is a recorded deviation
// because gpython has no warnings module).
func (s *fstringScan) flushLiteral(lit *bytes.Buffer, pos ast.Pos) bool {
	if lit.Len() == 0 {
		return true
	}
	text := lit.String()
	lit.Reset()
	if s.raw {
		s.emit(FSTRING_MIDDLE, pytypes.String(text), "", pos)
		return true
	}
	buf := new(bytes.Buffer)
	buf.WriteString(text)
	// DecodeEscape reports an error for a trailing backslash. CPython keeps
	// the backslash (with a SyntaxWarning), so double an odd trailing run to
	// decode it as a literal backslash.
	odd := 0
	for i := len(text) - 1; i >= 0 && text[i] == '\\'; i-- {
		odd++
	}
	if odd%2 == 1 {
		buf.WriteByte('\\')
	}
	out, err := DecodeEscape(buf, false)
	if err != nil {
		s.x.SyntaxErrorf("Decode error: %v", err)
		return false
	}
	s.emit(FSTRING_MIDDLE, pytypes.String(out.String()), "", pos)
	return true
}

// appendExprTokens lexes the source text of one replacement-field expression
// with a nested lexer and appends its tokens, hiding the synthetic eval-mode
// framing tokens. Positions are shifted to the line of the field.
func (s *fstringScan) appendExprTokens(src string, basePos ast.Pos) bool {
	sub, err := NewLex(bytes.NewBufferString(src), s.x.filename, pytypes.EvalMode)
	if err != nil {
		s.x.SyntaxErrorf("f-string: %v", err)
		return false
	}
	var val yySymType
	for {
		tok := sub.Lex(&val)
		if tok == eof || tok == eofError {
			break
		}
		switch tok {
		case EVAL_INPUT, NEWLINE, ENDMARKER, INDENT, DEDENT:
			continue
		}
		pos := ast.Pos{
			Lineno: basePos.Lineno + val.pos.Lineno - 1,
			// The first line of the expression starts at basePos's
			// column; later lines keep their own source columns.
			ColOffset: val.pos.ColOffset,
		}
		if val.pos.Lineno == 1 {
			pos.ColOffset += basePos.ColOffset
		}
		s.emit(tok, val.obj, val.str, pos)
	}
	if subErr := sub.ErrorReturn(); subErr != nil {
		msg := "invalid syntax"
		if exc, ok := subErr.(*pytypes.Exception); ok {
			if args, ok := exc.Args.(pytypes.Tuple); ok && len(args) > 0 {
				if m, ok := args[0].(pytypes.String); ok {
					msg = string(m)
				}
			}
		}
		s.x.SyntaxError("f-string: " + msg)
		return false
	}
	return true
}

// scanExprString copies one string literal nested inside a replacement-field
// expression into buf. It knows about the three quote characters and triple
// quotes so braces and colons inside a nested literal do not end the field.
func (s *fstringScan) scanExprString(buf *bytes.Buffer) bool {
	x := s.x
	q := x.line[0]
	delim := string(q)
	if len(x.line) >= 3 && x.line[1] == q && x.line[2] == q {
		delim = strings.Repeat(string(q), 3)
	}
	buf.WriteString(s.consume(len(delim)))
	for {
		if !s.ensure() {
			x.SyntaxError("f-string: expecting '}'")
			return false
		}
		if strings.HasPrefix(x.line, delim) {
			buf.WriteString(s.consume(len(delim)))
			return true
		}
		c := x.line[0]
		if c == '\n' && !s.multiLine && len(delim) == 1 {
			x.SyntaxError("f-string: expecting '}'")
			return false
		}
		buf.WriteByte(c)
		s.consume(1)
		if c == '\\' {
			if !s.ensure() {
				x.SyntaxError("f-string: expecting '}'")
				return false
			}
			buf.WriteByte(x.line[0])
			s.consume(1)
		}
	}
}

// scanFString scans the body of an f-string after its opening quote has been
// consumed. It emits FSTRING_START, FSTRING_MIDDLE, FSTRING_END and the
// expression tokens of each replacement field, mirroring the token shape
// CPython 3.15's tokenizer produces for the basic PEP 498 cases.
//
// Left for phase 29 (PEP 701): the full formalisation of comments and
// backslashes inside expressions, nested f-strings whose own expressions reuse
// quotes, and the five-level nesting guarantee. This scanner already allows
// ordinary nested quotes and nested format-spec fields.
//
// Other recorded deviations from CPython 3.15: a \N{...} escape in a non-raw
// literal is kept literal because DecodeEscape does not decode it yet (the
// braces are still kept out of the field scanner), and no SyntaxWarning is
// emitted for an invalid escape such as \{.
func (x *yyLex) scanFString(startPos ast.Pos, quote string, multiLine, raw bool) (int, pytypes.Object) {
	s := &fstringScan{
		x:         x,
		quote:     quote,
		multiLine: multiLine,
		raw:       raw,
		startLine: startPos.Lineno,
	}
	s.emit(FSTRING_START, nil, "", startPos)
	if !s.scanText() {
		return eofError, nil
	}
	first := s.toks[0]
	x.pending = append(x.pending, s.toks[1:]...)
	return first.token, first.obj
}

// scanText scans the literal text of an f-string until its closing quote,
// expanding replacement fields and doubled-brace escapes.
func (s *fstringScan) scanText() bool {
	x := s.x
	var lit bytes.Buffer
	litPos := x.pos
	for {
		if !s.ensure() {
			x.SyntaxError(s.unterminatedMsg())
			return false
		}
		if strings.HasPrefix(x.line, s.quote) {
			if !s.flushLiteral(&lit, litPos) {
				return false
			}
			pos := x.pos
			s.consume(len(s.quote))
			s.emit(FSTRING_END, nil, "", pos)
			return true
		}
		c := x.line[0]
		if c == '\n' {
			if !s.multiLine {
				x.SyntaxError(s.unterminatedMsg())
				return false
			}
			lit.WriteByte(c)
			s.consume(1)
			continue
		}
		if c == '\\' {
			lit.WriteByte('\\')
			s.consume(1)
			if !s.ensure() {
				x.SyntaxError(s.unterminatedMsg())
				return false
			}
			nc := x.line[0]
			if nc == '\n' {
				// Backslash-newline line continuation: drop both.
				lit.Truncate(lit.Len() - 1)
				s.consume(1)
				continue
			}
			if !s.raw && nc == 'N' && len(x.line) >= 2 && x.line[1] == '{' {
				// \N{NAME} is one escape; keep its braces out of the
				// replacement-field scanner. DecodeEscape does not decode
				// \N yet, so it stays literal (recorded deviation).
				lit.WriteByte('N')
				s.consume(1)
				lit.WriteByte('{')
				s.consume(1)
				for {
					if !s.ensure() {
						x.SyntaxError(s.unterminatedMsg())
						return false
					}
					b := x.line[0]
					lit.WriteByte(b)
					s.consume(1)
					if b == '}' {
						break
					}
				}
				continue
			}
			if nc == '{' || nc == '}' {
				// A backslash never escapes a brace in an f-string; the
				// brace is still a field delimiter.
				continue
			}
			lit.WriteByte(nc)
			s.consume(1)
			continue
		}
		if c == '{' {
			if len(x.line) >= 2 && x.line[1] == '{' {
				lit.WriteByte('{')
				s.consume(2)
				continue
			}
			if !s.flushLiteral(&lit, litPos) {
				return false
			}
			fieldPos := x.pos
			s.consume(1)
			if !s.parseField(fieldPos) {
				return false
			}
			litPos = x.pos
			continue
		}
		if c == '}' {
			if len(x.line) >= 2 && x.line[1] == '}' {
				lit.WriteByte('}')
				s.consume(2)
				continue
			}
			x.SyntaxError("f-string: single '}' is not allowed")
			return false
		}
		lit.WriteByte(c)
		s.consume(1)
	}
}

// parseField scans one replacement field after its '{' has been consumed.
// It emits the field's tokens (with an optional leading FSTRING_MIDDLE for
// the 3.8 debug '=' form), the expression tokens, the conversion token and
// the format-spec tokens ending with the field's '}'.
//
// Deviations from CPython 3.15 recorded here: the text of syntax errors
// raised inside the expression comes from gpython's own parser rather than
// CPython's PEG diagnostic (for example f"{1+}"); a lambda at the top level
// is detected by inspecting the expression text.
//
// PEP 572 (phase 22): a ':' at top level in a field still starts the format
// specification, including the colon of a top-level ':='. That matches the
// CPython 3.15 oracle (measured with python3.15 3.15.3): f"{x := 1}" is legal
// and means x formatted with the specification "= 1", while f"{(x := 1)}" is
// a parenthesized NamedExpr. The nested expression lexer in appendExprTokens
// now recognizes ':=' inside parentheses because the grammar has COLONEQUAL.
//
// The 3.8 debug '=' form is handled here even though phase 20 is named for
// PEP 498: CPython 3.15 supports it, no later phase in the plan names it, and
// the scanner keeps the raw source prefix and applies CPython's default !r
// conversion when there is no format spec or explicit conversion.
func (s *fstringScan) parseField(fieldPos ast.Pos) bool {
	x := s.x
	startIdx := len(s.toks)
	s.emit('{', nil, "", fieldPos)
	exprPos := x.pos
	var expr bytes.Buffer
	depth := 0
	debug := false
	debugLiteral := ""
	delimiter := byte(0)

	for delimiter == 0 {
		if !s.ensure() {
			x.SyntaxError("f-string: expecting '}'")
			return false
		}
		c := x.line[0]
		if c == '\n' && !s.multiLine {
			x.SyntaxError("f-string: expecting '}'")
			return false
		}
		if c == '\'' || c == '"' {
			if !s.scanExprString(&expr) {
				return false
			}
			continue
		}
		if c == '#' {
			for {
				if !s.ensure() {
					break
				}
				b := x.line[0]
				expr.WriteByte(b)
				s.consume(1)
				if b == '\n' {
					break
				}
			}
			continue
		}
		if c == '\\' {
			expr.WriteByte(c)
			s.consume(1)
			if !s.ensure() {
				x.SyntaxError("f-string: expecting '}'")
				return false
			}
			expr.WriteByte(x.line[0])
			s.consume(1)
			continue
		}
		if depth == 0 {
			switch c {
			case '}':
				delimiter = '}'
				continue
			case ':':
				delimiter = ':'
				continue
			case '!':
				if len(x.line) >= 2 && x.line[1] == '=' {
					expr.WriteString(s.consume(2))
					continue
				}
				delimiter = '!'
				continue
			case '=':
				if len(x.line) >= 2 && x.line[1] == '=' {
					expr.WriteString(s.consume(2))
					continue
				}
				prev := byte(0)
				if expr.Len() > 0 {
					b := expr.Bytes()
					prev = b[len(b)-1]
				}
				if strings.ContainsRune("=!<>:+-*/%&|^@", rune(prev)) {
					expr.WriteByte(c)
					s.consume(1)
					continue
				}
				// The 3.8 debug form: keep the raw source text from the
				// opening brace through '=' and any whitespace after it as
				// the literal prefix, and default to !r when there is no
				// format spec or explicit conversion.
				debug = true
				var suffix strings.Builder
				s.consume(1)
				for s.ensure() {
					b := x.line[0]
					if b == ' ' || b == '\t' || b == '\r' || b == '\n' {
						suffix.WriteByte(b)
						s.consume(1)
					} else {
						break
					}
				}
				debugLiteral = expr.String() + "=" + suffix.String()
				continue
			}
		}
		switch c {
		case '(', '[', '{':
			depth++
			expr.WriteByte(c)
			s.consume(1)
		case ')', ']', '}':
			if depth > 0 {
				depth--
			}
			expr.WriteByte(c)
			s.consume(1)
		default:
			expr.WriteByte(c)
			s.consume(1)
		}
	}

	exprText := expr.String()
	trimmed := strings.TrimSpace(exprText)
	if trimmed == "" {
		x.SyntaxErrorf("f-string: valid expression required before '%c'", delimiter)
		return false
	}
	if strings.HasPrefix(trimmed, "lambda") &&
		(len(trimmed) == len("lambda") || !isIdentifierChar(rune(trimmed[len("lambda")]))) {
		x.SyntaxError("f-string: lambda expressions are not allowed without parentheses")
		return false
	}
	if !s.appendExprTokens(exprText, exprPos) {
		return false
	}

	conv := ""
	pos := x.pos
	switch delimiter {
	case '}':
		if debug {
			conv = "r"
		}
		closePos := x.pos
		s.consume(1)
		if conv != "" {
			s.emit(FSTRING_CONVERSION, nil, conv, pos)
		}
		s.emit('}', nil, "", closePos)
	case ':':
		s.consume(1)
		s.emit(':', nil, "", pos)
		if !s.scanSpec() {
			return false
		}
	case '!':
		s.consume(1)
		if !s.ensure() {
			x.SyntaxError("f-string: expecting '}'")
			return false
		}
		ch := x.line[0]
		if ch == '}' || ch == '\n' {
			x.SyntaxError("f-string: missing conversion character")
			return false
		}
		if ch == ' ' || ch == '\t' {
			x.SyntaxError("f-string: conversion type must come right after the exclamation mark")
			return false
		}
		if ch != 's' && ch != 'r' && ch != 'a' {
			x.SyntaxErrorf("f-string: invalid conversion character '%c': expected 's', 'r', or 'a'", ch)
			return false
		}
		conv = string(ch)
		s.consume(1)
		for s.ensure() && (x.line[0] == ' ' || x.line[0] == '\t') {
			s.consume(1)
		}
		if !s.ensure() {
			x.SyntaxError("f-string: expecting '}'")
			return false
		}
		switch x.line[0] {
		case '}':
			closePos := x.pos
			s.consume(1)
			s.emit(FSTRING_CONVERSION, nil, conv, pos)
			s.emit('}', nil, "", closePos)
		case ':':
			colonPos := x.pos
			s.consume(1)
			s.emit(FSTRING_CONVERSION, nil, conv, pos)
			s.emit(':', nil, "", colonPos)
			if !s.scanSpec() {
				return false
			}
		default:
			x.SyntaxError("f-string: expecting ':' or '}'")
			return false
		}
	}

	if debug {
		litToken := pendingToken{
			token: FSTRING_MIDDLE,
			obj:   pytypes.String(debugLiteral),
			pos:   fieldPos,
		}
		s.toks = append(s.toks, pendingToken{})
		copy(s.toks[startIdx+1:], s.toks[startIdx:])
		s.toks[startIdx] = litToken
	}
	return true
}

// scanSpec scans an f-string format specification after its ':' has been
// consumed, ending at and consuming the field's closing '}'. Nested
// replacement fields recurse through parseField; doubled braces produce
// literal braces, matching CPython 3.15's basic nested format specs.
//
// Deviation from CPython 3.15: a malformed nested spec such as f"{x:{{}}"
// reports "f-string: expecting '}'" where CPython reports
// "f-string: expecting '}', or format specs".
func (s *fstringScan) scanSpec() bool {
	x := s.x
	var lit bytes.Buffer
	litPos := x.pos
	for {
		if !s.ensure() {
			x.SyntaxError("f-string: expecting '}'")
			return false
		}
		c := x.line[0]
		if c == '\n' && !s.multiLine {
			x.SyntaxError("f-string: expecting '}'")
			return false
		}
		if c == '}' {
			if len(x.line) >= 2 && x.line[1] == '}' {
				lit.WriteByte('}')
				s.consume(2)
				continue
			}
			if !s.flushLiteral(&lit, litPos) {
				return false
			}
			pos := x.pos
			s.consume(1)
			s.emit('}', nil, "", pos)
			return true
		}
		if c == '{' {
			if len(x.line) >= 2 && x.line[1] == '{' {
				lit.WriteByte('{')
				s.consume(2)
				continue
			}
			if !s.flushLiteral(&lit, litPos) {
				return false
			}
			fieldPos := x.pos
			s.consume(1)
			if !s.parseField(fieldPos) {
				return false
			}
			litPos = x.pos
			continue
		}
		if c == '\\' {
			lit.WriteByte('\\')
			s.consume(1)
			if !s.ensure() {
				x.SyntaxError("f-string: expecting '}'")
				return false
			}
			nc := x.line[0]
			if nc == '\n' {
				lit.Truncate(lit.Len() - 1)
				s.consume(1)
				continue
			}
			if !s.raw && nc == 'N' && len(x.line) >= 2 && x.line[1] == '{' {
				lit.WriteByte('N')
				s.consume(1)
				lit.WriteByte('{')
				s.consume(1)
				for {
					if !s.ensure() {
						x.SyntaxError("f-string: expecting '}'")
						return false
					}
					b := x.line[0]
					lit.WriteByte(b)
					s.consume(1)
					if b == '}' {
						break
					}
				}
				continue
			}
			lit.WriteByte(nc)
			s.consume(1)
			continue
		}
		lit.WriteByte(c)
		s.consume(1)
	}
}

// The parser calls this method on a parse error.
func (x *yyLex) Error(s string) {
	x.error = true
	if yyDebug >= 1 {
		log.Printf("Parse error: %s", s)
		log.Printf("Parse buffer %q", x.line)
		log.Printf("State %#v", x)
	}
}

// The parser calls this method on a parse error.
func (x *yyLex) SyntaxError(s string) {
	x.errorString = s
	x.Error(s)
}

// Call this to write formatted errors
func (x *yyLex) SyntaxErrorf(format string, a ...interface{}) {
	x.SyntaxError(fmt.Sprintf(format, a...))
}

// Returns an python error for the current yyLex
func (x *yyLex) ErrorReturn() error {
	if x.error {
		if x.errorString == "" {
			if x.eof {
				x.errorString = "unexpected EOF while parsing"
			} else {
				x.errorString = "invalid syntax"
			}
		}
		return pytypes.ExceptionNewf(pytypes.SyntaxError, "%s", x.errorString)
	}
	return nil
}

// Set the debug level 0 = off, 4 = max
func SetDebug(level int) {
	yyDebug = level
}

// ParseGoyacc parses a file with the goyacc-generated parser.  It is the
// oracle side of the pegen comparators and is kept beside the production
// pegen dispatcher Parse.
func ParseGoyacc(in io.Reader, filename string, mode pytypes.CompileMode) (mod ast.Mod, err error) {
	lex, err := NewLex(in, filename, mode)
	if err != nil {
		return nil, err
	}
	defer func() {
		if r := recover(); r != nil {
			err = pytypes.MakeSyntaxError(r, filename, lex.pos.Lineno, lex.pos.ColOffset, lex.lastLine)
		}
	}()
	yyParse(lex)
	err = lex.ErrorReturn()
	if err != nil {
		err = pytypes.MakeSyntaxError(err, filename, lex.pos.Lineno, lex.pos.ColOffset, lex.lastLine)
	}
	return lex.mod, err
}

// ParseStringGoyacc parses a string with the goyacc-generated parser.  It is
// the oracle counterpart of ParseString.
func ParseStringGoyacc(in string, mode pytypes.CompileMode) (ast.Ast, error) {
	return ParseGoyacc(bytes.NewBufferString(in), "<string>", mode)
}

// Lex a file only, returning a sequence of tokens
func Lex(in io.Reader, filename string, mode pytypes.CompileMode) (lts LexTokens, err error) {
	lex, err := NewLex(in, filename, mode)
	if err != nil {
		return nil, err
	}
	defer func() {
		if r := recover(); r != nil {
			err = pytypes.MakeSyntaxError(r, filename, lex.pos.Lineno, lex.pos.ColOffset, lex.lastLine)
		}
	}()
	yylval := yySymType{}
	for {
		ret := lex.Lex(&yylval)
		if ret == eof {
			break
		}
		lt := newLexToken(ret, &yylval)
		lts = append(lts, lt)
	}
	err = lex.ErrorReturn()
	if err != nil {
		err = pytypes.MakeSyntaxError(err, filename, lex.pos.Lineno, lex.pos.ColOffset, lex.lastLine)
	}
	return
}

// Lex a string
func LexString(in string, mode pytypes.CompileMode) (lts LexTokens, err error) {
	return Lex(bytes.NewBufferString(in), "<string>", mode)
}
