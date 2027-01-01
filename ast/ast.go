// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ast

// FIXME make base AstNode with position in
// also keep a list of children in the parent node to simplify walking the tree?

import (
	"fmt"

	"github.com/go-python/gpython/internal/pytypes"
)

type Identifier pytypes.String
type String pytypes.String
type Object pytypes.Object
type Singleton pytypes.Object

// Definitions originally made with python3 asdl_go.py Python.asdl then edited by hand
//
// Taking some inspiration from http://golang.org/src/pkg/go/ast/ast.go

// There are 5 main classes of Node
// ModBase - which type of thing are we parsing
// StmtBase - statements
// ExprType - expressions
// SliceBaseType - slices

// All node types implement the Ast interface
type Ast interface {
	pytypes.Object
	GetLineno() int
	GetColOffset() int
}

// All ModBase nodes implement the Mod interface
type Mod interface {
	Ast
	modNode()
}

// All StmtBase nodes implement the Stmt interface
type Stmt interface {
	Ast
	stmtNode()
}

// All ExprBase notes implement the Expr interface
type Expr interface {
	Ast
	exprNode()
}

// All SliceBase nodes implement the Slicer interface
type Slicer interface {
	Ast
	sliceNode()
}

// Position in the parse tree
type Pos struct {
	Lineno    int
	ColOffset int
}

func (o *Pos) GetLineno() int    { return o.Lineno }
func (o *Pos) GetColOffset() int { return o.ColOffset }

// Base AST node
type AST struct {
	Pos
}

// ------------------------------------------------------------
// Constant
// ------------------------------------------------------------

type ExprContext int

const (
	Load = ExprContext(iota + 1)
	Store
	Del
	AugLoad
	AugStore
	Param
)

func (o ExprContext) String() string {
	switch o {
	case Load:
		return "Load()"
	case Store:
		return "Store()"
	case Del:
		return "Del()"
	case AugLoad:
		return "AugLoad()"
	case AugStore:
		return "AugStore()"
	case Param:
		return "Param()"
	}
	return fmt.Sprintf("UnknownExprContext(%d)", o)
}

type BoolOpNumber int

const (
	And = BoolOpNumber(iota + 1)
	Or
)

func (o BoolOpNumber) String() string {
	switch o {
	case And:
		return "And()"
	case Or:
		return "Or()"
	}
	return fmt.Sprintf("UnknownBoolOpNumber(%d)", o)
}

type OperatorNumber int

const (
	Add = OperatorNumber(iota + 1)
	Sub
	Mult
	Div
	Modulo
	Pow
	LShift
	RShift
	BitOr
	BitXor
	BitAnd
	FloorDiv
	// MatMult is the '@' operator, module-level at() in Python 3.5. The
	// carried Python.asdl predates it; it is appended so the existing
	// operator numbers do not shift (phase 55).
	MatMult
)

func (o OperatorNumber) String() string {
	switch o {
	case Add:
		return "Add()"
	case Sub:
		return "Sub()"
	case Mult:
		return "Mult()"
	case Div:
		return "Div()"
	case Modulo:
		return "Mod()"
	case Pow:
		return "Pow()"
	case LShift:
		return "LShift()"
	case RShift:
		return "RShift()"
	case BitOr:
		return "BitOr()"
	case BitXor:
		return "BitXor()"
	case BitAnd:
		return "BitAnd()"
	case FloorDiv:
		return "FloorDiv()"
	case MatMult:
		return "MatMult()"
	}
	return fmt.Sprintf("UnknownOperatorNumber(%d)", o)
}

type UnaryOpNumber int

const (
	Invert = UnaryOpNumber(iota + 1)
	Not
	UAdd
	USub
)

func (o UnaryOpNumber) String() string {
	switch o {
	case Invert:
		return "Invert()"
	case Not:
		return "Not()"
	case UAdd:
		return "UAdd()"
	case USub:
		return "USub()"
	}
	return fmt.Sprintf("UnknownUnaryOpNumber(%d)", o)
}

type CmpOp int

const (
	Eq = CmpOp(iota + 1)
	NotEq
	Lt
	LtE
	Gt
	GtE
	Is
	IsNot
	In
	NotIn
)

func (o CmpOp) String() string {
	switch o {
	case Eq:
		return "Eq()"
	case NotEq:
		return "NotEq()"
	case Lt:
		return "Lt()"
	case LtE:
		return "LtE()"
	case Gt:
		return "Gt()"
	case GtE:
		return "GtE()"
	case Is:
		return "Is()"
	case IsNot:
		return "IsNot()"
	case In:
		return "In()"
	case NotIn:
		return "NotIn()"
	}
	return fmt.Sprintf("UnknownCmoOp(%d)", o)
}

// ------------------------------------------------------------
// Mod nodes
// ------------------------------------------------------------

type ModBase struct {
	Pos
}

func (o *ModBase) modNode() {}

type Module struct {
	ModBase
	Body []Stmt
}

type Interactive struct {
	ModBase
	Body []Stmt
}

type Expression struct {
	ModBase
	Body Expr
}

type Suite struct {
	ModBase
	Body []Stmt
}

// ------------------------------------------------------------
// Statement nodes
// ------------------------------------------------------------

type StmtBase struct {
	Pos
}

func (o *StmtBase) stmtNode() {}

// FunctionDef is a function definition. TypeParams is the PEP 695 type
// parameter list (`def f[T](x: T)`), nil for an ordinary function, matching
// CPython 3.15's FunctionDef(type_params) field.
type FunctionDef struct {
	StmtBase
	Name          Identifier
	Args          *Arguments
	Body          []Stmt
	DecoratorList []Expr
	Returns       Expr
	TypeParams    []TypeParam
}

// AsyncFunctionDef is an `async def` definition (PEP 492). It mirrors
// FunctionDef and CPython 3.15's AsyncFunctionDef(name, args, body,
// decorator_list, returns, type_comment, type_params) node; TypeParams holds
// the PEP 695 type parameters, nil for an ordinary async function.
type AsyncFunctionDef struct {
	StmtBase
	Name          Identifier
	Args          *Arguments
	Body          []Stmt
	DecoratorList []Expr
	Returns       Expr
	TypeParams    []TypeParam
}

