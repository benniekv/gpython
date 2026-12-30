# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 33 (PEP 686 UTF-8 default encoding).
# The golden file internal/pytypes/tests/utf8_default_golden.txt is generated from CPython
# 3.15.2 under LC_ALL=C and verified byte-identical under CPython 3.15.3 and
# bin/gpython. The script only prints the values that hold in the default
# UTF-8 mode that PEP 686 enables everywhere (so difftest, which runs without
# LC_ALL=C, sees the same output): encodings, utf8_mode, transcoding round
# trips, error handler results and error type/message texts. The LC_ALL=C with
# PYTHONUTF8=0 non-UTF-8 mode cases live in cmd/gpython/encoding_test.go.

import sys
import os

path = "/tmp/gp_p33_utf8_default.txt"

print("default", sys.getdefaultencoding())
print("fs", sys.getfilesystemencoding(), sys.getfilesystemencodeerrors())
print("flags", sys.flags.utf8_mode, type(sys.flags).__name__, type(sys.flags).__module__)
print("stdout", sys.stdout.encoding, sys.stdout.errors)
print("stderr", sys.stderr.encoding, sys.stderr.errors)
print("stdin", sys.stdin.encoding, sys.stdin.errors)
print("flags_repr", repr(sys.flags))

f = open(path, "w")
print("open", f.encoding, f.errors, f.newlines)
f.write("caf\u00e9 \u20ac")
print("write_count", f.write(""))
f.close()
print("raw", open(path, "rb").read())
print("roundtrip", open(path).read() == "caf\u00e9 \u20ac")

f = open(path, "w", encoding="latin-1")
print("latin1_open", f.encoding, f.errors)
f.write("caf\u00e9")
f.close()
print("latin1_raw", open(path, "rb").read())

f = open(path, "w", encoding="iso-8859-1")
print("iso_open", f.encoding)
f.close()
f = open(path, "w", encoding="UTF-8")
print("upper_open", f.encoding)
f.close()

f = open(path, "w", encoding="ascii", errors="replace")
f.write("caf\u00e9 \u20ac")
f.close()
print("replace_raw", open(path, "rb").read())

f = open(path, "w", encoding="ascii", errors="ignore")
f.write("caf\u00e9 \u20ac")
f.close()
print("ignore_raw", open(path, "rb").read())

f = open(path, "w", encoding="ascii", errors="backslashreplace")
f.write("caf\u00e9 \u20ac")
f.close()
print("backslash_raw", open(path, "rb").read())

f = open(path, "w", encoding="ascii", errors="xmlcharrefreplace")
f.write("caf\u00e9 \u20ac")
f.close()
print("xmlcharref_raw", open(path, "rb").read())

f = open(path, "w", encoding="ascii")
try:
    f.write("caf\u00e9 \u20ac")
except UnicodeEncodeError as e:
    print("enc_err", str(e))
f.close()

try:
    open(path, "w", encoding="nope")
except LookupError as e:
    print("unknown", type(e).__name__, str(e))

try:
    open(path, "wb", encoding="utf-8")
except ValueError as e:
    print("bin_enc", str(e))

try:
    open(path, "wb", errors="strict")
except ValueError as e:
    print("bin_err", str(e))

try:
    open(path, "wb", newline="")
except ValueError as e:
    print("bin_nl", str(e))

try:
    open(path, "w", newline="bogus")
except ValueError as e:
    print("nl_bogus", str(e))

f = open(path, "wb")
f.write(b"caf\xe9")
f.close()
try:
    open(path).read()
except UnicodeDecodeError as e:
    print("dec_err", str(e))

f = open(path, encoding="ascii", errors="replace")
print("dec_replace", f.read())
f.close()
f = open(path, encoding="ascii", errors="ignore")
print("dec_ignore", f.read())
f.close()
f = open(path, encoding="ascii", errors="backslashreplace")
print("dec_backslash", f.read())
f.close()
f = open(path, encoding="latin-1")
print("dec_latin1", f.read())
f.close()

f = open(path, "rb")
for attr in ("encoding", "errors", "newlines"):
    try:
        getattr(f, attr)
        print("bin_attr_" + attr, "OK")
    except AttributeError:
        print("bin_attr_" + attr, "AttributeError")
f.close()

f = open(path, "w", encoding="ascii", errors="bogus")
f.write("abc")
f.close()
print("lazy_errors", "OK")
f = open(path, "w", encoding="ascii", errors="bogus")
try:
    f.write("caf\u00e9")
except LookupError as e:
    print("bogus_err", str(e))
f.close()

f = open(path, "w")
try:
    f.write(b"abc")
except TypeError as e:
    print("text_bytes", str(e))
f.close()
f = open(path, "wb")
try:
    f.write("abc")
except TypeError as e:
    print("bin_str", str(e))
f.close()

try:
    os.remove(path)
except Exception:
    pass

doc = "finished"
