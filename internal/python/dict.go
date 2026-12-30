// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Dict and StringDict type
//
// The idea is that most dicts just have strings for keys so we use
// the simpler StringDict and promote it into a Dict when necessary

package python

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

func init() {
	StringDictType.Dict.Set("items", MustNewMethod("items", func(self Object, args Tuple) (Object, error) {
		err := UnpackTuple(args, StringDict{}, "items", 0, 0)
		if err != nil {
			return nil, err
		}
		sMap := self.(StringDict)
		items := sMap.Items()
		o := make(Tuple, 0, len(items))
		for _, item := range items {
			o = append(o, Tuple{String(item.Key), item.Value})
		}
		return NewIterator(o), nil
	}, 0, "items() -> list of D's (key, value) pairs, as 2-tuples"))

	StringDictType.Dict.Set("keys", MustNewMethod("keys", func(self Object, args Tuple) (Object, error) {
		err := UnpackTuple(args, StringDict{}, "keys", 0, 0)
		if err != nil {
			return nil, err
		}
		sMap := self.(StringDict)
		keys := sMap.Keys()
		o := make(Tuple, 0, len(keys))
		for _, k := range keys {
			o = append(o, String(k))
		}
		return NewIterator(o), nil
	}, 0, "keys() -> list of D's keys, as a list"))

	StringDictType.Dict.Set("values", MustNewMethod("values", func(self Object, args Tuple) (Object, error) {
		err := UnpackTuple(args, StringDict{}, "values", 0, 0)
		if err != nil {
			return nil, err
		}
		sMap := self.(StringDict)
		items := sMap.Items()
		o := make(Tuple, 0, len(items))
		for _, item := range items {
			o = append(o, item.Value)
		}
		return NewIterator(o), nil
	}, 0, "values() -> list of D's values, as a list"))

	StringDictType.Dict.Set("get", MustNewMethod("get", func(self Object, args Tuple) (Object, error) {
		var length = len(args)
		switch {
		case length == 0:
			return nil, ExceptionNewf(TypeError, "%s expected at least 1 arguments, got %d", "items()", length)
		case length > 2:
			return nil, ExceptionNewf(TypeError, "%s expected at most 2 arguments, got %d", "items()", length)
		}
		sMap := self.(StringDict)
		if str, ok := args[0].(String); ok {
			if res, ok := sMap.Get(string(str)); ok {
				return res, nil
			}

			switch length {
			case 2:
				return args[1], nil
			default:
				return None, nil
			}
		}
		return nil, ExceptionNewf(KeyError, "%v", args[0])
	}, 0, "gets(key, default) -> If there is a val corresponding to key, return val, otherwise default"))

	// The dict surface added in phase 8. CPython 3.15's dir(dict) has 7
	// members gpython lacked: clear, copy, fromkeys, pop, popitem,
	// setdefault, plus the | and |= and reflected | operators below. get,
	// items, keys, update and values already existed.
	//
	// Like listReceiver, dictReceiver accepts both the bound call
	// ({'a': 1}.copy()) and the unbound call through the type
	// (dict.copy({'a': 1})).
	//
	// Deviation from CPython 3.15: gpython's StringDict keys are strings only
	// (the M__setitem__ limitation), so a key that is not a str cannot be
	// inserted by fromkeys or setdefault and raises TypeError, where CPython
	// accepts any hashable key. A keyword argument is rejected with the
	// shared Method wording "<name>() takes no keyword arguments" instead of
	// "dict.<name>() takes no keyword arguments".
	StringDictType.Dict.Set("clear", MustNewMethod("clear", dictClear, 0,
		"Remove all items from the dict."))

	StringDictType.Dict.Set("copy", MustNewMethod("copy", dictCopy, 0,
		"Return a shallow copy of the dict."))

	// dict.fromkeys is a classmethod in CPython 3.15. It is registered as a
	// Method that ignores its receiver, like int.from_bytes, so both
	// dict.fromkeys(...) and d.fromkeys(...) work; the difference is that
	// type(dict.fromkeys) is gpython's Method rather than
	// builtin_function_or_method (recorded deviation). CPython returns an
	// instance of the subclass when called on one; gpython has no builtin
	// subclasses, so the result is always a plain dict.
	StringDictType.Dict.Set("fromkeys", MustNewMethod("fromkeys", dictFromKeys, 0,
		"Create a new dictionary with keys from iterable and values set to value."))

	StringDictType.Dict.Set("pop", MustNewMethod("pop", dictPop, 0,
		"D.pop(k[,d]) -> v, remove specified key and return the corresponding value.\n\nIf the key is not found, return the default if given; otherwise,\nraise a KeyError."))

	// CPython 3.7 and later pop the most recently inserted pair (LIFO), which
	// is the last key of the insertion-ordered StringDict.
	StringDictType.Dict.Set("popitem", MustNewMethod("popitem", dictPopitem, 0,
		"Remove and return a (key, value) pair as a 2-tuple.\n\nPairs are returned in LIFO (last-in, first-out) order.\nRaises KeyError if the dict is empty."))

	StringDictType.Dict.Set("setdefault", MustNewMethod("setdefault", dictSetdefault, 0,
		"Insert key with a value of default if key is not in the dictionary.\n\nReturn the value for key if key is in the dictionary, else default."))

	// update takes a mapping, an iterable of key/value pairs, or keywords.
	//
	// Added in phase 1 because the frozen importlib bootstrap calls
	// dict.update from _wrap() while the module body executes, so
	// `import importlib` failed with "AttributeError: 'dict' has no
	// attribute 'update'". Phase 8 shares the positional-argument handling
	// with the |= operator through dictUpdateFrom.
	StringDictType.Dict.Set("update", MustNewMethod("update", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		if len(args) > 1 {
			return nil, ExceptionNewf(TypeError, "update expected at most 1 argument, got %d", len(args))
		}
		sMap := self.(StringDict)
		if len(args) == 1 {
			if err := dictUpdateFrom(sMap, args[0]); err != nil {
				return nil, err
			}
		}
		for _, item := range kwargs.Items() {
			sMap.Set(item.Key, item.Value)
		}
		return None, nil
	}, 0, "D.update([E, ]**F) -> None.  Update D from dict/iterable E and F."))
}

