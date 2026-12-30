# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 32 (PEP 810 lazy import syntax).
# The golden file internal/pytypes/tests/lazy_import_syntax_golden.txt is generated from
# CPython 3.15.2 and verified byte-identical under CPython 3.15.3 and
# bin/gpython. The script prints only stable output: compile results, the
# SyntaxError message and the four position attributes, and the runtime
# values of the lazy import forms.

lazy import math

print("runtime_lazy_import", type(math).__name__, math.sqrt(16))

lazy from math import sqrt

print("runtime_lazy_from", sqrt(9))

lazy import math as m

print("runtime_lazy_as", m.sqrt(25))

lazy = 7
print("runtime_lazy_name", lazy)


def check(label, src):
    try:
        compile(src, "<lazy>", "exec")
    except SyntaxError as e:
        print(label, "ERR", e.args[0], e.lineno, e.offset, e.end_lineno, e.end_offset)
    else:
        print(label, "OK")


VALID = [
    ("lazy_import", "lazy import os"),
    ("lazy_import_as", "lazy import os as o"),
    ("lazy_import_multi", "lazy import os, sys"),
    ("lazy_import_dotted", "lazy import os.path"),
    ("lazy_from", "lazy from os import path"),
    ("lazy_from_as", "lazy from os import path as p"),
    ("lazy_from_multi", "lazy from os import path, sep"),
    ("lazy_from_dot", "lazy from . import x"),
    ("lazy_from_dot_name", "lazy from .os import x"),
    ("lazy_from_dotdot", "lazy from .. import x"),
    ("plain_import", "import os"),
    ("plain_from", "from os import path"),
    ("plain_from_star", "from os import *"),
    ("lazy_in_if", "if 1:\n    lazy import os\n"),
    ("lazy_in_for", "for i in []:\n    lazy import os\n"),
    ("lazy_in_while", "while 0:\n    lazy import os\n"),
    ("lazy_in_with", "with open('/dev/null') as f:\n    lazy import os\n"),
    ("lazy_in_match", "match 1:\n    case 1:\n        lazy import os\n"),
    ("lazy_after_future", "from __future__ import annotations\nlazy import os\n"),
    ("lazy_assign", "lazy = 1"),
    ("import_lazy", "import lazy"),
    ("lazy_attr", "lazy.x = 1"),
    ("lazy_param", "def f(lazy):\n    return lazy"),
    ("lazy_expr", "lazy"),
]

ERRORS = [
    ("err_function", "def f():\n    lazy import os\n"),
    ("err_async_function", "async def f():\n    lazy import os\n"),
    ("err_class", "class C:\n    lazy import os\n"),
    ("err_from_function", "def f():\n    lazy from os import path\n"),
    ("err_from_class", "class C:\n    lazy from os import path\n"),
    ("err_from_dot_function", "def f():\n    lazy from . import x\n"),
    ("err_try_body", "try:\n    lazy import os\nexcept ImportError:\n    pass\n"),
    ("err_except_handler", "try:\n    pass\nexcept ImportError:\n    lazy import os\n"),
    ("err_finally", "try:\n    pass\nfinally:\n    lazy import os\n"),
    ("err_try_finally_body", "try:\n    lazy import os\nfinally:\n    pass\n"),
    ("err_try_else", "try:\n    pass\nexcept ImportError:\n    pass\nelse:\n    lazy import os\n"),
    ("err_try_else_function", "def f():\n    try:\n        pass\n    except ImportError:\n        pass\n    else:\n        lazy import os\n"),
    ("err_try_star", "try:\n    lazy import os\nexcept* ImportError:\n    pass\n"),
    ("err_try_star_handler", "try:\n    pass\nexcept* ImportError:\n    lazy import os\n"),
    ("err_try_star_else", "try:\n    pass\nexcept* ImportError:\n    pass\nelse:\n    lazy import os\n"),
    ("err_from_try", "try:\n    lazy from os import path\nexcept ImportError:\n    pass\n"),
    ("err_class_in_try", "try:\n    class C:\n        lazy import os\nfinally:\n    pass\n"),
    ("err_def_in_try", "try:\n    def f():\n        lazy import os\nfinally:\n    pass\n"),
    ("err_try_in_function", "def f():\n    try:\n        lazy import os\n    except ImportError:\n        pass\n"),
    ("err_class_in_function", "def f():\n    class C:\n        lazy from os import path\n"),
    ("err_lazy_star", "lazy from os import *\n"),
    ("err_lazy_star_function", "def f():\n    lazy from os import *\n"),
    ("err_lazy_star_class", "class C:\n    lazy from os import *\n"),
    ("err_lazy_star_try", "try:\n    lazy from os import *\nexcept ImportError:\n    pass\n"),
    ("err_multiple_names", "def f():\n    lazy import a, b\n"),
    ("err_comment", "def f():\n    lazy import os  # hi\n"),
    ("err_semicolon", "def f():\n    lazy import os; pass\n"),
    ("err_multiline", "def f():\n    lazy from os import (\n        path,\n    )\n"),
    ("err_backslash", "def f():\n    lazy import \\\n        os\n"),
    ("err_multinames_backslash", "def f():\n    lazy import os, \\\n        sys\n"),
    ("err_lazy_star_comment", "lazy from os import *  # hi\n"),
    ("err_from_lazy", "from os lazy import path\n"),
    ("err_from_dot_lazy", "from .os lazy import path\n"),
    ("err_from_short_lazy", "from x lazy import y\n"),
]

for label, src in VALID:
    check(label, src)
for label, src in ERRORS:
    check(label, src)

doc = "finished"
