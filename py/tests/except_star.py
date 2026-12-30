# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Test the phase 24 exception groups and except* (PEP 654): subgroup, split,
# derive, repr/str/args/message/exceptions, the BaseExceptionGroup downcast and
# read-only member errors, exception-group construction and matcher errors,
# and the except* statement's runtime behaviour including nested groups, the
# unmatched remainder, handler raises, bare raise, else/finally and the
# SyntaxError forms. The printed output is compared byte-for-byte with
# CPython 3.15 by the golden file except_star_golden.txt.

# str/repr/attributes.
v1 = ValueError(1)
t2 = TypeError(2)
k3 = KeyError(3)
g = ExceptionGroup("m", [v1, t2, k3])
print("str:", str(g))
print("repr:", repr(g))
print("args0:", g.args[0])
print("args1:", type(g.args[1]).__name__, len(g.args[1]))
print("message:", g.message)
print("exceptions:", type(g.exceptions).__name__, len(g.exceptions))
gt = ExceptionGroup("m", (v1,))
print("tuple-arg repr:", repr(gt))
print("quote repr:", repr(ExceptionGroup("a'b\n", [v1])))
print("nested repr:", repr(ExceptionGroup("m", [ExceptionGroup("inner", [v1, t2])])))
print("nested str:", str(ExceptionGroup("m", [ExceptionGroup("inner", [v1, t2])])))

# subgroup/split/derive.
g2 = ExceptionGroup(
    "m",
    [v1, t2, ExceptionGroup("inner", [ValueError(3), KeyError(4)])],
)
print("sub V:", repr(g2.subgroup(ValueError)))
print("sub T:", repr(g2.subgroup(TypeError)))
print("sub K:", repr(g2.subgroup(KeyError)))
print("sub Z is None:", g2.subgroup(ZeroDivisionError) is None)
print("sub tuple:", repr(g2.subgroup((ValueError, KeyError))))
print("sub empty tuple is None:", g2.subgroup(()) is None)
pair = g2.split(ValueError)
print("split match:", repr(pair[0]))
print("split rest:", repr(pair[1]))
pair = g2.split(ZeroDivisionError)
print("split none match:", pair[0] is None)
print("split none rest:", repr(pair[1]))
print("derive:", repr(g2.derive([ValueError(9)])))
print("derive type:", type(g2.derive([ValueError(9)])).__name__)

# Predicate matching (printed as booleans, not the lambda repr).
print("pred yes:", repr(g2.subgroup(lambda e: isinstance(e, ValueError))))
print("pred no is None:", g2.subgroup(lambda e: False) is None)
print("pred list truth:", repr(g2.subgroup(lambda e: [e] if isinstance(e, KeyError) else [])))

# BaseExceptionGroup downcast and children types.
bg = BaseExceptionGroup("b", [KeyboardInterrupt(), v1])
print("bg type:", type(bg).__name__, repr(bg))
print("bg sub KI:", type(bg.subgroup(KeyboardInterrupt)).__name__, repr(bg.subgroup(KeyboardInterrupt)))
print("bg sub V:", type(bg.subgroup(ValueError)).__name__, repr(bg.subgroup(ValueError)))
down = BaseExceptionGroup("b", [v1])
print("downcast:", type(down).__name__, repr(down))
print("derive downcast:", type(bg.derive([v1])).__name__, repr(bg.derive([v1])))
print("derive base stays:", type(bg.derive([KeyboardInterrupt()])).__name__)


class MyEG(ExceptionGroup):
    pass


m = MyEG("mm", [v1])
print("subclass:", type(m).__name__, repr(m))
print("subclass derive:", type(m.derive([v1])).__name__, repr(m.derive([v1])))
print("subclass subgroup:", type(m.subgroup(ValueError)).__name__, repr(m.subgroup(ValueError)))

# Read-only message/exceptions.
for attr in ("message", "exceptions"):
    try:
        setattr(g, attr, "x")
    except AttributeError as e:
        print("readonly set", attr, ":", str(e))
    else:
        print("readonly set", attr, ": NO ERROR")
    try:
        delattr(g, attr)
    except AttributeError as e:
        print("readonly del", attr, ":", str(e))
    else:
        print("readonly del", attr, ": NO ERROR")

# Constructor and matcher error texts.
for args in [("m", [1]), ("m", []), (1, []), ("m", 1)]:
    try:
        ExceptionGroup(*args)
    except Exception as e:
        print("construct error:", type(e).__name__, str(e))

for cond in [42, (ValueError, 1), int, ValueError(1)]:
    try:
        g.subgroup(cond)
    except TypeError as e:
        print("matcher error:", type(cond).__name__, str(e))

for call in (
    lambda: g.subgroup(),
    lambda: g.subgroup(ValueError, 1),
    lambda: g.subgroup(matcher_value=ValueError),
    lambda: g.split(),
    lambda: g.derive(),
    lambda: g.derive([v1], 2),
):
    try:
        call()
    except TypeError as e:
        print("method error:", str(e))

for arg in ([], [1], 1):
    try:
        g.derive(arg)
    except Exception as e:
        print("derive error:", type(e).__name__, str(e))

# Custom subclass split errors through CHECK_EG_MATCH.
class BadSplit(ExceptionGroup):
    def split(self, cond):
        return 1


class ShortSplit(ExceptionGroup):
    def split(self, cond):
        return (None,)


for cls in (BadSplit, ShortSplit):
    try:
        try:
            raise cls("m", [ValueError(1)])
        except* ValueError:
            pass
    except TypeError as e:
        print("split error:", str(e))

