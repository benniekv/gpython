"""Differential probe for phase 56 abc and _abc against CPython 3.15.3.

Covers abstractmethod/classmethod/staticmethod/property, ABCMeta class
creation, abstract instantiation errors, register virtual subclasses,
__instancecheck__/__subclasscheck__, __subclasshook__, update_abstractmethods,
_get_dump and the immutable-class _abc_init error. Golden generated from
python3.15 (CPython 3.15.3).
"""

import abc, _abc

def show(label, fn):
    try:
        v = fn()
        print(label, repr(v))
    except Exception as e:
        print(label, type(e).__name__, str(e))

class A(abc.ABC):
    @abc.abstractmethod
    def f(self):
        pass
    @abc.abstractclassmethod
    def cm(cls):
        pass
    @abc.abstractstaticmethod
    def sm():
        pass
    @abc.abstractproperty
    def p(self):
        pass

show("A am", lambda: sorted(A.__abstractmethods__))
show("A inst", lambda: A())
class B(A):
    def f(self):
        return 1
    @classmethod
    def cm(cls):
        return "cm"
    @staticmethod
    def sm():
        return "sm"
    @property
    def p(self):
        return "p"
show("B am", lambda: sorted(B.__abstractmethods__))
show("B f", lambda: B().f())
show("B cm", lambda: B.cm())
show("B sm", lambda: B.sm())
show("B p", lambda: B().p)
class C:
    pass
t0 = abc.get_cache_token()
show("register ret", lambda: abc.ABCMeta.register(A, C) is C)
show("token changed", lambda: abc.get_cache_token() != t0)
show("isinstance C", lambda: isinstance(C(), A))
show("issubclass C", lambda: issubclass(C, A))
show("inst check direct", lambda: _abc._abc_instancecheck(A, C()))
show("sub check direct", lambda: _abc._abc_subclasscheck(A, C))
show("dump lens", lambda: tuple(len(x) if isinstance(x, (set, list)) else type(x).__name__ for x in _abc._get_dump(A)))
class H(abc.ABC):
    @classmethod
    def __subclasshook__(cls, C):
        if cls is H and hasattr(C, "quack"):
            return True
        return NotImplemented
class Duck:
    def quack(self):
        return "q"
show("hook sub", lambda: issubclass(Duck, H))
show("hook inst", lambda: isinstance(Duck(), H))
show("abstract property class", lambda: (abc.abstractproperty.__name__, isinstance(A.__dict__["p"], abc.abstractproperty)))
class D(abc.ABC):
    def g(self):
        pass
show("D before", lambda: sorted(D.__abstractmethods__))
D.__abstractmethods__ = frozenset({"g"})
show("D set", lambda: sorted(D.__abstractmethods__))
show("update ret", lambda: abc.update_abstractmethods(D) is D)
show("D after", lambda: sorted(D.__abstractmethods__))
show("register bad", lambda: abc.ABCMeta.register(A, 42))
show("init bad", lambda: _abc._abc_init(42))
show("init type", lambda: _abc._abc_init(int) or "done")

_abc._reset_registry(A)
show("after reset sub", lambda: _abc._abc_subclasscheck(A, C))
show("after reset inst", lambda: isinstance(C(), A))
_abc._reset_caches(A)
show("after reset caches", lambda: tuple(type(x).__name__ for x in _abc._get_dump(A)[:3]))
show("register again", lambda: abc.ABCMeta.register(A, C) is C)
show("cache token type", lambda: type(abc.get_cache_token()).__name__)
