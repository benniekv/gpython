# 01 - Scope and Baseline (gpython → Python 3.15)

## Overview

This spec set defines the work to upgrade **gpython**, a Python 3.4-era interpreter
written in Go, to Python 3.15 semantics, and to re-implement CPython's module system
in Go.

Two independent bodies of work live in this tree:

1. **The language and library upgrade** (`02-language-upgrade/`). Every syntax
   feature, every stdlib module and every behaviour change between Python 3.4 and
   Python 3.15, with the PEP that introduced it.
2. **The module system re-implementation** (`01-module-system/`). The import
   machinery, the module object model, and the full inventory of CPython's
   C-implemented modules, specified at the level of detail needed to write a Go
   equivalent.

This file establishes the baseline: what gpython is today, what Python 3.15
requires, and how the two are measured against each other.

## Sources

- `https://github.com/python/cpython/tree/v3.15.2` - the CPython 3.15.2 source tree.
  This is the authoritative reference for the entire spec set. Fetched via the
  GitHub tree API on 2026-11-18: 6141 entries, `truncated: false`.
- `https://raw.githubusercontent.com/python/cpython/v3.15.2/Include/patchlevel.h` -
  the version constants.
- `https://raw.githubusercontent.com/python/cpython/v3.15.2/Modules/Setup.bootstrap.in` -
  the always-static builtin module list.
- `https://raw.githubusercontent.com/python/cpython/v3.15.2/Modules/Setup.stdlib.in` -
  the full C extension build list.
- `https://api.github.com/repos/python/cpython/tags` - the tag list, used to pin
  the reference release.
- The gpython checkout at `/home/bennie/Desktop/ansible/gpython`, at commit
  `8c979bc` (branch `main`).
- Live `sys.builtin_module_names` from CPython 3.14.9, used only as a cross-check
  of the 3.15 source lists. Where 3.14 and 3.15 differ, the 3.15.2 source wins.

## Spec

### The reference release

Python 3.15 is **final**. The reference for this spec set is **CPython 3.15.2**.

Verified from `Include/patchlevel.h` at tag `v3.15.2`:

```c
#define PY_MAJOR_VERSION        3
#define PY_MINOR_VERSION        15
#define PY_MICRO_VERSION        2
#define PY_RELEASE_LEVEL        PY_RELEASE_LEVEL_FINAL
#define PY_RELEASE_SERIAL       0
#define PY_VERSION              "3.15.2"
```

`PY_RELEASE_LEVEL_FINAL` is `0xF`. The release is not an alpha, beta or RC.

**The `main` branch is ahead of the release.** `main` reports
`PY_VERSION "3.16.0a2+dev"` with `PY_RELEASE_LEVEL_ALPHA`. Every source citation
in this spec set therefore pins the `v3.15.2` tag. Do not cite `main` for
3.15 behaviour.

Tag list evidence for the 3.15 series (from the GitHub tags API):
`v3.15.0a1` … `v3.15.0a8`, `v3.15.0b1` … `v3.15.0b4`, `v3.15.0rc1` … `v3.15.0rc3`,
`v3.15.0`, `v3.15.1`, `v3.15.2`.

### The gpython baseline

gpython at `8c979bc` implements **Python 3.4** semantics. Its own `README.md`
states it "parses all the code in the Python 3.4 distribution".

Measured package layout:

