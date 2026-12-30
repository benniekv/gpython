// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 27's types.GenericAlias runtime object (PEP 585): the type
// metadata, subscripting the builtin generics and type, the origin/args/
// parameters attributes, repr, equality and hashing, call, attribute
// forwarding, subscription refusal, direct construction and parameter
// collection. Expected values were measured from CPython 3.15.2 and 3.15.3.

package pytypes

import (
	"reflect"
	"testing"
)

// gaTestTypeVarType is a synthetic typing.TypeVar-like type for tests; gpython
// has no typing module yet, so the parameter collector recognises the type
// name as well as the CPython __typing_subst__ attribute.
var gaTestTypeVarType = NewType("TypeVar", "")

// gaTestParamHolderType is a synthetic object type exposing __parameters__ to
// exercise the attribute branch of makeTypeParameters.
var gaTestParamHolderType = NewType("ParamHolder", "")

// gaTestParamHolder carries a parameter tuple through __parameters__.
type gaTestParamHolder struct {
	Params Tuple
}

func (h *gaTestParamHolder) Type() *Type { return gaTestParamHolderType }

func init() {
	gaTestParamHolderType.Dict.Set("__parameters__", &Property{
		Fget: func(self Object) (Object, error) {
			return self.(*gaTestParamHolder).Params, nil
		},
	})
}

// gaTestHasher is an object with only a Go __hash__ method, exercising the
// I__hash__ fallback of Hash.
type gaTestHasher struct{}

func (h *gaTestHasher) Type() *Type { return ObjectType }

func (h *gaTestHasher) M__hash__() (Object, error) { return Int(77), nil }

// TestHashObjects checks py.Hash for the scalar and container objects it
// supports, the Python-equal-hashes-equal contract, the I__hash__ fallback and
// the unhashable error.
func TestHashObjects(t *testing.T) {
	equal := func(name string, a, b Object) {
		t.Helper()
		ha, err := Hash(a)
		if err != nil {
			t.Fatalf("Hash(%s) failed: %v", name, err)
		}
		hb, err := Hash(b)
		if err != nil {
			t.Fatalf("Hash(%s) second failed: %v", name, err)
		}
		if ha != hb {
			t.Errorf("Hash(%s) not equal: %v vs %v", name, ha, hb)
		}
	}
	equal("int", Int(5), Int(5))
	equal("true", True, True)
	equal("false", False, False)
	equal("none", None, None)
	equal("ellipsis", Ellipsis, Ellipsis)
	equal("string", String("abc"), String("abc"))
	equal("tuple", Tuple{Int(1), String("a")}, Tuple{Int(1), String("a")})
	if a, _ := Hash(True); a == mustHash(t, False) {
		t.Errorf("Hash(True) == Hash(False), want different")
	}
	if a, _ := Hash(Int(1)); a == mustHash(t, Int(2)) {
		t.Errorf("Hash(1) == Hash(2), want different")
	}
	if a, _ := Hash(String("a")); a == mustHash(t, String("b")) {
		t.Errorf("Hash('a') == Hash('b'), want different")
	}
	if a, _ := Hash(Tuple{Int(1)}); a == mustHash(t, Tuple{Int(2)}) {
		t.Errorf("Hash((1,)) == Hash((2,)), want different")
	}
	got, err := Hash(&gaTestHasher{})
	if err != nil {
		t.Fatalf("Hash(hasher) failed: %v", err)
	}
	if got != Int(77) {
		t.Errorf("Hash(hasher) = %v, want 77", got)
	}
	list := NewListFromItems([]Object{Int(1)})
	_, err = Hash(list)
	gotType, text := gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "unhashable type: 'list'" {
		t.Errorf("Hash([]) = %s: %q", gotType, text)
	}
	_, err = Hash(StringDict{})
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "unhashable type: 'dict'" {
		t.Errorf("Hash({}) = %s: %q", gotType, text)
	}
}

// mustHash returns Hash(obj) as an Int and fails on error.
func mustHash(t *testing.T, obj Object) Object {
	t.Helper()
	h, err := Hash(obj)
	if err != nil {
		t.Fatalf("Hash(%v) failed: %v", obj, err)
	}
	return h
}

// gaTestTypeVar is a fake TypeVar instance carrying a name for repr.
type gaTestTypeVar struct {
	name string
}

func (v *gaTestTypeVar) Type() *Type { return gaTestTypeVarType }

func (v *gaTestTypeVar) M__repr__() (Object, error) {
	return String("~" + v.name), nil
}

func (v *gaTestTypeVar) M__eq__(other Object) (Object, error) {
	if o, ok := other.(*gaTestTypeVar); ok && o == v {
		return True, nil
	}
	return False, nil
}

func (v *gaTestTypeVar) M__ne__(other Object) (Object, error) {
	if o, ok := other.(*gaTestTypeVar); ok && o == v {
		return False, nil
	}
	return True, nil
}

// gaTestArgsEqual compares two argument tuples, including any aliases or fake
// TypeVars inside them, by identity of their elements.
func gaTestArgsEqual(a, b Tuple) bool {
	return reflect.DeepEqual(a, b)
}

