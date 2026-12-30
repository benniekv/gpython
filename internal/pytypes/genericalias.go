// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Generic aliases (PEP 585) — types.GenericAlias.
//
// A GenericAlias pairs an origin (normally a type) with the arguments of a
// subscription, so list[int] is a GenericAlias with origin list and args
// (int,). CPython 3.15.2 and 3.15.3 agree on the surface implemented here:
//
//	type(list[int]).__name__ == 'GenericAlias'
//	type(list[int]).__module__ == 'types'
//	repr(list[int]) == 'list[int]'
//	list[int].__origin__ is list
//	list[int].__args__ == (int,)
//	list[int].__parameters__ == ()
//	list[int]([1]) == [1]
//	types.GenericAlias(list, int) == list[int]
//	isinstance([], list[int]) raises TypeError
//
// Two CPython behaviours that differ from older PEP 585 descriptions were
// measured and followed: plain user classes are not subscriptable
// (type.__class_getitem__ does not exist and C[int] raises TypeError), and an
// alias with no type parameters is not re-subscriptable (list[int][str] raises
// TypeError "list[int] is not a generic class"). Attribute lookup forwards to
// the origin except for the attribute names CPython's ga_getattro keeps on the
// alias itself.
package pytypes

import (
	"reflect"
)

// GenericAliasType is types.GenericAlias. Its instances are PEP 585
// parameterisations such as list[int] and dict[str, int].
var GenericAliasType = NewTypeInModule("GenericAlias", "types",
	"Represent a PEP 585 generic type\n\nFor example, for t = list[int], t.__origin__ is list and t.__args__\nis (int,).")

// GenericAlias is the runtime value of list[int], dict[str, int] and similar
// PEP 585 subscriptions.
type GenericAlias struct {
	// Origin is the object that was subscripted (list, a user class, another
	// alias when constructed directly, or any object through GenericAlias()).
	Origin Object
	// Args holds the subscription arguments. A non-tuple subscription key
	// becomes a one-element tuple; a tuple key is stored as-is, so tuple[()]
	// has an empty Args and list[(int,)] has Args (int,).
	Args Tuple
	// Parameters holds the type variables appearing in Args, in first-seen
	// order without duplicates. It is computed at construction.
	Parameters Tuple
	// Unpacked is true for the starred generic alias CPython creates for a
	// PEP 696 TypeVarTuple default such as *tuple[int, ...]; its repr is
	// prefixed with '*' and __unpacked__ reports true.
	Unpacked bool
}

// init installs GenericAliasType's constructor and attributes. Module is set
// at package-variable initialisation through NewTypeInModule so Ready sees it.
func init() {
	GenericAliasType.New = genericAliasNew
	// CPython 3.15's types.GenericAlias has Py_TPFLAGS_BASETYPE, so
	// `class Sub(types.GenericAlias): ...` is legal.
	GenericAliasType.Flags |= TPFLAGS_BASETYPE
	GenericAliasType.Dict.Set("__getitem__",
		MustNewMethod("__getitem__", genericAliasSlotGetItem, 0, ""))

	// PEP 585 gives the builtin generic containers a __class_getitem__
	// classmethod. Type itself has no attribute (type[int] is special-cased in
	// typeGetItem); int, str and plain user classes stay unsubscriptable, as
	// measured on CPython 3.15.2 and 3.15.3.
	for _, t := range []*Type{ListType, TupleType, StringDictType, SetType, FrozenSetType} {
		t.Dict.Set("__class_getitem__",
			MustNewMethod("__class_getitem__", GenericAliasClassGetItem, METH_CLASS,
				"Create a generic alias from this class."))
	}
}

// genericAliasNew implements types.GenericAlias(origin, args).
//
// It accepts exactly two positional arguments, with no keywords, and does not
// validate the origin (CPython 3.15 constructs GenericAlias(1, int) as 1[int]).
func genericAliasNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "GenericAlias() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, ExceptionNewf(TypeError, "GenericAlias() takes exactly 2 arguments (%d given)", len(args))
	}
	return NewGenericAlias(args[0], args[1]), nil
}

