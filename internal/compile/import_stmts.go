// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package compile

// This file holds the compiler half of import statements: the IMPORT_NAME
// argument packing, the mode selection (eager, PEP 810 lazy, forced eager)
// and the emitted bytecode for Import and ImportFrom. It was split out of
// compile.go to keep the oversized file from growing.

import (
	"strings"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// importAs binds the result of an already-emitted IMPORT_NAME to a name.
// If name contains a dot, it splits the name and emits a LOAD_ATTR for each
// component after the first, then stores the result into asname.
func (c *compiler) importAs(name ast.Identifier, asname ast.Identifier) {
	attrs := strings.Split(string(name), ".")
	if len(attrs) > 1 {
		for _, attr := range attrs[1:] {
			c.OpArg(vm.LOAD_ATTR, c.Name(ast.Identifier(attr)))
		}
	}
	c.NameOp(string(asname), ast.Store)
}

// inExceptionHandler reports whether the compiler is inside a try, except
// or finally block, matching CPython 3.15's _PyCompile_InExceptionHandler
// for gpython's loop stack: exceptLoop covers the try body and handler
// bodies, finallyTryLoop the try body of a try/finally, and finallyEndLoop
// the finally body.
func (c *compiler) inExceptionHandler() bool {
	for _, l := range c.loops {
		switch l.Type {
		case exceptLoop, finallyTryLoop, finallyEndLoop:
			return true
		}
	}
	return false
}

// importNameMode returns the IMPORT_NAME mode bits for a plain import at the
// current compiler position, following CPython 3.15's codegen_import and
// codegen_from_import: a plain module-scope import uses mode 0 (eager) and an
// import inside a try/except/finally block, outside module scope (class,
// function, lambda, comprehension) or `from a import *` uses mode 2 (forced
// eager).
//
// Deviation from CPython 3.15: CPython duplicates a try/finally body for
// the normal and exceptional paths, so its normal copy uses mode 0 and its
// exception copy mode 2; gpython emits the finally body once (tryFinally),
// so it uses mode 2 there.
func (c *compiler) importNameMode(forceEager bool) uint32 {
	if forceEager || c.inExceptionHandler() || c.scopeType != compilerScopeModule {
		return vm.ImportModeForcedEager
	}
	return vm.ImportModeEager
}

// importMode returns the IMPORT_NAME mode bits for an Import or ImportFrom
// node. A PEP 810 lazy import (isLazy != 0) is validated at compile time and
// uses mode 1 (lazy); a lazy `from a import *` is rejected after the
// placement validation. A plain import keeps the phase 14 rules: mode 0 at
// module scope, mode 2 in a try/except/finally block, outside module scope
// or for `from a import *`.
func (c *compiler) importMode(node ast.Ast, isLazy int, isFrom, star bool) uint32 {
	if isLazy != 0 {
		c.validateLazyImport(node, isFrom)
		if isFrom && star {
			c.panicLazySyntaxError(node, "lazy from ... import * is not allowed")
		}
		return vm.ImportModeLazy
	}
	return c.importNameMode(isFrom && star)
}

// emitImportName emits IMPORT_NAME for name with the packed CPython 3.15
// argument shape: the co_names index in the high bits and the mode in the
// low two bits. gpython's opcode number is 108 (3.4 numbering), not
// CPython 3.15's 72; see internal/vm/opcodes.go.
//
// Note for the compile golden data: internal/compile/compile_data_test.go records
// CPython 3.4 bytecode, where IMPORT_NAME's argument was the bare co_names
// index. With the packed 3.15 argument the golden data now differs for
// "import mod1, mod2, mod3", "import mod as pod, mod2 as pod2" and
// "from mod1.mod2.mod3 import *" (mode 2 forces an argument of 2 even at
// name index 0). The golden data is generated from CPython, not gpython,
// so it must be updated by a separate test-only commit from the oracle
// rather than regenerated here.
func (c *compiler) emitImportName(name ast.Identifier, mode uint32) {
	nameIndex := c.Name(name)
	c.OpArg(vm.IMPORT_NAME, vm.ImportNameArg(nameIndex, mode))
}

// import_ compiles an Import node: level 0 and fromlist None are loaded,
// then IMPORT_NAME with the packed name-index-plus-mode argument, then the
// alias is bound (importAs for the as form, otherwise the top-level name).
// A PEP 810 `lazy import` uses mode 1 and is validated once before the
// aliases are emitted.
func (c *compiler) import_(node *ast.Import) {
	//n = asdl_seq_LEN(s.v.Import.names);
	mode := c.importMode(node, node.IsLazy, false, false)

	for _, alias := range node.Names {
		c.LoadConst(pytypes.Int(0))
		c.LoadConst(pytypes.None)
		c.emitImportName(alias.Name, mode)

		if alias.AsName != "" {
			c.importAs(alias.Name, alias.AsName)
		} else {
			tmp := alias.Name
			dot := strings.IndexByte(string(alias.Name), '.')
			if dot >= 0 {
				tmp = alias.Name[:dot]
			}
			c.NameOp(string(tmp), ast.Store)
		}
	}
}

// importFrom compiles an ImportFrom node: the relative level and the fromlist
// tuple are loaded, then IMPORT_NAME with the packed argument, then each
// alias via IMPORT_FROM (or IMPORT_STAR for the star form), then POP_TOP to
// remove the imported module. Note that `from a import *` forces mode 2 and
// that a PEP 810 lazy from-import uses mode 1.
func (c *compiler) importFrom(node *ast.ImportFrom) {
	names := make(pytypes.Tuple, len(node.Names))

	/* build up the names */
	for i, alias := range node.Names {
		names[i] = pytypes.String(alias.Name)
	}

	// FIXME if s.lineno > c.c_future.ff_lineno && s.v.ImportFrom.module && !PyUnicode_CompareWithASCIIString(s.v.ImportFrom.module, "__future__") {
	// 	return compiler_error(c, "from __future__ imports must occur at the beginning of the file")
	// }

	star := len(node.Names) > 0 && len(node.Names[0].Name) > 0 && node.Names[0].Name[0] == '*'
	mode := c.importMode(node, node.IsLazy, true, star)
	c.LoadConst(pytypes.Int(node.Level))
	c.LoadConst(names)
	c.emitImportName(node.Module, mode)
	for i, alias := range node.Names {
		if i == 0 && alias.Name[0] == '*' {
			if len(alias.Name) != 1 {
				panic("can only import *")
			}
			c.Op(vm.IMPORT_STAR)
			return
		}

		c.OpName(vm.IMPORT_FROM, alias.Name)
		store_name := alias.Name
		if alias.AsName != "" {
			store_name = alias.AsName
		}

		c.NameOp(string(store_name), ast.Store)
	}
	/* remove imported module */
	c.Op(vm.POP_TOP)
}
