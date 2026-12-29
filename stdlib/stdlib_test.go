// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stdlib_test

import (
	"testing"

	"github.com/go-python/gpython/compile"
	"github.com/go-python/gpython/py"
	_ "github.com/go-python/gpython/stdlib"
)

// The modules the stdlib package registers with py.RegisterModule. Every
// stdlib package adds itself in its init(), so importing the stdlib package
// for its side effect is what makes an embedded module importable from
// Python. This list is the contract: a package that is present on disk but
// never imported is invisible to `import`, which is what Gap 1 was.
var wantModules = []string{
	"array",
	"binascii",
	"builtins",
	"glob",
	"importlib",
	"marshal",
	"math",
	"os",
	"string",
	"sys",
	"tempfile",
	"time",
}

// TestRegisteredModules counts the embedded modules that stdlib registers.
//
// Gap 1 was that stdlib.go never blank-imported the importlib package, so
// its init() never ran and `import importlib` fell through to the filesystem
// search. Without a count assertion a new package could be added to the
// directory and never be imported, and nothing would notice.
func TestRegisteredModules(t *testing.T) {
	registered := 0
	for _, name := range wantModules {
		if py.GetModuleImpl(name) == nil {
			t.Errorf("module %q is not registered with py.RegisterModule", name)
			continue
		}
		registered++
	}
	if registered != len(wantModules) {
		t.Errorf("registered %d of %d expected modules", registered, len(wantModules))
	}
	if py.GetModuleImpl("importlib") == nil {
		t.Error("importlib is not registered: `import importlib` will fail to resolve")
	}
}

// TestImportImportlib runs `import importlib` in a fresh context.
//
// This is the phase 1 exit gate: the frozen 3.4 bootstrap has to execute
// against gpython's VM. It exercises three fixes made while the gate was
// red: the metatype of a Go-defined type (py/type.go NewTypeFlags), the
// __locals__ convention of a CPython-compiled class body
// (py/function.go CallInLocals, stdlib/builtin __build_class__), and the
// STORE_LOCALS opcode that the 3.4 class body starts with (vm/eval.go).
func TestImportImportlib(t *testing.T) {
	ctx := py.NewContext(py.DefaultContextOpts())
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()

	code, err := compile.Compile("import importlib\n", "<stdlib_test>", py.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	module, err := ctx.Store().NewModule(ctx, &py.ModuleImpl{
		Info: py.ModuleInfo{FileDesc: "<stdlib_test>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	if _, err := ctx.RunCode(code, module.Globals, module.Globals, nil); err != nil {
		t.Fatalf("import importlib failed: %v", err)
	}
	if _, err := ctx.GetModule("importlib"); err != nil {
		t.Errorf("importlib is not in the context after the import: %v", err)
	}
}
