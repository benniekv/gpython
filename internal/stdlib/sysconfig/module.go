// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package sysconfig provides the minimal sysconfig shim that Lib/zoneinfo's
// carried _tzpath.py imports. It shadows the carried Lib/sysconfig package
// until phase 74 rebuilds the full sysconfig module on the _sysconfig Go
// accelerator.
//
// FIXME phase 74: this is a minimal shadow module (like the phase 57
// annotationlib shim). It implements only the get_config_var/get_config_vars
// query surface _tzpath.py calls, with an empty TZPATH because gpython has no
// compiled-in Python build configuration; the full sysconfig module, the
// scheme/path API and the _sysconfigdata table are phase 74's.
package sysconfig

import "github.com/go-python/gpython/internal/pytypes"

// configVars is the minimal gpython configuration mapping. TZPATH is empty so
// Lib/zoneinfo's _tzpath keeps an empty search path and ZoneInfo uses its
// built-in UTC data (see internal/stdlib/zoneinfo).
var configVars = pytypes.NewStringDictFromItems(
	pytypes.DictItem{Key: "TZPATH", Value: pytypes.String("")},
)

// configVarsMethod implements sysconfig.get_config_vars(*args).
func configVarsMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"get_config_vars() takes no keyword arguments")
	}
	if len(args) == 0 {
		out := pytypes.NewStringDict()
		for _, key := range configVars.Keys() {
			if v, ok := configVars.Get(key); ok {
				out.Set(key, v)
			}
		}
		return out, nil
	}
	out := pytypes.NewList()
	for _, nameObj := range args {
		name, ok := nameObj.(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"get_config_vars() argument must be str, not %s", nameObj.Type().Name)
		}
		if v, ok := configVars.Get(string(name)); ok {
			out.Append(v)
		} else {
			out.Append(pytypes.None)
		}
	}
	return out, nil
}

// configVarMethod implements sysconfig.get_config_var(name).
func configVarMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"get_config_var() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"get_config_var() takes exactly 1 argument (%d given)", len(args))
	}
	name, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"get_config_var() argument 1 must be str, not %s", args[0].Type().Name)
	}
	if v, ok := configVars.Get(string(name)); ok {
		return v, nil
	}
	return pytypes.None, nil
}

// sysconfigModule is the minimal sysconfig module.
var sysconfigModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "sysconfig",
		Doc:  "Provide access to Python's configuration information.",
	},
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("get_config_vars", configVarsMethod, 0,
			"Return a dictionary containing all configuration variables."),
		pytypes.MustNewMethod("get_config_var", configVarMethod, 0,
			"Return the value of a single variable."),
	},
}

// init registers the minimal sysconfig module.
func init() {
	pytypes.RegisterModule(sysconfigModule)
}
