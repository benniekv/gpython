// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// sys.float_info for the platform's IEEE-754 binary64 float.
//
// The carried Lib/statistics.py reads sys.float_info.mant_dig at import;
// phase 61 pulls the struct sequence forward minimally and phase 74 owns the
// full sys rebuild. This file sorts after sys.go so its init runs after the
// sys module has been registered.

package sys

import (
	"math"

	"github.com/go-python/gpython/internal/pytypes"
)

// floatInfoType is the type of sys.float_info.
var floatInfoType = newFloatInfoType()

// newFloatInfoType builds the float_info type object named sys.float_info.
func newFloatInfoType() *pytypes.Type {
	t := pytypes.NewType("float_info", "sys.float_info(max=..., ...)")
	t.Module = "sys"
	return t
}

// The sys.float_info field values measured from CPython 3.15.3 on linux/amd64.
const (
	floatInfoMax      = math.MaxFloat64
	floatInfoMaxExp   = 1024
	floatInfoMax10Exp = 308
	floatInfoMin      = 2.2250738585072014e-308
	floatInfoMinExp   = -1021
	floatInfoMin10Exp = -307
	floatInfoDig      = 15
	floatInfoMantDig  = 53
	floatInfoEpsilon  = 2.220446049250313e-16
	floatInfoRadix    = 2
	floatInfoRounds   = 1
)

// floatInfo is a sys.float_info value.
type floatInfo struct{}

// Type returns sys.float_info.
func (fi *floatInfo) Type() *pytypes.Type { return floatInfoType }

// fields returns the eleven fields in CPython's sequence order.
func (fi *floatInfo) fields() pytypes.Tuple {
	return pytypes.Tuple{
		pytypes.Float(floatInfoMax),
		pytypes.Int(floatInfoMaxExp),
		pytypes.Int(floatInfoMax10Exp),
		pytypes.Float(floatInfoMin),
		pytypes.Int(floatInfoMinExp),
		pytypes.Int(floatInfoMin10Exp),
		pytypes.Int(floatInfoDig),
		pytypes.Int(floatInfoMantDig),
		pytypes.Float(floatInfoEpsilon),
		pytypes.Int(floatInfoRadix),
		pytypes.Int(floatInfoRounds),
	}
}

// M__getattr__ exposes the eleven float_info attributes.
func (fi *floatInfo) M__getattr__(name string) (pytypes.Object, error) {
	switch name {
	case "max":
		return pytypes.Float(floatInfoMax), nil
	case "max_exp":
		return pytypes.Int(floatInfoMaxExp), nil
	case "max_10_exp":
		return pytypes.Int(floatInfoMax10Exp), nil
	case "min":
		return pytypes.Float(floatInfoMin), nil
	case "min_exp":
		return pytypes.Int(floatInfoMinExp), nil
	case "min_10_exp":
		return pytypes.Int(floatInfoMin10Exp), nil
	case "dig":
		return pytypes.Int(floatInfoDig), nil
	case "mant_dig":
		return pytypes.Int(floatInfoMantDig), nil
	case "epsilon":
		return pytypes.Float(floatInfoEpsilon), nil
	case "radix":
		return pytypes.Int(floatInfoRadix), nil
	case "rounds":
		return pytypes.Int(floatInfoRounds), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError, "'sys.float_info' object has no attribute '%s'", name)
}

// M__len__ implements len(sys.float_info).
func (fi *floatInfo) M__len__() (pytypes.Object, error) { return pytypes.Int(11), nil }

// M__iter__ iterates the eleven fields.
func (fi *floatInfo) M__iter__() (pytypes.Object, error) {
	return pytypes.NewIterator(fi.fields()), nil
}

// M__getitem__ implements indexing and slicing of the field sequence.
func (fi *floatInfo) M__getitem__(key pytypes.Object) (pytypes.Object, error) {
	return pytypes.GetItem(fi.fields(), key)
}

// M__repr__ returns CPython's sys.float_info(...) repr.
func (fi *floatInfo) M__repr__() (pytypes.Object, error) {
	return pytypes.String("sys.float_info(max=1.7976931348623157e+308, max_exp=1024, max_10_exp=308, min=2.2250738585072014e-308, min_exp=-1021, min_10_exp=-307, dig=15, mant_dig=53, epsilon=2.220446049250313e-16, radix=2, rounds=1)"), nil
}

// M__str__ returns the same text as repr.
func (fi *floatInfo) M__str__() (pytypes.Object, error) { return fi.M__repr__() }

// sequenceOther returns the field tuple of other when it is a tuple or a
// sys.float_info.
func (fi *floatInfo) sequenceOther(other pytypes.Object) (pytypes.Tuple, bool) {
	switch o := other.(type) {
	case pytypes.Tuple:
		return o, true
	case *floatInfo:
		return o.fields(), true
	}
	return nil, false
}

// M__eq__ compares fields with a tuple or another float_info.
func (fi *floatInfo) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := fi.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return pytypes.Tuple(fi.fields()).M__eq__(b)
}

// M__ne__ compares fields with a tuple or another float_info.
func (fi *floatInfo) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := fi.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return pytypes.Tuple(fi.fields()).M__ne__(b)
}

// init adds float_info to the registered sys module.
func init() {
	impl := pytypes.GetModuleImpl("sys")
	if impl != nil {
		impl.Globals.Set("float_info", &floatInfo{})
	}
}

// Interface checks for floatInfo.
var (
	_ pytypes.Object       = (*floatInfo)(nil)
	_ pytypes.I__getattr__ = (*floatInfo)(nil)
	_ pytypes.I__len__     = (*floatInfo)(nil)
	_ pytypes.I__iter__    = (*floatInfo)(nil)
	_ pytypes.I__getitem__ = (*floatInfo)(nil)
	_ pytypes.I__repr__    = (*floatInfo)(nil)
	_ pytypes.I__str__     = (*floatInfo)(nil)
	_ pytypes.I__eq__      = (*floatInfo)(nil)
	_ pytypes.I__ne__      = (*floatInfo)(nil)
)
