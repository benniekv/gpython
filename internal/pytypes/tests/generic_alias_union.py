# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 27 (PEP 585 GenericAlias and PEP 604 UnionType).
# The golden file internal/pytypes/tests/generic_alias_union_golden.txt was generated from
# CPython 3.15.2 and verified byte-identical under CPython 3.15.3 and gpython.
# Expected outputs follow the measurements recorded in IMPLEMENTATION_PLAN.md
# phase 27; the lines avoid gpython's recorded deviations (no __bases__,
# __mro__ or __dict__ on types, bool not a subtype of int, and
# repr(NotImplemented) uses NotImplementedError() in gpython).

import types


def show(label, fn):
    try:
        print(label, "=>", repr(fn()))
    except Exception as e:
        print(label, "!!", type(e).__name__, "|", str(e))


# --- GenericAlias metadata ---
show("GA_name", lambda: types.GenericAlias.__name__)
show("GA_module", lambda: types.GenericAlias.__module__)
show("GA_qualname", lambda: types.GenericAlias.__qualname__)
show("GA_doc_first", lambda: types.GenericAlias.__doc__.splitlines()[0])
show("list_alias_type", lambda: type(list[int]))
show("list_alias_type_name", lambda: type(list[int]).__name__)
show("list_alias_type_module", lambda: type(list[int]).__module__)
show("list_alias_isinstance_GA", lambda: isinstance(list[int], types.GenericAlias))

# --- PEP 585 subscription and attributes ---
show("list_int", lambda: list[int])
show("list_int_repr", lambda: repr(list[int]))
show("list_int_str", lambda: str(list[int]))
show("list_int_origin", lambda: list[int].__origin__)
show("list_int_args", lambda: list[int].__args__)
show("list_int_params", lambda: list[int].__parameters__)
show("dict_args", lambda: dict[str, int].__args__)
show("dict_repr", lambda: repr(dict[str, int]))
show("nested", lambda: list[dict[str, int]])
show("nested_args", lambda: list[dict[str, int]].__args__)
show("tuple_ellipsis", lambda: tuple[int, ...])
show("tuple_ellipsis_args", lambda: tuple[int, ...].__args__)
show("tuple_empty", lambda: tuple[()])
show("tuple_empty_args", lambda: tuple[()].__args__)
show("list_tuple_one", lambda: list[(int,)])
show("list_tuple_one_args", lambda: list[(int,)].__args__)
show("set_int", lambda: set[int])
show("frozenset_int", lambda: frozenset[int])
show("type_int", lambda: type[int])
show("type_int_args", lambda: type[int].__args__)
show("subscript_list", lambda: list[int])
show("subscript_dict", lambda: dict[int])
show("subscript_set", lambda: set[int])
show("subscript_frozenset", lambda: frozenset[int])
show("subscript_tuple", lambda: tuple[int])
show("subscript_type", lambda: type[int])
show("int_subscript", lambda: int[int])
show("str_subscript", lambda: str[int])
show("list_cgi_call", lambda: list.__class_getitem__(int))
show("has_type_cgi", lambda: hasattr(type, "__class_getitem__"))
show("has_int_cgi", lambda: hasattr(int, "__class_getitem__"))
show("has_list_cgi", lambda: hasattr(list, "__class_getitem__"))


class C:
    value = 42


C.__module__ = "demo"
show("user_C_subscript", lambda: C[int])
show("user_C_alias", lambda: types.GenericAlias(C, int))
show("user_C_alias_origin", lambda: types.GenericAlias(C, int).__origin__ is C)
show("user_C_alias_args", lambda: types.GenericAlias(C, int).__args__)
show("user_C_alias_repr", lambda: repr(types.GenericAlias(C, int)))

# --- GenericAlias behaviour ---
a = list[int]
b = list[int]
show("alias_eq", lambda: a == b)
show("alias_eq_other", lambda: a == list[str])
show("alias_eq_type", lambda: a == int)
show("alias_hash_eq", lambda: hash(a) == hash(b))
show("alias_hash_diff", lambda: hash(a) == hash(list[str]))
show("alias_subscript", lambda: a[str])
show("alias_call_list", lambda: list[int]([1]))
show("alias_call_dict", lambda: dict[str, int](a=1))
show("alias_call_tuple", lambda: tuple[int]((1, 2)))
show("alias_call_set", lambda: set[int]([1]))
show("alias_forward_append", lambda: list[int].append is not None)
show("alias_forward_value", lambda: types.GenericAlias(C, int).value)
show("alias_forward_doc", lambda: list[int].__doc__ == list.__doc__)
show("alias_forward_name", lambda: list[int].__name__ == list.__name__)
show("alias_forward_qualname", lambda: list[int].__qualname__ == list.__qualname__)
show("alias_forward_module", lambda: list[int].__module__)
show("alias_attr_bad", lambda: list[int].nope)
show("alias_C_attr_bad", lambda: types.GenericAlias(C, int).nope)
show("alias_getitem_slot", lambda: types.GenericAlias.__getitem__(list[int], str))
show("alias_type_subscript", lambda: type(list[int])[int])

