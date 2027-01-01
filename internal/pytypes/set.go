// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Set and FrozenSet types
//
// FIXME preliminary implementation only - doesn't work properly!
//
// Deviation from CPython 3.15: a Set stores its elements in a Go map keyed by
// the Object value, so element equality is Go equality rather than Python
// hash-plus-equality. Values that CPython treats as equal across types (1 and
// 1.0) are distinct members here, and unhashable Python objects such as a list
// are accepted because their Go pointers are comparable. The phase 9 methods
// look elements up through this map and therefore inherit the deviation.

package pytypes

import (
	"bytes"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
)

var SetType = NewTypeX("set", "set() -> new empty set object\nset(iterable) -> new set object\n\nBuild an unordered collection of unique elements.", SetNew, nil)

// setKeyOf computes the map key for an element. CPython hashes tuples and
// frozensets, whose Go values are not comparable, so their keys are built
// recursively; pointers use their address and the scalar types their value.
// SMOKE-FIX: reprlib's recursive_repr called set.add((id, thread_id)) and a
// Go map[Object] key panicked with "hash of unhashable type pytypes.Tuple".
func setKeyOf(item Object) string {
	switch v := item.(type) {
	case nil:
		return "nil"
	case Bool:
		return "b:" + strconv.FormatBool(bool(v))
	case Int:
		return "i:" + strconv.FormatInt(int64(v), 10)
	case String:
		return "u:" + strconv.Quote(string(v))
	case Bytes:
		return "y:" + strconv.Quote(string(v))
	case Float:
		return "f:" + strconv.FormatUint(math.Float64bits(float64(v)), 16)
	case Complex:
		return "c:" + strconv.FormatUint(math.Float64bits(real(complex128(v))), 16) + "," + strconv.FormatUint(math.Float64bits(imag(complex128(v))), 16)
	case Tuple:
		var b strings.Builder
		b.WriteString("T:")
		b.WriteString(strconv.Itoa(len(v)))
		for _, elem := range v {
			k := setKeyOf(elem)
			b.WriteString(":")
			b.WriteString(strconv.Itoa(len(k)))
			b.WriteString(":")
			b.WriteString(k)
		}
		return b.String()
	case *FrozenSet:
		keys := make([]string, 0, len(v.items))
		for _, elem := range v.items {
			keys = append(keys, setKeyOf(elem))
		}
		sort.Strings(keys)
		return "F:[" + strings.Join(keys, ",") + "]"
	}
	rv := reflect.ValueOf(item)
	if rv.Kind() == reflect.Ptr {
		return fmt.Sprintf("%T:%x", item, rv.Pointer())
	}
	return fmt.Sprintf("%T:%v", item, item)
}

type SetValue struct{}

// Set is an unordered collection of unique elements. The elements are stored
// in a Go map keyed by setKeyOf(item), so tuple elements (which CPython hashes)
// work even though a Go interface holding a slice is not comparable; see the
// file comment for the equality deviation from CPython 3.15.
type Set struct {
	items map[string]Object
}

// Type of this Set object
func (o *Set) Type() *Type {
	return SetType
}

// Make a new empty set
func NewSet() *Set {
	return &Set{
		items: make(map[string]Object),
	}
}

// Make a new empty set with capacity for n items
func NewSetWithCapacity(n int) *Set {
	return &Set{
		items: make(map[string]Object, n),
	}
}

// Make a new set with the items passed in
func NewSetFromItems(items []Object) *Set {
	s := NewSetWithCapacity(len(items))
	for _, item := range items {
		s.items[setKeyOf(item)] = item
	}
	return s
}

func init() {
	registerSetMembers(SetType, false)
	registerSetMembers(FrozenSetType, true)
}