| Package | Role | Internal imports (non-test) |
|---|---|---|
| `internal/pytypes/` | Python object model: types, values, exceptions, callables/descriptors, frames, protocol/arithmetic, module object model and registries (`Module`, `ModuleStore`, `ModuleImpl`, `ImportState`, `LazyResolve` hook), `Context` and compile modes (`context.go`), typing objects, annotations, the generated str predicate tables | none (leaf, Go standard library only) |
| `internal/python/` | Interpreter startup layer: sys.path discovery and runner half of `run.go` (`ContextOpts`, `DefaultContextOpts*`, `FindCarriedLib`, `UserSitePackages`, `RunFile`/`RunSrc`/`RunCode`, `NewContext`/`Compile`/`InputHook` variables), embedding mounts (`embedfs.go`) | `internal/pytypes` |
| `internal/importbootstrap/` | Go import pipeline (counterpart of CPython 3.15's `_bootstrap`/`_bootstrap_external` and the `Python/import.c` algorithm): import entry points, finders, loaders, `ModuleSpec`, PEP 810 lazy runtime, facade and `LazyResolve` hook | `internal/pytypes`, `internal/python` |
| `internal/stdlib/imp/` | Go shim for the `_imp` builtin module (module table, frozen/builtin helpers, siphash) | `internal/importbootstrap`, `internal/pytypes` |
| `internal/stdlib/frozenimportlib/` | Go shims for `_frozen_importlib`, `_frozen_importlib_external` and the minimal `abc`, `types`, `typing` modules | `internal/importbootstrap`, `internal/pytypes` |
| `internal/pycodec/` | Process-wide UTF-8 mode and encoding defaults | none (leaf, below the core) |
| `internal/pyio/` | File object and text-mode transcoding | `internal/pytypes`, `internal/pycodec` |
| `internal/pyrange/` | `range` object and iterator | `internal/pytypes` |
| `internal/pyexec/` | Generators, coroutines, async generators and awaitables | `internal/pytypes` |
| `internal/pyformat/` | `format(value, format_spec)` helper | `internal/pytypes` |
| `internal/pyutil/` | Value conversion helpers | `internal/pytypes` |
| `internal/pyintrospect/` | `dir()` attribute listing | `internal/pytypes` |
| `internal/stdlib/unicodedata/` | Unicode 17.0.0 tables (phase 59); leaf with no consumer below phase 59 | none (leaf) |
| `internal/stdlib/templatelib/` | PEP 750 `Template`/`Interpolation` objects and the `string.templatelib` shim | `internal/pytypes` |
| `ast/` | AST node types, walker, dumper | `pytypes` |
| `internal/parser/` | Hand-written lexer plus goyacc grammar (`grammar.y`) | `pytypes` |
| `internal/symtable/` | Symbol table construction and scope analysis | `ast`, `parser`, `pytypes` |
| `internal/vm/` | The virtual machine, opcodes, evaluator | `importbootstrap`, `pytypes`, `python`, `pyexec`, `pyformat`, `pyintrospect`, `pyrange`, `internal/stdlib/templatelib` |
| `internal/compile/` | AST to bytecode compiler, instruction set | `ast`, `parser`, `symtable`, `pytypes`, `python`, `vm` |
| `internal/stdlib/` | Python standard modules; `builtin` also holds the iterator objects (`call_iterator.go`, `enumerate.go`, `filter.go`, `map.go`, `zip.go`); blank-imports the two bootstrap shim packages | `compile`, `pytypes`, `python`, `pycodec`, `pyexec`, `pyio`, `pyrange`, `importbootstrap`, `importlib`, `vm` |
| `internal/repl/` | Terminal REPL (`internal/repl/cli`) and web REPL (`cmd/web`) | `python`, `pytypes`, `stdlib`, `vm` |
| `internal/gpytest/` | Test harness running Python files against golden output (merged from the former pytest package) | `compile`, `python`, `pytypes`, `pyio`, `stdlib`, `importbootstrap` |
| `internal/importlib/` | Import machinery | `pytypes` |

`internal/pytypes` is the base package: it is the object model and imports only
the Go standard library, no internal package. `internal/pycodec` and
`internal/stdlib/unicodedata` are leaves too; `unicodedata` has no consumer
below phase 59 after the str tables moved to `internal/pytypes`.
`internal/python` is the startup layer and imports `internal/pytypes`. The
other `internal/py*` packages import `internal/pytypes`. `internal/importbootstrap`
is the Go import pipeline and imports `internal/pytypes` and `internal/python`;
the two bootstrap shim packages `internal/stdlib/imp` and
`internal/stdlib/frozenimportlib` import `internal/importbootstrap` and
`internal/pytypes`. `ast` and `parser` both import `internal/pytypes` (for
`pytypes.String` and friends), not the reverse. The measured 48-file strongly
connected object model is why `internal/pytypes` stays one package. Code
implementing a stdlib module lives under `internal/stdlib/` beside that module;
runtime/language code lives under `internal/pytypes`, `internal/python` or a
`internal/py*` package; the import pipeline lives in `internal/importbootstrap`.
The fourth decision of 2026-12-30 moved the pipeline out of `internal/python`
and the `_imp`/`_frozen_importlib` shims to `internal/stdlib`; the fifth
decision moved the object model and str tables to `internal/pytypes` and left
the startup layer and embed mount registry in `internal/python`.

### The gpython stdlib today

gpython ships **11** stdlib modules. Measured from `internal/stdlib/` at `8c979bc`:

| Module | C counterpart | gpython status |
|---|---|---|
| `array` | `Modules/arraymodule.c` | present |
| `binascii` | `Modules/binascii.c` | present |
| `builtin` | `Python/bltinmodule.c` | present |
| `glob` | pure Python (`Lib/glob.py`) | present |
| `marshal` | `Python/marshal.c` | present |
| `math` | `Modules/mathmodule.c` | present |
| `os` | `Modules/posixmodule.c` | present |
| `string` | `Modules/stringmodule.c` (removed in 3.12) | present |
| `sys` | `Python/sysmodule.c` | present |
| `tempfile` | pure Python (`Lib/tempfile.py`) | present |
| `time` | `Modules/timemodule.c` | present |

Python 3.15 has **206** top-level importable names: **150** `Lib/*.py`
modules plus **56** packages (a directory containing an `__init__.py`),
measured from the 3.15.2 tree and excluding `Lib/test/` and `Lib/lib2to3/`.

Of gpython's 11 modules, only **4** are the same module in CPython
(`glob`, `os`, `string`, `tempfile`). The other seven (`array`, `binascii`,
`builtins`, `marshal`, `math`, `sys`, `time`) are implemented in CPython as C
extension modules, so they are present under the same name.

**The gap is therefore 202 top-level modules and packages**: 184 pure Python
in CPython, and 18 that have a C accelerator needing a Go implementation.

### The size of the gap

Three independent measures of "how far behind is gpython":

| Measure | gpython | Python 3.15 | Ratio |
|---|---|---|---|
| Stdlib modules | 11 | 206 (150 `.py` + 56 packages) | ~19× |
| C extension modules | 0 (all are Go re-implementations) | 107 (27 always-static + 80 buildable) | n/a |
| Language target | 3.4 | 3.15 | 11 minor versions |

The "11 minor versions" figure is the misleading one. Python's minor releases are
not uniformly sized. The gap that matters is concentrated in 3.12, 3.13, 3.14 and
3.15, which between them changed the parser (PEG), the typing system (PEP 695),
the annotation evaluation model (PEP 649/749), the f-string grammar (PEP 701), the
REPL (PEP 701/642), the free-threading model (PEP 703) and the JIT (PEP 744).

### The three workstreams

The upgrade splits into three workstreams that can proceed in parallel. This is
the organising structure of the whole spec set.

| Workstream | Spec directory | Deliverable | Size |
|---|---|---|---|
| **A. Language and stdlib** | `02-language-upgrade/` | Parser for the 3.15 grammar, compiler for the 3.15 semantics, the missing stdlib modules | Large |
| **B. Module system** | `01-module-system/` | Go re-implementation of CPython's import machinery, module object model and finder/loader protocols | Large |
| **C. C-module inventory** | `03-c-modules/` | The complete inventory of CPython's C modules, with the Go-portability assessment for each | Medium (mostly reference) |

**Workstream B is a prerequisite for Workstream A.** A Python 3.15 stdlib cannot be
loaded by a 3.4-era import system. The modern stdlib uses `importlib.resources` as
a package, `annotationlib`, lazy imports, and `__getattr__` module hooks. A
3.4-era importer breaks on all four.

**Workstream C constrains Workstream A's stdlib work.** The C inventory tells you
which stdlib modules are "easy" (pure Python, port directly) and which need a C
library port or a Go-native substitute. `decimal` needs libmpdec. `sqlite3` needs
SQLite. `xml` needs expat. `ctypes` needs libffi. `ssl` needs OpenSSL.

### The reference pin

Every source citation in this spec set uses one of:

```
https://raw.githubusercontent.com/python/cpython/v3.15.2/<path>
https://github.com/python/cpython/blob/v3.15.2/<path>
```

When a path is cited, it is a path that was fetched and read. When a claim is
marked **unverified**, it was not confirmed against the 3.15.2 source.

### The 3.15 vs main distinction

CPython `main` at the time of writing is 3.16.0a2+dev. The 3.15 series has
maintenance releases after 3.15.2 may exist. This spec set targets 3.15.2 because
it is a tagged, final, immutable release. A later patch release would change only
bug fixes, not the module inventory or the language semantics documented here.

## Verification

A future implementer proves this baseline is still accurate with these checks.

**1. Confirm the reference release.**

```bash
curl -s https://raw.githubusercontent.com/python/cpython/v3.15.2/Include/patchlevel.h \
  | grep -E "PY_(MAJOR|MINOR|MICRO)_VERSION|PY_VERSION "
```

Expect `PY_VERSION "3.15.2"` and `PY_RELEASE_LEVEL PY_RELEASE_LEVEL_FINAL`.

**2. Confirm the gpython stdlib inventory is still 11 modules.**

```bash
cd /home/bennie/Desktop/ansible/gpython
ls internal/stdlib/ | grep -v '^stdlib.go$' | grep -v '\.go$' | sort
```

Expect exactly: `array`, `binascii`, `builtin`, `glob`, `marshal`, `math`, `os`,
`string`, `sys`, `tempfile`, `time`.

**2b. Confirm the 3.15.2 top-level name count is 206.**

```bash
curl -s "https://api.github.com/repos/python/cpython/git/trees/v3.15.2?recursive=1" \
  > /tmp/tree.json
python3 - <<'EOF'
import json
d = json.load(open('/tmp/tree.json'))
blobs = {t['path'] for t in d['tree'] if t['type'] == 'blob'}
dirs   = {t['path'] for t in d['tree'] if t['type'] == 'tree'}
top_py = {p[4:-3] for p in blobs
          if p.startswith('Lib/') and p.count('/') == 1 and p.endswith('.py')}
pkgs   = {p[4:] for p in dirs
          if p.startswith('Lib/') and f'{p}/__init__.py' in blobs
          and not p[4:].startswith(('test', 'lib2to3'))
          and '__pycache__' not in p}
print('top-level .py:', len(top_py), ' packages:', len(pkgs),
      ' total:', len(top_py | pkgs))
EOF
```

Expect `top-level .py: 150  packages: 56  total: 206`.

**3. Confirm the gpython dependency graph has not changed.**

```bash
cd /home/bennie/Desktop/ansible/gpython
for f in $(find . -name "*.go" -not -name "*_test.go" -not -path "./internal/gpytest/*"); do
  grep -o "go-python/gpython/[a-z]*" "$f" 2>/dev/null
done | sort | uniq -c | sort -rn
```

Expect `python` to be the most-imported package (30 references) and `python` itself to
import no internal package.

**4. Confirm the C module counts.**

```bash
curl -s "https://api.github.com/repos/python/cpython/git/trees/v3.15.2?recursive=1" \
  | python3 -c "
import json,sys
d=json.load(sys.stdin)
p=[t['path'] for t in d['tree'] if t['type']=='blob']
print('Modules/ root .c:', len([x for x in p if x.startswith('Modules/') and x.count('/')==1 and x.endswith('.c')]))
print('Lib/ top .py    :', len([x for x in p if x.startswith('Lib/') and x.count('/')==1 and x.endswith('.py')]))
"
```

Expect `Modules/ root .c: 101` and `Lib/ top .py: 150`.

**5. Confirm the always-static builtin list.**

```bash
curl -s https://raw.githubusercontent.com/python/cpython/v3.15.2/Modules/Setup.bootstrap.in \
  | grep -vE '^\s*#|^\s*$|^\*' | awk '{print $1}' | sort
```

Expect 27 module names, each of which must be present in
`sys.builtin_module_names` on a real build.
