# 04 - CPython 3.15.2 Import Architecture and the gpython Import Refactor

## Overview

This specification reverse engineers the import system of CPython v3.15.2 as a
two-layer architecture: a C core in `Python/import.c` plus the `_imp` builtin
module, and a frozen Python bootstrap (`_frozen_importlib` and
`_frozen_importlib_external`) with the public `importlib` package on top. It
then maps every component to the gpython files that implement it today and to
the package boundary of the upcoming `internal/importbootstrap` refactor, and
states the facade API that boundary must present.

The purpose is concrete. gpython currently mixes the object model and the
import pipeline in `internal/python` (`import.go`, `finder.go`, `loader.go`,
`spec.go`, `lazy_import.go`, `imp.go`, `frozen_importlib.go`, and part of
`module.go`). The user directive is to move the pipeline into
`internal/importbootstrap` with a documented facade, and to move the two Go
bootstrap shims to `internal/stdlib/imp` (`_imp`) and
`internal/stdlib/frozenimportlib` (`_frozen_importlib`,
`_frozen_importlib_external`, and the minimal `abc`, `types` and `typing`
shims). This file is the CPython-side evidence for that split and for the
facade names section 4.3 recommends.

Everything about CPython below was read from the local v3.15.2 source tarball
extracted at `/home/bennie/.hermes/cache/scratch/cpyt3152` (patchlevel
`Include/patchlevel.h:30` says `"3.15.2"`). Runtime claims were measured with
both `/home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15` (3.15.2)
and `/home/linuxbrew/.linuxbrew/bin/python3.15` (3.15.3); the probe in section 6
is normalized so both produce byte-identical output. Where a 3.15.2 and 3.15.3
behaviour was compared and differs, that is called out. Claims that could not
be confirmed against the source or a probe are marked as unconfirmed.

**Implementation status (2026-12-30, fourth and fifth decisions).** The
refactor this spec designs landed after the 8ceff31 measurement: the Go import
pipeline is now `internal/importbootstrap`, `_imp` is in
`internal/stdlib/imp`, and `_frozen_importlib`/`_frozen_importlib_external`
plus the minimal `abc`, `types` and `typing` shims are in
`internal/stdlib/frozenimportlib` (code commit `8eeb0d7`, test commit
`2435ff5`). The fifth decision then split the Python object model out of
`internal/python` into the leaf package `internal/pytypes` (no internal
imports), leaving interpreter startup and the embed mount registry in
`internal/python`; the str predicate tables moved from
`internal/stdlib/unicodedata` into `internal/pytypes` (code commits `1d73384`
and `957a643`, test commits `7c53b5c` and `d383c00`). The component map in
section 4.1 and
the deviation list in section 5 preserve the pre-refactor file names and line
references as the evidence for the split; the target package column names the
post-refactor locations, and the object model is `internal/pytypes` unless
noted.

## Sources

- Local CPython v3.15.2 tarball, extracted to
  `/home/bennie/.hermes/cache/scratch/cpyt3152`:
  - `Python/import.c` (5674 lines), `Python/importdl.c`; the frozen modules
    are generated from `Tools/build/freeze_modules.py` into
    `Python/frozen_modules/*.h` (only `README.txt` is in the tarball; the
    headers are build products) and registered in `Python/frozen.c`.
  - `Lib/importlib/_bootstrap.py` (1553 lines),
    `Lib/importlib/_bootstrap_external.py` (1591 lines),
    `Lib/importlib/__init__.py` (136 lines), `machinery.py`, `util.py`,
    `abc.py`, `_abc.py`, `readers.py`, `simple.py`, `resources/*`,
    `metadata/*`.
  - `Include/import.h`, `Include/cpython/import.h`,
    `Include/internal/pycore_import.h`,
    `Include/internal/pycore_lazyimportobject.h`.
  - `Objects/lazyimportobject.c`, `Python/ceval.c`, `Python/bytecodes.c`,
    `Python/bltinmodule.c`, `Python/codegen.c`, `Python/intrinsics.c`,
    `Python/sysmodule.c`, `Python/pylifecycle.c`, `PC/config.c`,
    `Modules/_abc.c`, `Modules/getpath.py`, `Lib/site.py`, `Lib/abc.py`.
  - `Lib/test/test_importlib/` (98 files) and `Lib/test/test_import.py`
    (the latter is absent from the 3.15.2 tarball; the import tests are the
    `test_importlib` package and its subdirectories).
- Built interpreters: `/home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15`
  (3.15.2) and `/home/linuxbrew/.linuxbrew/bin/python3.15` (3.15.3).
- gpython at HEAD `8ceff31`: `internal/python/{import,finder,loader,spec,module,lazy_import,embedfs,imp,frozen_importlib}.go`,
  `internal/python/run.go`, `internal/python/internal.go`,
  `internal/importlib/{importlib,gen_importlib,sources}.go`,
  `internal/stdlib/stdlib.go`, `internal/vm/eval.go`,
  `internal/stdlib/builtin/builtin.go`, `internal/stdlib/sys/sys.go`,
  `internal/gpytest/{gpytest,runtests}.go`.
- Existing specs read for consistency: `specs/01-module-system/01-import-pipeline.md`,
  `02-module-object-model.md`, `03-import-bytecodes.md`,
  `specs/02-language-upgrade/07-repository-guide.md`,
  `specs/00-foundations/01-scope-and-baseline.md`, `IMPLEMENTATION_PLAN.md`.
- The refactor draft under review:
  `/home/bennie/.hermes/cache/scratch/brief-importbootstrap-refactor.md`.

## Spec

### 1. The two-layer architecture

CPython starts with a tiny C core that can load exactly two things: builtin
modules from a static table and frozen modules from a static code table. On top
of that core sits a frozen Python program, `importlib._bootstrap` and
`importlib._bootstrap_external`, which implements every policy decision
(`sys.meta_path`, `sys.path`, file formats, caching). The public Python package
`importlib` then renames the frozen modules and re-exports the API. This
ordering exists because the import system cannot be imported by itself: the
first import has to work before any finder exists.

#### 1.1 The C core in `Python/import.c`

| Function or table | Lines | Role |
|---|---|---|
| `_PyImport_Inittab` (extern, defined in `PC/config.c:95`, `Modules/config.c.in:26`) | `Python/import.c:64-68` | Static table of builtin modules and their `PyObject *(*)(void)` init functions. `_imp` is at `PC/config.c:181` and `_abc` at `PC/config.c:96`; `builtins` and `sys` have a NULL init function at `PC/config.c:184-185`. |
| `is_builtin` | `Python/import.c:2477-2490` | Linear scan of the inittab. Returns `-1` when the entry exists with a NULL init function, `1` when it has one, `0` otherwise. This is why `_imp.is_builtin("sys")` is `-1`, not `1` (probe in section 6). |
| `init_builtin_modules_table` / `_PyImport_GetBuiltinModuleNames` | `Python/import.c:2703-2760` | Copy the inittab and expose `PyImport_Inittab` to `sys.builtin_module_names`. |
| `PyImport_ImportFrozenModuleObject` / `PyImport_ImportFrozenModule` | `Python/import.c:3275-3361` | Look in the frozen tables (`_PyImport_FrozenBootstrap`, `_PyImport_FrozenStdlib`, `_PyImport_FrozenTest`, and `PyImport_FrozenModules`), unmarshal the module code, execute it in a new module, and handle aliases. |
| `init_importlib` | `Python/import.c:3426-3472` | Core bootstrap sequence: import `_frozen_importlib` (`Python/import.c:3438`), make it `IMPORTLIB(interp)` (`:3441-3446`), create `_imp` through `bootstrap_imp` and put it in `sys.modules` (`:3451-3455`), then call `_frozen_importlib._install(sys, _imp)` (`:3461-3463`). |
| `init_importlib_external` | `Python/import.c:3475-3486` | Call `IMPORTLIB(interp)._install_external_importers()`, which imports `_frozen_importlib_external` and calls its `_install` (`Lib/importlib/_bootstrap.py:1548-1553`). |
| `_PyImport_InitDefaultImportFunc` | `Python/import.c:3619-3634` | Cache `builtins.__import__` and `builtins.__lazy_import__` in per-interpreter state so the VM can detect whether the builtin is the default one. |
| `resolve_name` | `Python/import.c:3760-3905` | The C copy of `_bootstrap._calc___package__` plus `_resolve_name`, used when `level > 0`. Error texts are at `:3779`, `:3792`, `:3810`, `:3822`, `:3829`, `:3844`, `:3884` and `:3902`. |
| `import_find_and_load_with_name` / `import_find_and_load` | `Python/import.c:3912-3978` | Call `importlib._find_and_load(name, __import__)` on the frozen bootstrap (`:3937-3938`), with optional `-X importtime` timing (`:3924-3966`). |
| `_PyImport_GetAbsName` | `Python/import.c:3981-3993` | Relative-name resolution entry point; `ValueError("Empty module name")` at `:3988`. |
| `PyImport_ImportModuleLevelObject` | `Python/import.c:3996-4159` | The C port of `importlib.__import__` and `_gcd_import` used for the default `__import__` fast path (comment `:4010-4012`): type/level checks, `sys.modules` lookup and `_initializing` wait (`:4027-4065`), `import_find_and_load` (`:4068`, `:4070`), no-fromlist top-level truncation (`:4083-4135`), and `_handle_fromlist` for packages (`:4137-4152`). |
| `_PyImport_LazyImportModuleLevelObject` | `Python/import.c:4462-4578` | PEP 810 lazy import entry: argument checks, module-scope check (`:4485-4490`), filter call (`:4504-4536`), proxy creation through `_PyLazyImport_New` (`:4553`), and registration in `sys.lazy_modules` and the parent's pending map (`:4558-4573`). |
| `PyImport_ImportModuleLevel` | `Python/import.c:4586-4598` | String wrapper over `PyImport_ImportModuleLevelObject`. |
| `_PyImport_InitCore` | `Python/import.c:4754-4767` | Interpreter startup hook that calls `init_importlib` when importlib installation is enabled. |
| `_PyImport_InitExternal` | `Python/import.c:4859-4874` | External bootstrap hook: `init_importlib_external`, then `init_zipimport` (`:4820-4854`). |
| `_PyImport_Init` / `_PyImport_Fini` / `_PyImport_FiniCore` | `Python/import.c:4714-4812` | Initialize and tear down the inittab, `sys.meta_path` (`:4802`), `sys.modules` and per-interpreter import state. |
| `PyImport_GetModule`, `PyImport_GetModuleDict`, `_PyImport_GetModules` | `Python/import.c:187-372` | `sys.modules` accessors; module cache is a plain dict. |
| Lazy state helpers | `Python/import.c:90-127`, `:271-340`, `:4157-4578`, `:4931-4984` | `sys.lazy_modules`, `lazy_pending_submodules`, the mode and filter accessors (`PyImport_GetLazyImportsMode` `:4976-4984`, `PyImport_SetLazyImportsFilter` `:4931-4950`), `_PyImport_ClearLazySubmodule` `:4305-4377`, and `_PyImport_TryLoadLazySubmodule` `:4380-4459`. |

The public C API is declared in `Include/import.h`. The key entries are
`PyImport_ImportModuleLevel` (`Include/import.h:54`),
`PyImport_ImportModuleLevelObject` (`Include/import.h:62`),
`PyImport_ReloadModule` (`Include/import.h:76`),
`PyImport_ImportFrozenModuleObject` (`Include/import.h:78`),
`PyImport_ImportFrozenModule` (`Include/import.h:82`) and
`PyImport_AppendInittab` (`Include/import.h:86`). The C source has no function
named `_PyImport_GetModuleAttr` at v3.15.2 (searched the whole tree; the
closest public helpers are `PyImport_ImportModuleAttr` at
`Python/import.c:4901` and `PyImport_ImportModuleAttrString` at
`Python/import.c:4913`). The brief's `_PyImport_GetModuleAttr` is not present.

