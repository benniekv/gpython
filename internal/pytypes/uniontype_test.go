// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 27's types.UnionType runtime object (PEP 604), whose CPython
// 3.15.2/3.15.3 type name is "Union" in module "typing": union construction via
// |, flattening and deduplication preserving order, order-independent equality
// and hashing, None normalization, repr, subscription, errors, the type
// object's __class_getitem__ and calling behavior, and the or/ror entry points.

package pytypes

import (
	"testing"
)

// unionTestBadEqType and unionTestBadEq give a union member whose __eq__
// raises, to check CPython's error propagation through union equality.
var unionTestBadEqType = NewType("UnionBadEq", "")

type unionTestBadEq struct {
	tag string
}

func (b *unionTestBadEq) Type() *Type { return unionTestBadEqType }

func (b *unionTestBadEq) M__repr__() (Object, error) {
	return String("BadEq(" + b.tag + ")"), nil
}

func (b *unionTestBadEq) M__eq__(other Object) (Object, error) {
	return nil, ExceptionNewf(ValueError, "eq boom")
}

// TestUnionTypeMetadata checks the type object name, module, doc and repr
// measured from CPython 3.15.2/3.15.3 (typing.Union), plus the type of a
// union instance and isinstance(union, types.UnionType) through IsSubtype.
func TestUnionTypeMetadata(t *testing.T) {
	if UnionTypeType.Name != "Union" {
		t.Errorf("UnionTypeType.Name = %q, want Union", UnionTypeType.Name)
	}
	if UnionTypeType.Module != "typing" {
		t.Errorf("UnionTypeType.Module = %q, want typing", UnionTypeType.Module)
	}
	if got := gaTestMustGetAttr(t, UnionTypeType, "__name__"); got != String("Union") {
		t.Errorf("types.UnionType.__name__ = %v, want Union", got)
	}
	if got := gaTestMustGetAttr(t, UnionTypeType, "__module__"); got != String("typing") {
		t.Errorf("types.UnionType.__module__ = %v, want typing", got)
	}
	if got := gaTestMustGetAttr(t, UnionTypeType, "__qualname__"); got != String("Union") {
		t.Errorf("types.UnionType.__qualname__ = %v, want Union", got)
	}
	if got := gaTestMustGetAttr(t, UnionTypeType, "__doc__"); got != String("Represent a union type\n\nE.g. for int | str") {
		t.Errorf("types.UnionType.__doc__ = %q", got)
	}
	if text, err := ReprAsString(UnionTypeType); err != nil || text != "<class 'typing.Union'>" {
		t.Errorf("repr(types.UnionType) = %q, %v; want <class 'typing.Union'>", text, err)
	}
	union := NewUnion(IntType, StringType)
	if got := gaTestMustGetAttr(t, union.Type(), "__name__"); got != String("Union") {
		t.Errorf("type(int | str).__name__ = %v, want Union", got)
	}
	if got := gaTestMustGetAttr(t, union.Type(), "__module__"); got != String("typing") {
		t.Errorf("type(int | str).__module__ = %v, want typing", got)
	}
	if !union.Type().IsSubtype(UnionTypeType) {
		t.Errorf("type(int | str) is not a subtype of types.UnionType")
	}
}

// NewUnion is a test helper building a checked union from the arguments.
func NewUnion(args ...Object) Object {
	obj, err := buildUnionChecked(args...)
	if err != nil {
		panic(err)
	}
	return obj
}

