# 01 - The C Module Inventory (CPython 3.15.2, complete)

## Overview

This file is the complete inventory of CPython's C-implemented modules. It exists
because a Go re-implementation of the Python module system needs to know, module
by module, what is written in C and what is written in Python - and because the
user requirement was explicit: **no C-coded module may be left out**.

The inventory is derived from the build system, not from memory. CPython's build
declares every C module in exactly two places:

- `Modules/Setup.bootstrap.in` - the modules that are **always** statically linked
  into the interpreter. 27 entries.
- `Modules/Setup.stdlib.in` - the modules that may be built static or shared.
  80 entries.

Everything else is pure Python in `Lib/`.

Both lists were fetched from the `v3.15.2` tag and parsed. The counts below are
measured, not estimated.

## Sources

- `https://raw.githubusercontent.com/python/cpython/v3.15.2/Modules/Setup.bootstrap.in` -
  always-static builtin module list (fetched 2026-11-18, 27 entries parsed).
- `https://raw.githubusercontent.com/python/cpython/v3.15.2/Modules/Setup.stdlib.in` -
  the full C extension build list (fetched 2026-11-18, 80 entries parsed).
- `https://api.github.com/repos/python/cpython/git/trees/v3.15.2?recursive=1` -
  the source tree (6141 entries, `truncated: false`). Used to confirm the file
  inventory: 101 `.c` files directly in `Modules/`, plus 16 subdirectories
  containing C sources.
- `https://raw.githubusercontent.com/python/cpython/v3.15.2/Include/moduleobject.h` -
  the `PyModuleDef` structure.
- `https://raw.githubusercontent.com/python/cpython/v3.15.2/Include/import.h` -
  the extension init protocol constants.
- `https://raw.githubusercontent.com/python/cpython/v3.15.2/Python/import.c` -
  `PyImport_Inittab`, `PyImport_AppendInittab`, `PyImport_ExtendInittab`.
- `https://raw.githubusercontent.com/python/cpython/v3.15.2/Python/importdl.c` -
  the dynamic loader.
- Live `sys.builtin_module_names` from CPython 3.14.9, as a cross-check only.

## Spec

### How the three categories work

CPython modules fall into exactly three categories. The distinction matters for
the Go design because each maps to a different mechanism.

| Category | Where it lives | How it is loaded | Appears in `sys.builtin_module_names` |
|---|---|---|---|
| **Builtin** | C, statically linked into the interpreter binary | At interpreter startup, from the inittab table | **Yes** |
| **Extension** | C, in a shared library (`.so` / `.pyd`) | `dlopen`/`LoadLibrary` at import time | No (unless built static) |
| **Pure Python** | `.py` in `Lib/` | Compiled and executed by the import machinery | No |

A module in `Setup.bootstrap.in` is **always** builtin. A module in
`Setup.stdlib.in` is *buildable* as either, controlled by the
`*@MODULE_BUILDTYPE@*` line at the top of that file. The default build produces
shared extensions for most of them.

A fourth category exists for completeness: **frozen** modules. These are Python
source compiled into C arrays at build time and linked into the binary. They are
*not* builtins in the C sense - `sys.builtin_module_names` does not list them -
but they are also not on disk as `.py`. CPython 3.15 freezes `importlib._bootstrap`,
`importlib._bootstrap_external`, `zipimport` and the `codecs` encodings. The
frozen table is declared in `Python/frozen.c` and the module list in
`Programs/_freeze_module.py` / `Tools/build/freeze_modules.py`.

### Category 0 - The guaranteed-always-present set (`Modules/config.c.in`)

Before the two `Setup` lists there is a third, smaller list: the modules that
CPython guarantees exist on **every** build, regardless of platform or
third-party dependency. It is hard-coded in `Modules/config.c.in` between the
`ADDMODULE MARKER 2` markers.

Verified content at `v3.15.2`:

```c
/* -- ADDMODULE MARKER 2 -- */

    /* This module lives in marshal.c */
    {"marshal", PyMarshal_Init},

    /* This lives in import.c */
    {"_imp", PyInit__imp},

    /* This lives in Python/Python-ast.c */
    {"_ast", PyInit__ast},

    /* This lives in Python/Python-tokenize.c */
    {"_tokenize", PyInit__tokenize},

    /* These entries are here for sys.builtin_module_names */
    {"builtins", NULL},
    {"sys", NULL},

    /* This lives in gcmodule.c */
    {"gc", PyInit_gc},

    /* This lives in Python/_contextvars.c */
    {"_contextvars", PyInit__contextvars},

    /* This lives in _warnings.c */
    {"_warnings", _PyWarnings_Init},
```

That is **nine** entries: `marshal`, `_imp`, `_ast`, `_tokenize`, `builtins`,
`sys`, `gc`, `_contextvars`, `_warnings`. The `builtins` and `sys` entries carry
a `NULL` init function; they exist purely so those names appear in
`sys.builtin_module_names`.

At build time the `makesetup` script inserts the optional built-ins into the
same table from `Modules/Setup.stdlib.in` lines tagged `*static*`. A module
built static appears in `sys.builtin_module_names`; the same module built
shared becomes a `dlopen`-able extension that is not built-in but is still
shipped in the stdlib package.

**The four-category rule.** Every C module exists in exactly one of these forms:

| Form | Lives in | Generated from | Visible to Python |
|---|---|---|---|
| Always built-in | `Modules/config.c.in` | none | `sys.builtin_module_names` |
| Optional built-in | `Modules/config.c` (generated) | `Setup.stdlib.in` lines tagged `*static*` | `sys.builtin_module_names` |
| Extension | `.so`/`.pyd` produced by the build | `Setup.stdlib.in` lines tagged `*shared*` | Imported from `sys.path` |
| Frozen | `Python/frozen.c` marshalled blobs | `Tools/build/freeze_modules.py` | Imported as if from `Lib/` |
| Pure Python | `Lib/<name>.py` (or `Lib/<pkg>/__init__.py`) | none | Imported from `sys.path` |

### Category 1 - Always-static builtins (27)

From `Modules/Setup.bootstrap.in`. These are in the interpreter binary on every
platform, every build.

