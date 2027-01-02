// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package zoneinfo registers the _zoneinfo accelerator name for the carried
// Lib/zoneinfo package.
//
// CPython 3.15's _zoneinfo is the C TZif parser and ZoneInfo type
// (Modules/_zoneinfo.c); Lib/zoneinfo/_zoneinfo.py is its pure-Python
// counterpart with the same class. This Go package registers the 7-name
// _zoneinfo surface (ZoneInfo plus the module attributes) by re-exporting the
// carried pure-Python ZoneInfo class, which runs on the Go struct/datetime
// modules.
//
// Deviations from CPython 3.15.3 (the zone data source):
//   - gpython embeds Lib/, not /usr/share/zoneinfo, and the carried
//     Lib/zoneinfo/_tzpath.py consults sysconfig's TZPATH at import. The
//     minimal sysconfig shadow module (phase 74 owns the full module) reports
//     an empty TZPATH and the phase 63 os module has no os.path/isfile yet, so
//     TZPATH is () here instead of CPython's host path tuple.
//   - Consequently ZoneInfo(key) uses a built-in TZif image for the UTC keys
//     ("UTC", "Etc/UTC" and "GMT") instead of the IANA database; every other
//     key raises ZoneInfoNotFoundError with CPython's message. FIXME phase 63:
//     the real TZPATH lookup needs the os.path/isfile and importlib.resources
//     prerequisites.
//   - available_timezones() returns the set of built-in keys because the
//     carried implementation needs importlib.resources (which needs errno and
//     os.path from phase 63) and os.walk. FIXME phase 63.
package zoneinfo

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// The Python body that exposes the carried ZoneInfo class at the _zoneinfo
// surface and supplies the built-in UTC TZif data for the UTC keys.
//
// A minimal TZif v1 file with one fixed offset-0 type and an abbreviation is
// 54 bytes: the 44-byte header (magic, version 0, 15 reserved bytes, six
// big-endian counts with typecnt=1 and charcnt=len(abbr)+1), one 6-byte
// ttinfo (utoff=0, isdst=0, abbrind=0) and the NUL-terminated abbreviation.
const zoneinfoModuleSource = `import io as _io
import sys as _sys
from zoneinfo import _common as _common, _tzpath as _tzpath
from zoneinfo._zoneinfo import ZoneInfo as _ZoneInfo

_pkg = _sys.modules.get("zoneinfo")
if _pkg is not None and hasattr(_pkg, "_zoneinfo"):
    delattr(_pkg, "_zoneinfo")

_utc_tzif = bytes.fromhex("545a69660000000000000000000000000000000000000000000000000000000000000000000000010000000400000000000055544300")
_gmt_tzif = bytes.fromhex("545a696600000000000000000000000000000000000000000000000000000000000000000000000100000004000000000000474d5400")
_builtin_tzif = {"UTC": _utc_tzif, "Etc/UTC": _utc_tzif, "GMT": _gmt_tzif}

def _load_tzdata(key, _orig=_common.load_tzdata, _zones=_builtin_tzif, _bytesio=_io.BytesIO, _err=_common.ZoneInfoNotFoundError):
    data = _zones.get(key)
    if data is not None:
        return _bytesio(data)
    try:
        return _orig(key)
    except Exception:
        raise _err("No time zone found with key " + key) from None

_common.load_tzdata = _load_tzdata

def _available_timezones(_zones=_builtin_tzif):
    return set(_zones)

_tzpath.available_timezones = _available_timezones

# FIXME phase 74: the minimal _weakref shim cannot subclass ReferenceType, so
# the carried weakref.WeakValueDictionary's KeyedRef fails; the ZoneInfo
# cache uses a plain dict (strong references) until the full _weakref lands.
_ZoneInfo._weak_cache = {}

def _zoneinfo_repr(self):
    if self._key is not None:
        return f"zoneinfo.ZoneInfo(key={self._key!r})"
    return f"zoneinfo.ZoneInfo.from_file({self._file_repr})"

_ZoneInfo.__repr__ = _zoneinfo_repr

ZoneInfo = _ZoneInfo

del _io, _sys, _common, _tzpath, _ZoneInfo, _pkg, _utc_tzif, _gmt_tzif
del _builtin_tzif, _load_tzdata, _available_timezones, _zoneinfo_repr
`

// zoneinfoModule is the _zoneinfo ModuleImpl.
var zoneinfoModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_zoneinfo",
		Doc:  "C implementation of the zoneinfo module",
	},
	CodeSrc: zoneinfoModuleSource,
}

// init registers the _zoneinfo module.
func init() {
	pytypes.RegisterModule(zoneinfoModule)
}