// TestUnionConstruction checks | construction for types, None, aliases and
// unions: flattening, deduplication preserving order, single-member collapse,
// order-independent equality and hash, and repr.
func TestUnionConstruction(t *testing.T) {
	u, err := Or(IntType, StringType)
	if err != nil {
		t.Fatalf("int | str failed: %v", err)
	}
	union, ok := u.(*UnionType)
	if !ok {
		t.Fatalf("int | str = %T, want *UnionType", u)
	}
	if len(union.Args) != 2 || union.Args[0] != IntType || union.Args[1] != StringType {
		t.Errorf("(int | str).__args__ = %v, want (int, str)", union.Args)
	}
	if got := gaTestMustGetAttr(t, union, "__args__"); !gaTestArgsEqual(got.(Tuple), Tuple{IntType, StringType}) {
		t.Errorf("(int | str).__args__ attr = %v", got)
	}
	if got := gaTestMustGetAttr(t, union, "__origin__"); got != Object(UnionTypeType) {
		t.Errorf("(int | str).__origin__ = %v, want types.UnionType", got)
	}
	if got := gaTestMustGetAttr(t, union, "__parameters__"); !gaTestArgsEqual(got.(Tuple), Tuple{}) {
		t.Errorf("(int | str).__parameters__ = %v, want ()", got)
	}
	if got := gaTestMustGetAttr(t, union, "__name__"); got != String("Union") {
		t.Errorf("(int | str).__name__ = %v, want Union", got)
	}
	if got := gaTestMustGetAttr(t, union, "__qualname__"); got != String("Union") {
		t.Errorf("(int | str).__qualname__ = %v, want Union", got)
	}
	if got := gaTestMustGetAttr(t, union, "__module__"); got != String("typing") {
		t.Errorf("(int | str).__module__ = %v, want typing", got)
	}
	if text, _ := ReprAsString(union); text != "int | str" {
		t.Errorf("repr(int | str) = %q, want int | str", text)
	}
	if text, _ := StrAsString(union); text != "int | str" {
		t.Errorf("str(int | str) = %q", text)
	}

	// int | int collapses to int itself.
	same, err := Or(IntType, IntType)
	if err != nil {
		t.Fatalf("int | int failed: %v", err)
	}
	if same != Object(IntType) {
		t.Errorf("int | int = %v (%T), want int itself", same, same)
	}

	// Flattening and deduplication preserve first-seen order.
	intOrStr, err := Or(IntType, StringType)
	if err != nil {
		t.Fatalf("int | str failed: %v", err)
	}
	flat, err := Or(intOrStr, FloatType)
	if err != nil {
		t.Fatalf("(int | str) | float failed: %v", err)
	}
	if got := flat.(*UnionType).Args; len(got) != 3 || got[0] != IntType || got[1] != StringType || got[2] != FloatType {
		t.Errorf("(int | str) | float args = %v", got)
	}
	dedup, err := Or(intOrStr, IntType)
	if err != nil {
		t.Fatalf("(int | str) | int failed: %v", err)
	}
	if got := dedup.(*UnionType).Args; len(got) != 2 || got[0] != IntType || got[1] != StringType {
		t.Errorf("(int | str) | int args = %v, want (int, str)", got)
	}

	// None becomes NoneType and reprs as None.
	withNone, err := Or(IntType, None)
	if err != nil {
		t.Fatalf("int | None failed: %v", err)
	}
	if text, _ := ReprAsString(withNone); text != "int | None" {
		t.Errorf("repr(int | None) = %q", text)
	}
	if got := withNone.(*UnionType).Args; len(got) != 2 || got[0] != IntType || got[1] != Object(NoneTypeType) {
		t.Errorf("int | None args = %v, want (int, NoneType)", got)
	}
	rightNone, err := Or(None, IntType)
	if err != nil {
		t.Fatalf("None | int failed: %v", err)
	}
	if text, _ := ReprAsString(rightNone); text != "None | int" {
		t.Errorf("repr(None | int) = %q, want None | int", text)
	}
	if got := rightNone.(*UnionType).Args; len(got) != 2 || got[0] != Object(NoneTypeType) || got[1] != IntType {
		t.Errorf("None | int args = %v, want (NoneType, int)", got)
	}

	// Order-insensitive equality and hashing; repr keeps source order.
	ab, err := Or(IntType, StringType)
	if err != nil {
		t.Fatalf("int | str failed: %v", err)
	}
	ba, err := Or(StringType, IntType)
	if err != nil {
		t.Fatalf("str | int failed: %v", err)
	}
	if !boolEq(t, ab, ba) {
		t.Errorf("int | str == str | int = false, want true")
	}
	if boolNe(t, ab, ba) {
		t.Errorf("int | str != str | int = true, want false")
	}
	if !boolEq(t, ab, ab) {
		t.Errorf("union == itself = false")
	}
	if boolEq(t, ab, IntType) {
		t.Errorf("union == int = true, want false")
	}
	h1, err := Hash(ab)
	if err != nil {
		t.Fatalf("Hash(int | str) failed: %v", err)
	}
	h2, err := Hash(ba)
	if err != nil {
		t.Fatalf("Hash(str | int) failed: %v", err)
	}
	if h1 != h2 {
		t.Errorf("hash(int | str) = %v, hash(str | int) = %v; want equal", h1, h2)
	}
	if text, _ := ReprAsString(ba); text != "str | int" {
		t.Errorf("repr(str | int) = %q, want str | int", text)
	}

	// Aliases participate in unions.
	alias := NewGenericAlias(ListType, StringType)
	unionAlias, err := Or(IntType, alias)
	if err != nil {
		t.Fatalf("int | list[str] failed: %v", err)
	}
	if text, _ := ReprAsString(unionAlias); text != "int | list[str]" {
		t.Errorf("repr(int | list[str]) = %q", text)
	}
	aliasFirst, err := Or(alias, IntType)
	if err != nil {
		t.Fatalf("list[str] | int failed: %v", err)
	}
	if text, _ := ReprAsString(aliasFirst); text != "list[str] | int" {
		t.Errorf("repr(list[str] | int) = %q", text)
	}
	// The types.UnionType type object itself is a type and unions like any
	// other type, repr using its class shape measured from CPython 3.15.
	typeUnion, err := Or(UnionTypeType, IntType)
	if err != nil {
		t.Fatalf("types.UnionType | int failed: %v", err)
	}
	if text, _ := ReprAsString(typeUnion); text != "<class 'typing.Union'> | int" {
		t.Errorf("repr(types.UnionType | int) = %q", text)
	}
}

