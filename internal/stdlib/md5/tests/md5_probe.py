# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import _md5

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

print("dir", sorted(n for n in dir(_md5) if not n.startswith("__")))
print("type", _md5.MD5Type.__module__, _md5.MD5Type.__name__, repr(_md5.MD5Type.__doc__))
print("gil", _md5._GIL_MINSIZE)
h = _md5.md5(b"abc")
print("digest", h.digest().hex(), h.hexdigest())
print("attrs", h.name, h.digest_size, h.block_size)
print("methods", sorted(n for n in dir(h) if not n.startswith("__")))
print("empty", _md5.md5().hexdigest())
print("incremental", (lambda x: (x.update(b"ab"), x.update(b"c"), x.hexdigest()))(_md5.md5()))
print("copy", (lambda x: (x.update(b"ab"), x.copy().hexdigest(), x.hexdigest()))(_md5.md5()))
print("bytearray", _md5.md5(bytearray(b"abc")).hexdigest())
print("memoryview", _md5.md5(memoryview(b"abc")).hexdigest())
print("data kw", _md5.md5(data=b"abc").hexdigest())
print("usedforsecurity", _md5.md5(b"abc", usedforsecurity=False).hexdigest())
print("md5 doc", repr(_md5.md5.__doc__))
show("bad kw", lambda: _md5.md5(foo=1))
show("two args", lambda: _md5.md5(b"a", b"b"))
show("str data", lambda: _md5.md5("abc"))
show("int data", lambda: _md5.md5(1))
show("str update", lambda: _md5.md5().update("abc"))
show("update none", lambda: _md5.md5().update())
show("update kw", lambda: _md5.md5().update(data=b"x"))
show("digest arg", lambda: _md5.md5().digest(1))
show("hexdigest arg", lambda: _md5.md5().hexdigest(1))
show("copy arg", lambda: _md5.md5().copy(1))
show("set name", lambda: setattr(_md5.md5(), "name", "x"))
show("set digest_size", lambda: setattr(_md5.md5(), "digest_size", 1))
show("set block_size", lambda: setattr(_md5.md5(), "block_size", 1))
show("del name", lambda: delattr(_md5.md5(), "name"))
show("type call", lambda: _md5.MD5Type())
