# 13 - The CPython Tools and Programs

## Overview

**Decision (2026-12-30).** gpython keeps CPython's source layout for its
commands: the repository root has two symlinks, `Tools -> cmd/` and
`Programs -> cmd/` (introduced in commit 949e645 and required to stay), so
a CPython tool that gpython uses lives in `cmd/<name>/` and is visible as
both `Tools/<name>` and `Programs/<name>`. The rule this file applies is:

> A CPython tool gpython uses is ported into `cmd/<name>/`. A tool whose
> idea is already implemented in Go elsewhere is recorded as conceptual,
> with the Go location. A CPython C build, release, ABI, debugger or
> Windows-packaging tool with no gpython purpose is recorded as not
> applicable.

This file inventories every top-level entry of CPython **v3.15.2**'s
`Tools/` and `Programs/` directories, classifies each entry, reverse
engineers every entry that is carried into `cmd/<name>/`, records the
entry that is already ported, and proposes one phase at the end. It adds
no Go or Python code, changes no `cmd/`, `Tools/` or `Programs/` file, and
does not edit `IMPLEMENTATION_PLAN.md`; the parent adds the proposed phase
to that file.

**`Tools/peg_generator/` is already ported and closed.** Phases 87 to 92
replaced CPython's PEG generator with the Go port in `internal/pegen`,
the runtime in `internal/pegenrt` and the CLI in `cmd/pegen`. CPython's C
and Python backends (`c_generator.py`, `python_generator.py`) were not
ported; the Go backend `internal/pegen/gogen.go` replaces them. This file
records `Tools/peg_generator/` as conceptual/closed and does not propose
it again. The mapping is in Part 1.

**Measured headline counts (2026-12-30, from the v3.15.2 archive):**

| Tree | Top-level entries | Directories | Plain files | Files | Bytes |
|---|---:|---:|---:|---:|---:|
| `Tools/` | 30 | 27 | 3 | 411 | 4,083,966 |
| `Programs/` | 9 | 0 | 9 | 9 | 103,132 |

**Disposition counts (one per top-level Tools entry and one per Programs
file: 39 units):** 6 carry (4 Tools entries, 2 Programs files), 2
conceptual, 31 not applicable. The 4 carried Tools entries select 9
carried source files; with the 2 Programs files there are 11 source files
in all, grouped into **9 `cmd/<name>/` targets** (Part 4).

## Sources

The source is the official CPython **v3.15.2** tag archive, fetched on
**2026-12-30**, the same archive pinned by
`specs/02-language-upgrade/12-cpython-lib.md`:

| Item | Value |
|---|---|
| Tag | `v3.15.2` |
| Archive URL | `https://codeload.github.com/python/cpython/tar.gz/refs/tags/v3.15.2` |
| sha256 | `4e35a9145e728fa51c4950d3fe490c419dc1587c7ea21757a50cb5f393762893` |
| Archive size | 36,519,230 bytes |
| Archive prefix | `cpython-3.15.2/` |
| Fetch date | 2026-12-30 (UTC) |
| Extraction | `tar xzf v3.15.2.tar.gz --wildcards 'cpython-3.15.2/Tools/*' 'cpython-3.15.2/Programs/*'` |
| Tools/ | 30 entries (27 directories, 3 files), 411 files, 4,083,966 file bytes |
| Programs/ | 9 entries (9 files), 103,132 file bytes |

`Tools/` files by extension: 201 `.py`, 18 with no extension, 52 `.wxs`,
30 `.wixproj`, 13 `.bat`, 11 `.wxl`, 7 `.toml`, 7 `.ini`, 6 `.md`, 5
`.wxl_template`, 5 `.nuspec`, 5 `.TXT`, 4 `.sh`, 4 `.ps1`, 3 `.tsv`, 3
`.h`, 3 `.c`, 3 `.proj`, 3 `.cpp`, 2 each of `.props`, `.targets`,
`.yaml`, `.diff`, and 1 each of `.txt`, `.html`, `.psm1`, `.xsl`, `.png`,
`.thm`, `.def`, `.sln`, `.vcxproj`, `.gram`, `.xml` (411 total).
`Programs/` is 4 `.c`, 3 `.py`, 1 `.h` and the extensionless `README`
(9 total).

How the list was produced: every entry and file under `Tools/` and
`Programs/` was enumerated with `find` and `os.walk`; every source file's
head, docstring, CLI parser and main logic were read from the extracted
archive. No CPython tool that needs a built CPython binary was run, and
no CPython tool was used as a build or test dependency. A one-off
`python3` process in scratch was used only to walk the tree, read
docstrings and count lines/bytes; the counts and commands are recorded in
Verification.

**Source facts and absences in v3.15.2 (recorded so a reader does not hunt
for them):**

- `_testconsole.c` is **not** in `Programs/` in 3.15.2; it is
  `PC/_testconsole.c` (outside both trees). `Programs/` therefore has 9
  files, not 10.
- `startuptime.py` does **not** exist under `Tools/scripts/` at v3.15.2.
  There is no startup-time script in `Tools/`; startup timing is not
  carried from a non-existent file.
- `Tools/scripts/README` lists `run_tests.py`, but `Tools/scripts/` at
  v3.15.2 contains only `README`, `combinerefs.py`, `divmod_threshold.py`,
  `idle3`, `long_conv_tables.py`, `pydoc3`, `sortperf.py`,
  `summarize_stats.py` and `var_access_benchmark.py` (9 files).
- `Tools/README` is a prose index; it describes the directories and
  mentions tools that are no longer present. It is documentation, not a
  runnable tool.

### The carried source files (provenance)

These are the 11 CPython source files selected for the 9 Go targets. The
sha256 is of the archive file; a carried Python tool must stay byte-identical
to it.

| Source path | Lines | Bytes | sha256 |
|---|---:|---:|---|
| `Programs/_freeze_module.py` | 68 | 1,881 | `af4c1d1c32bce6a0badd4ffb976ce632bfdfcc1f895131058347531272c9a20f` |
| `Programs/_freeze_module.c` | 264 | 6,903 | `41b955c4e529d02b21aa3711a369eeee95427478276d2291b0513ef57a17fc98` |
| `Tools/build/generate_token.py` | 320 | 8,618 | `d20691241067a36664043cf1a5dd6aea085dd871f23aff33ef9fae7584e02d3a` |
| `Tools/build/parse_html5_entities.py` | 115 | 4,401 | `cac57a21834da2df9eb6a935b4662eb5bf70d6260af7f1f2be943b741c01295f` |
| `Tools/build/generate_stdlib_module_names.py` | 157 | 4,284 | `91cf7abf677eb1bbe370d5d372990ed0ee0137c0db18081276c0170b5789f14a` |
| `Tools/build/generate_re_casefix.py` | 96 | 2,717 | `11b55babe6d77435d184cecf03c2999fbce3f4c04d28c1da8e6159db409b2549` |
| `Tools/build/generate_sre_constants.py` | 80 | 2,225 | `fc0bde2177171b5f46e603e6d7f2b38388ad49d8ba84f226a95a2b3a48b35302` |
| `Tools/importbench/importbench.py` | 243 | 9,129 | `0f8472aa2692380c82ab4202995f7956445fb656f08999b9c87df50f78abd531` |
| `Tools/scripts/var_access_benchmark.py` | 297 | 11,912 | `ff0fd735a9a548cebce4380d9e1e7660f5f86a3d2ca3c240e4314a1231a27ea9` |
| `Tools/unicode/makeunicodedata.py` | 1,379 | 52,437 | `651bcc8999cffbc6f022b38fb64e0c2931afb7c0955c0e12df99880b168b1a94` |
| `Tools/unicode/dawg.py` | 533 | 20,016 | `aafab3b0cbd34ded2801080d7c1c21d4de4c22c3ee5851e692e4e74ec9424c96` |

`Tools/importbench/README` (6 lines, 322 bytes) is also carried with the
import benchmark; its content is the benchmark's provenance note.

## Spec

### Part 1 - The layout rule and the already-ported pegen

The two symlinks at the repository root are the layout contract:

```sh
ls -l Tools Programs       # Tools -> cmd/, Programs -> cmd/
```

A ported tool is added under `cmd/<name>/`; it is then addressed as
`Tools/<name>/` and `Programs/<name>/` without a second copy. The rule
applies to both Go commands and carried Python scripts that gpython's own
interpreter runs: the CPython source stays in `cmd/<name>/` with a
provenance README, and a Go command gets `main.go` plus tests in the usual
package layout.

**`Tools/peg_generator/` is closed, not proposed again.** Phases 87-92
already delivered the port. CPython's C backend and its Python backend are
deliberately not ported; replacing both is the Go backend. The closure
mapping:

| CPython source under `Tools/peg_generator/` | Go location or status |
|---|---|
| `pegen/tokenizer.py` | `internal/pegen/scan.go` (ported) |
| `pegen/grammar.py` | `internal/pegen/grammar.go` (ported) |
| `pegen/grammar_parser.py`, `pegen/metagrammar.gram` | `internal/pegen/metagrammar_gen.go`, `meta.go`, `meta_actions.go`; metagrammar carried as `Grammar/metagrammar.gram` (ported/self-hosted) |
| `pegen/validator.py`, `pegen/first_sets.py`, `pegen/sccutils.py` | `internal/pegen/analysis.go`; first sets are a diagnostic only (phase 88 correction) |
| `pegen/parser_generator.py` | `internal/pegen/generate.go` (ported `.pea` lowering) |
| `pegen/c_generator.py`, `pegen/python_generator.py` | **not ported**; replaced by `internal/pegen/gogen.go` (Go backend) |
| `pegen/parser.py` | `internal/pegenrt/runtime.go` (ported runtime) |
| `pegen/__main__.py` | `cmd/pegen/main.go` (ported CLI) |
| `pegen/build.py`, `pegen/testutil.py`, `pegen/ast_dump.py`, `pegen/grammar_visualizer.py`, `pegen/keywordgen.py` | **not ported** (build/test helpers, visualizer, keyword generator) |
| `peg_extension/__init__.py`, `peg_extension/peg_extension.c` | **not ported** (C extension build helper) |
| `Makefile`, `pyproject.toml`, `mypy.ini`, `.ruff.toml`, `.clang-format`, `.gitignore`, `pegen/__init__.py` | **not ported** (package/build/lint configuration) |

`Tools/peg_generator` has 26 files and 158,065 bytes. Its carried inputs
and sha256 are recorded in `10-go-pegen-plan.md`; the generator output
(`internal/parser/parser_gen.go` and `internal/pegen/metagrammar_gen.go`)
is committed and regenerated by `make generate-pegen-parser`. Nothing in
this file reopens that work.

### Part 2 - Programs/ inventory (complete)

Every entry of `Programs/` (9 files). "Carry" means the tool is ported to
the listed `cmd/<name>/` target; "Conceptual" means the idea lives in Go
elsewhere; "Not applicable" means no gpython purpose.

