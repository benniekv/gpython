// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The itemgetter, attrgetter and methodcaller callable types of
// Modules/_operator.c.

package operator

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// itemgetterDoc is CPython 3.15's operator.itemgetter.__doc__.
const itemgetterDoc = `Return a callable object that fetches the given item(s) from its operand.
After f = itemgetter(2), the call f(r) returns r[2].
After g = itemgetter(2, 5, 3), the call g(r) returns (r[2], r[5], r[3])`

// attrgetterDoc is CPython 3.15's operator.attrgetter.__doc__.
const attrgetterDoc = `Return a callable object that fetches the given attribute(s) from its operand.
After f = attrgetter('name'), the call f(r) returns r.name.
After g = attrgetter('name', 'date'), the call g(r) returns (r.name, r.date).
After h = attrgetter('name.first', 'name.last'), the call h(r) returns
(r.name.first, r.name.last).`

// methodcallerDoc is CPython 3.15's operator.methodcaller.__doc__.
const methodcallerDoc = `Return a callable object that calls the given method on its operand.
After f = methodcaller('name'), the call f(r) returns r.name().
After g = methodcaller('name', 'foo', bar=1), the call g(r) returns
r.name('foo', bar=1).`

// Getter types. The Module field "operator" makes DisplayName report
// operator.itemgetter as CPython's repr does.
var (
	itemgetterType   = pytypes.NewTypeInModule("itemgetter", "operator", itemgetterDoc)
	attrgetterType   = pytypes.NewTypeInModule("attrgetter", "operator", attrgetterDoc)
	methodcallerType = pytypes.NewTypeInModule("methodcaller", "operator", methodcallerDoc)
)

// setupGetterTypes installs the constructors and readies the getter types.
func setupGetterTypes() {
	itemgetterType.New = itemgetterNew
	attrgetterType.New = attrgetterNew
	methodcallerType.New = methodcallerNew
	for _, t := range []*pytypes.Type{itemgetterType, attrgetterType, methodcallerType} {
		if err := t.Ready(); err != nil {
			panic(err)
		}
	}
}

// itemgetter is a callable that fetches one or more items.
type itemgetter struct {
	items []pytypes.Object
}

// Type returns operator.itemgetter.
func (g *itemgetter) Type() *pytypes.Type { return itemgetterType }

// itemgetterNew implements operator.itemgetter(item, ...).
func itemgetterNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "itemgetter() takes no keyword arguments")
	}
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "itemgetter expected 1 argument, got %d", len(args))
	}
	items := make([]pytypes.Object, len(args))
	copy(items, args)
	return &itemgetter{items: items}, nil
}

// M__call__ fetches the items from the single positional argument.
func (g *itemgetter) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "itemgetter() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "itemgetter expected 1 argument, got %d", len(args))
	}
	if len(g.items) == 1 {
		return pytypes.GetItem(args[0], g.items[0])
	}
	out := make(pytypes.Tuple, len(g.items))
	for i, key := range g.items {
		item, err := pytypes.GetItem(args[0], key)
		if err != nil {
			return nil, err
		}
		out[i] = item
	}
	return out, nil
}

// M__repr__ returns operator.itemgetter(...) like CPython.
func (g *itemgetter) M__repr__() (pytypes.Object, error) {
	parts := make([]string, len(g.items))
	for i, item := range g.items {
		s, err := pytypes.ReprAsString(item)
		if err != nil {
			return nil, err
		}
		parts[i] = s
	}
	return pytypes.String("operator.itemgetter(" + strings.Join(parts, ", ") + ")"), nil
}

// attrgetter is a callable that fetches one or more dotted attributes.
type attrgetter struct {
	names []string
}

// Type returns operator.attrgetter.
func (g *attrgetter) Type() *pytypes.Type { return attrgetterType }

