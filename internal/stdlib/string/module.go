// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _string module table: the formatter_parser and
// formatter_field_name_split entry points of CPython's _string accelerator.

package string

import "github.com/go-python/gpython/internal/pytypes"

// stringModule is the _string ModuleImpl registered at package init.
var stringModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_string",
		Doc:  "string helper module",
	},
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("formatter_parser", formatterParser, 0,
			"Parse a format string into (literal, field_name, format_spec, conversion) tuples."),
		pytypes.MustNewMethod("formatter_field_name_split", formatterFieldNameSplit, 0,
			"Split a field name into its first part and an iterator over attribute and item accesses."),
	},
}

// init registers the _string module.
//
// FIXME phase 59: dir(_string) includes __builtins__, which CPython's builtin
// module does not expose (7 names in CPython, 8 in gpython). This is the
// common gpython builtin-module attribute difference in importbootstrap;
// _string's two public functions match.
func init() {
	pytypes.RegisterModule(stringModule)
}
