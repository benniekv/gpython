# 12 - The CPython Lib Tree

## Overview

**Decision (2026-12-30).** gpython carries CPython **v3.15.2**'s `Lib/` tree at
the repository root as `Lib/`, with one rule:

> `Lib/` carries only Python standard-library modules that are not Go
> libraries. A module implemented in Go lives in `internal/` (or `internal/pytypes/` for the
> interpreter core) and must not be duplicated in `Lib/`.

The carried files are byte-identical to the archive. They are the input to the
standard-library work of Part F: a pure-Python module is loaded and compiled by
gpython's own parser and compiler instead of being reimplemented in Go.

**Updated 2026-12-30 (phase 93):** Part 3 records the disposition of all 93
extension modules and the import probe, Part 5 records the settled `sys.path`
rule, Part 6 records the phase 93 result, and Part 7 records zero `Lib/` file
edits.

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
| `abc.py` | file | 1 | `abc` is registered in Go by `internal/stdlib/frozenimportlib/frozenimportlib.go` as the minimal importlib shim; phase 56 owns the full module. |
| `types.py` | file | 1 | `types` is registered in Go by `internal/stdlib/frozenimportlib/frozenimportlib.go` as the minimal importlib shim. |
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
| `_imp` | `internal/stdlib/imp/imp.go` | none |
| `_frozen_importlib` | `internal/stdlib/frozenimportlib/frozenimportlib.go` | none |
| `_frozen_importlib_external` | `internal/stdlib/frozenimportlib/frozenimportlib.go` | none |
| `abc` | `internal/stdlib/frozenimportlib/frozenimportlib.go` (minimal shim) | `abc.py` |
| `types` | `internal/stdlib/frozenimportlib/frozenimportlib.go` (minimal shim) | `types.py` |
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
  (`internal/stdlib/imp/imp.go`).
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
| `_imp` | 1 | 1 | `internal/stdlib/imp/imp.go` |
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

**Disposition of the 93 extension modules (phase 93, 2026-12-30).** Every
extension module in the table above has one disposition: (a) a Go package
exists today and registers that Python name, (b) a named Part F phase owns
it, (c) a carried pure-Python fallback is preferred, or (d) unsupported with
the reason and owning phase. Counts: **(a) 8, (b) 74, (c) 4, (d) 7 = 93**.
The four (c) fallbacks are preferred now but are not importable yet; the
blocker for each is recorded below and in Part 7. `_thread` is owned by phase
67 and revisited by phase 99; `_weakref` is assigned to phase 74 (runtime
support), `errno` to phase 63 (OS surface), and `_remote_debugging` and
`_scproxy` to phase 78 as unsupported, because no Part F phase names them.

