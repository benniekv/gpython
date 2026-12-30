# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 26 async and await (PEP 492, 525, 530):
# coroutine objects and their properties, await chains and suspension on a
# custom awaitable, throw/close and GeneratorExit handling, async generators
# with asend/__anext__/athrow/aclose, async for, async with, async
# comprehensions, async generator expressions, the async iteration builtins
# aiter/anext, and the async misuse SyntaxErrors. The output is compared
# byte-for-byte with CPython 3.15 (internal/pytypes/tests/async_await_golden.txt).

def result_of(label, fn):
    try:
        r = fn()
        print(label, "=>", repr(r))
    except BaseException as e:
        print(label, "!!", type(e).__name__, repr(str(e)), repr(getattr(e, "value", "<none>")))

# ------------------------------------------------------------ coroutine basics
async def empty():
    pass

async def add(a, b=2):
    return a + b

c = empty()
print("coro type:", type(c).__name__, c.__name__, c.cr_code.co_name,
      c.cr_frame is not None, c.cr_running, c.cr_await)
result_of("coro send nonnone", lambda: c.send(5))
result_of("coro finish", lambda: c.send(None))
print("coro closed frame:", c.cr_frame)
result_of("coro send closed", lambda: c.send(None))
result_of("coro close closed", lambda: c.close())

c = add(3)
try:
    c.send(None)
except StopIteration as e:
    print("coro add", e.value)
c = add(3)
result_of("coro add finish", lambda: c.send(None))

c = empty()
aw = c.__await__()
print("wrapper type:", type(aw).__name__)
result_of("wrapper send nonnone", lambda: aw.send(5))
result_of("wrapper finish", lambda: aw.send(None))
c = empty()
aw = c.__await__()
result_of("wrapper close", lambda: aw.close())
result_of("wrapper send closed", lambda: aw.send(None))
c = empty()
result_of("close fresh", lambda: c.close())
print("close fresh frame:", c.cr_frame)

# ------------------------------------------------------------- await and ticks
class Tick:
    def __init__(self, n):
        self.n = n
        self.i = 0
    def __await__(self):
        print("Tick await")
        return self
    def __iter__(self):
        return self
    def __next__(self):
        return self.send(None)
    def send(self, v):
        print("Tick send", repr(v), self.i)
        if self.i < self.n:
            self.i += 1
            return ("yield", self.i, v)
        raise StopIteration(("done", self.i, v))
    def throw(self, *args):
        print("Tick throw", len(args), type(args[0]).__name__)
        if isinstance(args[0], BaseException):
            raise args[0]
        raise ValueError("thrown")

async def uses_tick():
    print("uses_tick start")
    r = await Tick(2)
    print("uses_tick got", r)
    return r

c = uses_tick()
for i in range(4):
    try:
        arg = None if i == 0 else "s" + str(i)
        v = c.send(arg)
        print("send returned", repr(v), "cr_await", type(c.cr_await).__name__)
    except StopIteration as e:
        print("stop value", repr(e.value))
        break
    except BaseException as e:
        print("raised", type(e).__name__, repr(str(e)))
        break

async def tiny(v):
    return v + 1

async def sub(v):
    print("sub start", v)
    r = await tiny(v)
    print("sub got", r)
    return r * 10

async def chain():
    x = await sub(1)
    print("chain got", x)
    return x + 1

c = chain()
try:
    print("chain result", c.send(None))
except StopIteration as e:
    print("chain stop", e.value)

# await errors
async def bad_await(x):
    return await x

class BadAwait:
    def __await__(self):
        return 5

class RaisesAwait:
    def __await__(self):
        raise ValueError("from await")

for label, obj in (("int", 1), ("none", None), ("badret", BadAwait()), ("raises", RaisesAwait())):
    c = bad_await(obj)
    try:
        c.send(None)
    except BaseException as e:
        print("await", label, type(e).__name__, repr(str(e)))

# --------------------------------------------------- throw/close/cr_running
async def catcher():
    try:
        await Tick(1)
    except ValueError as e:
        print("caught", type(e).__name__, str(e))
        return "caught"
    finally:
        print("catcher finally")

