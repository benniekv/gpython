# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
# Golden output generated from CPython 3.15.3; byte-identical under python3.15 and bin/gpython.
"""Differential probe for phase 63 filecmp."""
import filecmp
import os
import shutil
import tempfile

print("counts", len(dir(filecmp)))
print("public", sorted(n for n in dir(filecmp) if not n.startswith("__")))
print("dunders", sorted(n for n in dir(filecmp) if n.startswith("__")))
d = tempfile.mkdtemp(prefix="p63-filecmp-")
def norm(s):
    return str(s).replace(d, "<tmp>")
try:
    def write(name, data):
        p = os.path.join(d, name)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        open(p, "w").write(data)
        return p
    a = write("a.txt", "hello\n")
    b = write("b.txt", "hello\n")
    c = write("c.txt", "other\n")
    d1 = os.path.join(d, "dir1")
    d2 = os.path.join(d, "dir2")
    os.makedirs(os.path.join(d1, "sub"))
    os.makedirs(os.path.join(d2, "sub"))
    write("dir1/same.txt", "same\n")
    write("dir2/same.txt", "same\n")
    write("dir1/diff.txt", "one\n")
    write("dir2/diff.txt", "two\n")
    write("dir1/only1.txt", "x\n")
    write("dir2/only2.txt", "y\n")
    write("dir1/sub/deep.txt", "deep\n")
    write("dir2/sub/deep.txt", "deep\n")
    print("cmp", filecmp.cmp(a, b), filecmp.cmp(a, c),
          filecmp.cmp(a, c, shallow=False), filecmp.cmp(a, a))
    print("cmp_missing", end=" ")
    try:
        filecmp.cmp(a, os.path.join(d, "missing"))
    except Exception as e:
        print(type(e).__name__, norm(str(e)))
    match, mismatch, errors = filecmp.cmpfiles(d1, d2, ["same.txt", "diff.txt", "missing.txt"])
    print("cmpfiles", sorted(match), sorted(mismatch), sorted(errors))
    dc = filecmp.dircmp(d1, d2)
    print("dircmp_attrs", norm(dc.left), norm(dc.right),
          isinstance(dc.left_list, list), isinstance(dc.right_list, list))
    print("dircmp_sets", sorted(dc.left_only), sorted(dc.right_only),
          sorted(dc.common), sorted(dc.common_files), sorted(dc.common_dirs))
    print("dircmp_diff", sorted(dc.diff_files), sorted(dc.same_files),
          sorted(dc.funny_files))
    print("dircmp_sub", sorted(dc.subdirs.keys()),
          dc.subdirs["sub"].same_files)
    import io, sys
    buf = io.StringIO()
    old_out = sys.stdout
    sys.stdout = buf
    try:
        dc.report()
    finally:
        sys.stdout = old_out
    print("report", [norm(line) for line in buf.getvalue().splitlines() if line])
    print("same_files_default", isinstance(filecmp.DEFAULT_IGNORES, list))
finally:
    shutil.rmtree(d, ignore_errors=True)
print("DONE")