show("alias_direct", lambda: types.GenericAlias(list, int))
show("alias_direct_args", lambda: types.GenericAlias(list, (int, str)).__args__)
show("alias_direct_repr", lambda: repr(types.GenericAlias(list, (int, str))))
show("alias_direct_one_tuple", lambda: types.GenericAlias(list, (int,)).__args__)
show("alias_direct_params", lambda: types.GenericAlias(list, (int,)).__parameters__)
show("alias_direct_empty", lambda: types.GenericAlias(tuple, ()))
show("alias_direct_eq_sub", lambda: types.GenericAlias(list, int) == list[int])
show("alias_direct_is_sub", lambda: types.GenericAlias(list, int) is list[int])
show("alias_direct_hash_eq", lambda: hash(types.GenericAlias(list, int)) == hash(list[int]))
show("alias_direct_bad_origin", lambda: types.GenericAlias(1, int))
show("alias_direct_bad_args", lambda: types.GenericAlias(list, 1))
show("alias_direct_noncallable", lambda: types.GenericAlias(1, int)())
show("alias_direct_origin_alias", lambda: types.GenericAlias(list[int], str))
show("alias_direct_list_empty_tuple", lambda: list[()])
show("alias_direct_list_empty_args", lambda: list[()].__args__)
show("alias_repr_none_origin", lambda: repr(types.GenericAlias(None, int)))

# --- UnionType metadata ---
show("UT", lambda: types.UnionType)
show("UT_name", lambda: types.UnionType.__name__)
show("UT_module", lambda: types.UnionType.__module__)
show("UT_qualname", lambda: types.UnionType.__qualname__)
show("UT_doc", lambda: types.UnionType.__doc__)
show("UT_is_union", lambda: types.UnionType is type(int | str))
show("union_type", lambda: type(int | str))
show("union_type_name", lambda: type(int | str).__name__)
show("union_type_module", lambda: type(int | str).__module__)
show("union_isinstance_UT", lambda: isinstance(int | str, types.UnionType))

# --- PEP 604 unions ---
show("int_or_str", lambda: int | str)
show("int_or_str_repr", lambda: repr(int | str))
show("int_or_str_str", lambda: str(int | str))
show("int_or_str_args", lambda: (int | str).__args__)
show("int_or_str_origin", lambda: (int | str).__origin__ is types.UnionType)
show("int_or_str_params", lambda: (int | str).__parameters__)
show("union_instance_name", lambda: (int | str).__name__)
show("union_instance_qualname", lambda: (int | str).__qualname__)
show("union_instance_module", lambda: (int | str).__module__)
show("int_or_none", lambda: int | None)
show("int_or_none_args", lambda: (int | None).__args__)
show("int_or_none_repr", lambda: repr(int | None))
show("int_or_type_none_repr", lambda: repr(int | type(None)))
show("int_or_type_none_args", lambda: (int | type(None)).__args__)
show("int_or_int_is", lambda: (int | int) is int)
show("int_or_int_type", lambda: type(int | int))
show("union_flatten", lambda: (int | str | float).__args__)
show("union_flatten_repr", lambda: repr((int | str) | list))
show("union_flatten_repr2", lambda: repr(int | (str | list)))
show("union_dedup", lambda: (int | str | int).__args__)
show("union_dedup_eq", lambda: (int | str | int) == (int | str))
show("union_order_eq", lambda: (int | str) == (str | int))
show("union_order_hash", lambda: hash(int | str) == hash(str | int))
show("union_order_repr", lambda: repr(str | int))
show("union_or_type", lambda: (int | str) | list)
show("union_or_union", lambda: (int | str) | (list | float))
show("union_ror_type", lambda: list | (int | str))
show("union_or_none", lambda: (int | str) | None)
show("union_or_alias", lambda: int | list[str])
show("alias_or_int", lambda: list[str] | int)
show("alias_or_alias", lambda: list[int] | list[str])
show("union_or_alias2", lambda: (int | str) | list[int])
show("union_or_bad", lambda: int | "x")
show("alias_or_bad", lambda: list[int] | "x")
show("union_or_bad_rev", lambda: "x" | int)
show("type_or_bad", lambda: int | 1)
show("union_or_int", lambda: (int | str) | 1)
show("union_or_int_repr", lambda: repr((int | str) | 1))
show("none_or_int", lambda: None | int)
show("none_or_none", lambda: None | None)
show("union_eq_other", lambda: (int | str) == int)
show("union_ne", lambda: (int | str) != (str | int))
show("union_none_dup", lambda: repr(int | None | None))
show("union_none_dup2", lambda: repr(int | None | type(None)))
show("union_repr_alias", lambda: repr(int | list[int] | dict[str, int]))
show("union_type_or_int", lambda: types.UnionType | int)
show("union_type_class_call", lambda: types.UnionType())
show("union_type_class_call_args", lambda: types.UnionType(int, str))
show("union_class_call", lambda: (int | str)())
show("union_attr", lambda: (int | str).nope)
show("union_instance_getitem_call", lambda: (int | str).__getitem__(int))
show("union_cgi_int", lambda: types.UnionType[int])
show("union_cgi_int_str", lambda: types.UnionType[int, str])
show("union_cgi_int_int", lambda: types.UnionType[int, int])
show("union_cgi_str_int", lambda: types.UnionType[str, int])
show("union_cgi_tuple", lambda: types.UnionType[(int, str)])
show("union_cgi_three", lambda: types.UnionType[int, str, float])
show("union_cgi_dup_order", lambda: types.UnionType[int, str, int])
show("union_cgi_none", lambda: types.UnionType[int, None])
show("union_cgi_alias", lambda: types.UnionType[list[int], int])
show("union_cgi_one_alias", lambda: types.UnionType[list[int]])
show("union_cgi_empty", lambda: types.UnionType[()])