c = catcher()
print("catcher first", c.send(None))
try:
    c.throw(ValueError("boom"))
except StopIteration as e:
    print("catcher throw stop", e.value)

async def close_me():
    try:
        await Tick(1)
    except GeneratorExit:
        print("close_me GeneratorExit")
        raise
    finally:
        print("close_me finally")

c = close_me()
print("close_me first", c.send(None))
r = c.close()
print("close_me ret", r, c.cr_frame)

async def close_return():
    try:
        await Tick(1)
    except GeneratorExit:
        print("close_return caught")
        return "bad"

c = close_return()
print("close_return first", c.send(None))
result_of("close_return ret", lambda: c.close())

async def close_yield():
    try:
        await Tick(1)
    except GeneratorExit:
        print("close_yield awaits")
        return await Tick(1)

c = close_yield()
print("close_yield first", c.send(None))
result_of("close_yield close", lambda: c.close())
print("close_yield frame alive", c.cr_frame is not None)

async def reenter():
    print("reenter running", holder.cr_running)
    try:
        holder.send(None)
    except BaseException as e:
        print("reenter err", type(e).__name__, repr(str(e)))
    return 4

holder = reenter()
try:
    print("reenter stop", holder.send(None))
except StopIteration as e:
    print("reenter stop", e.value)

# -------------------------------------------------------------- async generator
async def ag():
    print("ag start")
    x = yield 1
    print("ag got", x)
    y = yield 2
    print("ag got2", y)
    return

g = ag()
print("ag type", type(g).__name__, g.__name__, g.ag_running, g.ag_frame is not None)
def drive(label, aw):
    try:
        r = aw.send(None)
        print(label, "yielded", repr(r))
    except StopIteration as e:
        print(label, "stop", repr(e.value))
    except BaseException as e:
        print(label, "err", type(e).__name__, repr(str(e)))

drive("a1", g.__anext__())
drive("a2", g.asend("hello"))
drive("a3", g.asend("world"))
drive("a4", g.__anext__())
print("ag frame after", g.ag_frame)
drive("a5", g.__anext__())

async def agfresh():
    yield 1

g = agfresh()
result_of("asend fresh nonnone", lambda: g.asend(5).send(None))
result_of("anext fresh nonnone", lambda: g.__anext__().send(5))
result_of("athrow fresh", lambda: g.athrow(ValueError("fresh")).send(None))
print("ag fresh closed", g.ag_frame is None)

g = agfresh()
a = g.__anext__()
result_of("asend yield", lambda: a.send(None))
result_of("asend reuse", lambda: a.send(None))
result_of("asend throw done", lambda: a.throw(ValueError("x")))
result_of("asend close done", lambda: a.close())

async def agcatch():
    try:
        yield 1
    except ValueError as e:
        print("agcatch caught", str(e))
        yield 2

g = agcatch()
result_of("agcatch first", lambda: g.__anext__().send(None))
result_of("agcatch athrow", lambda: g.athrow(ValueError("v")).send(None))
result_of("agcatch end", lambda: g.__anext__().send(None))

async def agclose():
    try:
        yield 1
    except GeneratorExit:
        print("agclose GeneratorExit")
        raise
    finally:
        print("agclose finally")

g = agclose()
result_of("agclose first", lambda: g.__anext__().send(None))
result_of("agclose aclose", lambda: g.aclose().send(None))
result_of("agclose again", lambda: g.aclose().send(None))
result_of("agclose next", lambda: g.__anext__().send(None))

async def agignore():
    try:
        yield 1
    except GeneratorExit:
        print("agignore yield")
        yield 2

g = agignore()
result_of("agignore first", lambda: g.__anext__().send(None))
result_of("agignore aclose", lambda: g.aclose().send(None))

g = agcatch()
result_of("agcatch first2", lambda: g.__anext__().send(None))
h = g.athrow(ValueError("v"))
result_of("athrow h", lambda: h.send(None))
result_of("athrow reuse", lambda: h.send(None))