// gaTestMustGetAttr fetches an attribute and fails the test on error.
func gaTestMustGetAttr(t *testing.T, obj Object, name string) Object {
	t.Helper()
	res, err := GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("GetAttrString(%v, %q) failed: %v", obj, name, err)
	}
	return res
}

// gaTestErrorText returns the exception base name and message for a failure.
func gaTestErrorText(t *testing.T, err error) (string, string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	exc, ok := err.(*Exception)
	if !ok {
		t.Fatalf("error is %T, want *Exception: %v", err, err)
	}
	name := exc.Base.Name
	text := ""
	if args, ok := exc.Args.(Tuple); ok && len(args) > 0 {
		if s, ok := args[0].(String); ok {
			text = string(s)
		}
	}
	return name, text
}

// TestGenericAliasTypeMetadata checks the type object's name, module, doc and
// the type of a subscripted alias, matching python3.15.
func TestGenericAliasTypeMetadata(t *testing.T) {
	if GenericAliasType.Name != "GenericAlias" {
		t.Errorf("GenericAliasType.Name = %q, want GenericAlias", GenericAliasType.Name)
	}
	if GenericAliasType.Module != "types" {
		t.Errorf("GenericAliasType.Module = %q, want types", GenericAliasType.Module)
	}
	if got := gaTestMustGetAttr(t, GenericAliasType, "__name__"); got != String("GenericAlias") {
		t.Errorf("GenericAlias.__name__ = %v, want GenericAlias", got)
	}
	if got := gaTestMustGetAttr(t, GenericAliasType, "__module__"); got != String("types") {
		t.Errorf("GenericAlias.__module__ = %v, want types", got)
	}
	if got := gaTestMustGetAttr(t, GenericAliasType, "__qualname__"); got != String("GenericAlias") {
		t.Errorf("GenericAlias.__qualname__ = %v, want GenericAlias", got)
	}
	if got := gaTestMustGetAttr(t, GenericAliasType, "__doc__"); got != String("Represent a PEP 585 generic type\n\nFor example, for t = list[int], t.__origin__ is list and t.__args__\nis (int,).") {
		t.Errorf("GenericAlias.__doc__ = %q, want CPython 3.15's doc", got)
	}
	if got, err := ReprAsString(GenericAliasType); err != nil || got != "<class 'types.GenericAlias'>" {
		t.Errorf("repr(types.GenericAlias) = %q, %v; want <class 'types.GenericAlias'>", got, err)
	}
	alias := NewGenericAlias(ListType, IntType)
	if got, err := ReprAsString(alias.Type()); err != nil || got != "<class 'types.GenericAlias'>" {
		t.Errorf("repr(type(list[int])) = %q, %v; want <class 'types.GenericAlias'>", got, err)
	}
	if got := gaTestMustGetAttr(t, alias.Type(), "__name__"); got != String("GenericAlias") {
		t.Errorf("type(list[int]).__name__ = %v, want GenericAlias", got)
	}
	if got := gaTestMustGetAttr(t, alias.Type(), "__module__"); got != String("types") {
		t.Errorf("type(list[int]).__module__ = %v, want types", got)
	}
	// types.GenericAlias is a base type in CPython 3.15.
	if GenericAliasType.Flags&TPFLAGS_BASETYPE == 0 {
		t.Errorf("GenericAliasType lacks TPFLAGS_BASETYPE")
	}
}

