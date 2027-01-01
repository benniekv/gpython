# 07 - Repository Guide

## Overview

This is the detail behind `HERMES.md`. `HERMES.md` must stay under 100 lines,
so the layout table, the testing conventions and the code conventions live
here.

Read `HERMES.md` first. It carries the rules. This file carries the detail.

## Sources

Every claim was measured against the gpython checkout:

| Method | Used for |
|---|---|
| `find` and `wc -l` over the tree | The layout table and the file sizes |
| `grep` over the non-test imports | The package dependency graph |
| `go:generate` across the tree | The code generators |
| `go build`, `go vet`, `go test`, `gofmt -l` | The baseline state of each check |
| `git ls-files` | Which files are tracked |

## Spec

### The layout

| Path | Contents |
|---|---|
| `internal/pytypes/` | Python object model (package name `pytypes`, import path `github.com/go-python/gpython/internal/pytypes`): the measured 48-file strongly connected component of types, values, exceptions, callables and descriptors, code and frame, protocol/arithmetic, the module object model and registry (`Module`, `ModuleStore`, `ModuleImpl`, `ModuleStore.Import *ImportState`, `NewBareModule`, the exported store and registry lookups), the `LazyResolve` hook (`importhooks.go`), generic/typing objects, annotations, `encoding_names.go`, `context.go` (`Context`, `CompileMode`, `CompileOpts`, `CompileOut`), `gen.go` and the three generated string predicate tables (`stringtables.go`, `stringcasefold.go`, `stringranges.go`). Phase 54 adds `unicode_regex.go` (Unicode predicates for `_sre`), `mappingproxy.go` (the `mappingproxy` type, pulled forward for phase 56) and `bytearray.go` (the `bytearray` builtin, Gap 4), and makes bytes hashable. It is a leaf package that imports only the Go standard library and no internal package. The str tables moved in from `internal/stdlib/unicodedata` on 2026-12-30 (fifth decision). Phase 55 adds the pulled-forward runtime pieces: `dict_subclass.go` (Python dict subclassing, `Type.DictVal`, `__missing__`), `super.go`, `pyclass_ops.go` (Python-class operator dunder dispatch), `sequence_compare.go` (list/tuple rich comparison), `string_percent.go` (`%` formatting), `memoryview.go` (minimal `memoryview`), `bool.go` and `reversed.go` in `internal/stdlib/builtin`, plus `MatMult` in `gen.go`/`arithmetic.go`. Phase 56 adds generalized dict keys (`dict_objects.go`, `dict_methods.go`), `metaclass.go`, `class_meta_ops.go`, `abstract_check.go`, `descriptor_py.go`, `object_dunders.go`, `object_identity.go`, `scalar_ops.go`, `scalar_subclass.go`, `frame_stack.go`, `frame_namespace.go`, `code_attrs.go`, and the builtin `abc_hooks.go`/`class_namespace.go`/`internal/vm/namespace.go`. Phase 57 adds the typing runtime helpers: `typing_hooks.go` (the `_typing` Python helper hooks), `typealias_ctor.go` (caller-module binding for the direct typing constructors), `paramspec_args.go`, `paramspec_typing.go`, `paramspec_attrs.go`, `typeparam.go`, `typeparam_ctors.go`, `typealias.go`, `list_extend.go`, `type_getitem.go`, `type_init.go`, `type_checks.go`, `init_subclass.go`, `set_compare.go` and `bytes_repeat.go`. |
| `internal/python/` | Interpreter startup layer (package name `python`, import path `github.com/go-python/gpython/internal/python`): `run.go`'s sys.path discovery and runner half (`CarriedLibEnv`, `EmbeddedLibPath`, `EmbeddedLibMarker`, `PythonPathEnv`, `DefaultCoreSysPaths`, `DefaultAuxSysPaths`, `FindCarriedLib`, `UserSitePackages`, `ContextOpts`, `DefaultContextOpts`, `DefaultContextOptsForScript`, the `NewContext`/`Compile`/`InputHook` variables, `RunFile`/`RunSrc`/`RunCode`) and `embedfs.go` (the embedded filesystem mount registry: `RegisterEmbeddedPath`, `EmbeddedLibPath`, `EmbeddedPathMounted`, `LookupEmbeddedMount`, `CleanVirtualPath`, `RelativeToVirtualRoot`). Imports `internal/pytypes`. The Go import pipeline moved to `internal/importbootstrap` and the bootstrap shims to `internal/stdlib/imp` and `internal/stdlib/frozenimportlib` on 2026-12-30 (fourth decision). |
| `internal/importbootstrap/` | The Go import pipeline, the counterpart of CPython 3.15's frozen `_bootstrap`/`_bootstrap_external` and the `Python/import.c`/`objects/lazyimportobject.c` algorithm: `bootstrap.go` (documented facade: `Import`, `ImportFrom`, `ImportModuleLevelObject`, `XImportModuleLevelObject`, `BuiltinImport`, `ImportNameLazy`, `LazyImportFrom`, `ResolveLazyImport`, `SetLazyAttributes`, `FindAndLoadLazySubmodule`, `InvalidateCaches`, `AddSiteDir`, `NewModule`, `NewModuleWithSpec`, `NewModuleSpec`, the loader/finder/spec types), `import.go`, `importfrom.go`, `findload.go`, `finder.go`, `pathfinder.go`, `site.go`, `loader.go`, `spec.go`, `lazy_import.go`, `lazystate.go`, `module_init.go`, `hooks.go` (installs `pytypes.LazyResolve` in `init`). Imports `internal/pytypes` for the object model and `internal/python` for the startup symbols (`Compile` and the embedded-mount lookups). |
| `internal/pycodec/` | Process-wide encoding defaults (PEP 686): `UTF8Mode`, `SetUTF8Mode`, `DefaultTextEncoding`, `FilesystemEncoding`, `FilesystemEncodeErrors` (`encoding.go`). Below the core: imports no internal package. |
| `internal/pyio/` | Compatibility facade over the `_io` stack (`file.go` aliases `File = stdio.Stream` and re-exports the historic constructors; `file_encoding.go` keeps the phase 33 text transcoding helpers); imports `internal/pytypes` and `internal/stdlib/stdio`. Used by `internal/stdlib/sys` and `internal/gpytest` for the standard streams. |
| `internal/stdlib/stdio/` | The Go `_io` accelerator and `io` module (phase 52), package `stdio` (`types.go`, `stream.go`, `stream_attrs.go`, `methods.go`, `dispatch.go`, `bytesio.go`, `stringio.go`, `fileio.go`, `buffered.go`, `textio.go`, `encoding.go`, `errors.go`, `open.go`, `legacy.go`, `newline_decoder.go`, `module.go`, `doc.go`); imports `internal/pycodec`, `internal/pytypes` and `internal/stdlib/codecs` (the text layer's Go codec primitives, phase 53). Used by `internal/stdlib/builtin/open.go`, `internal/stdlib/os` and `internal/pyio`. |
| `internal/stdlib/codecs/` | The Go `_codecs` accelerator (phase 53), package `codecs` (Python module `_codecs`): `module.go` (the 40-name surface), `registry.go` (per-Context registry, search functions, cache, lookup and encode/decode), `hooks.go` (str.encode/bytes.decode hooks and the Go-native text helpers for stdio), `handlers.go` (the eight built-in error handlers), `names.go` (packed-DAWG Unicode name lookup), `charmap.go` (the charmap primitives and `EncodingMap`), `escape.go`, `utf.go`, `utf16.go`, `utf32.go`, `utf7.go`; imports `internal/pytypes` and `internal/stdlib/unicodata`. The carried `Lib/codecs.py` and `Lib/encodings/` run on it unmodified. |
| `internal/stdlib/sre/` | The Go `_sre` accelerator (phase 54), package `sre` (Python module `_sre`): `module.go` (constants, helpers, `compile` and `template`), `engine.go`, `match.go`, `match_repeat.go`, `search.go`, `charset.go`, `unicode.go`, `validate.go` (the SRE bytecode VM and validator), `pattern.go`, `pattern_methods.go`, `pattern_sub.go`, `match_type.go`, `match_methods.go`, `scanner.go`, `template.go`, `doc.go` (the `re.Pattern`, `re.Match`, `_sre.SRE_Scanner` and `_sre.SRE_Template` types), plus the generated `constants_gen.go` and `casefix_gen.go`; imports `internal/pytypes` and `internal/stdlib/builtin` (for the `callable_iterator` returned by `finditer`). The engine is hand-written because Go `regexp` is RE2; it executes SRE bytecode compiled by the carried `Lib/re/_compiler.py`, whose package import is still blocked outside `_sre` (see the phase 54 State block). |
| `internal/pyrange/` | Python `range` object and iterator (`range.go`, `range_repr110.go`, `range_repr19.go`); imports `internal/pytypes`. |
| `internal/pyexec/` | Generator, coroutine, async generator and awaitable objects (`generator.go`, `coroutine.go`, `asyncgen.go`, `awaitable.go`); imports `internal/pytypes`. |
| `internal/pyformat/` | `format(value, format_spec)` helper (`format.go`); imports `internal/pytypes`. |
| `internal/pyutil/` | Value conversion helpers `GetLen`, `GetInt`, `LoadTuple`, `LoadAttr`, `LoadIntsFromList`, `Println` (`util.go`); imports `internal/pytypes`. |
| `internal/pyintrospect/` | The attribute listing behind `dir()` (`dir.go`); imports `internal/pytypes`. |
| `ast/` | AST node types (`ast.go`), walker, dumper. `Python.asdl` is the source of truth. The only public root package; it imports `internal/pytypes`. |
| `Grammar/` | Carried CPython v3.15.2 grammars: `python.gram`, `Tokens`, `metagrammar.gram` and the provenance in `README.md`. |
| `internal/parser/` | Hand-written scanner and token layer, the pegen-generated production parser (`parser_gen.go`), and the goyacc oracle (`grammar.y`, `y.go`, `ParseGoyacc`/`ParseStringGoyacc`). `Grammar` is the legacy 3.4 grammar file. |
| `internal/pegen/` | Go port of pegen: grammar scanner, metagrammar parser, model, analysis, generator, Go backend (`metagrammar_gen.go` is generated). `testdata/` holds the CPython-generated goldens. |
| `internal/pegenrt/` | PEG runtime for pegen-generated parsers: cursor, mark/reset, expect, lookahead, memo, errors. |
| `internal/symtable/` | Symbol table construction and scope analysis. |
| `internal/compile/` | AST to bytecode compiler, instruction set (`instructions.go`). |
| `internal/vm/` | The virtual machine, opcodes, evaluator. `tests/` and `benchmarks/` live here. |
| `internal/stdlib/` | Python modules: `builtin`, `math`, `sys`, `time`, `os`, `string`, `array`, `binascii`, `glob`, `marshal`, `tempfile`, `templatelib` (PEP 750 `Template`, `Interpolation`, `TemplateIter` and the `string.templatelib` shim), the Go `_io` accelerator plus `io` module in `stdio/` (phase 52); the Go `_codecs` accelerator in `codecs/` (phase 53); the Go `_sre` accelerator in `sre/` (phase 54); and `unicodedata` (phase 59 Unicode 17.0.0 tables; the str predicate tables moved to `internal/pytypes` in the fifth decision, so `internal/stdlib/unicodedata` is a leaf with no consumer until phase 59's `unicodedata` module). `builtin` also holds the `callable_iterator`, `enumerate`, `filter`, `map` and `zip` objects (`call_iterator.go`, `enumerate.go`, `filter.go`, `map.go`, `zip.go`) and the phase 54 pulled-forward `id` builtin (`id.go`). The Go bootstrap shims are `internal/stdlib/imp/` (`_imp`: `imp.go`, `frozen.go`, `dynamic.go`, `siphash.go`) and `internal/stdlib/frozenimportlib/` (`_frozen_importlib`, `_frozen_importlib_external`: `frozenimportlib.go`, `frozenexternal.go`, `shimsupport.go`; the minimal `abc`, `types` and `typing` shims of phase 28 were replaced by the full `abc`/`types` modules in phase 56 and the carried `Lib/typing.py` on the Go `_typing` accelerator in phase 57); this is the gpython compatibility shim package named for the frozen bootstrap, not literally CPython's frozen set (`abc` is frozen in CPython 3.15, `types` and `typing` are source modules). Each shim package registers its own modules in `init`; `internal/stdlib/stdlib.go` blank-imports both. Phase 55 adds the six Go accelerators `itertools/`, `operator/` (`_operator`), `collections/` (`_collections`), `functools/` (`_functools`), `heapq/` (`_heapq`) and `bisect/` (`_bisect`), plus the minimal `thread/` (`_thread`) and `weakref/` (`_weakref`) shims owned by phases 67 and 74; the carried `Lib/operator.py`, `Lib/collections/`, `Lib/functools.py`, `Lib/heapq.py` and `Lib/bisect.py` load on them. Phase 56 adds `abc/` (`_abc` and the full `abc` module), `types/` (`_types` and the full `types` module), `warnings/` (`_warnings`, with the carried `Lib/warnings.py`), and the minimal `contextvars/` (`_contextvars`) and `inspect/` shims owned by phases 67 and 65; the carried `Lib/contextlib.py` and `Lib/enum.py` load on them. Phase 57 adds `typing/` (the `_typing` accelerator, with the carried `Lib/typing.py` loading on it and replacing the phase 28 frozenimportlib shim), the minimal pulled-forward `annotationlib/` shim owned by phase 75 (shadowing `Lib/annotationlib.py`), and `dataclasses/` for the tests of the carried `Lib/dataclasses.py`. Phase 58 adds `struct/` (`_struct`), `json/` (`_json`), `csv/` (`_csv`) and the full 3.15 `binascii/` (replacing the old partial Go package), with `base64/` for the carried `Lib/base64.py` tests; the carried `Lib/struct.py`, `Lib/json/`, `Lib/csv.py` and `Lib/base64.py` load on them. |
| `internal/repl/` | Interactive mode: `internal/repl/cli` for the terminal REPL. |
| `internal/gpytest/` | The one Go test harness: the recreated CPython test-suite cases (`gen/` generators, `testdata/`) plus the `RunTests`/`RunScript` harness in `runtests.go` that runs Python test files against golden output (merged from the former pytest package). |
| `internal/importlib/` | Import machinery as carried CPython 3.15 source (`sources.go` is generated). |
| `cmd/gpython/` | The gpython binary: `main.go`, `version.go`, `main_test.go`. Its `init` mounts the root embedded `LibFS` at `/lib/python3.15`. |
| `cmd/genlibembed/` | Go generator for the root `embed.go` (`//go:embed all:Lib`, one directive covering the whole carried `Lib/` tree; phase 94; no Python). |
| `cmd/freezemodule/` | Compile one Python module with gpython's compiler and marshal it into a Go frozen-module table (`NAME IN OUT`, `-pkg`, `-is-package`, `-check`). |
| `cmd/freeze/` | Freeze a Python application and its static import closure into one Go executable (phase 96): walks imports with `internal/parser`, stages a Go module with `//go:embed`, runs `go build` (`-o`, `-m`, `-x`, `-minimal`, `-keep`, `-gpython-root`). |
| `cmd/generate-token/` | Regenerate/check `Lib/token.py` from `Grammar/Tokens` and emit `internal/parser/token_table_gen.go` (`-check`). |
| `cmd/generate-sre-constants/` | Parse `Lib/re/_constants.py` and emit `internal/stdlib/sre/constants_gen.go` (`-check`). |
| `cmd/generate-re-casefix/` | Generate/check `Lib/re/_casefix.py` and `internal/stdlib/sre/casefix_gen.go` from the vendored Unicode 17.0.0 UCD (`-check`). |
| `cmd/generate-stdlib-module-names/` | Build `sys.stdlib_module_names` from `Lib/` plus the Go module table and emit `internal/stdlib/sys/stdlib_module_names_gen.go` (`-check`). |
| `cmd/parse-html5-entities/` | Compare/create/patch the HTML5 table in `Lib/html/entities.py` from the pinned `entities.json` snapshot (`-check` default). |
| `cmd/makeunicodedata/` | Build the Unicode 17.0.0 property/name/type tables and packed name DAWG as Go data for `internal/stdlib/unicodedata/` (`-data`, `-out`, `-download`, `-check`, `-trace`); synthetic fixture under `testdata/ucd/`. |
| `cmd/importbench/` | Carried CPython `Tools/importbench/importbench.py` and its `README` (byte-identical) with provenance `README.md` and sha256 test. |
| `cmd/var-access-benchmark/` | Carried CPython `Tools/scripts/var_access_benchmark.py` (byte-identical) with provenance `README.md` and sha256 test. |
| `cmd/pegen/` | The pegen CLI. |
| `cmd/testparser/` | Parser tester command, shell driver and Python compile helper. |
| `cmd/tokcmp/` | Scanner comparison tool. |
| `cmd/web/` | The wasm web REPL and its Makefile. |
| `cmd/ci/` | `main.go`, the CI test driver. |
| `Tools/`, `Programs/` | Symlinks to `cmd/`, matching the CPython source layout. They must stay: do not delete them, do not turn them into directories. |
| `Modules/` | Symlink to `internal/stdlib/`, matching the CPython source layout (the Go stdlib modules). It must stay: do not delete it, do not turn it into a directory. |
| `Lib/` | The carried CPython v3.15.2 standard library (Python modules not implemented in Go); see `Lib/MANIFEST.md` and `specs/02-language-upgrade/12-cpython-lib.md`. |
| `Grammar/` | The carried CPython v3.15.2 grammar inputs: `python.gram`, `Tokens`, `metagrammar.gram`. `python.gram`, `Tokens` and `metagrammar.gram` are CPython's sources, not our code: never modify them; sha256 pinned by `TestCarriedGrammarSHA256`; a change is a re-carry (see `Grammar/README.md`). |
| `examples/` | `embedding/` and `multi-context/` show how to host gpython in a Go program. |
| `specs/` | The specification set. Read `specs/README.md` for the index. |

Every native Go command in the table above is in the Makefile `CMDS` list:
`make build` builds all of them into `bin/<name>`, `make commands` prints the
paths, and `make bin/<name>` builds one. `cmd/web` is js/wasm only (its own
Makefile, phase 79) and `cmd/importbench` and `cmd/var-access-benchmark` are
carried Python scripts with Go sha256 tests, not binaries.

The module root also holds the root package `gpython` (phase 94): `doc.go`
(package docs and `//go:generate`) plus generated `embed.go`, which declares
`var LibFS embed.FS` with the single directive `//go:embed all:Lib` (the
`all:` prefix includes dot and underscore names; the whole tree, 2,609 files
/ 52,078,894 bytes, including `Lib/test` and `Lib/MANIFEST.md`). It imports
only `embed`; only `cmd/gpython` and its own test import it. The runtime mount
exists as virtual `sys.path` entry `/lib/python3.15` after the on-disk
carried `Lib/` and before `DefaultAuxSysPaths` (see
`02-language-upgrade/14-lib-embed.md`).

### The package dependency graph

Measured from the non-test imports:

```
gpython (root)     -> (only embed; never imported by internal/python or internal/stdlib)
internal/pytypes    -> (no internal imports; below the core)
internal/pycodec    -> (no internal imports; below the core)
internal/stdlib/unicodedata -> (no internal imports; leaf, no consumer below phase 59)
internal/python         -> internal/pytypes
internal/importbootstrap -> internal/python, internal/pytypes
internal/stdlib/imp -> internal/importbootstrap, internal/pytypes
internal/stdlib/frozenimportlib -> internal/importbootstrap, internal/pytypes
internal/stdlib/stdio -> internal/pycodec, internal/pytypes, internal/stdlib/codecs
internal/stdlib/codecs -> internal/pytypes, internal/stdlib/unicodata
internal/stdlib/sre -> internal/pytypes, internal/stdlib/builtin
internal/stdlib/itertools -> internal/pytypes
internal/stdlib/operator -> internal/pytypes
internal/stdlib/collections -> internal/pytypes
internal/stdlib/functools -> internal/pytypes
internal/stdlib/heapq -> internal/pytypes
internal/stdlib/bisect -> internal/pytypes
internal/stdlib/thread -> internal/pytypes
internal/stdlib/weakref -> internal/pytypes
internal/stdlib/abc -> internal/pytypes
internal/stdlib/types -> internal/pytypes
internal/stdlib/warnings -> internal/pytypes
internal/stdlib/contextvars -> internal/pytypes
internal/stdlib/inspect -> internal/pytypes
internal/stdlib/typing -> internal/pytypes
internal/stdlib/annotationlib -> internal/pytypes
internal/stdlib/struct -> internal/pytypes
internal/stdlib/json -> internal/pytypes
internal/stdlib/csv -> internal/pytypes
internal/pyio       -> internal/pytypes, internal/stdlib/stdio
internal/pyrange    -> internal/pytypes
internal/pyexec     -> internal/pytypes
internal/pyformat   -> internal/pytypes
internal/pyutil     -> internal/pytypes
internal/pyintrospect -> internal/pytypes
internal/stdlib/templatelib -> internal/pytypes
ast                 -> internal/pytypes
internal/parser     -> ast, internal/pegenrt, internal/pytypes
internal/pegen      -> internal/pegenrt
internal/pegenrt    -> (no internal imports)
internal/symtable   -> ast, internal/pytypes
internal/compile    -> ast, internal/parser, internal/python, internal/pytypes, internal/stdlib/marshal, internal/symtable, internal/vm
internal/vm         -> internal/importbootstrap, internal/pyexec, internal/pyformat, internal/pyintrospect, internal/pyrange, internal/python, internal/pytypes, internal/stdlib/templatelib
internal/stdlib     -> internal/importbootstrap, internal/importlib, internal/stdlib/*, internal/stdlib/imp (blank), internal/stdlib/frozenimportlib (blank), internal/vm, internal/python, internal/pytypes
internal/stdlib/builtin -> internal/compile, internal/pyexec, internal/pyrange, internal/python, internal/pytypes, internal/stdlib/stdio
internal/stdlib/os  -> internal/pytypes, internal/pyutil, internal/stdlib/stdio
internal/stdlib/sys -> internal/pycodec, internal/pyio, internal/pytypes
internal/importlib  -> internal/pytypes
internal/repl       -> internal/vm, internal/python, internal/pytypes
internal/gpytest    -> internal/compile, internal/importbootstrap, internal/stdlib, internal/python, internal/pytypes, internal/pyio
cmd/gpython         -> gpython (root), internal/repl, internal/stdlib, internal/python, internal/pytypes, internal/pycodec (internal/importbootstrap comes through stdlib)
```

**The dependency direction (measured 2026-12-30, fifth decision).**
`internal/pytypes` is the base package and imports no internal package (only
the Go standard library). `internal/pycodec` and
`internal/stdlib/unicodedata` are leaves below it too; `unicodedata` holds
only phase 59's Unicode tables and has no consumer until phase 59, because
the str predicate tables moved into `internal/pytypes` in the fifth decision.
`internal/python` is the startup layer and imports `internal/pytypes` only.
`internal/importbootstrap` is the Go import pipeline and imports
`internal/pytypes` for the object model and `internal/python` for the startup
symbols; `internal/stdlib/imp` and `internal/stdlib/frozenimportlib` import
`internal/importbootstrap` and `internal/pytypes`. The object model stays one
package because its 48-file strongly connected component cannot be split
without an import cycle: each of the 48 references another, and Go forbids
cycles. It holds the module object model, `ModuleStore`, the registries, the
`LazyResolve`/`ImportState` hooks, `Context` and `gen.go`; the import
pipeline lives in `internal/importbootstrap` and the
`_imp`/`_frozen_importlib` shims in `internal/stdlib`. The above-core
packages (`internal/pyio`, `internal/pyrange`, `internal/pyexec`,
`internal/pyformat`, `internal/pyutil`, `internal/pyintrospect`,
`internal/stdlib/templatelib`, `internal/stdlib/stdio`) import
`internal/pytypes` (and `internal/stdlib/stdio` also imports
`internal/pycodec`); the startup layer
`internal/python` imports `internal/pytypes`; a new import that points the
other way, for example `internal/pytypes` importing any module package or
`internal/python` importing `internal/compile` or
`internal/importbootstrap`, is a design error. `internal/compile` and
`internal/stdlib` are the two places where a cycle is most tempting. The
whole `py/` package moved to `internal/python/` on 2026-12-30 (user
decision); `ast` stays public at the root and imports `internal/pytypes`.

**Where code belongs.** Code that implements a stdlib module lives under
`internal/stdlib/` beside that module: the Unicode tables in
`internal/stdlib/unicodedata`, the PEP 750 objects and shim in
`internal/stdlib/templatelib`, the iterator objects inside
`internal/stdlib/builtin`, and the Go bootstrap shims for the Python-level
modules `_imp` and `_frozen_importlib` in `internal/stdlib/imp` and
`internal/stdlib/frozenimportlib`, and the `_io` accelerator with the `io`
module in `internal/stdlib/stdio` (whose package name `stdio` is the Go
spelling of the `_io` extension module; `internal/pyio` is only the legacy
facade), and the `_codecs` accelerator in `internal/stdlib/codecs` (package
`codecs`; `Lib/codecs.py` and `Lib/encodings/` are carried source on top of
it), and the `_sre` accelerator in `internal/stdlib/sre` (package `sre`,
Python module `_sre`; it imports `internal/pytypes` and
`internal/stdlib/builtin` for the `callable_iterator` returned by `finditer`,
and `internal/stdlib/builtin` does not import it). The Go import pipeline is its own package,
`internal/importbootstrap`, and imports `internal/pytypes` plus
`internal/python` for startup symbols. Runtime and language code that is not
a stdlib module lives in `internal/pytypes` (the object model), in
`internal/python` (startup and embedded mounts) or in one of the split
`internal/py*` packages: `pycodec`, `pyio`, `pyrange`, `pyexec`, `pyformat`,
`pyutil`, `pyintrospect`. Moving a component under `internal/stdlib/` must
not create a cycle (`internal/stdlib/builtin` imports `internal/compile` and
`internal/vm`, so the VM-facing `py*` packages stay outside it).

### The code generators

| Generator | `go:generate` directive | Input | Output | Tool |
|---|---|---|---|---|
| Arithmetic | `internal/pytypes/py.go:9` `go run gen.go` | a table in `internal/pytypes/gen.go` | `internal/pytypes/arithmetic.go` | none, just `go run` |
| Grammar | `internal/parser/parser.go:18` | `internal/parser/grammar.y` | `internal/parser/y.go`, `internal/parser/y.output` | `goyacc` (oracle, `ParseGoyacc`) |
| Stringer | `internal/symtable/symtable.go:27` | `internal/symtable/symtable.go` | `internal/symtable/stringer.go` | `stringer` |
| Stringer | `internal/vm/vm.go:12` | `internal/vm/vm.go`, `internal/vm/opcodes.go` | `internal/vm/stringer.go` | `stringer` |
| pegen metagrammar | `internal/pegen/meta.go:12` | `Grammar/metagrammar.gram` | `internal/pegen/metagrammar_gen.go` | `go run ../../cmd/pegen` |
| pegen Python parser | `internal/parser/parser.go:19` | `Grammar/python.gram`, `Grammar/Tokens` | `internal/parser/parser_gen.go` | `go run ../../cmd/pegen` (production parser, `Parse`/`ParseString`) |
| Lib embed | `doc.go` `go run ./cmd/genlibembed -o embed.go` | `Lib/` (whole tree via one `all:Lib` pattern) | `embed.go` | `go run ./cmd/genlibembed` (Go only) |
| Token table | none; `make generate-token` | `Grammar/Tokens` | `internal/parser/token_table_gen.go` | `go run ./cmd/generate-token` (Go only) |
| SRE constants | none; `make generate-sre-constants` | `Lib/re/_constants.py` | `internal/stdlib/sre/constants_gen.go` | `go run ./cmd/generate-sre-constants` (Go only) |
| re casefix | none; `make generate-re-casefix` | `Lib/re/_casefix.py`, vendored Unicode 17.0.0 UCD | `Lib/re/_casefix.py`, `internal/stdlib/sre/casefix_gen.go` | `go run ./cmd/generate-re-casefix` (Go only) |
| stdlib module names | none; `make generate-stdlib-module-names` | `Lib/`, Go module table | `internal/stdlib/sys/stdlib_module_names_gen.go` | `go run ./cmd/generate-stdlib-module-names` (Go only) |
| HTML5 entities | none; `make generate-html5-entities` | pinned `cmd/parse-html5-entities/testdata/entities.json` | `Lib/html/entities.py` | `go run ./cmd/parse-html5-entities` (Go only) |
| Unicode tables | none; `make generate-unicodedata UCD_DATA=DIR` | Unicode 17.0.0 UCD and 3.2.0 compatibility data | `internal/stdlib/unicodedata/{unicodedata,unicodetype,unicodename}_gen.go` | `go run ./cmd/makeunicodedata` (Go only) |
| ASDL | none | `ast/Python.asdl` | `ast/Python-ast.go` | `ast/asdl_go.py` |

`make generate` is Python-free: it runs the five new Go generators above
plus arithmetic, grammar, stringer and Lib embed. `generate-importlib` (needs
CPython 3.15) stays a standalone target, and `generate-unicodedata` is
explicit because it needs a local `UCD_DATA` directory.

The two pegen directives run through `make generate-pegen-parser`, which is
part of `make generate`.  `internal/parser/parser_gen.go` is generated with
the action layer and is the production parse path (`parser.Parse` and
`parser.ParseString` dispatch to it for exec, eval and single).  The phase 92
performance gate measured it slower than goyacc, but the user decision of
2026-12-30 switched production to pegen anyway and accepted the 9.75x
slowdown; `grammar.y`/`y.go` stay as the `ParseGoyacc`/`ParseStringGoyacc`
oracle.

**The `stringer` invocation must run from inside the package directory.**
The directive says `stringer -type=Scope,BlockType -output stringer.go`,
which fails with `no packages matching .` from the repository root.

**Most generators do not emit the licence header**, but every tracked
generated file carries it. The Makefile's `_add-license` target prepends it.
`cmd/genlibembed` is the exception: it writes the licence header itself.

**Details and the exact regeneration diffs:**
`specs/02-language-upgrade/06-porting-and-build-system.md`.

### The testing conventions in full

**Go unit tests.** Standard `testing` package, `*_test.go` next to the code.
Table-driven where several cases exist.

**Python test files.** A `.py` file under a `tests/` directory next to the
package. The Go test file calls `gpytest.RunTests(t, "tests")` to run them.

```
internal/pytypes/tests/string.py              -> run by internal/pytypes/py_test.go
internal/stdlib/builtin/tests/builtin.py -> run by internal/stdlib/builtin/builtin_test.go
internal/vm/tests/*.py                   -> run by internal/vm/vm_test.go
```

Adding a Python test means dropping the `.py` file into the right `tests/`
directory. No Go change is needed.

**The golden file mechanism.** The harness compares program output against
golden files in `testdata/`. There are two kinds, and they are different:

| Kind | Files | Generated by |
|---|---|---|
| Stdlib module goldens | `internal/stdlib/*/testdata/test_golden.txt` | gpython itself, with `-regen` |
| Compiler goldens | `internal/compile/compile_data_test.go`, `internal/symtable/symtable_data_test.go`, `internal/parser/grammar_data_test.go` | **CPython**, with the Python scripts |

**The compiler goldens are the test oracle.** They are generated from
CPython's own `compile()`, `symtable.symtable()` and `ast.dump()`, so they
state what CPython does, not what gpython does.

**Never regenerate the compiler goldens from gpython's own output with
`-regen`.** That would rewrite the oracle to match the implementation and
hide the difference. Use `make generate-testdata`, which runs the Python
scripts against a CPython interpreter.

**The `-regen` flag is only for a stdlib module's `testdata/test_golden.txt`**,
and only when the module's correct output changed on purpose.

**The Python scripts need the right CPython version:**

| Script | Needs |
|---|---|
| `internal/compile/make_compile_test.py` | CPython 3.4 to reproduce the tracked data; CPython 3.15 to produce the target data |
| `internal/symtable/make_symtable_test.py` | CPython 3.4, plus a rebuilt `readsymtab` C extension for 3.15 |
| `internal/parser/make_grammar_test.py` | CPython 3.4, or CPython 3.15 for the target |

The `symtable` script has a `ctypes` fallback that reads CPython's
`PySTEntryObject` **by offset**. That layout changed between 3.4 and 3.15,
so the `readsymtab` extension must be rebuilt before the script works on
3.15.

### The code conventions in full

**The licence header.** Every Go file starts with exactly two comment lines:

```go
// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
```

Note the **two spaces** after the period in "Authors.  All rights
reserved." That is the GNU style, not Go's usual one space. Reproduce it
exactly.

**The year is the year the file was created**, not the current year. Do not
bump the year on a file you only edit.

**The `I__dunder__` naming convention.** gpython maps Python's dunder
methods to Go interface methods named `I__<name>__`. 87 distinct dunder
methods are implemented this way. The `I__` prefix avoids colliding with
Go's own keywords and makes the mapping explicit at the call site.

**Error text is an argument, never a format string.** Go 1.27's vet
enforces this:

```go
// Wrong: the error message is the format string.
return nil, ExceptionNewf(OSError, err.Error())

// Right: the error message is an argument.
return nil, ExceptionNewf(OSError, "%s", err.Error())
```

**The comment style.** Exported identifiers carry doc comments that start
with the identifier name. 92% of exported functions have one. A comment
above a declaration starts with a capital letter and reads as a sentence.
It does not end with a period when it is a fragment describing an
identifier.

**The panic-dominant error handling.** gpython panics for programmer errors
and returns errors for expected failures. 105 panics against 16
`fmt.Errorf` calls. The exception is the test harness, which returns
`error` values because `testing.T` needs the error reported rather than the
process killed.

**Full detail with the measurements:**
`specs/02-language-upgrade/04-code-style-and-testing.md`.

### The baseline state of each check

After the Go 1.27 upgrade, all of these are clean:

| Check | Command | State |
|---|---|---|
| Build | `go build ./...` | clean |
| Vet | `go vet ./...` | clean, 0 findings |
| Test | `go test -tags=ci ./...` | 19 packages pass |
| Format | `gofmt -l -s .` | no output |
| Static analysis | `bin/tools/staticcheck ./...` | 0 findings |
| wasm | `GOOS=js GOARCH=wasm go build ./cmd/web` | builds, but on an archived dependency |

**Before the Go 1.27 upgrade**, vet reported 14 findings and staticcheck
reported one. All are fixed. The details are in
`specs/02-language-upgrade/06-porting-and-build-system.md`.

## Verification

**1. Confirm the layout table matches the tree.**

```bash
ls internal/pytypes/ internal/python/ internal/pycodec/ internal/pyio/ internal/pyrange/ internal/pyexec/ internal/pyformat/ internal/pyutil/ internal/pyintrospect/ internal/stdlib/unicodedata/ internal/stdlib/templatelib/ ast/ Grammar/ cmd/ internal/ examples/ specs/
```

Expect the directories listed in the table.

**2. Confirm the dependency graph.**

```bash
go list -deps ./... | grep go-python/gpython | sort -u
```

**3. Confirm the generators.**

```bash
grep -rn 'go:generate' --include=*.go . | grep -v _test
```

Expect seven directives.

**4. Confirm the golden files are tracked and the stdlib goldens are not
mixed in.**

```bash
git ls-files | grep -E 'data_test\.go|test_golden\.txt'
```

Expect three `*_data_test.go` and seven `test_golden.txt`.

**5. Confirm the checks are clean.**

```bash
make check
```

Expect every step to pass.

### The testing conventions in full

**Go unit tests.** Standard `testing` package, `*_test.go` next to the code.
Table-driven where several cases exist.

**Python test files.** A `.py` file under a `tests/` directory next to the
package. The Go test file calls `gpytest.RunTests(t, "tests")` to run them.

```
internal/pytypes/tests/string.py              -> run by internal/pytypes/py_test.go
internal/stdlib/builtin/tests/builtin.py -> run by internal/stdlib/builtin/builtin_test.go
internal/vm/tests/*.py                   -> run by internal/vm/vm_test.go
```

Adding a Python test means dropping the `.py` file into the right `tests/`
directory. No Go change is needed.

**The golden file mechanism.** The harness compares program output against
golden files in `testdata/`. There are two kinds, and they are different:

| Kind | Files | Generated by |
|---|---|---|
| Stdlib module goldens | `internal/stdlib/*/testdata/test_golden.txt` | gpython itself, with `-regen` |
| Compiler goldens | `internal/compile/compile_data_test.go`, `internal/symtable/symtable_data_test.go`, `internal/parser/grammar_data_test.go` | **CPython**, with the Python scripts |

**The compiler goldens are the test oracle.** They are generated from
CPython's own `compile()`, `symtable.symtable()` and `ast.dump()`, so they
state what CPython does, not what gpython does.

**Never regenerate the compiler goldens from gpython's own output with
`-regen`.** That would rewrite the oracle to match the implementation and
hide the difference. Use `make generate-testdata`, which runs the Python
scripts against a CPython interpreter.

**The `-regen` flag is only for a stdlib module's `testdata/test_golden.txt`**,
and only when the module's correct output changed on purpose.

**The Python scripts need the right CPython version:**

| Script | Needs |
|---|---|
| `internal/compile/make_compile_test.py` | CPython 3.4 to reproduce the tracked data; CPython 3.15 to produce the target data |
| `internal/symtable/make_symtable_test.py` | CPython 3.4, plus a rebuilt `readsymtab` C extension for 3.15 |
| `internal/parser/make_grammar_test.py` | CPython 3.4, or CPython 3.15 for the target |

The `symtable` script has a `ctypes` fallback that reads CPython's
`PySTEntryObject` **by offset**. That layout changed between 3.4 and 3.15,
so the `readsymtab` extension must be rebuilt before the script works on
3.15.

### The code conventions in full

**The licence header.** Every Go file starts with exactly two comment lines:

```go
// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.
```

Note the **two spaces** after the period in "Authors.  All rights
reserved." That is the GNU style, not Go's usual one space. Reproduce it
exactly.

**The year is the year the file was created**, not the current year. Do not
bump the year on a file you only edit.

**The `I__dunder__` naming convention.** gpython maps Python's dunder
methods to Go interface methods named `I__<name>__`. 87 distinct dunder
methods are implemented this way. The `I__` prefix avoids colliding with
Go's own keywords and makes the mapping explicit at the call site.

**Error text is an argument, never a format string.** Go 1.27's vet
enforces this:

```go
// Wrong: the error message is the format string.
return nil, ExceptionNewf(OSError, err.Error())

// Right: the error message is an argument.
return nil, ExceptionNewf(OSError, "%s", err.Error())
```

**The comment style.** Exported identifiers carry doc comments that start
with the identifier name. 92% of exported functions have one. A comment
above a declaration starts with a capital letter and reads as a sentence.
It does not end with a period when it is a fragment describing an
identifier.

**The panic-dominant error handling.** gpython panics for programmer errors
and returns errors for expected failures. 105 panics against 16
`fmt.Errorf` calls. The exception is the test harness, which returns
`error` values because `testing.T` needs the error reported rather than the
process killed.

**Full detail with the measurements:**
`specs/02-language-upgrade/04-code-style-and-testing.md`.
