# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Test phase 25 structural pattern matching (PEP 634): the match statement,
# every pattern kind (literal, singleton, value, sequence, star, mapping,
# class, capture, wildcard, as, or), guards, nesting, class patterns with
# __match_args__ and keyword attributes, mapping rest, scoping, evaluation
# order, runtime errors and the malformed-syntax errors. The printed output is
# compared byte-for-byte with CPython 3.15 by pattern_matching_golden.txt.

# Literal, singleton and value patterns.
class Color:
    RED = "red"
    BLUE = "blue"

def literal(s):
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
        case "s" "t":
            return "str"
        case b"b":
            return "bytes"
        case Color.RED:
            return "red"
    return "other"

print("literal:", literal(None), literal(True), literal(False), literal(1 + 2j),
      literal(-5), literal("st"), literal(b"b"), literal("red"), literal("x"))

# Sequence patterns including star, wildcard star, open sequence and types.
def seq(s):
    match s:
        case []:
            return "empty"
        case [x]:
            return ("one", x)
        case [1, *_]:
            return "starts1"
        case [*_, 2]:
            return "ends2"
        case [x, *middle, y]:
            return ("star", x, middle, y)
    return "no"

print("seq:",
      seq([]), seq([5]), seq([1, 9, 9]), seq([9, 9, 2]), seq([7, 8, 9]),
      seq((1, 2)), seq("ab"), seq(b"ab"), seq(range(1)))

def open_seq(s):
    match s:
        case a, b:
            return ("open", a, b)
        case a,:
            return ("single", a)
    return "no"
print("open:", open_seq((1, 2)), open_seq([3]), open_seq(4))

# Mapping patterns, rest and attribute keys.
class Keys:
    a = "a"
    b = "b"

def mapping(d):
    match d:
        case {"a": 1, **rest}:
            return ("a1", rest)
        case {Keys.a: x, Keys.b: y}:
            return ("ab", x, y)
        case {"a": x}:
            return ("a", x)
        case {**rest}:
            return ("rest", rest)
    return "no"

d = {"a": 1, "b": 2, "c": 3}
print("mapping:", mapping(d), mapping({"a": 2, "b": 3}),
      mapping({"a": 2}), mapping({"z": 9}), mapping([]))
print("mapping unchanged:", d)

# Class patterns.
class Point:
    __match_args__ = ("x", "y")
    def __init__(self, x, y):
        self.x = x
        self.y = y

class BasePoint:
    __match_args__ = ("x",)
    def __init__(self, x):
        self.x = x

class SubPoint(BasePoint):
    pass

def classes(s):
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
        case BasePoint(x=1):
            return "basekw"
        case BasePoint(x):
            return ("basepos", x)
    return "other"

print("classes:", classes(Point(0, 0)), classes(Point(3, 0)),
      classes(Point(2, 2)), classes(Point(1, 2)), classes(Point(9, 9)),
      classes(Point(3, 4)), classes(SubPoint(1)), classes(SubPoint(5)),
      classes(3))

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
print("attr order:", order)

class Missing:
    __match_args__ = ("nope",)
print("missing attr:", classes(Missing()))

class GetAttrClass:
    __match_args__ = ("a",)
    def __getattribute__(self, name):
        if name == "__match_args__":
            raise ValueError("class attr read through instance getattribute")
        if name == "a":
            return 5
        raise AttributeError(name)
def getattr_class(s):
    match s:
        case GetAttrClass(x):
            return x
    return "no"
print("getattr class:", getattr_class(GetAttrClass()))

# Or patterns, nested or, capture, wildcard and as patterns.
def or_pattern(s):
    match s:
        case 1 | 2 | 3:
            return "small"
        case [1, x] | [x, 1]:
            return ("or", x)
        case {"k": (1 | 2) as n, **rest}:
            return ("mapor", n, rest)
        case x if x > 10:
            return ("big", x)
        case _:
            return "wild"

print("or:", or_pattern(2), or_pattern([1, 9]), or_pattern([8, 1]),
      or_pattern({"k": 2, "z": 9}), or_pattern(20), or_pattern(5))

def aspat(s):
    match s:
        case [1, 2] as pair:
            return pair
        case {"a": [x, y]} as whole:
            return (x, y, whole)
    return None
print("as:", aspat([1, 2]), aspat({"a": [3, 4]}), aspat(0))

# Failed pattern captures do not leak; a failed guard keeps the bindings.
def failed_capture(s):
    match s:
        case [x, 2]:
            return ("hit", x)
    try:
        return ("miss", x)
    except NameError:
        return "miss-unbound"
print("failed capture:", failed_capture([1, 3]), failed_capture([1, 2]))

def guard_fail(s):
    match s:
        case x if False:
            out = ["guard"]
        case y:
            return ("second", x, y)
print("guard fail:", guard_fail(5))

def guard_order(s):
    match s:
        case [x] if x > 10:
            return ("big", x)
        case [x]:
            return ("small", x)
print("guard order:", guard_order([20]), guard_order([5]))

# Nested patterns and subject evaluated once.
def nested(s):
    match s:
        case [{"k": (1, x)}, *rest] if x > 0:
            return (x, rest)
    return None
print("nested:", nested([{"k": (1, 9)}, 3, 4]), nested([{"k": (1, 0)}]))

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
print("subject once:", count)

