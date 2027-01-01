// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The partial type of Modules/_functoolsmodule.c, including the 3.14
// Placeholder argument handling.

package functools

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// Partial is functools.partial: a callable storing a function, bound
// positional arguments (which may contain Placeholder) and keyword arguments.
type Partial struct {
	fn       pytypes.Object
	args     pytypes.Tuple
	keywords pytypes.StringDict
	dict     pytypes.StringDict
}

// Type returns functools.partial.
func (p *Partial) Type() *pytypes.Type { return partialType }

// GetDict returns the instance dictionary for attribute assignment.
func (p *Partial) GetDict() pytypes.StringDict { return p.dict }

// partialNew implements partial(func, /, *args, **keywords).
func partialNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "partial() takes at least 1 positional argument (0 given)")
	}
	fn := args[0]
	if !isCallable(fn) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "the first argument must be callable")
	}
	rest := args[1:]
	if len(rest) > 0 && rest[len(rest)-1] == Placeholder {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "trailing Placeholders are not allowed")
	}
	for _, item := range kwargs.Items() {
		if item.Value == Placeholder {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Placeholder cannot be passed as a keyword argument")
		}
	}
	totArgs := make(pytypes.Tuple, len(rest))
	copy(totArgs, rest)
	fnKeywords := pytypes.NewStringDict()
	if inner, ok := fn.(*Partial); ok {
		// Merge nested partials like CPython's _partial_new: the new
		// positional arguments fill the inner partial's Placeholder slots
		// left to right, and any extra arguments are appended after the
		// non-placeholder arguments.
		merged := make(pytypes.Tuple, 0, len(inner.args)+len(totArgs))
		next := 0
		for _, a := range inner.args {
			if a == Placeholder && next < len(totArgs) {
				merged = append(merged, totArgs[next])
				next++
				continue
			}
			merged = append(merged, a)
		}
		merged = append(merged, totArgs[next:]...)
		totArgs = merged
		for _, item := range inner.keywords.Items() {
			fnKeywords.Set(item.Key, item.Value)
		}
		fn = inner.fn
	}
	for _, item := range kwargs.Items() {
		fnKeywords.Set(item.Key, item.Value)
	}
	return &Partial{fn: fn, args: totArgs, keywords: fnKeywords, dict: pytypes.NewStringDict()}, nil
}

// isCallable reports whether o is callable, like builtins.callable.
func isCallable(o pytypes.Object) bool {
	if _, ok := o.(pytypes.I__call__); ok {
		return true
	}
	if t, ok := o.(*pytypes.Type); ok {
		if t.ObjectType == pytypes.TypeType {
			return true
		}
		return t.ObjectType != nil && t.ObjectType.Lookup("__call__") != nil
	}
	return false
}

// mergePlaceholders fills the Placeholder entries of p.args from callArgs,
// returning the final positional arguments and the unconsumed call arguments.
func mergePlaceholders(p *Partial, callArgs pytypes.Tuple) (pytypes.Tuple, pytypes.Tuple, error) {
	hasPlaceholder := false
	for _, a := range p.args {
		if a == Placeholder {
			hasPlaceholder = true
			break
		}
	}
	if !hasPlaceholder {
		out := make(pytypes.Tuple, 0, len(p.args)+len(callArgs))
		out = append(out, p.args...)
		out = append(out, callArgs...)
		return out, nil, nil
	}
	out := make(pytypes.Tuple, 0, len(p.args)+len(callArgs))
	used := 0
	for _, a := range p.args {
		if a != Placeholder {
			out = append(out, a)
			continue
		}
		if used >= len(callArgs) {
			return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"missing positional arguments in 'partial' call; expected more, got %d", len(callArgs))
		}
		out = append(out, callArgs[used])
		used++
	}
	out = append(out, callArgs[used:]...)
	return out, nil, nil
}

// M__call__ invokes the wrapped function with the bound and call arguments.
func (p *Partial) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ptoArgs, _, err := mergePlaceholders(p, args)
	if err != nil {
		return nil, err
	}
	merged := pytypes.NewStringDict()
	for _, item := range p.keywords.Items() {
		merged.Set(item.Key, item.Value)
	}
	for _, item := range kwargs.Items() {
		merged.Set(item.Key, item.Value)
	}
	return pytypes.Call(p.fn, ptoArgs, merged)
}

// M__get__ implements the descriptor protocol: binding a partial to an
// instance returns a bound method that passes the instance as the first
// positional argument.
func (p *Partial) M__get__(instance, owner pytypes.Object) (pytypes.Object, error) {
	if instance == nil || instance == pytypes.None {
		return p, nil
	}
	return pytypes.NewBoundMethod(instance, p), nil
}

// M__repr__ returns functools.partial(func, args..., k=v).
func (p *Partial) M__repr__() (pytypes.Object, error) {
	fnRepr, err := pytypes.ReprAsString(p.fn)
	if err != nil {
		return nil, err
	}
	parts := []string{fnRepr}
	for _, a := range p.args {
		s, err := pytypes.ReprAsString(a)
		if err != nil {
			return nil, err
		}
		parts = append(parts, s)
	}
	for _, item := range p.keywords.Items() {
		s, err := pytypes.ReprAsString(item.Value)
		if err != nil {
			return nil, err
		}
		parts = append(parts, item.Key+"="+s)
	}
	return pytypes.String("functools.partial(" + strings.Join(parts, ", ") + ")"), nil
}

// setupPartial installs the partial constructor, properties and
// class_getitem.
func setupPartial() {
	partialType.New = partialNew
	partialType.Dict.Set("func", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*Partial).fn, nil },
	})
	partialType.Dict.Set("args", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*Partial).args, nil },
	})
	partialType.Dict.Set("keywords", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*Partial).keywords, nil },
	})
	partialType.Dict.Set("__dict__", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*Partial).dict, nil },
	})
}

// Interface checks for Partial.
var (
	_ pytypes.I__call__ = (*Partial)(nil)
	_ pytypes.I__get__  = (*Partial)(nil)
	_ pytypes.I__repr__ = (*Partial)(nil)
	_ pytypes.IGetDict  = (*Partial)(nil)
)
