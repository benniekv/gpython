"""Differential probe for the minimal phase 57 annotationlib shim."""
import annotationlib
from annotationlib import Format, ForwardRef, get_annotations, call_annotate_function, call_evaluate_function, get_annotate_from_class_namespace, annotations_to_string, type_repr

def show(label, fn):
    try: print(label, "=>", repr(fn()))
    except Exception as e: print(label, "ERR", type(e).__name__, type(e).__name__ and str(e))

print("formats", [ (f.name, f.value, repr(f)) for f in (Format.VALUE, Format.VALUE_WITH_FAKE_GLOBALS, Format.FORWARDREF, Format.STRING) ])
print("format_int", isinstance(Format.VALUE, int), int(Format.STRING))
fr = ForwardRef("int")
print("fr", fr.__forward_arg__, repr(fr), fr.evaluate(), fr.evaluate(format=Format.STRING))
show("fr_bad", lambda: ForwardRef(3))
show("fr_eval_bad", lambda: ForwardRef("1 +").evaluate())
show("fr_undef", lambda: ForwardRef("UndefinedName").evaluate())
print("fr_eq", fr == ForwardRef("int"), fr == ForwardRef("str"), fr == 3, hash(fr) == hash(ForwardRef("int")))
print("fr_mod", repr(ForwardRef("T", module="__main__", is_class=True)))

x = 5
def func(a: int, b: "str") -> bool: return True
class C:
    c: int
    d: "C"
print("ann_func", get_annotations(func))
print("ann_func_eval", get_annotations(func, eval_str=True))
print("ann_cls", get_annotations(C), get_annotations(C, eval_str=True))
print("ann_cls_fwd", get_annotations(C, format=Format.FORWARDREF))
print("ann_cls_str", get_annotations(C, format=Format.STRING))
show("ann_badfmt", lambda: get_annotations(C, eval_str=True, format=Format.STRING))
show("ann_badobj", lambda: get_annotations(3))
show("ann_fr", lambda: get_annotations(ForwardRef("x")))
print("type_repr", type_repr(int), type_repr(C), type_repr(func), type_repr(...), type_repr("x"))
print("to_string", annotations_to_string({"a": int, "b": "C", "c": list[int]}))

def annotate(format):
    if format == Format.VALUE:
        return {"a": int, "b": "str"}
    raise NotImplementedError
print("call_ann_value", call_annotate_function(annotate, Format.VALUE))
print("call_ann_valfake", call_ann_value if False else call_annotate_function(annotate, Format.VALUE_WITH_FAKE_GLOBALS) if False else "skip")
print("class_ns", get_annotate_from_class_namespace({"__annotate__": annotate}) is annotate, get_annotate_from_class_namespace({}), get_annotate_from_class_namespace({"__annotate_func__": annotate}) is annotate)
def evaluate(format):
    if format == Format.VALUE:
        return "v"
    raise NotImplementedError
print("call_eval", call_evaluate_function(evaluate, Format.VALUE))
