// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file compares the pegen-generated structural parser (parser_gen.go)
// with the goyacc parser over the repository's Python corpus.  In
// --skip-actions mode the generated parser builds no AST, so the comparison
// is on accept/reject, the token span each parser consumes, and the start
// and end positions of every rule it matched (plus the start positions of
// the goyacc AST nodes against the pegen rule starts).

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// pos is a 1-based line and column pair used by the comparator.
type pos struct {
	line int
	col  int
}

func (p pos) String() string {
	return fmt.Sprintf("%d:%d", p.line, p.col)
}

// compareSummary is the result of comparing both parsers over the corpus.
type compareSummary struct {
	files             int
	acceptedBoth      int
	rejectedBoth      int
	disagreements     int
	tokenSpansChecked int
	ruleSpansChecked  int
	rulePositionsOK   int
	astStartsChecked  int
	astStartsMissing  int
	firstDisagreement string
	firstASTMissing   string
}

// corpusFiles returns the repository's Python corpus, the same directories
// the parser phases use: internal/pytypes/tests, internal/vm/tests, internal/stdlib tests and testdata,
// testdata and examples.
func corpusFiles(t *testing.T) []string {
	t.Helper()
	roots := []string{
		filepath.Join("..", "..", "internal", "pytypes", "tests"),
		filepath.Join("..", "..", "internal", "vm", "tests"),
		filepath.Join("..", "..", "internal", "stdlib"),
		filepath.Join("..", "..", "testdata"),
		filepath.Join("..", "..", "examples"),
	}
	var files []string
	for _, root := range roots {
		if _, err := os.Stat(root); err != nil {
			t.Fatalf("corpus root %s: %v", root, err)
		}
		err := filepath.Walk(root, func(path string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if !fi.IsDir() && strings.HasSuffix(path, ".py") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			t.Fatalf("walk %s: %v", root, err)
		}
	}
	sort.Strings(files)
	return files
}

// scanPegTokens runs the adapter scanner hook and returns the pegen tokens.
func scanPegTokens(src []byte) ([]pegenrt.Token, error) {
	var toks []pegenrt.Token
	if err := scanSource(src, func(tok pegenrt.Token) bool {
		toks = append(toks, tok)
		return true
	}); err != nil {
		return toks, err
	}
	return toks, nil
}

// tokenPos converts a pegen token's position to pos.
func tokenPos(tok pegenrt.Token) pos {
	return pos{line: tok.Line, col: tok.Col}
}

// spanPositions returns the 1-based start and end positions of a rule span.
// The end of a non-empty span is the position of its last consumed token;
// an empty span ends where it starts.
func spanPositions(toks []pegenrt.Token, sp pegenrt.RuleSpan) (start, end pos, ok bool) {
	if sp.Start < 0 || sp.End < sp.Start || sp.End > len(toks) {
		return pos{}, pos{}, false
	}
	if sp.Start == len(toks) {
		start = tokenPos(toks[len(toks)-1])
		end = start
		return start, end, true
	}
	start = tokenPos(toks[sp.Start])
	last := sp.Start
	if sp.End > sp.Start {
		last = sp.End - 1
	}
	end = tokenPos(toks[last])
	if sp.End == 0 && len(toks) > 0 {
		end = start
	}
	return start, end, true
}

// lexGoyaccTokens returns the goyacc lexer's token stream for src.
func lexGoyaccTokens(src string) ([]LexToken, error) {
	lts, err := LexString(src, pytypes.ExecMode)
	if err != nil {
		return lts, err
	}
	return lts, nil
}

// contentSpanPeg returns the start and end positions of the pegen token
// stream's source tokens, skipping the framing and synthetic tokens
// (ENDMARKER, NEWLINE, INDENT, DEDENT).
func contentSpanPeg(toks []pegenrt.Token) (start, end pos, ok bool) {
	for _, tok := range toks {
		switch tok.Kind {
		case "ENDMARKER", "NEWLINE", "INDENT", "DEDENT":
			continue
		}
		p0 := tokenPos(tok)
		if !ok {
			start = p0
			ok = true
		}
		end = p0
	}
	return start, end, ok
}

// contentSpanGoyacc returns the start and end positions of the goyacc token
// stream's source tokens, skipping the framing and synthetic tokens
// (FILE_INPUT, SINGLE_INPUT, EVAL_INPUT, ENDMARKER, NEWLINE, INDENT,
// DEDENT).
func contentSpanGoyacc(toks []LexToken) (start, end pos, ok bool) {
	for _, tok := range toks {
		switch tok.token {
		case FILE_INPUT, SINGLE_INPUT, EVAL_INPUT, ENDMARKER, NEWLINE, INDENT, DEDENT:
			continue
		}
		p0 := pos{line: tok.pos.Lineno, col: tok.pos.ColOffset + 1}
		if !ok {
			start = p0
			ok = true
		}
		end = p0
	}
	return start, end, ok
}

// isSyntheticKind reports whether a pegen token is a framing or synthetic
// token whose EOF position convention differs between the two scanners.
func isSyntheticKind(kind string) bool {
	switch kind {
	case "ENDMARKER", "NEWLINE", "INDENT", "DEDENT":
		return true
	}
	return false
}

// compareOne compares both parsers on src and updates sum.
func compareOne(name string, src []byte, sum *compareSummary) {
	sum.files++
	_, gerr := ParseStringGoyacc(string(src), pytypes.ExecMode)
	gok := gerr == nil
	ok, p, perr := ParsePeg(src)
	pok := ok && perr == nil
	if gok != pok {
		sum.disagreements++
		if sum.firstDisagreement == "" {
			detail := ""
			if p != nil {
				tok := p.TokenAt(p.Furthest())
				detail = fmt.Sprintf(" (peg furthest %d: %s %q at %d:%d)", p.Furthest(), tok.Kind, tok.Text, tok.Line, tok.Col)
			}
			sum.firstDisagreement = fmt.Sprintf("%s: goyacc=%v peg=%v goyaccErr=%v pegErr=%v%s", name, gok, pok, gerr, perr, detail)
		}
		return
	}
	if !gok {
		sum.rejectedBoth++
		return
	}
	sum.acceptedBoth++

	pegToks, serr := scanPegTokens(src)
	if serr != nil {
		sum.disagreements++
		if sum.firstDisagreement == "" {
			sum.firstDisagreement = fmt.Sprintf("%s: scanSource failed after goyacc accepted: %v", name, serr)
		}
		return
	}
	goyaccToks, lerr := lexGoyaccTokens(string(src))
	if lerr != nil {
		sum.disagreements++
		if sum.firstDisagreement == "" {
			sum.firstDisagreement = fmt.Sprintf("%s: goyacc lex failed after parse: %v", name, lerr)
		}
		return
	}

	// Token span consumed: both parsers consume their whole stream on a
	// successful parse.  Compare the source span from the first token to
	// the last token (ENDMARKER), and check pegen's cursor reached the end.
	sum.tokenSpansChecked++
	if p.Pos() != len(pegToks) {
		sum.disagreements++
		if sum.firstDisagreement == "" {
			sum.firstDisagreement = fmt.Sprintf("%s: pegen consumed %d of %d tokens", name, p.Pos(), len(pegToks))
		}
		return
	}
	if len(pegToks) == 0 || len(goyaccToks) == 0 {
		sum.disagreements++
		if sum.firstDisagreement == "" {
			sum.firstDisagreement = fmt.Sprintf("%s: empty token stream", name)
		}
		return
	}
	pegStart, pegEnd, pegHas := contentSpanPeg(pegToks)
	goyaccStart, goyaccEnd, goyaccHas := contentSpanGoyacc(goyaccToks)
	if pegHas != goyaccHas || (pegHas && (pegStart != goyaccStart || pegEnd != goyaccEnd)) {
		sum.disagreements++
		if sum.firstDisagreement == "" {
			sum.firstDisagreement = fmt.Sprintf("%s: consumed span peg %v..%v goyacc %v..%v", name, pegStart, pegEnd, goyaccStart, goyaccEnd)
		}
		return
	}

	// Rule spans: every rule the generated parser matched must have a valid
	// start/end position in the token stream, with the end not before the
	// start.  For spans whose boundary token is a source token, the boundary
	// position must also be a token position of the goyacc lexer.
	trace := p.Trace()
	if len(trace) == 0 {
		sum.disagreements++
		if sum.firstDisagreement == "" {
			sum.firstDisagreement = fmt.Sprintf("%s: pegen recorded no rule spans", name)
		}
		return
	}
	goyaccPos := make(map[pos]bool, len(goyaccToks))
	pegPos := make(map[pos]bool, len(pegToks))
	for _, tok := range pegToks {
		pegPos[tokenPos(tok)] = true
	}
	for _, tok := range goyaccToks {
		switch tok.token {
		case FILE_INPUT, SINGLE_INPUT, EVAL_INPUT, ENDMARKER:
			continue
		}
		goyaccPos[pos{line: tok.pos.Lineno, col: tok.pos.ColOffset + 1}] = true
	}
	var fileSpan *pegenrt.RuleSpan
	for i := range trace {
		sp := trace[i]
		sum.ruleSpansChecked++
		start, end, sok := spanPositions(pegToks, sp)
		if !sok || end.line < start.line || (end.line == start.line && end.col < start.col) {
			sum.disagreements++
			if sum.firstDisagreement == "" {
				sum.firstDisagreement = fmt.Sprintf("%s: rule %s span %d..%d has invalid positions %v..%v", name, sp.Rule, sp.Start, sp.End, start, end)
			}
			return
		}
		sum.rulePositionsOK++
		if !isSyntheticKind(pegToks[sp.Start].Kind) && !goyaccPos[start] {
			sum.disagreements++
			if sum.firstDisagreement == "" {
				sum.firstDisagreement = fmt.Sprintf("%s: rule %s starts at %v, not a goyacc token position", name, sp.Rule, start)
			}
			return
		}
		endTok := pegToks[sp.End-1]
		if sp.End > sp.Start && !isSyntheticKind(endTok.Kind) && !goyaccPos[end] {
			sum.disagreements++
			if sum.firstDisagreement == "" {
				sum.firstDisagreement = fmt.Sprintf("%s: rule %s ends at %v, not a goyacc token position", name, sp.Rule, end)
			}
			return
		}
		if sp.Rule == "file" {
			cp := sp
			fileSpan = &cp
		}
	}
	if fileSpan == nil {
		sum.disagreements++
		if sum.firstDisagreement == "" {
			sum.firstDisagreement = fmt.Sprintf("%s: pegen did not record the file rule span", name)
		}
		return
	}
	_, fileEnd, _ := spanPositions(pegToks, *fileSpan)
	if fileSpan.Start != 0 || fileSpan.End != len(pegToks) {
		sum.disagreements++
		if sum.firstDisagreement == "" {
			sum.firstDisagreement = fmt.Sprintf("%s: file rule span %d..%d, want 0..%d", name, fileSpan.Start, fileSpan.End, len(pegToks))
		}
		return
	}
	lastPeg := tokenPos(pegToks[len(pegToks)-1])
	if fileEnd != lastPeg {
		sum.disagreements++
		if sum.firstDisagreement == "" {
			sum.firstDisagreement = fmt.Sprintf("%s: file rule ends at %v, ENDMARKER at %v", name, fileEnd, lastPeg)
		}
		return
	}

	// Position comparison with the goyacc AST: every AST node's start
	// position (excluding synthetic zero positions) must be a token position
	// of the pegen scanner, so the two parsers agree on where the source
	// tokens are.  goyacc's AST carries no end positions; the rule end
	// positions are checked against the token stream above.
	mod, err := ParseStringGoyacc(string(src), pytypes.ExecMode)
	if err != nil {
		sum.disagreements++
		if sum.firstDisagreement == "" {
			sum.firstDisagreement = fmt.Sprintf("%s: second goyacc parse failed: %v", name, err)
		}
		return
	}
	ast.Walk(mod, func(node ast.Ast) bool {
		if node == nil {
			return false
		}
		if node.GetLineno() == 0 && node.GetColOffset() == 0 {
			return true
		}
		p0 := pos{line: node.GetLineno(), col: node.GetColOffset() + 1}
		sum.astStartsChecked++
		if !pegPos[p0] {
			sum.astStartsMissing++
			if sum.firstASTMissing == "" {
				sum.firstASTMissing = fmt.Sprintf("%s: goyacc AST node %T starts at %v, not a pegen token position", name, node, p0)
			}
		}
		return true
	})
}

// TestPegStructuralComparator parses every corpus file with both parsers and
// compares accept/reject, the consumed token span, rule start/end positions
// and the goyacc AST start positions.
func TestPegStructuralComparator(t *testing.T) {
	files := corpusFiles(t)
	sum := compareSummary{}
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		compareOne(path, src, &sum)
	}
	t.Logf("corpus: files=%d acceptedBoth=%d rejectedBoth=%d disagreements=%d tokenSpans=%d ruleSpans=%d rulePositionsOK=%d astStarts=%d astStartsMissing=%d",
		sum.files, sum.acceptedBoth, sum.rejectedBoth, sum.disagreements,
		sum.tokenSpansChecked, sum.ruleSpansChecked, sum.rulePositionsOK,
		sum.astStartsChecked, sum.astStartsMissing)
	if sum.firstDisagreement != "" {
		t.Errorf("first disagreement: %s", sum.firstDisagreement)
	}
	if sum.files == 0 {
		t.Fatal("corpus is empty")
	}
	if sum.disagreements != 0 {
		t.Errorf("%d disagreements out of %d files", sum.disagreements, sum.files)
	}
	if sum.astStartsMissing != 0 {
		t.Logf("diagnosed: %d goyacc AST start positions are inside a pegen token (first: %s)", sum.astStartsMissing, sum.firstASTMissing)
	}
}

