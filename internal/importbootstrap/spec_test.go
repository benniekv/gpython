// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package importbootstrap_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
)

// specTestIsNoneObject reports whether o is absent or Python's None, a local
// copy of the unexported core predicate the tests check.
func specTestIsNoneObject(o pytypes.Object) bool {
	return o == nil || o == pytypes.None
}

// specTestContext is a minimal pytypes.Context so the per-context module tests do not
// need the stdlib package (which imports py and would be a cycle).
type specTestContext struct {
	store *pytypes.ModuleStore
	done  chan struct{}
}

func newSpecTestContext() *specTestContext {
	return &specTestContext{
		store: pytypes.NewModuleStore(),
		done:  make(chan struct{}),
	}
}

func (c *specTestContext) ResolveAndCompile(string, pytypes.CompileOpts) (pytypes.CompileOut, error) {
	return pytypes.CompileOut{}, nil
}

func (c *specTestContext) ModuleInit(impl *pytypes.ModuleImpl) (*pytypes.Module, error) {
	return importbootstrap.NewModule(c.store, c, impl)
}

func (c *specTestContext) RunCode(*pytypes.Code, pytypes.StringDict, pytypes.StringDict, pytypes.Tuple) (pytypes.Object, error) {
	return pytypes.None, nil
}

func (c *specTestContext) GetModule(name string) (*pytypes.Module, error) {
	return c.store.GetModule(name)
}

func (c *specTestContext) Store() *pytypes.ModuleStore { return c.store }

func (c *specTestContext) Close() error { return nil }

func (c *specTestContext) Done() <-chan struct{} { return c.done }

// specTestLoader is a loader that implements GetDoc for the
// _init_module_attrs __doc__ branch.
type specTestLoader struct {
	doc pytypes.Object
}

var specTestLoaderType = pytypes.NewType("SpecTestLoader", "")

func (l *specTestLoader) Type() *pytypes.Type { return specTestLoaderType }

func (l *specTestLoader) GetDoc(spec *importbootstrap.ModuleSpec) (pytypes.Object, error) {
	return l.doc, nil
}

// moduleGlobal fetches a module global and reports whether it exists.
func moduleGlobal(m *pytypes.Module, name string) (pytypes.Object, bool) {
	return m.Globals.Get(name)
}

