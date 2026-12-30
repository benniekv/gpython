// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _imp builtin module: the low-level seam between the import system and
// the interpreter.
//
// CPython 3.15 implements _imp in Python/import.c and its pure-Python
// importlib calls it. gpython keeps its import orchestration in Go (internal/python/import.go)
// and adds _imp so CPython's 3.15 importlib source and user code that imports
// _imp find the same surface.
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
package python

import (
	"encoding/binary"
	"math/bits"
	"sync"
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
var impModule = &ModuleImpl{
	Info: ModuleInfo{Name: "_imp", Doc: impDoc},
	Globals: NewStringDictFromItems(
		DictItem{Key: "check_hash_based_pycs", Value: String("default")},
		DictItem{Key: "pyc_magic_number_token", Value: Int(impPycMagicNumberToken)},
	),
	Methods: []*Method{
		MustNewMethod("extension_suffixes", impExtensionSuffixes, 0,
			"Returns the list of file suffixes used to identify extension modules."),
		MustNewMethod("lock_held", impLockHeld, 0,
			"Return True if the import lock is currently held, else False."),
		MustNewMethod("acquire_lock", impAcquireLock, 0,
			"Acquires the interpreter's import lock for the current thread."),
		MustNewMethod("release_lock", impReleaseLock, 0,
			"Release the interpreter's import lock."),
		MustNewMethod("find_frozen", impFindFrozen, 0,
			"Return info about the corresponding frozen module (if there is one) or None."),
		MustNewMethod("get_frozen_object", impGetFrozenObject, 0,
			"Create a code object for a frozen module."),
		MustNewMethod("is_frozen_package", impIsFrozenPackage, 0,
			"Returns True if the module name is of a frozen package."),
		MustNewMethod("create_builtin", impCreateBuiltin, 0,
			"Create an extension module."),
		MustNewMethod("init_frozen", impInitFrozen, 0,
			"Initializes a frozen module."),
		MustNewMethod("is_builtin", impIsBuiltin, 0,
			"Returns True if the module name corresponds to a built-in module."),
		MustNewMethod("is_frozen", impIsFrozen, 0,
			"Returns True if the module name corresponds to a frozen module."),
		MustNewMethod("_frozen_module_names", impFrozenModuleNames, 0,
			"Returns the list of available frozen modules."),
		MustNewMethod("_override_frozen_modules_for_tests", impOverrideFrozenForTests, 0,
			"(internal-only) Override PyConfig.use_frozen_modules."),
		MustNewMethod("_override_multi_interp_extensions_check", impOverrideMultiInterp, 0,
			"(internal-only) Override PyInterpreterConfig.check_multi_interp_extensions."),
		MustNewMethod("create_dynamic", impCreateDynamic, 0,
			"Create an extension module."),
		MustNewMethod("exec_dynamic", impExecDynamic, 0,
			"Initialize an extension module."),
		MustNewMethod("exec_builtin", impExecBuiltin, 0,
			"Initialize a built-in module."),
		MustNewMethod("_fix_co_filename", impFixCoFilename, 0,
			"Changes code.co_filename to specify the passed-in file path."),
		MustNewMethod("source_hash", impSourceHash, 0,
			"Return the hash of source bytes as used in hash-based pyc files."),
		MustNewMethod("_set_lazy_attributes", impSetLazyAttributes, 0,
			"Remove the resolved module name from sys.lazy_modules."),
	},
}

// init registers _imp and the importlib support shims.
func init() {
	RegisterModule(impModule)
	registerImportlibShims()
}

// impOneArgString unpacks one string argument with CPython's TypeError text.
func impOneArgString(name string, args Tuple, kwargs StringDict, want string) (string, error) {
	var obj Object
	if err := UnpackTuple(args, kwargs, name, 1, 1, &obj); err != nil {
		return "", err
	}
	str, ok := obj.(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "%s() argument must be str, not %s", name, obj.Type().Name)
	}
	_ = want
	return string(str), nil
}

// impExtensionSuffixes implements _imp.extension_suffixes().
//
// Deviation from CPython 3.15: gpython cannot load extension modules, so the
// list is empty instead of the platform's .so/.pyd suffix list.
func impExtensionSuffixes(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := UnpackTuple(args, kwargs, "extension_suffixes", 0, 0); err != nil {
		return nil, err
	}
	return NewList(), nil
}

// impLockHeld implements _imp.lock_held().
func impLockHeld(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := UnpackTuple(args, kwargs, "lock_held", 0, 0); err != nil {
		return nil, err
	}
	impImportLockMu.Lock()
	held := impImportLockDepth > 0
	impImportLockMu.Unlock()
	return NewBool(held), nil
}

