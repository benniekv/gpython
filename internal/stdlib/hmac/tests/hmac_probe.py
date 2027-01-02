# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import hmac, _hmac, _hashlib, hashlib

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

print("dir", sorted(dir(hmac)))
print("functype", hmac._functype is type(_hashlib.openssl_sha256), hmac._hashopenssl.__name__,
      hmac._hmac.__name__, hmac.digest_size)
print("compare is", hmac.compare_digest is _hashlib.compare_digest)
print("new", hmac.new(b"key", b"msg", "sha256").hexdigest())
print("new name", hmac.new(b"key", b"msg", "sha256").name)
print("new attrs", (lambda h: (h.name, h.digest_size, h.block_size))(hmac.new(b"key", b"msg", "sha256")))
print("digest", hmac.digest(b"key", b"msg", "sha256").hex())
print("update copy", (lambda h: (h.update(b"x"), h.copy().hexdigest(), h.hexdigest()))(hmac.new(b"key", b"msg", "sha256")))
print("direct", hmac.HMAC(b"key", b"msg", "sha256").hexdigest())
print("default msg", hmac.new(b"key", digestmod="sha256").hexdigest())
print("digestmod kw", hmac.new(key=b"key", msg=b"msg", digestmod="sha256").hexdigest())
print("callable mod", hmac.new(b"key", b"msg", hashlib.sha256).hexdigest())
print("blake2b", hmac.new(b"key", b"msg", "blake2b").hexdigest())
print("digest blake2b", hmac.digest(b"key", b"msg", "blake2b").hex())
for name in ("md5", "sha1", "sha224", "sha256", "sha384", "sha512", "sha3_224",
             "sha3_256", "sha3_384", "sha3_512", "blake2b", "blake2s"):
    print("algo", name, hmac.new(b"key", b"message", name).hexdigest())
print("long key", hmac.new(b"k" * 200, b"msg", "sha512").hexdigest())
print("compare", hmac.compare_digest(b"a", b"a"), hmac.compare_digest(b"a", b"b"),
      hmac.compare_digest("a", "a"), hmac.compare_digest(b"b", b"a"))
print("trans", bytes(hmac.trans_5C).hex()[:16], bytes(hmac.trans_36).hex()[:16])
print("_hmac dir", sorted(n for n in dir(_hmac) if not n.startswith("__")))
print("_hmac new", _hmac.new(b"key", b"msg", "sha256").hexdigest())
print("_hmac attrs", (lambda h: (h.name, h.digest_size, h.block_size, type(h).__name__))(_hmac.new(b"key", b"msg", "sha256")))
print("_hmac update kw", (lambda h: (h.update(msg=b"x"), h.hexdigest()))(_hmac.new(b"key", digestmod="sha256")))
print("_hmac repr", repr(_hmac.new(b"key", b"msg", "sha256")).split(" ")[0:2])
print("_hmac compute", _hmac.compute_sha256(b"key", b"msg").hex(),
      _hmac.compute_digest(b"key", b"msg", "sha256").hex(),
      _hmac.compute_blake2b_32(b"key", b"msg").hex())
print("_hmac compute all", [getattr(_hmac, "compute_" + n)(b"key", b"msg").hex()[:8]
                           for n in ("md5", "sha1", "sha224", "sha256", "sha384", "sha512",
                                     "sha3_224", "sha3_256", "sha3_384", "sha3_512",
                                     "blake2b_32", "blake2s_32")])
print("_hmac msg none", _hmac.new(b"key", None, "sha256").hexdigest())
print("hmac_new", _hashlib.hmac_new(b"key", b"msg", "sha256").hexdigest())
print("hmac_new attrs", (lambda h: (h.name, h.digest_size, h.block_size, type(h).__name__))(_hashlib.hmac_new(b"key", b"msg", "sha256")))
print("hmac_new repr", repr(_hashlib.hmac_new(b"key", b"msg", "sha256")).split(" ")[0:2])
print("hmac_digest", _hashlib.hmac_digest(b"key", b"msg", "sha256").hex())
print("hmac_new func", _hashlib.hmac_new(b"key", b"msg", hashlib.sha256).hexdigest())
print("hmac_new kw", _hashlib.hmac_new(key=b"key", msg=b"msg", digestmod="sha256").hexdigest())
print("hmac_new default", _hashlib.hmac_new(b"key", digestmod="sha256").hexdigest())
show("unknown", lambda: hmac.new(b"key", b"msg", "nope"))
show("key str", lambda: hmac.new("key", b"msg", "sha256"))
show("shake", lambda: hmac.new(b"key", b"msg", "shake_128"))
show("missing mod", lambda: hmac.new(b"key", b"msg"))
show("digest unknown", lambda: hmac.digest(b"key", b"msg", "nope"))
show("_hmac unknown", lambda: _hmac.new(b"key", b"msg", "nope"))
show("_hmac blake", lambda: _hmac.new(b"key", b"msg", "blake2b"))
show("_hmac missing mod", lambda: _hmac.new(b"key", b"msg"))
show("_hmac key str", lambda: _hmac.new("key", b"msg", "sha256"))
show("_hmac compute args", lambda: _hmac.compute_sha256(b"key"))
show("_hmac compute kw", lambda: _hmac.compute_sha256(key=b"key", msg=b"msg"))
show("_hmac compute digest args", lambda: _hmac.compute_digest(b"key", b"msg"))
show("_hmac HMAC call", lambda: _hmac.HMAC())
show("_hmac update none", lambda: _hmac.new(b"key", digestmod="sha256").update())
show("_hmac update two", lambda: _hmac.new(b"key", digestmod="sha256").update(b"a", b"b"))
show("_hmac update str", lambda: _hmac.new(b"key", digestmod="sha256").update("x"))
show("_hmac digest kw", lambda: _hmac.new(b"key", digestmod="sha256").digest(x=1))
show("_hmac copy arg", lambda: _hmac.new(b"key", digestmod="sha256").copy(1))
show("_hmac set name", lambda: setattr(_hmac.new(b"key", digestmod="sha256"), "name", "x"))
show("hmac_new missing key", lambda: _hashlib.hmac_new(digestmod="sha256"))
show("hmac_new no mod", lambda: _hashlib.hmac_new(b"key", b"msg"))
show("hmac_new key str", lambda: _hashlib.hmac_new("key", b"msg", "sha256"))
show("hmac_new msg int", lambda: _hashlib.hmac_new(b"key", 1, "sha256"))
show("hmac_new unknown", lambda: _hashlib.hmac_new(b"key", b"msg", "nope"))
show("hmac_new shake", lambda: _hashlib.hmac_new(b"key", b"msg", "shake_128"))
show("hmac_digest no mod", lambda: _hashlib.hmac_digest(b"key", b"msg"))
show("hashlib HMAC call", lambda: _hashlib.HMAC())
show("unknown subclass", lambda: issubclass(_hmac.UnknownHashError, ValueError))
show("unsupported subclass", lambda: issubclass(_hashlib.UnsupportedDigestmodError, ValueError))
