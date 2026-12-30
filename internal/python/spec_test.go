// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package python

import (
	"strings"
	"testing"
)

// specTestContext is a minimal Context so the per-context module tests do not
// need the stdlib package (which imports py and would be a cycle).
type specTestContext struct {
	store *ModuleStore
	done  chan struct{}
}

func newSpecTestContext() *specTestContext {
	return &specTestContext{
		store: NewModuleStore(),
		done:  make(chan struct{}),
	}
}

func (c *specTestContext) ResolveAndCompile(string, CompileOpts) (CompileOut, error) {
	return CompileOut{}, nil
}

func (c *specTestContext) ModuleInit(impl *ModuleImpl) (*Module, error) {
	return c.store.NewModule(c, impl)
}

func (c *specTestContext) RunCode(*Code, StringDict, StringDict, Tuple) (Object, error) {
	return None, nil
}

func (c *specTestContext) GetModule(name string) (*Module, error) {
	return c.store.GetModule(name)
}

func (c *specTestContext) Store() *ModuleStore { return c.store }

func (c *specTestContext) Close() error { return nil }

func (c *specTestContext) Done() <-chan struct{} { return c.done }

// specTestLoader is a loader that implements GetDoc for the
// _init_module_attrs __doc__ branch.
type specTestLoader struct {
	doc Object
}

var specTestLoaderType = NewType("SpecTestLoader", "")

func (l *specTestLoader) Type() *Type { return specTestLoaderType }

func (l *specTestLoader) GetDoc(spec *ModuleSpec) (Object, error) {
	return l.doc, nil
}

// moduleGlobal fetches a module global and reports whether it exists.
func moduleGlobal(m *Module, name string) (Object, bool) {
	return m.Globals.Get(name)
}

// TestModuleSpecFieldsAndParent checks the constructor's defaults, the
// parent derivation for packages and non-packages, the repr and the type
// name.
func TestModuleSpecFieldsAndParent(t *testing.T) {
	loader := &specTestLoader{doc: String("doc")}
	spec := NewModuleSpec("a.b.c", loader, String("/tmp/a/b/c.py"), Int(5), nil)

	if spec.Name != "a.b.c" {
		t.Errorf("Name = %q, want a.b.c", spec.Name)
	}
	if spec.Loader != loader {
		t.Errorf("Loader = %v, want the loader passed in", spec.Loader)
	}
	if spec.Origin != Object(String("/tmp/a/b/c.py")) {
		t.Errorf("Origin = %v, want /tmp/a/b/c.py", spec.Origin)
	}
	if spec.LoaderState != Object(Int(5)) {
		t.Errorf("LoaderState = %v, want 5", spec.LoaderState)
	}
	if !isNoneObject(spec.SubmoduleSearchLocations) {
		t.Errorf("SubmoduleSearchLocations = %v, want None", spec.SubmoduleSearchLocations)
	}
	if !isNoneObject(spec.Cached) {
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

	if got := NewModuleSpec("a", nil, nil, nil, nil).Parent(); got != "" {
		t.Errorf("Parent of a = %q, want empty string", got)
	}

	pkg := NewModuleSpec("pkg", nil, nil, nil, True)
	if got := pkg.Parent(); got != "pkg" {
		t.Errorf("Parent of package pkg = %q, want pkg", got)
	}
	if pkg.SubmoduleSearchLocations == nil || isNoneObject(pkg.SubmoduleSearchLocations) {
		t.Fatalf("package SubmoduleSearchLocations = %v, want a list", pkg.SubmoduleSearchLocations)
	}
	locs, ok := pkg.SubmoduleSearchLocations.(*List)
	if !ok || locs.Len() != 0 {
		t.Errorf("package SubmoduleSearchLocations = %v, want empty list", pkg.SubmoduleSearchLocations)
	}

	falsePkg := NewModuleSpec("pkg", nil, nil, nil, False)
	if !isNoneObject(falsePkg.SubmoduleSearchLocations) {
		t.Errorf("is_package=False SubmoduleSearchLocations = %v, want None", falsePkg.SubmoduleSearchLocations)
	}
	nonePkg := NewModuleSpec("pkg", nil, nil, nil, None)
	if !isNoneObject(nonePkg.SubmoduleSearchLocations) {
		t.Errorf("is_package=None SubmoduleSearchLocations = %v, want None", nonePkg.SubmoduleSearchLocations)
	}

	if ModuleSpecType.Name != "ModuleSpec" {
		t.Errorf("ModuleSpecType.Name = %q, want ModuleSpec", ModuleSpecType.Name)
	}
	if spec.Type() != ModuleSpecType {
		t.Errorf("spec.Type() = %v, want ModuleSpecType", spec.Type())
	}
	typeName, err := GetAttrString(spec.Type(), "__name__")
	if err != nil {
		t.Fatalf("GetAttrString(ModuleSpecType, __name__) failed: %v", err)
	}
	if typeName != Object(String("ModuleSpec")) {
		t.Errorf("type(spec).__name__ = %q, want ModuleSpec", typeName)
	}
}

// TestModuleSpecRepr checks the CPython 3.15 repr shape: name and loader are
// always present, origin and submodule_search_locations only when set, and
// the builtin importer prints as a class without a memory address.
func TestModuleSpecRepr(t *testing.T) {
	cases := []struct {
		name string
		spec *ModuleSpec
		want string
	}{
		{
			name: "builtin",
			spec: NewModuleSpec("sys", BuiltinImporter, String("built-in"), nil, nil),
			want: "ModuleSpec(name='sys', loader=<class '_frozen_importlib.BuiltinImporter'>, origin='built-in')",
		},
		{
			name: "bare",
			spec: NewModuleSpec("x", None, nil, nil, nil),
			want: "ModuleSpec(name='x', loader=None)",
		},
		{
			name: "package",
			spec: NewModuleSpec("pkg", None, nil, nil, True),
			want: "ModuleSpec(name='pkg', loader=None, submodule_search_locations=[])",
		},
		{
			name: "with search locations",
			spec: func() *ModuleSpec {
				s := NewModuleSpec("pkg", FrozenImporter, String("frozen"), nil, True)
				s.SubmoduleSearchLocations = NewListFromStrings([]string{"/tmp/pkg"})
				return s
			}(),
			want: "ModuleSpec(name='pkg', loader=<class '_frozen_importlib.FrozenImporter'>, origin='frozen', submodule_search_locations=['/tmp/pkg'])",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ReprAsString(tc.spec)
			if err != nil {
				t.Fatalf("ReprAsString failed: %v", err)
			}
			if got != tc.want {
				t.Errorf("repr = %q, want %q", got, tc.want)
			}
		})
	}
}