// impAcquireLock implements _imp.acquire_lock(), a reentrant increment.
func impAcquireLock(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := UnpackTuple(args, kwargs, "acquire_lock", 0, 0); err != nil {
		return nil, err
	}
	impImportLockMu.Lock()
	impImportLockDepth++
	impImportLockMu.Unlock()
	return None, nil
}

// impReleaseLock implements _imp.release_lock().
func impReleaseLock(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := UnpackTuple(args, kwargs, "release_lock", 0, 0); err != nil {
		return nil, err
	}
	impImportLockMu.Lock()
	if impImportLockDepth == 0 {
		impImportLockMu.Unlock()
		return nil, ExceptionNewf(RuntimeError, "%s", "not holding the import lock")
	}
	impImportLockDepth--
	impImportLockMu.Unlock()
	return None, nil
}

// impFindFrozen implements _imp.find_frozen(name, *, withdata=False).
func impFindFrozen(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var nameObj Object
	var withdataObj Object = False
	if err := ParseTupleAndKeywords(args, kwargs, "U|$p:find_frozen",
		[]string{"name", "withdata"}, &nameObj, &withdataObj); err != nil {
		return nil, err
	}
	name := string(nameObj.(String))
	entry, ok := lookupFrozenModule(name)
	if !ok {
		return None, nil
	}
	data := Object(None)
	if b, _ := withdataObj.(Bool); bool(b) {
		data = Bytes(append([]byte(nil), entry.Code...))
	}
	return Tuple{data, NewBool(entry.IsPackage), String(name)}, nil
}

// impGetFrozenObject implements _imp.get_frozen_object(name, data=None).
func impGetFrozenObject(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var nameObj Object
	var dataObj Object = None
	if err := ParseTupleAndKeywords(args, kwargs, "U|O:get_frozen_object",
		[]string{"name", "data"}, &nameObj, &dataObj); err != nil {
		return nil, err
	}
	name := string(nameObj.(String))
	var data []byte
	if !isNoneObject(dataObj) {
		b, ok := dataObj.(Bytes)
		if !ok {
			return nil, ExceptionNewf(TypeError, "a bytes-like object is required, not '%s'", dataObj.Type().Name)
		}
		data = append([]byte(nil), []byte(b)...)
	} else {
		entry, ok := lookupFrozenModule(name)
		if !ok {
			return nil, ExceptionNewf(ImportError, "No such frozen object named '%s'", name)
		}
		data = append([]byte(nil), entry.Code...)
	}
	if len(data) == 0 {
		return nil, ExceptionNewf(ImportError, "No such frozen object named '%s'", name)
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	impl := &ModuleImpl{Info: ModuleInfo{Name: name}, CodeBuf: data}
	if preparer, ok := ctx.(interface{ PrepareModuleImpl(*ModuleImpl) error }); ok {
		if err := preparer.PrepareModuleImpl(impl); err != nil {
			return nil, err
		}
	}
	if impl.Code == nil {
		return nil, ExceptionNewf(ImportError, "No such frozen object named '%s'", name)
	}
	return impl.Code, nil
}

// impIsFrozenPackage implements _imp.is_frozen_package(name).
func impIsFrozenPackage(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var nameObj Object
	if err := UnpackTuple(args, kwargs, "is_frozen_package", 1, 1, &nameObj); err != nil {
		return nil, err
	}
	name, ok := nameObj.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "is_frozen_package() argument must be str, not %s", nameObj.Type().Name)
	}
	entry, found := lookupFrozenModule(string(name))
	if !found {
		return nil, ExceptionNewf(ImportError, "No such frozen object named '%s'", string(name))
	}
	return NewBool(entry.IsPackage), nil
}

// impIsBuiltin implements _imp.is_builtin(name).
//
// Deviation from CPython 3.15: returns 1 for every inittab module; CPython
// returns -1 for sys and builtins. Both are truthy.
func impIsBuiltin(self Object, args Tuple, kwargs StringDict) (Object, error) {
	name, err := impOneArgString("is_builtin", args, kwargs, "")
	if err != nil {
		return nil, err
	}
	if lookupInittabImpl(name) != nil {
		return Int(1), nil
	}
	return Int(0), nil
}

// impIsFrozen implements _imp.is_frozen(name).
func impIsFrozen(self Object, args Tuple, kwargs StringDict) (Object, error) {
	name, err := impOneArgString("is_frozen", args, kwargs, "")
	if err != nil {
		return nil, err
	}
	if _, ok := lookupFrozenModule(name); ok {
		return True, nil
	}
	return False, nil
}

// impFrozenModuleNames implements _imp._frozen_module_names().
func impFrozenModuleNames(self Object, args Tuple, kwargs StringDict) (Object, error) {
	if err := UnpackTuple(args, kwargs, "_frozen_module_names", 0, 0); err != nil {
		return nil, err
	}
	entries := FrozenModules()
	names := make([]string, len(entries))
	for i, entry := range entries {
		names[i] = entry.Name
	}
	return NewListFromStrings(names), nil
}

