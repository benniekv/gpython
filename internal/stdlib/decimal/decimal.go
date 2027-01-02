// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package decimal registers the _decimal accelerator name for the carried
// Lib/decimal.py.
//
// CPython 3.15's _decimal is a C extension over libmpdec. The repository's
// disposition table (specs/02-language-upgrade/12-cpython-lib.md Part 3)
// records Lib/_pydecimal.py as the preferred implementation for _decimal, and
// that tree's pure-Python implementation imports on gpython once sys.hash_info
// and int(bool) exist. This Go package registers the C accelerator's exact
// 48-name surface, implemented by re-exporting the carried _pydecimal classes
// and functions. It is a deviation from a Go libmpdec port, recorded in the
// phase 61 report.
//
// The observable decimal, fractions and statistics behaviour follows
// CPython 3.15's own pure-Python decimal implementation; there is no Go
// libmpdec port in this phase.
//
// FIXME phase 61: decimal.Decimal is the _pydecimal class rather than a
// distinct C class, so _pydecimal.Decimal == decimal.Decimal is True here and
// False on CPython, and a few wording-only ValueError messages (DecimalTuple
// sign, int/float of NaN) follow _pydecimal. No later phase owns a native
// libmpdec port; the parent decides whether to schedule one.

package decimal

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// The Python body that gives _decimal the C accelerator's 48-name surface.
// The 40 public names plus __getattr__ and __libmpdec_version__ match
// CPython 3.15.3's _decimal dir() set.
const decimalModuleSource = `from _pydecimal import (
    Decimal, Context, DecimalTuple,
    DefaultContext, BasicContext, ExtendedContext,
    DecimalException, Clamped, InvalidOperation, DivisionByZero,
    Inexact, Rounded, Subnormal, Overflow, Underflow, FloatOperation,
    DivisionImpossible, InvalidContext, ConversionSyntax, DivisionUndefined,
    ROUND_DOWN, ROUND_HALF_UP, ROUND_HALF_EVEN, ROUND_CEILING,
    ROUND_FLOOR, ROUND_UP, ROUND_HALF_DOWN, ROUND_05UP,
    setcontext, getcontext, localcontext, IEEEContext,
    MAX_PREC, MAX_EMAX, MIN_EMIN, MIN_ETINY, IEEE_CONTEXT_MAX_BITS,
    HAVE_THREADS, HAVE_CONTEXTVAR, SPEC_VERSION,
)
__libmpdec_version__ = "4.0.1"
import _pydecimal as _pydecimal_mod
__getattr__ = _pydecimal_mod.__getattr__

# CPython's C _decimal raises a trapped condition with the condition class as
# the single argument (for example InvalidOperation(ConversionSyntax)).
# Lib/_pydecimal.py raises the explanation string instead; adapt the trap
# path so the public exception args match the C accelerator.
def _make_raise_error(_mod):
    def _raise_error(self, condition, explanation=None, *args):
        error = _mod._condition_map.get(condition, condition)
        if error in self._ignored_flags:
            return error().handle(self, *args)
        self.flags[error] = 1
        if not self.traps[error]:
            return condition().handle(self, *args)
        raise error([condition])
    return _raise_error
Context._raise_error = _make_raise_error(_pydecimal_mod)

# The C Decimal constructor rejects a non-Context second argument; the
# pure-Python constructor ignores the context type.
def _make_decimal_new(_mod):
    _orig_new = _mod.Decimal.__new__
    def _decimal_new(cls, value="0", context=None):
        if context is not None and not isinstance(context, _mod.Context):
            raise TypeError("optional argument must be a context")
        return _orig_new(cls, value, context)
    return _decimal_new
Decimal.__new__ = staticmethod(_make_decimal_new(_pydecimal_mod))

# int.bit_length is called unbound by _pydecimal exp/ln; bind it as a method.
def _make_nbits():
    def _nbits(x):
        return x.bit_length()
    return _nbits
_pydecimal_mod._nbits = _make_nbits()

del _pydecimal_mod, _make_raise_error, _make_decimal_new, _make_nbits
`

// decimalModule is the _decimal ModuleImpl.
var decimalModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_decimal",
		Doc:  "C decimal arithmetic module",
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.String("C decimal arithmetic module")},
	),
	CodeSrc: decimalModuleSource,
}

// init registers the _decimal module.
func init() {
	pytypes.RegisterModule(decimalModule)
}
