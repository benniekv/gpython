"""Differential probe for the phase 57 dataclasses module."""
import dataclasses, typing

def show(label, fn):
    try: print(label, "=>", repr(fn()))
    except Exception as e: print(label, "ERR", type(e).__name__, str(e))

def show_type(label, fn):
    try: print(label, "=>", repr(fn()))
    except Exception as e: print(label, "ERR", type(e).__name__)

print("dir_count", len(sorted(n for n in dir(dataclasses) if n != "__builtins__")))
print("all", sorted(dataclasses.__all__))

@dataclasses.dataclass
class Point:
    x: int
    y: int = 2
p = Point(1)
print("repr", repr(p), "eq", p == Point(1, 2), p == Point(2, 1))
print("fields", [f.name for f in dataclasses.fields(Point)])
print("asdict", dataclasses.asdict(p), "astuple", dataclasses.astuple(p))
print("replace", dataclasses.replace(p, y=5))
print("is_dc", dataclasses.is_dataclass(Point), dataclasses.is_dataclass(p), dataclasses.is_dataclass(int))
show_type("replace_bad", lambda: dataclasses.replace(p, z=1))
print("Field_attrs", [a for a in ("name","type","default","default_factory","init","repr","hash","compare","metadata","kw_only","doc","_field_type") if hasattr(dataclasses.fields(Point)[0], a)])
print("field_repr", repr(dataclasses.fields(Point)[1]))
print("field_sig", dataclasses.field.__code__.co_varnames[:6])

@dataclasses.dataclass
class WithDefault:
    items: list = dataclasses.field(default_factory=list)
    n: int = dataclasses.field(default=3)
w1 = WithDefault(); w2 = WithDefault()
w1.items.append(1)
print("factory", w1, w2, w1.items is w2.items)
print("field_default", dataclasses.fields(WithDefault)[0].default_factory is list)

@dataclasses.dataclass(frozen=True)
class Frozen:
    a: int
f = Frozen(3)
print("frozen", f, hash(f) == hash(Frozen(3)))
show("frozen_set", lambda: setattr(f, "a", 4))

@dataclasses.dataclass(order=True)
class Ord:
    a: int
print("order", Ord(1) < Ord(2), Ord(2) >= Ord(1))

@dataclasses.dataclass
class Base:
    a: int = 1
@dataclasses.dataclass
class Child(Base):
    b: int = 2
print("inherit", Child(), [f.name for f in dataclasses.fields(Child)])

@dataclasses.dataclass(kw_only=True)
class KW:
    a: int = 1
    b: int = 2
print("kwonly", KW(b=4), [f.kw_only for f in dataclasses.fields(KW)])
show_type("kwonly_pos", lambda: KW(1))

@dataclasses.dataclass(slots=True)
class Slotted:
    a: int = 1
    b: str = "x"
s = Slotted(2, "y")
print("slots", repr(s), Slotted.__slots__)

@dataclasses.dataclass(init=False)
class NoInit:
    a: int = 1
print("noinit", NoInit())


@dataclasses.dataclass
class Post:
    a: int = 1
    b: int = 0
    def __post_init__(self):
        self.b = self.a * 2
print("post", Post(4), [f.name for f in dataclasses.fields(Post)])

@dataclasses.dataclass
class ClassVarTest:
    x: typing.ClassVar[int] = 1
    y: int = 2
print("classvar", [f.name for f in dataclasses.fields(ClassVarTest)], ClassVarTest.x)

@dataclasses.dataclass
class InitVarTest:
    x: dataclasses.InitVar[int]
    y: int = 0
    def __post_init__(self, x): self.y = x + 1
print("initvar", InitVarTest(4), [f.name for f in dataclasses.fields(InitVarTest)])

@dataclasses.dataclass
class Meta:
    x: int = dataclasses.field(default=1, metadata={"k": "v"}, compare=False, repr=False)
print("meta", dict(dataclasses.fields(Meta)[0].metadata), repr(Meta()))

M = dataclasses.make_dataclass("M", ["a", ("b", int, 2)])
print("make_dc", M(1), [f.name for f in dataclasses.fields(M)])
M2 = dataclasses.make_dataclass("M2", [("a", int, dataclasses.field(default=4))])
print("make_dc_field", M2(), M2.__dataclass_fields__["a"].default)
print("KW_ONLY", dataclasses.KW_ONLY, isinstance(dataclasses.KW_ONLY, object))
print("MISSING_repr", repr(dataclasses.MISSING))
print("FrozenInstanceError_base", dataclasses.FrozenInstanceError.__mro__[1].__name__)
print("is_dataclass_instance", dataclasses.is_dataclass(Point), dataclasses.is_dataclass(Point(1)))
