# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
# Golden output generated from CPython 3.15.3; byte-identical under python3.15 and bin/gpython.
"""Differential probe for phase 63 posixpath (os.path)."""
import os
import posixpath
import shutil
import sys
import tempfile
import warnings

warnings.simplefilter("ignore", DeprecationWarning)

print("counts", len(dir(posixpath)))
print("public", sorted(n for n in dir(posixpath) if not n.startswith("__")))
print("supports_unicode", posixpath.supports_unicode_filenames)
for p in ["/a/b/c.py", "/a/b/", "a//b///c", "", ".", "..", "//x/y", "///x",
          "a/./b/../c", "foo.tar.gz", ".bashrc", "a.b/c", "."]:
    print("split", repr(p), posixpath.split(p), posixpath.splitdrive(p),
          posixpath.splitext(p), posixpath.dirname(p), posixpath.basename(p),
          posixpath.normpath(p), posixpath.isabs(p))
print("join", posixpath.join("a", "b", "c"), posixpath.join("/a", "/b"),
      posixpath.join("a", "/b"), posixpath.join("a", ""),
      posixpath.join("", "b"), posixpath.join("/"))
print("join_bytes", posixpath.join(b"a", b"b"))
print("commonprefix", posixpath.commonprefix(["/usr/lib", "/usr/local"]),
      posixpath.commonprefix(["abc", "abd"]), posixpath.commonprefix([]),
      posixpath.commonprefix(["a", "b"]))
for a, b in [("/a/b/c", "/a/b"), ("/a/b", "/a/b/c"), ("/a/x", "/a/y"),
             ("a/b", "a"), ("a", "a/b"), ("", ""), ("a", "")]:
    print("commonpath", a, b, posixpath.commonpath([a, b]))
print("relpath", posixpath.relpath("/a/b/c", "/a"), posixpath.relpath("/a/b", "/a/b"),
      posixpath.relpath("a/b/c", "a"), posixpath.relpath("/a/b", "/x/y"))
print("normcase", posixpath.normcase("AbC/Def"), posixpath.normcase(b"AbC"))
print("expanduser", end=" ")
try:
    print(posixpath.expanduser("~") == os.path.expanduser("~"))
except Exception as e:
    print(type(e).__name__, e)
print("expandvars", posixpath.expandvars("$HOME/x"), repr(posixpath.expandvars("${NOPE_P63}")),
      posixpath.expandvars("$NOPE_P63/x"), posixpath.expandvars("${HOME}"))
print("errors", end=" ")
try:
    posixpath.commonpath(["/a", "b"])
except Exception as e:
    print(type(e).__name__, str(e), end=" ")
try:
    posixpath.commonpath([])
except Exception as e:
    print(type(e).__name__, str(e), end=" ")
try:
    posixpath.relpath("a")
except Exception as e:
    print(type(e).__name__, str(e), end=" ")
print()
d = tempfile.mkdtemp(prefix="p63-posixpath-")
def norm(s):
    return str(s).replace(d, "<tmp>")
try:
    os.makedirs(os.path.join(d, "sub"))
    open(os.path.join(d, "f.txt"), "w").write("x")
    os.symlink(os.path.join(d, "f.txt"), os.path.join(d, "lnk"))
    print("predicates",
          posixpath.exists(os.path.join(d, "f.txt")),
          posixpath.exists(os.path.join(d, "nope")),
          posixpath.lexists(os.path.join(d, "lnk")),
          posixpath.lexists(os.path.join(d, "nope")),
          posixpath.isdir(os.path.join(d, "sub")),
          posixpath.isfile(os.path.join(d, "f.txt")),
          posixpath.islink(os.path.join(d, "lnk")),
          posixpath.ismount("/"),
          posixpath.samefile(os.path.join(d, "lnk"),
                             os.path.join(d, "f.txt")),
          posixpath.samestat(os.stat(os.path.join(d, "lnk")),
                             os.stat(os.path.join(d, "f.txt"))))
    print("abspath", os.path.isabs(posixpath.abspath("x")),
          posixpath.abspath("") == os.getcwd())
    print("realpath", norm(posixpath.realpath(os.path.join(d, "lnk"))),
          norm(posixpath.realpath(os.path.join(d, "f.txt"))))
finally:
    shutil.rmtree(d, ignore_errors=True)
print("DONE")
