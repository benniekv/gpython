// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Runtime tests for phase 25 pattern matching on the gpython VM: all pattern
// kinds, guards, nesting, class patterns (__match_args__ and keyword
// attributes), mapping rest, or patterns, capture and wildcard, literal
// singletons, scoping and closure captures, hidden temporaries, subject
// evaluation once, evaluation order, and the runtime class-pattern errors.
// The expected behaviour was measured from CPython 3.15.2/3.15.3.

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

// matchModuleCounter gives each runMatchSource module a unique name.
var matchModuleCounter int

// runMatchSource compiles and executes src in a fresh module.
func runMatchSource(t *testing.T, src string) error {
	t.Helper()
	code, err := compile.Compile(src, "<match>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	opts := python.DefaultContextOpts()
	ctx := python.NewContext(opts)
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	matchModuleCounter++
	name := fmt.Sprintf("match_vm_mod_%d", matchModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: name, FileDesc: "<match>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	_, err = ctx.RunCode(code, mod.Globals, mod.Globals, nil)
	return err
}

// TestMatchRuntimeProgram runs one Python program asserting the phase 25
// runtime behaviour.
func TestMatchRuntimeProgram(t *testing.T) {
	err := runMatchSource(t, `
def run_seq(s):
    match s:
        case []:
            return "empty"
        case [x]:
            return ("one", x)
        case [x, y]:
            return ("two", x, y)
        case [x, *rest, y]:
            return ("star", x, rest, y)
    return "no"
assert run_seq([]) == "empty"
assert run_seq([5]) == ("one", 5)
assert run_seq([1, 2]) == ("two", 1, 2)
assert run_seq([1, 2, 3, 4]) == ("star", 1, [2, 3], 4)
assert run_seq("ab") == "no"
assert run_seq((1, 2)) == ("two", 1, 2)
assert run_seq(range(2)) == ("two", 0, 1)

def run_star(s):
    match s:
        case [*a]:
            return ("all", a)
        case [*_, last]:
            return ("last", last)
        case [first, *mid, last]:
            return ("mid", first, mid, last)
        case [first, *tail]:
            return ("tail", first, tail)
    return "no"
assert run_star([1]) == ("all", [1])
assert run_star([1, 2]) == ("all", [1, 2])
assert run_star((1, 2, 3)) == ("all", [1, 2, 3])

def run_wild_star(s):
    match s:
        case [1, *_]:
            return "start"
        case [*_, 2]:
            return "end"
    return "no"
assert run_wild_star([1, 9, 9]) == "start"
assert run_wild_star([9, 9, 2]) == "end"
assert run_wild_star([1, 2]) == "start"

def run_map(d):
    match d:
        case {}:
            return "mapping"
        case _:
            return "other"
assert run_map({}) == "mapping"
assert run_map([]) == "other"

def run_map2(d):
    match d:
        case {"a": 1, **rest}:
            return ("a1", rest)
        case {"a": x, "b": y}:
            return ("ab", x, y)
        case {"a": x}:
            return ("a", x)
        case {**rest}:
            return ("rest", rest)
    return "no"
assert run_map2({"a": 1, "b": 2}) == ("a1", {"b": 2})
assert run_map2({"a": 2, "b": 3}) == ("ab", 2, 3)
assert run_map2({"a": 2}) == ("a", 2)
assert run_map2({"z": 9}) == ("rest", {"z": 9})
assert run_map2([]) == "no"

d = {"a": 1, "b": 2, "c": 3}
def map_rest(s):
    match s:
        case {"a": x, **r}:
            return (x, r, type(r) is dict)
assert map_rest(d) == (1, {"b": 2, "c": 3}, True)
assert d == {"a": 1, "b": 2, "c": 3}

class Keys:
    a = "a"
    b = "b"
def attr_keys(s):
    match s:
        case {Keys.a: x, Keys.b: y, **r}:
            return (x, y, r)
    return "no"
assert attr_keys({"a": 1, "b": 2, "c": 3}) == (1, 2, {"c": 3})
assert attr_keys({"a": 1}) == "no"

class Point:
    __match_args__ = ("x", "y")
    def __init__(self, x, y):
        self.x = x
        self.y = y

def run_class(s):
    match s:
        case Point(0, 0):
            return "origin"
        case Point(x, 0):
            return ("xaxis", x)
        case Point(x, y) if x == y:
            return ("diag", x)
        case Point(x=1, y=2):
            return "kw"
        case Point(k=3):
            return "k"
        case Point():
            return "point"
    return "other"
assert run_class(Point(0, 0)) == "origin"
assert run_class(Point(3, 0)) == ("xaxis", 3)
assert run_class(Point(2, 2)) == ("diag", 2)
assert run_class(Point(1, 2)) == "kw"
assert run_class(Point(9, 9)) == ("diag", 9)
assert run_class(3) == "other"

class Base:
    __match_args__ = ("x",)
    def __init__(self, x):
        self.x = x
class Sub(Base):
    pass
def inherit(s):
    match s:
        case Base(x=1):
            return "kw1"
        case Base(x):
            return ("pos", x)
    return "no"
assert inherit(Sub(1)) == "kw1"
assert inherit(Sub(2)) == ("pos", 2)
assert inherit(3) == "no"

# Class pattern attribute access order is positional then keyword source order.
order = []
class Ordered:
    __match_args__ = ("p", "q")
    @property
    def p(self):
        order.append("p")
        return 1
    @property
    def q(self):
        order.append("q")
        return 2
    @property
    def k(self):
        order.append("k")
        return 3
    @property
    def j(self):
        order.append("j")
        return 4
match Ordered():
    case Ordered(p, q, k=3, j=4):
        order.append("matched")
assert order == ["p", "q", "k", "j", "matched"], order

def run_or(s):
    match s:
        case 1 | 2 | 3:
            return "small"
        case [1, x] | [x, 1]:
            return ("or", x)
        case x if x > 10:
            return ("big", x)
        case _:
            return "wild"
assert run_or(2) == "small"
assert run_or([1, 9]) == ("or", 9)
assert run_or([8, 1]) == ("or", 8)
assert run_or(20) == ("big", 20)
assert run_or(5) == "wild"

def nested_or(s):
    match s:
        case {"k": (1 | 2) as n, **rest}:
            return ("mapor", n, rest)
    return "no"
assert nested_or({"k": 2, "z": 9}) == ("mapor", 2, {"z": 9})
assert nested_or({"k": 3}) == "no"

def run_lit(s):
    match s:
        case None:
            return "none"
        case True:
            return "true"
        case False:
            return "false"
        case 1 + 2j:
            return "complex"
        case -5:
            return "neg"
        case "s":
            return "str"
        case b"b":
            return "bytes"
    return "no"
assert run_lit(None) == "none"
assert run_lit(True) == "true"
assert run_lit(False) == "false"
assert run_lit(1 + 2j) == "complex"
assert run_lit(-5) == "neg"
assert run_lit("s") == "str"
assert run_lit(b"b") == "bytes"
assert run_lit(0) == "no"

# Failed pattern captures do not leak; failed guards keep the bindings.
def failed_capture(s):
    match s:
        case [x, 2]:
            return ("hit", x)
    try:
        return ("miss", x)
    except NameError:
        return "miss-unbound"
assert failed_capture([1, 3]) == "miss-unbound"
assert failed_capture([1, 2]) == ("hit", 1)

def guard_fail(s):
    match s:
        case x if False:
            out = ["guard"]
        case y:
            return ("second", x, y)
assert guard_fail(5) == ("second", 5, 5)

def guard_order(s):
    match s:
        case [x] if x > 10:
            return ("big", x)
        case [x]:
            return ("small", x)
assert guard_order([20]) == ("big", 20)
assert guard_order([5]) == ("small", 5)

def nested(s):
    match s:
        case [{"k": (1, x)}, *rest] if x > 0:
            return (x, rest)
    return None
assert nested([{"k": (1, 9)}, 3, 4]) == (9, [3, 4])
assert nested([{"k": (1, 0)}]) is None

def aspat(s):
    match s:
        case [1, 2] as pair:
            return pair
        case {"a": [x, y]} as whole:
            return (x, y, whole)
    return None
assert aspat([1, 2]) == [1, 2]
assert aspat({"a": [3, 4]}) == (3, 4, {"a": [3, 4]})

# Subject evaluated once.
count = 0
def subject():
    global count
    count += 1
    return 7
match subject():
    case 1:
        pass
    case 7:
        pass
    case _:
        pass
assert count == 1

# Mapping keys are evaluated per case attempt.
log = []
class Box:
    @property
    def key(self):
        log.append("key")
        return "a"
box = Box()
def eval_key(d):
    match d:
        case {box.key: x}:
            return x
    return "no"
assert eval_key({"a": 5}) == 5
assert eval_key({"b": 5}) == "no"
assert log == ["key", "key"]

# Scoping: module, class, closure, global, nonlocal and loop control flow.
match [1, 2]:
    case [ma, mb]:
        pass
assert (ma, mb) == (1, 2)

def make():
    match [10, 20]:
        case [a, b]:
            def inner():
                return a + b
            return inner(), locals().get("a"), locals().get("b")
assert make() == (30, 10, 20)

gx = 0
def set_global(v):
    global gx
    match v:
        case captured:
            gx = captured
set_global(42)
assert gx == 42

def outer():
    val = 1
    def inner(v):
        nonlocal val
        match v:
            case val_capture:
                val = val_capture
    inner(7)
    return val
assert outer() == 7

class K:
    match [3, 4]:
        case [ca, cb]:
            total = ca + cb
assert (K.ca, K.cb, K.total) == (3, 4, 7)

def loop(vals):
    out = []
    for v in vals:
        match v:
            case 0:
                continue
            case 1:
                break
            case x if x < 0:
                out.append("neg")
            case x:
                out.append(x)
    return out
assert loop([2, -1, 0, 3, 1, 9]) == [2, "neg", 3]

def ret(v):
    match v:
        case [x, 0]:
            return ("zero", x)
        case [x, y]:
            return ("other", x, y)
    return None
assert ret([5, 0]) == ("zero", 5)
assert ret([5, 6]) == ("other", 5, 6)
assert ret(1) is None

def gen(vals):
    for v in vals:
        match v:
            case [a, b]:
                yield a + b
assert list(gen([[1, 2], [3, 4]])) == [3, 7]

# Hidden temporaries do not appear in locals().
def hidden_check(v):
    match v:
        case [a, *rest]:
            return sorted(locals().keys())
assert hidden_check([1, 2, 3]) == ["a", "rest", "v"], hidden_check([1, 2, 3])

# Nested match, walrus in subject and guard.
def nested_match(s):
    match (z := s[0]):
        case x:
            match [x, z]:
                case [a, b] if (total := a + b):
                    return total
    return None
assert nested_match([4]) == 8

# Value equality uses == and truthiness.
class EqList:
    def __eq__(self, other):
        return [1]
class EqZero:
    def __eq__(self, other):
        return 0
def eqpat(s):
    match s:
        case 1:
            return "one"
    return "no"
assert eqpat(EqList()) == "one"
assert eqpat(EqZero()) == "no"

# Runtime class pattern errors match CPython 3.15.
class NoArgs:
    pass
class BadArgs:
    __match_args__ = 5
class BadElem:
    __match_args__ = (1,)
class OneArg:
    __match_args__ = ("a",)
    def __init__(self, a=1):
        self.a = a
class Raises:
    __match_args__ = ("boom",)
    @property
    def boom(self):
        raise ValueError("boom")
class Missing:
    __match_args__ = ("nope",)

def err_of(subj, pat_src):
    ns = {"s": subj, "NoArgs": NoArgs, "BadArgs": BadArgs, "BadElem": BadElem,
          "OneArg": OneArg, "Raises": Raises, "Missing": Missing}
    src = "def f(s):\n    match s:\n        case " + pat_src + ":\n            return 'yes'\n    return 'no'\n"
    exec(src, ns)
    try:
        return ("ok", ns["f"](subj))
    except Exception as e:
        return (type(e).__name__, str(e))

assert err_of(NoArgs(), "NoArgs(p)") == ("TypeError", "NoArgs() accepts 0 positional sub-patterns (1 given)")
assert err_of(BadArgs(), "BadArgs(p)") == ("TypeError", "BadArgs.__match_args__ must be a tuple (got int)")
assert err_of(BadElem(), "BadElem(p)") == ("TypeError", "__match_args__ elements must be strings (got int)")
assert err_of(OneArg(), "OneArg(p, q)") == ("TypeError", "OneArg() accepts 1 positional sub-pattern (2 given)")
assert err_of(NoArgs(), "NoArgs(k=1)") == ("ok", "no")
assert err_of(Missing(), "Missing(p)") == ("ok", "no")
assert err_of(Raises(), "Raises(p)") == ("ValueError", "boom")
assert err_of(1, "BadArgs()") == ("ok", "no")
assert err_of(1, "BadArgs(p)") == ("ok", "no")

b = 5
def not_class(s):
    match s:
        case b():
            return "yes"
    return "no"
try:
    not_class(1)
    raise AssertionError("expected TypeError for non-class pattern")
except TypeError as e:
    assert str(e) == "class pattern must refer to a class", str(e)
`)
	if err != nil {
		t.Fatalf("runtime error: %v", err)
	}
}
