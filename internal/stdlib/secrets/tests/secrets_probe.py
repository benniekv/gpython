# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import secrets, hmac, random, base64

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

print("dir", sorted(dir(secrets)))
print("all", secrets.__all__)
print("default", secrets.DEFAULT_ENTROPY)
print("sysrand", type(secrets._sysrand).__name__, isinstance(secrets._sysrand, random.SystemRandom))
print("compare", secrets.compare_digest is hmac.compare_digest)
print("base64", secrets.base64 is base64)
b = secrets.token_bytes()
print("token_bytes default", type(b).__name__, len(b))
print("token_bytes 16", type(secrets.token_bytes(16)).__name__, len(secrets.token_bytes(16)))
print("token_bytes 0", secrets.token_bytes(0))
h = secrets.token_hex()
print("token_hex default", type(h).__name__, len(h), all(c in "0123456789abcdef" for c in h))
print("token_hex 4", len(secrets.token_hex(4)), secrets.token_hex(0))
u = secrets.token_urlsafe()
print("token_urlsafe default", type(u).__name__, len(u), all(c.isalnum() or c in "-_" for c in u))
print("token_urlsafe 16", len(secrets.token_urlsafe(16)), secrets.token_urlsafe(0))
print("randbelow", all(0 <= secrets.randbelow(n) < n for n in (1, 2, 10, 100)),
      all(0 <= secrets.randbits(k) < (1 << k) for k in (0, 1, 8, 32)))
print("choice in", all(secrets.choice([1, 2, 3]) in (1, 2, 3) for _ in range(5)))
print("randbits callable", callable(secrets.randbits), secrets.randbits(8) >= 0)
print("choice callable", callable(secrets.choice), secrets.choice([7]) == 7)
show("randbelow 0", lambda: secrets.randbelow(0))
show("randbelow -1", lambda: secrets.randbelow(-1))
show("token_bytes -1", lambda: secrets.token_bytes(-1))
show("token_hex str", lambda: secrets.token_hex("x"))
print("sysrand seed", secrets._sysrand.seed(1), secrets._sysrand.seed(1, other=2))
show("sysrand getstate", lambda: secrets._sysrand.getstate())
show("sysrand setstate", lambda: secrets._sysrand.setstate((1,)))
