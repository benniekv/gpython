// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package bisect implements CPython's _bisect accelerator (Modules/_bisectmodule.c)
// and registers the Python module _bisect.
//
// The carried pure-Python Lib/bisect.py defines the same four functions and
// then overwrites them with `from _bisect import *`; bisect_left and
// bisect_right are exposed as the aliases bisect_right and bisect_right by
// Lib/bisect.py itself. The Python module bisect is the carried source and is
// never reimplemented in Go.
package bisect

// The _bisect module surface.
//
// CPython 3.15's _bisect exposes exactly bisect_left, bisect_right,
// insort_left and insort_right (measured with dir(_bisect)). The module has no
// __all__ and no public constants.

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// bisectModule is the _bisect ModuleImpl registered at package init.
var bisectModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_bisect"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.None},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("bisect_left", bisectLeftMethod, 0,
			"Return the index where to insert item x in list a, assuming a is sorted."),
		pytypes.MustNewMethod("bisect_right", bisectRightMethod, 0,
			"Return the index where to insert item x in list a, assuming a is sorted."),
		pytypes.MustNewMethod("insort_left", insortLeftMethod, 0,
			"Insert item x in list a, and keep it sorted assuming a is sorted."),
		pytypes.MustNewMethod("insort_right", insortRightMethod, 0,
			"Insert item x in list a, and keep it sorted assuming a is sorted."),
	},
}

// init registers the _bisect module.
func init() {
	pytypes.RegisterModule(bisectModule)
}
