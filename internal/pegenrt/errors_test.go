// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegenrt

// This file tests the error machinery of errors.go: token ranges, the error
// token fill selection, node-end and alternative-end ranges, the error-pass
// reset, bracket levels and the CPython byte-to-character offset conversion.

import (
	"testing"
)

// TestTokenRange checks the start/end positions of each token kind, including
// the no-end convention of INDENT and DEDENT, NEWLINE's one-byte width and
// the ENDMARKER line CPython reports.
func TestTokenRange(t *testing.T) {
	p := New(nil)
	p.SetSource([]byte("x = 1\n"))
	start, end, hasEnd := p.TokenRange(Token{Kind: "NAME", Text: "abc", Line: 2, Col: 5})
	if start != (Position{2, 4}) || end != (Position{2, 7}) || !hasEnd {
		t.Errorf("NAME range = %+v..%+v hasEnd=%v", start, end, hasEnd)
	}
	start, end, hasEnd = p.TokenRange(Token{Kind: "STRING", Text: "\"\"\"a\nb\"\"\"", Line: 3, Col: 2})
	if start != (Position{3, 1}) || end != (Position{4, 4}) || !hasEnd {
		t.Errorf("multiline STRING range = %+v..%+v hasEnd=%v", start, end, hasEnd)
	}
	start, end, hasEnd = p.TokenRange(Token{Kind: "NEWLINE", Line: 1, Col: 6})
	if start != (Position{1, 5}) || end != (Position{1, 6}) || !hasEnd {
		t.Errorf("NEWLINE range = %+v..%+v hasEnd=%v", start, end, hasEnd)
	}
	start, _, hasEnd = p.TokenRange(Token{Kind: "INDENT", Line: 1, Col: 1})
	if start != (Position{1, 0}) || hasEnd {
		t.Errorf("INDENT range = %+v hasEnd=%v, want no end", start, hasEnd)
	}
	start, end, hasEnd = p.TokenRange(Token{Kind: "ENDMARKER", Line: 1, Col: 6})
	if start != (Position{2, 0}) || end != (Position{2, 0}) || !hasEnd {
		t.Errorf("ENDMARKER range = %+v..%+v hasEnd=%v, want 2:0..2:0", start, end, hasEnd)
	}
}

// TestEndmarkerErrorPosition checks the tokenizer-cursor location CPython
// uses for an ENDMARKER error: the last physical line's byte length,
// including its newline.
func TestEndmarkerErrorPosition(t *testing.T) {
	p := New(nil)
	p.SetSource([]byte("if x:\n#comment\n"))
	pos := p.EndmarkerErrorPosition(Token{Kind: "ENDMARKER", Line: 2, Col: 9})
	if pos != (Position{2, 9}) {
		t.Errorf("EndmarkerErrorPosition = %+v, want 2:9", pos)
	}
	q := New(nil)
	q.SetSource([]byte("if x:\n\n"))
	pos = q.EndmarkerErrorPosition(Token{Kind: "ENDMARKER", Line: 2, Col: 1})
	if pos != (Position{2, 1}) {
		t.Errorf("EndmarkerErrorPosition blank line = %+v, want 2:1", pos)
	}
}

// TestFinalizeOffsets checks the byte-to-character conversion CPython applies
// to SyntaxError offsets, including a non-ASCII line and the NUL character it
// counts at one past the line end.
func TestFinalizeOffsets(t *testing.T) {
	// ASCII: normal offsets pass through; end == len(line)+1 reads the NUL
	// as one character, matching CPython's "if x\n" end_offset 6.
	e := &SyntaxError{Line: 1, Col: 5, EndLine: 1, EndCol: 6, Message: "m"}
	e.Finalize([]byte("if x\n"))
	if e.Col != 5 || e.EndCol != 6 {
		t.Errorf("ASCII finalize = %d..%d, want 5..6", e.Col, e.EndCol)
	}
	e.Finalize([]byte("if x\n")) // idempotent
	if e.Col != 5 || e.EndCol != 6 {
		t.Errorf("second finalize changed offsets: %d..%d", e.Col, e.EndCol)
	}
	// Unicode: byte column 3 on "é = x" is character column 2.
	u := &SyntaxError{Line: 1, Col: 3, EndLine: 1, EndCol: 4, Message: "m"}
	u.Finalize([]byte("é = x\n"))
	if u.Col != 2 || u.EndCol != 3 {
		t.Errorf("unicode finalize = %d..%d, want 2..3", u.Col, u.EndCol)
	}
	// Zero and -1 end offsets are kept unchanged.
	z := &SyntaxError{Line: 1, Col: 1, EndLine: 1, EndCol: 0}
	z.Finalize([]byte("x\n"))
	if z.EndCol != 0 {
		t.Errorf("end 0 = %d, want 0", z.EndCol)
	}
	n := &SyntaxError{Line: 1, Col: 1, EndLine: 1, EndCol: -1}
	n.Finalize([]byte("x\n"))
	if n.EndCol != -1 {
		t.Errorf("end -1 = %d, want -1", n.EndCol)
	}
}

