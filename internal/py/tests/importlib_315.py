# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# CPython 3.15 importlib package carried as source (phase 16).
#
# This test is run under both python3.15 and gpython; stdout must be
# identical. It avoids printing absolute __file__ paths and Python function
# type names, which differ between the two interpreters.
import _imp
import importlib
import importlib.abc
import importlib.machinery
import importlib.util
import sys

print("all", importlib.__all__)
print("import_module", importlib.import_module("sys") is sys)
print("invalidate", importlib.invalidate_caches() is None)
print("reload_sys", importlib.reload(sys) is sys)
spec = importlib.util.find_spec("sys")
print("find_spec", type(spec).__name__, spec.name, spec.origin)
print("loader_name", importlib.machinery.SourceFileLoader.__name__)
print("abc_loader", importlib.abc.Loader.__name__)
print("abc_all", importlib.abc.__all__)
print("machinery_all", importlib.machinery.__all__)
print("util_all", importlib.util.__all__)
print("source_suffixes", importlib.machinery.SOURCE_SUFFIXES)
print("bytecode_suffixes", importlib.machinery.BYTECODE_SUFFIXES)
print("machinery_suffixes", importlib.machinery.all_suffixes()[:2])
print("util_magic", importlib.util.MAGIC_NUMBER == b"R\x0e\r\n")
print("resolve", importlib.util.resolve_name(".b", "a"))
print("cache", importlib.util.cache_from_source("/tmp/x.py"))
print("source", importlib.util.source_from_cache("/tmp/__pycache__/x.cpython-315.pyc"))
print("decode", importlib.util.decode_source(b"x=1\n"))
print("source_hash_same", importlib.util.source_hash(b"abc") == importlib.util.source_hash(b"abc"))
print("pathfinder", importlib.machinery.PathFinder is sys.meta_path[2])
print("builtin_importer", importlib.machinery.BuiltinImporter is sys.meta_path[0])
print("frozen_importer", importlib.machinery.FrozenImporter is sys.meta_path[1])
print("importlib_spec",
      importlib.__spec__.name,
      importlib.__spec__.has_location,
      importlib.__spec__.origin.endswith("/importlib/__init__.py"))
print("importlib_file_matches", importlib.__file__ == importlib.__spec__.origin)
print("abc_file", importlib.abc.__file__.endswith("/importlib/abc.py"))
print("util_file", importlib.util.__file__.endswith("/importlib/util.py"))
print("machinery_file", importlib.machinery.__file__.endswith("/importlib/machinery.py"))
print("imp",
      type(_imp.extension_suffixes()).__name__ == "list",
      _imp.lock_held(),
      _imp.is_builtin("sys") != 0,
      _imp.is_builtin("importlib") == 0)
print("imp_frozen", _imp.is_frozen("importlib"), _imp.find_frozen("importlib"))
print("imp_token", _imp.pyc_magic_number_token)
print("imp_hash", _imp.source_hash(0, b"abc") == _imp.source_hash(0, b"abc"))
print("abc_loader_create", importlib.abc.Loader.create_module(None, None))


class L(importlib.abc.Loader):
    def create_module(self, spec):
        return None

    def exec_module(self, module):
        pass


spec2 = importlib.util.spec_from_loader("myx", L())
mod = importlib.util.module_from_spec(spec2)
print("module_from_spec", mod.__name__, spec2.name)


class I(importlib.abc.InspectLoader):
    def get_source(self, fullname):
        return "x = 42"

    def get_code(self, fullname):
        return compile("x = 42", "<i>", "exec")

    def get_filename(self, fullname):
        return "/tmp/myx.py"


i = I()
i.exec_module(mod)
print("exec_module", mod.x)
importlib.abc.InspectLoader.exec_module(i, mod)
print("exec_module_class", mod.x)

import _frozen_importlib_external


class J(_frozen_importlib_external._LoaderBasics):
    def get_filename(self, fullname):
        return "/tmp/pkg/__init__.py"


j = J()
print("is_package", j.is_package("pkg"), j.is_package("__init__"))
print("create_module", j.create_module(None))

doc = "finished"
