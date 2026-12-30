// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// compile python code
package compile

// FIXME name mangling
// FIXME kill ast.Identifier and turn into string?

import (
	"bytes"
	"fmt"
	"log"
	"sort"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/symtable"
	"github.com/go-python/gpython/internal/vm"
)

type loopType byte

// type of loop
const (
	loopLoop loopType = iota
	exceptLoop
	finallyTryLoop
	finallyEndLoop
	// exceptStarLoop marks the handler region of a PEP 654 TryStar; a
	// break, continue or return that would unwind past it is a SyntaxError.
	exceptStarLoop
	// SMOKE-FIX: probe sx2.py printed "ERR lazy import not allowed inside
	// try/except blocks 2 5 2 19" for
	// "with open('/dev/null') as f:\n    lazy import os\n" at module scope;
	// fixed by giving with and async with a withLoop marker that
	// inExceptionHandler ignores.
	//
	// withLoop marks the body of a with or async with statement. It unwinds
	// like finallyTryLoop for break and continue, but CPython's
	// _PyCompile_InExceptionHandler does not treat a with block as an
	// exception handler, so an import inside it keeps mode 0 and a lazy
	// import inside it is allowed at module scope.
	withLoop
)

// Loop - used to track loops, try/except and try/finally
type loop struct {
	Start *Label
	End   *Label
	Type  loopType
}

// Loopstack
type loopstack []loop

// Push a loop
func (ls *loopstack) Push(l loop) {
	*ls = append(*ls, l)
}

// Pop a loop
func (ls *loopstack) Pop() {
	*ls = (*ls)[:len(*ls)-1]
}

// Return current loop or nil for none
func (ls loopstack) Top() *loop {
	if len(ls) == 0 {
		return nil
	}
	return &ls[len(ls)-1]
}

type compilerScopeType uint8

const (
	compilerScopeModule compilerScopeType = iota
	compilerScopeClass
	compilerScopeFunction
	compilerScopeLambda
	compilerScopeComprehension
	// compilerScopeTypeParams is the scope of a generated PEP 695 type
	// parameter wrapper, type alias value thunk or type parameter bound/default
	// thunk. Qualnames under it are transparent (no <locals> segment is added),
	// matching CPython's annotation-scope naming.
	compilerScopeTypeParams
)

// State for the compiler
type compiler struct {
	Code        *pytypes.Code // code being built up
	Filename    string
	Lineno      int // current line number
	OpCodes     Instructions
	loops       loopstack
	SymTable    *symtable.SymTable
	scopeType   compilerScopeType
	qualname    string
	private     string
	parent      *compiler
	depth       int
	interactive bool
	// compVarMap maps a logical name in the current inlined comprehension to
	// its storage fast-local name when the enclosing code object is a module
	// or class (which has no Python-level fast locals for names). At function
	// scope the map is empty and names keep their own slots. Phase 23.
	compVarMap map[string]string
	// hiddenID numbers hidden fast locals generated for inlined
	// comprehensions (saved iteration values and module/class iteration
	// slots) so every hidden name in one code object is unique.
	hiddenID int
	// annotationEntries lists the PEP 649 annotations of the current module
	// or class block in source order, and annotationIndex maps each simple
	// AnnAssign node to its index in that list (for the runtime
	// __conditional_annotations__ set and the __annotate__ function).
	annotationEntries []annotationEntry
	annotationIndex   map[*ast.AnnAssign]int
	// source is the complete source text being compiled, shared with every
	// nested compiler so compile-time errors can report CPython's statement
	// end positions. It is empty for a compiler built directly by a test.
	source string
	// inTryElse is true while compiling a try statement's else clause. The
	// clause is not an exception handler for IMPORT_NAME mode selection (a
	// plain import there uses mode 0), but CPython's PEP 810 lazy import
	// validation still reports a lazy import there as "not allowed inside
	// try/except blocks".
	inTryElse bool
	// staticAttributes collects the attribute names assigned through a bare
	// Name "self" in this class body or any function nested in it, mirroring
	// CPython's u_static_attributes set. It is non-nil only for class scopes
	// and is emitted as the sorted __static_attributes__ class attribute at
	// the end of the class body.
	staticAttributes map[string]struct{}
}

// Set in py to avoid circular import
func init() {
	python.Compile = Compile
}

// Compile(src, srcDesc, compileMode, flags, dont_inherit) -> code object
//
// Compile the source string (a Python module, statement or expression)
// into a code object that can be executed.
//
// srcDesc is used for run-time error messages and is typically a file system pathname,
//
// See pytypes.CompileMode for compile mode options.
//
// The flags argument, if present, controls which future statements influence
// the compilation of the code.
//
// The dont_inherit argument, if non-zero, stops the compilation inheriting
// the effects of any future statements in effect in the code calling
// compile; if absent or zero these statements do influence the compilation,
// in addition to any features explicitly specified.
func Compile(src, srcDesc string, mode pytypes.CompileMode, futureFlags int, dont_inherit bool) (*pytypes.Code, error) {
	// Parse Ast
	Ast, err := parser.Parse(bytes.NewBufferString(src), srcDesc, mode)
	if err != nil {
		return nil, err
	}
	// Make symbol table
	SymTable, err := symtable.NewSymTable(Ast, srcDesc)
	if err != nil {
		return nil, err
	}
	c := newCompiler(nil, compilerScopeModule)
	c.Filename = srcDesc
	c.source = src
	err = c.compileAst(Ast, srcDesc, futureFlags, dont_inherit, SymTable)
	if err != nil {
		return nil, err
	}
	return c.Code, nil
}

// Make a new compiler object with empty code object
func newCompiler(parent *compiler, scopeType compilerScopeType) *compiler {
	code := &pytypes.Code{
		Firstlineno: 1,          // FIXME
		Name:        "<module>", // FIXME
	}
	c := &compiler{
		Code:        code,
		parent:      parent,
		scopeType:   scopeType,
		depth:       1,
		interactive: false,
	}
	if scopeType == compilerScopeClass {
		c.staticAttributes = make(map[string]struct{})
	}
	if parent != nil {
		c.depth = parent.depth + 1
		c.Filename = parent.Filename
		c.source = parent.source
	}
	return c
}

// astFirstlineno returns the co_firstlineno CPython gives the code object for
// Ast: the first decorator's line for a decorated function, async function or
// class, otherwise its own line, clamped to at least 1.
func astFirstlineno(Ast ast.Ast) int {
	line := Ast.GetLineno()
	switch node := Ast.(type) {
	case *ast.ClassDef:
		if len(node.DecoratorList) > 0 {
			line = node.DecoratorList[0].GetLineno()
		}
	case *ast.FunctionDef:
		if len(node.DecoratorList) > 0 {
			line = node.DecoratorList[0].GetLineno()
		}
	case *ast.AsyncFunctionDef:
		if len(node.DecoratorList) > 0 {
			line = node.DecoratorList[0].GetLineno()
		}
	}
	if line < 1 {
		line = 1
	}
	return line
}

// recordStaticAttribute implements CPython's
// _PyCompile_MaybeAddStaticAttributeToClass for gpython's AST. An Attribute
// node in Store context whose base is a Name with id "self" contributes its
// attribute name to the nearest enclosing class scope, walking past nested
// function scopes (CPython walks its compiler-unit stack the same way). This
// is why augmented assignments, whose Attribute carries AugLoad/AugStore, and
// assignments through another base such as obj.self are not collected.
func (c *compiler) recordStaticAttribute(node *ast.Attribute) {
	if node.Ctx != ast.Store {
		return
	}
	base, ok := node.Value.(*ast.Name)
	if !ok || base.Id != "self" {
		return
	}
	for p := c; p != nil; p = p.parent {
		if p.scopeType == compilerScopeClass {
			if p.staticAttributes != nil {
				p.staticAttributes[string(node.Attr)] = struct{}{}
			}
			return
		}
	}
}

// emitStaticAttributes stores the sorted __static_attributes__ tuple in the
// class namespace at the end of a class body, as CPython 3.15's codegen does
// after the body and the deferred __annotate_func__ store.
func (c *compiler) emitStaticAttributes() {
	names := make([]string, 0, len(c.staticAttributes))
	for name := range c.staticAttributes {
		names = append(names, name)
	}
	sort.Strings(names)
	items := make(pytypes.Tuple, len(names))
	for i, name := range names {
		items[i] = pytypes.String(name)
	}
	c.LoadConst(items)
	c.NameOp("__static_attributes__", ast.Store)
}

// Panics abount a syntax error on this ast node
func (c *compiler) panicSyntaxErrorf(Ast ast.Ast, format string, a ...interface{}) {
	err := pytypes.ExceptionNewf(pytypes.SyntaxError, format, a...)
	err = pytypes.MakeSyntaxError(err, c.Filename, Ast.GetLineno(), Ast.GetColOffset(), "")
	panic(err)
}

// panicSyntaxErrorLinenof reports a syntax error at an explicit line and
// 1-based offset, as CPython's symtable/compiler errors do for PEP 695 type
// parameters.
func (c *compiler) panicSyntaxErrorLinenof(lineno, offset int, format string, a ...interface{}) {
	err := pytypes.ExceptionNewf(pytypes.SyntaxError, format, a...)
	err = pytypes.MakeSyntaxError(err, c.Filename, lineno, offset, "")
	panic(err)
}

// isFunctionLikeBlock reports whether t is a block whose code object uses
// fast locals, cells and globals like a function. The PEP 695 annotation
// scopes compile to ordinary function code objects in gpython.
func isFunctionLikeBlock(t symtable.BlockType) bool {
	switch t {
	case symtable.FunctionBlock, symtable.AnnotationBlock,
		symtable.TypeAliasBlock, symtable.TypeParamsBlock,
		symtable.TypeVariableBlock:
		return true
	}
	return false
}

// qualnamePrefix returns the prefix for names defined in the current scope:
// an enclosing function contributes ".<locals>", a class or module uses its
// qualname directly. It gives PEP 695 wrapper scopes the transparent
// qualname CPython's annotation scopes have.
func (c *compiler) qualnamePrefix() string {
	if c.scopeType == compilerScopeFunction || c.scopeType == compilerScopeLambda {
		return c.qualname + ".<locals>"
	}
	return c.qualname
}

// aliasQualname returns the qualified name of a `type` statement declared in
// the current scope: X at module level, outer.<locals>.X inside a function,
// K.X inside a class.
func (c *compiler) aliasQualname(name string) string {
	prefix := c.qualnamePrefix()
	if prefix == "" {
		return name
	}
	return prefix + "." + name
}

// Sets Lineno from an ast node
func (c *compiler) SetLineno(node ast.Ast) {
	c.Lineno = node.GetLineno()
}

// Create a new compiler object at Ast, using private for name mangling
func (c *compiler) newCompilerScope(compilerScope compilerScopeType, Ast ast.Ast, private string) (newC *compiler) {
	newSymTable := c.SymTable.FindChild(Ast)
	if newSymTable == nil {
		panic(fmt.Sprintf("No symtable found for scope type %v", compilerScope))
	}

	newC = newCompiler(c, compilerScope)

	/* use the class name for name mangling */
	newC.private = private

	if newSymTable.NeedsClassClosure {
		// Cook up a implicit __class__ cell.
		if compilerScope != compilerScopeClass {
			panic("class closure not in class")
		}
		newSymTable.Symbols["__class__"] = symtable.Symbol{Scope: symtable.ScopeCell}
	}

	err := newC.compileAst(Ast, c.Code.Filename, 0, false, newSymTable)
	if err != nil {
		panic(err)
	}
	return newC
}

// annotationEntry is one PEP 649 annotation compiled into a generated
// __annotate__ function: its dictionary key, the annotation expression, the
// AnnAssign node for block annotations, and whether it is guarded by the
// runtime conditional-annotations set.
type annotationEntry struct {
	key         string
	expr        ast.Expr
	conditional bool
	node        *ast.AnnAssign
}

// collectStmtAnnotations appends the simple annotated assignments at this
// block level to out in source order. forceConditional marks every entry
// conditional (module annotations are always guarded so a partially executed
// module reports only the annotations it reached, PEP 749). Nested function
// and class bodies are skipped because their annotations belong to their own
// annotation scopes.
func collectStmtAnnotations(stmts []ast.Stmt, conditional, forceConditional bool, out *[]annotationEntry) {
	for _, stmt := range stmts {
		switch s := stmt.(type) {
		case *ast.AnnAssign:
			if s.Simple != 1 {
				continue
			}
			name, ok := s.Target.(*ast.Name)
			if !ok {
				continue
			}
			*out = append(*out, annotationEntry{
				key:         string(name.Id),
				expr:        s.Annotation,
				conditional: conditional || forceConditional,
				node:        s,
			})
		case *ast.If:
			collectStmtAnnotations(s.Body, true, forceConditional, out)
			collectStmtAnnotations(s.Orelse, true, forceConditional, out)
		case *ast.For:
			collectStmtAnnotations(s.Body, true, forceConditional, out)
			collectStmtAnnotations(s.Orelse, true, forceConditional, out)
		case *ast.AsyncFor:
			collectStmtAnnotations(s.Body, true, forceConditional, out)
			collectStmtAnnotations(s.Orelse, true, forceConditional, out)
		case *ast.While:
			collectStmtAnnotations(s.Body, true, forceConditional, out)
			collectStmtAnnotations(s.Orelse, true, forceConditional, out)
		case *ast.With:
			collectStmtAnnotations(s.Body, true, forceConditional, out)
		case *ast.AsyncWith:
			collectStmtAnnotations(s.Body, true, forceConditional, out)
		case *ast.Try:
			collectStmtAnnotations(s.Body, true, forceConditional, out)
			for _, h := range s.Handlers {
				collectStmtAnnotations(h.Body, true, forceConditional, out)
			}
			collectStmtAnnotations(s.Orelse, true, forceConditional, out)
			collectStmtAnnotations(s.Finalbody, true, forceConditional, out)
		case *ast.TryStar:
			collectStmtAnnotations(s.Body, true, forceConditional, out)
			for _, h := range s.Handlers {
				collectStmtAnnotations(h.Body, true, forceConditional, out)
			}
			collectStmtAnnotations(s.Orelse, true, forceConditional, out)
			collectStmtAnnotations(s.Finalbody, true, forceConditional, out)
		case *ast.Match:
			for _, c := range s.Cases {
				collectStmtAnnotations(c.Body, true, forceConditional, out)
			}
		}
	}
}

// setBlockAnnotations computes the current block's annotation entries and
// index map. forceConditional is true for module scopes.
func (c *compiler) setBlockAnnotations(body []ast.Stmt, forceConditional bool) {
	c.annotationEntries = nil
	c.annotationIndex = make(map[*ast.AnnAssign]int)
	collectStmtAnnotations(body, false, forceConditional, &c.annotationEntries)
	for i, entry := range c.annotationEntries {
		if entry.node != nil {
			c.annotationIndex[entry.node] = i
		}
	}
}

// collectFunctionAnnotations returns a function definition's parameter and
// return annotations in CPython 3.15's dictionary-key order: positional-only,
// positional-or-keyword, *args, keyword-only, **kwargs, then return.
func collectFunctionAnnotations(args *ast.Arguments, returns ast.Expr) []annotationEntry {
	var entries []annotationEntry
	if args != nil {
		addArgs := func(list ...*ast.Arg) {
			for _, arg := range list {
				if arg != nil && arg.Annotation != nil {
					entries = append(entries, annotationEntry{key: string(arg.Arg), expr: arg.Annotation})
				}
			}
		}
		addArgs(args.Posonlyargs...)
		addArgs(args.Args...)
		addArgs(args.Vararg)
		addArgs(args.Kwonlyargs...)
		addArgs(args.Kwarg)
	}
	if returns != nil {
		entries = append(entries, annotationEntry{key: "return", expr: returns})
	}
	return entries
}