// TestErrorTokenFill checks the fill/last-token selection of
// _PyPegen_raise_error and the CURRENT_POS end position.
func TestErrorTokenFill(t *testing.T) {
	p := New([]Token{
		{Kind: "NAME", Text: "a", Line: 1, Col: 1},
		{Kind: "OP", Text: "=", Line: 1, Col: 3},
		{Kind: "NUMBER", Text: "1", Line: 1, Col: 5},
	})
	if _, ok := p.ErrorToken(false); ok {
		t.Fatal("ErrorToken(false) ok before any token was read")
	}
	if _, ok := p.ExpectKind("NAME"); !ok {
		t.Fatal("ExpectKind(NAME) failed")
	}
	tok, ok := p.ErrorToken(false)
	if !ok || tok.Text != "a" {
		t.Fatalf("ErrorToken(false) = %v %v, want a", tok, ok)
	}
	if _, ok := p.ExpectLiteral("+"); ok {
		t.Fatal("ExpectLiteral(+) matched =")
	}
	tok, ok = p.ErrorToken(false)
	if !ok || tok.Text != "=" {
		t.Fatalf("ErrorToken(false) after failed match = %v %v, want =", tok, ok)
	}
	tok, _ = p.ErrorToken(true)
	if tok.Text != "=" {
		t.Fatalf("ErrorToken(true) = %v, want current token =", tok)
	}
	end, ok := p.CurrentEnd()
	if !ok || end != (Position{1, 3}) {
		t.Fatalf("CurrentEnd = %+v %v, want 1:3", end, ok)
	}
}

// TestNodeEndAndAltTokenEnd checks the node-end table and the alternative
// end position used by error ranges.
func TestNodeEndAndAltTokenEnd(t *testing.T) {
	p := New([]Token{
		{Kind: "NAME", Text: "x", Line: 1, Col: 1},
		{Kind: "OP", Text: "+", Line: 1, Col: 3},
		{Kind: "NUMBER", Text: "12", Line: 1, Col: 5},
	})
	p.SetAltSpan(0, 3)
	end, ok := p.AltTokenEnd()
	if !ok || end != (Position{1, 6}) {
		t.Errorf("AltTokenEnd = %+v %v, want 1:6", end, ok)
	}
	node := &struct{ name string }{"n"}
	p.NoteNodeEnd(node, Position{2, 3})
	p.NoteNodeEnd(node, Position{9, 9})
	got, ok := p.NodeEnd(node)
	if !ok || got != (Position{2, 3}) {
		t.Errorf("NodeEnd = %+v %v, want first value 2:3", got, ok)
	}
	if _, ok := p.NodeEnd(&struct{ name string }{"other"}); ok {
		t.Error("NodeEnd found an unrecorded node")
	}
}

// TestTokenLevel checks the bracket nesting level of tokens.
func TestTokenLevel(t *testing.T) {
	p := New([]Token{
		{Kind: "NAME", Text: "f"},
		{Kind: "OP", Text: "("},
		{Kind: "NAME", Text: "a"},
		{Kind: "OP", Text: "["},
		{Kind: "OP", Text: "]"},
		{Kind: "OP", Text: ")"},
	})
	want := []int{0, 1, 1, 2, 1, 0}
	for i, w := range want {
		if got := p.TokenLevel(i); got != w {
			t.Errorf("TokenLevel(%d) = %d, want %d", i, got, w)
		}
	}
	if got := p.TokenLevel(99); got != 0 {
		t.Errorf("TokenLevel past end = %d, want 0", got)
	}
}

// TestResetForErrorPass checks that the error pass re-enables invalid rules,
// rewinds the cursor and clears the memo and node-end tables while keeping
// the filled tokens.
func TestResetForErrorPass(t *testing.T) {
	p := New([]Token{{Kind: "NAME", Text: "a"}, {Kind: "ENDMARKER"}})
	p.SetSource([]byte("a"))
	p.ExpectKind("NAME")
	p.MemoStore(1, 0, "v", true, 1)
	node := &struct{ name string }{"n"}
	p.NoteNodeEnd(node, Position{1, 1})
	if p.InvalidRules() {
		t.Fatal("InvalidRules true on a fresh parser")
	}
	p.ResetForErrorPass()
	if !p.InvalidRules() {
		t.Error("InvalidRules false after ResetForErrorPass")
	}
	if p.Pos() != 0 {
		t.Errorf("Pos = %d after reset, want 0", p.Pos())
	}
	if _, _, _, hit := p.MemoLookup(1, 0); hit {
		t.Error("memo entry survived ResetForErrorPass")
	}
	if _, ok := p.NodeEnd(node); ok {
		t.Error("node end survived ResetForErrorPass")
	}
	if p.Fill() != 1 {
		t.Errorf("Fill = %d after reset, want 1 (filled tokens kept)", p.Fill())
	}
	if len(p.SourceLine(1)) == 0 {
		t.Error("source was cleared by ResetForErrorPass")
	}
}