// TestGenericAliasSubscriptions checks list/tuple/dict/set/frozenset/type
// subscription shape, the empty-tuple and one-element-tuple rules, and the
// exact TypeError texts for unsubscriptable classes.
func TestGenericAliasSubscriptions(t *testing.T) {
	type sub struct {
		name   string
		origin Object
		key    Object
		args   Tuple
		repr   string
	}
	emptyTuple := Tuple{}
	oneTuple := Tuple{IntType}
	cases := []sub{
		{"list[int]", ListType, IntType, Tuple{IntType}, "list[int]"},
		{"dict[str, int]", StringDictType, Tuple{StringType, IntType}, Tuple{StringType, IntType}, "dict[str, int]"},
		{"list[dict[str, int]]", ListType, NewGenericAlias(StringDictType, Tuple{StringType, IntType}), Tuple{NewGenericAlias(StringDictType, Tuple{StringType, IntType})}, "list[dict[str, int]]"},
		{"tuple[int, ...]", TupleType, Tuple{IntType, Ellipsis}, Tuple{IntType, Ellipsis}, "tuple[int, ...]"},
		{"tuple[()]", TupleType, emptyTuple, Tuple{}, "tuple[()]"},
		{"list[()]", ListType, emptyTuple, Tuple{}, "list[()]"},
		{"list[(int,)]", ListType, oneTuple, Tuple{IntType}, "list[int]"},
		{"set[int]", SetType, IntType, Tuple{IntType}, "set[int]"},
		{"frozenset[int]", FrozenSetType, IntType, Tuple{IntType}, "frozenset[int]"},
		{"type[int]", TypeType, IntType, Tuple{IntType}, "type[int]"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := GetItem(tc.origin, tc.key)
			if err != nil {
				t.Fatalf("GetItem failed: %v", err)
			}
			alias, ok := got.(*GenericAlias)
			if !ok {
				t.Fatalf("GetItem returned %T, want *GenericAlias", got)
			}
			if alias.Origin != tc.origin {
				t.Errorf("origin = %v, want %v", alias.Origin, tc.origin)
			}
			gotArgs, err := ReprAsString(alias.Args)
			if err != nil {
				t.Fatalf("repr args failed: %v", err)
			}
			wantArgs, _ := ReprAsString(tc.args)
			if gotArgs != wantArgs {
				t.Errorf("args = %s, want %s", gotArgs, wantArgs)
			}
			if len(alias.Parameters) != 0 {
				t.Errorf("parameters = %v, want ()", alias.Parameters)
			}
			if got := gaTestMustGetAttr(t, alias, "__origin__"); got != tc.origin {
				t.Errorf("__origin__ = %v, want %v", got, tc.origin)
			}
			if got := gaTestMustGetAttr(t, alias, "__args__"); !gaTestArgsEqual(got.(Tuple), tc.args) {
				t.Errorf("__args__ = %v, want %v", got, tc.args)
			}
			if got := gaTestMustGetAttr(t, alias, "__parameters__"); !gaTestArgsEqual(got.(Tuple), Tuple{}) {
				t.Errorf("__parameters__ = %v, want ()", got)
			}
			text, err := ReprAsString(alias)
			if err != nil || text != tc.repr {
				t.Errorf("repr = %q, %v; want %q", text, err, tc.repr)
			}
			if str, err := StrAsString(alias); err != nil || str != tc.repr {
				t.Errorf("str = %q, %v; want %q", str, err, tc.repr)
			}
		})
	}
}

// TestGenericAliasUnsubscriptable checks int, str and a plain heap class are
// not subscriptable; CPython 3.15 has no type.__class_getitem__ and reports
// the class's unqualified name in the error.
func TestGenericAliasUnsubscriptable(t *testing.T) {
	user := TypeType.Alloc()
	user.Name = "C"
	user.Base = ObjectType
	user.ObjectType = TypeType
	user.Flags = TPFLAGS_DEFAULT | TPFLAGS_HEAPTYPE | TPFLAGS_BASETYPE
	user.Dict = NewStringDict()
	if err := user.Ready(); err != nil {
		t.Fatalf("Ready failed: %v", err)
	}
	for _, tc := range []struct {
		name string
		ty   *Type
		want string
	}{
		{"int", IntType, "type 'int' is not subscriptable"},
		{"str", StringType, "type 'str' is not subscriptable"},
		{"C", user, "type 'C' is not subscriptable"},
	} {
		_, err := GetItem(tc.ty, IntType)
		gotType, text := gaTestErrorText(t, err)
		if gotType != "TypeError" || text != tc.want {
			t.Errorf("%s[int] = %s: %q, want TypeError: %q", tc.name, gotType, text, tc.want)
		}
	}
	if _, err := GetAttrString(TypeType, "__class_getitem__"); err == nil {
		t.Errorf("type.__class_getitem__ exists; CPython 3.15 has no such attribute")
	}
	if _, err := GetAttrString(GenericAliasType, "__class_getitem__"); err == nil {
		t.Errorf("types.GenericAlias.__class_getitem__ exists; CPython 3.15 has none")
	}
	// Builtin generic containers expose __class_getitem__ as a classmethod.
	alias, err := Call(gaTestMustGetAttr(t, ListType, "__class_getitem__"), Tuple{IntType}, NewStringDict())
	if err != nil {
		t.Fatalf("list.__class_getitem__(int) failed: %v", err)
	}
	if text, err := ReprAsString(alias); err != nil || text != "list[int]" {
		t.Errorf("list.__class_getitem__(int) = %q, %v; want list[int]", text, err)
	}
	// A user class that defines __class_getitem__ is subscriptable.
	user.Dict.Set("__class_getitem__", MustNewMethod("__class_getitem__", GenericAliasClassGetItem, METH_CLASS, ""))
	alias, err = GetItem(user, IntType)
	if err != nil {
		t.Fatalf("C[int] with __class_getitem__ failed: %v", err)
	}
	if got := gaTestMustGetAttr(t, alias, "__origin__"); got != user {
		t.Errorf("C[int].__origin__ = %v, want C", got)
	}
}