`struct _inittab` and the module-definition types are in
`Include/cpython/import.h`. `sys.builtin_module_names` is built from the
inittab at `Python/sysmodule.c:4070`; `sys.meta_path`,
`sys.path_importer_cache` and `sys.path_hooks` start as empty objects at
`Python/sysmodule.c:4144-4146`, before `_bootstrap._install()` appends the
default finders and hook (`Lib/importlib/_bootstrap.py:1544-1545`,
`Lib/importlib/_bootstrap_external.py:1590-1591`).

#### 1.2 The `_imp` module, function by function

`_imp` is a builtin extension module implemented in the same file:
`imp_methods` at `Python/import.c:5609-5630`, `imp_module_exec` at
`Python/import.c:5634-5649` (the two constants), `imp_module` at
`Python/import.c:5661-5668`, and `PyInit__imp` at `Python/import.c:5671-5674`.
It is registered in the inittab at `PC/config.c:181`.

| Name | Implementation | Role |
|---|---|---|
| `lock_held` | `Python/import.c:4996-5002` | True if the interpreter import lock mutex is held. |
| `acquire_lock` | `Python/import.c:5014-5021` | Acquire the interpreter-wide import lock (recursive). |
| `release_lock` | `Python/import.c:5031-5037` | Release it. |
| `_fix_co_filename` | `Python/import.c:5059-5069` | `update_compiled_module(code, path)`, used for `co_filename`. |
| `create_builtin` | `Python/import.c:5080-5110` | Create/exec the builtin named by a spec: lookup in the inittab and call the init function. `TypeError` at `:5091`, `ValueError("name must not be empty")` at `:5099`. |
| `extension_suffixes` | `Python/import.c:5117-5140` | The platform dynamic-loader suffixes (`_PyImport_DynLoadFiletab`). |
| `init_frozen` | `Python/import.c:5157-5172` | Import a named frozen module; returns the module or `None`. |
| `find_frozen` | `Python/import.c:5193-5234` | Return `(data, is_package, origname)` or `None`; `data` is a memoryview only when `withdata=True`, else `None`. |
| `get_frozen_object` | `Python/import.c:5245-5288` | Unmarshal a frozen module into a code object, or from a supplied data buffer. |
| `is_frozen_package` | `Python/import.c:5297-5309` | True, false or error from the frozen `is_package` flag. |
| `is_builtin` | `Python/import.c:5319-5327` | `PyLong_FromLong(is_builtin(name))`, so `-1`, `0` or `1`. |
| `is_frozen` | `Python/import.c:5335-5346` | True iff `find_frozen` returns `FROZEN_OKAY`. |
| `_frozen_module_names` | `Python/import.c:5353-5364` | Names of all frozen modules in the three tables. |
| `_override_frozen_modules_for_tests` | `Python/import.c:5372-5383` | Test-only config override of frozen module use. |
| `_override_multi_interp_extensions_check` | `Python/import.c:5393-5419` | Test-only config override; errors in the main interpreter (`:5401`) or free-threaded build (`:5407`). |
| `create_dynamic` | `Python/import.c:5429-5522` | Load a shared-library extension from a spec. |
| `exec_dynamic` | `Python/import.c:5530-5541` | Run a dynamic module's exec slot. |
| `exec_builtin` | `Python/import.c:5549-5555` | Run a builtin module's init function from `PyModuleDef`. |
| `source_hash` | `Python/import.c:5563-5580` | `_Py_HashBytes` with `PyHASH_BOXES`/siphash key, used for hash-based `.pyc`. |
| `_set_lazy_attributes` | `Python/import.c:5592-5606` | Remove `name` from `sys.lazy_modules` (`_PyImport_DiscardLazyModule`, `:5597`) and clear/bind the pending lazy submodule (`_PyImport_ClearLazySubmodule(..., 0)`, `:5600`). |
| `check_hash_based_pycs` | `Python/import.c:5635-5640` | Constant string from config, default `"default"`. |
| `pyc_magic_number_token` | `Python/import.c:5643-5646` | `PYC_MAGIC_NUMBER_TOKEN` (measured 168627794 on both 3.15.2 and 3.15.3). |
| module `__doc__` | `Python/import.c:5607-5608` | `"(Extremely) low-level import machinery bits as used by importlib."` |

`dir(_imp)` measured on both interpreters is the 20 functions above plus the
module dunder attributes and the two constants:
`__doc__ __loader__ __name__ __package__ __spec__ _fix_co_filename
_frozen_module_names _override_frozen_modules_for_tests
_override_multi_interp_extensions_check _set_lazy_attributes acquire_lock
check_hash_based_pycs create_builtin create_dynamic exec_builtin exec_dynamic
extension_suffixes find_frozen get_frozen_object init_frozen is_builtin
is_frozen is_frozen_package lock_held pyc_magic_number_token release_lock
source_hash`. No other names exist. (`_imp` has no `_bootstrap` or loader
classes.)

#### 1.3 The frozen Python bootstrap and its provenance

`Tools/build/freeze_modules.py:42-50` defines the bootstrap group and maps:

```
'importlib._bootstrap : _frozen_importlib',
'importlib._bootstrap_external : _frozen_importlib_external',
'zipimport',
```

The generated header set is included by `Python/frozen.c:44-45`, and the
runtime tables are:

- `bootstrap_modules` at `Python/frozen.c:70-75`: entries
  `{"_frozen_importlib", _Py_M__importlib__bootstrap, ..., false}` (`:71`) and
  `{"_frozen_importlib_external", _Py_M__importlib__bootstrap_external, ...,
  false}` (`:72`).
- `stdlib_modules` at `Python/frozen.c:76-100`: includes `abc` (`:78`),
  `os` (`:88`), `importlib.util` (`:96`), `importlib.machinery` (`:97`) and
  `runpy` (`:98`). `abc` is therefore a *frozen* module in CPython 3.15.2,
  not a source module.
- `aliases` at `Python/frozen.c:118-128`: `_frozen_importlib` has alias
  `importlib._bootstrap` (`:120`) and `_frozen_importlib_external` has alias
  `importlib._bootstrap_external` (`:121`).

`init_importlib` imports `_frozen_importlib` by that name before the `importlib`
package exists (`Python/import.c:3438`). Then `Lib/importlib/__init__.py`
imports `_imp` (`:12`), tries `import _frozen_importlib as _bootstrap` (`:16`)
and on success renames the *same module object* in place:

- `_bootstrap.__name__ = 'importlib._bootstrap'` (`:23`)
- `_bootstrap.__package__ = 'importlib'` (`:24`)
- `_bootstrap.__file__ = .../_bootstrap.py` (`:26`)
- `sys.modules['importlib._bootstrap'] = _bootstrap` (`:31`)

The same rename happens for `_frozen_importlib_external` at `:34-48`. Thus,
after `import importlib`, `sys.modules['importlib._bootstrap'] is
sys.modules['_frozen_importlib']` is true, the private name still exists, and
the module's `__name__` has been rewritten to the public dotted name. The
probe in section 6 measures exactly this, and also measures that
`_frozen_importlib.__spec__.name` remains `_frozen_importlib`, `origin` is
`'frozen'`, `has_location` is `False`, and yet `__file__` is the source path
(the frozen table records it, and `FrozenImporter._fix_up_module` sets it at
`Lib/importlib/_bootstrap.py:954-1021`).

`Lib/importlib/_bootstrap.py:1500-1538` (`_setup`) runs before anything else:
it walks `sys.modules`, gives existing builtin modules a `BuiltinImporter` spec
and existing frozen modules a `FrozenImporter` spec (`:1513-1527`), and loads
`_thread`, `_warnings` and `_weakref` through `_imp.create_builtin` (`:1531-1538`).
`_install` at `:1540-1545` then appends `BuiltinImporter` and `FrozenImporter`
to `sys.meta_path`. Later `_install_external_importers` (`:1548-1553`) imports
`_frozen_importlib_external` and calls its `_install`, which sets
`_bootstrap_external` and appends the FileFinder path hook and `PathFinder` to
`sys.meta_path` (`Lib/importlib/_bootstrap_external.py:1586-1591`).

#### 1.4 The pure-Python `importlib` package

| Module | Key definitions | Role |
|---|---|---|
| `importlib/__init__.py` | `invalidate_caches` `:63`, `import_module` `:71`, `reload` `:94`, `from ._bootstrap import __import__` `:60` | Public API, rename of the two frozen modules, and the `__import__` re-export. |
| `importlib._bootstrap_external` | `spec_from_file_location` `:548`, `SourceLoader.get_code` `:814`, `SourceFileLoader` `:938`, `SourcelessFileLoader` `:983`, `ExtensionFileLoader` `:1008`, `NamespacePath` `:1061`, `NamespaceLoader` `:1150`, `PathFinder` `:1180`, `FileFinder` `:1321`, `_install` `:1586` | Path-based finders, file loaders, bytecode cache and namespace packages. |
| `importlib._bootstrap` | `ModuleSpec` `:547`, `spec_from_loader` `:646`, `_init_module_attrs` `:713`, `module_from_spec` `:779`, `_exec` `:818`, `_load_unlocked` `:841`, `BuiltinImporter` `:892`, `FrozenImporter` `:942`, `_find_spec` `:1140`, `_find_and_load` `:1302`, `_gcd_import` `:1377`, `_handle_fromlist` `:1392`, `_calc___package__` `:1429`, `__import__` `:1456` | The import algorithm and the two bootstrap finders. |
| `importlib.abc` | imports `_bootstrap_external`, `machinery`, `_abc.Loader`, `abc` (`:1-15`) | Abstract base classes for finders and loaders. |
| `importlib._abc` | `from . import _bootstrap`, `import abc`, class `Loader` (`:1-14`) | Subset of `importlib.abc` used to reduce imports. |
| `importlib.machinery` | re-exports `ModuleSpec`, `BuiltinImporter`, `FrozenImporter`, `PathFinder`, `FileFinder`, loaders and suffix constants (`:1-32`); deprecated suffix lookups through module `__getattr__` (`:35-49`) | Public names for the bootstrap objects. |
| `importlib.util` | `source_hash` `:18`, `resolve_name` `:23`, `find_spec` `:69`, `LazyLoader` `:234` | Helper API. |
| `importlib.readers`, `simple`, `resources/`, `metadata/` | package files | 3.15 resource and metadata API, built on the import system. gpython does not carry these yet (see `internal/importlib/gen_importlib.go:48-61`). |

#### 1.5 `_abc`, `abc`, `types` and `typing`

`_abc` is a separate builtin C module (`Modules/_abc.c`, `PC/config.c:96`).
`Lib/abc.py:85-90` prefers `from _abc import ...` (and `_py_abc` as a
fallback) and defines `ABCMeta` as a subclass of `type` (`:92`); `ABC` at
`:184`. `importlib._abc` and `importlib.abc` use `abc.ABCMeta` for their
abstract base classes (`Lib/importlib/_abc.py:3-14`,
`Lib/importlib/abc.py:15-30`), and `importlib.abc._register` registers the
frozen bootstrap classes (`_frozen_importlib.BuiltinImporter`,
`_frozen_importlib_external.FileFinder`, and so on) as virtual subclasses of
those ABCs (`Lib/importlib/abc.py:24-28`).

