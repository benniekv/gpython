// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pegenrt

import (
	"errors"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// tok is a helper building a token stream that ends with ENDMARKER.
func toks(pairs ...string) []Token {
	out := make([]Token, 0, len(pairs)/2+1)
	line := 1
	for i := 0; i+1 < len(pairs); i += 2 {
		out = append(out, Token{Kind: pairs[i], Text: pairs[i+1], Line: line, Col: i + 1})
		line++
	}
	out = append(out, Token{Kind: "ENDMARKER", Line: line, Col: 1})
	return out
}

// TestMarkReset checks that Reset restores the cursor to a Mark, which is
// the primitive every alternative's backtracking is built on.
func TestMarkReset(t *testing.T) {
	p := New(toks("NAME", "a", "OP", "+", "NAME", "b"))
	mark := p.Mark()
	if mark != 0 {
		t.Fatalf("Mark = %d, want 0", mark)
	}
	if tok, ok := p.ExpectKind("NAME"); !ok || tok.Text != "a" {
		t.Fatalf("ExpectKind(NAME) = %v, %v; want a", tok, ok)
	}
	if p.Pos() != 1 {
		t.Fatalf("Pos = %d, want 1", p.Pos())
	}
	p.Reset(mark)
	if p.Pos() != 0 {
		t.Fatalf("Pos after Reset = %d, want 0", p.Pos())
	}
	if tok, ok := p.ExpectKind("NAME"); !ok || tok.Text != "a" {
		t.Fatalf("re-read after Reset = %v, %v; want a", tok, ok)
	}
}

// TestExpectMatchers checks the token matchers for kinds, literals,
// keywords and soft keywords, including their failure positions.
func TestExpectMatchers(t *testing.T) {
	p := New(toks("NAME", "if", "OP", "(", "STRING", "'x'", "NEWLINE", ""))
	if _, ok := p.ExpectLiteral("("); ok {
		t.Fatal("ExpectLiteral matched the wrong token")
	}
	if p.Furthest() != 0 {
		t.Errorf("Furthest after failed literal = %d, want 0", p.Furthest())
	}
	if p.Pos() != 0 {
		t.Error("failed ExpectLiteral moved the cursor")
	}
	if tok, ok := p.ExpectKeyword("if"); !ok || tok.Text != "if" {
		t.Fatalf("ExpectKeyword(if) = %v, %v", tok, ok)
	}
	if _, ok := p.ExpectKind("NAME"); ok {
		t.Error("ExpectKind(NAME) matched an OP token")
	}
	if tok, ok := p.ExpectLiteral("("); !ok || tok.Text != "(" {
		t.Fatalf("ExpectLiteral(() = %v, %v", tok, ok)
	}
	if tok, ok := p.ExpectKind("STRING"); !ok || tok.Text != "'x'" {
		t.Fatalf("ExpectKind(STRING) = %v, %v", tok, ok)
	}
	if _, ok := p.ExpectKind("NEWLINE"); !ok {
		t.Fatal("ExpectKind(NEWLINE) failed")
	}
	if _, ok := p.ExpectKind("ENDMARKER"); !ok {
		t.Fatal("ExpectKind(ENDMARKER) failed")
	}
	if _, ok := p.ExpectKind("ENDMARKER"); ok {
		t.Fatal("ExpectKind(ENDMARKER) matched past the end")
	}
	// A soft keyword is a NAME token with the keyword text.
	q := New(toks("NAME", "match", "NAME", "other"))
	if _, ok := q.ExpectSoftKeyword("case"); ok {
		t.Fatal("ExpectSoftKeyword(case) matched match")
	}
	if tok, ok := q.ExpectSoftKeyword("match"); !ok || tok.Text != "match" {
		t.Fatalf("ExpectSoftKeyword(match) = %v, %v", tok, ok)
	}
	set := map[string]struct{}{"case": {}, "match": {}}
	if _, ok := q.ExpectSoftKeywordSet(set); ok {
		t.Fatal("ExpectSoftKeywordSet matched a non-keyword NAME")
	}
	r := New(toks("NAME", "case"))
	if tok, ok := r.ExpectSoftKeywordSet(set); !ok || tok.Text != "case" {
		t.Fatalf("ExpectSoftKeywordSet(case) = %v, %v", tok, ok)
	}
	if _, ok := r.ExpectSoftKeywordSet(set); ok {
		t.Fatal("ExpectSoftKeywordSet matched past the end")
	}
	op := New(toks("OP", "match"))
	if _, ok := op.ExpectSoftKeywordSet(set); ok {
		t.Fatal("ExpectSoftKeywordSet matched an OP token")
	}
}

// TestOrderedChoice checks that a first alternative failing after consuming
// tokens leaves the parser at its mark for the next alternative.
func TestOrderedChoice(t *testing.T) {
	p := New(toks("NAME", "a", "OP", "=", "NUMBER", "1"))
	mark := p.Mark()
	// First alternative: NAME ':' NUMBER.
	if _, ok := p.ExpectKind("NAME"); ok {
		if _, ok := p.ExpectLiteral(":"); !ok {
			p.Reset(mark)
		}
	}
	if p.Pos() != 0 {
		t.Fatalf("Pos after first alternative = %d, want 0", p.Pos())
	}
	// Second alternative: NAME '=' NUMBER.
	if _, ok := p.ExpectKind("NAME"); !ok {
		t.Fatal("second alternative: NAME failed")
	}
	if _, ok := p.ExpectLiteral("="); !ok {
		t.Fatal("second alternative: = failed")
	}
	if tok, ok := p.ExpectKind("NUMBER"); !ok || tok.Text != "1" {
		t.Fatalf("second alternative: NUMBER = %v, %v", tok, ok)
	}
}

// TestLookahead checks the positive and negative lookahead helpers restore
// the cursor.
func TestLookahead(t *testing.T) {
	p := New(toks("NAME", "a", "OP", "="))
	ok := p.PositiveLookahead(func() bool {
		_, ok := p.ExpectKind("NAME")
		return ok
	})
	if !ok {
		t.Error("PositiveLookahead = false, want true")
	}
	if p.Pos() != 0 {
		t.Errorf("Pos after PositiveLookahead = %d, want 0", p.Pos())
	}
	ok = p.NegativeLookahead(func() bool {
		_, ok := p.ExpectKind("NAME")
		return ok
	})
	if ok {
		t.Error("NegativeLookahead = true, want false")
	}
	if p.Pos() != 0 {
		t.Errorf("Pos after NegativeLookahead = %d, want 0", p.Pos())
	}
	ok = p.NegativeLookahead(func() bool {
		_, ok := p.ExpectLiteral("=")
		return ok
	})
	if !ok {
		t.Error("NegativeLookahead of a non-matching literal = false, want true")
	}
}

// TestMemoCaching checks that a stored result is returned with its end
// cursor, that the cursor is not moved by the lookup, that failures are
// cached too and that entries are keyed by rule and position.
func TestMemoCaching(t *testing.T) {
	p := New(toks("NAME", "a", "NAME", "b"))
	if _, _, _, hit := p.MemoLookup(1, 0); hit {
		t.Fatal("empty memo table reported a hit")
	}
	p.MemoStore(1, 0, "value", true, 2)
	before := p.Pos()
	value, ok, end, hit := p.MemoLookup(1, 0)
	if !hit || !ok || value != "value" || end != 2 {
		t.Fatalf("MemoLookup = %v, %v, %d, %v; want value, true, 2, true", value, ok, end, hit)
	}
	if p.Pos() != before {
		t.Errorf("MemoLookup moved the cursor from %d to %d", before, p.Pos())
	}
	if _, _, _, hit := p.MemoLookup(2, 0); hit {
		t.Error("MemoLookup for another rule reported a hit")
	}
	if _, _, _, hit := p.MemoLookup(1, 1); hit {
		t.Error("MemoLookup at another position reported a hit")
	}
	p.MemoStore(1, 1, nil, false, 1)
	_, ok, end, hit = p.MemoLookup(1, 1)
	if !hit || ok || end != 1 {
		t.Fatalf("cached failure = ok %v, end %d, hit %v; want false, 1, true", ok, end, hit)
	}
}

// TestCut checks the cut flag: Trigger sets it, Reset clears it and a fresh
// Cut starts untriggered.
func TestCut(t *testing.T) {
	var c Cut
	if c.Triggered() {
		t.Fatal("fresh Cut is triggered")
	}
	c.Trigger()
	if !c.Triggered() {
		t.Fatal("Trigger did not set the cut")
	}
	c.Reset()
	if c.Triggered() {
		t.Fatal("Reset did not clear the cut")
	}
}

// TestErrorAccounting checks that Failed matches the furthest token a match
// failed at, that SetError keeps the first error and that Failed reports it.
func TestErrorAccounting(t *testing.T) {
	p := New(toks("NAME", "a", "OP", "+"))
	if p.Furthest() != 0 {
		t.Fatalf("initial Furthest = %d, want 0", p.Furthest())
	}
	if _, ok := p.ExpectKind("NAME"); !ok {
		t.Fatal("NAME failed")
	}
	if _, ok := p.ExpectLiteral("="); ok {
		t.Fatal("= matched +")
	}
	if p.Furthest() != 1 {
		t.Fatalf("Furthest = %d, want 1", p.Furthest())
	}
	if p.Failed() {
		t.Fatal("Failed is true after a plain mismatch")
	}
	if _, ok := p.ExpectLiteral("+"); !ok {
		t.Fatal("+ failed")
	}
	if p.Furthest() != 1 {
		t.Fatalf("Furthest after later success = %d, want 1", p.Furthest())
	}
	first := errors.New("first")
	p.SetError(first)
	p.SetError(errors.New("second"))
	if !p.Failed() {
		t.Fatal("Failed is false after SetError")
	}
	if p.Err() != first {
		t.Fatalf("Err = %v, want the first error", p.Err())
	}
}

// TestForcedError checks that ForcedError records a syntax error at the
// current token and sets the error indicator.
func TestForcedError(t *testing.T) {
	p := New(toks("NAME", "a"))
	p.ExpectKind("NAME")
	p.ForcedError("'x'")
	se, ok := p.Err().(*SyntaxError)
	if !ok {
		t.Fatalf("Err type %T, want *SyntaxError", p.Err())
	}
	if !strings.Contains(se.Error(), "expected 'x'") {
		t.Fatalf("Error() = %q", se.Error())
	}
	if !p.Failed() {
		t.Fatal("Failed is false after ForcedError")
	}
}

// TestTokenAtAndPeekBounds checks the token accessors at and past the end.
func TestTokenAtAndPeekBounds(t *testing.T) {
	p := New(toks("NAME", "a"))
	if p.TokenAt(-1).Text != "a" {
		t.Errorf("TokenAt(-1) = %v", p.TokenAt(-1))
	}
	if p.TokenAt(99).Kind != "ENDMARKER" {
		t.Errorf("TokenAt(99) = %v, want ENDMARKER", p.TokenAt(99))
	}
	p.Reset(5)
	if p.Peek().Kind != "ENDMARKER" {
		t.Errorf("Peek past the end = %v, want ENDMARKER", p.Peek())
	}
	empty := New(nil)
	if empty.Peek().Kind != "ENDMARKER" || empty.TokenAt(0).Kind != "ENDMARKER" {
		t.Error("empty parser did not report ENDMARKER")
	}
}

// TestStreamReadsLazily checks that a stream parser reads tokens from its
// channel on demand, keeps them for Reset, and that Cancel stops a producer
// without leaking its goroutine.
func TestStreamReadsLazily(t *testing.T) {
	base := goroutineBaseline()
	src := toks("NAME", "a", "OP", "+", "NAME", "b")
	ch := make(chan []Token)
	done := make(chan struct{})
	finished := make(chan struct{})
	produced := make(chan int, 1)
	go func() {
		defer close(finished)
		defer close(ch)
		n := 0
		for _, tok := range src {
			select {
			case ch <- []Token{tok}:
				n++
			case <-done:
				produced <- n
				return
			}
		}
		produced <- n
	}()
	p := NewStream(ch, done)
	if len(p.toks) != 0 {
		t.Fatalf("stream parser pre-read %d tokens", len(p.toks))
	}
	if _, ok := p.ExpectKind("NAME"); !ok {
		t.Fatal("first token failed")
	}
	mark := p.Mark()
	if _, ok := p.ExpectLiteral("+"); !ok {
		t.Fatal("second match failed")
	}
	p.Reset(mark)
	if tok, ok := p.ExpectLiteral("+"); !ok || tok.Text != "+" {
		t.Fatalf("re-read from history = %v, %v", tok, ok)
	}
	// Stop early: Cancel must let the producer exit and the history must
	// still serve the tokens already read.
	p.Cancel()
	p.Cancel()
	<-finished
	if got := <-produced; got >= len(src) {
		t.Errorf("producer sent %d tokens, want fewer than %d after early Cancel", got, len(src))
	}
	if tok := p.TokenAt(1); tok.Text != "+" {
		t.Errorf("history after Cancel lost a token: %v", tok)
	}
	if base > 0 {
		waitGoroutines(t, base)
	}
}

// TestStreamErrorCancelsProducer checks that SetError closes the done channel
// so a blocked producer goroutine exits.
func TestStreamErrorCancelsProducer(t *testing.T) {
	base := goroutineBaseline()
	src := toks("NAME", "a", "NAME", "b", "NAME", "c")
	ch := make(chan []Token)
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		defer close(ch)
		for _, tok := range src {
			select {
			case ch <- []Token{tok}:
			case <-done:
				return
			}
		}
	}()
	p := NewStream(ch, done)
	if _, ok := p.ExpectKind("NAME"); !ok {
		t.Fatal("first token failed")
	}
	p.SetError(errors.New("stop"))
	select {
	case <-finished:
	case <-done:
	}
	<-finished
	if !p.Failed() {
		t.Fatal("Failed is false after SetError")
	}
	if base > 0 {
		waitGoroutines(t, base)
	}
}

