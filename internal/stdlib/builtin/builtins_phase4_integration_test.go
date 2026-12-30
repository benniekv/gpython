// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// runPhase4Source compiles and runs source in a fresh gpython context.
func runPhase4Source(t *testing.T, source string) {
	t.Helper()
	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	code, err := compile.Compile(source, "<phase4_test>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	module, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{FileDesc: "<phase4_test>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	if _, err := ctx.RunCode(code, module.Globals, module.Globals, nil); err != nil {
		t.Fatalf("running source failed: %v", err)
	}
}

// TestPhase4BreakpointSysIntegration runs breakpoint() against the real sys
// module in a fresh context: the hook alias, argument forwarding and the
// RuntimeError after deleting sys.breakpointhook.
func TestPhase4BreakpointSysIntegration(t *testing.T) {
	runPhase4Source(t, `
import sys

assert sys.breakpointhook is sys.__breakpointhook__
assert sys.breakpointhook.__doc__[:21] == "This hook function is"
assert sys.breakpointhook.__name__ == "breakpointhook"


def hook(*args, **kwargs):
    return (len(args), args[0], kwargs.get("a"))


old_hook = sys.breakpointhook
sys.breakpointhook = hook
assert breakpoint(1, a=2) == (1, 1, 2)
assert breakpoint(7) == (1, 7, None)
sys.breakpointhook = old_hook

del sys.breakpointhook
try:
    breakpoint()
except RuntimeError as e:
    assert str(e) == "lost sys.breakpointhook"
else:
    assert False, "breakpoint() did not raise after deleting sys.breakpointhook"
sys.breakpointhook = old_hook
`)
}

// TestPhase4DefaultBreakpointhook checks the default sys.__breakpointhook__
// against PYTHONBREAKPOINT: '0' disables it, any other value reports that
// gpython has no pdb.
func TestPhase4DefaultBreakpointhook(t *testing.T) {
	runPhase4Source(t, `
import os
import sys

os.environ["PYTHONBREAKPOINT"] = "0"
assert sys.__breakpointhook__() is None
assert sys.__breakpointhook__(1, a=2) is None
os.environ["PYTHONBREAKPOINT"] = "pdb.set_trace"
try:
    sys.__breakpointhook__()
except RuntimeError as e:
    assert "pdb" in str(e)
else:
    assert False, "default breakpointhook did not report missing pdb"
`)

	// With the os module not imported, the process environment is consulted.
	t.Setenv("PYTHONBREAKPOINT", "0")
	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	sysModule, err := ctx.GetModule("sys")
	if err != nil {
		t.Fatalf("GetModule(sys) failed: %v", err)
	}
	hook, ok := sysModule.Globals.Get("breakpointhook")
	if !ok {
		t.Fatal("sys.breakpointhook is missing")
	}
	res, err := pytypes.Call(hook, nil, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("sys.breakpointhook() with PYTHONBREAKPOINT=0 failed: %v", err)
	}
	if res != pytypes.None {
		t.Errorf("sys.breakpointhook() returned %#v, want None", res)
	}

	t.Setenv("PYTHONBREAKPOINT", "")
	_, err = pytypes.Call(hook, nil, pytypes.StringDict{})
	if err == nil {
		t.Fatal("sys.breakpointhook() without PYTHONBREAKPOINT=0 did not fail")
	}
	if !strings.Contains(err.Error(), "pdb") {
		t.Errorf("default breakpointhook error = %q, want a message about missing pdb", err)
	}
}