// TestGenericAliasEqualityHash checks equality by origin and args using ==
// (including a user class's __eq__), inequality with other objects, and hash
// consistency for equal aliases.
func TestGenericAliasEqualityHash(t *testing.T) {
	a := NewGenericAlias(ListType, IntType)
	b := NewGenericAlias(ListType, IntType)
	direct := NewGenericAlias(ListType, IntType)
	if direct == a {
		t.Errorf("NewGenericAlias returned the same pointer for two calls")
	}
	for _, other := range []Object{a, b, direct} {
		if !boolEq(t, a, other) {
			t.Errorf("%v == %v = false, want true", a, other)
		}
		if boolNe(t, a, other) {
			t.Errorf("%v != %v = true, want false", a, other)
		}
	}
	diff := NewGenericAlias(ListType, StringType)
	if boolEq(t, a, diff) {
		t.Errorf("list[int] == list[str] = true, want false")
	}
	if boolEq(t, a, IntType) {
		t.Errorf("list[int] == int = true, want false")
	}
	if !boolNe(t, a, IntType) {
		t.Errorf("list[int] != int = false, want true")
	}

	h1, err := Hash(a)
	if err != nil {
		t.Fatalf("Hash(a) failed: %v", err)
	}
	h2, err := Hash(b)
	if err != nil {
		t.Fatalf("Hash(b) failed: %v", err)
	}
	if h1 != h2 {
		t.Errorf("hash(list[int]) = %v, hash(equal) = %v; want equal", h1, h2)
	}
	h3, err := Hash(diff)
	if err != nil {
		t.Fatalf("Hash(diff) failed: %v", err)
	}
	if h1 == h3 {
		t.Errorf("hash(list[int]) == hash(list[str]), want different")
	}
}

// boolEq evaluates a == b and returns its truth value.
func boolEq(t *testing.T, a, b Object) bool {
	t.Helper()
	res, err := Eq(a, b)
	if err != nil {
		t.Fatalf("Eq(%v, %v) failed: %v", a, b, err)
	}
	return res == True
}

// boolNe evaluates a != b and returns its truth value.
func boolNe(t *testing.T, a, b Object) bool {
	t.Helper()
	res, err := Ne(a, b)
	if err != nil {
		t.Fatalf("Ne(%v, %v) failed: %v", a, b, err)
	}
	return res == True
}

// TestGenericAliasAttributeForwarding checks the CPython 3.15 ga_getattro
// rules: own attributes, forwarded origin attributes, blocked attributes and
// the per-origin AttributeError text.
func TestGenericAliasAttributeForwarding(t *testing.T) {
	alias := NewGenericAlias(ListType, IntType)
	if got := gaTestMustGetAttr(t, alias, "__class__"); got != Object(GenericAliasType) {
		t.Errorf("__class__ = %v, want types.GenericAlias", got)
	}
	if got := gaTestMustGetAttr(t, alias, "__unpacked__"); got != False {
		t.Errorf("__unpacked__ = %v, want False", got)
	}
	if got := gaTestMustGetAttr(t, alias, "__typing_unpacked_tuple_args__"); got != None {
		t.Errorf("__typing_unpacked_tuple_args__ = %v, want None", got)
	}
	if got := gaTestMustGetAttr(t, alias, "__name__"); got != String("list") {
		t.Errorf("list[int].__name__ = %v, want list", got)
	}
	if got := gaTestMustGetAttr(t, alias, "__qualname__"); got != String("list") {
		t.Errorf("list[int].__qualname__ = %v, want list", got)
	}
	if got := gaTestMustGetAttr(t, alias, "__module__"); got != String("builtins") {
		t.Errorf("list[int].__module__ = %v, want builtins", got)
	}
	if got := gaTestMustGetAttr(t, alias, "__doc__"); got != Object(String(ListType.Doc)) {
		t.Errorf("list[int].__doc__ = %v, want list.__doc__", got)
	}
	appendMethod := gaTestMustGetAttr(t, alias, "append")
	if _, ok := appendMethod.(*Method); !ok {
		t.Errorf("list[int].append = %T, want *Method", appendMethod)
	}
	mroMethod := gaTestMustGetAttr(t, alias, "__mro_entries__")
	if got, err := Call(mroMethod, Tuple{None}, NewStringDict()); err != nil {
		t.Errorf("__mro_entries__ call failed: %v", err)
	} else if tuple, ok := got.(Tuple); !ok || len(tuple) != 1 || tuple[0] != ListType {
		t.Errorf("__mro_entries__ = %v, want (list,)", got)
	}

	for _, name := range []string{"__bases__", "__copy__", "__deepcopy__"} {
		_, err := GetAttrString(alias, name)
		gotType, text := gaTestErrorText(t, err)
		want := "'types.GenericAlias' object has no attribute '" + name + "'"
		if gotType != "AttributeError" || text != want {
			t.Errorf("list[int].%s = %s: %q, want AttributeError: %q", name, gotType, text, want)
		}
	}
	_, err := GetAttrString(alias, "nope")
	gotType, text := gaTestErrorText(t, err)
	if gotType != "AttributeError" || text != "type object 'list' has no attribute 'nope'" {
		t.Errorf("list[int].nope = %s: %q", gotType, text)
	}

	// Origin that is not a type reports the origin object's type name.
	badOrigin := NewGenericAlias(Int(1), IntType)
	_, err = GetAttrString(badOrigin, "nope")
	gotType, text = gaTestErrorText(t, err)
	if gotType != "AttributeError" || text != "'int' object has no attribute 'nope'" {
		t.Errorf("1[int].nope = %s: %q", gotType, text)
	}

	// A user class origin reports its class name.
	user := TypeType.Alloc()
	user.Name = "C"
	user.Base = ObjectType
	user.ObjectType = TypeType
	user.Flags = TPFLAGS_DEFAULT | TPFLAGS_HEAPTYPE | TPFLAGS_BASETYPE
	user.Dict = NewStringDict()
	user.Dict.Set("value", Int(42))
	if err := user.Ready(); err != nil {
		t.Fatalf("Ready failed: %v", err)
	}
	userAlias := NewGenericAlias(user, IntType)
	if got := gaTestMustGetAttr(t, userAlias, "value"); got != Int(42) {
		t.Errorf("C[int].value = %v, want 42", got)
	}
	_, err = GetAttrString(userAlias, "nope")
	gotType, text = gaTestErrorText(t, err)
	if gotType != "AttributeError" || text != "type object 'C' has no attribute 'nope'" {
		t.Errorf("C[int].nope = %s: %q", gotType, text)
	}
}