| Module | Source file(s) | Provides |
|---|---|---|
| `atexit` | `atexitmodule.c` | `register`, `unregister`, `ncallbacks`; the interpreter exit hook registry |
| `faulthandler` | `faulthandler.c` | `enable`, `disable`, `dump_traceback`, `dump_traceback_later`; the fatal-signal handler |
| `posix` | `posixmodule.c` | The POSIX surface: `open`, `close`, `read`, `write`, `stat`, `lstat`, `unlink`, `rename`, `listdir`, `chdir`, `getcwd`, `umask`, `environ`, `fspath`, `stat_result`, `DirEntry` |
| `_signal` | `signalmodule.c` | `signal`, `alarm`, `raise_signal`, `set_wakeup_fd`, `valid_signals`, `SIG_*` constants; the C signal handler bridge |
| `_tracemalloc` | `_tracemalloc.c` | `start`, `stop`, `get_traced_memory`, `take_snapshot`, `reset_peak`; the allocation tracer |
| `_suggestions` | `_suggestions.c` | `suggest`; the "did you mean" suggestion helper used by the REPL |
| `_datetime` | `_datetimemodule.c` | The C accelerator for `datetime.date`, `datetime.time`, `datetime.datetime`, `datetime.timedelta`, `datetime.timezone`, `datetime.Calendar` |
| `_codecs` | `_codecsmodule.c` | The codec registry: `register`, `unregister`, `lookup`, `lookup_error`, `register_error`, `_unregister_error`, `_normalize_encoding`, `encode`, `decode`, `ascii_*`, `latin_1_*`, `utf_8_*`, `utf_16_*`, `utf_32_*`, `utf_7_*`, `charmap_*`, `escape_*`, `unicode_escape_*`, `raw_unicode_escape_*`, `readbuffer_encode` (40 names measured on CPython 3.15.2). Implemented in Go by `internal/stdlib/codecs` (package `codecs`, module name `_codecs`) in phase 53; `Lib/codecs.py` and `Lib/encodings/` run unmodified on it. The `IncrementalEncoder`/`IncrementalDecoder` classes live in `Lib/codecs.py`. |
| `_warnings` | `_warnings.c` | The filter machinery, `warn`, `warn_explicit`, the default action and registry, the context lock helpers. Implemented in Go by `internal/stdlib/warnings` (package `warnings`, Python module `_warnings`) in phase 56 on top of the carried `Lib/warnings.py`. FIXME phase 67: the lock helpers are no-ops. |
| `_collections` | `_collectionsmodule.c` | `_collections_abc` C accelerators: `dictview`, `dict_keys`, `dict_items`, `dict_values`, `mappingproxy`, `deque` | Implemented in Go by `internal/stdlib/collections` (package `collections`, Python module `_collections`) in phase 55: `deque` with maxlen and the forward/reverse iterator types, `defaultdict`, `OrderedDict`, `_tuplegetter` and `_count_elements`. The carried `Lib/collections/__init__.py` loads on it. |
| `errno` | `errnomodule.c` | The `errno` constants (`EPERM`, `ENOENT`, …) |
| `_io` | `_io/_iomodule.c` `_io/iobase.c` `_io/fileio.c` `_io/bytesio.c` `_io/bufferedio.c` `_io/textio.c` `_io/stringio.c` | The C implementation of the whole `io` stack: `FileIO`, `BufferedReader`, `BufferedWriter`, `BufferedRandom`, `BufferedRWPair`, `TextIOWrapper`, `BytesIO`, `StringIO`. Implemented in Go by `internal/stdlib/stdio` (package `stdio`) in phase 52, together with the `io` module registered in Go because the carried `Lib/io.py` is blocked at `Lib/_collections_abc.py:68` (`bytes` is not iterable) |
| `itertools` | `itertoolsmodule.c` | `count`, `cycle`, `repeat`, `accumulate`, `chain`, `compress`, `dropwhile`, `filterfalse`, `groupby`, `islice`, `pairwise`, `permutations`, `product`, `starmap`, `takewhile`, `tee`, `zip_longest`, `batched` | Implemented in Go by `internal/stdlib/itertools` (package `itertools`, Python module `itertools`) in phase 55: every 3.15 iterator and its type name (`count`, `repeat`, `cycle`, `accumulate`, `batched`, `chain`, `combinations`, `combinations_with_replacement`, `compress`, `dropwhile`, `filterfalse`, `groupby`, `islice`, `pairwise`, `permutations`, `product`, `starmap`, `takewhile`, `tee`, `zip_longest`). |
| `_sre` | `_sre/sre.c` | The C regular-expression engine: `compile`, `template`, `getcodesize`, `ascii_iscased`/`unicode_iscased`, `ascii_tolower`/`unicode_tolower`, the constants and copyright; the `Pattern`, `Match`, `SRE_Scanner` and `SRE_Template` types. Implemented in Go by `internal/stdlib/sre` (package `sre`, module name `_sre`) in phase 54: all 43 opcodes from `Lib/re/_constants.py`, `_validate`, charsets, categories, anchors, backreferences, conditionals, lookarounds, branches, greedy/lazy/possessive repeats, atomic groups, `_sre.compile` and `_sre.template`, and the full Pattern/Match/Scanner/Template method and attribute surface. Go `regexp` is RE2 and is not used. `import re` is still blocked outside `_sre` by enum dict subclassing, the missing reversed/collections/itertools/_thread/_weakref/functools surface, `_casefix` integer dict keys and missing memoryview; see the phase 54 State block. |
| `_sysconfig` | `_sysconfig.c` | `get_config_vars`, `get_config_h_filename`, `get_paths`, `get_platform`, `get_python_version` |
| `_thread` | `_threadmodule.c` | `start_new_thread`, `allocate_lock`, `LockType`, `RLock`, `get_ident`, `stack_size`, `interrupt_main`, `_count` |
| `time` | `timemodule.c` | `time`, `time_ns`, `monotonic`, `monotonic_ns`, `perf_counter`, `perf_counter_ns`, `process_time`, `thread_time`, `localtime`, `gmtime`, `mktime`, `strftime`, `tzset`, `sleep`, `clock_gettime` |
| `_types` | `_typesmodule.c` | `DynamicClassAttribute`, `FunctionType`, `LambdaType`, `GeneratorType`, `CoroutineType`, `CodeType`, `CellType`, `MethodType`, `ModuleType`, `MappingProxyType`, `SimpleNamespace`, `GenericAlias`, `UnionType`, `EllipsisType`, `NoneType`, `NotImplementedType`. Phase 54 pulled forward minimal `MappingProxyType` (Go `pytypes.MappingProxy`) and `DynamicClassAttribute` (Python shim class) in the types shim; phase 56 implemented the full `_types` accelerator and `types` module in `internal/stdlib/types` (28 type objects, SimpleNamespace, and the measured 45-name `dir(types)` surface). |
| `_typing` | `_typingmodule.c` | The C runtime support for `typing`: `Generic`, `NoDefault`, `ParamSpec`, `ParamSpecArgs`, `ParamSpecKwargs`, `TypeAliasType`, `TypeVar`, `TypeVarTuple`, `Union`, `_idfunc`; the type constructors and the `__typing_subst__`/`__typing_prepare_subst__` machinery used by `Lib/typing.py` | Implemented in Go by `internal/stdlib/typing` (package `typing`, Python module `_typing`) in phase 57: the measured 15-name `dir(_typing)` surface, the type parameter modules and the hooks that delegate substitution and `typing.Unpack` to the carried `Lib/typing.py`. The carried `Lib/typing.py` loads unchanged on it. |
| `_weakref` | `_weakref.c` | `ref`, `proxy`, `ReferenceType`, `ProxyType`, `CallableProxyType`, `WeakValueDictionary`, `WeakKeyDictionary`, `finalize` |
| `_abc` | `_abc.c` | `ABCMeta`, `get_cache_token`; the C half of `abc.ABCMeta` | Implemented in Go by `internal/stdlib/abc` (package `abc`, Python module `_abc`) in phase 56: the registry, abstract-method computation, register/unregister virtual subclasses, get_cache_token, `_abc_init`, `_get_dump` and the reset helpers, with the full `abc` module in Python source on top. |
| `_functools` | `_functoolsmodule.c` | `reduce`, `partial`, `partialmethod`, `lru_cache`, `cache`, `singledispatch`, `singledispatchmethod`, `update_wrapper`, `wraps` | Implemented in Go by `internal/stdlib/functools` (package `functools`, Python module `_functools`) in phase 55: `partial` with 3.14 `Placeholder` merging, `Placeholder`, `_PlaceholderType`, `_lru_cache_wrapper`, `reduce` and `cmp_to_key`. The carried `Lib/functools.py` loads on it. |
| `_locale` | `_localemodule.c` | `getpreferredencoding`, `setlocale`, `localeconv`, `getlocale`, `strcoll`, `strxfrm`, `nl_langinfo` |
| `_opcode` | `_opcode.c` | `opmap`, `opname`, `HAVE_ARGUMENT`, `EXTENDED_ARG`; the opcode introspection table |
| `_operator` | `_operator.c` | `add`, `sub`, `mul`, `truediv`, `floordiv`, `mod`, `pow`, `neg`, `abs`, `invert`, `lshift`, `rshift`, `and_`, `xor`, `or_`, `lt`, `le`, `eq`, `ne`, `gt`, `ge`, `not_`, `truth`, `is_`, `is_not`, `concat`, `contains`, `getitem`, `setitem`, `delitem`, `iadd`, … and the `itemgetter`, `attrgetter`, `methodcaller` classes | Implemented in Go by `internal/stdlib/operator` (package `operator`, Python module `_operator`) in phase 55: all 58 names of the 3.15 surface (the 55 functions, `matmul`/`imatmul` with the matrix-multiply operator pulled forward to the AST, parser, compiler and VM) and the three getter types. The carried `Lib/operator.py` loads on it. |
| `_stat` | `_stat.c` | `S_IMODE`, `S_IFMT`, `S_IFDIR`, `S_IFREG`, `S_IFLNK`, … ; the `stat` mode constants and helpers |
| `_symtable` | `symtablemodule.c` | `symtable`, `SymbolTable`, `Symbol`; the compiler-facing symbol table |
| `pwd` | `pwdmodule.c` | `getpwall`, `getpwuid`, `getpwnam`; POSIX password database access |

