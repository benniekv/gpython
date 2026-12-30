// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Make a symbol table to identify which variables are glocal, closure or local

// FIXME stop panics escaping this package

// FIXME tests for Varkeywords etc

// FIXME need to set locations for panics, eg
// PyErr_SyntaxLocationObject(st.ste_table.st_filename,
// 	st.ste_opt_lineno,
// 	st.ste_opt_col_offset)

package symtable

import (
	"fmt"
	"sort"
	"strings"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
)

//go:generate stringer -type=Scope,BlockType -output stringer.go

// Scope
type Scope uint8

// Scope definitions
const (
	ScopeInvalid Scope = iota
	ScopeLocal
	ScopeGlobalExplicit
	ScopeGlobalImplicit
	ScopeFree
	ScopeCell
)

// Accumulate Scopes
type Scopes map[string]Scope

// Def-use flag information
type DefUseFlags uint16

// Flags for def-use information
const (
	DefGlobal    DefUseFlags = 1 << iota // global stmt
	DefLocal                             // assignment in code block
	DefParam                             // formal parameter
	DefNonlocal                          // nonlocal stmt
	DefUse                               // name is used
	DefFree                              // name used but not defined in nested block
	DefFreeClass                         // free variable from class's method
	DefImport                            // assignment occurred via import
	DefTypeParam                         // PEP 695 type parameter

	DefBound = (DefLocal | DefParam | DefImport)

	// ScopeGlobalExplicit and ScopeGlobalImplicit are used internally by the symbol
	// table.  GLOBAL is returned from PyST_GetScope() for either of them.
	// It is stored in ste_symbols at bits 12-15.
	DefScopeMask = (DefGlobal | DefLocal | DefParam | DefNonlocal)
)

// BlockType for SymTable
type BlockType uint8

// BlockTypes
const (
	FunctionBlock BlockType = iota
	ClassBlock
	ModuleBlock
	// AnnotationBlock is a PEP 649 annotation scope. Phase 28 defines the
	// block type for the PEP 695 annotation scopes; phase 30 adds the
	// synthesized __annotate__ scopes.
	AnnotationBlock
	// TypeAliasBlock is the lazy value scope of a PEP 695 `type` statement.
	TypeAliasBlock
	// TypeParamsBlock is the PEP 695 type parameter scope wrapping a generic
	// function, class or type alias.
	TypeParamsBlock
	// TypeVariableBlock is the lazy bound or default scope of one PEP 695
	// type parameter (CPython's "type variable" block).
	TypeVariableBlock
)

// OptType for SymTable
type OptType uint8

// The following flag names are used for the Unoptimized bit field
const (
	optImportStar OptType = 1 << iota
	optTopLevel           // top-level names, including eval and exec
)

// Info about a symbol
type Symbol struct {
	Scope     Scope
	Flags     DefUseFlags
	Lineno    int
	ColOffset int
}

type Symbols map[string]Symbol

type Children []*SymTable

type LookupChild map[ast.Ast]*SymTable

type SymTable struct {
	Type        BlockType // 'class', 'module', and 'function'
	Name        string    // name of the class if the table is for a class, the name of the function if the table is for a function, or 'top' if the table is global (get_type() returns 'module').
	Filename    string    // filename that this is being parsed from
	Lineno      int       // number of the first line in the block this table represents.
	Unoptimized OptType   // false if namespace is optimized
	Nested      bool      // true if the block is a nested class or function.
	Free        bool      // true if block has free variables
	ChildFree   bool      // true if a child block has free vars, including free refs to globals
	Generator   bool      // true if namespace is a generator (or async generator)
	// Coroutine is true for an `async def` scope and for the scope of an
	// asynchronous generator expression (PEP 492/525/530). Together with
	// Generator it selects the code flags: Coroutine alone is CO_COROUTINE,
	// Coroutine and Generator is CO_ASYNC_GENERATOR, Generator alone is
	// CO_GENERATOR.
	Coroutine bool
	// returnValueNode records the first `return expr` seen in a coroutine
	// scope. An async generator (Coroutine && Generator) rejects a return
	// with a value with CPython 3.15's SyntaxError after the body is parsed,
	// because the yield that makes it an async generator may appear after
	// the return statement.
	returnValueNode   ast.Ast
	Varargs           bool // true if block has varargs
	Varkeywords       bool // true if block has varkeywords
	ReturnsValue      bool // true if namespace uses return with an argument
	NeedsClassClosure bool // for class scopes, true if a closure over __class__ should be created
	// HasAnnotations is true when a module or class scope contains a simple
	// annotated assignment (PEP 526). The compiler emits the annotation
	// namespace setup at the start of such a scope, matching CPython's
	// ste_annotations rule.
	// Function scopes do not set it: local annotations are not stored or
	// evaluated, so a function needs no __annotations__ dict for them.
	HasAnnotations bool
	// col_offset        int       // offset of first line of block
	// opt_lineno        int       // lineno of last exec or import *
	// opt_col_offset    int       // offset of last exec or import *
	TmpName int    // legacy counter for listcomp temp vars (unused since phase 23)
	Private string // name of current class or ""

	Symbols     Symbols
	Global      *SymTable // symbol table entry for module
	Parent      *SymTable
	Varnames    []string    // list of function parameters
	Children    Children    // Child SymTables
	LookupChild LookupChild // Child symtables keyed by ast

	// comprehension is true for the FunctionBlock symtable of a list, set
	// or dict comprehension or a generator expression. NamedExpr handling
	// uses it to extend the binding scope to the nearest enclosing
	// non-comprehension block, as PEP 572 requires (CPython 3.15's
	// ste_comprehension).
	comprehension bool
	// inlinedComprehension is true for the FunctionBlock symtable of a
	// list, set or dict comprehension that is compiled inline in its
	// enclosing code object (PEP 709, phase 23). The lexical scope still
	// exists so the compiler can resolve the comprehension's names, but it
	// is not a child of the enclosing block's Children list: its symbols
	// are merged into the enclosing scope before analysis, and its own
	// symbols get their Scope from ResolveInlinedComprehension. Generator
	// expressions are not inlined and keep the ordinary nested-function
	// scope.
	inlinedComprehension bool
	// compIterVars holds every iteration target name of this comprehension,
	// collected before its expressions are visited so a NamedExpr anywhere
	// in the comprehension can be rejected with CPython 3.15's
	// "assignment expression cannot rebind comprehension iteration variable"
	// error.
	compIterVars map[string]bool
	// iterExprDepth counts how many enclosing comprehension iterable
	// expressions are being visited in this scope. A NamedExpr while it is
	// positive is rejected with CPython 3.15's "assignment expression cannot
	// be used in a comprehension iterable expression" error.
	iterExprDepth int
	// TypeParamScopes maps a PEP 695 type parameter node to its annotation
	// scopes in source order: the bound scope (when a bound is present) then
	// the default scope (when a default is present). It is set on the
	// TypeParamsBlock scope for every parameter that has a bound or default.
	TypeParamScopes map[ast.Ast][]*SymTable
	// NeedsClassDict is true for a ClassBlock that has a PEP 695 annotation
	// scope descendant needing the class namespace (CPython's
	// __classdict__). The compiler creates the hidden cell and the annotation
	// scopes resolve implicit globals through it.
	NeedsClassDict bool
	// ClassDictScope is true for a PEP 695 annotation scope (and the scopes
	// nested in one) that resolves implicit global names by looking them up
	// in the enclosing class namespace before module globals, matching
	// CPython's LOAD_FROM_DICT_OR_GLOBALS.
	ClassDictScope bool
	// AnnotateScopes maps a FunctionDef or AsyncFunctionDef node to the
	// synthesized __annotate__ AnnotationBlock scope holding its parameter and
	// return annotations (PEP 649). The scope is a child of the enclosing
	// block, or of the TypeParamsBlock for a generic function.
	AnnotateScopes map[ast.Ast]*SymTable
	// OwnAnnotate is the __annotate__ AnnotationBlock scope holding a module's
	// or class's own annotated-assignment annotations (AnnAssign). It is nil
	// when the block has no simple annotation at its own level.
	OwnAnnotate *SymTable
	// ConditionalAnnotations is true for a class block that has at least one
	// simple annotation inside a compound statement (if, for, while, try,
	// with or match); the compiler tracks those annotations in a hidden
	// __conditional_annotations__ cell. Module blocks always track every
	// annotation (PEP 749 partial-module semantics), so the flag is not used
	// there.
	ConditionalAnnotations bool
}