// TestModuleSpecAttributes checks every ModuleSpec attribute reads back and
// writes as in CPython 3.15, including the derived parent and has_location.
func TestModuleSpecAttributes(t *testing.T) {
	loader := &specTestLoader{doc: None}
	spec := NewModuleSpec("a.b", loader, String("origin.py"), Int(3), nil)

	attr := func(name string) Object {
		t.Helper()
		obj, err := GetAttrString(spec, name)
		if err != nil {
			t.Fatalf("GetAttrString(spec, %q) failed: %v", name, err)
		}
		return obj
	}
	if got := attr("name"); got != Object(String("a.b")) {
		t.Errorf("name = %v, want a.b", got)
	}
	if got := attr("loader"); got != loader {
		t.Errorf("loader = %v, want the loader", got)
	}
	if got := attr("origin"); got != Object(String("origin.py")) {
		t.Errorf("origin = %v, want origin.py", got)
	}
	if got := attr("submodule_search_locations"); !isNoneObject(got) {
		t.Errorf("submodule_search_locations = %v, want None", got)
	}
	if got := attr("loader_state"); got != Object(Int(3)) {
		t.Errorf("loader_state = %v, want 3", got)
	}
	if got := attr("cached"); !isNoneObject(got) {
		t.Errorf("cached = %v, want None", got)
	}
	if got := attr("parent"); got != Object(String("a")) {
		t.Errorf("parent = %v, want a", got)
	}
	if got := attr("_set_fileattr"); got != False {
		t.Errorf("_set_fileattr = %v, want False", got)
	}
	if got := attr("_initializing"); got != False {
		t.Errorf("_initializing = %v, want False", got)
	}
	if got := attr("has_location"); got != False {
		t.Errorf("has_location = %v, want False", got)
	}
	subs, ok := attr("_uninitialized_submodules").(*List)
	if !ok || subs.Len() != 0 {
		t.Errorf("_uninitialized_submodules = %v, want empty list", attr("_uninitialized_submodules"))
	}

	set := func(name string, value Object) {
		t.Helper()
		if _, err := SetAttrString(spec, name, value); err != nil {
			t.Fatalf("SetAttrString(spec, %q, %v) failed: %v", name, value, err)
		}
	}
	set("name", String("a.b.c"))
	if spec.Name != "a.b.c" {
		t.Errorf("after name set, Name = %q", spec.Name)
	}
	set("origin", None)
	if !isNoneObject(spec.Origin) {
		t.Errorf("after origin set, Origin = %v, want None", spec.Origin)
	}
	set("submodule_search_locations", NewListFromStrings([]string{"/p"}))
	if spec.SubmoduleSearchLocations == nil || isNoneObject(spec.SubmoduleSearchLocations) {
		t.Errorf("submodule_search_locations not set")
	}
	if got := spec.Parent(); got != "a.b.c" {
		t.Errorf("package parent = %q, want a.b.c", got)
	}
	set("cached", String("c.pyc"))
	if spec.Cached != Object(String("c.pyc")) {
		t.Errorf("Cached = %v, want c.pyc", spec.Cached)
	}
	set("_set_fileattr", True)
	if !spec.SetFileattr {
		t.Error("SetFileattr = false after setting _set_fileattr True")
	}
	if got := attr("has_location"); got != True {
		t.Errorf("has_location after _set_fileattr=True = %v, want True", got)
	}
	set("has_location", False)
	if spec.SetFileattr {
		t.Error("SetFileattr = true after setting has_location False")
	}
	set("_initializing", True)
	if !spec.Initializing {
		t.Error("Initializing = false after setting _initializing True")
	}
	subs2 := NewListFromStrings([]string{"child"})
	set("_uninitialized_submodules", subs2)
	if spec.UninitializedSubmodules != subs2 {
		t.Error("_uninitialized_submodules did not store the list")
	}

	if _, err := SetAttrString(spec, "name", Int(1)); !IsException(TypeError, err) {
		t.Errorf("setting a non-string name gave %v, want TypeError", err)
	}
	if _, err := SetAttrString(spec, "parent", String("x")); !IsException(AttributeError, err) {
		t.Errorf("setting parent gave %v, want AttributeError", err)
	}
	if _, err := SetAttrString(spec, "unknown", Int(1)); !IsException(AttributeError, err) {
		t.Errorf("setting unknown attribute gave %v, want AttributeError", err)
	}
	if _, err := GetAttrString(spec, "unknown"); !IsException(AttributeError, err) {
		t.Errorf("getting unknown attribute gave %v, want AttributeError", err)
	}
}

