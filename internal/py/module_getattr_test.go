// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package py_test

import (
	"github.com/go-python/gpython/internal/py"
	"github.com/go-python/gpython/internal/pyintrospect"
	"reflect"
	"testing"
)

// moduleGetattrTestErrText returns Python's str() of an exception returned by
// a module attribute lookup or the Go error string otherwise.
func moduleGetattrTestErrText(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("got nil error")
	}
	var exc *py.Exception
	switch e := err.(type) {
	case *py.Exception:
		exc = e
	case py.ExceptionInfo:
		if v, ok := e.Value.(*py.Exception); ok {
			exc = v
		}
	}
	if exc == nil {
		return err.Error()
	}
	if msg, err := py.StrAsString(exc); err == nil {
		return msg
	}
	return exc.Error()
}

// moduleGetattrTestFunc is a minimal Python-callable Go object used as a
// module-level __getattr__ or __dir__ hook without needing a compiled module.
// It is a pointer type so two hooks can be compared by identity.
type moduleGetattrTestFunc struct {
	fn func(args py.Tuple) (py.Object, error)
}

// newModuleGetattrTestFunc wraps fn as a Python callable hook.
func newModuleGetattrTestFunc(fn func(args py.Tuple) (py.Object, error)) *moduleGetattrTestFunc {
	return &moduleGetattrTestFunc{fn: fn}
}

// Type reports the method type for the test callable.
func (f *moduleGetattrTestFunc) Type() *py.Type { return py.MethodType }

// M__call__ runs the hook with its Python arguments.
func (f *moduleGetattrTestFunc) M__call__(args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	return f.fn(args)
}

// newModuleGetattrTestModule builds a standalone module with __name__ set.
func newModuleGetattrTestModule(name string) *py.Module {
	m := &py.Module{
		ModuleImpl: &py.ModuleImpl{Info: py.ModuleInfo{Name: name}},
		Globals:    py.NewStringDict(),
	}
	m.Globals.Set("__name__", py.String(name))
	return m
}

// dirTestStrings runs Dir and converts its result to a string slice,
// failing the test if Dir returns an error or a non-list.
func dirTestStrings(t *testing.T, obj py.Object) []string {
	t.Helper()
	res, err := pyintrospect.Dir(obj)
	if err != nil {
		t.Fatalf("Dir(%v) failed: %v", obj, err)
	}
	list, ok := res.(*py.List)
	if !ok {
		t.Fatalf("Dir(%v) returned %T, want *List", obj, res)
	}
	names := make([]string, len(list.Items))
	for i, item := range list.Items {
		s, ok := item.(py.String)
		if !ok {
			t.Fatalf("Dir(%v) item %d is %T, want String", obj, i, item)
		}
		names[i] = string(s)
	}
	return names
}

// TestModuleGetattrHook checks PEP 562's lookup order on a module: the
// module dictionary first, then a callable module-level __getattr__, then the
// CPython 3.15 AttributeError text.
func TestModuleGetattrHook(t *testing.T) {
	m := newModuleGetattrTestModule("m")
	m.Globals.Set("x", py.Int(7))
	calls := []string{}
	hook := newModuleGetattrTestFunc(func(args py.Tuple) (py.Object, error) {
		if len(args) != 1 {
			t.Fatalf("__getattr__ called with %d arguments, want 1", len(args))
		}
		name, ok := args[0].(py.String)
		if !ok {
			t.Fatalf("__getattr__ argument is %T, want String", args[0])
		}
		calls = append(calls, string(name))
		if name == "magic" {
			return py.Int(42), nil
		}
		return nil, py.ExceptionNewf(py.AttributeError, "custom missing %s", string(name))
	})
	m.Globals.Set("__getattr__", hook)

	got, err := py.GetAttrString(m, "x")
	if err != nil {
		t.Fatalf("GetAttrString(x) failed: %v", err)
	}
	if got != py.Object(py.Int(7)) {
		t.Errorf("GetAttrString(x) = %v, want 7", got)
	}
	if len(calls) != 0 {
		t.Errorf("__getattr__ called for an existing global: %v", calls)
	}

	got, err = py.GetAttrString(m, "magic")
	if err != nil {
		t.Fatalf("GetAttrString(magic) failed: %v", err)
	}
	if got != py.Object(py.Int(42)) {
		t.Errorf("GetAttrString(magic) = %v, want 42", got)
	}
	if !reflect.DeepEqual(calls, []string{"magic"}) {
		t.Errorf("__getattr__ calls = %v, want [magic]", calls)
	}

	_, err = py.GetAttrString(m, "nope")
	if !py.IsException(py.AttributeError, err) {
		t.Fatalf("GetAttrString(nope) error = %v, want AttributeError", err)
	}
	if text := moduleGetattrTestErrText(t, err); text != "custom missing nope" {
		t.Errorf("hook AttributeError = %q, want custom missing nope", text)
	}
}

