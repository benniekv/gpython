// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package operator implements CPython's _operator accelerator
// (Modules/_operator.c) and registers the Python module _operator.
//
// The carried Lib/operator.py defines the same functions in Python and then
// replaces them with `from _operator import *`; the Python module operator is
// the carried source and is never reimplemented in Go.
package operator

// The _operator module surface.
//
// CPython 3.15's _operator exposes 58 public names (measured with
// dir(_operator)): the 55 operator functions and the itemgetter, attrgetter
// and methodcaller types.

import "github.com/go-python/gpython/internal/pytypes"

// operatorModule is the _operator ModuleImpl registered at package init.
var operatorModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_operator"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.None},
		pytypes.DictItem{Key: "itemgetter", Value: itemgetterType},
		pytypes.DictItem{Key: "attrgetter", Value: attrgetterType},
		pytypes.DictItem{Key: "methodcaller", Value: methodcallerType},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("abs", unaryMethod(func(a pytypes.Object) (pytypes.Object, error) { return pytypes.Abs(a) }), 0, "Same as abs(a)."),
		pytypes.MustNewMethod("add", binaryMethod(pytypes.Add), 0, "Same as a + b."),
		pytypes.MustNewMethod("and_", binaryMethod(pytypes.And), 0, "Same as a & b."),
		pytypes.MustNewMethod("call", callMethod, 0, "Same as obj(*args, **kwargs)."),
		pytypes.MustNewMethod("concat", concatMethod, 0, "Same as a + b, for a and b sequences."),
		pytypes.MustNewMethod("contains", containsMethod, 0, "Same as b in a (note reversed operands)."),
		pytypes.MustNewMethod("countOf", countOfMethod, 0, "Return the number of items in a which are, or which equal, b."),
		pytypes.MustNewMethod("delitem", delitemMethod, 0, "Same as del a[b]."),
		pytypes.MustNewMethod("eq", binaryMethod(pytypes.Eq), 0, "Same as a == b."),
		pytypes.MustNewMethod("floordiv", binaryMethod(pytypes.FloorDiv), 0, "Same as a // b."),
		pytypes.MustNewMethod("ge", binaryMethod(pytypes.Ge), 0, "Same as a >= b."),
		pytypes.MustNewMethod("getitem", getitemMethod, 0, "Same as a[b]."),
		pytypes.MustNewMethod("gt", binaryMethod(pytypes.Gt), 0, "Same as a > b."),
		pytypes.MustNewMethod("iadd", binaryMethod(pytypes.IAdd), 0, "Same as a += b."),
		pytypes.MustNewMethod("iand", binaryMethod(pytypes.IAnd), 0, "Same as a &= b."),
		pytypes.MustNewMethod("iconcat", binaryMethod(pytypes.IAdd), 0, "Same as a += b, for a and b sequences."),
		pytypes.MustNewMethod("ifloordiv", binaryMethod(pytypes.IFloorDiv), 0, "Same as a //= b."),
		pytypes.MustNewMethod("ilshift", binaryMethod(pytypes.ILshift), 0, "Same as a <<= b."),
		pytypes.MustNewMethod("imatmul", binaryMethod(pytypes.IMatMul), 0, "Same as a @= b."),
		pytypes.MustNewMethod("imod", binaryMethod(pytypes.IMod), 0, "Same as a %= b."),
		pytypes.MustNewMethod("imul", binaryMethod(pytypes.IMul), 0, "Same as a *= b."),
		pytypes.MustNewMethod("index", indexMethod, 0, "Same as a.__index__()."),
		pytypes.MustNewMethod("indexOf", indexOfMethod, 0, "Return the first index of b in a."),
		pytypes.MustNewMethod("inv", unaryMethod(pytypes.Invert), 0, "Same as ~a."),
		pytypes.MustNewMethod("invert", unaryMethod(pytypes.Invert), 0, "Same as ~a."),
		pytypes.MustNewMethod("ior", binaryMethod(pytypes.IOr), 0, "Same as a |= b."),
		pytypes.MustNewMethod("ipow", powMethod(pytypes.IPow), 0, "Same as a **= b."),
		pytypes.MustNewMethod("irshift", binaryMethod(pytypes.IRshift), 0, "Same as a >>= b."),
		pytypes.MustNewMethod("is_", isMethod, 0, "Same as a is b."),
		pytypes.MustNewMethod("is_none", isNoneMethod, 0, "Same as a is None."),
		pytypes.MustNewMethod("is_not", isNotMethod, 0, "Same as a is not b."),
		pytypes.MustNewMethod("is_not_none", isNotNoneMethod, 0, "Same as a is not None."),
		pytypes.MustNewMethod("isub", binaryMethod(pytypes.ISub), 0, "Same as a -= b."),
		pytypes.MustNewMethod("itruediv", binaryMethod(pytypes.ITrueDiv), 0, "Same as a /= b."),
		pytypes.MustNewMethod("ixor", binaryMethod(pytypes.IXor), 0, "Same as a ^= b."),
		pytypes.MustNewMethod("le", binaryMethod(pytypes.Le), 0, "Same as a <= b."),
		pytypes.MustNewMethod("length_hint", lengthHintMethod, 0, "Return an estimate of the number of items in obj."),
		pytypes.MustNewMethod("lshift", binaryMethod(pytypes.Lshift), 0, "Same as a << b."),
		pytypes.MustNewMethod("lt", binaryMethod(pytypes.Lt), 0, "Same as a < b."),
		pytypes.MustNewMethod("matmul", binaryMethod(pytypes.MatMul), 0, "Same as a @ b."),
		pytypes.MustNewMethod("mod", binaryMethod(pytypes.Mod), 0, "Same as a % b."),
		pytypes.MustNewMethod("mul", binaryMethod(pytypes.Mul), 0, "Same as a * b."),
		pytypes.MustNewMethod("ne", binaryMethod(pytypes.Ne), 0, "Same as a != b."),
		pytypes.MustNewMethod("neg", unaryMethod(pytypes.Neg), 0, "Same as -a."),
		pytypes.MustNewMethod("not_", notMethod, 0, "Same as not a."),
		pytypes.MustNewMethod("or_", binaryMethod(pytypes.Or), 0, "Same as a | b."),
		pytypes.MustNewMethod("pos", unaryMethod(pytypes.Pos), 0, "Same as +a."),
		pytypes.MustNewMethod("pow", powMethod(pytypes.Pow), 0, "Same as a ** b."),
		pytypes.MustNewMethod("rshift", binaryMethod(pytypes.Rshift), 0, "Same as a >> b."),
		pytypes.MustNewMethod("setitem", setitemMethod, 0, "Same as a[b] = c."),
		pytypes.MustNewMethod("sub", binaryMethod(pytypes.Sub), 0, "Same as a - b."),
		pytypes.MustNewMethod("truediv", binaryMethod(pytypes.TrueDiv), 0, "Same as a / b."),
		pytypes.MustNewMethod("truth", truthMethod, 0, "Return True if a is true, False otherwise."),
		pytypes.MustNewMethod("xor", binaryMethod(pytypes.Xor), 0, "Same as a ^ b."),
		pytypes.MustNewMethod("_compare_digest", compareDigestMethod, 0, "Return 'a == b'."),
	},
}

// init creates the getter types and registers the _operator module.
func init() {
	setupGetterTypes()
	pytypes.RegisterModule(operatorModule)
}