// ClassDef is a class definition. Bases and Keywords follow CPython 3.15's
// PEP 448 shape: a `*expr` base is a *Starred in Bases and a `**expr`
// keyword is a *Keyword with an empty Arg in Keywords.
//
// The 3.4 AST had separate Starargs and Kwargs fields; removing them makes
// the grammar golden data in internal/parser/grammar_data_test.go (generated from
// CPython 3.4) disagree on its ClassDef cases. That data is oracle output and
// is left failing for a test-only regeneration from CPython 3.15.
type ClassDef struct {
	StmtBase
	Name          Identifier
	Bases         []Expr
	Keywords      []*Keyword
	Body          []Stmt
	DecoratorList []Expr
	TypeParams    []TypeParam
}

// TypeAlias is the PEP 695 `type` statement: `type X[T] = value`. Name is
// the alias target in Store context, TypeParams is the optional type
// parameter list and Value is the lazily evaluated alias expression,
// matching CPython 3.15's TypeAlias(name, type_params, value) node.
type TypeAlias struct {
	StmtBase
	Name       *Name
	TypeParams []TypeParam
	Value      Expr
}

type Return struct {
	StmtBase
	Value Expr
}

type Delete struct {
	StmtBase
	Targets []Expr
}

type Assign struct {
	StmtBase
	Targets []Expr
	Value   Expr
}

type AugAssign struct {
	StmtBase
	Target Expr
	Op     OperatorNumber
	Value  Expr
}

// AnnAssign is a PEP 526 variable annotation statement. Simple is 1 when the
// target is a bare, unparenthesised Name (`x: int = 1`) and 0 for every other
// legal target (`self.x: int = 1`, `x[0]: int = 1`, `(x): int = 1`), matching
// CPython 3.15's `AnnAssign(target, annotation, value, simple)` node where
// simple is an int 0 or 1. Value is nil for a bare annotation (`x: int`),
// matching CPython's value=None.
type AnnAssign struct {
	StmtBase
	Target     Expr
	Annotation Expr
	Value      Expr
	Simple     int
}

type For struct {
	StmtBase
	Target Expr
	Iter   Expr
	Body   []Stmt
	Orelse []Stmt
}

// AsyncFor is an `async for` loop (PEP 492). It mirrors For and CPython
// 3.15's AsyncFor(target, iter, body, orelse, type_comment) node.
type AsyncFor struct {
	StmtBase
	Target Expr
	Iter   Expr
	Body   []Stmt
	Orelse []Stmt
}

type While struct {
	StmtBase
	Test   Expr
	Body   []Stmt
	Orelse []Stmt
}

type If struct {
	StmtBase
	Test   Expr
	Body   []Stmt
	Orelse []Stmt
}

type With struct {
	StmtBase
	Items []*WithItem
	Body  []Stmt
}

// AsyncWith is an `async with` statement (PEP 492). It mirrors With and
// CPython 3.15's AsyncWith(items, body, type_comment) node.
type AsyncWith struct {
	StmtBase
	Items []*WithItem
	Body  []Stmt
}

type Raise struct {
	StmtBase
	Exc   Expr
	Cause Expr
}

type Try struct {
	StmtBase
	Body      []Stmt
	Handlers  []*ExceptHandler
	Orelse    []Stmt
	Finalbody []Stmt
}

// TryStar is CPython 3.10+'s try statement with `except*` handlers (PEP 654),
// matching CPython 3.15's TryStar(body, handlers, orelse, finalbody) node.
// The handlers are ordinary ExceptHandler nodes; the star-ness of the
// statement is carried by this node type, as in CPython, rather than by a
// flag on the handler.
type TryStar struct {
	StmtBase
	Body      []Stmt
	Handlers  []*ExceptHandler
	Orelse    []Stmt
	Finalbody []Stmt
}

// Match is CPython 3.10+'s structural pattern matching statement (PEP 634),
// matching CPython 3.15's Match(subject, cases) node. Subject is evaluated
// exactly once before any case is tried; cases are tried in source order.
type Match struct {
	StmtBase
	Subject Expr
	Cases   []*MatchCase
}

// MatchCase is one case clause of a Match statement, matching CPython 3.15's
// match_case(pattern, guard, body) node. It is an Ast node but not a Stmt:
// Pattern, Guard (nil when there is no `if` guard) and Body live in the same
// scope as the match statement.
type MatchCase struct {
	Pos
	Pattern Pattern
	Guard   Expr
	Body    []Stmt
}

type Assert struct {
	StmtBase
	Test Expr
	Msg  Expr
}

type Import struct {
	StmtBase
	Names []*Alias
	// IsLazy is 1 for a PEP 810 `lazy import` statement and 0 otherwise,
	// matching CPython 3.15's Import.is_lazy int? field. Dump prints
	// is_lazy only when it is 1 so the CPython 3.4 grammar golden data for
	// plain imports stays byte-for-byte unchanged.
	IsLazy int
}

type ImportFrom struct {
	StmtBase
	Module Identifier
	Names  []*Alias
	Level  int
	// IsLazy is 1 for a PEP 810 `lazy from ... import ...` statement and 0
	// otherwise, matching CPython 3.15's ImportFrom.is_lazy int? field.
	// Dump prints is_lazy only when it is 1, like Import.IsLazy.
	IsLazy int
}

type Global struct {
	StmtBase
	Names []Identifier
}

type Nonlocal struct {
	StmtBase
	Names []Identifier
}

type ExprStmt struct {
	StmtBase
	Value Expr
}

type Pass struct {
	StmtBase
}

type Break struct {
	StmtBase
}

type Continue struct {
	StmtBase
}

// ------------------------------------------------------------
// Expr nodes
// ------------------------------------------------------------

type ExprBase struct{ Pos }

func (o *ExprBase) exprNode() {}