async def agrunning():
    print("agrunning inside", g3.ag_running)
    for label, fn in (
        ("asend", lambda: g3.asend(None)),
        ("anext", lambda: g3.__anext__()),
        ("athrow", lambda: g3.athrow(ValueError("r"))),
        ("aclose", lambda: g3.aclose()),
    ):
        try:
            fn().send(None)
        except BaseException as e:
            print("running", label, type(e).__name__, repr(str(e)))
    yield 7

g3 = agrunning()
result_of("agrunning step", lambda: g3.__anext__().send(None))
print("agrunning after", g3.ag_running)

# ------------------------------------------------------------------- async for
class AI:
    def __init__(self, items):
        self.items = items
        self.i = 0
    def __aiter__(self):
        return self
    async def __anext__(self):
        if self.i >= len(self.items):
            raise StopAsyncIteration
        v = self.items[self.i]
        self.i += 1
        return v

async def loop_break_continue():
    out = []
    async for x in AI([1, 2, 3, 4]):
        if x == 2:
            continue
        if x == 4:
            break
        out.append(x)
    else:
        out.append("else")
    return out

async def loop_else():
    out = []
    async for x in AI([1, 2]):
        out.append(x)
    else:
        out.append("else")
    return out

async def loop_error():
    async for x in AI([1]):
        raise ValueError("body error")

async def bad_async_for(x):
    async for i in x:
        pass

class BadAIter:
    def __aiter__(self):
        return 5

class OnlyAiter:
    def __aiter__(self):
        return self

for label, src in (
    ("loop_break_continue", loop_break_continue),
    ("loop_else", loop_else),
):
    c = src()
    try:
        print(label, c.send(None))
    except StopIteration as e:
        print(label, e.value)

c = loop_error()
try:
    c.send(None)
except BaseException as e:
    print("loop_error", type(e).__name__, repr(str(e)))

for label, obj in (("int", 1), ("list", []), ("bad", BadAIter()), ("noanext", OnlyAiter())):
    c = bad_async_for(obj)
    try:
        c.send(None)
    except BaseException as e:
        print("async for", label, type(e).__name__, repr(str(e)))

# ------------------------------------------------------------------ async with
log = []

class CM:
    async def __aenter__(self):
        log.append("enter")
        return "res"
    async def __aexit__(self, typ, val, tb):
        log.append(("exit", typ.__name__ if typ else None, str(val) if val else None))
        return True

async def with_suppress():
    async with CM() as x:
        log.append(("body", x))
        raise ValueError("boom")
    log.append("after")
    return "ok"

c = with_suppress()
try:
    print("with_suppress", c.send(None))
except StopIteration as e:
    print("with_suppress", e.value)
print("with log", log)

class CMFalse:
    async def __aenter__(self):
        return 1
    async def __aexit__(self, *a):
        return False

async def with_false():
    async with CMFalse():
        raise ValueError("boom")

c = with_false()
try:
    c.send(None)
except BaseException as e:
    print("with_false", type(e).__name__, repr(str(e)))

class CMLog:
    def __init__(self, tag):
        self.tag = tag
    async def __aenter__(self):
        print("enter", self.tag)
        return self.tag
    async def __aexit__(self, *a):
        print("exit", self.tag, a[0].__name__ if a[0] else None)
        return False

async def with_multi():
    async with CMLog("a") as x, CMLog("b") as y:
        print("body values", x, y)
        return y

async def with_break():
    for i in range(3):
        async with CMLog("loop"):
            print("loop body", i)
            if i == 1:
                break
    return "brk"

for label, fn in (("with_multi", with_multi), ("with_break", with_break)):
    c = fn()
    try:
        print(label, c.send(None))
    except StopIteration as e:
        print(label, e.value)

class NoExit:
    async def __aenter__(self):
        return 1

class BadAEnter:
    def __aenter__(self):
        return 1
    async def __aexit__(self, *a):
        return False

async def with_noexit():
    async with NoExit():
        pass

async def with_badaenter():
    async with BadAEnter():
        pass

for label, fn in (("noexit", with_noexit), ("badaenter", with_badaenter)):
    c = fn()
    try:
        c.send(None)
    except BaseException as e:
        print("async with", label, type(e).__name__, repr(str(e)))

# -------------------------------------------------------- async comprehensions
async def sub10(v):
    return v + 10