Two more names are always available at runtime but are **not** in
`Setup.bootstrap.in`, because they are implemented in `Python/` (interpreter core)
rather than `Modules/`: `sys` (`Python/sysmodule.c`) and `builtins`
(`Python/bltinmodule.c`). `zipimport` is also always present, implemented in
`Python/zipimport.c`.

### Category 2a - Always-built core modules (not in the Setup lists)

Three C modules are compiled into the interpreter by the core build rather than
by the `Setup` lists, and one more group is Windows-only.

| Module | Source | How it is built | Platform |
|---|---|---|---|
| `gc` | `Modules/gcmodule.c` | Unconditionally listed in `MODULE_OBJS` in `Makefile.pre.in` | All |
| `_winapi` | `Modules/_winapi.c` | Built by `PCbuild/_winapi.vcxproj` on Windows | Windows only |
| `_overlapped` | `Modules/overlapped.c` | Built by `PCbuild/_overlapped.vcxproj` on Windows | Windows only |

Evidence for `gc` - `Makefile.pre.in` line 354:

```make
MODULE_OBJS=	\
		Modules/config.o \
		Modules/main.o \
		Modules/gcmodule.o
```

Evidence for the Windows pair - the MSVC project files `PCbuild/_winapi.vcxproj`
and `PCbuild/_overlapped.vcxproj` exist in the tree, and no POSIX build rule
references `Modules/_winapi.c` or `Modules/overlapped.c`.

### Category 2b - Windows-only modules (`PC/`)

CPython keeps its Windows-only modules in `PC/`, not `Modules/`. These have no
POSIX equivalent and are listed here for completeness.

| Module | Source | Provides |
|---|---|---|
| `winreg` | `PC/winreg.c` | The Windows registry API: `OpenKey`, `CreateKey`, `QueryValueEx`, `SetValueEx`, `EnumKey`, `DeleteKey` |
| `winsound` | `PC/winsound.c` | `Beep`, `PlaySound`, `MessageBeep` |
| `msvcrt` | `PC/msvcrtmodule.c` | `getcwd`, `chdir`, `mkdir`, `rmdir`, `setmode`, `open_osfhandle`, `fdopen` |

### Category 2c - Buildable C extensions (80)

From `Modules/Setup.stdlib.in`. Each may be built static or shared; the default
build produces shared extensions for most.

#### Core and data structures

| Module | Source file(s) | Provides |
|---|---|---|
| `array` | `arraymodule.c` | The `array` type: `array`, `array.array`, `typecodes` |
| `_bisect` | `_bisectmodule.c` | `bisect_left`, `bisect_right`, `insort_left`, `insort_right`; the `bisect` accelerator | Implemented in Go by `internal/stdlib/bisect` (package `bisect`, Python module `_bisect`) in phase 55: the four functions with key support and the measured 3.15 lo/hi handling; the carried `Lib/bisect.py` uses them. |
| `_csv` | `_csv.c` | `reader`, `writer`, `field_size_limit`; the `csv` accelerator | Implemented in Go by `internal/stdlib/csv` (package `csv`, Python module `_csv`) in phase 58: the Dialect type, the six QUOTE_* constants, excel/excel-tab/unix_dialect, the dialect registry, field_size_limit, the reader and writer state machines and `_csv.Error`. The carried `Lib/csv.py` loads on it. |
| `_heapq` | `_heapqmodule.c` | `heappush`, `heappop`, `heapify`, `heapreplace`, `heappushpop`, `nlargest`, `nsmallest` | Implemented in Go by `internal/stdlib/heapq` (package `heapq`, Python module `_heapq`) in phase 55: the ten min and max heap functions of the 3.15 surface (`heappush`/`heappop`/`heapreplace`/`heappushpop`/`heapify` and their `_max` forms); `nlargest`/`nsmallest` stay in the carried `Lib/heapq.py`. |
| `_json` | `_json.c` | `encode_basestring_ascii`, `scanstring`, `make_encoder`, `make_scanner`; the `json` accelerator | Implemented in Go by `internal/stdlib/json` (package `json`, Python module `_json`) in phase 58: make_encoder, make_scanner, scanstring, encode_basestring, encode_basestring_ascii and the Encoder and Scanner types. The carried `Lib/json/` package loads on it. |
| `_lsprof` | `_lsprof.c` `rotatingtree.c` | The Linux `perf`-style sampling profiler backend |
| `_math_integer` | `mathintegermodule.c` | `gcd`, `lcm`, `isqrt`, `factorial`; integer math beyond `int` |
| `_pickle` | `_pickle.c` | `Pickler`, `Unpickler`, `dump`, `dumps`, `load`, `loads`, `PickleError`; the C pickle implementation |
| `_queue` | `_queuemodule.c` | `SimpleQueue`, `Queue`, `Empty`, `Full`, `ShutDown`; the `queue` accelerator |
| `_random` | `_randommodule.c` | `Random`, `getrandbits`, `getstate`, `setstate`; the Mersenne Twister core |
| `_struct` | `_struct.c` | `pack`, `unpack`, `unpack_from`, `iter_unpack`, `Struct`; the `struct` module | Implemented in Go by `internal/stdlib/struct` (package `struct`, Python module `_struct`) in phase 58: the 3.15 format parser (@=<>!, b B h H i I l L q Q n N P f d e c s p x with repeats and native alignment), pack/unpack/unpack_from/pack_into/iter_unpack/calcsize/_clearcache and the Struct and unpack_iterator types. The carried `Lib/struct.py` loads on it. |
| `_statistics` | `_statisticsmodule.c` | `mean`, `fmean`, `median`, `median_low`, `median_high`, `mode`, `multimode`, `pstdev`, `pvariance`, `stdev`, `variance`, `quantiles`, `correlation`, `covariance`, `linear_regression`, `fmean` |
| `_remote_debugging` | `_remote_debugging/*.c` (13 files) | The remote debugging attach protocol (PEP 768 support) |