`types` is a normal source module in 3.15.2 (`Lib/types.py`), imported by
`importlib.machinery` and `importlib.util` indirectly through the bootstrap.
`typing` is also a source module in 3.15.2, not frozen. In CPython, `_abc` is
the C accelerator; in gpython `abc` is a minimal builtin shim whose `ABCMeta`
is `type` and whose `register` is a no-op, which is the smallest surface the
carried 3.15 `importlib` source needs. `types` and `typing` in gpython are
likewise minimal builtin shims (they are in
`internal/stdlib/frozenimportlib` after the refactor; see the implementation
status note above).

#### 1.6 What lives in C and why

- Builtin and frozen module loading, the inittab and frozen tables, the
  interpreter import lock, extension `dlopen`, the `sys.modules` dict accessors
  and the default `__import__` fast path are in C because they touch
  interpreter state, dlopen and the GIL, and because the interpreter must be
  able to create the very first modules before any Python code exists.
- All policy (meta path, path hooks, file finders, source and bytecode
  formats, namespace packages, relative-name arithmetic, fromlist) is Python,
  frozen into the binary so that `import importlib` itself needs no finder.
- `_imp` is the narrow C-to-Python seam. It exposes only the primitives the
  frozen bootstrap cannot express: inittab lookup and creation, frozen code
  access, locks, bytecode hashing, `co_filename` fix-up, extension loading and
  lazy attribute clearing.

### 2. The language-level pipeline

#### 2.1 `import` statement, `IMPORT_NAME` and `__import__`

The compiler emits `IMPORT_NAME` (opcode 72, `Include/opcode_ids.h:85`) with
the packed argument `name_index << 2 | mode` (`Python/bytecodes.c:3456-3473`):
bit 0 is the lazy flag and bit 1 selects the eager path. The eager path calls
`_PyEval_ImportName` (`Python/ceval.c:3002-3021`), which looks up
`builtins.__import__` (`:3008-3014`, `ImportError("__import__ not found")` at
`:3011`) and, if it is still the default (`_PyImport_IsDefaultImportFunc`,
`Python/import.c:3638-3641`), calls `PyImport_ImportModuleLevelObject`
(`Python/ceval.c:3035-3043`); otherwise it calls the Python replacement with
the five arguments `(name, globals, locals, fromlist, level)` (`:3045-3047`).

The lazy path (`oparg & 0x01`) goes through `_PyEval_LazyImportName`
(`Python/ceval.c:3096-3164`), described in section 2.8.

`PyImport_ImportModuleLevelObject` (`Python/import.c:3996-4159`) implements the
same steps as Python's `__import__` and `_gcd_import`:

1. `name` must be a string (`:4016-4019`), `level >= 0` (`:4021-4023`), and a
   non-relative name must not be empty (`:3988`).
2. `_PyImport_GetAbsName` resolves a relative name (`:3981-3993`).
3. Look in `sys.modules` (`import_get_module`, `:4027`); if present and not
   `None`, wait while `__spec__._initializing` is true by calling
   `importlib._lock_unlock_module` (`import_ensure_initialized`,
   `Python/import.c:305-359`), then verify the entry was not removed by
   another thread (`:4032-4065`).
4. Otherwise call `importlib._find_and_load(abs_name, __import__)`
   (`import_find_and_load`, `:3974`; call at `:3942-3943`), from the
   `else` branch at `:4068-4071`.
5. With an empty fromlist, return the top-level package: for `level == 0`,
   truncate at the first dot (`:4097-4110`); for a relative import, slice
   `abs_name` back to the package and fetch it from `sys.modules`
   (`:4111-4130`).
6. With a non-empty fromlist, if the module has `__path__`, call
   `importlib._handle_fromlist(module, fromlist, __import__)` (`:4137-4145`);
   otherwise return the module (`:4146-4148`).

Python's `__import__` in `Lib/importlib/_bootstrap.py:1456-1491` is the same
algorithm; it is important for the carried `importlib` package because
`importlib.__import__` is that function (`Lib/importlib/__init__.py:60`), while
`builtins.__import__` is the C builtin (`Python/bltinmodule.c`, exposed as a
`builtin_function_or_method`, measured in section 6).

The exact error texts are:

| Condition | Text | Source |
|---|---|---|
| `name` not a string (Python) | `module name must be str, not <class 'int'>` | `Lib/importlib/_bootstrap.py:1189-1190` |
| `name` not a string (C fast path) | `module name must be a string` | `Python/import.c:4017` |
| `level < 0` | `level must be >= 0` | `Python/import.c:4021`, `_bootstrap.py:1191-1192` |
| `level > 0`, package not a string (Python) | `__package__ not set to a string` | `_bootstrap.py:1193-1194` |
| `level > 0`, package not a string (C) | `package must be a string` | `Python/import.c:3779` |
| `level > 0`, empty package | `attempted relative import with no known parent package` | `Python/import.c:3902-3904`, `_bootstrap.py:1194-1196` |
| relative level beyond top | `attempted relative import beyond top-level package` | `Python/import.c:3883-3885`, `_bootstrap.py:1134-1135` |
| empty name at level 0 | `Empty module name` | `Python/import.c:3988`, `_bootstrap.py:1197-1198` |
| top-level `globals` missing `__name__` | `KeyError: '__name__' not in globals` | `Python/import.c:3770` |
| `__package__ != __spec__.parent` | `DeprecationWarning: __package__ != __spec__.parent` | `Python/import.c:3809-3812` |
| neither package nor spec | `ImportWarning: can't resolve package from __spec__ or __package__, falling back on __name__ and __path__` | `Python/import.c:3828-3831` |
| module not found | `No module named 'x'` with `ModuleNotFoundError.name = 'x'` | `_bootstrap.py:1242`, `:1203` |
| parent not a package | `No module named 'a.b'; 'a' is not a package` | `_bootstrap.py:1226-1229` |
| `sys.modules[name] is None` | `import of x halted; None in sys.modules` | `_bootstrap.py:1366-1368` |
| missing `__import__` | `ImportError: __import__ not found` | `Python/ceval.c:3011` |

#### 2.2 `_gcd_import`, `_find_and_load` and `_find_and_load_unlocked`

`_gcd_import(name, package=None, level=0)` (`_bootstrap.py:1377-1389`) is the
common entry for `import_module` and `__import__`. It calls `_sanity_check`
(`:1187-1201`), resolves a relative name with `_resolve_name`
(`:1131-1137`), and delegates to `_find_and_load(name, _gcd_import)`.

`_find_and_load` (`:1302-1371`) does the concurrency-aware cache check:

- If `name` is in `sys.modules` and not initializing, return it.
- If present but initializing, wait on the per-module `_ModuleLock`, tolerate
  `_DeadlockError` (accept the partially initialized module), then re-check
  `sys.modules`.
- If still missing, call `_resolve_parents(name, import_)` (`:1283-1301`) so
  ancestors are awaited outermost-first before taking the module lock (the
  comment names gh-83065 and gh-159963 at `:1280-1281`).
- Emit the `import` audit event (`:1330-1336`), then call
  `_find_and_load_unlocked(name, import_, lazy_submodule=...)` under the lock
  (`:1353-1354`).

`_find_and_load_unlocked` (`:1205-1267`) implements the visible behaviour:

- If the parent package is not loaded, import it first (`:1212-1213`).
- Re-check `sys.modules[name]` (side effects) and return it if present
  (`:1215-1218`).
- Read `parent_module.__path__`; if it is absent, raise
  `ModuleNotFoundError(f'{_ERR_MSG_PREFIX}{name!r}; {parent!r} is not a
  package', name=name)` (`:1220-1229`). With `lazy_submodule=True`, return
  `None` instead (`:1226-1227`).
- If the parent spec is still `_initializing`, wait for the parent
  (`:1231-1233`).
- Find a spec with `_find_spec(name, path)` (`:1238`). If none, raise
  `ModuleNotFoundError` (`:1242`), or return `None` when
  `lazy_submodule=True` (`:1240-1241`).
- Track the child in `parent_spec._uninitialized_submodules` around
  `_load_unlocked(spec)` (`:1244-1252`).
- Set the child as an attribute of the parent; an `AttributeError` here is an
  `ImportWarning`, not a failure (`:1253-1260`).
- Call `_imp._set_lazy_attributes(module, name)` (`:1261-1266`), converting a
  failure to an `ImportWarning`.

`_load_unlocked` (`:841-874`) is the module creation and execution sequence:
`module_from_spec(spec)` (`:843`), set `spec._initializing = True` (`:848`),
insert `sys.modules[spec.name] = module` (`:850`), call
`spec.loader.exec_module(module)` (`:857`), remove the entry on any exception
(`:858-863`), then pop and re-insert `sys.modules[spec.name]` so completion
order moves the module to the end (`:868-869`). `module_from_spec`
(`:779-793`) calls `loader.create_module(spec)` if present, raises
`ImportError('loaders that define exec_module() must also define
create_module()')` (`:787-788`), creates a default module with
`_new_module(spec.name)` (`:790`), and calls `_init_module_attrs(spec, module)`
(`:791`).

`_init_module_attrs` (`:713-777`) sets the attributes in this order:
`__name__`, `__loader__`, `__package__`, `__spec__`, `__path__` (when
`submodule_search_locations is not None`), and `__file__` (when
`spec.has_location`). It does not set `__builtins__`, `__cached__` or `__doc__`
in 3.15.2; the executing module code sets `__builtins__` and the docstring, and
`__cached__` is handled elsewhere. `ModuleSpec.has_location` (`:638-643`) is
`self._set_fileattr and self.origin is not None`; `ModuleSpec.parent`
(`:630-635`) is `self.name` for a package (non-`None`
`submodule_search_locations`), otherwise the name up to the last dot, or `''`.

#### 2.3 `_find_spec` and the meta path walk

`_find_spec(name, path, target=None)` (`_bootstrap.py:1140-1185`):

- Copies `sys.meta_path` (`:1149`), raising
  `ImportError("sys.meta_path is None, Python is likely shutting down")` when
  it is `None` (`:1143-1145`) and warning `ImportWarning('sys.meta_path is
  empty')` when empty (`:1150-1151`).
- Records `is_reload = name in sys.modules` (`:1156`).
- For each finder, under `_ImportLockContext()` (`_imp.acquire_lock` /
  `release_lock`, `:1118-1128`), gets `finder.find_spec`; an `AttributeError`
  skips that finder (`:1158-1163`). It calls
  `find_spec(name, path, target)` (`:1164`).
- The first non-`None` spec wins (`:1165`). If the name was not a reload and
  the parent import or another thread put it in `sys.modules` meanwhile, the
  existing module's `__spec__` is returned when present (`:1167-1183`),
  otherwise the found spec is returned.
- Returns `None` if no finder matched (`:1184`).

The default `sys.meta_path` is `[BuiltinImporter, FrozenImporter, PathFinder]`,
installed by `_bootstrap._install` (`:1544-1545`) and
`_bootstrap_external._install` (`:1590-1591`). Measured type names are three
`type` objects (the finder classes), and `sys.path_hooks` is
`[zipimporter (type), FileFinder.path_hook closure (function)]` (probe in
section 6).

`BuiltinImporter` (`_bootstrap.py:892-940`) uses `_imp.is_builtin`
(`:904-908`) for `find_spec`, `_imp.create_builtin(spec)` for
`create_module` (`:911-917`) and `_imp.exec_builtin(module)` for `exec_module`
(`:919-923`); origin is `"built-in"` (`:900`).
`FrozenImporter` (`:942-1116`) uses `_imp.find_frozen` (`:1048-1076`), builds a
spec with loader_state `(filename, origname)` (`:1062-1067`),
`create_module` makes a plain module and sets `__file__` when the frozen table
supplies a filename (`:1078-1089`), and `exec_module` calls
`_imp.get_frozen_object(name)` then `exec(code, module.__dict__)`
(`:1091-1097`). Origin is `"frozen"` (`:952`).