// Compile an Ast with the current compiler
func (c *compiler) compileAst(Ast ast.Ast, filename string, futureFlags int, dont_inherit bool, SymTable *symtable.SymTable) (err error) {
	defer func() {
		if r := recover(); r != nil {
			err = pytypes.MakeException(r)
		}
	}()
	c.SymTable = SymTable
	code := c.Code
	code.Filename = filename
	// Record the real first line as co_firstlineno, matching CPython's
	// codegen: the first decorator's line for a decorated function or class,
	// otherwise the statement or expression line. LnotabFrom below computes
	// line deltas relative to it.
	code.Firstlineno = int32(astFirstlineno(Ast))
	code.Varnames = append(code.Varnames, SymTable.Varnames...)
	code.Cellvars = append(code.Cellvars, SymTable.Find(symtable.ScopeCell, 0)...)
	// A class with a PEP 695 annotation-scope descendant owns a hidden
	// __classdict__ cell holding its namespace dict. It is not a symbol in
	// SymTable (matching CPython's symtable output), so add it to Cellvars
	// here before compiling the body; getRefType maps the name to ScopeCell.
	if SymTable.Type == symtable.ClassBlock && SymTable.NeedsClassDict &&
		c.FindId("__classdict__", code.Cellvars) < 0 {
		code.Cellvars = append(code.Cellvars, "__classdict__")
	}
	// A class whose simple annotations include a conditional one owns a
	// hidden __conditional_annotations__ cell (CPython's PEP 649 conditional
	// annotations). It is not a symtable symbol; getRefType maps it here.
	if SymTable.Type == symtable.ClassBlock && SymTable.ConditionalAnnotations &&
		c.FindId("__conditional_annotations__", code.Cellvars) < 0 {
		code.Cellvars = append(code.Cellvars, "__conditional_annotations__")
	}
	code.Freevars = append(code.Freevars, SymTable.Find(symtable.ScopeFree, symtable.DefFreeClass)...)
	code.Flags = c.codeFlags(SymTable) | int32(futureFlags&pytypes.CO_COMPILER_FLAGS_MASK)
	valueOnStack := false
	c.SetLineno(Ast)
	switch node := Ast.(type) {
	case *ast.Module:
		// A module with a simple annotation gets its __annotate__ function
		// and the runtime __conditional_annotations__ set at scope start
		// (PEP 649). A module without annotations has neither.
		if SymTable.HasAnnotations && SymTable.OwnAnnotate != nil {
			c.setBlockAnnotations(node.Body, true)
			c.emitModuleAnnotate(SymTable.OwnAnnotate)
		}
		c.Stmts(c.docString(node.Body, false))
	case *ast.Interactive:
		if SymTable.HasAnnotations && SymTable.OwnAnnotate != nil {
			c.setBlockAnnotations(node.Body, true)
			c.emitModuleAnnotate(SymTable.OwnAnnotate)
		}
		c.interactive = true
		c.Stmts(node.Body)
	case *ast.Expression:
		c.Expr(node.Body)
		valueOnStack = true
	case *ast.Suite:
		panic("suite should not be possible")
	case *ast.Lambda:
		// PEP 570: Argcount counts positional-only and positional-or-keyword
		// arguments together, and Posonlyargcount says how many leading
		// Varnames are positional-only.
		code.Argcount = int32(len(node.Args.Posonlyargs) + len(node.Args.Args))
		code.Posonlyargcount = int32(len(node.Args.Posonlyargs))
		code.Kwonlyargcount = int32(len(node.Args.Kwonlyargs))
		// Make None the first constant as lambda can't have a docstring
		c.Const(pytypes.None)
		code.Name = "<lambda>"
		c.setQualname()
		c.Expr(node.Body)
		valueOnStack = true
	case *ast.FunctionDef:
		code.Argcount = int32(len(node.Args.Posonlyargs) + len(node.Args.Args))
		code.Posonlyargcount = int32(len(node.Args.Posonlyargs))
		code.Kwonlyargcount = int32(len(node.Args.Kwonlyargs))
		code.Name = string(node.Name)
		c.setQualname()
		c.Stmts(c.docString(node.Body, true))
	case *ast.AsyncFunctionDef:
		// An async function compiles like a normal function; its symtable
		// entry marks it Coroutine (and Generator for an async generator),
		// which codeFlags turns into CO_COROUTINE or CO_ASYNC_GENERATOR.
		code.Argcount = int32(len(node.Args.Posonlyargs) + len(node.Args.Args))
		code.Posonlyargcount = int32(len(node.Args.Posonlyargs))
		code.Kwonlyargcount = int32(len(node.Args.Kwonlyargs))
		code.Name = string(node.Name)
		c.setQualname()
		c.Stmts(c.docString(node.Body, true))
	case *ast.ClassDef:
		code.Name = string(node.Name)
		// PEP 649 annotations for the class's own AnnAssign statements are
		// collected before the body is compiled; the __annotate__ function is
		// created at the end of the body (CPython 3.15's class body shape).
		c.setBlockAnnotations(node.Body, false)
		/* load (global) __name__ ... */
		c.NameOp("__name__", ast.Load)
		/* ... and store it as __module__ */
		c.NameOp("__module__", ast.Store)
		c.setQualname()
		if c.qualname == "" {
			panic("Need qualname")
		}

		c.LoadConst(pytypes.String(c.qualname))
		c.NameOp("__qualname__", ast.Store)

		// CPython 3.15 stores the class statement's line number as the
		// ordinary class namespace entry __firstlineno__ before the body
		// runs, so a body assignment can override it.
		c.LoadConst(pytypes.Int(int64(code.Firstlineno)))
		c.NameOp("__firstlineno__", ast.Store)

		// A class with a PEP 695 annotation-scope descendant captures its
		// namespace dict in the hidden __classdict__ cell at body start, as
		// CPython 3.15 does with LOAD_LOCALS; STORE_DEREF. The cell is in
		// code.Cellvars (setup in compileAst).
		if SymTable.NeedsClassDict {
			i := c.FindId("__classdict__", code.Cellvars)
			if i < 0 {
				panic("__classdict__ cellvar missing")
			}
			c.Op(vm.LOAD_LOCALS)
			c.OpArg(vm.STORE_DEREF, uint32(i))
		}

		// A class with conditional annotations initializes the hidden
		// __conditional_annotations__ set cell before its body runs.
		if SymTable.ConditionalAnnotations {
			i := c.FindId("__conditional_annotations__", code.Cellvars)
			if i < 0 {
				panic("__conditional_annotations__ cellvar missing")
			}
			c.OpArg(vm.BUILD_SET, 0)
			c.OpArg(vm.STORE_DEREF, uint32(i))
		}

		// A generic class stores its PEP 695 type parameter tuple (built in
		// the wrapping type parameter scope and captured as the .type_params
		// free variable) as __type_params__ and __parameters__, matching
		// CPython's class namespace entries.
		if len(node.TypeParams) > 0 {
			c.NameOp(".type_params", ast.Load)
			c.NameOp("__type_params__", ast.Store)
			c.NameOp(".type_params", ast.Load)
			c.NameOp("__parameters__", ast.Store)
		}

		/* compile the body proper */
		c.Stmts(c.docString(node.Body, false))

		// Create the class's own __annotate__ function after the body, as
		// CPython 3.15 does, and store it in the class namespace under the
		// hidden name __annotate_func__. The annotation function closes over
		// __classdict__ and (when conditional annotations exist) the
		// __conditional_annotations__ cell and any PEP 695 type parameters.
		if SymTable.OwnAnnotate != nil {
			extraFree := ""
			if SymTable.ConditionalAnnotations {
				extraFree = "__conditional_annotations__"
			}
			ann := c.compileAnnotateScope(SymTable.OwnAnnotate, c.annotationEntries,
				c.aliasQualname("__annotate__"), extraFree, false)
			c.makeClosure(ann.Code, 0, ann, ann.qualname)
			c.OpName(vm.STORE_NAME, "__annotate_func__")
		}

		// Emit the class's __static_attributes__ tuple after the body and
		// after __annotate_func__, matching CPython 3.15's class namespace
		// order and overriding any value the body assigned.
		c.emitStaticAttributes()

		if SymTable.NeedsClassClosure {
			/* return the (empty) __class__ cell */
			i := c.FindId("__class__", code.Cellvars)
			if i != 0 {
				panic("__class__ must be first constant")
			}
			/* Return the cell where to store __class__ */
			c.OpArg(vm.LOAD_CLOSURE, uint32(i))
		} else {
			// A class body may still own cell variables captured by closures
			// created in it (the PEP 695 __classdict__ cell); no cell is
			// returned to __build_class__, so return None.
			/* This happens when nobody references the cell. Return None. */
			c.LoadConst(pytypes.None)
		}
		c.Op(vm.RETURN_VALUE)
	case *ast.ListComp:
		// Elt        Expr
		// Generators []Comprehension
		valueOnStack = true
		code.Name = "<listcomp>"
		c.OpArg(vm.BUILD_LIST, 0)
		c.comprehensionGenerator(node.Generators, 0, node.Elt, nil, Ast)
	case *ast.SetComp:
		// Elt        Expr
		// Generators []Comprehension
		valueOnStack = true
		code.Name = "<setcomp>"
		c.OpArg(vm.BUILD_SET, 0)
		c.comprehensionGenerator(node.Generators, 0, node.Elt, nil, Ast)
	case *ast.DictComp:
		// Key        Expr
		// Value      Expr
		// Generators []Comprehension
		valueOnStack = true
		code.Name = "<dictcomp>"
		c.OpArg(vm.BUILD_MAP, 0)
		c.comprehensionGenerator(node.Generators, 0, node.Key, node.Value, Ast)
	case *ast.GeneratorExp:
		// Elt        Expr
		// Generators []Comprehension
		code.Name = "<genexpr>"
		c.comprehensionGenerator(node.Generators, 0, node.Elt, nil, Ast)

	default:
		panic(fmt.Sprintf("Unknown ModuleBase: %v", Ast))
	}
	if !c.OpCodes.EndsWithReturn() {
		// add a return
		if !valueOnStack {
			// return None if there is nothing on the stack
			c.LoadConst(pytypes.None)
		}
		c.Op(vm.RETURN_VALUE)
	}
	code.Code = c.OpCodes.Assemble()
	code.Stacksize = int32(c.OpCodes.StackDepth())
	code.Nlocals = int32(len(code.Varnames))
	code.Lnotab = string(c.OpCodes.LnotabFrom(int(code.Firstlineno)))
	code.InitCell2arg()
	return nil
}

// Check for docstring as first Expr in body and remove it and set the
// first constant if found if fn is set, or set __doc__ if it isn't
func (c *compiler) docString(body []ast.Stmt, fn bool) []ast.Stmt {
	var docstring *ast.Str
	if len(body) > 0 {
		if expr, ok := body[0].(*ast.ExprStmt); ok {
			if docstring, ok = expr.Value.(*ast.Str); ok {
				body = body[1:]
			}
		}
	}
	if fn {
		if docstring != nil {
			c.Const(docstring.S)
		} else {
			// If no docstring put None in
			c.Const(pytypes.None)
		}
	} else {
		if docstring != nil {
			c.LoadConst(docstring.S)
			c.NameOp("__doc__", ast.Store)
		}
	}
	return body
}

// Compiles a python constant
//
// Returns the index into the Consts tuple
func (c *compiler) Const(obj pytypes.Object) uint32 {
	// FIXME back this with a dict to stop O(N**2) behaviour on lots of consts
	for i, c := range c.Code.Consts {
		if obj.Type() == c.Type() {
			eq, err := pytypes.Eq(obj, c)
			if err != nil {
				log.Printf("compiler: Const: error %v", err) // FIXME
			} else if eq == pytypes.True {
				return uint32(i)
			}
		}
	}
	c.Code.Consts = append(c.Code.Consts, obj)
	return uint32(len(c.Code.Consts) - 1)
}

// Loads a constant
func (c *compiler) LoadConst(obj pytypes.Object) {
	c.OpArg(vm.LOAD_CONST, c.Const(obj))
}

// Finds the Id in the slice provided, returning -1 if not found
func (c *compiler) FindId(Id string, Names []string) int {
	// FIXME back this with a dict to stop O(N**2) behaviour on lots of vars
	for i, s := range Names {
		if Id == s {
			return i
		}
	}
	return -1
}

// Returns the index into the slice provided, updating the slice if necessary
func (c *compiler) Index(Id string, Names *[]string) uint32 {
	i := c.FindId(Id, *Names)
	if i >= 0 {
		return uint32(i)
	}
	*Names = append(*Names, Id)
	return uint32(len(*Names) - 1)
}

// Compiles a python name
//
// Returns the index into the Name tuple
func (c *compiler) Name(Id ast.Identifier) uint32 {
	return c.Index(string(Id), &c.Code.Names)
}

// Adds this opcode with mangled name as an argument
func (c *compiler) OpName(opcode vm.OpCode, name ast.Identifier) {
	// FIXME mangled := _Py_Mangle(c->u->u_private, o);
	mangled := name
	c.OpArg(opcode, c.Name(mangled))
}

// Compiles an instruction with an argument
func (c *compiler) OpArg(Op vm.OpCode, Arg uint32) {
	if !Op.HAS_ARG() {
		panic("OpArg called with an instruction which doesn't take an Arg")
	}
	instr := &OpArg{Op: Op, Arg: Arg}
	instr.SetLineno(c.Lineno)
	c.OpCodes.Add(instr)
}

// Compiles an instruction without an argument
func (c *compiler) Op(op vm.OpCode) {
	if op.HAS_ARG() {
		panic("Op called with an instruction which takes an Arg")
	}
	instr := &Op{Op: op}
	instr.SetLineno(c.Lineno)
	c.OpCodes.Add(instr)
}

// Inserts an existing label
func (c *compiler) Label(Dest *Label) {
	c.OpCodes.Add(Dest)
}

// Inserts and creates a label
func (c *compiler) NewLabel() *Label {
	Dest := new(Label)
	c.OpCodes.Add(Dest)
	return Dest
}

// Compiles a jump instruction
func (c *compiler) Jump(Op vm.OpCode, Dest *Label) {
	var instr Instruction
	switch Op {
	case vm.JUMP_IF_FALSE_OR_POP, vm.JUMP_IF_TRUE_OR_POP, vm.JUMP_ABSOLUTE, vm.POP_JUMP_IF_FALSE, vm.POP_JUMP_IF_TRUE, vm.POP_JUMP_IF_NONE, vm.POP_JUMP_IF_NOT_NONE, vm.CONTINUE_LOOP, vm.SEND: // Absolute
		instr = &JumpAbs{OpArg: OpArg{Op: Op}, Dest: Dest}
	case vm.JUMP_FORWARD, vm.SETUP_WITH, vm.FOR_ITER, vm.SETUP_LOOP, vm.SETUP_EXCEPT, vm.SETUP_FINALLY, vm.SETUP_ASYNC_WITH:
		instr = &JumpRel{OpArg: OpArg{Op: Op}, Dest: Dest}
	default:
		panic("Jump called with non jump instruction")
	}
	instr.SetLineno(c.Lineno)
	c.OpCodes.Add(instr)
}

/*
The test for LOCAL must come before the test for FREE in order to

	handle classes where name is both local and free.  The local var is
	a method and the free var is a free var referenced within a method.
*/
func (c *compiler) getRefType(name string) symtable.Scope {
	if c.scopeType == compilerScopeClass && name == "__class__" {
		return symtable.ScopeCell
	}
	// A class with a PEP 695 annotation-scope descendant owns the hidden
	// __classdict__ cell holding its namespace dict.
	if c.SymTable.Type == symtable.ClassBlock && name == "__classdict__" && c.SymTable.NeedsClassDict {
		return symtable.ScopeCell
	}
	// A class with conditional annotations owns the hidden
	// __conditional_annotations__ cell used by its __annotate__ closure.
	if c.SymTable.Type == symtable.ClassBlock && name == "__conditional_annotations__" && c.SymTable.ConditionalAnnotations {
		return symtable.ScopeCell
	}
	scope := c.SymTable.GetScope(name)
	// An inlined comprehension's lexical scope has no symbol for a name that
	// only a nested closure (lambda or generator expression) created inside it
	// uses; walk the detached lexical parent chain to find the enclosing
	// code object's scope for the closure cell.
	for st := c.SymTable; scope == symtable.ScopeInvalid && st.Parent != nil; {
		st = st.Parent
		scope = st.GetScope(name)
	}
	if scope == symtable.ScopeInvalid {
		panic(fmt.Sprintf("compile: getRefType: unknown scope for %s in %s\nsymbols: %v\nlocals: %s\nglobals: %s", name, c.Code.Name, c.SymTable.Symbols, c.Code.Varnames, c.Code.Names))
	}
	return scope
}

// makeClosure constructs the function or closure for a func/class/lambda etc
func (c *compiler) makeClosure(code *pytypes.Code, args uint32, child *compiler, qualname string) {
	free := uint32(len(code.Freevars))

	if free == 0 {
		c.LoadConst(code)
		c.LoadConst(pytypes.String(qualname))
		c.OpArg(vm.MAKE_FUNCTION, args)
		return
	}
	for i := range code.Freevars {
		/* Bypass com_addop_varname because it will generate
		   LOAD_DEREF but LOAD_CLOSURE is needed.
		*/
		name := code.Freevars[i]

		/* Special case: If a class contains a method with a
		   free variable that has the same name as a method,
		   the name will be considered free *and* local in the
		   class.  It should be handled by the closure, as
		   well as by the normal name loookup logic.
		*/
		reftype := c.getRefType(name)
		arg := 0
		if reftype == symtable.ScopeCell {
			arg = c.FindId(name, c.Code.Cellvars)
		} else { /* (reftype == FREE) */
			// using CellAndFreeVars in closures requires skipping Cellvars
			arg = len(c.Code.Cellvars) + c.FindId(name, c.Code.Freevars)
		}
		if arg < 0 {
			panic(fmt.Sprintf("compile: makeClosure: lookup %q in %q %v %v\nfreevars of %q: %v\n", name, c.SymTable.Name, reftype, arg, code.Name, code.Freevars))
		}
		c.OpArg(vm.LOAD_CLOSURE, uint32(arg))
	}
	c.OpArg(vm.BUILD_TUPLE, free)
	c.LoadConst(code)
	c.LoadConst(pytypes.String(qualname))
	c.OpArg(vm.MAKE_CLOSURE, args)
}

// Compute the flags for the current Code
func (c *compiler) codeFlags(st *symtable.SymTable) (flags int32) {
	if isFunctionLikeBlock(st.Type) {
		flags |= pytypes.CO_NEWLOCALS
		if st.Unoptimized == 0 {
			flags |= pytypes.CO_OPTIMIZED
		}
		if st.Nested {
			flags |= pytypes.CO_NESTED
		}
		if st.Coroutine {
			if st.Generator {
				flags |= pytypes.CO_ASYNC_GENERATOR
			} else {
				flags |= pytypes.CO_COROUTINE
			}
		} else if st.Generator {
			flags |= pytypes.CO_GENERATOR
		}
		if st.Varargs {
			flags |= pytypes.CO_VARARGS
		}
		if st.Varkeywords {
			flags |= pytypes.CO_VARKEYWORDS
		}
	}

	/* (Only) inherit compilerflags in PyCF_MASK */
	flags |= c.Code.Flags & pytypes.CO_COMPILER_FLAGS_MASK

	if len(c.Code.Freevars) == 0 && len(c.Code.Cellvars) == 0 {
		flags |= pytypes.CO_NOFREE
	}

	return flags
}

