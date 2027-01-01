// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The memoryview builtin type (Gap 4, pulled forward for phase 55).
//
// Lib/_collections_abc.py registers memoryview at import time
// (Sequence.register(memoryview)), so importing collections/functools needs a
// memoryview builtin. This is a minimal one-dimensional byte view over bytes
// or bytearray. It does not implement the multi-dimensional buffer protocol
// or cast(); those remain unimplemented. The view
// shares a bytearray's backing slice so writes through slices and the
// readonly flag behave as in CPython for the supported cases.

package pytypes

import "fmt"

// MemoryViewType is the memoryview builtin type.
var MemoryViewType = NewTypeX("memoryview", memoryViewDoc, memoryViewNew, nil)

// memoryViewDoc is CPython 3.15's memoryview.__doc__ (first line).
const memoryViewDoc = `memoryview(object)
Create a new memoryview object which references the given object.`

// MemoryView is a one-dimensional byte view of a bytes or bytearray object.
type MemoryView struct {
	// data is the viewed bytes. For a ByteArray it aliases the bytearray's
	// slice so mutations are visible through the view.
	data []byte
	// obj is the object the view refers to (bytes, bytearray or another
	// memoryview's obj).
	obj    Object
	read   bool
	format string
}

// FIXME phase 55: memoryview is a one-dimensional byte view without cast(),
// multi-dimensional shape/strides/suboffsets or the C buffer protocol; a
// bytearray slice and the view's readonly flag are modelled by copying slices.
//
// memoryViewNew implements memoryview(object).
func memoryViewNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var obj Object
	if err := UnpackTuple(args, kwargs, "memoryview", 1, 1, &obj); err != nil {
		return nil, err
	}
	switch v := obj.(type) {
	case Bytes:
		return &MemoryView{data: []byte(v), obj: v, read: true, format: "B"}, nil
	case *ByteArray:
		return &MemoryView{data: v.data, obj: v, read: false, format: "B"}, nil
	case *MemoryView:
		return &MemoryView{data: v.data, obj: v.obj, read: v.read, format: v.format}, nil
	}
	return nil, ExceptionNewf(TypeError, "memoryview: a bytes-like object is required, not '%s'", obj.Type().Name)
}

// Type returns the Python type object.
func (m *MemoryView) Type() *Type {
	return MemoryViewType
}

// M__repr__ returns CPython's address-style repr.
func (m *MemoryView) M__repr__() (Object, error) {
	return String(fmt.Sprintf("<memory at %p>", m)), nil
}

// M__len__ returns the number of items (bytes in this 1-D view).
func (m *MemoryView) M__len__() (Object, error) {
	return Int(len(m.data)), nil
}

// M__getitem__ returns an item by index or a memoryview slice.
func (m *MemoryView) M__getitem__(key Object) (Object, error) {
	if slice, ok := key.(*Slice); ok {
		start, stop, step, _, err := slice.GetIndices(len(m.data))
		if err != nil {
			return nil, err
		}
		var out []byte
		switch {
		case step > 0:
			for i := start; i < stop; i += step {
				out = append(out, m.data[i])
			}
		case step < 0:
			for i := start; i > stop; i += step {
				out = append(out, m.data[i])
			}
		}
		return &MemoryView{data: out, obj: Bytes(out), read: true, format: m.format}, nil
	}
	idx, err := Index(key)
	if err != nil {
		return nil, err
	}
	i := int(idx)
	if i < 0 {
		i += len(m.data)
	}
	if i < 0 || i >= len(m.data) {
		return nil, ExceptionNewf(IndexError, "index out of bounds on dimension 1")
	}
	return Int(m.data[i]), nil
}

// M__iter__ returns an iterator over the byte values.
func (m *MemoryView) M__iter__() (Object, error) {
	items := make(Tuple, len(m.data))
	for i, b := range m.data {
		items[i] = Int(b)
	}
	return NewIterator(items), nil
}

// M__bytes__ returns the bytes covered by the view.
func (m *MemoryView) M__bytes__() (Object, error) {
	out := make(Bytes, len(m.data))
	copy(out, m.data)
	return out, nil
}

// M__eq__ compares the viewed bytes with another bytes-like object.
func (m *MemoryView) M__eq__(other Object) (Object, error) {
	var otherData []byte
	switch v := other.(type) {
	case *MemoryView:
		otherData = v.data
	case Bytes:
		otherData = []byte(v)
	case *ByteArray:
		otherData = v.data
	default:
		return NotImplemented, nil
	}
	if len(m.data) != len(otherData) {
		return False, nil
	}
	for i := range m.data {
		if m.data[i] != otherData[i] {
			return False, nil
		}
	}
	return True, nil
}

// M__ne__ is the negation of M__eq__.
func (m *MemoryView) M__ne__(other Object) (Object, error) {
	res, err := m.M__eq__(other)
	if err != nil || res == NotImplemented {
		return res, err
	}
	return NewBool(res != True), nil
}

