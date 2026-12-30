// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoadCarriedTokens checks the parsed carried Grammar/Tokens against the
// measured counts: 69 tokens, ERRORTOKEN at 67, and 48 exact spellings.
func TestLoadCarriedTokens(t *testing.T) {
	data, err := loadTokens(filepath.Join("..", "..", "Grammar", "Tokens"))
	if err != nil {
		t.Fatalf("loadTokens failed: %v", err)
	}
	if len(data.Names) != 69 {
		t.Errorf("len(Names) = %d, want 69", len(data.Names))
	}
	if data.ErrorToken != 67 {
		t.Errorf("ErrorToken = %d, want 67", data.ErrorToken)
	}
	if len(data.Spellings) != 48 {
		t.Errorf("len(Spellings) = %d, want 48", len(data.Spellings))
	}
	if data.Names[0] != "ENDMARKER" || data.Names[68] != "ENCODING" {
		t.Errorf("unexpected boundary token names: %q, %q", data.Names[0], data.Names[68])
	}
	if data.Spellings["("] != 7 || data.Spellings["..."] != 52 {
		t.Errorf("spelling values wrong: '('=%d '...'=%d", data.Spellings["("], data.Spellings["..."])
	}
}

// TestParseTokensSynthetic checks comment stripping, blank lines, spellings
// and the missing-ERRORTOKEN rejection on a small synthetic file.
func TestParseTokensSynthetic(t *testing.T) {
	data, err := parseTokens("# comment\nENDMARKER\nNAME\nLPAR '('\nERRORTOKEN\n", "synthetic")
	if err != nil {
		t.Fatalf("parseTokens failed: %v", err)
	}
	if len(data.Names) != 4 || data.ErrorToken != 3 {
		t.Fatalf("got %d names, ErrorToken %d", len(data.Names), data.ErrorToken)
	}
	if data.Spellings["("] != 2 {
		t.Errorf("spelling '(' = %d, want 2", data.Spellings["("])
	}
	if _, err := parseTokens("ENDMARKER\nNAME\n", "synthetic"); err == nil {
		t.Error("parseTokens accepted a file without ERRORTOKEN")
	}
	if _, err := parseTokens("ENDMARKER\nnot_a_token\nERRORTOKEN\n", "synthetic"); err == nil {
		t.Error("parseTokens accepted an invalid token name")
	}
}

// TestMakePyMatchesCarriedTokenPy checks that regenerating Lib/token.py from
// Grammar/Tokens reproduces the carried file byte-for-byte.
func TestMakePyMatchesCarriedTokenPy(t *testing.T) {
	data, err := loadTokens(filepath.Join("..", "..", "Grammar", "Tokens"))
	if err != nil {
		t.Fatalf("loadTokens failed: %v", err)
	}
	got := makePy(data)
	want, err := os.ReadFile(filepath.Join("..", "..", "Lib", "token.py"))
	if err != nil {
		t.Fatalf("ReadFile(Lib/token.py) failed: %v", err)
	}
	if got != string(want) {
		t.Fatalf("makePy output differs from Lib/token.py\nfirst difference at %s", firstDiff(got, string(want)))
	}
}

// TestMakeGoDeterministicAndFormatted checks that makeGo is deterministic and
// emits gofmt-clean source containing the expected table entries.
func TestMakeGoDeterministicAndFormatted(t *testing.T) {
	data, err := loadTokens(filepath.Join("..", "..", "Grammar", "Tokens"))
	if err != nil {
		t.Fatalf("loadTokens failed: %v", err)
	}
	first, err := makeGo(data, "parser")
	if err != nil {
		t.Fatalf("makeGo failed: %v", err)
	}
	second, err := makeGo(data, "parser")
	if err != nil {
		t.Fatalf("makeGo second call failed: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("makeGo is not deterministic")
	}
	formatted, err := format.Source(first)
	if err != nil {
		t.Fatalf("makeGo output does not parse: %v", err)
	}
	if !bytes.Equal(first, formatted) {
		t.Fatal("makeGo output is not gofmt clean")
	}
	text := string(first)
	for _, want := range []string{
		"package parser",
		"const TokenTableErrorToken = 67",
		"const TokenTableN = 69",
		"const TokenTableNTOffset = 256",
		`TokenTableSpellings = map[string]int{`,
	} {
		if !strings.Contains(text, want) {
			t.Errorf("makeGo output missing %q", want)
		}
	}
}

// firstDiff returns a short description of the first differing byte offset.
func firstDiff(a, b string) string {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		if a[i] != b[i] {
			return "byte " + itoa(i)
		}
	}
	return "length " + itoa(len(a)) + " vs " + itoa(len(b))
}

// itoa formats a small non-negative int without importing strconv in tests.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var digits []byte
	for n > 0 {
		digits = append([]byte{byte('0' + n%10)}, digits...)
		n /= 10
	}
	return string(digits)
}