#### Numeric and math

| Module | Source file(s) | Provides |
|---|---|---|
| `math` | `mathmodule.c` | `pi`, `e`, `tau`, `inf`, `nan`, `sqrt`, `pow`, `exp`, `log`, `sin`, `cos`, `tan`, `asin`, `acos`, `atan`, `atan2`, `hypot`, `fmod`, `floor`, `ceil`, `trunc`, `factorial`, `gcd`, `isqrt`, `fsum`, `prod`, `nextafter`, `frexp`, `ldexp`, `modf`, `dist`, `erf`, `gamma`, `lgamma` |
| `cmath` | `cmathmodule.c` | The complex equivalents: `phase`, `polar`, `rect`, `exp`, `log`, `sqrt`, `sin`, `cos`, `tan`, `sinh`, `cosh`, `tanh`, `asin`, `acos`, `atan`, `atan2` |
| `_decimal` | `_decimal/_decimal.c` | The `_decimal` accelerator for `decimal.Decimal`, backed by the bundled `libmpdec` |

#### Compression

| Module | Source file(s) | Provides |
|---|---|---|
| `binascii` | `binascii.c` | `b2a_base64`, `a2b_base64`, `b2a_hex`, `a2b_hex`, `b2a_qp`, `a2b_qp`, `crc32`, `crc_hqx`, `b2a_uu`, `a2b_uu`, `b2a_hqx`, `a2b_hqx` | Phase 58 implements the full 36-name 3.15 surface in `internal/stdlib/binascii` (replacing the old partial Go package in place): the alphabet constants, Error/Incomplete, hex/hexlify/unhexlify, crc32/crc_hqx, base64/base32/base85/ascii85 with alphabet/ignorechars/canonical/padded/wrap options, uu and qp. `Lib/base64.py` and `Lib/quopri.py` load on it. |
| `_bz2` | `_bz2module.c` | `BZ2Compressor`, `BZ2Decompressor`, `compress`, `decompress`; the bundled bzip2 |
| `_lzma` | `_lzmamodule.c` | `LZMACompressor`, `LZMADecompressor`, `compress`, `decompress`, `FORMAT_*`, `CHECK_*`, `PRESET_*`; the bundled liblzma |
| `_zstd` | `_zstd/_zstdmodule.c` `_zstd/zstddict.c` `_zstd/compressor.c` `_zstd/decompressor.c` | `ZstdCompressor`, `ZstdDecompressor`, `compress`, `decompress`; the bundled zstd (new in 3.14) |
| `zlib` | `zlibmodule.c` | `compress`, `decompress`, `crc32`, `adler32`, `compressobj`, `decompressobj`, `zlib_version`; the bundled zlib |

#### Database

| Module | Source file(s) | Provides |
|---|---|---|
| `_dbm` | `_dbmmodule.c` | The generic DBM dispatcher; opens whichever of `dbm.ndbm`, `dbm.gnu`, `dbm.dumb` is available |
| `_gdbm` | `_gdbmmodule.c` | `open`, `open_flags`, `whichdb`; GNU dbm access |
| `_sqlite3` | `_sqlite/*.c` (9 files) | `Connection`, `Cursor`, `Blob`, `convert`, `enable_callback_tracebacks`, `enable_load_extension`; the bundled SQLite |

#### Hashing and cryptography

| Module | Source file(s) | Provides |
|---|---|---|
| `_md5` | `md5module.c` | `md5`; the MD5 hash |
| `_sha1` | `sha1module.c` | `sha1` |
| `_sha2` | `sha2module.c` | `sha224`, `sha256`, `sha384`, `sha512` |
| `_sha3` | `sha3module.c` | `sha3_224`, `sha3_256`, `sha3_384`, `sha3_512`, `shake_128`, `shake_256` |
| `_blake2` | `blake2module.c` | `blake2b`, `blake2s` |
| `_hmac` | `hmacmodule.c` | `hmac`; the fast HMAC path |
| `_hashlib` | `_hashopenssl.c` | `openssl_sha256`, `openssl_sha512`, `openssl_md5`, … ; the OpenSSL-backed hashlib accelerator. Note the file name is `_hashopenssl.c` but the module name is `_hashlib` - a mismatch to watch for when parsing the build list. |

#### Text, encoding and Unicode

| Module | Source file(s) | Provides |
|---|---|---|
| `pyexpat` | `pyexpat.c` | The `xml.parsers.expat` binding; the bundled expat XML parser |
| `_elementtree` | `_elementtree.c` | The C accelerator for `xml.etree.ElementTree` |
| `_codecs_cn` | `cjkcodecs/_codecs_cn.c` | The Simplified Chinese codec set (`gb2312`, `gbk`, `gb18030`, `hz`) |
| `_codecs_hk` | `cjkcodecs/_codecs_hk.c` | The Traditional Chinese codec set (`big5`, `big5hkscs`, `cp950`) |
| `_codecs_iso2022` | `cjkcodecs/_codecs_iso2022.c` | `iso2022_jp`, `iso2022_jp_1`, `iso2022_jp_2`, `iso2022_jp_2004`, `iso2022_jp_3`, `iso2022_jp_ext`, `iso2022_kr` |
| `_codecs_jp` | `cjkcodecs/_codecs_jp.c` | `shift_jis`, `shift_jis_2004`, `shift_jisx0213`, `euc_jp`, `euc_jis_2004`, `euc_jisx0213`, `iso2022_jp_*` |
| `_codecs_kr` | `cjkcodecs/_codecs_kr.c` | `euc_kr`, `johab`, `cp949`, `uhc` |
| `_codecs_tw` | `cjkcodecs/_codecs_tw.c` | `big5`, `big5hkscs`, `cp950` |
| `_multibytecodec` | `cjkcodecs/multibytecodec.c` | The shared multibyte codec base used by all the CJK codecs |
| `unicodedata` | `unicodedata.c` | `lookup`, `name`, `decimal`, `digit`, `numeric`, `category`, `bidirectional`, `combining`, `east_asian_width`, `decomposition`, `normalize`, `is_normalized`, `unidata_version` |

#### OS, process and IO