// registerSetMembers registers the public methods of set (wantFrozen false) or
// frozenset (wantFrozen true) on typ. CPython 3.15's set has, besides add, 8
// non-mutating methods and the 8 mutating methods clear, difference_update,
// discard, intersection_update, pop, remove, symmetric_difference_update and
// update; frozenset has the 8 non-mutating ones and none of the mutating ones.
//
// Every method rejects keyword arguments with CPython 3.15's
// "<type>.<name>() takes no keyword arguments" wording, which is why the
// registered function takes kwargs rather than relying on Method.Call's
// unprefixed message.
func registerSetMembers(typ *Type, wantFrozen bool) {
	typeName := "set"
	if wantFrozen {
		typeName = "frozenset"
	}
	add := func(name, doc string, fn func(s *Set, recv Object, rest Tuple) (Object, error)) {
		fullName := typeName + "." + name
		typ.Dict.Set(name, MustNewMethod(name, func(self Object, args Tuple, kwargs StringDict) (Object, error) {
			if kwargs.Len() != 0 {
				return nil, ExceptionNewf(TypeError, "%s() takes no keyword arguments", fullName)
			}
			s, recv, rest, err := setReceiver(wantFrozen, name, self, args)
			if err != nil {
				return nil, err
			}
			return fn(s, recv, rest)
		}, 0, doc))
	}

	if !wantFrozen {
		add("add", "Add an element to a set.", setAdd)
		add("clear", "Remove all elements from this set.", setClear)
	}
	add("copy", "Return a shallow copy of a set.", setCopy)
	add("difference", "Return the difference of two or more sets as a new set.", setDifference)
	if !wantFrozen {
		add("difference_update", "Remove all elements of another set from this set.", setDifferenceUpdate)
		add("discard", "Remove an element from a set if it is a member.", setDiscard)
	}
	add("intersection", "Return the intersection of two sets as a new set.", setIntersection)
	if !wantFrozen {
		add("intersection_update", "Update the set, keeping only elements found in it and all others.", setIntersectionUpdate)
	}
	add("isdisjoint", "Return True if two sets have a null intersection.", setIsDisjoint)
	add("issubset", "Report whether another set contains this set.", setIssubset)
	add("issuperset", "Report whether this set contains another set.", setIssuperset)
	if !wantFrozen {
		add("pop", "Remove and return an arbitrary set element.", setPop)
		add("remove", "Remove an element from a set; it must be a member.", setRemove)
	}
	add("symmetric_difference", "Return the symmetric difference of two sets as a new set.", setSymmetricDifference)
	if !wantFrozen {
		add("symmetric_difference_update", "Update the set, keeping only elements found in either set, but not in both.", setSymmetricDifferenceUpdate)
	}
	add("union", "Return the union of sets as a new set.", setUnion)
	add("__contains__", "Return True if the set contains an element equal to value.", setDunderContains)
	if !wantFrozen {
		add("update", "Update the set, adding elements from all others.", setUpdate)
	}
}

// setReceiver resolves the receiver of a set or frozenset method and returns
// the underlying Set, the Python receiver object and the arguments after the
// receiver. A method called on an instance binds to that instance; a method
// fetched from the type (set.copy({1})) binds to its first positional argument
// like CPython 3.15's method descriptor. An unbound call with no argument
// reports CPython's "unbound method" TypeError and a first argument of the
// wrong type reports CPython's descriptor TypeError.
func setReceiver(wantFrozen bool, name string, self Object, args Tuple) (*Set, Object, Tuple, error) {
	typeName := "set"
	if wantFrozen {
		typeName = "frozenset"
	}
	if wantFrozen {
		if f, ok := self.(*FrozenSet); ok {
			return &f.Set, f, args, nil
		}
	} else if s, ok := self.(*Set); ok {
		return s, s, args, nil
	}
	if len(args) == 0 {
		return nil, nil, nil, ExceptionNewf(TypeError, "unbound method %s.%s() needs an argument", typeName, name)
	}
	if wantFrozen {
		if f, ok := args[0].(*FrozenSet); ok {
			return &f.Set, f, args[1:], nil
		}
	} else if s, ok := args[0].(*Set); ok {
		return s, s, args[1:], nil
	}
	return nil, nil, nil, ExceptionNewf(TypeError, "descriptor '%s' for '%s' objects doesn't apply to a '%s' object", name, typeName, args[0].Type().Name)
}

// setNoArgs enforces CPython 3.15's "<type>.<name>() takes no arguments (N
// given)" for the receiver type of recv.
func setNoArgs(recv Object, name string, rest Tuple) error {
	if len(rest) != 0 {
		return ExceptionNewf(TypeError, "%s.%s() takes no arguments (%d given)", recv.Type().Name, name, len(rest))
	}
	return nil
}

