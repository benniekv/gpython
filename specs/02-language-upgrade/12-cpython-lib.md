# 12 - The CPython Lib Tree

## Overview

**Decision (2026-12-30).** gpython carries CPython **v3.15.2**'s `Lib/` tree at
the repository root as `Lib/`, with one rule:

> `Lib/` carries only Python standard-library modules that are not Go
> libraries. A module implemented in Go lives in `internal/` (or `py/` for the
> interpreter core) and must not be duplicated in `Lib/`.

The carried files are byte-identical to the archive. They are the input to the
standard-library work of Part F: a pure-Python module is loaded and compiled by
gpython's own parser and compiler instead of being reimplemented in Go.

This file records the carried tree, the exclusions, the Go-provided module
table, the C-dependency inventory, the migration rules for Python files that
import C extensions, and the proposed next phase (after the Go pegen phases
87-92) that routes those C dependencies to Go code in this project. The
`Lib/test` is carried from the same archive (the CPython v3.15.2 test suite,
the oracle the `specs/04-cpython-testing/` phases recreate); the migration
phase does not migrate it.

## Sources

The source is the official CPython **v3.15.2** tag archive, fetched on
**2026-12-30** into the session scratch space:

| Item | Value |
|---|---|
| Tag | `v3.15.2` |
| Archive URL | `https://codeload.github.com/python/cpython/tar.gz/refs/tags/v3.15.2` |
| sha256 | `4e35a9145e728fa51c4950d3fe490c419dc1587c7ea21757a50cb5f393762893` |
| Archive size | 36,519,230 bytes |
| Archive prefix | `cpython-3.15.2/` |
| Fetch date | 2026-12-30 (UTC) |
| Archive `Lib/` before exclusions | 2,643 files, 242 directories (including `Lib`), 58 MB on disk |
| Carried tree after exclusions | 2,608 files (2,026 `.py`, 582 non-Python), 236 subdirectories, 181 top-level entries, 52,070,491 file bytes; of these `Lib/test/` is 1,819 files |

The host's installed Python 3.15.3 library was **not** used as a source: it
contains installed build artefacts and is not the pinned tag.

C-module classifications for the inventory come from the same tag:
`Modules/Setup.bootstrap.in` (27 always-static builtins),
`Modules/Setup.stdlib.in` (80 buildable extensions), and
`Modules/config.c.in` (the always-present `marshal`, `_imp`, `_ast`,
`_tokenize`, `builtins`, `sys`, `gc`, `_contextvars`, `_warnings` entries),
plus `sys` and `builtins` from the Python core. The import counts were measured
by parsing the 724 carried `.py` files with Python 3.15's `ast` module and
counting distinct files that contain a static `import` or `from ... import`
statement naming the module at top level (relative imports skipped; dynamic
`importlib.import_module("...")` calls are not counted). The occurrence column
counts those statements. The scan is a one-off analysis in scratch; it is not
part of the build or test path, and no Python is needed to build or test
gpython.

## Spec

### Part 1 - The carried tree and the exclusions

Every entry under `Lib/` except `Lib/MANIFEST.md` is a byte-for-byte copy of
`Lib/` from the v3.15.2 archive, preserving relative paths. The manifest in
`Lib/MANIFEST.md` repeats the source pin, counts and instructions for adding or
updating a file.

**Excluded top-level entries** (the complete exclusion list):

| Entry | Kind | Files | Reason |
|---|---|---:|---|
| `site-packages/` | directory | 1 | Installed-layout artefact (contains only `README.txt`); not stdlib source. |
| `importlib/` | package directory | 27 | Top-level module `importlib` is Go-provided today by `internal/importlib` (which carries `importlib`, `importlib._abc`, `importlib.abc`, `importlib.machinery`, `importlib.util` as embedded source). The whole package is excluded by the top-level-module rule; 3.15's remaining submodules (`resources`, `metadata`, `readers`, `simple`, `_bootstrap*`) are not carried here and are phase 51's work. |
| `string/` | package directory | 2 | Top-level module `string` is Go-provided by `internal/stdlib/string`. The directory holds `__init__.py` and `templatelib.py`; excluding the package means `string.templatelib` is not carried and must be handled by the Go `string` package or a later phase (phase 59). |
| `abc.py` | file | 1 | `abc` is registered in Go by `py/frozen_importlib.go` as the minimal importlib shim; phase 56 owns the full module. |
| `types.py` | file | 1 | `types` is registered in Go by `py/frozen_importlib.go` as the minimal importlib shim. |
| `glob.py` | file | 1 | `glob` is Go-provided by `internal/stdlib/glob`. |
| `os.py` | file | 1 | `os` is Go-provided by `internal/stdlib/os`. `posixpath.py` (`os.path`) remains in `Lib/`. |
| `tempfile.py` | file | 1 | `tempfile` is Go-provided by `internal/stdlib/tempfile`. |