// Sets the qualname
func (c *compiler) setQualname() {
	var base string
	if c.depth > 1 {
		force_global := false
		parent := c.parent
		if parent == nil {
			panic("compile: setQualname: expecting a parent")
		}
		if c.scopeType == compilerScopeFunction || c.scopeType == compilerScopeClass {
			// FIXME mangled = _Py_Mangle(parent.u_private, u.u_name)
			mangled := c.Code.Name
			scope := parent.SymTable.GetScope(mangled)
			if scope == symtable.ScopeGlobalImplicit {
				panic("compile: setQualname: not expecting scopeGlobalImplicit")
			}
			if scope == symtable.ScopeGlobalExplicit {
				force_global = true
			}
		}
		if !force_global {
			if parent.scopeType == compilerScopeFunction || parent.scopeType == compilerScopeLambda {
				base = parent.qualname + ".<locals>"
			} else {
				base = parent.qualname
			}
		}
	}
	if base != "" {
		c.qualname = base + "." + c.Code.Name
	} else {
		c.qualname = c.Code.Name
	}
}

// Compile a function
//
// Args.Posonlyargs and Args.Args are counted together in Argcount, with
// Posonlyargcount naming the leading positional-only arguments (PEP 570), so
// Varnames order is positional-only, positional-or-keyword, keyword-only,
// *args, **kwargs. Args.KwDefaults is aligned with Args.Kwonlyargs and may
// hold nil for a keyword-only parameter without a default, as CPython 3.15's
// kw_defaults does; only the non-nil entries are loaded for MAKE_FUNCTION.
// Parameter annotations follow source order: positional-only, positional-or-
// keyword, *args, keyword-only, **kwargs, then return.
func (c *compiler) compileFunc(compilerScope compilerScopeType, Ast ast.Ast, Args *ast.Arguments, DecoratorList []ast.Expr, Returns ast.Expr) {
	newC := c.newCompilerScope(compilerScope, Ast, "")

	// Decorators are loaded first so they sit below the defaults, keyword
	// defaults and annotations that MAKE_FUNCTION pops from the stack.
	// Loading them after those values made MAKE_FUNCTION consume a decorator
	// as the last positional default, so a decorated function with defaults
	// called the default value as the decorator (found by the phase 16
	// importlib.abc bootstrap: @staticmethod def f(x, y=1)).
	c.Exprs(DecoratorList)

	// PEP 649: function annotations are compiled into a separate __annotate__
	// scope child and attached with SET_FUNCTION_ATTRIBUTE 16. The annotation
	// closure is pushed before the defaults so MAKE_FUNCTION/MAKE_CLOSURE
	// consume the defaults above it and leave [.., annotate, function].
	annEntries := collectFunctionAnnotations(Args, Returns)
	if len(annEntries) > 0 {
		annSym := c.SymTable.AnnotateScopes[Ast]
		if annSym == nil {
			panic("compile: function annotations without an annotation symtable scope")
		}
		ann := c.compileAnnotateScope(annSym, annEntries, newC.qualname+".__annotate__", "", false)
		c.makeClosure(ann.Code, 0, ann, ann.qualname)
	}

	// Defaults
	c.Exprs(Args.Defaults)

	// KwDefaults: aligned with Kwonlyargs, nil marks a parameter with no
	// default. Each non-nil default is pushed as a name/value pair for
	// MAKE_FUNCTION and counted in the kwdefaults argument.
	kwdefaultsCount := 0
	if len(Args.KwDefaults) > len(Args.Kwonlyargs) {
		panic("compile: more KwDefaults than Kwonlyargs")
	}
	for i, def := range Args.KwDefaults {
		if def == nil {
			continue
		}
		c.LoadConst(pytypes.String(Args.Kwonlyargs[i].Arg))
		c.Expr(def)
		kwdefaultsCount++
	}

	// Make function or closure, leaving it on the stack
	posdefaults := uint32(len(Args.Defaults))
	kwdefaults := uint32(kwdefaultsCount)
	args := uint32(posdefaults + (kwdefaults << 8))
	c.makeClosure(newC.Code, args, newC, newC.qualname)
	if len(annEntries) > 0 {
		c.OpArg(vm.SET_FUNCTION_ATTRIBUTE, 16)
	}

	// Call decorators
	for range DecoratorList {
		c.OpArg(vm.CALL_FUNCTION, 1) // 1 positional, 0 keyword pair
	}
}

// newGeneratedScopeCompiler creates a compiler for a generated PEP 695
// scope (type parameter wrapper or annotation thunk) whose code object is not
// produced by compileAst from a module-like AST node. It mirrors the setup
// compileAst performs for Varnames, Cellvars, Freevars and Flags.
func (c *compiler) newGeneratedScopeCompiler(sym *symtable.SymTable, name, qualname string) *compiler {
	gen := newCompiler(c, compilerScopeTypeParams)
	gen.Filename = c.Filename
	gen.SymTable = sym
	gen.Code.Name = name
	gen.Code.Filename = c.Code.Filename
	gen.qualname = qualname
	gen.Code.Varnames = append(gen.Code.Varnames, sym.Varnames...)
	gen.Code.Cellvars = append(gen.Code.Cellvars, sym.Find(symtable.ScopeCell, 0)...)
	gen.Code.Freevars = append(gen.Code.Freevars, sym.Find(symtable.ScopeFree, symtable.DefFreeClass)...)
	gen.Code.Flags = gen.codeFlags(sym)
	return gen
}

// finishGeneratedCode assembles a generated scope's code object after its
// body has been emitted. The body must already end with RETURN_VALUE.
func (c *compiler) finishGeneratedCode() {
	if !c.OpCodes.EndsWithReturn() {
		c.LoadConst(pytypes.None)
		c.Op(vm.RETURN_VALUE)
	}
	code := c.Code
	code.Code = c.OpCodes.Assemble()
	code.Stacksize = int32(c.OpCodes.StackDepth())
	code.Nlocals = int32(len(code.Varnames))
	code.Lnotab = string(c.OpCodes.LnotabFrom(int(code.Firstlineno)))
	code.InitCell2arg()
}

// compileAnnotateScope compiles the body of a PEP 649 __annotate__ function
// in sym into a generated function code object. The function has one
// positional-only parameter named format (matching CPython 3.15's
// co_argcount=1/co_posonlyargcount=1 and varnames ('format',)); it raises
// NotImplementedError when format > 2 (Format.VALUE_WITH_FAKE_GLOBALS is
// accepted, FORWARDREF and STRING are not implemented by the compiler), then
// builds the annotation dict in source order. Module annotations are guarded
// by the module's global __conditional_annotations__ set (moduleConditional
// true); a class's conditional annotations load the set from the extra free
// variable named extraFree. Unconditional class annotations are stored
// directly. The result is returned in the function's ReturnValue.
func (c *compiler) compileAnnotateScope(sym *symtable.SymTable, entries []annotationEntry, qualname, extraFree string, moduleConditional bool) *compiler {
	ann := c.newGeneratedScopeCompiler(sym, "__annotate__", qualname)
	ann.Code.Argcount = 1
	ann.Code.Posonlyargcount = 1
	ann.Code.Kwonlyargcount = 0
	ann.Code.Varnames = []string{"format"}
	condIndex := -1
	if extraFree != "" {
		if ann.FindId(extraFree, ann.Code.Freevars) < 0 {
			ann.Code.Freevars = append(ann.Code.Freevars, extraFree)
		}
		condIndex = ann.FindId(extraFree, ann.Code.Freevars)
		// Recompute CO_NOFREE now that the hidden free variable is listed.
		ann.Code.Flags = ann.codeFlags(sym)
	}
	ann.Lineno = c.Lineno

	// if format > 2: raise NotImplementedError
	ann.OpArg(vm.LOAD_FAST, 0)
	ann.LoadConst(pytypes.Int(2))
	ann.OpArg(vm.COMPARE_OP, vm.PyCmp_GT)
	okLabel := new(Label)
	ann.Jump(vm.POP_JUMP_IF_FALSE, okLabel)
	ann.OpArg(vm.LOAD_GLOBAL, ann.Name("NotImplementedError"))
	ann.OpArg(vm.RAISE_VARARGS, 1)
	ann.Label(okLabel)

	// result = {}
	ann.OpArg(vm.BUILD_MAP, 0)
	for i, entry := range entries {
		var skip *Label
		if entry.conditional {
			ann.LoadConst(pytypes.Int(int64(i)))
			if moduleConditional {
				ann.OpArg(vm.LOAD_GLOBAL, ann.Name("__conditional_annotations__"))
			} else {
				if condIndex < 0 {
					panic("compile: conditional annotation without __conditional_annotations__ free variable")
				}
				ann.OpArg(vm.LOAD_DEREF, uint32(len(ann.Code.Cellvars)+condIndex))
			}
			ann.OpArg(vm.COMPARE_OP, vm.PyCmp_IN)
			skip = new(Label)
			ann.Jump(vm.POP_JUMP_IF_FALSE, skip)
		}
		// gpython's STORE_SUBSCR takes [value, dict, key] with key on top.
		// Duplicate the result dict, evaluate the value, swap the dict above
		// it, push the key and store, leaving the result dict on the stack.
		ann.Op(vm.DUP_TOP)
		ann.Expr(entry.expr)
		ann.Op(vm.ROT_TWO)
		ann.LoadConst(pytypes.String(entry.key))
		ann.Op(vm.STORE_SUBSCR)
		if skip != nil {
			ann.Label(skip)
		}
	}
	ann.Op(vm.RETURN_VALUE)
	ann.finishGeneratedCode()
	return ann
}

// emitModuleAnnotate emits the module-level PEP 649 setup: create the
// __annotate__ function (closed over any free variables the module annotation
// scope sees) and store it in the module globals, then initialize the
// __conditional_annotations__ set every simple module annotation adds its
// index to.
func (c *compiler) emitModuleAnnotate(sym *symtable.SymTable) {
	ann := c.compileAnnotateScope(sym, c.annotationEntries, "__annotate__", "", true)
	c.makeClosure(ann.Code, 0, ann, ann.qualname)
	c.OpName(vm.STORE_NAME, "__annotate__")
	c.OpArg(vm.BUILD_SET, 0)
	c.OpName(vm.STORE_NAME, "__conditional_annotations__")
}

// compileAnnotationThunk compiles expr into a zero-argument annotation-scope
// function closing over the variables its SymTable scope sees. name is the
// code object name CPython uses (the type parameter or alias name) and
// unpacked wraps the result with UNPACKED_ALIAS for a TypeVarTuple default.
func (c *compiler) compileAnnotationThunk(sym *symtable.SymTable, expr ast.Expr, name, qualname string, unpacked bool) *compiler {
	thunk := c.newGeneratedScopeCompiler(sym, name, qualname)
	thunk.Lineno = c.Lineno
	if unpacked {
		if star, ok := expr.(*ast.Starred); ok {
			thunk.Expr(star.Value)
			thunk.Op(vm.UNPACKED_ALIAS)
		} else {
			thunk.Expr(expr)
		}
	} else {
		thunk.Expr(expr)
	}
	thunk.Op(vm.RETURN_VALUE)
	thunk.finishGeneratedCode()
	return thunk
}

// typeParamParts returns the name, BUILD_TYPE_PARAM kind and optional bound
// and default expressions of a PEP 695 type parameter node.
func typeParamParts(p ast.TypeParam) (name string, kind int, bound, def ast.Expr) {
	switch x := p.(type) {
	case *ast.TypeVar:
		return string(x.Name), pytypes.TypeParamKindTypeVar, x.Bound, x.DefaultValue
	case *ast.TypeVarTuple:
		return string(x.Name), pytypes.TypeParamKindTypeVarTuple, nil, x.DefaultValue
	case *ast.ParamSpec:
		return string(x.Name), pytypes.TypeParamKindParamSpec, nil, x.DefaultValue
	}
	panic(fmt.Sprintf("compile: unknown type parameter node %T", p))
}

// compileTypeParamDeclarations emits the construction of every PEP 695 type
// parameter in the current generated scope. It also enforces the PEP 696
// rule that a non-default type parameter may not follow a default one, with
// CPython 3.15's message and position (the compiler check, as CPython does;
// the symtable accepts it).
func (c *compiler) compileTypeParamDeclarations(node ast.Ast, params []ast.TypeParam, tpSym *symtable.SymTable) {
	seenDefault := false
	for _, p := range params {
		name, kind, boundExpr, defExpr := typeParamParts(p)
		if defExpr == nil && seenDefault {
			c.panicSyntaxErrorLinenof(p.GetLineno(), p.GetColOffset()+1,
				"non-default type parameter '%s' follows default type parameter", name)
		}
		if defExpr != nil {
			seenDefault = true
		}
		c.LoadConst(pytypes.String(name))
		scopes := tpSym.TypeParamScopes[p]
		scopeIdx := 0
		if boundExpr != nil {
			if scopeIdx >= len(scopes) {
				panic(fmt.Sprintf("compile: missing bound scope for type parameter %q", name))
			}
			thunk := c.compileAnnotationThunk(scopes[scopeIdx], boundExpr, name, c.qualname, false)
			scopeIdx++
			c.makeClosure(thunk.Code, 0, thunk, thunk.qualname)
		} else {
			c.LoadConst(pytypes.None)
		}
		if defExpr != nil {
			if scopeIdx >= len(scopes) {
				panic(fmt.Sprintf("compile: missing default scope for type parameter %q", name))
			}
			thunk := c.compileAnnotationThunk(scopes[scopeIdx], defExpr, name, c.qualname,
				kind == pytypes.TypeParamKindTypeVarTuple)
			c.makeClosure(thunk.Code, 0, thunk, thunk.qualname)
		} else {
			c.LoadConst(pytypes.None)
		}
		c.OpArg(vm.BUILD_TYPE_PARAM, uint32(kind))
		c.NameOp(name, ast.Store)
	}
}

// compileGenericFunc compiles a PEP 695 generic function or async function:
// decorators and parameter defaults evaluate in the enclosing scope, while a
// wrapping type parameter scope builds the type parameters and annotations,
// creates the function and sets __type_params__.
func (c *compiler) compileGenericFunc(node ast.Ast, name ast.Identifier, args *ast.Arguments, decorators []ast.Expr, returns ast.Expr, params []ast.TypeParam) {
	// Decorators are evaluated in the enclosing scope and applied after the
	// wrapper returns the function.
	c.Exprs(decorators)

	tpSym := c.SymTable.FindChild(node)
	if tpSym == nil || tpSym.Type != symtable.TypeParamsBlock {
		panic(fmt.Sprintf("compile: missing type parameter scope for %s", name))
	}
	prefix := c.qualnamePrefix()
	wrapper := c.newGeneratedScopeCompiler(tpSym, "<generic parameters of "+string(name)+">", prefix)
	wrapper.Code.Argcount = int32(len(tpSym.Varnames))
	wrapper.Code.Posonlyargcount = 0
	wrapper.Code.Kwonlyargcount = 0
	wrapper.Lineno = node.GetLineno()
	wrapper.compileTypeParamDeclarations(node, params, tpSym)

	// Build the __type_params__ tuple and keep it on the stack below the
	// function MAKE_FUNCTION will push.
	for _, p := range params {
		pname, _, _, _ := typeParamParts(p)
		wrapper.NameOp(pname, ast.Load)
	}
	wrapper.OpArg(vm.BUILD_TUPLE, uint32(len(params)))

	// Compile the function body (child of the wrapper scope for closures and
	// qualname computation).
	bodyC := wrapper.newCompilerScope(compilerScopeFunction, node, "")

	// PEP 649: function annotations are compiled into the annotation scope
	// child of the type parameter scope so they see the type parameters, and
	// attached with SET_FUNCTION_ATTRIBUTE 16. The closure is pushed above
	// the __type_params__ tuple and below the defaults MAKE_FUNCTION consumes.
	annEntries := collectFunctionAnnotations(args, returns)
	if len(annEntries) > 0 {
		annSym := tpSym.AnnotateScopes[node]
		if annSym == nil {
			panic("compile: generic function annotations without an annotation symtable scope")
		}
		// CPython 3.15.2/3.15.3's measured qualname for a module-level
		// generic function's annotation function is "__annotate__" (the
		// enclosing module qualname is empty), while a generic method or a
		// nested generic function uses its full qualname
		// (C.gf.__annotate__, outer.<locals>.gf.__annotate__).
		annQualname := bodyC.qualname + ".__annotate__"
		if c.qualname == "" {
			annQualname = "__annotate__"
		}
		ann := wrapper.compileAnnotateScope(annSym, annEntries, annQualname, "", false)
		wrapper.makeClosure(ann.Code, 0, ann, ann.qualname)
	}

	// Positional defaults were evaluated in the enclosing scope and passed
	// in the .defaults tuple parameter.
	for i := range args.Defaults {
		wrapper.NameOp(".defaults", ast.Load)
		wrapper.LoadConst(pytypes.Int(i))
		wrapper.Op(vm.BINARY_SUBSCR)
	}

	// Keyword-only defaults were passed in the .kwdefaults dict parameter.
	kwdefaultsCount := 0
	for i, def := range args.KwDefaults {
		if def == nil {
			continue
		}
		kwName := args.Kwonlyargs[i].Arg
		wrapper.LoadConst(pytypes.String(kwName))
		wrapper.NameOp(".kwdefaults", ast.Load)
		wrapper.LoadConst(pytypes.String(kwName))
		wrapper.Op(vm.BINARY_SUBSCR)
		kwdefaultsCount++
	}

	posdefaults := uint32(len(args.Defaults))
	kwdefaults := uint32(kwdefaultsCount)
	makeArgs := uint32(posdefaults + (kwdefaults << 8))
	wrapper.makeClosure(bodyC.Code, makeArgs, bodyC, bodyC.qualname)
	if len(annEntries) > 0 {
		wrapper.OpArg(vm.SET_FUNCTION_ATTRIBUTE, 16)
	}
	wrapper.Op(vm.SET_FUNCTION_TYPE_PARAMS)
	wrapper.Op(vm.RETURN_VALUE)
	wrapper.finishGeneratedCode()

	// The wrapper function itself, then its .defaults and optional
	// .kwdefaults arguments.
	c.makeClosure(wrapper.Code, 0, wrapper, prefix)
	c.Exprs(args.Defaults)
	c.OpArg(vm.BUILD_TUPLE, uint32(len(args.Defaults)))
	if len(tpSym.Varnames) > 1 {
		kwCount := 0
		for _, def := range args.KwDefaults {
			if def != nil {
				kwCount++
			}
		}
		c.OpArg(vm.BUILD_MAP, uint32(kwCount))
		for i, def := range args.KwDefaults {
			if def == nil {
				continue
			}
			c.Expr(def)
			c.LoadConst(pytypes.String(args.Kwonlyargs[i].Arg))
			c.Op(vm.STORE_MAP)
		}
	}
	c.OpArg(vm.CALL_FUNCTION, uint32(len(tpSym.Varnames)))
	for range decorators {
		c.OpArg(vm.CALL_FUNCTION, 1)
	}
}