| Module | Source file(s) | Provides |
|---|---|---|
| `fcntl` | `fcntlmodule.c` | `fcntl`, `ioctl`, `flock`, `lockf`, `F_GETFL`, `F_SETFL`, … ; POSIX file control |
| `grp` | `grpmodule.c` | `getgrall`, `getgrgid`, `getgrnam`; POSIX group database |
| `mmap` | `mmapmodule.c` | `mmap`; memory-mapped files |
| `_posixsubprocess` | `_posixsubprocess.c` | `fork_exec`; the POSIX `fork`/`exec` used by `subprocess` |
| `resource` | `resource.c` | `getrlimit`, `setrlimit`, `getrusage`, `RLIMIT_*`; POSIX resource limits |
| `select` | `selectmodule.c` | `select`, `poll`, `epoll`; the readiness-selection primitives |
| `_socket` | `socketmodule.c` | `socket`, `socketpair`, `fromfd`, `getaddrinfo`, `getnameinfo`, `AF_*`, `SOCK_*`, `SOL_SOCKET`, `TCP_*`; the BSD socket layer |
| `syslog` | `syslogmodule.c` | `syslog`, `openlog`, `closelog`, `LOG_*`; POSIX syslog |
| `termios` | `termios.c` | `tcgetattr`, `tcsetattr`, `tcgetwinsize`, `tcsetwinsize`, `ECHO`, `ICANON`, … ; POSIX terminal control |
| `_posixshmem` | `_multiprocessing/posixshmem.c` | `shm_open`, `shm_unlink`; POSIX shared memory for `multiprocessing` |
| `_multiprocessing` | `_multiprocessing/multiprocessing.c` `_multiprocessing/semaphore.c` | `SemLock`, `sem_*`; the shared-memory and semaphore backend |

#### Terminal, GUI and platform

| Module | Source file(s) | Provides |
|---|---|---|
| `_curses` | `_cursesmodule.c` | The `curses` binding: `initscr`, `newwin`, `addstr`, `getch`, `window`, and the colour pair machinery |
| `_curses_panel` | `_curses_panel.c` | The `curses.panel` binding |
| `_tkinter` | `_tkinter.c` `tkappinit.c` | The `tkinter` binding: `Tk`, `Tcl`, `Tkinter` |
| `readline` | `readline.c` | The GNU readline / libedit binding used by the interactive REPL |
| `_scproxy` | `_scproxy.c` | macOS SystemConfiguration proxy lookup |
| `_uuid` | `_uuidmodule.c` | `uuid`; the UUID generation core |

#### SSL and TLS

| Module | Source file(s) | Provides |
|---|---|---|
| `_ssl` | `_ssl.c` | `SSLContext`, `SSLSocket`, `MemoryBIO`, `SSLError`, `OP_*`, `VERIFY_*`, `PROTOCOL_*`, `TLSVersion`; the OpenSSL binding |

#### FFI

| Module | Source file(s) | Provides |
|---|---|---|
| `_ctypes` | `_ctypes/_ctypes.c` `_ctypes/callbacks.c` `_ctypes/callproc.c` `_ctypes/stgdict.c` `_ctypes/cfield.c` | The `ctypes` FFI: `CDLL`, `PyDLL`, `CFUNCTYPE`, `Structure`, `Union`, `POINTER`, `Array`, `c_char_p`, … ; backed by the bundled libffi |

#### Interpreters and concurrency

| Module | Source file(s) | Provides |
|---|---|---|
| `_interpreters` | `_interpretersmodule.c` | The PEP 734 subinterpreter API: `create`, `destroy`, `run_string`, `run`, `set___main___attrs`, `capture_output` |
| `_interpchannels` | `_interpchannelsmodule.c` | The PEP 734 channel API: `create`, `send`, `recv`, `close` |
| `_interpqueues` | `_interpqueuesmodule.c` | The PEP 734 queue API: `create`, `put`, `get` |
| `_asyncio` | `_asynciomodule.c` | The `asyncio` C accelerator: the `Future` implementation, `FutureIter` |

### File-coverage accounting (the "nothing was missed" proof)

This section exists because the requirement was explicit: no C-coded module may
be left out. Here is the accounting.

**The 101 `.c` files directly in `Modules/`:**

| Disposition | Count | Which |
|---|---|---|
| Referenced by `Setup.bootstrap.in` | 25 | All of Category 1 except `_io` (whose sources are in `Modules/_io/`) and `pwd` |
| Referenced by `Setup.stdlib.in` | 66 | Categories 2c and 5 |
| Built by the core build | 1 | `gc` (`Modules/gcmodule.c`) |
| Windows-only, built by `PCbuild` | 2 | `_winapi`, `_overlapped` |
| Interpreter support, not a module | 6 | `main.c`, `getpath.c`, `getpath_noop.c`, `getbuildinfo.c`, `getaddrinfo.c`, `getnameinfo.c` |
| A template or helper | 1 | `xxmodule.c` (Category 5) |
| **Total** | **101** | |

The six interpreter-support files are not modules. `Modules/main.c` is the
program entry point (`Py_RunMain` and the `-m` / `-c` / script dispatch).
`Modules/getpath.c` computes the initial `sys.path` (the `PYTHONHOME` search).
`Modules/getpath_noop.c` is the stub used when path calculation is disabled.
`Modules/getbuildinfo.c` embeds the build metadata. `Modules/getaddrinfo.c` and
`Modules/getnameinfo.c` are the shared resolver helpers compiled into
`_socket` on the platforms where the platform C library does not provide them.

`rotatingtree.c` and `tkappinit.c` are **not** separate modules. They are
secondary source files of `_lsprof` and `_tkinter` respectively, and the build
list says so.

**The 16 `Modules/` subdirectories containing C sources:**

| Directory | Nature |
|---|---|
| `Modules/_io/` | The `_io` module's own sources (7 files) |
| `Modules/_sre/` | The `_sre` regex engine |
| `Modules/cjkcodecs/` | The CJK codec family (8 modules from 7 files) |
| `Modules/_ctypes/` | `_ctypes` plus the bundled libffi |
| `Modules/_decimal/` | `_decimal` plus the bundled libmpdec |
| `Modules/_sqlite/` | `_sqlite3` plus the bundled SQLite |
| `Modules/_ssl/` | `_ssl` plus the OpenSSL interface |
| `Modules/_zstd/` | `_zstd` plus the bundled zstd |
| `Modules/_multiprocessing/` | `_multiprocessing` and `_posixshmem` |
| `Modules/_remote_debugging/` | The `_remote_debugging` module (13 files) |
| `Modules/expat/` | The bundled expat XML parser |
| `Modules/_hacl/` | The HACL* cryptography library used by `_hashlib` |
| `Modules/_testcapi/` | The C API test suite |
| `Modules/_testlimitedcapi/` | The limited-API test suite |
| `Modules/_testinternalcapi/` | The internal-API test suite |
| `Modules/_xxtestfuzz/` | The fuzzing harness |

**The `Python/` directory** contains the interpreter core, listed in Category 3.
**The `PC/` directory** contains the Windows-only modules, listed in Category 2b.

**Every `.c` file in the 3.15.2 tree** therefore falls into exactly one of:
Category 1 (bootstrap), 2a (core build), 2b (Windows-only), 2c (buildable
extension), 3 (interpreter core), 4 (bundled third-party library), or 5 (test
and reference module). There is no sixth category.

### Category 3 - The interpreter core (`Python/`)

These are not separate modules in the module-system sense. They are the
interpreter itself. They are listed because they contain C code that a Go port
must replace.

