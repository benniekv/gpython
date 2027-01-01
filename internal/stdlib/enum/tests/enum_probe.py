"""Differential probe for phase 56 enum against CPython 3.15.3.

Covers Enum, IntEnum, StrEnum, Flag, IntFlag, auto, unique, _missing_,
properties, methods, aliases, members and iteration. The enum module is the
carried Lib/enum.py source. Golden generated from python3.15 (CPython 3.15.3).
"""

import enum

def show(label, fn):
    try:
        v = fn()
        print(label, repr(v))
    except Exception as e:
        print(label, type(e).__name__, str(e))

class Color(enum.Enum):
    RED = 1
    GREEN = 2
    BLUE = 3

print("members", [(m.name, m.value) for m in Color])
print("lookup", Color.RED, Color(2), Color["BLUE"])
show("missing", lambda: Color(4))
show("keyerror", lambda: Color["NOPE"])
print("contains", Color.RED in Color, 'RED' in Color, 'X' in Color)
print("len", len(Color), list(Color), list(Color.__members__))
print("dict names", sorted(k for k in Color.__dict__ if not k.startswith('__')))
print("repr str", repr(Color.RED), str(Color.RED))
print("eq", Color.RED is Color(1), Color.RED == Color.RED, Color.RED == 1, Color.RED != Color.GREEN)
print("hash", hash(Color.RED) == hash(Color(1)))
print("value name", Color.RED.value, Color.RED.name)
show("setattr", lambda: setattr(Color.RED, 'name', 'X'))
def subclass():
    class Color2(Color):
        pass
    return list(Color2)
show("subclass members", subclass)

@enum.unique
class U(enum.Enum):
    A = 1
    B = 2
show("unique ok", lambda: (U.A.value, U.B.value))
def dup():
    @enum.unique
    class D(enum.Enum):
        A = 1
        B = 1
    return D
show("unique dup", dup)

class Auto(enum.Enum):
    A = enum.auto()
    B = enum.auto()
print("auto", Auto.A.value, Auto.B.value)
class AutoInt(enum.IntEnum):
    A = enum.auto()
    B = enum.auto()
print("auto int", AutoInt.A.value, AutoInt.B.value)

class I(enum.IntEnum):
    A = 1
    B = 2
print("intenum", int(I.A), I.A + 1, 1 + I.A, I.A < I.B, I.A == 1, 1 == I.A, I.A in (1,2))
print("intenum str", str(I.A), repr(I.A), f"{I.A:d}")
class S(enum.StrEnum):
    X = 'x'
    Y = enum.auto()
print("strenum", S.X.value, S.Y.value, str(S.X), S.X == 'x', 'x' == S.X, repr(S.X))
print("strenum str", S.X.upper(), S.X + 'z')

class F(enum.Flag):
    R = 1
    W = 2
    X = 4
RW = F.R | F.W
print("flag", repr(RW), RW.value, list(RW), F.R in RW, F.X in RW, len(F), list(F))
print("flag ops", repr(RW & F.W), repr(RW ^ F.W), repr(~F.R))
def _flag_or_err():
    try:
        return repr(F.R | 8)
    except Exception as e:
        return type(e).__name__
show("flag or int", _flag_or_err)
class IF(enum.IntFlag):
    A = 1
    B = 2
    C = 4
print("intflag", int(IF.A|IF.B), repr(IF.A|IF.B), IF.A|IF.B == 3)
print("flag boundary", F.R.__class__.__name__)
class FB(enum.Flag, boundary=enum.CONFORM):
    A = 1
    B = 2
def _conform_err():
    try:
        return repr(FB.A | 4)
    except Exception as e:
        return type(e).__name__
show("conform", _conform_err)

class WithProp(enum.Enum):
    A = 1
    @property
    def doubled(self):
        return self.value * 2
print("property", WithProp.A.doubled)
show("property class", lambda: type(WithProp.doubled).__name__)

class WithMethod(enum.Enum):
    A = 1
    def hello(self):
        return "hi " + self.name
print("method", WithMethod.A.hello())

class Missing(enum.Enum):
    A = 1
    @classmethod
    def _missing_(cls, value):
        if value == 99:
            return cls.A
        return None
print("missing hook", Missing(99))
print("forbid", enum.EnumCheck.NAMED_FLAGS, enum.EnumCheck.UNIQUE)
print("verification", enum.verify)

class Doc(enum.Enum):
    "class doc"
    A = 1
    "member doc"
print("docs", Doc.__doc__, Doc.A.__doc__)

class WithAlias(enum.Enum):
    A = 1
    ALIAS = 1
    B = 2
print("alias", list(WithAlias), WithAlias.ALIAS is WithAlias.A, WithAlias.__members__)

print("type names", type(Color).__name__, type(Color.RED).__name__, Color.__name__, Color.__module__ if False else 'skip')
print("enum type base", Color.__mro__[0].__name__, Color.__bases__[0].__name__)
print("flag iter", [m.name for m in F], F.__members__)
