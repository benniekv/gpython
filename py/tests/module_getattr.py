# Module-level __getattr__ and __dir__ (PEP 562) and the dir() builtin,
# tested against CPython 3.15.
#
# This test module defines a module-level __getattr__ and __dir__ itself and
# reaches itself through `import __main__`, so the PEP 562 hooks are covered
# without writing a file.  A separate module object (sys) covers the default
# module dir() and AttributeError paths; sys is restored after each change.
import __main__
import sys

# A module-level hook: __getattr__ is consulted only for names missing from
# the module dictionary.
def __getattr__(name):
    if name == "magic":
        return 42
    raise AttributeError("module '%s' has no attribute '%s'" % (__name__, name))

def __dir__():
    return ["b", "a", "a"]

assert getattr(__main__, "__getattr__") is not None
assert getattr(__main__, "magic") == 42
assert getattr(__main__, "missing", "MISSING") == "MISSING"

try:
    __main__.missing
except AttributeError as e:
    assert str(e) == "module '__main__' has no attribute 'missing'", str(e)
else:
    assert False, "missing module attribute did not raise"
assert dir(__main__) == ["a", "a", "b"]

# sys has neither a module-level __getattr__ nor a module-level __dir__ in its
# dictionary (CPython has a built-in module type __dir__, gpython does not;
# both are absent from sys.__dict__).
assert getattr(sys, "__getattr__", None) is None
assert dir(sys) == sorted(dir(sys))
assert "__name__" in dir(sys)
assert "exit" in dir(sys)

try:
    sys.missing
except AttributeError as e:
    assert str(e) == "module 'sys' has no attribute 'missing'", str(e)
else:
    assert False, "missing sys attribute did not raise"

def sys_getattr(name):
    if name == "magic":
        return 42
    raise AttributeError("module 'sys' has no attribute '%s'" % name)

sys.__getattr__ = sys_getattr
assert sys.magic == 42
assert getattr(sys, "magic") == 42
assert getattr(sys, "missing2", "D") == "D"
sys.__dir__ = lambda: ["b", "a"]
assert dir(sys) == ["a", "b"]
sys.__dir__ = 5
try:
    dir(sys)
except TypeError as e:
    assert str(e) == "'int' object is not callable", str(e)
else:
    assert False, "non-callable module __dir__ did not raise"
del sys.__dir__
sys.__getattr__ = 5
try:
    sys.nope
except TypeError as e:
    assert str(e) == "'int' object is not callable", str(e)
else:
    assert False, "non-callable module __getattr__ did not raise"
try:
    getattr(sys, "nope", "D")
except TypeError as e:
    assert str(e) == "'int' object is not callable", str(e)
else:
    assert False, "getattr() swallowed a non-AttributeError"
try:
    hasattr(sys, "nope")
except TypeError as e:
    assert str(e) == "'int' object is not callable", str(e)
else:
    assert False, "hasattr() swallowed a non-AttributeError"
del sys.__getattr__
assert dir(sys) == sorted(dir(sys))

# dir() on a class, an instance, int, str and dict.
class C:
    x = 1
    def f(self):
        return 1

c = C()
c.y = 2
assert dir(C) == sorted(dir(C))
assert "x" in dir(C) and "f" in dir(C) and "y" not in dir(C)
assert dir(c) == sorted(dir(c))
assert "x" in dir(c) and "f" in dir(c) and "y" in dir(c)

class D:
    def __dir__(self):
        return ["z", "a"]

assert dir(D()) == ["a", "z"]
assert dir(D) == sorted(dir(D))
assert "__dir__" in dir(D)

assert dir(1) == sorted(dir(1))
assert dir(1) == dir(int)
assert "bit_length" in dir(1)
assert dir("s") == sorted(dir("s"))
assert dir("s") == dir(str)
assert "upper" in dir("s")
assert "keys" in dir({})
assert "a" not in dir({"a": 1})

def no_arg():
    p = 1
    q = 2
    return dir()

assert no_arg() == sorted(no_arg())
assert "p" in no_arg() and "q" in no_arg()
assert "x" not in no_arg()

try:
    dir(1, 2)
except TypeError as e:
    assert str(e) == "dir expected at most 1 argument, got 2", str(e)
else:
    assert False, "dir() did not reject two arguments"
try:
    dir(object=1)
except TypeError as e:
    assert str(e) == "dir() takes no keyword arguments", str(e)
else:
    assert False, "dir() did not reject a keyword argument"

doc = "finished"
