// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The object.__class__ attribute.

package pytypes

// init registers __class__ on object, returning the type of the instance.
// Carried modules such as Lib/codecs.py read self.__class__ (CodecInfo.__repr__
// uses self.__class__.__module__ and __qualname__).
func init() {
	ObjectType.Dict.Set("__class__", &Property{
		Fget: func(self Object) (Object, error) {
			if self == nil {
				return None, nil
			}
			t := self.Type()
			if t == nil {
				return None, nil
			}
			return t, nil
		},
		Fset: func(self, value Object) error {
			return ExceptionNewf(TypeError, "__class__ assignment only supported for mutable types or ModuleType subclasses")
		},
		Fdel: func(self Object) error {
			return ExceptionNewf(TypeError, "can't delete __class__ attribute")
		},
	})
}
