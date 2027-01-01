// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package annotationlib provides the minimal annotationlib module that the
// carried Lib/typing.py and Lib/dataclasses.py of CPython 3.15 import, and
// registers the Python module annotationlib.
//
// CPython 3.15's annotationlib is a Python module that imports ast, which
// needs the _ast accelerator owned by phase 65 (the full annotationlib module
// is phase 75). This package is the pulled-forward minimal prerequisite for
// phase 57: it exposes Format, ForwardRef, get_annotations,
// call_annotate_function, call_evaluate_function,
// get_annotate_from_class_namespace, annotations_to_string and type_repr on
// top of gpython's existing PEP 649 __annotate__ machinery.
//
// FIXME phase 75: this module shadows Lib/annotationlib.py. It has no
// _Stringifier, so the FORWARDREF and STRING formats fall back to the VALUE
// annotations (STRING stringifies them with annotations_to_string), and a
// bare undefined name in FORWARDREF raises NameError instead of becoming a
// ForwardRef(_Stringifier). The full module replaces this shim.
package annotationlib

import (
	"sync"

	"github.com/go-python/gpython/internal/pytypes"
)

// forwardRefClass holds the ForwardRef class defined by the module source in
// the most recently initialised context. pytypes.UnionType[...] uses the
// installed factory to convert a string union member into a ForwardRef
// instance, matching CPython 3.15's typing.Union["Name", int] behaviour.
//
// FIXME phase 75: the class is shared across contexts instead of being looked
// up through the active Context (which pytypes type slots cannot reach). A
// context that imports annotationlib updates it; sequential contexts each get
// their own class.
var (
	forwardRefMu    sync.Mutex
	forwardRefClass pytypes.Object
)

// annotationlibModule is the registered minimal annotationlib module.
var annotationlibModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "annotationlib",
		Doc:  "Minimal annotationlib shim for typing and dataclasses (full module is phase 75).",
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "_register_forward_ref_factory", Value: pytypes.MustNewMethod(
			"_register_forward_ref_factory", annotationlibRegisterForwardRef, 0,
			"Register the module's ForwardRef class for typing.Union string members.")},
	),
	CodeSrc: annotationlibSource,
}

// annotationlibRegisterForwardRef records the module's ForwardRef class and
// installs the pytypes union forward-reference factory.
func annotationlibRegisterForwardRef(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var cls pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_register_forward_ref_factory", 1, 1, &cls); err != nil {
		return nil, err
	}
	forwardRefMu.Lock()
	forwardRefClass = cls
	forwardRefMu.Unlock()
	pytypes.ForwardRefFactory = func(arg string) (pytypes.Object, error) {
		forwardRefMu.Lock()
		class := forwardRefClass
		forwardRefMu.Unlock()
		if class == nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Forward references need annotationlib")
		}
		return pytypes.Call(class, pytypes.Tuple{pytypes.String(arg)}, pytypes.NewStringDict())
	}
	return pytypes.None, nil
}

