// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

%{

package parser

// Grammar for Python

import (
	"fmt"
	"github.com/go-python/gpython/py"
	"github.com/go-python/gpython/ast"
)

// NB can put code blocks in not just at the end

// Returns a Tuple if > 1 items or a trailing comma, otherwise returns
// the first item in elts
func tupleOrExpr(pos ast.Pos, elts []ast.Expr, optional_comma bool) ast.Expr {
	if optional_comma || len(elts) > 1 {
		return &ast.Tuple{ExprBase: ast.ExprBase{Pos: pos}, Elts: elts, Ctx: ast.Load}
	} else {
		return  elts[0]
	}
}

// Apply trailers (if any) to expr
//
// trailers are half made Call, Subscript or Attribute
func applyTrailers(expr ast.Expr, trailers []ast.Expr) ast.Expr {
	//trailers := $1
	for _, trailer := range trailers {
		switch x := trailer.(type) {
		case *ast.Call:
			x.Func, expr = expr, x
		case *ast.Subscript:
			x.Value, expr = expr, x
		case *ast.Attribute:
			x.Value, expr = expr, x
		default:
			panic(fmt.Sprintf("Unknown trailer type: %T", expr))
		}
	}
	return expr
}

// Set the context for expr
func setCtx(yylex yyLexer, expr ast.Expr, ctx ast.ExprContext) {
	// A named expression is never a legal assignment or deletion target.
	// Checking recursively before the SetCtxer assertion also avoids a panic
	// inside Tuple.SetCtx/List.SetCtx, whose element type assertion assumes
	// every child implements SetCtxer. CPython 3.15 reports these texts.
	if rejectNamedExprTarget(yylex, expr, ctx) {
		return
	}
	setctxer, ok := expr.(ast.SetCtxer)
	if !ok {
		expr_name := ""
		switch expr.(type) {
		case *ast.Lambda:
			expr_name = "lambda"
		case *ast.Call:
			expr_name = "function call"
		case *ast.BoolOp, *ast.BinOp, *ast.UnaryOp:
			expr_name = "operator"
		case *ast.GeneratorExp:
			expr_name = "generator expression"
		case *ast.Yield, *ast.YieldFrom:
			expr_name = "yield expression"
		case *ast.ListComp:
			expr_name = "list comprehension"
		case *ast.SetComp:
			expr_name = "set comprehension"
		case *ast.DictComp:
			expr_name = "dict comprehension"
		case *ast.Dict, *ast.Set, *ast.Num, *ast.Str, *ast.Bytes:
			expr_name = "literal"
		case *ast.NameConstant:
			expr_name = "keyword"
		case *ast.Ellipsis:
			expr_name = "Ellipsis"
		case *ast.Compare:
			expr_name = "comparison"
		case *ast.IfExp:
			expr_name = "conditional expression"
		default:
			expr_name = fmt.Sprintf("unexpected %T", expr)
		}
		action := "assign to"
		if ctx == ast.Del {
			action = "delete"
		}
		yylex.(*yyLex).SyntaxErrorf("can't %s %s", action, expr_name)
		return
	}
	setctxer.SetCtx(ctx)
}

// Set the context for all the items in exprs
func setCtxs(yylex yyLexer, exprs []ast.Expr, ctx ast.ExprContext) {
	for i := range exprs {
		setCtx(yylex, exprs[i], ctx)
	}
}

// rejectNamedExprTarget reports whether expr contains a NamedExpr anywhere a
// context is being changed for assignment or deletion, and records CPython
// 3.15's SyntaxError when it does. It descends through tuple, list and
// starred targets because setCtx passes the context down into them.
func rejectNamedExprTarget(yylex yyLexer, expr ast.Expr, ctx ast.ExprContext) bool {
	switch node := expr.(type) {
	case *ast.NamedExpr:
		if ctx == ast.Del {
			yylex.(*yyLex).SyntaxError("cannot delete named expression")
		} else {
			yylex.(*yyLex).SyntaxError("cannot assign to named expression")
		}
		return true
	case *ast.Tuple:
		for _, elt := range node.Elts {
			if rejectNamedExprTarget(yylex, elt, ctx) {
				return true
			}
		}
	case *ast.List:
		for _, elt := range node.Elts {
			if rejectNamedExprTarget(yylex, elt, ctx) {
				return true
			}
		}
	case *ast.Starred:
		return rejectNamedExprTarget(yylex, node.Value, ctx)
	}
	return false
}

// namedExprDescription returns the expression description CPython 3.15 uses in
// "cannot use assignment expressions with <description>" for a NamedExpr whose
// target is not a plain Name.
func namedExprDescription(expr ast.Expr) string {
	switch expr.(type) {
	case *ast.Num, *ast.Str, *ast.Bytes, *ast.NameConstant, *ast.Ellipsis, *ast.JoinedStr:
		return "literal"
	case *ast.Attribute:
		return "attribute"
	case *ast.Subscript:
		return "subscript"
	case *ast.Call:
		return "function call"
	case *ast.ListComp:
		return "list comprehension"
	case *ast.SetComp:
		return "set comprehension"
	case *ast.DictComp:
		return "dict comprehension"
	case *ast.GeneratorExp:
		return "generator expression"
	case *ast.Lambda:
		return "lambda"
	case *ast.IfExp:
		return "conditional expression"
	case *ast.Tuple:
		return "tuple"
	case *ast.List:
		return "list"
	case *ast.Set:
		return "set display"
	case *ast.Dict:
		return "dict literal"
	case *ast.Compare:
		return "comparison"
	case *ast.BoolOp, *ast.BinOp, *ast.UnaryOp:
		return "expression"
	default:
		return "expression"
	}
}

// buildNamedExpr validates the target of a PEP 572 walrus expression and
// returns the *ast.NamedExpr node. The only legal target is a plain Name;
// every other expression produces CPython 3.15's SyntaxError text
// "cannot use assignment expressions with <kind>" (for example "literal",
// "attribute" or "expression").
//
// Deviations from CPython 3.15:
//   - The error position is the start of the named_expr rule rather than the
//     offending target token, and a few expression kinds whose CPython
//     wording is context-dependent collapse to "expression".
//   - Call arguments and class bases use named_expr too, so f(1 := 2) and
//     class C(1 := 2) report "cannot use assignment expressions with literal"
//     where CPython 3.15's assignment_expression-only argument grammar reports
//     plain "invalid syntax".
//   - A tuple assignment target such as (x := 1), y = 2, 3 reports "cannot
//     assign to named expression" from setCtx where CPython reports "invalid
//     syntax. Maybe you meant '==' or ':=' instead of '='?"; the single-target
//     form (x := 1) = 2 gets CPython's exact contextual message in expr_stmt.
//   - Decorators keep the pre-existing dotted_name grammar, so @(x := dec) is
//     rejected with "invalid syntax" where CPython 3.15 accepts it.
func buildNamedExpr(yylex yyLexer, pos ast.Pos, left, right ast.Expr) ast.Expr {
	if name, ok := left.(*ast.Name); ok {
		target := &ast.Name{
			ExprBase: ast.ExprBase{Pos: ast.Pos{Lineno: name.GetLineno(), ColOffset: name.GetColOffset()}},
			Id:       name.Id,
			Ctx:      ast.Store,
		}
		return &ast.NamedExpr{ExprBase: ast.ExprBase{Pos: pos}, Target: target, Value: right}
	}
	yylex.(*yyLex).SyntaxErrorf("cannot use assignment expressions with %s", namedExprDescription(left))
	return &ast.NamedExpr{ExprBase: ast.ExprBase{Pos: pos}, Target: left, Value: right}
}

// stringAstNode wraps a STRING token value in its AST literal node.
func stringAstNode(pos ast.Pos, tok py.Object) ast.Expr {
	switch s := tok.(type) {
	case py.String:
		return &ast.Str{ExprBase: ast.ExprBase{Pos: pos}, S: s}
	case py.Bytes:
		return &ast.Bytes{ExprBase: ast.ExprBase{Pos: pos}, S: s}
	default:
		panic("not Bytes or String in strings")
	}
}

// appendJoinedValue appends v to the f-string value list, merging it into the
// previous value when both are literal string nodes. CPython 3.15 merges
// adjacent literals into one Constant in its JoinedStr; gpython has no
// Constant node, so the merged value is an *ast.Str.
func appendJoinedValue(values []ast.Expr, v ast.Expr) []ast.Expr {
	if v == nil {
		return values
	}
	if s, ok := v.(*ast.Str); ok && len(values) > 0 {
		if last, ok := values[len(values)-1].(*ast.Str); ok {
			values[len(values)-1] = &ast.Str{ExprBase: last.ExprBase, S: last.S + s.S}
			return values
		}
	}
	return append(values, v)
}

// joinFStringValues appends the values of right to a copy of left's values.
func joinFStringValues(left, right *ast.JoinedStr) []ast.Expr {
	values := make([]ast.Expr, len(left.Values))
	copy(values, left.Values)
	for _, v := range right.Values {
		values = appendJoinedValue(values, v)
	}
	return values
}

// joinStringExpr concatenates two adjacent string literals or f-strings, as in
// PEP 498's implicit concatenation of f-strings with plain literals. Mixing
// bytes and text is rejected with the same messages the 3.4 grammar used.
func joinStringExpr(yylex yyLexer, pos ast.Pos, left, right ast.Expr) ast.Expr {
	switch a := left.(type) {
	case *ast.Str:
		switch b := right.(type) {
		case *ast.Str:
			return &ast.Str{ExprBase: ast.ExprBase{Pos: pos}, S: a.S + b.S}
		case *ast.JoinedStr:
			values := []ast.Expr{a}
			for _, v := range b.Values {
				values = appendJoinedValue(values, v)
			}
			return &ast.JoinedStr{ExprBase: ast.ExprBase{Pos: pos}, Values: values}
		default:
			yylex.(*yyLex).SyntaxError("cannot mix string and nonstring literals")
			return left
		}
	case *ast.Bytes:
		switch b := right.(type) {
		case *ast.Bytes:
			return &ast.Bytes{ExprBase: ast.ExprBase{Pos: pos}, S: append(a.S, b.S...)}
		default:
			yylex.(*yyLex).SyntaxError("cannot mix bytes and nonbytes literals")
			return left
		}
	case *ast.JoinedStr:
		switch b := right.(type) {
		case *ast.Str:
			return &ast.JoinedStr{ExprBase: ast.ExprBase{Pos: pos}, Values: appendJoinedValue(append([]ast.Expr(nil), a.Values...), b)}
		case *ast.JoinedStr:
			return &ast.JoinedStr{ExprBase: ast.ExprBase{Pos: pos}, Values: joinFStringValues(a, b)}
		default:
			yylex.(*yyLex).SyntaxError("cannot mix bytes and nonbytes literals")
			return left
		}
	default:
		panic("not Bytes or String in strings")
	}
}

// conversionNumber maps an f-string conversion character to its AST code,
// which CPython 3.15 stores as the character's ASCII value.
func conversionNumber(conv string) int {
	switch conv {
	case "s":
		return int('s')
	case "r":
		return int('r')
	case "a":
		return int('a')
	default:
		panic(fmt.Sprintf("unknown f-string conversion %q", conv))
	}
}

// argumentKind identifies one item of a call or class argument list so the
// grammar can enforce PEP 448's ordering rules.
type argumentKind int

const (
	// argumentPositional is a plain positional argument or a generator
	// expression argument.
	argumentPositional argumentKind = iota
	// argumentKeyword is a named keyword argument (name=value).
	argumentKeyword
	// argumentStar is an iterable unpacking argument (*expr).
	argumentStar
	// argumentStarStar is a mapping unpacking argument (**expr).
	argumentStarStar
)

// callArguments accumulates the arguments of one call or class definition in
// source order. The grammar actions merge one argument at a time so that
// CPython 3.15's ordering errors ("positional argument follows keyword
// argument", "iterable argument unpacking follows keyword argument
// unpacking" and "positional argument follows keyword argument unpacking")
// are reported while parsing.
type callArguments struct {
	call        *ast.Call
	kind        argumentKind
	pos         ast.Pos
	sawKeyword  bool
	sawStarStar bool
}

// newCallArguments wraps a one-argument call fragment with its kind and
// initial ordering state.
func newCallArguments(kind argumentKind, pos ast.Pos, call *ast.Call) *callArguments {
	return &callArguments{
		call:        call,
		kind:        kind,
		pos:         pos,
		sawKeyword:  kind == argumentKeyword,
		sawStarStar: kind == argumentStarStar,
	}
}

// mergeCallArguments appends right to left, rejecting the PEP 448 argument
// orders CPython 3.15 rejects. A * argument may follow named keywords but not
// a ** unpacking; a positional argument may follow a * argument but neither
// named keywords nor a ** unpacking.
//
// Deviation from CPython 3.15: a syntax error found at end of input by the
// existing goyacc/lexer path reports "unexpected EOF while parsing" where
// CPython reports "invalid syntax" (for example {*a, 1:2} and x[*a:2]).
//
// Note on parser/grammar_data_test.go (the CPython 3.4 oracle): its Call and
// ClassDef dumps include the removed starargs/kwargs fields and it expects
// a(*b,c) to be a SyntaxError. The 24 grammar golden cases for those shapes
// now fail; the oracle data is not regenerated from gpython and needs a
// test-only regeneration from CPython 3.15.
func mergeCallArguments(yylex yyLexer, left, right *callArguments) *callArguments {
	switch right.kind {
	case argumentPositional:
		if left.sawStarStar {
			yylex.(*yyLex).SyntaxError("positional argument follows keyword argument unpacking")
		} else if left.sawKeyword {
			yylex.(*yyLex).SyntaxError("positional argument follows keyword argument")
		}
	case argumentStar:
		if left.sawStarStar {
			yylex.(*yyLex).SyntaxError("iterable argument unpacking follows keyword argument unpacking")
		}
	}
	left.call.Args = append(left.call.Args, right.call.Args...)
	left.call.Keywords = append(left.call.Keywords, right.call.Keywords...)
	left.kind = right.kind
	left.pos = right.pos
	if right.sawKeyword {
		left.sawKeyword = true
	}
	if right.sawStarStar {
		left.sawStarStar = true
	}
	return left
}

// slashParameterMarker is the Arg name the grammar uses to carry a `/`
// positional-only separator (PEP 570) through tfpdeftests1/vfpdeftests1.
// NAME never yields "/", so it cannot collide with a real parameter name.
const slashParameterMarker = "/"

// isSlashParameter reports whether arg is a `/` positional-only marker entry.
func isSlashParameter(arg *ast.Arg) bool {
	return arg != nil && arg.Arg == slashParameterMarker
}

// compactDefaults turns the grammar's positional default list, which is
// aligned with the parameter list and holds nil for a parameter without a
// default, into CPython's `defaults` list (only the trailing default
// expressions). buildArguments has already rejected a parameter without a
// default that follows one with a default, so the non-nil entries are a
// contiguous suffix.
func compactDefaults(defaults []ast.Expr) []ast.Expr {
	first := len(defaults)
	for i, def := range defaults {
		if def != nil {
			first = i
			break
		}
	}
	if first == len(defaults) {
		return nil
	}
	out := make([]ast.Expr, 0, len(defaults)-first)
	for _, def := range defaults[first:] {
		if def != nil {
			out = append(out, def)
		}
	}
	return out
}

// buildArguments builds the *ast.Arguments for a function or lambda parameter
// list, applying PEP 570's `/` positional-only marker and CPython 3.15's
// SyntaxError texts. positional and kwonly may contain slash marker entries;
// positionalDefaults and kwonlyDefaults are aligned with them (nil for a
// parameter without a default).
//
// CPython 3.15 error texts reproduced here (measured with python3.15 3.15.3):
// `def f(/):` and `lambda /: 1` are "invalid syntax"; `def f(/,):` and
// `lambda /,: 1` are "at least one parameter must precede /"; a second `/` is
// "/ may appear only once"; a `/` after `*` or after the `*` vararg is
// "/ must be ahead of *"; a bare `*` with no keyword-only parameter is
// "named parameters must follow bare *"; and a positional parameter without a
// default after one with a default is "parameter without a default follows
// parameter with a default".
//
// Deviations from CPython 3.15 recorded at the site:
//   - A parameter after `**kw` is reported by the grammar rule's own action as
//     "parameters cannot follow var-keyword parameter"; a `/` in that position
//     takes the same message where CPython reports it too.
//   - A duplicate parameter name is still diagnosed by symtable/symtable.go
//     with the 3.4 text "duplicate argument '<name>' in function definition"
//     where CPython 3.15 says "duplicate parameter '<name>' in function
//     definition". The old text is asserted by symtable_data_test.go, which is
//     the CPython 3.4 oracle and must not be regenerated from gpython.
//   - The error is reported at the start of the parameter list, not at the
//     offending token, because gpython's goyacc grammar has no per-token
//     source locations for parameter fragments.
func buildArguments(yylex yyLexer, pos ast.Pos, positional []*ast.Arg, positionalDefaults []ast.Expr, kwonly []*ast.Arg, kwonlyDefaults []ast.Expr, hasStar bool, vararg *ast.Arg, kwarg *ast.Arg, trailingComma bool) *ast.Arguments {
	args := &ast.Arguments{Pos: pos}

	// A bare single `/` with no parameters is legal nowhere. CPython reports
	// "invalid syntax" without a trailing comma and the "at least one
	// parameter" rule with one.
	if len(positional) == 1 && isSlashParameter(positional[0]) {
		if trailingComma {
			yylex.(*yyLex).SyntaxError("at least one parameter must precede /")
		} else {
			yylex.(*yyLex).SyntaxError("invalid syntax")
		}
		return args
	}

	// Locate the positional-only marker among the positional parameters.
	slashCount := 0
	slashIndex := -1
	for i, arg := range positional {
		if isSlashParameter(arg) {
			slashCount++
			slashIndex = i
		}
	}
	if slashCount > 1 {
		yylex.(*yyLex).SyntaxError("/ may appear only once")
		return args
	}
	if slashCount == 1 && slashIndex == 0 {
		yylex.(*yyLex).SyntaxError("at least one parameter must precede /")
		return args
	}
	if hasStar {
		for _, arg := range kwonly {
			if isSlashParameter(arg) {
				yylex.(*yyLex).SyntaxError("/ must be ahead of *")
				return args
			}
		}
	}

	// Split the positional parameters into posonlyargs and args and validate
	// the default ordering over the combined list (a default must be followed
	// only by parameters with defaults; defaults are bound to the trailing
	// positional parameters).
	var posonly []*ast.Arg
	var regular []*ast.Arg
	var combinedDefaults []ast.Expr
	seenDefault := false
	for i, arg := range positional {
		if isSlashParameter(arg) {
			continue
		}
		var def ast.Expr
		if i < len(positionalDefaults) {
			def = positionalDefaults[i]
		}
		if def != nil {
			seenDefault = true
		} else if seenDefault {
			yylex.(*yyLex).SyntaxError("parameter without a default follows parameter with a default")
			return args
		}
		if slashCount == 1 && i < slashIndex {
			posonly = append(posonly, arg)
		} else {
			regular = append(regular, arg)
		}
		combinedDefaults = append(combinedDefaults, def)
	}
	if len(posonly) == 0 {
		posonly = nil
	}
	if len(regular) == 0 {
		regular = nil
	}
	args.Posonlyargs = posonly
	args.Args = regular
	args.Defaults = compactDefaults(combinedDefaults)

	// Keyword-only parameters keep their default list aligned with the
	// parameter list, using nil for a parameter with no default, as CPython's
	// kw_defaults does. Keyword-only defaults may be followed by parameters
	// without defaults, so there is no ordering check here.
	var kwArgs []*ast.Arg
	var kwDefs []ast.Expr
	for i, arg := range kwonly {
		if isSlashParameter(arg) {
			// Already reported above when hasStar is true; skip a marker in
			// any other shape so it never reaches the AST as a parameter.
			continue
		}
		kwArgs = append(kwArgs, arg)
		var def ast.Expr
		if i < len(kwonlyDefaults) {
			def = kwonlyDefaults[i]
		}
		kwDefs = append(kwDefs, def)
	}
	if hasStar && vararg == nil && len(kwArgs) == 0 {
		yylex.(*yyLex).SyntaxError("named parameters must follow bare *")
		return args
	}
	if len(kwArgs) == 0 {
		kwArgs = nil
		kwDefs = nil
	}
	args.Vararg = vararg
	args.Kwonlyargs = kwArgs
	args.KwDefaults = kwDefs
	args.Kwarg = kwarg
	return args
}

// buildAnnAssign validates an annotated assignment target and returns an
// *ast.AnnAssign statement. simple is 1 only for the unparenthesised NAME
// grammar rule and 0 for every other target, matching CPython 3.15's
// AnnAssign.simple (measured with python3.15 3.15.3: `(x): int = 1` has
// simple=0 and does not store the annotation).
//
// CPython 3.15 error texts reproduced here: a tuple target
// ("only single target (not tuple) can be annotated"), a list target
// ("only single target (not list) can be annotated"), and every other
// non-target expression ("illegal target for annotation").
//
// Deviation from CPython 3.15: the error is reported at the start of the
// grammar rule rather than at the target expression's own line and column,
// because gpython's goyacc grammar keeps only the rule-start position.
func buildAnnAssign(yylex yyLexer, pos ast.Pos, target ast.Expr, annotation ast.Expr, value ast.Expr, simple int) ast.Stmt {
	stmt := &ast.AnnAssign{
		StmtBase:   ast.StmtBase{Pos: pos},
		Target:     target,
		Annotation: annotation,
		Value:      value,
		Simple:     simple,
	}
	switch target.(type) {
	case *ast.Name, *ast.Attribute, *ast.Subscript:
		// Legal annotated assignment targets.
	case *ast.Tuple:
		yylex.(*yyLex).SyntaxError("only single target (not tuple) can be annotated")
		return stmt
	case *ast.List:
		yylex.(*yyLex).SyntaxError("only single target (not list) can be annotated")
		return stmt
	default:
		yylex.(*yyLex).SyntaxError("illegal target for annotation")
		return stmt
	}
	setCtx(yylex, target, ast.Store)
	return stmt
}

%}