// pairLength reports the length of a key/value pair for the dict.update error
// message. It is 2 for a pair and the tuple length otherwise, and 0 for a
// non-sequence.
func pairLength(item Object) int {
	if pair, ok := item.(Tuple); ok {
		return len(pair)
	}
	return 0
}

// dictReceiver resolves the receiver of a dict member and returns it with the
// remaining arguments. A member read from an instance receives the StringDict
// as self; a member read from the type, as in dict.copy({'a': 1}), arrives as
// a Method whose self is the module object and whose first positional
// argument is the dict, and reports CPython 3.15's "unbound method" TypeError
// when no argument is given.
func dictReceiver(name string, self Object, args Tuple) (StringDict, Tuple, error) {
	if d, ok := self.(StringDict); ok {
		return d, args, nil
	}
	if len(args) == 0 {
		return StringDict{}, nil, ExceptionNewf(TypeError, "unbound method dict.%s() needs an argument", name)
	}
	if d, ok := args[0].(StringDict); ok {
		return d, args[1:], nil
	}
	return StringDict{}, nil, ExceptionNewf(TypeError, "descriptor '%s' for 'dict' objects doesn't apply to a '%s' object", name, args[0].Type().Name)
}

// dictStringKey converts a dict key argument to a Go string. A StringDict
// holds string keys only (see StringDict), so CPython's acceptance of any
// hashable key cannot be reproduced; a non-string key raises TypeError with
// this message instead. Recorded deviation from CPython 3.15.
func dictStringKey(key Object) (string, error) {
	s, ok := key.(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "cannot convert dictionary key of type '%s' to a string key", key.Type().Name)
	}
	return string(s), nil
}

// dictUpdateFrom applies update()'s single positional argument to a: a dict
// copies its items in order, and any other object is taken as an iterable of
// key/value pairs. It backs both dict.update and the |= operator so the two
// accept the same argument forms and report the same errors.
func dictUpdateFrom(a StringDict, arg Object) error {
	if other, ok := arg.(StringDict); ok {
		for _, item := range other.Items() {
			a.Set(item.Key, item.Value)
		}
		return nil
	}
	seq, err := SequenceList(arg)
	if err != nil {
		return err
	}
	for i, item := range seq.Items {
		pair, ok := item.(Tuple)
		if !ok || len(pair) != 2 {
			return ExceptionNewf(ValueError, "dictionary update sequence element #%d has length %d; 2 is required", i, pairLength(item))
		}
		key, ok := pair[0].(String)
		if !ok {
			return ExceptionNewf(TypeError, "cannot convert dictionary update sequence element #%d to a string key", i)
		}
		a.Set(string(key), pair[1])
	}
	return nil
}