// impOverrideFrozenForTests implements _imp._override_frozen_modules_for_tests.
//
// Deviation from CPython 3.15: the value is validated and ignored, because
// gpython's frozen table is fixed and cannot be overridden.
func impOverrideFrozenForTests(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var valueObj Object
	if err := UnpackTuple(args, kwargs, "_override_frozen_modules_for_tests", 1, 1, &valueObj); err != nil {
		return nil, err
	}
	if _, err := MakeGoInt(valueObj); err != nil {
		return nil, ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", valueObj.Type().Name)
	}
	return None, nil
}

// impOverrideMultiInterp implements
// _imp._override_multi_interp_extensions_check(override).
//
// Deviation from CPython 3.15: gpython has no subinterpreter extension check,
// so like CPython's main interpreter this always raises RuntimeError.
func impOverrideMultiInterp(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var valueObj Object
	if err := UnpackTuple(args, kwargs, "_override_multi_interp_extensions_check", 1, 1, &valueObj); err != nil {
		return nil, err
	}
	if _, err := MakeGoInt(valueObj); err != nil {
		return nil, ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", valueObj.Type().Name)
	}
	return nil, ExceptionNewf(RuntimeError, "%s",
		"_imp._override_multi_interp_extensions_check() cannot be used in the main interpreter")
}

// impCreateBuiltin implements _imp.create_builtin(spec).
func impCreateBuiltin(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var spec Object
	if err := UnpackTuple(args, kwargs, "create_builtin", 1, 1, &spec); err != nil {
		return nil, err
	}
	nameObj, err := GetAttrString(spec, "name")
	if err != nil {
		return nil, err
	}
	nameStr, ok := nameObj.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "name must be string, not %s", nameObj.Type().Name)
	}
	name := string(nameStr)
	if name == "" {
		return nil, ExceptionNewf(ValueError, "%s", "name must not be empty")
	}
	impl := lookupInittabImpl(name)
	if impl == nil {
		return nil, newImportError(ModuleNotFoundError, name+" module not found", name, nil)
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	// CPython's create_builtin runs the module init function and returns an
	// independent module object; it is the caller that later puts it in
	// sys.modules. Do the same without registering it in the store.
	m := &Module{
		ModuleImpl: impl,
		Globals:    impl.Globals.Copy(),
		Context:    ctx,
	}
	for _, method := range impl.Methods {
		methodInst := new(Method)
		*methodInst = *method
		methodInst.Module = m
		m.Globals.Set(method.Name, methodInst)
	}
	m.Globals.Set("__name__", String(name))
	if store := ctx.Store(); store != nil && store.Builtins != nil && store.Builtins != m {
		m.Globals.Set("__builtins__", store.Builtins.Globals)
	}
	if preparer, ok := ctx.(interface{ PrepareModuleImpl(*ModuleImpl) error }); ok {
		if err := preparer.PrepareModuleImpl(impl); err != nil {
			return nil, err
		}
	}
	if impl.Code != nil {
		if _, err := ctx.RunCode(impl.Code, m.Globals, m.Globals, nil); err != nil {
			return nil, err
		}
	}
	return m, nil
}

// impExecBuiltin implements _imp.exec_builtin(mod).
//
// Builtin modules are initialised by create_builtin and the Go pipeline, so
// this returns 0 (CPython's "already initialized" result) for any module and
// for non-module objects, matching exec_builtin_or_dynamic.
func impExecBuiltin(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var mod Object
	if err := UnpackTuple(args, kwargs, "exec_builtin", 1, 1, &mod); err != nil {
		return nil, err
	}
	return Int(0), nil
}

// impInitFrozen implements _imp.init_frozen(name) for the frozen table.
func impInitFrozen(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var nameObj Object
	if err := UnpackTuple(args, kwargs, "init_frozen", 1, 1, &nameObj); err != nil {
		return nil, err
	}
	nameStr, ok := nameObj.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "init_frozen() argument must be str, not %s", nameObj.Type().Name)
	}
	name := string(nameStr)
	if _, ok := lookupFrozenModule(name); !ok {
		return None, nil
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	return ImportModuleLevelObject(ctx, name, NewStringDict(), NewStringDict(), nil, 0)
}

// impCreateDynamic is a documented stub: gpython cannot load C extensions.
func impCreateDynamic(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var spec Object
	if err := UnpackTuple(args, kwargs, "create_dynamic", 1, 2, &spec); err != nil {
		return nil, err
	}
	nameObj, err := GetAttrString(spec, "name")
	if err != nil {
		return nil, err
	}
	if _, ok := nameObj.(String); !ok {
		return nil, ExceptionNewf(TypeError, "name must be string, not %s", nameObj.Type().Name)
	}
	return nil, ExceptionNewf(ImportError, "%s",
		"gpython does not support dynamic extension modules")
}