// setOneArg enforces CPython 3.15's "<type>.<name>() takes exactly one
// argument (N given)" for the receiver type of recv.
func setOneArg(recv Object, name string, rest Tuple) error {
	if len(rest) != 1 {
		return ExceptionNewf(TypeError, "%s.%s() takes exactly one argument (%d given)", recv.Type().Name, name, len(rest))
	}
	return nil
}

// setFromIterable converts any iterable into a Set of its unique elements,
// matching CPython 3.15's acceptance of a list, tuple, string, dict, set,
// frozenset or generator as a set-method argument. A non-iterable raises
// TypeError "'<type>' object is not iterable".
func setFromIterable(arg Object) (*Set, error) {
	return SequenceSet(arg)
}

// setItems returns the elements of s in Go map iteration order.
func setItems(s *Set) []Object {
	items := make([]Object, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	return items
}

// setCopyItems returns a new Set holding a shallow copy of the elements of s.
func setCopyItems(s *Set) *Set {
	ret := NewSetWithCapacity(len(s.items))
	for _, item := range s.items {
		ret.items[setKeyOf(item)] = item
	}
	return ret
}

// setResult returns the elements of s wrapped in a new set, or in a frozenset
// when recv is a frozenset, so the non-mutating methods called on a frozenset
// return a frozenset as CPython 3.15 does.
func setResult(s *Set, recv Object) Object {
	if _, frozen := recv.(*FrozenSet); frozen {
		return NewFrozenSetFromItems(setItems(s))
	}
	return NewSetFromItems(setItems(s))
}

// setAsFrozen returns a new FrozenSet holding the elements of s.
func setAsFrozen(s *Set) *FrozenSet {
	return NewFrozenSetFromItems(setItems(s))
}

// setKeyError returns the KeyError CPython 3.15 raises for a missing set
// element. The key itself is the exception argument, so KeyError.__str__ reprs
// it: KeyError(2) prints "2" while KeyError("b") prints "'b'". ExceptionNewf
// only stores string arguments, which would quote an integer key too, so the
// exception is built directly with the key as its argument.
func setKeyError(key Object) error {
	return &Exception{
		Base: KeyError,
		Args: Tuple{key},
		Dict: NewStringDict(),
	}
}

// setAdd implements set.add(element): adds element to the set and returns
// None; adding an element already present is a no-op. CPython 3.15 raises
// TypeError for an unhashable element, where gpython accepts one (file
// comment).
func setAdd(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setOneArg(recv, "add", rest); err != nil {
		return nil, err
	}
	s.items[setKeyOf(rest[0])] = rest[0]
	return None, nil
}

// setClear implements set.clear(): removes every element from the set in place
// and returns None.
func setClear(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setNoArgs(recv, "clear", rest); err != nil {
		return nil, err
	}
	s.items = make(map[string]Object)
	return None, nil
}

// setCopy implements set.copy() and frozenset.copy(): returns a new
// independent set, or for a frozenset the same frozenset object as CPython
// 3.15 does (f.copy() is f).
func setCopy(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setNoArgs(recv, "copy", rest); err != nil {
		return nil, err
	}
	if _, frozen := recv.(*FrozenSet); frozen {
		return recv, nil
	}
	return setCopyItems(s), nil
}

// setDifference implements set.difference(*others) and
// frozenset.difference(*others): returns a new set (or frozenset) of the
// elements of the receiver absent from every other iterable. With no argument
// it returns a copy. A non-iterable other raises TypeError "'<type>' object is
// not iterable".
func setDifference(s *Set, recv Object, rest Tuple) (Object, error) {
	ret := setCopyItems(s)
	for _, arg := range rest {
		other, err := setFromIterable(arg)
		if err != nil {
			return nil, err
		}
		for _, item := range other.items {
			delete(ret.items, setKeyOf(item))
		}
	}
	return setResult(ret, recv), nil
}

// setDifferenceUpdate implements set.difference_update(*others): removes from
// the set in place every element found in any other iterable and returns None.
// Like CPython 3.15 it applies the arguments left to right, so a later
// non-iterable argument leaves the earlier updates applied.
func setDifferenceUpdate(s *Set, recv Object, rest Tuple) (Object, error) {
	for _, arg := range rest {
		other, err := setFromIterable(arg)
		if err != nil {
			return nil, err
		}
		for _, item := range other.items {
			delete(s.items, setKeyOf(item))
		}
	}
	return None, nil
}

// setDiscard implements set.discard(element): removes element when present and
// returns None; an absent element is a no-op, matching CPython 3.15. A
// non-iterable argument is a valid element, not a TypeError (unlike the
// set-argument methods). CPython 3.15 raises TypeError for an unhashable
// element, where gpython accepts one (file comment).
func setDiscard(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setOneArg(recv, "discard", rest); err != nil {
		return nil, err
	}
	delete(s.items, setKeyOf(rest[0]))
	return None, nil
}

// setDunderContains implements set.__contains__(value) and
// frozenset.__contains__(value).
func setDunderContains(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setOneArg(recv, "__contains__", rest); err != nil {
		return nil, err
	}
	return NewBool(s.Contains(rest[0])), nil
}

// setIntersection implements set.intersection(*others) and
// frozenset.intersection(*others): returns a new set (or frozenset) of the
// elements present in the receiver and in every other iterable. With no
// argument it returns a copy. A non-iterable other raises TypeError.
func setIntersection(s *Set, recv Object, rest Tuple) (Object, error) {
	ret := setCopyItems(s)
	for _, arg := range rest {
		other, err := setFromIterable(arg)
		if err != nil {
			return nil, err
		}
		for _, item := range ret.items {
			if _, ok := other.items[setKeyOf(item)]; !ok {
				delete(ret.items, setKeyOf(item))
			}
		}
	}
	return setResult(ret, recv), nil
}

// setIntersectionUpdate implements set.intersection_update(*others): keeps
// only the elements present in the receiver and in every other iterable and
// returns None. CPython 3.15 leaves the receiver unchanged when an argument is
// not iterable, even after earlier arguments reduced the intersection; the
// temporary result here is committed only after every argument succeeds.
func setIntersectionUpdate(s *Set, recv Object, rest Tuple) (Object, error) {
	current := setCopyItems(s)
	for _, arg := range rest {
		other, err := setFromIterable(arg)
		if err != nil {
			return nil, err
		}
		next := NewSetWithCapacity(len(current.items))
		for _, item := range current.items {
			if _, ok := other.items[setKeyOf(item)]; ok {
				next.items[setKeyOf(item)] = item
			}
		}
		current = next
	}
	s.items = current.items
	return None, nil
}

// setIsDisjoint implements set.isdisjoint(other) and
// frozenset.isdisjoint(other): reports whether the receiver shares no element
// with the iterable other, stopping at the first shared element. A
// non-iterable other raises TypeError "'<type>' object is not iterable".
func setIsDisjoint(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setOneArg(recv, "isdisjoint", rest); err != nil {
		return nil, err
	}
	found := false
	err := Iterate(rest[0], func(item Object) bool {
		if _, ok := s.items[setKeyOf(item)]; ok {
			found = true
			return true
		}
		return false
	})
	if err != nil {
		return nil, err
	}
	return NewBool(!found), nil
}

// setIssubset implements set.issubset(other) and frozenset.issubset(other):
// reports whether every element of the receiver is in the iterable other. A
// non-iterable other raises TypeError "'<type>' object is not iterable".
func setIssubset(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setOneArg(recv, "issubset", rest); err != nil {
		return nil, err
	}
	other, err := setFromIterable(rest[0])
	if err != nil {
		return nil, err
	}
	for _, item := range s.items {
		if _, ok := other.items[setKeyOf(item)]; !ok {
			return False, nil
		}
	}
	return True, nil
}

// setIssuperset implements set.issuperset(other) and
// frozenset.issuperset(other): reports whether the iterable other has no
// element outside the receiver. A non-iterable other raises TypeError
// "'<type>' object is not iterable".
func setIssuperset(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setOneArg(recv, "issuperset", rest); err != nil {
		return nil, err
	}
	other, err := setFromIterable(rest[0])
	if err != nil {
		return nil, err
	}
	for _, item := range other.items {
		if _, ok := s.items[setKeyOf(item)]; !ok {
			return False, nil
		}
	}
	return True, nil
}

// setPop implements set.pop(): removes and returns an arbitrary element, or
// raises KeyError("pop from an empty set") on an empty set, matching CPython
// 3.15. The element chosen is the first in Go map iteration order, which is
// deterministic only for a singleton set.
func setPop(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setNoArgs(recv, "pop", rest); err != nil {
		return nil, err
	}
	if len(s.items) == 0 {
		return nil, ExceptionNewf(KeyError, "%v", "pop from an empty set")
	}
	var item Object
	for _, item = range s.items {
		break
	}
	delete(s.items, setKeyOf(item))
	return item, nil
}

// setRemove implements set.remove(element): removes element and returns None,
// or raises KeyError(element) when it is absent, matching CPython 3.15. CPython
// raises TypeError for an unhashable element, where gpython accepts one (file
// comment).
func setRemove(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setOneArg(recv, "remove", rest); err != nil {
		return nil, err
	}
	if _, ok := s.items[setKeyOf(rest[0])]; !ok {
		return nil, setKeyError(rest[0])
	}
	delete(s.items, setKeyOf(rest[0]))
	return None, nil
}

// setSymmetricDifference implements set.symmetric_difference(other) and
// frozenset.symmetric_difference(other): returns a new set (or frozenset)
// holding the elements in exactly one of the receiver and the iterable other,
// collapsing duplicates in other. A non-iterable other raises TypeError.
func setSymmetricDifference(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setOneArg(recv, "symmetric_difference", rest); err != nil {
		return nil, err
	}
	other, err := setFromIterable(rest[0])
	if err != nil {
		return nil, err
	}
	ret := setCopyItems(s)
	for _, item := range other.items {
		if _, ok := ret.items[setKeyOf(item)]; ok {
			delete(ret.items, setKeyOf(item))
		} else {
			ret.items[setKeyOf(item)] = item
		}
	}
	return setResult(ret, recv), nil
}

// setSymmetricDifferenceUpdate implements
// set.symmetric_difference_update(other): toggles membership of every element
// of the iterable other in place and returns None. The argument is converted
// before the set changes, so a non-iterable leaves the receiver unchanged, as
// in CPython 3.15.
func setSymmetricDifferenceUpdate(s *Set, recv Object, rest Tuple) (Object, error) {
	if err := setOneArg(recv, "symmetric_difference_update", rest); err != nil {
		return nil, err
	}
	other, err := setFromIterable(rest[0])
	if err != nil {
		return nil, err
	}
	for _, item := range other.items {
		if _, ok := s.items[setKeyOf(item)]; ok {
			delete(s.items, setKeyOf(item))
		} else {
			s.items[setKeyOf(item)] = item
		}
	}
	return None, nil
}

// setUnion implements set.union(*others) and frozenset.union(*others): returns
// a new set (or frozenset) holding every element of the receiver and of the
// others. With no argument it returns a copy. A non-iterable other raises
// TypeError "'<type>' object is not iterable".
func setUnion(s *Set, recv Object, rest Tuple) (Object, error) {
	ret := setCopyItems(s)
	for _, arg := range rest {
		other, err := setFromIterable(arg)
		if err != nil {
			return nil, err
		}
		for _, item := range other.items {
			ret.items[setKeyOf(item)] = item
		}
	}
	return setResult(ret, recv), nil
}

// setUpdate implements set.update(*others): adds every element of each
// iterable to the set in place and returns None. Like CPython 3.15 it applies
// the arguments left to right, so a later non-iterable argument leaves the
// earlier updates applied.
func setUpdate(s *Set, recv Object, rest Tuple) (Object, error) {
	for _, arg := range rest {
		other, err := setFromIterable(arg)
		if err != nil {
			return nil, err
		}
		for _, item := range other.items {
			s.items[setKeyOf(item)] = item
		}
	}
	return None, nil
}

// Add an item to the set
func (s *Set) Add(item Object) {
	s.items[setKeyOf(item)] = item
}

// Contains reports whether item is a member of the set.
func (s *Set) Contains(item Object) bool {
	_, ok := s.items[setKeyOf(item)]
	return ok
}

// Discard removes item from the set when present, doing nothing otherwise.
func (s *Set) Discard(item Object) {
	delete(s.items, setKeyOf(item))
}

// SetNew implements set(): an empty set with no argument, or a set built from
// the unique elements of one iterable.
func SetNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var iterable Object
	err := UnpackTuple(args, kwargs, "set", 0, 1, &iterable)
	if err != nil {
		return nil, err
	}
	if iterable != nil {
		return SequenceSet(iterable)
	}
	return NewSet(), nil
}