type BoolOp struct {
	ExprBase
	Op     BoolOpNumber
	Values []Expr
}

type BinOp struct {
	ExprBase
	Left  Expr
	Op    OperatorNumber
	Right Expr
}

type UnaryOp struct {
	ExprBase
	Op      UnaryOpNumber
	Operand Expr
}

type Lambda struct {
	ExprBase
	Args *Arguments
	Body Expr
}

type IfExp struct {
	ExprBase
	Test   Expr
	Body   Expr
	Orelse Expr
}

// Dict is a dictionary display. Keys and Values are parallel slices; a nil
// Keys[i] marks a `**Values[i]` unpacking entry (PEP 448), matching CPython
// 3.15's Dict node where `**d` has key None.
type Dict struct {
	ExprBase
	Keys   []Expr
	Values []Expr
}

type Set struct {
	ExprBase
	Elts []Expr
}

type ListComp struct {
	ExprBase
	Elt        Expr
	Generators []Comprehension
}

type SetComp struct {
	ExprBase
	Elt        Expr
	Generators []Comprehension
}

type DictComp struct {
	ExprBase
	Key        Expr
	Value      Expr
	Generators []Comprehension
}

type GeneratorExp struct {
	ExprBase
	Elt        Expr
	Generators []Comprehension
}

type Yield struct {
	ExprBase
	Value Expr
}

type YieldFrom struct {
	ExprBase
	Value Expr
}

// Await is an `await` expression (PEP 492), matching CPython 3.15's
// Await(value) node. Value is evaluated to an awaitable and suspended on
// until it finishes, yielding its result.
type Await struct {
	ExprBase
	Value Expr
}

// need sequences for compare to distinguish between
type Compare struct {
	ExprBase
	Left        Expr
	Ops         []CmpOp
	Comparators []Expr
}

// Call is a function call. Args and Keywords follow CPython 3.15's PEP 448
// shape: a `*expr` argument is a *Starred in Args, and a `**expr` keyword is
// a *Keyword with an empty Arg in Keywords. Both slices preserve source
// order within their kind; CPython's AST keeps the same split, so the parser
// rejects the invalid `f(**d, *a)` / `f(**d, 1)` orderings before the AST is
// built.
//
// The 3.4 AST had separate Starargs and Kwargs fields. The grammar golden
// data in internal/parser/grammar_data_test.go records CPython 3.4's ast.dump, which
// includes those fields and rejects `a(*b,c)`; those golden cases now fail
// and are left failing because the oracle data is not regenerated from
// gpython (it needs a test-only regeneration from CPython 3.15).
type Call struct {
	ExprBase
	Func     Expr
	Args     []Expr
	Keywords []*Keyword
}

type Num struct {
	ExprBase
	N Object
}

type Str struct {
	ExprBase
	S pytypes.String
}

type Bytes struct {
	ExprBase
	S pytypes.Bytes
}

type NameConstant struct {
	ExprBase
	Value Singleton
}

type Ellipsis struct {
	ExprBase
}

// JoinedStr is an f-string (PEP 498), CPython 3.15's JoinedStr node. Values is
// the sequence of literal pieces (gpython's *Str, CPython 3.15's Constant) and
// *FormattedValue replacement fields in source order. An empty f-string has no
// values.
type JoinedStr struct {
	ExprBase
	Values []Expr
}

// FormattedValue is one replacement field of a JoinedStr. Value is the
// expression inside the braces. Conversion is -1 for no conversion, or the
// ASCII code of the conversion character: 115 ('s'), 114 ('r') or 97 ('a').
// FormatSpec is the JoinedStr built from the text after ':', or nil when the
// field has no format specification; an explicit empty ':' produces an empty
// *JoinedStr rather than nil, matching CPython 3.15.
type FormattedValue struct {
	ExprBase
	Value      Expr
	Conversion int
	FormatSpec Expr
}

// TemplateStr is a t-string (PEP 750), CPython 3.15's TemplateStr node. Values
// is the sequence of literal pieces (gpython's *Str, CPython 3.15's Constant)
// and *Interpolation replacement fields in source order. An empty t-string has
// no values.
type TemplateStr struct {
	ExprBase
	Values []Expr
}

// Interpolation is one replacement field of a TemplateStr. Value is the
// expression inside the braces and Str is the source text of that expression
// as the tokenizer recorded it (the text between '{' and the conversion, the
// format spec or the closing brace; for a debug field the text up to and
// including '=', with trailing whitespace and the '=' removed). Conversion is
// -1 for no conversion, or the ASCII code of the conversion character: 115
// ('s'), 114 ('r') or 97 ('a'). FormatSpec is the JoinedStr built from the
// text after ':', or nil when the field has no format specification; an
// explicit empty ':' produces an empty *JoinedStr rather than nil, matching
// CPython 3.15.
type Interpolation struct {
	ExprBase
	Value      Expr
	Str        string
	Conversion int
	FormatSpec Expr
}

// NamedExpr is a PEP 572 assignment expression (`x := expr`), matching
// CPython 3.15's NamedExpr(target, value) node. Target is always a *Name in
// Store context; the parser rejects every other target with CPython 3.15's
// "cannot use assignment expressions with ..." SyntaxError text. Value is the
// expression whose value is assigned to Target and also yields the value of
// the NamedExpr.
type NamedExpr struct {
	ExprBase
	Target Expr
	Value  Expr
}

type Attribute struct {
	ExprBase
	Value Expr
	Attr  Identifier
	Ctx   ExprContext
}

// ExprNodes which have a settable context implement this
type SetCtxer interface {
	SetCtx(ExprContext)
}

func (o *Attribute) SetCtx(Ctx ExprContext) { o.Ctx = Ctx }

var _ = SetCtxer((*Attribute)(nil))

type Subscript struct {
	ExprBase
	Value Expr
	Slice Slicer
	Ctx   ExprContext
}

func (o *Subscript) SetCtx(Ctx ExprContext) { o.Ctx = Ctx }

var _ = SetCtxer((*Subscript)(nil))

