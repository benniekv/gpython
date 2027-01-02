# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import uuid

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except Exception as e:
        print(label, "!", type(e).__name__, str(e))

print("dir", sorted(dir(uuid)))
t = uuid.UUID("12345678-1234-5678-1234-567812345678")
print("str", str(t))
print("repr", repr(t))
print("hex", t.hex)
print("urn", t.urn)
print("bytes", t.bytes.hex())
print("bytes_le", t.bytes_le.hex())
print("fields", t.time_low, t.time_mid, t.time_hi_version, t.clock_seq_hi_variant,
      t.clock_seq_low, t.node)
print("fields2", t.time, t.clock_seq)
print("int", t.int)
print("version", t.version, "variant", t.variant, "is_safe", t.is_safe)
print("cmp", t == uuid.UUID(str(t)), t < uuid.UUID(int=t.int + 1), t != uuid.NIL)
print("from bytes", str(uuid.UUID(bytes=t.bytes)))
print("from bytes_le", str(uuid.UUID(bytes_le=t.bytes_le)))
print("from fields", str(uuid.UUID(fields=t.fields)))
print("from int", str(uuid.UUID(int=t.int)))
print("from hex", str(uuid.UUID(hex=t.hex)))
print("from urn", str(uuid.UUID(t.urn)))
print("hash eq", hash(t) == hash(uuid.UUID(str(t))))
show("bad hex", lambda: uuid.UUID("zz"))
show("bad len", lambda: uuid.UUID("1234"))
print("uuid3", str(uuid.uuid3(uuid.NAMESPACE_DNS, "python.org")),
      str(uuid.uuid3(uuid.NAMESPACE_URL, "https://python.org")))
print("uuid5", str(uuid.uuid5(uuid.NAMESPACE_DNS, "python.org")),
      str(uuid.uuid5(uuid.NAMESPACE_OID, "1.3.6.1")))
print("nil max", str(uuid.NIL), str(uuid.MAX), uuid.NIL.int, uuid.MAX.int)
print("consts", str(uuid.NAMESPACE_DNS), str(uuid.NAMESPACE_OID), str(uuid.NAMESPACE_URL),
      str(uuid.NAMESPACE_X500))
print("safeenum", [(m.name, m.value) for m in uuid.SafeUUID])
print("reserved", uuid.RESERVED_NCS, uuid.RFC_4122, uuid.RESERVED_MICROSOFT,
      uuid.RESERVED_FUTURE)
u1 = uuid.uuid1(node=0x123456789abc, clock_seq=0x1234)
print("uuid1", u1.version, u1.variant, u1.node, u1.clock_seq)
for fn in (uuid.uuid4, uuid.uuid6, uuid.uuid7, uuid.uuid8):
    u = fn()
    print(fn.__name__, u.version, u.variant, len(u.bytes))
print("uuid7 monotonic", uuid.uuid7() < uuid.uuid7())
print("getnode", isinstance(uuid.getnode(), int) and 0 <= uuid.getnode() < 2 ** 48)
print("uuid module attrs", uuid._uuid, uuid._generate_time_safe,
      uuid._has_stable_extractable_node, uuid._UuidCreate)