`time.py` does not exist in CPython's `Lib/` (time is a C module); gpython's
Go `time` implementation has no file to exclude. The same is true of `array`,
`binascii`, `builtins`, `marshal`, `math` and `sys`: they are C modules and
have no `Lib/` source. Policy exclusions also cover `__pycache__/`, `*.pyc`,
`lib-dynload/` and top-level `config-*`: none are present in the archive.
`idlelib/config-*.def` files are idlelib source data and are kept.

### Part 2 - Go-provided modules (the table the exclusion rule uses)

These module names are provided by gpython in Go today. No `Lib/` file or
package for them exists after the carry.

| Python module | Go implementation | Excluded `Lib/` entry |
|---|---|---|
| `array` | `internal/stdlib/array` | none (C module, no `Lib/` source) |
| `binascii` | `internal/stdlib/binascii` | none (C module, no `Lib/` source) |
| `builtins` | `internal/stdlib/builtin` | none (C module, no `Lib/` source) |
| `glob` | `internal/stdlib/glob` | `glob.py` |
| `marshal` | `internal/stdlib/marshal` | none (C module, no `Lib/` source) |
| `math` | `internal/stdlib/math` | none (C module, no `Lib/` source) |
| `os` | `internal/stdlib/os` | `os.py` |
| `string` | `internal/stdlib/string` | `string/` |
| `sys` | `internal/stdlib/sys` | none (C module, no `Lib/` source) |
| `tempfile` | `internal/stdlib/tempfile` | `tempfile.py` |
| `time` | `internal/stdlib/time` | none (C module, no `Lib/` source) |
| `_imp` | `py/imp.go` | none |
| `_frozen_importlib` | `py/frozen_importlib.go` | none |
| `_frozen_importlib_external` | `py/frozen_importlib.go` | none |
| `abc` | `py/frozen_importlib.go` (minimal shim) | `abc.py` |
| `types` | `py/frozen_importlib.go` (minimal shim) | `types.py` |
| `importlib` | `internal/importlib` (embedded CPython 3.15 source) | `importlib/` |
| `importlib._abc` | `internal/importlib` | `importlib/` |
| `importlib.abc` | `internal/importlib` | `importlib/` |
| `importlib.machinery` | `internal/importlib` | `importlib/` |
| `importlib.util` | `internal/importlib` | `importlib/` |

**Deleted per top-level module name, not per directory.** The decision is made
on the module name: `os` is Go-provided, but the pure-Python helpers
`posixpath.py`, `ntpath.py` and `genericpath.py` are different module names
and remain. `string` is Go-provided, so its package directory (including
`string.templatelib`) is excluded; `importlib` is Go-provided, so its package
directory (including `resources` and `metadata`) is excluded. Kept Python-only
helpers and fallbacks include `posixpath.py`, `ntpath.py`, `genericpath.py`,
`stat.py`, `_pyio.py`, `_pydatetime.py`, `_pydecimal.py`, `_py_abc.py`,
`_py_warnings.py` and `_pylong.py`.

The check `TestLibTreeExclusions` in `internal/stdlib/lib_tree_test.go`
enforces the rule: it fails if `Lib/` contains a top-level file or directory
for any name in the Go-provided table above, if `Lib/site-packages` appears,
if `Lib/test` is missing, or if any `__pycache__` directory or `.pyc` file
exists under `Lib/`. It lives in the existing `internal/stdlib` test
package because there is no root Go package and the check is a stdlib-layout
contract; it adds no package to the build.