| Extension module | Disposition | Go package, fallback or owner |
|---|---|---|
| `sys` | (a) | `internal/stdlib/sys` |
| `time` | (a) | `internal/stdlib/time` |
| `itertools` | (b) | phase 55 |
| `builtins` | (a) | `internal/stdlib/builtin` |
| `errno` | (b) | phase 63 |
| `_multibytecodec` | (b) | phase 53 |
| `math` | (a) | `internal/stdlib/math` |
| `binascii` | (a) | `internal/stdlib/binascii` |
| `atexit` | (b) | phase 74 |
| `zlib` | (b) | phase 68 |
| `_remote_debugging` | (d) | phase 78: CPython process-attach protocol (PEP 768), no Go equivalent |
| `marshal` | (a) | `internal/stdlib/marshal` |
| `pwd` | (b) | phase 63 |
| `readline` | (d) | phase 78: needs cgo or a pure-Go line editor |
| `_codecs_iso2022` | (b) | phase 53 |
| `_codecs_jp` | (b) | phase 53 |
| `_thread` | (b) | phase 67 |
| `select` | (b) | phase 63 |
| `unicodedata` | (b) | phase 59 |
| `fcntl` | (b) | phase 63 |
| `termios` | (b) | phase 63 |
| `_weakref` | (b) | phase 74 |
| `posix` | (b) | phase 63 |
| `_codecs_cn` | (b) | phase 53 |
| `_ctypes` | (d) | phase 78: no Go equivalent; Go cannot build dynamic C ABI trampolines |
| `_io` | (c) | `Lib/_pyio.py` (phase 52 fallback preferred; currently blocked by `_codecs` and `_thread` imports) |
| `array` | (a) | `internal/stdlib/array` |
| `grp` | (b) | phase 63 |
| `_asyncio` | (b) | phase 72 |
| `_codecs_kr` | (b) | phase 53 |
| `_contextvars` | (b) | phase 67 |
| `_json` | (b) | phase 58 |
| `_multiprocessing` | (b) | phase 73 |
| `_sre` | (b) | phase 54 |
| `_tkinter` | (d) | phase 78: GUI binding out of scope for a Go port |
| `_zstd` | (b) | phase 68 |
| `gc` | (b) | phase 74 |
| `_ast` | (b) | phase 65 |
| `_codecs` | (b) | phase 53 |
| `_codecs_tw` | (b) | phase 53 |
| `_collections` | (b) | phase 55 |
| `_curses` | (d) | phase 78: needs cgo/ncurses binding |
| `_decimal` | (c) | `Lib/_pydecimal.py` (phase 61 fallback preferred; currently blocked by `__slots__` in `Lib/numbers.py`) |
| `_hashlib` | (b) | phase 60 |
| `_interpreters` | (b) | phase 73 |
| `_opcode` | (b) | phase 65 |
| `_operator` | (b) | phase 55 |
| `_posixshmem` | (b) | phase 73 |
| `_posixsubprocess` | (b) | phase 63 |
| `_sha2` | (b) | phase 60 |
| `_sqlite3` | (b) | phase 71 |
| `mmap` | (b) | phase 63 |
| `pyexpat` | (b) | phase 70 |
| `_bisect` | (b) | phase 55 |
| `_blake2` | (b) | phase 60 |
| `_bz2` | (b) | phase 68 |
| `_codecs_hk` | (b) | phase 53 |
| `_csv` | (b) | phase 58 |
| `_curses_panel` | (d) | phase 78: needs cgo/ncurses binding |
| `_datetime` | (c) | `Lib/_pydatetime.py` (phase 62 fallback preferred; currently blocked by `Lib/operator.py` `a @ b` parser SyntaxError) |
| `_dbm` | (b) | phase 66 |
| `_elementtree` | (b) | phase 70 |
| `_functools` | (b) | phase 55 |
| `_gdbm` | (b) | phase 66 |
| `_heapq` | (b) | phase 55 |
| `_hmac` | (b) | phase 60 |
| `_imp` | (a) | `internal/stdlib/imp/imp.go` |
| `_interpqueues` | (b) | phase 73 |
| `_locale` | (b) | phase 62 |
| `_lsprof` | (b) | phase 76 |
| `_lzma` | (b) | phase 68 |
| `_md5` | (b) | phase 60 |
| `_pickle` | (b) | phase 66 |
| `_queue` | (b) | phase 67 |
| `_random` | (b) | phase 60 |
| `_scproxy` | (d) | phase 78: macOS-only SystemConfiguration proxy helper, no Go equivalent |
| `_sha1` | (b) | phase 60 |
| `_sha3` | (b) | phase 60 |
| `_signal` | (b) | phase 64 |
| `_socket` | (b) | phase 69 |
| `_ssl` | (b) | phase 69 |
| `_stat` | (b) | phase 63 |
| `_statistics` | (b) | phase 61 |
| `_struct` | (b) | phase 58 |
| `_suggestions` | (b) | phase 65 |
| `_symtable` | (b) | phase 65 |
| `_sysconfig` | (b) | phase 74 |
| `_tokenize` | (b) | phase 65 |
| `_tracemalloc` | (b) | phase 74 |
| `_typing` | (b) | phase 57 |
| `_uuid` | (b) | phase 60 |
| `_warnings` | (c) | `Lib/_py_warnings.py` (phase 56/67 fallback preferred; currently blocked by `_contextvars` and `_thread`) |
| `_zoneinfo` | (b) | phase 62 |