%union {
	pos		ast.Pos		// kept up to date by the lexer
	str		string
	obj		py.Object
	mod		ast.Mod
	stmt		ast.Stmt
	stmts		[]ast.Stmt
	expr		ast.Expr
	exprs		[]ast.Expr
	op		ast.OperatorNumber
	cmpop		ast.CmpOp
	comma		bool
	comprehensions	[]ast.Comprehension
	isExpr		bool
	slice		ast.Slicer
	call		*ast.Call
	callargs	*callArguments
	level		int
	alias		*ast.Alias
	aliases		[]*ast.Alias
	identifiers	[]ast.Identifier
	ifstmt		*ast.If
	lastif		*ast.If
	exchandlers	[]*ast.ExceptHandler
	withitem	*ast.WithItem
	withitems	[]*ast.WithItem
	arg		*ast.Arg
	args		[]*ast.Arg
	arguments	*ast.Arguments
}

%type <expr> strings fstring fstring_part fstring_field
%type <exprs> fstring_parts
%type <mod> inputs file_input single_input eval_input
%type <stmts> simple_stmt stmt nl_or_stmt small_stmts stmts suite optional_else
%type <stmt> compound_stmt small_stmt expr_stmt del_stmt pass_stmt flow_stmt import_stmt global_stmt nonlocal_stmt assert_stmt break_stmt continue_stmt return_stmt raise_stmt yield_stmt import_name import_from while_stmt if_stmt for_stmt try_stmt with_stmt funcdef classdef classdef_or_funcdef decorated
%type <op> augassign
%type <expr> expr_or_star_expr expr star_expr xor_expr and_expr shift_expr arith_expr term factor power trailer atom test_or_star_expr test not_test lambdef test_nocond lambdef_nocond or_test and_test comparison testlist testlist_star_expr yield_expr_or_testlist yield_expr yield_expr_or_testlist_star_expr dictorsetmaker sliceop except_clause optional_return_type decorator optional_assign_rhs named_expr named_or_star_expr
%type <exprs> exprlist dict_entry dict_entries set_entries comp_if comp_iter expr_or_star_exprs test_or_star_exprs named_or_star_exprs tests trailers equals_yield_expr_or_testlist_star_expr decorators
%type <cmpop> comp_op
%type <comma> optional_comma
%type <comprehensions> comp_for
%type <slice> subscript subscriptlist subscripts
%type <call> arglist optional_arglist_call optional_arglist
%type <callargs> argument arguments
%type <level> dot dots
%type <str> dotted_name from_arg
%type <identifiers> names
%type <alias> dotted_as_name import_as_name
%type <aliases> dotted_as_names import_as_names import_from_arg
%type <ifstmt> elifs
%type <exchandlers> except_clauses
%type <withitem> with_item
%type <withitems> with_items
%type <arg> vfpdeftest vfpdef optional_vfpdef tfpdeftest tfpdef optional_tfpdef
%type <args> vfpdeftests vfpdeftests1 tfpdeftests tfpdeftests1
%type <arguments> varargslist parameters optional_typedargslist typedargslist

