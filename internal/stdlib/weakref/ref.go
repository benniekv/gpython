// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The minimal _weakref.ref, ProxyType and CallableProxyType types that the
// carried Lib/weakref.py subclasses and imports when copy.py loads.

package weakref

import "github.com/go-python/gpython/internal/pytypes"

// refType is _weakref.ref, also exported as _weakref.ReferenceType. The
// carried Lib/weakref.py subclasses it (KeyedRef and WeakMethod), so it is an
// acceptable base type.
var refType = pytypes.NewTypeInModule("ReferenceType", "_weakref",
	"ReferenceType(object, callback=None) -> weak reference object")

// proxyType and callableProxyType are the two names CPython gives its proxy
// classes. gpython's proxy() returns the target itself, so they exist to keep
// weakref.ProxyTypes and the module surface intact.
var (
	proxyType         = pytypes.NewTypeInModule("ProxyType", "_weakref", "proxy object")
	callableProxyType = pytypes.NewTypeInModule("CallableProxyType", "_weakref",
		"callable proxy object")
)

// refObject is one reference object created by _weakref.ref.
//
// FIXME phase 74: target is a strong reference, not a weak reference.
type refObject struct {
	target pytypes.Object
}

// refNew implements ref(object, callback=None). The callback, when present, is
// accepted and ignored because gpython cannot observe reachability.
func refNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		for _, item := range kwargs.Items() {
			if item.Key != "ob" && item.Key != "callback" {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"ref() got an unexpected keyword argument '%s'", item.Key)
			}
		}
	}
	var ob, callback pytypes.Object
	err := pytypes.UnpackTuple(args, kwargs, "ref", 1, 2, &ob, &callback)
	if err != nil {
		return nil, err
	}
	return &refObject{target: ob}, nil
}

// Type returns the _weakref.ReferenceType type.
func (r *refObject) Type() *pytypes.Type { return refType }

// M__call__ returns the referent. gpython keeps a strong reference, so it is
// never dead.
func (r *refObject) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "ref", 0, 0); err != nil {
		return nil, err
	}
	return r.target, nil
}

// M__eq__ compares two reference objects by referent identity.
func (r *refObject) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	o, ok := other.(*refObject)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	eq, err := pytypes.Eq(r.target, o.target)
	if err != nil {
		return nil, err
	}
	return eq, nil
}

// M__ne__ is the negation of M__eq__.
func (r *refObject) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	eq, err := r.M__eq__(other)
	if err != nil {
		return nil, err
	}
	if eq == pytypes.NotImplemented {
		return pytypes.NotImplemented, nil
	}
	return pytypes.NewBool(eq != pytypes.True), nil
}

// init marks refType subclassable and installs the constructor.
func init() {
	refType.Flags |= pytypes.TPFLAGS_BASETYPE
	refType.New = refNew
}

// Interface checks for refObject.
var (
	_ pytypes.Object    = (*refObject)(nil)
	_ pytypes.I__call__ = (*refObject)(nil)
	_ pytypes.I__eq__   = (*refObject)(nil)
	_ pytypes.I__ne__   = (*refObject)(nil)
)
