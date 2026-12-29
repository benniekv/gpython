# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Import opcodes: IMPORT_NAME plain and aliased forms, IMPORT_FROM
# attributes and the sys.modules fallback (including a None entry), missing
# attribute error texts and attributes, IMPORT_STAR with and without
# __all__, imports inside a function and try block, and the __spec__ of
# imported modules.
import sys
import importlib

# A plain ImportError defaults name, path and name_from to None.
_plain = ImportError()
assert _plain.name is None
assert _plain.path is None
assert _plain.name_from is None

# IMPORT_NAME binds the module for a plain and an aliased import.
import math
import math as maths
assert maths is math
assert __import__("math") is math

# IMPORT_FROM finds an existing attribute.
from sys import path as imported_path
assert imported_path is sys.path

# IMPORT_FROM falls back to sys.modules when getattr fails.
sys.modules["sys.__fallback_mod__"] = sys
from sys import __fallback_mod__
assert __fallback_mod__ is sys
del sys.modules["sys.__fallback_mod__"]

# The fallback uses a None entry as-is, matching CPython 3.15.
sys.modules["sys.__fallback_none__"] = None
from sys import __fallback_none__
assert __fallback_none__ is None
del sys.modules["sys.__fallback_none__"]

# A missing attribute raises the 3.15 ImportError with name, path and
# name_from.
try:
    from sys import nosuchattr_opcodes
    assert False
except ImportError as e:
    assert type(e).__name__ == "ImportError"
    assert str(e) == "cannot import name 'nosuchattr_opcodes' from 'sys' (unknown location)"
    assert e.name == "sys"
    assert e.path is None
    assert e.name_from == "nosuchattr_opcodes"

# IMPORT_STAR without __all__ copies public names only.
from libtest import *
assert assertRaises is not None
assert assertRaisesText is not None

# IMPORT_NAME inside a function and a try block (mode 2) still imports.
def import_in_function():
    import time
    return time
assert import_in_function() is __import__("time")
try:
    import binascii
except ImportError:
    assert False

# importlib.import_module and __import__ return a module with its spec.
m = importlib.import_module("sys")
assert m is sys
assert m.__spec__.name == "sys"
assert __import__("sys").__spec__.name == "sys"

# IMPORT_STAR on a non-module object with neither __all__ nor __dict__.
import builtins
orig_import = builtins.__import__
builtins.__import__ = lambda *args, **kwargs: 42
try:
    try:
        from fake_star_mod import *
        assert False
    except ImportError as e:
        assert str(e) == "from-import-* object has no __dict__ and no __all__"
finally:
    builtins.__import__ = orig_import

# IMPORT_STAR uses __all__ when the module defines it.
math.__all__ = ["sqrt"]
try:
    from math import *
    assert sqrt(4) == 2.0
    assert "cos" not in globals()
finally:
    del math.__all__

doc = "finished"