### Part 3 - C-dependency inventory

CPython implements 93 of the C modules from the build lists as importable
extension modules that carried `Lib/` Python files import. 724 carried `.py`
files were scanned; 0 failed to parse. Of the 93 extension modules:

- **8 are already implemented in Go:** `sys` (`internal/stdlib/sys`), `time`
  (`internal/stdlib/time`), `builtins` (`internal/stdlib/builtin`), `math`
  (`internal/stdlib/math`), `binascii` (`internal/stdlib/binascii`), `marshal`
  (`internal/stdlib/marshal`), `array` (`internal/stdlib/array`), `_imp`
  (`py/imp.go`).
- `posix` is partially covered by `internal/stdlib/os`, but no `posix` module
  is registered; it is not counted as a Go implementation yet.
- **84 have no Go implementation yet** (the rest of the table). Some are
  superseded by pure-Python fallbacks already carried in `Lib/` (below).

The table is every C extension module with at least one direct static import
in the carried tree, ordered by importing-file count. "Files" counts distinct
files; "Statements" counts import statements.

| Extension module | Lib files importing | Import statements | Go counterpart today |
|---|---:|---:|---|
| `sys` | 235 | 243 | `internal/stdlib/sys` |
| `time` | 72 | 75 | `internal/stdlib/time` |
| `itertools` | 46 | 48 | none yet |
| `builtins` | 30 | 30 | `internal/stdlib/builtin` |
| `errno` | 28 | 29 | none yet |
| `_multibytecodec` | 24 | 24 | none yet |
| `math` | 16 | 21 | `internal/stdlib/math` |
| `binascii` | 12 | 12 | `internal/stdlib/binascii` |
| `atexit` | 9 | 9 | none yet |
| `zlib` | 9 | 11 | none yet |
| `_remote_debugging` | 8 | 8 | none yet |
| `marshal` | 8 | 8 | `internal/stdlib/marshal` |
| `pwd` | 8 | 9 | none yet |
| `readline` | 8 | 16 | none yet |
| `_codecs_iso2022` | 7 | 7 | none yet |
| `_codecs_jp` | 7 | 7 | none yet |
| `_thread` | 7 | 10 | none yet |
| `select` | 7 | 7 | none yet |
| `unicodedata` | 7 | 11 | none yet |
| `fcntl` | 6 | 6 | none yet |
| `termios` | 6 | 6 | none yet |
| `_weakref` | 5 | 5 | none yet |
| `posix` | 5 | 6 | partial: `internal/stdlib/os` (no `posix` module registered) |
| `_codecs_cn` | 4 | 4 | none yet |
| `_ctypes` | 4 | 23 | none yet |
| `_io` | 4 | 7 | none yet |
| `array` | 4 | 5 | `internal/stdlib/array` |
| `grp` | 4 | 5 | none yet |
| `_asyncio` | 3 | 4 | none yet |
| `_codecs_kr` | 3 | 3 | none yet |
| `_contextvars` | 3 | 3 | none yet |
| `_json` | 3 | 5 | none yet |
| `_multiprocessing` | 3 | 4 | none yet |
| `_sre` | 3 | 3 | none yet |
| `_tkinter` | 3 | 3 | none yet |
| `_zstd` | 3 | 4 | none yet |
| `gc` | 3 | 3 | none yet |
| `_ast` | 2 | 2 | none yet |
| `_codecs` | 2 | 2 | none yet |
| `_codecs_tw` | 2 | 2 | none yet |
| `_collections` | 2 | 7 | none yet |
| `_curses` | 2 | 5 | none yet |
| `_decimal` | 2 | 4 | none yet |
| `_hashlib` | 2 | 4 | none yet |
| `_interpreters` | 2 | 3 | none yet |
| `_opcode` | 2 | 3 | none yet |
| `_operator` | 2 | 3 | none yet |
| `_posixshmem` | 2 | 2 | none yet |
| `_posixsubprocess` | 2 | 2 | none yet |
| `_sha2` | 2 | 3 | none yet |
| `_sqlite3` | 2 | 3 | none yet |
| `mmap` | 2 | 2 | none yet |
| `pyexpat` | 2 | 2 | none yet |
| `_bisect` | 1 | 1 | none yet |
| `_blake2` | 1 | 1 | none yet |
| `_bz2` | 1 | 1 | none yet |
| `_codecs_hk` | 1 | 1 | none yet |
| `_csv` | 1 | 2 | none yet |
| `_curses_panel` | 1 | 1 | none yet |
| `_datetime` | 1 | 1 | none yet |
| `_dbm` | 1 | 1 | none yet |
| `_elementtree` | 1 | 2 | none yet |
| `_functools` | 1 | 4 | none yet |
| `_gdbm` | 1 | 1 | none yet |
| `_heapq` | 1 | 1 | none yet |
| `_hmac` | 1 | 1 | none yet |
| `_imp` | 1 | 1 | `py/imp.go` |
| `_interpqueues` | 1 | 2 | none yet |
| `_locale` | 1 | 3 | none yet |
| `_lsprof` | 1 | 1 | none yet |
| `_lzma` | 1 | 2 | none yet |
| `_md5` | 1 | 1 | none yet |
| `_pickle` | 1 | 2 | none yet |
| `_queue` | 1 | 2 | none yet |
| `_random` | 1 | 1 | none yet |
| `_scproxy` | 1 | 1 | none yet |
| `_sha1` | 1 | 1 | none yet |
| `_sha3` | 1 | 2 | none yet |
| `_signal` | 1 | 2 | none yet |
| `_socket` | 1 | 2 | none yet |
| `_ssl` | 1 | 10 | none yet |
| `_stat` | 1 | 1 | none yet |
| `_statistics` | 1 | 1 | none yet |
| `_struct` | 1 | 3 | none yet |
| `_suggestions` | 1 | 2 | none yet |
| `_symtable` | 1 | 2 | none yet |
| `_sysconfig` | 1 | 2 | none yet |
| `_tokenize` | 1 | 1 | none yet |
| `_tracemalloc` | 1 | 2 | none yet |
| `_typing` | 1 | 1 | none yet |
| `_uuid` | 1 | 1 | none yet |
| `_warnings` | 1 | 1 | none yet |
| `_zoneinfo` | 1 | 1 | none yet |