// compileGenericClass compiles a PEP 695 generic class: decorators evaluate
// in the enclosing scope, a wrapping type parameter scope builds the type
// parameters and class bases, and the class body stores __type_params__ and
// __parameters__.
func (c *compiler) compileGenericClass(node *ast.ClassDef) {
	c.Exprs(node.DecoratorList)
	tpSym := c.SymTable.FindChild(node)
	if tpSym == nil || tpSym.Type != symtable.TypeParamsBlock {
		panic(fmt.Sprintf("compile: missing type parameter scope for class %s", node.Name))
	}
	prefix := c.qualnamePrefix()
	wrapper := c.newGeneratedScopeCompiler(tpSym, "<generic parameters of "+string(node.Name)+">", prefix)
	wrapper.Lineno = node.GetLineno()
	wrapper.compileTypeParamDeclarations(node, node.TypeParams, tpSym)

	for _, p := range node.TypeParams {
		pname, _, _, _ := typeParamParts(p)
		wrapper.NameOp(pname, ast.Load)
	}
	wrapper.OpArg(vm.BUILD_TUPLE, uint32(len(node.TypeParams)))
	wrapper.NameOp(".type_params", ast.Store)

	// Compile the class body as a child of the wrapper scope so it closes
	// over the type parameter cells and .type_params.
	classC := wrapper.newCompilerScope(compilerScopeClass, node, string(node.Name))

	wrapper.Op(vm.LOAD_BUILD_CLASS)
	wrapper.makeClosure(classC.Code, 0, classC, string(node.Name))
	wrapper.LoadConst(pytypes.String(node.Name))
	wrapper.callHelper(2, node.Bases, node.Keywords)
	wrapper.Op(vm.RETURN_VALUE)
	wrapper.finishGeneratedCode()

	c.makeClosure(wrapper.Code, 0, wrapper, prefix)
	c.OpArg(vm.CALL_FUNCTION, 0)
	for range node.DecoratorList {
		c.OpArg(vm.CALL_FUNCTION, 1)
	}
}

// compileTypeAlias compiles a PEP 695 `type X[T] = value` statement. The
// value expression becomes a zero-argument lazy thunk closed over the
// enclosing scope (and type parameters) and is wrapped in a TypeAliasType;
// the thunk runs on the first __value__ access.
func (c *compiler) compileTypeAlias(node *ast.TypeAlias) {
	name := string(node.Name.Id)
	qualname := c.aliasQualname(name)
	child := c.SymTable.FindChild(node)
	if child == nil {
		panic(fmt.Sprintf("compile: missing type alias scope for %s", name))
	}
	// A non-generic alias's direct child is the lazy TypeAliasBlock scope; a
	// generic alias's direct child is the TypeParamsBlock wrapper, whose own
	// child is the TypeAliasBlock scope.
	var aliasSym, tpSym *symtable.SymTable
	if child.Type == symtable.TypeParamsBlock {
		tpSym = child
		aliasSym = tpSym.FindChild(node)
	} else {
		aliasSym = child
	}
	if aliasSym == nil || aliasSym.Type != symtable.TypeAliasBlock {
		panic(fmt.Sprintf("compile: type alias %s has no type alias scope", name))
	}
	if len(node.TypeParams) == 0 {
		thunk := c.compileAnnotationThunk(aliasSym, node.Value, name, qualname, false)
		c.OpArg(vm.BUILD_TUPLE, 0)
		c.makeClosure(thunk.Code, 0, thunk, thunk.qualname)
		c.LoadConst(pytypes.String(name))
		c.LoadConst(pytypes.String(qualname))
		c.Op(vm.MAKE_TYPE_ALIAS)
		return
	}
	if tpSym == nil {
		panic(fmt.Sprintf("compile: missing type parameter scope for type alias %s", name))
	}
	prefix := c.qualnamePrefix()
	wrapper := c.newGeneratedScopeCompiler(tpSym, "<generic parameters of "+name+">", prefix)
	wrapper.Lineno = node.GetLineno()
	wrapper.compileTypeParamDeclarations(node, node.TypeParams, tpSym)
	for _, p := range node.TypeParams {
		pname, _, _, _ := typeParamParts(p)
		wrapper.NameOp(pname, ast.Load)
	}
	wrapper.OpArg(vm.BUILD_TUPLE, uint32(len(node.TypeParams)))
	thunk := wrapper.compileAnnotationThunk(aliasSym, node.Value, name, qualname, false)
	wrapper.makeClosure(thunk.Code, 0, thunk, thunk.qualname)
	wrapper.LoadConst(pytypes.String(name))
	wrapper.LoadConst(pytypes.String(qualname))
	wrapper.Op(vm.MAKE_TYPE_ALIAS)
	wrapper.Op(vm.RETURN_VALUE)
	wrapper.finishGeneratedCode()

	c.makeClosure(wrapper.Code, 0, wrapper, prefix)
	c.OpArg(vm.CALL_FUNCTION, 0)
}

// Compile class definition
func (c *compiler) class(Ast ast.Ast, class *ast.ClassDef) {
	// Load decorators onto stack
	c.Exprs(class.DecoratorList)

	/* ultimately generate code for:
	     <name> = __build_class__(<func>, <name>, *<bases>, **<keywords>)
	   where:
	     <func> is a function/closure created from the class body;
	        it has a single argument (__locals__) where the dict
	        (or MutableSequence) representing the locals is passed
	     <name> is the class name
	     <bases> is the positional arguments and *varargs argument
	     <keywords> is the keyword arguments and **kwds argument
	   This borrows from compiler_call.
	*/

	/* 1. compile the class body into a code object */
	newC := c.newCompilerScope(compilerScopeClass, Ast, string(class.Name))
	// newSymTable := c.SymTable.FindChild(Ast)
	// if newSymTable == nil {
	// 	panic("No symtable found for class")
	// }
	// newC := newCompiler(c, compilerScopeClass)
	/* use the class name for name mangling */
	newC.private = string(class.Name)
	// code, err := newC.compileAst(Ast, c.Code.Filename, 0, false, newSymTable)
	// if err != nil {
	// 	panic(err)
	// }

	/* 2. load the 'build_class' function */
	c.Op(vm.LOAD_BUILD_CLASS)

	/* 3. load a function (or closure) made from the code object */
	c.makeClosure(newC.Code, 0, newC, string(class.Name))

	/* 4. load class name */
	c.LoadConst(pytypes.String(class.Name))

	/* 5. generate the rest of the code for the call */
	c.callHelper(2, class.Bases, class.Keywords)

	/* 6. apply decorators */
	for range class.DecoratorList {
		c.OpArg(vm.CALL_FUNCTION, 1) // 1 positional, 0 keyword pair
	}

	/* 7. store into <name> */
	c.NameOp(string(class.Name), ast.Store)
}

/*
Implements the with statement from PEP 343.

The semantics outlined in that PEP are as follows:

with EXPR as VAR:

	BLOCK

It is implemented roughly as:

context = EXPR
exit = context.__exit__  # not calling it
value = context.__enter__()
try:

	VAR = value  # if VAR present in the syntax
	BLOCK

finally:

	if an exception was raised:
	exc = copy of (exception, instance, traceback)
	else:
	exc = (None, None, None)
	exit(*exc)
*/
func (c *compiler) with(node *ast.With, pos int) {
	item := node.Items[pos]
	finally := new(Label)

	/* Evaluate EXPR */
	c.Expr(item.ContextExpr)
	c.Jump(vm.SETUP_WITH, finally)

	/* SETUP_WITH pushes a finally block. */
	c.loops.Push(loop{Type: withLoop})
	if item.OptionalVars != nil {
		c.Expr(item.OptionalVars)
	} else {
		/* Discard result from context.__enter__() */
		c.Op(vm.POP_TOP)
	}

	pos++
	if pos == len(node.Items) {
		/* BLOCK code */
		c.Stmts(node.Body)
	} else {
		c.with(node, pos)
	}

	/* End of try block; start the finally block */
	c.Op(vm.POP_BLOCK)
	c.loops.Pop()
	c.LoadConst(pytypes.None)

	/* Finally block starts; context.__exit__ is on the stack under
	   the exception or return information. Just issue our magic
	   opcode. */
	c.Label(finally)
	c.Op(vm.WITH_CLEANUP)

	/* Finally block ends. */
	c.Op(vm.END_FINALLY)
}

// emitAwait compiles the await loop for the awaitable on TOS. It replaces
// TOS with the awaitable's iterator, sends None, and suspends at YIELD_VALUE
// on each value the iterator yields. When the iterator raises StopIteration,
// SEND jumps to END_SEND with [iterator, value] on the stack and END_SEND
// leaves the value. getAwaitableArg selects GET_AWAITABLE's error wording
// (0 ordinary await, 1 __aenter__, 2 __aexit__).
func (c *compiler) emitAwait(getAwaitableArg uint32) {
	c.OpArg(vm.GET_AWAITABLE, getAwaitableArg)
	c.LoadConst(pytypes.None)
	loop := c.NewLabel()
	target := new(Label)
	c.Jump(vm.SEND, target)
	c.Op(vm.YIELD_VALUE)
	c.Jump(vm.JUMP_ABSOLUTE, loop)
	c.Label(target)
	c.Op(vm.END_SEND)
}

// asyncFor compiles an async for statement (PEP 492). It mirrors For's
// SETUP_LOOP/else/break/continue structure, but obtains the iterator with
// GET_AITER and each item with GET_ANEXT plus an await loop inside a
// per-iteration SETUP_EXCEPT whose handler END_ASYNC_FOR treats
// StopAsyncIteration as exhaustion and re-raises any other exception.
func (c *compiler) asyncFor(node *ast.AsyncFor) {
	endpopblock := new(Label)
	c.Jump(vm.SETUP_LOOP, endpopblock)
	c.Expr(node.Iter)
	c.Op(vm.GET_AITER)
	forloop := c.NewLabel()
	c.loops.Push(loop{Start: forloop, End: endpopblock, Type: loopLoop})
	handler := new(Label)
	c.Jump(vm.SETUP_EXCEPT, handler)
	c.Op(vm.GET_ANEXT)
	c.emitAwait(0)
	c.Op(vm.POP_BLOCK)
	c.Expr(node.Target)
	c.Stmts(node.Body)
	c.Jump(vm.JUMP_ABSOLUTE, forloop)
	c.Label(handler)
	c.Op(vm.END_ASYNC_FOR)
	c.Op(vm.POP_BLOCK)
	c.loops.Pop()
	c.Stmts(node.Orelse)
	c.Label(endpopblock)
}

// asyncWith compiles an async with statement (PEP 492). It mirrors with()'s
// recursive handling of multiple items, but resolves __aexit__/__aenter__
// with BEFORE_ASYNC_WITH, awaits the __aenter__ result with GET_AWAITABLE
// argument 1, and runs an awaiting __aexit__ cleanup in the finally handler.
func (c *compiler) asyncWith(node *ast.AsyncWith, pos int) {
	item := node.Items[pos]
	finally := new(Label)

	c.Expr(item.ContextExpr)
	c.Op(vm.BEFORE_ASYNC_WITH)
	c.emitAwait(1)
	if item.OptionalVars != nil {
		c.Expr(item.OptionalVars)
	} else {
		c.Op(vm.POP_TOP)
	}

	c.Jump(vm.SETUP_ASYNC_WITH, finally)
	c.loops.Push(loop{Type: withLoop})

	pos++
	if pos == len(node.Items) {
		c.Stmts(node.Body)
	} else {
		c.asyncWith(node, pos)
	}

	c.Op(vm.POP_BLOCK)
	c.loops.Pop()
	c.LoadConst(pytypes.None)

	c.Label(finally)
	c.Op(vm.ASYNC_WITH_CLEANUP)
	c.emitAwait(2)
	c.Op(vm.ASYNC_WITH_CLEANUP_FINISH)
	c.Op(vm.END_FINALLY)
}

/*
Code generated for "try: <body> finally: <finalbody>" is as follows:

	     SETUP_FINALLY           L
	     <code for body>
	     POP_BLOCK
	     LOAD_CONST              <None>
	 L:          <code for finalbody>
	     END_FINALLY

	The special instructions use the block stack.  Each block
	stack entry contains the instruction that created it (here
	SETUP_FINALLY), the level of the value stack at the time the
	block stack entry was created, and a label (here L).

	SETUP_FINALLY:
	 Pushes the current value stack level and the label
	 onto the block stack.
	POP_BLOCK:
	 Pops en entry from the block stack, and pops the value
	 stack until its level is the same as indicated on the
	 block stack.  (The label is ignored.)
	END_FINALLY:
	 Pops a variable number of entries from the *value* stack
	 and re-raises the exception they specify.  The number of
	 entries popped depends on the (pseudo) exception type.

	The block stack is unwound when an exception is raised:
	when a SETUP_FINALLY entry is found, the exception is pushed
	onto the value stack (and the exception condition is cleared),
	and the interpreter jumps to the label gotten from the block
	stack.
*/
func (c *compiler) tryFinally(node *ast.Try) {
	end := new(Label)
	c.Jump(vm.SETUP_FINALLY, end)
	if len(node.Handlers) > 0 {
		c.tryExcept(node)
	} else {
		c.loops.Push(loop{Type: finallyTryLoop})
		c.Stmts(node.Body)
		c.loops.Pop()
	}
	c.Op(vm.POP_BLOCK)
	c.LoadConst(pytypes.None)
	c.Label(end)
	c.loops.Push(loop{Type: finallyEndLoop})
	c.Stmts(node.Finalbody)
	c.loops.Pop()
	c.Op(vm.END_FINALLY)
}

/*
Code generated for "try: S except E1 as V1: S1 except E2 as V2: S2 ...":
(The contents of the value stack is shown in [], with the top
at the right; 'tb' is trace-back info, 'val' the exception's
associated value, and 'exc' the exception.)

Value stack          Label   Instruction     Argument
[]                           SETUP_EXCEPT    L1
[]                           <code for S>
[]                           POP_BLOCK
[]                           JUMP_FORWARD    L0

[tb, val, exc]       L1:     DUP                             )
[tb, val, exc, exc]          <evaluate E1>                   )
[tb, val, exc, exc, E1]      COMPARE_OP      EXC_MATCH       ) only if E1
[tb, val, exc, 1-or-0]       POP_JUMP_IF_FALSE       L2      )
[tb, val, exc]               POP
[tb, val]                    <assign to V1>  (or POP if no V1)
[tb]                         POP
[]                           <code for S1>

	JUMP_FORWARD    L0

[tb, val, exc]       L2:     DUP
.............................etc.......................

[tb, val, exc]       Ln+1:   END_FINALLY     # re-raise exception

[]                   L0:     <next statement>

Of course, parts are not generated if Vi or Ei is not present.
*/
func (c *compiler) tryExcept(node *ast.Try) {
	c.loops.Push(loop{Type: exceptLoop})
	except := new(Label)
	orelse := new(Label)
	end := new(Label)
	c.Jump(vm.SETUP_EXCEPT, except)
	c.Stmts(node.Body)
	c.Op(vm.POP_BLOCK)
	c.Jump(vm.JUMP_FORWARD, orelse)
	n := len(node.Handlers)
	c.Label(except)
	for i, handler := range node.Handlers {
		if handler.ExprType == nil && i < n-1 {
			c.panicSyntaxErrorf(handler, "default 'except:' must be last")
		}
		// FIXME c.u.u_lineno_set = 0
		// c.u.u_lineno = handler.lineno
		// c.u.u_col_offset = handler.col_offset
		except := new(Label)
		if handler.ExprType != nil {
			c.Op(vm.DUP_TOP)
			c.Expr(handler.ExprType)
			c.OpArg(vm.COMPARE_OP, vm.PyCmp_EXC_MATCH)
			c.Jump(vm.POP_JUMP_IF_FALSE, except)
		}
		c.Op(vm.POP_TOP)
		if handler.Name != "" {
			cleanup_end := new(Label)
			c.NameOp(string(handler.Name), ast.Store)
			c.Op(vm.POP_TOP)

			/*
			   try:
			       # body
			   except type as name:
			       try:
			           # body
			       finally:
			           name = None
			           del name
			*/

			/* second try: */
			c.Jump(vm.SETUP_FINALLY, cleanup_end)

			/* second # body */
			c.Stmts(handler.Body)
			c.Op(vm.POP_BLOCK)
			c.Op(vm.POP_EXCEPT)

			/* finally: */
			c.LoadConst(pytypes.None)
			c.Label(cleanup_end)

			/* name = None */
			c.LoadConst(pytypes.None)
			c.NameOp(string(handler.Name), ast.Store)

			/* del name */
			c.NameOp(string(handler.Name), ast.Del)

			c.Op(vm.END_FINALLY)
		} else {
			c.Op(vm.POP_TOP)
			c.Op(vm.POP_TOP)
			c.Stmts(handler.Body)
			c.Op(vm.POP_EXCEPT)
		}
		c.Jump(vm.JUMP_FORWARD, end)
		c.Label(except)
	}
	c.Op(vm.END_FINALLY)
	c.loops.Pop()
	// The else clause is not an exception handler, so the exceptLoop is
	// popped before it: CPython 3.15's _PyCompile_InExceptionHandler is
	// false in else and an import there uses mode 0. A PEP 810 lazy import
	// in else is still rejected with the try/except message, so the
	// inTryElse flag covers it for validateLazyImport only.
	savedTryElse := c.inTryElse
	c.inTryElse = true
	c.Label(orelse)
	c.Stmts(node.Orelse)
	c.inTryElse = savedTryElse
	c.Label(end)
}