// TestUnionErrors checks TypeError texts for invalid | operands and for the
// empty-union and call errors measured from CPython 3.15.2/3.15.3.
func TestUnionErrors(t *testing.T) {
	_, err := Or(IntType, String("x"))
	gotType, text := gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "unsupported operand type(s) for |: 'type' and 'str'" {
		t.Errorf("int | 'x' = %s: %q", gotType, text)
	}
	_, err = Or(String("x"), IntType)
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "unsupported operand type(s) for |: 'str' and 'type'" {
		t.Errorf("'x' | int = %s: %q", gotType, text)
	}
	alias := NewGenericAlias(ListType, IntType)
	_, err = Or(alias, String("x"))
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "unsupported operand type(s) for |: 'types.GenericAlias' and 'str'" {
		t.Errorf("list[int] | 'x' = %s: %q", gotType, text)
	}
	_, err = Or(IntType, Int(1))
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "unsupported operand type(s) for |: 'type' and 'int'" {
		t.Errorf("int | 1 = %s: %q", gotType, text)
	}
	_, err = Or(None, None)
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "unsupported operand type(s) for |: 'NoneType' and 'NoneType'" {
		t.Errorf("None | None = %s: %q", gotType, text)
	}
	_, err = buildUnionChecked()
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "Cannot take a Union of no types." {
		t.Errorf("empty union = %s: %q", gotType, text)
	}
	// A string member in the checked builder needs typing.ForwardRef, which
	// is phase 57; gpython reports a documented TypeError instead.
	_, err = buildUnionChecked(IntType, String("x"))
	gotType, _ = gaTestErrorText(t, err)
	if gotType != "TypeError" {
		t.Errorf("checked union with string = %s, want TypeError", gotType)
	}
}

