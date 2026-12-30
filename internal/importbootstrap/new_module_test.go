// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// NewModule and per-context module isolation tests.
package importbootstrap_test

import (
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
	"testing"
)

// TestNewModuleBuiltinAndBuiltins checks a builtin module's spec and special
// attributes and that a later module gets the builtins dict as __builtins__
// while the builtins module itself does not.
func TestNewModuleBuiltinAndBuiltins(t *testing.T) {
	ctx := newSpecTestContext()

	builtinsModule, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info:    pytypes.ModuleInfo{Name: "builtins"},
		Globals: pytypes.NewStringDictFromMap(map[string]pytypes.Object{"builtin_marker": pytypes.Int(1)}),
	})
	if err != nil {
		t.Fatalf("NewModule(builtins) failed: %v", err)
	}
	if _, ok := moduleGlobal(builtinsModule, "__builtins__"); ok {
		t.Error("builtins module has __builtins__")
	}

	const name = "__phase10_newmodule_builtin__"
	impl := &pytypes.ModuleImpl{
		Info:    pytypes.ModuleInfo{Name: name, Doc: "new module doc"},
		Globals: pytypes.NewStringDictFromMap(map[string]pytypes.Object{"value": pytypes.Int(7)}),
	}
	pytypes.RegisterModule(impl)
	m, err := importbootstrap.NewModule(ctx.Store(), ctx, impl)
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	if m.Context != ctx {
		t.Error("Module.Context is not the creating context")
	}
	if v, _ := moduleGlobal(m, "__name__"); v != pytypes.Object(pytypes.String(name)) {
		t.Errorf("__name__ = %v, want %s", v, name)
	}
	if v, _ := moduleGlobal(m, "__package__"); v != pytypes.Object(pytypes.String("")) {
		t.Errorf("__package__ = %v, want empty string", v)
	}
	if v, _ := moduleGlobal(m, "__loader__"); v != importbootstrap.BuiltinImporter {
		t.Errorf("__loader__ = %v, want BuiltinImporter", v)
	}
	if v, _ := moduleGlobal(m, "__doc__"); v != pytypes.Object(pytypes.String("new module doc")) {
		t.Errorf("__doc__ = %v, want new module doc", v)
	}
	if v, ok := moduleGlobal(m, "__builtins__"); !ok || v != builtinsModule.Globals {
		t.Errorf("__builtins__ = %v, %v; want the builtins dict", v, ok)
	}
	if _, ok := moduleGlobal(m, "__file__"); ok {
		t.Error("builtin module has __file__")
	}
	if _, ok := moduleGlobal(m, "__path__"); ok {
		t.Error("builtin module has __path__")
	}
	if _, ok := moduleGlobal(m, "__cached__"); ok {
		t.Error("builtin module has __cached__")
	}
	specVal, ok := moduleGlobal(m, "__spec__")
	if !ok {
		t.Fatal("builtin module has no __spec__")
	}
	spec, ok := specVal.(*importbootstrap.ModuleSpec)
	if !ok {
		t.Fatalf("__spec__ = %T, want *ModuleSpec", specVal)
	}
	if spec.Name != name || spec.Origin != pytypes.Object(pytypes.String("built-in")) || spec.Loader != importbootstrap.BuiltinImporter {
		t.Errorf("builtin spec = name %q origin %v loader %v", spec.Name, spec.Origin, spec.Loader)
	}
	if spec.SetFileattr || spec.Parent() != "" {
		t.Errorf("builtin spec SetFileattr=%v Parent=%q", spec.SetFileattr, spec.Parent())
	}
}

