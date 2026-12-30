# Import pipeline behaviours shared by CPython 3.15 and gpython.
#
# Temp-dir probes that need files on disk live in internal/python/import_pipeline_test.go.
import sys
import importlib

# A script run as a file has no package and no spec.
assert __name__ == "__main__"
assert __package__ is None
assert __spec__ is None

# sys.modules is the live module cache.
assert "sys" in sys.modules
assert sys.modules["sys"] is sys
assert sys.modules.get("sys") is sys

# Missing top-level module: ModuleNotFoundError, ImportError subclass, .name.
try:
    __import__("nosuchmod_xyz")
    assert False
except ModuleNotFoundError as e:
    assert str(e) == "No module named 'nosuchmod_xyz'"
    assert e.name == "nosuchmod_xyz"
    assert e.path is None
    assert isinstance(e, ImportError)

# A failed import leaves no sys.modules entry.
assert "nosuchmod_xyz" not in sys.modules

# Missing attribute of a builtin module: ImportError with unknown location.
try:
    from sys import nosuchattr
    assert False
except ImportError as e:
    assert type(e).__name__ == "ImportError"
    assert str(e) == "cannot import name 'nosuchattr' from 'sys' (unknown location)"
    assert e.name == "sys"
    assert e.path is None

# Importing a child of a non-package builtin: not a package error.
try:
    import sys.sub
    assert False
except ModuleNotFoundError as e:
    assert str(e) == "No module named 'sys.sub'; 'sys' is not a package"
    assert e.name == "sys.sub"

# Relative import from a top-level script.
try:
    from . import x
    assert False
except ImportError as e:
    assert type(e).__name__ == "ImportError"
    assert str(e) == "attempted relative import with no known parent package"
    assert e.name is None

# Relative import beyond the top-level package.
try:
    __import__("x", {"__package__": "pkg", "__name__": "pkg.mod"}, {}, [], 2)
    assert False
except ImportError as e:
    assert str(e) == "attempted relative import beyond top-level package"

# __import__ return rule for a single-component module.
assert __import__("sys") is sys
assert __import__("sys", {}, {}, []) is sys
assert __import__("sys", {}, {}, ["nosuchattr"]) is sys

# globals is ignored when level == 0 and locals is always ignored.
assert __import__("sys", {"__name__": 1, "__package__": 0}, {}, []) is sys
assert __import__("sys", {}, {"unused": 1}, []) is sys

# from X import Y succeeds when X already has the attribute.
from sys import path as imported_path
assert imported_path is sys.path

# A non-string fromlist item on a package raises the CPython TypeError text.
try:
    __import__("importlib", {}, {}, (1,))
    assert False
except TypeError as e:
    assert str(e) == "Item in ``from list'' must be str, not int"

# importlib.import_module goes through the same pipeline.
assert importlib.__package__ == "importlib"
assert importlib.import_module("sys") is sys
assert importlib.import_module("sys", package=None) is sys
try:
    importlib.import_module("nosuchmod_xyz")
    assert False
except ModuleNotFoundError as e:
    assert str(e) == "No module named 'nosuchmod_xyz'"
    assert e.name == "nosuchmod_xyz"

doc = "finished"
