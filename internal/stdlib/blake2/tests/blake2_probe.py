# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import _blake2

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

print("dir", sorted(n for n in dir(_blake2) if not n.startswith("__")))
print("doc", repr(_blake2.__doc__))
print("gil", _blake2._GIL_MINSIZE)
for name in ("blake2b", "blake2s"):
    t = getattr(_blake2, name)
    h = t(b"abc")
    print(name, "type", t.__module__, t.__name__, repr(t.__doc__))
    print(name, "attrs", h.name, h.digest_size, h.block_size,
          h.MAX_DIGEST_SIZE, h.MAX_KEY_SIZE, h.PERSON_SIZE, h.SALT_SIZE)
    print(name, "methods", sorted(n for n in dir(h) if not n.startswith("__")))
    print(name, "digest", h.digest().hex(), h.hexdigest())
    print(name, "empty", t().hexdigest())
    print(name, "key", t(b"abc", key=b"key").hexdigest())
    print(name, "digest16", t(b"abc", digest_size=16).hexdigest())
    print(name, "salt", t(salt=b"x").hexdigest())
    print(name, "person", t(person=b"person").hexdigest())
    print(name, "last", t(b"abc", last_node=True).hexdigest())
    print(name, "tree", t(b"abc", digest_size=48 if name == "blake2b" else 16,
                          key=b"key", salt=b"salt", person=b"person", fanout=2,
                          depth=2, leaf_size=10, node_offset=5, node_depth=1,
                          inner_size=16 if name == "blake2b" else 8,
                          last_node=True).hexdigest())
    print(name, "incremental", (lambda x: (x.update(b"ab"), x.update(b"c"), x.hexdigest()))(t()))
    print(name, "copy", (lambda x: (x.update(b"ab"), x.copy().hexdigest(), x.hexdigest()))(t()))
    print(name, "ba", t(bytearray(b"abc")).hexdigest())
    print(name, "mv", t(memoryview(b"abc")).hexdigest())
    print(name, "data kw", t(data=b"abc").hexdigest())
    show(name + " digest 0", lambda t=t: t(digest_size=0))
    show(name + " digest over", lambda t=t: t(digest_size=t.MAX_DIGEST_SIZE + 1))
    show(name + " key over", lambda t=t: t(key=b"x" * (t.MAX_KEY_SIZE + 1)))
    show(name + " salt over", lambda t=t: t(salt=b"x" * (t.SALT_SIZE + 1)))
    show(name + " person over", lambda t=t: t(person=b"x" * (t.PERSON_SIZE + 1)))
    show(name + " salt str", lambda t=t: t(salt="x"))
    show(name + " fanout", lambda t=t: t(fanout=256))
    show(name + " depth", lambda t=t: t(depth=0))
    show(name + " leaf neg", lambda t=t: t(leaf_size=-1))
    show(name + " leaf big", lambda t=t: t(leaf_size=2 ** 32))
    show(name + " offset neg", lambda t=t: t(node_offset=-1))
    show(name + " node depth", lambda t=t: t(node_depth=256))
    show(name + " inner", lambda t=t: t(inner_size=t.MAX_DIGEST_SIZE + 1))
    show(name + " bad kw", lambda t=t: t(foo=1))
    show(name + " two args", lambda t=t: t(b"a", b"b"))
    show(name + " dup data", lambda t=t: t(b"a", data=b"b"))
    show(name + " update kw", lambda t=t: t().update(data=b"x"))
    show(name + " update none", lambda t=t: t().update())
    show(name + " update two", lambda t=t: t().update(b"a", b"b"))
    show(name + " digest arg", lambda t=t: t().digest(1))
    show(name + " copy arg", lambda t=t: t().copy(1))
    show(name + " set name", lambda t=t: setattr(t(), "name", "x"))
    show(name + " set digest_size", lambda t=t: setattr(t(), "digest_size", 1))
show("blake2s offset over", lambda: _blake2.blake2s(node_offset=2 ** 48))
show("blake2b offset big", lambda: _blake2.blake2b(node_offset=2 ** 64 - 1).hexdigest())