// TestModuleGetattrMissingAttributeError checks the exact CPython 3.15
// AttributeError when a module has no __dict__ entry and no __getattr__ hook,
// including the cases where __name__ is absent or not a string.
func TestModuleGetattrMissingAttributeError(t *testing.T) {
	for _, tc := range []struct {
		name     string
		module   string
		setName  bool
		nameObj  py.Object
		wantText string
	}{
		{
			name:     "module name string",
			module:   "m",
			setName:  true,
			wantText: "module 'm' has no attribute 'nope'",
		},
		{
			name:     "module name absent",
			module:   "m",
			setName:  false,
			wantText: "module has no attribute 'nope'",
		},
		{
			name:     "module name non-string",
			module:   "m",
			setName:  true,
			nameObj:  py.Int(5),
			wantText: "module has no attribute 'nope'",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newModuleGetattrTestModule(tc.module)
			if !tc.setName {
				m.Globals.Delete("__name__")
			} else if tc.nameObj != nil {
				m.Globals.Set("__name__", tc.nameObj)
			}
			_, err := py.GetAttrString(m, "nope")
			if !py.IsException(py.AttributeError, err) {
				t.Fatalf("GetAttrString(nope) error = %v, want AttributeError", err)
			}
			if text := moduleGetattrTestErrText(t, err); text != tc.wantText {
				t.Errorf("AttributeError = %q, want %q", text, tc.wantText)
			}
		})
	}
}

// TestModuleGetattrNonCallable checks that a non-callable module __getattr__
// raises the same TypeError as CPython 3.15 and that a dict entry still wins
// over a non-callable hook.
func TestModuleGetattrNonCallable(t *testing.T) {
	for _, tc := range []struct {
		name     string
		hook     py.Object
		wantText string
	}{
		{name: "int", hook: py.Int(5), wantText: "'int' object is not callable"},
		{name: "none", hook: py.None, wantText: "'NoneType' object is not callable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := newModuleGetattrTestModule("m")
			m.Globals.Set("__getattr__", tc.hook)
			m.Globals.Set("x", py.Int(7))

			if got, err := py.GetAttrString(m, "x"); err != nil || got != py.Object(py.Int(7)) {
				t.Errorf("GetAttrString(x) = %v, %v, want 7, nil", got, err)
			}
			_, err := py.GetAttrString(m, "nope")
			if !py.IsException(py.TypeError, err) {
				t.Fatalf("GetAttrString(nope) error = %v, want TypeError", err)
			}
			if text := moduleGetattrTestErrText(t, err); text != tc.wantText {
				t.Errorf("TypeError = %q, want %q", text, tc.wantText)
			}
		})
	}
}

// TestModuleGetattrAttributeItself checks that a module's own __getattr__
// function is returned by attribute lookup, not a reflected Go method.
func TestModuleGetattrAttributeItself(t *testing.T) {
	m := newModuleGetattrTestModule("m")
	hook := newModuleGetattrTestFunc(func(args py.Tuple) (py.Object, error) {
		return py.Int(42), nil
	})
	m.Globals.Set("__getattr__", hook)

	got, err := py.GetAttrString(m, "__getattr__")
	if err != nil {
		t.Fatalf("GetAttrString(__getattr__) failed: %v", err)
	}
	if got != py.Object(hook) {
		t.Errorf("GetAttrString(__getattr__) = %v, want the module's hook", got)
	}
}