| File | Lines | Bytes | Language | Purpose | Disposition | Port target |
|---|---:|---:|---|---|---|---|
| `Programs/README` | 1 | 67 | prose | One-line description: "Source files for binary executables (as opposed to shared modules)". | Not applicable | - |
| `Programs/_bootstrap_python.c` | 109 | 3,031 | C | Restricted CPython interpreter built from the frozen bootstrap modules (`_frozen_importlib`, `_frozen_importlib_external`, `zipimport`); runs `Tools/build/deepfreeze.py` on hosts with no or an older Python. Isolates itself from the system Python by clearing prefix variables. | Not applicable | - (gpython's generators are Go; no bootstrap Python exists) |
| `Programs/_freeze_module.c` | 264 | 6,903 | C | Stand-alone executable that compiles one Python source file, marshals the code object and writes a C byte array `_Py_M__<name>[]`; arguments `name inpath outpath`; exit 2 for wrong argument count, 1 for runtime/read/compile/write errors, 0 on success. | Carry | `cmd/freezemodule/` |
| `Programs/_freeze_module.py` | 68 | 1,881 | Python | Pure-Python equivalent of `_freeze_module.c`, same three arguments and the same C-array output (header differs); compiles with `compile(..., optimize=0, dont_inherit=True, module=name)` and `marshal.dumps`. | Carry | `cmd/freezemodule/` |
| `Programs/_testembed.c` | 3,245 | 87,339 | C | Executable of 77 embedded-interpreter C API test cases selected by `argv[1]` (`test_init_from_config`, `test_repeated_init_and_subinterpreters`, audit tests, `test_frozenmain`, etc.); prints the case list and returns -1 on no match; driven by `Lib/test/test_embed.py`. | Not applicable | - (C embedding API; gpython embeds through Go `examples/`) |
| `Programs/freeze_test_frozenmain.py` | 48 | 1,250 | Python | Compiles `test_frozenmain.py` and writes the generated C header `test_frozenmain.h` (`M_test_frozenmain[]`); argument `filename`; exits 1 if no filename. | Not applicable | - (CPython `Py_FrozenMain` fixture) |
| `Programs/python.c` | 17 | 266 | C | Minimal executable entry point: `main` calls `Py_BytesMain` (POSIX) or `wmain` calls `Py_Main` (Windows). | Conceptual | `cmd/gpython/main.go` (already the gpython entry point) |
| `Programs/test_frozenmain.h` | 39 | 1,951 | C header | Generated `M_test_frozenmain[]` byte array consumed by `_testembed.c`'s `test_frozenmain`. | Not applicable | - |
| `Programs/test_frozenmain.py` | 17 | 444 | Python | Script executed by `Py_FrozenMain` in the embedding test: imports `sys` and `_testinternalcapi`, prints "Frozen Hello World", `sys.argv` and selected config values. | Not applicable | - |

### Part 3 - Tools/ inventory (complete)

Every top-level entry of `Tools/` (30 entries: 27 directories and 3 files).
The sub-tables that follow cover the multi-file tools and the files whose
dispositions differ inside a selected directory.

| Entry | Files | Bytes | Language(s) | Purpose | Disposition | Port target |
|---|---:|---:|---|---|---|---|
| `Tools/README` | 1 | 2,671 | prose | Index describing each Tools directory. | Not applicable | - |
| `Tools/build` | 26 | 214,414 | Python, shell, config | Regeneration and release build scripts: tokens, SRE/Unicode/HTML data, frozen modules and deep freeze, stable ABI, SBOM, warning/extension checks. | Carry (selected files) | `cmd/generate-token/`, `cmd/generate-sre-constants/`, `cmd/generate-re-casefix/`, `cmd/generate-stdlib-module-names/`, `cmd/parse-html5-entities/` |
| `Tools/buildbot` | 6 | 7,729 | Windows batch | Batch files for CPython Windows buildbot workers (build, test, MSI, clean, remote deploy, remote python info). | Not applicable | - |
| `Tools/c-analyzer` | 66 | 575,234 | Python, TSV | Statically parses CPython C sources to find global variables and C API declarations; `check-c-globals.py` enforces that no new C globals were added. | Not applicable | - |
| `Tools/cases_generator` | 22 | 241,558 | Python, markdown | Code generators that read the `Python/bytecodes.c` instruction-definition DSL and emit CPython's interpreter/optimizer C cases, opcode ids/targets and opcode metadata. | Not applicable | - |
| `Tools/check-c-api-docs` | 3 | 6,113 | Python | Checks that public C API headers are documented in `Doc/c-api`, using an ignore list for exceptions. | Not applicable | - |
| `Tools/clinic` | 22 | 285,862 | Python, config | Argument Clinic: preprocesses `//[clinic]` blocks in C/Python sources and generates C argument parsing boilerplate and introspection signatures. | Not applicable | - |
| `Tools/freeze` | 18 | 70,677 | Python, HTML, config | Legacy freeze: parses imports and compiles a script plus its modules to marshalled C arrays, then writes `frozen.c`, `config.c` and a Makefile linked with libpython for a standalone executable. | Conceptual | `cmd/freeze/` (gpython-native, phase 96) |
| `Tools/ftscalingbench` | 1 | 11,744 | Python | Benchmarks for scaling bottlenecks in the free-threaded interpreter (object call, C call, context manager, generator, method, dataclass, descriptor, etc.). | Not applicable | - |
| `Tools/gdb` | 1 | 73,476 | Python | Python extension loaded inside gdb that pretty-prints libpython C objects (strings, lists, dicts, frames). | Not applicable | - |
| `Tools/i18n` | 4 | 42,459 | Python, config | Gettext tools: `pygettext.py` extracts `.pot` from Python source, `msgfmt.py` compiles `.po` to binary `.mo`, `makelocalealias.py` converts the X11 `locale.alias` file to a `locale.py` mapping. | Not applicable | - |
| `Tools/importbench` | 2 | 9,451 | Python | Microbenchmarks for import scenarios: `sys.modules` cache, built-in, source with/without bytecode and `tabnanny`/`decimal`, with JSON result comparison. | Carry | `cmd/importbench/` |
| `Tools/inspection` | 1 | 18,043 | Python | Benchmark for the PEP 678 external debugger interface through `_remote_debugging` (sampling profiler, stack traces, thread stress workloads). | Not applicable | - |
| `Tools/jit` | 15 | 121,181 | Python, C, config | Build tooling for CPython's experimental JIT (PEP 744): LLVM stencil assembly, target triples, DWARF unwind data, optimizer passes; requires LLVM 21. | Not applicable | - |
| `Tools/lockbench` | 1 | 4,232 | Python | Benchmarks CPython `PyMutex` locks through `_testinternalcapi.benchmark_locks`, reporting acquisitions/s and Jain fairness. | Not applicable | - |
| `Tools/msi` | 130 | 473,520 | WiX, batch, PowerShell, Python, C++ | Windows MSI/EXE installer definition and build scripts: WiX `.wxs`/`.wixproj`, bundle bootstrapper C++, `csv_to_wxs.py`, `generate_md5.py`, `purge.py`. | Not applicable | - |
| `Tools/nuget` | 7 | 10,871 | nuspec, batch, MSBuild | NuGet package definitions (`python`, `pythonx86`, `pythonarm32`, `pythondaily`, symbols) and build script. | Not applicable | - |
| `Tools/patchcheck` | 3 | 21,025 | Python | Contributor patch checker (git diff checks for whitespace, news entries, docs, tests, clinic regeneration, C rules) plus `reindent.py` and `untabify.py` Python source formatters. | Not applicable | - |
| `Tools/peg_generator` | 26 | 158,065 | Python, C, grammar | CPython PEG parser generator: reads `Grammar/python.gram` and the metagrammar and emits C or Python parsers. Already ported in phases 87-92 and closed. | Conceptual | `internal/pegen`, `internal/pegenrt`, `cmd/pegen` (closed) |
| `Tools/picklebench` | 2 | 48,941 | Python, markdown | Memory-DoS and chunked-reading benchmark for pickle `BINBYTES8`, `BINUNICODE8`, `BYTEARRAY8`, `FRAME` and `LONG4`, including antagonistic truncated pickles. | Not applicable | - |
| `Tools/pixi-packages` | 5 | 6,433 | YAML, TOML, shell | Pixi package recipes for downstream CPython source builds (default, freethreading, asan, tsan variants). | Not applicable | - |
| `Tools/requirements-dev.txt` | 1 | 237 | text | CPython's Python-level development and regeneration dependency pins. | Not applicable | - |
| `Tools/requirements-hypothesis.txt` | 1 | 109 | text | Hypothesis dependency pin for CPython CI. | Not applicable | - |
| `Tools/scripts` | 9 | 79,530 | Python, shell | Single-file developer scripts: refcount dump analysis, CPython long divmod threshold, IDLE/pydoc launchers, long conversion tables, list-sort benchmark, pystats summary, variable-access benchmark. | Carry (selected file) | `cmd/var-access-benchmark/` |
| `Tools/ssl` | 2 | 26,933 | Python | `make_ssl_data.py` generates the C header of OpenSSL error codes/mnemonics; `multissltests.py` downloads, builds and tests CPython against multiple OpenSSL/LibreSSL/AWS-LC versions. | Not applicable | - |
| `Tools/tsan` | 2 | 967 | text | ThreadSanitizer suppression lists for the CPython C runtime. | Not applicable | - |
| `Tools/ubsan` | 1 | 977 | text | UBSan suppression list for the CPython C runtime. | Not applicable | - |
| `Tools/unicode` | 24 | 1,548,365 | Python, mapping data | Generators for `unicodedata`, codec modules and `stringprep` from Unicode Character Database and mapping files; `makeunicodedata.py` with `dawg.py` builds the Unicode 17.0.0 property, name and type tables. | Carry (selected files) | `cmd/makeunicodedata/` |
| `Tools/unittestgui` | 2 | 19,077 | Python | Tkinter GUI front end for `unittest` test discovery and running. | Not applicable | - |
| `Tools/wasm` | 7 | 4,072 | Python, shell, TOML | CPython WebAssembly build configuration: `wasi.py`/`wasi` package, `emscripten` package, `wasi-env` helper for WASI-SDK; wrappers are deprecated redirects to `Platforms/`. | Not applicable | - |

#### Sub-table: `Tools/build/` (26 files)

| File | Purpose | Disposition | Port target |
|---|---|---|---|
| `Tools/build/.ruff.toml` | Ruff lint configuration for the scripts. | Not applicable | - |
| `Tools/build/.warningignore_macos` | macOS warning allowlist used by `check_warnings.py`. | Not applicable | - |
| `Tools/build/.warningignore_ubuntu` | Ubuntu warning allowlist used by `check_warnings.py`. | Not applicable | - |
| `Tools/build/check_extension_modules.py` | Parses `Modules/config.c.in`, `PC/config.c`, `Modules/Setup*` and sysconfig to verify built extension modules and list module names; provides `ModuleChecker`. | Not applicable | - (`cmd/generate-stdlib-module-names/` replaces `ModuleChecker` with the Go module table) |
| `Tools/build/check_warnings.py` | Parses clang/gcc compiler output and fails on warnings outside the allowlist files. | Not applicable | - (Go uses `make vet` and `make staticcheck`) |
| `Tools/build/compute-changes.py` | Computes which GitHub Actions workflows need to run for a changed path set; called from the reusable context workflow. | Not applicable | - |
| `Tools/build/consts_getter.py` | Reads `_PY_NSMALLNEGINTS`/`_PY_NSMALLPOSINTS` from `Include/internal/pycore_runtime_structs.h`; helper for `generate_global_objects.py` and `deepfreeze.py`. | Not applicable | - |
| `Tools/build/deepfreeze.py` | Deep-freezes compiled code objects into C source: recursively emits static `PyObject`/code/tuple/unicode/bytes constants with sharing cache, decoding `_freeze_module` headers through `umarshal.py`; `-o/--output` (default `deepfreeze.c`), `-v/--verbose`, `-f/--file` or `file:modname` args; emits `_Py_Deepfreeze_Init`/`Fini`. | Conceptual | `internal/python/module.go` frozen registry and `internal/importlib/gen_importlib.go` (source embedding); the C object layout is not portable |
| `Tools/build/freeze_modules.py` | Manifest-driven frozen module tables: parses the `FROZEN` list of module/package specs from `Lib/`, resolves submodule patterns, and regenerates `Python/frozen.c` includes/tables/aliases, `Makefile.pre.in` frozen rules and the PCbuild project; calls `update_file.py`. | Conceptual | `internal/importlib/gen_importlib.go` (importlib source table) and `internal/python/module.go` (`RegisterFrozenModule`/`FrozenModules`); future manifest for `cmd/freezemodule/` |
| `Tools/build/generate-build-details.py` | Generates `build-details.json` for PEP 739. | Not applicable | - |
| `Tools/build/generate_global_objects.py` | Scans C sources for `_Py_ID()`/`_Py_DECLARE_STR()` and regenerates `Include/internal/pycore_global_strings.h` and `pycore_runtime_init_generated.h` with interned strings, identifiers, small ints and bytes singletons. | Not applicable | - (C immortal-object tables; gpython has no generated C runtime) |
| `Tools/build/generate_levenshtein_examples.py` | Generates 10,000 unique examples for traceback Levenshtein short-circuit tests into a JSON file; argument `FILE`, `--overwrite`. | Not applicable | - (CPython test fixture data) |
| `Tools/build/generate_re_casefix.py` | Generates `Lib/re/_casefix.py` (`_EXTRA_CASES`) from Unicode uppercase folding; see Part 5.4. | Carry | `cmd/generate-re-casefix/` |
| `Tools/build/generate_sbom.py` | Generates an SPDX Software Bill of Materials for CPython's bundled dependencies. | Not applicable | - |
| `Tools/build/generate_slots.py` | Generates CPython 3.15 type/module slot C headers and source from `Python/slots.toml`. | Not applicable | - (no C type slots in gpython) |
| `Tools/build/generate_sre_constants.py` | Generates `Modules/_sre/sre_constants.h` and `sre_targets.h` from `Lib/re/_constants.py`; see Part 5.3. | Carry | `cmd/generate-sre-constants/` |
| `Tools/build/generate_stdlib_module_names.py` | Generates the `sys.stdlib_module_names` C list from builtin/extension/frozen modules and `Lib/`; see Part 5.5. | Carry | `cmd/generate-stdlib-module-names/` |
| `Tools/build/generate_token.py` | Generates token tables (`Lib/token.py`, C header/source, docs table) from `Grammar/Tokens`; see Part 5.2. | Carry | `cmd/generate-token/` |
| `Tools/build/mypy.ini` | mypy configuration for the scripts. | Not applicable | - |
| `Tools/build/parse_html5_entities.py` | Compares, creates or patches the HTML5 named-entity table in `Lib/html/entities.py` from the WHATWG `entities.json`; see Part 5.6. | Carry | `cmd/parse-html5-entities/` |
| `Tools/build/regen-configure.sh` | Regenerates CPython's autoconf `configure` from its inputs. | Not applicable | - (gpython has no configure script) |
| `Tools/build/smelly.py` | Checks that exported libpython/C-extension symbols start with `Py`/`_Py` or are listed exceptions. | Not applicable | - (no C ABI in gpython) |
| `Tools/build/stable_abi.py` | Checks or generates the CPython stable C ABI manifest and related files, and checks limited-API signatures; `--generate` and action arguments. | Not applicable | - (stable C ABI is not a gpython concept) |
| `Tools/build/umarshal.py` | Unmarshals `.pyc` and marshalled code-object data for the freeze tooling (`deepfreeze.py`). | Conceptual | `internal/stdlib/marshal` (the Go marshal reader/writer) |
| `Tools/build/update_file.py` | Replaces a file only when its contents changed (temp-file write); CLI `filename tmpfile [--create] [--exitcode]`, exit 0 same, 1 updated, 2 created. | Not applicable | - (the Makefile `generate-check` target already detects stale generated files with git) |
| `Tools/build/verify_ensurepip_wheels.py` | Compares sha256 checksums of the wheels in `ensurepip` with the PyPI download page. | Not applicable | - |

#### Sub-table: `Tools/scripts/` (9 files)

| File | Purpose | Disposition | Port target |
|---|---|---|---|
| `Tools/scripts/README` | Prose index of the scripts. | Not applicable | - |
| `Tools/scripts/combinerefs.py` | Combines the two `PYTHONDUMPREFS` output blocks of a debug CPython shutdown into `address refcnt type repr` lines. | Not applicable | - (no refcounts in Go) |
| `Tools/scripts/divmod_threshold.py` | Measures the big-integer size threshold where `_pylong.int_divmod` beats `longobject.c` divmod. | Not applicable | - (CPython C internals) |
| `Tools/scripts/idle3` | Launcher for `idlelib.pyshell.main`. | Not applicable | - (no Tkinter/IDLE in gpython) |
| `Tools/scripts/long_conv_tables.py` | Emits the C tables `log_base_BASE`, `convwidth_base`, `convmultmax_base` for `longobject.c` string-to-int conversion. | Not applicable | - (CPython C representation) |
| `Tools/scripts/pydoc3` | Launcher for `pydoc.cli`. | Not applicable | - (gpython can run the carried `Lib/pydoc.py` directly) |
| `Tools/scripts/sortperf.py` | Benchmarks `list.sort()` on nine data patterns; requires the third-party `pyperf` package. | Not applicable | - (third-party `pyperf`; Go benchmarks are in `internal/vm/benchmarks/`) |
| `Tools/scripts/summarize_stats.py` | Summarizes CPython 3.15 specialization `pystats` counters from `/tmp/py_stats/` or JSON, reading metadata from CPython sources. | Not applicable | - (no specialization stats in gpython) |
| `Tools/scripts/var_access_benchmark.py` | Measures local/nonlocal/global/builtin/attribute/container access speeds with `timeit`; see Part 5.9. | Carry | `cmd/var-access-benchmark/` |

#### Sub-table: `Tools/unicode/` (24 files)

| File | Purpose | Disposition | Port target |
|---|---|---|---|
| `Tools/unicode/Makefile` | Driver that downloads Unicode mapping files and runs the codec generators. | Not applicable | - |
| `Tools/unicode/comparecodecs.py` | Compares encode/decode results of two codecs over all code points. | Not applicable | - (manual debugging aid; codec tests live in `Lib/test`) |
| `Tools/unicode/dawg.py` | Minimal acyclic DAWG construction and packed lookup for Unicode names; supports `makeunicodedata.py`. | Carry | `cmd/makeunicodedata/` (ported with the generator) |
| `Tools/unicode/gencjkcodecs.py` | Driver for the CJK codec map generators. | Not applicable | - (C codec map tables) |
| `Tools/unicode/gencodec.py` | Generates Python codec modules and `.mapping` files from Unicode mapping files. | Not applicable | - (codec modules are carried in `Lib/encodings`) |
| `Tools/unicode/genmap_japanese.py` | Generates Japanese (Shift-JIS/JIS X 0208/0212/0213, CP932) C codec tables. | Not applicable | - |
| `Tools/unicode/genmap_korean.py` | Generates Korean C codec tables. | Not applicable | - |
| `Tools/unicode/genmap_schinese.py` | Generates Simplified Chinese C codec tables. | Not applicable | - |
| `Tools/unicode/genmap_support.py` | Shared buffered C table writers for the CJK map generators. | Not applicable | - |
| `Tools/unicode/genmap_tchinese.py` | Generates Traditional Chinese C codec tables. | Not applicable | - |
| `Tools/unicode/genwincodec.py` | Generates a Python codec module from a Windows code page through ctypes `MultiByteToWideChar`. | Not applicable | - (Windows API) |
| `Tools/unicode/genwincodecs.bat` | Batch driver for `genwincodec.py`. | Not applicable | - |
| `Tools/unicode/listcodecs.py` | Lists all codec modules found in `encodings`. | Not applicable | - |
| `Tools/unicode/makeunicodedata.py` | Builds `Modules/unicodename_db.h`, `Modules/unicodedata_db.h`, `Objects/unicodetype_db.h` and reruns `mkstringprep.py` for Unicode 17.0.0; see Part 5.7. | Carry | `cmd/makeunicodedata/` |
| `Tools/unicode/mkstringprep.py` | Regenerates `Lib/stringprep.py` tables from RFC 3454 and Unicode 3.2.0. | Not applicable | - (the carried `Lib/stringprep.py` is already generated) |
| `Tools/unicode/python-mappings/CP1140.TXT` | Mapping input for the EBCDIC/Windows codec generator. | Not applicable | - |
| `Tools/unicode/python-mappings/CP273.TXT` | Mapping input for a Windows code page generator. | Not applicable | - |
| `Tools/unicode/python-mappings/GB2312.TXT` | Mapping input for the GB2312 codec generator. | Not applicable | - |
| `Tools/unicode/python-mappings/KOI8-U.TXT` | Mapping input for the KOI8-U codec generator. | Not applicable | - |
| `Tools/unicode/python-mappings/TIS-620.TXT` | Mapping input for the TIS-620 codec generator. | Not applicable | - |
| `Tools/unicode/python-mappings/diff/jisx0213-2000-std.txt.diff` | Patch for the JIS X 0213 mapping data. | Not applicable | - |
| `Tools/unicode/python-mappings/diff/jisx0213-2004-std.txt.diff` | Patch for the JIS X 0213:2004 mapping data. | Not applicable | - |
| `Tools/unicode/python-mappings/gb-18030-2000.xml` | Mapping input for the GB18030 codec generator. | Not applicable | - |
| `Tools/unicode/python-mappings/jisx0213-2004-std.txt` | Mapping input for the Japanese JIS X 0213 codec generator. | Not applicable | - |

#### Sub-table: `Tools/peg_generator/` (26 files, closed)

The disposition of every file is **Conceptual/closed**: the port is
already implemented in phases 87-92; a source listed "not ported" was
deliberately left out and is not proposed again.

| File | Role | Status / Go location |
|---|---|---|
| `Tools/peg_generator/pegen/__main__.py` | CLI and `c`/`python` subcommands | Ported: `cmd/pegen/main.go` |
| `Tools/peg_generator/pegen/tokenizer.py` | Tokenizer for the `.gram` meta-language | Ported: `internal/pegen/scan.go` |
| `Tools/peg_generator/pegen/grammar.py` | Grammar model and clean/flatten pass | Ported: `internal/pegen/grammar.go` |
| `Tools/peg_generator/pegen/grammar_parser.py` | Generated parser for the metagrammar | Replaced: `internal/pegen/metagrammar_gen.go` (self-hosted) |
| `Tools/peg_generator/pegen/metagrammar.gram` | Metagrammar source | Carried: `Grammar/metagrammar.gram`; used to generate `internal/pegen/metagrammar_gen.go` |
| `Tools/peg_generator/pegen/parser.py` | PEG runtime (mark/reset, expect, lookahead, memo, errors) | Ported: `internal/pegenrt/runtime.go` |
| `Tools/peg_generator/pegen/parser_generator.py` | `.pea` lowering pass | Ported: `internal/pegen/generate.go` |
| `Tools/peg_generator/pegen/c_generator.py` | C backend | Not ported; replaced by `internal/pegen/gogen.go` |
| `Tools/peg_generator/pegen/python_generator.py` | Python backend | Not ported; replaced by `internal/pegen/gogen.go` |
| `Tools/peg_generator/pegen/validator.py` | Rule-reference checks | Ported: `internal/pegen/analysis.go` |
| `Tools/peg_generator/pegen/first_sets.py` | First-set computation | Ported as diagnostic in `internal/pegen/analysis.go`; no backend uses it (phase 88 correction) |
| `Tools/peg_generator/pegen/sccutils.py` | Strongly connected components | Ported: `internal/pegen/analysis.go` |
| `Tools/peg_generator/pegen/ast_dump.py` | `ast.dump` copy for tests | Not ported (test helper) |
| `Tools/peg_generator/pegen/build.py` | Builds the C test extension | Not ported (test helper) |
| `Tools/peg_generator/pegen/grammar_visualizer.py` | Graphviz grammar visualizer | Not ported |
| `Tools/peg_generator/pegen/keywordgen.py` | Generates `Lib/keyword.py` | Not ported |
| `Tools/peg_generator/pegen/testutil.py` | Test helpers | Not ported (test helper) |
| `Tools/peg_generator/pegen/__init__.py` | Package init | Not ported (package marker) |
| `Tools/peg_generator/peg_extension/__init__.py` | C extension package marker | Not ported (build helper) |
| `Tools/peg_generator/peg_extension/peg_extension.c` | C extension for parser comparison tests | Not ported (build helper) |
| `Tools/peg_generator/Makefile` | Build driver for the generator | Not ported (build config) |
| `Tools/peg_generator/pyproject.toml` | Python project metadata | Not ported (build config) |
| `Tools/peg_generator/mypy.ini` | mypy configuration | Not ported (lint config) |
| `Tools/peg_generator/.ruff.toml` | Ruff configuration | Not ported (lint config) |
| `Tools/peg_generator/.clang-format` | Clang format configuration | Not ported (format config) |
| `Tools/peg_generator/.gitignore` | Ignore rules | Not ported (repo config) |

#### Sub-tables for the remaining multi-file tools

All rows below are **Not applicable**; the reason is on each row or in the
entry's Tools table reason.

**`Tools/buildbot/` (6 files)** - Windows batch files for CPython buildbot
workers: `Tools/buildbot/build.bat`, `Tools/buildbot/buildmsi.bat`,
`Tools/buildbot/clean.bat`, `Tools/buildbot/remoteDeploy.bat`,
`Tools/buildbot/remotePythonInfo.bat`, `Tools/buildbot/test.bat`. Reason:
Windows buildbot automation for the CPython C build.

**`Tools/check-c-api-docs/` (3 files)** - `main.py` scans `Include/` for C
API symbols and checks `Doc/c-api` coverage; `ignored_c_api.txt` is the
allowlist; `mypy.ini` is lint config. Reason: CPython C API documentation
check.

**`Tools/clinic/` (22 files)** - `clinic.py` is the entry wrapper;
`libclinic/` (19 `.py`: `__init__.py`, `app.py`, `block_parser.py`,
`clanguage.py`, `cli.py`, `codegen.py`, `converter.py`, `converters.py`,
`cpp.py`, `dsl_parser.py`, `errors.py`, `formatting.py`, `function.py`,
`identifiers.py`, `language.py`, `parse_args.py`, `parser.py`,
`return_converters.py`, `utils.py`) is the Argument Clinic
parser/generator; `.ruff.toml` and `mypy.ini` are config. Reason: generates
CPython C argument-parsing boilerplate; no C extension API in gpython.

**`Tools/c-analyzer/` (66 files)** - entry scripts
`Tools/c-analyzer/c-analyzer.py`,
`Tools/c-analyzer/check-c-globals.py`,
`Tools/c-analyzer/table-file.py`, `Tools/c-analyzer/must-resolve.sh`;
packages `Tools/c-analyzer/c_analyzer/` (analyzer/CLI/data/info/match),
`Tools/c-analyzer/c_parser/` (C99 parser, preprocessor backends clang/gcc/
pure, parser regexes/declarations/functions/globals, `info.py`) and
`Tools/c-analyzer/c_common/` (shared fs/log/table/script utilities),
`Tools/c-analyzer/cpython/` (CPython-specific analyzer, builtin types, C
API, file list, three `.tsv` data tables), `Tools/c-analyzer/distutils/`
(vendored distutils compiler helpers for preprocessing). Reason: analyzes
CPython C globals; gpython has no C source tree.

**`Tools/cases_generator/` (22 files)** - `README.md` and
`interpreter_definition.md` document the DSL; `lexer.py`, `plexer.py`,
`parsing.py`, `parser.py`, `analyzer.py`, `stack.py` and `cwriter.py`
implement parsing/analysis of `Python/bytecodes.c`; the generators are
`tier1_generator.py`, `tier2_generator.py`, `optimizer_generator.py`,
`opcode_id_generator.py`, `opcode_metadata_generator.py`,
`py_metadata_generator.py`, `target_generator.py`,
`uop_id_generator.py`, `uop_metadata_generator.py` and
`record_function_generator.py`; `generators_common.py` holds shared
helpers; `_typing_backports.py`, `mypy.ini` are support/config. Reason:
generates CPython's C interpreter switch and opcode metadata from its C
bytecode DSL; gpython's VM has its own Go opcodes in
`internal/vm/opcodes.go`.

**`Tools/freeze/` (18 files)** - `README`, `freeze.py` (driver, options
`-p`, `-P`, `-e`, `-o`, `-w`, `-c`, `-m`, `-d`, `-x`, `-X`, `-i`, `-b`,
`-h`), `bkfile.py`, `checkextensions.py`, `checkextensions_win32.py`,
`extensions_win32.ini`, `flag.py`, `makeconfig.py`, `makefreeze.py`,
`makemakefile.py`, `parsesetup.py`, `regen_frozen.py`,
`winmakemakefile.py`, `hello.py`, `test/Makefile`, `test/freeze.py`,
`test/ok.py`, `win32.html`. Reason: legacy C freeze that builds a
standalone executable by compiling C objects and linking libpython; the
module-freezing idea is recorded separately (conceptual `freeze_modules.py`
and carried `Programs/_freeze_module.py`).

Asked 2026-12-30 whether a `freeze` command can be added: **yes, but as a
gpython-native `cmd/freeze`, not a port of this C toolchain driver.** CPython's
freeze exists because libpython embeds as C objects: it parses a script's
imports, marshals each module into C arrays (`frozen.c`, `config.c`) and writes
a Makefile that links libpython; the C parts (`checkextensions*.py`,
`*win32*`, `Setup` parsing) have no gpython counterpart because gpython has no
C extensions and its stdlib modules are Go packages. The gpython equivalent of
its goal (one executable from a Python program) is built on the phase 94
`go:embed` mechanism plus, optionally, phase 95's `cmd/freezemodule` for
marshalled bytecode: a `cmd/freeze` tool would walk the entry script's static
imports (same static-import limitation as CPython freeze; dynamic imports are
listed by hand), copy or compile the modules into a generated Go package with
`//go:embed`, emit a small `main` that creates a context and runs the entry
script, and build the result with `go build` (the Go toolchain is the
replacement for the C compiler + libpython that freeze needed). It depends on
phase 94; it is recorded as phase 96 in `IMPLEMENTATION_PLAN.md` (Part K).

Full Go equivalent (asked 2026-12-30, including embedded Python modules and
the engine in one executable): **yes, and the shape is close to CPython's.**
`cmd/freeze` is a normal Go program that runs on the build machine:

1. Close the module graph: parse the entry script with `internal/parser` (the
   goyacc parser) and follow every static `import`/`from ... import` into the
   application directory, the carried `Lib/`, or the embedded stdlib; write the
   list (and a `-x`/`-i` style include/exclude flag set as CPython freeze has).
   Dynamic imports are a hand-listed `-m module` argument, exactly as in
   CPython freeze.
2. Stage a tiny Go module in a temporary directory: the collected `.py` files
   (or, through `cmd/freezemodule`, marshalled bytecode as Go byte slices
   registered with `python.RegisterFrozenModule`), an `embed.go` with
   `//go:embed all:app` and an `embed.FS` variable, a `main.go` that imports
   the gpython engine (`github.com/go-python/gpython/internal/python` plus the internal
   packages the context needs, or a small exported `Run` helper), mounts the
   embedded FS as `sys.path` (phase 94's mount), sets `sys.frozen = True` and
   a virtual `__file__` (CPython freeze sets `__file__ = "dummy.pyd"` for
   frozen modules), and runs the entry script. The staging directory is the
   package directory, which is what `go:embed` requires - no file has to be
   copied into this repository.
3. `go.mod` requires `github.com/go-python/gpython` at a pinned version (or a
   `replace` for a local checkout) so the produced executable contains the
   engine, the Go stdlib modules and the app's modules; `go build` is the
   replacement for CPython freeze's C compiler + libpython link step. The
   result is one static binary with no Python installation needed.
4. Size control: embedding the whole carried `Lib/` (phase 94) adds about
   15.6 MB; a freeze of one app only needs the module closure, so a `-minimal`
   mode embeds just the closure (CPython freeze also carries only what the
   script needs) - the existing phase 94 root embed package is the fallback
   for the rest of the stdlib.

Recorded with the details of the module list and the staging layout; the
implementation is a moderate Go command once phase 94 lands.

**Implementation results (phase 96, 2026-12-30, working tree, Go 1.27.5
linux/amd64).** Implemented as `cmd/freeze/` (Go only, no Python at build or
test time): `main.go` (flags `-o`, repeatable `-m`, repeatable `-x`,
`-minimal`, `-keep`, `-gpython-root`; usage `freeze [flags] script.py
[module...]`, with positional modules treated as extra `-m` entries),
`walk.go` (the static-import closure walk over the goyacc `internal/parser`
AST), `stage.go` (staging layout and the generated `go.mod`, `embed.go`,
`main.go`), `freeze.go` (discovery and the single `go build -o <output> .`
invocation), `README.md`, and tests under `cmd/freeze/*_test.go` with the
sample application in `cmd/freeze/testdata/sampleapp/`.

- **Import closure.** The entry script and each newly reached file are parsed
  with `internal/parser.Parse`; `import` and `from ... import` statements are
  followed through the application directory (script directory, package
  `__init__.py`, submodules, namespace directories) and then the carried
  `Lib/` tree. Absolute and relative imports are resolved, `-m`/positional
  modules are added by hand, `-x` excludes a module or package prefix, and
  `Lib/test` is never collected (recorded as excluded). Go-provided modules
  registered in the running freeze tool (`python.GetModuleImpl`: builtins, frozen
  modules and the registered `importlib` source package) are skipped because
  the generated binary imports the same engine. Unknown application imports
  are rejected; `try:`/`except ImportError:` guarded imports and unresolved
  imports inside carried `Lib` modules are recorded in the result instead
  (the carried `Lib/stat.py` `_stat` accelerator is the measured example).
  Dynamic `__import__`/`import_module` calls with string-literal arguments are
  recorded as warnings; parse errors are rejected.
- **Staging shape verified.** A Go internal-package probe showed that a
  staging module named `github.com/go-python/gpython/frozen/probe` with a
  `replace github.com/go-python/gpython => <repo>` builds and may import
  `github.com/go-python/gpython/internal/stdlib`, while a staging module named
  `probe` fails with `use of internal package
  github.com/go-python/gpython/internal/stdlib not allowed` (Go's
  internal-package rule is path-based). The staged module therefore uses
  `module github.com/go-python/gpython/frozen/app` with
  `require github.com/go-python/gpython v0.0.0` and the local `replace`; no
  new exported helper package is needed. `internal/stdlib` is required to
  wire `python.NewContext`/`python.Compile` and the Go stdlib modules.
- **Generated files.** `embed.go` has `//go:embed all:app` (and adds
  `//go:embed all:lib` in `-minimal` mode); `main.go` mounts `app/` at `/app`
  and the carried library at `python.EmbeddedLibPath` (`/lib/python3.15`), sets
  `sys.path` to `["/app", "/lib/python3.15"]`, sets `sys.frozen = True`, and
  compiles and runs the entry script as `__main__` with the virtual path
  `/app/<entry>` as `__file__` (also handling `SystemExit`). The default
  build imports the root `gpython` package and mounts `fs.Sub(gpython.LibFS,
  "Lib")`; `-minimal` imports only `python`, `internal/stdlib` and embeds the
  collected `lib/` closure. The collected Lib closure is still staged under
  `lib/` in default mode for closure validation and inspection, but only the
  minimal build embeds it. `go build` runs once with `GOWORK=off`; a build
  failure reports the compiler output and keeps the staging directory when
  `-keep` is set.
- **Measured sample.** `cmd/freeze/testdata/sampleapp` (entry `main.py` with a
  relative import inside package `mypkg` plus carried `Lib/colorsys.py`; 3
  app files and 1 lib file) froze and ran from an empty scratch directory
  with `GPYTHON_LIB` and `PYTHONPATH` unset, printing `frozen: True`,
  `file: /app/main.py`, `name: __main__`, `path: ['/app',
  '/lib/python3.15']`, `greet: hello world`, `helper: from helper`,
  `colorsys file: /lib/python3.15/colorsys.py`, `colorsys hsv: (0.0, 1.0,
  1.0)`. Binary sizes on this host: default **24,570,476 bytes**, `-minimal`
  **8,993,108 bytes**; `go tool nm` finds `github.com/go-python/gpython.LibFS`
  in the default binary and no `LibFS` symbol in the minimal one. Two freezes
  of the same input produced identical staged file snapshots (generated
  `go.mod`/`embed.go`/`main.go` and collected sources), and two runs of a
  frozen binary produced identical output.
- **Deviations recorded.** Static imports only (dynamic imports listed with
  `-m`), no C extensions (Go stdlib modules are linked in), the Go toolchain
  is required on the build machine, no JIT, virtual embedded paths are not
  files on disk, and the frozen program's `sys.path` is exactly the two
  mounts (no host `PYTHONPATH`, on-disk `Lib/` or site-packages search).

**`Tools/i18n/` (4 files)** - `pygettext.py` extracts gettext `.pot`
catalogs from Python source using `tokenize`; `msgfmt.py` compiles `.po`
to binary `.mo`; `makelocalealias.py` converts the X11 `locale.alias` file
to a Python mapping; `.ruff.toml` is lint config. Reason: gettext message
catalog development tools; gpython ships no message catalogs and does not
build `.mo` files.

Checked 2026-12-30 for the question "is Tools/i18n needed to enable
multilingual support": **no**. CPython's own build does not run these tools
(`Makefile.pre.in` only lists `test/test_tools/i18n_data` and
`msgfmt_data` as test data); in the CPython tree the only users are the
test-tools suite (`Lib/test/test_tools/test_i18n.py`,
`test_msgfmt.py`, carried under `Lib/test/`) and the gettext how-to
(`Doc/library/gettext.rst`, which names `pygettext.py`/`msgfmt.py` as
optional conveniences beside GNU `xgettext`/`msgfmt`). Runtime multilingual
support for a Python program is the `gettext` and `locale` modules, both
carried unchanged in `Lib/gettext.py` and `Lib/locale.py` (the alias table
`locale_encoding_alias` is already a Python dict inside `locale.py`; only
`makelocalealias.py` regenerates it), backed by the `_locale` accelerator
whose Go package is named by Part F phase 62 (`locale`, with datetime, time,
calendar, zoneinfo), and by the codecs/encodings registry (phase 53) and the
UTF-8 default encoding (phase 33). `Tools/i18n` would matter only if gpython
itself shipped translated messages or UI text, which it does not.

**`Tools/jit/` (15 files)** - `build.py` CLI (`target...`, `-d`, `-f`,
`-o/--output-dir`, `-p/--pyconfig-dir`, `-v`, `--cflags`, `--llvm-version`,
`--llvm-tools-install-dir`); `_targets.py`, `_stencils.py`, `_writer.py`,
`_optimizers.py`, `_dwarf.py`, `_llvm.py`, `_schema.py` implement target
assembly/stencil/DWARF/LLVM tooling; `example_trace_dump.py`; `jit.h`,
`shim.c`, `template.c`; `README.md`, `jit_infra.md`, `mypy.ini`. Reason:
builds CPython's experimental LLVM JIT; gpython has no JIT or LLVM
dictionary.

Asked 2026-12-30 whether a `jit` command can be added: **not as a port of
this tool.** `Tools/jit/build.py` compiles CPython's copy-and-patch stencils
(`template.c`, `jit.h`, `shim.c`) with LLVM 21 (`clang`, `llvm-readobj`,
`llvm-objdump`, `llvm-dwarfdump`) into per-architecture stencil blobs that
`_PyJIT_Compile` patches over CPython's own bytecode and frame layout (PEP
744, an experimental CPython build option). It is tied to CPython's opcode set,
its interpreter structs and the LLVM C toolchain; gpython's VM has its own
instruction set (recorded in phase 17) and no CPython frame layout, so these
stencils have nothing to patch, and the plan lists PEP 744's JIT as out of
scope. A JIT for gpython would be a new VM project, not a CPython tool:
Go's stdlib has no runtime assembler, so the realistic routes are cgo plus
LLVM's MCJIT/ORC (adding cgo and LLVM to the build), or hand-written
per-architecture machine-code emission with executable mmap (GOOS-specific,
unsafe); either is a large, separate effort.

Reverse-engineering the design and building a Go equivalent (asked
2026-12-30): **possible in principle, but it is a new VM subsystem, not a port
of `Tools/jit`.** What CPython's copy-and-patch JIT does:

- `build.py` compiles C stencils (`template.c`, `jit.h`, `shim.c`) once per
  target triple list (`aarch64`/`x86_64`/`i686` crossed with ELF, Mach-O,
  COFF) with `clang`, using `musttail` calls (continuation-passing style -
  the README states clang is needed because it is the only C compiler with
  guaranteed tail calls), then `llvm-objdump`/`llvm-readobj`/`llvm-dwarfdump`
  extract each stencil's bytes, relocation masks and unwind data into `.bin`
  files; `_stencils.py`/`_schema.py`/`_writer.py`/`_optimizers.py`/`_dwarf.py`/
  `_targets.py` are the schema, the stencil model, the writer and the target
  matrix; `PYTHON_JIT=0/1` toggles it at run time.
- At run time the interpreter copies a stencil's machine code into executable
  memory and patches operands (constants, jump targets) into it per bytecode,
  chaining stencils through the tail call. The stencils are templates for
  CPython's own bytecode and frame layout.

A Go equivalent for gpython would have to rebuild each piece for gpython's
instruction set (`internal/vm`), not reuse CPython's stencils:

- Build time: a Go generator (`cmd/jitgen`) writes stencils for a chosen
  GOARCH, compiles them (with clang/LLVM if a build machine has it, or via
  `go tool asm` on hand-written `.s` stencils to avoid the LLVM dependency),
  extracts the bytes and relocation masks, and emits a Go table - the role of
  `_stencils.py`/`_writer.py`/`_targets.py`.
- Run time: executable memory through `syscall.Mmap(..., PROT_EXEC)` on Unix
  and `VirtualAlloc` on Windows (not available on js/wasm or iOS); a
  dispatcher that patches operands and jumps between stencils; a hotness
  counter to decide what to compile.
- Go-specific hazards that CPython does not have: the Go runtime's
  signal-based asynchronous preemption and goroutine stack copying must be
  able to handle a PC inside runtime-generated code (Go's tracebacks need
  stack maps or a stub frame that keeps the JIT frames out of Go's own stack
  walker); generated code must not hold Go pointers in registers or in raw
  memory the GC cannot see; the build needs a per-GOARCH stencil set with
  build tags. These are solvable (the standard trick is to enter JIT code
  through one Go-ABI stub per transition and keep Go object pointers in Go
  slices), but each one is a correctness gate under `-race` and GC stress.
- Payoff: CPython's own copy-and-patch JIT is deliberately simple and its
  speed-up in the 3.13/3.14 releases has been modest outside a few workloads;
  the same tiering is worth designing for gpython (a fast threaded or
  superinstruction interpreter first, a copy-and-patch prototype for one
  GOARCH behind a build tag second). **Decision 2026-12-30: gpython does not
  plan a JIT; this analysis is reference only.** Only `cmd/freeze` is
  proposed (see the Tools/freeze note and phase 96 in
  `IMPLEMENTATION_PLAN.md`).

**`Tools/msi/` (130 files)** - Python helpers
`Tools/msi/csv_to_wxs.py`, `Tools/msi/generate_md5.py`,
`Tools/msi/purge.py`; Windows build scripts `Tools/msi/build.bat`,
`Tools/msi/buildrelease.bat`, `Tools/msi/testrelease.bat`,
`Tools/msi/uploadrelease.bat`, `Tools/msi/get_externals.bat`; PowerShell
`make_appx.ps1`, `make_cat.ps1`, `sign_build.ps1`, `uploadrelease.ps1`,
`sdktools.psm1`; MSBuild project files `msi.props`, `msi.targets`,
`wix.props`, `uploadrelease.proj`, `make_zip.proj`; WiX sources and
projects under `appendpath/`, `bundle/`, `core/`, `dev/`, `doc/`, `exe/`,
`freethreaded/`, `launcher/`, `lib/`, `path/`, `pip/`, `tcltk/`, `test/`,
`ucrt/` (52 `.wxs`, 30 `.wixproj`, 11 `.wxl`, 5 `.wxl_template`, bundle
bootstrapper C++ and assets); `README.txt`. Reason: Windows MSI/EXE
installer build.

**`Tools/nuget/` (7 files)** - `build.bat`, `make_pkg.proj`,
`python.nuspec`, `pythonarm32.nuspec`, `pythonx86.nuspec`,
`pythondaily.nuspec`, `pythondaily.symbols.nuspec`. Reason: NuGet
packaging for Windows.

**`Tools/patchcheck/` (3 files)** - `patchcheck.py` (contributor checklist
on git diff/status), `reindent.py` (4-space/untab rewriter with `-d`, `-r`,
`-n`, `-v`, `--newline`), `untabify.py` (`-t` tab width). Reason: CPython
patch workflow and Python formatting; gpython uses `gofmt` and its own
`CONTRIBUTE.md` checks.

**`Tools/picklebench/` (2 files)** - `README.md` documents the benchmark;
`memory_dos_impact.py` CLI (`--sizes`, `--protocol`, `--iterations`,
`--format`, `--baseline`, `--antagonistic`) measures pickle chunked-reading
memory/DoS behaviour for CPython's `_pickle`. Reason: CPython `_pickle` C
optimization benchmark.

**`Tools/pixi-packages/` (5 files)** - `README.md`, `build.sh`,
`pixi.toml`, `recipe.yaml`, `variants.yaml`. Reason: Pixi conda package
recipes for CPython source builds.

**`Tools/ssl/` (2 files)** - `make_ssl_data.py` (arguments `srcdir` and
output header; scans OpenSSL headers for error codes/mnemonics) and
`multissltests.py` (downloads/builds OpenSSL, LibreSSL, AWS-LC versions
and runs CPython SSL tests). Reason: CPython `_ssl` C/OpenSSL build and
test tooling; gpython uses Go `crypto/tls`.

**`Tools/tsan/` (2 files)** - `suppressions.txt`,
`suppressions_free_threading.txt`. Reason: sanitizer suppressions for the
CPython C runtime.

**`Tools/ubsan/` (1 file)** - `suppressions.txt`. Reason: sanitizer
suppressions for the CPython C runtime.

**`Tools/unittestgui/` (2 files)** - `README.txt` and `unittestgui.py`
(Tkinter `BaseGUITestRunner`/`GUITestResult` around `unittest` discovery).
Reason: Tkinter GUI runner; gpython has no Tkinter and its test harness is
`gpytest`.

**`Tools/wasm/` (7 files)** - `wasi.py`, `wasi/__main__.py`,
`wasi-env` (WASI-SDK environment helper), `emscripten/__main__.py`,
`emscripten/browser_test/run_test.sh`, `.ruff.toml`,
`emscripten/.editorconfig`. Reason: CPython Emscripten/WASI build
configuration, and the Python wrappers are deprecated redirects to
`Platforms/`; gpython's web target is the Go wasm build in `cmd/web/`
(phase 79).

### Part 4 - Dispositions and the `cmd/` targets

**Disposition counts by the 39 top-level units** (30 Tools entries + 9
Programs files):

| Disposition | Tools entries | Programs files | Total |
|---|---:|---:|---:|
| Carry into `cmd/<name>/` | 4 | 2 | 6 |
| Conceptual | 1 | 1 | 2 |
| Not applicable | 25 | 6 | 31 |
| **Total** | **30** | **9** | **39** |

The carried units expand to **9 `cmd/<name>/` targets**:

| `cmd/` target | CPython source(s) | Form | One-line purpose |
|---|---|---|---|
| `cmd/freezemodule/` | `Programs/_freeze_module.py`, `Programs/_freeze_module.c` | Go port | Compile one Python module with gpython's compiler, marshal it and emit a Go frozen-module table file. |
| `cmd/generate-token/` | `Tools/build/generate_token.py` | Go port | Read `Grammar/Tokens`; regenerate/verify `Lib/token.py` and emit the Go token name/spelling table. |
| `cmd/generate-sre-constants/` | `Tools/build/generate_sre_constants.py` | Go port | Read `Lib/re/_constants.py` and emit the Go `_sre` opcode/flag constants and target ordering. |
| `cmd/generate-re-casefix/` | `Tools/build/generate_re_casefix.py` | Go port | Generate/check `Lib/re/_casefix.py` and the Go case-folding equivalence table from pinned Unicode data. |
| `cmd/generate-stdlib-module-names/` | `Tools/build/generate_stdlib_module_names.py` | Go port | Build the `sys.stdlib_module_names` list from `Lib/` and the Go-provided module table. |
| `cmd/parse-html5-entities/` | `Tools/build/parse_html5_entities.py` | Go port | Compare/create/patch the HTML5 named-entity table in `Lib/html/entities.py` from `entities.json`. |
| `cmd/makeunicodedata/` | `Tools/unicode/makeunicodedata.py`, `Tools/unicode/dawg.py` | Go port | Build the Unicode 17.0.0 property, name and type tables as Go data for `unicodedata` and case mappings. |
| `cmd/importbench/` | `Tools/importbench/importbench.py`, `Tools/importbench/README` | Carried Python script | Run CPython's import-scenario microbenchmarks under gpython for the import pipeline. |
| `cmd/var-access-benchmark/` | `Tools/scripts/var_access_benchmark.py` | Carried Python script | Measure variable, attribute and container access in gpython's VM against CPython 3.15.2. |

### Part 5 - Reverse engineering of the carried tools

Each subsection records the tool as it exists in v3.15.2: inputs, outputs,
flags, exit codes, algorithm, dependencies, how gpython uses it, and the
Go port shape in `cmd/<name>/`. The Go port shapes are designs, not code;
the phase implements and tests them.

#### 5.1 `cmd/freezemodule/` - Programs/_freeze_module.py and _freeze_module.c

**Sources.** `Programs/_freeze_module.py` (68 lines, 1,881 bytes) and
`Programs/_freeze_module.c` (264 lines, 6,903 bytes). The C file says
"Keep this file in sync with Programs/_freeze_module.py"; both implement
the same command.

**What it does.** Turns one Python source file into a frozen module for
embedding in the interpreter. The frozen module identifier `name` is a
dotted module name; its C symbol is `_Py_M__` followed by `name` with
every `.` replaced by `_`. The output is a C source file containing one
`const unsigned char _Py_M__<name>[] = { ... };` array of decimal bytes,
16 bytes per line.

**C contract (Programs/_freeze_module.c).** `main` requires exactly 4
arguments (`argv[0] name inpath outpath`); otherwise it prints
`need to specify the name, input and output paths` to stderr and returns
**2**. It first installs stub frozen tables (`_PyImport_FrozenBootstrap`,
`_PyImport_FrozenStdlib`, `_PyImport_FrozenTest`, `PyImport_FrozenModules`,
`_PyImport_FrozenAliases`) so that initialising the runtime cannot import
a stale `_frozen_importlib`. `runtime_init` creates a `PyInitConfig` with
`site_import=0`, `program_name="./_freeze_module"`, `_install_importlib=0`
and `_init_main=0`; a config or init error prints the error and exits
**1**. `read_text` reads the input in binary, checks `fstat` size and
reports short reads; errors return NULL. `compile_and_marshal` builds the
filename `"<frozen NAME>"`, calls
`Py_CompileStringExFlags(text, filename, Py_file_input, NULL, 0)` and
`PyMarshal_WriteObjectToString(code, Py_MARSHAL_VERSION)`. `write_frozen`
opens the output in text mode, writes the header
`/* Auto-generated by Programs/_freeze_module.c */`, the array and checks
for write errors. Success returns **0**; any read, compile, marshal or
write failure prints the Python error and returns **1**.

**Python contract (Programs/_freeze_module.py).** Uses `sys.argv`; if
`len(sys.argv) != 4` it calls `sys.exit("need to specify the name, input and output paths\n")`,
which prints and exits **1** (not 2). It reads the input as bytes, calls
`compile(text, f"<frozen {name}>", "exec", optimize=0, dont_inherit=True, module=name)`,
then `marshal.dumps(code)`, and writes the header
`/* Auto-generated by Programs/_freeze_module.py */` plus the same C array
with 16 bytes per line. The docstring notes the generated bytecode can
differ slightly from the C version because `compile()` sets
`PyCF_SOURCE_IS_UTF8` and because objects have extra references, so the
marshaller emits `FLAG_REF` entries and a reference hashtable.

**Inputs/outputs/flags.** No option flags. Three positional arguments:
module name, input source path, output header path. Dependency:
`marshal` (and `compile` builtin) for the Python version; the C version
uses libpython internals and has no Python dependency at run time beyond
the compiled executable.

**Example (CPython).**

```sh
python3.15 Programs/_freeze_module.py importlib._bootstrap \
    Lib/importlib/_bootstrap.py Python/frozen_modules/importlib._bootstrap.h
```

**How gpython uses it.** This is the compiler/marshaller half of freezing
a module into the binary. gpython already has the frozen-module registry
(`python.RegisterFrozenModule`, `python.FrozenModules`, `python.GetModuleImpl`) and
embeds the 3.15 `importlib` sources as source (`internal/importlib`), but
the target is to freeze selected `Lib/` modules into Go tables built at
build time with no Python interpreter and no CPython checkout. The Go
port compiles the module with gpython's own parser/compiler, marshals the
code object with gpython's own marshal package (not CPython's 3.15
marshal format), and writes a Go source file that registers the module
via `python.RegisterFrozenModule(name, data, isPackage)`. The `name` /
`inpath` / `outpath` positional contract and the 2/1/0 exit codes of the
C version are kept; the output is Go source rather than C. This tool is
what future manifest freezing (`Tools/build/freeze_modules.py`, recorded
as conceptual) will call per module.

