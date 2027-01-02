# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for the phase 62 _strptime module.

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import datetime
import os
import re
import time
import _strptime

os.putenv("TZ", "UTC")
time.tzset()


def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except BaseException as e:
        print(label, "!", type(e).__name__, str(e))


print("dir_count", len(dir(_strptime)))
print("public", sorted(n for n in dir(_strptime) if not n.startswith("__")))
print("time_struct", repr(_strptime._strptime_time("2020-01-02 03:04:05", "%Y-%m-%d %H:%M:%S")))
print("time_default", repr(_strptime._strptime_time("Thu Jan  2 03:04:05 2020")))
print("date", repr(_strptime._strptime_datetime_date(datetime.date, "2020-01-02", "%Y-%m-%d")))
print("dt", repr(_strptime._strptime_datetime_datetime(datetime.datetime, "2020-01-02 03:04:05", "%Y-%m-%d %H:%M:%S")))
print("tm", repr(_strptime._strptime_datetime_time(datetime.time, "03:04:05", "%H:%M:%S")))
print("dt_tz", repr(_strptime._strptime_datetime_datetime(datetime.datetime, "2020-01-02 03:04:05 +0200", "%Y-%m-%d %H:%M:%S %z")))
print("getlang", _strptime._getlang())
print("findall", list(_strptime._findall("a-b-a", "a")))
print("findall_empty", list(_strptime._findall("a", "")))
print("lzh_TW_len", len(_strptime.lzh_TW_alt_digits))
print("cache_max", _strptime._CACHE_MAX_SIZE)
print("cache_is_dict", isinstance(_strptime._regex_cache, dict))
print("locale_time", _strptime.LocaleTime.__name__, _strptime.TimeRE.__name__)


class IntSub(int):
    pass


print("sub3", re.sub("a", "b", "xax"))
print("sub_sentinel", re.sub("a", "b", "xax", count=IntSub()))
print("split_sentinel", re.split("x", "axbxc", maxsplit=IntSub()))
show("bad_fmt_type", lambda: _strptime._strptime_time("2020", 1))
show("bad_match", lambda: _strptime._strptime_time("2020", "%Y-%m"))
