// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Runtime tests for the phase 36 VM integration: PEP 667 locals() snapshot
// semantics, implicit eval/exec namespaces, explicit FrameLocalsProxy
// write-through in exec/eval, and the __static_attributes__/__firstlineno__
// class attributes. The differential golden script lives in
// internal/pytypes/tests/introspection_pep667.py.

package vm_test

import (
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestIntrospectionPEP667Runtime runs inline Python assertions over the VM's
// PEP 667 locals and proxy integration.
func TestIntrospectionPEP667Runtime(t *testing.T) {
	src := `
def snapshot():
    x = 1
    l = locals()
    l["x"] = 2
    return x, l["x"], l is locals(), vars() is locals()
assert snapshot() == (1, 2, False, False)

def implicit_exec():
    x = 1
    exec("x = 5")
    return x
assert implicit_exec() == 1

def implicit_eval():
    x = 1
    return eval("(x := 5)"), x
assert implicit_eval() == (5, 1)

def proxy():
    x = 1
    def inner():
        return x
    try:
        raise ValueError
    except ValueError as e:
        fl = e.__traceback__.tb_frame.f_locals
        fl["x"] = 9
        assert x == 9 and inner() == 9
        fl["extra"] = 7
        assert "extra" in locals() and locals()["extra"] == 7
        exec("x = 5; y = 6", None, fl)
        assert x == 5 and fl["x"] == 5
        assert "y" in locals() and locals()["y"] == 6
        assert eval("x + 1", None, fl) == 6
        fl |= {"r": 2}
        assert "r" in locals() and fl["r"] == 2
        assert fl == fl
        try:
            del fl["x"]
            assert False, "expected ValueError"
        except ValueError as exc:
            assert str(exc) == "cannot remove local variables from FrameLocalsProxy"
proxy()

class Empty:
    pass
assert Empty.__static_attributes__ == ()
assert isinstance(Empty.__firstlineno__, int)

class C:
    def m(self):
        self.b = 1
        self.a = 2
assert C.__static_attributes__ == ("a", "b")

class D:
    pass
D.__module__ = "changed"
assert not hasattr(D, "__firstlineno__")

doc = "finished"
`
	code, err := compile.Compile(src, "<introspection_pep667>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	module, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: "introspection_pep667_vm", FileDesc: "<introspection_pep667>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	if _, err := ctx.RunCode(code, module.Globals, module.Globals, nil); err != nil {
		t.Fatalf("RunCode failed: %v", err)
	}
}
