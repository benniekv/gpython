# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
# Golden output generated from CPython 3.15.3; byte-identical under python3.15 and bin/gpython.
"""Differential probe for phase 63 fileinput."""
import fileinput
import os
import shutil
import sys
import tempfile

print("counts", len(dir(fileinput)))
print("public", sorted(n for n in dir(fileinput) if not n.startswith("__")))
d = tempfile.mkdtemp(prefix="p63-fileinput-")
def norm(s):
    return str(s).replace(d, "<tmp>")
try:
    p1 = os.path.join(d, "a.txt")
    p2 = os.path.join(d, "b.txt")
    open(p1, "w").write("one\ntwo\n")
    open(p2, "w").write("three\n")
    fi = fileinput.input(files=[p1, p2])
    rows = []
    for line in fi:
        rows.append((line.rstrip("\n"), norm(fi.filename()), fi.lineno(),
                     fi.filelineno(), fi.isfirstline()))
    print("lines", rows)
    fi.close()
    print("input_state", norm(fileinput.filename()), fileinput.isstdin(),
          fileinput.lineno(), fileinput.filelineno())
    print("readline", fileinput.input(files=[p1]).readline().rstrip("\n"))
    fileinput.close()
    with fileinput.input(files=[p1, p2]) as fi:
        print("next", next(fi).rstrip("\n"), next(fi).rstrip("\n"),
              next(fi).rstrip("\n"))
    print("hook", end=" ")
    def hook(name, mode):
        return open(name, mode)
    with fileinput.input(files=[p1], openhook=hook) as fi:
        print(next(fi).rstrip("\n"))
    print("inplace", end=" ")
    open(p1, "w").write("alpha\nbeta\n")
    with fileinput.input(files=[p1], inplace=True) as fi:
        for line in fi:
            print(line.rstrip("\n").upper())
    print(open(p1).read().splitlines())
    print("input_bad", end=" ")
    try:
        fileinput.input(files=[os.path.join(d, "missing")]).readline()
    except Exception as e:
        print(type(e).__name__, norm(str(e)))
finally:
    fileinput.close()
    shutil.rmtree(d, ignore_errors=True)
print("DONE")
