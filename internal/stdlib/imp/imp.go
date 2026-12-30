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
	"github.com/go-python/gpython/internal/python"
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
var impModule = &python.ModuleImpl{
	Info: python.ModuleInfo{Name: "_imp", Doc: impDoc},
	Globals: python.NewStringDictFromItems(
		python.DictItem{Key: "check_hash_based_pycs", Value: python.String("default")},
		python.DictItem{Key: "pyc_magic_number_token", Value: python.Int(impPycMagicNumberToken)},
	),
	Methods: []*python.Method{
		python.MustNewMethod("extension_suffixes", impExtensionSuffixes, 0,
			"Returns the list of file suffixes used to identify extension modules."),
		python.MustNewMethod("lock_held", impLockHeld, 0,
			"Return True if the import lock is currently held, else False."),
		python.MustNewMethod("acquire_lock", impAcquireLock, 0,
			"Acquires the interpreter's import lock for the current thread."),
		python.MustNewMethod("release_lock", impReleaseLock, 0,
			"Release the interpreter's import lock."),
		python.MustNewMethod("find_frozen", impFindFrozen, 0,
			"Return info about the corresponding frozen module (if there is one) or None."),
		python.MustNewMethod("get_frozen_object", impGetFrozenObject, 0,
			"Create a code object for a frozen module."),
		python.MustNewMethod("is_frozen_package", impIsFrozenPackage, 0,
			"Returns True if the module name is of a frozen package."),
		python.MustNewMethod("create_builtin", impCreateBuiltin, 0,
			"Create an extension module."),
		python.MustNewMethod("init_frozen", impInitFrozen, 0,
			"Initializes a frozen module."),
		python.MustNewMethod("is_builtin", impIsBuiltin, 0,
			"Returns True if the module name corresponds to a built-in module."),
		python.MustNewMethod("is_frozen", impIsFrozen, 0,
			"Returns True if the module name corresponds to a frozen module."),
		python.MustNewMethod("_frozen_module_names", impFrozenModuleNames, 0,
			"Returns the list of available frozen modules."),
		python.MustNewMethod("_override_frozen_modules_for_tests", impOverrideFrozenForTests, 0,
			"(internal-only) Override PyConfig.use_frozen_modules."),
		python.MustNewMethod("_override_multi_interp_extensions_check", impOverrideMultiInterp, 0,
			"(internal-only) Override PyInterpreterConfig.check_multi_interp_extensions."),
		python.MustNewMethod("create_dynamic", impCreateDynamic, 0,
			"Create an extension module."),
		python.MustNewMethod("exec_dynamic", impExecDynamic, 0,
			"Initialize an extension module."),
		python.MustNewMethod("exec_builtin", impExecBuiltin, 0,
			"Initialize a built-in module."),
		python.MustNewMethod("_fix_co_filename", impFixCoFilename, 0,
			"Changes code.co_filename to specify the passed-in file path."),
		python.MustNewMethod("source_hash", impSourceHash, 0,
			"Return the hash of source bytes as used in hash-based pyc files."),
		python.MustNewMethod("_set_lazy_attributes", impSetLazyAttributes, 0,
			"Remove the resolved module name from sys.lazy_modules."),
	},
}

// init registers _imp. The _frozen_importlib shims are registered by
// internal/stdlib/frozenimportlib's own init.
func init() {
	python.RegisterModule(impModule)
}

// isNoneObject reports whether o is absent or Python's None. The package
// keeps its own unexported copy.
func isNoneObject(o python.Object) bool {
	return o == nil || o == python.None
}

// moduleContextOf returns the Context that owns a module object.
func moduleContextOf(self python.Object) (python.Context, error) {
	if m, ok := self.(*python.Module); ok && m != nil && m.Context != nil {
		return m.Context, nil
	}
	return nil, python.ExceptionNewf(python.SystemError, "import machine has no context")
}

// impOneArgString unpacks one string argument with CPython's TypeError text.
func impOneArgString(name string, args python.Tuple, kwargs python.StringDict, want string) (string, error) {
	var obj python.Object
	if err := python.UnpackTuple(args, kwargs, name, 1, 1, &obj); err != nil {
		return "", err
	}
	str, ok := obj.(python.String)
	if !ok {
		return "", python.ExceptionNewf(python.TypeError, "%s() argument must be str, not %s", name, obj.Type().Name)
	}
	_ = want
	return string(str), nil
}

// impExtensionSuffixes implements _imp.extension_suffixes().
//
// Deviation from CPython 3.15: gpython cannot load extension modules, so the
// list is empty instead of the platform's .so/.pyd suffix list.
func impExtensionSuffixes(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	if err := python.UnpackTuple(args, kwargs, "extension_suffixes", 0, 0); err != nil {
		return nil, err
	}
	return python.NewList(), nil
}