// Compile a try statement
func (c *compiler) try(node *ast.Try) {
	if len(node.Finalbody) > 0 {
		c.tryFinally(node)
	} else {
		c.tryExcept(node)
	}
}

// exceptStarUnwindError is CPython 3.15's message when a break, continue or
// return would unwind out of an except* handler region.
const exceptStarUnwindError = "'break', 'continue' and 'return' cannot appear in an except* block"

// exceptStarBetween reports whether an exceptStarLoop lies between the top of
// the loop stack and the innermost loop. Break and continue unwind to the
// innermost loop, so an except* block outside that loop forbids them; a loop
// nested inside the except* handler stops the search before the marker.
func (c *compiler) exceptStarBetween() bool {
	for i := len(c.loops) - 1; i >= 0; i-- {
		switch c.loops[i].Type {
		case loopLoop:
			return false
		case exceptStarLoop:
			return true
		}
	}
	return false
}

// inExceptStar reports whether any active loop-stack entry is an exceptStarLoop.
func (c *compiler) inExceptStar() bool {
	for i := len(c.loops) - 1; i >= 0; i-- {
		if c.loops[i].Type == exceptStarLoop {
			return true
		}
	}
	return false
}

// clearHandlerName resets an `except* ... as name` binding after its clause:
// name = None; del name, as CPython 3.15 emits. Setting None before deleting
// makes the delete safe even when the body already deleted the name.
func (c *compiler) clearHandlerName(handler *ast.ExceptHandler) {
	if handler.Name == "" {
		return
	}
	c.LoadConst(pytypes.None)
	c.NameOp(string(handler.Name), ast.Store)
	c.NameOp(string(handler.Name), ast.Del)
}

// tryStarFinally compiles a TryStar that has a finally clause: the finally
// block wraps the except* handler code in the same SETUP_FINALLY shape as
// tryFinally does for ast.Try.
func (c *compiler) tryStarFinally(node *ast.TryStar) {
	end := new(Label)
	c.Jump(vm.SETUP_FINALLY, end)
	c.tryStarExcept(node)
	c.Op(vm.POP_BLOCK)
	c.LoadConst(pytypes.None)
	c.Label(end)
	c.loops.Push(loop{Type: finallyEndLoop})
	c.Stmts(node.Finalbody)
	c.loops.Pop()
	c.Op(vm.END_FINALLY)
}

/*
Code generated for "try: S except* E1 as V1: S1 except* E2 as V2: S2 ..." on
gpython's block-stack VM (adapted from CPython 3.15's codegen_try_star_except;
the deviations are recorded in IMPLEMENTATION_PLAN.md):

At the handler label gpython's unwinder has pushed the previous exception
state triple (old3) and the handler's own (tb, val, exc_type) triple, with
vm.exc holding the caught exception. The prologue drops the extra exception
type and traceback and leaves [old3, orig], then builds the result list and a
copy of orig as the current exception to match:

	POP_TOP                  drop exc_type
	SWAP 2                   bring val below tb
	POP_TOP                  drop tb
	BUILD_LIST 0             [old3, orig, res]
	COPY 2                   [old3, orig, res, orig]

Each clause evaluates its type expression on top of the current exception,
CHECK_EG_MATCH produces [rest, match], a match of None skips the clause, and
an `as NAME` store or POP_TOP consumes the match. The clause body runs inside
SETUP_FINALLY so an exception raised by the body is appended to res by the
cleanup path (gpython's unwinder gives the cleanup handler its own triple;
POP_EXCEPT restores the exception state and truncates back to
[old3, orig, res, rest]). After all clauses the remaining rest is appended to
res, PREP_RERAISE_STAR computes the exception to reraise (or None), and the
no-reraise path pops the handler block with POP_EXCEPT while the reraise path
saves the result in a hidden fast local across POP_EXCEPT and executes
RERAISE 0.

The body of each clause is compiled under an exceptStarLoop marker so break,
continue and return that would leave the handler raise CPython's SyntaxError.
*/
func (c *compiler) tryStarExcept(node *ast.TryStar) {
	c.loops.Push(loop{Type: exceptLoop})
	except := new(Label)
	orelse := new(Label)
	end := new(Label)
	c.Jump(vm.SETUP_EXCEPT, except)
	c.Stmts(node.Body)
	c.Op(vm.POP_BLOCK)
	c.Jump(vm.JUMP_FORWARD, orelse)

	c.Label(except)
	// Prologue: [old3, tb, val, exc_type] -> [old3, orig, res, orig].
	c.Op(vm.POP_TOP)
	c.OpArg(vm.SWAP, 2)
	c.Op(vm.POP_TOP)
	c.OpArg(vm.BUILD_LIST, 0)
	c.OpArg(vm.COPY, 2)

	reraiseVar := c.Index(c.newHiddenVar("eg", "reraise"), &c.Code.Varnames)

	c.loops.Push(loop{Type: exceptStarLoop})
	for _, handler := range node.Handlers {
		if handler.ExprType == nil {
			c.panicSyntaxErrorf(handler, "expected one or more exception types")
		}
		noMatch := new(Label)
		afterClause := new(Label)
		cleanup := new(Label)

		c.SetLineno(handler)
		c.Expr(handler.ExprType)
		c.Op(vm.CHECK_EG_MATCH)
		c.OpArg(vm.COPY, 1)
		c.Jump(vm.POP_JUMP_IF_NONE, noMatch)
		if handler.Name != "" {
			c.NameOp(string(handler.Name), ast.Store)
		} else {
			c.Op(vm.POP_TOP)
		}

		c.Jump(vm.SETUP_FINALLY, cleanup)
		c.Stmts(handler.Body)
		c.Op(vm.POP_BLOCK)
		c.clearHandlerName(handler)
		c.Jump(vm.JUMP_FORWARD, afterClause)

		// Cleanup when the clause body raised: the unwinder has pushed the
		// previous state triple and the new triple above [old3, orig, res,
		// rest]; drop the exception type, append the exception value to res
		// (six slots from the top after the pop), and POP_EXCEPT restores
		// the exception state and truncates back to the working stack.
		c.Label(cleanup)
		c.clearHandlerName(handler)
		c.Op(vm.POP_TOP)
		c.OpArg(vm.LIST_APPEND, 6)
		c.Op(vm.POP_EXCEPT)
		c.Jump(vm.JUMP_FORWARD, afterClause)

		c.Label(noMatch)
		c.Op(vm.POP_TOP)
		c.Label(afterClause)
	}
	c.loops.Pop()

	// Append the unhandled remainder (possibly None) to res and compute the
	// exception to reraise, mirroring CPython's reraise_star sequence.
	c.OpArg(vm.LIST_APPEND, 1)
	c.Op(vm.PREP_RERAISE_STAR)
	c.OpArg(vm.COPY, 1)
	reraise := new(Label)
	c.Jump(vm.POP_JUMP_IF_NOT_NONE, reraise)
	// Nothing to reraise.
	c.Op(vm.POP_TOP)
	c.Op(vm.POP_EXCEPT)
	c.Jump(vm.JUMP_FORWARD, end)

	c.Label(reraise)
	// Deviation: CPython keeps the result on the stack across POP_EXCEPT
	// (SWAP 2; POP_EXCEPT; RERAISE 0), but gpython's POP_EXCEPT truncates the
	// stack down to the saved exception triple. Save the result in a hidden
	// fast local instead, restore the exception state, reload and RERAISE 0.
	c.OpArg(vm.STORE_FAST, reraiseVar)
	c.Op(vm.POP_EXCEPT)
	c.OpArg(vm.LOAD_FAST, reraiseVar)
	c.OpArg(vm.RERAISE, 0)

	c.loops.Pop()
	// The else clause is not an exception handler: pop the exceptLoop before
	// it, as tryExcept does, so an import there uses mode 0. The inTryElse
	// flag still makes validateLazyImport reject a lazy import there.
	savedTryElse := c.inTryElse
	c.inTryElse = true
	c.Label(orelse)
	c.Stmts(node.Orelse)
	c.inTryElse = savedTryElse
	c.Label(end)
}

// tryStar compiles an ast.TryStar.
func (c *compiler) tryStar(node *ast.TryStar) {
	if len(node.Finalbody) > 0 {
		c.tryStarFinally(node)
	} else {
		c.tryStarExcept(node)
	}
}

// annAssign compiles a PEP 526 variable annotation under PEP 649.
//
// The value, when present, is evaluated and assigned first, as CPython 3.15
// does. For a simple target (an unparenthesised Name, Simple == 1) in a
// module or class scope the annotation is NOT evaluated here: it was compiled
// into the block's __annotate__ function. The runtime conditionally executed
// annotation index is added to the module's __conditional_annotations__ set
// (all module annotations are guarded so a partially executed module reports
// only the annotations it reached, PEP 749), or to the class's hidden
// __conditional_annotations__ cell when the class has conditional annotations
// and this assignment is one of them. Unconditional class annotations need no
// index update.
//
// Function-local annotations are not stored and their annotation expression is
// never evaluated or compiled, matching CPython 3.15 (measured: `x: ann = val`
// in a function evaluates only val). A non-simple target (attribute,
// subscript, or parenthesized name) is assigned its value when present and its
// annotation is neither stored nor evaluated.
//
// A bare local annotation leaves the name local but emits no code, so an
// unbound read later goes through do_LOAD_FAST: CPython 3.15 raises
// UnboundLocalError while gpython raises NameError (the pre-existing FIXME at
// do_LOAD_FAST in internal/vm/eval.go).
func (c *compiler) annAssign(node *ast.AnnAssign) {
	stmtScope := c.SymTable.Type == symtable.ModuleBlock || c.SymTable.Type == symtable.ClassBlock

	// The value (if any) is assigned before the annotation index is recorded.
	if node.Value != nil {
		c.Expr(node.Value)
		c.Expr(node.Target)
	}

	// Nothing else to do for a function-local annotation or a non-simple target.
	if node.Simple != 1 || !stmtScope {
		return
	}

	if _, ok := node.Target.(*ast.Name); !ok {
		panic(fmt.Sprintf("compile: simple AnnAssign target is %T, not a Name", node.Target))
	}
	idx, ok := c.annotationIndex[node]
	if !ok {
		panic("compile: simple AnnAssign missing from the block's annotation table")
	}
	switch c.SymTable.Type {
	case symtable.ModuleBlock:
		c.NameOp("__conditional_annotations__", ast.Load)
		c.LoadConst(pytypes.Int(int64(idx)))
		c.OpArg(vm.SET_ADD, 1)
		c.Op(vm.POP_TOP)
	case symtable.ClassBlock:
		if !c.annotationEntries[idx].conditional {
			return
		}
		i := c.FindId("__conditional_annotations__", c.Code.Cellvars)
		if i < 0 {
			panic("compile: conditional class annotation without __conditional_annotations__ cellvar")
		}
		c.OpArg(vm.LOAD_DEREF, uint32(i))
		c.LoadConst(pytypes.Int(int64(idx)))
		c.OpArg(vm.SET_ADD, 1)
		c.Op(vm.POP_TOP)
	}
}

// Compile statements
func (c *compiler) Stmts(stmts []ast.Stmt) {
	for _, stmt := range stmts {
		c.Stmt(stmt)
	}
}

// Compile statement
func (c *compiler) Stmt(stmt ast.Stmt) {
	c.SetLineno(stmt)
	switch node := stmt.(type) {
	case *ast.FunctionDef:
		// Name          Identifier
		// Args          *Arguments
		// Body          []Stmt
		// DecoratorList []Expr
		// Returns       Expr
		// TypeParams    []TypeParam
		if len(node.TypeParams) > 0 {
			c.compileGenericFunc(stmt, node.Name, node.Args, node.DecoratorList, node.Returns, node.TypeParams)
		} else {
			c.compileFunc(compilerScopeFunction, stmt, node.Args, node.DecoratorList, node.Returns)
		}
		c.NameOp(string(node.Name), ast.Store)

	case *ast.AsyncFunctionDef:
		// Name          Identifier
		// Args          *Arguments
		// Body          []Stmt
		// DecoratorList []Expr
		// Returns       Expr
		// TypeParams    []TypeParam
		if len(node.TypeParams) > 0 {
			c.compileGenericFunc(stmt, node.Name, node.Args, node.DecoratorList, node.Returns, node.TypeParams)
		} else {
			c.compileFunc(compilerScopeFunction, stmt, node.Args, node.DecoratorList, node.Returns)
		}
		c.NameOp(string(node.Name), ast.Store)

	case *ast.ClassDef:
		// Name          Identifier
		// Bases         []Expr (a *Starred entry is a *base unpacking)
		// Keywords      []*Keyword (empty Arg is a **kw unpacking)
		// Body          []Stmt
		// DecoratorList []Expr
		// TypeParams    []TypeParam
		if len(node.TypeParams) > 0 {
			c.compileGenericClass(node)
			c.NameOp(string(node.Name), ast.Store)
		} else {
			c.class(stmt, node)
		}
	case *ast.TypeAlias:
		// Name       *Name
		// TypeParams []TypeParam
		// Value      Expr
		c.compileTypeAlias(node)
		c.NameOp(string(node.Name.Id), ast.Store)
	case *ast.Return:
		// Value Expr
		if c.SymTable.Type != symtable.FunctionBlock {
			c.panicSyntaxErrorf(node, "'return' outside function")
		}
		if c.inExceptStar() {
			c.panicSyntaxErrorf(node, exceptStarUnwindError)
		}
		if node.Value != nil {
			c.Expr(node.Value)
		} else {
			c.LoadConst(pytypes.None)
		}
		c.Op(vm.RETURN_VALUE)
	case *ast.Delete:
		// Targets []Expr
		c.Exprs(node.Targets)
	case *ast.Assign:
		// Targets []Expr
		// Value   Expr
		c.Expr(node.Value)
		for i, target := range node.Targets {
			if i != len(node.Targets)-1 {
				c.Op(vm.DUP_TOP)
			}
			c.Expr(target)
		}
	case *ast.AugAssign:
		// Target Expr
		// Op     OperatorNumber
		// Value  Expr
		setctx, ok := node.Target.(ast.SetCtxer)
		if !ok {
			panic("compile: can't set context in AugAssign")
		}
		// FIXME untidy modifying the ast temporarily!
		setctx.SetCtx(ast.AugLoad)
		c.Expr(node.Target)
		c.Expr(node.Value)
		var op vm.OpCode
		switch node.Op {
		case ast.Add:
			op = vm.INPLACE_ADD
		case ast.Sub:
			op = vm.INPLACE_SUBTRACT
		case ast.Mult:
			op = vm.INPLACE_MULTIPLY
		case ast.Div:
			op = vm.INPLACE_TRUE_DIVIDE
		case ast.Modulo:
			op = vm.INPLACE_MODULO
		case ast.Pow:
			op = vm.INPLACE_POWER
		case ast.LShift:
			op = vm.INPLACE_LSHIFT
		case ast.RShift:
			op = vm.INPLACE_RSHIFT
		case ast.BitOr:
			op = vm.INPLACE_OR
		case ast.BitXor:
			op = vm.INPLACE_XOR
		case ast.BitAnd:
			op = vm.INPLACE_AND
		case ast.FloorDiv:
			op = vm.INPLACE_FLOOR_DIVIDE
		default:
			panic("Unknown BinOp")
		}
		c.Op(op)
		setctx.SetCtx(ast.AugStore)
		c.Expr(node.Target)
	case *ast.AnnAssign:
		// Target     Expr
		// Annotation Expr
		// Value      Expr
		// Simple     int
		c.annAssign(node)
	case *ast.For:
		// Target Expr
		// Iter   Expr
		// Body   []Stmt
		// Orelse []Stmt
		endfor := new(Label)
		endpopblock := new(Label)
		c.Jump(vm.SETUP_LOOP, endpopblock)
		c.Expr(node.Iter)
		c.Op(vm.GET_ITER)
		forloop := c.NewLabel()
		c.loops.Push(loop{Start: forloop, End: endpopblock, Type: loopLoop})
		c.Jump(vm.FOR_ITER, endfor)
		c.Expr(node.Target)
		c.Stmts(node.Body)
		c.Jump(vm.JUMP_ABSOLUTE, forloop)
		c.Label(endfor)
		c.Op(vm.END_FOR)
		c.Op(vm.POP_BLOCK)
		c.loops.Pop()
		c.Stmts(node.Orelse)
		c.Label(endpopblock)
	case *ast.AsyncFor:
		// Target Expr
		// Iter   Expr
		// Body   []Stmt
		// Orelse []Stmt
		c.asyncFor(node)
	case *ast.While:
		// Test   Expr
		// Body   []Stmt
		// Orelse []Stmt
		endwhile := new(Label)
		endpopblock := new(Label)
		c.Jump(vm.SETUP_LOOP, endpopblock)
		while := c.NewLabel()
		c.loops.Push(loop{Start: while, End: endpopblock, Type: loopLoop})
		c.Expr(node.Test)
		c.Jump(vm.POP_JUMP_IF_FALSE, endwhile)
		c.Stmts(node.Body)
		c.Jump(vm.JUMP_ABSOLUTE, while)
		c.Label(endwhile)
		c.Op(vm.POP_BLOCK)
		c.loops.Pop()
		c.Stmts(node.Orelse)
		c.Label(endpopblock)
	case *ast.If:
		// Test   Expr
		// Body   []Stmt
		// Orelse []Stmt
		orelse := new(Label)
		endif := new(Label)
		c.Expr(node.Test)
		c.Jump(vm.POP_JUMP_IF_FALSE, orelse)
		c.Stmts(node.Body)
		// FIXME this puts a JUMP_FORWARD in when not
		// necessary (when no Orelse statements) but it
		// matches python3.4 (this is fixed in py3.5)
		c.Jump(vm.JUMP_FORWARD, endif)
		c.Label(orelse)
		c.Stmts(node.Orelse)
		c.Label(endif)
	case *ast.With:
		// Items []*WithItem
		// Body  []Stmt
		c.with(node, 0)
	case *ast.AsyncWith:
		// Items []*WithItem
		// Body  []Stmt
		c.asyncWith(node, 0)
	case *ast.Raise:
		// Exc   Expr
		// Cause Expr
		args := uint32(0)
		if node.Exc != nil {
			args++
			c.Expr(node.Exc)
			if node.Cause != nil {
				args++
				c.Expr(node.Cause)
			}
		}
		c.OpArg(vm.RAISE_VARARGS, args)
	case *ast.Try:
		// Body      []Stmt
		// Handlers  []*ExceptHandler
		// Orelse    []Stmt
		// Finalbody []Stmt
		c.try(node)
	case *ast.TryStar:
		// Body      []Stmt
		// Handlers  []*ExceptHandler
		// Orelse    []Stmt
		// Finalbody []Stmt
		c.tryStar(node)
	case *ast.Match:
		// Subject Expr
		// Cases   []*MatchCase
		c.compileMatch(node)
	case *ast.Assert:
		// Test Expr
		// Msg  Expr
		label := new(Label)
		c.Expr(node.Test)
		c.Jump(vm.POP_JUMP_IF_TRUE, label)
		c.OpArg(vm.LOAD_GLOBAL, c.Name("AssertionError"))
		if node.Msg != nil {
			c.Expr(node.Msg)
			c.OpArg(vm.CALL_FUNCTION, 1) // 1 positional, 0 keyword pair
		}
		c.OpArg(vm.RAISE_VARARGS, 1)
		c.Label(label)
	case *ast.Import:
		// Names []*Alias
		c.import_(node)
	case *ast.ImportFrom:
		// Module Identifier
		// Names  []*Alias
		// Level  int
		c.importFrom(node)
	case *ast.Global:
		// Names []Identifier
		// Implemented by symtable
	case *ast.Nonlocal:
		// Names []Identifier
		// Implemented by symtable
	case *ast.ExprStmt:
		// Value Expr
		if c.interactive && c.depth <= 1 {
			c.Expr(node.Value)
			c.Op(vm.PRINT_EXPR)
		} else {
			switch node.Value.(type) {
			case *ast.Str:
			case *ast.Num:
			default:
				c.Expr(node.Value)
				c.Op(vm.POP_TOP)
			}
		}
	case *ast.Pass:
		// Do nothing
	case *ast.Break:
		l := c.loops.Top()
		if l == nil {
			c.panicSyntaxErrorf(node, "'break' outside loop")
		}
		if c.exceptStarBetween() {
			c.panicSyntaxErrorf(node, exceptStarUnwindError)
		}
		c.Op(vm.BREAK_LOOP)
	case *ast.Continue:
		const loopError = "'continue' not properly in loop"
		const inFinallyError = "'continue' not supported inside 'finally' clause"
		l := c.loops.Top()
		if l == nil {
			c.panicSyntaxErrorf(node, loopError)
			panic("impossible")
		}
		if c.exceptStarBetween() {
			c.panicSyntaxErrorf(node, exceptStarUnwindError)
		}
		switch l.Type {
		case loopLoop:
			c.Jump(vm.JUMP_ABSOLUTE, l.Start)
		case exceptLoop, finallyTryLoop, withLoop:
			i := len(c.loops) - 2 // next loop out
			for ; i >= 0; i-- {
				l = &c.loops[i]
				if l.Type == loopLoop {
					break
				}
				// Prevent continue anywhere under a finally even if hidden in a sub-try or except.
				if l.Type == finallyEndLoop {
					c.panicSyntaxErrorf(node, inFinallyError)
				}
			}
			if i == -1 {
				c.panicSyntaxErrorf(node, loopError)
			}
			c.Jump(vm.CONTINUE_LOOP, l.Start)
		case finallyEndLoop:
			c.panicSyntaxErrorf(node, inFinallyError)
		default:
			panic("unknown loop type")
		}
	default:
		panic(fmt.Sprintf("Unknown StmtBase: %v", stmt))
	}
}

