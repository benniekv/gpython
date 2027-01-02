// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unbound call support for the Go str methods.
//
// The carried Lib/string package and several carried modules call str methods
// through the type, for example map(str.capitalize, words) and
// str.split("a b"). gpython's Method for a Go type method receives a typed nil
// *Module as self when it is read from the type and called directly; the
// wrappers installed here move the first positional argument into self, which
// is the behaviour of CPython's method_descriptor.

package pytypes

// strUnboundGuard reports whether self is the typed nil *Module that
// Method.M__call__ passes for an unbound Go type method.
func strUnboundGuard(self Object) bool {
	_, ok := self.(*Module)
	return ok
}

// init wraps the ordinary str methods so an unbound call through the type
// supplies the string receiver. Methods added by other files in this package
// that run after this init are wrapped only if they are present; encode
// (a ContextPyCFunction), maketrans (METH_STATIC) and the dunder methods are
// left untouched.
func init() {
	for _, name := range StringType.Dict.Keys() {
		if len(name) >= 2 && name[0] == '_' && name[1] == '_' {
			continue
		}
		obj, ok := StringType.Dict.Get(name)
		if !ok {
			continue
		}
		m, ok := obj.(*Method)
		if !ok || m.Flags != 0 || m.ContextFunction() != nil {
			continue
		}
		orig := m
		methodName := name
		wrapped := MustNewMethod(methodName, func(self Object, args Tuple, kwargs StringDict) (Object, error) {
			if strUnboundGuard(self) {
				if len(args) == 0 {
					return nil, ExceptionNewf(TypeError,
						"unbound method str.%s() needs an argument", methodName)
				}
				self = args[0]
				args = args[1:]
			}
			return orig.CallWithKeywords(self, args, kwargs)
		}, 0, m.Doc)
		StringType.Dict.Set(name, wrapped)
	}
}
