# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import hashlib, _hashlib

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

# The carried Lib/hashlib.py is CPython v3.15.2, whose source has no lazy
# io import that CPython 3.15.3 adds; exclude io so the probe compares the
# module surface both versions provide.
print("dir", sorted(n for n in dir(hashlib) if not n.startswith("__") and n != "io"))
print("_hashlib", hashlib._hashlib.__name__)
for name in ("md5", "sha1", "sha224", "sha256", "sha384", "sha512", "sha3_224",
             "sha3_256", "sha3_384", "sha3_512", "blake2b", "blake2s"):
    print("digest", name, getattr(hashlib, name)(b"abc").hexdigest())
print("shake128", hashlib.shake_128(b"abc").hexdigest(16))
print("shake256", hashlib.shake_256(b"abc").hexdigest(16))
print("algorithms_guaranteed", sorted(hashlib.algorithms_guaranteed))
print("algorithms_available", sorted(hashlib.algorithms_available))
print("all", hashlib.__all__)
print("md5 is", hashlib.md5 is _hashlib.openssl_md5)
print("sha256 is", hashlib.sha256 is _hashlib.openssl_sha256)
print("blake2b is", hashlib.blake2b is __import__("_blake2").blake2b)
print("pbkdf2 is", hashlib.pbkdf2_hmac is _hashlib.pbkdf2_hmac)
print("scrypt is", hashlib.scrypt is _hashlib.scrypt)
print("new types", type(hashlib.new("md5")).__name__, type(hashlib.new("shake_128")).__name__,
      type(hashlib.new("blake2b")).__name__)
for name in ("md5-sha1", "sm3", "ripemd160", "sha512_224", "sha512_256", "sha3-256",
             "SHA3-256", "blake2b512", "shake128"):
    show("new " + name, lambda name=name: _hashlib.new(name, b"abc").hexdigest())
print("new attrs", (lambda h: (h.name, h.digest_size, h.block_size))(_hashlib.new("md5")))
print("shake attrs", (lambda h: (h.name, h.digest_size, h.block_size))(_hashlib.new("shake_128")))
print("blake attrs", (lambda h: (h.name, h.digest_size, h.block_size))(_hashlib.new("blake2b")))
print("new data kw", _hashlib.new("sha256", data=b"abc").hexdigest())
print("new upper", _hashlib.new("SHA256", b"abc").hexdigest())
print("openssl usedforsecurity", _hashlib.openssl_sha256(b"abc", usedforsecurity=False).hexdigest())
print("HASH mro", type(_hashlib.openssl_sha256()).__name__,
      [c.__name__ for c in type(_hashlib.openssl_sha256()).__mro__])
print("HASHXOF mro", type(_hashlib.openssl_shake_128()).__name__,
      [c.__name__ for c in type(_hashlib.openssl_shake_128()).__mro__])