// FrozenSetType is the frozenset type. Its constructor was added with the
// phase 9 methods so frozenset instances can exist and the 8 frozenset methods
// can be called from Python.
var FrozenSetType = NewTypeX("frozenset", "frozenset() -> empty frozenset object\nfrozenset(iterable) -> frozenset object\n\nBuild an immutable unordered collection of unique elements.", FrozenSetNew, nil)

// FrozenSet is the immutable counterpart of Set. It embeds Set so the
// existing dunder methods apply; the 8 non-mutating public methods are
// registered separately on FrozenSetType.
type FrozenSet struct {
	Set
}

// Type of this FrozenSet object
func (o *FrozenSet) Type() *Type {
	return FrozenSetType
}

// Make a new empty frozen set
func NewFrozenSet() *FrozenSet {
	return &FrozenSet{
		Set: *NewSet(),
	}
}

// Make a new set with the items passed in
func NewFrozenSetFromItems(items []Object) *FrozenSet {
	return &FrozenSet{
		Set: *NewSetFromItems(items),
	}
}

// FrozenSetNew implements frozenset(): an empty frozenset with no argument, or
// a frozenset of the unique elements of one iterable. CPython 3.15 shares the
// frozenset cache and may return an existing object; gpython always allocates
// a new one.
func FrozenSetNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var iterable Object
	err := UnpackTuple(args, kwargs, "frozenset", 0, 1, &iterable)
	if err != nil {
		return nil, err
	}
	if iterable == nil {
		return NewFrozenSet(), nil
	}
	s, err := SequenceSet(iterable)
	if err != nil {
		return nil, err
	}
	return setAsFrozen(s), nil
}