%token NEWLINE
%token ENDMARKER
%token <str> NAME
%token INDENT
%token DEDENT
%token <obj> STRING
%token <obj> NUMBER

%token PLINGEQ // !=
%token PERCEQ // %=
%token ANDEQ // &=
%token STARSTAR // **
%token STARSTAREQ // **=
%token STAREQ // *=
%token PLUSEQ // +=
%token MINUSEQ // -=
%token MINUSGT // ->
%token ELIPSIS // ...
%token DIVDIV // //
%token DIVDIVEQ // //=
%token DIVEQ // /=
%token LTLT // <<
%token LTLTEQ // <<=
%token LTEQ // <=
%token LTGT // <>
%token EQEQ // ==
%token GTEQ // >=
%token GTGT // >>
%token GTGTEQ // >>=
%token HATEQ // ^=
%token PIPEEQ // |=
%token COLONEQUAL // :=

%token FALSE // False
%token NONE // None
%token TRUE // True
%token AND // and
%token AS // as
%token ASSERT // assert
%token BREAK // break
%token CLASS // class
%token CONTINUE // continue
%token DEF // def
%token DEL // del
%token ELIF // elif
%token ELSE // else
%token EXCEPT // except
%token FINALLY // finally
%token FOR // for
%token FROM // from
%token GLOBAL // global
%token IF // if
%token IMPORT // import
%token IN // in
%token IS // is
%token LAMBDA // lambda
%token NONLOCAL // nonlocal
%token NOT // not
%token OR // or
%token PASS // pass
%token RAISE // raise
%token RETURN // return
%token TRY // try
%token WHILE // while
%token WITH // with
%token YIELD // yield

%token '(' ')' '[' ']' ':' ',' ';' '+' '-' '*' '/' '|' '&' '<' '>' '=' '.' '%' '{' '}' '^' '~' '@'

%token SINGLE_INPUT FILE_INPUT EVAL_INPUT

// F-string tokens are declared after the pre-existing tokens so that adding
// them does not renumber the existing token constants (parser/lexer_test.go
// asserts some of the generated numbers).
%token FSTRING_START
%token <obj> FSTRING_MIDDLE
%token <str> FSTRING_CONVERSION
%token FSTRING_END

// Note:  Changing the grammar specified in this file will most likely
//        require corresponding changes in the parser module
//        (../Modules/parsermodule.c).  If you can't make the changes to
//        that module yourself, please co-ordinate the required changes
//        with someone who can; ask around on python-dev for help.  Fred
//        Drake <fdrake@acm.org> will probably be listening there.

// NOTE WELL: You should also follow all the steps listed in PEP 306,
// "How to Change Python's Grammar"

// Start symbols for the grammar:
//       single_input is a single interactive statement;
//       file_input is a module or sequence of commands read from an input file;
//       eval_input is the input for the eval() functions.
// NB: compound_stmt in single_input is followed by extra NEWLINE!

%%

// Start of grammar. This has 3 pseudo tokens which say which
// direction through the rest of the grammar we take.
inputs:
	SINGLE_INPUT single_input
	{
		yylex.(*yyLex).mod = $2
		return 0
	}
|	FILE_INPUT file_input
	{
		yylex.(*yyLex).mod = $2
		return 0
	}
|	EVAL_INPUT eval_input
	{
		yylex.(*yyLex).mod = $2
		return 0
	}

single_input:
/*	NEWLINE
	{
		// This is in the python grammar, but the interpreter
		// just gives "unexpected EOF while parsing" when you
		// give it a \n
		$$ = &ast.Interactive{ModBase: ast.ModBase{Pos: $<pos>$}}
	}
|*/	simple_stmt
	{
		$$ = &ast.Interactive{ModBase: ast.ModBase{Pos: $<pos>$}, Body: $1}
	}
|	compound_stmt NEWLINE
	{
		//  NB: compound_stmt in single_input is followed by extra NEWLINE!
		$$ = &ast.Interactive{ModBase: ast.ModBase{Pos: $<pos>$}, Body: []ast.Stmt{$1}}
	}

//file_input: (NEWLINE | stmt)* ENDMARKER
file_input:
	nl_or_stmt ENDMARKER
	{
		$$ = &ast.Module{ModBase: ast.ModBase{Pos: $<pos>$}, Body: $1}
	}

// (NEWLINE | stmt)*
nl_or_stmt:
	{
		$$ = nil
	}
|	nl_or_stmt NEWLINE
	{
	}
