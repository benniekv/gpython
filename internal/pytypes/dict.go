// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Dict and StringDict type
//
// The idea is that most dicts just have strings for keys so we use
// the simpler StringDict and promote it into a Dict when necessary

package pytypes

import (
	"bytes"
	"sort"
)

const dictDoc = `dict() -> new empty dictionary
dict(mapping) -> new dictionary initialized from a mapping object's
    (key, value) pairs
dict(iterable) -> new dictionary initialized as if via:
    d = {}
    for k, v in iterable:
        d[k] = v
dict(**kwargs) -> new dictionary initialized with the name=value pairs
    in the keyword argument list.  For example:  dict(one=1, two=2)`

var (
	StringDictType = NewTypeX("dict", dictDoc, DictNew, nil)
	DictType       = NewType("dict", dictDoc)
	expectingDict  = ExceptionNewf(TypeError, "a dict is required")
)

// DictItem is one key/value pair of a StringDict. It carries a string key so
// that an ordered StringDict can be constructed from a list of pairs.
type DictItem struct {
	Key   string
	Value Object
}

// dictEntry is one ordered entry of a StringDict. String keys keep their
// value in the values map for fast Go access; non-string keys (supported for
// Python dict operations since phase 56) carry the key and value here.
type dictEntry struct {
	keyStr string
	keyObj Object
	value  Object
	isObj  bool
}

// stringDictData is the backing storage of a StringDict. order records the
// insertion order of every key (string or non-string); values caches the
// values of string keys for the Go StringDict.Get fast path. Both are
// replaced together so the two never disagree.
type stringDictData struct {
	values map[string]Object
	order  []dictEntry
	// stringKeyOnly marks the mapping as accepting only string keys, the way
	// CPython's os.environ does. The generalized dict accepts any hashable
	// key; os.environ keeps its str-key contract.
	stringKeyOnly bool
}

// StringDict is a Python dict whose keys are Go strings, used for variables,
// keyword arguments and module globals. It remembers insertion order like a
// CPython 3.7+ dict: updating an existing key keeps its position, and
// deleting a key and inserting it again moves it to the end.
//
// StringDict is a value type that shares its backing storage, so copying a
// StringDict and mutating the copy changes the original, as a Go map would.
// The zero StringDict{} is an empty dictionary and is safe to read; Set
// allocates the storage on first use. Set takes a pointer receiver, so a
// zero StringDict that was passed BY VALUE to a callee cannot be filled by
// that callee: the callee allocates into its own copy. Use NewStringDict
// when a dictionary is created to be filled by another function.
type StringDict struct {
	data *stringDictData
}

// Get returns the value stored for key and whether the key is present. It
// tolerates a zero StringDict.
func (d StringDict) Get(key string) (Object, bool) {
	if d.data == nil {
		return nil, false
	}
	v, ok := d.data.values[key]
	return v, ok
}

// Set stores v under key. An existing key keeps its position in the
// dictionary; a new key is appended at the end. It allocates the backing
// storage when d is the zero StringDict.
func (d *StringDict) Set(key string, v Object) {
	if d.data == nil {
		d.data = &stringDictData{values: make(map[string]Object)}
	}
	if d.data.values == nil {
		d.data.values = make(map[string]Object)
	}
	if _, ok := d.data.values[key]; !ok {
		d.data.order = append(d.data.order, dictEntry{keyStr: key})
	} else {
		for i := range d.data.order {
			if !d.data.order[i].isObj && d.data.order[i].keyStr == key {
				d.data.order[i].value = nil
				break
			}
		}
	}
	d.data.values[key] = v
}

// Delete removes key from the dictionary and reports whether it was present.
// The remaining keys keep their relative order.
func (d *StringDict) Delete(key string) bool {
	if d.data == nil || d.data.values == nil {
		return false
	}
	if _, ok := d.data.values[key]; !ok {
		return false
	}
	delete(d.data.values, key)
	for i := range d.data.order {
		e := d.data.order[i]
		if !e.isObj && e.keyStr == key {
			copy(d.data.order[i:], d.data.order[i+1:])
			d.data.order = d.data.order[:len(d.data.order)-1]
			break
		}
	}
	return true
}

// Len returns the number of keys in the dictionary.
func (d StringDict) Len() int {
	if d.data == nil {
		return 0
	}
	return len(d.data.order)
}

// IsZero reports whether d is the zero StringDict{} with no backing storage.
func (d StringDict) IsZero() bool {
	return d.data == nil
}

// Same reports whether d and other share the same backing storage, which is
// how a module-level frame is recognised: CPython tests f_globals == f_locals
// by mapping identity, and gpython's StringDict is a value type sharing its
// data pointer.
func (d StringDict) Same(other StringDict) bool {
	return d.data == other.data
}

