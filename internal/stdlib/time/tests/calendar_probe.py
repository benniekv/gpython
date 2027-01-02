# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for the phase 62 calendar module.

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import calendar


def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except BaseException as e:
        print(label, "!", type(e).__name__, str(e))


print("dir_count", len(dir(calendar)))
print("public", sorted(n for n in dir(calendar) if not n.startswith("__")))
print("dunders", sorted(n for n in dir(calendar) if n.startswith("__")))
print("consts", calendar.JANUARY, calendar.MONDAY, calendar.SUNDAY,
      calendar.FEBRUARY, calendar.EPOCH, calendar._EPOCH_ORD)
print("names", calendar.month_name[0], calendar.month_name[1],
      calendar.month_name[12], calendar.day_name[0], calendar.day_name[6],
      calendar.day_abbr[0], calendar.month_abbr[1])
print("abbr", list(calendar.day_abbr), list(calendar.standalone_month_abbr),
      list(calendar.standalone_month_name))
print("leap", calendar.isleap(2020), calendar.isleap(1900),
      calendar.isleap(2000), calendar.leapdays(2000, 2021),
      calendar.leapdays(1900, 2000))
print("mdays", calendar.mdays)
print("monthrange", calendar.monthrange(2020, 2),
      calendar.monthrange(1900, 2), calendar.monthrange(2000, 2))
print("weekday", calendar.weekday(2020, 1, 2), calendar.weekday(2020, 1, 1),
      calendar.weekday(2020, 12, 31))
print("weekheader", calendar.weekheader(3), calendar.weekheader(2),
      calendar.weekheader(1))
print("month_text", calendar.month(2020, 2))
print("month_text_w", calendar.month(2020, 2, 3, 1))
print("monthcalendar", calendar.monthcalendar(2020, 2))
print("timegm", calendar.timegm((2020, 1, 2, 3, 4, 5, 0, 0, 0)),
      calendar.timegm((1970, 1, 1, 0, 0, 0, 0, 0, 0)))
print("formatstring", calendar.formatstring(["a", "bb"], 4, 2))
print("firstweekday", calendar.firstweekday())
calendar.setfirstweekday(calendar.SUNDAY)
print("firstweekday2", calendar.firstweekday(), calendar.monthcalendar(2020, 2))
tc = calendar.TextCalendar()
print("week_fmt", repr(calendar.week(tc.monthdays2calendar(2020, 2)[1], 3)))
print("weekheader_after", calendar.weekheader(3))
print("HTML", calendar.HTMLCalendar().formatmonth(2020, 2))
print("HTML_first", calendar.HTMLCalendar(firstweekday=0).formatmonth(2020, 2))
print("Text", calendar.TextCalendar().formatmonth(2020, 2))
print("Text_first", calendar.TextCalendar(firstweekday=0).formatmonth(2020, 2))
print("Text_year", calendar.TextCalendar().formatyear(2020))
for label, fn in [
    ("isleap_bool", lambda: calendar.isleap(True)),
    ("month_13", lambda: calendar.month(2020, 13)),
    ("month_0", lambda: calendar.month(2020, 0)),
    ("monthrange_13", lambda: calendar.monthrange(2020, 13)),
    ("weekday_bad", lambda: calendar.weekday(2020, 1, 32)),
    ("weekday_0", lambda: calendar.weekday(2020, 1, 0)),
    ("setfirstweekday_bad", lambda: calendar.setfirstweekday(9)),
    ("setfirstweekday_neg", lambda: calendar.setfirstweekday(-1)),
    ("HTML_13", lambda: calendar.HTMLCalendar().formatmonth(2020, 13)),
    ("Day", lambda: [x.name for x in calendar.Day]),
    ("Month", lambda: [x.name for x in calendar.Month]),
    ("TextCal_attrs", lambda: sorted(n for n in dir(calendar.TextCalendar) if not n.startswith("__"))),
    ("HTMLCal_attrs", lambda: sorted(n for n in dir(calendar.HTMLCalendar) if not n.startswith("__"))),
    ("Cal_attrs", lambda: sorted(n for n in dir(calendar.Calendar) if not n.startswith("__"))),
]:
    show(label, fn)
print("locale_cal_html", calendar.LocaleHTMLCalendar().__class__.__name__)
print("locale_cal_text", calendar.LocaleTextCalendar().__class__.__name__)
print("locale_attrs", sorted(n for n in dir(calendar.LocaleHTMLCalendar) if not n.startswith("__")))
