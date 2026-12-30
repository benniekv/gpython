# The meta path, path hooks, path importer cache and
# importlib.invalidate_caches(), tested against CPython 3.15.
#
# Temp-dir fixtures for FileFinder.find_spec, the meta path callback order
# for a two-level package and .pth processing live in internal/python/meta_path_test.go;
# this test must produce identical output under CPython and gpython and
# therefore touches no files.
import sys
import os
import importlib

# sys.meta_path is a list with the three default finders in CPython's order.
assert isinstance(sys.meta_path, list)
assert len(sys.meta_path) == 3
meta_names = [getattr(f, "__name__", type(f).__name__) for f in sys.meta_path]
assert meta_names == ["BuiltinImporter", "FrozenImporter", "PathFinder"]

builtin_importer = sys.meta_path[0]
frozen_importer = sys.meta_path[1]
path_finder = sys.meta_path[2]

# BuiltinImporter.find_spec returns a built-in spec for sys and None for a
# missing module. FrozenImporter and PathFinder return None for a missing
# module too.
spec = builtin_importer.find_spec("sys")
assert spec.name == "sys"
assert spec.loader is builtin_importer
assert spec.origin == "built-in"
assert builtin_importer.find_spec("nosuch_meta_path_mod") is None
assert frozen_importer.find_spec("nosuch_meta_path_mod") is None
assert path_finder.find_spec("nosuch_meta_path_mod", None, None) is None

# sys.path_hooks holds the FileFinder path hook (CPython also has the
# zipimport hook first; gpython has only the FileFinder hook, so the last
# entry is the one to exercise).
assert isinstance(sys.path_hooks, list)
assert len(sys.path_hooks) >= 1
path_hook = sys.path_hooks[-1]
assert type(path_hook).__name__ == "function"

finder = path_hook(os.getcwd())
assert type(finder).__name__ == "FileFinder"
assert finder.path == os.getcwd()
assert repr(finder) == "FileFinder(" + repr(os.getcwd()) + ")"
assert hasattr(finder, "find_spec")
assert hasattr(finder, "invalidate_caches")
assert finder.invalidate_caches() is None

# The hook rejects a path that is not a directory with CPython's ImportError.
try:
    path_hook(__file__)
    assert False
except ImportError as e:
    assert str(e) == "only directories are supported"

# sys.path_importer_cache is a dict and can be read and written.
assert isinstance(sys.path_importer_cache, dict)
sys.path_importer_cache["meta_path_cache_probe"] = None
assert "meta_path_cache_probe" in sys.path_importer_cache
assert sys.path_importer_cache["meta_path_cache_probe"] is None
del sys.path_importer_cache["meta_path_cache_probe"]
assert "meta_path_cache_probe" not in sys.path_importer_cache


# A finder inserted into sys.meta_path is consulted with find_spec(name,
# path, target); for a top-level module path and target are None.
class Tracer:
    def __init__(self):
        self.seen = []

    def find_spec(self, name, path=None, target=None):
        self.seen.append((name, path, target))
        return None


tracer = Tracer()
sys.meta_path.insert(0, tracer)
try:
    try:
        __import__("nosuch_meta_path_probe")
        assert False
    except ModuleNotFoundError:
        pass
    assert tracer.seen == [("nosuch_meta_path_probe", None, None)]
finally:
    sys.meta_path.remove(tracer)
assert tracer not in sys.meta_path


# importlib.invalidate_caches() calls invalidate_caches() on every finder
# in sys.meta_path that has one, and PathFinder's invalidate_caches() drops
# relative path keys (and None finders) from sys.path_importer_cache.
calls = []


class Inv:
    def find_spec(self, name, path=None, target=None):
        return None

    def invalidate_caches(self):
        calls.append("inv")


inv = Inv()
sys.meta_path.insert(0, inv)
sys.path_importer_cache["relative_meta_probe"] = None
try:
    assert importlib.invalidate_caches() is None
finally:
    sys.meta_path.remove(inv)
assert calls == ["inv"]
assert "relative_meta_probe" not in sys.path_importer_cache

doc = "finished"