// TestModuleSpecFieldsAndParent checks the constructor's defaults, the
// parent derivation for packages and non-packages, the repr and the type
// name.
func TestModuleSpecFieldsAndParent(t *testing.T) {
	loader := &specTestLoader{doc: pytypes.String("doc")}
	spec := importbootstrap.NewModuleSpec("a.b.c", loader, pytypes.String("/tmp/a/b/c.py"), pytypes.Int(5), nil)

	if spec.Name != "a.b.c" {
		t.Errorf("Name = %q, want a.b.c", spec.Name)
	}
	if spec.Loader != loader {
		t.Errorf("Loader = %v, want the loader passed in", spec.Loader)
	}
	if spec.Origin != pytypes.Object(pytypes.String("/tmp/a/b/c.py")) {
		t.Errorf("Origin = %v, want /tmp/a/b/c.py", spec.Origin)
	}
	if spec.LoaderState != pytypes.Object(pytypes.Int(5)) {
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

	pkg := importbootstrap.NewModuleSpec("pkg", nil, nil, nil, pytypes.True)
	if got := pkg.Parent(); got != "pkg" {
		t.Errorf("Parent of package pkg = %q, want pkg", got)
	}
	if pkg.SubmoduleSearchLocations == nil || specTestIsNoneObject(pkg.SubmoduleSearchLocations) {
		t.Fatalf("package SubmoduleSearchLocations = %v, want a list", pkg.SubmoduleSearchLocations)
	}
	locs, ok := pkg.SubmoduleSearchLocations.(*pytypes.List)
	if !ok || locs.Len() != 0 {
		t.Errorf("package SubmoduleSearchLocations = %v, want empty list", pkg.SubmoduleSearchLocations)
	}

	falsePkg := importbootstrap.NewModuleSpec("pkg", nil, nil, nil, pytypes.False)
	if !specTestIsNoneObject(falsePkg.SubmoduleSearchLocations) {
		t.Errorf("is_package=False SubmoduleSearchLocations = %v, want None", falsePkg.SubmoduleSearchLocations)
	}
	nonePkg := importbootstrap.NewModuleSpec("pkg", nil, nil, nil, pytypes.None)
	if !specTestIsNoneObject(nonePkg.SubmoduleSearchLocations) {
		t.Errorf("is_package=None SubmoduleSearchLocations = %v, want None", nonePkg.SubmoduleSearchLocations)
	}

	if importbootstrap.ModuleSpecType.Name != "ModuleSpec" {
		t.Errorf("ModuleSpecType.Name = %q, want ModuleSpec", importbootstrap.ModuleSpecType.Name)
	}
	if spec.Type() != importbootstrap.ModuleSpecType {
		t.Errorf("spec.Type() = %v, want ModuleSpecType", spec.Type())
	}
	typeName, err := pytypes.GetAttrString(spec.Type(), "__name__")
	if err != nil {
		t.Fatalf("GetAttrString(ModuleSpecType, __name__) failed: %v", err)
	}
	if typeName != pytypes.Object(pytypes.String("ModuleSpec")) {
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
			spec: importbootstrap.NewModuleSpec("sys", importbootstrap.BuiltinImporter, pytypes.String("built-in"), nil, nil),
			want: "ModuleSpec(name='sys', loader=<class '_frozen_importlib.BuiltinImporter'>, origin='built-in')",
		},
		{
			name: "bare",
			spec: importbootstrap.NewModuleSpec("x", pytypes.None, nil, nil, nil),
			want: "ModuleSpec(name='x', loader=None)",
		},
		{
			name: "package",
			spec: importbootstrap.NewModuleSpec("pkg", pytypes.None, nil, nil, pytypes.True),
			want: "ModuleSpec(name='pkg', loader=None, submodule_search_locations=[])",
		},
		{
			name: "with search locations",
			spec: func() *importbootstrap.ModuleSpec {
				s := importbootstrap.NewModuleSpec("pkg", importbootstrap.FrozenImporter, pytypes.String("frozen"), nil, pytypes.True)
				s.SubmoduleSearchLocations = pytypes.NewListFromStrings([]string{"/tmp/pkg"})
				return s
			}(),
			want: "ModuleSpec(name='pkg', loader=<class '_frozen_importlib.FrozenImporter'>, origin='frozen', submodule_search_locations=['/tmp/pkg'])",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := pytypes.ReprAsString(tc.spec)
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
	loader := &specTestLoader{doc: pytypes.None}
	spec := importbootstrap.NewModuleSpec("a.b", loader, pytypes.String("origin.py"), pytypes.Int(3), nil)

	attr := func(name string) pytypes.Object {
		t.Helper()
		obj, err := pytypes.GetAttrString(spec, name)
		if err != nil {
			t.Fatalf("GetAttrString(spec, %q) failed: %v", name, err)
		}
		return obj
	}
	if got := attr("name"); got != pytypes.Object(pytypes.String("a.b")) {
		t.Errorf("name = %v, want a.b", got)
	}
	if got := attr("loader"); got != loader {
		t.Errorf("loader = %v, want the loader", got)
	}
	if got := attr("origin"); got != pytypes.Object(pytypes.String("origin.py")) {
		t.Errorf("origin = %v, want origin.py", got)
	}
	if got := attr("submodule_search_locations"); !specTestIsNoneObject(got) {
		t.Errorf("submodule_search_locations = %v, want None", got)
	}
	if got := attr("loader_state"); got != pytypes.Object(pytypes.Int(3)) {
		t.Errorf("loader_state = %v, want 3", got)
	}
	if got := attr("cached"); !specTestIsNoneObject(got) {
		t.Errorf("cached = %v, want None", got)
	}
	if got := attr("parent"); got != pytypes.Object(pytypes.String("a")) {
		t.Errorf("parent = %v, want a", got)
	}
	if got := attr("_set_fileattr"); got != pytypes.False {
		t.Errorf("_set_fileattr = %v, want False", got)
	}
	if got := attr("_initializing"); got != pytypes.False {
		t.Errorf("_initializing = %v, want False", got)
	}
	if got := attr("has_location"); got != pytypes.False {
		t.Errorf("has_location = %v, want False", got)
	}
	subs, ok := attr("_uninitialized_submodules").(*pytypes.List)
	if !ok || subs.Len() != 0 {
		t.Errorf("_uninitialized_submodules = %v, want empty list", attr("_uninitialized_submodules"))
	}

	set := func(name string, value pytypes.Object) {
		t.Helper()
		if _, err := pytypes.SetAttrString(spec, name, value); err != nil {
			t.Fatalf("SetAttrString(spec, %q, %v) failed: %v", name, value, err)
		}
	}
	set("name", pytypes.String("a.b.c"))
	if spec.Name != "a.b.c" {
		t.Errorf("after name set, Name = %q", spec.Name)
	}
	set("origin", pytypes.None)
	if !specTestIsNoneObject(spec.Origin) {
		t.Errorf("after origin set, Origin = %v, want None", spec.Origin)
	}
	set("submodule_search_locations", pytypes.NewListFromStrings([]string{"/p"}))
	if spec.SubmoduleSearchLocations == nil || specTestIsNoneObject(spec.SubmoduleSearchLocations) {
		t.Errorf("submodule_search_locations not set")
	}
	if got := spec.Parent(); got != "a.b.c" {
		t.Errorf("package parent = %q, want a.b.c", got)
	}
	set("cached", pytypes.String("c.pyc"))
	if spec.Cached != pytypes.Object(pytypes.String("c.pyc")) {
		t.Errorf("Cached = %v, want c.pyc", spec.Cached)
	}
	set("_set_fileattr", pytypes.True)
	if !spec.SetFileattr {
		t.Error("SetFileattr = false after setting _set_fileattr True")
	}
	if got := attr("has_location"); got != pytypes.True {
		t.Errorf("has_location after _set_fileattr=True = %v, want True", got)
	}
	set("has_location", pytypes.False)
	if spec.SetFileattr {
		t.Error("SetFileattr = true after setting has_location False")
	}
	set("_initializing", pytypes.True)
	if !spec.Initializing {
		t.Error("Initializing = false after setting _initializing True")
	}
	subs2 := pytypes.NewListFromStrings([]string{"child"})
	set("_uninitialized_submodules", subs2)
	if spec.UninitializedSubmodules != subs2 {
		t.Error("_uninitialized_submodules did not store the list")
	}

	if _, err := pytypes.SetAttrString(spec, "name", pytypes.Int(1)); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("setting a non-string name gave %v, want TypeError", err)
	}
	if _, err := pytypes.SetAttrString(spec, "parent", pytypes.String("x")); !pytypes.IsException(pytypes.AttributeError, err) {
		t.Errorf("setting parent gave %v, want AttributeError", err)
	}
	if _, err := pytypes.SetAttrString(spec, "unknown", pytypes.Int(1)); !pytypes.IsException(pytypes.AttributeError, err) {
		t.Errorf("setting unknown attribute gave %v, want AttributeError", err)
	}
	if _, err := pytypes.GetAttrString(spec, "unknown"); !pytypes.IsException(pytypes.AttributeError, err) {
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

	loaderTypeName := func(o pytypes.Object) string {
		t.Helper()
		res, err := pytypes.GetAttrString(o.Type(), "__name__")
		if err != nil {
			t.Fatalf("GetAttrString(loader type, __name__) failed: %v", err)
		}
		str, ok := res.(pytypes.String)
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
	got, err := pytypes.ReprAsString(importbootstrap.BuiltinImporter)
	if err != nil {
		t.Fatalf("ReprAsString(BuiltinImporter) failed: %v", err)
	}
	if got != "<class '_frozen_importlib.BuiltinImporter'>" {
		t.Errorf("repr(BuiltinImporter) = %q", got)
	}
	got, err = pytypes.ReprAsString(importbootstrap.FrozenImporter)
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
	got, err = pytypes.ReprAsString(src)
	if err != nil {
		t.Fatalf("ReprAsString(SourceFileLoader) failed: %v", err)
	}
	if !strings.HasPrefix(got, "<_frozen_importlib_external.SourceFileLoader object at 0x") {
		t.Errorf("repr(SourceFileLoader) = %q, want CPython's object repr shape", got)
	}
	if doc, err := src.GetDoc(nil); err != nil || !specTestIsNoneObject(doc) {
		t.Errorf("SourceFileLoader.GetDoc = %v, %v; want None, nil", doc, err)
	}
	nameObj, err := pytypes.GetAttrString(src, "name")
	if err != nil || nameObj != pytypes.Object(pytypes.String("modx")) {
		t.Errorf("loader.name = %v, %v; want modx", nameObj, err)
	}
	pathObj, err := pytypes.GetAttrString(src, "path")
	if err != nil || pathObj != pytypes.Object(pytypes.String("/tmp/modx.py")) {
		t.Errorf("loader.path = %v, %v; want /tmp/modx.py", pathObj, err)
	}
	if _, err := pytypes.GetAttrString(src, "missing"); !pytypes.IsException(pytypes.AttributeError, err) {
		t.Errorf("loader.missing gave %v, want AttributeError", err)
	}
}

// TestLoaderGetDoc checks the GetDoc(spec) doc lookup for every loader: a
// test loader supplies its own doc, a builtin module's doc comes from its
// pytypes.ModuleImpl, and a frozen module supplies pytypes.None.
func TestLoaderGetDoc(t *testing.T) {
	custom := &specTestLoader{doc: pytypes.String("custom doc")}
	spec := importbootstrap.NewModuleSpec("custom", custom, nil, nil, nil)
	doc, err := importbootstrap.LoaderGetDoc(custom, spec)
	if err != nil || doc != pytypes.Object(pytypes.String("custom doc")) {
		t.Errorf("LoaderGetDoc(custom) = %v, %v; want custom doc", doc, err)
	}

	const builtinName = "__phase10_getdoc_builtin__"
	impl := &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: builtinName, Doc: "builtin doc"}}
	pytypes.RegisterModule(impl)
	bspec := importbootstrap.NewModuleSpec(builtinName, importbootstrap.BuiltinImporter, pytypes.String("built-in"), nil, nil)
	doc, err = importbootstrap.LoaderGetDoc(importbootstrap.BuiltinImporter, bspec)
	if err != nil || doc != pytypes.Object(pytypes.String("builtin doc")) {
		t.Errorf("LoaderGetDoc(BuiltinImporter) = %v, %v; want builtin doc", doc, err)
	}

	const emptyName = "__phase10_getdoc_empty__"
	pytypes.RegisterModule(&pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: emptyName}})
	espec := importbootstrap.NewModuleSpec(emptyName, importbootstrap.BuiltinImporter, pytypes.String("built-in"), nil, nil)
	doc, err = importbootstrap.LoaderGetDoc(importbootstrap.BuiltinImporter, espec)
	if err != nil || !specTestIsNoneObject(doc) {
		t.Errorf("LoaderGetDoc(BuiltinImporter, no doc) = %v, %v; want None", doc, err)
	}

	fspec := importbootstrap.NewModuleSpec("frozen_x", importbootstrap.FrozenImporter, pytypes.String("frozen"), nil, nil)
	doc, err = importbootstrap.LoaderGetDoc(importbootstrap.FrozenImporter, fspec)
	if err != nil || !specTestIsNoneObject(doc) {
		t.Errorf("LoaderGetDoc(FrozenImporter) = %v, %v; want None", doc, err)
	}
	doc, err = importbootstrap.LoaderGetDoc(pytypes.None, spec)
	if err != nil || !specTestIsNoneObject(doc) {
		t.Errorf("LoaderGetDoc(None) = %v, %v; want None", doc, err)
	}
}
