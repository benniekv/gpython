// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// sys.version_info for Python 3.15.x as gpython reports it.
//
// CPython 3.15 exposes sys.version_info as a struct sequence of five fields.
// gpython needs it for Lib/_py_warnings.py, whose _deprecated helper compares
// a (major, minor) slice of sys.version_info with the removal target. This
// file provides the five attributes and sequence protocol used there.

package sys

import (
	"fmt"

	"github.com/go-python/gpython/internal/pytypes"
)

// versionInfoType is the type of sys.version_info.
var versionInfoType = newVersionInfoType()

// newVersionInfoType builds the version_info type object named
// sys.version_info, matching CPython's reported module name.
func newVersionInfoType() *pytypes.Type {
	t := pytypes.NewType("version_info", "sys.version_info(major, minor, micro, releaselevel, serial)")
	t.Module = "sys"
	return t
}

// versionInfo is a sys.version_info value: the gpython version 3.15.3.
type versionInfo struct{}

// Version info values, matching gpython's 3.15 interpreter target.
const (
	versionMajor        = 3
	versionMinor        = 15
	versionMicro        = 3
	versionReleaseLevel = "final"
	versionSerial       = 0
)

// Type returns sys.version_info.
func (v *versionInfo) Type() *pytypes.Type { return versionInfoType }

// fields returns the five fields in CPython's sequence order.
func (v *versionInfo) fields() pytypes.Tuple {
	return pytypes.Tuple{
		pytypes.Int(versionMajor),
		pytypes.Int(versionMinor),
		pytypes.Int(versionMicro),
		pytypes.String(versionReleaseLevel),
		pytypes.Int(versionSerial),
	}
}

// M__getattr__ exposes major, minor, micro, releaselevel and serial.
func (v *versionInfo) M__getattr__(name string) (pytypes.Object, error) {
	switch name {
	case "major":
		return pytypes.Int(versionMajor), nil
	case "minor":
		return pytypes.Int(versionMinor), nil
	case "micro":
		return pytypes.Int(versionMicro), nil
	case "releaselevel":
		return pytypes.String(versionReleaseLevel), nil
	case "serial":
		return pytypes.Int(versionSerial), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError, "'sys.version_info' object has no attribute '%s'", name)
}

// M__len__ implements len(sys.version_info).
func (v *versionInfo) M__len__() (pytypes.Object, error) {
	return pytypes.Int(5), nil
}

// M__iter__ iterates the five fields.
func (v *versionInfo) M__iter__() (pytypes.Object, error) {
	return pytypes.NewIterator(v.fields()), nil
}

// M__getitem__ implements indexing and slicing of the field sequence.
func (v *versionInfo) M__getitem__(key pytypes.Object) (pytypes.Object, error) {
	return pytypes.GetItem(v.fields(), key)
}

// M__repr__ returns CPython's sys.version_info(...) repr.
func (v *versionInfo) M__repr__() (pytypes.Object, error) {
	return pytypes.String(fmt.Sprintf(
		"sys.version_info(major=%d, minor=%d, micro=%d, releaselevel='%s', serial=%d)",
		versionMajor, versionMinor, versionMicro, versionReleaseLevel, versionSerial)), nil
}

// M__str__ returns the same text as repr.
func (v *versionInfo) M__str__() (pytypes.Object, error) { return v.M__repr__() }

// Interface checks for versionInfo.
var (
	_ pytypes.Object       = (*versionInfo)(nil)
	_ pytypes.I__getattr__ = (*versionInfo)(nil)
	_ pytypes.I__len__     = (*versionInfo)(nil)
	_ pytypes.I__iter__    = (*versionInfo)(nil)
	_ pytypes.I__getitem__ = (*versionInfo)(nil)
	_ pytypes.I__repr__    = (*versionInfo)(nil)
	_ pytypes.I__str__     = (*versionInfo)(nil)
)
