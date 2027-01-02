# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for the phase 62 locale and _locale modules.

The probe pins the C locale, so it does not depend on the host locale
database. Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import _locale
import locale


def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except BaseException as e:
        print(label, "!", type(e).__name__, str(e))


print("locale_consts", [(n, getattr(_locale, n)) for n in sorted(dir(_locale))
                        if not n.startswith("__") and isinstance(getattr(_locale, n), int)])
print("locale_dir_count", len(dir(_locale)), len(dir(locale)))
print("locale_dunders", sorted(n for n in dir(_locale) if n.startswith("__")))
print("locale_public", sorted(n for n in dir(_locale) if not n.startswith("__")))
print("Error", _locale.Error, _locale.Error.__module__, _locale.Error.__mro__,
      _locale.Error.__doc__)
print("doc", _locale.__doc__)
print("funcs", sorted(n for n in dir(_locale)
                      if not n.startswith("__") and callable(getattr(_locale, n))))

print("setlocale_C", _locale.setlocale(_locale.LC_ALL, "C"))
print("query_all", _locale.setlocale(_locale.LC_ALL))
print("query_ctype", _locale.setlocale(_locale.LC_CTYPE))
print("conv_C", _locale.localeconv())
print("encoding_C", _locale.getencoding(), _locale.nl_langinfo(_locale.CODESET))
print("strcoll", _locale.strcoll("a", "b"), _locale.strcoll("b", "a"),
      _locale.strcoll("a", "a"), _locale.strcoll("a", "c"))
print("strxfrm", _locale.strxfrm("abc"), _locale.strxfrm(""))
for n in sorted(n for n in dir(_locale)
                if not n.startswith("__") and isinstance(getattr(_locale, n), int)):
    v = getattr(_locale, n)
    if n.startswith(("LC_", "CHAR_")):
        continue
    show("nl " + n, lambda v=v: _locale.nl_langinfo(v))
for label, fn in [
    ("nl_bad", lambda: _locale.nl_langinfo(999999)),
    ("nl_str", lambda: _locale.nl_langinfo("x")),
    ("nl_0", lambda: _locale.nl_langinfo()),
    ("nl_2", lambda: _locale.nl_langinfo(1, 2)),
    ("set_bad", lambda: _locale.setlocale(_locale.LC_ALL, "nonexistent")),
    ("set_badcat", lambda: _locale.setlocale(99, "C")),
    ("set_strcat", lambda: _locale.setlocale("C", "C")),
    ("set_intval", lambda: _locale.setlocale(_locale.LC_ALL, 1)),
    ("set_bytesval", lambda: _locale.setlocale(_locale.LC_ALL, b"C")),
    ("set_0", lambda: _locale.setlocale()),
    ("set_3", lambda: _locale.setlocale(0, "C", 1)),
    ("set_noval", lambda: _locale.setlocale(_locale.LC_CTYPE)),
    ("set_kw", lambda: _locale.setlocale(category=6, locale="C")),
    ("getenc_arg", lambda: _locale.getencoding(1)),
    ("getenc_kw", lambda: _locale.getencoding(extra=1)),
    ("strcoll_1", lambda: _locale.strcoll(1, "b")),
    ("strcoll_2", lambda: _locale.strcoll("a", 1)),
    ("strxfrm_int", lambda: _locale.strxfrm(1)),
    ("gettext", lambda: _locale.gettext("hello")),
    ("gettext_bytes", lambda: _locale.gettext(b"x")),
    ("gettext_0", lambda: _locale.gettext()),
    ("gettext_2", lambda: _locale.gettext("a", "b")),
    ("gettext_kw", lambda: _locale.gettext(m="x")),
    ("dgettext", lambda: _locale.dgettext("dom", "hello")),
    ("dgettext_0", lambda: _locale.dgettext()),
    ("dgettext_1", lambda: _locale.dgettext("d")),
    ("dgettext_3", lambda: _locale.dgettext("d", "m", "x")),
    ("dgettext_bad1", lambda: _locale.dgettext(1, "x")),
    ("dgettext_bad2", lambda: _locale.dgettext("d", 1)),
    ("dcgettext", lambda: _locale.dcgettext("d", "x", _locale.LC_MESSAGES)),
    ("dcgettext_badcat", lambda: _locale.dcgettext("d", "x", 99)),
    ("dcgettext_2", lambda: _locale.dcgettext("d", "m")),
    ("dcgettext_4", lambda: _locale.dcgettext("d", "m", 1, 2)),
    ("textdomain", lambda: _locale.textdomain("dom")),
    ("textdomain_q", lambda: _locale.textdomain(None)),
    ("textdomain_0", lambda: _locale.textdomain()),
    ("textdomain_int", lambda: _locale.textdomain(1)),
    ("bind", lambda: _locale.bindtextdomain("dom", "/tmp")),
    ("bind_q", lambda: _locale.bindtextdomain("dom", None)),
    ("bind_unbound", lambda: _locale.bindtextdomain("zzz", None)),
    ("bind_0", lambda: _locale.bindtextdomain()),
    ("bind_1", lambda: _locale.bindtextdomain("d")),
    ("bind_3", lambda: _locale.bindtextdomain("d", "x", "y")),
    ("bind_bad1", lambda: _locale.bindtextdomain(1, "/x")),
    ("bind_bad2", lambda: _locale.bindtextdomain("d", 1)),
    ("bcodeset", lambda: _locale.bind_textdomain_codeset("dom", "utf-8")),
    ("bcodeset_q", lambda: _locale.bind_textdomain_codeset("dom", None)),
    ("bcodeset_none", lambda: _locale.bind_textdomain_codeset("zzz", None)),
    ("bcodeset_bad1", lambda: _locale.bind_textdomain_codeset(None, None)),
    ("bcodeset_0", lambda: _locale.bind_textdomain_codeset()),
    ("bcodeset_1", lambda: _locale.bind_textdomain_codeset("d")),
    ("bcodeset_3", lambda: _locale.bind_textdomain_codeset("d", "x", "y")),
    ("localeconv_arg", lambda: _locale.localeconv(1)),
    ("localeconv_kw", lambda: _locale.localeconv(a=1)),
]:
    show(label, fn)

locale.setlocale(locale.LC_ALL, "C")
print("lo_dir_count", len(dir(locale)))
print("lo_public", sorted(n for n in dir(locale) if not n.startswith("__")))
print("lo_all", locale.__all__)
print("lo_set_C", locale.setlocale(locale.LC_ALL, "C"))
print("lo_conv_C", locale.localeconv())
print("lo_getencoding", locale.getencoding())
print("lo_getlocale", locale.getlocale(), locale.getlocale(locale.LC_TIME))
print("lo_pref", locale.getpreferredencoding())
print("lo_format", locale.format_string("%d", 12345),
      locale.format_string("%d", 12345, grouping=True))
print("lo_atof", locale.atof("1.5"), locale.atoi("42"))
print("lo_normalize", locale.normalize("en_US.UTF-8"), locale.normalize("C"))
show("lo_currency_C", lambda: locale.currency(1234.5))
show("lo_currency_C2", lambda: locale.currency(1234.5, grouping=True))
show("lo_delocalize", lambda: locale.delocalize("1.5"))
show("lo_set_bad", lambda: locale.setlocale(locale.LC_ALL, "nonexistent"))
print("lo_str", locale.str(1.5), locale.str(1234.5))
print("lo_strcoll", locale.strcoll("a", "b"), locale.strxfrm("abc"))