// Make a new top symbol table from the ast supplied
func NewSymTable(Ast ast.Ast, filename string) (st *SymTable, err error) {
	defer func() {
		if r := recover(); r != nil {
			err = pytypes.MakeException(r)
		}
	}()
	st = newSymTable(ModuleBlock, "top", nil)
	st.Unoptimized = optTopLevel
	st.Filename = filename
	// Parse into the symbol table
	st.Parse(Ast)
	// Analyze the symbolt table
	st.Analyze()
	return st, nil
}

// Make a new symbol table from the ast supplied of the given type
func newSymTable(Type BlockType, Name string, parent *SymTable) *SymTable {
	st := &SymTable{
		Type:        Type,
		Name:        Name,
		Parent:      parent,
		Symbols:     make(Symbols),
		Children:    make(Children, 0),
		LookupChild: make(LookupChild),
	}
	if parent == nil {
		st.Global = st
	} else {
		st.Global = parent.Global
		// CPython marks a child of a function or of a PEP 695 type
		// parameter scope as nested; an annotation scope inside a module or
		// a top-level class stays unnested.
		st.Nested = parent.Nested || parent.Type == FunctionBlock || parent.Type == TypeParamsBlock
		st.Filename = parent.Filename
	}
	return st
}

// Make a new symtable and add it to parent
func newSymTableBlock(Ast ast.Ast, Type BlockType, Name string, parent *SymTable) *SymTable {
	stNew := newSymTable(Type, Name, parent)
	parent.Children = append(parent.Children, stNew)
	parent.LookupChild[Ast] = stNew
	if parent.ClassDictScope && Type == FunctionBlock {
		// A lambda or generator expression written inside a class-namespace
		// annotation scope still sees the class namespace through the
		// enclosing scope's __classdict__ cell.
		stNew.ClassDictScope = true
		stNew.AddDef(Ast, "__classdict__", DefUse)
	}
	// FIXME set stNew.Lineno
	return stNew
}

// newClassDictScope makes a PEP 695 annotation scope child of parent. When
// parent is a class block or another class-namespace annotation scope, the
// new scope is marked ClassDictScope and references the hidden
// __classdict__ name, and a class parent is marked NeedsClassDict.
func newClassDictScope(Ast ast.Ast, Type BlockType, Name string, parent *SymTable) *SymTable {
	stNew := newSymTableBlock(Ast, Type, Name, parent)
	if parent.Type == ClassBlock {
		parent.NeedsClassDict = true
	}
	if parent.Type == ClassBlock || parent.ClassDictScope {
		stNew.ClassDictScope = true
		stNew.AddDef(Ast, "__classdict__", DefUse)
	}
	return stNew
}

// clearClassDictInheritance removes the __classdict__ use newSymTableBlock
// adds to a FunctionBlock created inside a class-namespace type parameter
// scope. The function body of a generic def is not an annotation scope and
// must not see the enclosing class namespace, matching CPython's method
// scope rules.
func clearClassDictInheritance(st *SymTable) {
	if !st.ClassDictScope {
		return
	}
	st.ClassDictScope = false
	if sym, ok := st.Symbols["__classdict__"]; ok && sym.Flags == DefUse {
		delete(st.Symbols, "__classdict__")
	}
}

// typeParamNameAndNode returns the identifier name of a PEP 695 type
// parameter and the AST node carrying its position.
func typeParamNameAndNode(p ast.TypeParam) (string, ast.Ast) {
	switch x := p.(type) {
	case *ast.TypeVar:
		return string(x.Name), x
	case *ast.TypeVarTuple:
		return string(x.Name), x
	case *ast.ParamSpec:
		return string(x.Name), x
	}
	return "", nil
}

// typeParamBound returns the bound expression of a type parameter, or nil
// for ParamSpec and TypeVarTuple (which have no bound).
func typeParamBound(p ast.TypeParam) ast.Expr {
	if x, ok := p.(*ast.TypeVar); ok {
		return x.Bound
	}
	return nil
}

// typeParamDefault returns the default expression of a type parameter, or
// nil when it has no default (PEP 696).
func typeParamDefault(p ast.TypeParam) ast.Expr {
	switch x := p.(type) {
	case *ast.TypeVar:
		return x.DefaultValue
	case *ast.TypeVarTuple:
		return x.DefaultValue
	case *ast.ParamSpec:
		return x.DefaultValue
	}
	return nil
}

// parseTypeParamList builds the PEP 695 type parameter scope for owner (a
// FunctionDef, AsyncFunctionDef, ClassDef or TypeAlias). It checks duplicate
// parameter names at parse time with CPython 3.15's message, binds every type
// parameter in the new TypeParamsBlock and parses each bound and default in
// its own lazy TypeVariableBlock scope. The scope is keyed under owner in st's
// LookupChild so the compiler can find it.
func (st *SymTable) parseTypeParamList(owner ast.Ast, ownerName string, params []ast.TypeParam) *SymTable {
	seen := make(map[string]struct{}, len(params))
	for _, p := range params {
		name, node := typeParamNameAndNode(p)
		if _, duplicate := seen[name]; duplicate {
			st.panicSyntaxErrorLinenof(node.GetLineno(), node.GetColOffset()+1, "duplicate type parameter '%s'", name)
		}
		seen[name] = struct{}{}
	}
	tp := newClassDictScope(owner, TypeParamsBlock, ownerName, st)
	tp.TypeParamScopes = make(map[ast.Ast][]*SymTable)
	for _, p := range params {
		name, node := typeParamNameAndNode(p)
		tp.AddDef(node, ast.Identifier(name), DefLocal|DefTypeParam)
	}
	for _, p := range params {
		name, _ := typeParamNameAndNode(p)
		if bound := typeParamBound(p); bound != nil {
			scope := newClassDictScope(p, TypeVariableBlock, name, tp)
			tp.TypeParamScopes[p] = append(tp.TypeParamScopes[p], scope)
			scope.Parse(bound)
		}
		if def := typeParamDefault(p); def != nil {
			scope := newClassDictScope(p, TypeVariableBlock, name, tp)
			tp.TypeParamScopes[p] = append(tp.TypeParamScopes[p], scope)
			scope.Parse(def)
		}
	}
	return tp
}

// parseArgumentDefaults parses a generic function's default expressions in
// the enclosing scope: PEP 695 evaluates default values outside the type
// parameter scope, so they cannot see the type parameters.
func (st *SymTable) parseArgumentDefaults(args *ast.Arguments) {
	if args == nil {
		return
	}
	for _, def := range args.Defaults {
		st.Parse(def)
	}
	for _, def := range args.KwDefaults {
		if def != nil {
			st.Parse(def)
		}
	}
}

// parseArgumentAnnotations parses a generic function's parameter annotations
// in the given scope (the type parameter scope).
func (st *SymTable) parseArgumentAnnotations(args *ast.Arguments) {
	if args == nil {
		return
	}
	parseArgAnnotation := func(arg *ast.Arg) {
		if arg != nil && arg.Annotation != nil {
			st.Parse(arg.Annotation)
		}
	}
	for _, arg := range args.Posonlyargs {
		parseArgAnnotation(arg)
	}
	for _, arg := range args.Args {
		parseArgAnnotation(arg)
	}
	parseArgAnnotation(args.Vararg)
	for _, arg := range args.Kwonlyargs {
		parseArgAnnotation(arg)
	}
	parseArgAnnotation(args.Kwarg)
}

