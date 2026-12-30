// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// PEP 667 frame locals proxy (phase 36).
//
// Frame.f_locals returns a write-through FrameLocalsProxy for optimized
// scopes. The proxy reads and writes the frame's fast locals, cells and free
// variables live, keeps extra keys not corresponding to local variables in a
// shared per-frame dictionary, and compares equal only to proxies of the same
// frame. The locals() builtin returns an independent snapshot instead (see
// Frame.BuiltinLocals).
//
// Deviation from CPython 3.15: gpython's hashable-key support is limited to
// the object types pytypes.hashObject supports (str, int, bool, None, tuple,
// type and generic/union aliases), because gpython's builtin dict is
// string-keyed. String keys, which local variable names always are, behave as
// CPython does.

package pytypes

// localsProxyEntry is one key/value pair of a frame's locals mapping. Keys are
// Objects because a PEP 667 proxy accepts arbitrary hashable extra keys; local
// variable keys are always String.
type localsProxyEntry struct {
	key   Object
	value Object
}

type frameLocalKind uint8

const (
	localNone frameLocalKind = iota
	localFast
	localCell
	localFree
)

// FrameLocalsProxy is the PEP 667 write-through view of an optimized frame's
// local namespace. Every access to Frame.f_locals returns a new proxy, so a
// proxy does not create a reference cycle with its frame, but all proxies of
// one frame share the frame's extra-key dictionary.
type FrameLocalsProxy struct {
	frame *Frame
	// reprActive guards M__repr__ against a proxy reachable from its own
	// frame, printing CPython's "{...}" placeholder instead of recursing.
	reprActive bool
}

// FrameLocalsProxyType is the Python type of a FrameLocalsProxy.
var FrameLocalsProxyType = NewType("FrameLocalsProxy", "Mapping of a frame's local variables")

// NewFrameLocalsProxy returns a new write-through proxy for frame.
func NewFrameLocalsProxy(frame *Frame) *FrameLocalsProxy {
	return &FrameLocalsProxy{frame: frame}
}

// Type returns the proxy's Python type.
func (p *FrameLocalsProxy) Type() *Type {
	return FrameLocalsProxyType
}

// Snapshot returns an independent StringDict copy of the mapping, including
// the frame's extra keys that have string keys. Non-string extra keys cannot
// be represented in gpython's string-keyed dict and are omitted.
func (p *FrameLocalsProxy) Snapshot() StringDict {
	return p.frame.LocalsSnapshot()
}

// localSymbol resolves a local variable name to its storage kind and index.
// Cell and free variables take priority over the varnames slot because a cell
// argument's fast slot is cleared when its cell is created. Hidden compiler
// temporaries are not part of the mapping.
func (f *Frame) localSymbol(name string) (frameLocalKind, int, bool) {
	if f.Code == nil || f.Code.HiddenVarnames[name] {
		return localNone, 0, false
	}
	co := f.Code
	for i, cellName := range co.Cellvars {
		if cellName == name {
			return localCell, i, true
		}
	}
	for i, freeName := range co.Freevars {
		if freeName == name {
			return localFree, i, true
		}
	}
	end := len(co.Varnames)
	if int(co.Nlocals) < end {
		end = int(co.Nlocals)
	}
	for i := 0; i < end; i++ {
		if co.Varnames[i] == name {
			return localFast, i, true
		}
	}
	return localNone, 0, false
}

// localSlot reads the value of a resolved local variable. The bool result is
// false when a fast slot is unbound or a cell holds nil.
func (f *Frame) localSlot(kind frameLocalKind, index int) (Object, bool) {
	co := f.Code
	if co == nil {
		return nil, false
	}
	switch kind {
	case localFast:
		if index < len(f.Localsplus) && f.Localsplus[index] != nil {
			return f.Localsplus[index], true
		}
	case localCell:
		slot := int(co.Nlocals) + index
		if slot < len(f.Localsplus) {
			if cell, ok := f.Localsplus[slot].(*Cell); ok && cell != nil {
				if value := cell.Get(); value != nil {
					return value, true
				}
			}
		}
	case localFree:
		slot := int(co.Nlocals) + len(co.Cellvars) + index
		if slot < len(f.Localsplus) {
			if cell, ok := f.Localsplus[slot].(*Cell); ok && cell != nil {
				if value := cell.Get(); value != nil {
					return value, true
				}
			}
		}
	}
	return nil, false
}