// memoryViewTobytes implements memoryview.tobytes().
func memoryViewTobytes(self Object, args Tuple, kwargs StringDict) (Object, error) {
	m, err := memoryViewReceiver("tobytes", self, args, kwargs, 0, 0)
	if err != nil {
		return nil, err
	}
	return m.M__bytes__()
}

// memoryViewTolist implements memoryview.tolist().
func memoryViewTolist(self Object, args Tuple, kwargs StringDict) (Object, error) {
	m, err := memoryViewReceiver("tolist", self, args, kwargs, 0, 0)
	if err != nil {
		return nil, err
	}
	out := NewListWithCapacity(len(m.data))
	// SMOKE-FIX: tolist used NewListSized, leaving leading nil elements and
	// panicking in Repr with an invalid memory address in TestPy/phase55.py.
	for _, b := range m.data {
		out.Append(Int(b))
	}
	return out, nil
}

// memoryViewRelease implements memoryview.release().
func memoryViewRelease(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if _, err := memoryViewReceiver("release", self, args, kwargs, 0, 0); err != nil {
		return nil, err
	}
	return None, nil
}

// memoryViewHex implements memoryview.hex().
func memoryViewHex(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var sep Object = String("")
	if err := ParseTupleAndKeywords(args, kwargs, "|O:hex", []string{"sep"}, &sep); err != nil {
		return nil, err
	}
	m, ok := self.(*MemoryView)
	if !ok {
		return nil, ExceptionNewf(TypeError, "descriptor 'hex' for 'memoryview' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	s, ok := sep.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "hex() argument 'sep' must be str, not %s", sep.Type().Name)
	}
	out := ""
	for i, b := range m.data {
		if i > 0 {
			out += string(s)
		}
		out += fmt.Sprintf("%02x", b)
	}
	return String(out), nil
}

// memoryViewReceiver validates the receiver and argument count of a
// memoryview method and returns the view.
func memoryViewReceiver(name string, self Object, args Tuple, kwargs StringDict, minArgs, maxArgs int) (*MemoryView, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "memoryview.%s() takes no keyword arguments", name)
	}
	m, ok := self.(*MemoryView)
	if !ok {
		if len(args) == 0 {
			return nil, ExceptionNewf(TypeError, "unbound method memoryview.%s() needs an argument", name)
		}
		m, ok = args[0].(*MemoryView)
		if !ok {
			return nil, ExceptionNewf(TypeError, "descriptor '%s' for 'memoryview' objects doesn't apply to a '%s' object", name, args[0].Type().Name)
		}
		args = args[1:]
	}
	if len(args) < minArgs || len(args) > maxArgs {
		return nil, ExceptionNewf(TypeError, "memoryview.%s() takes %d argument(s) (%d given)", name, maxArgs, len(args))
	}
	return m, nil
}

// init installs memoryview's methods and attributes.
func init() {
	MemoryViewType.New = memoryViewNew
	MemoryViewType.Dict.Set("tobytes", MustNewMethod("tobytes", memoryViewTobytes, 0, "Return the bytes in the memoryview as a bytes object."))
	MemoryViewType.Dict.Set("tolist", MustNewMethod("tolist", memoryViewTolist, 0, "Return the data in the memoryview as a list of elements."))
	MemoryViewType.Dict.Set("release", MustNewMethod("release", memoryViewRelease, 0, "Release the underlying buffer exposed by the memoryview object."))
	MemoryViewType.Dict.Set("hex", MustNewMethod("hex", memoryViewHex, 0, "Return the data in the buffer as a string of hexadecimal numbers."))
	attrs := []struct {
		name string
		get  func(m *MemoryView) Object
	}{
		{"format", func(m *MemoryView) Object { return String(m.format) }},
		{"itemsize", func(m *MemoryView) Object { return Int(1) }},
		{"ndim", func(m *MemoryView) Object { return Int(1) }},
		{"nbytes", func(m *MemoryView) Object { return Int(len(m.data)) }},
		{"readonly", func(m *MemoryView) Object { return NewBool(m.read) }},
		{"obj", func(m *MemoryView) Object { return m.obj }},
	}
	for _, a := range attrs {
		a := a
		MemoryViewType.Dict.Set(a.name, &Property{
			Fget: func(self Object) (Object, error) {
				m, ok := self.(*MemoryView)
				if !ok {
					return nil, ExceptionNewf(TypeError, "descriptor '%s' for 'memoryview' objects doesn't apply to a '%s' object", a.name, self.Type().Name)
				}
				return a.get(m), nil
			},
		})
	}
}

// Interface checks for MemoryView.
var (
	_ I__len__     = (*MemoryView)(nil)
	_ I__getitem__ = (*MemoryView)(nil)
	_ I__iter__    = (*MemoryView)(nil)
	_ I__bytes__   = (*MemoryView)(nil)
)
