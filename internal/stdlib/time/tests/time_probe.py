# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for the phase 62 time module.

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import os
import time

os.putenv("TZ", "UTC")
time.tzset()


def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except BaseException as e:
        print(label, "!", type(e).__name__, str(e))


print("dir_public", sorted(n for n in dir(time) if not n.startswith("__")))
print("dunders", sorted(n for n in dir(time) if n.startswith("__")))
print("moddoc", time.__doc__)
print("struct_doc", time.struct_time.__doc__)
for f in ("tm_year", "tm_mon", "tm_mday", "tm_hour", "tm_min", "tm_sec",
          "tm_wday", "tm_yday", "tm_isdst", "tm_zone", "tm_gmtoff"):
    print("fielddoc", f, getattr(time.struct_time, f).__doc__)
print("struct_attrs", time.struct_time.n_fields,
      time.struct_time.n_sequence_fields, time.struct_time.n_unnamed_fields)
print("struct_name", time.struct_time.__name__, time.struct_time.__module__)
print("struct_repr", repr(time.struct_time))
print("_STRUCT_TM_ITEMS", time._STRUCT_TM_ITEMS)
print("clocks", time.CLOCK_REALTIME, time.CLOCK_MONOTONIC,
      time.CLOCK_PROCESS_CPUTIME_ID, time.CLOCK_THREAD_CPUTIME_ID,
      time.CLOCK_MONOTONIC_RAW, time.CLOCK_BOOTTIME, time.CLOCK_TAI)

s = time.struct_time((2020, 1, 2, 3, 4, 5, 3, 2, 0))
print("st", repr(s), str(s), len(s), tuple(s),
      s == (2020, 1, 2, 3, 4, 5, 3, 2, 0),
      hash(s) == hash((2020, 1, 2, 3, 4, 5, 3, 2, 0)))
print("st attrs", s.tm_year, s.tm_wday, s.tm_isdst, s.tm_zone, s.tm_gmtoff)
print("st ops", s[2], s[-1], s[1:4], s.count(2), s.index(4), 2020 in s,
      s + (9,), 2 * s, s < s, (1, 2) + s)
s2 = time.struct_time((1.5, 2, 3, 4, 5, 6, 7, 8, 9, "ZZ", 7))
print("st2", repr(s2), s2.tm_zone, s2.tm_gmtoff, len(s2))
print("st kw", repr(time.struct_time(sequence=(1, 2, 3, 4, 5, 6, 7, 8, 9))))

for label, fn in [
    ("st0", lambda: time.struct_time()),
    ("st_int", lambda: time.struct_time(5)),
    ("st_short", lambda: time.struct_time((1, 2))),
    ("st_long", lambda: time.struct_time(tuple(range(12)))),
    ("st_badkw", lambda: time.struct_time(sequence=(1, 2, 3, 4, 5, 6, 7, 8, 9), x=1)),
    ("st_bad2", lambda: time.struct_time((1, 2, 3, 4, 5, 6, 7, 8, 9), 1)),
    ("st_nope", lambda: s.nope),
    ("st_float", lambda: time.struct_time((1.5, 2, 3, 4, 5, 6, 7, 8, 9))),
]:
    show(label, fn)

print("gmtime0", repr(time.gmtime(0)))
print("gmtime_neg", repr(time.gmtime(-1)), repr(time.gmtime(-0.5)))
print("gmtime_frac", repr(time.gmtime(1.9)))
print("gmtime_big", repr(time.gmtime(253402300800)))
print("localtime0", repr(time.localtime(0)))
show("gmtime_str", lambda: time.gmtime("x"))
show("gmtime_nan", lambda: time.gmtime(float("nan")))
show("gmtime_inf", lambda: time.gmtime(float("inf")))
show("gmtime_huge", lambda: time.gmtime(1e20))
show("gmtime_2args", lambda: time.gmtime(0, 1))
show("gmtime_kw", lambda: time.gmtime(secs=1))
print("gmtime_none_type", type(time.gmtime(None)).__name__)
print("mktime", time.mktime((2020, 1, 2, 3, 4, 5, 3, 2, 0)))
print("mktime_struct", time.mktime(time.localtime(0)))
show("mktime_bad", lambda: time.mktime((1, 2)))
show("mktime_list", lambda: time.mktime([2020, 1, 2, 3, 4, 5, 3, 2, 0]))
show("mktime_str", lambda: time.mktime("x"))
show("mktime_floatfield", lambda: time.mktime((2020.0, 1, 2, 3, 4, 5, 3, 2, 0)))
show("mktime_11", lambda: time.mktime((2020, 1, 2, 3, 4, 5, 3, 2, 0, 7, "Z")))
print("mktime_bool", time.mktime((True, 1, 2, 3, 4, 5, 3, 2, 0)))