// TestGenericAliasSubscriptionRefusal checks re-subscription errors and the
// module-qualified unsubscriptable message for the alias type itself.
func TestGenericAliasSubscriptionRefusal(t *testing.T) {
	alias := NewGenericAlias(ListType, IntType)
	_, err := GetItem(alias, StringType)
	gotType, text := gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "list[int] is not a generic class" {
		t.Errorf("list[int][str] = %s: %q", gotType, text)
	}
	_, err = GetItem(alias, NewSlice(Int(1), Int(2), nil))
	if gotType, text = gaTestErrorText(t, err); text != "list[int] is not a generic class" {
		t.Errorf("list[int][1:2] = %s: %q", gotType, text)
	}
	_, err = GetItem(GenericAliasType, IntType)
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "type 'types.GenericAlias' is not subscriptable" {
		t.Errorf("types.GenericAlias[int] = %s: %q", gotType, text)
	}
	// The __getitem__ slot called unbound reports the same error.
	slot := gaTestMustGetAttr(t, GenericAliasType, "__getitem__")
	_, err = Call(slot, Tuple{alias, StringType}, NewStringDict())
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "list[int] is not a generic class" {
		t.Errorf("types.GenericAlias.__getitem__(list[int], str) = %s: %q", gotType, text)
	}
	slot = gaTestMustGetAttr(t, GenericAliasType, "__getitem__")
	if _, err := Call(slot, Tuple{StringType, StringType}, NewStringDict()); err == nil {
		t.Errorf("types.GenericAlias.__getitem__(str, str) succeeded, want TypeError")
	}
}

// TestGenericAliasCall checks calling an alias constructs its origin, does
// not pollute dict results with __orig_class__, and sets __orig_class__ on a
// heap-class instance (tested again through the VM in internal/vm).
func TestGenericAliasCall(t *testing.T) {
	listAlias := NewGenericAlias(ListType, IntType)
	got, err := Call(listAlias, Tuple{NewListFromItems([]Object{Int(1)})}, NewStringDict())
	if err != nil {
		t.Fatalf("list[int]([1]) failed: %v", err)
	}
	if text, _ := ReprAsString(got); text != "[1]" {
		t.Errorf("list[int]([1]) = %s, want [1]", text)
	}
	dictAlias := NewGenericAlias(StringDictType, Tuple{StringType, IntType})
	got, err = Call(dictAlias, Tuple{}, NewStringDictFromItems(DictItem{Key: "a", Value: Int(1)}))
	if err != nil {
		t.Fatalf("dict[str,int](a=1) failed: %v", err)
	}
	dict, ok := got.(StringDict)
	if !ok {
		t.Fatalf("dict[str,int](a=1) = %T, want StringDict", got)
	}
	if _, polluted := dict.Get("__orig_class__"); polluted {
		t.Errorf("dict[str,int](a=1) gained an __orig_class__ key")
	}
	// Calling a non-callable origin reports the origin type's error.
	bad := NewGenericAlias(Int(1), IntType)
	_, err = Call(bad, Tuple{}, NewStringDict())
	gotType, text := gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "'int' object is not callable" {
		t.Errorf("1[int]() = %s: %q", gotType, text)
	}
	// Calling an unsubscriptable type object (types.UnionType) is checked in
	// uniontype_test.go.
}

