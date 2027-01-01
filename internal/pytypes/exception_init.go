// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// BaseException.__init__, needed by Python exception subclasses.
//
// SMOKE-FIX: json.loads('01') raised JSONDecodeError whose str was the raw
// three-argument tuple ('Extra data', '01', 1), because JSONDecodeError's
// Python __init__ calls ValueError.__init__(self, errmsg) and gpython had no
// BaseException.__init__ method to copy errmsg into Exception.Args. Adding
// this method made BaseException.__init__(self, *args) record args as
// CPython 3.15 does. A Go method read from the class object does not bind to
// the instance, so the call from ExceptionClass.__init__ passes the
// exception instance as the first positional argument.

package pytypes

// init registers BaseException.__init__.
func init() {
	BaseException.Dict.Set("__init__", MustNewMethod("__init__", baseExceptionInit, 0,
		"Initialize self.  See help(type(self)) for accurate signature."))
}

// baseExceptionInit implements BaseException.__init__(self, *args), setting
// the exception's .args tuple to the arguments given.
func baseExceptionInit(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "%s() takes no keyword arguments", self.Type().Name)
	}
	e, ok := self.(*Exception)
	if !ok {
		// A Go method read from the class object (ValueError.__init__) does
		// not bind to the instance; the caller passes the instance as the
		// first argument.
		if len(args) > 0 {
			if first, ok := args[0].(*Exception); ok {
				e = first
				args = args[1:]
			}
		}
	}
	if e == nil {
		typeName := "object"
		if self != nil && self.Type() != nil {
			typeName = self.Type().DisplayName()
		}
		return nil, ExceptionNewf(TypeError,
			"descriptor '__init__' for 'BaseException' objects doesn't apply to a '%s' object",
			typeName)
	}
	e.Args = args.Copy()
	return None, nil
}
