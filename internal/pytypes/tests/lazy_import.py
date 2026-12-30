# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# PEP 810 lazy import runtime: the sys surface (get/set_lazy_imports,
# get/set_lazy_imports_filter, sys.lazy_modules), the CPython 3.15 validation
# texts for bad arguments, lazy module bindings created by mode "all", the
# resolution of a lazy proxy on name load, IMPORT_FROM through a lazy proxy,
# and the filter callback forcing an eager import. Every assertion is measured
# against python3.15 3.15.3 and holds identically under gpython.
import sys

# sys.lazy_imports does not exist in CPython 3.15.3; the surface is
# get_lazy_imports, get_lazy_imports_filter, set_lazy_imports,
# set_lazy_imports_filter and lazy_modules.
assert hasattr(sys, "set_lazy_imports")
assert hasattr(sys, "set_lazy_imports_filter")
assert hasattr(sys, "get_lazy_imports")
assert hasattr(sys, "get_lazy_imports_filter")
assert hasattr(sys, "lazy_modules")
assert not hasattr(sys, "lazy_imports")
assert type(sys.lazy_modules).__name__ == "set"
assert sys.get_lazy_imports() == "normal"
assert sys.get_lazy_imports_filter() is None


def check_error(exc_type, text, fn, *args, **kwargs):
    try:
        fn(*args, **kwargs)
    except Exception as e:
        assert type(e).__name__ == exc_type.__name__, (type(e).__name__, exc_type.__name__)
        assert str(e) == text, (str(e), text)
    else:
        assert False, "no error raised, wanted %s: %s" % (exc_type.__name__, text)


check_error(TypeError, "mode must be a string: 'normal' or 'all'",
            sys.set_lazy_imports, True)
check_error(TypeError, "mode must be a string: 'normal' or 'all'",
            sys.set_lazy_imports, None)
check_error(ValueError, "mode must be 'normal' or 'all'",
            sys.set_lazy_imports, "eager")
check_error(TypeError, "set_lazy_imports() missing required argument 'mode' (pos 1)",
            sys.set_lazy_imports)
check_error(TypeError, "set_lazy_imports() takes at most 1 argument (2 given)",
            sys.set_lazy_imports, "normal", "all")
assert sys.set_lazy_imports("normal") is None
assert sys.get_lazy_imports() == "normal"
assert sys.set_lazy_imports(mode="all") is None
assert sys.get_lazy_imports() == "all"
assert sys.set_lazy_imports("normal") is None

check_error(ValueError, "filter provided but is not callable",
            sys.set_lazy_imports_filter, True)
check_error(ValueError, "filter provided but is not callable",
            sys.set_lazy_imports_filter, 1)
check_error(TypeError,
            "set_lazy_imports_filter() missing required argument 'filter' (pos 1)",
            sys.set_lazy_imports_filter)
check_error(TypeError, "set_lazy_imports_filter() takes at most 1 argument (2 given)",
            sys.set_lazy_imports_filter, None, None)


def returning_true(a, b, c):
    return True


assert sys.set_lazy_imports_filter(returning_true) is None
assert sys.get_lazy_imports_filter() is returning_true
assert sys.set_lazy_imports_filter(None) is None
assert sys.get_lazy_imports_filter() is None

check_error(TypeError, "sys.get_lazy_imports() takes no arguments (1 given)",
            sys.get_lazy_imports, 1)
check_error(TypeError, "sys.get_lazy_imports_filter() takes no keyword arguments",
            sys.get_lazy_imports_filter, x=1)

# Mode "all" makes a module-scope import lazy: the binding is a LazyImport
# proxy, sys.modules does not hold the module, and sys.lazy_modules lists it.
# tempfile is not imported by earlier test files or by interpreter startup,
# and its name does not collide with a test file in this directory.
sys.set_lazy_imports("all")
import tempfile
assert type(globals()["tempfile"]).__name__ == "lazy_import"
assert repr(globals()["tempfile"]) == "<lazy_import 'tempfile'>"
assert "tempfile" not in sys.modules
assert "tempfile" in sys.lazy_modules

# Loading the name resolves the proxy and replaces the binding with the
# module, which lands in sys.modules and leaves sys.lazy_modules.
tempfile_module = tempfile
assert type(tempfile_module).__name__ == "module"
assert type(globals()["tempfile"]).__name__ == "module"
assert globals()["tempfile"] is tempfile_module
assert sys.modules["tempfile"] is tempfile_module
assert "tempfile" not in sys.lazy_modules
assert tempfile_module.gettempdir is not None

# IMPORT_FROM through a lazy proxy resolves the module and performs the
# attribute lookup. The module lands in sys.modules; the fromlist entries
# leave sys.lazy_modules.
from array import array
assert array is not None
assert "array" in sys.modules
assert "array" not in sys.lazy_modules
assert "array.array" not in sys.lazy_modules

# A filter returning False forces the eager import path.
sys.set_lazy_imports("normal")


def force_eager(a, b, c):
    return False


assert sys.set_lazy_imports_filter(force_eager) is None
assert sys.set_lazy_imports("all") is None
import glob
assert type(globals()["glob"]).__name__ == "module"
assert "glob" in sys.modules
assert "glob" not in sys.lazy_modules
assert sys.set_lazy_imports_filter(None) is None
assert sys.set_lazy_imports("normal") is None

doc = "finished"
