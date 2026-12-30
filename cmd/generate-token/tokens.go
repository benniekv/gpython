// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package main implements generate-token, the Go port of CPython's
// Tools/build/generate_token.py. It reads Grammar/Tokens, regenerates or
// checks Lib/token.py, and emits the Go token name and spelling table.
package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"unicode"
)

// ntOffset is CPython's parser non-terminal offset, defined by
// Tools/build/generate_token.py.
const ntOffset = 256

// tokenData is the parsed contents of a Grammar/Tokens file.
type tokenData struct {
	// Names holds the token names in token-id order; index equals the value.
	Names []string
	// ErrorToken is the token id of ERRORTOKEN.
	ErrorToken int
	// Spellings maps each exact token spelling to its token id.
	Spellings map[string]int
}

// loadTokens reads a CPython Grammar/Tokens file.
//
// Every non-blank, non-comment line is a token name optionally followed by a
// single-quoted spelling. Comments start at '#'; token values are assigned in
// file order starting at zero, matching Tools/build/generate_token.py's
// load_tokens.
func loadTokens(path string) (*tokenData, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseTokens(string(src), path)
}

// parseTokens parses the contents of a Grammar/Tokens file named path.
func parseTokens(src, path string) (*tokenData, error) {
	data := &tokenData{
		ErrorToken: -1,
		Spellings:  make(map[string]int),
	}
	for lineno, raw := range strings.Split(src, "\n") {
		line := strings.TrimSpace(raw)
		if i := strings.Index(line, "#"); i >= 0 {
			line = strings.TrimSpace(line[:i])
		}
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) > 2 {
			return nil, fmt.Errorf("%s:%d: expected a token name and optional spelling, got %q", path, lineno+1, line)
		}
		name := fields[0]
		if !isTokenName(name) {
			return nil, fmt.Errorf("%s:%d: invalid token name %q", path, lineno+1, name)
		}
		value := len(data.Names)
		if name == "ERRORTOKEN" {
			data.ErrorToken = value
		}
		if len(fields) == 2 {
			spelling, err := parseSpelling(fields[1])
			if err != nil {
				return nil, fmt.Errorf("%s:%d: invalid token spelling %q: %w", path, lineno+1, fields[1], err)
			}
			data.Spellings[spelling] = value
		}
		data.Names = append(data.Names, name)
	}
	if data.ErrorToken < 0 {
		return nil, fmt.Errorf("%s: no ERRORTOKEN entry", path)
	}
	return data, nil
}

// isTokenName reports whether name is a valid CPython token name: an
// upper-case identifier.
func isTokenName(name string) bool {
	if name == "" {
		return false
	}
	for i, r := range name {
		if i == 0 {
			if r != '_' && !unicode.IsUpper(r) {
				return false
			}
			continue
		}
		if r != '_' && !unicode.IsUpper(r) && !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

// parseSpelling decodes a single-quoted token spelling as Python's eval()
// would for the literals in Grammar/Tokens.
func parseSpelling(lit string) (string, error) {
	if len(lit) < 3 || lit[0] != '\'' || lit[len(lit)-1] != '\'' {
		return "", fmt.Errorf("expected a single-quoted character")
	}
	inner := lit[1 : len(lit)-1]
	if len(inner) == 1 && inner[0] != '\\' {
		return inner, nil
	}
	// Go's unquote handles the same backslash escapes; wrap in double quotes
	// after escaping any double quote in the inner text.
	escaped := strings.ReplaceAll(inner, "\"", "\\\"")
	s, err := strconv.Unquote("\"" + escaped + "\"")
	if err != nil {
		return "", err
	}
	return s, nil
}
