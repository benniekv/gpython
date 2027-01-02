# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
# Golden output generated from CPython 3.15.3; byte-identical under python3.15 and bin/gpython.
"""Differential probe for phase 63 tempfile."""
import os
import shutil
import tempfile

print("counts", len(dir(tempfile)))
print("public", sorted(n for n in dir(tempfile) if not n.startswith("__")))
print("all", sorted(tempfile.__all__))
print("consts", tempfile.TMP_MAX, tempfile.gettempprefix(),
      isinstance(tempfile.gettempdir(), str), isinstance(tempfile.gettempdirb(), bytes))
d = tempfile.mkdtemp(prefix="p63-tempfile-")
print("mkdtemp", os.path.isdir(d), os.path.basename(d).startswith("p63-tempfile-"))
print("gettempdir", tempfile.tempdir == d)
try:
    fd, name = tempfile.mkstemp(dir=d, prefix="p-", suffix="-s")
    print("mkstemp", os.path.dirname(name) == d,
          os.path.basename(name).startswith("p-"),
          os.path.basename(name).endswith("-s"), os.path.exists(name))
    os.write(fd, b"abc")
    os.close(fd)
    print("mkstemp_data", open(name).read())
    with tempfile.TemporaryFile(dir=d) as f:
        print("TemporaryFile", f.write(b"x"), f.read(), f.closed)
    print("TemporaryFile_closed", f.closed)
    with tempfile.NamedTemporaryFile(dir=d, prefix="n-", suffix=".txt", delete=True) as f:
        n = f.name
        print("NamedTemporaryFile", os.path.dirname(n) == d,
              os.path.basename(n).startswith("n-"), os.path.basename(n).endswith(".txt"),
              os.path.exists(n), f.write(b"y"))
    print("NamedTemporaryFile_gone", os.path.exists(n))
    with tempfile.SpooledTemporaryFile(max_size=4, dir=d) as f:
        f.write(b"ab")
        print("Spooled", f._rolled, f.read())
        f.write(b"cdefg")
        print("Spooled_roll", f._rolled, f.read())
    with tempfile.TemporaryDirectory(dir=d, prefix="td-") as td:
        print("TemporaryDirectory", os.path.isdir(td),
              os.path.basename(td).startswith("td-"))
    print("TemporaryDirectory_gone", os.path.exists(td))
    print("mkstemp_bytes", end=" ")
    fd, nb = tempfile.mkstemp(dir=d.encode(), prefix=b"b-", suffix=b"-e")
    os.close(fd)
    print(isinstance(nb, bytes), os.path.basename(nb).startswith(b"b-"),
          os.path.basename(nb).endswith(b"-e"))
    print("mkstemp_mix", end=" ")
    try:
        tempfile.mkstemp(dir=d, prefix=b"b-")
    except Exception as e:
        print(type(e).__name__, str(e))
    print("mkdtemp_mix", end=" ")
    try:
        tempfile.mkdtemp(dir=d, prefix=b"b-")
    except Exception as e:
        print(type(e).__name__, str(e))
    print("mktemp", end=" ")
    try:
        tempfile.mktemp(dir=d)
        print("deprecated")
    except Exception as e:
        print(type(e).__name__, str(e))
finally:
    shutil.rmtree(d, ignore_errors=True)
print("DONE")