**Go port shape (`cmd/freezemodule/`).**

| File | Contents |
|---|---|
| `cmd/freezemodule/main.go` | CLI: `freezemodule <name> <inpath> <outpath>` plus any flags the phase adds (package name, `-check`); usage exits 2, read/compile/marshal/write errors exit 1, success 0. |
| `cmd/freezemodule/freeze.go` | Read source, compile through `internal/parser` and `internal/compile`, marshal with `internal/stdlib/marshal`, format the Go byte slice and module registration entry. |
| `cmd/freezemodule/freeze_test.go` | Unit tests: deterministic output, dot-to-underscore symbol naming, compile error handling, marshal round trip. |
| `cmd/freezemodule/main_test.go` | CLI tests: argument count exit 2, missing input exit 1, success exit 0, generated file compiles with the repo build. |
| `cmd/freezemodule/testdata/` | Small Python modules for the round-trip test. |

The generated Go data is loaded in a Go test through
`python.RegisterFrozenModule` and executed to prove the frozen path works.

#### 5.2 `cmd/generate-token/` - Tools/build/generate_token.py

**Source.** `Tools/build/generate_token.py` (320 lines, 8,618 bytes),
Python, standard library only (`re`).

**What it does.** Reads the single token source `Grammar/Tokens` and
generates the token artefacts that must agree on numeric token ids:
`Lib/token.py` (Python `tokenize` constants and `EXACT_TOKEN_TYPES`),
`Include/internal/pycore_token.h` (C `#define`s), `Parser/token.c`
(`_PyParser_TokenNames` and the one/two/three-character operator
switches), and `Doc/library/token-list.inc` (the docs table, with a
check that `Doc/library/token.rst` documents every token).