|	nl_or_stmt stmt
	{
		$$ = append($$, $2...)
	}

//eval_input: testlist NEWLINE* ENDMARKER
eval_input:
	testlist nls ENDMARKER
	{
		$$ = &ast.Expression{ModBase: ast.ModBase{Pos: $<pos>$}, Body: $1}
	}

// NEWLINE*
nls:
|	nls NEWLINE

optional_arglist:
	{
		$$ = &ast.Call{ExprBase: ast.ExprBase{Pos: $<pos>$}}
	}
|	arglist
	{
		$$ = $1
	}

optional_arglist_call:
	{
		$$ = nil
	}
|	'(' optional_arglist ')'
	{
		$$ = $2
	}

decorator:
	'@' dotted_name optional_arglist_call NEWLINE
	{
		fn := &ast.Name{ExprBase: ast.ExprBase{Pos: $<pos>$}, Id: ast.Identifier($2), Ctx: ast.Load}
		if $3 == nil {
			$$ = fn
		} else {
			call := *$3
			call.Func = fn
			$$ = &call
		}
	}

decorators:
	decorator
	{
		$$ = nil
		$$ = append($$, $1)
	}
|	decorators decorator
	{
		$$ = append($$, $2)
	}

classdef_or_funcdef:
	classdef
	{
		$$ = $1
	}
|	funcdef
	{
		$$ = $1
	}

decorated:
	decorators classdef_or_funcdef
	{
		switch x := ($2).(type) {
		case *ast.ClassDef:
			x.DecoratorList = $1
			$$ = x
		case *ast.FunctionDef:
			x.DecoratorList = $1
			$$ = x
		default:
			panic("bad type for decorated")
		}
	}

optional_return_type:
	{
		$$ = nil
	}
|	MINUSGT test
	{
		$$ = $2
	}

funcdef:
	DEF NAME parameters optional_return_type ':' suite
	{
		$$ = &ast.FunctionDef{StmtBase: ast.StmtBase{Pos: $<pos>$}, Name: ast.Identifier($2), Args: $3, Body: $6, Returns: $4}
	}

parameters:
	'(' optional_typedargslist ')'
	{
		$$ = $2
	}

optional_typedargslist:
	{
		$$ = &ast.Arguments{Pos: $<pos>$}
	}
|	typedargslist
	{
		$$ = $1
	}

// (',' tfpdef ['=' test])*
// The default value is carried in the separate $<expr> slot and is always
// appended to the parallel $<exprs> list (nil when the parameter has no
// default), so buildArguments can tell `a=1, b` from `a, b=1` and report
// CPython 3.15's "parameter without a default follows parameter with a
// default". A bare `/` is a positional-only marker (PEP 570) carried as an
// Arg named slashParameterMarker through the list.
tfpdeftest:
	tfpdef
	{
		$$ = $1
		$<expr>$ = nil
	}
|	tfpdef '=' test
	{
		$$ = $1
		$<expr>$ = $3
	}
|	'/'
	{
		$$ = &ast.Arg{Pos: $<pos>$, Arg: ast.Identifier(slashParameterMarker)}
		$<expr>$ = nil
	}

tfpdeftests:
	{
		$$ = nil
		$<exprs>$ = nil
	}
|	tfpdeftests ',' tfpdeftest
	{
		$$ = append($$, $3)
		$<exprs>$ = append($<exprs>$, $<expr>3)
	}

tfpdeftests1:
	tfpdeftest
	{
		$$ = []*ast.Arg{$1}
		$<exprs>$ = []ast.Expr{$<expr>1}
	}
|	tfpdeftests1 ',' tfpdeftest
	{
		$$ = append($$, $3)
		$<exprs>$ = append($<exprs>$, $<expr>3)
	}

optional_tfpdef:
	{
		$$ = nil
	}
|	tfpdef
	{
		$$ = $1
	}

// The parameter list of a def. buildArguments splits the `/` positional-only
// marker, applies the PEP 570 rules and reports CPython 3.15's error texts.
// A parameter list may end with a trailing comma (also after `**kw`).
typedargslist: 
	tfpdeftests1 optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, $1, $<exprs>1, nil, nil, false, nil, nil, $2)
	}
|	tfpdeftests1 ',' '*' optional_tfpdef tfpdeftests optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, $1, $<exprs>1, $5, $<exprs>5, true, $4, nil, $6)
	}
|	tfpdeftests1 ',' '*' optional_tfpdef tfpdeftests ',' STARSTAR tfpdef optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, $1, $<exprs>1, $5, $<exprs>5, true, $4, $8, $9)
	}
|	tfpdeftests1 ',' STARSTAR tfpdef optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, $1, $<exprs>1, nil, nil, false, nil, $4, $5)
	}
|	'*' optional_tfpdef tfpdeftests optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, nil, nil, $3, $<exprs>3, true, $2, nil, $4)
	}
|	'*' optional_tfpdef tfpdeftests ',' STARSTAR tfpdef optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, nil, nil, $3, $<exprs>3, true, $2, $6, $7)
	}
|	STARSTAR tfpdef optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, nil, nil, nil, nil, false, nil, $2, $3)
	}
|	tfpdeftests1 ',' STARSTAR tfpdef ',' tfpdeftests1 optional_comma
	{
		// CPython 3.15: "parameters cannot follow var-keyword parameter".
		yylex.(*yyLex).SyntaxError("parameters cannot follow var-keyword parameter")
		$$ = &ast.Arguments{Pos: $<pos>$}
	}

tfpdef:
	NAME
	{
		$$ = &ast.Arg{Pos: $<pos>$, Arg: ast.Identifier($1)}
	}
|	NAME ':' test
	{
		$$ = &ast.Arg{Pos: $<pos>$, Arg: ast.Identifier($1), Annotation: $3}
	}

// The lambda parameter list. Same default alignment and `/` marker handling
// as tfpdeftest/tfpdeftests, but a parameter cannot carry an annotation.
vfpdeftest:
	vfpdef
	{
		$$ = $1
		$<expr>$ = nil
	}
|	vfpdef '=' test
	{
		$$ = $1
		$<expr>$ = $3
	}
|	'/'
	{
		$$ = &ast.Arg{Pos: $<pos>$, Arg: ast.Identifier(slashParameterMarker)}
		$<expr>$ = nil
	}

vfpdeftests:
	{
		$$ = nil
		$<exprs>$ = nil
	}
|	vfpdeftests ',' vfpdeftest
	{
		$$ = append($$, $3)
		$<exprs>$ = append($<exprs>$, $<expr>3)
	}

vfpdeftests1:
	vfpdeftest
	{
		$$ = []*ast.Arg{$1}
		$<exprs>$ = []ast.Expr{$<expr>1}
	}
|	vfpdeftests1 ',' vfpdeftest
	{
		$$ = append($$, $3)
		$<exprs>$ = append($<exprs>$, $<expr>3)
	}

optional_vfpdef:
	{
		$$ = nil
	}
|	vfpdef
	{
		$$ = $1
	}

// The parameter list of a lambda, sharing buildArguments with typedargslist.
varargslist:
	vfpdeftests1 optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, $1, $<exprs>1, nil, nil, false, nil, nil, $2)
	}
|	vfpdeftests1 ',' '*' optional_vfpdef vfpdeftests optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, $1, $<exprs>1, $5, $<exprs>5, true, $4, nil, $6)
	}
|	vfpdeftests1 ',' '*' optional_vfpdef vfpdeftests ',' STARSTAR vfpdef optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, $1, $<exprs>1, $5, $<exprs>5, true, $4, $8, $9)
	}
|	vfpdeftests1 ',' STARSTAR vfpdef optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, $1, $<exprs>1, nil, nil, false, nil, $4, $5)
	}
|	'*' optional_vfpdef vfpdeftests optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, nil, nil, $3, $<exprs>3, true, $2, nil, $4)
	}
|	'*' optional_vfpdef vfpdeftests ',' STARSTAR vfpdef optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, nil, nil, $3, $<exprs>3, true, $2, $6, $7)
	}
|	STARSTAR vfpdef optional_comma
	{
		$$ = buildArguments(yylex, $<pos>$, nil, nil, nil, nil, false, nil, $2, $3)
	}
|	vfpdeftests1 ',' STARSTAR vfpdef ',' vfpdeftests1 optional_comma
	{
		// CPython 3.15: "parameters cannot follow var-keyword parameter".
		yylex.(*yyLex).SyntaxError("parameters cannot follow var-keyword parameter")
		$$ = &ast.Arguments{Pos: $<pos>$}
	}

vfpdef:
	NAME
	{
		$$ = &ast.Arg{Pos: $<pos>$, Arg: ast.Identifier($1)}
	}

stmt:
	simple_stmt
	{
		$$ = $1
	}
|	compound_stmt
	{
		$$ = []ast.Stmt{$1}
	}

optional_semicolon: | ';'

small_stmts:
	small_stmt
	{
		$$ = nil
		$$ = append($$, $1)
	}
|	small_stmts ';' small_stmt
	{
		$$ = append($$, $3)
	}

simple_stmt:
	small_stmts optional_semicolon NEWLINE
	{
		$$ = $1
	}

small_stmt:
	expr_stmt
	{
		$$ = $1
	}
|	del_stmt
	{
		$$ = $1
	}
|	pass_stmt
	{
		$$ = $1
	}
|	flow_stmt
	{
		$$ = $1
	}
|	import_stmt
	{
		$$ = $1
	}
|	global_stmt
	{
		$$ = $1
	}
|	nonlocal_stmt
	{
		$$ = $1
	}
|	assert_stmt
	{
		$$ = $1
	}

/*
expr_stmt: testlist_star_expr (augassign (yield_expr|testlist) |
                     ('=' (yield_expr|testlist_star_expr))*)

expr_stmt:
testlist_star_expr (
    augassign (
        yield_expr|testlist
    ) | (
        '=' (
            yield_expr|testlist_star_expr
        )
    )*
)


expr_stmt: testlist_star_expr augassign yield_expr
expr_stmt: testlist_star_expr augassign testlist
expr_stmt: testlist_star_expr ('=' (yield_expr|testlist_star_expr))*
*/

