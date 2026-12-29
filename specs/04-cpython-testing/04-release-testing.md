# 04 - What CPython tests as part of a release (v3.15.2)

## Overview

The stdlib suite is not the whole of CPython's release testing. Every change
and every release also passes through CI jobs, generated-file and ABI checks,
documentation and doctest builds, sanitizer builds, interpreter-variant
builds (free-threaded, tail-call, JIT), platform builds (Windows, macOS,
Android, iOS, Emscripten, WASI) and the buildbot fleet. This file records
what runs, with the command from v3.15.2, and which items the gpython port
adopts.

## Sources

- `.github/workflows/*.yml` at tag `v3.15.2` (22 files)
- `Makefile.pre.in` at tag `v3.15.2`
- `https://devguide.python.org/testing/run-write-tests/`,
  `/testing/coverage/`, `/testing/buildbots/`,
  `/developer-workflow/development-cycle/` (fetched 2026-12-29)

## Spec

### The workflow files

| Workflow | What it does |
|---|---|
| `build.yml` | the main "Tests" workflow: all jobs below, triggered on push and pull request |
| `lint.yml` | Ruff lint |
| `mypy.yml` | mypy on `Lib/test/libregrtest`, `Tools/clinic` and `Tools/build` |
| `tail-call.yml` | builds with `--with-tail-call-interp` and runs the suite |
| `jit.yml` | builds the experimental JIT (PEP 744) and runs the suite under `PYTHON_UOPS_OPTIMIZE=0` and `PYTHON_JIT_STRESS=1` |
| `reusable-ubuntu.yml`, `reusable-windows.yml`, `reusable-macos.yml` | build and test on each OS |
| `reusable-san.yml` | ASan, UBSan, TSan and MSan builds |
| `reusable-docs.yml` | Sphinx HTML build, `changes` build, epub, and `make doctest` |
| `reusable-emscripten.yml`, `reusable-wasi.yml`, `reusable-context.yml`, `reusable-install.yml` | the wasm and installed-build jobs |
| `reusable-cifuzz.yml` | fuzzing corpus smoke |
| `reusable-check-c-api-docs.yml`, `reusable-check-html-ids.yml` | documentation checks |
| `require-pr-label.yml`, `verify-ensurepip-wheels.yml`, `verify-expat.yml`, `posix-deps-apt.sh`, `regen-abidump.sh` | process and dependency checks |

### The jobs of `build.yml` (v3.15.2)

| Job | What it proves | The test command |
|---|---|---|
| Change detection (`reusable-context.yml`) | which jobs need to run for this change | computes `run-tests`, `run-docs` |
| Docs | documentation builds and doctests pass | `make -C Doc/ ... html`, `make -C Doc/ ... doctest` under `xvfb-run` with `--fail-on-warning` |
| Check if the ABI has changed | the stable ABI dump matches | `make check-abidump` |
| Check if Autoconf files are up to date | `configure` matches its inputs | runs the autoconf regeneration and compares |
| Check if generated files are up to date | every generated source is current | `make -j4 regen-all && make regen-stdlib-module-names regen-sbom`, then `git status --porcelain` must be empty; also `make smelly` (exported libpython symbols), `make check-limited-abi`, and on pull requests `make check-c-globals` |
| C API Docs | the C API documentation matches the headers | `reusable-check-c-api-docs.yml` |
| Windows, Windows MSI | build and test on Windows | `python.bat -m test.pythoninfo`, then `-q --fast-ci` |
| macOS | build and test on macOS | `make pythoninfo`, then `make ci` |
| Ubuntu, Ubuntu (installed), Ubuntu SSL tests | build and test on Ubuntu; the installed build; SSL with a build of OpenSSL | `xvfb-run make ci EXTRATESTOPTS=...` |
| Android, iOS | cross-built and tested on the platform runners | `Platforms/Android`, `Platforms/iOS` |
| Emscripten, WASI | the wasm targets | `python3 Platforms/emscripten run --test`, `make test` in the WASI build |
| Hypothesis tests on Ubuntu | the optional property-based tests | the Hypothesis job |
| Address sanitizer, Sanitizers | ASan, UBSan, TSan, MSan builds and the suite under them | `reusable-san.yml` builds with clang and runs `-m test` |
| Cross build Linux | a cross-architecture build | build only |
| CIFuzz | the fuzz targets still run | `reusable-cifuzz.yml` |
| All required checks pass | the single required status check | aggregates |

### The commands the reusable workflows run