#### 2.4 Path finders, path hooks, FileFinder and the importer cache

`PathFinder` (`_bootstrap_external.py:1180-1318`) is a meta path finder. Its
`find_spec` (`:1267-1289`) passes `sys.path` (or the parent `__path__`) to
`_get_spec` (`:1238-1265`), which walks each path entry:

- `_path_importer_cache(entry)` (`:1216-1236`): `''` is first replaced by
  `_os.getcwd()`; a `KeyError` in `sys.path_importer_cache` calls
  `_path_hooks(entry)` (`:1203-1214`), stores the result even when it is
  `None`, and returns it.
- `_path_hooks` iterates `sys.path_hooks`, calls `hook(path)`, skips
  `ImportError`, and warns `ImportWarning('sys.path_hooks is empty')` when
  empty (`:1205-1206`).
- When a finder returns a spec with a loader, it wins (`:1246-1247`). A spec
  with `loader is None` and non-`None` `submodule_search_locations` adds a
  namespace portion (`:1248-1256`).
- If no portion has a loader, a `ModuleSpec(fullname, None)` is returned with
  the collected namespace list (`:1258-1261`); `find_spec` then replaces it
  with a spec whose `submodule_search_locations` is a `NamespacePath`
  (`:1276-1284`).

`FileFinder` (`:1321-1489`) caches its directory listing keyed on directory
mtime (`:1330-1345`, `:1356-1369`, `:1407-1437`), tries `__init__<suffix>`
inside a matching directory first (`:1376-1384`), then `<name><suffix>`
(`:1387-1399`), and finally returns a namespace spec for a bare directory
(`:1400-1404`). `path_hook` (`:1439-1454`) returns a closure that raises
`ImportError('only directories are supported', path=path)` for non-directories
and otherwise constructs the finder. The supported loader details come from
`_get_supported_file_loaders` (`:1563-1579`): `SourceFileLoader` with
`SOURCE_SUFFIXES`, `SourcelessFileLoader` with `BYTECODE_SUFFIXES`, and
`ExtensionFileLoader` with `EXTENSION_SUFFIXES`.

#### 2.5 Loaders and `SourceLoader.get_code`

The loader protocol (`Lib/importlib/_bootstrap_external.py:729-752`) is two
methods: `create_module(spec)` returns a module or `None` for the default, and
`exec_module(module)` gets the code through `get_code(module.__name__)` and
runs `exec(code, module.__dict__)` (`:745-751`).

`SourceLoader.get_code` (`:814-898`) is the complete `.pyc` decision tree:

1. `bytecode_path = cache_from_source(source_path)` (`:828`); on
   `NotImplementedError` there is no cache path.
2. `path_stats` supplies source mtime and size (`:833-840`).
3. Read the bytecode file (`:841-843`), then `_classify_pyc` (`:413-444`)
   validates the magic, flags and header (`:848`), strips the 16-byte header
   with `memoryview(data)[16:]` (`:849`), and records `hash_based` and
   `check_source` from the flags (`:850-851`).
4. Hash-based `.pyc` validates through `_imp.source_hash` with
   `_imp.check_hash_based_pycs` (`:852-862`); timestamp `.pyc` validates
   through `_validate_timestamp_pyc` (`:446-472`, call at `:864-870`).
5. On a valid cache, return `_compile_bytecode(bytes_data, name=fullname,
   bytecode_path=..., source_path=...)` (`:413-444` for `_classify_pyc`,
   `:498-509` for `_compile_bytecode`, call at `:880-882`).
6. Otherwise read the source (`:886`), compile with
   `source_to_code(source_bytes, source_path, fullname)` (`:887`), and, unless
   `sys.dont_write_bytecode`, write either a hash-based or timestamp `.pyc`
   through `_cache_bytecode`/`set_data` (`:888-896`).

`SourceFileLoader` (`:938-981`) implements `set_data` through atomic write
(`_write_atomic`, `:200-237`) and `path_stats`; `SourcelessFileLoader`
(`:983-1006`) validates the `.pyc` with `_classify_pyc` and compiles the
bytecode directly (`:987-1001`); `ExtensionFileLoader` (`:1008-1059`) delegates
to `_imp.create_dynamic`/`_imp.exec_dynamic` (`:1027-1039`).

#### 2.6 `fromlist`, relative imports, `__package__`, `IMPORT_FROM` and star

`_handle_fromlist(module, fromlist, import_, *, recursive=False)`
(`_bootstrap.py:1392-1427`) rules:

1. A non-string item raises `TypeError(f"Item in {where} must be str, not
   {type(x).__name__}")`, where `where` is `module.__name__ + '.__all__'`
   when `recursive` else `"``from list''"` (`:1395-1401`).
2. `'*'` expands to `module.__all__` and recurses once, only when not already
   recursive (`:1402-1405`).
3. An attribute the module already has is left alone (`:1406-1407`).
4. Otherwise `import_(module.__name__ + '.' + x)` is called (`:1409-1411`).
5. `ModuleNotFoundError` is swallowed only when `exc.name == from_name` and
   `sys.modules.get(from_name, _NEEDS_LOADING) is not None` (`:1412-1417`);
   any other failure propagates.

Relative resolution: `_resolve_name` (`:1131-1137`) uses
`package.rsplit('.', level - 1)` and raises `ImportError('attempted relative
import beyond top-level package')`. The C copy in `resolve_name`
(`Python/import.c:3883-3885`) does the same arithmetic. `_calc___package__`
(`_bootstrap.py:1429-1454`) precedence is `globals['__package__']` when not
`None` (warning `DeprecationWarning` if it disagrees with
`spec.parent`, `:1432-1436`), else `spec.parent` (`:1437-1438`), else a
`ImportWarning` and `__name__` with the last component removed unless
`__path__` is present (`:1439-1450`). The C `resolve_name`
(`Python/import.c:3760-3905`) implements the same order and warnings.

`IMPORT_FROM` (`Python/bytecodes.c:3478-3492`) calls `_PyEval_ImportFrom`
(`Python/ceval.c:3167-3331`). It first tries
`PyObject_GetOptionalAttr(v, name, &x)` (`:3172-3174`); if that misses it
reads `v.__name__`, builds `mod_name + '.' + name`, and looks the child up in
`sys.modules` (`PyImport_GetModule`, `:3180-3193`). On failure the error
message depends on `__spec__` (`:3212-3320`):

| State | Text |
|---|---|
| no `__spec__` or no location | `cannot import name 'x' from 'mod' (unknown location)` |
| no origin but has `__file__` | origin supplied in parentheses |
| spec `_initializing` and location known | `cannot import name 'x' from partially initialized module 'mod' (most likely due to a circular import) (...)` |
| spec `_initializing`, no location | same without the parenthesised location |
| fully initialized, location known | `cannot import name 'x' from 'mod' (...)` |
| leading underscore as the module's first character / stdlib shadowing | `consider renaming ...` variants (`:3260-3286`) |

The error carries `.name` and `.name_from` through
`_PyErr_SetImportErrorWithNameFrom` (`:3321-3328`).

There is no `IMPORT_STAR` opcode in 3.15.2: `Include/opcode_ids.h` defines only
`IMPORT_FROM` (71) and `IMPORT_NAME` (72). The compiler emits
`CALL_INTRINSIC_1 INTRINSIC_IMPORT_STAR` (`Python/codegen.c:3022`), implemented
by `import_all_from` (`Python/intrinsics.c:38-130`), which reads `__all__`,
validates it, and copies names, raising `AttributeError` for a non-string or
missing name.

#### 2.7 `sys.path` initialisation and `.pth`

At startup the configuration computes the module search path in
`Modules/getpath.py` (the `pythonpath` array is produced from `PYTHONPATH`,
the prefix, the executable directory and the landmark search; assignments at
`Modules/getpath.py:688-694`, `:770-782`, `:838-839`). The `sys` module is
created with `sys.path` from that configuration (`Python/pylifecycle.c` calls
`init_import_site` at `:1482`; the function at `:2962-2973` imports `site`).
`Lib/site.py` then:

- deduplicates `sys.path` (`:126-140`),
- adds the user site directory and the system site directories,
- reads each directory's `.pth` files in sorted order (`:349-352`,
  `:392-405`), applying path lines first and `import` lines after all `.pth`
  path extensions in the batch (`:232-237`, `:466-469`),
- ignores or warns about malformed lines according to config
  (`:411-418`),
- imports `sitecustomize` and `usercustomize`.

`sys.path[0]` is the script directory for `python script.py`, and `''` (the
current directory) for `-m`, `-c` and the REPL; this is standard CPython
behaviour and is already covered in `01-import-pipeline.md`.

#### 2.8 PEP 810 lazy imports in 3.15

The lazy import implementation spans C and the bootstrap:

- The type is `PyLazyImport_Type`, `tp_name = "lazy_import"`
  (`Objects/lazyimportobject.c:738-758`), with fields storing the builtins,
  the absolute name or parent placeholder, the fromlist attribute, the code
  object and instruction offset, and an `lz_active` flag
  (`Objects/lazyimportobject.c:18-33`). The type exposes a `resolve()` method
  (`:722-736`, `:744-750`). It is registered as a static type at startup
  (`Objects/object.c:2581`) but is not exposed as a `builtins` or `types`
  attribute (measured: `hasattr(builtins, "LazyImport")` and
  `hasattr(types, "LazyImport")` are both `False` on 3.15.2 and 3.15.3); its
  Python-visible name comes from `tp_name`, `type(proxy).__name__ ==
  "lazy_import"`. The C header name is `PyLazyImport_Type`
  (`Include/internal/pycore_lazyimportobject.h:14`).
- `_PyLazyImport_New` (`Objects/lazyimportobject.c:38-95`) creates a root (when
  `name` is a string) or a projection (when `name` is a lazy import);
  `_PyLazyImport_LoadChild` (`:572-613`) projects a child; `_PyLazyImport_Reify`
  (`:670-713`) resolves and atomically replaces the binding in the namespace.
  `_PyImport_LoadLazyImportTstate` (`:565-570`) calls
  `lazy_import_resolve_impl` (`:368-563`), which looks `__import__` up in the
  captured builtins (`:436-443`), short-circuits already-loaded prefix modules
  for a plain import with the default `__import__` (`:444-475`), and otherwise
  calls the saved import function.
- `python -X lazy_imports=all|normal` sets the mode in config
  (`Python/initconfig.c:127`, `:482`, `:579`), and
  `PyImport_SetLazyImportsMode`/`GetLazyImportsMode` store it per interpreter
  (`Python/import.c:4967-4984`). `sys.set_lazy_imports`,
  `sys.get_lazy_imports`, `sys.set_lazy_imports_filter` and
  `sys.get_lazy_imports_filter` are clinic functions in `Python/sysmodule.c`
  (`:2796-2910`), and `sys.lazy_modules` is created with the `sys` module at
  `Python/sysmodule.c:4386-4391`. `PyImport_SetLazyImportsFilter` validates
  callability and stores the filter (`Python/import.c:4931-4950`), which
  `_PyImport_LazyImportModuleLevelObject` calls as
  `(importing_module_name, abs_name, fromlist)` before deciding
  (`Python/import.c:4504-4536`).
- `builtins.__lazy_import__` is a C builtin (`Python/bltinmodule.c:292-355`)
  that extracts `__builtins__` from the globals and calls
  `_PyImport_LazyImportModuleLevelObject` (`:352-354`).
  `_PyEval_LazyImportName` (`Python/ceval.c:3096-3164`) checks the global mode
  and `__lazy_modules__` compatibility list (`:3051-3093`), then calls the
  default lazy entry or a user replacement (`:3131-3164`).