// NewGenericAlias builds a GenericAlias with CPython's setup_ga argument rule:
// a tuple args value is the argument tuple itself, any other value becomes a
// one-element tuple. It is the Go entry point behind list[int], the
// types.GenericAlias constructor and type[int].
func NewGenericAlias(origin Object, args Object) *GenericAlias {
	argTuple, ok := args.(Tuple)
	if !ok {
		argTuple = Tuple{args}
	}
	params, err := makeTypeParameters(argTuple)
	if err != nil {
		// Parameter collection only fails when a user object's __parameters__
		// or __typing_subst__ lookup raises a non-AttributeError. Construction
		// has no error return in CPython's Py_GenericAlias; leave Parameters
		// empty and let a later subscription or attribute read raise again.
		params = Tuple{}
	}
	return &GenericAlias{
		Origin:     origin,
		Args:       argTuple,
		Parameters: params,
	}
}

// GenericAliasClassGetItem implements the __class_getitem__ method registered
// on list, tuple, dict, set and frozenset (and types.UnionType uses its own).
// self is the class that was subscripted; args is the one subscription key.
func GenericAliasClassGetItem(self Object, args Tuple) (Object, error) {
	ty, ok := self.(*Type)
	if !ok {
		return nil, ExceptionNewf(TypeError, "descriptor '__class_getitem__' requires a 'type' object but received a '%s' object", self.Type().Name)
	}
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "__class_getitem__() takes exactly one argument (%d given)", len(args))
	}
	return NewGenericAlias(ty, args[0]), nil
}

// Type of this object
func (a *GenericAlias) Type() *Type {
	return GenericAliasType
}

// M__repr__ returns CPython 3.15's typing-style representation, such as
// list[int], dict[str, int], tuple[int, ...] or tuple[()].
func (a *GenericAlias) M__repr__() (Object, error) {
	origin, err := typingTypeRepr(a.Origin)
	if err != nil {
		return nil, err
	}
	text := origin + "["
	for i, arg := range a.Args {
		if i > 0 {
			text += ", "
		}
		argText, err := typingTypeRepr(arg)
		if err != nil {
			return nil, err
		}
		text += argText
	}
	if len(a.Args) == 0 {
		// tuple[()] has an empty args tuple, and CPython prints "()".
		text += "()"
	}
	text += "]"
	if a.Unpacked {
		text = "*" + text
	}
	return String(text), nil
}

// M__str__ returns the same text as repr, as CPython's generic alias does.
func (a *GenericAlias) M__str__() (Object, error) {
	return a.M__repr__()
}

// M__eq__ compares two aliases by origin and arguments using Python ==, which
// can call a user class's __eq__ and propagate its errors like CPython's
// ga_richcompare.
func (a *GenericAlias) M__eq__(other Object) (Object, error) {
	b, ok := other.(*GenericAlias)
	if !ok {
		return NotImplemented, nil
	}
	eq, err := pyEqual(a.Origin, b.Origin)
	if err != nil {
		return nil, err
	}
	if !eq {
		return False, nil
	}
	argsEq, err := pyEqual(a.Args, b.Args)
	if err != nil {
		return nil, err
	}
	return NewBool(argsEq), nil
}

// M__ne__ is the negation of M__eq__ for two aliases; a non-alias is
// NotImplemented so Python's fallback yields False/True.
func (a *GenericAlias) M__ne__(other Object) (Object, error) {
	if _, ok := other.(*GenericAlias); !ok {
		return NotImplemented, nil
	}
	eq, err := a.M__eq__(other)
	if err != nil {
		return nil, err
	}
	if eq == True {
		return False, nil
	}
	return True, nil
}

// M__hash__ hashes the origin and the args tuple and XORs them, matching
// CPython's ga_hash contract (equal aliases hash equal).
func (a *GenericAlias) M__hash__() (Object, error) {
	h0, err := hashObject(a.Origin)
	if err != nil {
		return nil, err
	}
	h1, err := hashObject(a.Args)
	if err != nil {
		return nil, err
	}
	return Int(h0 ^ h1), nil
}

