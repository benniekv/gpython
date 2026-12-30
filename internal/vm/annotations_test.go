// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 21 runtime effects: the module, class and function
// __annotations__ dictionaries, the annotation values and insertion order,
// the non-evaluation of function-local and non-simple-target annotations,
// and PEP 570 positional-only parameter binding with CPython 3.15's
// TypeError texts.
//
// Recorded deviations from CPython 3.15:
//   - Module- and class-level simple annotation expressions are evaluated
//     eagerly at definition time; CPython 3.15 defers them through
//     __annotate__ (PEP 649, phase 30). Dict contents match, evaluation
//     timing does not.
//   - A class body with annotations keeps its __annotations__ dict in the
//     class __dict__ (pre-3.14 layout); CPython 3.15 keeps it behind a type
//     descriptor. The dict value and contents match.
//   - def f(): x: int; return x leaves x an unbound local; gpython raises
//     NameError where CPython 3.15 raises UnboundLocalError (pre-existing
//     FIXME in internal/vm/eval.go do_LOAD_FAST).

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

// annotationModuleCounter gives each annotation test module a unique name.
var annotationModuleCounter int

// annotationRun holds a compiled and executed annotation test module.
type annotationRun struct {
	mod *pytypes.Module
	err error
}

// runAnnotationSource compiles and executes src in a fresh module and returns
// the module and the run error. The context lives until the test ends.
func runAnnotationSource(t *testing.T, src string) *annotationRun {
	t.Helper()
	code, err := compile.Compile(src, "<annotation>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile %q failed: %v", src, err)
	}
	opts := python.DefaultContextOpts()
	ctx := python.NewContext(opts)
	t.Cleanup(func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})
	annotationModuleCounter++
	name := fmt.Sprintf("annotation_vm_mod_%d", annotationModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: name, FileDesc: "<annotation>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	_, runErr := ctx.RunCode(code, mod.Globals, mod.Globals, nil)
	return &annotationRun{mod: mod, err: runErr}
}