// Starred is `*Value`. Since PEP 448 it appears in Load context in calls,
// displays, subscripts and call/class arguments, and in Store context in
// assignment and for targets. The parser gives a call/display/subscript
// Starred Load context; tupleOrList in the compiler rewrites Store targets
// into UNPACK_EX.
type Starred struct {
	ExprBase
	Value Expr
	Ctx   ExprContext
}

func (o *Starred) SetCtx(Ctx ExprContext) {
	o.Ctx = Ctx
	if setCtx, ok := o.Value.(SetCtxer); ok {
		setCtx.SetCtx(Ctx)
	}
}

var _ = SetCtxer((*Starred)(nil))

type Name struct {
	ExprBase
	Id  Identifier
	Ctx ExprContext
}

func (o *Name) SetCtx(Ctx ExprContext) { o.Ctx = Ctx }

var _ = SetCtxer((*Name)(nil))

type List struct {
	ExprBase
	Elts []Expr
	Ctx  ExprContext
}

func (o *List) SetCtx(Ctx ExprContext) {
	o.Ctx = Ctx
	for i := range o.Elts {
		o.Elts[i].(SetCtxer).SetCtx(Ctx)
	}
}

var _ = SetCtxer((*List)(nil))

type Tuple struct {
	ExprBase
	Elts []Expr
	Ctx  ExprContext
}

func (o *Tuple) SetCtx(Ctx ExprContext) {
	o.Ctx = Ctx
	for i := range o.Elts {
		o.Elts[i].(SetCtxer).SetCtx(Ctx)
	}
}

var _ = SetCtxer((*Tuple)(nil))

// ------------------------------------------------------------
// Pattern nodes (PEP 634)
// ------------------------------------------------------------

// All pattern nodes implement the Pattern interface
type Pattern interface {
	Ast
	patternNode()
}

// PatternBase is the common position of the pattern nodes
type PatternBase struct {
	Pos
}

func (o *PatternBase) patternNode() {}

// MatchValue matches a subject equal (==) to Value. Value is a literal
// expression or an attribute reference such as `Color.RED`.
type MatchValue struct {
	PatternBase
	Value Expr
}

// MatchSingleton matches None, True or False by identity
type MatchSingleton struct {
	PatternBase
	Value Singleton
}

// MatchSequence matches a sequence positionally. A *MatchStar entry is a
// variable (or wildcard) length segment.
type MatchSequence struct {
	PatternBase
	Patterns []Pattern
}

// MatchMapping matches a mapping by key. Rest is the identifier bound to a
// dict of the unmatched keys, or the empty Identifier when absent.
type MatchMapping struct {
	PatternBase
	Keys     []Expr
	Patterns []Pattern
	Rest     Identifier
}

// MatchClass matches an instance of Cls by positional and keyword
// attributes. Patterns correspond to Cls.__match_args__ entries; KwdAttrs
// and KwdPatterns are parallel slices of the keyword pattern names and
// patterns.
type MatchClass struct {
	PatternBase
	Cls         Expr
	Patterns    []Pattern
	KwdAttrs    []Identifier
	KwdPatterns []Pattern
}

// MatchStar is a `*name` or `*_` star pattern; Name is empty for `*_`.
type MatchStar struct {
	PatternBase
	Name Identifier
}

// MatchAs is a capture pattern (Name set, Pattern nil), wildcard (both
// empty/nil) or an `pattern as name` pattern. Name is empty for `_`.
type MatchAs struct {
	PatternBase
	Pattern Pattern
	Name    Identifier
}

// MatchOr matches when any entry of Patterns matches. Every alternative must
// bind the same set of capture names.
type MatchOr struct {
	PatternBase
	Patterns []Pattern
}

// ------------------------------------------------------------
// Type parameter nodes (PEP 695)
// ------------------------------------------------------------

// All type parameter nodes implement the TypeParam interface
type TypeParam interface {
	Ast
	typeParamNode()
}

// TypeParamBase is the common position of the PEP 695 type parameter nodes
type TypeParamBase struct {
	Pos
}

func (o *TypeParamBase) typeParamNode() {}

// TypeVar is a PEP 695 type variable `T`, `T: bound` or `T = default`.
// Bound and DefaultValue are nil when absent, matching CPython 3.15's
// TypeVar(name, bound, default_value) node (PEP 696 added default_value).
type TypeVar struct {
	TypeParamBase
	Name         Identifier
	Bound        Expr
	DefaultValue Expr
}

// TypeVarTuple is a PEP 695 variadic type parameter `*Ts` or `*Ts = default`.
// DefaultValue is nil when absent, matching CPython 3.15's TypeVarTuple node.
type TypeVarTuple struct {
	TypeParamBase
	Name         Identifier
	DefaultValue Expr
}

// ParamSpec is a PEP 695 parameter specification `**P` or `**P = default`.
// DefaultValue is nil when absent, matching CPython 3.15's ParamSpec node.
type ParamSpec struct {
	TypeParamBase
	Name         Identifier
	DefaultValue Expr
}

// ------------------------------------------------------------
// Slicer nodes
// ------------------------------------------------------------

type SliceBase struct {
	Pos
}

func (o *SliceBase) sliceNode() {}

type Slice struct {
	SliceBase
	Lower Expr
	Upper Expr
	Step  Expr
}

type ExtSlice struct {
	SliceBase
	Dims []Slicer
}

type Index struct {
	SliceBase
	Value Expr
}

// Comprehension is one `for ... [if ...]` clause of a comprehension.
// IsAsync is 1 for an `async for` clause (PEP 530) and 0 otherwise, matching
// CPython 3.15's comprehension(target, iter, ifs, is_async) node. Dump omits
// is_async when it is 0 so the CPython 3.4 grammar golden data for existing
// synchronous comprehensions is unchanged (the same deviation as
// Arguments.Posonlyargs).
type Comprehension struct {
	Target  Expr
	Iter    Expr
	Ifs     []Expr
	IsAsync int
}

// ------------------------------------------------------------
// Misc types - which aren't in a type heirachy
// ------------------------------------------------------------