// hasNonNilKwDefault reports whether any keyword-only parameter has a
// default value.
func hasNonNilKwDefault(args *ast.Arguments) bool {
	if args == nil {
		return false
	}
	for _, def := range args.KwDefaults {
		if def != nil {
			return true
		}
	}
	return false
}

// isAnnotationBlock reports whether t is one of the PEP 695 annotation
// scope block types. Function-like scope rules apply to them.
func isAnnotationBlock(t BlockType) bool {
	switch t {
	case AnnotationBlock, TypeAliasBlock, TypeParamsBlock, TypeVariableBlock:
		return true
	}
	return false
}

// newAnnotationScope creates the synthesized __annotate__ AnnotationBlock
// child of parent for a PEP 649 annotation function. It carries CPython
// 3.15's `.format` parameter (DefParam and DefUse, so it is both a Varname
// and referenced) and is a class-namespace scope when parent is a class or
// nested in one, exactly like the PEP 695 annotation scopes.
func newAnnotationScope(node ast.Ast, parent *SymTable, needsClassDict bool) *SymTable {
	var ann *SymTable
	if needsClassDict {
		ann = newClassDictScope(node, AnnotationBlock, "__annotate__", parent)
	} else {
		ann = newSymTableBlock(node, AnnotationBlock, "__annotate__", parent)
	}
	ann.Nested = parent.Nested || parent.Type == FunctionBlock || parent.Type == TypeParamsBlock
	ann.AddDef(node, ".format", DefParam|DefUse)
	return ann
}

// argumentAnnotationsPresent reports whether args or returns carry any
// annotation, so the annotation scope only takes the classdict lookup path
// when there is an annotation expression to evaluate.
func argumentAnnotationsPresent(args *ast.Arguments, returns ast.Expr) bool {
	if returns != nil {
		return true
	}
	if args == nil {
		return false
	}
	for _, arg := range args.Posonlyargs {
		if arg != nil && arg.Annotation != nil {
			return true
		}
	}
	for _, arg := range args.Args {
		if arg != nil && arg.Annotation != nil {
			return true
		}
	}
	if args.Vararg != nil && args.Vararg.Annotation != nil {
		return true
	}
	for _, arg := range args.Kwonlyargs {
		if arg != nil && arg.Annotation != nil {
			return true
		}
	}
	if args.Kwarg != nil && args.Kwarg.Annotation != nil {
		return true
	}
	return false
}

// setAnnotateScope records ann as the annotation scope of the function
// definition node on st.
func (st *SymTable) setAnnotateScope(node ast.Ast, ann *SymTable) {
	if st.AnnotateScopes == nil {
		st.AnnotateScopes = make(map[ast.Ast]*SymTable)
	}
	st.AnnotateScopes[node] = ann
}

// ensureOwnAnnotate returns the module's or class's own __annotate__ scope,
// creating it on the first simple annotated assignment.
func (st *SymTable) ensureOwnAnnotate(node ast.Ast) *SymTable {
	if st.OwnAnnotate == nil {
		st.OwnAnnotate = newAnnotationScope(node, st, true)
	}
	return st.OwnAnnotate
}

// stmtsHaveConditionalAnnotation reports whether stmts contain a simple
// annotated assignment inside a compound statement (if, for, while, try,
// with or match) at this block level. Nested function and class bodies are
// skipped because their annotations belong to their own __annotate__ scopes.
func stmtsHaveConditionalAnnotation(stmts []ast.Stmt) bool {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.If:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) {
				return true
			}
		case *ast.For:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) {
				return true
			}
		case *ast.AsyncFor:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) {
				return true
			}
		case *ast.While:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) {
				return true
			}
		case *ast.With:
			if stmtsContainAnnotation(s.Body) {
				return true
			}
		case *ast.AsyncWith:
			if stmtsContainAnnotation(s.Body) {
				return true
			}
		case *ast.Try:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) || stmtsContainAnnotation(s.Finalbody) {
				return true
			}
			for _, h := range s.Handlers {
				if stmtsContainAnnotation(h.Body) {
					return true
				}
			}
		case *ast.TryStar:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) || stmtsContainAnnotation(s.Finalbody) {
				return true
			}
			for _, h := range s.Handlers {
				if stmtsContainAnnotation(h.Body) {
					return true
				}
			}
		case *ast.Match:
			for _, c := range s.Cases {
				if stmtsContainAnnotation(c.Body) {
					return true
				}
			}
		}
	}
	return false
}

// stmtsContainAnnotation reports whether stmts contain a simple annotated
// assignment at this block level, descending into compound statement bodies
// but not into nested function or class bodies.
func stmtsContainAnnotation(stmts []ast.Stmt) bool {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.AnnAssign:
			if s.Simple == 1 {
				return true
			}
		case *ast.If:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) {
				return true
			}
		case *ast.For:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) {
				return true
			}
		case *ast.AsyncFor:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) {
				return true
			}
		case *ast.While:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) {
				return true
			}
		case *ast.With:
			if stmtsContainAnnotation(s.Body) {
				return true
			}
		case *ast.AsyncWith:
			if stmtsContainAnnotation(s.Body) {
				return true
			}
		case *ast.Try:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) || stmtsContainAnnotation(s.Finalbody) {
				return true
			}
			for _, h := range s.Handlers {
				if stmtsContainAnnotation(h.Body) {
					return true
				}
			}
		case *ast.TryStar:
			if stmtsContainAnnotation(s.Body) || stmtsContainAnnotation(s.Orelse) || stmtsContainAnnotation(s.Finalbody) {
				return true
			}
			for _, h := range s.Handlers {
				if stmtsContainAnnotation(h.Body) {
					return true
				}
			}
		case *ast.Match:
			for _, c := range s.Cases {
				if stmtsContainAnnotation(c.Body) {
					return true
				}
			}
		}
	}
	return false
}

// Panics abount a syntax error at this line and col
func (st *SymTable) panicSyntaxErrorLinenof(lineno, offset int, format string, a ...interface{}) {
	err := pytypes.ExceptionNewf(pytypes.SyntaxError, format, a...)
	err = pytypes.MakeSyntaxError(err, st.Filename, lineno, offset, "")
	panic(err)
}

// Panics abount a syntax error on this ast node
func (st *SymTable) panicSyntaxErrorf(Ast ast.Ast, format string, a ...interface{}) {
	err := pytypes.ExceptionNewf(pytypes.SyntaxError, format, a...)
	err = pytypes.MakeSyntaxError(err, st.Filename, Ast.GetLineno(), Ast.GetColOffset(), "")
	panic(err)
}

// FindChild finds SymTable attached to Ast - returns nil if not found
func (st *SymTable) FindChild(Ast ast.Ast) *SymTable {
	return st.LookupChild[Ast]
}

// GetScope finds the scope for the name, returns ScopeInvalid if not found
func (st *SymTable) GetScope(name string) Scope {
	symbol, ok := st.Symbols[name]
	if !ok {
		return ScopeInvalid
	}
	return symbol.Scope
}

// Add arguments to the symbol table
//
// Posonlyargs are added before Args so Varnames order matches CPython 3.15's
// argument layout: positional-only parameters first, then positional-or-
// keyword parameters, then keyword-only parameters, then *args and **kwargs.
func (st *SymTable) addArgumentsToSymbolTable(node *ast.Arguments) {
	// skip default arguments inside function block
	// XXX should ast be different?
	for _, arg := range node.Posonlyargs {
		st.AddDef(node, arg.Arg, DefParam)
	}
	for _, arg := range node.Args {
		st.AddDef(node, arg.Arg, DefParam)
	}
	for _, arg := range node.Kwonlyargs {
		st.AddDef(node, arg.Arg, DefParam)
	}
	if node.Vararg != nil {
		st.AddDef(node, node.Vararg.Arg, DefParam)
		st.Varargs = true
	}
	if node.Kwarg != nil {
		st.AddDef(node, node.Kwarg.Arg, DefParam)
		st.Varkeywords = true
	}
}

