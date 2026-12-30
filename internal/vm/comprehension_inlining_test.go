// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 23 runtime effects of PEP 709 comprehension inlining:
// list/set/dict comprehensions run in the enclosing frame, locals() shows the
// enclosing locals and the iteration variable but no hidden temporaries, the
// iteration variable is restored or stays absent, an exception restores it,
// and a traceback from an error inside the comprehension shows no <listcomp>
// frame.

package vm_test

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestComprehensionInliningRuntime runs a Python program that asserts the
// observable behaviour measured from CPython 3.15.2/3.15.3.
func TestComprehensionInliningRuntime(t *testing.T) {
	src := `
doc = "list, set, dict comprehensions"
assert [x * 2 for x in [1, 2, 3]] == [2, 4, 6]
assert sorted({x for x in [3, 1, 2]}) == [1, 2, 3]
assert {str(x): x + 1 for x in [1, 2]} == {"1": 2, "2": 3}
assert [x for x in range(6) if x % 2 == 0] == [0, 2, 4]
assert [(x, y) for x in [1, 2] for y in [10, 20] if x + y > 11] == [(1, 20), (2, 10), (2, 20)]
assert [k + v for k, v in [("a", "b"), ("c", "d")]] == ["ab", "cd"]

doc = "nested comprehensions"
assert [[c for c in row] for row in [[1, 2], [3]]] == [[1, 2], [3]]
def nested_restore():
    r = "R"
    c = "C"
    v = [[c for c in r] for r in [[1, 2], [3]]]
    return v, r, c
assert nested_restore() == ([[1, 2], [3]], "R", "C")

doc = "outer iterable evaluated once"
calls = []
def it():
    calls.append(1)
    return iter([1, 2, 3])
assert [x for x in it()] == [1, 2, 3]
assert len(calls) == 1

doc = "iteration variable restored and does not leak"
def restore():
    x = 99
    r = [x for x in [1, 2]]
    return r, x
assert restore() == ([1, 2], 99)
def noleak():
    r = [x for x in [1]]
    return "x" in locals(), r
assert noleak() == (False, [1])

doc = "locals inside function comprehension"
def locals_probe(lst):
    y = 10
    return [locals().copy() for x in lst]
r = locals_probe([1])
assert len(r) == 1
assert r[0]["lst"] == [1]
assert r[0]["y"] == 10
assert r[0]["x"] == 1
assert len(r[0]) == 3

doc = "outer closure used inside comprehension"
def outer_closure():
    y = 10
    return [(lambda: y + x)() for x in [1, 2]]
assert outer_closure() == [11, 12]

doc = "exception restores enclosing local"
def exc_restore():
    x = "outer"
    try:
        [1 // y for y in [0]]
    except ZeroDivisionError:
        pass
    return x
assert exc_restore() == "outer"

doc = "exception discards partial comprehension result"
def disc():
    x = 5
    try:
        r = [1 // y for y in [1, 0, 2]]
    except ZeroDivisionError:
        r = "caught"
    return x, r
assert disc() == (5, "caught")

doc = "class comprehension sees globals not class locals"
z = 30
class D:
    y = [x + z for x in [1, 2]]
assert D.y == [31, 32]
class_err = False
try:
    class E:
        q = 5
        y = [x + q for x in [1]]
except NameError:
    class_err = True
assert class_err
`
	if _, err := runWalrusSource(t, src); err != nil {
		t.Fatalf("comprehension runtime program failed: %v", err)
	}
}

// tracebackNames extracts the Code.Name of each frame in err's traceback, from
// outermost to innermost.
func tracebackNames(t *testing.T, err error) []string {
	t.Helper()
	var tb *pytypes.Traceback
	switch e := err.(type) {
	case pytypes.ExceptionInfo:
		tb = e.Traceback
	case *pytypes.ExceptionInfo:
		tb = e.Traceback
	default:
		t.Fatalf("error is %T, want pytypes.ExceptionInfo: %v", err, err)
	}
	var names []string
	for ; tb != nil; tb = tb.Next {
		if tb.Frame == nil || tb.Frame.Code == nil {
			t.Fatalf("traceback entry lacks frame/code: %#v", tb)
		}
		names = append(names, tb.Frame.Code.Name)
	}
	return names
}

// TestComprehensionInliningTracebackNoFrame checks that an error raised inside
// a list comprehension produces traceback frames for the module, the caller
// and the failing function, with no <listcomp> frame (CPython 3.15.2's frame
// list is ['<module>', 'caller', 'boom']).
func TestComprehensionInliningTracebackNoFrame(t *testing.T) {
	_, err := runWalrusSource(t, `
def boom(x):
    raise ValueError(x)
def caller():
    return [boom(x) for x in [1]]
caller()
`)
	if err == nil {
		t.Fatal("caller() succeeded, want ValueError")
	}
	names := tracebackNames(t, err)
	want := []string{"<module>", "caller", "boom"}
	if len(names) != len(want) {
		t.Fatalf("traceback names = %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Errorf("traceback names = %v, want %v", names, want)
			break
		}
		if names[i] == "<listcomp>" {
			t.Errorf("traceback contains a <listcomp> frame: %v", names)
		}
	}

	// An error directly in a comprehension at module scope has only the module
	// frame, not a <listcomp> frame.
	_, err = runWalrusSource(t, "r = [1 // x for x in [0]]\n")
	if err == nil {
		t.Fatal("module comprehension division succeeded, want ZeroDivisionError")
	}
	names = tracebackNames(t, err)
	if len(names) != 1 || names[0] != "<module>" {
		t.Errorf("module comprehension traceback names = %v, want [<module>]", names)
	}
}