type ExceptHandler struct {
	Pos
	ExprType Expr
	Name     Identifier
	Body     []Stmt
}

// Arguments is a function or lambda signature, in CPython 3.15's field order.
// Posonlyargs holds the parameters before a `/` marker (PEP 570) and Args the
// positional-or-keyword parameters after it. CPython 3.15's ASDL has no
// posonly/kwonly flag on Arg: positional-only-ness lives only in this list,
// which is why the work plan's Layer 1 table ("Arg add posonly, kwonly flags")
// is not followed. KwDefaults is aligned with Kwonlyargs and holds nil for a
// keyword-only parameter with no default, as CPython 3.15 does.
//
// Posonlyargs is omitted from Dump when it is empty so that the CPython 3.4
// grammar golden data (internal/parser/grammar_data_test.go), whose arguments nodes
// have no such field, keeps its existing output. CPython 3.15's own
// ast.dump(..., show_empty=False) also omits an empty posonlyargs.
type Arguments struct {
	Pos
	Posonlyargs []*Arg
	Args        []*Arg
	Vararg      *Arg
	Kwonlyargs  []*Arg
	KwDefaults  []Expr
	Kwarg       *Arg
	Defaults    []Expr
}

type Arg struct {
	Pos
	Arg        Identifier
	Annotation Expr
}

// Keyword is one keyword argument of a call, class definition or function
// signature. Arg is the keyword name, or the empty Identifier (rendered as
// None by Dump) for a `**expr` mapping unpacking (PEP 448), matching CPython
// 3.15's keyword(arg=None, value=...).
type Keyword struct {
	Pos
	Arg   Identifier
	Value Expr
}

type Alias struct {
	Pos
	Name   Identifier
	AsName Identifier
}

type WithItem struct {
	Pos
	ContextExpr  Expr
	OptionalVars Expr
}

// Check interfaces

var _ Ast = (*AST)(nil)

// Mod
var _ Mod = (*ModBase)(nil)
var _ Mod = (*Module)(nil)
var _ Mod = (*Interactive)(nil)
var _ Mod = (*Expression)(nil)
var _ Mod = (*Suite)(nil)

// Stmt
var _ Stmt = (*StmtBase)(nil)
var _ Stmt = (*FunctionDef)(nil)
var _ Stmt = (*AsyncFunctionDef)(nil)
var _ Stmt = (*ClassDef)(nil)
var _ Stmt = (*Return)(nil)
var _ Stmt = (*Delete)(nil)
var _ Stmt = (*Assign)(nil)
var _ Stmt = (*AugAssign)(nil)
var _ Stmt = (*AnnAssign)(nil)
var _ Stmt = (*TypeAlias)(nil)
var _ Stmt = (*For)(nil)
var _ Stmt = (*AsyncFor)(nil)
var _ Stmt = (*While)(nil)
var _ Stmt = (*If)(nil)
var _ Stmt = (*With)(nil)
var _ Stmt = (*AsyncWith)(nil)
var _ Stmt = (*Raise)(nil)
var _ Stmt = (*Try)(nil)
var _ Stmt = (*TryStar)(nil)
var _ Stmt = (*Match)(nil)
var _ Stmt = (*Assert)(nil)
var _ Stmt = (*Import)(nil)
var _ Stmt = (*ImportFrom)(nil)
var _ Stmt = (*Global)(nil)
var _ Stmt = (*Nonlocal)(nil)
var _ Stmt = (*ExprStmt)(nil)
var _ Stmt = (*Pass)(nil)
var _ Stmt = (*Break)(nil)
var _ Stmt = (*Continue)(nil)

// Expr
var _ Expr = (*ExprBase)(nil)
var _ Expr = (*BoolOp)(nil)
var _ Expr = (*BinOp)(nil)
var _ Expr = (*UnaryOp)(nil)
var _ Expr = (*Lambda)(nil)
var _ Expr = (*IfExp)(nil)
var _ Expr = (*Dict)(nil)
var _ Expr = (*Set)(nil)
var _ Expr = (*ListComp)(nil)
var _ Expr = (*SetComp)(nil)
var _ Expr = (*DictComp)(nil)
var _ Expr = (*GeneratorExp)(nil)
var _ Expr = (*Yield)(nil)
var _ Expr = (*YieldFrom)(nil)
var _ Expr = (*Await)(nil)
var _ Expr = (*Compare)(nil)
var _ Expr = (*Call)(nil)
var _ Expr = (*Num)(nil)
var _ Expr = (*Str)(nil)
var _ Expr = (*Bytes)(nil)
var _ Expr = (*NameConstant)(nil)
var _ Expr = (*Ellipsis)(nil)
var _ Expr = (*JoinedStr)(nil)
var _ Expr = (*FormattedValue)(nil)
var _ Expr = (*TemplateStr)(nil)
var _ Expr = (*Interpolation)(nil)
var _ Expr = (*NamedExpr)(nil)
var _ Expr = (*Attribute)(nil)
var _ Expr = (*Subscript)(nil)
var _ Expr = (*Starred)(nil)
var _ Expr = (*Name)(nil)
var _ Expr = (*List)(nil)
var _ Expr = (*Tuple)(nil)

// Slice
var _ Slicer = (*SliceBase)(nil)
var _ Slicer = (*Slice)(nil)
var _ Slicer = (*ExtSlice)(nil)
var _ Slicer = (*Index)(nil)

// Pattern
var _ Pattern = (*PatternBase)(nil)
var _ Pattern = (*MatchValue)(nil)
var _ Pattern = (*MatchSingleton)(nil)
var _ Pattern = (*MatchSequence)(nil)
var _ Pattern = (*MatchMapping)(nil)
var _ Pattern = (*MatchClass)(nil)
var _ Pattern = (*MatchStar)(nil)
var _ Pattern = (*MatchAs)(nil)
var _ Pattern = (*MatchOr)(nil)

