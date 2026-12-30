# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 34 (frozendict, PEP 814).
# The golden file internal/pytypes/tests/frozendict_golden.txt is generated
# from CPython 3.15.2 and verified byte-identical under CPython 3.15.3 and
# bin/gpython. It covers construction, repr, the mapping protocol, the
# views, equality and hashing booleans, the union operators, immutability,
# dict integration, dunder metadata and the measured error texts. Lines that
# would hit recorded gpython gaps are avoided: bool() (a pre-existing gap),
# the reversed() builtin (not yet implemented), dict keys that are not str,
# subclass instance reprs, __mro__, __reduce_ex__ and dict_keys set
# operations/equality.

def show(label, fn):
    try:
        print(label, "=>", repr(fn()))
    except Exception as e:
        print(label, "!!", type(e).__name__, str(e))


fd = frozendict({"a": 1, "b": 2})

# --- type metadata and docs
show("builtin_name", lambda: frozendict.__name__)
show("qualname", lambda: frozendict.__qualname__)
show("module", lambda: frozendict.__module__)
show("metatype", lambda: type(frozendict).__name__)
show("dir_public", lambda: sorted(n for n in dir(frozendict) if not n.startswith("_")))
show("doc_first", lambda: frozendict.__doc__.splitlines()[0])
show("copy_doc", lambda: frozendict.copy.__doc__)
show("fromkeys_doc", lambda: frozendict.fromkeys.__doc__)
show("get_doc", lambda: frozendict.get.__doc__)
show("items_doc", lambda: frozendict.items.__doc__)
show("keys_doc", lambda: frozendict.keys.__doc__)
show("values_doc", lambda: frozendict.values.__doc__)

# --- construction and repr
show("empty_repr", lambda: repr(frozendict()))
show("empty_str", lambda: str(frozendict()))
show("empty_len", lambda: len(frozendict()))
show("empty_truth", lambda: "truthy" if frozendict() else "falsy")
show("nonempty_truth", lambda: "truthy" if fd else "falsy")
show("repr", lambda: repr(fd))
show("str", lambda: str(fd))
show("kwargs", lambda: repr(frozendict(a=1, b=2)))
show("pairs", lambda: repr(frozendict([("a", 1), ("b", 2)])))
show("pairs_tuple", lambda: repr(frozendict((("a", 1), ("b", 2)))))
show("pairs_list", lambda: repr(frozendict([["a", 1]])))
show("pairs_string", lambda: repr(frozendict(["ab"])))
show("mapping_kw", lambda: repr(frozendict({"a": 1}, b=2)))
show("mapping_kw_override", lambda: repr(frozendict({"a": 1}, a=2)))

class PairMap:
    def keys(self):
        return ["a", "b"]
    def __getitem__(self, key):
        return {"a": 1, "b": 2}[key]

class BadKeys:
    def keys(self):
        return 1

show("mapping_object", lambda: repr(frozendict(PairMap())))
show("bad_keys", lambda: frozendict(BadKeys()))
show("pairs_generator", lambda: repr(frozendict((k, v) for k, v in [("a", 1)])))
show("pair_iterator", lambda: repr(frozendict([iter(["a", 1])])))
show("identity", lambda: frozendict(fd) is fd)
show("identity_empty", lambda: (lambda f: frozendict(f) is f)(frozendict()))
show("copy_identity", lambda: fd.copy() is fd)
show("copy_type", lambda: type(fd.copy()).__name__)
show("nested_repr", lambda: repr(frozendict({"a": frozendict({"b": 1})})))

# --- construction errors
show("two_args", lambda: frozendict({"a": 1}, {"b": 2}))
show("bad_string", lambda: frozendict("nope"))
show("bad_int", lambda: frozendict(5))
show("bad_none", lambda: frozendict(None))
show("bad_bool", lambda: frozendict(True))
show("bad_int_item", lambda: frozendict([1]))
show("bad_short", lambda: frozendict([("a",)]))
show("bad_long", lambda: frozendict([("a", 1, 2)]))
show("bad_list_key", lambda: frozendict([([1], 2)]))
show("bad_second", lambda: frozendict(["a", 1]))