// Compile a NameOp
func (c *compiler) NameOp(name string, ctx ast.ExprContext) {
	// int op, scope;
	// Py_ssize_t arg;
	const (
		OP_FAST = iota
		OP_GLOBAL
		OP_DEREF
		OP_NAME
	)

	dict := &c.Code.Names
	// PyObject *mangled;
	/* XXX AugStore isn't used anywhere! */

	// FIXME mangled = _Py_Mangle(c.u.u_private, name);
	mangled := name

	if name == "None" || name == "True" || name == "False" {
		panic("NameOp: Can't compile None, True or False")
	}

	op := vm.OpCode(0)
	optype := OP_NAME
	scope := c.SymTable.GetScope(mangled)
	switch scope {
	case symtable.ScopeFree:
		dict = &c.Code.Freevars
		optype = OP_DEREF
	case symtable.ScopeCell:
		dict = &c.Code.Cellvars
		optype = OP_DEREF
	case symtable.ScopeLocal:
		if isFunctionLikeBlock(c.SymTable.Type) {
			optype = OP_FAST
		}
	case symtable.ScopeGlobalImplicit:
		if isFunctionLikeBlock(c.SymTable.Type) && c.SymTable.Unoptimized == 0 {
			optype = OP_GLOBAL
		}
		// A PEP 695 annotation scope nested in a class sees the class
		// namespace before module globals (CPython 3.15
		// LOAD_FROM_DICT_OR_GLOBALS).
		if c.SymTable.ClassDictScope && ctx == ast.Load {
			c.NameOp("__classdict__", ast.Load)
			c.OpArg(vm.LOAD_FROM_DICT_OR_GLOBALS, c.Name(ast.Identifier(mangled)))
			return
		}
	case symtable.ScopeGlobalExplicit:
		optype = OP_GLOBAL
	case symtable.ScopeInvalid:
		// scope can be unset
	default:
		panic(fmt.Sprintf("NameOp: Invalid scope %v for %q", scope, mangled))
	}

	/* XXX Leave assert here, but handle __doc__ and the like better */
	// FIXME assert(scope || PyUnicode_READ_CHAR(name, 0) == '_')

	switch optype {
	case OP_DEREF:
		switch ctx {
		case ast.Load, ast.AugLoad:
			if c.SymTable.Type == symtable.ClassBlock {
				op = vm.LOAD_CLASSDEREF
			} else {
				op = vm.LOAD_DEREF
			}
		case ast.Store, ast.AugStore:
			op = vm.STORE_DEREF
		case ast.Del:
			op = vm.DELETE_DEREF
		case ast.Param:
			panic("NameOp: param invalid for deref variable")
		default:
			panic("NameOp: ctx invalid for deref variable")
		}
	case OP_FAST:
		switch ctx {
		case ast.Load, ast.AugLoad:
			op = vm.LOAD_FAST
		case ast.Store, ast.AugStore:
			op = vm.STORE_FAST
		case ast.Del:
			op = vm.DELETE_FAST
		case ast.Param:
			panic("NameOp: param invalid for local variable")
		default:
			panic("NameOp: ctx invalid for local variable")
		}
		if c.compVarMap != nil {
			if mapped, ok := c.compVarMap[mangled]; ok {
				mangled = mapped
			}
		}
		dict = &c.Code.Varnames
	case OP_GLOBAL:
		switch ctx {
		case ast.Load, ast.AugLoad:
			op = vm.LOAD_GLOBAL
		case ast.Store, ast.AugStore:
			op = vm.STORE_GLOBAL
		case ast.Del:
			op = vm.DELETE_GLOBAL
		case ast.Param:
			panic("NameOp: param invalid for global variable")
		default:
			panic("NameOp: ctx invalid for global variable")
		}
	case OP_NAME:
		switch ctx {
		case ast.Load, ast.AugLoad:
			op = vm.LOAD_NAME
		case ast.Store, ast.AugStore:
			op = vm.STORE_NAME
		case ast.Del:
			op = vm.DELETE_NAME
		case ast.Param:
			panic("NameOp: param invalid for name variable")
		default:
			panic("NameOp: ctx invalid for name variable")
		}
	}
	if op == 0 {
		panic("NameOp: Op not set")
	}
	i := c.Index(mangled, dict)
	// using CellAndFreeVars in closures requires skipping Cellvars
	if scope == symtable.ScopeFree {
		i += uint32(len(c.Code.Cellvars))
	}
	c.OpArg(op, i)
}

// callHelper compiles a call whose callable and n leading positional
// arguments are already on the stack (class definitions use n=2 for the
// class body function and class name). Args and Keywords follow CPython
// 3.15's PEP 448 shape: a *Starred in Args is an iterable unpacking and a
// *Keyword with an empty Arg in Keywords is a ** mapping unpacking.
//
// Emission, kept as close to CPython 3.15 as gpython's opcode set allows:
//   - no unpacking and no keywords: CALL_FUNCTION with gpython's 3.4
//     encoding (unchanged, so simple-call code does not churn);
//   - no unpacking, named keywords: CALL_KW with the positional values, the
//     keyword values and the tuple of keyword names on the stack and the
//     total value count as the argument;
//   - any * or ** unpacking: CALL_FUNCTION_EX (argless) with the positional
//     arguments as a tuple and the keyword arguments as a StringDict built
//     with DICT_MERGE so a duplicate key raises TypeError.
//
// Deviation from CPython 3.15: CPython emits CALL for simple calls and
// CALL_KW for keyword calls (with a small-int argument); gpython keeps
// CALL_FUNCTION for simple calls. CPython loads the empty positional tuple
// and the keyword names as constants; gpython uses BUILD_TUPLE 0 for the
// empty tuple and LOAD_CONST for the names.
//
// Golden data note (hard requirement 3): internal/compile/compile_data_test.go records
// CPython 3.4 bytecode, where unpacking calls used CALL_FUNCTION_VAR,
// CALL_FUNCTION_KW and CALL_FUNCTION_VAR_KW and keyword calls used
// CALL_FUNCTION key/value pairs. The six unpacking-call cases, the keyword
// call cases (f(A=a), f(a, b, C=d, D=d)) and the class definition call cases
// with keyword arguments or *args/**kwargs (@d1 class Dummy(a,b,c=d) and
// @potato class A(...,*args,**kwargs)) now disagree with that golden data.
// The data is the oracle generated from CPython and is not regenerated from
// gpython; those failures are left recorded and need a test-only
// regeneration from CPython 3.15.
func (c *compiler) callHelper(n int, Args []ast.Expr, Keywords []*ast.Keyword) {
	duplicateDetector := make(map[ast.Identifier]struct{}, len(Keywords))
	var duplicate *ast.Keyword
	for _, kw := range Keywords {
		if kw.Arg == "" {
			continue
		}
		if _, found := duplicateDetector[kw.Arg]; found {
			if duplicate == nil {
				duplicate = kw
			}
		} else {
			duplicateDetector[kw.Arg] = struct{}{}
		}
	}
	if duplicate != nil {
		// Deviation from CPython 3.15: CPython's parse error is
		// "keyword argument repeated: <name>"; gpython's 3.4 wording has no
		// name suffix and is kept so the existing compile golden error case
		// ("f(a=1,a=2)") stays valid.
		c.panicSyntaxErrorf(duplicate, "keyword argument repeated")
	}

	hasStar := false
	for _, arg := range Args {
		if _, ok := arg.(*ast.Starred); ok {
			hasStar = true
			break
		}
	}
	hasKwUnpack := false
	for _, kw := range Keywords {
		if kw.Arg == "" {
			hasKwUnpack = true
			break
		}
	}

	if !hasStar && !hasKwUnpack {
		if len(Keywords) == 0 {
			c.Exprs(Args)
			c.OpArg(vm.CALL_FUNCTION, uint32(n+len(Args)))
			return
		}
		// CALL_KW: positional values, keyword values, then the names tuple.
		c.Exprs(Args)
		names := make(pytypes.Tuple, len(Keywords))
		for i, kw := range Keywords {
			names[i] = pytypes.String(kw.Arg)
			c.Expr(kw.Value)
		}
		c.LoadConst(names)
		c.OpArg(vm.CALL_KW, uint32(n+len(Args)+len(Keywords)))
		return
	}

	// CALL_FUNCTION_EX: first the positional-argument tuple.
	if hasStar {
		if n > 0 {
			// The n leading values are on the stack above the callable; gather
			// them into the argument list and append the remaining arguments.
			c.OpArg(vm.BUILD_LIST, uint32(n))
			c.appendCallListItems(Args)
		} else {
			leading := 0
			for leading < len(Args) {
				if _, ok := Args[leading].(*ast.Starred); ok {
					break
				}
				leading++
			}
			c.Exprs(Args[:leading])
			c.OpArg(vm.BUILD_LIST, uint32(leading))
			c.appendCallListItems(Args[leading:])
		}
		c.Op(vm.LIST_TO_TUPLE)
	} else {
		c.Exprs(Args)
		c.OpArg(vm.BUILD_TUPLE, uint32(n+len(Args)))
	}

	// Then the keyword mapping.
	if len(Keywords) == 0 {
		c.OpArg(vm.BUILD_MAP, 0)
	} else if !hasKwUnpack {
		c.OpArg(vm.BUILD_MAP, 0)
		for _, kw := range Keywords {
			c.Expr(kw.Value)
			c.LoadConst(pytypes.String(kw.Arg))
			c.Op(vm.STORE_MAP)
		}
	} else {
		c.OpArg(vm.BUILD_MAP, 0)
		for i := 0; i < len(Keywords); {
			if Keywords[i].Arg == "" {
				c.Expr(Keywords[i].Value)
				c.OpArg(vm.DICT_MERGE, 1)
				i++
				continue
			}
			// A run of named keywords becomes a temporary map merged with
			// DICT_MERGE, so it is duplicate-checked against any ** mapping
			// already merged and against later ** mappings.
			c.OpArg(vm.BUILD_MAP, 0)
			for i < len(Keywords) && Keywords[i].Arg != "" {
				c.Expr(Keywords[i].Value)
				c.LoadConst(pytypes.String(Keywords[i].Arg))
				c.Op(vm.STORE_MAP)
				i++
			}
			c.OpArg(vm.DICT_MERGE, 1)
		}
	}
	c.Op(vm.CALL_FUNCTION_EX)
}

// appendCallListItems extends the list on top of the stack with args in
// order, using LIST_EXTEND for a *Starred argument and LIST_APPEND for a
// plain one. The list is at TOS before each argument is evaluated and is
// left at TOS afterwards.
func (c *compiler) appendCallListItems(args []ast.Expr) {
	for _, arg := range args {
		if star, ok := arg.(*ast.Starred); ok {
			c.Expr(star.Value)
			c.OpArg(vm.LIST_EXTEND, 1)
		} else {
			c.Expr(arg)
			c.OpArg(vm.LIST_APPEND, 1)
		}
	}
}

/*
	List and set comprehensions and generator expressions work by creating a

nested function to perform the actual iteration. This means that the
iteration variables don't leak into the current scope.
The defined function is called immediately following its definition, with the
result of that call being the result of the expression.
The LC/SC version returns the populated container, while the GE version is
flagged in symtable.c as a generator, so it returns the generator object
when the function is called.
This code *knows* that the loop cannot contain break, continue, or return,
so it cheats and skips the SETUP_LOOP/POP_BLOCK steps used in normal loops.

Possible cleanups:
  - iterate over the generator sequence instead of using recursion
*/
func (c *compiler) comprehensionGenerator(generators []ast.Comprehension, gen_index int, elt ast.Expr, val ast.Expr, Ast ast.Ast) {
	// generate code for the iterator, then each of the ifs,
	// and then write to the element
	start := new(Label)
	skip := new(Label)
	anchor := new(Label)
	gen := generators[gen_index]
	if gen_index == 0 {
		/* Receive outermost iter as an implicit argument */
		c.Code.Argcount = 1
		c.OpArg(vm.LOAD_FAST, 0)
		if gen.IsAsync != 0 {
			c.Op(vm.GET_AITER)
		}
	} else {
		/* Sub-iter - calculate on the fly */
		c.Expr(gen.Iter)
		if gen.IsAsync != 0 {
			c.Op(vm.GET_AITER)
		} else {
			c.Op(vm.GET_ITER)
		}
	}
	isAsync := gen.IsAsync != 0
	c.Label(start)
	if isAsync {
		handler := new(Label)
		// Rebind start to the exception handler target: every iteration
		// raises SETUP_EXCEPT over GET_ANEXT plus its await loop, so an
		// exception before the next item reaches END_ASYNC_FOR.
		c.Jump(vm.SETUP_EXCEPT, handler)
		c.Op(vm.GET_ANEXT)
		c.emitAwait(0)
		c.Op(vm.POP_BLOCK)
		c.Expr(gen.Target)

		/* XXX this needs to be cleaned up...a lot! */
		for _, e := range gen.Ifs {
			c.Expr(e)
			c.Jump(vm.POP_JUMP_IF_FALSE, start)
		}

		gen_index++
		if gen_index < len(generators) {
			c.comprehensionGenerator(generators, gen_index, elt, val, Ast)
		}

		/* only append after the last for generator */
		if gen_index >= len(generators) {
			/* comprehension specific code */
			switch Ast.(type) {
			case *ast.GeneratorExp:
				c.Expr(elt)
				if c.SymTable.Coroutine {
					c.Op(vm.ASYNC_GEN_WRAP)
				}
				c.Op(vm.YIELD_VALUE)
				c.Op(vm.POP_TOP)
			case *ast.ListComp:
				c.Expr(elt)
				c.OpArg(vm.LIST_APPEND, uint32(gen_index+1))
			case *ast.SetComp:
				c.Expr(elt)
				c.OpArg(vm.SET_ADD, uint32(gen_index+1))
			case *ast.DictComp:
				// With 'd[k] = v', v is evaluated before k, so we do the same.
				c.Expr(val)
				c.Expr(elt)
				c.OpArg(vm.MAP_ADD, uint32(gen_index+1))
			default:
				panic(fmt.Sprintf("unknown comprehension %v", Ast))
			}
			c.Label(skip)
		}
		c.Jump(vm.JUMP_ABSOLUTE, start)
		c.Label(handler)
		c.Op(vm.END_ASYNC_FOR)
		return
	}
	c.Jump(vm.FOR_ITER, anchor)
	c.Expr(gen.Target)

	/* XXX this needs to be cleaned up...a lot! */
	for _, e := range gen.Ifs {
		c.Expr(e)
		c.Jump(vm.POP_JUMP_IF_FALSE, start)
	}

	gen_index++
	if gen_index < len(generators) {
		c.comprehensionGenerator(generators, gen_index, elt, val, Ast)
	}

	/* only append after the last for generator */
	if gen_index >= len(generators) {
		/* comprehension specific code */
		switch Ast.(type) {
		case *ast.GeneratorExp:
			c.Expr(elt)
			if c.SymTable.Coroutine {
				c.Op(vm.ASYNC_GEN_WRAP)
			}
			c.Op(vm.YIELD_VALUE)
			c.Op(vm.POP_TOP)
		case *ast.ListComp:
			c.Expr(elt)
			c.OpArg(vm.LIST_APPEND, uint32(gen_index+1))
		case *ast.SetComp:
			c.Expr(elt)
			c.OpArg(vm.SET_ADD, uint32(gen_index+1))
		case *ast.DictComp:
			// With 'd[k] = v', v is evaluated before k, so we do the same.
			c.Expr(val)
			c.Expr(elt)
			c.OpArg(vm.MAP_ADD, uint32(gen_index+1))
		default:
			panic(fmt.Sprintf("unknown comprehension %v", Ast))
		}
		c.Label(skip)
	}
	c.Jump(vm.JUMP_ABSOLUTE, start)
	c.Label(anchor)
	c.Op(vm.END_FOR)
}

