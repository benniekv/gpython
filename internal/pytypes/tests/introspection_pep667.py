# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 36: PEP 667 locals() snapshots and
# FrameLocalsProxy, plus the __static_attributes__ and __firstlineno__ class
# attributes. The golden file is generated from CPython 3.15.2 and verified
# byte-identical under CPython 3.15.3 and bin/gpython. sys._getframe is not
# available in gpython (its stub raises NotImplementedError), so the frame
# proxy is reached through a traceback's tb_frame.f_locals.

def show(label, fn):
    try:
        print(label, "=>", repr(fn()))
    except Exception as e:
        print(label, "!!", type(e).__name__, str(e))

# --- PEP 667: locals() is an independent snapshot in function scopes

def f1():
    x = 1
    l = locals()
    l['x'] = 2
    a = x
    b = l['x']
    return a, b, l is locals()
print("f1", f1())

def f2():
    x = 1
    l = locals()
    l['x'] = 2
    return x, l['x']
print("f2", f2())

def f3():
    x = 1
    l = locals()
    l['y'] = 9
    return 'y' in locals(), locals()
print("f3", f3())

def f4():
    x = 1
    l = locals()
    l['y'] = 9
    return l
print("f4", f4())

def f5():
    x = 1
    l = locals()
    del l['x']
    return x
print("f5", f5())

def f6():
    x = 1
    l = locals()
    x = 2
    return l['x'], locals()['x'], l == {'x': 2}
print("f6", f6())

def f7():
    x = 1
    l1 = locals()
    x = 2
    l2 = locals()
    return l1 is l2, l1 == l2, l1['x'], l2['x']
print("f7", f7())

def f8():
    l = locals()
    try:
        return l['x']
    except Exception as e:
        return type(e).__name__
print("f8", f8())

def f9():
    x = 1
    d = vars()
    d['x'] = 2
    return x, d is vars(), d is locals()
print("f9", f9())

def f10(a, b=2):
    c = 3
    return list(locals().keys())
print("f10", f10(1))

# --- module and class scopes return the live namespace

mx = 1
ml = locals()
ml['mx'] = 2
print("module", mx, ml is globals(), ml['mx'])
mx = 3

class ClassScope:
    y = 1
    lc = locals()
    lc['y'] = 2
    after = y
print("class_scope", ClassScope.after, ClassScope.lc['y'], ClassScope.y)

class TraceClassScope:
    a = 1
    try:
        raise ValueError
    except ValueError as e:
        fl = e.__traceback__.tb_frame.f_locals
        print("class_fl", type(fl).__name__, fl is locals())
        fl['a'] = 2
        after = a
print("class_trace", TraceClassScope.after, TraceClassScope.a)

# --- comprehensions, eval and exec with implicit namespaces

def f11():
    x = 1
    return [locals() for i in range(2)]
print("f11", f11())

def f12():
    x = 1
    return [locals().get('x') for i in range(2)]
print("f12", f12())

def f13():
    x = 1
    d = locals()
    exec("x = 5", None, d)
    return x, d['x']
print("f13", f13())

def f14():
    x = 1
    return eval("x"), eval("locals()['x']")
print("f14", f14())

def f15():
    x = 1
    exec("x = 5")
    return x
print("f15", f15())

def f16():
    x = 1
    return eval("(x := 5)"), x
print("f16", f16())

# --- PEP 667: FrameLocalsProxy through traceback.tb_frame.f_locals

def proxy_repr_basic():
    x = 1
    y = 2
    try:
        raise ValueError
    except ValueError as e:
        fl = e.__traceback__.tb_frame.f_locals
        print("proxy_repr", repr(fl))
        print("proxy_str", str(fl))

