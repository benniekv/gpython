// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// frozendict: CPython 3.15's immutable dictionary builtin (PEP 814).
//
// The runtime behaviour follows the measurements of CPython 3.15.2 and
// 3.15.3: construction from a mapping, an iterable of pairs or keywords, the
// identity shortcut frozendict(fd) is fd, repr/str, the mapping protocol,
// the union operators, equality with dict and frozendict, and a cached hash
// computed over the items.
//
// Deviations from CPython 3.15:
//   - The backing store is gpython's StringDict, so keys must be strings.
//     An unhashable key raises CPython's "cannot use '<type>' as a
//     frozendict key (unhashable type: '<type>')" TypeError, while a
//     hashable non-string key raises TypeError because gpython's dict has no
//     non-string keys (the same limitation recorded for dict in dict.go).
//   - A heap subclass of frozendict is constructed through ObjectNew, as for
//     the other builtin types, so Sub({'a': 1}) is a generic instance rather
//     than an immutable mapping; class creation and its type name work.
//   - The builtin reversed() is not registered in gpython (recorded in
//     IMPLEMENTATION_PLAN.md Gap 4), so __reversed__ works when called
//     directly but reversed(fd) needs that later builtin.
//   - __reduce_ex__ is deferred because gpython has no copyreg/pickle
//     machinery; __reduce__ raises CPython's exact "cannot pickle 'frozendict'
//     object" TypeError and __getstate__/__getnewargs__/__sizeof__ exist.
//   - The keys/items/values views implement len, iteration, membership and
//     repr, but not the set operations or equality of dict_keys.

package pytypes

const frozendictDoc = `frozendict() -> new empty immutable dictionary
frozendict(mapping) -> new immutable dictionary initialized from a mapping
    object's (key, value) pairs
frozendict(iterable) -> new immutable dictionary initialized as if via:
    d = {}
    for k, v in iterable:
        d[k] = v
    d = frozendict(d)
frozendict(**kwargs) -> new immutable dictionary initialized with the name=value
    pairs in the keyword argument list.  For example:  frozendict(one=1, two=2)`

const (
	frozendictKeysDoc     = "Return a set-like object providing a view on the dict's keys."
	frozendictValuesDoc   = "Return an object providing a view on the dict's values."
	frozendictItemsDoc    = "Return a set-like object providing a view on the dict's items."
	frozendictGetDoc      = "Return the value for key if key is in the dictionary, else default."
	frozendictCopyDoc     = "Return a shallow copy of the frozendict."
	frozendictFromKeysDoc = "Create a new dictionary with keys from iterable and values set to value."
)

// FrozenDictType is the frozendict builtin type. It is subclassable, matching
// CPython 3.15's Py_TPFLAGS_BASETYPE. Its constructor is installed in init()
// rather than in this literal because FrozenDictNew tests for the exact type,
// and a literal reference would make the Go initialisation cycle.
var FrozenDictType = NewType("frozendict", frozendictDoc)

// FrozenDict is an immutable ordered mapping with string keys. The insertion
// order is the order of the backing StringDict, and the hash is computed on
// first use and cached because the contents cannot change.
type FrozenDict struct {
	dict   StringDict
	hash   int64
	hashed bool
}

// init installs frozendict's constructor, public methods, its
// __class_getitem__ and the subclass flag. The frozendict is constructed and
// compared through the Go special methods on *FrozenDict, which
// GetAttrString binds by reflection.
func init() {
	FrozenDictType.New = FrozenDictNew
	FrozenDictType.Flags |= TPFLAGS_BASETYPE
	registerFrozenDictMethod("keys", frozendictKeysDoc, frozenDictKeys)
	registerFrozenDictMethod("values", frozendictValuesDoc, frozenDictValues)
	registerFrozenDictMethod("items", frozendictItemsDoc, frozenDictItems)
	registerFrozenDictMethod("get", frozendictGetDoc, frozenDictGet)
	registerFrozenDictMethod("copy", frozendictCopyDoc, frozenDictCopy)
	FrozenDictType.Dict.Set("fromkeys", MustNewMethod("fromkeys", frozenDictFromKeys, 0, frozendictFromKeysDoc))
	FrozenDictType.Dict.Set("__class_getitem__",
		MustNewMethod("__class_getitem__", GenericAliasClassGetItem, METH_CLASS,
			"Create a generic alias from this class."))
}