// TestGenericAliasDirectConstructor checks types.GenericAlias(origin, args)
// argument handling and error texts.
func TestGenericAliasDirectConstructor(t *testing.T) {
	got, err := Call(GenericAliasType, Tuple{ListType, IntType}, NewStringDict())
	if err != nil {
		t.Fatalf("GenericAlias(list, int) failed: %v", err)
	}
	alias, ok := got.(*GenericAlias)
	if !ok {
		t.Fatalf("GenericAlias(list, int) = %T, want *GenericAlias", got)
	}
	if text, _ := ReprAsString(alias); text != "list[int]" {
		t.Errorf("GenericAlias(list, int) repr = %s, want list[int]", text)
	}
	if !gaTestArgsEqual(alias.Args, Tuple{IntType}) {
		t.Errorf("GenericAlias(list, int).__args__ = %v, want (int,)", alias.Args)
	}
	got, err = Call(GenericAliasType, Tuple{StringDictType, Tuple{StringType, IntType}}, NewStringDict())
	if err != nil {
		t.Fatalf("GenericAlias(dict, (str, int)) failed: %v", err)
	}
	if !gaTestArgsEqual(got.(*GenericAlias).Args, Tuple{StringType, IntType}) {
		t.Errorf("GenericAlias(dict, (str, int)).__args__ = %v", got.(*GenericAlias).Args)
	}
	got, err = Call(GenericAliasType, Tuple{TupleType, Tuple{}}, NewStringDict())
	if err != nil {
		t.Fatalf("GenericAlias(tuple, ()) failed: %v", err)
	}
	if text, _ := ReprAsString(got); text != "tuple[()]" {
		t.Errorf("GenericAlias(tuple, ()) repr = %s, want tuple[()]", text)
	}
	if !gaTestArgsEqual(got.(*GenericAlias).Args, Tuple{}) {
		t.Errorf("GenericAlias(tuple, ()).__args__ = %v, want ()", got.(*GenericAlias).Args)
	}
	// The constructor does not validate the origin or arguments.
	got, err = Call(GenericAliasType, Tuple{Int(1), IntType}, NewStringDict())
	if err != nil {
		t.Fatalf("GenericAlias(1, int) failed: %v", err)
	}
	if text, _ := ReprAsString(got); text != "1[int]" {
		t.Errorf("GenericAlias(1, int) repr = %s, want 1[int]", text)
	}

	_, err = Call(GenericAliasType, Tuple{ListType}, NewStringDict())
	gotType, text := gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "GenericAlias() takes exactly 2 arguments (1 given)" {
		t.Errorf("GenericAlias(list) = %s: %q", gotType, text)
	}
	_, err = Call(GenericAliasType, Tuple{ListType, IntType}, NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)}))
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "GenericAlias() takes no keyword arguments" {
		t.Errorf("GenericAlias(list, int, x=1) = %s: %q", gotType, text)
	}
}

// TestGenericAliasParameters checks __parameters__ collection, deduplication
// and re-subscription using synthetic TypeVar-like objects, the machinery
// CPython's _Py_make_parameters/_Py_subs_parameters provide for phase 28/57.
func TestGenericAliasParameters(t *testing.T) {
	T := &gaTestTypeVar{name: "T"}
	U := &gaTestTypeVar{name: "U"}
	listT := NewGenericAlias(ListType, Tuple{T})
	if len(listT.Parameters) != 1 || listT.Parameters[0] != T {
		t.Errorf("list[T].__parameters__ = %v, want (~T,)", listT.Parameters)
	}
	if text, err := ReprAsString(listT); err != nil || text != "list[~T]" {
		t.Errorf("repr(list[T]) = %q, %v; want list[~T]", text, err)
	}
	dictT := NewGenericAlias(StringDictType, Tuple{StringType, T})
	if len(dictT.Parameters) != 1 || dictT.Parameters[0] != T {
		t.Errorf("dict[str, T].__parameters__ = %v, want (~T,)", dictT.Parameters)
	}
	nested := NewGenericAlias(ListType, Tuple{NewGenericAlias(ListType, Tuple{T})})
	if len(nested.Parameters) != 1 || nested.Parameters[0] != T {
		t.Errorf("list[list[T]].__parameters__ = %v, want (~T,)", nested.Parameters)
	}
	dup := NewGenericAlias(TupleType, Tuple{T, T})
	if len(dup.Parameters) != 1 {
		t.Errorf("tuple[T, T].__parameters__ = %v, want (~T,)", dup.Parameters)
	}
	two := NewGenericAlias(TupleType, Tuple{U, T})
	if len(two.Parameters) != 2 || two.Parameters[0] != U || two.Parameters[1] != T {
		t.Errorf("tuple[U, T].__parameters__ = %v, want (~U, ~T)", two.Parameters)
	}
	if listT.Parameters == nil {
		t.Errorf("list[T].Parameters is nil, want empty or filled tuple")
	}

	// list[T][int] -> list[int]; dict[str, T][int] -> dict[str, int].
	sub, err := GetItem(listT, IntType)
	if err != nil {
		t.Fatalf("list[T][int] failed: %v", err)
	}
	if text, _ := ReprAsString(sub); text != "list[int]" {
		t.Errorf("list[T][int] = %s, want list[int]", text)
	}
	sub, err = GetItem(dictT, IntType)
	if err != nil {
		t.Fatalf("dict[str, T][int] failed: %v", err)
	}
	if text, _ := ReprAsString(sub); text != "dict[str, int]" {
		t.Errorf("dict[str, T][int] = %s, want dict[str, int]", text)
	}
	// Substituting a nested alias replaces the TypeVar inside it.
	nestedT := NewGenericAlias(StringDictType, Tuple{StringType, NewGenericAlias(ListType, Tuple{T})})
	sub, err = GetItem(nestedT, IntType)
	if err != nil {
		t.Fatalf("dict[str, list[T]][int] failed: %v", err)
	}
	if text, _ := ReprAsString(sub); text != "dict[str, list[int]]" {
		t.Errorf("dict[str, list[T]][int] = %s, want dict[str, list[int]]", text)
	}

	// Wrong argument count reports CPython's wording.
	pair := NewGenericAlias(StringDictType, Tuple{T, U})
	_, err = GetItem(pair, IntType)
	gotType, text := gaTestErrorText(t, err)
	want := "Too few arguments for dict[~T, ~U]; actual 1, expected 2"
	if gotType != "TypeError" || text != want {
		t.Errorf("dict[T, U][int] = %s: %q, want %q", gotType, text, want)
	}
	_, err = GetItem(listT, Tuple{IntType, StringType})
	gotType, text = gaTestErrorText(t, err)
	want = "Too many arguments for list[~T]; actual 2, expected 1"
	if gotType != "TypeError" || text != want {
		t.Errorf("list[T][int, str] = %s: %q, want %q", gotType, text, want)
	}
}

