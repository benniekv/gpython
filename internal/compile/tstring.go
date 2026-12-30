// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Compilation of PEP 750 template strings (t-strings).
//
// CPython 3.15 compiles a TemplateStr into the constant strings tuple, then
// each Interpolation with BUILD_INTERPOLATION and the interpolations tuple,
// then BUILD_TEMPLATE.  gpython uses its own opcode numbers for those two
// instructions (vm.BUILD_INTERPOLATION 201 and vm.BUILD_TEMPLATE 202) but the
// same stack shape and the same BUILD_INTERPOLATION argument encoding: bit 0
// says a format spec is on the stack, bits 2..3 hold the conversion (1 for
// 's', 2 for 'r', 3 for 'a', 0 for none), and the value 2 is the base for the
// always-present value and expression-string operands.
package compile

import (
	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/vm"
)

// interpolationFormatBit is the BUILD_INTERPOLATION argument bit that reports
// a format spec operand on the stack.
const interpolationFormatBit = 1

// interpolationOpArgBase is the BUILD_INTERPOLATION argument base: the value
// and expression-source string are always on the stack.
const interpolationOpArgBase = 2

// templateStr compiles a t-string TemplateStr node into the strings tuple,
// the interpolations tuple and BUILD_TEMPLATE, mirroring CPython 3.15's
// codegen_template_str.  Every literal piece is loaded in source order; an
// interpolation that follows another interpolation (or an empty t-string)
// contributes an empty string so the strings tuple always has one more entry
// than the interpolations tuple.
func (c *compiler) templateStr(node *ast.TemplateStr) {
	values := node.Values
	lastWasInterpolation := true
	stringsLen := 0
	for _, value := range values {
		if _, ok := value.(*ast.Interpolation); ok {
			if lastWasInterpolation {
				c.LoadConst(pytypes.String(""))
				stringsLen++
			}
			lastWasInterpolation = true
			continue
		}
		c.Expr(value)
		stringsLen++
		lastWasInterpolation = false
	}
	if lastWasInterpolation {
		c.LoadConst(pytypes.String(""))
		stringsLen++
	}
	c.OpArg(vm.BUILD_TUPLE, uint32(stringsLen))

	interpolationsLen := 0
	for _, value := range values {
		interp, ok := value.(*ast.Interpolation)
		if !ok {
			continue
		}
		c.interpolation(interp)
		interpolationsLen++
	}
	c.OpArg(vm.BUILD_TUPLE, uint32(interpolationsLen))
	c.Op(vm.BUILD_TEMPLATE)
}

// interpolation compiles one Interpolation node, mirroring CPython 3.15's
// codegen_interpolation: the value expression is evaluated first, then the
// expression source string is loaded, an optional FormatSpec expression is
// evaluated, and BUILD_INTERPOLATION packs them with the conversion code.
func (c *compiler) interpolation(node *ast.Interpolation) {
	c.Expr(node.Value)
	c.LoadConst(pytypes.String(node.Str))
	oparg := uint32(interpolationOpArgBase)
	if node.FormatSpec != nil {
		oparg |= interpolationFormatBit
		c.Expr(node.FormatSpec)
	}
	if node.Conversion != -1 {
		oparg |= conversionArg(node.Conversion) << 2
	}
	c.OpArg(vm.BUILD_INTERPOLATION, oparg)
}
