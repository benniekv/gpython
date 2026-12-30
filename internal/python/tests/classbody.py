# Regression tests for the class-body convention and the metatype of a
# type object.
#
# A CPython-compiled class body is a function of one argument named
# __locals__ and begins with LOAD_FAST __locals__ ; STORE_LOCALS. gpython's
# own compiler emits a class body of no arguments. Both must work, and a
# class that derives from an exception must come out as a CLASS whose type
# is `type`, not as an exception instance.
#
# Found while making `import importlib` run the frozen 3.4 bootstrap.

class Plain(object):
    pass


class DeadlockError(RuntimeError):
    pass


class MyValueError(ValueError):
    def __init__(self, msg):
        self.msg = msg


assert type(Plain) is type, "type(Plain) = %r" % (type(Plain),)
assert type(DeadlockError) is type, "type(DeadlockError) = %r" % (type(DeadlockError),)
assert type(MyValueError) is type
assert type(RuntimeError) is type
assert type(Exception) is type
assert type(ValueError) is type

# A class derived from an exception is callable and makes an instance.
err = DeadlockError("boom")
assert isinstance(err, DeadlockError)
assert isinstance(err, RuntimeError)
assert isinstance(err, Exception)

# A subclass that defines __init__ keeps its own state.
my = MyValueError("hello")
assert my.msg == "hello"
assert isinstance(my, ValueError)

# NOTE: raising a Python-defined exception subclass instance is a phase 3
# item: gpython represents an instance as a *py.Type allocated by ObjectNew,
# so py.MakeException takes its *Type branch and reports "exceptions must
# derive from BaseException". str() of such an instance is the default
# object repr for the same reason. Recorded in IMPLEMENTATION_PLAN.md.

# isinstance walks the base classes.
assert isinstance(1, (str, tuple, int))
assert not isinstance("x", (tuple, int))
try:
    isinstance(1, [int])
except TypeError:
    pass
else:
    assert False, "isinstance accepted a list"

doc = "finished"
