// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _frozen_importlib_external shim helpers: bytecode path helpers, source
// decoding, PathFinder resolution and the placeholder loader/finder classes.
package frozenimportlib

import (
	"encoding/binary"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
)

// shimPackUint32 implements _frozen_importlib_external._pack_uint32.
func shimPackUint32(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var xObj python.Object
	if err := python.UnpackTuple(args, kwargs, "_pack_uint32", 1, 1, &xObj); err != nil {
		return nil, err
	}
	x, err := python.MakeGoInt64(xObj)
	if err != nil {
		return nil, python.ExceptionNewf(python.TypeError, "'%s' object cannot be interpreted as an integer", xObj.Type().Name)
	}
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], uint32(x&0xffffffff))
	return python.Bytes(b[:]), nil
}

// shimUnpackUint32 implements _frozen_importlib_external._unpack_uint32.
func shimUnpackUint32(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var dataObj python.Object
	if err := python.UnpackTuple(args, kwargs, "_unpack_uint32", 1, 1, &dataObj); err != nil {
		return nil, err
	}
	data, ok := dataObj.(python.Bytes)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "a bytes-like object is required, not '%s'", dataObj.Type().Name)
	}
	if len(data) != 4 {
		return nil, python.ExceptionNewf(python.ValueError, "data must be exactly 4 bytes long")
	}
	return python.Int(binary.LittleEndian.Uint32([]byte(data))), nil
}

// shimCacheFromSource implements
// _frozen_importlib_external.cache_from_source(path, *, optimization=python.None).
func shimCacheFromSource(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var pathObj python.Object
	var optObj python.Object = python.None
	if err := python.ParseTupleAndKeywords(args, kwargs, "U|$O:cache_from_source",
		[]string{"path", "optimization"}, &pathObj, &optObj); err != nil {
		return nil, err
	}
	p := string(pathObj.(python.String))
	if !strings.HasSuffix(p, ".py") {
		return nil, python.ExceptionNewf(python.ValueError, "%s is not a source file path", p)
	}
	tag := "cpython-315"
	if !isNoneObject(optObj) {
		opt, ok := optObj.(python.String)
		if !ok {
			return nil, python.ExceptionNewf(python.TypeError, "optimization must be a str or None, not %s", optObj.Type().Name)
		}
		if string(opt) == "" {
			return nil, python.ExceptionNewf(python.ValueError, "optimization must be None or a non-empty string")
		}
		for _, r := range string(opt) {
			if !((r >= '0' && r <= '9') || (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || r == '_') {
				return nil, python.ExceptionNewf(python.ValueError, "%s is not alphanumeric", string(opt))
			}
		}
		tag += ".opt-" + string(opt)
	}
	dir, base := filepath.Split(p)
	stem := strings.TrimSuffix(base, ".py")
	cacheDir := filepath.Join(dir, "__pycache__")
	return python.String(filepath.Join(cacheDir, stem+"."+tag+".pyc")), nil
}

// shimSourceFromCache implements _frozen_importlib_external.source_from_cache.
func shimSourceFromCache(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var pathObj python.Object
	if err := python.UnpackTuple(args, kwargs, "source_from_cache", 1, 1, &pathObj); err != nil {
		return nil, err
	}
	p := string(pathObj.(python.String))
	dir, base := filepath.Split(p)
	if filepath.Base(strings.TrimSuffix(dir, string(filepath.Separator))) != "__pycache__" || !strings.HasSuffix(base, ".pyc") {
		return nil, python.ExceptionNewf(python.ValueError, "%s doesn't match %s", p, "__pycache__/*.pyc")
	}
	dot := strings.Index(base, ".")
	if dot < 0 {
		return nil, python.ExceptionNewf(python.ValueError, "%s doesn't match %s", p, "__pycache__/*.pyc")
	}
	stem := base[:dot]
	return python.String(filepath.Join(filepath.Dir(strings.TrimSuffix(dir, string(filepath.Separator))), stem+".py")), nil
}

// shimDecodeSource implements
// _frozen_importlib_external.decode_source(source_bytes).
//
// Deviation from CPython 3.15: gpython has no tokenize module, so only UTF-8
// (with an optional UTF-8 BOM) is decoded; coding cookies are not honoured.
func shimDecodeSource(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var dataObj python.Object
	if err := python.UnpackTuple(args, kwargs, "decode_source", 1, 1, &dataObj); err != nil {
		return nil, err
	}
	data, ok := dataObj.(python.Bytes)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "a bytes-like object is required, not '%s'", dataObj.Type().Name)
	}
	b := []byte(data)
	if len(b) >= 3 && b[0] == 0xef && b[1] == 0xbb && b[2] == 0xbf {
		b = b[3:]
	}
	if !utf8.Valid(b) {
		return nil, python.ExceptionNewf(python.UnicodeDecodeError, "'utf-8' codec can't decode bytes")
	}
	return python.String(b), nil
}

// shimGetCached implements _frozen_importlib_external._get_cached(path).
func shimGetCached(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var pathObj python.Object
	if err := python.UnpackTuple(args, kwargs, "_get_cached", 1, 1, &pathObj); err != nil {
		return nil, err
	}
	p := string(pathObj.(python.String))
	if strings.HasSuffix(p, ".py") {
		return shimCacheFromSource(self, python.Tuple{python.String(p)}, python.StringDict{})
	}
	return python.None, nil
}