// dictClear implements dict.clear(): removes every item from the dict in
// place and returns None. The backing storage is reset so every StringDict
// value sharing it sees the empty dict, as Python code expects of one dict
// object.
func dictClear(self Object, args Tuple) (Object, error) {
	d, rest, err := dictReceiver("clear", self, args)
	if err != nil {
		return nil, err
	}
	if err := noArgsMethod("dict.clear", rest); err != nil {
		return nil, err
	}
	if d.data != nil {
		*d.data = stringDictData{values: make(map[string]Object)}
	}
	return None, nil
}

// dictCopy implements dict.copy(): a shallow copy in a new dict that keeps
// the insertion order and shares the values, so setting or deleting a key on
// one dict does not change the other.
func dictCopy(self Object, args Tuple) (Object, error) {
	d, rest, err := dictReceiver("copy", self, args)
	if err != nil {
		return nil, err
	}
	if err := noArgsMethod("dict.copy", rest); err != nil {
		return nil, err
	}
	return d.Copy(), nil
}

// dictFromKeys implements dict.fromkeys(iterable, value=None): a new dict
// with every item of the iterable as a key set to value. It ignores its
// receiver so it works both as the classmethod call dict.fromkeys(...) and as
// d.fromkeys(...). The keys keep the iterable's order, and a repeated key
// keeps its first position.
//
// Deviation from CPython 3.15: keys must be strings because StringDict is
// string-keyed, and the result is always a plain dict because gpython has no
// builtin subclasses.
func dictFromKeys(self Object, args Tuple) (Object, error) {
	if len(args) < 1 {
		return nil, ExceptionNewf(TypeError, "fromkeys expected at least 1 argument, got %d", len(args))
	}
	if len(args) > 2 {
		return nil, ExceptionNewf(TypeError, "fromkeys expected at most 2 arguments, got %d", len(args))
	}
	value := Object(None)
	if len(args) == 2 {
		value = args[1]
	}
	out := NewStringDict()
	iterator, err := Iter(args[0])
	if err != nil {
		return nil, err
	}
	for {
		item, err := Next(iterator)
		if err == StopIteration {
			break
		}
		if err != nil {
			return nil, err
		}
		key, err := dictStringKey(item)
		if err != nil {
			return nil, err
		}
		if _, found := out.Get(key); !found {
			out.Set(key, value)
		}
	}
	return out, nil
}