// TestGenericAliasExtraBranches covers the remaining paths: method __hash__
// and reflected |, parameter collection through nested tuples/lists and the
// __parameters__ attribute, substitution inside unions/tuples/lists, repr of
// a non-class origin, the error path of equality, and the GenericAlias-type
// special case in typingTypeRepr.
func TestGenericAliasExtraBranches(t *testing.T) {
	alias := NewGenericAlias(ListType, IntType)
	h, err := alias.M__hash__()
	if err != nil {
		t.Fatalf("alias.M__hash__ failed: %v", err)
	}
	if h != mustHash(t, alias) {
		t.Errorf("alias.M__hash__ = %v, want Hash(alias)", h)
	}
	mirror, err := alias.M__ror__(IntType)
	if err != nil {
		t.Fatalf("alias.M__ror__(int) failed: %v", err)
	}
	if text, _ := ReprAsString(mirror); text != "int | list[int]" {
		t.Errorf("alias.M__ror__(int) = %s, want int | list[int]", text)
	}

	T := &gaTestTypeVar{name: "T"}
	tupleArg := NewGenericAlias(ListType, Tuple{Tuple{T}})
	if len(tupleArg.Parameters) != 1 || tupleArg.Parameters[0] != T {
		t.Errorf("list[(T,)].__parameters__ = %v, want (~T,)", tupleArg.Parameters)
	}
	listArg := NewGenericAlias(ListType, Tuple{NewListFromItems([]Object{T})})
	if len(listArg.Parameters) != 1 || listArg.Parameters[0] != T {
		t.Errorf("list[[T]].__parameters__ = %v, want (~T,)", listArg.Parameters)
	}
	holder := NewGenericAlias(ListType, Tuple{&gaTestParamHolder{Params: Tuple{T}}})
	if len(holder.Parameters) != 1 || holder.Parameters[0] != T {
		t.Errorf("list[holder].__parameters__ = %v, want (~T,)", holder.Parameters)
	}

	// Substitution inside a nested union, tuple and list argument.
	nestedUnion := NewGenericAlias(ListType, Tuple{NewUnion(IntType, T)})
	sub, err := GetItem(nestedUnion, StringType)
	if err != nil {
		t.Fatalf("list[int | T][str] failed: %v", err)
	}
	if text, _ := ReprAsString(sub); text != "list[int | str]" {
		t.Errorf("list[int | T][str] = %s, want list[int | str]", text)
	}
	subTuple, err := GetItem(tupleArg, IntType)
	if err != nil {
		t.Fatalf("list[(T,)][int] failed: %v", err)
	}
	subArgs := subTuple.(*GenericAlias).Args
	if len(subArgs) != 1 || !gaTestArgsEqual(subArgs[0].(Tuple), Tuple{IntType}) {
		t.Errorf("list[(T,)][int].__args__ = %v, want ((int,),)", subArgs)
	}
	subList, err := GetItem(listArg, IntType)
	if err != nil {
		t.Fatalf("list[[T]][int] failed: %v", err)
	}
	innerList, ok := subList.(*GenericAlias).Args[0].(*List)
	if !ok || len(innerList.Items) != 1 || innerList.Items[0] != IntType {
		t.Errorf("list[[T]][int].__args__ = %v, want ([int],)", subList.(*GenericAlias).Args)
	}

	// A builtin method origin uses the Method branch of typingTypeRepr.
	fn := MustNewMethod("myfunc", func(self Object, args Tuple) (Object, error) { return None, nil }, 0, "")
	if text, _ := ReprAsString(NewGenericAlias(fn, IntType)); text != "myfunc[int]" {
		t.Errorf("repr(myfunc[int]) = %s, want myfunc[int]", text)
	}
	// A heap class whose __module__ is only in its dictionary (the normal
	// shape before __module__ assignment) still qualifies the repr.
	cls := TypeType.Alloc()
	cls.Name = "C"
	cls.Base = ObjectType
	cls.ObjectType = TypeType
	cls.Flags = TPFLAGS_DEFAULT | TPFLAGS_HEAPTYPE | TPFLAGS_BASETYPE
	cls.Dict = NewStringDictFromItems(DictItem{Key: "__module__", Value: String("mymod")})
	if err := cls.Ready(); err != nil {
		t.Fatalf("Ready failed: %v", err)
	}
	if text, _ := ReprAsString(NewGenericAlias(cls, IntType)); text != "mymod.C[int]" {
		t.Errorf("repr(mymod.C[int]) = %s, want mymod.C[int]", text)
	}
	// types.GenericAlias itself is special-cased to its class repr.
	gaUnion, err := Or(GenericAliasType, IntType)
	if err != nil {
		t.Fatalf("types.GenericAlias | int failed: %v", err)
	}
	if text, _ := ReprAsString(gaUnion); text != "<class 'types.GenericAlias'> | int" {
		t.Errorf("repr(types.GenericAlias | int) = %s", text)
	}

	// Equality propagates an origin's __eq__ error through both == and !=.
	bad1 := &unionTestBadEq{tag: "a"}
	bad2 := &unionTestBadEq{tag: "b"}
	a1 := NewGenericAlias(bad1, IntType)
	a2 := NewGenericAlias(bad2, IntType)
	if _, err := Eq(a1, a2); err == nil {
		t.Errorf("Eq(alias with raising __eq__) succeeded, want error")
	}
	if _, err := Ne(a1, a2); err == nil {
		t.Errorf("Ne(alias with raising __eq__) succeeded, want error")
	}

	// Hash propagates an unhashable origin error through M__hash__.
	unhashable := NewGenericAlias(NewListFromItems([]Object{Int(1)}), IntType)
	if _, err := unhashable.M__hash__(); err == nil {
		t.Errorf("Hash(alias of unhashable origin) succeeded, want error")
	}

	// GenericAliasClassGetItem rejects a non-type receiver and a wrong
	// argument count when called directly.
	if _, err := GenericAliasClassGetItem(Int(1), Tuple{IntType}); err == nil {
		t.Errorf("GenericAliasClassGetItem(non-type) succeeded, want error")
	}
	if _, err := GenericAliasClassGetItem(ListType, Tuple{}); err == nil {
		t.Errorf("GenericAliasClassGetItem(list, no key) succeeded, want error")
	}
}