print("HASH doc", repr(_hashlib.HASH.__doc__))
print("HASHXOF doc", repr(_hashlib.HASHXOF.__doc__))
print("HASH methods", sorted(n for n in dir(_hashlib.openssl_sha256()) if not n.startswith("__")))
print("HASHXOF methods", sorted(n for n in dir(_hashlib.openssl_shake_128()) if not n.startswith("__")))
print("constructors", sorted(_hashlib._constructors.values()))
print("openssl names", sorted(_hashlib.openssl_md_meth_names))
print("fips", _hashlib.get_fips_mode())
show("new", lambda: _hashlib.new())
show("new int", lambda: _hashlib.new(1))
show("new unknown", lambda: _hashlib.new("nope"))
show("new bad kw", lambda: _hashlib.new("sha256", foo=1))
show("new str data", lambda: _hashlib.new("sha256", "abc"))
show("openssl bad kw", lambda: _hashlib.openssl_sha256(foo=1))
show("openssl two args", lambda: _hashlib.openssl_sha256(b"a", b"b"))
show("openssl str", lambda: _hashlib.openssl_sha256("abc"))
show("update str", lambda: _hashlib.openssl_md5().update("abc"))
show("update none", lambda: _hashlib.openssl_md5().update())
show("update kw", lambda: _hashlib.openssl_md5().update(data=b"x"))
show("digest arg", lambda: _hashlib.openssl_md5().digest(1))
show("copy arg", lambda: _hashlib.openssl_md5().copy(1))
show("copy kw", lambda: _hashlib.openssl_md5().copy(x=1))
show("set name", lambda: setattr(_hashlib.openssl_md5(), "name", "x"))
show("HASH call", lambda: _hashlib.HASH())
show("HASHXOF call", lambda: _hashlib.HASHXOF())
show("new unknown hashlib", lambda: hashlib.new("nope"))
show("new hashlib int", lambda: hashlib.new(1))
show("md5 str update", lambda: hashlib.md5().update("x"))
show("md5 str", lambda: hashlib.md5("x"))
show("md5 usedforsecurity", lambda: hashlib.md5(b"abc", usedforsecurity=False).hexdigest())
show("compare eq", lambda: _hashlib.compare_digest(b"a", b"a"))
show("compare str", lambda: _hashlib.compare_digest("a", "a"))
show("compare mixed", lambda: _hashlib.compare_digest("a", b"a"))
show("compare int", lambda: _hashlib.compare_digest(1, 1))
show("compare arity", lambda: _hashlib.compare_digest(b"a"))
show("compare kw", lambda: _hashlib.compare_digest(a=b"a", b=b"a"))
show("pbkdf2 1", lambda: _hashlib.pbkdf2_hmac("sha256", b"password", b"salt", 1, 16).hex())
show("pbkdf2 default", lambda: _hashlib.pbkdf2_hmac("sha256", b"password", b"salt", 2).hex())
show("pbkdf2 md5", lambda: _hashlib.pbkdf2_hmac("md5", b"pw", b"salt", 2, 8).hex())
show("pbkdf2 sha512", lambda: _hashlib.pbkdf2_hmac("sha512", b"password", b"salt", 5, 20).hex())
show("pbkdf2 sha3", lambda: _hashlib.pbkdf2_hmac("sha3_512", b"pw", b"salt", 2, 16).hex())
show("pbkdf2 blake2b", lambda: _hashlib.pbkdf2_hmac("blake2b", b"pw", b"salt", 2, 16).hex())
show("pbkdf2 unknown", lambda: _hashlib.pbkdf2_hmac("nope", b"pw", b"salt", 2, 8))
show("pbkdf2 iters 0", lambda: _hashlib.pbkdf2_hmac("sha256", b"pw", b"salt", 0, 8))
show("pbkdf2 dklen 0", lambda: _hashlib.pbkdf2_hmac("sha256", b"pw", b"salt", 1, 0))
show("pbkdf2 str", lambda: _hashlib.pbkdf2_hmac("sha256", "pw", b"salt", 1, 8))
show("pbkdf2 name int", lambda: _hashlib.pbkdf2_hmac(1, b"p", b"s", 1, 8))
show("scrypt", lambda: _hashlib.scrypt(b"password", salt=b"", n=2, r=1, p=1, dklen=16).hex())
show("scrypt NaCl", lambda: _hashlib.scrypt(b"password", salt=b"NaCl", n=1024, r=8, p=16, dklen=32).hex())
show("scrypt mem", lambda: _hashlib.scrypt(b"password", salt=b"NaCl", n=1024, r=8, p=16, maxmem=32, dklen=16))
show("scrypt n1", lambda: _hashlib.scrypt(b"p", salt=b"s", n=1, r=1, p=1, dklen=8))
show("scrypt n3", lambda: _hashlib.scrypt(b"p", salt=b"s", n=3, r=1, p=1, dklen=8))
show("scrypt r0", lambda: _hashlib.scrypt(b"p", salt=b"s", n=2, r=0, p=1, dklen=8))
show("scrypt dk0", lambda: _hashlib.scrypt(b"p", salt=b"s", n=2, r=1, p=1, dklen=0))
show("scrypt str", lambda: _hashlib.scrypt("p", salt=b"s", n=2, r=1, p=1, dklen=8))

class Src:
    def __init__(self, data):
        self.data = data
        self.pos = 0
    def readable(self):
        return True
    def readinto(self, buf):
        if self.pos >= len(self.data):
            return 0
        n = min(len(buf), len(self.data) - self.pos)
        buf[:n] = self.data[self.pos:self.pos + n]
        self.pos += n
        return n

print("file_digest", hashlib.file_digest(Src(b"abc"), "sha256").hexdigest(),
      hashlib.file_digest(Src(b"abc"), hashlib.md5).hexdigest())
show("file_digest bad", lambda: hashlib.file_digest(123, "sha256"))
