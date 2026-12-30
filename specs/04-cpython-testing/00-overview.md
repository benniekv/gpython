# 00 - Overview: the CPython test suite and the gpython port

## Overview

This directory reverse-engineers CPython's testing: the stdlib test suite
(`Lib/test`, `Lib/unittest`) and the testing CPython performs as part of a
release. It then records how each test case is recreated for the gpython
port.

The oracle is **CPython v3.15.2**: the source tree at tag `v3.15.2` and an
interpreter built from that tag. Every count, line range and oracle outcome in
this tree was produced from that source with that interpreter.

## The decisions this work was given (2026-12-29)

| # | Question | Answer |
|---|---|---|
| 1 | Which tree is the oracle | CPython `v3.15.2` |
| 2 | Scope | Framework first, then the test modules in the port's dependency order: the 11 stdlib modules gpython ships today, then the Part F phases. The rest is tracked as phases. |
| 3 | How tests are recreated | Both: Python-semantics cases run unmodified under the ported harness; interpreter-internals cases are recreated as Go tests with CPython expectations |
| 4 | Spec granularity | One spec file per test module, with a table of every test case |
| 5 | This pass | The research, the harness, and the test modules of the 11 stdlib modules plus the language-core modules |

## Sources

| What | Where |
|---|---|
| CPython v3.15.2 source tree | `https://codeload.github.com/python/cpython/tar.gz/refs/tags/v3.15.2`, unpacked outside the repo |
| Oracle interpreter | built from that tree: `Python 3.15.2` (GCC build) |
| Stdlib test suite | `Lib/test` in the v3.15.2 tree |
| Test framework | `Lib/unittest` in the v3.15.2 tree |
| Runner | `Lib/test/libregrtest` in the v3.15.2 tree |
| CI workflows | `.github/workflows/*.yml` at `v3.15.2` |
| Build targets | `Makefile.pre.in` at `v3.15.2` |
| Developer guide | `https://devguide.python.org/testing/` and `/developer-workflow/development-cycle/` (fetched 2026-12-29) |
| gpython layout | `IMPLEMENTATION_PLAN.md`, `specs/02-language-upgrade/04-code-style-and-testing.md` |

## What the suite is

Measured by `internal/gpytest/gen/extract.py` on the v3.15.2 tree, the full census is
in `05-test-suite-inventory.md`:

| Measure | Value |
|---|---|
| Top-level test modules (`test_*.py` files and `test_*` packages) | 433 |
| Test cases at runtime (inherited methods counted per concrete class, as `unittest` loads them) | see the inventory |
| `Lib/unittest` | 7,198 lines, 13 modules |
| `Lib/test/support` | 10,626 lines, 25 modules |
| `Lib/test/libregrtest` | 5,674 lines, 21 modules |

A "test case" in this tree is a test id that `unittest`'s loader runs: a class
that derives from `TestCase` (directly or through a mixin defined in the same
module) and one `test*` method. A mixin method inherited by five subclasses is
five cases, because CPython runs it five times. That is why a module with 109
`def test_` statements has 1,098 cases.

## The structure of this directory

| File | Content |
|---|---|
| `00-overview.md` | This file: decisions, oracle, counts, the Go harness, regeneration |
| `01-unittest-framework.md` | The `unittest` package reverse-engineered: classes, assertion methods, skip model, loader, runner, result |
| `02-test-support.md` | The `test.support` package: every module, the guard decorators, the resource model, the helpers |
| `03-libregrtest.md` | The runner: flags, result states, worker model, CI options, coverage, refleak, PGO |
| `04-release-testing.md` | Everything CPython tests as part of a release: CI jobs, generated-file checks, ABI, docs, sanitizers, buildbots |
| `05-test-suite-inventory.md` | Every top-level `Lib/test` module with its size, case count and unblocking phase |
| `modules/<name>.md` | One spec file per ported test module, with a table of every case |
| `data/<name>.json` | The same table machine-readable: the manifest the Go harness reads |
| `gen/extract.py` | The generator that produced `data/` and the markdown from v3.15.2 |
| `gen/oracle_runner.py` | The script the oracle interpreter runs per module to capture outcomes |

## How the Go harness runs a case

The harness is the `gpytest` Go package, the one Go test harness for the
repository. Besides the recreated cases below, `internal/gpytest/runtests.go`
holds the `RunTests`/`RunScript` harness that moved from the former pytest
package: `RunTests`, `RunScript`, `RunTestTasks`,
`RunBenchmarks`, `CompileSrc` and the `-regen` flag now live in package
`gpytest`, and the former pytest package's `testdata/` files (`hello.py`,
`hello_golden.txt`, `tests/`) are under `internal/gpytest/testdata` beside
`cpython/v3.15.2`. The specs are the contract: the Go tests are generated from
the spec manifests, and the generated files are checked against them.

1. The manifest names every case: module, class, method, source file and line
   range, guards, resources, the assert calls, the oracle outcome, the route
   and the state.
2. A case whose route is `go-internals` is recreated as a Go case
   (`gpytest.Case`): the assertion's operands are Python expressions taken
   from the CPython case, the expected value or the exception is the one the
   CPython case asserts, and `gpytest.RunCase` evaluates them in a fresh
   gpython context. `internal/gpytest/gen/make_go_cases.py` generates the Go table
   `internal/gpytest/cases_<module>_test.go` per module from the manifest.
3. A case whose route is `unmodified` is run as CPython runs it, once the
   `unittest` and `test.support` shims exist: the vendored reference source
   under `internal/gpytest/testdata/cpython/v3.15.2` is compiled and executed under
   gpython with those shims registered by the harness.
4. The case outcome is compared with the oracle outcome. A mismatch is a
   failure of the port, reported with the module, class, method and CPython
   line range.

The recreated assertions in this pass: 1,298 assertions across 287 of the
3,832 cases of the 23 selected modules. A recreated case has `State: Done`
in its module's spec table; the rest stay `Not started`.

Measured on 2026-12-29: `go test ./internal/gpytest/ -run TestRecreated -count=1`
completes in 10.6 seconds with 547 passing subtests and 751 failing. Two of
the failures are timeouts of `list(zip())` style expressions, which loop
forever in the VM.

The vendored Python files under `internal/gpytest/testdata/cpython/v3.15.2` are the
CPython v3.15.2 test sources kept as the reference originals, with the
CPython licence file as it ships. The Go code never copies CPython code and
carries only the repository's BSD licence header.

The outcome values are `pass`, `skip` (with reason), `fail`, `error`,
`expectedFailure`, `expectedSuccess`, and for gpython a blocked outcome
(`import_error` or `syntax_error`) where the interpreter cannot start the
case. A blocked outcome never matches a CPython pass.

## Regenerating

The generator runs under the oracle interpreter, from the repo root:

```
python3.15 internal/gpytest/gen/extract.py \
    --cpython-root /path/to/cpython-v3.15.2 \
    --python /path/to/python3.15 \
    --out specs/04-cpython-testing
```

It rewrites `data/`, `modules/` and `05-test-suite-inventory.md`. The `State`
column of this directory is not generated: it is updated by hand as cases
land, in the same way as the phase table in `IMPLEMENTATION_PLAN.md`.