// Parse the ast into the symbol table
func (st *SymTable) Parse(Ast ast.Ast) {
	ast.Walk(Ast, func(Ast ast.Ast) bool {
		switch node := Ast.(type) {
		case *ast.Nonlocal:
			for _, name := range node.Names {
				// CPython rejects a nonlocal declaration that would bind a
				// PEP 695 type parameter.
				for scope := st.Parent; scope != nil; scope = scope.Parent {
					sym, ok := scope.Symbols[string(name)]
					if !ok {
						continue
					}
					if sym.Flags&DefTypeParam != 0 {
						st.panicSyntaxErrorLinenof(node.GetLineno(), node.GetColOffset()+1, "nonlocal binding not allowed for type parameter '%s'", name)
					}
					if sym.Flags&DefBound != 0 {
						break
					}
				}
				cur, ok := st.Symbols[string(name)]
				if ok {
					if (cur.Flags & DefLocal) != 0 {
						st.panicSyntaxErrorf(node, "name '%s' is assigned to before nonlocal declaration", name)
					}
					if (cur.Flags & DefUse) != 0 {
						st.panicSyntaxErrorf(node, "name '%s' is used prior to nonlocal declaration", name)
					}
				}
				st.AddDef(node, name, DefNonlocal)
			}
		case *ast.Global:
			for _, name := range node.Names {
				cur, ok := st.Symbols[string(name)]
				if ok {
					if (cur.Flags & DefLocal) != 0 {
						st.panicSyntaxErrorf(node, "name '%s' is assigned to before global declaration", name)

					}
					if (cur.Flags & DefUse) != 0 {
						st.panicSyntaxErrorf(node, "name '%s' is used prior to global declaration", name)
					}
				}
				st.AddDef(node, name, DefGlobal)
			}
		case *ast.Name:
			if node.Ctx == ast.Load {
				st.AddDef(node, node.Id, DefUse)
			} else {
				st.AddDef(node, node.Id, DefLocal)
			}
			// Special-case super: it counts as a use of __class__
			if node.Ctx == ast.Load && st.Type == FunctionBlock && node.Id == "super" {
				st.AddDef(node, ast.Identifier("__class__"), DefUse)
			}
		case *ast.NamedExpr:
			// Handle the assignment expression itself so the binding goes to
			// the enclosing scope when this is inside a comprehension, and
			// so the comprehension rules below can be enforced.
			st.parseNamedExpr(node)
			return false
		case *ast.FunctionDef:
			// Add the function name to the SymTable
			st.AddDef(node, node.Name, DefLocal)
			name := string(node.Name)

			if len(node.TypeParams) > 0 {
				// PEP 695 generic function: decorators and default values
				// evaluate in the enclosing scope; the type parameters and
				// the annotation scope live in the type parameter scope.
				for _, expr := range node.DecoratorList {
					st.Parse(expr)
				}
				st.parseArgumentDefaults(node.Args)
				tp := st.parseTypeParamList(node, name, node.TypeParams)
				ann := newAnnotationScope(node, tp, argumentAnnotationsPresent(node.Args, node.Returns))
				ann.parseArgumentAnnotations(node.Args)
				ann.Parse(node.Returns)
				tp.setAnnotateScope(node, ann)
				tp.AddDef(node, ".defaults", DefParam)
				if hasNonNilKwDefault(node.Args) {
					tp.AddDef(node, ".kwdefaults", DefParam)
				}
				stNew := newSymTableBlock(node, FunctionBlock, name, tp)
				clearClassDictInheritance(stNew)
				stNew.addArgumentsToSymbolTable(node.Args)
				for _, stmt := range node.Body {
					stNew.Parse(stmt)
				}
				return false
			}

			// Defaults and decorators are evaluated in the enclosing scope;
			// annotations live in the synthesized __annotate__ scope (PEP 649).
			st.parseArgumentDefaults(node.Args)
			for _, expr := range node.DecoratorList {
				st.Parse(expr)
			}
			ann := newAnnotationScope(node, st, argumentAnnotationsPresent(node.Args, node.Returns))
			ann.parseArgumentAnnotations(node.Args)
			ann.Parse(node.Returns)
			st.setAnnotateScope(node, ann)

			// Make a new symtable
			stNew := newSymTableBlock(node, FunctionBlock, name, st)

			// Add the arguments to the new symbol table
			stNew.addArgumentsToSymbolTable(node.Args)

			// Walk the Body in the new symtable
			for _, stmt := range node.Body {
				stNew.Parse(stmt)
			}

			// return false to stop the parse
			return false
		case *ast.AsyncFunctionDef:
			// An `async def` is a coroutine function unless its body yields,
			// in which case it is an async generator (PEP 525). The decorators,
			// defaults and annotations are evaluated in the enclosing scope,
			// like a plain function definition.
			st.AddDef(node, node.Name, DefLocal)
			name := string(node.Name)
			if len(node.TypeParams) > 0 {
				for _, expr := range node.DecoratorList {
					st.Parse(expr)
				}
				st.parseArgumentDefaults(node.Args)
				tp := st.parseTypeParamList(node, name, node.TypeParams)
				ann := newAnnotationScope(node, tp, argumentAnnotationsPresent(node.Args, node.Returns))
				ann.parseArgumentAnnotations(node.Args)
				ann.Parse(node.Returns)
				tp.setAnnotateScope(node, ann)
				tp.AddDef(node, ".defaults", DefParam)
				if hasNonNilKwDefault(node.Args) {
					tp.AddDef(node, ".kwdefaults", DefParam)
				}
				stNew := newSymTableBlock(node, FunctionBlock, name, tp)
				clearClassDictInheritance(stNew)
				stNew.Coroutine = true
				stNew.addArgumentsToSymbolTable(node.Args)
				for _, stmt := range node.Body {
					stNew.Parse(stmt)
				}
				if stNew.Generator && stNew.returnValueNode != nil {
					stNew.panicSyntaxErrorf(stNew.returnValueNode, "'return' with value in async generator")
				}
				return false
			}
			st.parseArgumentDefaults(node.Args)
			for _, expr := range node.DecoratorList {
				st.Parse(expr)
			}
			ann := newAnnotationScope(node, st, argumentAnnotationsPresent(node.Args, node.Returns))
			ann.parseArgumentAnnotations(node.Args)
			ann.Parse(node.Returns)
			st.setAnnotateScope(node, ann)
			stNew := newSymTableBlock(node, FunctionBlock, name, st)
			stNew.Coroutine = true
			stNew.addArgumentsToSymbolTable(node.Args)
			for _, stmt := range node.Body {
				stNew.Parse(stmt)
			}
			if stNew.Generator && stNew.returnValueNode != nil {
				stNew.panicSyntaxErrorf(stNew.returnValueNode, "'return' with value in async generator")
			}
			return false
		case *ast.ClassDef:
			st.AddDef(node, node.Name, DefLocal)
			name := string(node.Name)
			if len(node.TypeParams) > 0 {
				for _, expr := range node.DecoratorList {
					st.Parse(expr)
				}
				tp := st.parseTypeParamList(node, name, node.TypeParams)
				tp.AddDef(node, ".type_params", DefLocal)
				for _, expr := range node.Bases {
					tp.Parse(expr)
				}
				for _, keyword := range node.Keywords {
					tp.Parse(keyword)
				}
				stNew := newSymTableBlock(node, ClassBlock, name, tp)
				stNew.Private = name
				stNew.ConditionalAnnotations = stmtsHaveConditionalAnnotation(node.Body)
				if stNew.ConditionalAnnotations {
					stNew.AddDef(node, "__conditional_annotations__", DefUse)
				}
				stNew.AddDef(node, "__type_params__", DefLocal)
				stNew.AddDef(node, "__parameters__", DefLocal)
				stNew.AddDef(node, ".type_params", DefUse)
				for _, stmt := range node.Body {
					stNew.Parse(stmt)
				}
				return false
			}
			// Parse in the original symtable
			for _, expr := range node.Bases {
				st.Parse(expr)
			}
			for _, keyword := range node.Keywords {
				st.Parse(keyword)
			}
			for _, expr := range node.DecoratorList {
				st.Parse(expr)
			}
			// Make a new symtable
			stNew := newSymTableBlock(node, ClassBlock, name, st)
			stNew.Private = name // set name of class
			stNew.ConditionalAnnotations = stmtsHaveConditionalAnnotation(node.Body)
			if stNew.ConditionalAnnotations {
				stNew.AddDef(node, "__conditional_annotations__", DefUse)
			}
			// Parse body in new symtable
			for _, stmt := range node.Body {
				stNew.Parse(stmt)
			}
			// return false to stop the parse
			return false
		case *ast.TypeAlias:
			// The alias name binds in the enclosing scope; the value
			// expression is parsed in its own lazy annotation scope.
			name := string(node.Name.Id)
			st.AddDef(node, node.Name.Id, DefLocal)
			if len(node.TypeParams) > 0 {
				tp := st.parseTypeParamList(node, name, node.TypeParams)
				aliasScope := newClassDictScope(node, TypeAliasBlock, name, tp)
				aliasScope.Parse(node.Value)
			} else {
				aliasScope := newClassDictScope(node, TypeAliasBlock, name, st)
				aliasScope.Parse(node.Value)
			}
			return false
		case *ast.Lambda:
			// Parse in the original symtable
			if node.Args != nil {
				st.Parse(node.Args)
			}

			// Make a new symtable
			stNew := newSymTableBlock(Ast, FunctionBlock, "lambda", st)

			// Add the arguments to the new symbol table
			stNew.addArgumentsToSymbolTable(node.Args)

			// Walk the Body in the new symtable
			stNew.Parse(node.Body)

			// return false to stop the parse
			return false
		case *ast.ListComp:
			st.parseComprehension(Ast, "listcomp", node.Generators, node.Elt, nil)
			return false
		case *ast.SetComp:
			st.parseComprehension(Ast, "setcomp", node.Generators, node.Elt, nil)
			return false
		case *ast.DictComp:
			st.parseComprehension(Ast, "dictcomp", node.Generators, node.Key, node.Value)
			return false
		case *ast.GeneratorExp:
			st.parseComprehension(Ast, "genexpr", node.Generators, node.Elt, nil)
			return false
		case *ast.ExceptHandler:
			if node.Name != "" {
				st.AddDef(node, node.Name, DefLocal)
			}
		case *ast.MatchAs:
			// Pattern captures bind in the enclosing scope; a match
			// statement creates no new scope.
			if node.Name != "" {
				st.AddDef(node, node.Name, DefLocal)
			}
		case *ast.MatchStar:
			if node.Name != "" {
				st.AddDef(node, node.Name, DefLocal)
			}
		case *ast.MatchMapping:
			if node.Rest != "" {
				st.AddDef(node, node.Rest, DefLocal)
			}
		// SMOKE-FIX: probe sx2.py reported "SyntaxError: import * only
		// allowed at module level" with no end_lineno for
		// "def f():\n    lazy from os import *\n" (expected "lazy from ...
		// import not allowed inside functions"); fixed by handling ImportFrom
		// aliases here and letting the compiler validate lazy placements
		// before the lazy star error.
		//
		// Handle the aliases here so a PEP 810 lazy star import is not
		// rejected by the plain import * module-level rule: CPython
		// lets the compiler validate lazy placements first, reporting
		// "lazy from ... import not allowed inside functions" and
		// friends, and only then "lazy from ... import * is not
		// allowed".
		case *ast.ImportFrom:
			for _, alias := range node.Names {
				name := alias.Name
				if alias.AsName != "" {
					name = alias.AsName
				}
				if name != "*" {
					st.AddDef(alias, name, DefImport)
					continue
				}
				if node.IsLazy == 0 && st.Type != ModuleBlock {
					st.panicSyntaxErrorf(alias, "import * only allowed at module level")
				}
				st.Unoptimized |= optImportStar
			}
			return false
		case *ast.Alias:
			// Compute store_name, the name actually bound by the import
			// operation.  It is different than node.name when node.name is a
			// dotted package name (e.g. spam.eggs)
			name := node.Name
			if node.AsName != "" {
				name = node.AsName
			}
			dot := strings.LastIndex(string(name), ".")
			store_name := name
			if dot >= 0 {
				store_name = name[:dot]
			}
			if name != "*" {
				st.AddDef(node, store_name, DefImport)
			} else {
				if st.Type != ModuleBlock {
					st.panicSyntaxErrorf(node, "import * only allowed at module level")
				}
				st.Unoptimized |= optImportStar
			}
		case *ast.Return:
			if node.Value != nil {
				st.ReturnsValue = true
				if st.returnValueNode == nil {
					st.returnValueNode = node
				}
			}
		case *ast.Await:
			// `await` is only valid in a coroutine scope. CPython 3.15's
			// symtable raises "'await' outside function" outside any function
			// and "'await' outside async function" inside a synchronous one.
			if st.Type != FunctionBlock {
				st.panicSyntaxErrorf(node, "'await' outside function")
			}
			if !st.Coroutine {
				st.panicSyntaxErrorf(node, "'await' outside async function")
			}
		case *ast.AsyncFor:
			if !st.Coroutine {
				st.panicSyntaxErrorf(node, "'async for' outside async function")
			}
		case *ast.AsyncWith:
			if !st.Coroutine {
				st.panicSyntaxErrorf(node, "'async with' outside async function")
			}
		case *ast.AnnAssign:
			// A simple module- or class-level annotation is stored in the
			// block's synthesized __annotate__ scope (PEP 649), not in the
			// declaring scope. The target still binds in the declaring block
			// and the value expression is walked there. Function-local and
			// non-simple annotations are neither stored nor evaluated, so
			// their annotation expression is not walked in any scope.
			if node.Simple == 1 && (st.Type == ModuleBlock || st.Type == ClassBlock) {
				st.Parse(node.Target)
				if node.Value != nil {
					st.Parse(node.Value)
				}
				st.HasAnnotations = true
				if st.Type == ModuleBlock {
					// Every module annotation is indexed in the runtime
					// __conditional_annotations__ set so a partially executed
					// module reports only the annotations it reached (PEP 749).
					st.AddDef(node, "__conditional_annotations__", DefUse)
				}
				ann := st.ensureOwnAnnotate(node)
				ann.Parse(node.Annotation)
				return false
			}
			st.Parse(node.Target)
			if node.Value != nil {
				st.Parse(node.Value)
			}
			return false
		case *ast.Yield:
			st.Generator = true
		case *ast.YieldFrom:
			if st.Coroutine {
				st.panicSyntaxErrorf(node, "'yield from' inside async function")
			}
			st.Generator = true
		}
		return true
	})
}

