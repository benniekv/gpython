// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Hooks the Go typing runtime calls into internal/stdlib/typing.
//
// CPython 3.15's C _typing module delegates substitution, subscription
// preparation and unpacking to Python functions in Lib/typing.py
// (_typevar_subst, _paramspec_subst, _paramspec_prepare_subst,
// _typevartuple_prepare_subst, typing.Unpack and
// typing._generic_class_getitem). The Go _typing module exposes Python helper
// functions that import sys and reach the loaded typing module, and registers
// them here so the Go type parameters produce the exact CPython behaviour.

package pytypes

// TypingHooks holds the Python helpers installed by the _typing module. A nil
// field means the Python typing module is not loaded and the Go fallbacks in
// typeparam.go / internal.go apply.
type TypingHooks struct {
	// TypeVarSubst implements TypeVar.__typing_subst__(self, arg).
	TypeVarSubst func(self, arg Object) (Object, error)
	// ParamSpecSubst implements ParamSpec.__typing_subst__(self, arg).
	ParamSpecSubst func(self, arg Object) (Object, error)
	// ParamSpecPrepareSubst implements ParamSpec.__typing_prepare_subst__.
	ParamSpecPrepareSubst func(self, alias, args Object) (Object, error)
	// TypeVarTuplePrepareSubst implements TypeVarTuple.__typing_prepare_subst__.
	TypeVarTuplePrepareSubst func(self, alias, args Object) (Object, error)
	// Unpack returns typing.Unpack[obj] for the type parameter iterators.
	Unpack func(obj Object) (Object, error)
	// GenericClassGetItem returns typing._generic_class_getitem(cls, args) for
	// a PEP 695 generic class subscription.
	GenericClassGetItem func(cls, args Object) (Object, error)
}

// typingHooks is the active hook set. _typing is imported once per Context;
// tests run contexts sequentially, and the last loaded module supplies the
// Python helpers.
//
// FIXME phase 75: hook storage is process-wide rather than per Context; a
// second Context importing typing replaces the helpers while the first may
// still run. The full annotationlib/typing integration owns per-context
// storage.
var typingHooks TypingHooks

// RegisterTypingHooks installs the Python typing helpers. It is called from
// the _typing module body when the module executes.
func RegisterTypingHooks(hooks TypingHooks) {
	typingHooks = hooks
}