// TestNewModuleFileModules checks a source file module's spec, loader, file
// attribute and package detection: a plain .py file is not a package and has
// no __path__, and an __init__.py gets __path__ and __package__ equal to its
// name.
func TestNewModuleFileModules(t *testing.T) {
	ctx := newSpecTestContext()

	modImpl := &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: "__phase10_file__", FileDesc: "/tmp/phase10probe/modx.py"},
	}
	m, err := importbootstrap.NewModule(ctx.Store(), ctx, modImpl)
	if err != nil {
		t.Fatalf("NewModule(file) failed: %v", err)
	}
	if v, _ := moduleGlobal(m, "__file__"); v != pytypes.Object(pytypes.String("/tmp/phase10probe/modx.py")) {
		t.Errorf("__file__ = %v, want the origin path", v)
	}
	if v, _ := moduleGlobal(m, "__package__"); v != pytypes.Object(pytypes.String("")) {
		t.Errorf("__package__ = %v, want empty string", v)
	}
	if _, ok := moduleGlobal(m, "__path__"); ok {
		t.Error("non-package file module has __path__")
	}
	if _, ok := moduleGlobal(m, "__cached__"); ok {
		t.Error("file module has __cached__ without a cached path")
	}
	if v, ok := moduleGlobal(m, "__doc__"); !ok || !specTestIsNoneObject(v) {
		t.Errorf("__doc__ = %v, %v; want None", v, ok)
	}
	loaderVal, _ := moduleGlobal(m, "__loader__")
	loader, ok := loaderVal.(*importbootstrap.SourceFileLoader)
	if !ok {
		t.Fatalf("__loader__ = %T, want *SourceFileLoader", loaderVal)
	}
	if loader.Name != "__phase10_file__" || loader.Path != "/tmp/phase10probe/modx.py" {
		t.Errorf("loader = %+v", loader)
	}
	specVal, _ := moduleGlobal(m, "__spec__")
	spec := specVal.(*importbootstrap.ModuleSpec)
	if spec.Origin != pytypes.Object(pytypes.String("/tmp/phase10probe/modx.py")) {
		t.Errorf("spec origin = %v, want the file path", spec.Origin)
	}
	if !spec.SetFileattr {
		t.Error("file spec SetFileattr = false, want true")
	}
	if spec.Loader != loader {
		t.Error("spec loader is not the module __loader__")
	}
	if spec.Parent() != "" {
		t.Errorf("file module spec parent = %q, want empty", spec.Parent())
	}

	pkgImpl := &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: "__phase10_pkg__", FileDesc: "/tmp/phase10probe/pkg/__init__.py"},
	}
	pkg, err := importbootstrap.NewModule(ctx.Store(), ctx, pkgImpl)
	if err != nil {
		t.Fatalf("NewModule(package) failed: %v", err)
	}
	pathVal, ok := moduleGlobal(pkg, "__path__")
	if !ok {
		t.Fatal("package has no __path__")
	}
	pathList, ok := pathVal.(*pytypes.List)
	if !ok || len(pathList.Items) != 1 || pathList.Items[0] != pytypes.Object(pytypes.String("/tmp/phase10probe/pkg")) {
		t.Errorf("package __path__ = %v, want [/tmp/phase10probe/pkg]", pathVal)
	}
	if v, _ := moduleGlobal(pkg, "__package__"); v != pytypes.Object(pytypes.String("__phase10_pkg__")) {
		t.Errorf("package __package__ = %v, want __phase10_pkg__", v)
	}
	if v, _ := moduleGlobal(pkg, "__file__"); v != pytypes.Object(pytypes.String("/tmp/phase10probe/pkg/__init__.py")) {
		t.Errorf("package __file__ = %v", v)
	}
}

// TestNewModuleFrozen checks a frozen table entry produces a frozen spec:
// importbootstrap.FrozenImporter, origin "frozen", and __path__ only when IsPackage.
func TestNewModuleFrozen(t *testing.T) {
	const frozenName = "__phase10_newmodule_frozen__"
	pytypes.RegisterFrozenModule(frozenName, []byte{9, 8, 7}, true)
	ctx := newSpecTestContext()
	m, err := importbootstrap.NewModule(ctx.Store(), ctx, pytypes.GetModuleImpl(frozenName))
	if err != nil {
		t.Fatalf("NewModule(frozen) failed: %v", err)
	}
	if v, _ := moduleGlobal(m, "__loader__"); v != importbootstrap.FrozenImporter {
		t.Errorf("__loader__ = %v, want FrozenImporter", v)
	}
	specVal, _ := moduleGlobal(m, "__spec__")
	spec := specVal.(*importbootstrap.ModuleSpec)
	if spec.Origin != pytypes.Object(pytypes.String("frozen")) {
		t.Errorf("frozen spec origin = %v, want frozen", spec.Origin)
	}
	if spec.Loader != importbootstrap.FrozenImporter {
		t.Errorf("frozen spec loader = %v, want FrozenImporter", spec.Loader)
	}
	if spec.Parent() != frozenName {
		t.Errorf("frozen package parent = %q, want %q", spec.Parent(), frozenName)
	}
	if v, _ := moduleGlobal(m, "__package__"); v != pytypes.Object(pytypes.String(frozenName)) {
		t.Errorf("frozen package __package__ = %v, want %s", v, frozenName)
	}
	if _, ok := moduleGlobal(m, "__path__"); !ok {
		t.Error("frozen package has no __path__")
	}
	if _, ok := moduleGlobal(m, "__file__"); ok {
		t.Error("frozen module has __file__")
	}
	if _, ok := moduleGlobal(m, "__cached__"); ok {
		t.Error("frozen module has __cached__")
	}

	const frozenModule = "__phase10_newmodule_frozen_module__"
	pytypes.RegisterFrozenModule(frozenModule, []byte{6}, false)
	m2, err := importbootstrap.NewModule(ctx.Store(), ctx, pytypes.GetModuleImpl(frozenModule))
	if err != nil {
		t.Fatalf("NewModule(frozen module) failed: %v", err)
	}
	if _, ok := moduleGlobal(m2, "__path__"); ok {
		t.Error("frozen non-package has __path__")
	}
	if v, _ := moduleGlobal(m2, "__package__"); v != pytypes.Object(pytypes.String("")) {
		t.Errorf("frozen non-package __package__ = %v, want empty", v)
	}
}