// collectTargetNames adds every Name bound by a comprehension target
// expression to names.
func collectTargetNames(expr ast.Expr, names map[string]bool) {
	switch node := expr.(type) {
	case *ast.Name:
		names[string(node.Id)] = true
	case *ast.Tuple:
		for _, elt := range node.Elts {
			collectTargetNames(elt, names)
		}
	case *ast.List:
		for _, elt := range node.Elts {
			collectTargetNames(elt, names)
		}
	case *ast.Starred:
		collectTargetNames(node.Value, names)
	}
}

// parseNamedExpr records a PEP 572 assignment expression in the symbol table.
//
// Outside a comprehension the target binds the current scope, which is what
// walking the Store-context *Name target would do. Inside a comprehension the
// target binds the nearest enclosing non-comprehension scope instead (PEP 572,
// CPython 3.15's symtable_extend_namedexpr_scope): the comprehension scope
// records only a use so the analyzer makes the name free in the comprehension
// (or global when the enclosing scope is the module). A NamedExpr inside a
// comprehension iterable expression, one that rebinds any enclosing
// comprehension's iteration variable, and one in a comprehension in a class
// body are the three CPython 3.15 SyntaxErrors reproduced here.
func (st *SymTable) parseNamedExpr(node *ast.NamedExpr) {
	target, ok := node.Target.(*ast.Name)
	if !ok {
		st.panicSyntaxErrorf(node, "cannot use assignment expressions with %T", node.Target)
		return
	}
	name := string(target.Id)
	if st.iterExprDepth > 0 {
		st.panicSyntaxErrorf(node, "assignment expression cannot be used in a comprehension iterable expression")
	}
	if st.comprehension {
		for scope := st; scope != nil; scope = scope.Parent {
			if scope.comprehension {
				if scope.compIterVars[name] {
					st.panicSyntaxErrorf(node, "assignment expression cannot rebind comprehension iteration variable '%s'", name)
				}
				continue
			}
			if scope.Type == ClassBlock {
				st.panicSyntaxErrorf(node, "assignment expression within a comprehension cannot be used in a class body")
			}
			scope.AddDef(node, target.Id, DefLocal)
			st.AddDef(node, target.Id, DefUse)
			if node.Value != nil {
				st.Parse(node.Value)
			}
			return
		}
	}
	st.AddDef(node, target.Id, DefLocal)
	if node.Value != nil {
		st.Parse(node.Value)
	}
}

