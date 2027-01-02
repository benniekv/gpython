# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
# Golden output generated from CPython 3.15.3; byte-identical under python3.15 and bin/gpython.
"""Differential probe for phase 63 pathlib and os.path."""
import os
import pathlib
import shutil
import tempfile
from pathlib import PurePosixPath, PurePath, Path, PosixPath

print("counts", len(dir(pathlib)))
print("public", sorted(n for n in dir(pathlib) if not n.startswith("__")))
print("dunders", sorted(n for n in dir(pathlib) if n.startswith("__")))
p = PurePosixPath("/usr/lib/python3.15/os.py")
print("pure", str(p), repr(p), p.name, p.suffix, p.suffixes, p.stem, p.parent,
      p.parts, p.root, p.drive, p.anchor, p.as_posix())
print("pure2", str(PurePosixPath("a/b") / "c"), str(PurePosixPath("a/b") / "/c"),
      str(PurePosixPath("a/b").joinpath("x", "y")), PurePosixPath("a/b").is_absolute(),
      PurePosixPath("/a").is_absolute(), PurePosixPath("a/../b").as_posix())
print("parents", [str(x) for x in p.parents], str(p.with_name("x.py")),
      str(p.with_suffix(".txt")), str(p.with_stem("x")),
      PurePosixPath("x.py").with_suffix(""))
print("match", p.match("*.py"), p.match("/usr/lib/*/os.py"),
      PurePosixPath("a/b.py").match("b.py"), PurePosixPath("a/b.py").match("*.txt"))
print("relative", str(PurePosixPath("/a/b/c").relative_to("/a")),
      str(PurePosixPath("/a/b/c").relative_to("/a/b")),
      PurePosixPath("a/b").is_relative_to("a"))
print("pure_errors", end=" ")
try:
    PurePosixPath("/a").relative_to("/b")
except Exception as e:
    print(type(e).__name__, str(e))
print("hash", hash(PurePosixPath("a/b")) == hash(PurePosixPath("a/b")),
      PurePosixPath("a/b") == PurePosixPath("a/b"), PurePosixPath("a") < PurePosixPath("b"))
print("parse", PurePath("a/b") == PurePosixPath("a/b"), Path("a/b") == PosixPath("a/b"))

d = tempfile.mkdtemp(prefix="p63-pathlib-")
def norm(s):
    return str(s).replace(d, "<tmp>")
try:
    root = Path(d)
    f = root / "f.txt"
    print("write", f.write_text("hello\n"), f.read_text(), f.write_bytes(b"bytes"),
          f.read_bytes(), f.exists(), f.is_file(), f.is_dir())
    print("stat", f.stat().st_size, f.is_absolute(), f.is_relative_to(root))
    sub = root / "sub"
    sub.mkdir()
    (sub / "g.py").touch()
    (root / "h.py").write_text("x = 1\n")
    print("iterdir", sorted(x.name for x in root.iterdir()))
    print("glob", sorted(x.name for x in root.glob("*.py")),
          sorted(str(x.relative_to(root)) for x in root.rglob("*.py")))
    print("mkdir", (root / "a" / "b").mkdir(parents=True, exist_ok=True) is None,
          (root / "a" / "b").is_dir())
    (root / "t").touch()
    print("touch", (root / "t").name, (root / "t").exists())
    print("rename", norm(f.rename(root / "r.txt")), (root / "r.txt").exists(), f.exists())
    print("replace", norm((root / "r.txt").replace(root / "h.py")),
          (root / "h.py").read_bytes())
    lnk = root / "lnk"
    lnk.symlink_to(root / "h.py")
    print("symlink", lnk.is_symlink(), lnk.readlink().name, lnk.read_text(),
          lnk.resolve().name == "h.py")
    print("samefile", lnk.samefile(root / "h.py"))
    print("owner", lnk.owner() == os.path.basename(os.path.expanduser("~")) or bool(lnk.owner()))
    print("chmod", lnk.chmod(0o600), oct(lnk.stat().st_mode & 0o777))
    print("relpath", norm(root / "a" / "b"), (root / "a" / "b").relative_to(root))
    print("home_expand", str(Path("~/x").expanduser()) == os.path.join(
        os.path.expanduser("~"), "x"))
    print("open_modes", end=" ")
    with (root / "m.txt").open("w") as fp:
        fp.write("abc")
    with (root / "m.txt").open("r") as fp:
        print(fp.read(), (root / "m.txt").open("rb").read())
    print("walk", sorted((norm(r), sorted(ds), sorted(fs)) for r, ds, fs in root.walk()))
    print("unlink", (root / "t").unlink() is None, (root / "t").exists())
    print("rmdir", (root / "a" / "b").rmdir() is None, (root / "a").rmdir() is None)
    print("missing", (root / "nope").exists())
finally:
    shutil.rmtree(d, ignore_errors=True)
print("DONE")
