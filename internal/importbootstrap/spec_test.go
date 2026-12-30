// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package importbootstrap_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
)

// specTestIsNoneObject reports whether o is absent or Python's None, a local
// copy of the unexported core predicate the tests check.
func specTestIsNoneObject(o python.Object) bool {
	return o == nil || o == python.None
}

// specTestContext is a minimal python.Context so the per-context module tests do not
// need the stdlib package (which imports py and would be a cycle).
type specTestContext struct {
	store *python.ModuleStore
	done  chan struct{}
}

func newSpecTestContext() *specTestContext {
	return &specTestContext{
		store: python.NewModuleStore(),
		done:  make(chan struct{}),
	}
}

func (c *specTestContext) ResolveAndCompile(string, python.CompileOpts) (python.CompileOut, error) {
	return python.CompileOut{}, nil
}

func (c *specTestContext) ModuleInit(impl *python.ModuleImpl) (*python.Module, error) {
	return importbootstrap.NewModule(c.store, c, impl)
}

func (c *specTestContext) RunCode(*python.Code, python.StringDict, python.StringDict, python.Tuple) (python.Object, error) {
	return python.None, nil
}

func (c *specTestContext) GetModule(name string) (*python.Module, error) {
	return c.store.GetModule(name)
}

func (c *specTestContext) Store() *python.ModuleStore { return c.store }

func (c *specTestContext) Close() error { return nil }

func (c *specTestContext) Done() <-chan struct{} { return c.done }

// specTestLoader is a loader that implements GetDoc for the
// _init_module_attrs __doc__ branch.
type specTestLoader struct {
	doc python.Object
}

var specTestLoaderType = python.NewType("SpecTestLoader", "")

func (l *specTestLoader) Type() *python.Type { return specTestLoaderType }

func (l *specTestLoader) GetDoc(spec *importbootstrap.ModuleSpec) (python.Object, error) {
	return l.doc, nil
}

// moduleGlobal fetches a module global and reports whether it exists.
func moduleGlobal(m *python.Module, name string) (python.Object, bool) {
	return m.Globals.Get(name)
}

// TestModuleSpecFieldsAndParent checks the constructor's defaults, the
// parent derivation for packages and non-packages, the repr and the type
// name.
func TestModuleSpecFieldsAndParent(t *testing.T) {
	loader := &specTestLoader{doc: python.String("doc")}
	spec := importbootstrap.NewModuleSpec("a.b.c", loader, python.String("/tmp/a/b/c.py"), python.Int(5), nil)

	if spec.Name != "a.b.c" {
		t.Errorf("Name = %q, want a.b.c", spec.Name)
	}
	if spec.Loader != loader {
		t.Errorf("Loader = %v, want the loader passed in", spec.Loader)
	}
	if spec.Origin != python.Object(python.String("/tmp/a/b/c.py")) {
		t.Errorf("Origin = %v, want /tmp/a/b/c.py", spec.Origin)
	}
	if spec.LoaderState != python.Object(python.Int(5)) {
		t.Errorf("LoaderState = %v, want 5", spec.LoaderState)
	}
	if !specTestIsNoneObject(spec.SubmoduleSearchLocations) {
		t.Errorf("SubmoduleSearchLocations = %v, want None", spec.SubmoduleSearchLocations)
	}
	if !specTestIsNoneObject(spec.Cached) {
		t.Errorf("Cached = %v, want None", spec.Cached)
	}
	if spec.SetFileattr {
		t.Error("SetFileattr = true, want false")
	}
	if spec.Initializing {
		t.Error("Initializing = true, want false")
	}
	if spec.UninitializedSubmodules == nil || spec.UninitializedSubmodules.Len() != 0 {
		t.Errorf("UninitializedSubmodules = %v, want an empty list", spec.UninitializedSubmodules)
	}
	if got := spec.Parent(); got != "a.b" {
		t.Errorf("Parent of a.b.c = %q, want a.b", got)
	}

	if got := importbootstrap.NewModuleSpec("a", nil, nil, nil, nil).Parent(); got != "" {
		t.Errorf("Parent of a = %q, want empty string", got)
	}

	pkg := importbootstrap.NewModuleSpec("pkg", nil, nil, nil, python.True)
	if got := pkg.Parent(); got != "pkg" {
		t.Errorf("Parent of package pkg = %q, want pkg", got)
	}
	if pkg.SubmoduleSearchLocations == nil || specTestIsNoneObject(pkg.SubmoduleSearchLocations) {
		t.Fatalf("package SubmoduleSearchLocations = %v, want a list", pkg.SubmoduleSearchLocations)
	}
	locs, ok := pkg.SubmoduleSearchLocations.(*python.List)
	if !ok || locs.Len() != 0 {
		t.Errorf("package SubmoduleSearchLocations = %v, want empty list", pkg.SubmoduleSearchLocations)
	}

	falsePkg := importbootstrap.NewModuleSpec("pkg", nil, nil, nil, python.False)
	if !specTestIsNoneObject(falsePkg.SubmoduleSearchLocations) {
		t.Errorf("is_package=False SubmoduleSearchLocations = %v, want None", falsePkg.SubmoduleSearchLocations)
	}
	nonePkg := importbootstrap.NewModuleSpec("pkg", nil, nil, nil, python.None)
	if !specTestIsNoneObject(nonePkg.SubmoduleSearchLocations) {
		t.Errorf("is_package=None SubmoduleSearchLocations = %v, want None", nonePkg.SubmoduleSearchLocations)
	}

	if importbootstrap.ModuleSpecType.Name != "ModuleSpec" {
		t.Errorf("ModuleSpecType.Name = %q, want ModuleSpec", importbootstrap.ModuleSpecType.Name)
	}
	if spec.Type() != importbootstrap.ModuleSpecType {
		t.Errorf("spec.Type() = %v, want ModuleSpecType", spec.Type())
	}
	typeName, err := python.GetAttrString(spec.Type(), "__name__")
	if err != nil {
		t.Fatalf("GetAttrString(ModuleSpecType, __name__) failed: %v", err)
	}
	if typeName != python.Object(python.String("ModuleSpec")) {
		t.Errorf("type(spec).__name__ = %q, want ModuleSpec", typeName)
	}
}