func (st *SymTable) parseComprehension(Ast ast.Ast, scopeName string, generators []ast.Comprehension, elt ast.Expr, value ast.Expr) {
	_, isGenerator := Ast.(*ast.GeneratorExp)
	isAsyncComp := false
	for _, compression := range generators {
		if compression.IsAsync != 0 {
			isAsyncComp = true
			break
		}
	}
	if !isGenerator {
		if isAsyncComp && !st.Coroutine {
			st.panicSyntaxErrorf(Ast, "asynchronous comprehension outside of an asynchronous function")
		}
		st.parseInlinedComprehension(Ast, scopeName, generators, elt, value)
		return
	}
	outermost := generators[0]
	// Outermost iterator is evaluated in current scope. A NamedExpr in any
	// comprehension iterable is a SyntaxError, including the outermost one.
	st.iterExprDepth++
	st.Parse(outermost.Iter)
	st.iterExprDepth--
	// Create comprehension scope for the rest
	stNew := newSymTableBlock(Ast, FunctionBlock, scopeName, st)
	stNew.comprehension = true
	stNew.compIterVars = make(map[string]bool)
	for _, comprehension := range generators {
		collectTargetNames(comprehension.Target, stNew.compIterVars)
	}
	stNew.Generator = isGenerator
	// An asynchronous generator expression is an async generator: its code
	// object is CO_ASYNC_GENERATOR and its body may await. A synchronous
	// generator expression inside an async function is still a plain
	// generator and its body is not a coroutine scope.
	stNew.Coroutine = isAsyncComp
	// Outermost iter is received as an argument
	id := ast.Identifier(fmt.Sprintf(".%d", 0))
	stNew.AddDef(Ast, id, DefParam)
	stNew.Parse(outermost.Target)
	for _, expr := range outermost.Ifs {
		stNew.Parse(expr)
	}
	for _, comprehension := range generators[1:] {
		stNew.Parse(comprehension.Target)
		stNew.iterExprDepth++
		stNew.Parse(comprehension.Iter)
		stNew.iterExprDepth--
		for _, expr := range comprehension.Ifs {
			stNew.Parse(expr)
		}
	}
	if value != nil {
		stNew.Parse(value)
	}
	stNew.Parse(elt)
}

// parseInlinedComprehension builds the lexical symbol-table scope of a list,
// set or dict comprehension that is compiled inline in its enclosing code
// object (PEP 709, phase 23; CPython 3.15's symtable_handle_comprehension with
// an inlined comprehension). The outermost iterable is parsed in the enclosing
// scope. The rest is parsed in a detached FunctionBlock child whose symbols are
// then merged into the enclosing scope: the iteration variables become locals
// of the enclosing scope (CPython 3.15's symtable reports them as locals of
// the enclosing function or module and reports no child entry for the
// comprehension), and the uses of enclosing names are recorded in the
// enclosing scope so analysis resolves them as locals, cells or globals
// without forcing them into cells. Children created inside the comprehension
// (lambdas, generator expressions) are re-parented to the enclosing scope so
// they see the merged names. The child stays reachable through LookupChild for
// the compiler, which resolves its own symbol scopes with
// ResolveInlinedComprehension after the enclosing scope is analyzed.
func (st *SymTable) parseInlinedComprehension(Ast ast.Ast, scopeName string, generators []ast.Comprehension, elt ast.Expr, value ast.Expr) {
	outermost := generators[0]
	// Outermost iterator is evaluated in the enclosing scope, and a NamedExpr
	// in any comprehension iterable is a SyntaxError (PEP 572).
	st.iterExprDepth++
	st.Parse(outermost.Iter)
	st.iterExprDepth--
	// Build a detached lexical comprehension scope. It is deliberately not
	// appended to st.Children: analysis treats the merged symbols as part of
	// the enclosing block, which is the PEP 709 rule.
	comp := newSymTable(FunctionBlock, scopeName, st)
	comp.comprehension = true
	comp.inlinedComprehension = true
	comp.Coroutine = st.Coroutine
	comp.compIterVars = make(map[string]bool)
	for _, comprehension := range generators {
		collectTargetNames(comprehension.Target, comp.compIterVars)
	}
	st.LookupChild[Ast] = comp
	comp.Parse(outermost.Target)
	for _, expr := range outermost.Ifs {
		comp.Parse(expr)
	}
	for _, comprehension := range generators[1:] {
		comp.Parse(comprehension.Target)
		comp.iterExprDepth++
		comp.Parse(comprehension.Iter)
		comp.iterExprDepth--
		for _, expr := range comprehension.Ifs {
			comp.Parse(expr)
		}
	}
	if value != nil {
		comp.Parse(value)
	}
	comp.Parse(elt)
	st.mergeInlinedComprehension(comp)
}

// mergeInlinedComprehension folds the raw symbols of an inlined comprehension
// scope into st and re-parents the comprehension's child scopes to st. The
// iteration variables and any names used inside the comprehension therefore
// participate in st's local/global/cell analysis exactly as if they appeared in
// the enclosing block, matching CPython 3.15's finalize_inlined_comprehension.
func (st *SymTable) mergeInlinedComprehension(comp *SymTable) {
	for name, sym := range comp.Symbols {
		if existing, ok := st.Symbols[name]; ok {
			existing.Flags |= sym.Flags
			st.Symbols[name] = existing
			continue
		}
		st.Symbols[name] = sym
	}
	for _, child := range comp.Children {
		child.Parent = st
		st.Children = append(st.Children, child)
	}
	comp.Children = nil
}