// TypeParam
var _ TypeParam = (*TypeParamBase)(nil)
var _ TypeParam = (*TypeVar)(nil)
var _ TypeParam = (*TypeVarTuple)(nil)
var _ TypeParam = (*ParamSpec)(nil)

// Misc
var _ Ast = (*MatchCase)(nil)
var _ Ast = (*ExceptHandler)(nil)
var _ Ast = (*Arguments)(nil)
var _ Ast = (*Arg)(nil)
var _ Ast = (*Keyword)(nil)
var _ Ast = (*Alias)(nil)
var _ Ast = (*WithItem)(nil)

// Python types
var ASTType = pytypes.ObjectType.NewTypeFlags("AST", "AST Node", nil, nil, pytypes.ObjectType.Flags|pytypes.TPFLAGS_BASE_EXC_SUBCLASS)

// Mod
var ModBaseType = ASTType.NewType("Mod", "Mod Node", nil, nil)
var ModuleType = ModBaseType.NewType("Module", "Module Node", nil, nil)
var InteractiveType = ModBaseType.NewType("Interactive", "Interactive Node", nil, nil)
var ExpressionType = ModBaseType.NewType("Expression", "Expression Node", nil, nil)
var SuiteType = ModBaseType.NewType("Suite", "Suite Node", nil, nil)

// Stmt
var StmtBaseType = ASTType.NewType("Stmt", "Stmt Node", nil, nil)
var FunctionDefType = StmtBaseType.NewType("FunctionDef", "FunctionDef Node", nil, nil)

// AsyncFunctionDefType is the Python type object of the async function node.
var AsyncFunctionDefType = StmtBaseType.NewType("AsyncFunctionDef", "AsyncFunctionDef Node", nil, nil)
var ClassDefType = StmtBaseType.NewType("ClassDef", "ClassDef Node", nil, nil)
var ReturnType = StmtBaseType.NewType("Return", "Return Node", nil, nil)
var DeleteType = StmtBaseType.NewType("Delete", "Delete Node", nil, nil)
var AssignType = StmtBaseType.NewType("Assign", "Assign Node", nil, nil)
var AugAssignType = StmtBaseType.NewType("AugAssign", "AugAssign Node", nil, nil)
var AnnAssignType = StmtBaseType.NewType("AnnAssign", "AnnAssign Node", nil, nil)
var ForType = StmtBaseType.NewType("For", "For Node", nil, nil)

// AsyncForType is the Python type object of the async for statement node.
var AsyncForType = StmtBaseType.NewType("AsyncFor", "AsyncFor Node", nil, nil)
var WhileType = StmtBaseType.NewType("While", "While Node", nil, nil)
var IfType = StmtBaseType.NewType("If", "If Node", nil, nil)
var WithType = StmtBaseType.NewType("With", "With Node", nil, nil)

// AsyncWithType is the Python type object of the async with statement node.
var AsyncWithType = StmtBaseType.NewType("AsyncWith", "AsyncWith Node", nil, nil)
var RaiseType = StmtBaseType.NewType("Raise", "Raise Node", nil, nil)
var TryType = StmtBaseType.NewType("Try", "Try Node", nil, nil)
var TryStarType = StmtBaseType.NewType("TryStar", "TryStar Node", nil, nil)

// TypeAliasType is the Python type object of the PEP 695 `type` statement node.
var TypeAliasType = StmtBaseType.NewType("TypeAlias", "TypeAlias Node", nil, nil)

// MatchType is the Python type object of the Match statement node.
var MatchType = StmtBaseType.NewType("Match", "Match Node", nil, nil)
var AssertType = StmtBaseType.NewType("Assert", "Assert Node", nil, nil)
var ImportType = StmtBaseType.NewType("Import", "Import Node", nil, nil)
var ImportFromType = StmtBaseType.NewType("ImportFrom", "ImportFrom Node", nil, nil)
var GlobalType = StmtBaseType.NewType("Global", "Global Node", nil, nil)
var NonlocalType = StmtBaseType.NewType("Nonlocal", "Nonlocal Node", nil, nil)
var ExprStmtType = StmtBaseType.NewType("ExprStmt", "ExprStmt Node", nil, nil)
var PassType = StmtBaseType.NewType("Pass", "Pass Node", nil, nil)
var BreakType = StmtBaseType.NewType("Break", "Break Node", nil, nil)
var ContinueType = StmtBaseType.NewType("Continue", "Continue Node", nil, nil)

// Expr
var ExprBaseType = ASTType.NewType("Expr", "Expr Node", nil, nil)
var BoolOpType = ExprBaseType.NewType("BoolOp", "BoolOp Node", nil, nil)
var BinOpType = ExprBaseType.NewType("BinOp", "BinOp Node", nil, nil)
var UnaryOpType = ExprBaseType.NewType("UnaryOp", "UnaryOp Node", nil, nil)
var LambdaType = ExprBaseType.NewType("Lambda", "Lambda Node", nil, nil)
var IfExpType = ExprBaseType.NewType("IfExp", "IfExp Node", nil, nil)
var DictType = ExprBaseType.NewType("Dict", "Dict Node", nil, nil)
var SetType = ExprBaseType.NewType("Set", "Set Node", nil, nil)
var ListCompType = ExprBaseType.NewType("ListComp", "ListComp Node", nil, nil)
var SetCompType = ExprBaseType.NewType("SetComp", "SetComp Node", nil, nil)
var DictCompType = ExprBaseType.NewType("DictComp", "DictComp Node", nil, nil)
var GeneratorExpType = ExprBaseType.NewType("GeneratorExp", "GeneratorExp Node", nil, nil)
var YieldType = ExprBaseType.NewType("Yield", "Yield Node", nil, nil)
var YieldFromType = ExprBaseType.NewType("YieldFrom", "YieldFrom Node", nil, nil)

