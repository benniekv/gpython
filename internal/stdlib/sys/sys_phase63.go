// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package sys

import "github.com/go-python/gpython/internal/pytypes"

// sysClinicNoArgs reproduces CPython 3.15 Argument Clinic's zero-argument
// validation wording for a sys function, including the qualified name.
func sysClinicNoArgs(qualified string, args pytypes.Tuple, kwargs pytypes.StringDict) error {
	if kwargs.Len() > 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "%s() takes no keyword arguments", qualified)
	}
	if len(args) > 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "%s() takes no arguments (%d given)", qualified, len(args))
	}
	return nil
}

// sys_getcpuconfig implements CPython 3.15's private
// sys._get_cpu_count_config(), which reports the configured -X cpu_count
// override (-1 when unset). gpython has no such option.
//
// FIXME phase 74: the rebuilt sys module owns the cpu_count configuration.
func sys_getcpuconfig(self pytypes.Object) (pytypes.Object, error) {
	return pytypes.Int(-1), nil
}

// sys_audit implements sys.audit(event, *args). gpython has no audit hook
// table yet, so no hooks run and the call returns None.
//
// FIXME phase 74: the rebuilt sys module owns the audit hook mechanism
// (sys.addaudithook) and the CPython audit events.
func sys_audit(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"audit() takes no keyword arguments")
	}
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"audit() takes at least 1 argument (0 given)")
	}
	if _, ok := args[0].(pytypes.String); !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"audit() argument 1 must be str, not %s", args[0].Type().Name)
	}
	return pytypes.None, nil
}