// attrgetterNew implements operator.attrgetter(attr, ...).
func attrgetterNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "attrgetter() takes no keyword arguments")
	}
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "attrgetter expected 1 argument, got %d", len(args))
	}
	names := make([]string, len(args))
	for i, arg := range args {
		s, ok := arg.(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "attribute name must be string, not '%s'", arg.Type().Name)
		}
		names[i] = string(s)
	}
	return &attrgetter{names: names}, nil
}

// attrChain resolves a dotted attribute name on obj.
func attrChain(obj pytypes.Object, name string) (pytypes.Object, error) {
	cur := obj
	for _, part := range strings.Split(name, ".") {
		next, err := pytypes.GetAttrString(cur, part)
		if err != nil {
			return nil, err
		}
		cur = next
	}
	return cur, nil
}

// M__call__ fetches the attributes from the single positional argument.
func (g *attrgetter) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "attrgetter() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "attrgetter expected 1 argument, got %d", len(args))
	}
	if len(g.names) == 1 {
		return attrChain(args[0], g.names[0])
	}
	out := make(pytypes.Tuple, len(g.names))
	for i, name := range g.names {
		v, err := attrChain(args[0], name)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// M__repr__ returns operator.attrgetter(...) like CPython.
func (g *attrgetter) M__repr__() (pytypes.Object, error) {
	parts := make([]string, len(g.names))
	for i, name := range g.names {
		s, err := pytypes.ReprAsString(pytypes.String(name))
		if err != nil {
			return nil, err
		}
		parts[i] = s
	}
	return pytypes.String("operator.attrgetter(" + strings.Join(parts, ", ") + ")"), nil
}

// methodcaller is a callable that calls a named method with fixed arguments.
type methodcaller struct {
	name   string
	args   pytypes.Tuple
	kwargs pytypes.StringDict
}

// Type returns operator.methodcaller.
func (g *methodcaller) Type() *pytypes.Type { return methodcallerType }

// methodcallerNew implements operator.methodcaller(name, /, *args, **kwargs).
func methodcallerNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "methodcaller needs at least one argument, the method name")
	}
	name, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "method name must be a string, not '%s'", args[0].Type().Name)
	}
	storedArgs := make(pytypes.Tuple, len(args)-1)
	copy(storedArgs, args[1:])
	storedKwargs := pytypes.NewStringDict()
	for _, item := range kwargs.Items() {
		storedKwargs.Set(item.Key, item.Value)
	}
	return &methodcaller{name: string(name), args: storedArgs, kwargs: storedKwargs}, nil
}

// M__call__ calls the named method on the single positional argument.
func (g *methodcaller) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "methodcaller() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "methodcaller expected 1 argument, got %d", len(args))
	}
	method, err := pytypes.GetAttrString(args[0], g.name)
	if err != nil {
		return nil, err
	}
	return pytypes.Call(method, g.args, g.kwargs)
}

// M__repr__ returns operator.methodcaller(...) like CPython.
func (g *methodcaller) M__repr__() (pytypes.Object, error) {
	name, err := pytypes.ReprAsString(pytypes.String(g.name))
	if err != nil {
		return nil, err
	}
	parts := []string{name}
	for _, arg := range g.args {
		s, err := pytypes.ReprAsString(arg)
		if err != nil {
			return nil, err
		}
		parts = append(parts, s)
	}
	for _, item := range g.kwargs.Items() {
		s, err := pytypes.ReprAsString(item.Value)
		if err != nil {
			return nil, err
		}
		parts = append(parts, item.Key+"="+s)
	}
	return pytypes.String("operator.methodcaller(" + strings.Join(parts, ", ") + ")"), nil
}

// Interface checks for the getter callables.
var (
	_ pytypes.I__call__ = (*itemgetter)(nil)
	_ pytypes.I__call__ = (*attrgetter)(nil)
	_ pytypes.I__call__ = (*methodcaller)(nil)
	_ pytypes.I__repr__ = (*itemgetter)(nil)
	_ pytypes.I__repr__ = (*attrgetter)(nil)
	_ pytypes.I__repr__ = (*methodcaller)(nil)
)