// M__call__ constructs an origin instance with the alias's arguments and,
// when the result accepts attributes, records the alias in __orig_class__.
func (a *GenericAlias) M__call__(args Tuple, kwargs StringDict) (Object, error) {
	obj, err := Call(a.Origin, args, kwargs)
	if err != nil {
		return nil, err
	}
	// CPython sets __orig_class__ on the new instance when it supports
	// attributes, ignoring AttributeError/TypeError from builtin results.
	// In gpython a heap-class instance is a *Type whose Type() is the class
	// (not TypeType), and only those have a real instance __dict__.
	// Builtin containers either reject attributes or, for dict, expose the
	// mapping through IGetDict; writing there would mutate the dict, so it is
	// skipped (deviation recorded in IMPLEMENTATION_PLAN.md phase 27).
	if obj != nil {
		if inst, isType := obj.(*Type); isType && inst.Type() != TypeType {
			if _, err := SetAttrString(obj, "__orig_class__", a); err != nil && !IsException(AttributeError, err) && !IsException(TypeError, err) {
				return nil, err
			}
		}
	}
	return obj, nil
}

// M__getitem__ refuses subscription when the alias has no type parameters and
// otherwise substitutes them. CPython 3.15's message for the common case is
// "<repr> is not a generic class" (measured: list[int][str] and
// (int | str)[int]).
func (a *GenericAlias) M__getitem__(key Object) (Object, error) {
	if len(a.Parameters) == 0 {
		text, err := ReprAsString(a)
		if err != nil {
			return nil, err
		}
		return nil, ExceptionNewf(TypeError, "%s is not a generic class", text)
	}
	newargs, err := substituteParameters(a, a.Args, a.Parameters, key)
	if err != nil {
		return nil, err
	}
	return NewGenericAlias(a.Origin, newargs), nil
}

// genericAliasSlotGetItem implements types.GenericAlias.__getitem__(alias, key)
// when called unbound through the type. A bound call on an alias instance is
// intercepted by M__getattribute__ and forwarded to the origin's __getitem__,
// matching CPython, so this is reached only as GenericAlias.__getitem__.
func genericAliasSlotGetItem(self Object, args Tuple) (Object, error) {
	alias, rest, err := genericAliasReceiver("__getitem__", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, ExceptionNewf(TypeError, "descriptor '__getitem__' for 'types.GenericAlias' objects needs an argument")
	}
	return alias.M__getitem__(rest[0])
}

// genericAliasReceiver resolves the receiver of a GenericAlias member,
// accepting either a bound alias or an alias first argument through the type.
func genericAliasReceiver(name string, self Object, args Tuple) (*GenericAlias, Tuple, error) {
	if a, ok := self.(*GenericAlias); ok {
		return a, args, nil
	}
	if len(args) == 0 {
		return nil, nil, ExceptionNewf(TypeError, "unbound method types.GenericAlias.%s() needs an argument", name)
	}
	if a, ok := args[0].(*GenericAlias); ok {
		return a, args[1:], nil
	}
	return nil, nil, ExceptionNewf(TypeError, "descriptor '%s' for 'types.GenericAlias' objects doesn't apply to a '%s' object", name, args[0].Type().Name)
}

// attribute names CPython's ga_getattro keeps on the alias itself rather than
// forwarding to the origin (attr_exceptions in Objects/genericaliasobject.c).
func isGenericAliasOwnAttr(name string) bool {
	switch name {
	case "__class__", "__origin__", "__args__", "__unpacked__",
		"__parameters__", "__typing_unpacked_tuple_args__",
		"__mro_entries__", "__reduce_ex__", "__reduce__":
		return true
	}
	return false
}

// attribute names ga_getattro blocks from ever reaching the origin
// (attr_blocked in Objects/genericaliasobject.c).
func isGenericAliasBlockedAttr(name string) bool {
	switch name {
	case "__bases__", "__copy__", "__deepcopy__":
		return true
	}
	return false
}