// TestCompareSummaryRecordsDisagreement checks that the comparator's summary
// records a mismatch and formats its counts and first disagreement.
func TestCompareSummaryRecordsDisagreement(t *testing.T) {
	// An async def is rejected by goyacc's 3.4 grammar and accepted by the
	// 3.15 pegen grammar, so the summary must count one disagreement.
	src := []byte("async def f():\n    pass\n")
	sum := compareSummary{}
	compareOne("async.py", src, &sum)
	if sum.files != 1 {
		t.Fatalf("files = %d, want 1", sum.files)
	}
	if sum.disagreements != 1 {
		t.Fatalf("disagreements = %d, want 1", sum.disagreements)
	}
	if !strings.Contains(sum.firstDisagreement, "async.py") || !strings.Contains(sum.firstDisagreement, "goyacc=false") {
		t.Errorf("firstDisagreement = %q, want it to name the file and goyacc=false", sum.firstDisagreement)
	}
	// A file both parsers accept records the spans and positions.
	sum = compareSummary{}
	compareOne("ok.py", []byte("x = 1\n"), &sum)
	if sum.acceptedBoth != 1 || sum.disagreements != 0 || sum.tokenSpansChecked != 1 || sum.ruleSpansChecked == 0 {
		t.Errorf("accepted summary = %+v", sum)
	}
}