// dictPop implements dict.pop(key[, default]): removes key and returns its
// value, returns default when the key is absent and a default was given, and
// otherwise raises KeyError with the key as its argument (str() reprs the key
// as CPython does). A non-string key can never be in a StringDict and is
// treated as absent. The argument-count TypeErrors match CPython 3.15.
func dictPop(self Object, args Tuple) (Object, error) {
	d, rest, err := dictReceiver("pop", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 {
		return nil, ExceptionNewf(TypeError, "pop expected at least 1 argument, got 0")
	}
	if len(rest) > 2 {
		return nil, ExceptionNewf(TypeError, "pop expected at most 2 arguments, got %d", len(rest))
	}
	if key, ok := rest[0].(String); ok {
		if value, found := d.Get(string(key)); found {
			d.Delete(string(key))
			return value, nil
		}
	}
	if len(rest) == 2 {
		return rest[1], nil
	}
	return nil, ExceptionNewf(KeyError, "%v", rest[0])
}

// dictPopitem implements dict.popitem(): removes and returns the most
// recently inserted (key, value) pair as a 2-tuple, which is the LIFO order
// CPython 3.7 and later guarantee. An empty dict raises KeyError
// "popitem(): dictionary is empty".
func dictPopitem(self Object, args Tuple) (Object, error) {
	d, rest, err := dictReceiver("popitem", self, args)
	if err != nil {
		return nil, err
	}
	if err := noArgsMethod("dict.popitem", rest); err != nil {
		return nil, err
	}
	items := d.Items()
	if len(items) == 0 {
		return nil, ExceptionNewf(KeyError, "%v", "popitem(): dictionary is empty")
	}
	last := items[len(items)-1]
	d.Delete(last.Key)
	return Tuple{String(last.Key), last.Value}, nil
}

// dictSetdefault implements dict.setdefault(key[, default]): returns the value
// for key when present, otherwise inserts key with default (None when not
// given) and returns default.
//
// Deviation from CPython 3.15: a non-string key raises TypeError because
// StringDict is string-keyed, where CPython accepts any hashable key.
func dictSetdefault(self Object, args Tuple) (Object, error) {
	d, rest, err := dictReceiver("setdefault", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 {
		return nil, ExceptionNewf(TypeError, "setdefault expected at least 1 argument, got 0")
	}
	if len(rest) > 2 {
		return nil, ExceptionNewf(TypeError, "setdefault expected at most 2 arguments, got %d", len(rest))
	}
	key, err := dictStringKey(rest[0])
	if err != nil {
		return nil, err
	}
	if value, found := d.Get(key); found {
		return value, nil
	}
	value := Object(None)
	if len(rest) == 2 {
		value = rest[1]
	}
	d.Set(key, value)
	return value, nil
}

// DictItem is one key/value pair of a StringDict. It carries a string key so
// that an ordered StringDict can be constructed from a list of pairs.
type DictItem struct {
	Key   string
	Value Object
}

// stringDictData is the backing storage of a StringDict. The keys slice
// records insertion order and the values map gives constant-time lookup. Both
// are replaced together so the two never disagree.
type stringDictData struct {
	keys   []string
	values map[string]Object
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
	if _, ok := d.data.values[key]; !ok {
		d.data.keys = append(d.data.keys, key)
	}
	d.data.values[key] = v
}

// Delete removes key from the dictionary and reports whether it was present.
// The remaining keys keep their relative order.
func (d *StringDict) Delete(key string) bool {
	if d.data == nil {
		return false
	}
	if _, ok := d.data.values[key]; !ok {
		return false
	}
	delete(d.data.values, key)
	for i, k := range d.data.keys {
		if k == key {
			copy(d.data.keys[i:], d.data.keys[i+1:])
			d.data.keys = d.data.keys[:len(d.data.keys)-1]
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
	return len(d.data.keys)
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
	keys := make([]string, len(d.data.keys))
	copy(keys, d.data.keys)
	return keys
}

// Items returns the dictionary's key/value pairs in insertion order as a
// fresh slice. The order always agrees with Keys.
func (d StringDict) Items() []DictItem {
	if d.data == nil {
		return nil
	}
	items := make([]DictItem, len(d.data.keys))
	for i, k := range d.data.keys {
		items[i] = DictItem{Key: k, Value: d.data.values[k]}
	}
	return items
}

// DictNew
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
		// internal/python/tests/dict_update.py (`dict(d)`).
		if mapping, ok := args[0].(StringDict); ok {
			for _, item := range mapping.Items() {
				out.Set(item.Key, item.Value)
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
		keys:   make([]string, 0, n),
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
	e := NewStringDictSized(len(d.data.keys))
	for _, item := range d.Items() {
		e.Set(item.Key, item.Value)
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
	for _, item := range a.Items() {
		if spacer {
			out.WriteString(", ")
		}
		keyStr, err := ReprAsString(String(item.Key))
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
	keys := d.Keys()
	o := make(Tuple, 0, len(keys))
	for _, k := range keys {
		o = append(o, String(k))
	}
	return NewIterator(o), nil
}

func (d StringDict) M__getitem__(key Object) (Object, error) {
	str, ok := key.(String)
	if ok {
		res, ok := d.Get(string(str))
		if ok {
			return res, nil
		}
	}
	return nil, ExceptionNewf(KeyError, "%v", key)
}

func (d StringDict) M__delitem__(key Object) (Object, error) {
	str, ok := key.(String)
	if !ok {
		return nil, ExceptionNewf(KeyError, "%v", key)
	}
	if !d.Delete(string(str)) {
		return nil, ExceptionNewf(KeyError, "%v", key)
	}
	return None, nil
}

func (d StringDict) M__setitem__(key, value Object) (Object, error) {
	str, ok := key.(String)
	if !ok {
		return nil, ExceptionNewf(KeyError, "FIXME can only have string keys!: %v", key)
	}
	d.Set(string(str), value)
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
	for _, item := range a.Items() {
		bv, ok := b.Get(item.Key)
		if !ok {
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
	key, ok := other.(String)
	if !ok {
		return nil, ExceptionNewf(KeyError, "FIXME can only have string keys!: %v", key)
	}

	if _, ok := a.Get(string(key)); ok {
		return True, nil
	}
	return False, nil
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
	for _, item := range b.Items() {
		out.Set(item.Key, item.Value)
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