- Lazy submodules: `_PyImport_TryLoadLazySubmodule` (`Python/import.c:4380-4459`)
  is called by module attribute access (the C module `tp_getattro`), looks up
  `lazy_pending_submodules[parent][attr]`, and either resolves a projection
  through `_PyLazyImport_LoadChild` or calls
  `importlib._find_and_load_lazy_submodule` (`:4419-4426`), which is
  `_find_and_load(name, import_, lazy_submodule=True)` (`_bootstrap.py:1373-1374`).
  `_find_and_load_unlocked` returns `None` instead of raising for a missing
  parent package or missing spec when `lazy_submodule=True` (`:1226-1227`,
  `:1259-1260`), so a missing lazy submodule stays pending.
- `_imp._set_lazy_attributes` (`Python/import.c:5592-5606`) removes the resolved
  name from `sys.lazy_modules` and clears or binds the pending submodule; the
  bootstrap calls it at the end of `_find_and_load_unlocked`
  (`_bootstrap.py:1280-1283`). A failure is an `ImportWarning`.
- `sys.lazy_modules` is the set of deferred names; `__lazy_modules__` in module
  globals is the compatibility list checked in `normal` mode
  (`Python/ceval.c:3051-3093`).

### 3. The module-level view

A module in CPython is simultaneously a language object (`ModuleType`, the
`tp_getattro` behaviour, `__dict__`) and an import-system record
(`sys.modules[name]`, `__spec__`, `__loader__`, `__file__`, `__path__`). The
probe in section 6 measures the following on both 3.15.2 and 3.15.3 (output is
byte-identical after replacing the installation prefix):

| Module | `__name__` after startup | `__spec__.name` | `origin` | loader type | `has_location` | `__file__` |
|---|---|---|---|---|---|---|
| `_frozen_importlib` | `importlib._bootstrap` | `_frozen_importlib` | `frozen` | `type` (`FrozenImporter`) | `False` | `importlib/_bootstrap.py` |
| `_frozen_importlib_external` | `importlib._bootstrap_external` | `_frozen_importlib_external` | `frozen` | `type` | `False` | `importlib/_bootstrap_external.py` |
| `importlib` | `importlib` | `importlib` | `importlib/__init__.py` | `SourceFileLoader` | `True` | `importlib/__init__.py` |
| `importlib._bootstrap` | same object as `_frozen_importlib` | `_frozen_importlib` | `frozen` | `type` | `False` | `importlib/_bootstrap.py` |
| `importlib._bootstrap_external` | same object as `_frozen_importlib_external` | `_frozen_importlib_external` | `frozen` | `type` | `False` | `importlib/_bootstrap_external.py` |
| `_imp` | `_imp` | `_imp` | `built-in` | `type` (`BuiltinImporter`) | `False` | absent |
| `abc` | `abc` | `abc` | `frozen` | `type` (`FrozenImporter`) | `False` | `abc.py` |
| `types` | `types` | `types` | `types.py` | `SourceFileLoader` | `True` | `types.py` |
| `sys`, `builtins` | own names | own names | `built-in` | `type` | `False` | absent |

Points that matter for gpython:

- The rename of `_frozen_importlib` to `importlib._bootstrap` changes
  `__name__` and `__package__` but not `__spec__.name`, which stays the
  private frozen name (`Lib/importlib/__init__.py:23-31`). The same object is in
  both `sys.modules` keys.
- A frozen module has `origin == 'frozen'` and `has_location == False`, but
  CPython still sets `__file__` from the frozen table's recorded filename
  (`Lib/importlib/_bootstrap.py:954-1021`, `:1078-1089`).
- A builtin has `origin == 'built-in'`, no `__file__` and
  `has_location == False`; `_imp.is_builtin` returns `-1` for `sys` and
  `builtins` because their inittab entry has a NULL init function
  (`PC/config.c:184-185`, `Python/import.c:2480-2487`).
- `sys.builtin_module_names` is the sorted inittab names and includes `_imp`
  and `_abc`; it excludes frozen modules. The probe shows both names present
  and `math` absent from the list, which is why `_imp.is_builtin("math")` is
  `0` on the measured builds.
- At startup `sys.modules` already contains `builtins`, `sys`, `_imp`,
  `_frozen_importlib`, `_frozen_importlib_external` and the stdlib modules the
  bootstrap loaded (`abc`, `codecs`, `io`, `os`, ...). The bootstrap's
  `_setup` assigns specs to these existing builtin and frozen entries
  (`Lib/importlib/_bootstrap.py:1500-1538`).

### 4. The gpython mapping and the target package boundary

#### 4.1 Component map