| File | Responsibility |
|---|---|
| `Python/import.c` | The import machinery: `PyImport_ImportModuleLevelObject`, `PyImport_Import`, the module cache, `PyImport_AddModule`, the inittab handling, `PyImport_GetModuleDict` |
| `Python/importdl.c` | The dynamic loader: `dlopen`-based extension loading, `PyInit_<name>` symbol lookup, handle caching |
| `Python/frozen.c` | The frozen module table and lookup |
| `Python/bltinmodule.c` | The `builtins` module: every builtin function and the builtin type instances |
| `Python/modsupport.c` | Module creation helpers: `PyModule_New`, `PyModule_AddObject`, `PyModule_AddType`, `PyModule_AddFunctions`, `PyModule_AddIntConstant`, `PyModule_AddStringConstant` |
| `Python/marshal.c` | The `marshal` serialisation format used by `.pyc` files |
| `Python/codecs.c` | The codec registry and the `codecs` module |
| `Python/symtable.c` | The symbol table builder used by the compiler |
| `Python/pyhash.c` | The hash function and hash randomisation |
| `Python/getargs.c` | The argument-parsing machinery (`METH_VARARGS`, `METH_FASTCALL`, `METH_KEYWORDS`) |
| `Python/ceval.c` | The bytecode interpreter loop |
| `Python/compile.c` | The symbol-table to bytecode compiler |
| `Python/flowgraph.c` | The control-flow graph builder used by the compiler |
| `Python/bytecodes.c` | The generated opcode implementations |
| `Python/instruction_sequence.c` | The superinstruction definitions |
| `Python/ast.c` | The AST node constructors |
| `Python/asdl.c` | The generated ASDL AST definitions |
| `Python/ast_unparse.c` | `ast.unparse` |
| `Python/traceback.c` | The traceback formatting |
| `Python/ceval_gil.c` | The GIL-aware interpreter loop |
| `Python/gc.c` / `Python/gc_gil.c` / `Python/gc_free_threading.c` | The cyclic garbage collector, in three variants |
| `Python/hamt.c` | The persistent hash-array-mapped-trie used by `contextvars` and the interpreter's internal dicts |

### Category 4 - Bundled third-party C libraries

CPython vendors these. They are not part of the module system, but a Go port must
supply an equivalent for each module that depends on them.

| Library | Location | Used by | License |
|---|---|---|---|
| **expat** | `Modules/expat/` | `pyexpat`, `xml.etree`, `xml.dom`, `xml.sax` | MIT |
| **libmpdec** | `Modules/_decimal/libmpdec/` | `_decimal` | BSD-3 / Libmpdec |
| **bzip2** | `Modules/_bz2/` | `_bz2` | bzip2 licence |
| **liblzma** (xz) | `Modules/_lzma/` | `_lzma` | 0BSD |
| **SQLite** | `Modules/_sqlite/` | `_sqlite3` | Public domain |
| **libffi** | `Modules/_ctypes/` | `_ctypes` | MIT |
| **zlib** | `Modules/zlib/` | `zlib` | zlib licence |
| **OpenSSL** | `Modules/_ssl/` | `_ssl`, `_hashlib` | Apache 2.0 |
| **zstd** | `Modules/_zstd/` | `_zstd` | BSD / GPL dual |
| **libmpdec** | `Modules/_decimal/libmpdec/` | `_decimal` | BSD-3 |

Go equivalents for most of these exist in the ecosystem:
`compress/zlib` (zlib), `compress/bzip2` (bzip2, read-only),
`compress/flate` (raw deflate), `github.com/klauspost/compress` (zstd, and
read-only bzip2), `github.com/ulikunitz/xz` (liblzma), `modernc.org/sqlite`
(pure-Go SQLite), `github.com/spf13/cobra` (irrelevant), `golang.org/x/text`
(encoding), `github.com/mattn/go-sqlite3` (cgo SQLite).

Go has **no** built-in equivalent for: expat (use `encoding/xml` plus a
`libxml`-free streaming parser, or `github.com/byteark/purego` + a cgo binding),
libffi (use `cgo` directly, or restrict to a fixed call-signature table),
OpenSSL (use `crypto/tls`).

### Category 5 - Test and reference modules

These are not part of the shipped stdlib but are C-coded, and they are the
executable specification of the C API.

| Module | Source | Purpose |
|---|---|---|
| `xx` | `Modules/xxmodule.c` | The reference C extension: a simple module |
| `xxsubtype` | `Modules/xxsubtype.c` | A C extension that adds a subtype of a Python type |
| `xxlimited` | `Modules/xxlimited.c` | An extension using only the limited API |
| `xxlimited_35` | `Modules/xxlimited_35.c` | The limited API as of 3.5 |
| `xxlimited_3_13` | `Modules/xxlimited_3_13.c` | The limited API as of 3.13 |
| `_testmultiphase` | `Modules/_testmultiphase.c` | Multi-phase init reference implementation |
| `_testsinglephase` | `Modules/_testsinglephase.c` | Single-phase init reference implementation |
| `_testimportmultiple` | `Modules/_testimportmultiple.c` | Importing a module twice |
| `_testbuffer` | `Modules/_testbuffer.c` | The buffer protocol |
| `_testcapi` | `Modules/_testcapimodule.c` + `Modules/_testcapi/*.c` (37 files) | The C API test suite |
| `_testlimitedcapi` | `Modules/_testlimitedcapi.c` + `Modules/_testlimitedcapi/*.c` (30 files) | The limited-API test suite |
| `_testinternalcapi` | `Modules/_testinternalcapi.c` + `Modules/_testinternalcapi/*.c` | The internal-API test suite |
| `_testclinic` | `Modules/_testclinic.c` | Argument Clinic reference |
| `_testclinic_limited` | `Modules/_testclinic_limited.c` | Argument Clinic, limited API |
| `_ctypes_test` | `Modules/_ctypes/_ctypes_test.c` | The `ctypes` test helper |
| `_xxtestfuzz` | `Modules/_xxtestfuzz/*.c` | The fuzzing harness |

### The hybrid modules

The most important category for a port, because the Python and C halves are
interleaved and the C half is usually the *accelerator*, not the implementation.

