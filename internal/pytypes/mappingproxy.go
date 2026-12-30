// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The read-only mappingproxy type.
//
// CPython exposes types.MappingProxyType (builtins.mappingproxy) and uses it
// for EnumType.__members__ and re.Pattern.groupindex. gpython's dict is
// StringDict, so this minimal mappingproxy wraps a StringDict as a live
// read-only view. It is a prerequisite pulled forward for phase 54 (the re
// groupindex property) and phase 56 (the types shim requires it for enum).

package pytypes

// MappingProxyType is the mappingproxy builtin type.
var MappingProxyType = NewType("mappingproxy", "Read-only proxy of a mapping.")

// MappingProxy is a read-only view of a StringDict.
type MappingProxy struct {
	mapping StringDict
}

// NewMappingProxy wraps mapping in a MappingProxy. The proxy shares the
// dictionary's backing storage, so later changes to the mapping are visible.
func NewMappingProxy(mapping StringDict) *MappingProxy {
	return &MappingProxy{mapping: mapping}
}

// Mapping returns the underlying dictionary of the proxy.
func (p *MappingProxy) Mapping() StringDict {
	return p.mapping
}

// Type returns the Python type object.
func (p *MappingProxy) Type() *Type {
	return MappingProxyType
}

// mappingProxyNew implements mappingproxy(mapping).
func mappingProxyNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var mapping Object
	if err := UnpackTuple(args, kwargs, "mappingproxy", 1, 1, &mapping); err != nil {
		return nil, err
	}
	switch m := mapping.(type) {
	case StringDict:
		return NewMappingProxy(m), nil
	case *MappingProxy:
		return m, nil
	default:
		return nil, ExceptionNewf(TypeError, "mappingproxy() argument must be a mapping, not %s", mapping.Type().Name)
	}
}

func init() {
	MappingProxyType.New = mappingProxyNew
}

// M__len__ returns the number of keys.
func (p *MappingProxy) M__len__() (Object, error) {
	return Int(p.mapping.Len()), nil
}

// M__getitem__ returns the value for a string key.
func (p *MappingProxy) M__getitem__(key Object) (Object, error) {
	return p.mapping.M__getitem__(key)
}

// M__iter__ returns an iterator over the keys.
func (p *MappingProxy) M__iter__() (Object, error) {
	return p.mapping.M__iter__()
}

// M__contains__ reports whether key is in the mapping.
func (p *MappingProxy) M__contains__(key Object) (Object, error) {
	s, ok := key.(String)
	if !ok {
		return False, nil
	}
	_, found := p.mapping.Get(string(s))
	if found {
		return True, nil
	}
	return False, nil
}

// M__repr__ returns mappingproxy(dict_repr), matching CPython's repr.
func (p *MappingProxy) M__repr__() (Object, error) {
	inner, err := p.mapping.M__repr__()
	if err != nil {
		return nil, err
	}
	return String("mappingproxy(" + string(inner.(String)) + ")"), nil
}

// M__str__ returns the underlying dict's str, matching CPython's mappingproxy
// str (which delegates to dict.__str__ and prints {'k': v}).
func (p *MappingProxy) M__str__() (Object, error) {
	return p.mapping.M__str__()
}

// M__eq__ compares the proxy with another mappingproxy or dict by contents.
func (p *MappingProxy) M__eq__(other Object) (Object, error) {
	switch o := other.(type) {
	case *MappingProxy:
		return p.mapping.M__eq__(o.mapping)
	case StringDict:
		return p.mapping.M__eq__(o)
	}
	return NotImplemented, nil
}

// M__ne__ is the negation of M__eq__.
func (p *MappingProxy) M__ne__(other Object) (Object, error) {
	res, err := p.M__eq__(other)
	if err != nil {
		return nil, err
	}
	if res == NotImplemented {
		return NotImplemented, nil
	}
	return NewBool(!bool(res.(Bool))), nil
}

// get implements mappingproxy.get(key, default=None).
func mappingProxyGet(self Object, args Tuple, kwargs StringDict) (Object, error) {
	p := self.(*MappingProxy)
	var key Object
	var def Object = None
	if err := UnpackTuple(args, kwargs, "get", 1, 2, &key, &def); err != nil {
		return nil, err
	}
	s, ok := key.(String)
	if !ok {
		return def, nil
	}
	if v, found := p.mapping.Get(string(s)); found {
		return v, nil
	}
	return def, nil
}

// keys returns the keys as a tuple in insertion order.
func mappingProxyKeys(self Object, args Tuple, kwargs StringDict) (Object, error) {
	p := self.(*MappingProxy)
	if err := UnpackTuple(args, kwargs, "keys", 0, 0); err != nil {
		return nil, err
	}
	items := p.mapping.Keys()
	out := make(Tuple, len(items))
	for i, k := range items {
		out[i] = String(k)
	}
	return out, nil
}

// values returns the values as a tuple in insertion order.
func mappingProxyValues(self Object, args Tuple, kwargs StringDict) (Object, error) {
	p := self.(*MappingProxy)
	if err := UnpackTuple(args, kwargs, "values", 0, 0); err != nil {
		return nil, err
	}
	items := p.mapping.Items()
	out := make(Tuple, len(items))
	for i, it := range items {
		out[i] = it.Value
	}
	return out, nil
}

// items returns the (key, value) pairs as a tuple in insertion order.
func mappingProxyItems(self Object, args Tuple, kwargs StringDict) (Object, error) {
	p := self.(*MappingProxy)
	if err := UnpackTuple(args, kwargs, "items", 0, 0); err != nil {
		return nil, err
	}
	items := p.mapping.Items()
	out := make(Tuple, len(items))
	for i, it := range items {
		out[i] = Tuple{String(it.Key), it.Value}
	}
	return out, nil
}

func init() {
	MappingProxyType.Dict.Set("get", MustNewMethod("get", mappingProxyGet, 0, "Return the value for key if key is in the dictionary, else default."))
	MappingProxyType.Dict.Set("keys", MustNewMethod("keys", mappingProxyKeys, 0, "Return the keys of the mapping."))
	MappingProxyType.Dict.Set("values", MustNewMethod("values", mappingProxyValues, 0, "Return the values of the mapping."))
	MappingProxyType.Dict.Set("items", MustNewMethod("items", mappingProxyItems, 0, "Return the items of the mapping."))
}

var (
	_ Object        = (*MappingProxy)(nil)
	_ I__len__      = (*MappingProxy)(nil)
	_ I__getitem__  = (*MappingProxy)(nil)
	_ I__iter__     = (*MappingProxy)(nil)
	_ I__contains__ = (*MappingProxy)(nil)
	_ I__repr__     = (*MappingProxy)(nil)
	_ I__eq__       = (*MappingProxy)(nil)
	_ I__ne__       = (*MappingProxy)(nil)
)
