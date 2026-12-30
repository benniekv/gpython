# Module object model and ModuleSpec, tested from Python against CPython 3.15.
#
# The file-module case (a source module with a SourceFileLoader spec) needs a
# file on disk and lives in internal/python/spec_test.go; this test covers the builtin sys
# module, the importlib module and the ModuleSpec surface reachable from them.
import sys
import importlib

# sys is a builtin module: BuiltinImporter class, origin built-in, no __file__.
assert type(sys).__name__ == "module"
assert type(sys.__spec__).__name__ == "ModuleSpec"
assert sys.__name__ == "sys"
assert sys.__package__ == ""
assert type(sys.__loader__).__name__ == "type"
assert sys.__loader__.__name__ == "BuiltinImporter"
assert repr(sys.__loader__) == "<class '_frozen_importlib.BuiltinImporter'>"
assert sys.__spec__.name == "sys"
assert sys.__spec__.parent == ""
assert sys.__spec__.origin == "built-in"
assert sys.__spec__.loader is sys.__loader__
assert type(sys.__spec__.loader).__name__ == "type"
assert sys.__spec__.has_location is False
assert sys.__spec__._set_fileattr is False
assert sys.__spec__.submodule_search_locations is None
assert sys.__spec__.loader_state is None
assert sys.__spec__.cached is None
assert len(sys.__spec__._uninitialized_submodules) == 0
assert repr(sys.__spec__) == (
    "ModuleSpec(name='sys', loader=<class '_frozen_importlib.BuiltinImporter'>,"
    " origin='built-in')"
)
assert not hasattr(sys, "__file__")
assert not hasattr(sys, "__path__")
assert not hasattr(sys, "__cached__")
assert type(sys.__doc__).__name__ == "str"

# importlib: the spec type, name, package and __path__; origin and loader
# differ between CPython 3.15's source importlib package and gpython's frozen
# bootstrap in phase 10, so they are not asserted here.
assert type(importlib.__spec__).__name__ == "ModuleSpec"
assert importlib.__name__ == "importlib"
assert importlib.__package__ == "importlib"
assert importlib.__spec__.name == "importlib"
assert importlib.__spec__.parent == "importlib"
assert hasattr(importlib, "__path__")
assert type(importlib.__path__).__name__ == "list"
assert not hasattr(importlib, "__cached__")
assert hasattr(importlib, "__doc__")
assert type(importlib.__doc__).__name__ == "str"
assert type(importlib.__builtins__).__name__ == "dict"

doc = "finished"