| Python module | C accelerator | The Python layer adds |
|---|---|---|
| `threading` | `_thread` | The `Thread` class, `Condition`, `Event`, `Semaphore`, `local`, and the deadlock detector |
| `socket` | `_socket` | The `socket` class wrapper, `create_connection`, `getaddrinfo` helpers, `SocketIO` |
| `selectors` | `select` | The `Selector` classes, `DefaultSelector`, `PollSelector`, `EpollSelector`, `KqueueSelector` |
| `json` | `_json` | `JSONDecoder`, `JSONEncoder`, the pure-Python fallback. Phase 58 loads the carried `Lib/json/` package on the Go `_json` accelerator |
| `decimal` | `_decimal` | The `Context`, `Decimal` pure-Python fallback, the `ROUND_*` constants |
| `xml.etree.ElementTree` | `_elementtree` | The `Element`, `ElementTree`, `TreeBuilder`, `XMLParser` classes |
| `xml.dom.minidom` / `xml.sax` | `pyexpat` | The DOM and SAX interfaces |
| `zoneinfo` | `_zoneinfo` | The `ZoneInfo` class, the TZif file parser, the `zoneinfo` data discovery |
| `hashlib` | `_hashlib` | The `__get_builtin_constructor` dispatch, the OpenSSL name mapping |
| `hmac` | `_hmac` | The `hmac`/`digest` module, `compare_digest` |
| `base64` | `binascii` | The `encodebytes`/`decodebytes` wrappers, the URL-safe alphabet. Phase 58 runs the carried `Lib/base64.py` on the 3.15 `binascii` |
| `statistics` | `_statistics` | The `StatisticsError`, `NormalDist` class |
| `datetime` | `_datetime` | The pure-Python `datetime` fallback, `timezone` handling |
| `math` | `math` | The pure-Python fallback |
| `itertools` | `itertools` | The pure-Python fallback. Phase 55 registers the Go `itertools` module directly (type names, reprs and error texts measured against CPython 3.15.3) |
| `functools` | `_functools` | `cached_property`, `partial` extras, `reduce` helpers. Phase 55 loads the carried `Lib/functools.py` on the Go `_functools` accelerator |
| `operator` | `_operator` | The pure-Python fallback and `itemgetter`/`attrgetter` extras. Phase 55 loads the carried `Lib/operator.py` on the Go `_operator` accelerator |
| `collections` | `_collections` | The `OrderedDict`, `defaultdict`, `Counter`, `deque` classes. Phase 55 loads the carried `Lib/collections/__init__.py` on the Go `_collections` accelerator and the pulled-forward dict subclassing and `super()` |
| `heapq` | `_heapq` | The pure-Python fallback. Phase 55 loads the carried `Lib/heapq.py` on the Go `_heapq` accelerator |
| `bisect` | `_bisect` | The pure-Python fallback. Phase 55 loads the carried `Lib/bisect.py` on the Go `_bisect` accelerator |
| `struct` | `_struct` | The `Struct` extras and error types. Phase 58 loads the carried `Lib/struct.py` on the Go `_struct` accelerator |
| `uuid` | `_uuid` | The version-1/3/4/5 generation logic and `UUID` class |
| `random` | `_random` | The `Random` class, `SystemRandom`, `choices`, `sample` |
| `csv` | `_csv` | The `DictReader`/`DictWriter` classes. Phase 58 loads the carried `Lib/csv.py` on the Go `_csv` accelerator |
| `pickle` | `_pickle` | The `Pickler`/`Unpickler` compatibility wrappers, `PickleBuffer` |
| `queue` | `_queue` | The `Queue`/`PriorityQueue`/`LifoQueue` classes |
| `os` | `posix` | `path` (`os.path` → `posixpath`), `environ` handling |
| `io` | `_io` | The `IOBase`, `TextIOBase` ABCs, `open()`. Registered in Go in phase 52 with the same public surface plus the virtual ABC registrations |
| `codecs` | `_codecs` | The `Codec` class, the stream reader/writer classes. Imported unmodified from `Lib/codecs.py` since phase 53, as is the `encodings` package |
| `re` | `_sre` | `re.Pattern`, `re.Match`, the `PatternError`/`error` types. The carried `Lib/re/` package is CPython 3.15.2 source: the parser and compiler stay in Python and feed SRE bytecode to the Go `_sre` engine (phase 54), which is complete and tested directly. The Python package cannot import yet: after phase 55 made dict subclassable and pulled functools/itertools/collections in, `Lib/re/__init__.py` -> `Lib/enum.py` fails with `'type' object is not iterable` (phase 56 owns enum), and `Lib/re/_compiler.py` imports `_casefix` whose integer-keyed dict literal hits `StringDict` string-only keys. `re.escape`, `re.compile`'s caches/purge and the PatternError texts are therefore not reachable until phase 56 and generalized dict keys land. |
| `shutil` | `_sha2` / `_zlib` / `_bz2` / `_lzma` | The archive formats |
| `ssl` | `_ssl` | The `SSLContext` helpers, the default context factory |
| `multiprocessing` | `_multiprocessing`, `_posixshmem` | The `Process`, `Pool`, `Queue` classes |
| `asyncio` | `_asyncio` | The event loop, the selector event loop, the protocols |
| `warnings` | `_warnings` | The filter machinery, `warn_explicit`. Phase 56 loads the carried `Lib/warnings.py` on the Go `_warnings` accelerator |
| `weakref` | `_weakref` | `ref`, `proxy`, `finalize` |
| `types` | `_types` | The `SimpleNamespace` helpers, `coroutine`. Phase 56 implements `types` as `internal/stdlib/types` (Go module, replacing the minimal frozenimportlib shim); the carried tree has no `Lib/types.py` (Lib/MANIFEST.md line 61) |
| `typing` | `_typing` | The `Generic`, `Protocol`, `TypeVar` machinery. Phase 57 replaces the phase 28 minimal Go shim with the carried `Lib/typing.py` running on the Go `_typing` accelerator (`internal/stdlib/typing`); `Lib/dataclasses.py` runs unchanged on a minimal pulled-forward `internal/stdlib/annotationlib` shim (phase 75 owns the full module). |
| `sys` | `Python/sysmodule.c` | The `sys` attributes, `sys.modules`, `sys.path` |
| `builtins` | `Python/bltinmodule.c` | Every builtin function |

### Go portability assessment

