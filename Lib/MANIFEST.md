# Lib/ - Carried CPython v3.15.2 Standard Library

This directory carries the Python standard library modules that gpython does
not implement as Go libraries. The rule is:

> `Lib/` carries only Python standard library modules that are not Go
> libraries. A module implemented in Go lives in `internal/` (or `py/` for the
> interpreter core) and must not be duplicated in `Lib/`.

The source is CPython **v3.15.2**'s `Lib/` directory, byte-for-byte. No file
under `Lib/` other than this manifest was edited after copying. Phase 63
restores `os.py`, `glob.py` and `tempfile.py` from the same v3.15.2 archive
because those modules are now carried pure-Python modules over the new `posix`
accelerator; the old Go `os`, `glob` and `tempfile` modules were retired. Where a module
needed to change, that change belongs to the migration phase described in
`specs/02-language-upgrade/12-cpython-lib.md`.

## Source

| Item | Value |
|---|---|
| Source tag | `v3.15.2` |
| Archive URL | `https://codeload.github.com/python/cpython/tar.gz/refs/tags/v3.15.2` |
| Archive sha256 | `4e35a9145e728fa51c4950d3fe490c419dc1587c7ea21757a50cb5f393762893` |
| Fetch date | 2026-12-30 (UTC) |
| Archive size | 36,519,230 bytes |
| Archive top-level prefix | `cpython-3.15.2/` |
| Archive `Lib/` before exclusions | 2,643 files, 242 directories (including `Lib/` itself), 58 MB on disk |

The archive was fetched from `codeload.github.com` into the session scratch
space and unpacked there; only `Lib/` was taken from it. The host's installed
Python 3.15.3 library was not used as a source.

## Carried tree

Measured on the tree under `Lib/` after the exclusions below (this manifest is
not counted):

| Measure | Value |
|---|---:|
| Files | 2,613 |
| Python files (`.py`) | 2,031 |
| Non-Python files (data, scripts, test fixtures) | 582 |
| Subdirectories (below `Lib/`) | 237 |
| Top-level entries (`files` + `directories`) | 185 |
| Total file bytes | 52,183,223 |
| `Lib/test/` files | 1,819 (1,302 `.py`, 168 subdirectories, 36,554,552 bytes) |

No `__pycache__` directory, `.pyc` file, symlink, `lib-dynload` directory or
top-level `config-*` entry exists in the archive. `config-*` files under
`idlelib/` (for example `config-keys.def`) are idlelib's own source data and
are kept.

## Exclusions

Every top-level `Lib/` entry that was not carried, with its reason:

| Excluded top-level entry | Kind | Files | Reason |
|---|---|---:|---|
| `site-packages/` | directory | 1 | Installed-layout artefact; contains only `README.txt`. Not standard-library source. |
| `importlib/` | package directory | 27 | The top-level module `importlib` is Go-provided today: `internal/importlib` carries CPython 3.15's `importlib`, `importlib._abc`, `importlib.abc`, `importlib.machinery` and `importlib.util` as embedded source. The whole package is excluded by the top-level-module rule; the remaining 3.15 submodules (`resources`, `metadata`, `readers`, `simple`, `_bootstrap*`) are not carried here and are owned by Part F phase 51. |
| `abc.py` | file | 1 | `abc` is registered in Go by `py/frozen_importlib.go` as the minimal importlib shim (phase 56 owns the full module). |
| `types.py` | file | 1 | `types` is registered in Go by `py/frozen_importlib.go` as the minimal importlib shim. |

Policy exclusions applied on copy (none of the compiled ones were present in
the archive): `__pycache__/` directories, `*.pyc` files, `lib-dynload/`,
top-level `config-*`, and `site-packages/` (which was present and is listed
above).

`Lib/test/` **is carried**: it is CPython v3.15.2's test suite (the oracle
cases the `specs/04-cpython-testing/` phases recreate), copied byte-for-byte
from the same archive and subject to the same no-compiled-artefact rule. The
migration phase does not migrate the test suite; `test.support` and the test
modules import C extensions that stay a CPython-side detail.

## Go-provided modules