# Runtime except*: nested groups and multiple clauses.
out = []
try:
    raise ExceptionGroup(
        "outer",
        [ExceptionGroup("inner", [ValueError(1), TypeError(2)]), KeyError(3)],
    )
except* ValueError as e:
    out.append(("V", repr(e)))
except* TypeError as e:
    out.append(("T", repr(e)))
except* KeyError as e:
    out.append(("K", repr(e)))
print("nested clauses:", out)

# Unmatched remainder reraised.
try:
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2)])
    except* ValueError as e:
        print("matched V:", repr(e))
except BaseException as e:
    print("remainder:", type(e).__name__, repr(e))

# Naked exception and naked remainder.
out = []
try:
    raise ValueError(5)
except* ValueError as e:
    out.append((type(e).__name__, repr(e), e.message, len(e.exceptions)))
print("naked match:", out)
try:
    try:
        raise ValueError(5)
    except* TypeError:
        pass
except BaseException as e:
    print("naked remainder:", type(e).__name__, repr(e))

# Handler raises and reraise behaviour.
try:
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2)])
    except* ValueError:
        raise KeyError("k")
except BaseException as e:
    print("handler raise:", type(e).__name__, repr(e))

try:
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2)])
    except* ValueError:
        raise
except BaseException as e:
    print("bare raise:", type(e).__name__, repr(e))

try:
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2)])
    except* ValueError as e:
        raise e
except BaseException as e:
    print("raise e:", type(e).__name__, repr(e))

out = []
try:
    try:
        raise ExceptionGroup("m", [ValueError(1), KeyError(2), TypeError(3)])
    except* ValueError as e:
        out.append(("V", repr(e)))
        raise
    except* TypeError as e:
        out.append(("T", repr(e)))
except BaseException as e:
    out.append(("caught", repr(e)))
print("partial reraise:", out)

try:
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2), KeyError(3)])
    except* ValueError:
        raise IndexError("i")
    except* TypeError:
        raise RuntimeError("r")
except BaseException as e:
    print("two raises:", type(e).__name__, repr(e))

# else/finally interaction.
out = []
try:
    try:
        out.append("try")
        raise ExceptionGroup("m", [ValueError(1)])
    except* ValueError:
        out.append("handler")
    else:
        out.append("else")
    finally:
        out.append("finally")
except BaseException:
    out.append("caught")
print("else/finally handler:", out)

out = []
try:
    try:
        out.append("try")
    except* ValueError:
        out.append("handler")
    else:
        out.append("else")
    finally:
        out.append("finally")
except BaseException:
    out.append("caught")
print("else/finally no exception:", out)

out = []
try:
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2)])
    except* ValueError:
        out.append("V")
    finally:
        out.append("F")
except BaseException as e:
    out.append(("caught", repr(e)))
print("finally then remainder:", out)

# Handler name is cleared after the clause.
def name_cleared():
    try:
        raise ExceptionGroup("m", [ValueError(1)])
    except* ValueError as e:
        pass
    return "e" in locals()


print("handler name cleared:", not name_cleared())

# Loops inside handlers are allowed.
def nested_loop():
    result = []
    try:
        raise ExceptionGroup("m", [ValueError(1)])
    except* ValueError:
        for x in [1, 2, 3]:
            if x == 1:
                continue
            if x == 3:
                break
            result.append(x)
    return result


print("nested loop:", nested_loop())

# SyntaxError forms (print labels; str(SyntaxError) includes the filename in
# CPython but not in gpython).
syntax_cases = [
    ("bare", "try:\n pass\nexcept*:\n pass\n"),
    ("mixing1", "try:\n pass\nexcept ValueError:\n pass\nexcept* ValueError:\n pass\n"),
    ("mixing2", "try:\n pass\nexcept* ValueError:\n pass\nexcept ValueError:\n pass\n"),
    ("return", "def f():\n try:\n  pass\n except* ValueError:\n  return 1\n"),
    ("break", "def f():\n while True:\n  try:\n   pass\n  except* ValueError:\n   break\n"),
    ("continue", "def f():\n while True:\n  try:\n   pass\n  except* ValueError:\n   continue\n"),
    ("nested break", "def f():\n while True:\n  try:\n   pass\n  except* ValueError:\n   try:\n    break\n   finally:\n    pass\n"),
    ("comma as", "try:\n pass\nexcept* ValueError, TypeError as e:\n pass\n"),
]
for label, src in syntax_cases:
    try:
        compile(src, "<x>", "exec")
    except SyntaxError as e:
        print("syntax", label, ":", type(e).__name__)
    else:
        print("syntax", label, ": NO ERROR")

# Valid loop break/continue and nested function return inside except*.
compile("def f():\n try:\n  pass\n except* ValueError:\n  for x in [1]:\n   break\n", "<x>", "exec")
compile("def f():\n try:\n  pass\n except* ValueError:\n  for x in [1]:\n   continue\n", "<x>", "exec")
compile("def f():\n try:\n  pass\n except* ValueError:\n  def g():\n   return 1\n", "<x>", "exec")
print("valid nested compiles: ok")

# Runtime CHECK_EG_MATCH type validation errors.
for src in (
    "try:\n raise ExceptionGroup('m', [ValueError(1)])\nexcept* ExceptionGroup:\n pass\n",
    "try:\n raise ValueError(1)\nexcept* 1:\n pass\n",
    "try:\n raise ExceptionGroup('m', [ValueError(1)])\nexcept* (ValueError, ExceptionGroup):\n pass\n",
):
    try:
        exec(compile(src, "<x>", "exec"), {})
    except TypeError as e:
        print("runtime match error:", str(e))
    else:
        print("runtime match error: NO ERROR")

doc = "finished"