**Phase 93 migration result: zero `Lib/` files edited.** All 2,608 carried
files are still byte-identical to the v3.15.2 archive. Rule 1 needs no edit
for the eight (a) modules whose imports already resolve to Go code. The four
(c) pure-Python fallbacks were evaluated and recorded as dependencies instead
of stubs, because no edit makes them importable with the Go modules that exist
today:

| C extension | Carried wrapper (already guarded in CPython) | Fallback file | Current measured blocker |
|---|---|---|---|
| `_datetime` | `Lib/datetime.py` (`try/except ImportError`) | `Lib/_pydatetime.py` | `Lib/_pydatetime.py` imports `Lib/operator.py`, which uses `a @ b` at line 118 and fails with `SyntaxError` in gpython's parser; `_operator` is phase 55. |
| `_decimal` | `Lib/decimal.py` (`try/except ImportError`) | `Lib/_pydecimal.py` | `_pydecimal` imports `Lib/numbers.py`, which fails with `SystemError: Can't do __slots__ yet` at line 37; phase 61 owns `_decimal`. |
| `_io` | `Lib/io.py` (`import _io` unconditional; no fallback chosen) | `Lib/_pyio.py` | `_pyio` imports `_thread` (phase 67) and `io` (which needs `_io`, phase 52), and currently stops at `SystemError: Failed to load the builtin codecs: No module named '_codecs'` (phase 53). |
| `_warnings` | `Lib/warnings.py` (`_py_warnings` imported first, `_warnings` guarded) | `Lib/_py_warnings.py` | `_py_warnings` imports `_contextvars` and `_thread`, both phase 67; `_warnings` is phase 56. |

`Lib/_py_abc.py` is the companion fallback for the excluded `abc` shim; it
imports `_weakrefset`, which fails on `_weakref` (phase 74). No Phase 51-78
accelerator was implemented and no Lib file was stubbed.

**Phase 93 import probe (measured 2026-12-30).** With `sys.path` set to the
carried `Lib/` alone, the probe in
`internal/stdlib/lib_import_probe_test.go` imports:

- **24 carried modules claimed supported** and checks each has `__file__` and
  `__spec__.origin` under `Lib/*.py` and `SourceFileLoader` as `__loader__`:
  `__future__`, `__hello__`, `__phello__`, `_pyrepl`, `_sitebuiltins`,
  `bisect`, `cmd`, `colorsys`, `compression`, `concurrent`, `email`,
  `hashlib`, `heapq`, `idlelib`, `linecache`, `netrc`, `profiling`,
  `pydoc_data`, `quopri`, `stat`, `turtledemo`, `urllib`, `wsgiref`,
  `xmlrpc`.
- **8 disposition (a) modules as built-ins** (`origin == "built-in"`,
  `BuiltinImporter`): `_imp`, `array`, `binascii`, `builtins`, `marshal`,
  `math`, `sys`, `time`.
- **63 carried modules failing on a missing Part F accelerator** (or the
  phase 78 unsupported `_curses`), grouped by the missing extension named in
  the error:

| Missing extension | Owning phase | Modules | Carried modules failing on it |
|---|---|---:|---|
| `_ast` | phase 65 | 4 | `_ast_unparse`, `ast`, `pyclbr`, `pydoc` |
| `_codecs` | phase 53 | 5 | `_pyio`, `codecs`, `locale`, `plistlib`, `encodings` |
| `_contextvars` | phase 67 | 4 | `_py_warnings`, `codeop`, `nturl2path`, `warnings` |
| `_csv` | phase 58 | 1 | `csv` |
| `_curses` | phase 78 (unsupported) | 1 | `curses` |
| `_io` | phase 52 | 17 | `_android_support`, `_apple_support`, `bz2`, `fileinput`, `gzip`, `io`, `lzma`, `profile`, `runpy`, `shlex`, `tarfile`, `trace`, `dbm`, `logging`, `unittest`, `venv`, `zipfile` |
| `_lsprof` | phase 76 | 1 | `cProfile` |
| `_opcode` | phase 65 | 1 | `opcode` |
| `_operator` | phase 55 | 1 | `hmac` |
| `_signal` | phase 64 | 1 | `signal` |
| `_socket` | phase 69 | 4 | `ftplib`, `smtplib`, `socket`, `socketserver` |
| `_struct` | phase 58 | 1 | `struct` |
| `_thread` | phase 67 | 5 | `_aix_support`, `queue`, `threading`, `sysconfig`, `zoneinfo` |
| `_weakref` | phase 74 | 5 | `_py_abc`, `_threading_local`, `_weakrefset`, `copy`, `weakref` |
| `atexit` | phase 74 | 1 | `rlcompleter` |
| `errno` | phase 63 | 5 | `imaplib`, `poplib`, `posixpath`, `subprocess`, `ensurepip` |
| `gc` | phase 74 | 1 | `timeit` |
| `itertools` | phase 55 | 2 | `filecmp`, `reprlib` |
| `select` | phase 63 | 1 | `pty` |
| `termios` | phase 63 | 1 | `tty` |
| `unicodedata` | phase 59 | 1 | `stringprep` |

The remaining 93 of the 180 top-level carried modules/packages inspected fail
before a C-extension lookup (61 `SyntaxError`, missing guarded wrapper names
such as `types.MappingProxyType`, or other core gaps), or print output
(`this`); they are not counted as accelerator failures.

### Part 4 - Migration rules

A carried `Lib/` file that depends on a C extension must be changed so that it
depends on Go code in this project, not on a shared library. gpython has no
C-extension loader: `_imp.extension_suffixes()` returns `[]` and a missing
module raises `ImportError`. The rules for the migration phase are:

1. **A Go package provides the Python module name directly.** By convention a
   stdlib Go package lives in `internal/stdlib/<name>` (or `internal/pytypes/` for
   interpreter-core modules) and registers its Python module name with
   `python.RegisterModule` or `python.RegisterSourceModule`. A Lib file keeps its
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
   - `_imp` already comes from `internal/stdlib/imp/imp.go`; any Lib import of `_imp` needs no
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

### Part 5 - Module resolution path (decided by phase 93, 2026-12-30)

**Decision.** `sys.path` includes the carried `Lib/` directory when gpython
can find it in a development checkout or an installed prefix. The rule is
implemented in `internal/python/run.go` (`FindCarriedLib`, `DefaultContextOpts`,
`DefaultContextOptsForScript`) and tested in `internal/python/run_libpath_test.go` and
`internal/stdlib/default_paths_test.go`.

**Discovery (`python.FindCarriedLib`).** The path is the directory that holds the
carried `Lib/` contents (`Lib/` itself), returned absolute and cleaned; there
is no hard-coded user home path. Resolution order:

1. `GPYTHON_LIB`, when set, names the `Lib` directory itself. When it is set
   but does not name an existing directory, the result is empty and discovery
   does not fall through (an explicit override is authoritative).
2. A development checkout relative to the executable (and its symlink target
   when `os.Executable` reports a symlink): walk up from the executable's
   directory and take `Lib/` from the first directory that holds both
   `go.mod` and `Lib/MANIFEST.md`. For `bin/gpython` this is the repository
   root; for `go test` binaries it falls through to step 4.
3. An installed layout relative to the executable: `<exeDir>/../lib/python3.15`
   when `bin/gpython` lives under a prefix whose `lib/python3.15` exists.
4. A development checkout relative to the current working directory, using
   the same `go.mod` + `Lib/MANIFEST.md` marker walk as step 2 (this is what
   makes `go test ./...` find the repository `Lib/`).

**`sys.path` order (`python.DefaultContextOpts`).**