// AwaitType is the Python type object of the await expression node.
var AwaitType = ExprBaseType.NewType("Await", "Await Node", nil, nil)
var CompareType = ExprBaseType.NewType("Compare", "Compare Node", nil, nil)
var CallType = ExprBaseType.NewType("Call", "Call Node", nil, nil)
var NumType = ExprBaseType.NewType("Num", "Num Node", nil, nil)
var StrType = ExprBaseType.NewType("Str", "Str Node", nil, nil)
var BytesType = ExprBaseType.NewType("Bytes", "Bytes Node", nil, nil)
var NameConstantType = ExprBaseType.NewType("NameConstant", "NameConstant Node", nil, nil)
var EllipsisType = ExprBaseType.NewType("Ellipsis", "Ellipsis Node", nil, nil)
var JoinedStrType = ExprBaseType.NewType("JoinedStr", "JoinedStr Node", nil, nil)
var FormattedValueType = ExprBaseType.NewType("FormattedValue", "FormattedValue Node", nil, nil)
var TemplateStrType = ExprBaseType.NewType("TemplateStr", "TemplateStr Node", nil, nil)
var InterpolationType = ExprBaseType.NewType("Interpolation", "Interpolation Node", nil, nil)
var NamedExprType = ExprBaseType.NewType("NamedExpr", "NamedExpr Node", nil, nil)
var AttributeType = ExprBaseType.NewType("Attribute", "Attribute Node", nil, nil)
var SubscriptType = ExprBaseType.NewType("Subscript", "Subscript Node", nil, nil)
var StarredType = ExprBaseType.NewType("Starred", "Starred Node", nil, nil)
var NameType = ExprBaseType.NewType("Name", "Name Node", nil, nil)
var ListType = ExprBaseType.NewType("List", "List Node", nil, nil)
var TupleType = ExprBaseType.NewType("Tuple", "Tuple Node", nil, nil)
var SliceBaseType = ASTType.NewType("SliceBase", "SliceBase Node", nil, nil)

// Slicer
var SliceType = SliceBaseType.NewType("Slice", "Slice Node", nil, nil)
var ExtSliceType = SliceBaseType.NewType("ExtSlice", "ExtSlice Node", nil, nil)
var IndexType = SliceBaseType.NewType("Index", "Index Node", nil, nil)

// Pattern
// PatternBaseType is the base Python type object of the pattern nodes; the
// eight pattern node types derive from it.
var PatternBaseType = ASTType.NewType("Pattern", "Pattern Node", nil, nil)

// MatchValueType, MatchSingletonType, MatchSequenceType, MatchMappingType,
// MatchClassType, MatchStarType, MatchAsType and MatchOrType are the Python
// type objects of the pattern node types.
var MatchValueType = PatternBaseType.NewType("MatchValue", "MatchValue Node", nil, nil)
var MatchSingletonType = PatternBaseType.NewType("MatchSingleton", "MatchSingleton Node", nil, nil)
var MatchSequenceType = PatternBaseType.NewType("MatchSequence", "MatchSequence Node", nil, nil)
var MatchMappingType = PatternBaseType.NewType("MatchMapping", "MatchMapping Node", nil, nil)
var MatchClassType = PatternBaseType.NewType("MatchClass", "MatchClass Node", nil, nil)
var MatchStarType = PatternBaseType.NewType("MatchStar", "MatchStar Node", nil, nil)
var MatchAsType = PatternBaseType.NewType("MatchAs", "MatchAs Node", nil, nil)
var MatchOrType = PatternBaseType.NewType("MatchOr", "MatchOr Node", nil, nil)

// TypeParam
// TypeParamBaseType is the base Python type object of the PEP 695 type
// parameter nodes; TypeVarType, TypeVarTupleType and ParamSpecType derive
// from it.
var TypeParamBaseType = ASTType.NewType("type_param", "type_param Node", nil, nil)

// TypeVarType, TypeVarTupleType and ParamSpecType are the Python type objects
// of the PEP 695 type parameter nodes.
var TypeVarType = TypeParamBaseType.NewType("TypeVar", "TypeVar Node", nil, nil)
var TypeVarTupleType = TypeParamBaseType.NewType("TypeVarTuple", "TypeVarTuple Node", nil, nil)
var ParamSpecType = TypeParamBaseType.NewType("ParamSpec", "ParamSpec Node", nil, nil)

// Misc
// MatchCaseType is the Python type object of the match_case node.
var MatchCaseType = ASTType.NewType("match_case", "match_case Node", nil, nil)
var ExceptHandlerType = ASTType.NewType("ExceptHandler", "ExceptHandler Node", nil, nil)
var ArgumentsType = ASTType.NewType("Arguments", "Arguments Node", nil, nil)
var ArgType = ASTType.NewType("Arg", "Arg Node", nil, nil)
var KeywordType = ASTType.NewType("Keyword", "Keyword Node", nil, nil)
var AliasType = ASTType.NewType("Alias", "Alias Node", nil, nil)
var WithItemType = ASTType.NewType("WithItem", "WithItem Node", nil, nil)

// Python type definitions
func (o *AST) Type() *pytypes.Type         { return ASTType }
func (o *ModBase) Type() *pytypes.Type     { return ModBaseType }
func (o *Module) Type() *pytypes.Type      { return ModuleType }
func (o *Interactive) Type() *pytypes.Type { return InteractiveType }
func (o *Expression) Type() *pytypes.Type  { return ExpressionType }
func (o *Suite) Type() *pytypes.Type       { return SuiteType }
func (o *StmtBase) Type() *pytypes.Type    { return StmtBaseType }
func (o *FunctionDef) Type() *pytypes.Type { return FunctionDefType }

// Type returns the Python type object of the AsyncFunctionDef node.
func (o *AsyncFunctionDef) Type() *pytypes.Type { return AsyncFunctionDefType }
func (o *ClassDef) Type() *pytypes.Type         { return ClassDefType }
func (o *Return) Type() *pytypes.Type           { return ReturnType }
func (o *Delete) Type() *pytypes.Type           { return DeleteType }
func (o *Assign) Type() *pytypes.Type           { return AssignType }
func (o *AugAssign) Type() *pytypes.Type        { return AugAssignType }
func (o *AnnAssign) Type() *pytypes.Type        { return AnnAssignType }
func (o *For) Type() *pytypes.Type              { return ForType }

