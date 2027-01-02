// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Builtin repr and format functions.
//
// repr validates that __repr__ returned a str, as CPython's PyObject_Repr
// does; the carried Lib/reprlib.py relies on repr() raising TypeError for a
// broken __repr__ to fall back to "<C instance at ...>". format() pulls in
// the format helper the carried Lib/string.py Formatter calls; phase 59's
// string 3.15 needs both.

package builtin

import (
	"github.com/go-python/gpython/internal/pyformat"
	"github.com/go-python/gpython/internal/pytypes"
)

// builtin_repr implements repr(object).
//
// SMOKE-FIX: reprlib.repr(C()) raised TypeError "object of type 'int' has no
// len()" instead of falling back to <C instance at ...>, because repr()
// returned the int from C.__repr__ without rejecting a non-str result.
func builtin_repr(self pytypes.Object, obj pytypes.Object) (pytypes.Object, error) {
	res, err := pytypes.Repr(obj)
	if err != nil {
		return nil, err
	}
	if _, ok := res.(pytypes.String); !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s.__repr__() must return a str, not %s", obj.Type().Name, res.Type().Name)
	}
	return res, nil
}

const format_doc = `format(value, format_spec='') -> str

Return value.__format__(format_spec).

format_spec defaults to the empty string.
See the Format Specification Mini-Language section of help('FORMAT') for
details.`

// builtin_format implements format(value, format_spec=”).
//
// SMOKE-FIX: string.Formatter.format_field calls the builtin format, which was
// commented out in the builtins table, so string.Formatter.format raised
// NameError "name 'format' is not defined".
func builtin_format(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "format() takes no keyword arguments")
	}
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "format expected at least 1 argument, got 0")
	}
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "format expected at most 2 arguments, got %d", len(args))
	}
	var spec pytypes.Object = pytypes.String("")
	if len(args) == 2 {
		spec = args[1]
	}
	return pyformat.Format(args[0], spec)
}