C modules from the build lists with **zero** static imports in the carried
tree: `_abc`, `_ctypes_test`, `_interpchannels`, `_math_integer`, `_string`,
`_testbuffer`, `_testcapi`, `_testclinic`, `_testclinic_limited`,
`_testimportmultiple`, `_testinternalcapi`, `_testlimitedcapi`,
`_testmultiphase`, `_testsinglephase`, `_types`, `_xxtestfuzz`, `cmath`,
`faulthandler`, `resource`, `syslog`, `xxlimited`, `xxlimited_35`,
`xxlimited_3_13`, `xxsubtype`. (`_abc` and `_types` still matter because the
Go shims are the other half of `abc`/`types`; `resource` and `cmath` appear in
the task examples but are not imported by carried non-test modules.)

The non-underscore names named in the task that are Python wrappers over a C
extension (not C extensions themselves) are imported as follows. They stay in
`Lib/` because they are pure Python; the C extension they name is in the table
above.

| Module | Lib files importing | Import statements | C extension it wraps |
|---|---:|---:|---|
| `socket` | 33 | 36 | `_socket` |
| `ctypes` | 14 | 26 | `_ctypes` |
| `ssl` | 11 | 11 | `_ssl` |
| `sysconfig` | 11 | 11 | `_sysconfig` and sysconfig data |
| `bz2` | 6 | 8 | `_bz2` |
| `hashlib` | 6 | 7 | `_hashlib` |
| `lzma` | 4 | 6 | `_lzma` |
| `sqlite3` | 3 | 3 | `_sqlite3` |

`array` is in the C-extension table above, not this wrapper table: it is a Go
module today (`internal/stdlib/array`). `select`, `fcntl`, `termios` and
`mmap` are C extensions and appear in the main table.

**Pure-Python fallbacks already carried in `Lib/`.** CPython ships pure-Python
implementations next to the C accelerators, and gpython can prefer them where
the C accelerator has no Go counterpart yet:

| Fallback | Bytes | CPython uses it when | Note |
|---|---:|---|---|
| `_pyio.py` | 96,790 | testing the Python `io` implementation | Today imports `io` (which imports `_io`) and `_thread`; the migration phase must decide whether to adapt it or implement `_io` in Go (phase 52). |
| `_pydatetime.py` | 97,835 | `datetime.py` fails to import `_datetime` | `datetime.py` already falls back to it on `ImportError`. |
| `_pydecimal.py` | 233,115 | `decimal.py` fails to import `_decimal` | `decimal.py` already imports it and replaces `sys.modules[__name__]` with it. |
| `_py_abc.py` | 6,426 | `_abc` missing | Companion fallback; `abc.py` is excluded because `abc` is a Go shim. |
| `_py_warnings.py` | 32,810 | `_warnings` missing | Companion fallback for `warnings.py`. |
| `_pylong.py` | 28,356 | pure-Python long-int help | Used by decimal/other pure-Python paths. |

### Part 4 - Migration rules

A carried `Lib/` file that depends on a C extension must be changed so that it
depends on Go code in this project, not on a shared library. gpython has no
C-extension loader: `_imp.extension_suffixes()` returns `[]` and a missing
module raises `ImportError`. The rules for the migration phase are:

1. **A Go package provides the Python module name directly.** By convention a
   stdlib Go package lives in `internal/stdlib/<name>` (or `py/` for
   interpreter-core modules) and registers its Python module name with
   `py.RegisterModule` or `py.RegisterSourceModule`. A Lib file keeps its
   import statement when the Go package registers that same name: the import
   resolves to Go code. No Python file may import a Go import path such as
   `internal.stdlib._hashlib`; Python sees only the Python module name.
   Examples:
   - `Lib/hashlib.py` keeps `import _hashlib`; the Go package
     `internal/stdlib/_hashlib` registers `_hashlib` (phase 60).
   - `Lib/datetime.py` keeps `from _datetime import *`; the Go package
     `internal/stdlib/_datetime` registers `_datetime` (phase 62), or the file
     uses `_pydatetime` until then.
   - `Lib/socket.py` keeps `import _socket`; `internal/stdlib/_socket`
     registers `_socket` (phase 69).
   - `Lib/ssl.py` keeps `import _ssl`; `internal/stdlib/_ssl` registers `_ssl`
     (phase 69).
   - `Lib/ctypes/__init__.py` keeps `import _ctypes`; `internal/stdlib/_ctypes`
     registers `_ctypes` (phase 77/78 if unsupported).
   - `_imp` already comes from `py/imp.go`; any Lib import of `_imp` needs no
     adaptation.
   - `sys`, `time`, `math`, `binascii`, `marshal` and `array` already resolve
     to `internal/stdlib/<name>`; imports of them need no adaptation.
2. **Where the project's Go module has a different Python name**, change the
   Lib file to import that name and record the change as a deviation in
   `Lib/MANIFEST.md` and in this spec. Never silently rename a Go module to
   match a C extension.
3. **Prefer a carried pure-Python fallback when it exists** and its Go
   accelerator is not implemented yet: `_pydatetime` for `_datetime`,
   `_pydecimal` for `_decimal`, `_pyio` for `_io` (after resolving its own
   `io`/`_thread` imports), `_py_warnings` for `_warnings`. The fallback is a
   deliberate preference, not a permanent solution; the phase entry says which
   modules use it.
