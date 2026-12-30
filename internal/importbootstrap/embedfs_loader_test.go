// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The remaining embedded mount loader tests: linecache, read errors, disk
// loader bytes, on-disk precedence and concurrent contexts.
package importbootstrap_test

import (
	"errors"
	"fmt"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"testing"
	"testing/fstest"
)

// TestEmbeddedMountLinecacheLazyEntry checks that linecache's loader-side
// lazy cache entry calls the FS loader's get_source with the module globals.
//
// The full linecache.getline path additionally imports the carried tokenize
// module, whose 3.15 source uses "lazy import" syntax gpython's parser does
// not accept yet, and calls os.stat, which the minimal Go os module does not
// implement; those pre-existing gaps are recorded as a deviation in
// 14-lib-embed.md rather than tested here.
func TestEmbeddedMountLinecacheLazyEntry(t *testing.T) {
	const mountPath = "/gp94/linecache"
	const source = "ALPHA = 1\nBETA = 2\n"
	python.RegisterEmbeddedPath(mountPath, fstest.MapFS{
		"mod.py": &fstest.MapFile{Data: []byte(source)},
	})
	libRoot, err := filepath.Abs(filepath.Join("..", "..", "Lib"))
	if err != nil {
		t.Fatalf("Abs(Lib) failed: %v", err)
	}
	ctx := embedTestContext(t, mountPath, libRoot)

	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "mod", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import mod failed: %v", err)
	}
	mod, err := ctx.GetModule("mod")
	if err != nil {
		t.Fatalf("GetModule(mod) failed: %v", err)
	}
	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "linecache", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import linecache failed: %v", err)
	}
	linecache, err := ctx.GetModule("linecache")
	if err != nil {
		t.Fatalf("GetModule(linecache) failed: %v", err)
	}
	makeEntry, err := pytypes.GetAttrString(linecache, "_make_lazycache_entry")
	if err != nil {
		t.Fatalf("linecache._make_lazycache_entry lookup failed: %v", err)
	}
	entryObj, err := pytypes.Call(makeEntry, pytypes.Tuple{
		pytypes.String(mountPath + "/mod.py"),
		mod.Globals,
	}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("_make_lazycache_entry failed: %v", err)
	}
	entry, ok := entryObj.(pytypes.Tuple)
	if !ok || len(entry) != 1 {
		t.Fatalf("_make_lazycache_entry = %v (%T), want a 1-tuple", entryObj, entryObj)
	}
	sourceObj, err := pytypes.Call(entry[0], pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("linecache lazy loader failed: %v", err)
	}
	if sourceObj != pytypes.Object(pytypes.String(source)) {
		t.Errorf("linecache lazy loader source = %v, want %q", sourceObj, source)
	}

	// linecache.updatecache also needs tokenize and os.stat. The carried
	// tokenize uses "lazy import" syntax gpython's parser does not accept yet
	// and the Go os module has no stat; stub both modules so the loader's
	// get_source path in linecache.getline can be exercised. These stubs are
	// local to this context's sys.modules.
	stubOS := `class _Path:
    @staticmethod
    def isabs(p):
        return p.startswith('/')
    @staticmethod
    def dirname(p):
        i = p.rfind('/')
        if i <= 0:
            return '/'
        return p[:i]
    @staticmethod
    def join(a, b):
        if a == '/':
            return '/' + b
        return a + '/' + b
path = _Path()
def stat(p):
    raise OSError('stub stat')
`
	if _, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: "os"}}); err != nil {
		t.Fatalf("creating os stub failed: %v", err)
	}
	osCode, err := python.Compile(stubOS, "<linecache-os-stub>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compiling os stub failed: %v", err)
	}
	osMod, err := ctx.GetModule("os")
	if err != nil {
		t.Fatalf("GetModule(os stub) failed: %v", err)
	}
	if _, err := ctx.RunCode(osCode, osMod.Globals, osMod.Globals, nil); err != nil {
		t.Fatalf("running os stub failed: %v", err)
	}
	if _, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{Info: pytypes.ModuleInfo{Name: "tokenize"}}); err != nil {
		t.Fatalf("creating tokenize stub failed: %v", err)
	}
	clearcache, err := pytypes.GetAttrString(linecache, "clearcache")
	if err != nil {
		t.Fatalf("linecache.clearcache lookup failed: %v", err)
	}
	if _, err := pytypes.Call(clearcache, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Fatalf("linecache.clearcache failed: %v", err)
	}
	getline, err := pytypes.GetAttrString(linecache, "getline")
	if err != nil {
		t.Fatalf("linecache.getline lookup failed: %v", err)
	}
	lineObj, err := pytypes.Call(getline, pytypes.Tuple{
		pytypes.String(mountPath + "/mod.py"),
		pytypes.Int(1),
		mod.Globals,
	}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("linecache.getline with module globals failed: %v", err)
	}
	if lineObj != pytypes.Object(pytypes.String("ALPHA = 1\n")) {
		t.Errorf("linecache.getline = %v, want %q", lineObj, "ALPHA = 1\n")
	}
	// Without module globals linecache cannot route the virtual path to the
	// loader: os.stat fails and a virtual path is absolute, so it returns "".
	if _, err := pytypes.Call(clearcache, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Fatalf("linecache.clearcache second call failed: %v", err)
	}
	bareObj, err := pytypes.Call(getline, pytypes.Tuple{
		pytypes.String(mountPath + "/mod.py"),
		pytypes.Int(1),
	}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("linecache.getline without module globals failed: %v", err)
	}
	if bareObj != pytypes.Object(pytypes.String("")) {
		t.Errorf("bare linecache.getline = %v, want empty string for a virtual path", bareObj)
	}
}