These module names are provided by gpython in Go today and therefore have no
file or package under `Lib/`. The mapping is the contract the check test
enforces (`internal/stdlib/lib_tree_test.go`).

| Python module name | Go implementation | Excluded `Lib/` entry |
|---|---|---|
| `array` | `internal/stdlib/array` | none (C module in CPython, no `Lib/` source) |
| `binascii` | `internal/stdlib/binascii` | none (C module, no `Lib/` source) |
| `builtins` | `internal/stdlib/builtin` | none (C module, no `Lib/` source) |
| `marshal` | `internal/stdlib/marshal` | none (C module, no `Lib/` source) |
| `math` | `internal/stdlib/math` | none (C module, no `Lib/` source) |
| `sys` | `internal/stdlib/sys` | none (C module, no `Lib/` source) |
| `time` | `internal/stdlib/time` | none (C module, no `Lib/` source) |
| `_imp` | `py/imp.go` | none |
| `_frozen_importlib` | `py/frozen_importlib.go` | none |
| `_frozen_importlib_external` | `py/frozen_importlib.go` | none |
| `abc` | `internal/stdlib/abc` (full module, phase 56) | `abc.py` |
| `types` | `internal/stdlib/types` (full module, phase 56) | `types.py` |
| `_typing` | `internal/stdlib/typing` (`_typing` accelerator, phase 57) | none (C module, no `Lib/` source) |
| `_struct` | `internal/stdlib/struct` (`_struct` accelerator, phase 58) | none (C module, no `Lib/` source) |
| `_json` | `internal/stdlib/json` (`_json` accelerator, phase 58) | none (C module, no `Lib/` source) |
| `_csv` | `internal/stdlib/csv` (`_csv` accelerator, phase 58) | none (C module, no `Lib/` source) |
| `_string` | `internal/stdlib/string` (`_string` accelerator, phase 59) | none (C module, no `Lib/` source) |
| `unicodedata` | `internal/stdlib/unicodedata` (phase 59) | none (C module, no `Lib/` source) |
| `_md5` | `internal/stdlib/md5` (`_md5` accelerator, phase 60) | none (C module, no `Lib/` source) |
| `_sha1` | `internal/stdlib/sha1` (`_sha1` accelerator, phase 60) | none (C module, no `Lib/` source) |
| `_sha2` | `internal/stdlib/sha2` (`_sha2` accelerator, phase 60) | none (C module, no `Lib/` source) |
| `_sha3` | `internal/stdlib/sha3` (`_sha3` accelerator, phase 60) | none (C module, no `Lib/` source) |
| `_blake2` | `internal/stdlib/blake2` (`_blake2` accelerator, phase 60) | none (C module, no `Lib/` source) |
| `_hmac` | `internal/stdlib/hmac` (`_hmac` accelerator, phase 60) | none (C module, no `Lib/` source) |
| `_hashlib` | `internal/stdlib/hashlib` (`_hashlib` accelerator, phase 60) | none (C module, no `Lib/` source) |
| `_random` | `internal/stdlib/random` (`_random` accelerator, phase 60) | none (C module, no `Lib/` source) |
| `_decimal` | `internal/stdlib/decimal` (`_decimal` accelerator, phase 61; re-exports the carried `Lib/_pydecimal.py`) | none (C module, no `Lib/` source) |
| `_statistics` | `internal/stdlib/statistics` (`_statistics` accelerator, phase 61) | none (C module, no `Lib/` source) |
| `_math_integer` | `internal/stdlib/mathint` (`_math_integer` accelerator, phase 61; registered also as `math.integer`) | none (C module, no `Lib/` source) |
| `_datetime` | `internal/stdlib/datetime` (`_datetime` accelerator, phase 62; re-exports the carried `Lib/_pydatetime.py`) | none (C module, no `Lib/` source) |
| `_locale` | `internal/stdlib/locale` (`_locale` accelerator, phase 62) | none (C module, no `Lib/` source) |
| `_zoneinfo` | `internal/stdlib/zoneinfo` (`_zoneinfo` accelerator, phase 62; re-exports the carried `Lib/zoneinfo/_zoneinfo.py`) | none (C module, no `Lib/` source) |
| `_posixsubprocess` | `internal/stdlib/posixsubprocess` (`_posixsubprocess` accelerator, phase 63) | none (C module, no `Lib/` source) |
| `_stat` | `internal/stdlib/stat` (`_stat` accelerator, phase 63) | none (C module, no `Lib/` source) |
| `_tokenize` | `internal/stdlib/tokenize` (`_tokenize` accelerator, phase 63; token iteration deferred to phase 65) | none (C module, no `Lib/` source) |
| `atexit` | `internal/stdlib/atexit` (minimal phase 63 pull-forward; exit hooks owned by phase 74) | none (C module, no `Lib/` source) |
| `errno` | `internal/stdlib/errno` (phase 63) | none (C module, no `Lib/` source) |
| `fcntl` | `internal/stdlib/fcntl` (phase 63) | none (C module, no `Lib/` source) |
| `grp` | `internal/stdlib/grp` (phase 63) | none (C module, no `Lib/` source) |
| `mmap` | `internal/stdlib/mmap` (phase 63) | none (C module, no `Lib/` source) |
| `posix` | `internal/stdlib/os` (`posix` accelerator, phase 63) | none (C module, no `Lib/` source) |
| `pwd` | `internal/stdlib/pwd` (phase 63) | none (C module, no `Lib/` source) |
| `resource` | `internal/stdlib/resource` (phase 63) | none (C module, no `Lib/` source) |
| `select` | `internal/stdlib/select` (phase 63) | none (C module, no `Lib/` source) |
| `syslog` | `internal/stdlib/syslog` (phase 63) | none (C module, no `Lib/` source) |
| `termios` | `internal/stdlib/termios` (phase 63) | none (C module, no `Lib/` source) |
| `cmath` | `internal/stdlib/cmath` (phase 61) | none (C module, no `Lib/` source) |
| `importlib` | `internal/importlib` (embedded CPython 3.15 source) | `importlib/` |
| `importlib._abc` | `internal/importlib` | `importlib/` |
| `importlib.abc` | `internal/importlib` | `importlib/` |
| `importlib.machinery` | `internal/importlib` | `importlib/` |
| `importlib.util` | `internal/importlib` | `importlib/` |