1. `EmbeddedLibMarker` (`...`), when an exact mount is registered at
   `EmbeddedLibPath` with `RegisterEmbeddedPath` (phase 94): the internal
   embedded standard library is the first entry on the path. The marker is
   resolved by the embedded `fileFinderPathHook` to the mount, and module
   origins keep `/lib/python3.15/...`; it is absent when no mount is
   registered. There is no `GPYTHONPATH` variable.
2. `DefaultCoreSysPaths` (`.`, `lib`) unchanged; the core `.` entry stays for
   the embedded/REPL default and the script driver replaces it with the
   absolute script directory.
3. Non-empty `PYTHONPATH` entries in order, split with `filepath.SplitList`;
   empty entries are skipped. This is the environment override for individual
   entries; there is no second `GPYTHONPATH` variable.
4. The discovered carried `Lib` directory, when it exists, except while an
   embedded mount is registered and `GPYTHON_LIB` is unset: the mount already
   serves the carried tree, so the checkout's `Lib` is not put on the module
   path a second time (changed 2026-12-30 by user decision; see
   `14-lib-embed.md` "Change 2026-12-30"). `GPYTHON_LIB` stays authoritative
   and is added as given. Without a mount the directory is added as before
   (step 2 above can shadow a carried module, and the carried tree precedes
   the host library).
5. `DefaultAuxSysPaths` unchanged (`/usr/lib/python3.15`,
   `/usr/local/lib/python3.15/dist-packages`,
   `/usr/lib/python3/dist-packages`); the carried tree therefore wins over a
   host `/usr/lib/python3.15`.
6. `UserSitePackages` when the directory exists, last as before.

Duplicate entries are skipped. Every default context now includes the carried
`Lib/` in a checkout; tests that need an exact `sys.path` set `SysPaths`
explicitly, as `newImportTestContext` and the probe do.

**Script mode.** `DefaultContextOptsForScript` puts the absolute script
directory at `sys.path[0]` and drops the core `.` entry; the remaining entries
follow the order above, so script mode yields
`[scriptDir, "...", "lib", PYTHONPATH..., carried Lib, aux..., user site]`
with an embedded mount and `[scriptDir, "lib", ...]` without one.

**`defaultPaths` vs `sys.path`.** `internal/stdlib/stdlib.go`'s
`defaultPaths` (used when `CompileOpts.UseSysPaths` is false) stays `["."]`.
It is the script-resolution search path, not a module search path, so
`gpython prog.py` never resolves `prog.py` from inside `Lib/`. When
`UseSysPaths` is true, `ResolveAndCompile` searches the context's `sys.path`,
which includes the carried `Lib/`. Both relations are tested in
`TestResolveAndCompileDefaultPathsVsSysPaths`.

**Embedded/frozen sources.** No embedded or frozen `Lib` sources exist in
phase 93; phase 94 owns the `go:embed` mount. The phase 94 ordering, changed
on 2026-12-30 by user decision, is: the embedded marker `...`
(`python.EmbeddedLibMarker`, resolved to the mount at `/lib/python3.15`) first
when a mount is registered, then the core paths, `PYTHONPATH`, the on-disk
carried `Lib`, `DefaultAuxSysPaths` and the user site-packages directory
(details in `14-lib-embed.md`, "Change 2026-12-30"). `sys.path_hooks` remains
the single FileFinder hook, so `internal/python/meta_path_test.go`'s expectation stays
green.

**Measured startup cost.** `BenchmarkFindCarriedLib` (2026-12-30, Go 1.27.5,
linux/amd64): `17,304 ns/op`, `7,889 B/op`, `93 allocs/op` per discovery call
when running from a checkout (the walk stats the package directory and the
repository root). `DefaultContextOpts` performs the discovery each time it is
called.

### Part 6 - The migration phase (phase 93, after the Go pegen phases 87-92)