// newHiddenVar returns a fresh hidden fast-local name for the current code
// object, appending "kind" and the logical name to a name that cannot be a
// Python identifier. The name is recorded in Code.HiddenVarnames so
// Frame.FastToLocals and Frame.LocalsToFast never expose it through locals().
func (c *compiler) newHiddenVar(kind, logical string) string {
	c.hiddenID++
	name := fmt.Sprintf("<%s>%s#%d", kind, logical, c.hiddenID)
	if c.Code.HiddenVarnames == nil {
		c.Code.HiddenVarnames = make(map[string]bool)
	}
	c.Code.HiddenVarnames[name] = true
	return name
}

// collectCompTargetNames appends every name bound by a comprehension target
// expression to names, in source order and without duplicates.
func collectCompTargetNames(expr ast.Expr, names *[]string, seen map[string]bool) {
	switch node := expr.(type) {
	case *ast.Name:
		name := string(node.Id)
		if !seen[name] {
			seen[name] = true
			*names = append(*names, name)
		}
	case *ast.Tuple:
		for _, elt := range node.Elts {
			collectCompTargetNames(elt, names, seen)
		}
	case *ast.List:
		for _, elt := range node.Elts {
			collectCompTargetNames(elt, names, seen)
		}
	case *ast.Starred:
		collectCompTargetNames(node.Value, names, seen)
	}
}

// comprehensionKind selects the container operation an inlined comprehension
// builds.
type comprehensionKind uint8

const (
	compList comprehensionKind = iota
	compSet
	compDict
)

// inlinedComprehension compiles a list, set or dict comprehension inline in the
// enclosing code object (PEP 709, phase 23), matching CPython 3.15.2's
// observable behaviour:
//
//   - the outermost iterable is evaluated once, in the enclosing scope, before
//     any iteration local is touched;
//   - every name bound by a target is saved with LOAD_FAST_AND_CLEAR into a
//     hidden temporary fast local and cleared, and restored after the loop (or
//     from a SETUP_FINALLY cleanup handler when the comprehension raises);
//   - no nested <listcomp>/<setcomp>/<dictcomp> code object or frame is
//     created;
//   - at module or class scope the iteration names live only in hidden fast
//     locals of the enclosing code object, so they never enter the module or
//     class namespace;
//   - the container stays on the stack below the active iterators, and each
//     loop's FOR_ITER/END_FOR pair pops the iterator on exhaustion.
//
// The comprehension keeps a detached lexical symbol-table scope (comp, found
// through LookupChild) for resolving its body names; comp's scopes are filled
// from the enclosing scope with ResolveInlinedComprehension and the compiler
// switches c.SymTable to it while emitting the body. Generator expressions are
// not compiled here: they remain nested generator functions.
func (c *compiler) inlinedComprehension(expr ast.Expr, generators []ast.Comprehension, elt, val ast.Expr, kind comprehensionKind) {
	comp := c.SymTable.FindChild(expr)
	if comp == nil {
		panic(fmt.Sprintf("compile: no symtable for inlined comprehension %v", expr))
	}
	comp.ResolveInlinedComprehension(c.SymTable)

	outermost := generators[0]
	c.Expr(outermost.Iter)

	var names []string
	seen := make(map[string]bool)
	for _, gen := range generators {
		collectCompTargetNames(gen.Target, &names, seen)
	}

	// At module and class scope names live in the locals dict, so the
	// iteration variables need hidden fast locals of this code object. In a
	// function-like code object they use the real local slots (restored
	// afterwards), matching CPython 3.15's co_varnames.
	storageHidden := c.scopeType == compilerScopeModule || c.scopeType == compilerScopeClass
	bodyMap := make(map[string]string, len(c.compVarMap)+len(names))
	for k, v := range c.compVarMap {
		bodyMap[k] = v
	}
	type inlineTarget struct {
		storage string
		temp    string
	}
	targets := make([]inlineTarget, 0, len(names))
	for _, name := range names {
		storage := name
		if storageHidden {
			storage = c.newHiddenVar("comp", name)
			bodyMap[name] = storage
		}
		targets = append(targets, inlineTarget{storage: storage, temp: c.newHiddenVar("save", name)})
	}

	// Save and clear each iteration local into a hidden temporary fast local
	// that stays restored even when the comprehension raises.
	for _, t := range targets {
		c.OpArg(vm.LOAD_FAST_AND_CLEAR, c.Index(t.storage, &c.Code.Varnames))
		c.OpArg(vm.STORE_FAST, c.Index(t.temp, &c.Code.Varnames))
	}

	cleanup := new(Label)
	end := new(Label)
	c.Jump(vm.SETUP_FINALLY, cleanup)
	if outermost.IsAsync != 0 {
		c.Op(vm.GET_AITER)
	} else {
		c.Op(vm.GET_ITER)
	}
	switch kind {
	case compList:
		c.OpArg(vm.BUILD_LIST, 0)
	case compSet:
		c.OpArg(vm.BUILD_SET, 0)
	case compDict:
		c.OpArg(vm.BUILD_MAP, 0)
	default:
		panic("compile: unknown comprehension kind")
	}
	c.Op(vm.ROT_TWO)

	oldSym := c.SymTable
	oldMap := c.compVarMap
	c.SymTable = comp
	c.compVarMap = bodyMap
	c.comprehensionGeneratorInline(generators, 0, elt, val, kind)
	c.SymTable = oldSym
	c.compVarMap = oldMap

	restoreTargets := func() {
		for _, t := range targets {
			c.OpArg(vm.LOAD_FAST_AND_CLEAR, c.Index(t.temp, &c.Code.Varnames))
			// FIXME phase 23: the restore uses STORE_FAST on the storage
			// name. That is exact for ordinary locals and for the hidden
			// module/class slots, but a function iteration variable that is
			// also a cell (captured by a lambda inside the comprehension) is
			// stored through STORE_DEREF in the loop and its previous value
			// is not restored here; see the FIXME in
			// symtable.ResolveInlinedComprehension for the measured case.
			c.OpArg(vm.STORE_FAST, c.Index(t.storage, &c.Code.Varnames))
		}
	}
	c.Op(vm.POP_BLOCK)
	restoreTargets()
	c.Jump(vm.JUMP_FORWARD, end)
	c.Label(cleanup)
	restoreTargets()
	c.Op(vm.END_FINALLY)
	c.Label(end)
}

// comprehensionGeneratorInline emits the loops of an inlined comprehension.
// The container and the outermost iterator are already on the stack when it is
// called (the iterator on top of the container). Nested generators push their
// own iterator above the enclosing ones, so the container stays at the depth
// used by LIST_APPEND/SET_ADD/MAP_ADD and the inner anchor's END_FOR pops only
// the inner iterator.
func (c *compiler) comprehensionGeneratorInline(generators []ast.Comprehension, genIndex int, elt, val ast.Expr, kind comprehensionKind) {
	start := new(Label)
	anchor := new(Label)
	gen := generators[genIndex]
	if genIndex != 0 {
		// Sub-iterable evaluated inside the comprehension scope so it can see
		// the enclosing iteration variables.
		c.Expr(gen.Iter)
		if gen.IsAsync != 0 {
			c.Op(vm.GET_AITER)
		} else {
			c.Op(vm.GET_ITER)
		}
	}
	isAsync := gen.IsAsync != 0
	c.Label(start)
	if isAsync {
		handler := new(Label)
		c.Jump(vm.SETUP_EXCEPT, handler)
		c.Op(vm.GET_ANEXT)
		c.emitAwait(0)
		c.Op(vm.POP_BLOCK)
		c.Expr(gen.Target)
		for _, e := range gen.Ifs {
			c.Expr(e)
			c.Jump(vm.POP_JUMP_IF_FALSE, start)
		}
		next := genIndex + 1
		if next < len(generators) {
			c.comprehensionGeneratorInline(generators, next, elt, val, kind)
		}
		if next >= len(generators) {
			switch kind {
			case compList:
				c.Expr(elt)
				c.OpArg(vm.LIST_APPEND, uint32(next+1))
			case compSet:
				c.Expr(elt)
				c.OpArg(vm.SET_ADD, uint32(next+1))
			case compDict:
				// With 'd[k] = v', v is evaluated before k, as CPython 3.15 does.
				c.Expr(val)
				c.Expr(elt)
				c.OpArg(vm.MAP_ADD, uint32(next+1))
			default:
				panic("compile: unknown comprehension kind")
			}
		}
		c.Jump(vm.JUMP_ABSOLUTE, start)
		c.Label(handler)
		c.Op(vm.END_ASYNC_FOR)
		return
	}
	c.Jump(vm.FOR_ITER, anchor)
	c.Expr(gen.Target)
	for _, e := range gen.Ifs {
		c.Expr(e)
		c.Jump(vm.POP_JUMP_IF_FALSE, start)
	}

	next := genIndex + 1
	if next < len(generators) {
		c.comprehensionGeneratorInline(generators, next, elt, val, kind)
	}
	if next >= len(generators) {
		switch kind {
		case compList:
			c.Expr(elt)
			c.OpArg(vm.LIST_APPEND, uint32(next+1))
		case compSet:
			c.Expr(elt)
			c.OpArg(vm.SET_ADD, uint32(next+1))
		case compDict:
			// With 'd[k] = v', v is evaluated before k, as CPython 3.15 does.
			c.Expr(val)
			c.Expr(elt)
			c.OpArg(vm.MAP_ADD, uint32(next+1))
		default:
			panic("compile: unknown comprehension kind")
		}
	}
	c.Jump(vm.JUMP_ABSOLUTE, start)
	c.Label(anchor)
	c.Op(vm.END_FOR)
}

// Compile a comprehension
func (c *compiler) comprehension(expr ast.Expr, generators []ast.Comprehension) {
	newC := c.newCompilerScope(compilerScopeComprehension, expr, "")
	c.makeClosure(newC.Code, 0, newC, newC.Code.Name)
	outermost_iter := generators[0].Iter
	c.Expr(outermost_iter)
	// A synchronous generator expression receives the legacy iterator for its
	// outermost iterable; an asynchronous one receives the raw async iterable
	// and converts it with GET_AITER inside its own frame.
	if generators[0].IsAsync == 0 {
		c.Op(vm.GET_ITER)
	}
	c.OpArg(vm.CALL_FUNCTION, 1)
}

// Compile a tuple or a list. For a Load context with a *Starred element,
// PEP 448 semantics build a list with LIST_EXTEND/LIST_APPEND and convert a
// tuple with LIST_TO_TUPLE; without unpacking the cheaper BUILD_TUPLE or
// BUILD_LIST form is kept unchanged. A Store context emits UNPACK_EX and
// rewrites the single Starred target into its value, as in Python 3.4.
func (c *compiler) tupleOrList(op vm.OpCode, ctx ast.ExprContext, elts []ast.Expr) {
	const INT_MAX = 0x7FFFFFFF
	n := len(elts)
	if ctx == ast.Store {
		seen_star := false
		for i, elt := range elts {
			starred, isStarred := elt.(*ast.Starred)
			if isStarred && !seen_star {
				if i >= (1<<8) || n-i-1 >= (INT_MAX>>8) {
					c.panicSyntaxErrorf(elt, "too many expressions in star-unpacking assignment")
				}
				c.OpArg(vm.UNPACK_EX, uint32((i + ((n - i - 1) << 8))))
				seen_star = true
				// FIXME Overwrite the starred element
				elts[i] = starred.Value
			} else if isStarred {
				// CPython 3.15's wording; the 3.4 golden case
				// "a, *b, *c = t" recorded "two starred expressions in
				// assignment" and now disagrees (oracle data is not
				// regenerated from gpython).
				c.panicSyntaxErrorf(elt, "multiple starred expressions in assignment")
			}
		}
		if !seen_star {
			c.OpArg(vm.UNPACK_SEQUENCE, uint32(n))
		}
	}
	if ctx == ast.Load && hasStarredElement(elts) {
		c.sequenceWithStar(elts)
		if op == vm.BUILD_TUPLE {
			c.Op(vm.LIST_TO_TUPLE)
		}
		return
	}
	c.Exprs(elts)
	if ctx == ast.Load {
		c.OpArg(op, uint32(n))
	}
}

// hasStarredElement reports whether elts contains a *Starred expression.
func hasStarredElement(elts []ast.Expr) bool {
	for _, elt := range elts {
		if _, ok := elt.(*ast.Starred); ok {
			return true
		}
	}
	return false
}

// sequenceWithStar builds a list on the stack from elts using PEP 448
// unpacking: the leading plain elements use BUILD_LIST, a *Starred element
// uses LIST_EXTEND and a following plain element uses LIST_APPEND. The list
// is left on top of the stack.
func (c *compiler) sequenceWithStar(elts []ast.Expr) {
	leading := 0
	for leading < len(elts) {
		if _, ok := elts[leading].(*ast.Starred); ok {
			break
		}
		leading++
	}
	c.Exprs(elts[:leading])
	c.OpArg(vm.BUILD_LIST, uint32(leading))
	c.appendCallListItems(elts[leading:])
}

// compile a subscript
func (c *compiler) subscript(kind string, ctx ast.ExprContext) {
	switch ctx {
	case ast.AugLoad:
		c.Op(vm.DUP_TOP_TWO)
		c.Op(vm.BINARY_SUBSCR)
	case ast.Load:
		c.Op(vm.BINARY_SUBSCR)
	case ast.AugStore:
		c.Op(vm.ROT_THREE)
		c.Op(vm.STORE_SUBSCR)
	case ast.Store:
		c.Op(vm.STORE_SUBSCR)
	case ast.Del:
		c.Op(vm.DELETE_SUBSCR)
	case ast.Param:
		panic(fmt.Sprintf("invalid %v kind %v in subscript", kind, ctx))
	}
}

// build the slice
func (c *compiler) buildSlice(slice *ast.Slice, ctx ast.ExprContext) {
	n := uint32(2)

	/* only handles the cases where BUILD_SLICE is emitted */
	if slice.Lower != nil {
		c.Expr(slice.Lower)
	} else {
		c.LoadConst(pytypes.None)
	}

	if slice.Upper != nil {
		c.Expr(slice.Upper)
	} else {
		c.LoadConst(pytypes.None)
	}

	if slice.Step != nil {
		n++
		c.Expr(slice.Step)
	}
	c.OpArg(vm.BUILD_SLICE, n)
}

// compile a nested slice
func (c *compiler) nestedSlice(s ast.Slicer, ctx ast.ExprContext) {
	switch node := s.(type) {
	case *ast.Slice:
		c.buildSlice(node, ctx)
	case *ast.Index:
		c.Expr(node.Value)
	case *ast.ExtSlice:
		panic("extended slice invalid in nested slice")
	default:
		panic("nestedSlice: unknown type")
	}
}

// Compile a slice. Starred subscript dimensions (PEP 646 / CPython 3.11+,
// accepted by the 3.15 oracle) build a tuple with LIST_EXTEND/LIST_APPEND
// and LIST_TO_TUPLE; a slice without starred dimensions keeps the 3.4
// BUILD_TUPLE bytecode.
func (c *compiler) slice(s ast.Slicer, ctx ast.ExprContext) {
	kindname := ""
	switch node := s.(type) {
	case *ast.Index:
		kindname = "index"
		if ctx != ast.AugStore {
			if star, ok := node.Value.(*ast.Starred); ok {
				// Defensive: the parser wraps a single starred dimension in a
				// Tuple, but a hand-built Index(Starred) still means x[*a].
				c.OpArg(vm.BUILD_LIST, 0)
				c.Expr(star.Value)
				c.OpArg(vm.LIST_EXTEND, 1)
				c.Op(vm.LIST_TO_TUPLE)
			} else {
				c.Expr(node.Value)
			}
		}
	case *ast.Slice:
		kindname = "slice"
		if ctx != ast.AugStore {
			c.buildSlice(node, ctx)
		}
	case *ast.ExtSlice:
		kindname = "extended slice"
		if ctx != ast.AugStore {
			hasStar := false
			for _, sub := range node.Dims {
				if idx, ok := sub.(*ast.Index); ok {
					if _, ok := idx.Value.(*ast.Starred); ok {
						hasStar = true
						break
					}
				}
			}
			if hasStar {
				c.OpArg(vm.BUILD_LIST, 0)
				for _, sub := range node.Dims {
					if idx, ok := sub.(*ast.Index); ok {
						if star, ok := idx.Value.(*ast.Starred); ok {
							c.Expr(star.Value)
							c.OpArg(vm.LIST_EXTEND, 1)
							continue
						}
					}
					c.nestedSlice(sub, ctx)
					c.OpArg(vm.LIST_APPEND, 1)
				}
				c.Op(vm.LIST_TO_TUPLE)
			} else {
				for _, sub := range node.Dims {
					c.nestedSlice(sub, ctx)
				}
				c.OpArg(vm.BUILD_TUPLE, uint32(len(node.Dims)))
			}
		}
	default:
		panic(fmt.Sprintf("invalid subscript kind %T", s))
	}
	c.subscript(kindname, ctx)
}

