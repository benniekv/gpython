// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package imp implements the _imp builtin module: the low-level seam between
// the import system and the interpreter.
//
// CPython 3.15 implements _imp in Python/import.c and its pure-Python
// importlib calls it. gpython keeps its import orchestration in Go
// (internal/importbootstrap) and adds _imp so CPython's 3.15 importlib source
// and user code that imports _imp find the same surface.
//
// Recorded deviations from CPython 3.15 (measured against python3.15 3.15.3):
//   - extension_suffixes() returns an empty list: gpython cannot load C
//     extension modules. CPython lists the platform's extension suffixes.
//   - create_dynamic/exec_dynamic are documented stubs: extension modules
//     cannot be loaded. create_dynamic validates its spec and raises
//     ImportError; exec_dynamic accepts one argument and returns 0.
//   - is_builtin returns 1 for every inittab module and 0 otherwise.
//     CPython 3.15 returns -1 for sys and builtins, 1 for the other builtins.
//   - find_frozen(withdata=True) returns a bytes object where CPython returns
//     a memoryview (gpython has no memoryview type).
//   - _override_multi_interp_extensions_check always raises CPython's main
//     interpreter RuntimeError: gpython has no subinterpreter extension
//     checks. _override_frozen_modules_for_tests records the value but has no
//     effect because the frozen table is fixed at build time.
//   - get_frozen_object unmarshals through the Context's PrepareModuleImpl
//     (internal/stdlib/marshal) rather than CPython's marshal reader.
package imp

import (
	"sync"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
)

const (
	// impDoc matches CPython 3.15's _imp.__doc__.
	impDoc = "(Extremely) low-level import machinery bits as used by importlib."

	// impPycMagicNumberToken is CPython 3.15's PYC_MAGIC_NUMBER_TOKEN
	// (0xa0d0e52). gpython has its own bytecode format, but exposes the
	// CPython constant so 3.15 importlib source computes CPython's
	// MAGIC_NUMBER shape.
	impPycMagicNumberToken = 168627794
)

// impImportLock models the interpreter's recursive import lock.
//
// gpython contexts are single-threaded, but the counter is protected so that
// independent contexts in one process cannot race on lock_held(). A depth
// above zero means the lock is held by the current logical thread.
var (
	impImportLockMu    sync.Mutex
	impImportLockDepth int
)

// impModule is the _imp ModuleImpl registered at package init.
var impModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_imp", Doc: impDoc},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "check_hash_based_pycs", Value: pytypes.String("default")},
		pytypes.DictItem{Key: "pyc_magic_number_token", Value: pytypes.Int(impPycMagicNumberToken)},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("extension_suffixes", impExtensionSuffixes, 0,
			"Returns the list of file suffixes used to identify extension modules."),
		pytypes.MustNewMethod("lock_held", impLockHeld, 0,
			"Return True if the import lock is currently held, else False."),
		pytypes.MustNewMethod("acquire_lock", impAcquireLock, 0,
			"Acquires the interpreter's import lock for the current thread."),
		pytypes.MustNewMethod("release_lock", impReleaseLock, 0,
			"Release the interpreter's import lock."),
		pytypes.MustNewMethod("find_frozen", impFindFrozen, 0,
			"Return info about the corresponding frozen module (if there is one) or None."),
		pytypes.MustNewMethod("get_frozen_object", impGetFrozenObject, 0,
			"Create a code object for a frozen module."),
		pytypes.MustNewMethod("is_frozen_package", impIsFrozenPackage, 0,
			"Returns True if the module name is of a frozen package."),
		pytypes.MustNewMethod("create_builtin", impCreateBuiltin, 0,
			"Create an extension module."),
		pytypes.MustNewMethod("init_frozen", impInitFrozen, 0,
			"Initializes a frozen module."),
		pytypes.MustNewMethod("is_builtin", impIsBuiltin, 0,
			"Returns True if the module name corresponds to a built-in module."),
		pytypes.MustNewMethod("is_frozen", impIsFrozen, 0,
			"Returns True if the module name corresponds to a frozen module."),
		pytypes.MustNewMethod("_frozen_module_names", impFrozenModuleNames, 0,
			"Returns the list of available frozen modules."),
		pytypes.MustNewMethod("_override_frozen_modules_for_tests", impOverrideFrozenForTests, 0,
			"(internal-only) Override PyConfig.use_frozen_modules."),
		pytypes.MustNewMethod("_override_multi_interp_extensions_check", impOverrideMultiInterp, 0,
			"(internal-only) Override PyInterpreterConfig.check_multi_interp_extensions."),
		pytypes.MustNewMethod("create_dynamic", impCreateDynamic, 0,
			"Create an extension module."),
		pytypes.MustNewMethod("exec_dynamic", impExecDynamic, 0,
			"Initialize an extension module."),
		pytypes.MustNewMethod("exec_builtin", impExecBuiltin, 0,
			"Initialize a built-in module."),
		pytypes.MustNewMethod("_fix_co_filename", impFixCoFilename, 0,
			"Changes code.co_filename to specify the passed-in file path."),
		pytypes.MustNewMethod("source_hash", impSourceHash, 0,
			"Return the hash of source bytes as used in hash-based pyc files."),
		pytypes.MustNewMethod("_set_lazy_attributes", impSetLazyAttributes, 0,
			"Remove the resolved module name from sys.lazy_modules."),
	},
}

// init registers _imp. The _frozen_importlib shims are registered by
// internal/stdlib/frozenimportlib's own init.
func init() {
	pytypes.RegisterModule(impModule)
}