**Grammar/Tokens parsing.** `load_tokens(path)` strips `#` comments and
blank lines, splits each line into a name and an optional quoted spelling,
assigns values `0, 1, 2, ...` in file order, records `ERRORTOKEN`'s index
and `eval`s the spelling for the exact-token map. At v3.15.2 the carried
`Grammar/Tokens` has 78 lines, **69 tokens**, `ERRORTOKEN` at index
**67**, and **48 token spellings**; `N_TOKENS` is 69 and `NT_OFFSET` is
256.

**CLI and outputs.** There is no `argparse`; the entry is
`main(op, infile='Grammar/Tokens', *args)` with `op` one of `h`, `c`,
`py`, `rst` (the operation name selects `make_h`, `make_c`, `make_py`,
`make_rst`). Example:
`python3 Tools/build/generate_token.py py Grammar/Tokens Lib/token.py`.
Each `make_*` calls a local `update_file` that writes only when the
content changed and prints `<outfile> regenerated from <infile>` when it
does. Exit status is 0 on success; `make_rst` calls `exit(...)` with a
message when the documentation token set and the `Grammar/Tokens` token
set differ, which is a nonzero exit. `make_h` writes token ids up to
`ERRORTOKEN`, `N_TOKENS`, `NT_OFFSET`, the `ISTERMINAL`,
`ISNONTERMINAL`, `ISEOF`, `ISWHITESPACE` and `ISSTRINGLIT` macros and the
four parser/token helper declarations. `make_c` emits
`_PyParser_TokenNames[]` plus `_PyToken_OneChar`, `_PyToken_TwoChars` and
`_PyToken_ThreeChars` switches (with `<>` mapped to the token for `!=`).
`make_py` emits token constants, the `# These aren't used by the C
tokenizer...` comment at `ERRORTOKEN`, `N_TOKENS`, `NT_OFFSET`,
`tok_name`, `EXACT_TOKEN_TYPES` and `ISTERMINAL`/`ISNONTERMINAL`/`ISEOF`.
`make_rst` emits the token/value table and verifies `Doc/library/token.rst`.