## Go modules that shadow a carried Lib file

A Go module registered under a Python name that also has a carried `Lib/` file
shadows that file until the owning phase replaces the shim with the carried
source. These are not in the Go-provided table above because the carried file is
kept for the owning phase.

| Python module name | Go implementation | Carried file shadowed | Owning phase |
|---|---|---|---|
| `io` | `internal/stdlib/stdio` | `Lib/io.py` | phase 52 (carried io.py is blocked on `_collections_abc`) |
| `inspect` | `internal/stdlib/inspect` (minimal) | `Lib/inspect.py` | phase 65 |
| `annotationlib` | `internal/stdlib/annotationlib` (minimal, pulled forward in phase 57) | `Lib/annotationlib.py` | phase 75 |
| `sysconfig` | `internal/stdlib/sysconfig` (minimal, pulled forward in phase 62) | `Lib/sysconfig/` | phase 74 |

The C-dependency inventory, migration rules, the phase 93 disposition table
(all 93 extension modules: 8 Go, 74 owned by Part F phases, 4 pure-Python
fallbacks, 7 unsupported) and the measured import probe are in
`specs/02-language-upgrade/12-cpython-lib.md` Parts 3, 5 and 6.

## Deviations

None as of 2026-12-30 (phase 93); phase 59 added the two carried `Lib/string`
files from the same v3.15.2 archive and changed no carried `.py` file. Phase 60
adds the eight Go accelerator modules `_md5`, `_sha1`, `_sha2`, `_sha3`,
`_blake2`, `_hmac`, `_hashlib` and `_random` and changes no carried `.py`
file; CPython 3.15.3 has no `_uuid` extension module (importing it raises
`ModuleNotFoundError` and the carried `Lib/uuid.py` sets `_uuid = None`), so
`_uuid` is not provided as a Go module. Phase 61 adds the Go accelerator modules
`_decimal`, `_statistics`, `_math_integer` and `cmath`, and leaves `decimal`,
`fractions`, `numbers` and `statistics` as carried `Lib/` sources. `_decimal` is
registered by `internal/stdlib/decimal` and re-exports the carried
`Lib/_pydecimal.py` classes and functions at the C accelerator's 48-name surface
(there is no Go libmpdec port); `decimal` is the carried `Lib/decimal.py`, which
imports `_decimal`. Phase 62 adds the Go accelerator modules `_datetime`,
`_zoneinfo` and `_locale` and leaves `datetime`, `calendar`, `zoneinfo` and
`locale` as carried `Lib/` sources; `_datetime` re-exports the carried
`Lib/_pydatetime.py` classes (no C date/time port) and `_zoneinfo` re-exports
the carried `Lib/zoneinfo/_zoneinfo.py` class with a built-in UTC TZif map
because gpython has no IANA database. Phase 62 also adds the minimal
`internal/stdlib/sysconfig` shadow module that `Lib/zoneinfo/_tzpath.py`
imports; it shadows the carried `Lib/sysconfig/` until phase 74. Every
file under `Lib/` except this manifest is still byte-identical to the
v3.15.2 archive. Phase 93 evaluated the four rule-3 pure-Python fallbacks
(`_pydatetime.py`, `_pydecimal.py`, `_pyio.py`, `_py_warnings.py`) and
recorded their blockers and owning Part F phases in
`specs/02-language-upgrade/12-cpython-lib.md` Part 3 instead of stubbing
them.

