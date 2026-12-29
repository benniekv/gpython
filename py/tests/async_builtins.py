# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Test the phase 4 builtins aiter, anext, breakpoint, help, copyright,
# credits and license, plus sys.breakpointhook and sys.__breakpointhook__.

import builtins
import sys

# Every phase 4 builtin name is registered in the builtins module.
for name in ("aiter", "anext", "breakpoint", "help", "copyright", "credits", "license"):
    assert hasattr(builtins, name)
    assert getattr(builtins, name) is not None

# help.__doc__ starts with "Define", like CPython 3.15's help.__doc__.
assert help.__doc__[:6] == "Define"

# aiter/anext raise CPython 3.15's TypeError messages for non async objects.
try:
    aiter(5)
except TypeError as e:
    assert str(e) == "'int' object is not an async iterable"
else:
    assert False

try:
    aiter([])
except TypeError as e:
    assert str(e) == "'list' object is not an async iterable"
else:
    assert False

try:
    anext(object())
except TypeError as e:
    assert str(e) == "'object' object is not an async iterator"
else:
    assert False

# breakpoint() calls sys.breakpointhook with *args/**kwargs and returns its
# result. sys.breakpointhook initially is sys.__breakpointhook__.
assert sys.breakpointhook is sys.__breakpointhook__


def hook(*args, **kwargs):
    return (args, kwargs)


old_hook = sys.breakpointhook
sys.breakpointhook = hook
assert breakpoint() == ((), {})
assert breakpoint(1, a=2) == ((1,), {"a": 2})
assert breakpoint(1, 2) == ((1, 2), {})
sys.breakpointhook = old_hook

# Deleting sys.breakpointhook makes breakpoint() raise CPython's RuntimeError.
del sys.breakpointhook
try:
    breakpoint()
except RuntimeError as e:
    assert str(e) == "lost sys.breakpointhook"
else:
    assert False
sys.breakpointhook = old_hook

# The printing builtins return None. sys.stdout is redirected to a sink so
# their text is discarded: CPython's pydoc text and gpython's help text differ,
# so printing it would make the differential test disagree.
class Sink:
    def write(self, s):
        pass


old_stdout = sys.stdout
sys.stdout = Sink()
try:
    assert help(len) is None
    assert copyright() is None
    assert credits() is None
    assert license() is None
finally:
    sys.stdout = old_stdout

doc = "finished"