# Mapping key expressions are evaluated on each case attempt.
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
print("key eval:", eval_key({"a": 5}), eval_key({"b": 5}), log)

# Scoping: module, function, closure, global, nonlocal and class body.
match [1, 2]:
    case [ma, mb]:
        pass
print("module:", ma, mb)

def make():
    match [10, 20]:
        case [a, b]:
            def inner():
                return a + b
            return inner(), locals().get("a"), locals().get("b")
print("closure:", make())

gx = 0
def set_global(v):
    global gx
    match v:
        case captured:
            gx = captured
set_global(42)
print("global:", gx)

def outer():
    val = 1
    def inner(v):
        nonlocal val
        match v:
            case captured:
                val = captured
    inner(7)
    return val
print("nonlocal:", outer())

class K:
    match [3, 4]:
        case [ca, cb]:
            total = ca + cb
print("classbody:", K.ca, K.cb, K.total)

# Control flow inside case bodies.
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
print("loop:", loop([2, -1, 0, 3, 1, 9]))

def ret(v):
    match v:
        case [x, 0]:
            return ("zero", x)
        case [x, y]:
            return ("other", x, y)
    return None
print("ret:", ret([5, 0]), ret([5, 6]), ret(1))

def gen(vals):
    for v in vals:
        match v:
            case [a, b]:
                yield a + b
print("gen:", list(gen([[1, 2], [3, 4]])))

# Hidden temporaries do not appear in locals().
def hidden_check(v):
    match v:
        case [a, *rest]:
            return sorted(locals().keys())
print("hidden:", hidden_check([1, 2, 3]))

# Nested match and walrus in the subject and guard.
def nested_match(s):
    match (z := s[0]):
        case x:
            match [x, z]:
                case [a, b] if (total := a + b):
                    return total
    return None
print("nested match:", nested_match([4]))

# Soft keywords remain usable as names.
match = 3
case = 4
def soft(case):
    return case + match
print("soft:", soft(case), match, case)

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
print("eq:", eqpat(EqList()), eqpat(EqZero()), EqList() == 1, EqZero() == 1)

# Runtime class-pattern errors.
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

def runtime_class_error(label, subj, pat_src):
    ns = {"NoArgs": NoArgs, "BadArgs": BadArgs, "BadElem": BadElem,
          "OneArg": OneArg, "Raises": Raises}
    src = "def f(s):\n    match s:\n        case " + pat_src + ":\n            return 'yes'\n    return 'no'\n"
    exec(src, ns)
    try:
        print(label, ns["f"](subj))
    except Exception as e:
        print(label, type(e).__name__, str(e))

runtime_class_error("cls0:", NoArgs(), "NoArgs(p)")
runtime_class_error("cls1:", BadArgs(), "BadArgs(p)")
runtime_class_error("cls2:", BadElem(), "BadElem(p)")
runtime_class_error("cls3:", OneArg(), "OneArg(p, q)")
runtime_class_error("cls4:", NoArgs(), "NoArgs(k=1)")
runtime_class_error("cls5:", Raises(), "Raises(p)")
runtime_class_error("cls6:", 1, "NoArgs(p)")

bad = 5
def not_class(s):
    match s:
        case bad():
            return "yes"
    return "no"
try:
    not_class(1)
    print("not class: NOERROR")
except Exception as e:
    print("not class:", type(e).__name__, str(e))

# Malformed syntax and compile-time pattern errors.
def error_of(label, src):
    try:
        compile(src, "<test>", "exec")
        print(label, "NOERROR")
    except SyntaxError as e:
        msg = getattr(e, "msg", None)
        if msg is None:
            try:
                msg = e.args[0]
            except Exception:
                msg = str(e)
        print(label, type(e).__name__, msg)
    except Exception as e:
        print(label, type(e).__name__, str(e))

error_of("err_match0:", "match x\n")
error_of("err_match1:", "match x:\npass\n")
error_of("err_match2:", "case 1:\n    pass\n")
error_of("err_case0:", "match x:\n    case 1\n        pass\n")
error_of("err_case1:", "match x:\n    case 1:\n    pass\n")
error_of("err_as0:", "match x:\n    case 1 as _:\n        pass\n")
error_of("err_as1:", "match x:\n    case 1 as 1 + 2:\n        pass\n")
error_of("err_class0:", "match x:\n    case C(a=1, 2):\n        pass\n")
error_of("err_mapping0:", "match x:\n    case {**rest, 1: 2}:\n        pass\n")
error_of("err_dup:", "match x:\n    case [a, a]: pass\n")
error_of("err_or:", "match x:\n    case [a] | [b]: pass\n")
error_of("err_irref:", "match x:\n    case _:\n        pass\n    case 1:\n        pass\n")
error_of("err_irref_name:", "match x:\n    case y:\n        pass\n    case 1:\n        pass\n")
error_of("err_mapdup:", "match x:\n    case {'a': 1, 'a': 2}: pass\n")
error_of("err_classdup:", "match x:\n    case C(a=1, a=2): pass\n")
error_of("err_stars:", "match x:\n    case [*a, *b]: pass\n")
error_of("err_real:", "match x:\n    case 1j + 2j: pass\n")
error_of("err_imag:", "match x:\n    case 1 + 2: pass\n")

doc = "finished"
