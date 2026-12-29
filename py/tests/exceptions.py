# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Test the phase 3 exception types (BaseExceptionGroup, ExceptionGroup,
# RecursionError, ModuleNotFoundError, StopAsyncIteration,
# PythonFinalizationError, EncodingWarning) and the OSError aliases, plus
# Python-defined exception subclasses being instantiated, str()'d and raised,
# and KeyError/ValueError str().

# The new exception types have CPython 3.15's base-class chains.
assert isinstance(RecursionError(), RuntimeError)
assert isinstance(RecursionError(), Exception)
assert not isinstance(RecursionError(), ValueError)
assert isinstance(ModuleNotFoundError(), ImportError)
assert isinstance(ModuleNotFoundError(), Exception)
assert isinstance(StopAsyncIteration(), Exception)
assert isinstance(StopIteration(), Exception)
assert not isinstance(StopAsyncIteration(), StopIteration)
assert isinstance(PythonFinalizationError(), RuntimeError)
assert isinstance(EncodingWarning(), Warning)
assert EnvironmentError is OSError
assert IOError is OSError
assert isinstance(OSError(), OSError)

# ExceptionGroup and BaseExceptionGroup: the same exception may be caught by
# either base, but a BaseExceptionGroup is not an Exception.
class D(RuntimeError):
    pass


class E(RuntimeError):
    def __init__(self, msg):
        self.msg = msg


d = D("x")
assert type(d) is D
assert isinstance(d, D)
assert isinstance(d, RuntimeError)
assert isinstance(d, Exception)
assert not isinstance(d, ValueError)
assert d.args == ("x",)
assert str(d) == "x"
assert repr(d) == "D('x')"

# Raising D('x') is caught by D and by RuntimeError, never by ValueError.
raised = D("boom")
try:
    raise raised
except D as e:
    assert e is raised
    assert str(e) == "boom"
    assert e.args == ("boom",)
else:
    assert False, "D was not raised"

try:
    raise D("x")
except RuntimeError as e:
    assert isinstance(e, D)
    assert str(e) == "x"
else:
    assert False, "RuntimeError did not catch D"

caught_value_error = False
try:
    raise D("x")
except ValueError:
    caught_value_error = True
except D:
    pass
assert not caught_value_error

# A subclass that overrides __init__ still runs it, keeps its attribute, and
# still counts as an exception when raised.
e = E("hello")
assert e.msg == "hello"
assert e.args == ("hello",)
assert str(e) == "hello"
assert isinstance(e, RuntimeError)
try:
    raise E("hello")
except RuntimeError as caught:
    assert isinstance(caught, E)
    assert caught.msg == "hello"
    assert caught.args == ("hello",)
else:
    assert False, "E was not raised"

# Constructor arguments become .args; no arguments is an empty tuple and
# several arguments render as the tuple.
assert D().args == ()
assert str(D()) == ""
assert D("a", "b").args == ("a", "b")
assert str(D("a", "b")) == "('a', 'b')"

# raise ... from ... and nested raises still work with a subclass instance.
try:
    try:
        raise ValueError("inner")
    except ValueError:
        outer = D("outer")
        raise outer from None
except D as caught:
    assert caught is outer
    assert str(caught) == "outer"

try:
    try:
        raise ValueError("inner")
    except ValueError:
        raise D("outer")
except D as caught:
    assert caught.args == ("outer",)
    assert str(caught) == "outer"

# ExceptionGroup construction stores message and exceptions.
g = ExceptionGroup("m", [ValueError("x"), TypeError("y")])
assert g.message == "m"
assert isinstance(g.exceptions, tuple)
assert len(g.exceptions) == 2
assert isinstance(g.exceptions[0], ValueError)
assert isinstance(g.exceptions[1], TypeError)
assert g.args[0] == "m"
assert g.args[1][0] is g.exceptions[0]
assert str(g) == "m (2 sub-exceptions)"
assert isinstance(g, ExceptionGroup)
assert isinstance(g, BaseExceptionGroup)
assert isinstance(g, Exception)
assert isinstance(g, BaseException)

bg = BaseExceptionGroup("m", [BaseException("b")])
assert bg.message == "m"
assert isinstance(bg, BaseExceptionGroup)
assert not isinstance(bg, Exception)

# A BaseExceptionGroup containing only Exception subclasses is an
# ExceptionGroup, as in CPython.
g2 = BaseExceptionGroup("m", [ValueError("v")])
assert isinstance(g2, ExceptionGroup)
assert str(g2) == "m (1 sub-exception)"

# The second argument must be a non-empty sequence of BaseException
# instances. CPython 3.15 raises ValueError for a bad item and for an empty
# sequence, and TypeError for a non-sequence.
try:
    ExceptionGroup("m", [1])
except ValueError as e:
    assert str(e) == "Item 0 of second argument (exceptions) is not an exception"
else:
    assert False, "a non-exception item was accepted"

try:
    ExceptionGroup("m", [])
except ValueError as e:
    assert str(e) == "second argument (exceptions) must be a non-empty sequence"
else:
    assert False, "an empty sequence was accepted"

try:
    ExceptionGroup("m", 1)
except TypeError as e:
    assert str(e) == "second argument (exceptions) must be a sequence"
else:
    assert False, "a non-sequence was accepted"

try:
    ExceptionGroup(1, [ValueError("v")])
except TypeError as e:
    assert str(e) == "BaseExceptionGroup.__new__() argument 1 must be str, not int"
else:
    assert False, "a non-str message was accepted"

try:
    ExceptionGroup("m", [BaseException("b")])
except TypeError as e:
    assert str(e) == "Cannot nest BaseExceptions in an ExceptionGroup"
else:
    assert False, "ExceptionGroup accepted a plain BaseException"

# KeyError str() reprs its single key; ValueError() str() is empty; several
# args render as the tuple.
assert str(KeyError("k")) == "'k'"
assert str(KeyError()) == ""
assert str(KeyError("a", "b")) == "('a', 'b')"
assert str(ValueError()) == ""
assert str(ValueError("x")) == "x"
assert str(ValueError("a", "b")) == "('a', 'b')"

# A missing attribute raises AttributeError instead of returning args.
try:
    ValueError("x").no_such_attribute
except AttributeError:
    pass
else:
    assert False, "missing exception attribute did not raise AttributeError"

doc = "finished"