// ResolveInlinedComprehension assigns a Scope to every symbol of an inlined
// comprehension's detached lexical scope using the analyzed scopes of the
// enclosing scope. The comprehension is compiled into the enclosing code
// object, so a name it binds (an iteration variable or other local) is a fast
// local of that code object; a name it only uses takes the scope it has in the
// enclosing scope, except that class-block locals are not visible inside a
// comprehension (they resolve as globals, as CPython 3.15 does). parent must be
// the already-analyzed enclosing scope (or an already-resolved enclosing
// inlined comprehension).
func (st *SymTable) ResolveInlinedComprehension(parent *SymTable) {
	if !st.inlinedComprehension {
		return
	}
	for name, sym := range st.Symbols {
		flags := sym.Flags
		parentScope := ScopeInvalid
		if parent != nil {
			parentScope = parent.GetScope(name)
		}
		var scope Scope
		switch {
		case flags&DefGlobal != 0:
			scope = ScopeGlobalExplicit
		case flags&DefNonlocal != 0:
			scope = ScopeFree
		case flags&DefBound != 0:
			// Bound in the comprehension. The name is stored in a fast local
			// of the enclosing code object (a hidden fast local at module or
			// class scope, see the compiler). If the enclosing scope also
			// needed it as a cell for a real closure, keep the cell scope so
			// stores go through the cell.
			//
			// FIXME phase 23 (out of scope: closures over comprehension
			// variables): a cell iteration variable is not restored to its
			// previous enclosing value on exit because gpython has no
			// MAKE_CELL/COPY_FREE_VARS and the cell lives only in
			// CellAndFreeVars while LOAD_FAST_AND_CLEAR saves the Varname
			// slot. Measured failure:
			//   def f():
			//       x = 99
			//       r = [(lambda: x)() for x in [1, 2]]
			//       return r, x
			// gpython returns ([1, 2], 2) where CPython 3.15.2 returns
			// ([1, 2], 99). Immediate and stored closure reads (the
			// comprehension value itself) match CPython; only the restore of
			// a pre-existing cell differs.
			if parent != nil && parent.Type == FunctionBlock && parentScope == ScopeCell {
				scope = ScopeCell
			} else {
				scope = ScopeLocal
			}
		default:
			if parent == nil {
				scope = ScopeGlobalImplicit
				break
			}
			switch parent.Type {
			case FunctionBlock:
				switch parentScope {
				case ScopeLocal:
					scope = ScopeLocal
				case ScopeCell:
					scope = ScopeCell
				case ScopeFree:
					scope = ScopeFree
				case ScopeGlobalExplicit:
					scope = ScopeGlobalExplicit
				default:
					scope = ScopeGlobalImplicit
				}
			case ClassBlock:
				// A class body's own bindings are not visible in a
				// comprehension nested in it; closures from an outer function
				// remain free variables.
				switch parentScope {
				case ScopeFree, ScopeCell:
					scope = parentScope
				case ScopeGlobalExplicit:
					scope = ScopeGlobalExplicit
				default:
					scope = ScopeGlobalImplicit
				}
			default:
				// Module scope: module bindings are globals.
				if parentScope == ScopeGlobalExplicit {
					scope = ScopeGlobalExplicit
				} else {
					scope = ScopeGlobalImplicit
				}
			}
		}
		sym.Scope = scope
		st.Symbols[name] = sym
	}
}

// Add a symbol into the symble table
func (st *SymTable) AddDef(node ast.Ast, name ast.Identifier, flags DefUseFlags) {
	// FIXME mangled := _Py_Mangle(st.Private, name)
	mangled := string(name)

	// Add or update the symbol in the Symbols
	if sym, ok := st.Symbols[mangled]; ok {
		if (flags&DefParam) != 0 && (sym.Flags&DefParam) != 0 {
			// Is it better to use 'mangled' or 'name' here?
			st.panicSyntaxErrorf(node, "duplicate argument '%s' in function definition", name)
			// FIXME
			// PyErr_SyntaxLocationObject(st.st_filename,
			// 	st.st_cur.ste_lineno,
			// 	st.st_cur.ste_col_offset)
		}
		sym.Flags |= flags
		st.Symbols[mangled] = sym
	} else {
		st.Symbols[mangled] = Symbol{
			Scope:     0, // FIXME
			Flags:     flags,
			Lineno:    node.GetLineno(),
			ColOffset: node.GetColOffset(),
		}
	}

	if (flags & DefParam) != 0 {
		st.Varnames = append(st.Varnames, mangled)
	} else if (flags & DefGlobal) != 0 {
		// If it is a global definition then add it in the global Symbols
		//
		// XXX need to update DefGlobal for other flags too;
		// perhaps only DefFreeClass
		if sym, ok := st.Global.Symbols[mangled]; ok {
			sym.Flags |= flags
			st.Global.Symbols[mangled] = sym
		} else {
			st.Global.Symbols[mangled] = Symbol{
				Scope:     0, // FIXME
				Flags:     flags,
				Lineno:    node.GetLineno(),
				ColOffset: node.GetColOffset(),
			}
		}
	}
}

// StringSet for storing strings
type StringSet map[string]struct{}

// Add adds elem to the set, returning the set
//
// If the element already exists then it has no effect
func (s StringSet) Add(elem string) {
	s[elem] = struct{}{}
}

// Update adds all the elements from the other set to this set.
func (s StringSet) Update(other StringSet) {
	for elem := range other {
		s[elem] = struct{}{}
	}
}

// Copy makes a shallow copy of s
func (s StringSet) Copy() StringSet {
	copy := make(StringSet, len(s))
	copy.Update(s)
	return copy
}

// Discard ensures k is not in the set returning true if it was found
func (s StringSet) Discard(k string) bool {
	if _, ok := s[k]; !ok {
		return false
	}
	delete(s, k)
	return true
}

// Contains returns true if k is in s
func (s StringSet) Contains(k string) bool {
	_, ok := s[k]
	return ok
}

/* Analyze raw symbol information to determine scope of each name.

   The next several functions are helpers for symtable_analyze(),
   which determines whether a name is local, global, or free.  In addition,
   it determines which local variables are cell variables; they provide
   bindings that are used for free variables in enclosed blocks.

   There are also two kinds of global variables, implicit and explicit.  An
   explicit global is declared with the global statement.  An implicit
   global is a free variable for which the compiler has found no binding
   in an enclosing function scope.  The implicit global is either a global
   or a builtin.  Python's module and class blocks use the xxx_NAME opcodes
   to handle these names to implement slightly odd semantics.  In such a
   block, the name is treated as global until it is assigned to; then it
   is treated as a local.

   The symbol table requires two passes to determine the scope of each name.
   The first pass collects raw facts from the AST via the symtable_visit_*
   functions: the name is a parameter here, the name is used but not defined
   here, etc.  The second pass analyzes these facts during a pass over the
   PySTEntryObjects created during pass 1.

   When a function is entered during the second pass, the parent passes
   the set of all name bindings visible to its children.  These bindings
   are used to determine if non-local variables are free or implicit globals.
   Names which are explicitly declared nonlocal must exist in this set of
   visible names - if they do not, a syntax error is raised. After doing
   the local analysis, it analyzes each of its child blocks using an
   updated set of name bindings.

   The children update the free variable set.  If a local variable is added to
   the free variable set by the child, the variable is marked as a cell.  The
   function object being defined must provide runtime storage for the variable
   that may outlive the function's frame.  Cell variables are removed from the
   free set before the analyze function returns to its parent.

   During analysis, the names are:
      symbols: dict mapping from symbol names to flag values (including offset scope values)
      scopes: dict mapping from symbol names to scope values (no offset)
      local: set of all symbol names local to the current scope
      bound: set of all symbol names local to a containing function scope
      free: set of all symbol names referenced but not bound in child scopes
      global: set of all symbol names explicitly declared as global
*/