// annotationErrorParts returns the exception type name and str() text of err.
func annotationErrorParts(t *testing.T, err error) (string, string) {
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

// annotationDict fetches the __annotations__ attribute of obj as a StringDict.
func annotationDict(t *testing.T, obj pytypes.Object) pytypes.StringDict {
	t.Helper()
	obj, err := pytypes.GetAttrString(obj, "__annotations__")
	if err != nil {
		t.Fatalf("GetAttrString(%v, __annotations__) failed: %v", obj, err)
	}
	dict, ok := obj.(pytypes.StringDict)
	if !ok {
		t.Fatalf("__annotations__ is %T, want pytypes.StringDict", obj)
	}
	return dict
}

// annotationDictKeys returns the keys of d in insertion order.
func annotationDictKeys(d pytypes.StringDict) []string {
	return d.Keys()
}

// annotationCheckDict checks that d has exactly the keys wantKeys in order
// and the corresponding values wantValues, comparing by identity.
func annotationCheckDict(t *testing.T, what string, d pytypes.StringDict, wantKeys []string, wantValues []pytypes.Object) {
	t.Helper()
	gotKeys := annotationDictKeys(d)
	if len(gotKeys) != len(wantKeys) {
		t.Fatalf("%s keys = %v, want %v", what, gotKeys, wantKeys)
	}
	for i, want := range wantKeys {
		if gotKeys[i] != want {
			t.Errorf("%s key[%d] = %q, want %q", what, i, gotKeys[i], want)
		}
		value, ok := d.Get(want)
		if !ok {
			t.Errorf("%s lacks key %q", what, want)
			continue
		}
		if value != wantValues[i] {
			t.Errorf("%s[%q] = %#v, want %#v", what, want, value, wantValues[i])
		}
	}
}

// TestAnnotationDictsOnModuleClassFunction checks that a module, a class and
// a function all expose __annotations__ as a dict with the expected keys and
// values, and that a bare annotation does not bind the annotated name.
func TestAnnotationDictsOnModuleClassFunction(t *testing.T) {
	src := `
x: int = 1
y: str
class C:
    a: int = 2
    b: str
class D:
    pass
def f(a: int, b: str = "z") -> bool:
    local: float = 3.0
    return True
def h(): pass
`
	run := runAnnotationSource(t, src)
	if run.err != nil {
		typeName, text := annotationErrorParts(t, run.err)
		t.Fatalf("runtime error %s: %s", typeName, text)
	}

	// The module attribute and the global __annotations__ entry are the same
	// dict; both annotated names are in it in source order, and the bare y
	// annotation did not create a module global y.
	modAnn := annotationDict(t, run.mod)
	annotationCheckDict(t, "module __annotations__", modAnn,
		[]string{"x", "y"}, []pytypes.Object{pytypes.IntType, pytypes.StringType})
	if _, ok := run.mod.Globals.Get("y"); ok {
		t.Error("bare module annotation y: str bound a global y")
	}
	if got, ok := run.mod.Globals.Get("x"); !ok || got != pytypes.Int(1) {
		t.Errorf("module x = %#v (present %v), want 1", got, ok)
	}

	// The class has its own annotations, not the module's.
	cObj, ok := run.mod.Globals.Get("C")
	if !ok {
		t.Fatal("class C missing")
	}
	c, ok := cObj.(*pytypes.Type)
	if !ok {
		t.Fatalf("C is %T, want *pytypes.Type", cObj)
	}
	cAnn := annotationDict(t, c)
	annotationCheckDict(t, "class C __annotations__", cAnn,
		[]string{"a", "b"}, []pytypes.Object{pytypes.IntType, pytypes.StringType})
	if got, ok := run.mod.Globals.Get("C"); !ok || got != c {
		t.Fatal("class C lookup changed")
	}
	aVal, err := pytypes.GetAttrString(c, "a")
	if err != nil || aVal != pytypes.Int(2) {
		t.Errorf("C.a = %#v, %v, want 2", aVal, err)
	}
	if _, err := pytypes.GetAttrString(c, "b"); err == nil {
		t.Error("bare class annotation b: str created C.b")
	}
	if got := len(modAnn.Keys()); got != 2 {
		t.Errorf("class annotations leaked into the module annotations: %v", modAnn.Keys())
	}

	// A class with no annotations still has an empty dict, and mutating it
	// persists on the class.
	dObj, ok := run.mod.Globals.Get("D")
	if !ok {
		t.Fatal("class D missing")
	}
	d := dObj.(*pytypes.Type)
	dAnn := annotationDict(t, d)
	if len(dAnn.Keys()) != 0 {
		t.Errorf("class D __annotations__ = %v, want {}", dAnn.Keys())
	}
	dAnn.Set("z", pytypes.IntType)
	if got := annotationDict(t, d); len(got.Keys()) != 1 || got.Keys()[0] != "z" {
		t.Errorf("class D mutated __annotations__ keys = %v, want [z]", got.Keys())
	}

	// Function annotations are in parameter order, with the return entry
	// last and the function-local annotation absent.
	fObj, ok := run.mod.Globals.Get("f")
	if !ok {
		t.Fatal("function f missing")
	}
	fAnn := annotationDict(t, fObj)
	annotationCheckDict(t, "function f __annotations__", fAnn,
		[]string{"a", "b", "return"},
		[]pytypes.Object{pytypes.IntType, pytypes.StringType, pytypes.BoolType})
	if _, ok := fAnn.Get("local"); ok {
		t.Error("function-local annotation local: float appeared in f.__annotations__")
	}
	if res, err := pytypes.Call(fObj, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err != nil || res != pytypes.True {
		t.Errorf("f(1) = %#v, %v, want True", res, err)
	}

	// A function with no annotations still has a dict, and mutation persists.
	hObj, ok := run.mod.Globals.Get("h")
	if !ok {
		t.Fatal("function h missing")
	}
	hAnn := annotationDict(t, hObj)
	if len(hAnn.Keys()) != 0 {
		t.Errorf("function h __annotations__ = %v, want {}", hAnn.Keys())
	}
	hAnn.Set("k", pytypes.IntType)
	if got := annotationDict(t, hObj); len(got.Keys()) != 1 || got.Keys()[0] != "k" {
		t.Errorf("function h mutated __annotations__ keys = %v, want [k]", got.Keys())
	}
}

// TestAnnotationModuleAndHookFallback checks that a module with no
// annotations gets an empty dict from __annotations__ (also when the module
// has a PEP 562 __getattr__ hook, which CPython 3.15 does not call for
// __annotations__).
func TestAnnotationModuleAndHookFallback(t *testing.T) {
	run := runAnnotationSource(t, "def __getattr__(name):\n    return 'hook:' + name\n")
	if run.err != nil {
		typeName, text := annotationErrorParts(t, run.err)
		t.Fatalf("runtime error %s: %s", typeName, text)
	}
	ann := annotationDict(t, run.mod)
	if len(ann.Keys()) != 0 {
		t.Errorf("__annotations__ = %v, want empty dict", ann.Keys())
	}
	ann.Set("x", pytypes.IntType)
	if got := annotationDict(t, run.mod); len(got.Keys()) != 1 || got.Keys()[0] != "x" {
		t.Errorf("module __annotations__ after mutation = %v, want [x]", got.Keys())
	}
}

// TestAnnotationBuiltinTypeHasNoAnnotations checks CPython 3.15's
// AttributeError for a builtin type's __annotations__.
func TestAnnotationBuiltinTypeHasNoAnnotations(t *testing.T) {
	run := runAnnotationSource(t, `
msg = None
try:
    int.__annotations__
except AttributeError as e:
    msg = e.args[0]
`)
	if run.err != nil {
		typeName, text := annotationErrorParts(t, run.err)
		t.Fatalf("runtime error %s: %s", typeName, text)
	}
	msg, ok := run.mod.Globals.Get("msg")
	if !ok {
		t.Fatal("msg missing")
	}
	text, ok := msg.(pytypes.String)
	if !ok {
		t.Fatalf("msg is %T, want str", msg)
	}
	want := "type object 'int' has no attribute '__annotations__'"
	if string(text) != want {
		t.Errorf("int.__annotations__ error = %q, want %q", text, want)
	}
}

// TestAnnotationFunctionLocalAndComplexNotEvaluated checks that a
// function-local annotation and any non-simple-target annotation are not
// evaluated, matching CPython 3.15, while the value assignment still runs.
func TestAnnotationFunctionLocalAndComplexNotEvaluated(t *testing.T) {
	src := `
events = []
def marker(name, value=None):
    events.append(name)
    return value
class O:
    pass
o = O()
def local_simple():
    x: marker("fn_ann") = marker("fn_val", 1)
    return x
def local_attr():
    o.p: marker("fn_attr_ann") = marker("fn_attr_val", 2)
r1 = local_simple()
r2 = local_attr()
before_module = list(events)
o.q: marker("mod_attr_ann") = marker("mod_attr_val", 3)
after_module = list(events)
`
	run := runAnnotationSource(t, src)
	if run.err != nil {
		typeName, text := annotationErrorParts(t, run.err)
		t.Fatalf("runtime error %s: %s", typeName, text)
	}
	checkList := func(name string, want []string) {
		t.Helper()
		obj, ok := run.mod.Globals.Get(name)
		if !ok {
			t.Fatalf("%s missing", name)
		}
		items := annotationListStrings(t, obj)
		if len(items) != len(want) {
			t.Errorf("%s = %v, want %v", name, items, want)
			return
		}
		for i := range want {
			if items[i] != want[i] {
				t.Errorf("%s[%d] = %q, want %q", name, i, items[i], want[i])
			}
		}
	}
	checkList("before_module", []string{"fn_val", "fn_attr_val"})
	checkList("after_module", []string{"fn_val", "fn_attr_val", "mod_attr_val"})
	if got, ok := run.mod.Globals.Get("r1"); !ok || got != pytypes.Int(1) {
		t.Errorf("local simple result = %#v (present %v), want 1", got, ok)
	}
	if got, ok := run.mod.Globals.Get("r2"); !ok || got != pytypes.None {
		t.Errorf("local attribute result = %#v (present %v), want None", got, ok)
	}
	// The module-level non-simple annotation must not have created an entry.
	if _, ok := run.mod.Globals.Get("__annotations__"); ok {
		ann := annotationDict(t, run.mod)
		if len(ann.Keys()) != 0 {
			t.Errorf("non-simple annotations produced entries: %v", ann.Keys())
		}
	}
}

// annotationListStrings converts a Python list of strings to []string.
func annotationListStrings(t *testing.T, obj pytypes.Object) []string {
	t.Helper()
	list, ok := obj.(*pytypes.List)
	if !ok {
		t.Fatalf("value is %T, want *pytypes.List", obj)
	}
	out := make([]string, 0, list.Len())
	for _, item := range list.Items {
		s, ok := item.(pytypes.String)
		if !ok {
			t.Fatalf("list item is %T, want str", item)
		}
		out = append(out, string(s))
	}
	return out
}

// TestPosonlyRuntimeBinding checks positional-only parameter binding with
// defaults, keyword-only parameters, **kwargs absorption and lambdas.
func TestPosonlyRuntimeBinding(t *testing.T) {
	src := `
def pos(a, b=2, /, c=3, *, d=4):
    return (a, b, c, d)
assert pos(1) == (1, 2, 3, 4)
assert pos(1, 5) == (1, 5, 3, 4)
assert pos(1, 5, 6) == (1, 5, 6, 4)
assert pos(1, 5, c=9, d=8) == (1, 5, 9, 8)
assert pos(1, c=9, d=8) == (1, 2, 9, 8)

def absorbed(a, /, **kw):
    return (a, kw)
assert absorbed(1, a=2) == (1, {"a": 2})
assert absorbed(1) == (1, {})

lam = lambda a, /, b: a + b
assert lam(1, 2) == 3
ok = True
`
	run := runAnnotationSource(t, src)
	if run.err != nil {
		typeName, text := annotationErrorParts(t, run.err)
		t.Fatalf("runtime error %s: %s", typeName, text)
	}
	if okObj, ok := run.mod.Globals.Get("ok"); !ok || okObj != pytypes.True {
		t.Errorf("ok = %#v (present %v), want True", okObj, ok)
	}
}

// TestPosonlyRuntimeErrors checks CPython 3.15's TypeError texts for passing
// positional-only arguments as keywords and for the positional argument
// count errors that include positional-only parameters.
func TestPosonlyRuntimeErrors(t *testing.T) {
	tests := []struct {
		name     string
		src      string
		wantType string
		wantText string
	}{
		{
			name:     "single positional-only keyword",
			src:      "def f(a, /, b, *, c): pass\nf(a=1, b=2, c=3)\n",
			wantType: "TypeError",
			wantText: "f() got some positional-only arguments passed as keyword arguments: 'a'",
		},
		{
			name:     "two positional-only keywords in parameter order",
			src:      "def p(a, b, /): pass\np(b=2, a=1)\n",
			wantType: "TypeError",
			wantText: "p() got some positional-only arguments passed as keyword arguments: 'a, b'",
		},
		{
			name:     "positional-only error before unexpected keyword",
			src:      "def q(a, /): pass\nq(z=1, a=2)\n",
			wantType: "TypeError",
			wantText: "q() got some positional-only arguments passed as keyword arguments: 'a'",
		},
		{
			name:     "lambda positional-only keyword",
			src:      "(lambda a, /: a)(a=1)\n",
			wantType: "TypeError",
			wantText: "<lambda>() got some positional-only arguments passed as keyword arguments: 'a'",
		},
		{
			name:     "positional-only plus positional-or-keyword",
			src:      "def g(a, /, b): pass\ng(1, a=2)\n",
			wantType: "TypeError",
			wantText: "g() got some positional-only arguments passed as keyword arguments: 'a'",
		},
		{
			name:     "too many positional includes posonly",
			src:      "def g(a, /, b): pass\ng(1, 2, 3)\n",
			wantType: "TypeError",
			wantText: "g() takes 2 positional arguments but 3 were given",
		},
		{
			name:     "missing positional-or-keyword after posonly",
			src:      "def g(a, /, b): pass\ng(1)\n",
			wantType: "TypeError",
			wantText: "g() missing 1 required positional argument: 'b'",
		},
		{
			name:     "unexpected keyword not posonly",
			src:      "def g(a, /): pass\ng(z=1)\n",
			wantType: "TypeError",
			wantText: "g() got an unexpected keyword argument 'z'",
		},
		{
			name:     "keyword absorbed by kwargs leaves posonly missing",
			src:      "def h(a, /, **kw): pass\nh(a=1)\n",
			wantType: "TypeError",
			wantText: "h() missing 1 required positional argument: 'a'",
		},
	}
	for _, test := range tests {
		run := runAnnotationSource(t, test.src)
		if run.err == nil {
			t.Errorf("%s: succeeded, want %s", test.name, test.wantType)
			continue
		}
		gotType, gotText := annotationErrorParts(t, run.err)
		if gotType != test.wantType || gotText != test.wantText {
			t.Errorf("%s: got %s: %q, want %s: %q", test.name, gotType, gotText, test.wantType, test.wantText)
		}
	}
}
