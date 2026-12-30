// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Runtime tests for phase 24 except* on the gpython VM: matching nested
// groups, the bare except*, unmatched remainder reraised, exceptions raised
// inside handlers combined with the remainder, else/finally interaction, bare
// raise and `raise e`, and the compile-time break/continue/return SyntaxError
// messages. The expected behaviour was measured from CPython 3.15.2/3.15.3.

package vm_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
	"github.com/go-python/gpython/internal/python"
)

// TestExceptStarRuntime runs a Python program asserting the PEP 654 runtime
// behaviour that the VM's TryStar code shape must reproduce.
func TestExceptStarRuntime(t *testing.T) {
	src := `
def caught(fn):
    try:
        return ("ok", fn())
    except BaseException as e:
        return ("err", type(e).__name__, repr(e))

def basic():
    out = []
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2), KeyError(3)])
    except* ValueError as e:
        out.append(("V", repr(e)))
    except* (TypeError, KeyError) as e:
        out.append(("TK", repr(e)))
    return out
assert basic() == [
    ("V", "ExceptionGroup('m', [ValueError(1)])"),
    ("TK", "ExceptionGroup('m', [TypeError(2), KeyError(3)])"),
], basic()

def nested():
    out = []
    try:
        raise ExceptionGroup("outer", [ExceptionGroup("inner", [ValueError(1), TypeError(2)]), KeyError(3)])
    except* ValueError as e:
        out.append(("V", repr(e)))
    except* TypeError as e:
        out.append(("T", repr(e)))
    except* KeyError as e:
        out.append(("K", repr(e)))
    return out
assert nested() == [
    ("V", "ExceptionGroup('outer', [ExceptionGroup('inner', [ValueError(1)])])"),
    ("T", "ExceptionGroup('outer', [ExceptionGroup('inner', [TypeError(2)])])"),
    ("K", "ExceptionGroup('outer', [KeyError(3)])"),
], nested()

def remainder():
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2)])
    except* ValueError:
        pass
assert caught(remainder) == ("err", "ExceptionGroup", "ExceptionGroup('m', [TypeError(2)])"), caught(remainder)

def naked():
    out = []
    try:
        raise ValueError(5)
    except* ValueError as e:
        out.append((type(e).__name__, repr(e), e.message, e.exceptions))
    return out
r = naked()
assert r[0][0] == "ExceptionGroup"
assert r[0][1] == "ExceptionGroup('', (ValueError(5),))", r[0][1]
assert r[0][2] == ""
assert len(r[0][3]) == 1
assert isinstance(r[0][3][0], ValueError)
assert str(r[0][3][0]) == "5"

def naked_remainder():
    try:
        raise ValueError(5)
    except* TypeError:
        pass
assert caught(naked_remainder) == ("err", "ValueError", "ValueError(5)"), caught(naked_remainder)

def raised_in_handler():
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2)])
    except* ValueError:
        raise KeyError("k")
assert caught(raised_in_handler) == (
    "err", "ExceptionGroup",
    "ExceptionGroup('', [KeyError('k'), ExceptionGroup('m', [TypeError(2)])])",
), caught(raised_in_handler)

def two_raises():
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2), KeyError(3)])
    except* ValueError:
        raise IndexError("i")
    except* TypeError:
        raise RuntimeError("r")
assert caught(two_raises) == (
    "err", "ExceptionGroup",
    "ExceptionGroup('', [IndexError('i'), RuntimeError('r'), ExceptionGroup('m', [KeyError(3)])])",
), caught(two_raises)

def bare_raise():
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2)])
    except* ValueError:
        raise
assert caught(bare_raise) == ("err", "ExceptionGroup", "ExceptionGroup('m', [ValueError(1), TypeError(2)])"), caught(bare_raise)

def raise_e():
    try:
        raise ExceptionGroup("m", [ValueError(1), TypeError(2)])
    except* ValueError as e:
        raise e
assert caught(raise_e) == (
    "err", "ExceptionGroup",
    "ExceptionGroup('', [ExceptionGroup('m', [ValueError(1)]), ExceptionGroup('m', [TypeError(2)])])",
), caught(raise_e)

def partial_reraise():
    out = []
    try:
        try:
            raise ExceptionGroup("m", [ValueError(1), KeyError(2), TypeError(3)])
        except* ValueError as e:
            out.append(("V", repr(e)))
            raise
        except* TypeError as e:
            out.append(("T", repr(e)))
    except BaseException as ex:
        out.append(("caught", repr(ex)))
    return out
assert partial_reraise() == [
    ("V", "ExceptionGroup('m', [ValueError(1)])"),
    ("T", "ExceptionGroup('m', [TypeError(3)])"),
    ("caught", "ExceptionGroup('m', [ValueError(1), KeyError(2)])"),
], partial_reraise()

def else_finally():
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
    except BaseException as e:
        out.append("caught")
    return out
assert else_finally() == ["try", "handler", "finally"], else_finally()

def else_no_exception():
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
    return out
assert else_no_exception() == ["try", "else", "finally"], else_no_exception()

def nested_loop():
    out = []
    try:
        raise ExceptionGroup("m", [ValueError(1)])
    except* ValueError:
        for x in [1, 2]:
            if x == 1:
                continue
            out.append(x)
            break
        out.append("loop ok")
    return out
assert nested_loop() == [2, "loop ok"], nested_loop()

def handler_name_cleared():
    try:
        raise ExceptionGroup("m", [ValueError(1)])
    except* ValueError as e:
        pass
    return "e" in locals()
assert not handler_name_cleared()

# SyntaxError messages for the forbidden unwinds.
for src in [
    "def f():\n try:\n  pass\n except* ValueError:\n  return 1\n",
    "def f():\n while True:\n  try:\n   pass\n  except* ValueError:\n   break\n",
    "def f():\n while True:\n  try:\n   pass\n  except* ValueError:\n   continue\n",
]:
    try:
        compile(src, "<x>", "exec")
    except SyntaxError as e:
        assert "cannot appear in an except* block" in str(e), str(e)
    else:
        raise AssertionError("expected SyntaxError for " + src)

# Valid nested loop break/continue inside an except* handler compiles.
compile("def f():\n try:\n  pass\n except* ValueError:\n  for x in [1]:\n   break\n", "<x>", "exec")
try:
    compile("try:\n pass\nexcept ValueError:\n pass\nexcept* ValueError:\n pass\n", "<x>", "exec")
except SyntaxError as e:
    assert "cannot have both 'except' and 'except*'" in str(e), str(e)
else:
    raise AssertionError("mixed except/except* accepted")

# Runtime errors from CHECK_EG_MATCH.
try:
    try:
        raise ExceptionGroup("m", [ValueError(1)])
    except* ExceptionGroup:
        pass
except TypeError as e:
    assert "catching ExceptionGroup with except* is not allowed" in str(e), str(e)
else:
    raise AssertionError("except* ExceptionGroup accepted")

doc = "finished"
`
	ctx := python.NewContext(python.DefaultContextOpts())
	defer ctx.Close()
	mod, code := gpytest.CompileSrc(t, ctx, src, "except_star_runtime.py")
	if _, err := ctx.RunCode(code, mod.Globals, mod.Globals, nil); err != nil {
		t.Fatalf("except* runtime program failed: %v", err)
	}
}
