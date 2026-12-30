// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// _init_module_attrs and inittab/frozen table tests.
package importbootstrap_test

import (
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
	"testing"
)

// TestInitModuleAttrsBranches covers every condition of the spec's
// _init_module_attrs table: the always-set attributes, the "only when None"
// attributes with and without override, __path__ for a package and absent for
// a non-package, __file__ and __cached__ gated on _set_fileattr and a
// non-pytypes.None value, and __doc__ from the loader.
func TestInitModuleAttrsBranches(t *testing.T) {
	newModule := func() *pytypes.Module {
		return &pytypes.Module{
			ModuleImpl: &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: "probe"}},
			Globals:    pytypes.NewStringDict(),
		}
	}
	loader := &specTestLoader{doc: pytypes.String("loader doc")}
	builtins := &pytypes.Module{
		ModuleImpl: &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: "builtins"}},
		Globals:    pytypes.NewStringDictFromMap(map[string]pytypes.Object{"marker": pytypes.Int(9)}),
	}

	t.Run("fresh non-package", func(t *testing.T) {
		m := newModule()
		spec := importbootstrap.NewModuleSpec("a.b", loader, pytypes.String("origin.py"), nil, nil)
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__name__"); !ok || v != pytypes.Object(pytypes.String("a.b")) {
			t.Errorf("__name__ = %v, %v; want a.b", v, ok)
		}
		if v, ok := moduleGlobal(m, "__loader__"); !ok || v != loader {
			t.Errorf("__loader__ = %v, %v; want loader", v, ok)
		}
		if v, ok := moduleGlobal(m, "__package__"); !ok || v != pytypes.Object(pytypes.String("a")) {
			t.Errorf("__package__ = %v, %v; want a", v, ok)
		}
		if v, ok := moduleGlobal(m, "__spec__"); !ok || v != spec {
			t.Errorf("__spec__ = %v, %v; want spec", v, ok)
		}
		if _, ok := moduleGlobal(m, "__path__"); ok {
			t.Error("non-package has __path__")
		}
		if _, ok := moduleGlobal(m, "__file__"); ok {
			t.Error("__file__ set with _set_fileattr false")
		}
		if _, ok := moduleGlobal(m, "__cached__"); ok {
			t.Error("__cached__ set with _set_fileattr false")
		}
		b, ok := moduleGlobal(m, "__builtins__")
		if !ok {
			t.Fatal("__builtins__ not set")
		}
		bd, ok := b.(pytypes.StringDict)
		if !ok {
			t.Fatalf("__builtins__ type = %T, want StringDict", b)
		}
		if v, _ := bd.Get("marker"); v != pytypes.Object(pytypes.Int(9)) {
			t.Errorf("__builtins__['marker'] = %v, want 9", v)
		}
		if v, ok := moduleGlobal(m, "__doc__"); !ok || v != pytypes.Object(pytypes.String("loader doc")) {
			t.Errorf("__doc__ = %v, %v; want loader doc", v, ok)
		}
	})

	t.Run("always attributes overwrite", func(t *testing.T) {
		m := newModule()
		m.Globals.Set("__name__", pytypes.String("old name"))
		m.Globals.Set("__loader__", pytypes.String("old loader"))
		m.Globals.Set("__spec__", pytypes.String("old spec"))
		spec := importbootstrap.NewModuleSpec("new", loader, nil, nil, nil)
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, _ := moduleGlobal(m, "__name__"); v != pytypes.Object(pytypes.String("new")) {
			t.Errorf("__name__ = %v, want new", v)
		}
		if v, _ := moduleGlobal(m, "__loader__"); v != loader {
			t.Errorf("__loader__ = %v, want loader", v)
		}
		if v, _ := moduleGlobal(m, "__spec__"); v != spec {
			t.Errorf("__spec__ = %v, want spec", v)
		}
	})

	t.Run("only-when-None attributes keep existing values", func(t *testing.T) {
		m := newModule()
		m.Globals.Set("__package__", pytypes.String("kept.pkg"))
		m.Globals.Set("__builtins__", pytypes.String("kept builtins"))
		m.Globals.Set("__doc__", pytypes.String("kept doc"))
		spec := importbootstrap.NewModuleSpec("pkg.mod", loader, nil, nil, nil)
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, _ := moduleGlobal(m, "__package__"); v != pytypes.Object(pytypes.String("kept.pkg")) {
			t.Errorf("__package__ = %v, want kept.pkg", v)
		}
		if v, _ := moduleGlobal(m, "__builtins__"); v != pytypes.Object(pytypes.String("kept builtins")) {
			t.Errorf("__builtins__ = %v, want kept builtins", v)
		}
		if v, _ := moduleGlobal(m, "__doc__"); v != pytypes.Object(pytypes.String("kept doc")) {
			t.Errorf("__doc__ = %v, want kept doc", v)
		}

		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, true); err != nil {
			t.Fatalf("InitModuleAttrs(override) failed: %v", err)
		}
		if v, _ := moduleGlobal(m, "__package__"); v != pytypes.Object(pytypes.String("pkg")) {
			t.Errorf("override __package__ = %v, want pkg", v)
		}
		if v, _ := moduleGlobal(m, "__builtins__"); v != builtins.Globals {
			t.Errorf("override __builtins__ = %v, want builtins dict", v)
		}
		if v, _ := moduleGlobal(m, "__doc__"); v != pytypes.Object(pytypes.String("loader doc")) {
			t.Errorf("override __doc__ = %v, want loader doc", v)
		}
	})

	t.Run("package has __path__", func(t *testing.T) {
		m := newModule()
		spec := importbootstrap.NewModuleSpec("pkg", loader, pytypes.String("/p/pkg/__init__.py"), nil, pytypes.True)
		locs := pytypes.NewListFromStrings([]string{"/p/pkg"})
		spec.SubmoduleSearchLocations = locs
		spec.SetFileattr = true
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__path__"); !ok || v != locs {
			t.Errorf("__path__ = %v, %v; want %v", v, ok, locs)
		}
		if v, _ := moduleGlobal(m, "__package__"); v != pytypes.Object(pytypes.String("pkg")) {
			t.Errorf("package __package__ = %v, want pkg", v)
		}
		if v, ok := moduleGlobal(m, "__file__"); !ok || v != pytypes.Object(pytypes.String("/p/pkg/__init__.py")) {
			t.Errorf("__file__ = %v, %v; want origin", v, ok)
		}
	})

	t.Run("__file__ needs fileattr and origin", func(t *testing.T) {
		// _set_fileattr true, origin pytypes.None -> absent.
		m := newModule()
		spec := importbootstrap.NewModuleSpec("m", loader, nil, nil, nil)
		spec.SetFileattr = true
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__file__"); ok {
			t.Error("__file__ set with origin None")
		}
		// _set_fileattr false, origin present -> absent.
		m = newModule()
		spec = importbootstrap.NewModuleSpec("m", loader, pytypes.String("/x.py"), nil, nil)
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__file__"); ok {
			t.Error("__file__ set with _set_fileattr false")
		}
		// both present -> set.
		m = newModule()
		spec = importbootstrap.NewModuleSpec("m", loader, pytypes.String("/x.py"), nil, nil)
		spec.SetFileattr = true
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__file__"); !ok || v != pytypes.Object(pytypes.String("/x.py")) {
			t.Errorf("__file__ = %v, %v; want /x.py", v, ok)
		}
	})

	t.Run("__cached__ needs fileattr and cached", func(t *testing.T) {
		m := newModule()
		spec := importbootstrap.NewModuleSpec("m", loader, pytypes.String("/x.py"), nil, nil)
		spec.SetFileattr = true
		spec.Cached = pytypes.String("/x.pyc")
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__cached__"); !ok || v != pytypes.Object(pytypes.String("/x.pyc")) {
			t.Errorf("__cached__ = %v, %v; want /x.pyc", v, ok)
		}
		// no fileattr -> absent even with cached.
		m = newModule()
		spec = importbootstrap.NewModuleSpec("m", loader, pytypes.String("/x.py"), nil, nil)
		spec.Cached = pytypes.String("/x.pyc")
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__cached__"); ok {
			t.Error("__cached__ set with _set_fileattr false")
		}
		// fileattr with cached pytypes.None -> absent.
		m = newModule()
		spec = importbootstrap.NewModuleSpec("m", loader, pytypes.String("/x.py"), nil, nil)
		spec.SetFileattr = true
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__cached__"); ok {
			t.Error("__cached__ set with cached None")
		}
	})

	t.Run("builtins module skips itself", func(t *testing.T) {
		m := newModule()
		spec := importbootstrap.NewModuleSpec("builtins", loader, pytypes.String("built-in"), nil, nil)
		if err := importbootstrap.InitModuleAttrs(spec, m, m, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__builtins__"); ok {
			t.Error("builtins module got __builtins__")
		}
	})

	t.Run("doc None when loader supplies None", func(t *testing.T) {
		m := newModule()
		noneLoader := &specTestLoader{doc: pytypes.None}
		spec := importbootstrap.NewModuleSpec("m", noneLoader, nil, nil, nil)
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__doc__"); !ok || !specTestIsNoneObject(v) {
			t.Errorf("__doc__ = %v, %v; want None", v, ok)
		}
	})
}

