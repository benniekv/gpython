// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Metaclass method dispatch for class objects.

package pytypes

// callMetaclassMethod looks up name in the metaclass MRO of cls (not cls's own
// MRO), binds it to cls and calls it with args and kwargs. It reports false
// when the metaclass has no such attribute.
func callMetaclassMethod(cls *Type, name string, args Tuple, kwargs StringDict) (Object, bool, error) {
	meta := cls.ObjectType
	if meta == nil {
		return nil, false, nil
	}
	fn := meta.Lookup(name)
	if fn == nil {
		return nil, false, nil
	}
	if getter, ok := fn.(I__get__); ok {
		bound, err := getter.M__get__(cls, meta)
		if err != nil {
			return nil, true, err
		}
		out, err := Call(bound, args, kwargs)
		return out, true, err
	}
	out, err := Call(fn, args, kwargs)
	return out, true, err
}

// typeDunderStr implements type.__str__(cls) by delegating to repr(cls), so a
// metaclass that overrides __repr__ (EnumType) controls str(class) too.
func typeDunderStr(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("__str__", self, args)
	if err != nil {
		return nil, err
	}
	if err := dunderNoArgs("type.__str__", rest); err != nil {
		return nil, err
	}
	if t, ok := recv.(*Type); ok && t.IsClass() {
		return t.M__repr__()
	}
	return Repr(recv)
}