// TestModuleSpecRepr checks the CPython 3.15 repr shape: name and loader are
// always present, origin and submodule_search_locations only when set, and
// the builtin importer prints as a class without a memory address.
func TestModuleSpecRepr(t *testing.T) {
	cases := []struct {
		name string
		spec *importbootstrap.ModuleSpec
		want string
	}{
		{
			name: "builtin",
			spec: importbootstrap.NewModuleSpec("sys", importbootstrap.BuiltinImporter, python.String("built-in"), nil, nil),
			want: "ModuleSpec(name='sys', loader=<class '_frozen_importlib.BuiltinImporter'>, origin='built-in')",
		},
		{
			name: "bare",
			spec: importbootstrap.NewModuleSpec("x", python.None, nil, nil, nil),
			want: "ModuleSpec(name='x', loader=None)",
		},
		{
			name: "package",
			spec: importbootstrap.NewModuleSpec("pkg", python.None, nil, nil, python.True),
			want: "ModuleSpec(name='pkg', loader=None, submodule_search_locations=[])",
		},
		{
			name: "with search locations",
			spec: func() *importbootstrap.ModuleSpec {
				s := importbootstrap.NewModuleSpec("pkg", importbootstrap.FrozenImporter, python.String("frozen"), nil, python.True)
				s.SubmoduleSearchLocations = python.NewListFromStrings([]string{"/tmp/pkg"})
				return s
			}(),
			want: "ModuleSpec(name='pkg', loader=<class '_frozen_importlib.FrozenImporter'>, origin='frozen', submodule_search_locations=['/tmp/pkg'])",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := python.ReprAsString(tc.spec)
			if err != nil {
				t.Fatalf("ReprAsString failed: %v", err)
			}
			if got != tc.want {
				t.Errorf("repr = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestModuleSpecAttributes checks every importbootstrap.ModuleSpec attribute reads back and
// writes as in CPython 3.15, including the derived parent and has_location.
func TestModuleSpecAttributes(t *testing.T) {
	loader := &specTestLoader{doc: python.None}
	spec := importbootstrap.NewModuleSpec("a.b", loader, python.String("origin.py"), python.Int(3), nil)

	attr := func(name string) python.Object {
		t.Helper()
		obj, err := python.GetAttrString(spec, name)
		if err != nil {
			t.Fatalf("GetAttrString(spec, %q) failed: %v", name, err)
		}
		return obj
	}
	if got := attr("name"); got != python.Object(python.String("a.b")) {
		t.Errorf("name = %v, want a.b", got)
	}
	if got := attr("loader"); got != loader {
		t.Errorf("loader = %v, want the loader", got)
	}
	if got := attr("origin"); got != python.Object(python.String("origin.py")) {
		t.Errorf("origin = %v, want origin.py", got)
	}
	if got := attr("submodule_search_locations"); !specTestIsNoneObject(got) {
		t.Errorf("submodule_search_locations = %v, want None", got)
	}
	if got := attr("loader_state"); got != python.Object(python.Int(3)) {
		t.Errorf("loader_state = %v, want 3", got)
	}
	if got := attr("cached"); !specTestIsNoneObject(got) {
		t.Errorf("cached = %v, want None", got)
	}
	if got := attr("parent"); got != python.Object(python.String("a")) {
		t.Errorf("parent = %v, want a", got)
	}
	if got := attr("_set_fileattr"); got != python.False {
		t.Errorf("_set_fileattr = %v, want False", got)
	}
	if got := attr("_initializing"); got != python.False {
		t.Errorf("_initializing = %v, want False", got)
	}
	if got := attr("has_location"); got != python.False {
		t.Errorf("has_location = %v, want False", got)
	}
	subs, ok := attr("_uninitialized_submodules").(*python.List)
	if !ok || subs.Len() != 0 {
		t.Errorf("_uninitialized_submodules = %v, want empty list", attr("_uninitialized_submodules"))
	}

	set := func(name string, value python.Object) {
		t.Helper()
		if _, err := python.SetAttrString(spec, name, value); err != nil {
			t.Fatalf("SetAttrString(spec, %q, %v) failed: %v", name, value, err)
		}
	}
	set("name", python.String("a.b.c"))
	if spec.Name != "a.b.c" {
		t.Errorf("after name set, Name = %q", spec.Name)
	}
	set("origin", python.None)
	if !specTestIsNoneObject(spec.Origin) {
		t.Errorf("after origin set, Origin = %v, want None", spec.Origin)
	}
	set("submodule_search_locations", python.NewListFromStrings([]string{"/p"}))
	if spec.SubmoduleSearchLocations == nil || specTestIsNoneObject(spec.SubmoduleSearchLocations) {
		t.Errorf("submodule_search_locations not set")
	}
	if got := spec.Parent(); got != "a.b.c" {
		t.Errorf("package parent = %q, want a.b.c", got)
	}
	set("cached", python.String("c.pyc"))
	if spec.Cached != python.Object(python.String("c.pyc")) {
		t.Errorf("Cached = %v, want c.pyc", spec.Cached)
	}
	set("_set_fileattr", python.True)
	if !spec.SetFileattr {
		t.Error("SetFileattr = false after setting _set_fileattr True")
	}
	if got := attr("has_location"); got != python.True {
		t.Errorf("has_location after _set_fileattr=True = %v, want True", got)
	}
	set("has_location", python.False)
	if spec.SetFileattr {
		t.Error("SetFileattr = true after setting has_location False")
	}
	set("_initializing", python.True)
	if !spec.Initializing {
		t.Error("Initializing = false after setting _initializing True")
	}
	subs2 := python.NewListFromStrings([]string{"child"})
	set("_uninitialized_submodules", subs2)
	if spec.UninitializedSubmodules != subs2 {
		t.Error("_uninitialized_submodules did not store the list")
	}

	if _, err := python.SetAttrString(spec, "name", python.Int(1)); !python.IsException(python.TypeError, err) {
		t.Errorf("setting a non-string name gave %v, want TypeError", err)
	}
	if _, err := python.SetAttrString(spec, "parent", python.String("x")); !python.IsException(python.AttributeError, err) {
		t.Errorf("setting parent gave %v, want AttributeError", err)
	}
	if _, err := python.SetAttrString(spec, "unknown", python.Int(1)); !python.IsException(python.AttributeError, err) {
		t.Errorf("setting unknown attribute gave %v, want AttributeError", err)
	}
	if _, err := python.GetAttrString(spec, "unknown"); !python.IsException(python.AttributeError, err) {
		t.Errorf("getting unknown attribute gave %v, want AttributeError", err)
	}
}

// TestLoaderTypes checks the three loader classes CPython's module model
// uses: the two importer singletons are class objects (type name "type" and
// a class repr without an address), and importbootstrap.SourceFileLoader is an instance
// type named importbootstrap.SourceFileLoader.
func TestLoaderTypes(t *testing.T) {
	if importbootstrap.BuiltinImporter.Name != "BuiltinImporter" {
		t.Errorf("BuiltinImporter.Name = %q", importbootstrap.BuiltinImporter.Name)
	}
	if importbootstrap.FrozenImporter.Name != "FrozenImporter" {
		t.Errorf("FrozenImporter.Name = %q", importbootstrap.FrozenImporter.Name)
	}

	loaderTypeName := func(o python.Object) string {
		t.Helper()
		res, err := python.GetAttrString(o.Type(), "__name__")
		if err != nil {
			t.Fatalf("GetAttrString(loader type, __name__) failed: %v", err)
		}
		str, ok := res.(python.String)
		if !ok {
			t.Fatalf("__name__ = %v, want string", res)
		}
		return string(str)
	}

	if got := loaderTypeName(importbootstrap.BuiltinImporter); got != "type" {
		t.Errorf("type(BuiltinImporter).__name__ = %q, want type", got)
	}
	if got := loaderTypeName(importbootstrap.FrozenImporter); got != "type" {
		t.Errorf("type(FrozenImporter).__name__ = %q, want type", got)
	}
	got, err := python.ReprAsString(importbootstrap.BuiltinImporter)
	if err != nil {
		t.Fatalf("ReprAsString(BuiltinImporter) failed: %v", err)
	}
	if got != "<class '_frozen_importlib.BuiltinImporter'>" {
		t.Errorf("repr(BuiltinImporter) = %q", got)
	}
	got, err = python.ReprAsString(importbootstrap.FrozenImporter)
	if err != nil {
		t.Fatalf("ReprAsString(FrozenImporter) failed: %v", err)
	}
	if got != "<class '_frozen_importlib.FrozenImporter'>" {
		t.Errorf("repr(FrozenImporter) = %q", got)
	}

	src := importbootstrap.NewSourceFileLoader("modx", "/tmp/modx.py")
	if got := loaderTypeName(src); got != "SourceFileLoader" {
		t.Errorf("type(SourceFileLoader).__name__ = %q, want SourceFileLoader", got)
	}
	got, err = python.ReprAsString(src)
	if err != nil {
		t.Fatalf("ReprAsString(SourceFileLoader) failed: %v", err)
	}
	if !strings.HasPrefix(got, "<_frozen_importlib_external.SourceFileLoader object at 0x") {
		t.Errorf("repr(SourceFileLoader) = %q, want CPython's object repr shape", got)
	}
	if doc, err := src.GetDoc(nil); err != nil || !specTestIsNoneObject(doc) {
		t.Errorf("SourceFileLoader.GetDoc = %v, %v; want None, nil", doc, err)
	}
	nameObj, err := python.GetAttrString(src, "name")
	if err != nil || nameObj != python.Object(python.String("modx")) {
		t.Errorf("loader.name = %v, %v; want modx", nameObj, err)
	}
	pathObj, err := python.GetAttrString(src, "path")
	if err != nil || pathObj != python.Object(python.String("/tmp/modx.py")) {
		t.Errorf("loader.path = %v, %v; want /tmp/modx.py", pathObj, err)
	}
	if _, err := python.GetAttrString(src, "missing"); !python.IsException(python.AttributeError, err) {
		t.Errorf("loader.missing gave %v, want AttributeError", err)
	}
}

// TestLoaderGetDoc checks the GetDoc(spec) doc lookup for every loader: a
// test loader supplies its own doc, a builtin module's doc comes from its
// python.ModuleImpl, and a frozen module supplies python.None.
func TestLoaderGetDoc(t *testing.T) {
	custom := &specTestLoader{doc: python.String("custom doc")}
	spec := importbootstrap.NewModuleSpec("custom", custom, nil, nil, nil)
	doc, err := importbootstrap.LoaderGetDoc(custom, spec)
	if err != nil || doc != python.Object(python.String("custom doc")) {
		t.Errorf("LoaderGetDoc(custom) = %v, %v; want custom doc", doc, err)
	}

	const builtinName = "__phase10_getdoc_builtin__"
	impl := &python.ModuleImpl{Info: python.ModuleInfo{Name: builtinName, Doc: "builtin doc"}}
	python.RegisterModule(impl)
	bspec := importbootstrap.NewModuleSpec(builtinName, importbootstrap.BuiltinImporter, python.String("built-in"), nil, nil)
	doc, err = importbootstrap.LoaderGetDoc(importbootstrap.BuiltinImporter, bspec)
	if err != nil || doc != python.Object(python.String("builtin doc")) {
		t.Errorf("LoaderGetDoc(BuiltinImporter) = %v, %v; want builtin doc", doc, err)
	}

	const emptyName = "__phase10_getdoc_empty__"
	python.RegisterModule(&python.ModuleImpl{Info: python.ModuleInfo{Name: emptyName}})
	espec := importbootstrap.NewModuleSpec(emptyName, importbootstrap.BuiltinImporter, python.String("built-in"), nil, nil)
	doc, err = importbootstrap.LoaderGetDoc(importbootstrap.BuiltinImporter, espec)
	if err != nil || !specTestIsNoneObject(doc) {
		t.Errorf("LoaderGetDoc(BuiltinImporter, no doc) = %v, %v; want None", doc, err)
	}

	fspec := importbootstrap.NewModuleSpec("frozen_x", importbootstrap.FrozenImporter, python.String("frozen"), nil, nil)
	doc, err = importbootstrap.LoaderGetDoc(importbootstrap.FrozenImporter, fspec)
	if err != nil || !specTestIsNoneObject(doc) {
		t.Errorf("LoaderGetDoc(FrozenImporter) = %v, %v; want None", doc, err)
	}
	doc, err = importbootstrap.LoaderGetDoc(python.None, spec)
	if err != nil || !specTestIsNoneObject(doc) {
		t.Errorf("LoaderGetDoc(None) = %v, %v; want None", doc, err)
	}
}

// TestInitModuleAttrsBranches covers every condition of the spec's
// _init_module_attrs table: the always-set attributes, the "only when None"
// attributes with and without override, __path__ for a package and absent for
// a non-package, __file__ and __cached__ gated on _set_fileattr and a
// non-python.None value, and __doc__ from the loader.
func TestInitModuleAttrsBranches(t *testing.T) {
	newModule := func() *python.Module {
		return &python.Module{
			ModuleImpl: &python.ModuleImpl{Info: python.ModuleInfo{Name: "probe"}},
			Globals:    python.NewStringDict(),
		}
	}
	loader := &specTestLoader{doc: python.String("loader doc")}
	builtins := &python.Module{
		ModuleImpl: &python.ModuleImpl{Info: python.ModuleInfo{Name: "builtins"}},
		Globals:    python.NewStringDictFromMap(map[string]python.Object{"marker": python.Int(9)}),
	}

	t.Run("fresh non-package", func(t *testing.T) {
		m := newModule()
		spec := importbootstrap.NewModuleSpec("a.b", loader, python.String("origin.py"), nil, nil)
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__name__"); !ok || v != python.Object(python.String("a.b")) {
			t.Errorf("__name__ = %v, %v; want a.b", v, ok)
		}
		if v, ok := moduleGlobal(m, "__loader__"); !ok || v != loader {
			t.Errorf("__loader__ = %v, %v; want loader", v, ok)
		}
		if v, ok := moduleGlobal(m, "__package__"); !ok || v != python.Object(python.String("a")) {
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
		bd, ok := b.(python.StringDict)
		if !ok {
			t.Fatalf("__builtins__ type = %T, want StringDict", b)
		}
		if v, _ := bd.Get("marker"); v != python.Object(python.Int(9)) {
			t.Errorf("__builtins__['marker'] = %v, want 9", v)
		}
		if v, ok := moduleGlobal(m, "__doc__"); !ok || v != python.Object(python.String("loader doc")) {
			t.Errorf("__doc__ = %v, %v; want loader doc", v, ok)
		}
	})

	t.Run("always attributes overwrite", func(t *testing.T) {
		m := newModule()
		m.Globals.Set("__name__", python.String("old name"))
		m.Globals.Set("__loader__", python.String("old loader"))
		m.Globals.Set("__spec__", python.String("old spec"))
		spec := importbootstrap.NewModuleSpec("new", loader, nil, nil, nil)
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, _ := moduleGlobal(m, "__name__"); v != python.Object(python.String("new")) {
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
		m.Globals.Set("__package__", python.String("kept.pkg"))
		m.Globals.Set("__builtins__", python.String("kept builtins"))
		m.Globals.Set("__doc__", python.String("kept doc"))
		spec := importbootstrap.NewModuleSpec("pkg.mod", loader, nil, nil, nil)
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, _ := moduleGlobal(m, "__package__"); v != python.Object(python.String("kept.pkg")) {
			t.Errorf("__package__ = %v, want kept.pkg", v)
		}
		if v, _ := moduleGlobal(m, "__builtins__"); v != python.Object(python.String("kept builtins")) {
			t.Errorf("__builtins__ = %v, want kept builtins", v)
		}
		if v, _ := moduleGlobal(m, "__doc__"); v != python.Object(python.String("kept doc")) {
			t.Errorf("__doc__ = %v, want kept doc", v)
		}

		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, true); err != nil {
			t.Fatalf("InitModuleAttrs(override) failed: %v", err)
		}
		if v, _ := moduleGlobal(m, "__package__"); v != python.Object(python.String("pkg")) {
			t.Errorf("override __package__ = %v, want pkg", v)
		}
		if v, _ := moduleGlobal(m, "__builtins__"); v != builtins.Globals {
			t.Errorf("override __builtins__ = %v, want builtins dict", v)
		}
		if v, _ := moduleGlobal(m, "__doc__"); v != python.Object(python.String("loader doc")) {
			t.Errorf("override __doc__ = %v, want loader doc", v)
		}
	})

	t.Run("package has __path__", func(t *testing.T) {
		m := newModule()
		spec := importbootstrap.NewModuleSpec("pkg", loader, python.String("/p/pkg/__init__.py"), nil, python.True)
		locs := python.NewListFromStrings([]string{"/p/pkg"})
		spec.SubmoduleSearchLocations = locs
		spec.SetFileattr = true
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__path__"); !ok || v != locs {
			t.Errorf("__path__ = %v, %v; want %v", v, ok, locs)
		}
		if v, _ := moduleGlobal(m, "__package__"); v != python.Object(python.String("pkg")) {
			t.Errorf("package __package__ = %v, want pkg", v)
		}
		if v, ok := moduleGlobal(m, "__file__"); !ok || v != python.Object(python.String("/p/pkg/__init__.py")) {
			t.Errorf("__file__ = %v, %v; want origin", v, ok)
		}
	})

	t.Run("__file__ needs fileattr and origin", func(t *testing.T) {
		// _set_fileattr true, origin python.None -> absent.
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
		spec = importbootstrap.NewModuleSpec("m", loader, python.String("/x.py"), nil, nil)
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__file__"); ok {
			t.Error("__file__ set with _set_fileattr false")
		}
		// both present -> set.
		m = newModule()
		spec = importbootstrap.NewModuleSpec("m", loader, python.String("/x.py"), nil, nil)
		spec.SetFileattr = true
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__file__"); !ok || v != python.Object(python.String("/x.py")) {
			t.Errorf("__file__ = %v, %v; want /x.py", v, ok)
		}
	})

	t.Run("__cached__ needs fileattr and cached", func(t *testing.T) {
		m := newModule()
		spec := importbootstrap.NewModuleSpec("m", loader, python.String("/x.py"), nil, nil)
		spec.SetFileattr = true
		spec.Cached = python.String("/x.pyc")
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__cached__"); !ok || v != python.Object(python.String("/x.pyc")) {
			t.Errorf("__cached__ = %v, %v; want /x.pyc", v, ok)
		}
		// no fileattr -> absent even with cached.
		m = newModule()
		spec = importbootstrap.NewModuleSpec("m", loader, python.String("/x.py"), nil, nil)
		spec.Cached = python.String("/x.pyc")
		if err := importbootstrap.InitModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__cached__"); ok {
			t.Error("__cached__ set with _set_fileattr false")
		}
		// fileattr with cached python.None -> absent.
		m = newModule()
		spec = importbootstrap.NewModuleSpec("m", loader, python.String("/x.py"), nil, nil)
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
		spec := importbootstrap.NewModuleSpec("builtins", loader, python.String("built-in"), nil, nil)
		if err := importbootstrap.InitModuleAttrs(spec, m, m, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__builtins__"); ok {
			t.Error("builtins module got __builtins__")
		}
	})

	t.Run("doc None when loader supplies None", func(t *testing.T) {
		m := newModule()
		noneLoader := &specTestLoader{doc: python.None}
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
// entries separately, and that each inittab Init creates a fresh module.
func TestInittabAndFrozenTable(t *testing.T) {
	const builtinName = "__phase10_it_builtin__"
	const frozenName = "__phase10_it_frozen__"

	builtinImpl := &python.ModuleImpl{
		Info:    python.ModuleInfo{Name: builtinName, Doc: "it doc"},
		Globals: python.NewStringDictFromMap(map[string]python.Object{"answer": python.Int(42)}),
	}
	python.RegisterModule(builtinImpl)
	code := []byte{1, 2, 3, 4}
	python.RegisterFrozenModule(frozenName, code, true)

	if impl := python.GetModuleImpl(frozenName); impl == nil {
		t.Error("RegisterFrozenModule did not register a ModuleImpl")
	}

	entries := python.Inittab()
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
		if v, _ := moduleGlobal(m1, "__name__"); v != python.Object(python.String(builtinName)) {
			t.Errorf("Init module __name__ = %v, want %s", v, builtinName)
		}
		if v, _ := moduleGlobal(m1, "__doc__"); v != python.Object(python.String("it doc")) {
			t.Errorf("Init module __doc__ = %v, want it doc", v)
		}
		if v, _ := moduleGlobal(m1, "answer"); v != python.Object(python.Int(42)) {
			t.Errorf("Init module global answer = %v, want 42", v)
		}
		spec1, _ := moduleGlobal(m1, "__spec__")
		spec2, _ := moduleGlobal(m2, "__spec__")
		if spec1 == spec2 {
			t.Error("two Init calls share a ModuleSpec")
		}
		spec, ok := spec1.(*importbootstrap.ModuleSpec)
		if !ok {
			t.Fatalf("__spec__ = %T, want *ModuleSpec", spec1)
		}
		if spec.Origin != python.Object(python.String("built-in")) {
			t.Errorf("builtin spec origin = %v, want built-in", spec.Origin)
		}
		if spec.Loader != importbootstrap.BuiltinImporter {
			t.Errorf("builtin spec loader = %v, want BuiltinImporter", spec.Loader)
		}
	}
	if !seenBuiltin {
		t.Errorf("Inittab did not contain %q", builtinName)
	}

	frozenEntries := python.FrozenModules()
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
	for _, entry := range python.FrozenModules() {
		if entry.Name == frozenName && entry.Code[0] != code[0] {
			t.Error("mutating a returned frozen entry changed the table")
		}
	}
}

// TestNewModuleBuiltinAndBuiltins checks a builtin module's spec and special
// attributes and that a later module gets the builtins dict as __builtins__
// while the builtins module itself does not.
func TestNewModuleBuiltinAndBuiltins(t *testing.T) {
	ctx := newSpecTestContext()

	builtinsModule, err := importbootstrap.NewModule(ctx.Store(), ctx, &python.ModuleImpl{
		Info:    python.ModuleInfo{Name: "builtins"},
		Globals: python.NewStringDictFromMap(map[string]python.Object{"builtin_marker": python.Int(1)}),
	})
	if err != nil {
		t.Fatalf("NewModule(builtins) failed: %v", err)
	}
	if _, ok := moduleGlobal(builtinsModule, "__builtins__"); ok {
		t.Error("builtins module has __builtins__")
	}

	const name = "__phase10_newmodule_builtin__"
	impl := &python.ModuleImpl{
		Info:    python.ModuleInfo{Name: name, Doc: "new module doc"},
		Globals: python.NewStringDictFromMap(map[string]python.Object{"value": python.Int(7)}),
	}
	python.RegisterModule(impl)
	m, err := importbootstrap.NewModule(ctx.Store(), ctx, impl)
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	if m.Context != ctx {
		t.Error("Module.Context is not the creating context")
	}
	if v, _ := moduleGlobal(m, "__name__"); v != python.Object(python.String(name)) {
		t.Errorf("__name__ = %v, want %s", v, name)
	}
	if v, _ := moduleGlobal(m, "__package__"); v != python.Object(python.String("")) {
		t.Errorf("__package__ = %v, want empty string", v)
	}
	if v, _ := moduleGlobal(m, "__loader__"); v != importbootstrap.BuiltinImporter {
		t.Errorf("__loader__ = %v, want BuiltinImporter", v)
	}
	if v, _ := moduleGlobal(m, "__doc__"); v != python.Object(python.String("new module doc")) {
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
	if spec.Name != name || spec.Origin != python.Object(python.String("built-in")) || spec.Loader != importbootstrap.BuiltinImporter {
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

	modImpl := &python.ModuleImpl{
		Info: python.ModuleInfo{Name: "__phase10_file__", FileDesc: "/tmp/phase10probe/modx.py"},
	}
	m, err := importbootstrap.NewModule(ctx.Store(), ctx, modImpl)
	if err != nil {
		t.Fatalf("NewModule(file) failed: %v", err)
	}
	if v, _ := moduleGlobal(m, "__file__"); v != python.Object(python.String("/tmp/phase10probe/modx.py")) {
		t.Errorf("__file__ = %v, want the origin path", v)
	}
	if v, _ := moduleGlobal(m, "__package__"); v != python.Object(python.String("")) {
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
	if spec.Origin != python.Object(python.String("/tmp/phase10probe/modx.py")) {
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

	pkgImpl := &python.ModuleImpl{
		Info: python.ModuleInfo{Name: "__phase10_pkg__", FileDesc: "/tmp/phase10probe/pkg/__init__.py"},
	}
	pkg, err := importbootstrap.NewModule(ctx.Store(), ctx, pkgImpl)
	if err != nil {
		t.Fatalf("NewModule(package) failed: %v", err)
	}
	pathVal, ok := moduleGlobal(pkg, "__path__")
	if !ok {
		t.Fatal("package has no __path__")
	}
	pathList, ok := pathVal.(*python.List)
	if !ok || len(pathList.Items) != 1 || pathList.Items[0] != python.Object(python.String("/tmp/phase10probe/pkg")) {
		t.Errorf("package __path__ = %v, want [/tmp/phase10probe/pkg]", pathVal)
	}
	if v, _ := moduleGlobal(pkg, "__package__"); v != python.Object(python.String("__phase10_pkg__")) {
		t.Errorf("package __package__ = %v, want __phase10_pkg__", v)
	}
	if v, _ := moduleGlobal(pkg, "__file__"); v != python.Object(python.String("/tmp/phase10probe/pkg/__init__.py")) {
		t.Errorf("package __file__ = %v", v)
	}
}

// TestNewModuleFrozen checks a frozen table entry produces a frozen spec:
// importbootstrap.FrozenImporter, origin "frozen", and __path__ only when IsPackage.
func TestNewModuleFrozen(t *testing.T) {
	const frozenName = "__phase10_newmodule_frozen__"
	python.RegisterFrozenModule(frozenName, []byte{9, 8, 7}, true)
	ctx := newSpecTestContext()
	m, err := importbootstrap.NewModule(ctx.Store(), ctx, python.GetModuleImpl(frozenName))
	if err != nil {
		t.Fatalf("NewModule(frozen) failed: %v", err)
	}
	if v, _ := moduleGlobal(m, "__loader__"); v != importbootstrap.FrozenImporter {
		t.Errorf("__loader__ = %v, want FrozenImporter", v)
	}
	specVal, _ := moduleGlobal(m, "__spec__")
	spec := specVal.(*importbootstrap.ModuleSpec)
	if spec.Origin != python.Object(python.String("frozen")) {
		t.Errorf("frozen spec origin = %v, want frozen", spec.Origin)
	}
	if spec.Loader != importbootstrap.FrozenImporter {
		t.Errorf("frozen spec loader = %v, want FrozenImporter", spec.Loader)
	}
	if spec.Parent() != frozenName {
		t.Errorf("frozen package parent = %q, want %q", spec.Parent(), frozenName)
	}
	if v, _ := moduleGlobal(m, "__package__"); v != python.Object(python.String(frozenName)) {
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
	python.RegisterFrozenModule(frozenModule, []byte{6}, false)
	m2, err := importbootstrap.NewModule(ctx.Store(), ctx, python.GetModuleImpl(frozenModule))
	if err != nil {
		t.Fatalf("NewModule(frozen module) failed: %v", err)
	}
	if _, ok := moduleGlobal(m2, "__path__"); ok {
		t.Error("frozen non-package has __path__")
	}
	if v, _ := moduleGlobal(m2, "__package__"); v != python.Object(python.String("")) {
		t.Errorf("frozen non-package __package__ = %v, want empty", v)
	}
}

// TestPerContextModuleIsolation checks gpython's core promise: two contexts
// in one process get distinct python.Module objects with distinct state, and each
// module has its own importbootstrap.ModuleSpec.
func TestPerContextModuleIsolation(t *testing.T) {
	const name = "__phase10_isolated__"
	impl := &python.ModuleImpl{
		Info:    python.ModuleInfo{Name: name, Doc: "isolated"},
		Globals: python.NewStringDictFromMap(map[string]python.Object{"counter": python.Int(0)}),
	}
	python.RegisterModule(impl)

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

	m1.Globals.Set("counter", python.Int(1))
	m1.Globals.Set("only_in_one", python.True)
	if v, _ := moduleGlobal(m1, "counter"); v != python.Object(python.Int(1)) {
		t.Errorf("m1 counter = %v, want 1", v)
	}
	if v, _ := moduleGlobal(m2, "counter"); v != python.Object(python.Int(0)) {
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
