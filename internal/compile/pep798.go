// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package compile

import (
	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/vm"
)

// emitComprehensionItem emits the operation that stores the current iteration
// of a list, set or dict comprehension into its container. depth is the stack
// index the LIST_APPEND/SET_ADD/MAP_ADD/LIST_EXTEND/SET_UPDATE/DICT_UPDATE
// opcode uses to reach the container below the active iterators.
//
// PEP 798 (CPython 3.15.2): a *Starred element extends the list or set with
// the value's items instead of storing the Starred node itself, and a DictComp
// whose Value is nil (parsed from `{**mapping for ...}`) merges the mapping in
// Key with DICT_UPDATE. Evaluation order of the ordinary forms is unchanged.
func (c *compiler) emitComprehensionItem(kind comprehensionKind, elt, val ast.Expr, depth uint32) {
	switch kind {
	case compList:
		if star, ok := elt.(*ast.Starred); ok {
			c.Expr(star.Value)
			c.OpArg(vm.LIST_EXTEND, depth)
			return
		}
		c.Expr(elt)
		c.OpArg(vm.LIST_APPEND, depth)
	case compSet:
		if star, ok := elt.(*ast.Starred); ok {
			c.Expr(star.Value)
			c.OpArg(vm.SET_UPDATE, depth)
			return
		}
		c.Expr(elt)
		c.OpArg(vm.SET_ADD, depth)
	case compDict:
		// With 'd[k] = v', v is evaluated before k, so the ordinary form
		// keeps that order. `{**mapping for ...}` has no value expression:
		// Key holds the mapping and is merged into the container directly.
		if val == nil {
			c.Expr(elt)
			c.OpArg(vm.DICT_UPDATE, depth)
			return
		}
		c.Expr(val)
		c.Expr(elt)
		c.OpArg(vm.MAP_ADD, depth)
	default:
		panic("compile: unknown comprehension kind")
	}
}

// emitLegacyComprehensionItem emits the storage operation of the legacy
// nested-scope comprehension generator, selecting the container kind from the
// comprehension AST node. It mirrors CPython 3.15.2's PEP 798 handling in
// emitComprehensionItem and is kept so the legacy path stays equivalent for
// list, set and dict comprehensions.
func (c *compiler) emitLegacyComprehensionItem(Ast ast.Ast, elt, val ast.Expr, depth uint32) {
	switch Ast.(type) {
	case *ast.ListComp:
		c.emitComprehensionItem(compList, elt, val, depth)
	case *ast.SetComp:
		c.emitComprehensionItem(compSet, elt, val, depth)
	case *ast.DictComp:
		c.emitComprehensionItem(compDict, elt, val, depth)
	default:
		panic("compile: unknown comprehension kind")
	}
}

// emitGeneratorExpYield emits one generator-expression body: it yields elt, or
// with PEP 798 a *Starred element yields every item of its value. The value is
// wrapped with ASYNC_GEN_WRAP in a coroutine scope, as the ordinary generator
// body does. A starred value that is not iterable reports the measured CPython
// 3.15.2 "'<type>' object is not iterable" from GET_ITER.
func (c *compiler) emitGeneratorExpYield(elt ast.Expr) {
	if star, ok := elt.(*ast.Starred); ok {
		c.Expr(star.Value)
		c.Op(vm.GET_ITER)
		start := new(Label)
		anchor := new(Label)
		c.Label(start)
		c.Jump(vm.FOR_ITER, anchor)
		if c.SymTable.Coroutine {
			c.Op(vm.ASYNC_GEN_WRAP)
		}
		c.Op(vm.YIELD_VALUE)
		c.Op(vm.POP_TOP)
		c.Jump(vm.JUMP_ABSOLUTE, start)
		c.Label(anchor)
		c.Op(vm.END_FOR)
		return
	}
	c.Expr(elt)
	if c.SymTable.Coroutine {
		c.Op(vm.ASYNC_GEN_WRAP)
	}
	c.Op(vm.YIELD_VALUE)
	c.Op(vm.POP_TOP)
}