// Compile expressions
func (c *compiler) Exprs(exprs []ast.Expr) {
	for _, expr := range exprs {
		c.Expr(expr)
	}
}

// conversionArg maps an f-string FormattedValue or t-string Interpolation
// conversion code (the ASCII value of 's', 'r' or 'a') to CPython 3.15's
// CONVERT_VALUE and BUILD_INTERPOLATION conversion codes (1 for str, 2 for
// repr, 3 for ascii).
func conversionArg(conv int) uint32 {
	switch conv {
	case int('s'):
		return 1
	case int('r'):
		return 2
	case int('a'):
		return 3
	default:
		panic(fmt.Sprintf("compile: unknown conversion %d", conv))
	}
}

// joinedStr compiles an f-string JoinedStr node. Each *ast.Str piece loads a
// constant; each *FormattedValue compiles its expression, optional
// CONVERT_VALUE and format spec. CPython 3.15 only emits BUILD_STRING when
// there is more than one piece (FORMAT_SIMPLE/FORMAT_WITH_SPEC already return
// a string for a lone formatted value), and an empty f-string loads ”.
//
// Deviation from CPython 3.15: the empty f-string and an empty format spec
// use LOAD_CONST ” where CPython 3.15 uses LOAD_COMMON_CONSTANT 8; gpython
// does not define LOAD_COMMON_CONSTANT (the spec makes it optional).
func (c *compiler) joinedStr(node *ast.JoinedStr) {
	values := node.Values
	if len(values) == 0 {
		c.LoadConst(pytypes.String(""))
		return
	}
	for _, value := range values {
		switch v := value.(type) {
		case *ast.Str:
			c.LoadConst(v.S)
		case *ast.FormattedValue:
			c.formattedValue(v)
		case *ast.JoinedStr:
			c.joinedStr(v)
		default:
			panic(fmt.Sprintf("compile: invalid JoinedStr value %T", value))
		}
	}
	if len(values) > 1 {
		c.OpArg(vm.BUILD_STRING, uint32(len(values)))
	}
}

// namedExpr compiles a PEP 572 assignment expression. CPython 3.15 evaluates
// the value, copies it with COPY 1, stores it into the target and leaves the
// value on the stack. gpython has no COPY opcode yet and uses its existing
// DUP_TOP for the duplicate; the emitted sequence is the same shape and uses
// no new opcode, so the phase 17 stub table is unchanged.
//
// The target is a Name; NameOp chooses STORE_FAST in an ordinary function,
// STORE_DEREF when a comprehension binds an enclosing function's cell,
// STORE_GLOBAL for a module-level comprehension binding (CPython 3.15's
// pre-3.12 shape; phase 23 inlining changes the bytecode shape) and
// STORE_NAME at module/class scope. A hand-built AST with a non-Name target is
// rejected with CPython 3.15's "cannot use assignment expressions with
// <kind>" syntax error rather than panicking.
func (c *compiler) namedExpr(node *ast.NamedExpr) {
	target, ok := node.Target.(*ast.Name)
	if !ok {
		c.panicSyntaxErrorf(node, "cannot use assignment expressions with %T", node.Target)
		return
	}
	c.Expr(node.Value)
	c.Op(vm.DUP_TOP)
	c.NameOp(string(target.Id), ast.Store)
}

// formattedValue compiles one FormattedValue replacement field. The order
// matches CPython 3.15: value, CONVERT_VALUE if requested, format spec if
// present, then FORMAT_WITH_SPEC or FORMAT_SIMPLE.
func (c *compiler) formattedValue(node *ast.FormattedValue) {
	c.Expr(node.Value)
	if node.Conversion != -1 {
		c.OpArg(vm.CONVERT_VALUE, conversionArg(node.Conversion))
	}
	if node.FormatSpec != nil {
		c.Expr(node.FormatSpec)
		c.Op(vm.FORMAT_WITH_SPEC)
	} else {
		c.Op(vm.FORMAT_SIMPLE)
	}
}

// Compile and expression
func (c *compiler) Expr(expr ast.Expr) {
	c.SetLineno(expr)
	switch node := expr.(type) {
	case *ast.BoolOp:
		// Op     BoolOpNumber
		// Values []Expr
		var op vm.OpCode
		switch node.Op {
		case ast.And:
			op = vm.JUMP_IF_FALSE_OR_POP
		case ast.Or:
			op = vm.JUMP_IF_TRUE_OR_POP
		default:
			panic("Unknown BoolOp")
		}
		label := new(Label)
		for i, e := range node.Values {
			c.Expr(e)
			if i != len(node.Values)-1 {
				c.Jump(op, label)
			}
		}
		c.Label(label)
	case *ast.BinOp:
		// Left  Expr
		// Op    OperatorNumber
		// Right Expr
		c.Expr(node.Left)
		c.Expr(node.Right)
		var op vm.OpCode
		switch node.Op {
		case ast.Add:
			op = vm.BINARY_ADD
		case ast.Sub:
			op = vm.BINARY_SUBTRACT
		case ast.Mult:
			op = vm.BINARY_MULTIPLY
		case ast.Div:
			op = vm.BINARY_TRUE_DIVIDE
		case ast.Modulo:
			op = vm.BINARY_MODULO
		case ast.Pow:
			op = vm.BINARY_POWER
		case ast.LShift:
			op = vm.BINARY_LSHIFT
		case ast.RShift:
			op = vm.BINARY_RSHIFT
		case ast.BitOr:
			op = vm.BINARY_OR
		case ast.BitXor:
			op = vm.BINARY_XOR
		case ast.BitAnd:
			op = vm.BINARY_AND
		case ast.FloorDiv:
			op = vm.BINARY_FLOOR_DIVIDE
		default:
			panic("Unknown BinOp")
		}
		c.Op(op)
	case *ast.UnaryOp:
		// Op      UnaryOpNumber
		// Operand Expr
		c.Expr(node.Operand)
		var op vm.OpCode
		switch node.Op {
		case ast.Invert:
			op = vm.UNARY_INVERT
		case ast.Not:
			op = vm.UNARY_NOT
		case ast.UAdd:
			op = vm.UNARY_POSITIVE
		case ast.USub:
			op = vm.UNARY_NEGATIVE
		default:
			panic("Unknown UnaryOp")
		}
		c.Op(op)
	case *ast.Lambda:
		// Args *Arguments
		// Body Expr
		// newC := Compiler
		c.compileFunc(compilerScopeLambda, expr, node.Args, nil, nil)
	case *ast.IfExp:
		// Test   Expr
		// Body   Expr
		// Orelse Expr
		elseBranch := new(Label)
		endifBranch := new(Label)
		c.Expr(node.Test)
		c.Jump(vm.POP_JUMP_IF_FALSE, elseBranch)
		c.Expr(node.Body)
		c.Jump(vm.JUMP_FORWARD, endifBranch)
		c.Label(elseBranch)
		c.Expr(node.Orelse)
		c.Label(endifBranch)
	case *ast.Dict:
		// Keys   []Expr (nil is a ** mapping unpacking)
		// Values []Expr
		n := len(node.Keys)
		if n != len(node.Values) {
			panic("compile: Dict keys and values differing sizes")
		}
		hasUnpack := false
		for _, key := range node.Keys {
			if key == nil {
				hasUnpack = true
				break
			}
		}
		if !hasUnpack {
			c.OpArg(vm.BUILD_MAP, uint32(n))
			for i := range node.Keys {
				c.Expr(node.Values[i])
				c.Expr(node.Keys[i])
				c.Op(vm.STORE_MAP)
			}
			return
		}
		// PEP 448 dict display: build the leading explicit pairs into the map,
		// then update with each ** mapping in source order using DICT_UPDATE
		// (later keys overwrite earlier ones, as CPython 3.15 does).
		leading := 0
		for leading < n && node.Keys[leading] != nil {
			leading++
		}
		c.OpArg(vm.BUILD_MAP, uint32(leading))
		for i := 0; i < leading; i++ {
			c.Expr(node.Values[i])
			c.Expr(node.Keys[i])
			c.Op(vm.STORE_MAP)
		}
		for i := leading; i < n; i++ {
			if node.Keys[i] == nil {
				c.Expr(node.Values[i])
				c.OpArg(vm.DICT_UPDATE, 1)
			} else {
				c.Expr(node.Values[i])
				c.Expr(node.Keys[i])
				c.Op(vm.STORE_MAP)
			}
		}
	case *ast.Set:
		// Elts []Expr; a *Starred element is a PEP 448 set unpacking.
		if !hasStarredElement(node.Elts) {
			c.Exprs(node.Elts)
			c.OpArg(vm.BUILD_SET, uint32(len(node.Elts)))
			return
		}
		leading := 0
		for leading < len(node.Elts) {
			if _, ok := node.Elts[leading].(*ast.Starred); ok {
				break
			}
			leading++
		}
		c.Exprs(node.Elts[:leading])
		c.OpArg(vm.BUILD_SET, uint32(leading))
		for _, elt := range node.Elts[leading:] {
			if star, ok := elt.(*ast.Starred); ok {
				c.Expr(star.Value)
				c.OpArg(vm.SET_UPDATE, 1)
			} else {
				c.Expr(elt)
				c.OpArg(vm.SET_ADD, 1)
			}
		}
	case *ast.ListComp:
		// Elt        Expr
		// Generators []Comprehension
		c.inlinedComprehension(expr, node.Generators, node.Elt, nil, compList)
	case *ast.SetComp:
		// Elt        Expr
		// Generators []Comprehension
		c.inlinedComprehension(expr, node.Generators, node.Elt, nil, compSet)
	case *ast.DictComp:
		// Key        Expr
		// Value      Expr
		// Generators []Comprehension
		c.inlinedComprehension(expr, node.Generators, node.Key, node.Value, compDict)
	case *ast.GeneratorExp:
		// Elt        Expr
		// Generators []Comprehension
		c.comprehension(expr, node.Generators)
	case *ast.Yield:
		// Value Expr
		if c.SymTable.Type != symtable.FunctionBlock {
			c.panicSyntaxErrorf(node, "'yield' outside function")
		}
		if node.Value != nil {
			c.Expr(node.Value)
		} else {
			c.LoadConst(pytypes.None)
		}
		// An async generator's own yield is wrapped with ASYNC_GEN_WRAP so
		// the runtime can distinguish it from an await suspension inside the
		// same frame (CPython 3.15 uses INTRINSIC_ASYNC_GEN_WRAP).
		if c.SymTable.Coroutine {
			c.Op(vm.ASYNC_GEN_WRAP)
		}
		c.Op(vm.YIELD_VALUE)
	case *ast.YieldFrom:
		// Value Expr
		if c.SymTable.Type != symtable.FunctionBlock {
			c.panicSyntaxErrorf(node, "'yield' outside function")
		}
		c.Expr(node.Value)
		c.Op(vm.GET_ITER)
		c.LoadConst(pytypes.None)
		c.Op(vm.YIELD_FROM)
	case *ast.Await:
		// Value Expr
		c.Expr(node.Value)
		c.emitAwait(0)
	case *ast.Compare:
		// Left        Expr
		// Ops         []CmpOp
		// Comparators []Expr
		if len(node.Ops) != len(node.Comparators) {
			panic("compile: Unequal Ops and Comparators in Compare")
		}
		if len(node.Ops) == 0 {
			panic("compile: No Ops or Comparators in Compare")
		}
		c.Expr(node.Left)
		label := new(Label)
		for i := range node.Ops {
			last := i == len(node.Ops)-1
			c.Expr(node.Comparators[i])
			if !last {
				c.Op(vm.DUP_TOP)
				c.Op(vm.ROT_THREE)
			}
			op := node.Ops[i]
			var arg uint32
			switch op {
			case ast.Eq:
				arg = vm.PyCmp_EQ
			case ast.NotEq:
				arg = vm.PyCmp_NE
			case ast.Lt:
				arg = vm.PyCmp_LT
			case ast.LtE:
				arg = vm.PyCmp_LE
			case ast.Gt:
				arg = vm.PyCmp_GT
			case ast.GtE:
				arg = vm.PyCmp_GE
			case ast.Is:
				arg = vm.PyCmp_IS
			case ast.IsNot:
				arg = vm.PyCmp_IS_NOT
			case ast.In:
				arg = vm.PyCmp_IN
			case ast.NotIn:
				arg = vm.PyCmp_NOT_IN
			default:
				panic("compile: Unknown OpArg")
			}
			c.OpArg(vm.COMPARE_OP, arg)
			if !last {
				c.Jump(vm.JUMP_IF_FALSE_OR_POP, label)
			}
		}
		if len(node.Ops) > 1 {
			endLabel := new(Label)
			c.Jump(vm.JUMP_FORWARD, endLabel)
			c.Label(label)
			c.Op(vm.ROT_TWO)
			c.Op(vm.POP_TOP)
			c.Label(endLabel)
		}
	case *ast.Call:
		// Func     Expr
		// Args     []Expr (*Starred entries are * unpackings)
		// Keywords []*Keyword (empty Arg is a ** unpacking)
		c.Expr(node.Func)
		c.callHelper(0, node.Args, node.Keywords)
	case *ast.Num:
		// N Object
		c.LoadConst(node.N)
	case *ast.Str:
		// S pytypes.String
		c.LoadConst(node.S)
	case *ast.Bytes:
		// S pytypes.Bytes
		c.LoadConst(node.S)
	case *ast.NameConstant:
		// Value Singleton
		c.LoadConst(node.Value)
	case *ast.Ellipsis:
		c.LoadConst(pytypes.Ellipsis)
	case *ast.JoinedStr:
		// Values []Expr
		c.joinedStr(node)
	case *ast.TemplateStr:
		// Values []Expr
		c.templateStr(node)
	case *ast.Interpolation:
		// A standalone Interpolation is not produced by the parser (it only
		// appears inside a TemplateStr), but compile it the same way so a
		// hand-built AST still works.
		c.interpolation(node)
	case *ast.FormattedValue:
		// Standalone FormattedValue is not produced by the parser (it only
		// appears inside JoinedStr), but compile it the same way so a
		// hand-built AST still works.
		c.formattedValue(node)
	case *ast.NamedExpr:
		// Target Expr (Name in Store context)
		// Value  Expr
		c.namedExpr(node)
	case *ast.Attribute:
		// Value Expr
		// Attr  Identifier
		// Ctx   ExprContext
		c.recordStaticAttribute(node)
		if node.Ctx != ast.AugStore {
			c.Expr(node.Value)
		}
		var op vm.OpCode
		switch node.Ctx {
		case ast.AugLoad:
			c.Op(vm.DUP_TOP)
			op = vm.LOAD_ATTR
		case ast.Load:
			op = vm.LOAD_ATTR
		case ast.AugStore:
			c.Op(vm.ROT_TWO)
			op = vm.STORE_ATTR
		case ast.Store:
			op = vm.STORE_ATTR
		case ast.Del:
			op = vm.DELETE_ATTR
		case ast.Param:
			panic("param invalid in attribute expression")
		default:
			panic("unknown context in attribute expression")
		}
		c.OpArg(op, c.Name(node.Attr))
	case *ast.Subscript:
		// Value Expr
		// Slice Slicer
		// Ctx   ExprContext
		switch node.Ctx {
		case ast.AugLoad:
			c.Expr(node.Value)
			c.slice(node.Slice, ast.AugLoad)
		case ast.Load:
			c.Expr(node.Value)
			c.slice(node.Slice, ast.Load)
		case ast.AugStore:
			c.slice(node.Slice, ast.AugStore)
		case ast.Store:
			c.Expr(node.Value)
			c.slice(node.Slice, ast.Store)
		case ast.Del:
			c.Expr(node.Value)
			c.slice(node.Slice, ast.Del)
		default:
			panic("param invalid in subscript expression")
		}
	case *ast.Starred:
		// Value Expr
		// Ctx   ExprContext
		switch node.Ctx {
		case ast.Store:
			// In all legitimate cases, the Starred node was already replaced
			// by tupleOrList: is that okay?
			c.panicSyntaxErrorf(node, "starred assignment target must be in a list or tuple")
		default:
			// CPython 3.15 wording for a starred expression in a Load
			// context (for example `a = *b` or a bare `*a`). The old
			// wording was "can use starred expression only as assignment
			// target"; the compile golden case "a, b, *c" that expected it
			// is now valid PEP 448 syntax and fails independently.
			c.panicSyntaxErrorf(node, "can't use starred expression here")
		}
	case *ast.Name:
		// Id  Identifier
		// Ctx ExprContext
		c.NameOp(string(node.Id), node.Ctx)
	case *ast.List:
		// Elts []Expr
		// Ctx  ExprContext
		c.tupleOrList(vm.BUILD_LIST, node.Ctx, node.Elts)
	case *ast.Tuple:
		// Elts []Expr
		// Ctx  ExprContext
		c.tupleOrList(vm.BUILD_TUPLE, node.Ctx, node.Elts)
	default:
		panic(fmt.Sprintf("Unknown ExprBase: %v", expr))
	}
}
