# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for the phase 62 zoneinfo and _zoneinfo modules.

The probe uses only the built-in UTC data, so it does not depend on the IANA
time zone database. Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import datetime
import io
import zoneinfo
import _zoneinfo


def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except BaseException as e:
        print(label, "!", type(e).__name__, str(e))


print("mods", len(dir(zoneinfo)), len(dir(_zoneinfo)))
print("zoneinfo_public", sorted(n for n in dir(zoneinfo) if not n.startswith("__")))
print("zoneinfo_dunders", sorted(n for n in dir(zoneinfo) if n.startswith("__")))
print("_zoneinfo_public", sorted(n for n in dir(_zoneinfo) if not n.startswith("__")))
print("_zoneinfo_doc", _zoneinfo.__doc__)
print("all", zoneinfo.__all__)
print("same_class", zoneinfo.ZoneInfo is _zoneinfo.ZoneInfo)
print("class_meta", zoneinfo.ZoneInfo.__module__, zoneinfo.ZoneInfo.__name__,
      zoneinfo.ZoneInfo.__doc__)
print("error_meta", zoneinfo.ZoneInfoNotFoundError.__module__,
      zoneinfo.ZoneInfoNotFoundError.__name__)

z = zoneinfo.ZoneInfo("UTC")
print("utc", repr(z), str(z), z.key, z.tzname(None), z.utcoffset(None),
      z.dst(None), isinstance(z, datetime.tzinfo))
print("cached", zoneinfo.ZoneInfo("UTC") is z)
dt = datetime.datetime(2020, 1, 2, 3, 4, 5, tzinfo=z)
print("dt", dt.isoformat(), repr(dt), dt.astimezone(datetime.timezone.utc))
print("etc_utc", repr(zoneinfo.ZoneInfo("Etc/UTC")))
print("gmt", repr(zoneinfo.ZoneInfo("GMT")))
data = bytes.fromhex("545a69660000000000000000000000000000000000000000000000000000000000000000000000010000000400000000000055544300")
zf = zoneinfo.ZoneInfo.from_file(io.BytesIO(data), key="Fixed")
print("from_file", repr(zf), str(zf), zf.key, zf.tzname(None), zf.utcoffset(None),
      zf.dst(None))
print("no_cache", zoneinfo.ZoneInfo.no_cache("UTC") is z)
print("clear", zoneinfo.ZoneInfo.clear_cache())
print("after_clear", zoneinfo.ZoneInfo("UTC") is z)
print("available_has_utc", "UTC" in zoneinfo.available_timezones())
show("missing", lambda: zoneinfo.ZoneInfo("No/Such"))
show("bad_key", lambda: zoneinfo.ZoneInfo("/absolute"))
show("reset_bad", lambda: zoneinfo.reset_tzpath(["/usr/share/zoneinfo"]))
print("tzpath_is_tuple", isinstance(zoneinfo.TZPATH, tuple))
print("reset_empty", zoneinfo.reset_tzpath(()))