// registerFrozenDictMethod registers one frozendict method whose receiver is a
// *FrozenDict. Keyword arguments are rejected with CPython 3.15's
// "frozendict.<name>() takes no keyword arguments" wording.
func registerFrozenDictMethod(name, doc string, impl func(d *FrozenDict, rest Tuple) (Object, error)) {
	FrozenDictType.Dict.Set(name, MustNewMethod(name, func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		if kwargs.Len() != 0 {
			return nil, ExceptionNewf(TypeError, "frozendict.%s() takes no keyword arguments", name)
		}
		d, rest, err := frozenDictReceiver(name, self, args)
		if err != nil {
			return nil, err
		}
		return impl(d, rest)
	}, 0, doc))
}

// frozenDictReceiver resolves the receiver of a frozendict member, accepting
// both the bound call (fd.keys()) and the unbound call through the type
// (frozendict.keys(fd)). An unbound call with no argument reports CPython
// 3.15's "unbound method" TypeError and a first argument of the wrong type
// reports its descriptor TypeError.
func frozenDictReceiver(name string, self Object, args Tuple) (*FrozenDict, Tuple, error) {
	if d, ok := self.(*FrozenDict); ok {
		return d, args, nil
	}
	if len(args) == 0 {
		return nil, nil, ExceptionNewf(TypeError, "unbound method frozendict.%s() needs an argument", name)
	}
	if d, ok := args[0].(*FrozenDict); ok {
		return d, args[1:], nil
	}
	return nil, nil, ExceptionNewf(TypeError, "descriptor '%s' for 'frozendict' objects doesn't apply to a '%s' object", name, args[0].Type().Name)
}

// NewFrozenDict returns a frozen dictionary holding a copy of dict, preserving
// its insertion order.
func NewFrozenDict(dict StringDict) *FrozenDict {
	return &FrozenDict{dict: dict.Copy()}
}

// Items returns the frozen dictionary's key/value pairs in insertion order as
// a fresh slice. The order always agrees with the iteration order of keys.
func (d *FrozenDict) Items() []DictItem {
	return d.dict.Items()
}

// Type of this FrozenDict object.
func (d *FrozenDict) Type() *Type {
	return FrozenDictType
}

// FrozenDictNew implements frozendict(): no argument, a mapping (a dict, a
// frozendict or any object with a keys() method), an iterable of key/value
// pairs, and keyword arguments, in that order. frozendict(fd) returns fd
// itself when there are no keywords and the exact frozendict type is called.
func FrozenDictNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "frozendict expected at most 1 argument, got %d", len(args))
	}
	if len(args) == 0 {
		out := NewStringDict()
		for _, item := range kwargs.Items() {
			out.Set(item.Key, item.Value)
		}
		return &FrozenDict{dict: out}, nil
	}
	if existing, ok := args[0].(*FrozenDict); ok && kwargs.Len() == 0 && metatype == FrozenDictType {
		return existing, nil
	}
	out := NewStringDict()
	if err := frozenDictUpdateFrom(out, args[0]); err != nil {
		return nil, err
	}
	for _, item := range kwargs.Items() {
		out.Set(item.Key, item.Value)
	}
	return &FrozenDict{dict: out}, nil
}

// frozenDictUpdateFrom fills out from arg: a frozendict or StringDict copies
// its items, an object with a keys() method is read through its keys and
// __getitem__, and anything else is taken as an iterable of key/value pairs.
// A pair of any length other than 2 raises CPython 3.15's "dictionary update
// sequence element #N has length L; 2 is required" ValueError, and an item
// that is not iterable raises its bare "object is not iterable" TypeError.
func frozenDictUpdateFrom(out StringDict, arg Object) error {
	if other, ok := arg.(StringDict); ok {
		for _, item := range other.Items() {
			out.Set(item.Key, item.Value)
		}
		return nil
	}
	if other, ok := arg.(*FrozenDict); ok {
		for _, item := range other.dict.Items() {
			out.Set(item.Key, item.Value)
		}
		return nil
	}
	if keysFn, err := GetAttrString(arg, "keys"); err == nil {
		return frozenDictUpdateFromMapping(out, arg, keysFn)
	} else if !IsException(AttributeError, err) {
		return err
	}
	iterator, err := Iter(arg)
	if err != nil {
		return err
	}
	for index := 0; ; index++ {
		item, err := Next(iterator)
		if err == StopIteration || IsException(StopIteration, err) {
			break
		}
		if err != nil {
			return err
		}
		pair, length, err := frozenDictPair(item)
		if err != nil {
			return err
		}
		if length != 2 {
			return ExceptionNewf(ValueError, "dictionary update sequence element #%d has length %d; 2 is required", index, length)
		}
		key, err := frozenDictKey(pair[0])
		if err != nil {
			return err
		}
		out.Set(key, pair[1])
	}
	return nil
}

