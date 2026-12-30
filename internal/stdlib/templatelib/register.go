// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The string.templatelib builtin shim registration, split from template.go so
// both files stay focused.

package templatelib

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// init registers the string.templatelib frozen/builtin shim module.
// The full string package and string.templatelib carry from Lib/ is phase 59;
// this shim exposes Template, Interpolation and convert under their measured
// module name so t-strings work and `from string.templatelib import Template,
// Interpolation` imports. The parent string module registers an empty __path__
// in internal/stdlib/string so this dotted builtin can be found.
// The dotted name is registered in the frozen table first: the builtin
// inittab and sys.builtin_module_names must not list a submodule (the
// generate-stdlib-module-names tool rejects dotted inittab names), while
// the frozen importer finds a dotted name whose parent package has a
// __path__. The ModuleImpl registered next replaces the empty frozen
// CodeBuf entry with the shim's globals and methods.
// This registration moved here from internal/stdlib/frozenimportlib/frozenimportlib.go when
// the template objects left the core package on 2026-12-30.
func init() {
	// Minimal string.templatelib shim for the PEP 750 runtime objects phase
	// 31 creates.  The full string package and string.templatelib carry from
	// Lib/ is phase 59; this shim exposes Template, Interpolation and convert
	// under their measured module name so t-strings work and
	// `from string.templatelib import Template, Interpolation` imports.  The
	// parent string module registers an empty __path__ in
	// internal/stdlib/string so this dotted builtin can be found.
	// The dotted name is registered in the frozen table first: the builtin
	// inittab and sys.builtin_module_names must not list a submodule (the
	// generate-stdlib-module-names tool rejects dotted inittab names), while
	// the frozen importer finds a dotted name whose parent package has a
	// __path__.  The ModuleImpl registered next replaces the empty frozen
	// CodeBuf entry with the shim's globals and methods.
	// This registration moved here from internal/stdlib/frozenimportlib/frozenimportlib.go when
	// the template objects left the core package on 2026-12-30.
	pytypes.RegisterFrozenModule("string.templatelib", nil, false)
	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "string.templatelib",
			Doc:  "Support for template string literals (t-strings).",
		},
		Globals: pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "__doc__", Value: pytypes.String("Support for template string literals (t-strings).")},
			pytypes.DictItem{Key: "Template", Value: TemplateType},
			pytypes.DictItem{Key: "Interpolation", Value: InterpolationType},
		),
		Methods: []*pytypes.Method{
			pytypes.MustNewMethod("convert", templatelibConvert, 0,
				"Convert *obj* using formatted string literal semantics."),
		},
	})
}
