// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stdlib_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// The modules the stdlib package registers with pytypes.RegisterModule. Every
// stdlib package adds itself in its init(), so importing the stdlib package
// for its side effect is what makes an embedded module importable from
// Python. This list is the contract: a package that is present on disk but
// never imported is invisible to `import`, which is what Gap 1 was.
var wantModules = []string{
	"_bisect",
	"_blake2",
	"_collections",
	"_datetime",
	"_decimal",
	"_functools",
	"_hashlib",
	"_heapq",
	"_hmac",
	"_io",
	"_locale",
	"_math_integer",
	"_md5",
	"_operator",
	"_random",
	"_sha1",
	"_sha2",
	"_sha3",
	"_sre",
	"_statistics",
	"_thread",
	"_weakref",
	"_zoneinfo",
	"array",
	"binascii",
	"builtins",
	"cmath",
	"glob",
	"importlib",
	"io",
	"itertools",
	"marshal",
	"math",
	"os",
	"sys",
	"tempfile",
	"time",
	"_string",
	"unicodedata",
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
		if pytypes.GetModuleImpl(name) == nil {
			t.Errorf("module %q is not registered with pytypes.RegisterModule", name)
			continue
		}
		registered++
	}
	if registered != len(wantModules) {
		t.Errorf("registered %d of %d expected modules", registered, len(wantModules))
	}
	if pytypes.GetModuleImpl("importlib") == nil {
		t.Error("importlib is not registered: `import importlib` will fail to resolve")
	}
}

// TestImportImportlib runs `import importlib` in a fresh context.
//
// This is the phase 1 exit gate: the frozen 3.4 bootstrap has to execute
// against gpython's VM. It exercises three fixes made while the gate was
// red: the metatype of a Go-defined type (internal/python/type.go NewTypeFlags), the
// __locals__ convention of a CPython-compiled class body
// (internal/python/function.go CallInLocals, internal/stdlib/builtin __build_class__), and the
// STORE_LOCALS opcode that the 3.4 class body starts with (internal/vm/eval.go).
func TestImportImportlib(t *testing.T) {
	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()

	code, err := compile.Compile("import importlib\n", "<stdlib_test>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	module, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{FileDesc: "<stdlib_test>"},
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

// TestResolveAbsoluteScriptPath resolves a script by its absolute path.
//
// resolveRunPath joined every search path entry with the script path before
// it tested for an absolute path, and path.Join cleans its result: joining
// the default "." with "/tmp/x/probe.py" gave "tmp/x/probe.py", so
// `bin/gpython /abs/probe.py` failed with FileNotFoundError although the
// file exists. Found by the phase 2 dict-order smoke probes.
func TestResolveAbsoluteScriptPath(t *testing.T) {
	dir := t.TempDir()
	script := filepath.Join(dir, "probe.py")
	if err := os.WriteFile(script, []byte("print('ok')\n"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()

	out, err := ctx.ResolveAndCompile(script, pytypes.CompileOpts{})
	if err != nil {
		t.Fatalf("ResolveAndCompile(%q) failed: %v", script, err)
	}
	if out.Code == nil {
		t.Fatalf("ResolveAndCompile(%q) returned no code", script)
	}
}