// M__getattribute__ implements CPython 3.15's GenericAlias attribute lookup:
// its own attributes win for attr_exceptions, blocked attributes never reach
// the origin, and every other attribute is looked up on the origin. This is
// what makes list[int].append resolve to list.append and list[int].__doc__ to
// list.__doc__.
func (a *GenericAlias) M__getattribute__(name string) (Object, error) {
	if isGenericAliasBlockedAttr(name) {
		return nil, ExceptionNewf(AttributeError, "'types.GenericAlias' object has no attribute '%s'", name)
	}
	if isGenericAliasOwnAttr(name) {
		switch name {
		case "__class__":
			return GenericAliasType, nil
		case "__origin__":
			return a.Origin, nil
		case "__args__":
			return a.Args, nil
		case "__parameters__":
			return a.Parameters, nil
		case "__unpacked__":
			return NewBool(a.Unpacked), nil
		case "__typing_unpacked_tuple_args__":
			return None, nil
		case "__mro_entries__":
			m := MustNewMethod("__mro_entries__", func(self Object, args Tuple) (Object, error) {
				return Tuple{a.Origin}, nil
			}, 0, "")
			return NewBoundMethod(a, m), nil
		}
	}
	res, err := GetAttrString(a.Origin, name)
	if err != nil {
		if IsException(AttributeError, err) {
			if ot, ok := a.Origin.(*Type); ok {
				// CPython reports the origin class's own name here, e.g.
				// "type object 'list' has no attribute 'nope'".
				return nil, ExceptionNewf(AttributeError, "type object '%s' has no attribute '%s'", ot.Name, name)
			}
			return nil, ExceptionNewf(AttributeError, "'%s' object has no attribute '%s'", a.Origin.Type().Name, name)
		}
		return nil, err
	}
	return res, nil
}

// M__or__ implements PEP 604's | for aliases. It mirrors CPython's unchecked
// _Py_union_type_or: only a type, None, another alias or a union is unionable;
// anything else returns NotImplemented so the reflected operand or Python's
// TypeError applies.
func (a *GenericAlias) M__or__(other Object) (Object, error) {
	return unionTypeOr(a, other)
}

// M__ror__ implements the reflected | for aliases.
func (a *GenericAlias) M__ror__(other Object) (Object, error) {
	return unionTypeRor(a, other)
}

// makeTypeParameters implements CPython's _Py_make_parameters: collect the
// type variables in args in first-seen order without duplicates. Type objects
// are skipped (a bare class has no __parameters__ of its own); objects with
// __typing_subst__ are parameters; aliases, unions, tuples, lists and objects
// with a __parameters__ tuple contribute their parameters recursively.
func makeTypeParameters(args Tuple) (Tuple, error) {
	var params []Object
	add := func(p Object) {
		for _, existing := range params {
			if sameObject(existing, p) {
				return
			}
		}
		params = append(params, p)
	}
	if err := collectTypeParameters(args, add); err != nil {
		return nil, err
	}
	if params == nil {
		return Tuple{}, nil
	}
	return Tuple(params), nil
}

// collectTypeParameters walks items adding every type parameter to add. It is
// the recursive half of makeTypeParameters, split out so the closure does not
// need a self-reference.
func collectTypeParameters(items Tuple, add func(Object)) error {
	for _, item := range items {
		if _, isType := item.(*Type); isType {
			continue
		}
		if isTypeParameterObject(item) {
			add(item)
			continue
		}
		switch v := item.(type) {
		case *GenericAlias:
			for _, p := range v.Parameters {
				add(p)
			}
			continue
		case *UnionType:
			for _, p := range v.Parameters {
				add(p)
			}
			continue
		}
		if tuple, ok := item.(Tuple); ok {
			if err := collectTypeParameters(tuple, add); err != nil {
				return err
			}
			continue
		}
		if list, ok := item.(*List); ok {
			if err := collectTypeParameters(Tuple(list.Items), add); err != nil {
				return err
			}
			continue
		}
		subparams, err := GetAttrString(item, "__parameters__")
		if err != nil {
			if IsException(AttributeError, err) {
				continue
			}
			return err
		}
		if tuple, ok := subparams.(Tuple); ok {
			for _, p := range tuple {
				add(p)
			}
		}
	}
	return nil
}

// isTypeParameterObject reports whether item looks like a type variable.
// CPython checks for __typing_subst__; gpython's real TypeVar, ParamSpec and
// TypeVarTuple types (internal/pytypes/typeparam.go) are recognised by type name here so
// the parameter machinery works before the full typing module (phase 57).
func isTypeParameterObject(item Object) bool {
	t := item.Type()
	if t != nil {
		switch t.Name {
		case "TypeVar", "ParamSpec", "TypeVarTuple":
			return true
		}
	}
	if _, err := GetAttrString(item, "__typing_subst__"); err == nil {
		return true
	}
	return false
}