# --- mapping protocol
show("getitem", lambda: fd["a"])
show("getitem_missing", lambda: fd["z"])
show("get", lambda: (fd.get("a"), fd.get("z"), fd.get("z", 9)))
show("get_nonstring", lambda: (fd.get(1), fd.get(1, 9)))
show("contains", lambda: ("a" in fd, "z" in fd, 1 in fd))
show("contains_unhashable", lambda: [1] in fd)
show("getitem_unhashable", lambda: fd[[1]])
show("get_unhashable", lambda: fd.get([1]))
show("iter", lambda: list(fd))
show("reversed", lambda: list(fd.__reversed__()))
show("reversed_empty", lambda: list(frozendict().__reversed__()))
show("keys_list", lambda: list(fd.keys()))
show("values_list", lambda: list(fd.values()))
show("items_list", lambda: list(fd.items()))
show("keys_type", lambda: type(fd.keys()).__name__)
show("values_type", lambda: type(fd.values()).__name__)
show("items_type", lambda: type(fd.items()).__name__)
show("keys_repr", lambda: repr(fd.keys()))
show("values_repr", lambda: repr(fd.values()))
show("items_repr", lambda: repr(fd.items()))
show("empty_view_reprs", lambda: (repr(frozendict().keys()), repr(frozendict().values()), repr(frozendict().items())))
show("view_len", lambda: (len(fd.keys()), len(fd.values()), len(fd.items())))
show("keys_membership", lambda: ("a" in fd.keys(), "z" in fd.keys()))
show("items_membership", lambda: (("a", 1) in fd.items(), ("a", 2) in fd.items(), "a" in fd.items()))
show("values_membership", lambda: (1 in fd.values(), 1.0 in fd.values(), 2 in fd.values()))
show("keys_contains_unhashable", lambda: [1] in fd.keys())
show("items_contains_unhashable", lambda: ([1], 2) in fd.items())

# --- method argument errors and unbound calls
show("keys_unbound", lambda: list(frozendict.keys(fd)))
show("values_unbound", lambda: list(frozendict.values(fd)))
show("items_unbound", lambda: list(frozendict.items(fd)))
show("get_unbound", lambda: frozendict.get(fd, "a"))
show("get_unbound_noarg", lambda: frozendict.get(fd))
show("copy_unbound", lambda: frozendict.copy(fd) is fd)
show("copy_unbound_noarg", lambda: frozendict.copy())
show("keys_descriptor_bad", lambda: frozendict.keys(1))
show("keys_args", lambda: fd.keys(1))
show("keys_kw", lambda: fd.keys(x=1))
show("values_args", lambda: fd.values(1))
show("items_args", lambda: fd.items(1))
show("copy_args", lambda: fd.copy(1))
show("copy_kw", lambda: fd.copy(x=1))
show("get_noarg", lambda: fd.get())
show("get_three_args", lambda: fd.get("a", 1, 2))
show("get_kw", lambda: fd.get("a", default=1))

# --- fromkeys
show("fromkeys", lambda: repr(frozendict.fromkeys(["a", "b"])))
show("fromkeys_value", lambda: repr(frozendict.fromkeys(["a", "b"], 0)))
show("fromkeys_instance", lambda: repr(fd.fromkeys(["a", "b"])))
show("fromkeys_dup", lambda: repr(frozendict.fromkeys(["a", "a"], 1)))
show("fromkeys_type", lambda: type(frozendict.fromkeys(["a"])).__name__)
show("fromkeys_noarg", lambda: frozendict.fromkeys())
show("fromkeys_three", lambda: frozendict.fromkeys(["a"], 1, 2))
show("fromkeys_kw", lambda: frozendict.fromkeys(["a"], value=0))

# --- immutability
show("has_setitem", lambda: hasattr(fd, "__setitem__"))
show("has_delitem", lambda: hasattr(fd, "__delitem__"))

def set_item(x):
    x["a"] = 2

def del_item(x):
    del x["a"]

show("assign", lambda: set_item(fd))
show("delete", lambda: del_item(fd))
for name in ["update", "pop", "popitem", "clear", "setdefault"]:
    show("has_" + name, lambda name=name: hasattr(fd, name))
show("ior_hasattr", lambda: hasattr(fd, "__ior__"))