This is the phase definition; it is recorded in `IMPLEMENTATION_PLAN.md` as
phase 93 (Part K), ahead of the concurrency phases. Its result and measured
evidence are at the end of this part.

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
  `Lib/` at the root, `internal/python/` and `ast/` public at the root. Import paths are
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
extensions; `internal/python/` for core modules such as `_imp` and the importlib shims),
`internal/python/run.go` and/or `internal/stdlib/stdlib.go` for the sys.path decision,
`specs/02-language-upgrade/12-cpython-lib.md`, `Lib/MANIFEST.md`, and
`internal/stdlib/lib_tree_test.go` when a module moves from `Lib/` to Go.
Part F phases 51-78 (and 79) remain the owners of individual stdlib
implementations; this phase coordinates the dependency cut-over rather than
replacing them.

**Exit.** The Part 3 inventory has a disposition for every extension module
reachable from carried `Lib/`: a Go package (`internal/stdlib/<name>` or `internal/python/`),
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

**Phase 93 result (2026-12-30).** State: done in the working tree (not yet
committed at the time this entry was written). The sys.path rule in Part 5 is
implemented and tested for a development checkout, the `GPYTHON_LIB` override,
the installed prefix layout, `PYTHONPATH`, the sys.path entry order and script
mode (`internal/python/run_libpath_test.go`); `defaultPaths` stays `["."]` with the relation
tested in `internal/stdlib/default_paths_test.go`. All 93 extension modules
have a disposition in Part 3: (a) 8, (b) 74, (c) 4, (d) 7. Zero carried
`Lib/` files were edited: the four rule-3 fallbacks (`_pydatetime`,
`_pydecimal`, `_pyio`, `_py_warnings`) are recorded with their measured
blockers and owning phases instead of being stubbed, so all 2,608 carried
files remain byte-identical to v3.15.2 and `Lib/MANIFEST.md` records a zero
deviation count. The import probe in `internal/stdlib/lib_import_probe_test.go`
imports 24 supported carried modules with `__file__`/origin under `Lib/` and
`SourceFileLoader`, verifies the 8 Go-provided modules as built-ins, and
verifies 63 carried modules fail only on their recorded missing Part F
accelerator (21 missing extension names, phases 52-78). `TestLibTreeExclusions`
stays green. Pre-existing failures (the `python` `TestImportPipelineErrorTexts`
path expectation, the compile/parser/vm baselines, `make difftest`) are
unchanged and recorded rather than weakened.

**What phase 94 starts from.** On-disk `Lib/` discovery and ordering are in
place (`FindCarriedLib` / `DefaultContextOpts`); there is no root `embed.go`,
no mount registry and no virtual `/lib/python3.15` path yet. Phase 94 adds the
root `go:embed` package and mounts it after the on-disk development `Lib/`
and before `DefaultAuxSysPaths`, keeping the single FileFinder path hook. The
supported probe set is a useful regression check: phase 94 must keep the
on-disk probe green and add embedded-origin cases.

### Part 7 - Deviations recorded in this carry

None in the copied files: all 2,608 carried files are byte-identical to the
v3.15.2 archive (verified by sha256 per file, 2026-12-30). `Lib/MANIFEST.md`
is the only file under `Lib/` added by this task. Consequences that are
deviations from a naive full-Lib copy and must be resolved later:
`importlib/{resources,metadata,readers,simple,_bootstrap*}` and
`string/templatelib.py` are not carried because their top-level package is
Go-provided; Part F phases 51 and 59 own them.

**Phase 93 migrations (2026-12-30): none.** No `Lib/` file was edited by the
phase 93 migration, so the deviation table is empty and the count stays 0
files changed. The four rule-3 pure-Python fallback candidates
(`Lib/_pydatetime.py`, `Lib/_pydecimal.py`, `Lib/_pyio.py`,
`Lib/_py_warnings.py`) are carried unchanged and their current blockers,
owning Part F phases and the probe failure set are recorded in Part 3. The
next edit to any carried file must add its deviation row here and in
`Lib/MANIFEST.md`.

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
