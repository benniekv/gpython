// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// list.extend accepting any iterable.
//
// CPython 3.15's list.extend(iterable) accepts any iterable object, not just
// a list or tuple. typing._generic_class_getitem calls new_args.extend(new_arg)
// with a tuple for a TypeVarTuple parameter; the old implementation only
// handled *List and silently appended nothing for a tuple, so a PEP 695 class
// generic over a TypeVarTuple subscribed to GT[()].

package pytypes

// listExtend implements list.extend(iterable), accepting any iterable and
// rejecting a non-iterable with CPython 3.15's "'<type>' object is not
// iterable" TypeError. Extending a list with itself copies its items first.
func listExtend(self Object, args Tuple) (Object, error) {
	listSelf, ok := self.(*List)
	if !ok {
		return nil, ExceptionNewf(TypeError, "descriptor 'extend' for 'list' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "extend() takes exactly one argument (%d given)", len(args))
	}
	other := args[0]
	if oList, ok := other.(*List); ok {
		if oList == listSelf {
			listSelf.Items = append(listSelf.Items, oList.Items...)
			return NoneType{}, nil
		}
		listSelf.Items = append(listSelf.Items, oList.Items...)
		return NoneType{}, nil
	}
	var extra []Object
	err := Iterate(other, func(item Object) bool {
		extra = append(extra, item)
		return false
	})
	if err != nil {
		if IsException(TypeError, err) {
			return nil, ExceptionNewf(TypeError, "'%s' object is not iterable", other.Type().Name)
		}
		return nil, err
	}
	listSelf.Items = append(listSelf.Items, extra...)
	return NoneType{}, nil
}
