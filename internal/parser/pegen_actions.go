// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file holds the Go ports of the action bodies of Grammar/python.gram.
// Each case is keyed by the action function name the Go backend emits
// (action<Rule><AltIndex>, without the leading "action") and receives the
// alternative's bindings in grammar order as []any.  The ports follow the C
// actions in python.gram and the same builders as the goyacc actions in
// grammar.y.  A construct the ast package has no node for yet reports an
// error through the runtime; the invalid_* error actions live in
// pegen_invalid_actions.go and pegen_errors.go.

import (
	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// actSliceTuple is the slices rule's comma-separated slice list; Primary3
// and the target actions convert it to the ast package's Index/ExtSlice
// shape the goyacc parser builds.
type actSliceTuple struct {
	items []any
	pos   ast.Pos
}

// actSliceListOf returns the raw slice-list items of v.
func actSliceListOf(v any) ([]any, bool) {
	switch x := v.(type) {
	case *actSliceTuple:
		if x == nil {
			return nil, false
		}
		return x.items, true
	}
	return nil, false
}

// actSlicer converts a slices-rule binding into the ast.Slicer shape the
// goyacc trailer action builds.
func actSlicer(v any, pos ast.Pos) ast.Slicer {
	if items, ok := actSliceListOf(v); ok {
		dims := make([]ast.Slicer, 0, len(items))
		allIndex := true
		var indexValues []ast.Expr
		for _, item := range items {
			switch x := item.(type) {
			case *ast.Slice:
				allIndex = false
				dims = append(dims, x)
			case *ast.ExtSlice:
				allIndex = false
				dims = append(dims, x)
			case *ast.Index:
				dims = append(dims, x)
				indexValues = append(indexValues, x.Value)
			default:
				e := actExpr(item)
				idx := &ast.Index{SliceBase: ast.SliceBase{Pos: pos}, Value: e}
				dims = append(dims, idx)
				indexValues = append(indexValues, e)
			}
		}
		if allIndex {
			// The goyacc trailer turns an all-Index ExtSlice into
			// Index{Value: &ast.Tuple{Elts: ...}}.
			if len(indexValues) == 1 {
				if star, isStar := indexValues[0].(*ast.Starred); isStar {
					return &ast.Index{
						SliceBase: ast.SliceBase{Pos: star.ExprBase.Pos},
						Value: &ast.Tuple{
							ExprBase: ast.ExprBase{Pos: star.ExprBase.Pos},
							Elts:     []ast.Expr{star},
							Ctx:      ast.Load,
						},
					}
				}
				return &ast.Index{SliceBase: ast.SliceBase{Pos: pos}, Value: indexValues[0]}
			}
			return &ast.Index{
				SliceBase: ast.SliceBase{Pos: pos},
				Value:     &ast.Tuple{ExprBase: ast.ExprBase{Pos: pos}, Elts: indexValues, Ctx: ast.Load},
			}
		}
		if len(dims) == 1 {
			return dims[0]
		}
		return &ast.ExtSlice{SliceBase: ast.SliceBase{Pos: pos}, Dims: dims}
	}
	switch x := v.(type) {
	case *ast.Slice:
		return x
	case *ast.ExtSlice:
		return x
	case *ast.Index:
		return x
	}
	return &ast.Index{SliceBase: ast.SliceBase{Pos: pos}, Value: actExpr(v)}
}

// actAliasList normalises an alias-sequence binding.
func actAliasList(v any) []*ast.Alias {
	switch x := v.(type) {
	case nil:
		return nil
	case []*ast.Alias:
		return x
	case []any:
		out := make([]*ast.Alias, 0, len(x))
		for _, e := range x {
			if a, ok := e.(*ast.Alias); ok && a != nil {
				out = append(out, a)
			}
		}
		return out
	case *ast.Alias:
		return []*ast.Alias{x}
	}
	return nil
}

// actWithItemList normalises a with-item sequence binding.
func actWithItemList(v any) []*ast.WithItem {
	switch x := v.(type) {
	case nil:
		return nil
	case []*ast.WithItem:
		return x
	case []any:
		out := make([]*ast.WithItem, 0, len(x))
		for _, e := range x {
			if wi, ok := e.(*ast.WithItem); ok && wi != nil {
				out = append(out, wi)
			}
		}
		return out
	case *ast.WithItem:
		return []*ast.WithItem{x}
	}
	return nil
}

// actHandlerList normalises an except-handler sequence binding.
func actHandlerList(v any) []*ast.ExceptHandler {
	switch x := v.(type) {
	case nil:
		return nil
	case []*ast.ExceptHandler:
		return x
	case []any:
		out := make([]*ast.ExceptHandler, 0, len(x))
		for _, e := range x {
			if h, ok := e.(*ast.ExceptHandler); ok && h != nil {
				out = append(out, h)
			}
		}
		return out
	case *ast.ExceptHandler:
		return []*ast.ExceptHandler{x}
	}
	return nil
}

// actComprehensionList normalises a comprehension sequence binding,
// flattening the nested sequence the for_if_clause rule produces.
func actComprehensionList(v any) []ast.Comprehension {
	var out []ast.Comprehension
	var walk func(any)
	walk = func(x any) {
		switch e := x.(type) {
		case nil:
		case ast.Comprehension:
			out = append(out, e)
		case *ast.Comprehension:
			if e != nil {
				out = append(out, *e)
			}
		case []ast.Comprehension:
			out = append(out, e...)
		case []any:
			for _, item := range e {
				walk(item)
			}
		}
	}
	walk(v)
	return out
}

// actTypeParamList normalises a type parameter sequence binding.
func actTypeParamList(v any) []ast.TypeParam {
	switch x := v.(type) {
	case nil:
		return nil
	case []ast.TypeParam:
		return x
	case []any:
		out := make([]ast.TypeParam, 0, len(x))
		for _, e := range x {
			if tp, ok := e.(ast.TypeParam); ok && !actIsNil(tp) {
				out = append(out, tp)
			}
		}
		return out
	case ast.TypeParam:
		if actIsNil(x) {
			return nil
		}
		return []ast.TypeParam{x}
	}
	return nil
}

// actIdentifiers maps a list of NAME tokens or names to identifiers.
func actIdentifiers(v any) []ast.Identifier {
	var out []ast.Identifier
	switch x := v.(type) {
	case []any:
		for _, e := range x {
			out = append(out, actNameID(e))
		}
	case []ast.Identifier:
		return x
	case []ast.Expr:
		for _, e := range x {
			out = append(out, actNameID(e))
		}
	default:
		if v != nil {
			out = append(out, actNameID(v))
		}
	}
	return out
}

// actCountDots counts the dots in a list of '.' and '...' tokens.
func actCountDots(v any) int {
	n := 0
	for _, e := range actSequence(v) {
		if tok, ok := e.(pegenrt.Token); ok {
			if tok.Text == "..." {
				n += 3
			} else {
				n++
			}
		}
	}
	return n
}

// actDummyName is _PyPegen_dummy_name: the placeholder function name in the
// Call node the arguments rule returns.  It never reaches the final AST.
func actDummyName(pos ast.Pos) *ast.Name {
	return &ast.Name{ExprBase: ast.ExprBase{Pos: pos}, Id: "", Ctx: ast.Load}
}

// actCallArgs returns the Args and Keywords carried by an arguments binding.
func actCallArgs(v any) ([]ast.Expr, []*ast.Keyword) {
	if call, ok := v.(*ast.Call); ok && call != nil {
		return call.Args, call.Keywords
	}
	return nil, nil
}

// actCallFromArgs builds the Call carrier of the arguments/args rules.
func actCallFromArgs(p *pegenrt.Parser, argList []ast.Expr, kwOrStarred []*actKeywordOrStarred) *ast.Call {
	args := append([]ast.Expr{}, argList...)
	var keywords []*ast.Keyword
	for _, k := range kwOrStarred {
		if k == nil {
			continue
		}
		if k.isKeyword {
			if k.keyword != nil {
				keywords = append(keywords, k.keyword)
			}
		} else if k.starred != nil {
			args = append(args, k.starred)
		}
	}
	return &ast.Call{ExprBase: ast.ExprBase{Pos: actPos(p)}, Func: actDummyName(actPos(p)), Args: args, Keywords: keywords}
}

// actFlattenJoinedValues flattens JoinedStr debug wrappers, drops empty
// string pieces and folds adjacent literal *ast.Str pieces into one, as
// _PyPegen_joined_str and goyacc's appendJoinedValue do.
func actFlattenJoinedValues(vals []ast.Expr) []ast.Expr {
	var out []ast.Expr
	for _, v := range vals {
		if js, ok := v.(*ast.JoinedStr); ok {
			for _, inner := range js.Values {
				out = appendJoinedStrValue(out, inner)
			}
			continue
		}
		if s, ok := v.(*ast.Str); ok && len(s.S) == 0 {
			continue
		}
		out = appendJoinedStrValue(out, v)
	}
	return out
}

// appendJoinedStrValue appends v to values, merging adjacent *ast.Str pieces
// the way goyacc's appendJoinedValue does.
func appendJoinedStrValue(values []ast.Expr, v ast.Expr) []ast.Expr {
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

// runPegenAction dispatches one action by its <Rule><AltIndex> key and
// records the alternative span of any AST node it builds, so later error
// actions can report a range covering the whole node.
func runPegenAction(key string, p *pegenrt.Parser, args []any) any {
	res := runPegenActionBody(key, p, args)
	if node, ok := res.(ast.Ast); ok && !actIsNil(node) {
		if end, ok := p.AltTokenEnd(); ok {
			p.NoteNodeEnd(res, end)
		}
	}
	return res
}

// runPegenActionBody holds the ported action bodies keyed by the action
// function name the Go backend emits.
func runPegenActionBody(key string, p *pegenrt.Parser, args []any) any {
	pos := actPos(p)
	switch key {
	// ------------------------------------------------------------- start rules
	case "File0":
		return &ast.Module{ModBase: ast.ModBase{Pos: pos}, Body: actStmts(actArg(args, 0))}
	case "Interactive0":
		return &ast.Interactive{ModBase: ast.ModBase{Pos: pos}, Body: actStmts(actArg(args, 0))}
	case "Eval0":
		return &ast.Expression{ModBase: ast.ModBase{Pos: pos}, Body: actExpr(actArg(args, 0))}
	case "FuncType0":
		return actUnsupported(p, "func_type input")

	// ------------------------------------------------------------ statements
	case "Statements0":
		return actStmts(actArg(args, 0))
	case "Statement0":
		return []ast.Stmt{actStmt(actArg(args, 0))}
	case "Statement1":
		return actStmts(actArg(args, 0))
	case "SingleCompoundStmt0":
		return []ast.Stmt{actStmt(actArg(args, 0))}
	case "StatementNewline0":
		return actStmts(actArg(args, 0))
	case "StatementNewline2":
		return []ast.Stmt{&ast.Pass{StmtBase: ast.StmtBase{Pos: pos}}}
	case "StatementNewline3":
		return []ast.Stmt{}
	case "SimpleStmts0":
		return []ast.Stmt{actStmt(actArg(args, 0))}
	case "SimpleStmts1":
		return actStmts(actArg(args, 0))
	case "SimpleStmt3":
		return &ast.ExprStmt{StmtBase: ast.StmtBase{Pos: pos}, Value: actExpr(actArg(args, 0))}

	case "Assignment0":
		targetTok := actToken(args, 0)
		target := actSetCtx(p, actTokenExprP(p, targetTok), ast.Store)
		return &ast.AnnAssign{
			StmtBase:   ast.StmtBase{Pos: pos},
			Target:     target,
			Annotation: actExpr(actArg(args, 2)),
			Value:      actOptExpr(actArg(args, 3)),
			Simple:     1,
		}
	case "Assignment1":
		return &ast.AnnAssign{
			StmtBase:   ast.StmtBase{Pos: pos},
			Target:     actSetCtx(p, actExprP(p, actArg(args, 0)), ast.Store),
			Annotation: actExpr(actArg(args, 2)),
			Value:      actOptExpr(actArg(args, 3)),
			Simple:     0,
		}
	case "Assignment2":
		return &ast.Assign{
			StmtBase: ast.StmtBase{Pos: pos},
			Targets:  actExprList(actArg(args, 0)),
			Value:    actExpr(actArg(args, 1)),
		}
	case "Assignment3":
		op, _ := actArg(args, 1).(ast.OperatorNumber)
		return &ast.AugAssign{
			StmtBase: ast.StmtBase{Pos: pos},
			Target:   actExpr(actArg(args, 0)),
			Op:       op,
			Value:    actExpr(actArg(args, 2)),
		}
	case "Augassign0":
		return ast.Add
	case "Augassign1":
		return ast.Sub
	case "Augassign2":
		return ast.Mult
	case "Augassign3":
		return ast.OperatorNumber(13)
	case "Augassign4":
		return ast.Div
	case "Augassign5":
		return ast.Modulo
	case "Augassign6":
		return ast.BitAnd
	case "Augassign7":
		return ast.BitOr
	case "Augassign8":
		return ast.BitXor
	case "Augassign9":
		return ast.LShift
	case "Augassign10":
		return ast.RShift
	case "Augassign11":
		return ast.Pow
	case "Augassign12":
		return ast.FloorDiv

	case "ReturnStmt0":
		return &ast.Return{StmtBase: ast.StmtBase{Pos: pos}, Value: actOptExpr(actArg(args, 1))}
	case "RaiseStmt0":
		return &ast.Raise{StmtBase: ast.StmtBase{Pos: pos}, Exc: actExpr(actArg(args, 1)), Cause: actExpr(actArg(args, 3))}
	case "RaiseStmt2":
		return &ast.Raise{StmtBase: ast.StmtBase{Pos: pos}, Exc: actExpr(actArg(args, 1))}
	case "RaiseStmt3":
		return &ast.Raise{StmtBase: ast.StmtBase{Pos: pos}}
	case "PassStmt0":
		return &ast.Pass{StmtBase: ast.StmtBase{Pos: pos}}
	case "BreakStmt0":
		return &ast.Break{StmtBase: ast.StmtBase{Pos: pos}}
	case "ContinueStmt0":
		return &ast.Continue{StmtBase: ast.StmtBase{Pos: pos}}
	case "GlobalStmt0":
		return &ast.Global{StmtBase: ast.StmtBase{Pos: pos}, Names: actIdentifiers(actArg(args, 1))}
	case "NonlocalStmt0":
		return &ast.Nonlocal{StmtBase: ast.StmtBase{Pos: pos}, Names: actIdentifiers(actArg(args, 1))}
	case "DelStmt0":
		return &ast.Delete{StmtBase: ast.StmtBase{Pos: pos}, Targets: actExprList(actArg(args, 1))}
	case "YieldStmt0":
		return &ast.ExprStmt{StmtBase: ast.StmtBase{Pos: pos}, Value: actExpr(actArg(args, 0))}
	case "AssertStmt1":
		return &ast.Assert{StmtBase: ast.StmtBase{Pos: pos}, Test: actExpr(actArg(args, 1)), Msg: actOptExpr(actArg(args, 2))}

	case "ImportName0":
		// args[0] is the optional "lazy" soft keyword (PEP 810).
		lazy := 0
		if _, isLazy := actOptToken(args, 0); isLazy {
			lazy = 1
		}
		return &ast.Import{StmtBase: ast.StmtBase{Pos: pos}, Names: actAliasList(actArg(args, 2)), IsLazy: lazy}
	case "ImportFrom1":
		// args[0] is the optional "lazy" soft keyword (PEP 810).
		lazy := 0
		if _, isLazy := actOptToken(args, 0); isLazy {
			lazy = 1
		}
		return &ast.ImportFrom{
			StmtBase: ast.StmtBase{Pos: pos},
			Module:   actNameID(actArg(args, 3)),
			Names:    actAliasList(actArg(args, 5)),
			Level:    actCountDots(actArg(args, 2)),
			IsLazy:   lazy,
		}
	case "ImportFrom2":
		// args[0] is the optional "lazy" soft keyword (PEP 810).
		lazy := 0
		if _, isLazy := actOptToken(args, 0); isLazy {
			lazy = 1
		}
		return &ast.ImportFrom{
			StmtBase: ast.StmtBase{Pos: pos},
			Names:    actAliasList(actArg(args, 4)),
			Level:    actCountDots(actArg(args, 2)),
			IsLazy:   lazy,
		}
	case "ImportFromTargets2":
		return []*ast.Alias{{Pos: pos, Name: "*"}}
	case "ImportFromAsName1":
		alias := &ast.Alias{Pos: pos, Name: actNameID(actArg(args, 0))}
		if tok, ok := actOptToken(args, 1); ok {
			alias.AsName = ast.Identifier(tok.Text)
		}
		return alias
	case "DottedAsName1":
		alias := &ast.Alias{Pos: pos, Name: actNameID(actArg(args, 0))}
		if tok, ok := actOptToken(args, 1); ok {
			alias.AsName = ast.Identifier(tok.Text)
		}
		return alias
	case "DottedName0":
		return &ast.Name{
			ExprBase: ast.ExprBase{Pos: pos},
			Id:       ast.Identifier(string(actNameID(actArg(args, 0))) + "." + string(actNameID(actArg(args, 2)))),
			Ctx:      ast.Load,
		}
	case "Decorators0":
		return actExprs(actArg(args, 0))

	case "ClassDef0":
		classDef, _ := actArg(args, 1).(*ast.ClassDef)
		if classDef == nil {
			return actSyntaxError(p, "invalid class definition")
		}
		classDef.DecoratorList = actExprs(actArg(args, 0))
		return classDef
	case "ClassDefRaw1":
		bases, keywords := actCallArgs(actArg(args, 3))
		return &ast.ClassDef{
			StmtBase:   ast.StmtBase{Pos: pos},
			Name:       ast.Identifier(actToken(args, 1).Text),
			Bases:      bases,
			Keywords:   keywords,
			Body:       actStmts(actArg(args, 5)),
			TypeParams: actTypeParamList(actArg(args, 2)),
		}
	case "TypeAlias0":
		nameTok := actToken(args, 1)
		return &ast.TypeAlias{
			StmtBase:   ast.StmtBase{Pos: pos},
			Name:       &ast.Name{ExprBase: ast.ExprBase{Pos: actTokenPos(nameTok)}, Id: ast.Identifier(nameTok.Text), Ctx: ast.Store},
			TypeParams: actTypeParamList(actArg(args, 2)),
			Value:      actExpr(actArg(args, 4)),
		}
	case "TypeParams1":
		return actTypeParamList(actArg(args, 1))
	case "TypeParam0":
		tok := actToken(args, 0)
		return &ast.TypeVar{
			TypeParamBase: ast.TypeParamBase{Pos: actTokenPos(tok)},
			Name:          ast.Identifier(tok.Text),
			Bound:         actOptExpr(actArg(args, 1)),
			DefaultValue:  actOptExpr(actArg(args, 2)),
		}
	case "TypeParam2":
		tok := actToken(args, 1)
		return &ast.TypeVarTuple{
			TypeParamBase: ast.TypeParamBase{Pos: actTokenPos(tok)},
			Name:          ast.Identifier(tok.Text),
			DefaultValue:  actOptExpr(actArg(args, 2)),
		}
	case "TypeParam3":
		tok := actToken(args, 1)
		return &ast.ParamSpec{
			TypeParamBase: ast.TypeParamBase{Pos: actTokenPos(tok)},
			Name:          ast.Identifier(tok.Text),
			DefaultValue:  actOptExpr(actArg(args, 2)),
		}
	case "TypeParamDefault0", "TypeParamStarredDefault0":
		return actExpr(actArg(args, 1))
	case "FunctionDef0":
		switch fn := actArg(args, 1).(type) {
		case *ast.FunctionDef:
			fn.DecoratorList = actExprs(actArg(args, 0))
			return fn
		case *ast.AsyncFunctionDef:
			fn.DecoratorList = actExprs(actArg(args, 0))
			return fn
		}
		return actSyntaxError(p, "invalid function definition")
	case "FunctionDefRaw1":
		params, _ := actArg(args, 4).(*ast.Arguments)
		if params == nil {
			params = actEmptyArguments()
		}
		return &ast.FunctionDef{
			StmtBase:   ast.StmtBase{Pos: pos},
			Name:       ast.Identifier(actToken(args, 1).Text),
			Args:       params,
			Body:       actStmts(actArg(args, 9)),
			Returns:    actOptExpr(actArg(args, 6)),
			TypeParams: actTypeParamList(actArg(args, 2)),
		}
	case "FunctionDefRaw2":
		params, _ := actArg(args, 5).(*ast.Arguments)
		if params == nil {
			params = actEmptyArguments()
		}
		return &ast.AsyncFunctionDef{
			StmtBase:   ast.StmtBase{Pos: pos},
			Name:       ast.Identifier(actToken(args, 2).Text),
			Args:       params,
			Body:       actStmts(actArg(args, 10)),
			Returns:    actOptExpr(actArg(args, 7)),
			TypeParams: actTypeParamList(actArg(args, 3)),
		}

	case "Parameters0":
		return actMakeArguments(p, actArg(args, 0), nil, actArg(args, 1), actArg(args, 2), actArg(args, 3))
	case "Parameters1":
		return actMakeArguments(p, nil, actArg(args, 0), nil, actArg(args, 1), actArg(args, 2))
	case "Parameters2":
		return actMakeArguments(p, nil, nil, actArg(args, 0), actArg(args, 1), actArg(args, 2))
	case "Parameters3":
		return actMakeArguments(p, nil, nil, nil, actArg(args, 0), actArg(args, 1))
	case "Parameters4":
		return actMakeArguments(p, nil, nil, nil, nil, actArg(args, 0))
	case "SlashWithDefault0", "SlashWithDefault1":
		return actSlashWithDefaultNew(actArg(args, 0), actArg(args, 1))
	case "StarEtc1", "StarEtc2":
		return actStarEtcNew(actArg(args, 1), actArg(args, 2), actArg(args, 3))
	case "StarEtc3":
		return actStarEtcNew(nil, actArg(args, 2), actArg(args, 3))
	case "StarEtc4":
		return actStarEtcNew(nil, nil, actArg(args, 0))
	case "ParamNoDefault0", "ParamNoDefault1", "ParamNoDefaultStarAnnotation0", "ParamNoDefaultStarAnnotation1":
		return actArg(args, 0)
	case "ParamWithDefault0", "ParamWithDefault1":
		return actNameDefaultPairNew(actArg(args, 0), actArg(args, 1))
	case "ParamMaybeDefault0", "ParamMaybeDefault1":
		return actNameDefaultPairNew(actArg(args, 0), actOptExpr(actArg(args, 1)))
	case "Param0":
		tok := actToken(args, 0)
		return &ast.Arg{Pos: actTokenPos(tok), Arg: ast.Identifier(tok.Text), Annotation: actOptExpr(actArg(args, 1))}
	case "ParamStarAnnotation0":
		tok := actToken(args, 0)
		return &ast.Arg{Pos: actTokenPos(tok), Arg: ast.Identifier(tok.Text), Annotation: actOptExpr(actArg(args, 1))}

	case "IfStmt1", "ElifStmt1":
		return &ast.If{
			StmtBase: ast.StmtBase{Pos: pos},
			Test:     actExpr(actArg(args, 1)),
			Body:     actStmts(actArg(args, 3)),
			Orelse:   []ast.Stmt{actStmt(actArg(args, 4))},
		}
	case "IfStmt2", "ElifStmt2":
		return &ast.If{
			StmtBase: ast.StmtBase{Pos: pos},
			Test:     actExpr(actArg(args, 1)),
			Body:     actStmts(actArg(args, 3)),
			Orelse:   actOptStmts(actArg(args, 4)),
		}
	case "WhileStmt1":
		return &ast.While{
			StmtBase: ast.StmtBase{Pos: pos},
			Test:     actExpr(actArg(args, 1)),
			Body:     actStmts(actArg(args, 3)),
			Orelse:   actOptStmts(actArg(args, 4)),
		}
	case "ForStmt1":
		return &ast.For{
			StmtBase: ast.StmtBase{Pos: pos},
			Target:   actExpr(actArg(args, 1)),
			Iter:     actExpr(actArg(args, 3)),
			Body:     actStmts(actArg(args, 6)),
			Orelse:   actOptStmts(actArg(args, 7)),
		}
	case "ForStmt2":
		return &ast.AsyncFor{
			StmtBase: ast.StmtBase{Pos: pos},
			Target:   actExpr(actArg(args, 2)),
			Iter:     actExpr(actArg(args, 4)),
			Body:     actStmts(actArg(args, 7)),
			Orelse:   actOptStmts(actArg(args, 8)),
		}
	case "WithStmt1":
		return &ast.With{StmtBase: ast.StmtBase{Pos: pos}, Items: actWithItemList(actArg(args, 2)), Body: actStmts(actArg(args, 7))}
	case "WithStmt2":
		return &ast.With{StmtBase: ast.StmtBase{Pos: pos}, Items: actWithItemList(actArg(args, 1)), Body: actStmts(actArg(args, 4))}
	case "WithStmt3":
		return &ast.AsyncWith{StmtBase: ast.StmtBase{Pos: pos}, Items: actWithItemList(actArg(args, 3)), Body: actStmts(actArg(args, 7))}
	case "WithStmt4":
		return &ast.AsyncWith{StmtBase: ast.StmtBase{Pos: pos}, Items: actWithItemList(actArg(args, 2)), Body: actStmts(actArg(args, 5))}
	case "WithItem0":
		return &ast.WithItem{Pos: pos, ContextExpr: actExpr(actArg(args, 0)), OptionalVars: actExpr(actArg(args, 2))}
	case "WithItem2":
		return &ast.WithItem{Pos: pos, ContextExpr: actExpr(actArg(args, 0))}

	case "TryStmt1":
		return &ast.Try{
			StmtBase:  ast.StmtBase{Pos: pos},
			Body:      actStmts(actArg(args, 2)),
			Finalbody: actStmts(actArg(args, 3)),
		}
	case "TryStmt2":
		return &ast.Try{
			StmtBase:  ast.StmtBase{Pos: pos},
			Body:      actStmts(actArg(args, 2)),
			Handlers:  actHandlerList(actArg(args, 3)),
			Orelse:    actOptStmts(actArg(args, 4)),
			Finalbody: actOptStmts(actArg(args, 5)),
		}
	case "TryStmt3":
		// TryStmt3 is the `except*` form. CPython's grammar action builds a
		// TryStar with ordinary ExceptHandler entries; the star-ness of the
		// statement lives in the TryStar node, not in the handlers.
		return &ast.TryStar{
			StmtBase:  ast.StmtBase{Pos: pos},
			Body:      actStmts(actArg(args, 2)),
			Handlers:  actHandlerList(actArg(args, 3)),
			Orelse:    actOptStmts(actArg(args, 4)),
			Finalbody: actOptStmts(actArg(args, 5)),
		}
	case "ExceptBlock1":
		return &ast.ExceptHandler{
			Pos:      pos,
			ExprType: actExpr(actArg(args, 1)),
			Body:     actStmts(actArg(args, 3)),
		}
	case "ExceptBlock2":
		return &ast.ExceptHandler{
			Pos:      pos,
			ExprType: actExpr(actArg(args, 1)),
			Name:     ast.Identifier(actToken(args, 3).Text),
			Body:     actStmts(actArg(args, 5)),
		}
	case "ExceptBlock3":
		return &ast.ExceptHandler{
			Pos:      pos,
			ExprType: actExpr(actArg(args, 1)),
			Body:     actStmts(actArg(args, 3)),
		}
	case "ExceptBlock4":
		return &ast.ExceptHandler{Pos: pos, Body: actStmts(actArg(args, 2))}
	// The except* rule has the extra '*' literal bound between 'except' and
	// the expression (and between expression and 'as'/':'), so its binding
	// indexes are shifted by one relative to except_block. CPython's
	// _PyAST_ExceptHandler builds an ordinary handler; the statement node
	// carrying the star-ness is ast.TryStar built by TryStmt3.
	case "ExceptStarBlock1":
		return &ast.ExceptHandler{
			Pos:      pos,
			ExprType: actExpr(actArg(args, 2)),
			Body:     actStmts(actArg(args, 4)),
		}
	case "ExceptStarBlock2":
		return &ast.ExceptHandler{
			Pos:      pos,
			ExprType: actExpr(actArg(args, 2)),
			Name:     ast.Identifier(actToken(args, 4).Text),
			Body:     actStmts(actArg(args, 6)),
		}
	case "ExceptStarBlock3":
		return &ast.ExceptHandler{
			Pos:      pos,
			ExprType: actExpr(actArg(args, 2)),
			Body:     actStmts(actArg(args, 4)),
		}

	case "SubjectExpr0":
		return &ast.Tuple{
			ExprBase: ast.ExprBase{Pos: pos},
			Elts:     actExprListP(p, actSeqInsertInFront(actExprP(p, actArg(args, 0)), actExprsP(p, actArg(args, 2)))),
			Ctx:      ast.Load,
		}

	// ------------------------------------------------------ pattern matching
	case "MatchStmt0":
		return &ast.Match{
			StmtBase: ast.StmtBase{Pos: pos},
			Subject:  actExpr(actArg(args, 1)),
			Cases:    actMatchCaseList(actArg(args, 5)),
		}
	case "CaseBlock1":
		return &ast.MatchCase{
			Pos:     pos,
			Pattern: actPattern(actArg(args, 1)),
			Guard:   actOptExpr(actArg(args, 2)),
			Body:    actStmts(actArg(args, 4)),
		}
	case "Patterns0":
		return &ast.MatchSequence{
			PatternBase: ast.PatternBase{Pos: pos},
			Patterns:    actPatternList(actArg(args, 0)),
		}
	case "AsPattern0":
		return &ast.MatchAs{
			PatternBase: ast.PatternBase{Pos: pos},
			Pattern:     actPattern(actArg(args, 0)),
			Name:        actNameID(actArg(args, 2)),
		}
	case "OrPattern0":
		patterns := actPatternList(actArg(args, 0))
		if len(patterns) == 1 {
			return patterns[0]
		}
		return &ast.MatchOr{
			PatternBase: ast.PatternBase{Pos: pos},
			Patterns:    patterns,
		}
	case "LiteralPattern0", "LiteralPattern1", "LiteralPattern2":
		return &ast.MatchValue{
			PatternBase: ast.PatternBase{Pos: pos},
			Value:       actExprP(p, actArg(args, 0)),
		}
	case "LiteralPattern3":
		return &ast.MatchSingleton{PatternBase: ast.PatternBase{Pos: pos}, Value: pytypes.None}
	case "LiteralPattern4":
		return &ast.MatchSingleton{PatternBase: ast.PatternBase{Pos: pos}, Value: pytypes.True}
	case "LiteralPattern5":
		return &ast.MatchSingleton{PatternBase: ast.PatternBase{Pos: pos}, Value: pytypes.False}
	case "RealNumber0":
		return actEnsureReal(p, actToken(args, 0))
	case "ImaginaryNumber0":
		return actEnsureImaginary(p, actToken(args, 0))
	case "CapturePattern0":
		return &ast.MatchAs{
			PatternBase: ast.PatternBase{Pos: pos},
			Name:        actNameID(actArg(args, 0)),
		}
	case "WildcardPattern0":
		return &ast.MatchAs{PatternBase: ast.PatternBase{Pos: pos}}
	case "ValuePattern0":
		return &ast.MatchValue{
			PatternBase: ast.PatternBase{Pos: pos},
			Value:       actExpr(actArg(args, 0)),
		}
	case "SequencePattern0", "SequencePattern1":
		return &ast.MatchSequence{
			PatternBase: ast.PatternBase{Pos: pos},
			Patterns:    actPatternList(actArg(args, 1)),
		}
	case "OpenSequencePattern0":
		patterns := actPatternList(actArg(args, 0))
		return append(patterns, actPatternList(actArg(args, 2))...)
	case "StarPattern0":
		return &ast.MatchStar{
			PatternBase: ast.PatternBase{Pos: pos},
			Name:        actNameID(actArg(args, 1)),
		}
	case "StarPattern1":
		return &ast.MatchStar{PatternBase: ast.PatternBase{Pos: pos}}
	case "MappingPattern0":
		return &ast.MatchMapping{PatternBase: ast.PatternBase{Pos: pos}}
	case "MappingPattern1":
		return &ast.MatchMapping{
			PatternBase: ast.PatternBase{Pos: pos},
			Rest:        actNameID(actArg(args, 1)),
		}
	case "MappingPattern2":
		items := actKeyPatternPairs(actArg(args, 1))
		return &ast.MatchMapping{
			PatternBase: ast.PatternBase{Pos: pos},
			Keys:        actPatternKeys(items),
			Patterns:    actPatternPatterns(items),
			Rest:        actNameID(actArg(args, 3)),
		}
	case "MappingPattern3":
		items := actKeyPatternPairs(actArg(args, 1))
		return &ast.MatchMapping{
			PatternBase: ast.PatternBase{Pos: pos},
			Keys:        actPatternKeys(items),
			Patterns:    actPatternPatterns(items),
		}
	case "KeyValuePattern0":
		return &actKeyPatternPair{
			key:     actExprP(p, actArg(args, 0)),
			pattern: actPattern(actArg(args, 2)),
		}
	case "KeywordPattern0":
		tok := actToken(args, 0)
		return &actKeyPatternPair{
			key: &ast.Name{
				ExprBase: ast.ExprBase{Pos: actTokenPos(tok)},
				Id:       ast.Identifier(tok.Text),
				Ctx:      ast.Load,
			},
			pattern: actPattern(actArg(args, 2)),
		}
	case "ClassPattern0":
		return &ast.MatchClass{
			PatternBase: ast.PatternBase{Pos: pos},
			Cls:         actExprP(p, actArg(args, 0)),
		}
	case "ClassPattern1":
		return &ast.MatchClass{
			PatternBase: ast.PatternBase{Pos: pos},
			Cls:         actExprP(p, actArg(args, 0)),
			Patterns:    actPatternList(actArg(args, 2)),
		}
	case "ClassPattern2":
		keywords := actKeyPatternPairs(actArg(args, 2))
		return &ast.MatchClass{
			PatternBase: ast.PatternBase{Pos: pos},
			Cls:         actExprP(p, actArg(args, 0)),
			KwdAttrs:    actPatternNames(keywords),
			KwdPatterns: actPatternPatterns(keywords),
		}
	case "ClassPattern3":
		keywords := actKeyPatternPairs(actArg(args, 4))
		return &ast.MatchClass{
			PatternBase: ast.PatternBase{Pos: pos},
			Cls:         actExprP(p, actArg(args, 0)),
			Patterns:    actPatternList(actArg(args, 2)),
			KwdAttrs:    actPatternNames(keywords),
			KwdPatterns: actPatternPatterns(keywords),
		}

	// ------------------------------------------------------------ expressions
	case "Expressions0":
		return &ast.Tuple{
			ExprBase: ast.ExprBase{Pos: pos},
			Elts:     actExprListP(p, actSeqInsertInFront(actExprP(p, actArg(args, 0)), actExprsP(p, actArg(args, 1)))),
			Ctx:      ast.Load,
		}
	case "Expressions1":
		return &ast.Tuple{ExprBase: ast.ExprBase{Pos: pos}, Elts: []ast.Expr{actExprP(p, actArg(args, 0))}, Ctx: ast.Load}
	case "IfExpression0", "ExpressionWithoutInvalid0":
		return &ast.IfExp{
			ExprBase: ast.ExprBase{Pos: pos},
			Test:     actExpr(actArg(args, 2)),
			Body:     actExpr(actArg(args, 0)),
			Orelse:   actExpr(actArg(args, 4)),
		}
	case "YieldExpr0":
		return &ast.YieldFrom{ExprBase: ast.ExprBase{Pos: pos}, Value: actExpr(actArg(args, 2))}
	case "YieldExpr1":
		return &ast.Yield{ExprBase: ast.ExprBase{Pos: pos}, Value: actOptExpr(actArg(args, 1))}
	case "StarExpressions0":
		return &ast.Tuple{
			ExprBase: ast.ExprBase{Pos: pos},
			Elts:     actExprListP(p, actSeqInsertInFront(actExprP(p, actArg(args, 0)), actExprsP(p, actArg(args, 1)))),
			Ctx:      ast.Load,
		}
	case "StarExpressions1":
		return &ast.Tuple{ExprBase: ast.ExprBase{Pos: pos}, Elts: []ast.Expr{actExprP(p, actArg(args, 0))}, Ctx: ast.Load}
	case "StarExpression0", "StarNamedExpression0", "StarredExpression1":
		return &ast.Starred{ExprBase: ast.ExprBase{Pos: pos}, Value: actExprP(p, actArg(args, 1)), Ctx: ast.Load}
	case "AssignmentExpression0":
		tok := actToken(args, 0)
		target := actSetCtx(p, actTokenExprP(p, tok), ast.Store)
		return &ast.NamedExpr{ExprBase: ast.ExprBase{Pos: pos}, Target: target, Value: actExpr(actArg(args, 2))}
	case "Disjunction0":
		return &ast.BoolOp{
			ExprBase: ast.ExprBase{Pos: pos},
			Op:       ast.Or,
			Values:   actExprList(actSeqInsertInFront(actExpr(actArg(args, 0)), actExprs(actArg(args, 1)))),
		}
	case "Conjunction0":
		return &ast.BoolOp{
			ExprBase: ast.ExprBase{Pos: pos},
			Op:       ast.And,
			Values:   actExprList(actSeqInsertInFront(actExpr(actArg(args, 0)), actExprs(actArg(args, 1)))),
		}
	case "Inversion0":
		return &ast.UnaryOp{ExprBase: ast.ExprBase{Pos: pos}, Op: ast.Not, Operand: actExpr(actArg(args, 1))}
	case "Comparison0":
		pairs := actPairList(actArg(args, 1))
		ops := make([]ast.CmpOp, 0, len(pairs))
		comparators := make([]ast.Expr, 0, len(pairs))
		for _, pair := range pairs {
			ops = append(ops, pair.op)
			comparators = append(comparators, pair.expr)
		}
		return &ast.Compare{
			ExprBase:    ast.ExprBase{Pos: pos},
			Left:        actExprP(p, actArg(args, 0)),
			Ops:         ops,
			Comparators: comparators,
		}
	case "EqBitwiseOr0":
		return &actCmpopExprPair{op: ast.Eq, expr: actExpr(actArg(args, 1))}
	case "NoteqBitwiseOr0":
		return &actCmpopExprPair{op: ast.NotEq, expr: actExpr(actArg(args, 1))}
	case "LteBitwiseOr0":
		return &actCmpopExprPair{op: ast.LtE, expr: actExpr(actArg(args, 1))}
	case "LtBitwiseOr0":
		return &actCmpopExprPair{op: ast.Lt, expr: actExpr(actArg(args, 1))}
	case "GteBitwiseOr0":
		return &actCmpopExprPair{op: ast.GtE, expr: actExpr(actArg(args, 1))}
	case "GtBitwiseOr0":
		return &actCmpopExprPair{op: ast.Gt, expr: actExpr(actArg(args, 1))}
	case "NotinBitwiseOr0":
		return &actCmpopExprPair{op: ast.NotIn, expr: actExpr(actArg(args, 2))}
	case "InBitwiseOr0":
		return &actCmpopExprPair{op: ast.In, expr: actExpr(actArg(args, 1))}
	case "IsnotBitwiseOr0":
		return &actCmpopExprPair{op: ast.IsNot, expr: actExpr(actArg(args, 2))}
	case "IsBitwiseOr0":
		return &actCmpopExprPair{op: ast.Is, expr: actExpr(actArg(args, 1))}
	case "Tmp640":
		return actArg(args, 0)
	case "Tmp840":
		return actSeqInsertInFront(actArg(args, 0), actArg(args, 2))

	case "BitwiseOr0":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.BitOr, Right: actExpr(actArg(args, 2))}
	case "BitwiseXor0":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.BitXor, Right: actExpr(actArg(args, 2))}
	case "BitwiseAnd0":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.BitAnd, Right: actExpr(actArg(args, 2))}
	case "ShiftExpr0":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.LShift, Right: actExpr(actArg(args, 2))}
	case "ShiftExpr1":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.RShift, Right: actExpr(actArg(args, 2))}
	case "Sum0":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.Add, Right: actExpr(actArg(args, 2))}
	case "Sum1":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.Sub, Right: actExpr(actArg(args, 2))}
	case "Term0":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.Mult, Right: actExpr(actArg(args, 2))}
	case "Term1":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.Div, Right: actExpr(actArg(args, 2))}
	case "Term2":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.FloorDiv, Right: actExpr(actArg(args, 2))}
	case "Term3":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.Modulo, Right: actExpr(actArg(args, 2))}
	case "Term4":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.OperatorNumber(13), Right: actExpr(actArg(args, 2))}
	case "Factor0":
		return &ast.UnaryOp{ExprBase: ast.ExprBase{Pos: pos}, Op: ast.UAdd, Operand: actExpr(actArg(args, 1))}
	case "Factor1":
		return &ast.UnaryOp{ExprBase: ast.ExprBase{Pos: pos}, Op: ast.USub, Operand: actExpr(actArg(args, 1))}
	case "Factor2":
		return &ast.UnaryOp{ExprBase: ast.ExprBase{Pos: pos}, Op: ast.Invert, Operand: actExpr(actArg(args, 1))}
	case "Power0":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExpr(actArg(args, 0)), Op: ast.Pow, Right: actExpr(actArg(args, 2))}
	case "AwaitPrimary0":
		return &ast.Await{ExprBase: ast.ExprBase{Pos: pos}, Value: actExpr(actArg(args, 1))}

	case "Primary0":
		return &ast.Attribute{ExprBase: ast.ExprBase{Pos: pos}, Value: actExpr(actArg(args, 0)), Attr: ast.Identifier(actToken(args, 2).Text), Ctx: ast.Load}
	case "Primary1":
		return &ast.Call{ExprBase: ast.ExprBase{Pos: pos}, Func: actExpr(actArg(args, 0)), Args: []ast.Expr{actExpr(actArg(args, 1))}}
	case "Primary2":
		a, k := actCallArgs(actArg(args, 2))
		return &ast.Call{ExprBase: ast.ExprBase{Pos: pos}, Func: actExpr(actArg(args, 0)), Args: a, Keywords: k}
	case "Primary3":
		return &ast.Subscript{ExprBase: ast.ExprBase{Pos: pos}, Value: actExpr(actArg(args, 0)), Slice: actSlicer(actArg(args, 2), pos), Ctx: ast.Load}
	case "Slices1":
		return &actSliceTuple{items: actSequence(actArg(args, 0)), pos: pos}
	case "Slice0":
		return &ast.Slice{
			SliceBase: ast.SliceBase{Pos: pos},
			Lower:     actOptExpr(actArg(args, 0)),
			Upper:     actOptExpr(actArg(args, 2)),
			Step:      actOptExpr(actArg(args, 3)),
		}

	case "Atom1":
		return &ast.NameConstant{ExprBase: ast.ExprBase{Pos: pos}, Value: pytypes.True}
	case "Atom2":
		return &ast.NameConstant{ExprBase: ast.ExprBase{Pos: pos}, Value: pytypes.False}
	case "Atom3":
		return &ast.NameConstant{ExprBase: ast.ExprBase{Pos: pos}, Value: pytypes.None}
	case "Atom9":
		return &ast.Ellipsis{ExprBase: ast.ExprBase{Pos: pos}}
	case "LiteralExpr3":
		return &ast.NameConstant{ExprBase: ast.ExprBase{Pos: pos}, Value: pytypes.None}
	case "LiteralExpr4":
		return &ast.NameConstant{ExprBase: ast.ExprBase{Pos: pos}, Value: pytypes.True}
	case "LiteralExpr5":
		return &ast.NameConstant{ExprBase: ast.ExprBase{Pos: pos}, Value: pytypes.False}

	case "Lambdef0":
		params, _ := actArg(args, 1).(*ast.Arguments)
		if params == nil {
			params = actEmptyArguments()
		}
		return &ast.Lambda{ExprBase: ast.ExprBase{Pos: pos}, Args: params, Body: actExpr(actArg(args, 3))}
	case "LambdaParameters0":
		return actMakeArguments(p, actArg(args, 0), nil, actArg(args, 1), actArg(args, 2), actArg(args, 3))
	case "LambdaParameters1":
		return actMakeArguments(p, nil, actArg(args, 0), nil, actArg(args, 1), actArg(args, 2))
	case "LambdaParameters2":
		return actMakeArguments(p, nil, nil, actArg(args, 0), actArg(args, 1), actArg(args, 2))
	case "LambdaParameters3":
		return actMakeArguments(p, nil, nil, nil, actArg(args, 0), actArg(args, 1))
	case "LambdaParameters4":
		return actMakeArguments(p, nil, nil, nil, nil, actArg(args, 0))
	case "LambdaSlashWithDefault0", "LambdaSlashWithDefault1":
		return actSlashWithDefaultNew(actArg(args, 0), actArg(args, 1))
	case "LambdaStarEtc1":
		return actStarEtcNew(actArg(args, 1), actArg(args, 2), actArg(args, 3))
	case "LambdaStarEtc2":
		return actStarEtcNew(nil, actArg(args, 2), actArg(args, 3))
	case "LambdaStarEtc3":
		return actStarEtcNew(nil, nil, actArg(args, 0))
	case "LambdaParamWithDefault0", "LambdaParamWithDefault1":
		return actNameDefaultPairNew(actArg(args, 0), actArg(args, 1))
	case "LambdaParamMaybeDefault0", "LambdaParamMaybeDefault1":
		return actNameDefaultPairNew(actArg(args, 0), actOptExpr(actArg(args, 1)))
	case "LambdaParam0":
		tok := actToken(args, 0)
		return &ast.Arg{Pos: actTokenPos(tok), Arg: ast.Identifier(tok.Text)}

	// ----------------------------------------------------------- f-strings
	case "FstringMiddle1":
		return actConstantFromToken(actToken(args, 0))
	case "FstringDecodedMiddle1":
		return actDecodedConstantFromToken(actToken(args, 0))
	case "FstringFormatSpec0":
		return actDecodedConstantFromToken(actToken(args, 0))
	case "FstringConversion0":
		return actFStringConversion(p, actToken(args, 0), actToken(args, 1))
	case "FstringFullFormatSpec0":
		return actSetupFullFormatSpec(p, actToken(args, 0), actExprs(actArg(args, 1)), pos)
	case "FstringReplacementField0":
		debug := actToken(args, 2)
		return actFormattedValue(p, actArg(args, 1), debug, actArg(args, 3), actArg(args, 4), actToken(args, 5), pos)
	case "Fstring0":
		return actJoinedStr(actToken(args, 0), actExprs(actArg(args, 1)))

	// ----------------------------------------------------------- t-strings
	case "TstringMiddle1":
		return actConstantFromToken(actToken(args, 0))
	case "TstringFormatSpec0":
		return actDecodedConstantFromToken(actToken(args, 0))
	case "TstringFullFormatSpec0":
		return actSetupFullFormatSpec(p, actToken(args, 0), actExprs(actArg(args, 1)), pos)
	case "TstringReplacementField0":
		debug := actToken(args, 2)
		return actInterpolation(p, actArg(args, 1), debug, actArg(args, 3), actArg(args, 4), actToken(args, 5), pos)
	case "TstringFormatSpecReplacementField0":
		debug := actToken(args, 2)
		return actFormattedValue(p, actArg(args, 1), debug, actArg(args, 3), actArg(args, 4), actToken(args, 5), pos)
	case "Tstring0":
		return actTemplateStr(actToken(args, 0), actExprs(actArg(args, 1)))

	// ------------------------------------------------------------- literals
	case "String0":
		return actStringExpr(actToken(args, 0))
	case "Strings1":
		return actJoinStrings(p, actExprs(actArg(args, 0)), pos)
	case "Strings2":
		return actConcatenateTStrings(p, actExprs(actArg(args, 0)), pos)

	case "List0":
		return &ast.List{ExprBase: ast.ExprBase{Pos: pos}, Elts: actExprListP(p, actArg(args, 1)), Ctx: ast.Load}
	case "Tuple0":
		return &ast.Tuple{ExprBase: ast.ExprBase{Pos: pos}, Elts: actExprListP(p, actArg(args, 1)), Ctx: ast.Load}
	case "Set0":
		return &ast.Set{ExprBase: ast.ExprBase{Pos: pos}, Elts: actExprListP(p, actArg(args, 1))}
	case "Dict0":
		pairs := actKVList(actArg(args, 1))
		keys := make([]ast.Expr, len(pairs))
		values := make([]ast.Expr, len(pairs))
		for i, pair := range pairs {
			keys[i] = pair.key
			values[i] = pair.value
		}
		return &ast.Dict{ExprBase: ast.ExprBase{Pos: pos}, Keys: keys, Values: values}
	case "DoubleStarredKvpair0":
		return &actKeyValuePair{key: nil, value: actExpr(actArg(args, 1))}
	case "Kvpair0":
		return &actKeyValuePair{key: actExpr(actArg(args, 0)), value: actExpr(actArg(args, 2))}

	case "ForIfClause0":
		comp := ast.Comprehension{
			Target:  actSetCtx(p, actExprP(p, actArg(args, 2)), ast.Store),
			Iter:    actExprP(p, actArg(args, 4)),
			Ifs:     actExprsP(p, actArg(args, 5)),
			IsAsync: 1,
		}
		return []ast.Comprehension{comp}
	case "ForIfClause1":
		comp := ast.Comprehension{
			Target: actSetCtx(p, actExprP(p, actArg(args, 1)), ast.Store),
			Iter:   actExprP(p, actArg(args, 3)),
			Ifs:    actExprsP(p, actArg(args, 4)),
		}
		return []ast.Comprehension{comp}
	case "Listcomp0":
		return &ast.ListComp{ExprBase: ast.ExprBase{Pos: pos}, Elt: actExpr(actArg(args, 1)), Generators: actComprehensionList(actArg(args, 2))}
	case "Setcomp0":
		return &ast.SetComp{ExprBase: ast.ExprBase{Pos: pos}, Elt: actExpr(actArg(args, 1)), Generators: actComprehensionList(actArg(args, 2))}
	case "Genexp0":
		return &ast.GeneratorExp{ExprBase: ast.ExprBase{Pos: pos}, Elt: actExpr(actArg(args, 1)), Generators: actComprehensionList(actArg(args, 2))}
	case "Dictcomp0":
		pair, _ := actArg(args, 1).(*actKeyValuePair)
		var key, value ast.Expr
		if pair != nil {
			key, value = pair.key, pair.value
		}
		return &ast.DictComp{ExprBase: ast.ExprBase{Pos: pos}, Key: key, Value: value, Generators: actComprehensionList(actArg(args, 2))}
	case "Dictcomp1":
		return &ast.DictComp{ExprBase: ast.ExprBase{Pos: pos}, Key: actExpr(actArg(args, 2)), Value: nil, Generators: actComprehensionList(actArg(args, 3))}

	case "Args0":
		return actCallFromArgs(p, actExprList(actArg(args, 0)), actKeywordOrStarredList(actArg(args, 1)))
	case "Args1":
		return actCallFromArgs(p, nil, actKeywordOrStarredList(actArg(args, 0)))
	case "Kwargs0":
		return actJoinSequences(actArg(args, 0), actArg(args, 2))
	case "KwargOrStarred1", "KwargOrDoubleStarred1":
		tok := actToken(args, 0)
		return &actKeywordOrStarred{
			isKeyword: true,
			keyword: &ast.Keyword{
				Pos:   actTokenPos(tok),
				Arg:   ast.Identifier(tok.Text),
				Value: actExpr(actArg(args, 2)),
			},
		}
	case "KwargOrStarred2":
		return &actKeywordOrStarred{isKeyword: false, starred: actExpr(actArg(args, 0))}
	case "KwargOrDoubleStarred2":
		return &actKeywordOrStarred{
			isKeyword: true,
			keyword: &ast.Keyword{
				Pos:   actPos(p),
				Arg:   "",
				Value: actExpr(actArg(args, 1)),
			},
		}

	// ----------------------------------------------------------- assignment
	case "StarTargets1":
		return &ast.Tuple{
			ExprBase: ast.ExprBase{Pos: pos},
			Elts:     actExprListP(p, actSeqInsertInFront(actExprP(p, actArg(args, 0)), actExprsP(p, actArg(args, 1)))),
			Ctx:      ast.Store,
		}
	case "StarTargetsTupleSeq0":
		return actSeqInsertInFront(actExprP(p, actArg(args, 0)), actExprsP(p, actArg(args, 1)))
	case "StarTargetsTupleSeq1":
		return []any{actExprP(p, actArg(args, 0))}
	case "StarTarget0":
		return &ast.Starred{ExprBase: ast.ExprBase{Pos: pos}, Value: actSetCtx(p, actExprP(p, actArg(args, 1)), ast.Store), Ctx: ast.Store}
	case "TargetWithStarAtom0", "SingleSubscriptAttributeTarget0":
		return &ast.Attribute{ExprBase: ast.ExprBase{Pos: pos}, Value: actExpr(actArg(args, 0)), Attr: ast.Identifier(actToken(args, 2).Text), Ctx: ast.Store}
	case "TargetWithStarAtom1", "SingleSubscriptAttributeTarget1":
		return &ast.Subscript{ExprBase: ast.ExprBase{Pos: pos}, Value: actExpr(actArg(args, 0)), Slice: actSlicer(actArg(args, 2), pos), Ctx: ast.Store}
	case "StarAtom0":
		return actSetCtx(p, actTokenExprP(p, actToken(args, 0)), ast.Store)
	case "StarAtom1":
		return actSetCtx(p, actExprP(p, actArg(args, 1)), ast.Store)
	case "StarAtom2":
		return &ast.Tuple{ExprBase: ast.ExprBase{Pos: pos}, Elts: actExprListP(p, actArg(args, 1)), Ctx: ast.Store}
	case "StarAtom3":
		return &ast.List{ExprBase: ast.ExprBase{Pos: pos}, Elts: actExprListP(p, actArg(args, 1)), Ctx: ast.Store}
	case "SingleTarget1":
		return actSetCtx(p, actTokenExprP(p, actToken(args, 0)), ast.Store)
	case "TPrimary0":
		return &ast.Attribute{ExprBase: ast.ExprBase{Pos: pos}, Value: actExpr(actArg(args, 0)), Attr: ast.Identifier(actToken(args, 2).Text), Ctx: ast.Load}
	case "TPrimary1":
		return &ast.Subscript{ExprBase: ast.ExprBase{Pos: pos}, Value: actExpr(actArg(args, 0)), Slice: actSlicer(actArg(args, 2), pos), Ctx: ast.Load}
	case "TPrimary2":
		return &ast.Call{ExprBase: ast.ExprBase{Pos: pos}, Func: actExpr(actArg(args, 0)), Args: []ast.Expr{actExpr(actArg(args, 1))}}
	case "TPrimary3":
		a, k := actCallArgs(actArg(args, 2))
		return &ast.Call{ExprBase: ast.ExprBase{Pos: pos}, Func: actExpr(actArg(args, 0)), Args: a, Keywords: k}
	case "TPrimary4":
		return actExpr(actArg(args, 0))
	case "DelTarget0":
		return &ast.Attribute{ExprBase: ast.ExprBase{Pos: pos}, Value: actExpr(actArg(args, 0)), Attr: ast.Identifier(actToken(args, 2).Text), Ctx: ast.Del}
	case "DelTarget1":
		return &ast.Subscript{ExprBase: ast.ExprBase{Pos: pos}, Value: actExpr(actArg(args, 0)), Slice: actSlicer(actArg(args, 2), pos), Ctx: ast.Del}
	case "DelTAtom0":
		return actSetCtx(p, actTokenExprP(p, actToken(args, 0)), ast.Del)
	case "DelTAtom1":
		return actSetCtx(p, actExprP(p, actArg(args, 1)), ast.Del)
	case "DelTAtom2":
		return &ast.Tuple{ExprBase: ast.ExprBase{Pos: pos}, Elts: actExprListP(p, actArg(args, 1)), Ctx: ast.Del}
	case "DelTAtom3":
		return &ast.List{ExprBase: ast.ExprBase{Pos: pos}, Elts: actExprListP(p, actArg(args, 1)), Ctx: ast.Del}

	case "ComplexNumber0":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExprP(p, actArg(args, 0)), Op: ast.Add, Right: actExprP(p, actArg(args, 2))}
	case "ComplexNumber1":
		return &ast.BinOp{ExprBase: ast.ExprBase{Pos: pos}, Left: actExprP(p, actArg(args, 0)), Op: ast.Sub, Right: actExprP(p, actArg(args, 2))}
	case "SignedNumber1", "SignedRealNumber1":
		return &ast.UnaryOp{ExprBase: ast.ExprBase{Pos: pos}, Op: ast.UAdd, Operand: actExprP(p, actArg(args, 1))}
	case "SignedNumber2", "SignedRealNumber2":
		return &ast.UnaryOp{ExprBase: ast.ExprBase{Pos: pos}, Op: ast.USub, Operand: actExprP(p, actArg(args, 1))}

	case "TypeExpressions0":
		return actSeqAppendToEnd(actSeqAppendToEnd(actArg(args, 0), actExpr(actArg(args, 3))), actExpr(actArg(args, 6)))
	case "TypeExpressions1":
		return actSeqAppendToEnd(actArg(args, 0), actExpr(actArg(args, 3)))
	case "TypeExpressions2":
		return actSeqAppendToEnd(actArg(args, 0), actExpr(actArg(args, 3)))
	case "TypeExpressions3":
		return actSeqAppendToEnd(actSingleton(actExpr(actArg(args, 1))), actExpr(actArg(args, 4)))
	case "TypeExpressions4", "TypeExpressions5":
		return actSingleton(actExpr(actArg(args, 1)))

	case "Attr0":
		return &ast.Attribute{ExprBase: ast.ExprBase{Pos: pos}, Value: actExprP(p, actArg(args, 0)), Attr: ast.Identifier(actToken(args, 2).Text), Ctx: ast.Load}
	case "PatternCaptureTarget0":
		return actSetCtx(p, actTokenExprP(p, actToken(args, 0)), ast.Store)
	case "GroupPattern0":
		return actArg(args, 1)
	case "DoubleStarPattern0":
		return actArg(args, 1)

	case "InvalidAnnAssignTarget2":
		return actArg(args, 1)
	case "InvalidClassArgumentPattern0":
		return actArg(args, 3)
	case "InvalidParametersHelper0", "InvalidLambdaParametersHelper0":
		return []any{actArg(args, 0)}
	}
	if res, ok := runPegenInvalidAction(key, p, args); ok {
		return res
	}
	return actUnsupported(p, key)
}