**How gpython uses it.** The `/Lib/token.py` in this repository is a
carried file whose first lines say `Auto-generated by
Tools/build/generate_token.py`; the pinned `Grammar/Tokens` has sha256
`df3d2cdd8228a17594316b6feda01e3ea5c3fc2c679778cd7864398540bb3423`
(recorded in `10-go-pegen-plan.md`). gpython's scanner has its own
`Token` enum in `internal/parser/tokens.go` and the pegen grammar front
end already parses `Grammar/Tokens` (`ParseTokens` in
`internal/pegen/analysis.go`) for its own purposes. What is missing is the
single-source consistency check and a generated Go table of CPython token
ids/names/spellings for tests and tooling. The Go port keeps this file's
`update_file` and output templates, regenerates or verifies `Lib/token.py`
byte-for-byte, and emits the Go table (proposed file
`internal/parser/token_table_gen.go`; the phase fixes the name and the
package). This gives `make generate-token` and a `-check` mode that fails
when `Grammar/Tokens` and `Lib/token.py` disagree. No Python is needed for
the Go port; the tokenizer and registry stay Go.

**Go port shape (`cmd/generate-token/`).**

| File | Contents |
|---|---|
| `cmd/generate-token/main.go` | CLI: operation (`py`, `go`, `check`), `-tokens` (default `Grammar/Tokens`), `-out` (default depends on operation), `-check`; exit 0 current/success, 1 diff or parse error. |
| `cmd/generate-token/tokens.go` | `loadTokens`: comment stripping, name/spelling parse, value assignment, `ERRORTOKEN` and spelling map. |
| `cmd/generate-token/emit.go` | `make_py` template and the Go token table emitter; write-only-if-changed helper. |
| `cmd/generate-token/tokens_test.go` | Table tests over the real carried `Grammar/Tokens` (69 tokens, `ERRORTOKEN` 67, 48 spellings) and small synthetic files. |
| `cmd/generate-token/main_test.go` | CLI tests: regenerate into a temp file, `-check` current and stale cases, exit codes. |

#### 5.3 `cmd/generate-sre-constants/` - Tools/build/generate_sre_constants.py

**Source.** `Tools/build/generate_sre_constants.py` (80 lines, 2,225
bytes), Python, standard library only.

**What it does.** Generates the C view of the SRE constants from the
single Python definition `Lib/re/_constants.py`, so the C `_sre` module
and the Python `re` package use the same opcode numbers and flags.

**Algorithm.** `main(infile='Lib/re/_constants.py', outfile_constants='Modules/_sre/sre_constants.h', outfile_targets='Modules/_sre/sre_targets.h')`
reads `infile` and `exec`s it in a fresh namespace. It reads `MAGIC`,
`OPCODES`, `ATCODES`, `CHCODES` and every name starting `SRE_FLAG_` or
`SRE_INFO_`. It writes `sre_constants.h` with the generated-by comment,
`#define SRE_MAGIC <MAGIC>`, then sorted `SRE_OP_<name>` defines for
`OPCODES`, `SRE_<name>` defines for `ATCODES` and `CHCODES`, and
value-sorted `SRE_FLAG_*` and `SRE_INFO_*` defines. It writes
`sre_targets.h` with a `static void *sre_targets[N]` array of
`&&TARGET_SRE_OP_<name>` entries in sorted opcode order; it asserts that
the sorted opcode values are contiguous starting at 0. Both writes use a
local `update_file` that only replaces a changed file.

**CLI, inputs, outputs, exit codes.** No option parser; the script calls
`main(*sys.argv[1:])`, so the three positional arguments are `infile`,
`outfile_constants`, `outfile_targets` (all optional because of defaults).
Input is Python source; outputs are C headers. Exit status is 0 on
success; exceptions (syntax error, exec error, assertion failure, I/O
error) are nonzero. There are no output messages except the generated
file comments.

**How gpython uses it.** Phase 54 (`_sre` and `re`) will implement `_sre`
in Go while the pure-Python `re` package is carried in `Lib/re/`. The Go
engine's opcodes (including `MAXREPEAT`, `REPEAT_ONE`, `MIN_REPEAT_ONE`,
character/flags constants) must match the carried `Lib/re/_constants.py`
that the Python compiler uses. The Go port reads the carried
`Lib/re/_constants.py` without an external Python: either by running it
through gpython's own parser/compiler/VM or by parsing the literal
assignments in Go (the file is a set of simple literals/dicts). It emits
Go constants and, if the engine uses a target-order table, that table.
`-check` verifies the generated Go file is current; the default `-out`
is the `_sre` Go package chosen by phase 54 (the phase fixes the path;
the generator takes `-o`). This is a data generator, not a C header
generator.

**Go port shape (`cmd/generate-sre-constants/`).**

| File | Contents |
|---|---|
| `cmd/generate-sre-constants/main.go` | CLI: `-in` (default `Lib/re/_constants.py`), `-out` (Go constants file), `-targets` if separate, `-check`; exit 0 success/current, 1 error/diff. |
| `cmd/generate-sre-constants/constants.go` | Load `MAGIC`, `OPCODES`, `ATCODES`, `CHCODES`, `SRE_FLAG_*`, `SRE_INFO_*`; validate contiguous opcode ids and deterministic ordering. |
| `cmd/generate-sre-constants/emit.go` | Write Go constants and target-order data with a generated-file header; write-only-if-changed. |
| `cmd/generate-sre-constants/constants_test.go` | Test loading the carried `_constants.py`, ordering, contiguous-id check and formatted output. |
| `cmd/generate-sre-constants/main_test.go` | CLI tests: `-check` current/stale, missing input, bad literal. |

#### 5.4 `cmd/generate-re-casefix/` - Tools/build/generate_re_casefix.py

**Source.** `Tools/build/generate_re_casefix.py` (96 lines, 2,717 bytes),
Python, dependencies `collections`, `sys`, `unicodedata`.

**What it does.** Generates `Lib/re/_casefix.py`, the `_EXTRA_CASES` map
used by `re`'s case-insensitive matching: for a lowercased character code
it lists the other lowercased character codes that have the same
uppercase. CPython needs it because Unicode has one-to-many case folding
(e.g. characters whose lowercased forms differ but whose uppercased form
is the same).

**Algorithm.** `main(outfile='Lib/re/_casefix.py')` (positional outfile
from `sys.argv[1:]`) iterates `chr(i)` for `i` in `range(sys.maxunicode + 1)`
(0x110000 at 3.15.2, Unicode 17.0.0), groups characters by `c.upper()`
storing their concatenation, keeps groups of length > 1, and for each
group builds the sorted set of `ord(c.lower())` values whose length is
> 1. If any such set contains a code point above 0xFFFF, it prints the
message `Case-insensitive matching may not work correctly for character:`
with the offending character, code point, name and `alpha()` representation
to stderr and exits **1**. Otherwise it builds
`mapping[i] = tuple(j for j in t if i != j)` and writes `_EXTRA_CASES`
sorted by key, with comments giving the Unicode name of the key and each
value and a Python literal using `hexint` (`%#06x`) and `alpha()`. The
header is `# Auto-generated by` followed by the path
`Tools/build/generate_re_casefix.py` and a full stop. The local
`update_file` rewrites only when the content changed. Normal exit is 0.

**CLI, inputs, outputs, exit codes.** No flags; optional output path
argument (default `Lib/re/_casefix.py`). Inputs: the interpreter's
Unicode database (`unicodedata`, built from Unicode 17.0.0 by
`makeunicodedata.py`). Output: a Python module with `_EXTRA_CASES`. Exit
1 on the >0xFFFF limitation; 0 otherwise.

