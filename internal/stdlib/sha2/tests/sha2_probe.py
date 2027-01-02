# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import _sha2

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

print("dir", sorted(n for n in dir(_sha2) if not n.startswith("__")))
print("gil", _sha2._GIL_MINSIZE)
for fn_name, type_name, digest_name in (
    ("sha224", "SHA224Type", "sha224"),
    ("sha256", "SHA256Type", "sha256"),
    ("sha384", "SHA384Type", "sha384"),
    ("sha512", "SHA512Type", "sha512"),
):
    t = getattr(_sha2, type_name)
    h = getattr(_sha2, fn_name)(b"abc")
    print(digest_name, "type", t.__module__, t.__name__, repr(t.__doc__))
    print(digest_name, "digest", h.digest().hex(), h.hexdigest())
    print(digest_name, "attrs", h.name, h.digest_size, h.block_size)
    print(digest_name, "methods", sorted(n for n in dir(h) if not n.startswith("__")))
    print(digest_name, "empty", getattr(_sha2, fn_name)().hexdigest())
    print(digest_name, "incremental", (lambda x: (x.update(b"ab"), x.update(b"c"), x.hexdigest()))(getattr(_sha2, fn_name)()))
    print(digest_name, "copy", (lambda x: (x.update(b"ab"), x.copy().hexdigest(), x.hexdigest()))(getattr(_sha2, fn_name)()))
    print(digest_name, "ba", getattr(_sha2, fn_name)(bytearray(b"abc")).hexdigest())
    show(digest_name + " bad kw", lambda fn_name=fn_name: getattr(_sha2, fn_name)(foo=1))
    show(digest_name + " two args", lambda fn_name=fn_name: getattr(_sha2, fn_name)(b"a", b"b"))
    show(digest_name + " str", lambda fn_name=fn_name: getattr(_sha2, fn_name)("abc"))
    show(digest_name + " set name", lambda fn_name=fn_name: setattr(getattr(_sha2, fn_name)(), "name", "x"))
    show(digest_name + " type call", lambda t=t: t())