expr_stmt:
	testlist_star_expr augassign yield_expr_or_testlist
	{
		target := $1
		if _, isNamed := target.(*ast.NamedExpr); isNamed {
			// CPython 3.15's wording for a named expression in an augmented
			// assignment target.
			yylex.(*yyLex).SyntaxError("'named expression' is an illegal expression for augmented assignment")
		} else {
			setCtx(yylex, target, ast.Store)
		}
		$$ = &ast.AugAssign{StmtBase: ast.StmtBase{Pos: $<pos>$}, Target: target, Op: $2, Value: $3}
	}
|	testlist_star_expr equals_yield_expr_or_testlist_star_expr
	{
		targets := []ast.Expr{$1}
		targets = append(targets, $2...)
		value := targets[len(targets)-1]
		targets = targets[:len(targets)-1]
		// CPython 3.15 reports a bare named expression as the first target
		// with a contextual hint ("here. Maybe you meant ..."); a named
		// expression in a later target or inside a tuple/list gets the plain
		// "cannot assign to named expression" text from setCtx.
		if len(targets) == 1 {
			if _, isNamed := targets[0].(*ast.NamedExpr); isNamed {
				yylex.(*yyLex).SyntaxError("cannot assign to named expression here. Maybe you meant '==' instead of '='?")
			} else {
				setCtxs(yylex, targets, ast.Store)
			}
		} else {
			setCtxs(yylex, targets, ast.Store)
		}
		$$ = &ast.Assign{StmtBase: ast.StmtBase{Pos: $<pos>$}, Targets: targets, Value: value}
	}
|	testlist_star_expr
	{
		$$ = &ast.ExprStmt{StmtBase: ast.StmtBase{Pos: $<pos>$}, Value: $1}
	}
// PEP 526 annotated assignment. The bare NAME alternative (simple=1) is
// listed before the general target alternative: goyacc resolves the
// shift/reduce conflict on NAME with lookahead ':' by shifting ':', so an
// unparenthesised NAME takes the simple=1 path and every other target
// (attribute, subscript, parenthesised name, literal, call, tuple, ...)
// takes the second, where buildAnnAssign validates it and sets simple=0.
|	NAME ':' test optional_assign_rhs
	{
		target := &ast.Name{ExprBase: ast.ExprBase{Pos: $<pos>$}, Id: ast.Identifier($1), Ctx: ast.Load}
		$$ = buildAnnAssign(yylex, $<pos>$, target, $3, $4, 1)
	}
|	testlist_star_expr ':' test optional_assign_rhs
	{
		$$ = buildAnnAssign(yylex, $<pos>$, $1, $3, $4, 0)
	}

// The optional `= value` of an annotated assignment. CPython 3.15's
// annotated_rhs is a yield expression or a starred expression list, so
// `x: int = 1, 2` is a tuple value while `x: int = 1, y: int` is a syntax
// error at the second ':'. Value is nil for a bare annotation.
optional_assign_rhs:
	{
		$$ = nil
	}
|	'=' yield_expr_or_testlist_star_expr
	{
		$$ = $2
	}

yield_expr_or_testlist:
	yield_expr
	{
		$$ = $1
	}
|	testlist
	{
		$$ = $1
	}

yield_expr_or_testlist_star_expr:
	yield_expr
	{
		$$ = $1
	}
|	testlist_star_expr
	{
		$$ = $1
	}

equals_yield_expr_or_testlist_star_expr:
	'=' yield_expr_or_testlist_star_expr
	{
		$$ = nil
		$$ = append($$, $2)
	}
|	equals_yield_expr_or_testlist_star_expr '=' yield_expr_or_testlist_star_expr
	{
		$$ = append($$, $3)
	}

test_or_star_exprs:
	test_or_star_expr
	{
		$$ = nil
		$$ = append($$, $1)
	}
|	test_or_star_exprs ',' test_or_star_expr
	{
		$$ = append($$, $3)
	}

test_or_star_expr:
	test
	{
		$$ = $1
	}
|	star_expr
	{
		$$ = $1
	}

// named_expr is CPython 3.15's named_expression (PEP 572): a walrus
// assignment expression or an ordinary test. It is used only in the grammar
// positions where CPython allows a top-level walrus: an if/elif/while test, a
// parenthesised expression or display, a set element, a subscript index, a
// call positional argument and a comprehension element. The bare
// test_or_star_expr grammar used for statement expressions, assignment RHSs,
// return values and annotation values deliberately keeps rejecting an
// unparenthesised walrus with CPython's "invalid syntax".
//
// The walrus target is checked by buildNamedExpr, which accepts only a Name
// and otherwise reports CPython's "cannot use assignment expressions with
// <kind>" text.
named_expr:
	test
	{
		$$ = $1
	}
|	test COLONEQUAL test
	{
		$$ = buildNamedExpr(yylex, $<pos>$, $1, $3)
	}

named_or_star_expr:
	named_expr
	{
		$$ = $1
	}
|	star_expr
	{
		$$ = $1
	}

named_or_star_exprs:
	named_or_star_expr
	{
		$$ = nil
		$$ = append($$, $1)
	}
|	named_or_star_exprs ',' named_or_star_expr
	{
		$$ = append($$, $3)
	}

optional_comma:
	{
		$$ = false
	}
|	','
	{
		$$ = true
	}

testlist_star_expr:
	test_or_star_exprs optional_comma
	{
		$$ = tupleOrExpr($<pos>$, $1, $2)
	}

augassign:
	PLUSEQ
	{
		$$ = ast.Add
	}
|	MINUSEQ
	{
		$$ = ast.Sub
	}
|	STAREQ
	{
		$$ = ast.Mult
	}
|	DIVEQ
	{
		$$ = ast.Div
	}
|	PERCEQ
	{
		$$ = ast.Modulo
	}
|	ANDEQ
	{
		$$ = ast.BitAnd
	}
|	PIPEEQ
	{
		$$ = ast.BitOr
	}
|	HATEQ
	{
		$$ = ast.BitXor
	}
|	LTLTEQ
	{
		$$ = ast.LShift
	}
|	GTGTEQ
	{
		$$ = ast.RShift
	}
|	STARSTAREQ
	{
		$$ = ast.Pow
	}
|	DIVDIVEQ
	{
		$$ = ast.FloorDiv
	}

// For normal assignments, additional restrictions enforced by the interpreter
del_stmt:
	DEL exprlist
	{
		setCtxs(yylex, $2, ast.Del)
		$$ = &ast.Delete{StmtBase: ast.StmtBase{Pos: $<pos>$}, Targets: $2}
	}

pass_stmt:
	PASS
	{
		$$ = &ast.Pass{StmtBase: ast.StmtBase{Pos: $<pos>$}}
	}

flow_stmt:
	break_stmt
	{
		$$ = $1
	}
|	continue_stmt
	{
		$$ = $1
	}
|	return_stmt
	{
		$$ = $1
	}
|	raise_stmt
	{
		$$ = $1
	}
|	yield_stmt
	{
		$$ = $1
	}

break_stmt:
	BREAK
	{
		$$ = &ast.Break{StmtBase: ast.StmtBase{Pos: $<pos>$}}
	}

continue_stmt:
	CONTINUE
	{
		$$ = &ast.Continue{StmtBase: ast.StmtBase{Pos: $<pos>$}}
	}

return_stmt:
	RETURN
	{
		$$ = &ast.Return{StmtBase: ast.StmtBase{Pos: $<pos>$}}
	}
|	RETURN testlist
	{
		$$ = &ast.Return{StmtBase: ast.StmtBase{Pos: $<pos>$}, Value: $2}
	}

yield_stmt:
	yield_expr
	{
		$$ = &ast.ExprStmt{StmtBase: ast.StmtBase{Pos: $<pos>$}, Value: $1}
	}

raise_stmt:
	RAISE
	{
		$$ = &ast.Raise{StmtBase: ast.StmtBase{Pos: $<pos>$}}
	}
|	RAISE test
	{
		$$ = &ast.Raise{StmtBase: ast.StmtBase{Pos: $<pos>$}, Exc: $2}
	}
|	RAISE test FROM test
	{
		$$ = &ast.Raise{StmtBase: ast.StmtBase{Pos: $<pos>$}, Exc: $2, Cause: $4}
	}

import_stmt:
	import_name
	{
		$$ = $1
	}
|	import_from
	{
		$$ = $1
	}

import_name:
	IMPORT dotted_as_names
	{
		$$ = &ast.Import{StmtBase: ast.StmtBase{Pos: $<pos>$}, Names: $2}
	}

// note below: the '.' | ELIPSIS is necessary because '...' is tokenized as ELIPSIS
dot:
	'.'
	{
		$$ = 1
	}
|	ELIPSIS
	{
		$$ = 3
	}

dots:
	dot
	{
		$$ = $1
	}
|	dots dot
	{
		$$ += $2
	}

from_arg:
	dotted_name
	{
		$<level>$ = 0
		$$ = $1
	}
|	dots dotted_name
	{
		$<level>$ = $1
		$$ = $2
	}
|	dots
	{
		$<level>$ = $1
		$$ = ""
	}

import_from_arg:
	'*'
	{
		$$ = []*ast.Alias{&ast.Alias{Pos: $<pos>$, Name: ast.Identifier("*")}}
	}
|	'(' import_as_names optional_comma ')'
	{
		$$ = $2
	}
|	import_as_names optional_comma
	{
		$$ = $1
	}

import_from:
	FROM from_arg IMPORT import_from_arg
	{
		$$ = &ast.ImportFrom{StmtBase: ast.StmtBase{Pos: $<pos>$}, Module: ast.Identifier($2), Names: $4, Level: $<level>2}
	}