// TestLoaderTypes checks the three loader classes CPython's module model
// uses: the two importer singletons are class objects (type name "type" and
// a class repr without an address), and SourceFileLoader is an instance
// type named SourceFileLoader.
func TestLoaderTypes(t *testing.T) {
	if BuiltinImporter.Name != "BuiltinImporter" {
		t.Errorf("BuiltinImporter.Name = %q", BuiltinImporter.Name)
	}
	if FrozenImporter.Name != "FrozenImporter" {
		t.Errorf("FrozenImporter.Name = %q", FrozenImporter.Name)
	}

	loaderTypeName := func(o Object) string {
		t.Helper()
		res, err := GetAttrString(o.Type(), "__name__")
		if err != nil {
			t.Fatalf("GetAttrString(loader type, __name__) failed: %v", err)
		}
		str, ok := res.(String)
		if !ok {
			t.Fatalf("__name__ = %v, want string", res)
		}
		return string(str)
	}

	if got := loaderTypeName(BuiltinImporter); got != "type" {
		t.Errorf("type(BuiltinImporter).__name__ = %q, want type", got)
	}
	if got := loaderTypeName(FrozenImporter); got != "type" {
		t.Errorf("type(FrozenImporter).__name__ = %q, want type", got)
	}
	got, err := ReprAsString(BuiltinImporter)
	if err != nil {
		t.Fatalf("ReprAsString(BuiltinImporter) failed: %v", err)
	}
	if got != "<class '_frozen_importlib.BuiltinImporter'>" {
		t.Errorf("repr(BuiltinImporter) = %q", got)
	}
	got, err = ReprAsString(FrozenImporter)
	if err != nil {
		t.Fatalf("ReprAsString(FrozenImporter) failed: %v", err)
	}
	if got != "<class '_frozen_importlib.FrozenImporter'>" {
		t.Errorf("repr(FrozenImporter) = %q", got)
	}

	src := NewSourceFileLoader("modx", "/tmp/modx.py")
	if got := loaderTypeName(src); got != "SourceFileLoader" {
		t.Errorf("type(SourceFileLoader).__name__ = %q, want SourceFileLoader", got)
	}
	got, err = ReprAsString(src)
	if err != nil {
		t.Fatalf("ReprAsString(SourceFileLoader) failed: %v", err)
	}
	if !strings.HasPrefix(got, "<_frozen_importlib_external.SourceFileLoader object at 0x") {
		t.Errorf("repr(SourceFileLoader) = %q, want CPython's object repr shape", got)
	}
	if doc, err := src.GetDoc(nil); err != nil || !isNoneObject(doc) {
		t.Errorf("SourceFileLoader.GetDoc = %v, %v; want None, nil", doc, err)
	}
	nameObj, err := GetAttrString(src, "name")
	if err != nil || nameObj != Object(String("modx")) {
		t.Errorf("loader.name = %v, %v; want modx", nameObj, err)
	}
	pathObj, err := GetAttrString(src, "path")
	if err != nil || pathObj != Object(String("/tmp/modx.py")) {
		t.Errorf("loader.path = %v, %v; want /tmp/modx.py", pathObj, err)
	}
	if _, err := GetAttrString(src, "missing"); !IsException(AttributeError, err) {
		t.Errorf("loader.missing gave %v, want AttributeError", err)
	}
}