// TestModuleDirPEP562 checks module-level __dir__: a hook in the module
// dictionary is called and sorted (duplicates preserved), a module
// __getattr__ is not consulted for __dir__, and the default listing is the
// sorted module dictionary keys.
func TestModuleDirPEP562(t *testing.T) {
	t.Run("default", func(t *testing.T) {
		m := newModuleGetattrTestModule("m")
		m.Globals.Set("b", py.Int(1))
		m.Globals.Set("a", py.Int(2))
		got := dirTestStrings(t, m)
		want := []string{"__name__", "a", "b"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Dir(m) = %v, want %v", got, want)
		}
	})

	t.Run("list hook sorted with duplicates", func(t *testing.T) {
		m := newModuleGetattrTestModule("m")
		m.Globals.Set("__dir__", newModuleGetattrTestFunc(func(args py.Tuple) (py.Object, error) {
			return py.NewListFromStrings([]string{"b", "a", "a"}), nil
		}))
		got := dirTestStrings(t, m)
		want := []string{"a", "a", "b"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Dir(m) = %v, want %v", got, want)
		}
	})

	t.Run("tuple hook", func(t *testing.T) {
		m := newModuleGetattrTestModule("m")
		m.Globals.Set("__dir__", newModuleGetattrTestFunc(func(args py.Tuple) (py.Object, error) {
			return py.Tuple{py.String("b"), py.String("a")}, nil
		}))
		got := dirTestStrings(t, m)
		want := []string{"a", "b"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Dir(m) = %v, want %v", got, want)
		}
	})

	t.Run("non-callable", func(t *testing.T) {
		m := newModuleGetattrTestModule("m")
		m.Globals.Set("__dir__", py.Int(5))
		_, err := pyintrospect.Dir(m)
		if !py.IsException(py.TypeError, err) {
			t.Fatalf("Dir(m) error = %v, want TypeError", err)
		}
		if text := moduleGetattrTestErrText(t, err); text != "'int' object is not callable" {
			t.Errorf("TypeError = %q, want 'int' object is not callable", text)
		}
	})

	t.Run("non-iterable result", func(t *testing.T) {
		m := newModuleGetattrTestModule("m")
		m.Globals.Set("__dir__", newModuleGetattrTestFunc(func(args py.Tuple) (py.Object, error) {
			return py.Int(1), nil
		}))
		_, err := pyintrospect.Dir(m)
		if !py.IsException(py.TypeError, err) {
			t.Fatalf("Dir(m) error = %v, want TypeError", err)
		}
		if text := moduleGetattrTestErrText(t, err); text != "'int' object is not iterable" {
			t.Errorf("TypeError = %q, want 'int' object is not iterable", text)
		}
	})

	t.Run("getattr hook not consulted", func(t *testing.T) {
		m := newModuleGetattrTestModule("m")
		m.Globals.Set("x", py.Int(1))
		called := false
		m.Globals.Set("__getattr__", newModuleGetattrTestFunc(func(args py.Tuple) (py.Object, error) {
			called = true
			return py.NewListFromStrings([]string{"hacked"}), nil
		}))
		got := dirTestStrings(t, m)
		if called {
			t.Error("Dir consulted the module __getattr__ hook")
		}
		want := []string{"__getattr__", "__name__", "x"}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("Dir(m) = %v, want %v", got, want)
		}
	})
}

// newDirTestClass creates a heap class C with x and f and an instance c with
// y, using the same representation as the compiler's class statements.
func newDirTestClass(t *testing.T) (cls, inst *py.Type) {
	t.Helper()
	dict := py.NewStringDictFromItems(
		py.DictItem{Key: "__module__", Value: py.String("testmod")},
		py.DictItem{Key: "x", Value: py.Int(1)},
		py.DictItem{Key: "f", Value: py.MustNewMethod("f", func(self py.Object, args py.Tuple) (py.Object, error) {
			return py.None, nil
		}, 0, "")},
	)
	clsObj, err := py.TypeNew(py.TypeType, py.Tuple{py.String("C"), py.Tuple{}, dict}, py.StringDict{})
	if err != nil {
		t.Fatalf("TypeNew(C) failed: %v", err)
	}
	cls, ok := clsObj.(*py.Type)
	if !ok {
		t.Fatalf("TypeNew(C) = %T, want *Type", clsObj)
	}
	inst = cls.Alloc()
	inst.Dict.Set("y", py.Int(2))
	return cls, inst
}