// Extend the set with items
func (s *Set) Update(items []Object) {
	for _, item := range items {
		s.items[setKeyOf(item)] = item
	}
}

func (s *Set) M__len__() (Object, error) {
	return Int(len(s.items)), nil
}

func (s *Set) M__bool__() (Object, error) {
	return NewBool(len(s.items) > 0), nil
}

func (s *Set) M__repr__() (Object, error) {
	var out bytes.Buffer
	out.WriteRune('{')
	spacer := false
	for _, item := range s.items {
		if spacer {
			out.WriteString(", ")
		}
		str, err := ReprAsString(item)
		if err != nil {
			return nil, err
		}
		out.WriteString(str)
		spacer = true
	}
	out.WriteRune('}')
	return String(out.String()), nil
}

func (s *Set) M__iter__() (Object, error) {
	items := make(Tuple, 0, len(s.items))
	for _, item := range s.items {
		items = append(items, item)
	}
	return NewIterator(items), nil
}

// setOperand returns the underlying Set of a set or frozenset operand. An
// operand of any other type reports false.
func setOperand(other Object) (*Set, bool) {
	switch o := other.(type) {
	case *Set:
		return o, true
	case *FrozenSet:
		return &o.Set, true
	}
	return nil, false
}

// setAnd returns the intersection of a and b as a new Set.
func setAnd(a, b *Set) *Set {
	ret := NewSet()
	for _, item := range a.items {
		if _, ok := b.items[setKeyOf(item)]; ok {
			ret.items[setKeyOf(item)] = item
		}
	}
	return ret
}