// localValue resolves name and reads its value. found reports whether the
// name is a local variable, cell or free variable symbol at all, and bound
// whether its slot currently has a value.
func (f *Frame) localValue(name string) (value Object, kind frameLocalKind, found, bound bool) {
	kind, index, found := f.localSymbol(name)
	if !found {
		return nil, localNone, false, false
	}
	value, bound = f.localSlot(kind, index)
	return value, kind, true, bound
}

// setLocalValue writes a value into a resolved fast local, cell or free
// variable slot, creating a cell if a cell slot is unexpectedly nil.
func (f *Frame) setLocalValue(kind frameLocalKind, index int, value Object) {
	co := f.Code
	if co == nil {
		return
	}
	switch kind {
	case localFast:
		if index < len(f.Localsplus) {
			f.Localsplus[index] = value
		}
	case localCell, localFree:
		slot := int(co.Nlocals) + index
		if kind == localFree {
			slot += len(co.Cellvars)
		}
		if slot >= len(f.Localsplus) {
			return
		}
		cell, ok := f.Localsplus[slot].(*Cell)
		if !ok || cell == nil {
			f.Localsplus[slot] = NewCell(value)
			return
		}
		cell.Set(value)
	}
}

// localEntries returns the mapping's entries in CPython's order: defined
// varnames, cell variables, free variables for optimized code, then extra
// proxy keys. Hidden compiler temporaries and unbound slots are omitted.
func (f *Frame) localEntries() []localsProxyEntry {
	var entries []localsProxyEntry
	if f.Code == nil {
		return entries
	}
	co := f.Code
	seen := make(map[string]bool)
	addName := func(name string) {
		if seen[name] {
			return
		}
		value, _, found, bound := f.localValue(name)
		if !found || !bound {
			return
		}
		seen[name] = true
		entries = append(entries, localsProxyEntry{key: String(name), value: value})
	}
	end := len(co.Varnames)
	if int(co.Nlocals) < end {
		end = int(co.Nlocals)
	}
	for i := 0; i < end; i++ {
		addName(co.Varnames[i])
	}
	for _, name := range co.Cellvars {
		addName(name)
	}
	if co.Flags&CO_OPTIMIZED != 0 {
		for _, name := range co.Freevars {
			addName(name)
		}
	}
	for _, entry := range f.extraLocals {
		if name, ok := entry.key.(String); ok && seen[string(name)] {
			continue
		}
		entries = append(entries, entry)
	}
	return entries
}

// findExtra returns the index of key in the frame's extra-key dictionary, or
// -1 when absent. It rejects unhashable keys with CPython's TypeError.
func (f *Frame) findExtra(key Object) (int, error) {
	if _, err := Hash(key); err != nil {
		return -1, err
	}
	for i := range f.extraLocals {
		eq, err := Eq(f.extraLocals[i].key, key)
		if err != nil {
			return -1, err
		}
		if eq == True {
			return i, nil
		}
	}
	return -1, nil
}

// setExtra stores value under an extra key, updating its position if present,
// and validates that key is hashable first.
func (f *Frame) setExtra(key, value Object) error {
	index, err := f.findExtra(key)
	if err != nil {
		return err
	}
	if index >= 0 {
		f.extraLocals[index].value = value
		return nil
	}
	f.extraLocals = append(f.extraLocals, localsProxyEntry{key: key, value: value})
	return nil
}

// deleteExtra removes key from the extra-key dictionary, reporting whether it
// was present.
func (f *Frame) deleteExtra(index int) {
	copy(f.extraLocals[index:], f.extraLocals[index+1:])
	f.extraLocals = f.extraLocals[:len(f.extraLocals)-1]
}

// localVariableKeyError builds CPython's KeyError for a missing local or extra
// key: "local variable '<repr>' is not defined". The repr of a string already
// includes quotes, so a missing 'x' produces the doubled-quote text CPython
// 3.15 reports.
func localVariableKeyError(key Object) error {
	repr, err := ReprAsString(key)
	if err != nil {
		return err
	}
	return ExceptionNewf(KeyError, "local variable '%s' is not defined", repr)
}