// TestPerContextModuleIsolation checks gpython's core promise: two contexts
// in one process get distinct pytypes.Module objects with distinct state, and each
// module has its own importbootstrap.ModuleSpec.
func TestPerContextModuleIsolation(t *testing.T) {
	const name = "__phase10_isolated__"
	impl := &pytypes.ModuleImpl{
		Info:    pytypes.ModuleInfo{Name: name, Doc: "isolated"},
		Globals: pytypes.NewStringDictFromMap(map[string]pytypes.Object{"counter": pytypes.Int(0)}),
	}
	pytypes.RegisterModule(impl)

	ctx1 := newSpecTestContext()
	ctx2 := newSpecTestContext()

	m1, err := importbootstrap.NewModule(ctx1.Store(), ctx1, impl)
	if err != nil {
		t.Fatalf("NewModule(ctx1) failed: %v", err)
	}
	m2, err := importbootstrap.NewModule(ctx2.Store(), ctx2, impl)
	if err != nil {
		t.Fatalf("NewModule(ctx2) failed: %v", err)
	}

	if m1 == m2 {
		t.Fatal("two contexts share one Module object")
	}
	if m1.Context != ctx1 || m2.Context != ctx2 {
		t.Error("Module.Context does not point at the creating context")
	}
	if m1.ModuleImpl != impl || m2.ModuleImpl != impl {
		t.Error("Module.ModuleImpl does not point at the implementation")
	}

	m1.Globals.Set("counter", pytypes.Int(1))
	m1.Globals.Set("only_in_one", pytypes.True)
	if v, _ := moduleGlobal(m1, "counter"); v != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("m1 counter = %v, want 1", v)
	}
	if v, _ := moduleGlobal(m2, "counter"); v != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("m2 counter = %v, want 0 (state leaked across contexts)", v)
	}
	if _, ok := moduleGlobal(m2, "only_in_one"); ok {
		t.Error("m1 global leaked into m2")
	}

	specVal1, _ := moduleGlobal(m1, "__spec__")
	specVal2, _ := moduleGlobal(m2, "__spec__")
	spec1, ok1 := specVal1.(*importbootstrap.ModuleSpec)
	spec2, ok2 := specVal2.(*importbootstrap.ModuleSpec)
	if !ok1 || !ok2 {
		t.Fatalf("__spec__ types = %T, %T; want *ModuleSpec", specVal1, specVal2)
	}
	if spec1 == spec2 {
		t.Error("two contexts share one ModuleSpec")
	}
	if spec1.Loader != importbootstrap.BuiltinImporter || spec2.Loader != importbootstrap.BuiltinImporter {
		t.Error("specs do not carry BuiltinImporter")
	}

	if got, err := ctx1.Store().GetModule(name); err != nil || got != m1 {
		t.Errorf("ctx1 GetModule = %v, %v; want m1", got, err)
	}
	if got, err := ctx2.Store().GetModule(name); err != nil || got != m2 {
		t.Errorf("ctx2 GetModule = %v, %v; want m2", got, err)
	}
}
