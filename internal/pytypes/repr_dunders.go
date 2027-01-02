// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Per-type __repr__ method descriptors for the Go builtin types.
//
// CPython gives every builtin type its own repr slot wrapper, so
// type(x).__repr__ is a distinct object per type and pprint's dispatch table
// keyed by type(x).__repr__ works. gpython's Go types inherit ObjectType's
// single __repr__ Method object, so list, bytes, set and their relatives all
// compared equal and collided in that table. InstallReprMethod gives each such
// type a distinct method object that still dispatches to the receiver's repr.

package pytypes

// InstallReprMethod installs a distinct __repr__ method object on t unless t
// already defines one. It exists for the builtin types that otherwise inherit
// ObjectType's shared descriptor.
func InstallReprMethod(t *Type) {
	if _, ok := t.Dict.Get("__repr__"); ok {
		return
	}
	t.Dict.Set("__repr__", MustNewMethod("__repr__", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		if kwargs.Len() != 0 {
			return nil, ExceptionNewf(TypeError, "__repr__() takes no keyword arguments")
		}
		if _, unbound := self.(*Module); unbound {
			if len(args) != 1 {
				return nil, ExceptionNewf(TypeError,
					"descriptor '__repr__' of '%s' object needs an argument", t.Name)
			}
			self = args[0]
			args = args[1:]
		}
		if len(args) != 0 {
			return nil, ExceptionNewf(TypeError, "__repr__() takes no arguments (%d given)", len(args))
		}
		return reprReceiver(self)
	}, 0, "Return repr(self)."))
}

// reprReceiver returns the repr of self without recursing through the
// __repr__ method installed by InstallReprMethod.
func reprReceiver(self Object) (Object, error) {
	if ty, ok := self.(*Type); ok && ty.ObjectType != nil && ty.ObjectType != TypeType {
		if res, ok, err := TypeCall0(self, "__repr__"); ok {
			return res, err
		}
	}
	if I, ok := self.(I__repr__); ok {
		return I.M__repr__()
	}
	return String("<" + self.Type().Name + " object>"), nil
}

// init installs the distinct descriptors on the pytypes-owned builtin types
// that pprint and reprlib dispatch on.
func init() {
	for _, t := range []*Type{
		ListType, BytesType, ByteArrayType, SetType, FrozenSetType,
		MappingProxyType, FrozenDictType,
		dictKeysViewType, dictItemsViewType, dictValuesViewType,
	} {
		InstallReprMethod(t)
	}
}