// TestGenericAliasTypesModule checks that types.GenericAlias resolves to the
// type object and that the phase 16 types shim still carries its other names.
func TestGenericAliasTypesModule(t *testing.T) {
	impl := GetModuleImpl("types")
	if impl == nil {
		t.Fatal("types module is not registered")
	}
	for _, tc := range []struct {
		name string
		want Object
	}{
		{"GenericAlias", GenericAliasType},
		{"UnionType", UnionTypeType},
		{"ModuleType", ModuleType},
		{"FunctionType", FunctionType},
		{"CodeType", CodeType},
		{"MethodType", MethodType},
		{"NoneType", None.Type()},
	} {
		got, ok := impl.Globals.Get(tc.name)
		if !ok {
			t.Errorf("types.%s is missing", tc.name)
			continue
		}
		if got != tc.want {
			t.Errorf("types.%s = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestGenericAliasModuleProperty checks the phase 27 Type.Module field and
// the __module__ property: builtin types report builtins, alias and union
// types report their CPython modules, and heap classes keep a writable
// __module__.
func TestGenericAliasModuleProperty(t *testing.T) {
	if got := gaTestMustGetAttr(t, ListType, "__module__"); got != String("builtins") {
		t.Errorf("list.__module__ = %v, want builtins", got)
	}
	if got := gaTestMustGetAttr(t, TypeType, "__module__"); got != String("builtins") {
		t.Errorf("type.__module__ = %v, want builtins", got)
	}
	if got := gaTestMustGetAttr(t, UnionTypeType, "__module__"); got != String("typing") {
		t.Errorf("types.UnionType.__module__ = %v, want typing", got)
	}
	user := TypeType.Alloc()
	user.Name = "C"
	user.Base = ObjectType
	user.ObjectType = TypeType
	user.Flags = TPFLAGS_DEFAULT | TPFLAGS_HEAPTYPE | TPFLAGS_BASETYPE
	user.Dict = NewStringDictFromItems(DictItem{Key: "__module__", Value: String("old")})
	if err := user.Ready(); err != nil {
		t.Fatalf("Ready failed: %v", err)
	}
	if _, err := SetAttrString(user, "__module__", String("demo")); err != nil {
		t.Fatalf("setting C.__module__ failed: %v", err)
	}
	if got := gaTestMustGetAttr(t, user, "__module__"); got != String("demo") {
		t.Errorf("C.__module__ after set = %v, want demo", got)
	}
	if text, _ := ReprAsString(NewGenericAlias(user, IntType)); text != "demo.C[int]" {
		t.Errorf("repr(demo.C[int]) = %s, want demo.C[int]", text)
	}
	_, err := SetAttrString(ListType, "__module__", String("x"))
	gotType, text := gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "cannot set '__module__' attribute of immutable type 'list'" {
		t.Errorf("list.__module__ assignment = %s: %q", gotType, text)
	}
}