| Platform | Command |
|---|---|
| Ubuntu (`reusable-ubuntu.yml`) | `make pythoninfo`, then `xvfb-run make ci EXTRATESTOPTS=...` (so `--fast-ci`) |
| macOS (`reusable-macos.yml`) | `gmake -j8`, `make pythoninfo`, `make ci` |
| Windows (`reusable-windows.yml`) | `python.bat -m test.pythoninfo`, then `python.bat -q --fast-ci` |
| Sanitizers (`reusable-san.yml`) | build with `CC=clang` and the sanitizer flags, `-m test` |
| Tail-call (`tail-call.yml`) | `-m test --multiprocess 0 --timeout 4500 --verbose2 --verbose3` |
| JIT (`jit.yml`) | `-m test --multiprocess 0 --timeout 4500 --verbose2 --verbose3`, with `PYTHON_UOPS_OPTIMIZE=0` and with `PYTHON_JIT_STRESS=1` |
| Docs (`reusable-docs.yml`) | `make -C Doc/ PYTHON=../python ... doc` targets: `html`, `changes`, `epub`, `doctest` |

### The build targets that back these checks

| Target | Purpose |
|---|---|
| `test` | `$(TESTRUNNER) --fast-ci -u-gui --timeout=$(TESTTIMEOUT)` |
| `ci` | `$(TESTRUNNER) --fast-ci --timeout=$(TESTTIMEOUT)` |
| `buildbottest` | `$(TESTRUNNER) --slow-ci --timeout=$(TESTTIMEOUT)` (the buildbot command) |
| `cleantest` | `$(TESTRUNNER) --cleanup` |
| `pythoninfo` | dump the interpreter build info |
| `coverage`, `coverage-lcov`, `coverage-report` | C coverage with gcov and lcov |
| `clinic`, `clinic-tests` | Argument Clinic regeneration and its test file |
| `regen-all` and the `regen-*` family | regenerate every generated source (parser, AST, opcodes, frozen modules, ABI, unicodedata, ...) |
| `smelly` | check the exported libpython symbols |
| `check-limited-abi` | check the limited API surface |
| `check-abidump` | compare the stable ABI dump |
| `check-c-globals` | reject unsupported C global variables |
| `patchcheck` | the contributor checklist for a patch |

### The buildbot fleet

Beyond GitHub Actions, CPython's buildbots (`buildbot.python.org`, configured
in `python/buildmaster-config`) run `make buildbottest` on many
configurations per change. The devguide documents the classes of failure a
run sees: flags-dependent (same test passes alone and fails with `-R` or
under `-x`), ordering-dependent (randomized order `-r` exposes interference),
transient (the `-w` re-run distinguishes them), and resource-dependent
(`-u all` and `--slow-ci` roughly double what runs). `--fail-env-changed`
turns a leaked environment variable into a failure.

### The release stages (devguide)

| Stage | What the testing means |
|---|---|
| Alpha | features allowed; the suite must still pass on every change |
| Beta | feature freeze; only fixes; the suite and the CI matrix still gate the branch |
| Release candidate | fixes require core review; the buildbots and CI must be green for the tag |
| Final | only the release manager commits; the release is cut from a green branch |
| Security branches | hard-failing tests are fixed on the branch because "it is important to be able to run the tests successfully before releasing" |

### What the gpython port adopts

| CPython check | gpython equivalent | Decision |
|---|---|---|
| `make test` / `--fast-ci` | `make test` (`go test ./...`), the `gpytest` suite | adopted |
| `--slow-ci`, `-u all` | a harness mode with all resources enabled | adopted with the harness phases |
| `-j0` parallel workers | `go test` package parallelism; per-module worker processes later | adopted |
| `-R` reference leak check | no reference counting in Go; replaced by `-race` (`make test-race`) | replaced |
| `--timeout` | `go test -timeout`; per-case timeout in the harness | adopted |
| `--fail-env-changed` | environment snapshot per test module | adopted when the harness gets it |
| `--junit-xml` | `go test -json` or a harness XML writer | optional |
| sanitizer builds | `go test -race`; ASan unavailable for Go | `-race` adopted |
| PGO | Go 1.27 supports PGO (`-pgo`) | later, after the port is fast enough to profile |
| generated files current | `make generate-check` (the repo's target) | adopted |
| ABI dump, limited API, C globals, smelly, clinic | no C API in gpython | not applicable |
| docs build and doctest | documentation for the port is in the spec tree | later, with a doc build |
| buildbots | local `make check`, CI on push | adopted as `make check` + CI |
| Windows/macOS matrix | the repo's CI matrix (Linux, macOS, Windows) | adopted |
| wasm targets (Emscripten, WASI, Android, iOS) | the `repl/web` wasm target (phase 79) | narrower: browser wasm only |
| JIT, tail-call interpreter, free-threaded build | out of scope by `IMPLEMENTATION_PLAN.md` | not adopted |

## Verification

1. Count the workflow files at the tag:
   `https://api.github.com/repos/python/cpython/contents/.github/workflows?ref=v3.15.2`
   returns 22 entries.
2. Confirm the CI test command on Ubuntu:
   `curl -s https://raw.githubusercontent.com/python/cpython/v3.15.2/.github/workflows/reusable-ubuntu.yml | grep -n 'make ci'`.
3. Confirm the Makefile test target:
   `grep -n '^test:' -A 1 Makefile.pre.in` in the v3.15.2 tree.