// goroutineBaseline returns the current goroutine count, or 0 when the
// runtime does not expose it.
func goroutineBaseline() int {
	return goroutineCount()
}

// waitGoroutines spins briefly until the goroutine count returns to want,
// so a leaked producer goroutine fails the test instead of passing silently.
func waitGoroutines(t *testing.T, want int) {
	t.Helper()
	for i := 0; i < 1000; i++ {
		if goroutineCount() <= want {
			return
		}
		sleepBrief()
	}
	t.Fatalf("goroutines = %d, want at most %d", goroutineCount(), want)
}

// goroutineCount returns runtime.NumGoroutine, the count the leak checks
// compare against a baseline.
func goroutineCount() int {
	return runtime.NumGoroutine()
}

// sleepBrief sleeps a millisecond between goroutine-count polls.
func sleepBrief() {
	time.Sleep(time.Millisecond)
}

// TestCanSpeculateAndClone checks the speculation helpers: a slice parser can
// speculate, a stream parser cannot, a clone is independent in cursor, memo
// and error state, Adopt takes the winner over and RaiseFurthest only raises.
func TestCanSpeculateAndClone(t *testing.T) {
	p := New(toks("NAME", "a", "NAME", "b"))
	if !p.CanSpeculate() {
		t.Error("slice parser reports CanSpeculate false")
	}
	streamCh := make(chan []Token)
	sp := NewStream(streamCh, make(chan struct{}))
	if sp.CanSpeculate() {
		t.Error("stream parser reports CanSpeculate true")
	}
	p.MemoStore(1, 0, "base", true, 1)
	p.RaiseFurthest(1)
	var cancel int32
	q := p.Clone(&cancel)
	if !q.CanSpeculate() {
		t.Error("clone of a slice parser cannot speculate")
	}
	if _, ok := q.ExpectKind("NAME"); !ok {
		t.Fatal("clone could not read the shared tokens")
	}
	q.MemoStore(1, 0, "clone", true, 2)
	if p.Pos() != 0 {
		t.Errorf("clone changed the parent cursor to %d", p.Pos())
	}
	if v, _, _, _ := p.MemoLookup(1, 0); v != "base" {
		t.Errorf("clone changed the parent memo to %v", v)
	}
	if q.Cancelled() {
		t.Error("fresh clone reports Cancelled")
	}
	atomic.StoreInt32(&cancel, 1)
	if !q.Cancelled() {
		t.Error("clone does not see the shared cancel flag")
	}
	if p.Cancelled() {
		t.Error("parent without a cancel flag reports Cancelled")
	}
	// Adopt takes the clone's cursor and memo and raises the furthest.
	p.Adopt(q, 3)
	if p.Pos() != 1 {
		t.Errorf("cursor after Adopt = %d, want 1 (the clone's)", p.Pos())
	}
	if v, _, end, _ := p.MemoLookup(1, 0); v != "clone" || end != 2 {
		t.Errorf("memo after Adopt = %v, %d; want clone, 2", v, end)
	}
	if p.Furthest() != 3 {
		t.Errorf("furthest after Adopt = %d, want 3", p.Furthest())
	}
	p.Adopt(q, 0)
	if p.Furthest() != 3 {
		t.Errorf("Adopt lowered the furthest to %d", p.Furthest())
	}
	p.RaiseFurthest(1)
	if p.Furthest() != 3 {
		t.Errorf("RaiseFurthest lowered the furthest to %d", p.Furthest())
	}
}

// TestCloneWithoutMemo checks the nil-memo clone path and that an error set
// on a clone does not reach the parent.
func TestCloneWithoutMemo(t *testing.T) {
	p := New(toks("NAME", "a"))
	var cancel int32
	q := p.Clone(&cancel)
	if _, _, _, hit := q.MemoLookup(1, 0); hit {
		t.Error("clone of a parser without memo reported a hit")
	}
	q.SetError(errors.New("boom"))
	if !q.Failed() {
		t.Error("clone does not report its own error")
	}
	if p.Failed() {
		t.Error("clone error leaked into the parent")
	}
}