// TestUnionMethodsAndAttributes checks the union instance's attribute lookup,
// __or__/__ror__ methods, subscription refusal and call error.
func TestUnionMethodsAndAttributes(t *testing.T) {
	union := NewUnion(IntType, StringType)
	// __or__ and __ror__ accepted both as methods and attributes.
	orMethod, err := Call(gaTestMustGetAttr(t, union, "__or__"), Tuple{ListType}, NewStringDict())
	if err != nil {
		t.Fatalf("(int | str).__or__(list) failed: %v", err)
	}
	if text, _ := ReprAsString(orMethod); text != "int | str | list" {
		t.Errorf("union.__or__(list) = %s", text)
	}
	rorMethod, err := Call(gaTestMustGetAttr(t, union, "__ror__"), Tuple{ListType}, NewStringDict())
	if err != nil {
		t.Fatalf("(int | str).__ror__(list) failed: %v", err)
	}
	if text, _ := ReprAsString(rorMethod); text != "list | int | str" {
		t.Errorf("union.__ror__(list) = %s", text)
	}
	// A union accepts int 1 in the checked builder, matching CPython 3.15's
	// typing._type_check path.
	withInt, err := Call(gaTestMustGetAttr(t, union, "__or__"), Tuple{Int(1)}, NewStringDict())
	if err != nil {
		t.Fatalf("(int | str).__or__(1) failed: %v", err)
	}
	if text, _ := ReprAsString(withInt); text != "int | str | 1" {
		t.Errorf("union.__or__(1) = %s, want int | str | 1", text)
	}
	// A union member that is not a type is accepted by the checked builder,
	// as CPython does for the non-string object.

	// Subscription requires parameters.
	_, err = GetItem(union, IntType)
	gotType, text := gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "int | str is not a generic class" {
		t.Errorf("(int | str)[int] = %s: %q", gotType, text)
	}
	_, err = Call(gaTestMustGetAttr(t, union, "__getitem__"), Tuple{IntType}, NewStringDict())
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "int | str is not a generic class" {
		t.Errorf("(int | str).__getitem__(int) = %s: %q", gotType, text)
	}
	_, err = GetAttrString(union, "nope")
	gotType, text = gaTestErrorText(t, err)
	if gotType != "AttributeError" || text != "'typing.Union' object has no attribute 'nope'" {
		t.Errorf("(int | str).nope = %s: %q", gotType, text)
	}
	_, err = Call(union, Tuple{}, NewStringDict())
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "'typing.Union' object is not callable" {
		t.Errorf("(int | str)() = %s: %q", gotType, text)
	}
	if got := gaTestMustGetAttr(t, union, "__class__"); got != Object(UnionTypeType) {
		t.Errorf("(int | str).__class__ = %v, want types.UnionType", got)
	}
	// __mro_entries__ refuses subclassing a union with CPython's text.
	_, err = Call(gaTestMustGetAttr(t, union, "__mro_entries__"), Tuple{ObjectType}, NewStringDict())
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "Cannot subclass int | str" {
		t.Errorf("union.__mro_entries__ = %s: %q", gotType, text)
	}
	// M__hash__ returns the same value as py.Hash on the union.
	h, err := union.(*UnionType).M__hash__()
	if err != nil {
		t.Fatalf("union.M__hash__ failed: %v", err)
	}
	if h != mustHash(t, union) {
		t.Errorf("union.M__hash__ = %v, want Hash(union)", h)
	}
	// A union with an unhashable member reports the error from M__hash__,
	// and M__ne__ returns NotImplemented for a non-union operand.
	withList := NewUnion(IntType, NewListFromItems([]Object{Int(1)}))
	if _, err := withList.(*UnionType).M__hash__(); err == nil {
		t.Errorf("union with unhashable member hashed without error")
	}
	if got, err := union.(*UnionType).M__ne__(IntType); err != nil || got != NotImplemented {
		t.Errorf("union.M__ne__(int) = %v, %v; want NotImplemented", got, err)
	}
	if boolNe(t, union, NewUnion(IntType, StringType, FloatType)) == false {
		t.Errorf("(int | str) != (int | str | float) = false, want true")
	}
}