// TestDirBranches checks every object branch of Dir: class, Python instance,
// a type's own dictionary for int and str, a plain dict whose keys are not
// attributes, and a custom __dir__ on a Python instance.
func TestDirBranches(t *testing.T) {
	cls, inst := newDirTestClass(t)

	classNames := dirTestStrings(t, cls)
	if !containsString(classNames, "x") || !containsString(classNames, "f") {
		t.Errorf("Dir(class) = %v, want x and f", classNames)
	}
	if containsString(classNames, "y") {
		t.Errorf("Dir(class) = %v, must not include instance attribute y", classNames)
	}
	if !reflect.DeepEqual(classNames, sortedStrings(classNames)) {
		t.Errorf("Dir(class) = %v, want sorted", classNames)
	}

	instNames := dirTestStrings(t, inst)
	for _, want := range []string{"x", "f", "y"} {
		if !containsString(instNames, want) {
			t.Errorf("Dir(instance) = %v, want %s", instNames, want)
		}
	}
	if !reflect.DeepEqual(instNames, sortedStrings(instNames)) {
		t.Errorf("Dir(instance) = %v, want sorted", instNames)
	}

	// A __dir__ method on the class is used for an instance, not for the
	// class object itself (which looks at its metaclass).
	dirDict := cls.Dict.Copy()
	dirDict.Set("__dir__", py.MustNewMethod("__dir__", func(self py.Object, args py.Tuple) (py.Object, error) {
		return py.NewListFromStrings([]string{"b", "a"}), nil
	}, 0, ""))
	cls2Obj, err := py.TypeNew(py.TypeType, py.Tuple{py.String("D"), py.Tuple{}, dirDict}, py.StringDict{})
	if err != nil {
		t.Fatalf("TypeNew(D) failed: %v", err)
	}
	cls2 := cls2Obj.(*py.Type)
	inst2 := cls2.Alloc()
	if got := dirTestStrings(t, inst2); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Errorf("Dir(instance with __dir__) = %v, want [a b]", got)
	}
	if got := dirTestStrings(t, cls2); !containsString(got, "__dir__") {
		t.Errorf("Dir(class with __dir__) = %v, want __dir__ listed, not called", got)
	}

	// int and str: an instance lists the type's registered names, sorted.
	intNames := dirTestStrings(t, py.Int(1))
	if !containsString(intNames, "bit_length") {
		t.Errorf("Dir(1) = %v, want bit_length", intNames)
	}
	if !reflect.DeepEqual(intNames, sortedStrings(intNames)) {
		t.Errorf("Dir(1) = %v, want sorted", intNames)
	}
	if got := dirTestStrings(t, py.IntType); !reflect.DeepEqual(intNames, got) {
		t.Errorf("Dir(1) = %v, want same names as dir(int) = %v", intNames, got)
	}

	strNames := dirTestStrings(t, py.String("s"))
	if !containsString(strNames, "upper") {
		t.Errorf("Dir('s') = %v, want upper", strNames)
	}
	if !reflect.DeepEqual(strNames, sortedStrings(strNames)) {
		t.Errorf("Dir('s') = %v, want sorted", strNames)
	}
	if got := dirTestStrings(t, py.StringType); !reflect.DeepEqual(strNames, got) {
		t.Errorf("Dir('s') = %v, want same names as dir(str) = %v", strNames, got)
	}

	// A plain dict's keys are not attributes in CPython 3.15, so dir does
	// not list them even though gpython's getattr still reads them.
	d := py.NewStringDictFromItems(py.DictItem{Key: "a", Value: py.Int(1)})
	dictNames := dirTestStrings(t, d)
	if containsString(dictNames, "a") {
		t.Errorf("Dir({'a': 1}) = %v, must not list the key a", dictNames)
	}
	if !containsString(dictNames, "keys") {
		t.Errorf("Dir({'a': 1}) = %v, want keys", dictNames)
	}
}

// containsString reports whether needle is in names.
func containsString(names []string, needle string) bool {
	for _, name := range names {
		if name == needle {
			return true
		}
	}
	return false
}

// sortedStrings returns a sorted copy of names.
func sortedStrings(names []string) []string {
	out := append([]string(nil), names...)
	for i := 1; i < len(out); i++ {
		for j := i; j > 0 && out[j] < out[j-1]; j-- {
			out[j], out[j-1] = out[j-1], out[j]
		}
	}
	return out
}