def proxy_basic():
    x = 1
    y = 2
    try:
        raise ValueError
    except ValueError as e:
        fr = e.__traceback__.tb_frame
        fl = fr.f_locals
        print("proxy_type", type(fl).__name__, type(fl).__module__)
        print("proxy_keys", sorted(k for k in fl if k not in ('e', 'fr', 'fl')))
        print("proxy_len_extra", len(fl) - len([k for k in fl if k not in ('e', 'fr', 'fl')]))
        ks = fl.keys()
        vs = fl.values()
        its = fl.items()
        print("proxy_views", type(ks).__name__, type(vs).__name__, type(its).__name__)
        print("proxy_view_keys", sorted(k for k in ks if k not in ('e', 'fr', 'fl', 'ks', 'vs', 'its')))
        fl['x'] = 5
        print("proxy_write", x, fl['x'])
        fl['extra'] = 7
        print("proxy_extra", 'extra' in locals(), locals().get('extra'), fl.get('extra'))
        print("proxy_get", fl.get('x'), fl.get('missing'), fl.get('missing', 42))
        print("proxy_setdefault", fl.setdefault('x', 99), x)
        print("proxy_setdefault_new", fl.setdefault('sd', 11), 'sd' in locals())
        fl.update({'x': 8, 'up': 12})
        print("proxy_update", x, fl['up'], 'up' in locals())
        show("proxy_pop_fast", lambda: fl.pop('x'))
        show("proxy_pop_fast_default", lambda: fl.pop('x', 'd'))
        print("proxy_pop_extra", fl.pop('up'))
        show("proxy_pop_missing", lambda: fl.pop('nope'))
        print("proxy_pop_missing_default", fl.pop('nope', 'gone'))
        show("proxy_del_fast", lambda: fl.__delitem__('x'))
        print("proxy_del_extra", fl.__delitem__('extra'))
        show("proxy_del_missing", lambda: fl.__delitem__('nope'))
        show("proxy_get_missing", lambda: fl['nope'])
        c = fl.copy()
        print("proxy_copy", type(c).__name__, c['x'], c['sd'])
        print("proxy_eq", fl == fl, fl == fr.f_locals, fl == {'x': 8})
        print("proxy_ne", fl != {'x': 8})
        or_res = fl | {'z': 1}
        print("proxy_or", type(or_res).__name__, or_res['z'], or_res['x'])
        ror_res = {'z': 1} | fl
        print("proxy_ror", type(ror_res).__name__, ror_res['z'], ror_res['x'])
        fl |= {'r': 2}
        print("proxy_ior", 'r' in locals(), fl['r'])
        fl[1] = 'one'
        print("proxy_intkey", fl[1], fl.get(1), 1 in fl)
        show("proxy_del_intkey", lambda: fl.__delitem__(1))
        show("proxy_pop_intkey", lambda: fl.pop(1, 'gone'))
        show("proxy_unhashable", lambda: fl.__setitem__([1], 2))
        print("proxy_truth", "T" if fl else "F")
        print("proxy_dir", [n for n in dir(fl) if not n.startswith('__')])
        show("proxy_attr_missing", lambda: fl.clear)
        show("proxy_keys_bad", lambda: fl.keys(1))
        show("proxy_get_bad", lambda: fl.get())
        show("proxy_update_bad", lambda: fl.update(None))
        show("proxy_copy_bad", lambda: fl.copy(1))

def proxy_closure():
    x = 1
    def inner():
        return x
    try:
        raise ValueError
    except ValueError as e:
        fl = e.__traceback__.tb_frame.f_locals
        fl['x'] = 9
        print("closure_write", x, inner())
        show("closure_del", lambda: fl.__delitem__('x'))

def proxy_exec():
    x = 1
    try:
        raise ValueError
    except ValueError as e:
        fl = e.__traceback__.tb_frame.f_locals
        exec("x = 5", None, fl)
        print("proxy_exec_write", x, fl['x'])
        exec("y = 7", None, fl)
        print("proxy_exec_extra", 'y' in locals(), locals().get('y'))
        print("proxy_eval_read", eval("x + 1", None, fl))
        eval("(z := 10)", None, fl)
        print("proxy_eval_walrus", 'z' in locals(), locals().get('z'))

proxy_repr_basic()
proxy_basic()
proxy_closure()
proxy_exec()

# --- class introspection: __static_attributes__ and __firstlineno__

class Empty:
    pass

class Simple:
    def __init__(self):
        self.a = 1
        self.b = 2
        self.a = 3

class OtherReceiver:
    def m(this):
        this.aa = 1