**How gpython uses it.** Phase 54 carries `Lib/re/` including
`Lib/re/_casefix.py`; the Go `_sre` accelerator needs the same equivalence
table. The Go port must use the same Unicode version as 3.15.2 (17.0.0,
the version `Tools/unicode/makeunicodedata.py` pins), not whatever Go
1.27's `unicode` package happens to contain, unless the versions are
proved equal. It therefore takes its character data from the Go UCD
loader shared with `cmd/makeunicodedata/` (or from a generated Go UCD
table), computes the same grouping, and writes or checks
`Lib/re/_casefix.py`; it can also emit the Go table for `_sre`. In
`-check` mode it fails (exit 1) when the carried `Lib/re/_casefix.py`
differs; the >0xFFFF error also exits 1.

**Go port shape (`cmd/generate-re-casefix/`).**

| File | Contents |
|---|---|
| `cmd/generate-re-casefix/main.go` | CLI: `-out` (default `Lib/re/_casefix.py`), `-data` UCD directory or generated table input, `-check`, `-go-out` for the `_sre` table; exit 0 current/success, 1 diff/unsupported case/read error. |
| `cmd/generate-re-casefix/casefix.go` | Uppercase grouping over 0x110000 code points, equivalent-lower sets, >0xFFFF rejection, sorted mapping. |
| `cmd/generate-re-casefix/format.go` | Unicode names/`alpha`/`%#06x` comment formatting and the Python template; write-only-if-changed. |
| `cmd/generate-re-casefix/casefix_test.go` | Synthetic cases (including a fake >0xFFFF case) and a test against the carried `Lib/re/_casefix.py`. |
| `cmd/generate-re-casefix/main_test.go` | CLI tests: `-check` current and stale, output path, exit codes. |

#### 5.5 `cmd/generate-stdlib-module-names/` - Tools/build/generate_stdlib_module_names.py

**Source.** `Tools/build/generate_stdlib_module_names.py` (157 lines,
4,284 bytes), Python, dependencies `_imp`, `os.path`, `sys`, `sysconfig`,
`check_extension_modules.ModuleChecker`.

**What it does.** Produces the sorted list of standard-library module
names used to initialise CPython's `sys.stdlib_module_names` (the C array
`_Py_stdlib_module_names` written to stdout). It must match what the
interpreter actually ships.

**Algorithm.** `main()` first requires `sysconfig.is_python_build()`; if
not, it prints `ERROR: <exe> is not a Python build` to stderr and exits
**1**. `list_modules()` unions: `sys.builtin_module_names` (builtins);
`ModuleChecker().list_module_names(all=True)` (built-in and extension
modules from `Modules/Setup*`, including Windows/macOS extensions; the
checker is in `Tools/build/check_extension_modules.py`); top-level
`Lib/*.py` names; `Lib/` directories that contain at least one `.py`
file (packages); and frozen module names from
`_imp._frozen_module_names()` (skipping names starting with `__`; a
frozen submodule is allowed only when its parent is known, otherwise an
exception is raised). It then removes every name whose top-level package
is in `IGNORE` (`__init__`, `__pycache__`, `site-packages`, `__hello__`,
`__phello__`, `__hello_alias__`, `__phello_alias__`, `__hello_only__`,
`_ctypes_test`, `_testbuffer`, `_testcapi`, `_testclinic`,
`_testclinic_limited`, `_testconsole`, `_testimportmultiple`,
`_testinternalcapi`, `_testlimitedcapi`, `_testmultiphase`,
`_testsinglephase`, `_xxtestfuzz`, `idlelib.idle_test`, `test`,
`xxlimited`, `xxlimited_35`, `xxlimited_3_13`, `xxsubtype`). Sanity
checks raise on any name containing `.` and on any name containing
`test`/`xx` except `doctest` and `unittest`. `write_modules` prints a comment
`// Auto-generated by Tools/build/generate_stdlib_module_names.py` (ending
in a full stop), `// List used to create sys.stdlib_module_names.`, and
`static const char* _Py_stdlib_module_names[] = { "name", ... };` sorted.

**CLI, inputs, outputs, exit codes.** No flags or arguments; output goes
to stdout. Exit 0 on success, 1 when not a Python build (and nonzero for
an exception such as unexpected frozen submodules or test names).
Inputs come from the running CPython build (`Modules/Setup*`,
`Lib/`, `_imp`), not from files named on the command line.

**How gpython uses it.** gpython lacks `sys.stdlib_module_names` today:
`internal/importbootstrap/import.go` comments at lines 46 and 836 say the import-shadowing
variant and a code path that need it are not implemented, and
`specs/01-module-system/03-import-bytecodes.md` records that stdlib
shadowing detection uses it; `specs/04-cpython-testing/modules/test_sys.md`
has `SysModuleTest.test_module_names` expecting a `frozenset` of strings.
The Go port replaces `ModuleChecker` with the Go source of truth: the
carried `Lib/` tree's top-level `.py` files and `.py`-bearing packages,
plus the Go-provided module names (`internal/stdlib/` packages,
`internal/importlib` modules and `python` builtins), with the same `IGNORE`
and test-module rules. It emits a Go table (proposed
`internal/stdlib/sys/stdlib_module_names_gen.go`) used by the `sys`
module. A `-check` mode fails when the table is stale. The Go port needs
no built CPython and no Python at all; the `sysconfig.is_python_build`
gate becomes a Go check that the inputs (`Lib/`, module table) exist.

**Go port shape (`cmd/generate-stdlib-module-names/`).**

| File | Contents |
|---|---|
| `cmd/generate-stdlib-module-names/main.go` | CLI: `-lib` (default `Lib`), `-out` (Go table file), `-check`; exit 0 success/current, 1 error/diff. |
| `cmd/generate-stdlib-module-names/scan.go` | Walk `Lib/` for top-level `.py` names and `.py`-bearing package directories; collect Go-provided module names from the repository tables. |
| `cmd/generate-stdlib-module-names/names.go` | Apply `IGNORE`, `ALLOW_TEST_MODULES`, the dot/test/xx sanity checks, sort and format the Go/Python-facing table. |
| `cmd/generate-stdlib-module-names/names_test.go` | Table tests for ignore rules, package detection, frozen/Go module inclusion and rejection cases. |
| `cmd/generate-stdlib-module-names/main_test.go` | CLI tests against a temp `Lib/` layout, `-check` current/stale and exit codes. |

#### 5.6 `cmd/parse-html5-entities/` - Tools/build/parse_html5_entities.py

**Source.** `Tools/build/parse_html5_entities.py` (115 lines, 4,401
bytes), Python, dependencies `json`, `os`, `sys`, `html.entities.html5`,
`urllib.request.urlopen`.

**What it does.** Reconciles the HTML5 named character reference table in
`Lib/html/entities.py` with the WHATWG `https://html.spec.whatwg.org/entities.json`
file (the docstring notes the list is static and will not be expanded).

**Algorithm.** `get_json(url)` downloads and JSON-decodes the file.
`create_dict(entities)` converts each `{"&name": {"characters": ...}}`
entry into `{"name": characters}` by stripping the leading `&`.
`compare_dicts(old, new)` prints counts and sorted entries for added,
removed and modified names. `write_items(entities, file)` sorts keys
case-sensitively first and then stably by `str.lower` (so uppercase
precedes lowercase for equal lowercase keys), and prints the
`# HTML5 named character references` section with a generated-by comment
and `html5 = { name!r: characters!a, ... }`.

**CLI, inputs, outputs, exit codes.** Raw `sys.argv` switches, no
`argparse`: with no switch it downloads the current JSON and compares it
with `html.entities.html5`, printing `The current dictionary is updated.`
or the added/removed/modified diff and a hint to run with `--patch` or
`--create`; `--create` prints the new dictionary to stdout; `--patch`
rewrites `Lib/html/entities.py` between the `# HTML5 named character
references` marker and the closing `}` (preserving the rest of the file),
using a `.temp` file and `os.replace`. Network failure raises and exits
nonzero; normal comparison with differences still exits 0 with the diff
on stdout. No other flags.

**How gpython uses it.** Phase 70 owns `html`; the carried
`Lib/html/entities.py` is a generated table. The tool is useful to check
that the carried table matches the pinned WHATWG snapshot and to
regenerate or patch it when the specification snapshot changes. Because
the repository's build and tests must not use the network, the Go port
takes a local `entities.json` path (or a vendored snapshot with a pinned
sha256) and makes `-check` the default mode: exit 0 when
`Lib/html/entities.py` matches, 1 when it differs or the input is
missing; `-create` prints the table and `-patch` rewrites the carried file
only on explicit request. The Go port implements the same case-insensitive
stable ordering and the same Python ASCII escaping, and can be tested
with a small fixture and against the carried `Lib/html/entities.py`.

**Go port shape (`cmd/parse-html5-entities/`).**

| File | Contents |
|---|---|
| `cmd/parse-html5-entities/main.go` | CLI: `-json` (local entities.json; no network by default), `-file` (default `Lib/html/entities.py`), `-check`, `-create`, `-patch`; exit 0 current/success, 1 diff/error. |
| `cmd/parse-html5-entities/entities.go` | Parse the JSON object, strip `&`, load the `html5` dict from the Python file if needed, diff added/removed/changed. |
| `cmd/parse-html5-entities/format.go` | Stable sort and Python literal/table formatter; patch the marker block with a temp file. |
| `cmd/parse-html5-entities/entities_test.go` | Fixture JSON tests, ordering and escaping tests, and a check against the carried `Lib/html/entities.py`. |
| `cmd/parse-html5-entities/main_test.go` | CLI tests: `-check` current/stale, `-create`, `-patch` on a temp file, exit codes. |

#### 5.7 `cmd/makeunicodedata/` - Tools/unicode/makeunicodedata.py and dawg.py

**Sources.** `Tools/unicode/makeunicodedata.py` (1,379 lines, 52,437
bytes) and its helper `Tools/unicode/dawg.py` (533 lines, 20,016 bytes),
both Python. `makeunicodedata.py` has no command-line flags: running it
executes `maketables(1)`; `sys.argv[0]` is used only in generated header
comments.

**What it does.** Rebuilds CPython's Unicode database headers from the
Unicode Character Database at version **17.0.0** (constant
`UNIDATA_VERSION = "17.0.0"`), plus the 3.2.0 compatibility delta
(`old_versions = ["3.2.0"]`), and regenerates `Lib/stringprep.py` by
running `mkstringprep.py`. The generated outputs are
`Modules/unicodename_db.h`, `Modules/unicodedata_db.h` and
`Objects/unicodetype_db.h` (plus `Lib/stringprep.py`).

**Inputs and download behaviour.** `maketables` constructs `UnicodeData`
for 17.0.0, then for 3.2.0 runs `merge_old_version` to record the changes
for `ucd_3_2_0`. `open_data(template, version)` checks a local
`data/` directory beside the script (created on download; it is not in the
archive); if a file is missing it creates the directory and downloads from `https://www.unicode.org/Public/<version>/ucd/<file>` (with
a special `https://www.unicode.org/Public/3.2-Update/` URL for 3.2.0).
The files are `UnicodeData.txt`, `CompositionExclusions.txt`,
`EastAsianWidth.txt`, `Unihan.zip` (binary), `extracted/DerivedBidiClass.txt`,
`DerivedCoreProperties.txt`, `DerivedNormalizationProps.txt`,
`LineBreak.txt`, `NameAliases.txt`, `NamedSequences.txt`,
`SpecialCasing.txt`, `CaseFolding.txt`,
`auxiliary/GraphemeBreakProperty.txt`, `emoji/emoji-data.txt` and
`Blocks.txt`. The 3.2.0 run also reads the 3.2-Update files. `UcdFile`
parses records by stripping `#` comments, splitting on `;`, and expanding
ranges `XXXX..YYYY`.

**Algorithm.** `UnicodeData` builds a 0x110000-entry table of `UcdRecord`
(15 `UnicodeData.txt` fields plus East Asian width, binary properties,
quick-check bitmask and Indic_Conjunct_Break), expands UnicodeData's
`<..., First>`/`<..., Last>` ranges, derives name ranges and prefixes,
loads names/case mappings/special casing/aliases/named sequences, loads
EastAsianWidth, DerivedCoreProperties, DerivedBidiClass, LineBreak,
DerivedNormalizationProps, GraphemeBreakProperty, emoji data and blocks.
`makeunicodata` builds a deduplicated property item table
(category, combining class, bidi class, mirrored, East Asian width,
normalization quick check, grapheme break, Indic_Conjunct_Break,
Extended_Pictographic) with an index per code point, a decomposition
data table with prefix table and canonical composition pairs, and uses
`splitbins` (a two-level table splitter choosing the shift that minimizes
`t1*size(t1)+t2*size(t2)`) for compact indexes. `makeunicodetype` emits
the character type/flags table (`ALPHA`, `DECIMAL`, `DIGIT`, `LOWER`,
`LINEBREAK`, `SPACE`, `TITLE`, `UPPER`, `XID_START`, `XID_CONTINUE`,
`PRINTABLE`, `NUMERIC`, `CASE_IGNORABLE`, `CASED`, `EXTENDED_CASE` masks),
numeric values, space/linebreak/extra-casing tables and case mappings.
`makeunicodename` builds the name dictionary using
`dawg.build_compression_dawg(data)` from `dawg.py`, the packed DAWG byte
array and position/code-point inverse tables (`splitbins`), name
aliases, named sequences, derived name ranges and prefixes. `dawg.py`
implements a minimal acyclic automaton over sorted 7-bit ASCII names:
insert requires sorted input, minimizes suffixes, linearizes edges and
packs nodes/edges with LEB128 varints; it verifies every lookup and
inverse lookup against the input before returning. `Array` writes C
arrays using the smallest unsigned type (8/16/32-bit) and wraps lines at
78 columns. Finally `makestringprep()` truncates `Lib/stringprep.py` and
runs `python Tools/unicode/mkstringprep.py` as a subprocess. Exit status
is 0 after all files are written; any exception (missing data, a
decomposition longer than 19 code points, a download error, a code point
outside the supported range, a DAWG mismatch assertion) is nonzero.

**How gpython uses it.** Phase 59 explicitly calls for `unicodedata`
"with the Unicode database tables as generated Go". `_sre` and the
`str` case methods also depend on Unicode 17.0.0 case/character data.
Go 1.27's `unicode` package may be a different Unicode version and is not
a substitute for the pinned CPython data. The Go port therefore becomes
the generator of Go tables (proposed under the package phase 59/54
choose, e.g. `internal/stdlib/unicodedata/`) instead of C headers. It
keeps the same inputs and Unicode 17.0.0 pin, and ports `dawg.py` with
the packed-lookup round-trip test. It does not run `mkstringprep.py` or
rewrite `Lib/stringprep.py`: that carried file is already generated and
regenerating it belongs to the carried Lib, not to this generator
(recorded deviation). The port should accept a local data directory
(`-data DIR`) so the build never needs the network; downloading
(`-download`) is an explicit manual action, and the phase decides whether
the UCD files are vendored or fetched once into scratch. `-check` compares
the generated Go files with the committed ones.

**Go port shape (`cmd/makeunicodedata/`).**