/*
Decide on scope of name, given flags.

	The namespace dictionaries may be modified to record information
	about the new name.  For example, a new global will add an entry to
	global.  A name that was global can be changed to local.
*/
func (st *SymTable) AnalyzeName(scopes Scopes, name string, symbol Symbol, bound, local, free, global StringSet) {
	flags := symbol.Flags
	if (flags & DefGlobal) != 0 {
		if (flags & DefParam) != 0 {
			st.panicSyntaxErrorLinenof(symbol.Lineno, symbol.ColOffset, "name '%s' is parameter and global", name)
		}
		if (flags & DefNonlocal) != 0 {
			st.panicSyntaxErrorLinenof(symbol.Lineno, symbol.ColOffset, "name '%s' is nonlocal and global", name)
		}
		scopes[name] = ScopeGlobalExplicit
		global.Add(name)
		if bound != nil {
			bound.Discard(name)
		}
		return
	}
	if (flags & DefNonlocal) != 0 {
		if (flags & DefParam) != 0 {
			st.panicSyntaxErrorLinenof(symbol.Lineno, symbol.ColOffset, "name '%s' is parameter and nonlocal", name)
		}
		if bound == nil {
			st.panicSyntaxErrorLinenof(symbol.Lineno, symbol.ColOffset, "nonlocal declaration not allowed at module level")
		}
		if !bound.Contains(name) {
			st.panicSyntaxErrorLinenof(symbol.Lineno, symbol.ColOffset, "no binding for nonlocal '%s' found", name)
		}
		scopes[name] = ScopeFree
		st.Free = true
		free.Add(name)
		return
	}
	if (flags & DefBound) != 0 {
		scopes[name] = ScopeLocal
		local.Add(name)
		global.Discard(name)
		return
	}
	/* If an enclosing block has a binding for this name, it
	   is a free variable rather than a global variable.
	   Note that having a non-NULL bound implies that the block
	   is nested.
	*/
	if bound != nil && bound.Contains(name) {
		scopes[name] = ScopeFree
		st.Free = true
		free.Add(name)
		return
	}
	/* If a parent has a global statement, then call it global
	   explicit?  It could also be global implicit.
	*/
	if global != nil && global.Contains(name) {
		scopes[name] = ScopeGlobalImplicit
		return
	}
	if st.Nested {
		st.Free = true
	}
	scopes[name] = ScopeGlobalImplicit
}

/*
If a name is defined in free and also in locals, then this block

	provides the binding for the free variable.  The name should be
	marked CELL in this block and removed from the free list.

	Note that the current block's free variables are included in free.
	That's safe because no name can be free and local in the same scope.
*/
func AnalyzeCells(scopes Scopes, free StringSet) {
	for name, scope := range scopes {
		if scope != ScopeLocal {
			continue
		}
		if !free.Contains(name) {
			continue
		}
		/* Replace LOCAL with CELL for this name, and remove
		   from free. It is safe to replace the value of name
		   in the dict, because it will not cause a resize.
		*/
		scopes[name] = ScopeCell
		free.Discard(name)
	}
}

func (st *SymTable) DropClassFree(free StringSet) {
	res := free.Discard("__class__")
	if res {
		st.NeedsClassClosure = true
	}
}

/* Enter the final scope information into the st.Symbols dict.
 *
 * All arguments are dicts.  Modifies symbols, others are read-only.
 */
func (symbols Symbols) Update(scopes Scopes, bound, free StringSet, classflag bool) {
	/* Update scope information for all symbols in this scope */
	for name, symbol := range symbols {
		symbol.Scope = scopes[name]
		symbols[name] = symbol
	}

	/* Record not yet resolved free variables from children (if any) */
	for name := range free {
		// FIXME haven't managed to find a test case for this code
		// suspect a problem!

		/* Handle symbol that already exists in this scope */
		if symbol, ok := symbols[name]; ok {
			/* Handle a free variable in a method of
			   the class that has the same name as a local
			   or global in the class scope.
			*/
			if classflag && (symbol.Flags&(DefBound|DefGlobal)) != 0 {
				symbol.Flags |= DefFreeClass
				symbols[name] = symbol
			}
			/* It's a cell, or already free in this scope */
			continue
		}
		/* Handle global symbol */
		if !bound.Contains(name) {
			continue /* it's a global */
		}
		/* Propagate new free symbol up the lexical stack */
		symbols[name] = Symbol{
			Scope: ScopeFree,
			// FIXME Lineno: node.GetLineno(),
			// FIXME ColOffset: node.GetColOffset(),
		}
	}
}

/*
Make final symbol table decisions for block of ste.

	Arguments:
	st -- current symtable entry (input/output)
	bound -- set of variables bound in enclosing scopes (input).  bound
	    is nil for module blocks.
	free -- set of free variables in enclosed scopes (output)
	globals -- set of declared global variables in enclosing scopes (input)

	The implementation uses two mutually recursive functions,
	analyze_block() and analyze_child_block().  analyze_block() is
	responsible for analyzing the individual names defined in a block.
	analyze_child_block() prepares temporary namespace dictionaries
	used to evaluated nested blocks.

	The two functions exist because a child block should see the name
	bindings of its enclosing blocks, but those bindings should not
	propagate back to a parent block.
*/
func (st *SymTable) AnalyzeBlock(bound, free, global StringSet) {
	local := make(StringSet) // collect new names bound in block
	scopes := make(Scopes)   // collect scopes defined for each name

	/* Allocate new global and bound variable dictionaries.  These
	   dictionaries hold the names visible in nested blocks.  For
	   ClassBlocks, the bound and global names are initialized
	   before analyzing names, because class bindings aren't
	   visible in methods.  For other blocks, they are initialized
	   after names are analyzed.
	*/

	/* TODO(jhylton): Package these dicts in a struct so that we
	   can write reasonable helper functions?
	*/
	newglobal := make(StringSet)
	newfree := make(StringSet)
	newbound := make(StringSet)

	/* Class namespace has no effect on names visible in
	   nested functions, so populate the global and bound
	   sets to be passed to child blocks before analyzing
	   this one.
	*/
	if st.Type == ClassBlock {
		/* Pass down known globals */
		newglobal.Update(global)
		/* Pass down previously bound symbols */
		newbound.Update(bound)
	}

	for name, v := range st.Symbols {
		st.AnalyzeName(scopes, name, v, bound, local, free, global)
	}

	/* Populate global and bound sets to be passed to children. */
	if st.Type != ClassBlock {
		/* Add function locals to bound set */
		if st.Type == FunctionBlock || isAnnotationBlock(st.Type) {
			newbound.Update(local)
		}
		/* Pass down previously bound symbols */
		newbound.Update(bound)
		/* Pass down known globals */
		newglobal.Update(global)
	} else {
		/* Special-case __class__ */
		newbound.Add("__class__")
		/* PEP 695 annotation scopes inside a class see its namespace through
		   an implicit __classdict__ cell. */
		if st.NeedsClassDict {
			newbound.Add("__classdict__")
		}
	}

	/* Recursively call analyze_child_block() on each child block.

	   newbound, newglobal now contain the names visible in
	   nested blocks.  The free variables in the children will
	   be collected in allfree.
	*/
	allfree := make(StringSet)
	for _, entry := range st.Children {
		entry.AnalyzeChildBlock(newbound, newfree, newglobal, allfree)
		/* Check if any children have free variables */
		if entry.Free || entry.ChildFree {
			st.ChildFree = true
		}
	}

	newfree.Update(allfree)

	/* Check if any local variables must be converted to cell variables */
	if st.Type == FunctionBlock || isAnnotationBlock(st.Type) {
		AnalyzeCells(scopes, newfree)
	} else if st.Type == ClassBlock {
		st.DropClassFree(newfree)
	}
	/* Records the results of the analysis in the symbol table entry */
	st.Symbols.Update(scopes, bound, newfree, st.Type == ClassBlock)

	free.Update(newfree)
}

func (st *SymTable) AnalyzeChildBlock(bound, free, global, child_free StringSet) {
	/* Copy the bound and global dictionaries.

	   These dictionary are used by all blocks enclosed by the
	   current block.  The analyze_block() call modifies these
	   dictionaries.
	*/
	temp_bound := bound.Copy()
	temp_free := free.Copy()
	temp_global := global.Copy()

	st.AnalyzeBlock(temp_bound, temp_free, temp_global)
	child_free.Update(temp_free)
}

// Analyze the SymTable
func (st *SymTable) Analyze() {
	free := make(StringSet)
	global := make(StringSet)
	st.AnalyzeBlock(nil, free, global)
}

// Return a sorted list of symbol names if the scope of a name matches
// either scopeType or flag is set
func (st *SymTable) Find(scopeType Scope, flag DefUseFlags) (out []string) {
	for name, v := range st.Symbols {
		if v.Scope == scopeType || (v.Flags&flag) != 0 {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}