// setOr returns the union of a and b as a new Set.
func setOr(a, b *Set) *Set {
	ret := setCopyItems(a)
	for _, item := range b.items {
		ret.items[setKeyOf(item)] = item
	}
	return ret
}

// setSub returns a minus b as a new Set.
func setSub(a, b *Set) *Set {
	ret := setCopyItems(a)
	for _, item := range b.items {
		delete(ret.items, setKeyOf(item))
	}
	return ret
}

// setXor returns the symmetric difference of a and b as a new Set.
func setXor(a, b *Set) *Set {
	ret := setCopyItems(a)
	for _, item := range b.items {
		if _, ok := ret.items[setKeyOf(item)]; ok {
			delete(ret.items, setKeyOf(item))
		} else {
			ret.items[setKeyOf(item)] = item
		}
	}
	return ret
}

// M__and__ implements set & other for a set receiver, accepting a set or
// frozenset operand and returning a new set. A non-set operand returns
// NotImplemented so the interpreter raises CPython 3.15's "unsupported operand
// type(s) for &" TypeError. Phase 9 fixed the old implementation, which raised
// "for &" for every operator (including |, - and ^), rejected frozenset
// operands, and never deferred non-set operands to the interpreter.
func (s *Set) M__and__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	return setAnd(s, b), nil
}