print("asctime", repr(time.asctime((2020, 1, 2, 3, 4, 5, 3, 2, 0))))
print("asctime_gm", repr(time.asctime(time.gmtime(0))))
show("asctime_short", lambda: time.asctime((1, 2)))
show("asctime_none", lambda: time.asctime(None))
print("ctime0", repr(time.ctime(0)), repr(time.ctime(1.9)))

for fmt in ["%a", "%A", "%b", "%B", "%c", "%d", "%H", "%I", "%j", "%m",
            "%M", "%p", "%P", "%S", "%U", "%w", "%W", "%x", "%X", "%y",
            "%Y", "%Z", "%z", "%%", "%e", "%C", "%D", "%F", "%g", "%G",
            "%h", "%k", "%l", "%n", "%r", "%R", "%s", "%t", "%T", "%u",
            "%V", "%-d", "%_d", "%0e", "%3Y", "%^a", "%Q", "%f"]:
    show("fmt " + fmt, lambda f=fmt: time.strftime(f, (2020, 1, 2, 15, 4, 5, 3, 2, 0)))
show("fmt_gmzone", lambda: time.strftime("%Z %z", time.gmtime(0)))
show("fmt_loczone", lambda: time.strftime("%Z %z", time.localtime(0)))
show("fmt_empty", lambda: time.strftime("", (2020, 1, 2, 3, 4, 5, 3, 2, 0)))
show("fmt_badfmt", lambda: time.strftime(1, (2020, 1, 2, 3, 4, 5, 3, 2, 0)))
show("fmt_short", lambda: time.strftime("%Y", (1, 2, 3)))
show("fmt_none", lambda: time.strftime("%Y", None))
show("fmt_10", lambda: time.strftime("%Y", (2020, 1, 2, 3, 4, 5, 3, 2, 0, 7)))
show("fmt_div0", lambda: time.strftime("%Y", (2020, 0, 2, 3, 4, 5, 3, 2, 0)))

print("strptime", repr(time.strptime("2020-01-02", "%Y-%m-%d")))
print("strptime_def", repr(time.strptime("Thu Jan  2 03:04:05 2020")))
show("strptime_badfmt", lambda: time.strptime("2020", "%Y-%m"))
show("strptime_int2", lambda: time.strptime("2020", 1))
show("strptime_int1", lambda: time.strptime(1, "%Y"))
show("strptime_3", lambda: time.strptime("2020", "%Y", 1))
show("strptime_kw", lambda: time.strptime(string="2020", format="%Y"))

print("tzvars", time.timezone, time.altzone, time.daylight, time.tzname)
print("tzset", time.tzset())

for name in ("time", "monotonic", "perf_counter", "process_time", "thread_time"):
    ci = time.get_clock_info(name)
    print("clockinfo", name, repr(ci), ci.implementation, ci.monotonic,
          ci.adjustable, ci.resolution, type(ci).__name__)
show("gci_bad", lambda: time.get_clock_info("nope"))
show("gci_type", lambda: time.get_clock_info(1))
show("gci_0", lambda: time.get_clock_info())
show("gci_kw", lambda: time.get_clock_info(name="time"))
print("clock_getres", time.clock_getres(time.CLOCK_REALTIME),
      time.clock_getres(time.CLOCK_MONOTONIC))
show("clock_gettime_bad", lambda: time.clock_gettime(999999))
show("clock_gettime_type", lambda: time.clock_gettime("x"))
show("clock_gettime_float", lambda: time.clock_gettime(1.0))
show("clock_gettime_neg", lambda: time.clock_gettime(-1))
show("clock_gettime_2", lambda: time.clock_gettime(1, 2))
show("clock_gettime_ns_bad", lambda: time.clock_gettime_ns(999999))
show("clock_getres_bad", lambda: time.clock_getres(999999))
show("clock_settime_bad", lambda: time.clock_settime(-1, 0))
show("clock_settime_mono", lambda: time.clock_settime(1, 0))
show("clock_settime_1", lambda: time.clock_settime(1))
show("clock_settime_type", lambda: time.clock_settime(1, "x"))
show("clock_settime_kw", lambda: time.clock_settime(1, secs=0))
show("clock_settime_ns_bad", lambda: time.clock_settime_ns(-1, 0))
show("clock_settime_ns_str", lambda: time.clock_settime_ns(1, "x"))
show("clock_settime_ns_1", lambda: time.clock_settime_ns(1))
show("sleep_neg", lambda: time.sleep(-0.001))
show("sleep_str", lambda: time.sleep("x"))
show("sleep_0", lambda: time.sleep())
show("sleep_2", lambda: time.sleep(0, 0))
show("sleep_kw", lambda: time.sleep(seconds=0))
show("sleep_nan", lambda: time.sleep(float("nan")))
show("sleep_ok", lambda: time.sleep(0))
show("pthread_str", lambda: time.pthread_getcpuclockid("x"))
show("pthread_args", lambda: time.pthread_getcpuclockid())
print("booltime", time.clock_gettime(True) > 0,
      type(time.monotonic_ns()).__name__, type(time.time_ns()).__name__)