// failReadFS wraps an fs.FS so one file's Read fails while its Stat succeeds,
// exercising the load-time source-read failure path.
type failReadFS struct {
	fsys     fs.FS
	failName string
}

// Open returns the file, wrapping the named one so Read fails.
func (f failReadFS) Open(name string) (fs.File, error) {
	file, err := f.fsys.Open(name)
	if err != nil {
		return nil, err
	}
	if name == f.failName {
		return &failReadFile{File: file}, nil
	}
	return file, nil
}

// failReadFile keeps the real Stat but fails Read.
type failReadFile struct {
	fs.File
}

// Read always fails with a simulated I/O error.
func (f *failReadFile) Read(p []byte) (int, error) {
	return 0, errors.New("simulated read failure")
}

// TestEmbeddedMountReadErrorRemovesModule checks that a source read failure
// raises OSError and leaves no module in sys.modules.
func TestEmbeddedMountReadErrorRemovesModule(t *testing.T) {
	const mountPath = "/gp94/readfail"
	base := fstest.MapFS{
		"broken.py": &fstest.MapFile{Data: []byte("X = 1\n")},
	}
	python.RegisterEmbeddedPath(mountPath, failReadFS{fsys: base, failName: "broken.py"})
	ctx := embedTestContext(t, mountPath)

	_, err := importbootstrap.ImportModuleLevelObject(ctx, "broken", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
	if err == nil {
		t.Fatal("import broken succeeded, want a read failure")
	}
	if !pytypes.IsException(pytypes.OSError, err) {
		t.Errorf("import broken error = %v (%s), want OSError", err, embedTestExcText(t, err))
	}
	if _, err := ctx.GetModule("broken"); err == nil {
		t.Error("failed module broken is still in sys.modules")
	}
}

// TestSourceFileLoaderGetDataDisk checks get_data for an on-disk loader:
// existing file bytes, missing file, directory and bad argument type.
func TestSourceFileLoaderGetDataDisk(t *testing.T) {
	dir := t.TempDir()
	dataPath := filepath.Join(dir, "data.txt")
	if err := os.WriteFile(dataPath, []byte("disk bytes"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	loader := importbootstrap.NewSourceFileLoader("m", filepath.Join(dir, "m.py"))

	got, err := embedTestCallLoader(t, loader, "get_data", pytypes.String(dataPath))
	if err != nil {
		t.Fatalf("disk get_data(data.txt) failed: %v", err)
	}
	if bytes, ok := got.(pytypes.Bytes); !ok || string(bytes) != "disk bytes" {
		t.Errorf("disk get_data(data.txt) = %v, want 'disk bytes'", got)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data", pytypes.String(filepath.Join(dir, "missing.txt"))); !pytypes.IsException(pytypes.FileNotFoundError, err) {
		t.Errorf("disk get_data(missing) error = %v, want FileNotFoundError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data", pytypes.String(dir)); !pytypes.IsException(pytypes.IsADirectoryError, err) {
		t.Errorf("disk get_data(dir) error = %v, want IsADirectoryError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data", pytypes.Int(5)); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("disk get_data(non-str) error = %v, want TypeError", err)
	}
	if _, err := embedTestCallLoader(t, loader, "get_data"); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("disk get_data() no args error = %v, want TypeError", err)
	}
}

// TestOnDiskLibPrecedesEmbeddedMount checks that an on-disk directory earlier
// on sys.path wins for a module present in both, while a module only in the
// embedded mount still resolves from it.
func TestOnDiskLibPrecedesEmbeddedMount(t *testing.T) {
	dir := t.TempDir()
	diskSource := "ORIGIN = 'disk'\n"
	if err := os.WriteFile(filepath.Join(dir, "shadow.py"), []byte(diskSource), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	const mountPath = "/gp94/precedence"
	python.RegisterEmbeddedPath(mountPath, fstest.MapFS{
		"shadow.py":     &fstest.MapFile{Data: []byte("ORIGIN = 'embed'\n")},
		"embed_only.py": &fstest.MapFile{Data: []byte("ORIGIN = 'embed'\n")},
	})
	ctx := embedTestContext(t, dir, mountPath)

	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "shadow", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import shadow failed: %v", err)
	}
	shadow, err := ctx.GetModule("shadow")
	if err != nil {
		t.Fatalf("GetModule(shadow) failed: %v", err)
	}
	if origin := embedTestAttrString(t, shadow, "__file__"); origin != filepath.Join(dir, "shadow.py") {
		t.Errorf("shadow.__file__ = %q, want the on-disk path", origin)
	}
	if v, _ := shadow.Globals.Get("ORIGIN"); v != pytypes.Object(pytypes.String("disk")) {
		t.Errorf("shadow.ORIGIN = %v, want 'disk' (on-disk Lib wins)", v)
	}

	if _, err := importbootstrap.ImportModuleLevelObject(ctx, "embed_only", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
		t.Fatalf("import embed_only failed: %v", err)
	}
	embedOnly, err := ctx.GetModule("embed_only")
	if err != nil {
		t.Fatalf("GetModule(embed_only) failed: %v", err)
	}
	if origin := embedTestAttrString(t, embedOnly, "__file__"); origin != mountPath+"/embed_only.py" {
		t.Errorf("embed_only.__file__ = %q, want %q", origin, mountPath+"/embed_only.py")
	}
	if v, _ := embedOnly.Globals.Get("ORIGIN"); v != pytypes.Object(pytypes.String("embed")) {
		t.Errorf("embed_only.ORIGIN = %v, want 'embed'", v)
	}
}

// TestMultipleContextsImportEmbeddedConcurrently imports the same module from
// one embedded mount in several contexts at once.
func TestMultipleContextsImportEmbeddedConcurrently(t *testing.T) {
	const mountPath = "/gp94/concurrent"
	python.RegisterEmbeddedPath(mountPath, fstest.MapFS{
		"shared.py": &fstest.MapFile{Data: []byte("VALUE = 123\n")},
	})

	const workers = 4
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			ctx := python.NewContext(python.ContextOpts{SysPaths: []string{mountPath}})
			defer func() {
				if err := ctx.Close(); err != nil {
					errCh <- err
				}
			}()
			if _, err := importbootstrap.ImportModuleLevelObject(ctx, "shared", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0); err != nil {
				errCh <- err
				return
			}
			mod, err := ctx.GetModule("shared")
			if err != nil {
				errCh <- err
				return
			}
			if v, _ := mod.Globals.Get("VALUE"); v != pytypes.Object(pytypes.Int(123)) {
				errCh <- fmt.Errorf("VALUE = %v, want 123", v)
				return
			}
			if file, ok := mod.Globals.Get("__file__"); !ok || file != pytypes.Object(pytypes.String(mountPath+"/shared.py")) {
				errCh <- fmt.Errorf("__file__ = %v, want %s/shared.py", file, mountPath)
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Errorf("concurrent embedded import failed: %v", err)
	}
}