// substituteParameters performs the type-variable substitution used by
// GenericAlias.__getitem__ and UnionType.__getitem__ once Parameters is
// non-empty. CPython matches parameters by identity and reports "Too many/few
// arguments for <repr>; actual N, expected M".
func substituteParameters(self Object, args, params Tuple, key Object) (Tuple, error) {
	var items []Object
	if tuple, ok := key.(Tuple); ok {
		items = []Object(tuple)
	} else {
		items = []Object{key}
	}
	if len(items) != len(params) {
		text, err := ReprAsString(self)
		if err != nil {
			return nil, err
		}
		word := "few"
		if len(items) > len(params) {
			word = "many"
		}
		return nil, ExceptionNewf(TypeError, "Too %s arguments for %s; actual %d, expected %d", word, text, len(items), len(params))
	}
	replacements := make([]Object, len(args))
	for i, arg := range args {
		replaced := false
		for j, param := range params {
			if sameObject(arg, param) {
				replacements[i] = items[j]
				replaced = true
				break
			}
		}
		if replaced {
			continue
		}
		next, err := substituteArgument(arg, params, items)
		if err != nil {
			return nil, err
		}
		replacements[i] = next
	}
	return Tuple(replacements), nil
}

// substituteArgument recursively replaces parameters inside an argument that
// is a nested alias, union, tuple or list.
func substituteArgument(arg Object, params, items Tuple) (Object, error) {
	for j, param := range params {
		if sameObject(arg, param) {
			return items[j], nil
		}
	}
	switch v := arg.(type) {
	case *GenericAlias:
		newargs, err := substituteParameters(v, v.Args, params, items)
		if err != nil {
			return nil, err
		}
		return NewGenericAlias(v.Origin, newargs), nil
	case *UnionType:
		newargs, err := substituteParameters(v, v.Args, params, items)
		if err != nil {
			return nil, err
		}
		return buildUnionChecked(newargs...)
	case Tuple:
		replaced := make(Tuple, len(v))
		for i, item := range v {
			next, err := substituteArgument(item, params, items)
			if err != nil {
				return nil, err
			}
			replaced[i] = next
		}
		return replaced, nil
	case *List:
		replaced := make([]Object, len(v.Items))
		for i, item := range v.Items {
			next, err := substituteArgument(item, params, items)
			if err != nil {
				return nil, err
			}
			replaced[i] = next
		}
		return NewListFromItems(replaced), nil
	}
	return arg, nil
}

// sameObject reports whether a and b are the same object (identity), which is
// how CPython's parameter collection and substitution compare type variables.
func sameObject(a, b Object) bool {
	if a == nil || b == nil {
		return a == b
	}
	ta := reflect.TypeOf(a)
	if !ta.Comparable() {
		return false
	}
	return a == b
}

// pyEqual evaluates a == b and returns its truth value, propagating errors
// from user __eq__ or __bool__ methods.
func pyEqual(a, b Object) (bool, error) {
	res, err := Eq(a, b)
	if err != nil {
		return false, err
	}
	if res == NotImplemented {
		return false, nil
	}
	truth, err := MakeBool(res)
	if err != nil {
		return false, err
	}
	return truth == True, nil
}

// typingTypeRepr implements CPython 3.15's _Py_typing_type_repr used by both
// GenericAlias and UnionType repr: Ellipsis prints "...", NoneType prints
// "None", aliases/unions print their repr, classes print their qualified name
// without a "builtins." prefix, and anything else uses repr.
func typingTypeRepr(obj Object) (string, error) {
	if _, ok := obj.(EllipsisType); ok {
		return "...", nil
	}
	if t, ok := obj.(*Type); ok && t == NoneTypeType {
		return "None", nil
	}
	if a, ok := obj.(*TypeAliasType); ok {
		// CPython 3.15 qualifies a type alias origin with its defining module
		// unless the module is absent or builtins: mymod.R[int], R[int] for
		// an alias defined without __name__, and B[int] for builtins.
		if mod, isString := a.Module.(String); isString && mod != "" && mod != "builtins" {
			return string(mod) + "." + a.Qualname, nil
		}
		return a.Qualname, nil
	}
	switch obj.(type) {
	case *GenericAlias, *UnionType:
		return ReprAsString(obj)
	}
	if t, ok := obj.(*Type); ok {
		// types.GenericAlias and types.UnionType themselves have own
		// __origin__/__args__ descriptors in CPython, so their repr is used
		// instead of the module.qualname form.
		if t == GenericAliasType || t == UnionTypeType {
			return ReprAsString(t)
		}
		qual := t.Qualname
		if qual == "" {
			qual = t.Name
		}
		module := t.Module
		if module == "" {
			if mod, ok := t.Dict.Get("__module__"); ok {
				if s, ok := mod.(String); ok {
					module = string(s)
				}
			}
		}
		if module == "" {
			module = "builtins"
		}
		if module == "builtins" {
			return qual, nil
		}
		return module + "." + qual, nil
	}
	if m, ok := obj.(*Method); ok {
		// Builtin functions such as len report their name here.
		return m.Name, nil
	}
	return ReprAsString(obj)
}