async def comps():
    print("comp list", [x * 2 async for x in AI([1, 2, 3])])
    print("comp set", sorted({x async for x in AI([1, 2, 2])}))
    print("comp dict", {"k" + str(x): x * x async for x in AI([1, 2])})
    g = (x + 1 async for x in AI([4, 5]))
    print("comp genexp type", type(g).__name__)
    out = []
    async for v in g:
        out.append(v)
    print("comp genexp", out)
    print("comp filtered", [x async for x in AI([1, 2, 3, 4]) if x % 2 == 0])
    print("comp nested", [[y async for y in AI([1, 2])] async for x in AI([0])])
    print("comp await", [await sub10(x) async for x in AI([1, 2])])
    return "compdone"

c = comps()
try:
    print("comps result", c.send(None))
except StopIteration as e:
    print("comps result", e.value)

def make_gen():
    return (x * 2 async for x in AI([3, 4]))

g = make_gen()
print("sync genexpr type", type(g).__name__)

async def consume(g):
    out = []
    async for x in g:
        out.append(x)
    return out

c = consume(g)
try:
    print("sync genexpr", c.send(None))
except StopIteration as e:
    print("sync genexpr", e.value)

# --------------------------------------------------------------- aiter / anext
async def built():
    it = aiter(AI([5, 6]))
    print("aiter type", type(it).__name__)
    print("anext", await anext(it))
    print("anext2", await anext(it))
    print("anext default", await anext(it, "D"))
    print("anext default2", await anext(it, "D"))
    try:
        await anext(it)
    except StopAsyncIteration:
        print("stopasync caught")

c = built()
try:
    c.send(None)
except StopIteration as e:
    print("built result", repr(e.value))

result_of("aiter bad", lambda: aiter(BadAIter()))
result_of("anext noanext", lambda: anext(OnlyAiter()))
result_of("aiter int", lambda: aiter(5))
result_of("anext int", lambda: anext(5))

# PEP 479 conversions inside coroutines and async generators.
async def coro_raises_stop():
    raise StopIteration

c = coro_raises_stop()
result_of("coro stopiteration", lambda: c.send(None))

async def ag_raises_stop():
    raise StopIteration
    yield 1

g = ag_raises_stop()
result_of("ag stopiteration", lambda: g.__anext__().send(None))

async def ag_raises_stopasync():
    raise StopAsyncIteration
    yield 1

g = ag_raises_stopasync()
result_of("ag stopasynciteration", lambda: g.__anext__().send(None))

# ---------------------------------------------------------- compile-time errors
def error_of(label, src):
    try:
        compile(src, "<test>", "exec")
        print(label, "OK")
    except SyntaxError as e:
        msg = getattr(e, "msg", None)
        if msg is None:
            try:
                msg = e.args[0]
            except Exception:
                msg = str(e)
        print(label, type(e).__name__, msg)

error_of("err await module:", "await x")
error_of("err await sync:", "def f():\n    await x")
error_of("err await ok:", "async def f():\n    await x")
error_of("err return asyncgen:", "async def f():\n    yield 1\n    return 2")
error_of("err return async:", "async def f():\n    return 2")
error_of("err asynccomp sync:", "def f():\n    return [x async for x in y]")
error_of("err asyncgenexp sync:", "def f():\n    return (x async for x in y)")
error_of("err asyncfor sync:", "def f():\n    async for x in y:\n        pass")
error_of("err asyncwith sync:", "def f():\n    async with x:\n        pass")
error_of("err asyncfor module:", "async for x in y:\n    pass")
error_of("err asyncwith module:", "async with x:\n    pass")
error_of("err yieldfrom async:", "async def f():\n    yield from x")
error_of("err await nested sync:", "async def f():\n    def g():\n        await x")
error_of("err await target:", "async def f():\n    await = 1")
error_of("err await class:", "class C:\n    await x")
error_of("err await class async:", "async def f():\n    class C:\n        await x")
error_of("err yield lambda async:", "async def f():\n    (lambda: (yield 1))")
error_of("err asyncgen no yield:", "async def f():\n    pass")

doc = "finished"