def ior_rebind():
    x = frozendict({"a": 1})
    x |= {"b": 2}
    return x

show("ior_rebind", lambda: repr(ior_rebind()))

# --- equality and hashing
show("eq_dict", lambda: fd == {"a": 1, "b": 2})
show("eq_dict_reflected", lambda: {"a": 1, "b": 2} == fd)
show("eq_subset", lambda: fd == {"a": 1})
show("eq_frozendict_order", lambda: frozendict({"a": 1, "b": 2}) == frozendict({"b": 2, "a": 1}))
show("eq_empty", lambda: frozendict() == {})
show("eq_nested", lambda: frozendict({"a": frozendict({"b": 1})}) == {"a": {"b": 1}})
show("eq_nonmap", lambda: (fd == 5, fd == [1]))
show("ne", lambda: (fd != {"a": 1}, {"a": 1} != fd, fd != fd, fd != frozendict({"a": 1})))
show("hash_same", lambda: hash(frozendict({"a": 1})) == hash(frozendict({"a": 1})))
show("hash_order", lambda: hash(frozendict({"a": 1, "b": 2})) == hash(frozendict({"b": 2, "a": 1})))
show("hash_empty", lambda: hash(frozendict()) == hash(frozendict({})))
show("hash_nested", lambda: hash(frozendict({"a": frozendict({"b": 1})})) == hash(frozendict({"a": frozendict({"b": 1})})))
show("hash_unhashable", lambda: hash(frozendict({"a": [1]})))

# --- union operators
show("or_dict", lambda: (repr(fd | {"c": 3}), type(fd | {"c": 3}).__name__))
show("or_dict_order", lambda: repr(fd | {"a": 0, "c": 3}))
show("or_frozendict", lambda: (repr(fd | frozendict({"c": 3})), type(fd | frozendict({"c": 3})).__name__))
show("or_frozendict_same", lambda: repr(fd | frozendict({"a": 9})))
show("dict_ror", lambda: (repr({"z": 0} | fd), type({"z": 0} | fd).__name__))
show("dict_ror_order", lambda: repr({"b": 0, "z": 9} | fd))
show("or_impl", lambda: repr(fd.__or__({"b": 2})))
show("ror_impl_frozendict", lambda: repr(fd.__ror__(frozendict({"b": 2}))))
show("or_impl_notimpl", lambda: fd.__or__(5) is NotImplemented)
show("ror_impl_notimpl", lambda: fd.__ror__(5) is NotImplemented)
show("or_bad", lambda: fd | 3)
show("ror_bad", lambda: 3 | fd)
show("or_list", lambda: fd | [1])

# --- dict integration
show("dict_from", lambda: dict(fd))
show("dict_unpack", lambda: {**fd})
show("dict_from_kw", lambda: dict(fd, c=3))
show("dict_update", lambda: (lambda d: (d.update(fd), d)[1])({"z": 0}))
show("dict_ior", lambda: (lambda d: (d.__ior__(frozendict({"a": 1})), d)[1])({"z": 0}))

# --- dunder helpers
show("getnewargs", lambda: fd.__getnewargs__())
show("getstate", lambda: fd.__getstate__())
show("reduce", lambda: fd.__reduce__())
show("sizeof_positive", lambda: fd.__sizeof__() > 0 and type(fd.__sizeof__()).__name__ == "int")
show("class_getitem_repr", lambda: repr(frozendict[int]))
show("class_getitem_type", lambda: type(frozendict[int]).__name__)
show("class_getitem_origin", lambda: frozendict[int].__origin__ is frozendict)
show("class_getitem_args", lambda: len(frozendict[str, int].__args__))
show("class_getitem_call", lambda: repr(frozendict[int]({"a": 1})))

# --- subclassing (base type only; see the recorded gpython subclass deviation)
class Sub(frozendict):
    pass

show("sub_type", lambda: type(Sub({"a": 1})).__name__)
show("sub_empty_type", lambda: type(Sub()).__name__)
show("sub_issubclass", lambda: issubclass(Sub, frozendict))
show("sub_isinstance", lambda: isinstance(Sub({"a": 1}), frozendict))

doc = "finished"