Phase 63 adds the carried `Lib/os.py`, `Lib/glob.py` and `Lib/tempfile.py`
from the same v3.15.2 archive and retires the old Go `internal/stdlib/os`,
`internal/stdlib/glob` and `internal/stdlib/tempfile` modules; `os` is now the
carried pure-Python module over the Go `posix` accelerator. It adds the Go
accelerators `posix` (`internal/stdlib/os`), `_stat`, `_posixsubprocess`,
`fcntl`, `grp`, `pwd`, `resource`, `termios`, `syslog`, `mmap` and `select`,
plus `errno`, a minimal `atexit` and `_tokenize` pulled forward from phase 74
and phase 65. `pty` remains the carried `Lib/pty.py`; `stat.py`, `posixpath.py`,
`pathlib/`, `fnmatch.py`, `shutil.py`, `filecmp.py`, `fileinput.py` and
`linecache.py` are carried `Lib/` sources. Windows-only `nt`, `winreg` and
`msvcrt` stay out of scope; the Linux x86_64 `posix` layout is implemented.
Every carried `.py` file remains byte-identical to the v3.15.2 archive.

Every future migration edit is recorded here with this column set: original
v3.15.2 tag file, C extension replaced, Go package or fallback used, and date.

| Original tag file | C extension replaced | Go package or fallback | Date |
|---|---|---|---|

## Adding or updating a file later

1. **Updating the tree to a new CPython tag:** fetch the tag's archive from
   `https://codeload.github.com/python/cpython/tar.gz/refs/tags/<tag>`, record
   the URL, sha256, fetch date and size here, unpack it in scratch, and copy
   `Lib/` with the same exclusion rule. Update the carried counts. Do not copy
   from an installed Python prefix: installed trees contain build artefacts
   and may differ from the tag.
2. **Adding a module:** if the module is Python standard library and gpython
   does not provide it in Go, copy its `.py` file or package directory from the
   unpacked tag's `Lib/`, byte-for-byte. Keep `Lib/test/` out. Run
   `go test -tags=ci ./internal/stdlib/` to check the exclusion test.
3. **When gpython gains a Go implementation of a module that is in `Lib/`:**
   remove the module's top-level file or package directory from `Lib/` (for a
   package, remove the whole top-level directory only after deciding the fate
   of its submodules), add its row to the Go-provided modules table above, and
   extend the Go-provided list in `internal/stdlib/lib_tree_test.go`. Never
   keep a duplicate Python copy beside a Go module.
4. **Never edit a carried `.py` file in this directory in place for a port
   change.** A migration adaptation is made deliberately, recorded as a
   deviation in the spec and here, and the source it replaces is still
   traceable to the pinned tag. `__pycache__` and `.pyc` files are never
   committed; the check test fails if they appear.