// M__len__ returns the number of defined local variables plus extra keys.
func (p *FrameLocalsProxy) M__len__() (Object, error) {
	return Int(len(p.frame.localEntries())), nil
}

// M__iter__ iterates the mapping's keys in CPython's order.
func (p *FrameLocalsProxy) M__iter__() (Object, error) {
	entries := p.frame.localEntries()
	items := make(Tuple, len(entries))
	for i, entry := range entries {
		items[i] = entry.key
	}
	return NewIterator(items), nil
}

// M__contains__ reports whether key is a defined local variable or an extra
// key.
func (p *FrameLocalsProxy) M__contains__(key Object) (Object, error) {
	if str, ok := key.(String); ok {
		kind, index, found := p.frame.localSymbol(string(str))
		if found {
			_, bound := p.frame.localSlot(kind, index)
			if bound {
				return True, nil
			}
			return False, nil
		}
	}
	index, err := p.frame.findExtra(key)
	if err != nil {
		return nil, err
	}
	if index >= 0 {
		return True, nil
	}
	return False, nil
}

// M__getitem__ reads a local variable live or fetches an extra key. A missing
// key raises CPython 3.15's "local variable '<repr>' is not defined" KeyError.
func (p *FrameLocalsProxy) M__getitem__(key Object) (Object, error) {
	if str, ok := key.(String); ok {
		value, _, found, bound := p.frame.localValue(string(str))
		if found {
			if bound {
				return value, nil
			}
			return nil, localVariableKeyError(key)
		}
	}
	index, err := p.frame.findExtra(key)
	if err != nil {
		return nil, err
	}
	if index >= 0 {
		return p.frame.extraLocals[index].value, nil
	}
	return nil, localVariableKeyError(key)
}

// M__setitem__ writes through to a fast local, cell or free variable, or
// stores an extra key when the name is not a local variable.
func (p *FrameLocalsProxy) M__setitem__(key, value Object) (Object, error) {
	if str, ok := key.(String); ok {
		kind, index, found := p.frame.localSymbol(string(str))
		if found {
			p.frame.setLocalValue(kind, index, value)
			return None, nil
		}
	}
	if err := p.frame.setExtra(key, value); err != nil {
		return nil, err
	}
	return None, nil
}

// M__delitem__ removes an extra key. Deleting a local variable symbol,
// bound or unbound, raises CPython 3.15's ValueError.
func (p *FrameLocalsProxy) M__delitem__(key Object) (Object, error) {
	if str, ok := key.(String); ok {
		if _, _, found := p.frame.localSymbol(string(str)); found {
			return nil, ExceptionNewf(ValueError, "cannot remove local variables from FrameLocalsProxy")
		}
	}
	index, err := p.frame.findExtra(key)
	if err != nil {
		return nil, err
	}
	if index < 0 {
		return nil, exceptionNew(KeyError, Tuple{key})
	}
	p.frame.deleteExtra(index)
	return None, nil
}

// Interface assertions.
var _ Object = (*FrameLocalsProxy)(nil)
var _ I__getitem__ = (*FrameLocalsProxy)(nil)
var _ I__setitem__ = (*FrameLocalsProxy)(nil)
var _ I__delitem__ = (*FrameLocalsProxy)(nil)
var _ I__len__ = (*FrameLocalsProxy)(nil)
var _ I__iter__ = (*FrameLocalsProxy)(nil)
var _ I__contains__ = (*FrameLocalsProxy)(nil)
var _ I__repr__ = (*FrameLocalsProxy)(nil)
var _ I__str__ = (*FrameLocalsProxy)(nil)
var _ I__getattr__ = (*FrameLocalsProxy)(nil)
var _ I__eq__ = (*FrameLocalsProxy)(nil)
var _ I__ne__ = (*FrameLocalsProxy)(nil)
var _ I__or__ = (*FrameLocalsProxy)(nil)
var _ I__ror__ = (*FrameLocalsProxy)(nil)
var _ I__ior__ = (*FrameLocalsProxy)(nil)