4. **Guard optional accelerators with `try`/`except ImportError`** following
   CPython's own wrapper shape (for example `json`'s scanner/decoder, `csv`,
   `hashlib`, `null` fallbacks in package `__init__`). If an import is
   unconditional in CPython (for example `ssl`'s `_ssl`), the module cannot be
   imported until its Go package exists; record that as a phase dependency,
   not as a silent stub.
5. **A Lib file is never edited in place without a recorded deviation.** The
   carry is byte-identical; every migration edit names the original tag file,
   the C extension replaced, the Go package that now supplies it, and the
   date. Files with no C dependency stay untouched.

### Part 5 - Module resolution path (design item, not decided here)

gpython must find the carried `Lib/` at runtime. Today (measured in
`py/run.go` and `internal/stdlib/stdlib.go`):

- `py.DefaultCoreSysPaths` is `[".", "lib"]`.
- `py.DefaultAuxSysPaths` is
  `["/usr/lib/python3.15", "/usr/local/lib/python3.15/dist-packages", "/usr/lib/python3/dist-packages"]`.
- `DefaultContextOpts` appends the user site-packages directory when it
  exists; `DefaultContextOptsForScript` replaces `sys.path[0]` with the
  script's directory.
- `internal/stdlib/stdlib.go`'s `defaultPaths` (used when `UseSysPaths` is
  false) is `["."]`.
- The repository's `Lib/` is **not** in the default `sys.path` today.