// TestLoaderGetDoc checks the GetDoc(spec) doc lookup for every loader: a
// test loader supplies its own doc, a builtin module's doc comes from its
// ModuleImpl, and a frozen module supplies None.
func TestLoaderGetDoc(t *testing.T) {
	custom := &specTestLoader{doc: String("custom doc")}
	spec := NewModuleSpec("custom", custom, nil, nil, nil)
	doc, err := loaderGetDoc(custom, spec)
	if err != nil || doc != Object(String("custom doc")) {
		t.Errorf("loaderGetDoc(custom) = %v, %v; want custom doc", doc, err)
	}

	const builtinName = "__phase10_getdoc_builtin__"
	impl := &ModuleImpl{Info: ModuleInfo{Name: builtinName, Doc: "builtin doc"}}
	RegisterModule(impl)
	bspec := NewModuleSpec(builtinName, BuiltinImporter, String("built-in"), nil, nil)
	doc, err = loaderGetDoc(BuiltinImporter, bspec)
	if err != nil || doc != Object(String("builtin doc")) {
		t.Errorf("loaderGetDoc(BuiltinImporter) = %v, %v; want builtin doc", doc, err)
	}

	const emptyName = "__phase10_getdoc_empty__"
	RegisterModule(&ModuleImpl{Info: ModuleInfo{Name: emptyName}})
	espec := NewModuleSpec(emptyName, BuiltinImporter, String("built-in"), nil, nil)
	doc, err = loaderGetDoc(BuiltinImporter, espec)
	if err != nil || !isNoneObject(doc) {
		t.Errorf("loaderGetDoc(BuiltinImporter, no doc) = %v, %v; want None", doc, err)
	}

	fspec := NewModuleSpec("frozen_x", FrozenImporter, String("frozen"), nil, nil)
	doc, err = loaderGetDoc(FrozenImporter, fspec)
	if err != nil || !isNoneObject(doc) {
		t.Errorf("loaderGetDoc(FrozenImporter) = %v, %v; want None", doc, err)
	}
	doc, err = loaderGetDoc(None, spec)
	if err != nil || !isNoneObject(doc) {
		t.Errorf("loaderGetDoc(None) = %v, %v; want None", doc, err)
	}
}

