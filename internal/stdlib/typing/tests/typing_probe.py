"""Differential probe for the phase 57 typing and _typing modules."""
import typing
import _typing

def show(label, fn):
    try: print(label, "=>", repr(fn()))
    except Exception as e: print(label, "ERR", type(e).__name__, str(e))

names = lambda m: sorted(n for n in dir(m) if n != "__builtins__")
print("dir__typing", len(names(_typing)), " ".join(names(_typing)))
print("dir_typing", len(names(typing)))
print("all_typing", len(typing.__all__), " ".join(typing.__all__))

T = typing.TypeVar("T")
T_cov = typing.TypeVar("T_cov", covariant=True)
T_bound = typing.TypeVar("T_bound", bound=int)
T_con = typing.TypeVar("T_con", int, str)
T_def = typing.TypeVar("T_def", default=int)
P = typing.ParamSpec("P")
P_def = typing.ParamSpec("P_def", default=...)
Ts = typing.TypeVarTuple("Ts")
print("tv", T.__name__, T.__module__, repr(T), T.__bound__, T.__constraints__, T.__covariant__, T.__contravariant__, T.__infer_variance__, T.__default__, T.has_default())
print("tv_cov", repr(T_cov), T_cov.__covariant__)
print("tv_bound", repr(T_bound), T_bound.__bound__, T_bound.has_default())
print("tv_con", repr(T_con), T_con.__constraints__)
print("tv_def", repr(T_def), T_def.__default__, T_def.has_default())
show("ps", lambda: (P.__name__, repr(P), P.__bound__, P.__covariant__, repr(P.__default__)))
show("tvt", lambda: (Ts.__name__, repr(Ts), Ts.__bound__, Ts.__covariant__, repr(Ts.__default__)))
print("args", repr(P.args), P.args.__origin__ is P, type(P.args).__name__, type(P.args).__module__)
print("kwargs", repr(P.kwargs), P.kwargs.__origin__ is P, type(P.kwargs).__name__)
print("args_eq", P.args == P.args, P.args != P.kwargs, P.args == P.kwargs)
show("args_hash", lambda: hash(P.args))
show("kwargs_hash", lambda: hash(P.kwargs))
show("tv_biv", lambda: typing.TypeVar("X", covariant=True, contravariant=True))
show("ps_biv", lambda: typing.ParamSpec("X", covariant=True, contravariant=True))
show("tvt_biv", lambda: typing.TypeVarTuple("X", covariant=True, contravariant=True))
show("tv_dup_bad", lambda: typing.TypeVar("X", int))
show("tv_both_bad", lambda: typing.TypeVar("X", int, bound=str))

print("union", repr(typing.Union[int, str]), typing.Union[int, str].__origin__ is typing.Union, typing.Union[int, str] == typing.Union[str, int])
print("union_one", repr(typing.Union[int]))
u = typing.Union["Foo", int]
print("union_fwd", repr(u), type(u.__args__[0]).__name__)
print("optional", repr(typing.Optional[int]), typing.Optional[int] == typing.Union[int, None])
print("literal", repr(typing.Literal[1, "a", True]), typing.get_args(typing.Literal[1, "a", True]))

print("generic", typing.Generic, typing.Generic is _typing.Generic, typing.Generic.__module__)
class G(typing.Generic[T]):
    pass
print("G", G[int], G[int].__origin__ is G, G[int].__args__, G.__parameters__, G[int].__mro_entries__((G[int],)))
class Proto(typing.Protocol):
    x: int
    def f(self) -> int: ...
@typing.runtime_checkable
class RProto(typing.Protocol):
    def close(self) -> None: ...
class Impl:
    def close(self): pass
print("proto", typing.is_protocol(Proto), typing.is_protocol(RProto), typing.is_protocol(Impl))
print("rproto", isinstance(Impl(), RProto), isinstance(1, RProto), issubclass(Impl, RProto))
print("proto_members", sorted(typing.get_protocol_members(Proto)), sorted(typing.get_protocol_members(RProto)))
show("proto_inst", lambda: Proto())
print("supports", isinstance(1, typing.SupportsInt), isinstance("x", typing.SupportsInt), isinstance(1, typing.SupportsIndex))
print("callable", repr(typing.Callable[[int, str], bool]), typing.get_args(typing.Callable[[int, str], bool]))
print("callable_ps", repr(typing.Callable[P, int]), typing.get_args(typing.Callable[P, int]))
print("get_origin", typing.get_origin(typing.List[int]), typing.get_origin(typing.Union[int, str]), typing.get_origin(int))
print("get_args", typing.get_args(typing.List[int]), typing.get_args(typing.Tuple[int, ...]), typing.get_args(int))

class NT(typing.NamedTuple):
    a: int
    b: str = "z"