// annotationlibSource implements the minimal annotationlib surface on top of
// gpython's PEP 649 __annotate__ support. It mirrors the corresponding
// functions of CPython 3.15's Lib/annotationlib.py where the VALUE format is
// involved and documents the fallbacks in FIXME phase 75 comments.
const annotationlibSource = `import builtins
import enum
import keyword
import sys
import types

__all__ = [
    "Format",
    "ForwardRef",
    "call_annotate_function",
    "call_evaluate_function",
    "get_annotate_from_class_namespace",
    "get_annotations",
    "annotations_to_string",
    "type_repr",
]


class Format(enum.IntEnum):
    VALUE = 1
    VALUE_WITH_FAKE_GLOBALS = 2
    FORWARDREF = 3
    STRING = 4


class ForwardRef:
    def __init__(
        self,
        arg,
        *,
        module=None,
        owner=None,
        is_argument=True,
        is_class=False,
    ):
        if not isinstance(arg, str):
            raise TypeError(f"Forward reference must be a string -- got {arg!r}")
        self.__arg__ = arg
        self.__forward_module__ = module
        self.__owner__ = owner
        self.__forward_is_argument__ = is_argument
        self.__forward_is_class__ = is_class
        self.__code__ = None

    @property
    def __forward_arg__(self):
        return self.__arg__

    @property
    def __resolved_str__(self):
        return self.__arg__

    @property
    def __forward_code__(self):
        if self.__code__ is None:
            arg = _rewrite_star_unpack(self.__arg__)
            try:
                self.__code__ = compile(arg, "<string>", "eval")
            except SyntaxError:
                raise SyntaxError(
                    f"Forward reference must be an expression -- got {self.__arg__!r}"
                )
        return self.__code__

    def evaluate(
        self,
        *,
        globals=None,
        locals=None,
        type_params=None,
        owner=None,
        format=Format.VALUE,
    ):
        if format == Format.STRING:
            return self.__resolved_str__
        if owner is None:
            owner = self.__owner__
        if format is None:
            format = Format.VALUE
        is_forwardref_format = format == Format.FORWARDREF
        if globals is None and self.__forward_module__ is not None:
            module = sys.modules.get(self.__forward_module__, None)
            if module is not None:
                globals = getattr(module, "__dict__", None)
        if globals is None:
            if isinstance(owner, type):
                module_name = getattr(owner, "__module__", None)
                if module_name:
                    module = sys.modules.get(module_name, None)
                    if module is not None:
                        globals = getattr(module, "__dict__", None)
            elif isinstance(owner, types.ModuleType):
                globals = getattr(owner, "__dict__", None)
            elif callable(owner):
                globals = getattr(owner, "__globals__", None)
        if globals is None:
            globals = {}
        if locals is None:
            locals = {}
            if isinstance(owner, type):
                locals = dict(vars(owner))
        if type_params is None and owner is not None:
            type_params = getattr(owner, "__type_params__", None)
        if type_params:
            merged = {}
            for param in type_params:
                merged[param.__name__] = param
            merged.update(locals)
            locals = merged
        arg = self.__arg__
        if arg.isidentifier() and not keyword.iskeyword(arg):
            if arg in locals:
                return locals[arg]
            if arg in globals:
                return globals[arg]
            if hasattr(builtins, arg):
                return getattr(builtins, arg)
            if is_forwardref_format:
                return self
            raise NameError(f"name '{arg}' is not defined")
        try:
            return eval(self.__forward_code__, globals, locals)
        except Exception:
            if is_forwardref_format:
                return self
            raise

    def __eq__(self, other):
        if not isinstance(other, ForwardRef):
            return NotImplemented
        return (
            self.__forward_arg__ == other.__forward_arg__
            and self.__forward_module__ == other.__forward_module__
            and self.__forward_is_argument__ == other.__forward_is_argument__
            and self.__forward_is_class__ == other.__forward_is_class__
            and self.__owner__ == other.__owner__
        )

    def __hash__(self):
        return hash(
            (
                self.__forward_arg__,
                self.__forward_module__,
                self.__forward_is_argument__,
                self.__forward_is_class__,
            )
        )

    def __or__(self, other):
        return types.UnionType[self, other]

    def __ror__(self, other):
        return types.UnionType[other, self]

    def __repr__(self):
        extra = []
        if self.__forward_module__ is not None:
            extra.append(f", module={self.__forward_module__!r}")
        if self.__forward_is_class__:
            extra.append(", is_class=True")
        if self.__owner__ is not None:
            extra.append(f", owner={self.__owner__!r}")
        return f"ForwardRef({self.__resolved_str__!r}{''.join(extra)})"


def call_evaluate_function(evaluate, format, *, owner=None):
    return call_annotate_function(evaluate, format, owner=owner, _is_evaluate=True)


def call_annotate_function(annotate, format, *, owner=None, _is_evaluate=False):
    if format == Format.VALUE_WITH_FAKE_GLOBALS:
        raise ValueError("The VALUE_WITH_FAKE_GLOBALS format is for internal use only")
    try:
        return annotate(format)
    except NotImplementedError:
        pass
    if format == Format.STRING:
        try:
            annotate(Format.VALUE_WITH_FAKE_GLOBALS)
        except NotImplementedError:
            return annotations_to_string(annotate(Format.VALUE))
        except Exception:
            pass
        # FIXME phase 75: no _Stringifier; stringify the VALUE annotations.
        return annotations_to_string(annotate(Format.VALUE))
    if format == Format.FORWARDREF:
        try:
            result = annotate(Format.VALUE_WITH_FAKE_GLOBALS)
        except NotImplementedError:
            return annotate(Format.VALUE)
        except Exception:
            pass
        else:
            return result
        # FIXME phase 75: no _Stringifier; fall back to VALUE annotations.
        return annotate(Format.VALUE)
    if format == Format.VALUE:
        raise RuntimeError("annotate function does not support VALUE format")
    raise ValueError(f"Invalid format: {format!r}")


def get_annotate_from_class_namespace(obj):
    try:
        return obj["__annotate__"]
    except KeyError:
        return obj.get("__annotate_func__", None)


def _get_dunder_annotations(obj):
    try:
        ann = getattr(obj, "__annotations__")
    except AttributeError:
        return None
    if ann is None:
        return None
    if not isinstance(ann, dict):
        raise ValueError(f"{obj!r}.__annotations__ is neither a dict nor None")
    return ann


def _get_and_call_annotate(obj, format):
    annotate = getattr(obj, "__annotate__", None)
    if annotate is not None:
        ann = call_annotate_function(annotate, format, owner=obj)
        if not isinstance(ann, dict):
            raise ValueError(f"{obj!r}.__annotate__ returned a non-dict")
        return ann
    return None


def get_annotations(
    obj, *, globals=None, locals=None, eval_str=False, format=Format.VALUE
):
    if eval_str and format != Format.VALUE:
        raise ValueError("eval_str=True is only supported with format=Format.VALUE")
    match format:
        case Format.VALUE:
            ann = _get_dunder_annotations(obj)
            if ann is None:
                ann = _get_and_call_annotate(obj, format)
        case Format.FORWARDREF:
            try:
                ann = _get_dunder_annotations(obj)
            except Exception:
                ann = None
            else:
                if ann is not None:
                    return dict(ann)
            ann = _get_and_call_annotate(obj, format)
            if ann is None:
                ann = _get_dunder_annotations(obj)
        case Format.STRING:
            ann = _get_and_call_annotate(obj, format)
            if ann is not None:
                return dict(ann)
            ann = _get_dunder_annotations(obj)
            if ann is not None:
                return annotations_to_string(ann)
        case Format.VALUE_WITH_FAKE_GLOBALS:
            raise ValueError("The VALUE_WITH_FAKE_GLOBALS format is for internal use only")
        case _:
            raise ValueError(f"Unsupported format {format!r}")
    if ann is None:
        if isinstance(obj, type) or (callable(obj) and not isinstance(obj, ForwardRef)):
            return {}
        raise TypeError(f"{obj!r} does not have annotations")
    if not ann:
        return {}
    if not eval_str:
        return dict(ann)
    if globals is None or locals is None:
        if isinstance(obj, type):
            obj_globals = None
            module_name = getattr(obj, "__module__", None)
            if module_name:
                module = sys.modules.get(module_name, None)
                if module is not None:
                    obj_globals = getattr(module, "__dict__", None)
            obj_locals = dict(vars(obj))
            unwrap = obj
        elif isinstance(obj, types.ModuleType):
            obj_globals = getattr(obj, "__dict__")
            obj_locals = None
            unwrap = None
        elif callable(obj):
            obj_globals = getattr(obj, "__globals__", None)
            obj_locals = None
            unwrap = obj
        else:
            obj_globals = obj_locals = unwrap = None
        if unwrap is not None:
            while hasattr(unwrap, "__wrapped__"):
                unwrap = unwrap.__wrapped__
            if hasattr(unwrap, "__globals__"):
                obj_globals = unwrap.__globals__
        if globals is None:
            globals = obj_globals
        if locals is None:
            locals = obj_locals
    type_params = getattr(obj, "__type_params__", ())
    if type_params:
        if locals is None:
            locals = {}
        merged = {}
        for param in type_params:
            merged[param.__name__] = param
        merged.update(locals)
        locals = merged
    return {
        key: value if not isinstance(value, str)
        else eval(_rewrite_star_unpack(value), globals, locals)
        for key, value in ann.items()
    }


def type_repr(value):
    if isinstance(value, (type, types.FunctionType, types.BuiltinFunctionType)):
        module = getattr(value, "__module__", None)
        if module is None:
            obj = getattr(value, "__self__", None)
            if obj is not None:
                cls = obj if isinstance(obj, type) else type(obj)
                module = cls.__module__
        if module is None or module == "builtins":
            return value.__qualname__
        return f"{module}.{value.__qualname__}"
    if value is ...:
        return "..."
    return repr(value)


def annotations_to_string(annotations):
    return {
        n: t if isinstance(t, str) else type_repr(t)
        for n, t in annotations.items()
    }


def _rewrite_star_unpack(arg):
    if arg.lstrip().startswith("*"):
        return f"({arg},)[0]"
    else:
        return arg


_register_forward_ref_factory(ForwardRef)
del _register_forward_ref_factory
`

// init registers the module.
func init() {
	pytypes.RegisterModule(annotationlibModule)
}
