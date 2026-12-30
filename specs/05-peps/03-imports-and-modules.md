# 03 - Import system and module PEPs

## Overview

The 11 PEPs in group **I** define the import system, the module object, module
startup and lazy imports. They are the oldest obligations in the tree: PEP 302
dates from 2003 and is still the finder/loader protocol, PEP 451 (2014) added
`ModuleSpec`, and PEP 810 (3.15) adds explicit lazy imports. The detailed
specification is `01-module-system/`, which reads CPython v3.15.2's
`Lib/importlib`, `Python/import.c` and `Grammar/python.gram`.

## Sources

- `specs/01-module-system/01-import-pipeline.md`
- `specs/01-module-system/02-module-object-model.md`
- `specs/01-module-system/03-import-bytecodes.md`
- `specs/05-peps/06-register.md`
- `https://peps.python.org/pep-0451/`, `pep-0420/`, `pep-0810/` (checked
  2026-12-30 against the index).

## Spec

### The requirement table

| PEP | Requirement for gpython | Detailed spec | Phase | Test |
|---:|---|---|---|---|
| 302 | Finders and loaders: `find_spec`/`find_module` on `sys.meta_path` and path hooks, loader methods `load_module`/`create_module`/`exec_module`; superseded in practice by 451 for specs, but its protocol is what `sys.meta_path` uses. | `01-import-pipeline.md` | 13 | `internal/pytypes/tests/import_pipeline.py`, `meta_path_test.go` |
| 328 | `import a.b` binds the top-level name; relative imports need a package; `from . import x`. | `01-import-pipeline.md` | 12, 14 | `internal/pytypes/tests/import_pipeline.py` |
| 338 | `python -m module` executes the module as `__main__` via runpy semantics (`__spec__`, `__package__` set). | `01-import-pipeline.md` | 12 | Go unit test in `internal/python/` |
| 366 | `__main__.__package__` is `""` when run as a script, so relative imports from `-m` work and from a script raise. | `01-import-pipeline.md` | 12 | `internal/pytypes/tests/import_pipeline.py` |
| 420 | Implicit namespace packages: a directory without `__init__.py` is a namespace portion, `__path__` is a `_NamespacePath`, `spec.origin is None`, `spec.submodule_search_locations` is the list of portions. | `01-import-pipeline.md` | 13, 16 | `internal/pytypes/tests/import_pipeline.py`, `internal/pytypes/tests/module_spec.py` |
| 451 | `ModuleSpec` is the type of `__spec__`; `module_from_spec`, `spec_from_loader`, `spec_from_file_location`, `has_location`, `cached`, `parent`, `loader_state`; a module's `__spec__`, `__loader__`, `__package__`, `__file__`, `__path__` are set from it. | `02-module-object-model.md` | 10, 12, 16 | `internal/python/spec_test.go`, `internal/pytypes/tests/module_spec.py` |
| 489 | Multi-phase extension module initialisation (`PyModuleDef_Slot`, `create_module`/`exec_module` for C extensions). gpython has no C extensions; PEP 489's *Python-visible* part (`create_module` returning a module object, `exec_module` mutating it) is required for Python loaders. | `02-module-object-model.md` | 13 | `meta_path_test.go` |
| 552 | Deterministic bytecode caches (hash-based `.pyc`). gpython recognises `.pyc` in the finder suffix list but writes no bytecode cache and leaves `spec.cached` as `None` (recorded in `internal/importbootstrap/finder.go`). Deviation, tested as such. | `01-import-pipeline.md` | recorded in 13 | deviation test |
| 562 | Module-level `__getattr__` and `__dir__` (PEP 562). | `02-module-object-model.md` | 11 | `internal/pytypes/tests/module_getattr.py` |
| 810 | Explicit lazy imports: the `lazy` soft keyword, `Import.is_lazy`, `LazyImport` objects in `sys.lazy_modules`, reification on first attribute access. | `03-import-bytecodes.md`, `03-web-research-language-semantics.md` | 15, 32 | `internal/vm/tests/lazy_import.py` |
| 829 | `.start` package startup files: an entry-point specification (`pkg.mod:callable`) in a `.start` file next to a `.pth` file replaces the `import` lines of that `.pth`; `sys.path` extension of `.pth` is retained; until 3.17 import lines in `.pth` stay active unless a matching `.start` exists. | `01-import-pipeline.md` (the `.pth` rules) | not named; the `.pth` base is phase 13 | difftest case with a `site-packages` fixture |

### Phase coverage

- Phases 10 to 16 built the module object model, the pipeline, meta path and
  path finders, the import bytecodes and the 3.15 importlib bootstrap. PEP 562
  landed in phase 11, PEP 810's runtime in phase 15 and its syntax in phase 32.
- PEP 829 is not named by a phase. It extends the `.pth` processing phase 13
  landed; the natural home is phase 74 (runtime support modules) or a small
  addition to phase 13. It is listed as an open obligation here.
- PEP 552 is a recorded deviation, not an open item: gpython has no bytecode
  cache, so `spec.cached` is `None` and every import compiles the source. The
  deviation is tested by asserting that behaviour.
- The importlib package itself is CPython source carried by phase 16
  (`internal/importlib/sources.go`); phase 51 adds `importlib.resources` and
  `importlib.metadata`.

### Verification

- `go test -tags=ci ./internal/pytypes/ ./internal/python/ ./internal/importbootstrap/ ./internal/stdlib/`: the import pipeline, spec, meta path and
  loader unit tests.
- `make difftest`: `internal/pytypes/tests/import_pipeline.py`, `internal/pytypes/tests/module_spec.py`,
  `internal/pytypes/tests/module_getattr.py`, `internal/vm/tests/lazy_import.py` and the
  `importlib_315.py` case added by phase 16.
- The phase 16 probe compares `importlib.__spec__` with `python3.15`; the same
  style of probe is the exit check for PEP 829 and any later import change.
