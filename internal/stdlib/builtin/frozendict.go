// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Register the frozendict builtin in the builtins module.
//
// The huge builtin.go cannot grow further (the 500-line rule), so the
// frozendict name is added to the already-registered builtins ModuleImpl from
// this sibling file. Go initialises package files in lexical file name order,
// and builtin.go sorts before frozendict.go, so the module implementation
// exists when this init runs.

package builtin

import "github.com/go-python/gpython/internal/pytypes"

// init adds frozendict to the builtins module globals. Its __doc__ comes from
// pytypes.FrozenDictType's type doc string.
func init() {
	impl := pytypes.GetModuleImpl("builtins")
	if impl == nil {
		panic("builtin: builtins module was not registered before frozendict")
	}
	impl.Globals.Set("frozendict", pytypes.FrozenDictType)
}