// TestInitModuleAttrsBranches covers every condition of the spec's
// _init_module_attrs table: the always-set attributes, the "only when None"
// attributes with and without override, __path__ for a package and absent for
// a non-package, __file__ and __cached__ gated on _set_fileattr and a
// non-None value, and __doc__ from the loader.
func TestInitModuleAttrsBranches(t *testing.T) {
	newModule := func() *Module {
		return &Module{
			ModuleImpl: &ModuleImpl{Info: ModuleInfo{Name: "probe"}},
			Globals:    NewStringDict(),
		}
	}
	loader := &specTestLoader{doc: String("loader doc")}
	builtins := &Module{
		ModuleImpl: &ModuleImpl{Info: ModuleInfo{Name: "builtins"}},
		Globals:    NewStringDictFromMap(map[string]Object{"marker": Int(9)}),
	}

	t.Run("fresh non-package", func(t *testing.T) {
		m := newModule()
		spec := NewModuleSpec("a.b", loader, String("origin.py"), nil, nil)
		if err := initModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__name__"); !ok || v != Object(String("a.b")) {
			t.Errorf("__name__ = %v, %v; want a.b", v, ok)
		}
		if v, ok := moduleGlobal(m, "__loader__"); !ok || v != loader {
			t.Errorf("__loader__ = %v, %v; want loader", v, ok)
		}
		if v, ok := moduleGlobal(m, "__package__"); !ok || v != Object(String("a")) {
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
		bd, ok := b.(StringDict)
		if !ok {
			t.Fatalf("__builtins__ type = %T, want StringDict", b)
		}
		if v, _ := bd.Get("marker"); v != Object(Int(9)) {
			t.Errorf("__builtins__['marker'] = %v, want 9", v)
		}
		if v, ok := moduleGlobal(m, "__doc__"); !ok || v != Object(String("loader doc")) {
			t.Errorf("__doc__ = %v, %v; want loader doc", v, ok)
		}
	})

	t.Run("always attributes overwrite", func(t *testing.T) {
		m := newModule()
		m.Globals.Set("__name__", String("old name"))
		m.Globals.Set("__loader__", String("old loader"))
		m.Globals.Set("__spec__", String("old spec"))
		spec := NewModuleSpec("new", loader, nil, nil, nil)
		if err := initModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, _ := moduleGlobal(m, "__name__"); v != Object(String("new")) {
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
		m.Globals.Set("__package__", String("kept.pkg"))
		m.Globals.Set("__builtins__", String("kept builtins"))
		m.Globals.Set("__doc__", String("kept doc"))
		spec := NewModuleSpec("pkg.mod", loader, nil, nil, nil)
		if err := initModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, _ := moduleGlobal(m, "__package__"); v != Object(String("kept.pkg")) {
			t.Errorf("__package__ = %v, want kept.pkg", v)
		}
		if v, _ := moduleGlobal(m, "__builtins__"); v != Object(String("kept builtins")) {
			t.Errorf("__builtins__ = %v, want kept builtins", v)
		}
		if v, _ := moduleGlobal(m, "__doc__"); v != Object(String("kept doc")) {
			t.Errorf("__doc__ = %v, want kept doc", v)
		}

		if err := initModuleAttrs(spec, m, builtins, true); err != nil {
			t.Fatalf("initModuleAttrs(override) failed: %v", err)
		}
		if v, _ := moduleGlobal(m, "__package__"); v != Object(String("pkg")) {
			t.Errorf("override __package__ = %v, want pkg", v)
		}
		if v, _ := moduleGlobal(m, "__builtins__"); v != builtins.Globals {
			t.Errorf("override __builtins__ = %v, want builtins dict", v)
		}
		if v, _ := moduleGlobal(m, "__doc__"); v != Object(String("loader doc")) {
			t.Errorf("override __doc__ = %v, want loader doc", v)
		}
	})

	t.Run("package has __path__", func(t *testing.T) {
		m := newModule()
		spec := NewModuleSpec("pkg", loader, String("/p/pkg/__init__.py"), nil, True)
		locs := NewListFromStrings([]string{"/p/pkg"})
		spec.SubmoduleSearchLocations = locs
		spec.SetFileattr = true
		if err := initModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__path__"); !ok || v != locs {
			t.Errorf("__path__ = %v, %v; want %v", v, ok, locs)
		}
		if v, _ := moduleGlobal(m, "__package__"); v != Object(String("pkg")) {
			t.Errorf("package __package__ = %v, want pkg", v)
		}
		if v, ok := moduleGlobal(m, "__file__"); !ok || v != Object(String("/p/pkg/__init__.py")) {
			t.Errorf("__file__ = %v, %v; want origin", v, ok)
		}
	})

	t.Run("__file__ needs fileattr and origin", func(t *testing.T) {
		// _set_fileattr true, origin None -> absent.
		m := newModule()
		spec := NewModuleSpec("m", loader, nil, nil, nil)
		spec.SetFileattr = true
		if err := initModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__file__"); ok {
			t.Error("__file__ set with origin None")
		}
		// _set_fileattr false, origin present -> absent.
		m = newModule()
		spec = NewModuleSpec("m", loader, String("/x.py"), nil, nil)
		if err := initModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__file__"); ok {
			t.Error("__file__ set with _set_fileattr false")
		}
		// both present -> set.
		m = newModule()
		spec = NewModuleSpec("m", loader, String("/x.py"), nil, nil)
		spec.SetFileattr = true
		if err := initModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__file__"); !ok || v != Object(String("/x.py")) {
			t.Errorf("__file__ = %v, %v; want /x.py", v, ok)
		}
	})

	t.Run("__cached__ needs fileattr and cached", func(t *testing.T) {
		m := newModule()
		spec := NewModuleSpec("m", loader, String("/x.py"), nil, nil)
		spec.SetFileattr = true
		spec.Cached = String("/x.pyc")
		if err := initModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__cached__"); !ok || v != Object(String("/x.pyc")) {
			t.Errorf("__cached__ = %v, %v; want /x.pyc", v, ok)
		}
		// no fileattr -> absent even with cached.
		m = newModule()
		spec = NewModuleSpec("m", loader, String("/x.py"), nil, nil)
		spec.Cached = String("/x.pyc")
		if err := initModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__cached__"); ok {
			t.Error("__cached__ set with _set_fileattr false")
		}
		// fileattr with cached None -> absent.
		m = newModule()
		spec = NewModuleSpec("m", loader, String("/x.py"), nil, nil)
		spec.SetFileattr = true
		if err := initModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__cached__"); ok {
			t.Error("__cached__ set with cached None")
		}
	})

	t.Run("builtins module skips itself", func(t *testing.T) {
		m := newModule()
		spec := NewModuleSpec("builtins", loader, String("built-in"), nil, nil)
		if err := initModuleAttrs(spec, m, m, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if _, ok := moduleGlobal(m, "__builtins__"); ok {
			t.Error("builtins module got __builtins__")
		}
	})

	t.Run("doc None when loader supplies None", func(t *testing.T) {
		m := newModule()
		noneLoader := &specTestLoader{doc: None}
		spec := NewModuleSpec("m", noneLoader, nil, nil, nil)
		if err := initModuleAttrs(spec, m, builtins, false); err != nil {
			t.Fatalf("initModuleAttrs failed: %v", err)
		}
		if v, ok := moduleGlobal(m, "__doc__"); !ok || !isNoneObject(v) {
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

	builtinImpl := &ModuleImpl{
		Info:    ModuleInfo{Name: builtinName, Doc: "it doc"},
		Globals: NewStringDictFromMap(map[string]Object{"answer": Int(42)}),
	}
	RegisterModule(builtinImpl)
	code := []byte{1, 2, 3, 4}
	RegisterFrozenModule(frozenName, code, true)

	if impl := GetModuleImpl(frozenName); impl == nil {
		t.Error("RegisterFrozenModule did not register a ModuleImpl")
	}

	entries := Inittab()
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
		if v, _ := moduleGlobal(m1, "__name__"); v != Object(String(builtinName)) {
			t.Errorf("Init module __name__ = %v, want %s", v, builtinName)
		}
		if v, _ := moduleGlobal(m1, "__doc__"); v != Object(String("it doc")) {
			t.Errorf("Init module __doc__ = %v, want it doc", v)
		}
		if v, _ := moduleGlobal(m1, "answer"); v != Object(Int(42)) {
			t.Errorf("Init module global answer = %v, want 42", v)
		}
		spec1, _ := moduleGlobal(m1, "__spec__")
		spec2, _ := moduleGlobal(m2, "__spec__")
		if spec1 == spec2 {
			t.Error("two Init calls share a ModuleSpec")
		}
		spec, ok := spec1.(*ModuleSpec)
		if !ok {
			t.Fatalf("__spec__ = %T, want *ModuleSpec", spec1)
		}
		if spec.Origin != Object(String("built-in")) {
			t.Errorf("builtin spec origin = %v, want built-in", spec.Origin)
		}
		if spec.Loader != BuiltinImporter {
			t.Errorf("builtin spec loader = %v, want BuiltinImporter", spec.Loader)
		}
	}
	if !seenBuiltin {
		t.Errorf("Inittab did not contain %q", builtinName)
	}

	frozenEntries := FrozenModules()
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
	for _, entry := range FrozenModules() {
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

	builtinsModule, err := ctx.Store().NewModule(ctx, &ModuleImpl{
		Info:    ModuleInfo{Name: "builtins"},
		Globals: NewStringDictFromMap(map[string]Object{"builtin_marker": Int(1)}),
	})
	if err != nil {
		t.Fatalf("NewModule(builtins) failed: %v", err)
	}
	if _, ok := moduleGlobal(builtinsModule, "__builtins__"); ok {
		t.Error("builtins module has __builtins__")
	}

	const name = "__phase10_newmodule_builtin__"
	impl := &ModuleImpl{
		Info:    ModuleInfo{Name: name, Doc: "new module doc"},
		Globals: NewStringDictFromMap(map[string]Object{"value": Int(7)}),
	}
	RegisterModule(impl)
	m, err := ctx.Store().NewModule(ctx, impl)
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	if m.Context != ctx {
		t.Error("Module.Context is not the creating context")
	}
	if v, _ := moduleGlobal(m, "__name__"); v != Object(String(name)) {
		t.Errorf("__name__ = %v, want %s", v, name)
	}
	if v, _ := moduleGlobal(m, "__package__"); v != Object(String("")) {
		t.Errorf("__package__ = %v, want empty string", v)
	}
	if v, _ := moduleGlobal(m, "__loader__"); v != BuiltinImporter {
		t.Errorf("__loader__ = %v, want BuiltinImporter", v)
	}
	if v, _ := moduleGlobal(m, "__doc__"); v != Object(String("new module doc")) {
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
	spec, ok := specVal.(*ModuleSpec)
	if !ok {
		t.Fatalf("__spec__ = %T, want *ModuleSpec", specVal)
	}
	if spec.Name != name || spec.Origin != Object(String("built-in")) || spec.Loader != BuiltinImporter {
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

	modImpl := &ModuleImpl{
		Info: ModuleInfo{Name: "__phase10_file__", FileDesc: "/tmp/phase10probe/modx.py"},
	}
	m, err := ctx.Store().NewModule(ctx, modImpl)
	if err != nil {
		t.Fatalf("NewModule(file) failed: %v", err)
	}
	if v, _ := moduleGlobal(m, "__file__"); v != Object(String("/tmp/phase10probe/modx.py")) {
		t.Errorf("__file__ = %v, want the origin path", v)
	}
	if v, _ := moduleGlobal(m, "__package__"); v != Object(String("")) {
		t.Errorf("__package__ = %v, want empty string", v)
	}
	if _, ok := moduleGlobal(m, "__path__"); ok {
		t.Error("non-package file module has __path__")
	}
	if _, ok := moduleGlobal(m, "__cached__"); ok {
		t.Error("file module has __cached__ without a cached path")
	}
	if v, ok := moduleGlobal(m, "__doc__"); !ok || !isNoneObject(v) {
		t.Errorf("__doc__ = %v, %v; want None", v, ok)
	}
	loaderVal, _ := moduleGlobal(m, "__loader__")
	loader, ok := loaderVal.(*SourceFileLoader)
	if !ok {
		t.Fatalf("__loader__ = %T, want *SourceFileLoader", loaderVal)
	}
	if loader.Name != "__phase10_file__" || loader.Path != "/tmp/phase10probe/modx.py" {
		t.Errorf("loader = %+v", loader)
	}
	specVal, _ := moduleGlobal(m, "__spec__")
	spec := specVal.(*ModuleSpec)
	if spec.Origin != Object(String("/tmp/phase10probe/modx.py")) {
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

	pkgImpl := &ModuleImpl{
		Info: ModuleInfo{Name: "__phase10_pkg__", FileDesc: "/tmp/phase10probe/pkg/__init__.py"},
	}
	pkg, err := ctx.Store().NewModule(ctx, pkgImpl)
	if err != nil {
		t.Fatalf("NewModule(package) failed: %v", err)
	}
	pathVal, ok := moduleGlobal(pkg, "__path__")
	if !ok {
		t.Fatal("package has no __path__")
	}
	pathList, ok := pathVal.(*List)
	if !ok || len(pathList.Items) != 1 || pathList.Items[0] != Object(String("/tmp/phase10probe/pkg")) {
		t.Errorf("package __path__ = %v, want [/tmp/phase10probe/pkg]", pathVal)
	}
	if v, _ := moduleGlobal(pkg, "__package__"); v != Object(String("__phase10_pkg__")) {
		t.Errorf("package __package__ = %v, want __phase10_pkg__", v)
	}
	if v, _ := moduleGlobal(pkg, "__file__"); v != Object(String("/tmp/phase10probe/pkg/__init__.py")) {
		t.Errorf("package __file__ = %v", v)
	}
}

// TestNewModuleFrozen checks a frozen table entry produces a frozen spec:
// FrozenImporter, origin "frozen", and __path__ only when IsPackage.
func TestNewModuleFrozen(t *testing.T) {
	const frozenName = "__phase10_newmodule_frozen__"
	RegisterFrozenModule(frozenName, []byte{9, 8, 7}, true)
	ctx := newSpecTestContext()
	m, err := ctx.Store().NewModule(ctx, GetModuleImpl(frozenName))
	if err != nil {
		t.Fatalf("NewModule(frozen) failed: %v", err)
	}
	if v, _ := moduleGlobal(m, "__loader__"); v != FrozenImporter {
		t.Errorf("__loader__ = %v, want FrozenImporter", v)
	}
	specVal, _ := moduleGlobal(m, "__spec__")
	spec := specVal.(*ModuleSpec)
	if spec.Origin != Object(String("frozen")) {
		t.Errorf("frozen spec origin = %v, want frozen", spec.Origin)
	}
	if spec.Loader != FrozenImporter {
		t.Errorf("frozen spec loader = %v, want FrozenImporter", spec.Loader)
	}
	if spec.Parent() != frozenName {
		t.Errorf("frozen package parent = %q, want %q", spec.Parent(), frozenName)
	}
	if v, _ := moduleGlobal(m, "__package__"); v != Object(String(frozenName)) {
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
	RegisterFrozenModule(frozenModule, []byte{6}, false)
	m2, err := ctx.Store().NewModule(ctx, GetModuleImpl(frozenModule))
	if err != nil {
		t.Fatalf("NewModule(frozen module) failed: %v", err)
	}
	if _, ok := moduleGlobal(m2, "__path__"); ok {
		t.Error("frozen non-package has __path__")
	}
	if v, _ := moduleGlobal(m2, "__package__"); v != Object(String("")) {
		t.Errorf("frozen non-package __package__ = %v, want empty", v)
	}
}

// TestPerContextModuleIsolation checks gpython's core promise: two contexts
// in one process get distinct Module objects with distinct state, and each
// module has its own ModuleSpec.
func TestPerContextModuleIsolation(t *testing.T) {
	const name = "__phase10_isolated__"
	impl := &ModuleImpl{
		Info:    ModuleInfo{Name: name, Doc: "isolated"},
		Globals: NewStringDictFromMap(map[string]Object{"counter": Int(0)}),
	}
	RegisterModule(impl)

	ctx1 := newSpecTestContext()
	ctx2 := newSpecTestContext()

	m1, err := ctx1.Store().NewModule(ctx1, impl)
	if err != nil {
		t.Fatalf("NewModule(ctx1) failed: %v", err)
	}
	m2, err := ctx2.Store().NewModule(ctx2, impl)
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

	m1.Globals.Set("counter", Int(1))
	m1.Globals.Set("only_in_one", True)
	if v, _ := moduleGlobal(m1, "counter"); v != Object(Int(1)) {
		t.Errorf("m1 counter = %v, want 1", v)
	}
	if v, _ := moduleGlobal(m2, "counter"); v != Object(Int(0)) {
		t.Errorf("m2 counter = %v, want 0 (state leaked across contexts)", v)
	}
	if _, ok := moduleGlobal(m2, "only_in_one"); ok {
		t.Error("m1 global leaked into m2")
	}

	specVal1, _ := moduleGlobal(m1, "__spec__")
	specVal2, _ := moduleGlobal(m2, "__spec__")
	spec1, ok1 := specVal1.(*ModuleSpec)
	spec2, ok2 := specVal2.(*ModuleSpec)
	if !ok1 || !ok2 {
		t.Fatalf("__spec__ types = %T, %T; want *ModuleSpec", specVal1, specVal2)
	}
	if spec1 == spec2 {
		t.Error("two contexts share one ModuleSpec")
	}
	if spec1.Loader != BuiltinImporter || spec2.Loader != BuiltinImporter {
		t.Error("specs do not carry BuiltinImporter")
	}

	if got, err := ctx1.Store().GetModule(name); err != nil || got != m1 {
		t.Errorf("ctx1 GetModule = %v, %v; want m1", got, err)
	}
	if got, err := ctx2.Store().GetModule(name); err != nil || got != m2 {
		t.Errorf("ctx2 GetModule = %v, %v; want m2", got, err)
	}
}