import_as_name:
	NAME
	{
		$$ = &ast.Alias{Pos: $<pos>$, Name: ast.Identifier($1)}
	}
|	NAME AS NAME
	{
		$$ = &ast.Alias{Pos: $<pos>$, Name: ast.Identifier($1), AsName: ast.Identifier($3)}
	}

dotted_as_name:
	dotted_name
	{
		$$ = &ast.Alias{Pos: $<pos>$, Name: ast.Identifier($1)}
	}
|	dotted_name AS NAME
	{
		$$ = &ast.Alias{Pos: $<pos>$, Name: ast.Identifier($1), AsName: ast.Identifier($3)}
	}

import_as_names:
	import_as_name
	{
		$$ = nil
		$$ = append($$, $1)
	}
|	import_as_names ',' import_as_name
	{
		$$ = append($$, $3)
	}

dotted_as_names:
	dotted_as_name
	{
		$$ = nil
		$$ = append($$, $1)
	}
|	dotted_as_names ',' dotted_as_name
	{
		$$ = append($$, $3)
	}

dotted_name:
	NAME
	{
		$$ = $1
	}
|	dotted_name '.' NAME
	{
		$$ += "." + $3
	}

names:
	NAME
	{
		$$ = nil
		$$ = append($$, ast.Identifier($1))
	}
|	names ',' NAME
	{
		$$ = append($$, ast.Identifier($3))
	}

global_stmt:
	GLOBAL names
	{
		$$ = &ast.Global{StmtBase: ast.StmtBase{Pos: $<pos>$}, Names: $2}
	}

nonlocal_stmt:
	NONLOCAL names
	{
		$$ = &ast.Nonlocal{StmtBase: ast.StmtBase{Pos: $<pos>$}, Names: $2}
	}

tests:
	test
	{
		$$ = nil
		$$ = append($$, $1)
	}
|	tests ',' test
	{
		$$ = append($$, $3)
	}

assert_stmt:
	ASSERT test
	{
		$$ = &ast.Assert{StmtBase: ast.StmtBase{Pos: $<pos>$}, Test: $2}
	}
|	ASSERT test ',' test
	{
		$$ = &ast.Assert{StmtBase: ast.StmtBase{Pos: $<pos>$}, Test: $2, Msg: $4}
	}

compound_stmt:
	if_stmt
	{
		$$ = $1
	}
|	while_stmt
	{
		$$ = $1
	}
|	for_stmt
	{
		$$ = $1
	}
|	try_stmt
	{
		$$ = $1
	}
|	with_stmt
	{
		$$ = $1
	}
|	funcdef
	{
		$$ = $1
	}
|	classdef
	{
		$$ = $1
	}
|	decorated
	{
		$$ = $1
	}

elifs:
	{
		$$ = nil
		$<lastif>$ = nil
	}
|	elifs ELIF named_expr ':' suite
	{
		elifs := $$
		newif := &ast.If{StmtBase: ast.StmtBase{Pos: $<pos>$}, Test: $3, Body: $5}
		if elifs == nil {
			$$ = newif
		} else {
			$<lastif>$.Orelse = []ast.Stmt{newif}
		}
		$<lastif>$ = newif
	}

optional_else:
	{
		$$ = nil
	}
|	ELSE ':' suite
	{
		$$ = $3
	}

if_stmt:
	IF named_expr ':' suite elifs optional_else
	{
		newif := &ast.If{StmtBase: ast.StmtBase{Pos: $<pos>$}, Test: $2, Body: $4}
		$$ = newif
		elifs := $5
		optional_else := $6
		if len(optional_else) != 0 {
			if elifs != nil {
				$<lastif>5.Orelse = optional_else
				newif.Orelse = []ast.Stmt{elifs}
			} else {
				newif.Orelse = optional_else
			}
		} else {
			if elifs != nil {
				newif.Orelse = []ast.Stmt{elifs}
			}
		}
	}

while_stmt:
	WHILE named_expr ':' suite optional_else
	{
		$$ = &ast.While{StmtBase: ast.StmtBase{Pos: $<pos>$}, Test: $2, Body: $4, Orelse: $5}
	}

for_stmt:
	FOR exprlist IN testlist ':' suite optional_else
	{
		target := tupleOrExpr($<pos>$, $2, false)
		setCtx(yylex, target, ast.Store)
		$$ = &ast.For{StmtBase: ast.StmtBase{Pos: $<pos>$}, Target: target, Iter: $4, Body: $6, Orelse: $7}
	}

except_clauses:
	{
		$$ = nil
	}
|	except_clauses except_clause ':' suite
	{
		exc := &ast.ExceptHandler{Pos: $<pos>$, ExprType: $2, Name: ast.Identifier($<str>2), Body: $4}
		$$ = append($$, exc)
	}

try_stmt:
	TRY ':' suite except_clauses
	{
		$$ = &ast.Try{StmtBase: ast.StmtBase{Pos: $<pos>$}, Body: $3, Handlers: $4}
	}
|	TRY ':' suite except_clauses ELSE ':' suite
	{
		$$ = &ast.Try{StmtBase: ast.StmtBase{Pos: $<pos>$}, Body: $3, Handlers: $4, Orelse: $7}
	}
|	TRY ':' suite except_clauses FINALLY ':' suite
	{
		$$ = &ast.Try{StmtBase: ast.StmtBase{Pos: $<pos>$}, Body: $3, Handlers: $4, Finalbody: $7}
	}
|	TRY ':' suite except_clauses ELSE ':' suite FINALLY ':' suite
	{
		$$ = &ast.Try{StmtBase: ast.StmtBase{Pos: $<pos>$}, Body: $3, Handlers: $4, Orelse: $7, Finalbody: $10}
	}

with_items:
	with_item
	{
		$$ = nil
		$$ = append($$, $1)
	}
|	with_items ',' with_item
	{
		$$ = append($$, $3)
	}

with_stmt:
	WITH with_items ':' suite
	{
		$$ = &ast.With{StmtBase: ast.StmtBase{Pos: $<pos>$}, Items: $2, Body: $4}
	}

with_item:
	test
	{
		$$ = &ast.WithItem{Pos: $<pos>$, ContextExpr: $1}
	}
|	test AS expr
	{
		v := $3
		setCtx(yylex, v, ast.Store)
		$$ = &ast.WithItem{Pos: $<pos>$, ContextExpr: $1, OptionalVars: v}
	}

// NB compile.c makes sure that the default except clause is last
except_clause:
	EXCEPT
	{
		$$ = nil
		$<str>$ = ""
	}
|	EXCEPT test
	{
		$$ = $2
		$<str>$ = ""
	}
|	EXCEPT test AS NAME
	{
		$$ = $2
		$<str>$ = $4
	}

stmts:
	stmt
	{
		$$ = nil
		$$ = append($$, $1...)
	}
|	stmts stmt
	{
		$$ = append($$, $2...)
	}

suite:
	simple_stmt
	{
		$$ = $1
	}
|	NEWLINE INDENT stmts DEDENT
	{
		$$ = $3
	}

test:
	or_test
	{
		$$ = $1
	}
|	or_test IF or_test ELSE test
	{
		$$ = &ast.IfExp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Test:$3, Body: $1, Orelse: $5}
	}
|	lambdef
	{
		$$ = $1
	}

test_nocond:
	or_test
	{
		$$ = $1
	}
|	lambdef_nocond
	{
		$$ = $1
	}

lambdef:
	LAMBDA ':' test
	{
		args := &ast.Arguments{Pos: $<pos>$}
		$$ = &ast.Lambda{ExprBase: ast.ExprBase{Pos: $<pos>$}, Args: args, Body: $3}
	}
|	LAMBDA varargslist ':' test
	{
		$$ = &ast.Lambda{ExprBase: ast.ExprBase{Pos: $<pos>$}, Args: $2, Body: $4}
	}

lambdef_nocond:
	LAMBDA ':' test_nocond
	{
		args := &ast.Arguments{Pos: $<pos>$}
		$$ = &ast.Lambda{ExprBase: ast.ExprBase{Pos: $<pos>$}, Args: args, Body: $3}
	}
|	LAMBDA varargslist ':' test_nocond
	{
		$$ = &ast.Lambda{ExprBase: ast.ExprBase{Pos: $<pos>$}, Args: $2, Body: $4}
	}

or_test:
	and_test
	{
		$$ = $1
		$<isExpr>$ = true
	}
|	or_test OR and_test
	{
		if !$<isExpr>1 {
			boolop := $$.(*ast.BoolOp)
			boolop.Values = append(boolop.Values, $3)
		} else {
			$$ = &ast.BoolOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Op: ast.Or, Values: []ast.Expr{$$, $3}}
		}
		$<isExpr>$ = false
	}

and_test:
	not_test
	{
		$$ = $1
		$<isExpr>$ = true
	}
|	and_test AND not_test
	{
		if !$<isExpr>1 {
			boolop := $$.(*ast.BoolOp)
			boolop.Values = append(boolop.Values, $3)
		} else {
			$$ = &ast.BoolOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Op: ast.And, Values: []ast.Expr{$$, $3}}
		}
		$<isExpr>$ = false
	}

not_test:
	NOT not_test
	{
		$$ = &ast.UnaryOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Op: ast.Not, Operand: $2}
	}
|	comparison
	{
		$$ = $1
	}

comparison:
	expr
	{
		$$ = $1
		$<isExpr>$ = true
	}
|	comparison comp_op expr
	{
		if !$<isExpr>1 {
			comp := $$.(*ast.Compare)
			comp.Ops = append(comp.Ops, $2)
			comp.Comparators = append(comp.Comparators, $3)
		} else{
			$$ = &ast.Compare{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $$, Ops: []ast.CmpOp{$2}, Comparators: []ast.Expr{$3}}
		}
		$<isExpr>$ = false
	}

// <> LTGT isn't actually a valid comparison operator in Python. It's here for the
// sake of a __future__ import described in PEP 401
comp_op:
	'<'
	{
		$$ = ast.Lt
	}