// M__or__ implements set | other for a set receiver, accepting a set or
// frozenset operand and returning a new set. A non-set operand returns
// NotImplemented (see M__and__).
func (s *Set) M__or__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	return setOr(s, b), nil
}

// M__sub__ implements set - other for a set receiver, accepting a set or
// frozenset operand and returning a new set. A non-set operand returns
// NotImplemented (see M__and__).
func (s *Set) M__sub__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	return setSub(s, b), nil
}

// M__xor__ implements set ^ other for a set receiver, accepting a set or
// frozenset operand and returning a new set. A non-set operand returns
// NotImplemented (see M__and__).
func (s *Set) M__xor__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	return setXor(s, b), nil
}

// M__and__ implements frozenset & other, accepting a set or frozenset operand
// and returning a frozenset as CPython 3.15 does. The frozenset operators
// shadow the promoted Set operators so the result type follows the receiver;
// phase 9 added them after the smoke test showed frozenset mixed operands
// failed.
func (s *FrozenSet) M__and__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	return setAsFrozen(setAnd(&s.Set, b)), nil
}

// M__or__ implements frozenset | other, accepting a set or frozenset operand
// and returning a frozenset (see the frozenset M__and__).
func (s *FrozenSet) M__or__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	return setAsFrozen(setOr(&s.Set, b)), nil
}

// M__sub__ implements frozenset - other, accepting a set or frozenset operand
// and returning a frozenset (see the frozenset M__and__).
func (s *FrozenSet) M__sub__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	return setAsFrozen(setSub(&s.Set, b)), nil
}

// M__xor__ implements frozenset ^ other, accepting a set or frozenset operand
// and returning a frozenset (see the frozenset M__and__).
func (s *FrozenSet) M__xor__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	return setAsFrozen(setXor(&s.Set, b)), nil
}

// Check interface is satisfied
var _ I__len__ = (*Set)(nil)
var _ I__bool__ = (*Set)(nil)
var _ I__iter__ = (*Set)(nil)
var _ I__and__ = (*Set)(nil)
var _ I__or__ = (*Set)(nil)
var _ I__sub__ = (*Set)(nil)
var _ I__xor__ = (*Set)(nil)
var _ I__and__ = (*FrozenSet)(nil)
var _ I__or__ = (*FrozenSet)(nil)
var _ I__sub__ = (*FrozenSet)(nil)
var _ I__xor__ = (*FrozenSet)(nil)

// var _ richComparison = (*Set)(nil)

// M__eq__ implements set == other for sets and frozensets, comparing the
// elements without regard to whether each side is a set or a frozenset, as
// CPython 3.15 does. A non-set operand returns NotImplemented. Phase 9 widened
// the operand check from *Set to both flavours; the element comparison uses Eq
// (so 1 and 1.0 match here, unlike the Go-map lookup of the phase 9 methods).
func (a *Set) M__eq__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	if len(a.items) != len(b.items) {
		return False, nil
	}
	// FIXME nasty O(n**2) algorithm, waiting for proper hashing!
	for _, i := range a.items {
		for _, j := range b.items {
			eq, err := Eq(i, j)
			if err != nil {
				return nil, err
			}
			if eq == True {
				goto found
			}
		}
		return False, nil
	found:
	}
	return True, nil
}

func (a *Set) M__ne__(other Object) (Object, error) {
	eq, err := a.M__eq__(other)
	if err != nil {
		return nil, err
	}
	if eq == NotImplemented {
		return eq, nil
	}
	if eq == True {
		return False, nil
	}
	return True, nil
}