// Keys returns a fresh slice of the dictionary keys in insertion order. The
// caller may modify the returned slice without affecting the dictionary.
func (d StringDict) Keys() []string {
	if d.data == nil {
		return nil
	}
	keys := make([]string, 0, len(d.data.order))
	for _, e := range d.data.order {
		if !e.isObj {
			keys = append(keys, e.keyStr)
		}
	}
	return keys
}

// Items returns the dictionary's key/value pairs in insertion order as a
// fresh slice. The order always agrees with Keys.
func (d StringDict) Items() []DictItem {
	if d.data == nil {
		return nil
	}
	items := make([]DictItem, 0, len(d.data.order))
	for _, e := range d.data.order {
		if e.isObj {
			continue
		}
		items = append(items, DictItem{Key: e.keyStr, Value: d.data.values[e.keyStr]})
	}
	return items
}

// DictNew implements dict(): an empty dict with no argument, a copy of a
// mapping (a StringDict or a frozendict), pairs from an iterable, and keyword
// arguments. A frozendict argument is copied through its items, so
// dict(frozendict) works without the string-keyed iterable path seeing keys.
func DictNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "dict expects at most one argument")
	}
	out := NewStringDict()
	if len(args) == 1 {
		// dict(mapping) copies the mapping. This used to run every
		// argument through SequenceList and fail with "TypeError:
		// 'non-tuple sequence'" for a dict argument, although dictDoc
		// documents `dict(mapping)`; found by the phase 1 test
		// internal/pytypes/tests/dict_update.py (`dict(d)`).
		if mapping, ok := dictPayload(args[0]); ok {
			for _, item := range mapping.Items() {
				out.Set(item.Key, item.Value)
			}
		} else if frozen, ok := args[0].(*FrozenDict); ok {
			for _, item := range frozen.Items() {
				out.Set(item.Key, item.Value)
			}
		} else if proxy, ok := args[0].(*MappingProxy); ok {
			// dict(mappingproxy) copies a class __dict__ view; typing's
			// get_type_hints calls dict(vars(cls)).
			for _, item := range proxy.Mapping().ObjectItems() {
				if err := out.SetObject(item.Key, item.Value); err != nil {
					return nil, err
				}
			}
		} else {
			arg := args[0]
			seq, err := SequenceList(arg)
			if err != nil {
				return nil, err
			}
			for _, i := range seq.Items {
				switch z := i.(type) {
				case Tuple:
					if zStr, ok := z[0].(String); ok {
						out.Set(string(zStr), z[1])
					}
				default:
					return nil, ExceptionNewf(TypeError, "non-tuple sequence")
				}
			}
		}
	}
	for _, item := range kwargs.Items() {
		out.Set(item.Key, item.Value)
	}
	return out, nil
}

// Type of this StringDict object
func (o StringDict) Type() *Type {
	return StringDictType
}

// NewStringDict makes a new empty dictionary with allocated storage
func NewStringDict() StringDict {
	return StringDict{data: &stringDictData{values: make(map[string]Object)}}
}

// NewStringDictSized makes a new dictionary with room for n entries
func NewStringDictSized(n int) StringDict {
	return StringDict{data: &stringDictData{
		order:  make([]dictEntry, 0, n),
		values: make(map[string]Object, n),
	}}
}

// NewStringDictFromItems builds a dictionary from the pairs in the given
// order, so a composite literal has a defined insertion order.
func NewStringDictFromItems(items ...DictItem) StringDict {
	d := NewStringDictSized(len(items))
	for _, item := range items {
		d.Set(item.Key, item.Value)
	}
	return d
}

// NewStringDictFromMap builds a dictionary from a Go map. Go map iteration is
// randomised, so the keys are inserted in sorted order to keep the result
// deterministic.
func NewStringDictFromMap(m map[string]Object) StringDict {
	d := NewStringDictSized(len(m))
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		d.Set(k, m[k])
	}
	return d
}

// Checks that obj is exactly a dictionary and returns an error if not
func DictCheckExact(obj Object) (StringDict, error) {
	dict, ok := obj.(StringDict)
	if !ok {
		return StringDict{}, expectingDict
	}
	return dict, nil
}

// Checks that obj is exactly a dictionary and returns an error if not
func DictCheck(obj Object) (StringDict, error) {
	// FIXME should be checking subclasses
	return DictCheckExact(obj)
}

// Copy a dictionary, keeping the key order. The copy shares the values and is
// independent of the original: setting or deleting a key on one does not
// affect the other. The copy always has its own backing storage, even when d
// is the zero StringDict.
func (d StringDict) Copy() StringDict {
	if d.data == nil {
		return NewStringDict()
	}
	e := NewStringDictSized(len(d.data.order))
	for _, item := range d.ObjectItems() {
		if err := e.SetObject(item.Key, item.Value); err != nil {
			// The keys came from an existing dict, so re-storing them cannot
			// fail the hashability check; ignoring the error is safe.
			continue
		}
	}
	return e
}

func (a StringDict) M__str__() (Object, error) {
	return a.M__repr__()
}

