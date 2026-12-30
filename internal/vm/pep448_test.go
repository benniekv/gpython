// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 18 on the VM side: the runtime results of PEP 448
// unpacking through CALL_FUNCTION_EX, CALL_KW, LIST_EXTEND, LIST_TO_TUPLE,
// SET_UPDATE, DICT_UPDATE and DICT_MERGE, plus CPython 3.15's error texts
// for non-iterable *, non-mapping **, duplicate keywords and argument errors.

package vm_test

import (
	"fmt"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// pep448ModuleCounter gives each runPep448Module module a unique name.
var pep448ModuleCounter int

// runPep448Source compiles and executes src in a fresh module and returns
// its globals and the run error.
func runPep448Source(t *testing.T, src string) (pytypes.StringDict, error) {
	t.Helper()
	code, err := compile.Compile(src, "<pep448>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile %q failed: %v", src, err)
	}
	opts := python.DefaultContextOpts()
	ctx := python.NewContext(opts)
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	pep448ModuleCounter++
	name := fmt.Sprintf("pep448_vm_mod_%d", pep448ModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: name, FileDesc: "<pep448>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	_, err = ctx.RunCode(code, mod.Globals, mod.Globals, nil)
	return mod.Globals, err
}

// pep448ErrorParts returns the exception type name and str() text of err.
func pep448ErrorParts(t *testing.T, err error) (string, string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var exc *pytypes.Exception
	switch e := err.(type) {
	case *pytypes.Exception:
		exc = e
	case pytypes.ExceptionInfo:
		var ok bool
		exc, ok = e.Value.(*pytypes.Exception)
		if !ok {
			t.Fatalf("error value is %T, want *pytypes.Exception", e.Value)
		}
	default:
		t.Fatalf("error is %T, want *pytypes.Exception or pytypes.ExceptionInfo", err)
	}
	text, strErr := pytypes.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString(exception) failed: %v", strErr)
	}
	return exc.Base.Name, text
}

// TestPep448Runtime checks the runtime results of the PEP 448 forms.
func TestPep448Runtime(t *testing.T) {
	src := `
class Mapping:
    def keys(self):
        return ['a', 'b']
    def __getitem__(self, key):
        return {'a': 1, 'b': 2}[key]

class Box:
    def __getitem__(self, key):
        return key
    def __setitem__(self, key, value):
        self.key = key
        self.value = value

def f(*args, **kwargs):
    return args, kwargs

assert f(1, 2) == ((1, 2), {})
assert f(1, *[2, 3], *[4]) == ((1, 2, 3, 4), {})
assert f(*[], **{}) == ((), {})
assert f(**{'a': 1}, **{'b': 2}) == ((), {'a': 1, 'b': 2})
assert f(1, *[2, 3], x=4, **{'y': 5}) == ((1, 2, 3), {'x': 4, 'y': 5})
assert f(x=1, *[2], y=3) == ((2,), {'x': 1, 'y': 3})
assert f(**Mapping()) == ((), {'a': 1, 'b': 2})
assert f(*'ab') == (('a', 'b'), {})
assert f(**{'a': 1}, b=2) == ((), {'a': 1, 'b': 2})
assert f(a=1, **{'b': 2}) == ((), {'a': 1, 'b': 2})

assert [*[1, 2], 3] == [1, 2, 3]
assert [0, *[1, 2], *[3, 4], 5] == [0, 1, 2, 3, 4, 5]
assert (*[1, 2], 3) == (1, 2, 3)
assert {*[1, 2], *[2, 3]} == {1, 2, 3}
assert {*'ab'} == {'a', 'b'}
assert {**{'a': 1}, 'b': 2, **{'a': 3}} == {'a': 3, 'b': 2}
assert {**Mapping()} == {'a': 1, 'b': 2}

a = [*[1, 2], 3]
assert a == [1, 2, 3]
[*x, y] = [1, 2, 3]
assert x == [1, 2] and y == 3
(*p, q) = (4, 5)
assert p == [4] and q == 5
m, n, *rest = [1, 2, 3, 4]
assert rest == [3, 4]

class Base:
    pass
class Child(*[Base], **{}):
    marker = 7
assert Child.marker == 7

b = Box()
assert b[*[1, 2]] == (1, 2)
assert b[1, *[2, 3]] == (1, 2, 3)
assert b[*[1], *[2]] == (1, 2)
assert b[*[]] == ()
b[*[1, 2]] = 5
assert b.key == (1, 2) and b.value == 5
`
	if _, err := runPep448Source(t, src); err != nil {
		typeName, text := pep448ErrorParts(t, err)
		t.Fatalf("PEP 448 runtime source failed: %s: %s", typeName, text)
	}
}

