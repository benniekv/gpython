// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Python-defined descriptors.
//
// A class attribute that is an instance of a Python class defining __get__,
// __set__ or __delete__ (Lib/enum.py's property is one) participates in the
// descriptor protocol like CPython's PyDescr_IsData objects. gpython's Go
// descriptors implement the I__get__/I__set__/I__delete__ interfaces; this
// file adds the fallback for Python-defined ones.

package pytypes

// pythonDescriptor invokes attr (__get__, __set__ or __delete__) defined on
// the class of res. It reports false when res has no such Python descriptor
// method.
func pythonDescriptor(res Object, attr string, args Tuple) (Object, bool, error) {
	if res == nil {
		return nil, false, nil
	}
	t := res.Type()
	if t == nil {
		return nil, false, nil
	}
	fn := t.Lookup(attr)
	if fn == nil {
		return nil, false, nil
	}
	method := fn
	if getter, ok := fn.(I__get__); ok {
		bound, err := getter.M__get__(res, t)
		if err != nil {
			return nil, true, err
		}
		method = bound
	}
	out, err := Call(method, args, NewStringDict())
	return out, true, err
}