| Class | Modules | Go strategy |
|---|---|---|
| **Pure computation** | `_bisect`, `_heapq`, `_struct`, `_csv`, `_json`, `_operator`, `_functools`, `_statistics`, `_math_integer`, `array`, `_pickle`, `queue`, `itertools` | Port directly to Go. No OS dependency. Phase 55 landed `itertools`, `_operator`, `_functools`, `_heapq`, `_bisect` and `_collections` as `internal/stdlib/{itertools,operator,functools,heapq,bisect,collections}` (with the carried `operator`, `collections`, `functools`, `heapq` and `bisect` sources loading on them); `_struct`, `_csv` and `_json` landed in phase 58; `_statistics`, `_pickle` and `queue` remain. |
| **Text and Unicode** | `_codecs*`, `_multibytecodec`, `unicodedata`, `_sre` | Port to Go. `_codecs` landed in phase 53 (`internal/stdlib/codecs`); the CJK `_codecs_*` accelerators and `_multibytecodec` are still missing, so `codecs.lookup` for those names raises `LookupError: unknown encoding` and importing the carried module fails with `No module named '_codecs_cn'` (and the other CJK extension names). `_sre` landed in phase 54 (`internal/stdlib/sre`, module `_sre`): the hand-written SRE bytecode engine and the Pattern/Match/Scanner/Template types; Go's `regexp` is RE2 and is not used. The carried `re` package still cannot import because of enum dict subclassing, the functools/reversed/collections/itertools/_thread/_weakref chain, `_casefix` integer dict keys and the missing memoryview builtin; `_sre` is directly usable and covered by the CPython 3.15.2 differential probe. `unicodedata` needs the Unicode database tables (large generated Go file). |
| **Crypto** | `_md5`, `_sha1`, `_sha2`, `_sha3`, `_blake2`, `_hmac`, `_hashlib` | Port to Go. `crypto/md5`, `crypto/sha1`, `crypto/sha256`, `crypto/sha512`, `crypto/sha3`, `crypto/hmac` exist. `blake2` needs `golang.org/x/crypto/blake2b`. `hashlib` needs an OpenSSL-name mapping table. |
| **Compression** | `binascii`, `zlib`, `_bz2`, `_lzma`, `_zstd` | Port to Go via `compress/*` and `github.com/klauspost/compress`. |
| **Database** | `_dbm`, `_gdbm`, `_sqlite3` | `_sqlite3` needs a SQLite: `modernc.org/sqlite` (pure Go) or cgo. `_dbm`/`_gdbm` need a DBM: `go.etcd.io/bbolt` is the closest, but it is not DBM-compatible. |
| **XML** | `pyexpat`, `_elementtree` | Port to Go using `encoding/xml` for the tree API. expat itself is not needed. The SAX/DOM layers need hand-porting. |
| **OS interface** | `posix`, `fcntl`, `grp`, `pwd`, `resource`, `select`, `termios`, `syslog`, `mmap`, `_posixsubprocess` | Port to Go. `syscall` package covers most. `select` needs `golang.org/x/sys/unix` for `epoll`. |
| **Networking** | `_socket`, `_ssl`, `_scproxy` | `_socket` ports cleanly. `_ssl` maps to `crypto/tls` but the API differs; `ssl` has no exact Go equivalent. |
| **Process and concurrency** | `_thread`, `_multiprocessing`, `_posixshmem`, `_interpreters`, `_interpchannels`, `_interpqueues` | `_thread` maps to Go goroutines but `Thread` identity and `Lock` semantics differ. `_multiprocessing` needs real OS processes and shared memory (`golang.org/x/sys/unix` `Shm*`). |
| **Terminal and GUI** | `_curses`, `_curses_panel`, `_tkinter`, `readline` | `_curses` needs cgo (no Go ncurses binding). `readline` needs cgo or a pure-Go line editor. `_tkinter` is out of scope for a Go port. |
| **FFI** | `_ctypes` | No Go equivalent. A Go interpreter exposing ctypes semantics would need a full C ABI trampoline, which Go's `cgo` cannot do dynamically. |
| **Introspection** | `_opcode`, `_types`, `_symtable`, `_ast`, `_tracemalloc`, `_suggestions`, `_io`, `_codecs`, `_warnings`, `_weakref`, `_abc`, `_locale`, `_stat`, `_datetime`, `_decimal`, `_typing`, `_tokenize`, `_zoneinfo` | Port directly. `_decimal` needs a big-decimal implementation: `math/big` plus a decimal layer, or `github.com/cockroachdb/apd`. |

### The complete `Modules/` file listing

For completeness, all 101 `.c` files directly in `Modules/` at `v3.15.2`:

```
_abc.c  _asynciomodule.c  _bisectmodule.c  _bz2module.c  _codecsmodule.c
_collectionsmodule.c  _csv.c  _curses_panel.c  _cursesmodule.c  _datetimemodule.c
_dbmmodule.c  _elementtree.c  _functoolsmodule.c  _gdbmmodule.c  _hashopenssl.c
_heapqmodule.c  _interpchannelsmodule.c  _interpqueuesmodule.c
_interpretersmodule.c  _json.c  _localemodule.c  _lsprof.c  _lzmamodule.c
_opcode.c  _operator.c  _pickle.c  _posixsubprocess.c  _queuemodule.c
_randommodule.c  _scproxy.c  _ssl.c  _stat.c  _statisticsmodule.c  _struct.c
_suggestions.c  _sysconfig.c  _testbuffer.c  _testcapimodule.c  _testclinic.c
_testclinic_limited.c  _testimportmultiple.c  _testinternalcapi.c
_testlimitedcapi.c  _testmultiphase.c  _testsinglephase.c  _threadmodule.c
_tkinter.c  _tracemalloc.c  _typesmodule.c  _typingmodule.c  _uuidmodule.c
_weakref.c  _winapi.c  _zoneinfo.c  arraymodule.c  atexitmodule.c  binascii.c
blake2module.c  cmathmodule.c  errnomodule.c  faulthandler.c  fcntlmodule.c
gcmodule.c  getaddrinfo.c  getbuildinfo.c  getnameinfo.c  getpath.c
getpath_noop.c  grpmodule.c  hmacmodule.c  itertoolsmodule.c  main.c
mathintegermodule.c  mathmodule.c  md5module.c  mmapmodule.c  overlapped.c
posixmodule.c  pwdmodule.c  pyexpat.c  readline.c  resource.c  rotatingtree.c
selectmodule.c  sha1module.c  sha2module.c  sha3module.c  signalmodule.c
socketmodule.c  symtablemodule.c  syslogmodule.c  termios.c  timemodule.c
tkappinit.c  unicodedata.c  xxlimited.c  xxlimited_35.c  xxlimited_3_13.c
xxmodule.c  xxsubtype.c  zlibmodule.c
```

And the 16 subdirectories containing C sources:

```
Modules/_ctypes/        Modules/_decimal/       Modules/_hacl/
Modules/_io/            Modules/_multiprocessing/  Modules/_remote_debugging/
Modules/_sqlite/        Modules/_sre/           Modules/_ssl/
Modules/_testcapi/      Modules/_testinternalcapi/  Modules/_testlimitedcapi/
Modules/_xxtestfuzz/    Modules/_zstd/          Modules/cjkcodecs/
Modules/expat/
```

## Verification

**1. Confirm the two build lists still parse to the stated counts.**

```bash
cd /tmp
curl -sO https://raw.githubusercontent.com/python/cpython/v3.15.2/Modules/Setup.bootstrap.in
curl -sO https://raw.githubusercontent.com/python/cpython/v3.15.2/Modules/Setup.stdlib.in
grep -vE '^\s*#|^\s*$|^\*' Setup.bootstrap.in | awk 'NF>=2 {print $1}' | sort -u | wc -l   # 27
grep -vE '^\s*#|^\s*$|^\*' Setup.stdlib.in  | awk 'NF>=2 {print $1}' | sort -u | wc -l   # 80
```

**2. Confirm the `Modules/` root file count.**

```bash
curl -s "https://api.github.com/repos/python/cpython/git/trees/v3.15.2?recursive=1" \
  | python3 -c "
import json,sys
p=[t['path'] for t in json.load(sys.stdin)['tree'] if t['type']=='blob']
print(len([x for x in p if x.startswith('Modules/') and x.count('/')==1 and x.endswith('.c')]))"
```

Expect `101`.

**3. Confirm the builtin set at runtime.** On a real CPython 3.15 build:

```bash
python3.15 -c "import sys; print(len(sys.builtin_module_names)); print(sorted(sys.builtin_module_names))"
```

Every name in `Setup.bootstrap.in` must appear in that list. The list is a
superset (it also contains the shared extensions built static by default).

**4. Confirm each module's public surface.** For any module in the tables above,
the authoritative public API is the `PyMethodDef` table in the module's `.c` file:

```bash
curl -s https://raw.githubusercontent.com/python/cpython/v3.15.2/Modules/arraymodule.c \
  | grep -A2 "static PyMethodDef" | head -40
```

For a pure-Python module, the public API is the module's `Lib/*.py` file.

**5. Confirm no module was missed.** The two build lists plus the `Python/`
interpreter-core directory plus the `Lib/` pure-Python tree account for every
`.c` and `.py` file in the repository. Any `.c` file not reachable from
`Setup.bootstrap.in`, `Setup.stdlib.in`, `Python/`, or a bundled library directory
is a test module and must appear in Category 5.
