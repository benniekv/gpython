// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file defines the token types for the hand-written parser.
//
// The goyacc parser has its own token constants in y.go. Those are tied
// to the grammar file and cannot be used here, so the hand-written
// parser has its own set. Every name is prefixed with "tok" so that the
// two sets never collide in this package.
//
// See specs/02-language-upgrade/09-hand-written-parser-plan.md.

// Token is a lexical token type for the hand-written parser.
type Token int

// The token types.
//
// The zero value is ILLEGAL so that a token that was never set is
// detectable.
const (
	// ILLEGAL is an unrecognised token.
	tokIllegal Token = iota
	// EOF is the end of the input.
	tokEOF
	// NEWLINE is a logical line break.
	tokNewline
	// INDENT starts an indented block.
	tokIndent
	// DEDENT ends an indented block.
	tokDedent
	// ENDMARKER is the end of the input, distinct from EOF. It matches
	// the token of the same name in the goyacc grammar.
	tokEndMarker

	// NAME is an identifier.
	tokName
	// NUMBER is a numeric literal.
	tokNumber
	// STRING is a string literal.
	tokString

	// The operators.
	tokAdd            // +
	tokSub            // -
	tokMul            // *
	tokMatMul         // @
	tokDiv            // /
	tokFloorDiv       // //
	tokMod            // %
	tokPow            // **
	tokLShift         // <<
	tokRShift         // >>
	tokBitAnd         // &
	tokBitOr          // |
	tokBitXor         // ^
	tokBitNot         // ~
	tokLt             // <
	tokGt             // >
	tokLe             // <=
	tokGe             // >=
	tokEq             // ==
	tokNe             // !=
	tokAssign         // =
	tokWalrus         // :=
	tokAddAssign      // +=
	tokSubAssign      // -=
	tokMulAssign      // *=
	tokMatMulAssign   // @=
	tokDivAssign      // /=
	tokFloorDivAssign // //=
	tokModAssign      // %=
	tokPowAssign      // **=
	tokLShiftAssign   // <<=
	tokRShiftAssign   // >>=
	tokBitAndAssign   // &=
	tokBitOrAssign    // |=
	tokBitXorAssign   // ^=
	tokArrow          // ->
	tokEllipsis       // ...
	tokColon          // :
	tokComma          // ,
	tokSemi           // ;
	tokDot            // .
	tokLParen         // (
	tokRParen         // )
	tokLBracket       // [
	tokRBracket       // ]
	tokLBrace         // {
	tokRBrace         // }

	// The keywords.
	tokFalse
	tokNone
	tokTrue
	tokAnd
	tokAs
	tokAssert
	tokBreak
	tokClass
	tokContinue
	tokDef
	tokDel
	tokElif
	tokElse
	tokExcept
	tokFinally
	tokFor
	tokFrom
	tokGlobal
	tokIf
	tokImport
	tokIn
	tokIs
	tokLambda
	tokNonlocal
	tokNot
	tokOr
	tokPass
	tokRaise
	tokReturn
	tokTry
	tokWhile
	tokWith
	tokYield

	// The soft keywords. These are only keywords in context, so the
	// scanner emits them as ordinary names and the parser reclassifies
	// them where the context calls for it.
	tokMatch
	tokCase
	tokType
	tokLazy

	// The f-string pieces the pegen grammar consumes, and the single '!'
	// of an f-string conversion (operator tokens do not otherwise include
	// a bare '!').  The goyacc lexer has its own FSTRING_* token IDs.
	tokFstringStart
	tokFstringMiddle
	tokFstringEnd
	// The t-string pieces (PEP 750) the pegen grammar consumes; they are
	// separate token kinds from the f-string ones, as CPython 3.15's
	// TSTRING_START, TSTRING_MIDDLE and TSTRING_END are.
	tokTstringStart
	tokTstringMiddle
	tokTstringEnd
	tokBang
)