# --- type.__or__ and type.__ror__ ---
show("type_or_call", lambda: type.__or__(int, str))
show("type_ror_call", lambda: type.__ror__(str, int))
show("type_or_none", lambda: type.__or__(int, None))
show("type_ror_none", lambda: type.__ror__(int, None))
show("type_or_notimpl", lambda: type.__or__(int, "x") is NotImplemented)
show("type_ror_notimpl", lambda: type.__ror__(str, "x") is NotImplemented)
show("type_or_bad_self", lambda: type.__or__(int | str, float))
show("ga_or_notimpl", lambda: list[int].__or__(1) is NotImplemented)
show("ga_ror_notimpl", lambda: list[int].__ror__(1) is NotImplemented)
show("union_or_method", lambda: (int | str).__or__(list))
show("union_ror_method", lambda: (int | str).__ror__(list))

# --- isinstance and issubclass ---
show("isinstance_union", lambda: isinstance(1, int | str))
show("isinstance_union2", lambda: isinstance(1.0, int | str))
show("isinstance_union_none", lambda: isinstance(None, int | None))
show("isinstance_union_type", lambda: isinstance(int, type | str))
show("isinstance_none_union", lambda: isinstance(None, None | int))
show("isinstance_none_union2", lambda: isinstance(1, None | int))
show("isinstance_alias", lambda: isinstance([1], list[int]))
show("isinstance_alias_dict", lambda: isinstance({}, dict[str, int]))
show("isinstance_union_alias", lambda: isinstance([1], list[int] | int))
show("isinstance_union_nested", lambda: isinstance(1, int | str | float))
show("isinstance_union_self", lambda: isinstance(int | str, types.UnionType))
show("isinstance_union_class", lambda: isinstance(int | str, type))
show("isinstance_arg2_str", lambda: isinstance(1, "x"))
show("isinstance_union_badtype", lambda: isinstance(1, int | "x"))
show("issubclass_union", lambda: issubclass(int, int | str))
show("issubclass_union2", lambda: issubclass(float, int | str))
show("issubclass_union_none", lambda: issubclass(type(None), int | None))
show("issubclass_union_object", lambda: issubclass(int, object | str))
show("issubclass_alias", lambda: issubclass(list, list[int]))
show("issubclass_union_self", lambda: issubclass(types.UnionType, int | str))
show("issubclass_union_type", lambda: issubclass(int | str, object))
show("issubclass_bad_arg1", lambda: issubclass(1, int))
show("issubclass_bad_arg2", lambda: issubclass(int, "x"))
show("issubclass_bad_arg2_num", lambda: issubclass(int, 1))
show("issubclass_arg2_union_bad", lambda: issubclass(int, int | 1))

# --- annotations ---
class D:
    x: list[int]


def annotated(x: int | str) -> list[int]:
    return [1]


show("class_ann", lambda: D.__annotations__)
show("class_ann_val", lambda: repr(D.__annotations__["x"]))
show("func_ann_keys", lambda: sorted(annotated.__annotations__.keys()))
show("func_ann_item", lambda: repr(annotated.__annotations__["x"]))
show("func_ann_return", lambda: repr(annotated.__annotations__["return"]))
module_x: int | str = 1
module_y: dict[str, list[int]] = {}
show("module_names", lambda: (module_x, module_y))

doc = "finished"