// Type returns the Python type object of the AsyncFor node.
func (o *AsyncFor) Type() *pytypes.Type { return AsyncForType }
func (o *While) Type() *pytypes.Type    { return WhileType }
func (o *If) Type() *pytypes.Type       { return IfType }
func (o *With) Type() *pytypes.Type     { return WithType }

// Type returns the Python type object of the AsyncWith node.
func (o *AsyncWith) Type() *pytypes.Type    { return AsyncWithType }
func (o *Raise) Type() *pytypes.Type        { return RaiseType }
func (o *Try) Type() *pytypes.Type          { return TryType }
func (o *TryStar) Type() *pytypes.Type      { return TryStarType }
func (o *TypeAlias) Type() *pytypes.Type    { return TypeAliasType }
func (o *Match) Type() *pytypes.Type        { return MatchType }
func (o *MatchCase) Type() *pytypes.Type    { return MatchCaseType }
func (o *Assert) Type() *pytypes.Type       { return AssertType }
func (o *Import) Type() *pytypes.Type       { return ImportType }
func (o *ImportFrom) Type() *pytypes.Type   { return ImportFromType }
func (o *Global) Type() *pytypes.Type       { return GlobalType }
func (o *Nonlocal) Type() *pytypes.Type     { return NonlocalType }
func (o *ExprStmt) Type() *pytypes.Type     { return ExprStmtType }
func (o *Pass) Type() *pytypes.Type         { return PassType }
func (o *Break) Type() *pytypes.Type        { return BreakType }
func (o *Continue) Type() *pytypes.Type     { return ContinueType }
func (o *ExprBase) Type() *pytypes.Type     { return ExprBaseType }
func (o *BoolOp) Type() *pytypes.Type       { return BoolOpType }
func (o *BinOp) Type() *pytypes.Type        { return BinOpType }
func (o *UnaryOp) Type() *pytypes.Type      { return UnaryOpType }
func (o *Lambda) Type() *pytypes.Type       { return LambdaType }
func (o *IfExp) Type() *pytypes.Type        { return IfExpType }
func (o *Dict) Type() *pytypes.Type         { return DictType }
func (o *Set) Type() *pytypes.Type          { return SetType }
func (o *ListComp) Type() *pytypes.Type     { return ListCompType }
func (o *SetComp) Type() *pytypes.Type      { return SetCompType }
func (o *DictComp) Type() *pytypes.Type     { return DictCompType }
func (o *GeneratorExp) Type() *pytypes.Type { return GeneratorExpType }
func (o *Yield) Type() *pytypes.Type        { return YieldType }
func (o *YieldFrom) Type() *pytypes.Type    { return YieldFromType }

// Type returns the Python type object of the Await node.
func (o *Await) Type() *pytypes.Type          { return AwaitType }
func (o *Compare) Type() *pytypes.Type        { return CompareType }
func (o *Call) Type() *pytypes.Type           { return CallType }
func (o *Num) Type() *pytypes.Type            { return NumType }
func (o *Str) Type() *pytypes.Type            { return StrType }
func (o *Bytes) Type() *pytypes.Type          { return BytesType }
func (o *NameConstant) Type() *pytypes.Type   { return NameConstantType }
func (o *Ellipsis) Type() *pytypes.Type       { return EllipsisType }
func (o *JoinedStr) Type() *pytypes.Type      { return JoinedStrType }
func (o *FormattedValue) Type() *pytypes.Type { return FormattedValueType }
func (o *TemplateStr) Type() *pytypes.Type    { return TemplateStrType }
func (o *Interpolation) Type() *pytypes.Type  { return InterpolationType }
func (o *NamedExpr) Type() *pytypes.Type      { return NamedExprType }
func (o *Attribute) Type() *pytypes.Type      { return AttributeType }
func (o *Subscript) Type() *pytypes.Type      { return SubscriptType }
func (o *Starred) Type() *pytypes.Type        { return StarredType }
func (o *Name) Type() *pytypes.Type           { return NameType }
func (o *List) Type() *pytypes.Type           { return ListType }
func (o *Tuple) Type() *pytypes.Type          { return TupleType }
func (o *SliceBase) Type() *pytypes.Type      { return SliceBaseType }
func (o *Slice) Type() *pytypes.Type          { return SliceType }
func (o *ExtSlice) Type() *pytypes.Type       { return ExtSliceType }
func (o *Index) Type() *pytypes.Type          { return IndexType }
func (o *PatternBase) Type() *pytypes.Type    { return PatternBaseType }
func (o *MatchValue) Type() *pytypes.Type     { return MatchValueType }
func (o *MatchSingleton) Type() *pytypes.Type { return MatchSingletonType }
func (o *MatchSequence) Type() *pytypes.Type  { return MatchSequenceType }
func (o *MatchMapping) Type() *pytypes.Type   { return MatchMappingType }
func (o *MatchClass) Type() *pytypes.Type     { return MatchClassType }
func (o *MatchStar) Type() *pytypes.Type      { return MatchStarType }
func (o *MatchAs) Type() *pytypes.Type        { return MatchAsType }
func (o *MatchOr) Type() *pytypes.Type        { return MatchOrType }
func (o *TypeParamBase) Type() *pytypes.Type  { return TypeParamBaseType }
func (o *TypeVar) Type() *pytypes.Type        { return TypeVarType }
func (o *TypeVarTuple) Type() *pytypes.Type   { return TypeVarTupleType }
func (o *ParamSpec) Type() *pytypes.Type      { return ParamSpecType }
func (o *ExceptHandler) Type() *pytypes.Type  { return ExceptHandlerType }
func (o *Arguments) Type() *pytypes.Type      { return ArgumentsType }
func (o *Arg) Type() *pytypes.Type            { return ArgType }
func (o *Keyword) Type() *pytypes.Type        { return KeywordType }
func (o *Alias) Type() *pytypes.Type          { return AliasType }
func (o *WithItem) Type() *pytypes.Type       { return WithItemType }
