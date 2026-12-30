// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 37 runtime behaviour measured from CPython 3.15.2 and
// 3.15.3: parenthesised context managers enter and exit every item in order,
// bracketless except and except* match the same exception tuples as their
// parenthesised forms, and PEP 798's starred list, set, generator and dict
// comprehensions flatten or merge their values with CPython's error texts.

package vm_test

import (
	"fmt"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// smallGrammarModuleCounter gives each runSmallGrammarSource module a unique
// name.
var smallGrammarModuleCounter int

// runSmallGrammarSource compiles and executes src in a fresh module and
// returns the module globals and the run error.
func runSmallGrammarSource(t *testing.T, src string) (pytypes.StringDict, error) {
	t.Helper()
	code, err := compile.Compile(src, "<smallgrammar>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile small grammar program failed: %v", err)
	}
	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	smallGrammarModuleCounter++
	name := fmt.Sprintf("small_grammar_vm_mod_%d", smallGrammarModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: name, FileDesc: "<smallgrammar>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	_, err = ctx.RunCode(code, mod.Globals, mod.Globals, nil)
	return mod.Globals, err
}

// TestSmallGrammarWindowsAndExcept758Runtime runs a Python program that asserts
// the parenthesised with and bracketless except runtime results.
func TestSmallGrammarWindowsAndExcept758Runtime(t *testing.T) {
	_, err := runSmallGrammarSource(t, `
log = []

class CM:
    def __init__(self, name):
        self.name = name
    def __enter__(self):
        log.append("enter " + self.name)
        return self.name
    def __exit__(self, *args):
        log.append("exit " + self.name)
        return False

with (CM("a"), CM("b")):
    log.append("body")
assert log == ["enter a", "enter b", "body", "exit b", "exit a"]
log.clear()

with (CM("a") as x, CM("b") as y,):
    log.append(x + y)
assert log == ["enter a", "enter b", "ab", "exit b", "exit a"]
assert x == "a" and y == "b"
log.clear()

with (
    CM("a") as x,
    CM("b") as y,
):
    log.append(x + y)
assert log == ["enter a", "enter b", "ab", "exit b", "exit a"]
log.clear()

with (CM("single")):
    log.append("one")
assert log == ["enter single", "one", "exit single"]

def caught_bracketless():
    try:
        raise KeyError("k")
    except ValueError, KeyError:
        return "caught"
    return "missed"

def caught_trailing():
    try:
        raise KeyError("k")
    except ValueError, KeyError,:
        return "caught"
    return "missed"

def caught_star_bracketless():
    out = []
    try:
        raise ExceptionGroup("g", [ValueError("v"), KeyError("k"), TypeError("t")])
    except* ValueError, KeyError:
        out.append("vk")
    except* TypeError:
        out.append("t")
    return out

assert caught_bracketless() == "caught"
assert caught_trailing() == "caught"
assert caught_star_bracketless() == ["vk", "t"]
`)
	if err != nil {
		t.Fatalf("with/except runtime program failed: %v", err)
	}
}

// TestPep798Runtime runs a Python program that asserts the PEP 798 flattening
// results, evaluation order, target restoration, closure behaviour and the
// measured CPython 3.15.2 error texts.
func TestPep798Runtime(t *testing.T) {
	_, err := runSmallGrammarSource(t, `
vals = [[1, 2], [3], [], [4, 5, 6]]
dicts = [{"a": 1}, {"b": 2, "c": 3}, {}]

assert [*L for L in vals] == [1, 2, 3, 4, 5, 6]
assert [*L for L in vals if L] == [1, 2, 3, 4, 5, 6]
assert sorted({*L for L in vals}) == [1, 2, 3, 4, 5, 6]
assert list((*L for L in vals)) == [1, 2, 3, 4, 5, 6]
assert {**d for d in dicts} == {"a": 1, "b": 2, "c": 3}
assert {**d for d in dicts if d} == {"a": 1, "b": 2, "c": 3}
assert [*L for L in vals for x in L] == [1, 2, 1, 2, 3, 4, 5, 6, 4, 5, 6, 4, 5, 6]
assert list((*a for a in [[1, 2], [], [3]] for x in a)) == [1, 2, 1, 2, 3]
assert [*x for x in []] == []
assert {*x for x in []} == set()
assert list((*x for x in [])) == []
assert {**x for x in []} == {}
assert {**x for x in [{"a": 1, "b": 2}, {"a": 3}]} == {"a": 3, "b": 2}
assert [*(L or []) for L in [[], None]] == []

def restore():
    x = 9
    r = [*x for x in [[1], [2]]]
    g = list((*x for x in [[1], [2]]))
    return r, g, x

assert restore() == ([1, 2], [1, 2], 9)

def nested_restore():
    r = "R"
    c = "C"
    v = [[*c for c in r] for r in ["ab", "cd"]]
    return v, r, c

assert nested_restore() == ([["a", "b"], ["c", "d"]], "R", "C")

def closure():
    y = 10
    a = [*(lambda: [y + x])() for x in [1, 2]]
    b = list((*(lambda: [y + x])() for x in [1, 2]))
    return a, b

assert closure() == ([11, 12], [11, 12])

def walrus():
    return [*y for x in [[1]] if (y := x)]

assert walrus() == [1]

class Map:
    def keys(self):
        return ["a", "b"]
    def __getitem__(self, key):
        return key.upper()

assert {**m for m in [Map()]} == {"a": "A", "b": "B"}

def err(fn):
    try:
        fn()
    except Exception as e:
        return type(e).__name__ + ":" + str(e)
    return "no error"

def list_noniter():
    return [*x for x in [1]]

def set_noniter():
    return {*x for x in [1]}

def gen_noniter():
    return list((*x for x in [1]))

def dict_noniter():
    return {**x for x in [1]}

assert err(list_noniter) == "TypeError:Value after * must be an iterable, not int"
assert err(set_noniter) == "TypeError:'int' object is not iterable"
assert err(gen_noniter) == "TypeError:'int' object is not iterable"
assert err(dict_noniter) == "TypeError:'int' object is not a mapping"
`)
	if err != nil {
		t.Fatalf("PEP 798 runtime program failed: %v", err)
	}
}