nt = NT(1)
print("namedtuple", repr(nt), NT._fields, NT._field_defaults, nt._asdict(), nt._replace(b="q"))
print("namedtuple_typed", typing.NamedTuple("NTT", [("x", int), ("y", str)])(1, "u"))
print("tuple_generic", repr(typing.NamedTuple("NTT", [("x", int)])._field_types) if hasattr(typing.NamedTuple("NTT", [("x", int)]), "_field_types") else "no")
class TD(typing.TypedDict):
    a: int
    b: typing.NotRequired[str]
print("td", TD.__annotations__, TD.__total__, TD.__required_keys__, TD.__optional_keys__, typing.is_typeddict(TD), typing.is_typeddict(dict))
print("td_repr", repr(TD(a=1)))
print("td_sub", typing.TypedDict("Sub", {"x": int}, total=False).__required_keys__, typing.TypedDict("Sub", {"x": int}, total=False).__optional_keys__)
print("newtype", repr(typing.NewType("UserId", int)), typing.NewType("UserId", int)(5), typing.NewType("UserId", int).__supertype__)
print("newtype_attrs", typing.NewType("U2", str).__name__, typing.NewType("U2", str).__qualname__, typing.NewType("U2", str).__module__)

print("alias_stmt", end=" ")
type MyAlias[U] = list[U]
print(repr(MyAlias), MyAlias.__name__, MyAlias.__module__, MyAlias.__type_params__, repr(MyAlias[int]), MyAlias.__value__)
XD = typing.TypeAliasType("XT", int)
print("alias_ctor", repr(XD), XD.__name__, XD.__qualname__, XD.__module__, XD.__value__, XD.__type_params__, XD.__parameters__)
show("alias_sub_bad", lambda: XD[int])
print("alias_sub", repr(MyAlias[int]), typing.get_origin(MyAlias[int]), typing.get_args(MyAlias[int]))

class GC[T]: pass
class GP[**P]: pass
class GT[*Ts]: pass
print("pep695", GC.__type_params__, GC[int], GC[int].__args__, type(GC[int]).__module__, type(GC[int]).__name__)
print("pep695_ps", GP.__parameters__, GP[[int, str]], GP[[int, str]].__args__)
print("pep695_tvt", GT.__parameters__, GT[int, str], GT[int, str].__args__)
print("star_unpack", repr(typing.Generic[*Ts]), tuple[*Ts])
def gfunc[T](x: T) -> T: return x
print("gen_func", gfunc.__type_params__, typing.get_type_hints(gfunc), gfunc(3))

def annf(x: int, y: "str") -> bool: return True
print("get_type_hints_fn", typing.get_type_hints(annf))
class AnnC:
    a: int
    b: "str"
    def m(self) -> float: return 1.0
print("get_type_hints_cls", typing.get_type_hints(AnnC), typing.get_type_hints(AnnC.m))
print("fp", typing.ForwardRef("int").__forward_arg__, typing.ForwardRef("int").evaluate())
show("fr_bad", lambda: typing.ForwardRef(3))
show("eval_fwd", lambda: typing.evaluate_forward_ref(typing.ForwardRef("int"), globals=globals(), locals=locals()))

print("special", repr(typing.Any), repr(typing.Final[int]), repr(typing.ClassVar[int]), repr(typing.Annotated[int, "m"]), typing.get_origin(typing.Annotated[int, "m"]), typing.get_args(typing.Annotated[int, "m"]))
print("literalstring", repr(typing.LiteralString), repr(typing.Never), repr(typing.NoReturn), repr(typing.Self), repr(typing.TypeAliasType))
print("typeddict_forms", repr(typing.Required[int]), repr(typing.NotRequired[int]), repr(typing.ReadOnly[int]))
print("reveal_assert", typing.assert_type(1, int), typing.cast(int, "x"))
show("never", lambda: typing.assert_never(1))
show("overload_missing", lambda: typing.get_overloads())
@typing.overload
def ov(x: int) -> int: ...
@typing.overload
def ov(x: str) -> str: ...
print("overloads", len(typing.get_overloads(ov)), typing.overload is typing.overload)
typing.clear_overloads()
print("overloads_clear", len(typing.get_overloads(ov)))
@typing.final
def fin(): pass
print("final", fin.__name__, getattr(fin, "__final__", False))
print("final_cls", getattr(typing.final(type("Fin", (), {})), "__final__", False))
print("dataclass_transform", getattr(typing.dataclass_transform(), "__dataclass_transform__", None))
print("typealias_form", typing.TypeAlias, typing.TypeAliasType)
print("no_type_check", getattr(typing.no_type_check(type("NC", (), {})), "__no_type_check__", False))
print("typevar_dunder", T.__class__, type(T).__name__, type(T).__module__)
print("paramspec_class", type(P).__name__, type(P).__module__, type(P.args).__name__, type(P.args).__module__)
print("tvt_class", type(Ts).__name__, type(Ts).__module__, type(XD).__name__, type(XD).__module__)