// frozenDictUpdateFromMapping copies a mapping object whose keys() method has
// already been fetched into out, fetching each value with __getitem__ as
// CPython's dict update does. A keys() result that is not iterable raises
// CPython 3.15's "<mapping>.keys() must return an iterable, not <type>"
// TypeError.
func frozenDictUpdateFromMapping(out StringDict, mapping, keysFn Object) error {
	keysObj, err := Call(keysFn, Tuple{}, NewStringDict())
	if err != nil {
		return err
	}
	iterator, err := Iter(keysObj)
	if err != nil {
		if IsException(TypeError, err) {
			return ExceptionNewf(TypeError, "%s.keys() must return an iterable, not %s", mapping.Type().Name, keysObj.Type().Name)
		}
		return err
	}
	for {
		keyObj, err := Next(iterator)
		if err == StopIteration || IsException(StopIteration, err) {
			break
		}
		if err != nil {
			return err
		}
		key, err := frozenDictKey(keyObj)
		if err != nil {
			return err
		}
		value, err := GetItem(mapping, keyObj)
		if err != nil {
			return err
		}
		out.Set(key, value)
	}
	return nil
}

// frozenDictPair converts one item of the update iterable into a Tuple and its
// length. A tuple or list is used directly, a string yields its characters (a
// two-character string is a valid key/value pair, as CPython accepts), and
// any other iterable is materialized. A non-iterable item raises CPython's
// bare "object is not iterable" TypeError.
func frozenDictPair(item Object) (Tuple, int, error) {
	switch v := item.(type) {
	case Tuple:
		return v, len(v), nil
	case *List:
		return Tuple(v.Items), len(v.Items), nil
	case String:
		runes := []rune(string(v))
		if len(runes) != 2 {
			return nil, len(runes), nil
		}
		return Tuple{String(string(runes[0])), String(string(runes[1]))}, 2, nil
	default:
		iterator, err := Iter(item)
		if err != nil {
			return nil, 0, ExceptionNewf(TypeError, "object is not iterable")
		}
		var pair Tuple
		for {
			obj, err := Next(iterator)
			if err == StopIteration || IsException(StopIteration, err) {
				break
			}
			if err != nil {
				return nil, 0, err
			}
			pair = append(pair, obj)
		}
		return pair, len(pair), nil
	}
}

// frozenDictKey converts a key to a Go string for the StringDict backing store.
// CPython's message for an unhashable key is reproduced; a hashable key of a
// type other than str raises TypeError because gpython's dict stores strings
// only (recorded deviation from CPython 3.15, which accepts any hashable key).
func frozenDictKey(key Object) (string, error) {
	if s, ok := key.(String); ok {
		return string(s), nil
	}
	if err := frozenDictKeyCheck(key); err != nil {
		return "", err
	}
	return "", ExceptionNewf(TypeError, "cannot convert dictionary key of type '%s' to a string key", key.Type().Name)
}

// frozenDictKeyCheck reports the unhashable-key TypeError CPython raises for a
// non-string key and returns nil for a hashable key. The contains and get
// operations use it because a hashable non-string key simply misses in the
// string-keyed store.
func frozenDictKeyCheck(key Object) error {
	if _, ok := key.(String); ok {
		return nil
	}
	if _, err := hashObject(key); err != nil {
		return ExceptionNewf(TypeError, "cannot use '%s' as a frozendict key (unhashable type: '%s')", key.Type().Name, key.Type().Name)
	}
	return nil
}
