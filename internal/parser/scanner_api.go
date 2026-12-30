// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file is the exported API for the hand-written scanner.
//
// The scanner itself is used by the hand-written parser, which lives in
// this package and can use the unexported token constants. A tool in
// another package cannot, so this file exports the part of the token
// set that a caller needs to interpret a token stream.
//
// See specs/02-language-upgrade/09-hand-written-parser-plan.md.

import (
	"fmt"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// The exported names for the tokens that a caller needs to tell apart.
//
// The tokens that carry a value, or that are spelled the same way in
// every context, are not exported. A caller that wants the source
// spelling of a token uses Token.String, which returns it for every
// token.
const (
	// TokEOF is the end of the input.
	TokEOF = tokEOF
	// TokNewline is a logical line break.
	TokNewline = tokNewline
	// TokIndent starts an indented block.
	TokIndent = tokIndent
	// TokDedent ends an indented block.
	TokDedent = tokDedent
	// TokName is an identifier.
	TokName = tokName
	// TokNumber is a numeric literal.
	TokNumber = tokNumber
	// TokString is a string literal.
	TokString = tokString
	// TokIllegal is an unrecognised token.
	TokIllegal = tokIllegal
)

// ScanTokens scans the source and returns the tokens.
//
// It stops at the end of the input. A scanner that does not terminate
// would make this loop forever, so the loop is bounded by
// maxScanTokens. A source that needs more tokens than that is reported
// as an error.
//
// The tokens are returned in the order the scanner produced them. A
// tool that compares two token streams uses this to get the stream
// from the hand-written scanner.
func ScanTokens(src string, mode pytypes.CompileMode) ([]Token, error) {
	tokens, _, err := ScanTokensWithText(src, mode)
	return tokens, err
}

// ScanTokensWithText scans the source and returns the tokens and the
// source text of each token.
//
// The text of a token is what the token is spelled as in the source.
// It is empty for the tokens that have no source text, such as NEWLINE
// and INDENT.
//
// The text is what a caller compares against another tokenizer. CPython
// calls every operator OP and every keyword NAME, and keeps the source
// text beside the token. gpython names the token after the source text.
// Comparing the text compares the same thing on both sides.
func ScanTokensWithText(src string, mode pytypes.CompileMode) ([]Token, []string, error) {
	s := NewScanner(strings.NewReader(src), "<scan>", mode)
	tokens := make([]Token, 0, 64)
	texts := make([]string, 0, 64)
	for i := 0; i < maxScanTokens; i++ {
		tok, err := s.Scan()
		if err != nil {
			return tokens, texts, err
		}
		tokens = append(tokens, tok)
		texts = append(texts, s.Text())
		if tok == tokEOF {
			return tokens, texts, nil
		}
	}
	return tokens, texts, fmt.Errorf("the scanner did not terminate after %d tokens", maxScanTokens)
}

// maxScanTokens is the largest number of tokens that ScanTokens will
// scan. It bounds the loop so that a scanner that does not terminate
// is reported instead of hanging the caller.
const maxScanTokens = 1000000
