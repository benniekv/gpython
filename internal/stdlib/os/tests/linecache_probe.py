# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
# Golden output generated from CPython 3.15.3; byte-identical under python3.15 and bin/gpython.
"""Differential probe for phase 63 linecache."""
import linecache
import os
import shutil
import tempfile

print("counts", len(dir(linecache)))
print("public", sorted(n for n in dir(linecache) if not n.startswith("__")))
orig_cwd = os.getcwd()
d = tempfile.mkdtemp(prefix="p63-linecache-")
def norm(s):
    return str(s).replace(d, "<tmp>")
try:
    p = os.path.join(d, "mod.py")
    open(p, "w").write("# comment\nx = 1\n\nprint(x)\n")
    print("getline", repr(linecache.getline(p, 1)), repr(linecache.getline(p, 2)),
          repr(linecache.getline(p, 4)), repr(linecache.getline(p, 99)),
          repr(linecache.getline(p, 0)))
    print("getlines", linecache.getlines(p))
    entry = linecache.cache.get(p)
    print("cache_entry", entry[0] if entry else None,
          type(entry[1]).__name__ if entry else None,
          entry[2] if entry else None,
          norm(entry[3]) if entry and entry[3] else None)
    print("missing", linecache.getlines(os.path.join(d, "missing")),
          repr(linecache.getline("", 1)), repr(linecache.getline("<string>", 1)))
    os.utime(p, (1000000000, 1000000000))
    print("checkcache", linecache.checkcache(p), p in linecache.cache)
    print("lazycache", linecache.lazycache(p, None), p in linecache.cache)
    print("clearcache", linecache.clearcache(), len(linecache.cache))
    p2 = os.path.join(d, "lazy.py")
    open(p2, "w").write("lazy = 1\n")
    print("lazycache_line", repr(linecache.getline(p2, 1)),
          p2 in linecache.cache)
    linecache.clearcache()
    # relative filename lookup through sys.path is covered by getline on a
    # file in the current directory.
    os.chdir(d)
    open("rel.py", "w").write("rel = 2\n")
    print("relative", repr(linecache.getline("rel.py", 1)))
    os.chdir(orig_cwd)
finally:
    linecache.clearcache()
    shutil.rmtree(d, ignore_errors=True)
print("DONE")