// TestInittabAndFrozenTable checks that the builtin inittab is derived from
// the registered module implementations, that the frozen table holds frozen
// entries separately, and that each inittab Init creates a fresh bare module
// (CPython's create-only _inittab init function: no Context, no ModuleSpec,
// no __spec__ attribute) per spec 04 section 4.4.
func TestInittabAndFrozenTable(t *testing.T) {
	const builtinName = "__phase10_it_builtin__"
	const frozenName = "__phase10_it_frozen__"

	builtinImpl := &pytypes.ModuleImpl{
		Info:    pytypes.ModuleInfo{Name: builtinName, Doc: "it doc"},
		Globals: pytypes.NewStringDictFromMap(map[string]pytypes.Object{"answer": pytypes.Int(42)}),
	}
	pytypes.RegisterModule(builtinImpl)
	code := []byte{1, 2, 3, 4}
	pytypes.RegisterFrozenModule(frozenName, code, true)

	if impl := pytypes.GetModuleImpl(frozenName); impl == nil {
		t.Error("RegisterFrozenModule did not register a ModuleImpl")
	}

	entries := pytypes.Inittab()
	seenBuiltin := false
	for i, entry := range entries {
		if i > 0 && entries[i-1].Name > entry.Name {
			t.Errorf("Inittab is not sorted: %q before %q", entries[i-1].Name, entry.Name)
		}
		if entry.Name == frozenName {
			t.Error("Inittab contains the frozen module")
		}
		if entry.Name != builtinName {
			continue
		}
		seenBuiltin = true
		if entry.Init == nil {
			t.Fatal("inittab entry has nil Init")
		}
		m1, err := entry.Init()
		if err != nil {
			t.Fatalf("inittab Init failed: %v", err)
		}
		m2, err := entry.Init()
		if err != nil {
			t.Fatalf("second inittab Init failed: %v", err)
		}
		if m1 == m2 {
			t.Error("two Init calls returned the same Module")
		}
		if v, _ := moduleGlobal(m1, "__name__"); v != pytypes.Object(pytypes.String(builtinName)) {
			t.Errorf("Init module __name__ = %v, want %s", v, builtinName)
		}
		if v, _ := moduleGlobal(m1, "__doc__"); v != pytypes.Object(pytypes.String("it doc")) {
			t.Errorf("Init module __doc__ = %v, want it doc", v)
		}
		if v, _ := moduleGlobal(m1, "answer"); v != pytypes.Object(pytypes.Int(42)) {
			t.Errorf("Init module global answer = %v, want 42", v)
		}
		// Inittab Init is the create-only step, CPython's _inittab init
		// function (PyObject *(*)(void)): it builds a bare module from the
		// ModuleImpl with a nil Context and does not run the pipeline's
		// module_from_spec path, so __spec__ is absent. The import pipeline
		// (importbootstrap.NewModule/NewModuleWithSpec) attaches the spec and
		// initialises the attributes.
		if m1.Context != nil {
			t.Errorf("Init module Context = %v, want nil", m1.Context)
		}
		if v, ok := moduleGlobal(m1, "__spec__"); ok {
			t.Errorf("Init module sets __spec__ = %v, want absent", v)
		}
		if v, ok := moduleGlobal(m2, "__spec__"); ok {
			t.Errorf("second Init module sets __spec__ = %v, want absent", v)
		}
	}
	if !seenBuiltin {
		t.Errorf("Inittab did not contain %q", builtinName)
	}

	frozenEntries := pytypes.FrozenModules()
	seenFrozen := false
	for _, entry := range frozenEntries {
		if entry.Name != frozenName {
			continue
		}
		seenFrozen = true
		if !entry.IsPackage {
			t.Error("frozen IsPackage = false, want true")
		}
		if len(entry.Code) != len(code) {
			t.Fatalf("frozen Code length = %d, want %d", len(entry.Code), len(code))
		}
		for i := range code {
			if entry.Code[i] != code[i] {
				t.Errorf("frozen Code[%d] = %d, want %d", i, entry.Code[i], code[i])
			}
		}
		// The table must hand back copies.
		entry.Code[0] = 99
	}
	if !seenFrozen {
		t.Errorf("FrozenModules did not contain %q", frozenName)
	}
	for _, entry := range pytypes.FrozenModules() {
		if entry.Name == frozenName && entry.Code[0] != code[0] {
			t.Error("mutating a returned frozen entry changed the table")
		}
	}
}