| CPython component (source) | gpython today (`internal/python` unless noted) | Target package |
|---|---|---|
| `PyImport_ImportModuleLevelObject` (`Python/import.c:3996`) | `ImportModuleLevelObject` (`import.go:140`), `Import` (`import.go:99`), `XImportModuleLevelObject` (`import.go:196`) | `internal/importbootstrap` |
| `_gcd_import`, `_sanity_check`, `_resolve_name`, `_calc___package__` (`_bootstrap.py:1131-1454`) | `gcdImport` (`import.go:228`), `sanityCheck` (`:246`), `resolveName` (`:267`), `calcPackage` (`:282`) | `internal/importbootstrap` |
| `_find_and_load` / `_find_and_load_unlocked` (`_bootstrap.py:1205-1371`) | `findAndLoad` (`import.go:324`), `findAndLoadLazySubmodule` (`:333`), `findAndLoadWithLazySubmodule` (`:340`), `findAndLoadUnlocked` (`:362`) | `internal/importbootstrap` |
| `_find_spec` (`_bootstrap.py:1140`) | `findSpec` (`import.go:500`), `metaPathFinders` (`finder.go:741`) | `internal/importbootstrap` |
| `_handle_fromlist`, `__import__` (`_bootstrap.py:1392`, `:1456`) | `handleFromList` (`import.go:739`), `BuiltinImport` (`:1122`) | `internal/importbootstrap` |
| `_load_unlocked`, `module_from_spec` (`_bootstrap.py:779-876`) | `loadUnlocked` (`import.go:645`), `moduleImplForSpec` (`:579`), `NewModule`/`newModuleWithSpec` (`module.go:620`, `:638`) | `internal/importbootstrap` (module creation; see 4.4 for the core call sites) |
| `_init_module_attrs`, `ModuleSpec` (`_bootstrap.py:547-777`) | `initModuleAttrs` (`module.go:566`), `newModuleSpecForImpl` (`:480`), `newSourceSpecForPath` (`:503`), `moduleAttrIsNone` (`:523`), `ModuleSpec`/`NewModuleSpec`/`ModuleSpecType` (`spec.go`) | `internal/importbootstrap` (`spec.go` moved; see 4.4) |
| `BuiltinImporter`, `FrozenImporter` (`_bootstrap.py:892-1116`) | `builtinImporterFindSpec`/`frozenImporterFindSpec` (`finder.go:412`, `:430`), `BuiltinImporter`/`FrozenImporter` classes (`loader.go:45`, `:53`) | `internal/importbootstrap` |
| `PathFinder`, `FileFinder`, path hooks (`_bootstrap_external.py:1180-1489`) | `pathFinderState` and `PathFinder` class (`finder.go:455-690`), `FileFinder` (`finder.go:74-411`) | `internal/importbootstrap` |
| `SourceFileLoader`, `SourcelessFileLoader`, `_LoaderBasics` (`_bootstrap_external.py:729-1006`) | `SourceFileLoader`/`SourcelessFileLoader` (`loader.go`), loader shims (`frozen_importlib.go`) | `internal/importbootstrap` (loaders); `_LoaderBasics` shim in `internal/stdlib/frozenimportlib` |
| `invalidate_caches`, `sys.path` init, `.pth` (`importlib/__init__.py:63`, `Lib/site.py`) | `InvalidateCaches` (`finder.go:696`), `initSysImportState` (`finder.go:771`), `AddSiteDir` (`finder.go:796`), `processPthFile` (`:839`) | `internal/importbootstrap` (the context's startup call stays in `internal/stdlib`) |
| PEP 810 lazy runtime (`Objects/lazyimportobject.c`, `Python/import.c:4157-4578`) | `LazyImport` and the whole lazy runtime (`lazy_import.go`), `ImportNameLazy` (`:484`), `ResolveLazyImport` (`:631`), `ReifyLazyImport` (`:715`), `LazyImportFrom` (`:735`), `SetLazyAttributes` (`:429`) | `internal/importbootstrap`; the hook core calls is `LazyResolve` (4.3) |
| `_imp` (`Python/import.c:4960-5674`) | `imp.go` (module table, `is_builtin`, frozen helpers, siphash, lazy attribute hook) | `internal/stdlib/imp` |
| `_frozen_importlib` / `_frozen_importlib_external` (`Lib/importlib/_bootstrap*.py` frozen) | `frozen_importlib.go`: two shim modules, `shimFunction`, `_LoaderBasics`, `registerImportlibShims` | `internal/stdlib/frozenimportlib` |
| `abc`, `types`, `typing` shims | registered by `registerImportlibShims` in `frozen_importlib.go:931-989` | `internal/stdlib/frozenimportlib` |
| Carried 3.15 `importlib` source (`Lib/importlib/*.py`) | `internal/importlib` (`sources.go` generated, registered with `pytypes.RegisterSourceModule`) | stays `internal/importlib` (imports `internal/pytypes` only) |
| Object model, `Module`, `ModuleStore`, `ModuleImpl`, registries, `Context` | `internal/pytypes` (`context.go`, `module.go`, `modulestore.go`, ...; moved from `internal/python` in the fifth decision) | stays `internal/pytypes` |
| Startup and embed mounts (`ContextOpts`, `DefaultContextOpts`, `RunFile`, `RegisterEmbeddedPath`, `EmbeddedLibPath`, `EmbeddedLibMarker`, `FindCarriedLib`) | `internal/python` (`run.go`, `embedfs.go`) | stays `internal/python`; imports `internal/pytypes`, and the finder consumes an exported mount lookup |

Dependency direction after the refactor:

```
internal/pytypes -> (no internal imports; Go standard library only)
internal/python -> internal/pytypes
internal/importbootstrap -> internal/python, internal/pytypes
internal/stdlib/imp -> internal/importbootstrap, internal/pytypes
internal/stdlib/frozenimportlib -> internal/importbootstrap, internal/pytypes
internal/stdlib -> internal/importbootstrap, internal/importlib, internal/python, internal/pytypes, internal/vm (plus its modules and blank shims)
internal/stdlib/unicodedata -> (no internal imports; leaf, no consumer below phase 59)
```

#### 4.2 Why the boundary falls here

The split follows CPython's own file boundary:

- `Python/import.c` plus `_imp` is the C seam. In gpython the analogue is
  `internal/stdlib/imp` for the `_imp` surface, with the default import
  algorithm living in `internal/importbootstrap` because gpython's bootstrap
  and algorithm are both Go. `imp` calls only `internal/pytypes` and
  `internal/importbootstrap`; `importbootstrap` does not import `imp`, so
  there is no cycle.
- `Lib/importlib/_bootstrap.py` and `_bootstrap_external.py` are the
  pipeline: the algorithm, the `ModuleSpec` policy, the finders, the loaders,
  the path hooks, `ModuleSpec` construction and `_init_module_attrs`. All of
  that is `internal/importbootstrap`.
- The language object model (`Module`, `ModuleType`, `ModuleStore`,
  `ModuleImpl`, the registries, `Context`) is `internal/pytypes`; the embed
  mount table and the startup half of `run.go` are `internal/python`. A module
  is both a language object and an import record, but only the record side
  (`__spec__`, `__loader__`, find/load) belongs to the pipeline; the object
  itself, its dict, its attributes and its construction primitive stay in the
  object-model package.
- `abc`, `types` and `typing` in CPython 3.15.2 are not all frozen: `abc` is in
  `stdlib_modules` (`Python/frozen.c:86`), while `types.py` and `typing.py`
  are source files. The gpython minimal shims exist only so the carried 3.15
  `importlib` source can compile and run; grouping them with the frozen
  bootstrap in `internal/stdlib/frozenimportlib` is a gpython packaging choice,
  not a claim that CPython freezes all five names.

#### 4.3 Recommended facade and core hooks

The pipeline package must present one documented facade. The names below keep
the names gpython exports today where they already exist; the Go signatures
are the minimum the callers need.

```go
package importbootstrap

// Pipeline entry points (counterparts of Python/import.c and _bootstrap.py).
func Import(ctx python.Context, names ...string) error
func ImportModuleLevelObject(ctx python.Context, name string,
    globals, locals python.StringDict, fromlist python.Tuple, level int) (python.Object, error)
func XImportModuleLevelObject(ctx python.Context,
    nameObj, given_globals, locals, given_fromlist python.Object, level int) (python.Object, error)
func BuiltinImport(ctx python.Context, self python.Object,
    args python.Tuple, kwargs python.StringDict, currentGlobal python.StringDict) (python.Object, error)
func ImportFrom(ctx python.Context, module python.Object, name string) (python.Object, error)

// PEP 810 surface (counterparts of Objects/lazyimportobject.c, ceval.c and
// Python/import.c's lazy functions).
func ImportNameLazy(ctx python.Context, name string,
    globals, locals python.StringDict, fromlist python.Object,
    level int, lazy bool, moduleLevel bool) (python.Object, bool, error)
func LazyImportFrom(ctx python.Context, lz *python.LazyImport, name string) (python.Object, python.Object, error)
func ResolveLazyImport(ctx python.Context, lz *python.LazyImport) (python.Object, error)
func ReifyLazyImport(ctx python.Context, lz *python.LazyImport, name string, namespace python.StringDict) (python.Object, error)
func SetLazyAttributes(ctx python.Context, module python.Object, name string) error
func FindAndLoadLazySubmodule(ctx python.Context, name string) (*python.Module, error)

// Path and cache helpers (counterparts of _bootstrap_external.PathFinder,
// importlib.invalidate_caches and site.addsitedir).
func InvalidateCaches(ctx python.Context) error
func AddSiteDir(ctx python.Context, siteDir string) error

// Module creation (counterparts of _bootstrap.module_from_spec,
// _init_module_attrs and ModuleSpec).
func NewModule(store *python.ModuleStore, ctx python.Context, impl *python.ModuleImpl) (*python.Module, error)
func NewModuleWithSpec(store *python.ModuleStore, ctx python.Context,
    impl *python.ModuleImpl, spec *python.ModuleSpec) (*python.Module, error)
func NewModuleSpec(name string, loader, origin, loaderState, isPackage python.Object) *python.ModuleSpec

// Types moved with spec.go/loader.go/finder.go; these keep their current
// exported names: ModuleSpec, ModuleSpecType, SourceFileLoader,
// NewSourceFileLoader, SourceFileLoaderType, SourcelessFileLoader,
// NewSourcelessFileLoader, SourcelessFileLoaderType, FileFinder, FileFinderType.
```

`BuiltinImport` is the counterpart of `builtins.__import__` (the C builtin in
`Python/bltinmodule.c`); `ImportModuleLevelObject` is the counterpart of
`PyImport_ImportModuleLevelObject` and `_bootstrap.__import__`. In CPython the
C builtin and the Python bootstrap `__import__` are distinct objects (the
probe measures `builtins.__import__ is importlib._bootstrap.__import__` is
`False`), so both names remain, with a comment saying which layer each stands
for. `XImportModuleLevelObject` is a gpython-only legacy Go entry point; keep
it as a thin wrapper for existing callers and mark it deprecated, or remove it
if the refactor updates all callers (before the refactor
`internal/python/import.go:196` was its only caller; it is now at
`internal/importbootstrap/import.go`).

Core `internal/python` must expose these narrow hooks (it must not import
`importbootstrap`):

```go
// LazyResolver is the PEP 810 hook installed by
// internal/importbootstrap's init. GetAttrString uses IsLazyProxy and
// ReifyLazyImport to detect and resolve a LazyImport stored in a module
// dict; moduleGetattr uses TryLoadLazySubmodule before the PEP 562
// __getattr__ fallback. When LazyResolve is nil the core behaves as a
// context with no lazy resolution (no reification, no pending submodule
// load), preserving today's nil-safe path.
type LazyResolver interface {
    IsLazyProxy(o Object) bool
    ReifyLazyImport(ctx Context, proxy Object, name string, namespace StringDict) (Object, error)
    TryLoadLazySubmodule(ctx Context, m *Module, attr string) (Object, bool, error)
}
var LazyResolve LazyResolver

// ImportState holds the per-context state the pipeline owns. CPython keeps
// the same fields in PyInterpreterState.imports (Python/import.c:94-126):
// lazy_imports_mode, lazy_imports_filter, lazy_modules,
// lazy_pending_submodules and the resolving set.
type ImportState struct {
    LazyMode     string
    LazyFilter   Object
    LazyModules  *Set
    LazyPending  map[string]map[string]Object
    LazyResolving map[Object]bool
}
// ModuleStore.Import *ImportState, created by NewModuleStore.
```

The core also exports the store and registry operations the pipeline calls:
`ModuleStore.SetModule(name string, m *Module)`, `RemoveModule(name string)`,
`MoveSysModuleToEnd(name string)`, `LookupSysModule(name string) (Object,
bool)` (renaming the four unexported helpers at `module.go:695-725`), and the
registry lookups `LookupFrozenModule(name string) (FrozenModuleEntry, bool)`,
`LookupInittabImpl(name string) *ModuleImpl`,
`LookupEmbeddedSourceImpl(name string) *ModuleImpl` (already present as the
unexported `lookupFrozenModule`, `lookupInittabImpl`, `lookupEmbeddedSourceImpl`
at `module.go:166`, `:222`, `:243`). The embed mount registry keeps
`RegisterEmbeddedPath`, `EmbeddedLibPath`, `EmbeddedLibMarker`, `FindCarriedLib`
and the default-context builders in core; the finder needs one exported lookup
that returns the mount's `fs.FS`, its virtual root and the relative path, the
data currently returned by `lookupEmbeddedMount` (`embedfs.go:94-121`).

Pieces that stay in core, and why: the import cycle rule forbids
`internal/python` importing `internal/importbootstrap`, so anything core
compilation units reference must stay core or be reached through a hook:
- `Module`, `ModuleType`, `ModuleImpl`, `ModuleStore`, `Context`,
  `FrozenModuleEntry`, `InittabEntry` and the registries (core object model).
- `isNoneObject` (used by `annotations.go:36`, `function.go:133`,
  `property.go:40`) and `nonNilOrNone` stay unexported copies in core; the
  pipeline gets its own unexported copies.
- `LazyResolve` and `ImportState` (the hooks above).
- `embedfs.go` mount registry and `run.go`.

`internal/stdlib/imp` owns the `_imp` module table and methods, the frozen
helpers and the siphash code; its `init()` registers `_imp` and nothing else.
`internal/stdlib/frozenimportlib` owns the two frozen-bootstrap shim modules,
the minimal `abc`, `types`, `typing` modules, `shimFunction`,
`shimBoundFunction` and `_LoaderBasics`; its `init()` registers all of them.
Neither package's `init()` may run the other's registration.
`internal/stdlib/stdlib.go` adds the two blank imports next to the existing
`internal/importlib` blank import (`stdlib.go:24-39`), and `ModuleInit` calls
`importbootstrap.NewModule(ctx.Store(), ctx, impl)` (`stdlib.go:139`).

#### 4.4 Corrections to the draft brief

1. **`_PyImport_GetModuleAttr` does not exist in 3.15.2.** The brief names it
   as a C function to read. The tree has only `PyImport_ImportModuleAttr`
   (`Python/import.c:4901`) and `PyImport_ImportModuleAttrString`
   (`Python/import.c:4913`). The import architecture has no `_PyImport_`
   variant; gpython needs no counterpart beyond the pipeline's own tests.
2. **`ModuleStore.NewModule` is called from core, not only from the pipeline.**
   `module.go:212` (the `Inittab()` entry's `Init` closure) calls
   `NewModuleStore().NewModule(nil, impl)`. Moving `ModuleStore.NewModule` to
   `importbootstrap` creates an import cycle because core cannot import
   `importbootstrap`. The draft's "ModuleStore.NewModule moves to
   importbootstrap.NewModule; the stdlib context's ModuleInit calls it" is
   incomplete. The clean fix is: keep a core-internal module creation
   primitive (or keep `ModuleStore.NewModule` as the bare
   `PyModule_Create`-equivalent that builds from `ModuleImpl` without a spec),
   and have `importbootstrap.NewModule`/`NewModuleWithSpec` build the spec and
   call `_init_module_attrs`. Inittab's `Init` should then create the bare
   module directly, matching `struct _inittab`'s `PyObject *(*)(void)` init
   (`Include/cpython/import.h`, `PC/config.c:95`), which never sees a
   `ModuleSpec`. `internal/gpytest/{gpytest.go:142,runtests.go:62}` also call
   `ctx.Store().NewModule`; they are callers of the pipeline and should call
   `importbootstrap.NewModule` after the move, or the core method must remain.
3. **`ModuleSpec` and `ModuleSpecType` are language-level values as well as
   bootstrap classes.** Moving `spec.go` to `importbootstrap` matches CPython
   (`ModuleSpec` is defined in `_bootstrap.py:547`, not in C), but external
   type assertions such as `specObj.(*python.ModuleSpec)` in
   `internal/vm/import_opcode_test.go:562`, `internal/importlib/importlib_test.go:187`
   and `internal/python/embedfs_test.go:142` must move to
   `*importbootstrap.ModuleSpec` in the test commit, and `python.NewModuleSpec`
   callers (`internal/vm/import_opcode_test.go:280`, `:304`,
   `internal/python/import_pipeline_test.go:582`, `:618`) must follow. This is
   a compile-only change and should be listed in the report.
4. **Naming of the shims.** The draft puts `abc`, `types` and `typing` in
   `internal/stdlib/frozenimportlib`. CPython freezes `abc`
   (`Python/frozen.c:86`) but not `types` or `typing`; those two are source
   modules. `internal/stdlib/frozenimportlib` is therefore the gpython
   compatibility shim package, not literally the "frozen" set. Its doc comment
   should say so, and the module names it registers should stay `abc`,
   `types`, `typing`, `_frozen_importlib`, `_frozen_importlib_external`.
5. **The `_imp` package must not own the lazy change.** In CPython,
   `_imp._set_lazy_attributes` (`Python/import.c:5592`) is a thin call into
   `_PyImport_DiscardLazyModule` and `_PyImport_ClearLazySubmodule`, both in
   `import.c`. In gpython the equivalent clearing lives in
   `importbootstrap.SetLazyAttributes`; `internal/stdlib/imp`'s
   `_set_lazy_attributes` should delegate to that facade, not duplicate it.
6. **The draft calls the frozen bootstrap modules "the two Go bootstrap
   shims".** They are not fully shims of the frozen behaviour: `_frozen_importlib`
   in gpython exposes only seven functions (`__import__`, `_gcd_import`,
   `_find_spec`, `_resolve_name`, `module_from_spec`, `spec_from_loader`,
   `_exec`, `frozen_importlib.go:828-849`) while CPython's frozen
   `_bootstrap.py` has the whole algorithm. The package doc must state that the
   Go pipeline owns the algorithm and the shim exists for the names the
   carried 3.15 package reads. This is already recorded as a deviation at
   `frozen_importlib.go:25-29`.
7. **`builtins.__lazy_import__` is missing in gpython.** The draft's lazy hook
   list does not mention it. CPython exposes it (`Python/bltinmodule.c:292`)
   and `_PyEval_LazyImportName` (`Python/ceval.c:3131-3164`) calls it when the
   default is replaced. gpython has no such builtin (measured: both
   interpreters have `sys.get_lazy_imports*`, only CPython has
   `builtins.__lazy_import__`). That is a recorded deviation to keep, not a
   facade name.

### 5. Recorded deviations of gpython from CPython

Collected from `IMPLEMENTATION_PLAN.md` phases 10-16, 24, 27, 28, 30, 31, 32
and the code comments (`import.go:21-96`, `finder.go:13-51`, `lazy_import.go:7-42`,
`imp.go:13-29`, `frozen_importlib.go:22-57`, `internal/importlib/importlib.go:22-37`),
plus the measurements in section 6.

| Area | Deviation | Source |
|---|---|---|
| Locking | No per-module locks, no `_resolve_parents` ancestor order, no `_DeadlockError` tolerance; contexts are single-threaded. A module in `sys.modules` while initializing is returned directly, giving the same visible circular-import result. | `import.go:23-28`; phase 12, 13 |
| Audit | No `sys.audit("import", ...)` event, because `sys.audit` does not exist yet. | `import.go:30-31`; phase 13 |
| Frozen `__file__` | Frozen modules have no `__file__`; the `IMPORT_FROM` error says `(unknown location)` where CPython prints the source path. | `import.go:32-34`; phase 10, 12 |
| Error wording | The C fast-path texts (`package must be a string`, `__name__ must be a string`) are used, not the Python `_sanity_check` texts. | `import.go:35-38` |
| Warnings | No `DeprecationWarning` for `__package__ != __spec__.parent`, no `ImportWarning` for a package fallback, empty `sys.meta_path`, or an unsettable child attribute. | `import.go:39-44` |
| `IMPORT_FROM` shadowing | The stdlib-shadowing and non-stdlib "consider renaming" variants need `sys.stdlib_module_names` and `_PyModule_IsPossiblyShadowing`; not implemented. The three ordinary error shapes match. | `import.go:45-53`; phase 14 |
| `fromlist` conversion | `BuiltinImport` converts `fromlist` eagerly, so a non-iterable raises `TypeError` even for a non-package module; CPython only iterates it for a package. | `import.go:54-58` |
| `_imp` location | Before the fourth decision `_imp` was in `internal/python/imp.go`; it is now in `internal/stdlib/imp`. | `internal/importbootstrap/import.go`; fourth decision (code commit `8eeb0d7`) |
| Lazy `from` timing | A `from a import b` lazy projection is resolved at `IMPORT_FROM`, whereas CPython keeps a proxy until first use; final results match, intermediate `sys.modules`/`sys.lazy_modules` state differs. | `import.go:63-70`; phase 15 |
| Lazy diagnostics | No `import` declaration-location exception cause, no `ImportCycleError` (a cycle raises `ImportError`), no `-X lazy_imports` or `PYTHON_LAZY_IMPORTS`. | `import.go:67-70`; phase 15 |
| `sys.modules` keys | `sys.modules` is a `StringDict`: keys are strings only, and a non-Module value is refused with `TypeError` instead of being returned by the machinery. | `import.go:71-74` |
| Search fallback | Embedded callers fall back to the calling module's `__file__` directory when the meta path finds nothing; CPython searches only `sys.path`. | `import.go:75-79` |
| Carried importlib | importlib is carried CPython 3.15 source with virtual `/lib/python3.15/importlib/...` paths; `_bootstrap` and `_bootstrap_external` are Go shims. | `import.go:80-83`; `internal/importlib/importlib.go:22-37` |
| Bootstrap modules kind | `_frozen_importlib` and `_frozen_importlib_external` are registered in the inittab (builtin) in gpython, so they report origin `built-in` and `_imp.is_frozen("_frozen_importlib")` is `False`; CPython reports `frozen` and `True`. Measured in section 6. | `frozen_importlib.go:22-24`; measured |
| Shim surface | `_frozen_importlib` exposes only the seven names the 3.15 importlib source reads; `_frozen_importlib_external` exposes constants, loader/finder placeholders and helpers, with `PathFinder` resolved dynamically. | `frozen_importlib.go:25-34` |
| `module_from_spec` shim | The shim constructs a plain module and does not call a Go loader's `create_module`; the Go pipeline performs find/load/exec. | `frozen_importlib.go:35-37`; phase 13 |
| `abc`/`types`/`typing` | `abc` is a minimal builtin shim (`ABCMeta` aliased to `type`, no-op `register`), `types` and `typing` are minimal builtin shims, not the CPython source modules; `typing.Generic` etc. are absent. | `frozen_importlib.go:38-48`; phase 16, 27, 28 |
| `builtin_module_names` | The shim modules are in `sys.builtin_module_names` because they are inittab builtins; CPython frozen modules are not. | `frozen_importlib.go:49-50` |
| `source_to_code` | `importlib.abc.InspectLoader.source_to_code` passes `module=fullname`, which gpython's `compile()` does not accept yet. | `frozen_importlib.go:51-53` |
| `_imp` extensions | `extension_suffixes()` returns `[]`; `create_dynamic`/`exec_dynamic` are stubs; `find_frozen(withdata=True)` returns `bytes`, not a `memoryview`; `_override_multi_interp_extensions_check` always raises the main-interpreter RuntimeError; `_override_frozen_modules_for_tests` validates and ignores its value. | `imp.go:13-29` |
| `_imp.is_builtin` | Returns `1` for every inittab module, including `sys` and `builtins`; CPython returns `-1` for those. | `imp.go:258-264`; measured in section 6 |
| `_imp.get_frozen_object` | Unmarshals through the Context's `PrepareModuleImpl` (`internal/stdlib/marshal`), not CPython's marshal reader. | `imp.go:27-29` |
| FINDERS | `sys.path_hooks` has one entry (FileFinder); CPython also has `zipimport.zipimporter` first. `FileFinder` handles `.py` and `.pyc` only (no extension loader). | `finder.go:13-22` |
| Namespace packages | `__path__` is a plain list and the loader is `None`; CPython uses `_NamespacePath` and `NamespaceLoader`. | `finder.go:23-27` |
| `invalidate_caches` | No namespace epoch bump because there is no `_NamespacePath`. | `finder.go:28-30` |
| `site` / `.pth` | No `site` module yet; `.pth` processing runs in Go at context creation for `site-packages`/`dist-packages`, without printed warnings, `.start` files, or `sitecustomize`/`usercustomize` imports. | `finder.go:31-40`; `stdlib.go:80-103` |
| Custom loader `create_module` | The Go pipeline does not call a Python-level loader's `create_module`; a custom module returned by it is ignored (only `exec_module` is called). | `finder.go:41-45` |
| Embedded mounts | A registered mount is presented as a FileFinder over its virtual path, `.py` only, no bytecode cache written into the read-only mount. | `finder.go:46-51`; `embedfs.go:14-22` |
| `__main__` | gpython has no `-m`; every script/REPL `__main__` has `__spec__ = None` and `__package__ = None`. | `module.go:611-619` |
| Module `__builtins__`/`__doc__` | `initModuleAttrs` sets them from the loader, where CPython's shipped `_init_module_attrs` does not set either; the existing spec table requires this. | `module.go:553-565` |
| `_initializing` attribute | gpython's `ModuleSpec` has an `_initializing` attribute; CPython 3.15.3's ModuleSpec does not expose one (stored elsewhere). | `spec.go:44-48`; phase 10 |
| Lazy builtin | No `builtins.__lazy_import__`; `sys.*lazy_imports*` exist and default to `normal`. | measured in section 6 |
| importlib submodules | `readers.py`, `simple.py`, `resources/`, `metadata/` are not carried; phase 51. | `internal/importlib/gen_importlib.go:48-61` |

### 6. Verification probes

These are the probes and checks that must stay identical across the refactor.
The CPython probe uses normalized paths so both 3.15.2 and 3.15.3 produce the
same text; run it as:

```bash
SCRATCH=/home/bennie/.hermes/cache/scratch
$SCRATCH/cpyt/py3152/bin/python3.15 $SCRATCH/probe_import_arch_final.py > $SCRATCH/probe_final_3152.txt
/home/linuxbrew/.linuxbrew/bin/python3.15 $SCRATCH/probe_import_arch_final.py > $SCRATCH/probe_final_3153.txt
diff -u $SCRATCH/probe_final_3152.txt $SCRATCH/probe_final_3153.txt   # exit 0
```

Probe output (identical on 3.15.2 and 3.15.3, measured 2026-12-30):

```
meta_path: ['type', 'type', 'type']
path_hooks: ['type', 'function']
imp_in_builtins: True
abc_in_builtins: True
sys_in_builtins: True
dir_imp: __doc__ __loader__ __name__ __package__ __spec__ _fix_co_filename _frozen_module_names _override_frozen_modules_for_tests _override_multi_interp_extensions_check _set_lazy_attributes acquire_lock check_hash_based_pycs create_builtin create_dynamic exec_builtin exec_dynamic extension_suffixes find_frozen get_frozen_object init_frozen is_builtin is_frozen is_frozen_package lock_held pyc_magic_number_token release_lock source_hash
check_hash_based_pycs: default
is_builtin sys: -1
is_builtin builtins: -1
is_builtin _imp: 1
is_builtin _abc: 1
is_builtin math: 0
is_frozen _frozen_importlib: True
is_frozen importlib: False
is_frozen os: True
is_frozen abc: True
find_frozen _frozen_importlib: (None, False, 'importlib._bootstrap')
find_frozen importlib: None
find_frozen abc: (None, False, 'abc')
_imp_spec: _imp built-in False
SPEC ('_frozen_importlib', 'importlib._bootstrap', '_frozen_importlib', 'frozen', 'type', False, 'importlib/_bootstrap.py')
SPEC ('_frozen_importlib_external', 'importlib._bootstrap_external', '_frozen_importlib_external', 'frozen', 'type', False, 'importlib/_bootstrap_external.py')
SPEC ('importlib', 'importlib', 'importlib', 'importlib/__init__.py', 'SourceFileLoader', True, 'importlib/__init__.py')
SPEC ('importlib._bootstrap', 'importlib._bootstrap', '_frozen_importlib', 'frozen', 'type', False, 'importlib/_bootstrap.py')
SPEC ('importlib._bootstrap_external', 'importlib._bootstrap_external', '_frozen_importlib_external', 'frozen', 'type', False, 'importlib/_bootstrap_external.py')
SPEC ('_imp', '_imp', '_imp', 'built-in', 'type', False, 'NO_FILE')
SPEC ('abc', 'abc', 'abc', 'frozen', 'type', False, 'abc.py')
SPEC ('types', 'types', 'types', 'types.py', 'SourceFileLoader', True, 'types.py')
SPEC ('sys', 'sys', 'sys', 'built-in', 'type', False, 'NO_FILE')
SPEC ('builtins', 'builtins', 'builtins', 'built-in', 'type', False, 'NO_FILE')
bootstrap_is_frozen_mod: True
bootstrap_external_is_frozen_mod: True
bootstrap_file: importlib/_bootstrap.py
bootstrap_external_file: importlib/_bootstrap_external.py
bootstrap_loader: type FrozenImporter
importlib_loader: SourceFileLoader
type_dunder_import: builtin_function_or_method builtins __import__
bootstrap_dunder_import_is_builtin: False
frozen_has_location: False False
types_spec: types.py SourceFileLoader
abc_meta: ABCMeta
imp_doc: (Extremely) low-level import machinery bits as used by importlib.
```

The script used `os.path.relpath(origin, sys._stdlib_dir)` so the 3.15.2 and
3.15.3 installation prefixes do not change the output. The earlier unnormalized
probe (`/home/bennie/.hermes/cache/scratch/probe_import_arch.py`) differed
only in those prefixes and the version line, which is why the final probe
normalizes paths and omits the version.

Measured gpython comparison (`bin/gpython` from HEAD `8ceff31` against the
3.15.2 oracle) for the same facts:

```
$ bin/gpython /home/bennie/.hermes/cache/scratch/smoke_gp_import.py
meta_path: ['type', 'type', 'type']
hooks_len: 1
imp_is_builtin_sys: 1
imp_is_builtin_imp: 1
imp_is_frozen_bootstrap: False
frozen_name: importlib._bootstrap
frozen_external_name: importlib._bootstrap_external
importlib_name: importlib
importlib_loader: SourceFileLoader
frozen_loader: type
spec_origin_imp: built-in False
spec_origin_frozen: built-in False
imp_has_source_hash: True
imp_has_lazy: True

$ cpyt/py3152/bin/python3.15 .../smoke_gp_import.py
meta_path: ['type', 'type', 'type']
hooks_len: 2
imp_is_builtin_sys: -1
imp_is_builtin_imp: 1
imp_is_frozen_bootstrap: True
frozen_name: importlib._bootstrap
frozen_external_name: importlib._bootstrap_external
importlib_name: importlib
importlib_loader: SourceFileLoader
frozen_loader: type
spec_origin_imp: built-in False
spec_origin_frozen: frozen False
imp_has_source_hash: True
imp_has_lazy: True
```

These differences (`hooks_len` 1 vs 2, `is_builtin("sys")` 1 vs -1,
`is_frozen("_frozen_importlib")` False vs True, frozen spec origin `built-in`
vs `frozen`) are the recorded deviations above; the refactor moves the code
and must keep them unchanged, not "fix" them in the refactor commit.

The lazy builtin probe:

```
$ bin/gpython .../probe_lazy_builtins.py        $ cpyt/.../python3.15 .../probe_lazy_builtins.py
has_dunder_lazy_import: False                   has_dunder_lazy_import: True
lazy_functions: ['get_lazy_imports', 'set_lazy_imports', 'get_lazy_imports_filter', 'set_lazy_imports_filter']
default_mode: normal                            default_mode: normal
```

#### 6.1 Go and Python tests that must stay identical

Go tests in `internal/python` that exercise the pipeline and move with it:

- `import_pipeline_test.go`: `TestImportPipelineErrorTexts`,
  `TestImportReturnValueRule`, `TestFromlistRules`,
  `TestSysModulesCacheAndFailureRemoval`, `TestPackageCalculation`,
  `TestImportModuleEntryPointAgrees`.
- `meta_path_test.go`: `TestMetaPathOrderAndFindSpecArgs`,
  `TestPathFinderHooksAndImporterCache`, `TestPthProcessing`,
  `TestScriptSysPath`, `TestSourcelessLoaderAndCustomLoader`,
  `TestInvalidateCaches`.
- `lazy_import_test.go`: `TestLazyImportTypeAndDecision`,
  `TestSysLazyImportValidation`, `TestLazyImportFilter`,
  `TestLazyImportFromResolutionAndBinding`,
  `TestLazySubmoduleRegistrationAndBinding`,
  `TestFindAndLoadLazySubmodule`.
- `lazy_import_syntax_test.go`, `lazy_import_syntax_runtime_test.go`,
  `spec_test.go` (`TestModuleSpec*`, `TestLoader*`, `TestInitModuleAttrsBranches`,
  `TestInittabAndFrozenTable`, `TestNewModule*`, `TestPerContextModuleIsolation`),
  and the embedded-fs tests that drive the finder/loader
  (`embedfs_test.go`, `embedfs_internal_test.go`), as the brief's test section
  requires to be decided by their compiled dependencies.

Python test scripts under `internal/pytypes/tests/` that must keep their output
or golden: `import_pipeline.py` (compared against the CPython 3.15.2 oracle by
the Go test), `importlib_315.py`, `import_opcodes.py`, `lazy_import.py`,
`lazy_import_syntax.py` (golden `lazy_import_syntax_golden.txt`), plus
`libtest.py` which the embedded-directory fallback imports. `TestPy` runs every
`.py` under `tests/` (`internal/pytypes/py_test.go:13-14`).

`internal/importlib/importlib_test.go` checks the carried package's spec
origin and `__file__` (`:171-190`) and must be updated only for the
`ModuleSpec` type location if that moves.

#### 6.2 Carried `Lib/test/test_importlib` inventory

The repository carries CPython v3.15.2's `Lib/test/test_importlib` verbatim
(98 files, `git log -- Lib/test/test_importlib` shows the carry commit
`019b5d4`; `diff -rq` against the 3.15.2 tarball is empty). Its layers:

| Path | Files | What it exercises |
|---|---|---|
| `builtin/` | `test_finder.py`, `test_loader.py` | `BuiltinImporter` (`_bootstrap.py:892`), inittab lookup, `_imp.is_builtin` and `_imp.create_builtin`. |
| `frozen/` | `test_finder.py`, `test_loader.py` | `FrozenImporter` (`_bootstrap.py:942`), `_imp.find_frozen`, `_imp.get_frozen_object`, frozen aliases. |
| `import_/` | `test_api.py`, `test_caching.py`, `test_fromlist.py`, `test_helpers.py`, `test___loader__.py`, `test_meta_path.py`, `test___package__.py`, `test_packages.py`, `test_path.py`, `test_relative_imports.py` | `_gcd_import`, `_find_and_load`, `_find_spec`, meta path, `sys.modules`, fromlist, `__package__`, relative names, `__import__` and `import_module` API. |
| `source/` | `test_case_sensitivity.py`, `test_file_loader.py`, `test_finder.py`, `test_path_hook.py`, `test_source_encoding.py` | `PathFinder`, `FileFinder`, `SourceFileLoader`, `.pyc` caching and encodings. |
| `extension/` | `test_case_sensitivity.py`, `test_finder.py`, `test_loader.py`, `test_path_hook.py`, `_test_nonmodule_cases.py` | `ExtensionFileLoader` and `dlopen`; not applicable to gpython's extension-less port. |
| `test_abc.py`, `test_api.py`, `test_discover.py`, `test_lazy.py`, `test_locks.py`, `test_namespace_pkgs.py`, `test_pkg_import.py`, `test_spec.py`, `test_threaded_import.py`, `test_util.py`, `test_windows.py` | 11 top-level modules | ABCs, public API, discovery, PEP 810 lazy imports, the 3.15 lock model, namespace packages, `ModuleSpec`, threading, utilities, Windows-only paths. |
| `resources/`, `metadata/` | 26 files plus data | `importlib.resources` and `importlib.metadata`; gpython does not carry those modules yet (`internal/importlib/gen_importlib.go:48-61`). |

None of these tests can run under gpython today. Every path enters through
`Lib/test/test_importlib/__init__.py`, which imports `test.support`, which
imports `annotationlib`, which imports `ast`, which imports the missing `_ast`
builtin. Measured:

```
$ cd /home/bennie/Desktop/ansible/gpython
$ ./bin/gpython Lib/test/test_importlib/import_/test_meta_path.py
Traceback (most recent call last):
  File ".../Lib/test/test_importlib/import_/test_meta_path.py", line 1, in <module>
  File "/lib/python3.15/test/test_importlib/__init__.py", line 2, in <module>
  File "/lib/python3.15/test/support/__init__.py", line 6, in <module>
  File "/lib/python3.15/annotationlib.py", line 3, in <module>
  File "/lib/python3.15/ast.py", line 23, in <module>
ModuleNotFoundError: "No module named '_ast'"
```

The same failure occurs for `test_spec.py` (measured). The inventory is
therefore "carried but not runnable"; the Go tests in section 6.1 are the
executable coverage the refactor must preserve.

#### 6.3 Smoke probes for the refactor

After `make build`, these must produce identical results before and after the
move (the first four compare with the oracle where no deviation is recorded):

```bash
bin/gpython -c 'import importlib'                               # not supported; use a script file
printf 'import importlib\nprint(importlib.__name__, type(importlib.__loader__).__name__)\n' > /tmp/p.py
bin/gpython /tmp/p.py
printf 'import _imp\nprint(_imp.is_builtin("_imp"), hasattr(_imp, "_set_lazy_attributes"))\n' > /tmp/p.py
bin/gpython /tmp/p.py
printf 'import _frozen_importlib, _frozen_importlib_external\nprint(_frozen_importlib.__name__, _frozen_importlib_external.__name__)\n' > /tmp/p.py
bin/gpython /tmp/p.py
printf 'import sys\nprint([type(f).__name__ for f in sys.meta_path], len(sys.path_hooks))\n' > /tmp/p.py
bin/gpython /tmp/p.py
```

Expected gpython output (HEAD `8ceff31`):
`importlib SourceFileLoader`; `1 True`;
`importlib._bootstrap importlib._bootstrap_external`;
`['type', 'type', 'type'] 1`.

Also: `importlib.util.find_spec('sys')` (returns `ModuleSpec(name='sys',
loader=<class '_frozen_importlib.BuiltinImporter'>, origin='built-in')`),
`python3.15`-compared `lazy_import_syntax.py` golden, `tstrings.py` and
`utf8_default.py` goldens, and the `cmd/freezemodule` frozen-module test. The
`bin/gpython` CLI takes a script file, not `-c` (measured: `-c` reports
`flag provided but not defined: -c`), so scripts are written to a file as
above.

## Verification

1. Read `Python/import.c` and confirm the `_imp` table in section 1.2 matches
   `imp_methods` (`Python/import.c:5609-5630`) and `imp_module_exec`
   (`Python/import.c:5634-5649`): 20 functions, two constants, one doc string.
2. Confirm section 1.3 by the probe in section 6: on both 3.15.2 and 3.15.3
   `bootstrap_is_frozen_mod: True`, `bootstrap_loader: type FrozenImporter`,
   and `bootstrap_file: importlib/_bootstrap.py`.
3. Confirm section 2's error texts by running the existing `import_pipeline`
   tests (`internal/importbootstrap/import_pipeline_test.go` and
   `internal/pytypes/tests/import_pipeline.py`) against the oracle; they are
   the executable form of the table in 2.1 and 2.6.
4. Confirm the boundary in section 4 by checking the target dependency edges:
   `go list -deps ./internal/pytypes` must contain only
   `internal/pytypes` among the module's internal packages, `go list -deps
   ./internal/python` must import only `internal/pytypes` among internal
   packages, and `go list -deps ./internal/importbootstrap` must contain only
   `internal/python` and `internal/pytypes` among the module's internal
   packages. `internal/stdlib/imp` and `internal/stdlib/frozenimportlib` import
   `internal/importbootstrap` and `internal/pytypes`.
5. Confirm section 6.2: `diff -rq Lib/test/test_importlib
   <tarball>/Lib/test/test_importlib` is empty, and running the package under
   `bin/gpython` fails at `_ast` exactly as measured, which is the baseline
   for any future `unittest`/`_ast` work.
6. Confirm section 6.3 after the refactor: the four script probes and the
   tests listed in 6.1 keep their current output. A change in the measured
   gpython-vs-CPython deviations (section 6) is a behaviour change and needs
   its own test and justification, not a refactor commit.
