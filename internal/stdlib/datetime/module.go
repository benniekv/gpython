// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package datetime registers the _datetime accelerator name for the carried
// Lib/datetime.py and Lib/_pydatetime.py.
//
// CPython 3.15's _datetime is the C accelerator (Modules/_datetimemodule.c)
// and Lib/datetime.py is a thirteen-line shim that does `from _datetime import
// *` with a fallback to _pydatetime. The repository's disposition table
// (specs/02-language-upgrade/12-cpython-lib.md Part 3) records Lib/_pydatetime.py
// as the preferred implementation; this Go package registers the accelerator's
// exact 15-name surface by re-exporting the carried _pydatetime classes and
// constants, following the phase 61 _decimal precedent.
//
// Deviations from CPython 3.15.3 (measured against the C accelerator):
//   - datetime.date, datetime.time, datetime.datetime, datetime.timedelta,
//     datetime.timezone and datetime.tzinfo are the _pydatetime Python
//     classes, not distinct C types, so datetime.date is _pydatetime.date is
//     True here and False on CPython. FIXME phase 62: no native date/time
//     types are ported; the parent decides whether to schedule one.
//   - datetime.datetime_CAPI is a placeholder PyCapsule-like object (there is
//     no C ABI in gpython); its repr names datetime.datetime_CAPI and its type
//     name is PyCapsule. FIXME phase 62 (same reason as unicodedata's
//     _ucnhash_CAPI).
//   - Wording-only TypeError/ValueError differences of the pure-Python
//     implementation remain where they are not patched below:
//     datetime.date.strftime(1) reports "object of type 'int' has no len()"
//     instead of "strftime() argument 'format' must be str, not int",
//     date.fromordinal(0) reports "year must be in 1..9999, not 0" instead of
//     "ordinal must be >= 1", datetime.now(1) says "not 'int'" instead of
//     "not type 'int'", and attribute errors print
//     "'date' has no attribute 'nope'" instead of
//     "'datetime.date' object has no attribute 'nope'".
//     FIXME phase 62: these are wording differences of Lib/_pydatetime.py, not
//     behaviour differences; no later phase owns a C date/time port.
package datetime

import (
	"fmt"

	"github.com/go-python/gpython/internal/pytypes"
)

// The Python body that gives _datetime the accelerator's 15-name surface:
// the nine public names plus datetime_CAPI from the module globals, with
// __builtins__ dropped so dir(_datetime) matches CPython's static module.
// It also aligns the two C-accelerator spellings the pure-Python source does
// not carry: IsoCalendarDate's module-qualified repr and timezone()'s
// argument TypeErrors.
const datetimeModuleSource = `import _pydatetime as _pydt

def _iso_repr(self):
    return f"datetime.IsoCalendarDate(year={self[0]}, week={self[1]}, weekday={self[2]})"

_pydt._IsoCalendarDate.__repr__ = _iso_repr

_orig_tz_new = _pydt.timezone.__new__

def _tz_new(cls, offset, name=_pydt.timezone._Omitted, _mod=_pydt, _orig=_orig_tz_new):
    if not isinstance(offset, _mod.timedelta):
        raise TypeError(
            "timezone() argument 'offset' must be datetime.timedelta, not "
            + type(offset).__name__
        )
    if name is not _mod.timezone._Omitted and not isinstance(name, str):
        raise TypeError(
            "timezone() argument 'name' must be str, not " + type(name).__name__
        )
    if name is _mod.timezone._Omitted:
        return _orig(cls, offset)
    return _orig(cls, offset, name)

_pydt.timezone.__new__ = staticmethod(_tz_new)

from _pydatetime import (
    MAXYEAR, MINYEAR, UTC, date, datetime, time, timedelta, timezone, tzinfo,
)

del _pydt, _iso_repr, _orig_tz_new, _tz_new
del __builtins__
`

// capsuleType is the type of datetime.datetime_CAPI.
var capsuleType = pytypes.NewTypeInModule("PyCapsule", "builtins",
	"Capsule objects let you wrap a C void * pointer.")

// datetimeCapsule is the placeholder for datetime.datetime_CAPI.
type datetimeCapsule struct{}

// Type returns the PyCapsule placeholder type.
func (c *datetimeCapsule) Type() *pytypes.Type { return capsuleType }

// M__repr__ returns CPython's capsule repr naming datetime.datetime_CAPI.
func (c *datetimeCapsule) M__repr__() (pytypes.Object, error) {
	return pytypes.String(fmt.Sprintf(`<capsule object "datetime.datetime_CAPI" at %p>`, c)), nil
}

// datetimeCAPI is the single datetime.datetime_CAPI placeholder object.
var datetimeCAPI = &datetimeCapsule{}

// datetimeModule is the _datetime ModuleImpl.
var datetimeModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_datetime",
		Doc:  "Fast implementation of the datetime module.",
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.String("Fast implementation of the datetime module.")},
		pytypes.DictItem{Key: "datetime_CAPI", Value: datetimeCAPI},
	),
	CodeSrc: datetimeModuleSource,
}

// init registers the _datetime module.
func init() {
	pytypes.RegisterModule(datetimeModule)
}
