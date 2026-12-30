// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin_test

import (
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// runDirTestSource compiles and runs source in a fresh gpython context.
func runDirTestSource(t *testing.T, source string) {
	t.Helper()
	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	code, err := compile.Compile(source, "<dir_test>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	module, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{FileDesc: "<dir_test>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	if _, err := ctx.RunCode(code, module.Globals, module.Globals, nil); err != nil {
		t.Fatalf("running source failed: %v", err)
	}
}

// TestDirBuiltinNoArgumentAndObjectBranches checks dir() with no argument
// (sorted calling locals at module and function scope) and dir() on a class,
// an instance, an int, a str, a dict and a function.
func TestDirBuiltinNoArgumentAndObjectBranches(t *testing.T) {
	runDirTestSource(t, `
x = 1

names = dir()
assert names == sorted(names)
assert "x" in names
assert "__name__" in names

def no_arg():
    p = 1
    q = 2
    return dir()

assert no_arg() == sorted(no_arg())
assert "p" in no_arg() and "q" in no_arg()
assert "x" not in no_arg()

class C:
    x = 1
    def f(self):
        return 1

c = C()
c.y = 2
assert dir(C) == sorted(dir(C))
assert "x" in dir(C) and "f" in dir(C) and "y" not in dir(C)
assert dir(c) == sorted(dir(c))
assert "x" in dir(c) and "f" in dir(c) and "y" in dir(c)

class D:
    def __dir__(self):
        return ["b", "a", "a"]

assert dir(D()) == ["a", "a", "b"]
assert dir(D) == sorted(dir(D))
assert "__dir__" in dir(D)

class BadDir:
    def __dir__(self):
        return 42

try:
    dir(BadDir())
except TypeError as e:
    assert str(e) == "'int' object is not iterable", str(e)
else:
    assert False, "dir() did not reject a non-iterable __dir__ result"

assert dir(1) == sorted(dir(1))
assert dir(1) == dir(int)
assert "bit_length" in dir(1)
assert dir("s") == sorted(dir("s"))
assert dir("s") == dir(str)
assert "upper" in dir("s")

assert dir({}) == sorted(dir({}))
assert "keys" in dir({})
assert "a" not in dir({"a": 1})

def fn():
    pass

fn.z = 1
assert dir(fn) == sorted(dir(fn))
assert "z" in dir(fn)

try:
    dir(1, 2)
except TypeError as e:
    assert str(e) == "dir expected at most 1 argument, got 2", str(e)
else:
    assert False, "dir() did not reject two arguments"

try:
    dir(object=1)
except TypeError as e:
    assert str(e) == "dir() takes no keyword arguments", str(e)
else:
    assert False, "dir() did not reject a keyword argument"
`)
}

// TestDirBuiltinModuleBranches checks dir() and PEP 562 hooks on a module:
// the default sorted module dictionary keys, a module-level __dir__ hook,
// a module-level __getattr__ hook and its AttributeError text, and the
// TypeError from a non-callable hook.
func TestDirBuiltinModuleBranches(t *testing.T) {
	runDirTestSource(t, `
import sys

assert dir(sys) == sorted(dir(sys))
assert "__name__" in dir(sys)
assert "exit" in dir(sys)

def sys_getattr(name):
    if name == "magic":
        return 42
    raise AttributeError("module 'sys' has no attribute '%s'" % name)

sys.__getattr__ = sys_getattr
assert sys.magic == 42
assert getattr(sys, "magic") == 42
assert getattr(sys, "missing2", "D") == "D"
try:
    sys.missing
except AttributeError as e:
    assert str(e) == "module 'sys' has no attribute 'missing'", str(e)
else:
    assert False, "missing module attribute did not raise"

sys.__dir__ = lambda: ["b", "a", "a"]
assert dir(sys) == ["a", "a", "b"]

sys.__dir__ = 5
try:
    dir(sys)
except TypeError as e:
    assert str(e) == "'int' object is not callable", str(e)
else:
    assert False, "non-callable module __dir__ did not raise"

sys.__dir__ = lambda: 42
try:
    dir(sys)
except TypeError as e:
    assert str(e) == "'int' object is not iterable", str(e)
else:
    assert False, "non-iterable module __dir__ result did not raise"

sys.__dir__ = lambda: ["hacked"]
sys.__getattr__ = sys_getattr
assert dir(sys) == ["hacked"]
del sys.__dir__

# sys.__getattr__ returning something for __dir__ must not affect dir(sys).
assert dir(sys) == sorted(dir(sys))

del sys.__getattr__
assert dir(sys) == sorted(dir(sys))

sys.__getattr__ = 5
try:
    sys.nope
except TypeError as e:
    assert str(e) == "'int' object is not callable", str(e)
else:
    assert False, "non-callable module __getattr__ did not raise"

try:
    getattr(sys, "nope", "D")
except TypeError as e:
    assert str(e) == "'int' object is not callable", str(e)
else:
    assert False, "getattr() swallowed a non-AttributeError"

try:
    hasattr(sys, "nope")
except TypeError as e:
    assert str(e) == "'int' object is not callable", str(e)
else:
    assert False, "hasattr() swallowed a non-AttributeError"

del sys.__getattr__
`)
}
