# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import _sha3

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

print("dir", sorted(n for n in dir(_sha3) if not n.startswith("__")))
print("implementation", _sha3.implementation)
print("gil", _sha3._GIL_MINSIZE)
for name in ("sha3_224", "sha3_256", "sha3_384", "sha3_512", "shake_128", "shake_256"):
    t = getattr(_sha3, name)
    h = t(b"abc")
    print(name, "type", t.__module__, t.__name__, repr(t.__doc__))
    print(name, "attrs", h.name, h.digest_size, h.block_size, h._capacity_bits, h._rate_bits, h._suffix)
    print(name, "methods", sorted(n for n in dir(h) if not n.startswith("__")))
    if name.startswith("shake"):
        print(name, "digest", h.digest(16).hex(), h.hexdigest(16), h.hexdigest(0), t(b"abc").hexdigest(32))
        print(name, "kw", t(b"abc").hexdigest(length=4))
    else:
        print(name, "digest", h.digest().hex(), h.hexdigest())
        print(name, "empty", t().hexdigest())
    print(name, "incremental", (lambda x: (x.update(b"ab"), x.update(b"c"), x.hexdigest(8)))(t()) if name.startswith("shake") else (lambda x: (x.update(b"ab"), x.update(b"c"), x.hexdigest()))(t()))
print("shake copy", (lambda x: (x.update(b"ab"), x.copy().hexdigest(8), x.hexdigest(8)))(_sha3.shake_128()))
print("ba", _sha3.sha3_256(bytearray(b"abc")).hexdigest())
print("mv", _sha3.sha3_256(memoryview(b"abc")).hexdigest())
print("data kw", _sha3.sha3_256(data=b"abc").hexdigest())
show("shake missing", lambda: _sha3.shake_128().digest())
show("shake neg", lambda: _sha3.shake_128().digest(-1))
show("shake str", lambda: _sha3.shake_128().digest("2"))
show("shake bad kw", lambda: _sha3.shake_128().digest(size=2))
show("shake 2 args", lambda: _sha3.shake_128().digest(1, 2))
show("sha3 bad kw", lambda: _sha3.sha3_256(foo=1))
show("sha3 two args", lambda: _sha3.sha3_256(b"a", b"b"))
show("sha3 str", lambda: _sha3.sha3_256("abc"))
show("sha3 str update", lambda: _sha3.sha3_256().update("abc"))
show("set name", lambda: setattr(_sha3.sha3_256(), "name", "x"))
show("set capacity", lambda: setattr(_sha3.sha3_256(), "_capacity_bits", 1))
show("dict size", lambda: _sha3.sha3_256().digest_size)