// impExecDynamic is a documented stub: gpython has no dynamic module state.
func impExecDynamic(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var mod Object
	if err := UnpackTuple(args, kwargs, "exec_dynamic", 1, 1, &mod); err != nil {
		return nil, err
	}
	return Int(0), nil
}

// impFixCoFilename implements _imp._fix_co_filename(code, path).
func impFixCoFilename(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var codeObj, pathObj Object
	if err := UnpackTuple(args, kwargs, "_fix_co_filename", 2, 2, &codeObj, &pathObj); err != nil {
		return nil, err
	}
	code, ok := codeObj.(*Code)
	if !ok {
		return nil, ExceptionNewf(TypeError, "_fix_co_filename() argument 1 must be code, not %s", codeObj.Type().Name)
	}
	path, ok := pathObj.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "_fix_co_filename() argument 2 must be str, not %s", pathObj.Type().Name)
	}
	fixCodeFilename(code, string(path))
	return None, nil
}

// fixCodeFilename rewrites a code object's filename and the filenames of any
// nested code objects in its constants, as CPython's update_compiled_module
// does.
func fixCodeFilename(code *Code, path string) {
	if code == nil {
		return
	}
	code.Filename = path
	for _, c := range code.Consts {
		if nested, ok := c.(*Code); ok {
			fixCodeFilename(nested, path)
		}
	}
}

// impSourceHash implements _imp.source_hash(key, source).
func impSourceHash(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var keyObj, sourceObj Object
	if err := UnpackTuple(args, kwargs, "source_hash", 2, 2, &keyObj, &sourceObj); err != nil {
		return nil, err
	}
	key, err := MakeGoInt(keyObj)
	if err != nil {
		return nil, ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", keyObj.Type().Name)
	}
	source, ok := sourceObj.(Bytes)
	if !ok {
		return nil, ExceptionNewf(TypeError, "a bytes-like object is required, not '%s'", sourceObj.Type().Name)
	}
	h := siphash13(uint64(int64(key)), 0, []byte(source))
	var out [8]byte
	binary.LittleEndian.PutUint64(out[:], h)
	return Bytes(out[:]), nil
}

// impSetLazyAttributes implements _imp._set_lazy_attributes(modobj, name).
func impSetLazyAttributes(self Object, args Tuple, kwargs StringDict) (Object, error) {
	var modObj, nameObj Object
	if err := UnpackTuple(args, kwargs, "_set_lazy_attributes", 2, 2, &modObj, &nameObj); err != nil {
		return nil, err
	}
	name, ok := nameObj.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "_set_lazy_attributes() argument 2 must be str, not %s", nameObj.Type().Name)
	}
	ctx, err := moduleContextOf(self)
	if err != nil {
		return nil, err
	}
	if err := SetLazyAttributes(ctx, modObj, string(name)); err != nil {
		return nil, err
	}
	return None, nil
}

// siphash13 implements CPython's siphash13 keyed hash with k1 = 0, matching
// _Py_KeyedHash() used by _imp.source_hash.
func siphash13(k0, k1 uint64, src []byte) uint64 {
	v0 := k0 ^ 0x736f6d6570736575
	v1 := k1 ^ 0x646f72616e646f6d
	v2 := k0 ^ 0x6c7967656e657261
	v3 := k1 ^ 0x7465646279746573
	v := [4]uint64{v0, v1, v2, v3}
	b := uint64(len(src)) << 56
	i := 0
	for ; i+8 <= len(src); i += 8 {
		mi := binary.LittleEndian.Uint64(src[i : i+8])
		v[3] ^= mi
		sipRound(&v)
		v[0] ^= mi
	}
	var t uint64
	for j := 0; i+j < len(src); j++ {
		t |= uint64(src[i+j]) << (8 * j)
	}
	b |= t
	v[3] ^= b
	sipRound(&v)
	v[0] ^= b
	v[2] ^= 0xff
	sipRound(&v)
	sipRound(&v)
	sipRound(&v)
	return v[0] ^ v[1] ^ v[2] ^ v[3]
}

// sipRound performs one SipHash-1-3 single round.
func sipRound(v *[4]uint64) {
	v[0] += v[1]
	v[2] += v[3]
	v[1] = bits.RotateLeft64(v[1], 13) ^ v[0]
	v[3] = bits.RotateLeft64(v[3], 16) ^ v[2]
	v[0] = bits.RotateLeft64(v[0], 32)
	v[2] += v[1]
	v[0] += v[3]
	v[1] = bits.RotateLeft64(v[1], 17) ^ v[2]
	v[3] = bits.RotateLeft64(v[3], 21) ^ v[0]
	v[2] = bits.RotateLeft64(v[2], 32)
}