func (a StringDict) M__len__() (Object, error) {
	return Int(a.Len()), nil
}

func (a StringDict) M__repr__() (Object, error) {
	var out bytes.Buffer
	out.WriteRune('{')
	spacer := false
	for _, item := range a.ObjectItems() {
		if spacer {
			out.WriteString(", ")
		}
		keyStr, err := ReprAsString(item.Key)
		if err != nil {
			return nil, err
		}
		valueStr, err := ReprAsString(item.Value)
		if err != nil {
			return nil, err
		}
		out.WriteString(keyStr)
		out.WriteString(": ")
		out.WriteString(valueStr)
		spacer = true
	}
	out.WriteRune('}')
	return String(out.String()), nil
}

// Returns a list of keys from the dict
func (d StringDict) M__iter__() (Object, error) {
	items := d.ObjectItems()
	o := make(Tuple, 0, len(items))
	for _, item := range items {
		o = append(o, item.Key)
	}
	return NewIterator(o), nil
}

func (d StringDict) M__getitem__(key Object) (Object, error) {
	if res, ok, err := d.GetObject(key); err != nil {
		return nil, err
	} else if ok {
		return res, nil
	}
	return nil, ExceptionNewf(KeyError, "%v", key)
}

func (d StringDict) M__delitem__(key Object) (Object, error) {
	if found, err := d.DeleteObject(key); err != nil {
		return nil, err
	} else if !found {
		return nil, ExceptionNewf(KeyError, "%v", key)
	}
	return None, nil
}

func (d StringDict) M__setitem__(key, value Object) (Object, error) {
	if err := d.SetObject(key, value); err != nil {
		return nil, err
	}
	return None, nil
}

func (a StringDict) M__eq__(other Object) (Object, error) {
	b, ok := other.(StringDict)
	if !ok {
		return NotImplemented, nil
	}
	if a.Len() != b.Len() {
		return False, nil
	}
	for _, item := range a.ObjectItems() {
		bv, found, err := b.GetObject(item.Key)
		if err != nil {
			return nil, err
		}
		if !found {
			return False, nil
		}
		res, err := Eq(item.Value, bv)
		if err != nil {
			return nil, err
		}
		if res == False {
			return False, nil
		}
	}
	return True, nil
}

func (a StringDict) M__ne__(other Object) (Object, error) {
	res, err := a.M__eq__(other)
	if err != nil {
		return nil, err
	}
	if res == NotImplemented {
		return res, nil
	}
	if res == True {
		return False, nil
	}
	return True, nil
}

func (a StringDict) M__contains__(other Object) (Object, error) {
	found, err := a.ContainsObject(other)
	if err != nil {
		return nil, err
	}
	return NewBool(found), nil
}

// M__or__ implements the PEP 584 dict union operator: a | b. The result is a
// new StringDict with a's items in a's order; a key that is in b as well keeps
// a's position and takes b's value, and a key only in b is appended in b's
// order. It returns NotImplemented for an operand that is not a dict, as
// CPython 3.15 does, so the | operator reports
// "unsupported operand type(s) for |: 'dict' and '<type>'".
//
// Deviation from CPython 3.15: gpython has no dict subclasses, so only a
// StringDict operand is accepted, and keys are strings only.
func (a StringDict) M__or__(other Object) (Object, error) {
	b, ok := other.(StringDict)
	if !ok {
		return NotImplemented, nil
	}
	out := a.Copy()
	for _, item := range b.ObjectItems() {
		if err := out.SetObject(item.Key, item.Value); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// M__ror__ implements the reflected dict union: a.__ror__(b) returns b | a, as
// CPython 3.15 does, so `b | a` keeps b's key order. It returns NotImplemented
// when other is not a dict.
func (a StringDict) M__ror__(other Object) (Object, error) {
	b, ok := other.(StringDict)
	if !ok {
		return NotImplemented, nil
	}
	return b.M__or__(a)
}

// M__ior__ implements the in-place dict union operator d |= other: every item
// of other is set on d in place and d is returned, so `d |= other` keeps the
// identity of d and the position of the keys d already had. other may be a
// dict or an iterable of (key, value) pairs, the forms update() accepts; an
// object that is not iterable raises CPython 3.15's TypeError
// "'<type>' object is not iterable".
//
// Deviation from CPython 3.15: any mapping with a keys() method is accepted by
// CPython; gpython has no generic mapping protocol, so only a StringDict and
// iterables of string-keyed pairs work.
func (a StringDict) M__ior__(other Object) (Object, error) {
	if err := dictUpdateFrom(a, other); err != nil {
		return nil, err
	}
	return a, nil
}

func (d StringDict) GetDict() StringDict {
	return d
}

var _ IGetDict = (*StringDict)(nil)
var _ I__or__ = StringDict{}
var _ I__ror__ = StringDict{}
var _ I__ior__ = StringDict{}
