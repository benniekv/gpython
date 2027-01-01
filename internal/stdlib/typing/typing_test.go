// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Go unit tests for the _typing accelerator module.

package typing

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestTypingModuleRegistered checks the _typing module implementation and its
// measured CPython 3.15 globals.
func TestTypingModuleRegistered(t *testing.T) {
	impl := pytypes.GetModuleImpl("_typing")
	if impl == nil {
		t.Fatal("_typing module is not registered")
	}
	if impl.Info.Name != "_typing" {
		t.Errorf("Info.Name = %q, want _typing", impl.Info.Name)
	}
	for _, name := range []string{
		"Generic", "NoDefault", "ParamSpec", "ParamSpecArgs", "ParamSpecKwargs",
		"TypeAliasType", "TypeVar", "TypeVarTuple", "Union", "_idfunc",
		"_register_typing_hooks",
	} {
		if _, ok := impl.Globals.Get(name); !ok {
			t.Errorf("_typing globals lack %s", name)
		}
	}
	for _, want := range []string{
		"class Generic:",
		"Generic.__module__ = \"typing\"",
		"__import__(\"annotationlib\")",
		"def _install_typing_hooks():",
		"del _install_typing_hooks, _register_typing_hooks",
	} {
		if !strings.Contains(impl.CodeSrc, want) {
			t.Errorf("_typing source lacks %q", want)
		}
	}
}

// TestIdFuncMethod covers _typing._idfunc's accepted and rejected calls.
func TestIdFuncMethod(t *testing.T) {
	got, err := idFuncMethod(nil, pytypes.Tuple{pytypes.Int(7)}, pytypes.NewStringDict())
	if err != nil || got != pytypes.Object(pytypes.Int(7)) {
		t.Fatalf("_idfunc(7) = %v, %v", got, err)
	}
	tests := []struct {
		name   string
		args   pytypes.Tuple
		kwargs pytypes.StringDict
		want   string
	}{
		{"zero", pytypes.Tuple{}, pytypes.NewStringDict(), "_typing._idfunc() takes exactly one argument (0 given)"},
		{"two", pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.NewStringDict(), "_typing._idfunc() takes exactly one argument (2 given)"},
		{"kw", pytypes.Tuple{}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)}), "_typing._idfunc() takes no keyword arguments"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := idFuncMethod(nil, tc.args, tc.kwargs)
			if err == nil || !pytypes.IsException(pytypes.TypeError, err) {
				t.Fatalf("err = %v, want TypeError", err)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("err = %q, want substring %q", err.Error(), tc.want)
			}
		})
	}
}

// TestRegisterTypingHooksMethod covers the arity validation and installation
// of the Python helper callables.
func TestRegisterTypingHooksMethod(t *testing.T) {
	noop := func(name string) pytypes.Object {
		return pytypes.MustNewMethod(name, func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
			return pytypes.String(name), nil
		}, 0, "")
	}
	args := pytypes.Tuple{noop("tv"), noop("ps"), noop("psprep"), noop("tvtprep"), noop("unpack"), noop("gcg")}
	got, err := registerTypingHooksMethod(nil, args, pytypes.NewStringDict())
	if err != nil || got != pytypes.None {
		t.Fatalf("registerTypingHooksMethod = %v, %v", got, err)
	}
	// The installed TypeVarSubst hook calls the first helper with (self, arg).
	tv, err := pytypes.NewTypeParam(pytypes.TypeParamKindTypeVar, "T", nil, nil)
	if err != nil {
		t.Fatalf("NewTypeParam: %v", err)
	}
	attr, err := pytypes.GetAttrString(tv, "__typing_subst__")
	if err != nil {
		t.Fatalf("__typing_subst__: %v", err)
	}
	out, err := pytypes.Call(attr, pytypes.Tuple{pytypes.Int(3)}, pytypes.NewStringDict())
	if err != nil || out != pytypes.Object(pytypes.String("tv")) {
		t.Errorf("TypeVarSubst hook = %v, %v, want tv", out, err)
	}
	if _, err := registerTypingHooksMethod(nil, pytypes.Tuple{}, pytypes.NewStringDict()); err == nil {
		t.Error("short argument list was accepted")
	}
	if _, err := registerTypingHooksMethod(nil, args, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("keyword argument was accepted")
	}
}