// isNoneObject reports whether o is absent or Python's None. The package
// keeps its own unexported copy.
func isNoneObject(o pytypes.Object) bool {
	return o == nil || o == pytypes.None
}

// moduleContextOf returns the Context that owns a module object.
func moduleContextOf(self pytypes.Object) (pytypes.Context, error) {
	if m, ok := self.(*pytypes.Module); ok && m != nil && m.Context != nil {
		return m.Context, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.SystemError, "import machine has no context")
}

// impOneArgString unpacks one string argument with CPython's TypeError text.
func impOneArgString(name string, args pytypes.Tuple, kwargs pytypes.StringDict, want string) (string, error) {
	var obj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, name, 1, 1, &obj); err != nil {
		return "", err
	}
	str, ok := obj.(pytypes.String)
	if !ok {
		return "", pytypes.ExceptionNewf(pytypes.TypeError, "%s() argument must be str, not %s", name, obj.Type().Name)
	}
	_ = want
	return string(str), nil
}

// impExtensionSuffixes implements _imp.extension_suffixes().
//
// Deviation from CPython 3.15: gpython cannot load extension modules, so the
// list is empty instead of the platform's .so/.pyd suffix list.
func impExtensionSuffixes(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "extension_suffixes", 0, 0); err != nil {
		return nil, err
	}
	return pytypes.NewList(), nil
}

// impLockHeld implements _imp.lock_held().
func impLockHeld(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "lock_held", 0, 0); err != nil {
		return nil, err
	}
	impImportLockMu.Lock()
	held := impImportLockDepth > 0
	impImportLockMu.Unlock()
	return pytypes.NewBool(held), nil
}

// impAcquireLock implements _imp.acquire_lock(), a reentrant increment.
func impAcquireLock(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "acquire_lock", 0, 0); err != nil {
		return nil, err
	}
	impImportLockMu.Lock()
	impImportLockDepth++
	impImportLockMu.Unlock()
	return pytypes.None, nil
}

// impReleaseLock implements _imp.release_lock().
func impReleaseLock(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "release_lock", 0, 0); err != nil {
		return nil, err
	}
	impImportLockMu.Lock()
	if impImportLockDepth == 0 {
		impImportLockMu.Unlock()
		return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, "%s", "not holding the import lock")
	}
	impImportLockDepth--
	impImportLockMu.Unlock()
	return pytypes.None, nil
}

// impIsBuiltin implements _imp.is_builtin(name).
//
// Deviation from CPython 3.15: returns 1 for every inittab module; CPython
// returns -1 for sys and builtins. Both are truthy.
func impIsBuiltin(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	name, err := impOneArgString("is_builtin", args, kwargs, "")
	if err != nil {
		return nil, err
	}
	if pytypes.LookupInittabImpl(name) != nil {
		return pytypes.Int(1), nil
	}
	return pytypes.Int(0), nil
}

// impIsFrozen implements _imp.is_frozen(name).
func impIsFrozen(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	name, err := impOneArgString("is_frozen", args, kwargs, "")
	if err != nil {
		return nil, err
	}
	if _, ok := pytypes.LookupFrozenModule(name); ok {
		return pytypes.True, nil
	}
	return pytypes.False, nil
}

// impFrozenModuleNames implements _imp._frozen_module_names().
func impFrozenModuleNames(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "_frozen_module_names", 0, 0); err != nil {
		return nil, err
	}
	entries := pytypes.FrozenModules()
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name
	}
	return pytypes.NewListFromStrings(names), nil
}

// impOverrideFrozenForTests implements _imp._override_frozen_modules_for_tests.
//
// Deviation from CPython 3.15: the value is validated and ignored, because
// gpython's frozen table is fixed and cannot be overridden.
func impOverrideFrozenForTests(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var valueObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_override_frozen_modules_for_tests", 1, 1, &valueObj); err != nil {
		return nil, err
	}
	if _, err := pytypes.MakeGoInt(valueObj); err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", valueObj.Type().Name)
	}
	return pytypes.None, nil
}

// impOverrideMultiInterp implements
// _imp._override_multi_interp_extensions_check(override).
//
// Deviation from CPython 3.15: gpython has no subinterpreter extension check,
// so like CPython's main interpreter this always raises RuntimeError.
func impOverrideMultiInterp(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var valueObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_override_multi_interp_extensions_check", 1, 1, &valueObj); err != nil {
		return nil, err
	}
	if _, err := pytypes.MakeGoInt(valueObj); err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", valueObj.Type().Name)
	}
	return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, "%s",
		"_imp._override_multi_interp_extensions_check() cannot be used in the main interpreter")
}

// impExecBuiltin implements _imp.exec_builtin(mod).
//
// Builtin modules are initialised by create_builtin and the Go pipeline, so
// this returns 0 (CPython's "already initialized" result) for any module and
// for non-module objects, matching exec_builtin_or_dynamic.
func impExecBuiltin(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var mod pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "exec_builtin", 1, 1, &mod); err != nil {
		return nil, err
	}
	return pytypes.Int(0), nil
}

// impSetLazyAttributes implements _imp._set_lazy_attributes(modobj, name).
//
// It delegates to importbootstrap.SetLazyAttributes, which owns the lazy
// clearing logic, matching CPython's _imp._set_lazy_attributes as a thin call
// into Python/import.c.
func impSetLazyAttributes(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var modObj, nameObj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "_set_lazy_attributes", 2, 2, &modObj, &nameObj); err != nil {
		return nil, err
	}
	name, ok := nameObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_set_lazy_attributes() argument 2 must be str, not %s", nameObj.Type().Name)
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	if err := importbootstrap.SetLazyAttributes(ctx, modObj, string(name)); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}
