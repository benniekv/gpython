// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package errno implements CPython 3.15's errno module.
//
// CPython's errno is a built-in C module (Modules/errnomodule.c); gpython
// registers the measured 134 symbols and the errorcode dictionary as a Go
// module. The values are the Linux x86_64 numbers measured from CPython
// 3.15.3 (errno_data.go).
//
// Deviation from CPython 3.15: the module is a Go built-in with a data table
// generated from the measured oracle, not the C platform table; its values
// match Linux x86_64 only. FIXME phase 63: a platform-specific table would
// need build tags, which no later phase owns.
package errno

import "github.com/go-python/gpython/internal/pytypes"

// errnoModule is the errno module implementation registered at init.
var errnoModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "errno",
		Doc:  "This module makes available standard errno system symbols.",
	},
	// The C module has no __builtins__ global; deleting the one
	// initModuleAttrs installs keeps dir(errno) matching CPython 3.15.
	CodeSrc: "del __builtins__\n",
}

// init fills the errno module globals and registers it.
func init() {
	items := make([]pytypes.DictItem, 0, len(errnoConstants)+1)
	for name, value := range errnoConstants {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(value)})
	}
	code := pytypes.NewStringDictSized(len(errorCode))
	for codeValue, name := range errorCode {
		code.M__setitem__(pytypes.Int(codeValue), pytypes.String(name))
	}
	items = append(items, pytypes.DictItem{Key: "errorcode", Value: code})
	errnoModule.Globals = pytypes.NewStringDictFromItems(items...)
	pytypes.RegisterModule(errnoModule)
}