// shimSetBootstrapModule implements
// _frozen_importlib_external._set_bootstrap_module(bootstrap).
func shimSetBootstrapModule(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var bootstrap python.Object
	if err := python.UnpackTuple(args, kwargs, "_set_bootstrap_module", 1, 1, &bootstrap); err != nil {
		return nil, err
	}
	if m, ok := self.(*python.Module); ok {
		m.Globals.Set("_bootstrap", bootstrap)
	}
	return python.None, nil
}

// shimExternalInstall implements _frozen_importlib_external._install.
//
// Deviation from CPython 3.15: the Go import pipeline already installed
// sys.meta_path, sys.path_hooks and sys.path_importer_cache when the sys
// module was created, so this is a no-op kept for API compatibility.
func shimExternalInstall(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var bootstrap python.Object
	if err := python.UnpackTuple(args, kwargs, "_install", 1, 1, &bootstrap); err != nil {
		return nil, err
	}
	return python.None, nil
}

// shimGetSupportedFileLoaders implements
// _frozen_importlib_external._get_supported_file_loaders.
func shimGetSupportedFileLoaders(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	if err := python.UnpackTuple(args, kwargs, "_get_supported_file_loaders", 0, 0); err != nil {
		return nil, err
	}
	src := python.Tuple{importbootstrap.SourceFileLoaderType, python.NewListFromStrings([]string{".py"})}
	sourceless := python.Tuple{importbootstrap.SourcelessFileLoaderType, python.NewListFromStrings([]string{".pyc"})}
	return python.NewListFromItems([]python.Object{python.Tuple{src, sourceless}}), nil
}

// shimExternalGetattr is the module-level __getattr__ of
// _frozen_importlib_external. It resolves PathFinder to this context's
// sys.meta_path PathFinder class so machinery.PathFinder is the same object
// as sys.meta_path[2], and raises python.AttributeError for anything else.
func shimExternalGetattr(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var nameObj python.Object
	if err := python.UnpackTuple(args, kwargs, "__getattr__", 1, 1, &nameObj); err != nil {
		return nil, err
	}
	name, ok := nameObj.(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "attribute name must be string, not %s", nameObj.Type().Name)
	}
	if string(name) == "PathFinder" {
		ctx, err := shimImportlibContext(self)
		if err != nil {
			return nil, err
		}
		if finder, ok := pathFinderFromSys(ctx); ok {
			return finder, nil
		}
	}
	modName := "_frozen_importlib_external"
	if m, ok := self.(*python.Module); ok {
		if v, ok := m.Globals.Get("__name__"); ok {
			if s, ok := v.(python.String); ok {
				modName = string(s)
			}
		}
	}
	return nil, python.ExceptionNewf(python.AttributeError, "module '%s' has no attribute '%s'", modName, string(name))
}

// pathFinderFromSys returns the PathFinder class object in sys.meta_path.
func pathFinderFromSys(ctx python.Context) (python.Object, bool) {
	sysMod := sysModuleOf(ctx)
	if sysMod == nil {
		return nil, false
	}
	metaObj, ok := sysMod.Globals.Get("meta_path")
	if !ok {
		return nil, false
	}
	list, ok := metaObj.(*python.List)
	if !ok {
		return nil, false
	}
	for _, finder := range list.Items {
		if t, ok := finder.(*python.Type); ok && t.Name == "PathFinder" {
			return finder, true
		}
	}
	return nil, false
}

// shimPlaceholderType makes a class object for a CPython external loader
// class gpython does not implement. The class is subclassable so importlib.abc
// can name it in a base list, but instantiating/using it is not supported.
func shimPlaceholderType(name, moduleName string) *python.Type {
	t := newImporterClass(name, "<class '"+moduleName+"."+name+"'>")
	t.Flags |= python.TPFLAGS_BASETYPE
	return t
}

// Placeholder class objects exposed by _frozen_importlib_external.
var (
	WindowsRegistryFinderType = shimPlaceholderType("WindowsRegistryFinder", "_frozen_importlib_external")
	ExtensionFileLoaderType   = shimPlaceholderType("ExtensionFileLoader", "_frozen_importlib_external")
	AppleFrameworkLoaderType  = shimPlaceholderType("AppleFrameworkLoader", "_frozen_importlib_external")
	NamespaceLoaderType       = shimPlaceholderType("NamespaceLoader", "_frozen_importlib_external")
	NamespacePathType         = shimPlaceholderType("NamespacePath", "_frozen_importlib_external")
	FileLoaderType            = shimPlaceholderType("FileLoader", "_frozen_importlib_external")
	SourceLoaderType          = shimPlaceholderType("SourceLoader", "_frozen_importlib_external")
	// LoaderBasicsType is CPython's _bootstrap_external._LoaderBasics, the
	// base class whose exec_module importlib.abc.InspectLoader copies into its
	// own class dictionary. It is a Go class object with the three methods
	// abc.py and a loader subclass can call; the rest of its Go behaviour is
	// documented on each method.
	LoaderBasicsType = shimPlaceholderType("_LoaderBasics", "_frozen_importlib_external")
)