// impLockHeld implements _imp.lock_held().
func impLockHeld(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	if err := python.UnpackTuple(args, kwargs, "lock_held", 0, 0); err != nil {
		return nil, err
	}
	impImportLockMu.Lock()
	held := impImportLockDepth > 0
	impImportLockMu.Unlock()
	return python.NewBool(held), nil
}

// impAcquireLock implements _imp.acquire_lock(), a reentrant increment.
func impAcquireLock(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	if err := python.UnpackTuple(args, kwargs, "acquire_lock", 0, 0); err != nil {
		return nil, err
	}
	impImportLockMu.Lock()
	impImportLockDepth++
	impImportLockMu.Unlock()
	return python.None, nil
}

// impReleaseLock implements _imp.release_lock().
func impReleaseLock(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	if err := python.UnpackTuple(args, kwargs, "release_lock", 0, 0); err != nil {
		return nil, err
	}
	impImportLockMu.Lock()
	if impImportLockDepth == 0 {
		impImportLockMu.Unlock()
		return nil, python.ExceptionNewf(python.RuntimeError, "%s", "not holding the import lock")
	}
	impImportLockDepth--
	impImportLockMu.Unlock()
	return python.None, nil
}

// impIsBuiltin implements _imp.is_builtin(name).
//
// Deviation from CPython 3.15: returns 1 for every inittab module; CPython
// returns -1 for sys and builtins. Both are truthy.
func impIsBuiltin(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	name, err := impOneArgString("is_builtin", args, kwargs, "")
	if err != nil {
		return nil, err
	}
	if python.LookupInittabImpl(name) != nil {
		return python.Int(1), nil
	}
	return python.Int(0), nil
}

// impIsFrozen implements _imp.is_frozen(name).
func impIsFrozen(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	name, err := impOneArgString("is_frozen", args, kwargs, "")
	if err != nil {
		return nil, err
	}
	if _, ok := python.LookupFrozenModule(name); ok {
		return python.True, nil
	}
	return python.False, nil
}

// impFrozenModuleNames implements _imp._frozen_module_names().
func impFrozenModuleNames(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	if err := python.UnpackTuple(args, kwargs, "_frozen_module_names", 0, 0); err != nil {
		return nil, err
	}
	entries := python.FrozenModules()
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name
	}
	return python.NewListFromStrings(names), nil
}

// impOverrideFrozenForTests implements _imp._override_frozen_modules_for_tests.
//
// Deviation from CPython 3.15: the value is validated and ignored, because
// gpython's frozen table is fixed and cannot be overridden.
func impOverrideFrozenForTests(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var valueObj python.Object
	if err := python.UnpackTuple(args, kwargs, "_override_frozen_modules_for_tests", 1, 1, &valueObj); err != nil {
		return nil, err
	}
	if _, err := python.MakeGoInt(valueObj); err != nil {
		return nil, python.ExceptionNewf(python.TypeError, "'%s' object cannot be interpreted as an integer", valueObj.Type().Name)
	}
	return python.None, nil
}

// impOverrideMultiInterp implements
// _imp._override_multi_interp_extensions_check(override).
//
// Deviation from CPython 3.15: gpython has no subinterpreter extension check,
// so like CPython's main interpreter this always raises RuntimeError.
func impOverrideMultiInterp(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var valueObj python.Object
	if err := python.UnpackTuple(args, kwargs, "_override_multi_interp_extensions_check", 1, 1, &valueObj); err != nil {
		return nil, err
	}
	if _, err := python.MakeGoInt(valueObj); err != nil {
		return nil, python.ExceptionNewf(python.TypeError, "'%s' object cannot be interpreted as an integer", valueObj.Type().Name)
	}
	return nil, python.ExceptionNewf(python.RuntimeError, "%s",
		"_imp._override_multi_interp_extensions_check() cannot be used in the main interpreter")
}

// impExecBuiltin implements _imp.exec_builtin(mod).
//
// Builtin modules are initialised by create_builtin and the Go pipeline, so
// this returns 0 (CPython's "already initialized" result) for any module and
// for non-module objects, matching exec_builtin_or_dynamic.
func impExecBuiltin(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var mod python.Object
	if err := python.UnpackTuple(args, kwargs, "exec_builtin", 1, 1, &mod); err != nil {
		return nil, err
	}
	return python.Int(0), nil
}

// impSetLazyAttributes implements _imp._set_lazy_attributes(modobj, name).
//
// It delegates to importbootstrap.SetLazyAttributes, which owns the lazy
// clearing logic, matching CPython's _imp._set_lazy_attributes as a thin call
// into Python/import.c.
func impSetLazyAttributes(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var modObj, nameObj python.Object
	if err := python.UnpackTuple(args, kwargs, "_set_lazy_attributes", 2, 2, &modObj, &nameObj); err != nil {
		return nil, err
	}
	name, ok := nameObj.(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "_set_lazy_attributes() argument 2 must be str, not %s", nameObj.Type().Name)
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	if err := importbootstrap.SetLazyAttributes(ctx, modObj, string(name)); err != nil {
		return nil, err
	}
	return python.None, nil
}