// TestUnionTypeClassObject checks types.UnionType itself: calling it raises
// CPython 3.15's disallow-instantiation error, and __class_getitem__ builds
// unions from tuple or single keys.
func TestUnionTypeClassObject(t *testing.T) {
	_, err := Call(UnionTypeType, Tuple{}, NewStringDict())
	gotType, text := gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "cannot create 'typing.Union' instances" {
		t.Errorf("types.UnionType() = %s: %q", gotType, text)
	}
	_, err = Call(UnionTypeType, Tuple{IntType, StringType}, NewStringDict())
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "cannot create 'typing.Union' instances" {
		t.Errorf("types.UnionType(int, str) = %s: %q", gotType, text)
	}

	got, err := GetItem(UnionTypeType, IntType)
	if err != nil {
		t.Fatalf("types.UnionType[int] failed: %v", err)
	}
	if got != Object(IntType) {
		t.Errorf("types.UnionType[int] = %v, want int itself", got)
	}
	got, err = GetItem(UnionTypeType, Tuple{IntType, StringType})
	if err != nil {
		t.Fatalf("types.UnionType[int, str] failed: %v", err)
	}
	union, ok := got.(*UnionType)
	if !ok {
		t.Fatalf("types.UnionType[int, str] = %T, want *UnionType", got)
	}
	if text, _ := ReprAsString(union); text != "int | str" {
		t.Errorf("types.UnionType[int, str] = %s, want int | str", text)
	}
	got, err = GetItem(UnionTypeType, Tuple{IntType, IntType})
	if err != nil || got != Object(IntType) {
		t.Errorf("types.UnionType[int, int] = %v, %v; want int", got, err)
	}
	got, err = GetItem(UnionTypeType, Tuple{StringType, IntType})
	if err != nil {
		t.Fatalf("types.UnionType[str, int] failed: %v", err)
	}
	if text, _ := ReprAsString(got); text != "str | int" {
		t.Errorf("types.UnionType[str, int] = %s, want str | int", text)
	}
	got, err = GetItem(UnionTypeType, Tuple{IntType, None})
	if err != nil {
		t.Fatalf("types.UnionType[int, None] failed: %v", err)
	}
	if text, _ := ReprAsString(got); text != "int | None" {
		t.Errorf("types.UnionType[int, None] = %s, want int | None", text)
	}
	got, err = GetItem(UnionTypeType, Tuple{IntType, StringType, IntType})
	if err != nil {
		t.Fatalf("types.UnionType[int, str, int] failed: %v", err)
	}
	if !gaTestArgsEqual(got.(*UnionType).Args, Tuple{IntType, StringType}) {
		t.Errorf("types.UnionType[int, str, int].__args__ = %v", got.(*UnionType).Args)
	}
	alias := NewGenericAlias(ListType, IntType)
	got, err = GetItem(UnionTypeType, Tuple{alias, IntType})
	if err != nil {
		t.Fatalf("types.UnionType[list[int], int] failed: %v", err)
	}
	if text, _ := ReprAsString(got); text != "list[int] | int" {
		t.Errorf("types.UnionType[list[int], int] = %s", text)
	}
	got, err = GetItem(UnionTypeType, alias)
	if err != nil {
		t.Fatalf("types.UnionType[list[int]] failed: %v", err)
	}
	if got != Object(alias) {
		t.Errorf("types.UnionType[list[int]] = %v, want the alias itself", got)
	}
	_, err = GetItem(UnionTypeType, Tuple{})
	gotType, text = gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "Cannot take a Union of no types." {
		t.Errorf("types.UnionType[()] = %s: %q", gotType, text)
	}
}