**Open design item for the migration phase:** choose and implement the rule
that makes `sys.path` include the carried `Lib/` both when running from a
development checkout and when installed. This spec does not invent the path.
The phase must record the measured decision and cover at least:
development (repository `Lib/` found relative to the executable or a configured
development root, without a hard-coded user home path) and installation (the
prefix's `lib/python3.15` layout); whether an environment override exists; and
whether embedded/frozen Lib sources are an alternative. Whatever is chosen,
the script-mode rule (`sys.path[0]` is the script directory) and the existing
`DefaultCoreSysPaths`/`DefaultAuxSysPaths` contract must be kept consistent.

### Part 6 - The proposed migration phase (the next phase after the Go pegen phases 87-92)

This is the proposed phase definition; the parent renumbers it in
`IMPLEMENTATION_PLAN.md` (this file does not edit the plan and does not pick a
phase number).

**What the agent doing the migration must know (changed after this carry
was first drafted, 2026-12-30).**

- `Lib/test/` **is carried** (1,819 files, the CPython v3.15.2 test suite, from
  the same archive, byte-identical). It is not part of the migration: do not
  rewrite `Lib/test/` files or `test.support` for Go; the test-suite recreation
  phases (`specs/04-cpython-testing/`) consume it as the oracle.
- The Go test harness is package **`gpytest`** (`internal/gpytest`); the old
  `internal/pytest` package was merged into it and removed. Anything the
  migration adds as a Go test uses `gpytest` (the `RunTests`/`RunScript`/
  `RunCase` API) - there is no `pytest` package in this repository.
- The repository layout is `cmd/` (commands: `gpython`, `pegen`, `testparser`,
  `tokcmp`, `ci`, `web`), `internal/` (parser, pegen, pegenrt, compile,
  symtable, vm, stdlib, importlib, repl, pytest->gpytest, ...), `Grammar/` and
  `Lib/` at the root, `py/` and `ast/` public at the root. Import paths are
  `github.com/go-python/gpython/internal/<pkg>`.
- The parser is the Go pegen-generated parser (`internal/parser`,
  `internal/pegenrt`); `pegen` is no longer referenced as `parser/pegen`.

**Goal.** Every carried `Lib/` module that imports a C extension resolves that
dependency to a Go package in this project, to a carried pure-Python fallback,
or to a recorded unsupported disposition; no carried `Lib/` `.py` file (other
than the carried `Lib/test/` suite, which is the oracle and is not migrated)
imports a C extension that can only be satisfied by a CPython shared object;
and gpython finds `Lib/` at runtime by a decided, tested `sys.path` rule.

**Touches.** `Lib/` (only files in the Part 3 inventory with recorded
deviations; no byte changes without a deviation entry in `Lib/MANIFEST.md` and
this spec), `internal/stdlib/...` (the Go packages that replace C
extensions; `py/` for core modules such as `_imp` and the importlib shims),
`py/run.go` and/or `internal/stdlib/stdlib.go` for the sys.path decision,
`specs/02-language-upgrade/12-cpython-lib.md`, `Lib/MANIFEST.md`, and
`internal/stdlib/lib_tree_test.go` when a module moves from `Lib/` to Go.
Part F phases 51-78 (and 79) remain the owners of individual stdlib
implementations; this phase coordinates the dependency cut-over rather than
replacing them.

**Exit.** The Part 3 inventory has a disposition for every extension module
reachable from carried `Lib/`: a Go package (`internal/stdlib/<name>` or `py/`),
a preferred pure-Python fallback, or a recorded unsupported disposition with
the phase that owns it. `TestLibTreeExclusions` passes. A probe that sets
`sys.path` to the carried `Lib/` imports each carried module claimed supported
without attempting a C-extension load, and the supported-module smoke list
matches CPython 3.15.2 behaviour or records a deviation. The sys.path rule is
implemented and tested for development and install layouts. No carried `.py`
file differs from the v3.15.2 archive except files listed in the deviations
table. `Lib/MANIFEST.md` counts and Go-provided table match the tree.
`make check` (or `go test -tags=ci ./...`) is green; pre-existing failures, if
any, are diagnosed with the person per hard rule 3, never weakened.

**Benchmark/Verification.** Verify the source pin (archive sha256 above), the
carried counts and the byte-identity of every unmodified file against the tag;
run `go test -tags=ci ./internal/stdlib/ -run TestLibTreeExclusions -count=1`;
run the import probes with `sys.path` pointing at `Lib/` for both development
and installed layouts; re-run the Part 3 import scan over the migrated `Lib/`
and show no C extension remains in the "no Go counterpart" column without a
recorded disposition; record the number of files changed with deviations and
the before/after count of loaded C-extension names. If the sys.path work adds
a filesystem search, record its startup cost in the phase entry.

### Part 7 - Deviations recorded in this carry

None in the copied files: all 2,608 carried files are byte-identical to the
v3.15.2 archive (verified by sha256 per file, 2026-12-30). `Lib/MANIFEST.md`
is the only file under `Lib/` added by this task. Consequences that are
deviations from a naive full-Lib copy and must be resolved later:
`importlib/{resources,metadata,readers,simple,_bootstrap*}` and
`string/templatelib.py` are not carried because their top-level package is
Go-provided; Part F phases 51 and 59 own them.

## Verification

**1. Confirm the source archive.** The recorded sha256 is
`4e35a9145e728fa51c4950d3fe490c419dc1587c7ea21757a50cb5f393762893`; the
archive prefix is `cpython-3.15.2/`:

```sh
sha256sum v3.15.2.tar.gz
tar -tzf v3.15.2.tar.gz | head -1
```

**2. Confirm the carried tree's counts and exclusions.**

```sh
find Lib -type f ! -name MANIFEST.md | wc -l          # 2608
find Lib -mindepth 1 -type d | wc -l                  # 236
ls Lib | grep -v -x MANIFEST.md | wc -l               # 181
test -d Lib/test && test ! -e Lib/site-packages && test ! -e Lib/importlib
test ! -e Lib/os.py && test ! -e Lib/glob.py && test ! -e Lib/tempfile.py
test ! -e Lib/abc.py && test ! -e Lib/types.py && test ! -e Lib/string
```

**3. Confirm byte identity with the tag.** After unpacking the archive into
scratch, every file under `Lib/` except `MANIFEST.md` has the same sha256 as
the same relative path under `cpython-3.15.2/Lib/` (measured 2026-12-30:
2,608 files, 0 mismatches), and the deleted top-level entries are exactly the
nine in Part 1.

**4. Confirm the exclusion rule is enforced by the test.**

```sh
go test -tags=ci ./internal/stdlib/ -run TestLibTreeExclusions -count=1
```

Expect `ok github.com/go-python/gpython/internal/stdlib` (measured 2026-12-30).

**5. Confirm the inventory table.** The Part 3 counts are the output of a
static-import scan of the 724 carried non-test `.py` files (the tree also holds the 1,302 test `.py` files of `Lib/test/`, which the inventory does not scan) with Python 3.15's `ast`
module; re-running the scan over `Lib/` must reproduce 93 extension modules,
the file counts and the zero-import list. The scan reads `Lib/` only; the
spec does not make Python part of the build or test path.

**6. Confirm the proposal is only a proposal.** The carry does not edit
`IMPLEMENTATION_PLAN.md`; the migration phase is added to the plan by the
parent, scheduled as soon as the Go pegen phases 87-92 allow, ahead of the
concurrency phases.
