"""Differential probe for phase 56 contextlib against CPython 3.15.3.

Covers closing, suppress, nullcontext, contextmanager (yield, exception and
rethrow paths), redirect_stdout, ExitStack callbacks/push/pop_all,
AbstractContextManager abstraction and ContextDecorator. Golden generated
from python3.15 (CPython 3.15.3).
"""

import contextlib
import sys

def show(label, fn):
    try:
        v = fn()
        print(label, repr(v))
    except Exception as e:
        print(label, type(e).__name__, str(e))

class R:
    def __init__(self): self.closed = False
    def close(self): self.closed = True
r = R()
with contextlib.closing(r) as x:
    print("closing same", x is r, r.closed)
print("closing after", r.closed)

with contextlib.suppress(ValueError):
    raise ValueError("gone")
print("suppress done")
try:
    with contextlib.suppress(KeyError):
        raise ValueError("kept")
except Exception as e:
    print("suppress other", type(e).__name__, str(e))

with contextlib.nullcontext(42) as v:
    print("null", v)

log = []
@contextlib.contextmanager
def cm(a):
    log.append("enter")
    try:
        yield a + 1
    finally:
        log.append("exit")
with cm(1) as v:
    log.append(v)
print("cm", log)

@contextlib.contextmanager
def cm2():
    try:
        yield 1
    except ValueError:
        yield 2
with cm2() as v:
    print("cm2 first", v)

try:
    with cm2() as v:
        raise ValueError("x")
except Exception as e:
    print("cm2 err", type(e).__name__, str(e))

@contextlib.contextmanager
def cm3():
    yield 5
try:
    with cm3() as v:
        raise KeyError("boom")
except Exception as e:
    print("cm3 err", type(e).__name__, str(e))

@contextlib.contextmanager
def cm4():
    yield
show("cm no yield", lambda: type(contextlib.contextmanager(lambda: None)()).__name__)

out = []
class W:
    def write(self, s): out.append(s)
    def flush(self): pass
with contextlib.redirect_stdout(W()):
    print("hello")
print("redirect", "".join(out))

order = []
with contextlib.ExitStack() as stack:
    stack.callback(lambda: order.append("cb1"))
    stack.callback(lambda: order.append("cb2"))
    v = stack.enter_context(contextlib.nullcontext("inner"))
    print("stack v", v)
print("stack order", order)

with contextlib.ExitStack() as stack:
    @stack.push
    def cleanup(exc_type, exc, tb):
        order.append("push")
print("push order", order[-1])

with contextlib.ExitStack() as stack:
    stack.callback(lambda: order.append("never"))
    popped = stack.pop_all()
print("pop_all", order.count("never"), type(popped).__name__)

class MyCM(contextlib.AbstractContextManager):
    def __enter__(self): return "mine"
    def __exit__(self, *exc): return False
with MyCM() as m:
    print("mym", m)
show("acm abstract", lambda: contextlib.AbstractContextManager())
show("exitstack inst", lambda: type(contextlib.ExitStack()).__name__)

@contextlib.contextmanager
def cm5():
    yield 1
    yield 2
try:
    with cm5() as v:
        pass
except Exception as e:
    print("cm5 err", type(e).__name__, str(e))

@contextlib.contextmanager
def cm6():
    raise ValueError("early")
try:
    with cm6():
        pass
except Exception as e:
    print("cm6 err", type(e).__name__, str(e))

@contextlib.contextmanager
def cm7():
    try:
        yield
    except GeneratorExit:
        log.append("genexit")
        raise
with cm7():
    pass
# abstract exit
show("decorator", lambda: type(contextlib.ContextDecorator).__name__)
