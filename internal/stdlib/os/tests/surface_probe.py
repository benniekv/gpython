# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
# Golden output generated from CPython 3.15.3; byte-identical under python3.15 and bin/gpython.
"""Differential probe for the phase 63 module surfaces."""
import fnmatch
import filecmp
import fileinput
import glob
import linecache
import os
import pathlib
import posix
import posixpath
import pty
import shutil
import tempfile

for mod in [os, posix, posixpath, pathlib, glob, fnmatch, shutil, tempfile,
            filecmp, fileinput, linecache, pty]:
    print("surface", mod.__name__, len(dir(mod)))
    print("public", mod.__name__, sorted(n for n in dir(mod) if not n.startswith("__")))
    print("dunders", mod.__name__, sorted(n for n in dir(mod) if n.startswith("__")))
    print("meta", mod.__name__, mod.__name__, mod.__spec__.name,
          mod.__loader__ is not None, mod.__package__)
print("os_alias", os.name, os.curdir, os.pardir, os.sep, os.altsep, os.extsep,
      os.pathsep, os.linesep, os.defpath, os.devnull)
print("os_path_is_posixpath", os.path is posixpath, posixpath.sep,
      posixpath.curdir, posixpath.pardir, posixpath.extsep)
print("DONE")
