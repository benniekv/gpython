# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 35 (sentinel, PEP 661).
# The golden file internal/pytypes/tests/sentinel_golden.txt is generated from
# CPython 3.15.2 and verified byte-identical under CPython 3.15.3 and
# bin/gpython. It covers the sentinel type metadata, construction, repr/str,
# identity/equality/hash, attributes and mutability, subclass refusal, the
# dunder helpers, union creation with | and the measured error texts. Lines
# that would hit recorded gpython gaps are avoided: bool(), callable(),
# format(), pickle/copy, __flags__, __text_signature__ and str-subclass names.

def show(label, fn):
    try:
        print(label, "=>", repr(fn()))
    except Exception as e:
        print(label, "!!", type(e).__name__, str(e))


S = sentinel
s = S("MISSING")

# --- type metadata and docs
show("builtin_name", lambda: sentinel.__name__)
show("qualname", lambda: sentinel.__qualname__)
show("module", lambda: sentinel.__module__)
show("metatype", lambda: type(sentinel).__name__)
show("doc", lambda: sentinel.__doc__)
show("isinstance_type", lambda: isinstance(sentinel, type))
show("type_is_type", lambda: type(sentinel) is type)
show("type_of_instance", lambda: type(s).__name__)
show("type_module_of_instance", lambda: type(s).__module__)
show("isinstance_instance", lambda: isinstance(s, sentinel))
show("isinstance_object", lambda: isinstance(s, object))

# --- construction and repr
show("name", lambda: s.__name__)
show("module_is_name", lambda: s.__module__ == __name__)
show("doc_instance", lambda: s.__doc__)
show("class_is_type", lambda: s.__class__ is sentinel)
show("repr", lambda: repr(s))
show("str", lambda: str(s))
show("truthy", lambda: "truthy" if s else "falsy")
show("custom_repr", lambda: repr(S("WITH_REPR", repr="custom")))
show("custom_str", lambda: str(S("WITH_REPR", repr="custom")))
show("custom_name", lambda: S("WITH_REPR", repr="custom").__name__)
show("none_repr", lambda: repr(S("NO_REPR", repr=None)))
show("empty_repr", lambda: repr(S("E", repr="")))

# --- identity, equality and hashing
show("eq_self", lambda: s == s)
show("eq_other", lambda: s == S("MISSING"))
show("ne_self", lambda: s != s)
show("ne_other", lambda: s != S("MISSING"))
show("is_other", lambda: s is S("MISSING"))
show("hash_self", lambda: hash(s) == hash(s))
show("hash_other_diff", lambda: hash(s) != hash(S("MISSING")))
show("hash_method_eq", lambda: s.__hash__() == hash(s))
show("eq_method_self", lambda: s.__eq__(s))
show("eq_method_other_notimpl", lambda: s.__eq__(S("MISSING")) is NotImplemented)
show("eq_method_int_notimpl", lambda: s.__eq__(1) is NotImplemented)
show("ne_method_self", lambda: s.__ne__(s))
show("ne_method_other_notimpl", lambda: s.__ne__(S("MISSING")) is NotImplemented)

# --- construction errors (measured CPython 3.15 error texts)
show("noargs", lambda: S())
show("two_positional", lambda: S("a", "b"))
show("three_positional", lambda: S("a", "b", "c"))
show("name_kw", lambda: S(name="x"))
show("repr_kw_only", lambda: S(repr="X"))
show("bad_kw", lambda: S("a", foo=1))
show("bad_name_int", lambda: S(1))
show("bad_name_none", lambda: S(None))
show("bad_name_bytes", lambda: S(b"x"))
show("bad_repr_int", lambda: S("a", repr=1))
show("bad_repr_bool", lambda: S("a", repr=False))
show("two_positional_kw", lambda: S("a", "b", foo=1))
show("name_and_repr_kw", lambda: S("a", repr="X", name="y"))

# --- attributes and mutability
show("attr_qualname", lambda: s.__qualname__)
show("attr_dict", lambda: s.__dict__)
show("attr_missing", lambda: s.missing)
show("has_missing", lambda: hasattr(s, "missing"))
show("set_attr", lambda: setattr(s, "attribute", "value"))
show("del_attr", lambda: delattr(s, "attribute"))
show("set_name", lambda: setattr(s, "__name__", "CHANGED"))
show("del_name", lambda: delattr(s, "__name__"))
show("set_doc", lambda: setattr(s, "__doc__", "x"))
show("del_doc", lambda: delattr(s, "__doc__"))
with_module = S("MOD")
show("set_module", lambda: setattr(with_module, "__module__", "changed"))
show("module_changed", lambda: with_module.__module__)
show("del_module", lambda: delattr(with_module, "__module__"))
show("module_gone", lambda: hasattr(with_module, "__module__"))
show("get_module_gone", lambda: with_module.__module__)
show("del_module_again", lambda: delattr(with_module, "__module__"))
show("set_class", lambda: setattr(s, "__class__", int))
show("del_class", lambda: delattr(s, "__class__"))
show("type_set_attr", lambda: setattr(S, "attribute", "value"))
show("dunder_setattr_name", lambda: s.__setattr__("__name__", "y"))
show("dunder_setattr_foo", lambda: s.__setattr__("foo", 1))
show("subclass_type", lambda: type("Sub", (S,), {}))

# --- dunder helpers
show("reduce", lambda: s.__reduce__())
show("reduce_ex", lambda: s.__reduce_ex__(4))
show("reduce_custom", lambda: S("R", repr="RR").__reduce__())
show("reduce_extra", lambda: s.__reduce__(1))
show("reduce_ex_noarg", lambda: s.__reduce_ex__())
show("getstate", lambda: s.__getstate__())
show("copy_self", lambda: s.__copy__() is s)
show("deepcopy_self", lambda: s.__deepcopy__({}) is s)
show("deepcopy_noarg", lambda: s.__deepcopy__())
show("sizeof", lambda: s.__sizeof__())
show("format_method", lambda: s.__format__(""))
show("format_spec", lambda: s.__format__(">5"))
show("format_arg", lambda: s.__format__(1))
show("init_none", lambda: s.__init__())

# --- unions through |
show("or_method_bad_notimpl", lambda: s.__or__(1) is NotImplemented)
show("or_method_type", lambda: repr(s.__or__(int)))
show("ror_method", lambda: repr(s.__ror__(int)))
show("union_type", lambda: type(s | int).__name__)
show("union_type_module", lambda: type(s | int).__module__)
show("union_repr", lambda: repr(s | int))
show("union_args", lambda: ((s | int).__args__[0] is s, (s | int).__args__[1] is int))
show("int_or", lambda: repr(int | s))
show("self_or_self", lambda: (s | s) is s)
show("none_or", lambda: repr(s | None))
show("none_or_type", lambda: (s | None).__args__[1] is type(None))
show("list_alias_or", lambda: repr(s | list[int]))
show("union_flat", lambda: repr(s | (int | str)))
show("or_int_error", lambda: s | 1)
show("int_or_error", lambda: 1 | s)

doc = "finished"