|	'>'
	{
		$$ = ast.Gt
	}
|	EQEQ
	{
		$$ = ast.Eq
	}
|	GTEQ
	{
		$$ = ast.GtE
	}
|	LTEQ
	{
		$$ = ast.LtE
	}
|	LTGT
	{
		yylex.(*yyLex).SyntaxError("invalid syntax")
	}
|	PLINGEQ
	{
		$$ = ast.NotEq
	}
|	IN
	{
		$$ = ast.In
	}
|	NOT IN
	{
		$$ = ast.NotIn
	}
|	IS
	{
		$$ = ast.Is
	}
|	IS NOT
	{
		$$ = ast.IsNot
	}

star_expr:
	'*' expr
	{
		$$ = &ast.Starred{ExprBase: ast.ExprBase{Pos: $<pos>$}, Value: $2, Ctx: ast.Load}
	}

expr:
	xor_expr
	{
		$$ = $1
	}
|	expr '|' xor_expr
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $1, Op: ast.BitOr, Right: $3}
	}

xor_expr:
	and_expr
	{
		$$ = $1
	}
|	xor_expr '^' and_expr
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $1, Op: ast.BitXor, Right: $3}
	}

and_expr:
	shift_expr
	{
		$$ = $1
	}
|	and_expr '&' shift_expr
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $1, Op: ast.BitAnd, Right: $3}
	}

shift_expr:
	arith_expr
	{
		$$ = $1
	}
|	shift_expr LTLT arith_expr
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $1, Op: ast.LShift, Right: $3}
	}
|	shift_expr GTGT arith_expr
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $1, Op: ast.RShift, Right: $3}
	}

arith_expr:
	term
	{
		$$ = $1
	}
|	arith_expr '+' term
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $1, Op: ast.Add, Right: $3}
	}
|	arith_expr '-' term
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $1, Op: ast.Sub, Right: $3}
	}

term:
	factor
	{
		$$ = $1
	}
|	term '*' factor
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $1, Op: ast.Mult, Right: $3}
	}
|	term '/' factor
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $1, Op: ast.Div, Right: $3}
	}
|	term '%' factor
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $1, Op: ast.Modulo, Right: $3}
	}
|	term DIVDIV factor
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: $1, Op: ast.FloorDiv, Right: $3}
	}

factor:
	'+' factor
	{
		$$ = &ast.UnaryOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Op: ast.UAdd, Operand: $2}
	}
|	'-' factor
	{
		$$ = &ast.UnaryOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Op: ast.USub, Operand: $2}
	}
|	'~' factor
	{
		$$ = &ast.UnaryOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Op: ast.Invert, Operand: $2}
	}
|	power
	{
		$$ = $1
	}

power:
	atom trailers
	{
		$$ = applyTrailers($1, $2)
	}
|	atom trailers STARSTAR factor
	{
		$$ = &ast.BinOp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Left: applyTrailers($1, $2), Op: ast.Pow, Right: $4}
	}

// Trailers are half made Call, Attribute or Subscript
trailers:
	{
		$$ = nil
	}
|	trailers trailer
	{
		$$ = append($$, $2)
	}

strings:
	STRING
	{
		$$ = stringAstNode($<pos>$, $1)
	}
|	fstring
	{
		$$ = $1
	}
|	strings STRING
	{
		$$ = joinStringExpr(yylex, $<pos>$, $1, stringAstNode($<pos>2, $2))
	}
|	strings fstring
	{
		$$ = joinStringExpr(yylex, $<pos>$, $1, $2)
	}

// An f-string (PEP 498) is a sequence of literal FSTRING_MIDDLE pieces and
// replacement fields between FSTRING_START and FSTRING_END. The lexer emits
// the expression tokens inside each field directly, plus FSTRING_CONVERSION
// for !s/!r/!a; nested replacement fields in a format specification recurse
// through fstring_parts.
fstring:
	FSTRING_START fstring_parts FSTRING_END
	{
		$$ = &ast.JoinedStr{ExprBase: ast.ExprBase{Pos: $<pos>$}, Values: $2}
	}

fstring_parts:
	{
		$$ = nil
	}
|	fstring_parts fstring_part
	{
		$$ = appendJoinedValue($$, $2)
	}

fstring_part:
	FSTRING_MIDDLE
	{
		s, ok := $1.(py.String)
		if !ok {
			panic("f-string middle is not a string")
		}
		$$ = &ast.Str{ExprBase: ast.ExprBase{Pos: $<pos>$}, S: s}
	}
|	fstring_field
	{
		$$ = $1
	}

fstring_field:
	'{' testlist_star_expr '}'
	{
		$$ = &ast.FormattedValue{ExprBase: ast.ExprBase{Pos: $<pos>$}, Value: $2, Conversion: -1}
	}
|	'{' testlist_star_expr FSTRING_CONVERSION '}'
	{
		$$ = &ast.FormattedValue{ExprBase: ast.ExprBase{Pos: $<pos>$}, Value: $2, Conversion: conversionNumber($3)}
	}
|	'{' testlist_star_expr ':' fstring_parts '}'
	{
		spec := &ast.JoinedStr{ExprBase: ast.ExprBase{Pos: $<pos>$}, Values: $4}
		$$ = &ast.FormattedValue{ExprBase: ast.ExprBase{Pos: $<pos>$}, Value: $2, Conversion: -1, FormatSpec: spec}
	}
|	'{' testlist_star_expr FSTRING_CONVERSION ':' fstring_parts '}'
	{
		spec := &ast.JoinedStr{ExprBase: ast.ExprBase{Pos: $<pos>$}, Values: $5}
		$$ = &ast.FormattedValue{ExprBase: ast.ExprBase{Pos: $<pos>$}, Value: $2, Conversion: conversionNumber($3), FormatSpec: spec}
	}

// A named expression is legal in a parenthesised expression/tuple, a list
// display, the element of a list comprehension and the head of a generator
// expression. Each of those positions uses CPython 3.15's named_expression.
atom:
	'(' ')'
	{
		$$ = &ast.Tuple{ExprBase: ast.ExprBase{Pos: $<pos>$}, Ctx: ast.Load}
	}
|	'(' yield_expr ')'
	{
		$$ = $2
	}
|	'(' named_or_star_expr comp_for ')'
	{
		$$ = &ast.GeneratorExp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Elt: $2, Generators: $3}
	}
|	'(' named_or_star_exprs optional_comma ')' 
	{
		// A parenthesized single starred expression without a trailing
		// comma, `(*a)`, is not a tuple; CPython 3.15 rejects it with this
		// message. `(*a,)` and `(*a, b)` are valid tuples.
		if !$3 && len($2) == 1 {
			if _, isStar := $2[0].(*ast.Starred); isStar {
				yylex.(*yyLex).SyntaxError("cannot use starred expression here")
			}
		}
		$$ = tupleOrExpr($<pos>$, $2, $3)
	}
|	'[' ']'
	{
		$$ = &ast.List{ExprBase: ast.ExprBase{Pos: $<pos>$}, Ctx: ast.Load}
	}
|	'[' named_or_star_expr comp_for ']'
	{
		$$ = &ast.ListComp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Elt: $2, Generators: $3}
	}
|	'[' named_or_star_exprs optional_comma ']'
	{
		$$ = &ast.List{ExprBase: ast.ExprBase{Pos: $<pos>$}, Elts: $2, Ctx: ast.Load}
	}
|	'{' '}'
	{
		$$ = &ast.Dict{ExprBase: ast.ExprBase{Pos: $<pos>$}}
	}
|	'{' dictorsetmaker '}'
	{
		$$ = $2
	}
|	NAME
	{
		$$ = &ast.Name{ExprBase: ast.ExprBase{Pos: $<pos>$}, Id: ast.Identifier($1), Ctx: ast.Load}
	}
|	NUMBER
	{
		$$ = &ast.Num{ExprBase: ast.ExprBase{Pos: $<pos>$}, N: $1}
	}
|	strings
	{
		$$ = $1
	}
|	ELIPSIS
	{
		$$ = &ast.Ellipsis{ExprBase: ast.ExprBase{Pos: $<pos>$}}
	}
|	NONE
	{
		$$ = &ast.NameConstant{ExprBase: ast.ExprBase{Pos: $<pos>$}, Value: py.None}
	}
|	TRUE
	{
		$$ = &ast.NameConstant{ExprBase: ast.ExprBase{Pos: $<pos>$}, Value: py.True}
	}
|	FALSE
	{
		$$ = &ast.NameConstant{ExprBase: ast.ExprBase{Pos: $<pos>$}, Value: py.False}
	}

// Trailers are half made Call, Attribute or Subscript
trailer:
	'(' ')'
	{
		$$ = &ast.Call{ExprBase: ast.ExprBase{Pos: $<pos>$}}
	}
|	'(' arglist ')'
	{
		$$ = $2
	}
|	'[' subscriptlist ']'
	{
		slice := $2
		// If all items of a ExtSlice are just Index then return as tuple
		if extslice, ok := slice.(*ast.ExtSlice); ok {
			elts := make([]ast.Expr, len(extslice.Dims))
			for i, item := range(extslice.Dims) {
				if index, isIndex := item.(*ast.Index); isIndex {
					elts[i] = index.Value
				} else {
					goto notAllIndex
				}
			}
                slice = &ast.Index{SliceBase: extslice.SliceBase, Value: &ast.Tuple{ExprBase: ast.ExprBase{Pos: extslice.SliceBase.Pos}, Elts: elts, Ctx: ast.Load}}
		notAllIndex:
		}
		// A single starred subscript, x[*a], indexes with the tuple of
		// unpacked items, matching CPython 3.15's slice=Tuple([Starred]).
		// gpython keeps the 3.4 Index wrapper around the tuple.
		if index, ok := slice.(*ast.Index); ok {
			if star, isStar := index.Value.(*ast.Starred); isStar {
				slice = &ast.Index{
					SliceBase: index.SliceBase,
					Value: &ast.Tuple{
						ExprBase: ast.ExprBase{Pos: star.ExprBase.Pos},
						Elts:     []ast.Expr{star},
						Ctx:      ast.Load,
					},
				}
			}
		}
		$$ = &ast.Subscript{ExprBase: ast.ExprBase{Pos: $<pos>$}, Slice: slice, Ctx: ast.Load}
	}
