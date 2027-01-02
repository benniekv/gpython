# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
# Golden output generated from CPython 3.15.3; byte-identical under python3.15 and bin/gpython.
"""Differential probe for phase 63 shutil."""
import io
import os
import shutil
import stat
import tempfile

print("counts", len(dir(shutil)))
print("public", sorted(n for n in dir(shutil) if not n.startswith("__")))
print("all", sorted(shutil.__all__))
buf = io.BytesIO()
print("copyfileobj", shutil.copyfileobj(io.BytesIO(b"hello"), buf), buf.getvalue())
print("copyfileobj_len", shutil.copyfileobj(io.BytesIO(b"abcdef"), buf, length=2),
      buf.getvalue())

d = tempfile.mkdtemp(prefix="p63-shutil-")
def norm(s):
    if isinstance(s, bytes):
        return s.replace(d.encode(), b"<tmp>")
    return str(s).replace(d, "<tmp>")
try:
    src = os.path.join(d, "src.txt")
    open(src, "w").write("hello world\n")
    os.chmod(src, 0o640)
    dst = os.path.join(d, "dst.txt")
    print("copyfile", norm(shutil.copyfile(src, dst)), open(dst).read())
    print("copyfile_same", end=" ")
    try:
        shutil.copyfile(src, src)
    except Exception as e:
        print(type(e).__name__, norm(str(e)))
    dst2 = os.path.join(d, "dst2.txt")
    print("copy", norm(shutil.copy(src, dst2)), open(dst2).read(),
          oct(stat.S_IMODE(os.stat(dst2).st_mode)))
    dst3 = os.path.join(d, "dst3.txt")
    print("copy2", norm(shutil.copy2(src, dst3)), open(dst3).read(),
          oct(stat.S_IMODE(os.stat(dst3).st_mode)))
    m = os.path.join(d, "mode.txt")
    open(m, "w").write("m")
    os.chmod(m, 0o600)
    print("copymode", shutil.copymode(src, m), oct(stat.S_IMODE(os.stat(m).st_mode)))
    print("copystat", shutil.copystat(src, m),
          oct(stat.S_IMODE(os.stat(m).st_mode)))
    dirs = os.path.join(d, "tree")
    os.makedirs(os.path.join(dirs, "sub", "deep"))
    open(os.path.join(dirs, "f1"), "w").write("1")
    open(os.path.join(dirs, "sub", "f2"), "w").write("2")
    open(os.path.join(dirs, "sub", "deep", "f3"), "w").write("3")
    tree2 = os.path.join(d, "tree2")
    print("copytree", norm(shutil.copytree(dirs, tree2)),
          sorted(os.listdir(tree2)), open(os.path.join(tree2, "sub", "deep", "f3")).read())
    print("ignore", sorted(os.listdir(shutil.copytree(dirs, os.path.join(d, "tree3"),
          ignore=shutil.ignore_patterns("deep", "f1")))))
    moved = os.path.join(d, "moved")
    print("move", norm(shutil.move(tree2, moved)), os.path.exists(tree2),
          sorted(os.listdir(moved)))
    print("move_file", norm(shutil.move(dst2, os.path.join(d, "moved.txt"))),
          os.path.exists(dst2), open(os.path.join(d, "moved.txt")).read())
    print("rmtree", shutil.rmtree(moved) is None, os.path.exists(moved))
    print("rmtree_ignore", shutil.rmtree(os.path.join(d, "nope"), ignore_errors=True))
    print("rmtree_err", end=" ")
    try:
        shutil.rmtree(os.path.join(d, "nope"))
    except Exception as e:
        print(type(e).__name__, norm(str(e)))
    print("chown_bad", end=" ")
    try:
        shutil.chown(src, user="no-such-user-p63")
    except Exception as e:
        print(type(e).__name__, str(e))
    print("which", shutil.which("sh"), shutil.which("no-such-cmd-p63"))
    print("archive_formats", "tar" in [x[0] for x in shutil.get_archive_formats()],
          len(shutil.get_archive_formats()) >= 1)
    print("unpack_formats", "tar" in [x[0] for x in shutil.get_unpack_formats()],
          len(shutil.get_unpack_formats()) >= 1)
    print("get_terminal_size", end=" ")
    try:
        size = shutil.get_terminal_size()
        print(len(size), size.columns > 0)
    except Exception as e:
        print(type(e).__name__)
    print("Error", shutil.Error.__module__, issubclass(shutil.Error, OSError),
          shutil.SameFileError.__doc__ is not None)
finally:
    shutil.rmtree(d, ignore_errors=True)
print("DONE")