class Assigned:
    def m(self):
        self.x = 1
        x.y = 2
        obj.self = 3
        self.arr[3] = 4
        del self.removed

class AugAssign:
    def m(self):
        self.x += 1

class NestedFunction:
    def m(self):
        self.a = 1
        def inner():
            self.b = 2
            other.c = 3

class NestedClass:
    class In:
        def q(self):
            self.innerattr = 1
    def m(self):
        self.outer = 1

class ClassMethodArg:
    @classmethod
    def c(cls):
        cls.cls_attr = 1

class AsyncMethod:
    async def m(self):
        self.async_attr = 1

class PropertyMethod:
    @property
    def p(self):
        self.prop_attr = 1
        return 1

class MultiAssign:
    def m(self):
        self.a = self.b = 1

class Override:
    __static_attributes__ = ('manual',)
    __firstlineno__ = 999
    def m(self):
        self.a = 1

class BodyOnly:
    __static_attributes__ = ('manual',)

class Parent:
    def m(self):
        self.par = 1

class Child(Parent):
    def n(self):
        self.chi = 1

class Outer:
    class Inner:
        def m(self):
            self.inn = 1

print("static_empty", Empty.__static_attributes__)
print("static_types", type(Empty.__static_attributes__).__name__, type(Empty.__firstlineno__).__name__)
print("static_simple", Simple.__static_attributes__)
print("static_other", OtherReceiver.__static_attributes__)
print("static_assigned", Assigned.__static_attributes__)
print("static_aug", AugAssign.__static_attributes__)
print("static_nested_fn", NestedFunction.__static_attributes__)
print("static_nested_class", NestedClass.__static_attributes__, NestedClass.In.__static_attributes__)
print("static_classmethod", ClassMethodArg.__static_attributes__)
print("static_async", AsyncMethod.__static_attributes__)
print("static_property", PropertyMethod.__static_attributes__)
print("static_multi", MultiAssign.__static_attributes__)
print("static_override", Override.__static_attributes__, Override.__firstlineno__)
print("static_bodyonly", BodyOnly.__static_attributes__)
print("static_child", Parent.__static_attributes__, Child.__static_attributes__)
print("static_outer", Outer.__static_attributes__, Outer.Inner.__static_attributes__)

D = type('D', (), {'__module__': 'demo'})
print("type_absent", hasattr(D, '__static_attributes__'), hasattr(D, '__firstlineno__'))
E = type('E', (), {'__module__': 'demo', '__firstlineno__': 5, '__static_attributes__': ('x',)})
print("type_present", E.__firstlineno__, E.__static_attributes__)

class SetAttrs:
    def m(self):
        self.z = 1
SetAttrs.__firstlineno__ = 77
SetAttrs.__static_attributes__ = ('q',)
print("set_attrs", SetAttrs.__firstlineno__, SetAttrs.__static_attributes__)
show("del_first", lambda: (delattr(SetAttrs, '__firstlineno__'), hasattr(SetAttrs, '__firstlineno__')))
show("del_static", lambda: (delattr(SetAttrs, '__static_attributes__'), hasattr(SetAttrs, '__static_attributes__')))

class ModuleReset:
    pass
ModuleReset.__module__ = 'changed'
print("module_reset", ModuleReset.__module__, hasattr(ModuleReset, '__firstlineno__'))

def deco(c):
    return c

@deco
@deco
class Decorated:
    pass

class LineDoc:
    """doc"""
print("line_doc", LineDoc.__firstlineno__, repr(LineDoc.__doc__))

class Single: pass

def make_local():
    class Local:
        pass
    return Local
LocalClass = make_local()
print("firstlineno_relative", Decorated.__firstlineno__ < LineDoc.__firstlineno__,
      Single.__firstlineno__ < LocalClass.__firstlineno__, LocalClass.__firstlineno__)

class MultiLine(
    object,
):
    pass
print("multiline", MultiLine.__firstlineno__)

class Annotated:
    a: int = 1
    def m(self):
        self.b = 2
print("annotated", Annotated.__static_attributes__, Annotated.__firstlineno__)

doc = "finished"
