# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for the phase 62 datetime and _datetime modules.

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import datetime
import _datetime


def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except BaseException as e:
        print(label, "!", type(e).__name__, str(e))


for m in (datetime, _datetime):
    print("mod", m.__name__, len(dir(m)))
print("datetime_dunders", sorted(n for n in dir(datetime) if n.startswith("__")))
print("datetime_public", sorted(n for n in dir(datetime) if not n.startswith("__")))
print("_datetime_dunders", sorted(n for n in dir(_datetime) if n.startswith("__")))
print("_datetime_public", sorted(n for n in dir(_datetime) if not n.startswith("__")))
print("_datetime_doc", _datetime.__doc__)
print("datetime_doc", datetime.__doc__)
print("tz_utc", repr(datetime.UTC), datetime.timezone.utc is datetime.UTC)
print("minmax", datetime.MINYEAR, datetime.MAXYEAR)
print("capi", type(datetime.datetime_CAPI).__name__, datetime.datetime_CAPI is _datetime.datetime_CAPI)

d = datetime.date(2020, 1, 2)
t = datetime.time(3, 4, 5, 123456)
dt = datetime.datetime(2020, 1, 2, 3, 4, 5, 123456)
td = datetime.timedelta(days=1, seconds=2, microseconds=3)
tz = datetime.timezone(datetime.timedelta(hours=2), "ZZ")
print("date", repr(d), str(d), d.isoformat(), d.toordinal(), d.weekday(),
      d.isoweekday(), repr(d.isocalendar()), d.timetuple())
print("time", repr(t), str(t), t.isoformat())
print("datetime", repr(dt), str(dt), dt.isoformat(), dt.date(), dt.time(),
      dt.timetuple())
print("timedelta", repr(td), str(td), td.days, td.seconds, td.microseconds,
      td.total_seconds())
print("tz", repr(tz), str(tz), tz.tzname(None), tz.utcoffset(None), tz.dst(None))
print("aware", dt.replace(tzinfo=tz).isoformat(), repr(dt.replace(tzinfo=tz)))
print("arith", d + datetime.timedelta(days=2), d - datetime.timedelta(days=2),
      d - datetime.date(2020, 1, 1), dt + td, dt - td, td * 2, td / 2)
print("cmp", d < datetime.date(2021, 1, 1), d == datetime.date(2020, 1, 2),
      hash(d) == hash(datetime.date(2020, 1, 2)))
print("fmt", d.strftime("%Y-%m-%d %a %A %b %B"),
      dt.strftime("%Y-%m-%d %H:%M:%S.%f %z %Z"))
print("parse", datetime.date.fromisoformat("2020-01-02"),
      datetime.date.fromisoformat("20200102"))
print("time_parse", datetime.time.fromisoformat("03:04:05.123456"))
print("dt_parse", datetime.datetime.fromisoformat("2020-01-02T03:04:05+02:00"))
print("strptime_date", datetime.date.strptime("2020-01-02", "%Y-%m-%d"))
print("strptime_dt", datetime.datetime.strptime("2020-01-02 03:04:05", "%Y-%m-%d %H:%M:%S"))
print("fromtimestamp", datetime.datetime.fromtimestamp(0, datetime.timezone.utc))
print("utcfrom", int(datetime.datetime.fromtimestamp(0, datetime.timezone.utc).timestamp()))
print("ts", int(dt.replace(tzinfo=datetime.timezone.utc).timestamp()))
print("astimezone", dt.replace(tzinfo=datetime.timezone.utc).astimezone(tz))
print("now_type", type(datetime.datetime.now()).__name__,
      type(datetime.datetime.now(datetime.UTC)).__name__)
print("today_type", type(datetime.date.today()).__name__,
      type(datetime.datetime.today()).__name__)
print("class_attrs", datetime.date.min, datetime.date.max,
      datetime.date.resolution, datetime.time.min, datetime.time.max,
      datetime.time.resolution, datetime.datetime.min, datetime.datetime.max,
      datetime.timedelta.min, datetime.timedelta.max,
      datetime.timedelta.resolution)
for label, fn in [
    ("date_bad", lambda: datetime.date(2020, 13, 1)),
    ("date_bad2", lambda: datetime.date(0, 1, 1)),
    ("time_bad", lambda: datetime.time(24, 0)),
    ("td_bad", lambda: datetime.timedelta(days="x")),
    ("tz_bad", lambda: datetime.timezone(1)),
    ("tz_badname", lambda: datetime.timezone(datetime.timedelta(0), 1)),
    ("iso_bad", lambda: datetime.date.fromisoformat("x")),
    ("dt_str", lambda: datetime.datetime.fromisoformat("x")),
    ("time_iso_bad", lambda: datetime.time.fromisoformat("xx")),
    ("strptime_bad", lambda: datetime.datetime.strptime("x", "%Y")),
    ("replace_kw", lambda: datetime.date(2020, 1, 1).replace(x=1)),
]:
    show(label, fn)