// TestPep448ErrorTexts checks the CPython 3.15 error types and texts for the
// PEP 448 failure cases.
func TestPep448ErrorTexts(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantType string
		wantText string
	}{
		{
			name:     "call star non-iterable",
			src:      "def f(*a, **k): pass\nf(*1)\n",
			wantType: "TypeError",
			wantText: "Value after * must be an iterable, not int",
		},
		{
			name:     "list star non-iterable",
			src:      "x = [*1]\n",
			wantType: "TypeError",
			wantText: "Value after * must be an iterable, not int",
		},
		{
			name:     "tuple star non-iterable",
			src:      "x = (*1,)\n",
			wantType: "TypeError",
			wantText: "Value after * must be an iterable, not int",
		},
		{
			name:     "set star non-iterable",
			src:      "x = {*1}\n",
			wantType: "TypeError",
			wantText: "'int' object is not iterable",
		},
		{
			name:     "dict starstar non-mapping",
			src:      "x = {**1}\n",
			wantType: "TypeError",
			wantText: "'int' object is not a mapping",
		},
		{
			name:     "call starstar non-mapping",
			src:      "def f(**k): pass\nf(**'x')\n",
			wantType: "TypeError",
			wantText: "Value after ** must be a mapping, not str",
		},
		{
			name:     "call no keys method",
			src:      "class NoKeys: pass\ndef f(**k): pass\nf(**NoKeys())\n",
			wantType: "TypeError",
			wantText: "Value after ** must be a mapping, not NoKeys",
		},
		{
			name:     "call keys non-iterable",
			src:      "class BadKeys:\n    def keys(self): return 3\ndef f(**k): pass\nf(**BadKeys())\n",
			wantType: "TypeError",
			wantText: "BadKeys.keys() must return an iterable, not int",
		},
		{
			name:     "call duplicate named and unpack",
			src:      "def f(**k): pass\nf(**{'a': 1}, a=2)\n",
			wantType: "TypeError",
			wantText: "f() got multiple values for keyword argument 'a'",
		},
		{
			name:     "call duplicate two maps",
			src:      "def f(**k): pass\nf(**{'a': 1}, **{'a': 2})\n",
			wantType: "TypeError",
			wantText: "f() got multiple values for keyword argument 'a'",
		},
		{
			name:     "too many positional through star",
			src:      "def one(a): return a\none(*[1, 2])\n",
			wantType: "TypeError",
			wantText: "one() takes 1 positional argument but 2 were given",
		},
		{
			name:     "bad keys display",
			src:      "class NoKeys: pass\nx = {**NoKeys()}\n",
			wantType: "TypeError",
			wantText: "'NoKeys' object is not a mapping",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := runPep448Source(t, test.src)
			if err == nil {
				t.Fatal("source succeeded, want error")
			}
			gotType, gotText := pep448ErrorParts(t, err)
			if gotType != test.wantType {
				t.Errorf("exception type = %q, want %q", gotType, test.wantType)
			}
			if gotText != test.wantText {
				t.Errorf("exception text = %q, want %q", gotText, test.wantText)
				// Deviation recorded at multipleKeywordValuesError: gpython's
				// duplicate-keyword message omits CPython 3.15's module
				// qualname prefix ("__main__.f()"). Keep the expected text
				// bare here as the existing VM tests do.
			}
		})
	}
}
