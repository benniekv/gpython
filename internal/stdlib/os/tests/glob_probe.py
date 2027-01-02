# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
# Golden output generated from CPython 3.15.3; byte-identical under python3.15 and bin/gpython.
"""Differential probe for phase 63 glob and fnmatch."""
import fnmatch
import glob
import os
import re
import shutil
import tempfile

print("counts", len(dir(glob)), len(dir(fnmatch)))
print("glob_public", sorted(n for n in dir(glob) if not n.startswith("__")))
print("fnmatch_public", sorted(n for n in dir(fnmatch) if not n.startswith("__")))
print("fnmatch", fnmatch.fnmatch("foo.py", "*.py"), fnmatch.fnmatch("FOO.py", "*.py"),
      fnmatch.fnmatchcase("FOO.py", "*.py"), fnmatch.fnmatchcase("foo.py", "*.py"),
      fnmatch.filter(["a.py", "b.txt", "c.py"], "*.py"),
      fnmatch.filterfalse(["a.py", "b.txt", "c.py"], "*.py"))
for pat in ["*", "?", "[abc]", "[!abc]", "[a-z]", "*.py", "a?b", "[[]"]:
    print("translate", pat, fnmatch.translate(pat))
print("translate_eq", fnmatch.translate("*.py") == "(?s:.*\\.py)\\z")
print("fmatch", bool(re.match(fnmatch.translate("*.py"), "foo.py")))

orig_cwd = os.getcwd()
d = tempfile.mkdtemp(prefix="p63-glob-")
try:
    for name in ["a.py", "b.py", "c.txt", ".hidden", "sub/d.py", "sub/e.txt", "sub/.h"]:
        path = os.path.join(d, name)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        open(path, "w").write("x")
    os.chdir(d)
    print("glob", sorted(glob.glob("*.py")), sorted(glob.glob("?.py")),
          sorted(glob.glob("*.txt")), sorted(glob.glob(".*")))
    print("glob_abs", sorted(os.path.basename(x) for x in glob.glob(os.path.join(d, "*.py"))))
    print("glob_sub", sorted(glob.glob("sub/*")))
    print("glob_rec", sorted(glob.glob("**/*.py", recursive=True)))
    print("glob_rec_txt", sorted(glob.glob("**/*.txt", recursive=True)))
    print("glob_root", sorted(glob.glob("*.py", root_dir="sub")),
          sorted(glob.glob("*/d.py", root_dir=d)))
    print("glob_escape", sorted(glob.glob(glob.escape("a.py"))))
    print("glob_bytes", sorted(glob.glob(b"*.py")))
    print("iglob", sorted(glob.iglob("*.txt")))
    print("glob_none", sorted(glob.glob("nomatch*")))
    print("glob_has_magic", glob.has_magic("a*b"), glob.has_magic("abc"))
    print("glob_magic_check", glob.escape("a[b]c"))
finally:
    os.chdir(orig_cwd)
    shutil.rmtree(d, ignore_errors=True)
print("DONE")