// tokenNames maps a token to its source spelling. It is used for error
// messages, so it covers the tokens that can appear where an error is
// reported.
var tokenNames = map[Token]string{
	tokIllegal:        "illegal token",
	tokEOF:            "end of file",
	tokNewline:        "newline",
	tokIndent:         "indent",
	tokDedent:         "dedent",
	tokEndMarker:      "endmarker",
	tokName:           "name",
	tokNumber:         "number",
	tokString:         "string",
	tokAdd:            "+",
	tokSub:            "-",
	tokMul:            "*",
	tokMatMul:         "@",
	tokDiv:            "/",
	tokFloorDiv:       "//",
	tokMod:            "%",
	tokPow:            "**",
	tokLShift:         "<<",
	tokRShift:         ">>",
	tokBitAnd:         "&",
	tokBitOr:          "|",
	tokBitXor:         "^",
	tokBitNot:         "~",
	tokLt:             "<",
	tokGt:             ">",
	tokLe:             "<=",
	tokGe:             ">=",
	tokEq:             "==",
	tokNe:             "!=",
	tokAssign:         "=",
	tokWalrus:         ":=",
	tokAddAssign:      "+=",
	tokSubAssign:      "-=",
	tokMulAssign:      "*=",
	tokMatMulAssign:   "@=",
	tokDivAssign:      "/=",
	tokFloorDivAssign: "//=",
	tokModAssign:      "%=",
	tokPowAssign:      "**=",
	tokLShiftAssign:   "<<=",
	tokRShiftAssign:   ">>=",
	tokBitAndAssign:   "&=",
	tokBitOrAssign:    "|=",
	tokBitXorAssign:   "^=",
	tokArrow:          "->",
	tokEllipsis:       "...",
	tokColon:          ":",
	tokComma:          ",",
	tokSemi:           ";",
	tokDot:            ".",
	tokLParen:         "(",
	tokRParen:         ")",
	tokLBracket:       "[",
	tokRBracket:       "]",
	tokLBrace:         "{",
	tokRBrace:         "}",
	tokFalse:          "False",
	tokNone:           "None",
	tokTrue:           "True",
	tokAnd:            "and",
	tokAs:             "as",
	tokAssert:         "assert",
	tokBreak:          "break",
	tokClass:          "class",
	tokContinue:       "continue",
	tokDef:            "def",
	tokDel:            "del",
	tokElif:           "elif",
	tokElse:           "else",
	tokExcept:         "except",
	tokFinally:        "finally",
	tokFor:            "for",
	tokFrom:           "from",
	tokGlobal:         "global",
	tokIf:             "if",
	tokImport:         "import",
	tokIn:             "in",
	tokIs:             "is",
	tokLambda:         "lambda",
	tokNonlocal:       "nonlocal",
	tokNot:            "not",
	tokOr:             "or",
	tokPass:           "pass",
	tokRaise:          "raise",
	tokReturn:         "return",
	tokTry:            "try",
	tokWhile:          "while",
	tokWith:           "with",
	tokYield:          "yield",
	tokMatch:          "match",
	tokCase:           "case",
	tokType:           "type",
	tokLazy:           "lazy",
	tokFstringStart:   "FSTRING_START",
	tokFstringMiddle:  "FSTRING_MIDDLE",
	tokFstringEnd:     "FSTRING_END",
	tokTstringStart:   "TSTRING_START",
	tokTstringMiddle:  "TSTRING_MIDDLE",
	tokTstringEnd:     "TSTRING_END",
	tokBang:           "!",
}

// String returns the source spelling of the token, for error messages.
func (t Token) String() string {
	if s, ok := tokenNames[t]; ok {
		return s
	}
	return "unknown token"
}

// keywords maps a keyword's source text to its token. The scanner uses
// it to classify an identifier.
var keywords = map[string]Token{
	"False":    tokFalse,
	"None":     tokNone,
	"True":     tokTrue,
	"and":      tokAnd,
	"as":       tokAs,
	"assert":   tokAssert,
	"break":    tokBreak,
	"class":    tokClass,
	"continue": tokContinue,
	"def":      tokDef,
	"del":      tokDel,
	"elif":     tokElif,
	"else":     tokElse,
	"except":   tokExcept,
	"finally":  tokFinally,
	"for":      tokFor,
	"from":     tokFrom,
	"global":   tokGlobal,
	"if":       tokIf,
	"import":   tokImport,
	"in":       tokIn,
	"is":       tokIs,
	"lambda":   tokLambda,
	"nonlocal": tokNonlocal,
	"not":      tokNot,
	"or":       tokOr,
	"pass":     tokPass,
	"raise":    tokRaise,
	"return":   tokReturn,
	"try":      tokTry,
	"while":    tokWhile,
	"with":     tokWith,
	"yield":    tokYield,
}

// softKeywords maps a soft keyword's source text to its token. The
// scanner emits these as ordinary names. The parser reclassifies them
// where the context calls for a keyword, because whether "match" is a
// keyword depends on what follows it, which the scanner cannot know.
var softKeywords = map[string]Token{
	"match": tokMatch,
	"case":  tokCase,
	"type":  tokType,
	"lazy":  tokLazy,
}