// TestUnionExplicitTypeOr checks type.__or__/type.__ror__ when called
// unbound through the type class (two arguments), and that the descriptor
// rejects a non-type first operand with CPython 3.15's wording.
func TestUnionExplicitTypeOr(t *testing.T) {
	orAttr := gaTestMustGetAttr(t, TypeType, "__or__")
	got, err := Call(orAttr, Tuple{IntType, StringType}, NewStringDict())
	if err != nil {
		t.Fatalf("type.__or__(int, str) failed: %v", err)
	}
	if text, _ := ReprAsString(got); text != "int | str" {
		t.Errorf("type.__or__(int, str) = %s", text)
	}
	rorAttr := gaTestMustGetAttr(t, TypeType, "__ror__")
	got, err = Call(rorAttr, Tuple{StringType, IntType}, NewStringDict())
	if err != nil {
		t.Fatalf("type.__ror__(str, int) failed: %v", err)
	}
	if text, _ := ReprAsString(got); text != "int | str" {
		t.Errorf("type.__ror__(str, int) = %s, want int | str", text)
	}
	got, err = Call(rorAttr, Tuple{IntType, None}, NewStringDict())
	if err != nil {
		t.Fatalf("type.__ror__(int, None) failed: %v", err)
	}
	if text, _ := ReprAsString(got); text != "None | int" {
		t.Errorf("type.__ror__(int, None) = %s, want None | int", text)
	}
	got, err = Call(orAttr, Tuple{IntType, String("x")}, NewStringDict())
	if err != nil || got != NotImplemented {
		t.Errorf("type.__or__(int, 'x') = %v, %v; want NotImplemented", got, err)
	}
	union := NewUnion(IntType, StringType)
	_, err = Call(orAttr, Tuple{union, FloatType}, NewStringDict())
	gotType, text := gaTestErrorText(t, err)
	if gotType != "TypeError" || text != "descriptor '__or__' requires a 'type' object but received a 'typing.Union'" {
		t.Errorf("type.__or__(int | str, float) = %s: %q", gotType, text)
	}
}

// TestUnionEqualityErrorPropagation checks that a user member's __eq__ error
// propagates out of union equality, matching CPython 3.15's unions_equal.
func TestUnionEqualityErrorPropagation(t *testing.T) {
	bad1 := &unionTestBadEq{tag: "a"}
	bad2 := &unionTestBadEq{tag: "b"}
	u1 := NewUnion(IntType, bad1)
	u2 := NewUnion(IntType, bad2)
	_, err := Eq(u1, u2)
	exc, ok := err.(*Exception)
	if !ok || exc.Base != ValueError {
		t.Fatalf("Eq(union with raising __eq__) error = %v (%T), want ValueError", err, err)
	}
	text := ""
	if args, ok := exc.Args.(Tuple); ok && len(args) > 0 {
		if s, ok := args[0].(String); ok {
			text = string(s)
		}
	}
	if text != "eq boom" {
		t.Errorf("union equality error text = %q, want eq boom", text)
	}
}

// TestUnionParameters checks the synthetic TypeVar parameter path on unions
// (the machinery phase 28/57 will use for typing.Union[T, ...]).
func TestUnionParameters(t *testing.T) {
	T := &gaTestTypeVar{name: "T"}
	U := &gaTestTypeVar{name: "U"}
	unionObj := NewUnion(IntType, T)
	union, ok := unionObj.(*UnionType)
	if !ok {
		t.Fatalf("NewUnion(int, T) = %T", unionObj)
	}
	if len(union.Parameters) != 1 || union.Parameters[0] != T {
		t.Errorf("(int | T).__parameters__ = %v, want (~T,)", union.Parameters)
	}
	if text, _ := ReprAsString(union); text != "int | ~T" {
		t.Errorf("repr(int | T) = %s, want int | ~T", text)
	}
	got, err := GetItem(union, StringType)
	if err != nil {
		t.Fatalf("(int | T)[str] failed: %v", err)
	}
	if text, _ := ReprAsString(got); text != "int | str" {
		t.Errorf("(int | T)[str] = %s, want int | str", text)
	}
	dup, err := buildUnionChecked(T, T)
	if err != nil {
		t.Fatalf("build union T|T failed: %v", err)
	}
	if dup != Object(T) {
		t.Errorf("T | T = %v, want T itself", dup)
	}
	pair := NewUnion(T, U)
	pairUnion := pair.(*UnionType)
	if len(pairUnion.Parameters) != 2 || pairUnion.Parameters[0] != T || pairUnion.Parameters[1] != U {
		t.Errorf("(T | U).__parameters__ = %v, want (~T, ~U)", pairUnion.Parameters)
	}
	_, err = GetItem(pairUnion, IntType)
	gotType, text := gaTestErrorText(t, err)
	want := "Too few arguments for ~T | ~U; actual 1, expected 2"
	if gotType != "TypeError" || text != want {
		t.Errorf("(T | U)[int] = %s: %q, want %q", gotType, text, want)
	}
}
