// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The metagrammar parser is generated from metagrammar.gram by the Go pegen
// itself (self-hosting bootstrap, phase 88 of
// specs/02-language-upgrade/10-go-pegen-plan.md).  Parse is the production
// path over the generated parser in metagrammar_gen.go; the hand-written
// parser that drove phase 87 lives on as the comparison oracle in
// meta_oracle_test.go.
//
//go:generate go run ../../cmd/pegen generate -pkg pegen -memo-all -o metagrammar_gen.go ../../Grammar/metagrammar.gram

package pegen

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/go-python/gpython/internal/pegenrt"
)

// Parse scans and parses a .gram grammar into the grammar model.  It is the
// Go counterpart of pegen's build_parser: the metagrammar is parsed by the
// generated parser in metagrammar_gen.go, which replaced the hand-written
// parser in phase 88.  The returned error is a *ParseError with a source
// position for syntax errors, a *GrammarError for a repeated rule name, or
// the error an action reported.
func Parse(src []byte) (*Grammar, error) {
	g, p, ok, err := pegenParseSource(src)
	if err != nil {
		switch e := err.(type) {
		case *ParseError, *GrammarError:
			return nil, e
		case *pegenrt.SyntaxError:
			return nil, &ParseError{Line: e.Line, Col: e.Col, Message: e.Message}
		default:
			return nil, err
		}
	}
	if !ok {
		tok := p.TokenAt(p.Furthest())
		msg := fmt.Sprintf("unexpected %s %q", tok.Kind, tok.Text)
		if tok.Kind == "ENDMARKER" {
			msg = "unexpected end of file"
		}
		return nil, &ParseError{Line: tok.Line, Col: tok.Col, Message: msg}
	}
	return g, nil
}

// scanSource scans the source in src and hands every token, in order and
// ending with ENDMARKER, to emit.  It stops early and returns nil when emit
// returns false.  It is the scanner hook the generated parser's slice path,
// scanner-parser pipeline and batch entry point call.
func scanSource(src []byte, emit func(pegenrt.Token) bool) error {
	sc := NewScanner(src)
	for {
		typ, lit := sc.Scan()
		if err := sc.Err(); err != nil {
			return err
		}
		pos := sc.Position()
		if !emit(pegenrt.Token{Kind: typ.String(), Text: lit, Line: pos.Line, Col: pos.Col}) {
			return nil
		}
		if typ == TokenEndMarker {
			return nil
		}
	}
}

// ParseFile reads and parses the .gram file at path.
func ParseFile(path string) (*Grammar, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return Parse(src)
}

// ruleName is the pair returned by the rulename rule: the rule name, its
// optional type annotation and the position of the name.
type ruleName struct {
	Name string
	Type string
	Loc  Position
}

// dedupeStrings removes repeated strings, preserving their first order, like
// a Python frozenset built from a list.
func dedupeStrings(items []string) []string {
	seen := make(map[string]bool, len(items))
	out := make([]string, 0, len(items))
	for _, item := range items {
		if seen[item] {
			continue
		}
		seen[item] = true
		out = append(out, item)
	}
	return out
}

// decodeStringLiteral decodes a Python string literal token (with its prefix
// and quotes) as ast.literal_eval does for the meta rule.  It supports the
// string prefixes and escapes used by the carried grammars; a \N{...} escape,
// or an f-string or t-string meta value, is reported as an error.
func decodeStringLiteral(lit string) (string, error) {
	quoteIdx := strings.IndexAny(lit, "'\"")
	if quoteIdx < 0 {
		return "", fmt.Errorf("invalid string literal %q", lit)
	}
	prefix := strings.ToLower(lit[:quoteIdx])
	rest := lit[quoteIdx:]
	quote := rest[0]
	qlen := 1
	if len(rest) >= 3 && rest[1] == quote && rest[2] == quote {
		qlen = 3
	}
	if len(rest) < 2*qlen {
		return "", fmt.Errorf("invalid string literal %q", lit)
	}
	body := rest[qlen : len(rest)-qlen]
	if strings.ContainsRune(prefix, 'r') {
		return body, nil
	}
	if strings.ContainsAny(prefix, "ft") {
		return "", fmt.Errorf("unsupported f-string or t-string meta value")
	}
	var b strings.Builder
	for i := 0; i < len(body); {
		c := body[i]
		if c != '\\' {
			b.WriteByte(c)
			i++
			continue
		}
		i++
		if i >= len(body) {
			b.WriteByte('\\')
			break
		}
		esc := body[i]
		i++
		switch esc {
		case '\n':
			// Line continuation.
		case '\r':
			if i < len(body) && body[i] == '\n' {
				i++
			}
		case '\\':
			b.WriteByte('\\')
		case '\'':
			b.WriteByte('\'')
		case '"':
			b.WriteByte('"')
		case 'a':
			b.WriteByte('\a')
		case 'b':
			b.WriteByte('\b')
		case 'f':
			b.WriteByte('\f')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 't':
			b.WriteByte('\t')
		case 'v':
			b.WriteByte('\v')
		case 'x', 'u', 'U':
			n := 2
			if esc == 'u' {
				n = 4
			} else if esc == 'U' {
				n = 8
			}
			if i+n > len(body) {
				return "", fmt.Errorf("truncated \\%c escape", esc)
			}
			v, err := strconv.ParseUint(body[i:i+n], 16, 32)
			if err != nil {
				return "", fmt.Errorf("invalid \\%c escape: %v", esc, err)
			}
			i += n
			b.WriteRune(rune(v))
		case '0', '1', '2', '3', '4', '5', '6', '7':
			v := uint64(esc - '0')
			for k := 0; k < 2 && i < len(body); k++ {
				if body[i] < '0' || body[i] > '7' {
					break
				}
				v = v*8 + uint64(body[i]-'0')
				i++
			}
			b.WriteRune(rune(v))
		case 'N':
			return "", fmt.Errorf("unsupported \\N escape in string literal")
		default:
			// Python keeps the backslash of an unrecognised escape.
			b.WriteByte('\\')
			b.WriteByte(esc)
		}
	}
	return b.String(), nil
}