// hashObject computes a stable hash for the runtime objects gpython can hash.
// CPython 3.15 uses SipHash for strings and object addresses for types;
// gpython's values are not bit-identical (hash() for strings is not
// randomised), but equal GenericAlias and UnionType values hash equal, which
// is the contract equality/hash tests rely on.
func hashObject(obj Object) (int64, error) {
	switch v := obj.(type) {
	case *GenericAlias:
		h0, err := hashObject(v.Origin)
		if err != nil {
			return 0, err
		}
		h1, err := hashObject(v.Args)
		if err != nil {
			return 0, err
		}
		return h0 ^ h1, nil
	case *UnionType:
		var h int64
		for _, arg := range v.Args {
			ah, err := hashObject(arg)
			if err != nil {
				return 0, err
			}
			// XOR each argument's skewed hash so unions with the same
			// arguments in any order hash equal, as CPython's frozenset hash
			// requires. The combination must not depend on the previous
			// accumulated value to stay commutative.
			h ^= ah * 1000003
		}
		return h, nil
	case *Type:
		return int64(reflect.ValueOf(v).Pointer()), nil
	case NoneType:
		return 0x4e6f6e65, nil
	case EllipsisType:
		return 0x456c6c69, nil
	case Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case Int:
		return int64(v), nil
	case String:
		// FNV-1a; deterministic, unlike CPython's randomised SipHash.
		var h uint64 = 14695981039346656037
		for i := 0; i < len(v); i++ {
			h ^= uint64(v[i])
			h *= 1099511628211
		}
		return int64(h), nil
	case Bytes:
		// FNV-1a, like String; bytes is hashable in CPython and re.Pattern
		// hashes its source pattern.
		var h uint64 = 14695981039346656037
		for i := 0; i < len(v); i++ {
			h ^= uint64(v[i])
			h *= 1099511628211
		}
		return int64(h), nil
	case Tuple:
		var h int64 = 0x345678
		for _, item := range v {
			ih, err := hashObject(item)
			if err != nil {
				return 0, err
			}
			h = (h * 1000003) ^ ih
		}
		return h, nil
	}
	if h, ok := obj.(I__hash__); ok {
		res, err := h.M__hash__()
		if err != nil {
			return 0, err
		}
		if i, ok := res.(Int); ok {
			return int64(i), nil
		}
	}
	return 0, ExceptionNewf(TypeError, "unhashable type: '%s'", obj.Type().Name)
}

// Hash implements the builtins.hash() builtin. It returns an Int holding the
// hash gpython computes for obj.
func Hash(obj Object) (Object, error) {
	h, err := hashObject(obj)
	if err != nil {
		return nil, err
	}
	return Int(h), nil
}

// Make sure the interfaces are satisfied.
var _ Object = (*GenericAlias)(nil)
var _ I__getitem__ = (*GenericAlias)(nil)
var _ I__getattribute__ = (*GenericAlias)(nil)
var _ I__call__ = (*GenericAlias)(nil)
var _ I__repr__ = (*GenericAlias)(nil)
var _ I__str__ = (*GenericAlias)(nil)
var _ I__eq__ = (*GenericAlias)(nil)
var _ I__ne__ = (*GenericAlias)(nil)
var _ I__hash__ = (*GenericAlias)(nil)
var _ I__or__ = (*GenericAlias)(nil)
var _ I__ror__ = (*GenericAlias)(nil)