|	'.' NAME
	{
		$$ = &ast.Attribute{ExprBase: ast.ExprBase{Pos: $<pos>$}, Attr: ast.Identifier($2), Ctx: ast.Load}
	}

subscripts:
	subscript
	{
		$$ = $1
		$<isExpr>$ = true
	}
|	subscripts ',' subscript
	{
		if !$<isExpr>1 {
			extSlice := $$.(*ast.ExtSlice)
			extSlice.Dims = append(extSlice.Dims, $3)
		} else {
			$$ = &ast.ExtSlice{SliceBase: ast.SliceBase{Pos: $<pos>$}, Dims: []ast.Slicer{$1, $3}}
		}
		$<isExpr>$ = false
	}

subscriptlist:
	subscripts optional_comma
	{
		if $2 && $<isExpr>1 {
			$$ = &ast.ExtSlice{SliceBase: ast.SliceBase{Pos: $<pos>$}, Dims: []ast.Slicer{$1}}
		} else {
			$$ = $1
		}
	}

subscript:
	named_expr
	{
		$$ = &ast.Index{SliceBase: ast.SliceBase{Pos: $<pos>$}, Value: $1}
	}
|	star_expr
	{
		$$ = &ast.Index{SliceBase: ast.SliceBase{Pos: $<pos>$}, Value: $1}
	}
|	':'
	{
		$$ = &ast.Slice{SliceBase: ast.SliceBase{Pos: $<pos>$}, Lower: nil, Upper: nil, Step: nil}
	}
|	':' sliceop
	{
		$$ = &ast.Slice{SliceBase: ast.SliceBase{Pos: $<pos>$}, Lower: nil, Upper: nil, Step: $2}
	}
|	':' test
	{
		$$ = &ast.Slice{SliceBase: ast.SliceBase{Pos: $<pos>$}, Lower: nil, Upper: $2, Step: nil}
	}
|	':' test sliceop
	{
		$$ = &ast.Slice{SliceBase: ast.SliceBase{Pos: $<pos>$}, Lower: nil, Upper: $2, Step: $3}
	}
|	test ':'
	{
		$$ = &ast.Slice{SliceBase: ast.SliceBase{Pos: $<pos>$}, Lower: $1, Upper: nil, Step: nil}
	}
|	test ':' sliceop
	{
		$$ = &ast.Slice{SliceBase: ast.SliceBase{Pos: $<pos>$}, Lower: $1, Upper: nil, Step: $3}
	}
|	test ':' test
	{
		$$ = &ast.Slice{SliceBase: ast.SliceBase{Pos: $<pos>$}, Lower: $1, Upper: $3, Step: nil}
	}
|	test ':' test sliceop
	{
		$$ = &ast.Slice{SliceBase: ast.SliceBase{Pos: $<pos>$}, Lower: $1, Upper: $3, Step: $4}
	}

sliceop:
	':'
	{
		$$ = nil
	}
|	':' test
	{
		$$ = $2
	}

expr_or_star_expr:
	expr
	{
		$$ = $1
	}
|	star_expr
	{
		$$ = $1
	}

expr_or_star_exprs:
	expr_or_star_expr
	{
		$$ = nil
		$$ = append($$, $1)
	}
|	expr_or_star_exprs ',' expr_or_star_expr
	{
		$$ = append($$, $3)
	}

exprlist:
	expr_or_star_exprs optional_comma
	{
		$$ = $1
		$<comma>$ = $2
	}

testlist:
	tests optional_comma
	{
		elts := $1
		if $2 || len(elts) > 1 {
			$$ = &ast.Tuple{ExprBase: ast.ExprBase{Pos: $<pos>$}, Elts: elts, Ctx: ast.Load}
		} else {
			$$ = elts[0]
		}
	}

dict_entry:
	test ':' test
	{
		$$ = []ast.Expr{$1, $3}
	}
|	STARSTAR test
	{
		// A nil key marks a ** mapping unpacking, matching CPython 3.15's
		// Dict(keys=[None], values=[...]).
		$$ = []ast.Expr{nil, $2}
	}

dict_entries:
	dict_entry
	{
		$$ = $1
	}
|	dict_entries ',' dict_entry
	{
		$$ = append($$, $3...)
	}

set_entries:
	named_expr
	{
		$$ = []ast.Expr{$1}
	}
|	star_expr
	{
		$$ = []ast.Expr{$1}
	}
|	set_entries ',' named_expr
	{
		$$ = append($$, $3)
	}
|	set_entries ',' star_expr
	{
		$$ = append($$, $3)
	}

dictorsetmaker:
	dict_entries optional_comma
	{
		keyValues := $1
		d := &ast.Dict{ExprBase: ast.ExprBase{Pos: $<pos>$}, Keys: nil, Values: nil}
		for i := 0; i < len(keyValues)-1; i += 2 {
			d.Keys = append(d.Keys, keyValues[i])
			d.Values = append(d.Values, keyValues[i+1])
		}
		$$ = d
	}
|	set_entries optional_comma
	{
		$$ = &ast.Set{ExprBase: ast.ExprBase{Pos: $<pos>$}, Elts: $1}
	}
|	test ':' test comp_for
	{
		$$ = &ast.DictComp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Key: $1, Value: $3, Generators: $4}
	}
|	named_expr comp_for
	{
		$$ = &ast.SetComp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Elt: $1, Generators: $2}
	}

classdef:
	CLASS NAME optional_arglist_call ':' suite
	{
		classDef := &ast.ClassDef{StmtBase: ast.StmtBase{Pos: $<pos>$}, Name: ast.Identifier($2), Body: $5}
		$$ = classDef
		args := $3
		if args != nil {
			classDef.Bases = args.Args
			classDef.Keywords = args.Keywords
		}
	}

argument:
	named_expr
	{
		call := &ast.Call{ExprBase: ast.ExprBase{Pos: $<pos>$}}
		call.Args = []ast.Expr{$1}
		$$ = newCallArguments(argumentPositional, $<pos>$, call)
	}
|	named_expr comp_for
	{
		call := &ast.Call{ExprBase: ast.ExprBase{Pos: $<pos>$}}
		call.Args = []ast.Expr{
			&ast.GeneratorExp{ExprBase: ast.ExprBase{Pos: $<pos>$}, Elt: $1, Generators: $2},
		}
		$$ = newCallArguments(argumentPositional, $<pos>$, call)
	}
|	test '=' test  // Really [keyword '='] test
	{
		call := &ast.Call{ExprBase: ast.ExprBase{Pos: $<pos>$}}
		test := $1
		if name, ok := test.(*ast.Name); ok {
			call.Keywords = []*ast.Keyword{&ast.Keyword{Pos: name.Pos, Arg: name.Id, Value: $3}}
		} else {
			yylex.(*yyLex).SyntaxError("keyword can't be an expression")
		}
		$$ = newCallArguments(argumentKeyword, $<pos>$, call)
	}
|	'*' test
	{
		star := &ast.Starred{ExprBase: ast.ExprBase{Pos: $<pos>$}, Value: $2, Ctx: ast.Load}
		call := &ast.Call{ExprBase: ast.ExprBase{Pos: $<pos>$}}
		call.Args = []ast.Expr{star}
		$$ = newCallArguments(argumentStar, $<pos>$, call)
	}
|	STARSTAR test
	{
		call := &ast.Call{ExprBase: ast.ExprBase{Pos: $<pos>$}}
		call.Keywords = []*ast.Keyword{&ast.Keyword{Pos: $<pos>$, Arg: "", Value: $2}}
		$$ = newCallArguments(argumentStarStar, $<pos>$, call)
	}

arguments:
	argument
	{
		$$ = $1
	}
|	arguments ',' argument
	{
		$$ = mergeCallArguments(yylex, $1, $3)
	}

arglist:
	arguments optional_comma
	{
		$$ = $1.call
	}

comp_iter:
	comp_for
	{
		$<comprehensions>$ = $1
		$$ = nil
	}
|	comp_if
	{
		$<comprehensions>$ = $<comprehensions>1
		$$ = $1
	}

comp_for:
	FOR exprlist IN or_test
	{
		c := ast.Comprehension{
			Target: tupleOrExpr($<pos>$, $2, $<comma>2),
			Iter: $4,
		}
		setCtx(yylex, c.Target, ast.Store)
		$$ = []ast.Comprehension{c}
	}
|	FOR exprlist IN or_test comp_iter
	{
		c := ast.Comprehension{
			Target: tupleOrExpr($<pos>$, $2, $<comma>2),
			Iter: $4,
			Ifs: $5,
		}
		setCtx(yylex, c.Target, ast.Store)
		$$ = []ast.Comprehension{c}
		$$ = append($$, $<comprehensions>5...)
	}

comp_if:
	IF test_nocond
	{
		$$ = []ast.Expr{$2}
		$<comprehensions>$ = nil
	}
|	IF test_nocond comp_iter
	{
		$$ = []ast.Expr{$2}
		$$ = append($$, $3...)
		$<comprehensions>$ = $<comprehensions>3
	}

// not used in grammar, but may appear in "node" passed from Parser to Compiler
// encoding_decl: NAME

yield_expr:
	YIELD
	{
		$$ = &ast.Yield{ExprBase: ast.ExprBase{Pos: $<pos>$}}
	}
|	YIELD FROM test
	{
		$$= &ast.YieldFrom{ExprBase: ast.ExprBase{Pos: $<pos>$}, Value: $3}
	}
|	YIELD testlist
	{
		$$= &ast.Yield{ExprBase: ast.ExprBase{Pos: $<pos>$}, Value: $2}
	}