| File | Contents |
|---|---|
| `cmd/makeunicodedata/main.go` | CLI: `-data DIR` (UCD files), `-out DIR` (Go output directory/package), `-download` (explicit fetch), `-check`, `-trace`; exit 0 success/current, 1 error/diff. |
| `cmd/makeunicodedata/ucd.go` | UCD file reader, range expansion, 0x110000 `Record` table, 3.2.0 merge/change records. |
| `cmd/makeunicodedata/properties.go` | Property item table, decomposition/composition, quick-check, casing, numeric, flags and `splitbins`. |
| `cmd/makeunicodedata/dawg.go` | Port of `dawg.py`: `DawgNode`/`Dawg` insert, minimize, topological pack, LEB128 encode/decode, lookup and inverse lookup. |
| `cmd/makeunicodedata/names.go` | Name dictionary, aliases, named sequences, derived name ranges/prefixes. |
| `cmd/makeunicodedata/emit.go` | Deterministic Go table emitter with generated-file header and write-only-if-changed. |
| `cmd/makeunicodedata/*_test.go` | Small UCD fixture tests, DAWG round-trip tests, splitbins tests, and a test over the pinned data when present. |

#### 5.8 `cmd/importbench/` - Tools/importbench/importbench.py (carried Python)

**Sources.** `Tools/importbench/importbench.py` (243 lines, 9,129 bytes)
and `Tools/importbench/README` (6 lines, 322 bytes). Carry both
byte-identical in `cmd/importbench/`; no Go rewrite, because the point is
to measure gpython's own import implementation running CPython's
benchmark script.

**What it does.** Microbenchmarks import scenarios in a fresh interpreter
and reports imports/second. The README says it is for measuring the
impact of code changes, not an overall import performance benchmark (for
that CPython uses the `normal_startup` benchmark from
`github.com/python/performance`).

**Algorithm.** `bench(name, cleanup, seconds=1, repeat=3)` builds
`stmt = "__import__(<repr(name)>)"`, creates `timeit.Timer(stmt)`, and
for each repeat keeps calling `timer.timeit(1)` until the accumulated time
reaches `seconds` (usually one extra call is discarded), calling
`cleanup` in `finally` and yielding `count // seconds`. The 11
benchmarks are: `from_cache` (module pre-inserted in `sys.modules`),
`builtin_mod` (`errno`), `source_writing_bytecode` (small synthetic
module via `test.test_importlib.util.create_modules`), `source_wo_bytecode`,
`source_using_bytecode` (`py_compile`), `tabnanny_*` (three variants for
the carried `tabnanny` module) and `decimal_*` (three variants for
`decimal`). The main function prints a header (1 second, 3 repeats,
total budget), runs each benchmark with `[ result result result ] best is
N`, optionally compares against previous JSON (`-r`), and optionally
writes JSON (`-w`).

**CLI, inputs, outputs, exit codes.** `argparse` flags: `-b/--builtin`
(use the built-in `__import__` instead of `importlib.__import__`),
`-r/--read FILE` (previous JSON results), `-w/--write FILE` (new JSON),
`--benchmark NAME` (run one benchmark by its docstring name). Unknown
benchmark names print `Unknown benchmark: ...` to stderr and call
`sys.exit(1)`. Normal completion exits 0. A run takes about
`len(benchmarks) * 1 * 3` seconds (33 seconds for all 11). Output is
text; `-w` writes a JSON object mapping the benchmark docstring to a list
of three integer results.

**Dependencies.** Imports `test.test_importlib.util` (uncache,
create_modules), `decimal`, `importlib`, `importlib.machinery` (`PathFinder`,
`SourceFileLoader`, `SOURCE_SUFFIXES`, `FileFinder`), `json`, `os`,
`py_compile`, `sys`, `tabnanny`, `timeit` and `types`. At v3.15.2 the
carried tree has `Lib/test/test_importlib/util.py`; the phase must check
which of `py_compile`, `tabnanny` and especially `decimal` (`_decimal` C
accelerator) are available when the benchmark runs under gpython. The
benchmark's own code creates and deletes modules and `.pyc` files in a
temporary directory, so it needs writable temp storage and a bytecode
cache path.

**How gpython uses it.** Workstream A and phase 16 cover the import
pipeline; this script is the carried benchmark harness for that work. It
gives comparable imports/second numbers for cache hits, built-ins, source
parsing with and without bytecode and for two real modules, and its JSON
`-w`/`-r` format allows before/after comparisons across phases. The
benchmark is run manually with `bin/gpython` (not from Go tests that would
depend on the full stdlib), and any benchmark whose prerequisites are not
yet available is recorded as a blocker with the phase that owns it, not
silently removed. `Tools/importbench/README` must be carried with it so
the provenance and the non-goal statement are not lost.

**Port shape (`cmd/importbench/`).**

| File | Contents |
|---|---|
| `cmd/importbench/importbench.py` | Byte-identical copy of `Tools/importbench/importbench.py` (sha256 in Sources). |
| `cmd/importbench/README.md` | Provenance (v3.15.2, source path, sha256), how to run with `bin/gpython`, prerequisite modules and known blockers. |

No Go source is required. The phase may add a small Go test that the
carried file's sha256 is unchanged.

#### 5.9 `cmd/var-access-benchmark/` - Tools/scripts/var_access_benchmark.py (carried Python)

**Source.** `Tools/scripts/var_access_benchmark.py` (297 lines, 11,912
bytes), Python. The module docstring is
`'Show relative speeds of local, nonlocal, global, and built-in access.'`
and the comment says the code is kept runnable on older Python 3 (no
f-strings) for cross-version comparisons.

**What it does.** Measures the per-access cost of variable and attribute
reads/writes, container reads/writes and stack/queue operations in the
interpreter, using only the standard library (`collections.deque`,
`collections.namedtuple`, `timeit.Timer`).

**Algorithm.** Global constants `trials = [None] * 500` and
`steps_per_trial = 25`; each benchmark function loops over the 500 trial
entries and performs 25 accesses per trial in the same function, so the
timing is dominated by the access path, not the loop. The read set is
`read_local`, `read_nonlocal` (closure), `read_global`, `read_builtin`
(`oct`), `read_classvar_from_class`, `read_classvar_from_instance`,
`read_instancevar`, `read_instancevar_slots` (`__slots__`),
`read_namedtuple`, `read_boundmethod`; the write set adds the matching
`write_*` functions; the data-structure set is `read_list`, `read_deque`,
`read_dict`, `read_strdict`, `write_list`, `write_deque`, `write_dict`,
`write_strdict`; the stack/queue set is `list_append_pop`,
`deque_append_pop`, `deque_append_popleft`; and `loop_overhead` is the
empty loop. Under `if __name__ == '__main__'`, it imports
`timeit.Timer`, iterates the section labels and functions, runs
`min(Timer(f).repeat(7, 1000))`, multiplies by
`1_000_000 / (len(trials) * steps_per_trial)` and prints
`{:6.1f} ns\t<function name>`. That is 7 repetitions of 1,000 calls of
each function, minimum selected, normalised to nanoseconds per access.

**CLI, inputs, outputs, exit codes.** No arguments, flags, files or
network. It prints section headings and one `ns` line per function; exit
0 on success, nonzero if a Python construct is unsupported in the
interpreter. Dependencies: `collections` (`deque`, `namedtuple`) and
`timeit`; it exercises classes, `__slots__`, closures and `nonlocal`.
Constructs such as `__slots__` and `namedtuple` must work under gpython
for the benchmark to run; any missing piece is a recorded blocker, not a
reason to alter the carried script.

**How gpython uses it.** It is the carried benchmark for the VM's
variable lookup, attribute access, descriptor/slot handling, container
operations and call overhead. Running the same script under CPython 3.15.2
and `bin/gpython` on the same host gives a direct per-operation
comparison, and repeated runs track performance across VM phases and the
parser/bytecode switch. It complements the Go benchmarks under
`internal/vm/benchmarks/` with a pure-Python, CPython-comparable suite.
It is not part of the build or the default test path; the phase records
how it is run and stores no golden output (timings are host-dependent;
the script must print the same set of labels).

**Port shape (`cmd/var-access-benchmark/`).**

| File | Contents |
|---|---|
| `cmd/var-access-benchmark/var_access_benchmark.py` | Byte-identical copy of `Tools/scripts/var_access_benchmark.py` (sha256 in Sources). |
| `cmd/var-access-benchmark/README.md` | Provenance (v3.15.2, source path, sha256), the commands to run it under CPython 3.15.2 and `bin/gpython`, and the prerequisite language features. |

No Go source is required. The phase may add a test that the carried
sha256 is unchanged and that the script parses/compiles under gpython.

### Part 6 - Recorded not applicable (top-level entries)

Every top-level entry not carried or conceptual, with the one-line reason.
File-level reasons inside a multi-file directory are in the Part 3
sub-tables.

| Entry | Reason |
|---|---|
| `Tools/README` | Prose index of the directory; not a runnable tool. |
| `Tools/buildbot` | Windows buildbot batch scripts for the CPython C build. |
| `Tools/c-analyzer` | Analyzes CPython C globals and C API declarations; gpython has no C source tree. |
| `Tools/cases_generator` | Generates CPython's C interpreter switch and opcode metadata from `Python/bytecodes.c`; gpython's VM has its own Go opcodes. |
| `Tools/check-c-api-docs` | Checks documentation coverage of the CPython C API. |
| `Tools/clinic` | Argument Clinic generates C argument-parsing boilerplate; gpython has no C extension API. |
| `Tools/freeze` | Legacy C freeze links a standalone C executable with libpython; gpython ships a Go binary. The gpython-native equivalent is `cmd/freeze` (phase 96). |
| `Tools/ftscalingbench` | Benchmarks CPython's free-threaded runtime; gpython has no free-threaded interpreter mode. |
| `Tools/gdb` | gdb pretty-printers for libpython C objects. |
| `Tools/i18n` | Gettext `.pot`/`.mo`/locale-alias development tools; nothing in gpython builds or ships catalogs. Multilingual program support needs `Lib/gettext.py` and `Lib/locale.py` (carried) and the Go `_locale` accelerator (phase 62), not these tools (checked 2026-12-30, Part 5). |
| `Tools/inspection` | Benchmark for CPython's `_remote_debugging` C API. |
| `Tools/jit` | LLVM 21 build tooling for CPython's experimental JIT; gpython has no JIT. |
| `Tools/lockbench` | Benchmarks CPython's internal `PyMutex` through `_testinternalcapi`. |
| `Tools/msi` | Windows MSI/EXE installer build tooling (WiX). |
| `Tools/nuget` | Windows NuGet package definitions. |
| `Tools/patchcheck` | CPython patch-workflow checker and Python reindenters; gpython uses `gofmt` and its own checks. |
| `Tools/picklebench` | CPython `_pickle` chunked-reading memory-DoS benchmark. |
| `Tools/pixi-packages` | Pixi conda package recipes for CPython source builds. |
| `Tools/requirements-dev.txt` | CPython Python-level development dependency pins. |
| `Tools/requirements-hypothesis.txt` | CPython CI Hypothesis dependency pin. |
| `Tools/ssl` | OpenSSL error-header generation and multi-OpenSSL test build for CPython `_ssl`; gpython uses Go `crypto/tls`. |
| `Tools/tsan` | ThreadSanitizer suppression lists for the CPython C runtime. |
| `Tools/ubsan` | UBSan suppression list for the CPython C runtime. |
| `Tools/unittestgui` | Tkinter GUI test runner; gpython has no Tkinter and uses `gpytest`. |
| `Tools/wasm` | CPython Emscripten/WASI build configuration and deprecated platform wrappers; gpython's web target is Go wasm in `cmd/web/`. |
| `Programs/README` | Prose description of the directory. |
| `Programs/_bootstrap_python.c` | CPython bootstrap interpreter for running deepfreeze without a host Python; gpython's tools are Go. |
| `Programs/_testembed.c` | C embedding-API test executable driven by `Lib/test/test_embed.py`. |
| `Programs/freeze_test_frozenmain.py` | Generates the C fixture `test_frozenmain.h` for CPython's `Py_FrozenMain` test. |
| `Programs/test_frozenmain.h` | Generated C byte array for the CPython frozen-main test. |
| `Programs/test_frozenmain.py` | CPython embedding-test script using `_testinternalcapi`. |

### Part 7 - Proposed phase (recorded as phase 95)

One phase is proposed. **It is recorded in `IMPLEMENTATION_PLAN.md` as phase 95
(Part K).**

**Goal.** Port the 9 usable CPython tools into `cmd/<name>/` as listed in
Part 4, without changing `Lib/`: 7 Go commands (`cmd/freezemodule`,
`cmd/generate-token`, `cmd/generate-sre-constants`,
`cmd/generate-re-casefix`, `cmd/generate-stdlib-module-names`,
`cmd/parse-html5-entities`, `cmd/makeunicodedata`) and 2 carried Python
benchmarks (`cmd/importbench`, `cmd/var-access-benchmark`). Every Go port
implements the CPython contract recorded in Part 5, has unit tests, works
without an external Python interpreter or network in its normal/check
mode, and writes only when output changes. `Tools/peg_generator` stays
closed and is not re-proposed.

**Touches.** `cmd/freezemodule/`, `cmd/generate-token/`,
`cmd/generate-sre-constants/`, `cmd/generate-re-casefix/`,
`cmd/generate-stdlib-module-names/`, `cmd/parse-html5-entities/`,
`cmd/makeunicodedata/`, `cmd/importbench/`,
`cmd/var-access-benchmark/`; the generated Go files those tools own when
the phase chooses to commit them (paths fixed by the phase with the
owners of phases 54, 59 and 70); `Makefile` only if a `generate-*` or
check target is added (`make generate` must stay free of Python and of
network access); `specs/02-language-upgrade/13-cpython-tools.md` if a
measured fact changes; `IMPLEMENTATION_PLAN.md` only by the parent after
the phase lands. No changes to `Lib/`, `Tools/`, `Programs/` or
`internal/importlib/sources.go` are expected.

**Exit.** All 9 `cmd/<name>/` targets exist with the files named in
Part 5; the 7 Go commands build, are gofmt-clean and tested
(`*_test.go` beside each command); the 2 Python copies are byte-identical
to the sha256 in Sources and their READMEs record provenance and run
commands. `make check` (`fmt-check`, `vet`, `staticcheck`, `test`) is
green. Each generator has a passing `-check` run against the carried
tree: token regeneration reproduces `Lib/token.py` byte-for-byte;
stdlib module names cover `Lib/` plus the Go module table with no test
modules; SRE constants load `Lib/re/_constants.py` and preserve contiguous
opcode ids; casefix matches carried `Lib/re/_casefix.py`; HTML entities
match the chosen pinned JSON snapshot; makeunicodedata is deterministic on
an available UCD fixture (and on pinned UCD data when present) and its DAWG
round-trip passes. `cmd/freezemodule` round-trips a test module through
`python.RegisterFrozenModule` and executes it. The two Python benchmarks run
under `bin/gpython` to completion; if a prerequisite is missing, the
phase entry records the exact failing benchmark and the phase that owns
the prerequisite instead of editing the script. No CPython tool that
needs a built CPython binary is invoked. No source file under `Lib/`
differs from the archive.

**Benchmark/Verification.**

