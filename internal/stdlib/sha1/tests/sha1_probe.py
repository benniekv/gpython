# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import _sha1

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

print("dir", sorted(n for n in dir(_sha1) if not n.startswith("__")))
print("type", _sha1.SHA1Type.__module__, _sha1.SHA1Type.__name__, repr(_sha1.SHA1Type.__doc__))
print("gil", _sha1._GIL_MINSIZE)
h = _sha1.sha1(b"abc")
print("digest", h.digest().hex(), h.hexdigest())
print("attrs", h.name, h.digest_size, h.block_size)
print("methods", sorted(n for n in dir(h) if not n.startswith("__")))
print("empty", _sha1.sha1().hexdigest())
print("incremental", (lambda x: (x.update(b"ab"), x.update(b"c"), x.hexdigest()))(_sha1.sha1()))
print("copy", (lambda x: (x.update(b"ab"), x.copy().hexdigest(), x.hexdigest()))(_sha1.sha1()))
print("bytearray", _sha1.sha1(bytearray(b"abc")).hexdigest())
print("memoryview", _sha1.sha1(memoryview(b"abc")).hexdigest())
show("bad kw", lambda: _sha1.sha1(foo=1))
show("two args", lambda: _sha1.sha1(b"a", b"b"))
show("str data", lambda: _sha1.sha1("abc"))
show("str update", lambda: _sha1.sha1().update("abc"))
show("set name", lambda: setattr(_sha1.sha1(), "name", "x"))
show("type call", lambda: _sha1.SHA1Type())