```sh
go test -tags=ci ./cmd/freezemodule/ ./cmd/generate-token/ \
  ./cmd/generate-sre-constants/ ./cmd/generate-re-casefix/ \
  ./cmd/generate-stdlib-module-names/ ./cmd/parse-html5-entities/ \
  ./cmd/makeunicodedata/
go run ./cmd/generate-token -check -tokens Grammar/Tokens
go run ./cmd/generate-stdlib-module-names -check -lib Lib
go run ./cmd/generate-sre-constants -check -in Lib/re/_constants.py
go run ./cmd/generate-re-casefix -check
go run ./cmd/parse-html5-entities -check -json <pinned-snapshot>
bin/gpython cmd/var-access-benchmark/var_access_benchmark.py
bin/gpython cmd/importbench/importbench.py -w /tmp/importbench.json
```

Verify the carried Python sha256 values in Sources; re-run each generator
twice and show byte-identical output; show the `-check` exit codes (0
current, 1 stale); record the benchmark output labels/counts and the
host-relative timings for both CPython 3.15.2 and `bin/gpython`; record
the generated Go table sizes and the number of entries (tokens 69,
ERRORTOKEN 67, spellings 48; Unicode version 17.0.0; stdlib module count;
SRE opcode count; casefix entries). Re-run the Verification section below.

**Decision points the phase must settle.** (1) Freezing policy: source
embedding as today (`internal/importlib/gen_importlib.go`) versus
marshalled-bytecode frozen tables via `cmd/freezemodule`; which modules
are frozen; whether a manifest like `Tools/build/freeze_modules.py` is
introduced in Go or `cmd/freezemodule` stays one module at a time.
(2) Unicode data handling: where the pinned Unicode 17.0.0 files live
(vendored, downloaded into scratch, or a recorded cache), the licence and
size implications, and the Go package that owns the generated tables
(phase 59 `unicodedata` and phase 54 `_sre`). (3) Output paths and
ownership of generated Go data for tokens (`internal/parser`), SRE
constants/casefix, stdlib module names (`internal/stdlib/sys`) and
Unicode tables, so no table is duplicated between packages. (4) Whether
`make generate-check` and CI gain the new `-check` modes; how generator
errors and stale files are reported. (5) The HTML entity snapshot: vendor
`entities.json` with a sha256 or require a local path; confirm no network
in check/test. (6) Whether the two carried Python benchmarks are run in
CI or only manually, and how blockers are tracked. (7) CLI naming and flag
conventions for the Go commands (including preserving
`freezemodule NAME IN OUT` with exit 2 usage/1 error/0 success).

### Implementation results (phase 95, 2026-12-30)

Implemented in the working tree (uncommitted). All nine `cmd/<name>/`
targets exist; no file under `Lib/`, `Grammar/`, `Tools/`, `Programs/` or
`Modules/` changed.

**Targets and files.**

| `cmd/` target | Files | Result |
|---|---|---|
| `cmd/freezemodule/` | `main.go`, `freeze.go`, `freeze_test.go`, `main_test.go`, `testdata/simple.py` | Compiles with `internal/parser`/`internal/compile`, marshals with `internal/stdlib/marshal.WriteObject`, emits a `.go` frozen table with `python.RegisterFrozenModule`; keeps `NAME IN OUT`, exit 2 usage / 1 error / 0 success, plus `-pkg`, `-is-package`, `-check`. Round-trip test registers, imports and executes `frozenprobe` (VALUE 41, TEXT `'frozen'`, RESULT 42); generated file also builds with `go build`. |
| `cmd/generate-token/` | `main.go`, `tokens.go`, `emit.go`, `tokens_test.go`, `main_test.go` | Reproduces carried `Lib/token.py` byte-for-byte; emits `internal/parser/token_table_gen.go` (69 names, `ERRORTOKEN` 67, 48 spellings, `N_TOKENS` 69, `NT_OFFSET` 256). `-check` verifies both. |
| `cmd/generate-sre-constants/` | `main.go`, `constants.go`, `emit.go`, `constants_test.go` | Parses `Lib/re/_constants.py` literals without Python; emits `internal/stdlib/sre/constants_gen.go`: `MAGIC 20230612`, 43 contiguous opcodes 0..42, 12 positions, 18 categories, 8 flags, 3 info flags, opcode target order. `-check`. |
| `cmd/generate-re-casefix/` | `main.go`, `casefix.go`, `format.go`, `casefix_test.go`, `testdata/ucd/{UnicodeData,SpecialCasing}.txt` + `README.md` | Reproduces carried `Lib/re/_casefix.py` byte-for-byte (50 entries) from vendored Unicode 17.0.0 data; rejects >0xFFFF cases with CPython's message; emits `internal/stdlib/sre/casefix_gen.go`; `-check` both. |
| `cmd/generate-stdlib-module-names/` | `main.go`, `scan.go`, `emit.go`, `names_test.go` | Builds 195 sorted names from `Lib/` plus `python.Inittab()` and the carried `importlib` source module; applies CPython's `IGNORE`, `ALLOW_TEST_MODULES` and dot/test/xx sanity checks; emits `internal/stdlib/sys/stdlib_module_names_gen.go` (`StdlibModuleNames`, `StdlibModuleCount`). `-check`. |
| `cmd/parse-html5-entities/` | `main.go`, `entities.go`, `format.go`, `entities_test.go`, `testdata/entities.json` + `README.md` | Pinned WHATWG snapshot (145897 bytes, sha256 `d741d877…`, 2231 entities); verifies the carried `Lib/html/entities.py` section byte-for-byte, supports `-create`, `-patch` on explicit request, and `-check` default (exit 0 current, 1 stale). No network. |
| `cmd/makeunicodedata/` | `main.go`, `ucd.go`, `merge.go`, `properties.go`, `dawg.go`, `names.go`, `emit.go`, `download.go`, tests, synthetic fixture `testdata/ucd/` | Full Go port of `makeunicodedata.py` and `dawg.py`: UCD loader with 3.2.0 change records, property/decomposition/NFC splitbins tables, type/numeric/case tables and the packed name DAWG with forward/inverse lookup verification. Emits `internal/stdlib/unicodedata/{unicodedata,unicodetype,unicodename}_gen.go`; `-data DIR`, `-out DIR`, `-download` (explicit network), `-check`, `-trace`. |
| `cmd/importbench/` | `importbench.py`, `README` (byte-identical), `README.md`, `sha_test.go` | Carried CPython benchmark; sha256 verified (`0f8472aa…`, README `06b810ec…`). Blocked under `bin/gpython` at `Lib/test/support/__init__.py:1102` (`async def`, phase 26). |
| `cmd/var-access-benchmark/` | `var_access_benchmark.py` (byte-identical), `README.md`, `sha_test.go` | Carried CPython benchmark; sha256 verified (`ff0fd735…`). Blocked under `bin/gpython` at `Lib/collections/__init__.py:35` (`lazy from`, phase 32). |

**Measured tables.** Token table file 2364 bytes; SRE constants file 5160
bytes; casefix Go table 1612 bytes (50 entries); stdlib names file 3093 bytes
(195 names, CPython's 296 includes C extension modules gpython lacks); HTML5
entities 2231. The full Unicode 17.0.0 generation (from pinned UCD data
fetched to scratch, not vendored) produced 395 unique database records, 12272
decomposition entries (24542 bytes), 391 NFC first / 72 last entries, 961 NFC
pairs, 511 unique type records, 151 numeric values, 1236 extended-case
entries, 29 whitespace and 10 linebreak code points, a 168706-byte packed
DAWG over 35536 names, 481 aliases, 461 named sequences and 21 derived ranges;
every count matches CPython 3.15.2's generated C headers. The generated Go
files are 622027 (`unicodedata_gen.go`), 1688919 (`unicodename_gen.go`) and
240734 (`unicodetype_gen.go`) bytes (2,551,680 total). The vendored synthetic
fixture deterministically yields 17 database records, 11 decomposition
entries, 238 DAWG bytes and 19 names and exercises all generator paths,
including the 3.2.0 change records.

**Decisions settled.** (1) Frozen modules remain one-at-a-time through
`cmd/freezemodule`; no manifest is introduced, and the existing embedded
`importlib` source mechanism is unchanged. (2) The full Unicode data is not
vendored: a synthetic fixture is committed under
`cmd/makeunicodedata/testdata/ucd/`, real 17.0.0 files are fetched only by
explicit `-download` (or supplied with `-data`), and `-check`/tests use no
network; generated tables live in `internal/stdlib/unicodedata/`. (3)
Generated-table ownership: `internal/parser` (tokens), `internal/stdlib/sre`
(constants and casefix, phase 54 `_sre`), `internal/stdlib/sys` (module
names), `internal/stdlib/unicodedata` (Unicode tables, phase 59). (4)
`make generate` is Python-free: the new five Go generator targets are added
to it; `generate-importlib` (needs CPython 3.15) stays a standalone target;
`generate-unicodedata` needs an explicit `UCD_DATA` and is not in the
aggregate. CI is unchanged; unit tests cover stale exit 1 for every `-check`.
(5) The WHATWG `entities.json` is vendored with its sha256 in
`cmd/parse-html5-entities/testdata/README.md`; no test uses the network. (6)
The two Python benchmarks stay manual and are byte-identical; their blockers
are recorded above with owning phases 26 and 32. (7) CLI conventions follow
Part 5: `freezemodule NAME IN OUT` (exit 2/1/0) and Go flag parsing elsewhere,
with `run(args, stdout, stderr) int` in every Go command.

**Deviations recorded.** `generate-importlib` was removed from the
`make generate` aggregate to meet the Python-free requirement (the target
itself remains). `makeunicodedata` does not run `mkstringprep.py` or rewrite
`Lib/stringprep.py` (already recorded in Part 5.7). `marshal.WriteObject`
writes `python.Bytes` as `TYPE_STRING`, which the existing reader decodes as
`python.String`.

## Verification

Measured 2026-12-30 from the extracted archive in scratch. No CPython tool
that needs a built CPython binary was run.

**1. Confirm the source archive.**

```sh
sha256sum v3.15.2.tar.gz
# 4e35a9145e728fa51c4950d3fe490c419dc1587c7ea21757a50cb5f393762893
stat -c '%s' v3.15.2.tar.gz
# 36519230
tar -tzf v3.15.2.tar.gz | head -1
# cpython-3.15.2/
```

**2. Confirm the top-level inventory counts.**

```sh
find Tools -mindepth 1 -maxdepth 1 | wc -l       # 30
find Tools -type f | wc -l                        # 411
find Tools -type f -printf '%s\n' | awk '{s+=$1} END {print s}'   # 4083966
find Programs -mindepth 1 -maxdepth 1 | wc -l     # 9
find Programs -type f | wc -l                     # 9
find Programs -type f -printf '%s\n' | awk '{s+=$1} END {print s}' # 103132
```

**3. Confirm the per-entry files/bytes in Part 3.**

```sh
for d in Tools/*/; do
  n=$(find "$d" -type f | wc -l)
  b=$(find "$d" -type f -printf '%s\n' | awk '{s+=$1} END {print s}')
  printf '%-32s %4d files %8d bytes\n' "$d" "$n" "$b"
done
```

Output (matches the Files and Bytes columns of Part 3; the three plain
files are `README` 1/2,671, `requirements-dev.txt` 1/237,
`requirements-hypothesis.txt` 1/109):

```text
Tools/build/                       26 files   214414 bytes
Tools/buildbot/                     6 files     7729 bytes
Tools/c-analyzer/                  66 files   575234 bytes
Tools/cases_generator/             22 files   241558 bytes
Tools/check-c-api-docs/             3 files     6113 bytes
Tools/clinic/                      22 files   285862 bytes
Tools/freeze/                      18 files    70677 bytes
Tools/ftscalingbench/               1 files    11744 bytes
Tools/gdb/                          1 files    73476 bytes
Tools/i18n/                         4 files    42459 bytes
Tools/importbench/                  2 files     9451 bytes
Tools/inspection/                   1 files    18043 bytes
Tools/jit/                         15 files   121181 bytes
Tools/lockbench/                    1 files     4232 bytes
Tools/msi/                        130 files   473520 bytes
Tools/nuget/                        7 files    10871 bytes
Tools/patchcheck/                   3 files    21025 bytes
Tools/peg_generator/               26 files   158065 bytes
Tools/picklebench/                  2 files    48941 bytes
Tools/pixi-packages/                5 files     6433 bytes
Tools/scripts/                      9 files    79530 bytes
Tools/ssl/                          2 files    26933 bytes
Tools/tsan/                         2 files      967 bytes
Tools/ubsan/                        1 files      977 bytes
Tools/unicode/                     24 files  1548365 bytes
Tools/unittestgui/                  2 files    19077 bytes
Tools/wasm/                         7 files     4072 bytes
```

**4. Confirm every Programs file.**

```sh
for f in Programs/*; do
  printf '%-35s %6d bytes %5d lines\n' "$f" "$(stat -c %s "$f")" "$(wc -l < "$f")"
done
```

Output:

```text
Programs/_bootstrap_python.c          3031 bytes   109 lines
Programs/_freeze_module.c             6903 bytes   264 lines
Programs/_freeze_module.py            1881 bytes    68 lines
Programs/freeze_test_frozenmain.py    1250 bytes    48 lines
Programs/python.c                      266 bytes    17 lines
Programs/README                         67 bytes     1 lines
Programs/_testembed.c                87339 bytes  3245 lines
Programs/test_frozenmain.h            1951 bytes    39 lines
Programs/test_frozenmain.py            444 bytes    17 lines
```

**5. Confirm the carried-source provenance hashes.**

```sh
sha256sum Programs/_freeze_module.py Programs/_freeze_module.c \
  Tools/build/generate_token.py Tools/build/parse_html5_entities.py \
  Tools/build/generate_stdlib_module_names.py Tools/build/generate_re_casefix.py \
  Tools/build/generate_sre_constants.py Tools/importbench/importbench.py \
  Tools/scripts/var_access_benchmark.py Tools/unicode/makeunicodedata.py \
  Tools/unicode/dawg.py
```

Output: the eleven sha256 values in the Sources table (measured
2026-12-30).

**6. Confirm every disposition path exists.** Every path in the disposition
tables was resolved against the extracted `cpython-3.15.2/` tree; the
check was:

```sh
grep -oE '(Tools|Programs)/[A-Za-z0-9._/-]+' \
  specs/02-language-upgrade/13-cpython-tools.md | sort -u |
  while read -r p; do
    [ -e "$UNPACKED/cpython-3.15.2/$p" ] || echo "MISSING $p"
  done
```

Output: no `MISSING` line; every cited path exists at v3.15.2.

**7. Confirm the dispositions add up.** Part 4 gives 30 Tools entries
(4 carry, 1 conceptual, 25 not applicable) and 9 Programs files (2 carry,
1 conceptual, 6 not applicable); the totals are 6 / 2 / 31 of 39. The
carried source table has 11 files mapping to the 9 `cmd/<name>/` rows in
Part 4.

**8. Confirm the proposal is only a proposal.** `IMPLEMENTATION_PLAN.md`
is not edited by this task; the phase is added to it by the parent. No
`cmd/` directory, no `Tools/` or `Programs/` entry and no `Lib/` file was
changed; the only files written are this spec and the reading-order row in
`specs/README.md`.
