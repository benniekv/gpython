# 05 - Building and testing standards

## Overview

Group **B** holds the six PEPs that govern how gpython is built and tested
rather than what it computes: the PEP index and process (0, 1), the style guide
(8), docstring conventions (257), the backwards-compatibility policy (387) and
the pure-Python/C-accelerator rule (399). This file also restates the test
oracle rule and lists the PEPs whose observable output the tests must assert
exactly.

## Sources

- `https://peps.python.org/pep-0000/`, `pep-0001/`, `pep-0008/`, `pep-0257/`,
  `pep-0387/`, `pep-0399/` - checked 2026-12-30.
- `specs/00-hard-requirements.md` - the four hard rules.
- `specs/02-language-upgrade/04-code-style-and-testing.md` - the code style,
  the five test styles, the golden-data rules.
- `specs/02-language-upgrade/07-repository-guide.md` - the repository layout and
  the style rules for Go.
- `specs/04-cpython-testing/00-overview.md` - the CPython test suite recreation.

## Spec

### The six standards

| PEP | Standard | How gpython applies it |
|---:|---|---|
| 0 | Index of PEPs | The register `06-register.md` is the project's working index; every tracked PEP is read from the official index, never from memory. |
| 1 | PEP purpose and guidelines, including the status values | The status taxonomy in `01-conformance-rules.md` Rule 3 (Final, Accepted, Superseded, Withdrawn, Rejected, Draft, Active) is PEP 1's. A status is taken from the official index, not inferred. |
| 8 | Style Guide for Python Code | Applies to the Python source the repository carries and writes: the `internal/pytypes/tests/*.py` fixtures, the `tests/` files next to stdlib packages and the carried CPython source (which already follows it). The Go code follows `07-repository-guide.md` and `CONTRIBUTE.md`; where the two guides differ (naming: Go camelCase, no underscores), the Go guide wins for `.go` files. |
| 257 | Docstring conventions | A Python test module and a carried Python helper starts with a one-line summary; the `doc = "..."` progress marker of the test style is the repository's own convention, not a docstring. Go doc comments follow `07-repository-guide.md` ("exported identifiers carry doc comments that start with the identifier name"). |
| 387 | Backwards Compatibility Policy | gpython's target is one release, 3.15.2, not a deprecation chain: everything 3.15 still provides must work, and everything 3.15 removed (PEP 594, 632) must be absent. When a 3.15 deprecation exists (PEP 702, 765), gpython issues the same warning and keeps the behaviour, as 3.15 does. |
| 399 | Pure Python/C accelerator compatibility | gpython implements the pure-Python semantics of a module once. A Go accelerator (an `_io`, `_sre` style package) is an implementation detail and must not change observable behaviour, error texts or the types returned. The recreated CPython tests are the check, because they run against the pure-Python reference. |

### The test oracle rule

- **The oracle is CPython 3.15.2.** Golden data is generated from CPython 3.15.2
  with `make generate-testdata`; differential tests (`make difftest`) compare
  stdout under `python3.15` (3.15.3, the installed oracle) and `bin/gpython`.
- **Never regenerate golden data from gpython's own output.** `-regen` is only
  for a stdlib module's `testdata/test_golden.txt`, never for the parser,
  symtable or compile golden data.
- **A failing test is a good outcome.** It is diagnosed with the person, never
  weakened, skipped or rewritten automatically (`00-hard-requirements.md`).
  Existing golden drift is recorded in the phase entries of the plan.
- **The five test styles** (`04-code-style-and-testing.md`):
  1. Go unit tests for the `pytypes` package (`internal/pytypes/*_test.go`).
  2. Go unit tests for the runtime internals (import, compile, VM).
  3. The stdlib module golden-file test (`tests/` next to the package plus
     `testdata/test_golden.txt`).
  4. The compiler, symtable and grammar golden data generated from CPython.
  5. The benchmark harness.
  Plus the differential oracle (`make difftest`) for the web-researched PEPs.

### PEPs whose exact output the tests assert

These PEPs change an observable string, position or warning; a test that only
checks the happy path does not test them:

| PEP | Observable output the tests assert |
|---:|---|
| 479 | `RuntimeError: generator raised StopIteration` |
| 614 | `@1+2` and `@x[3]` now compile (3.15 accepts any named expression as a decorator) |
| 626 | Line numbers in code objects and tracebacks |
| 657 | Column offsets and the caret line in a traceback |
| 678 | `Exception.__notes__` and `add_note` |
| 701 | F-string syntax error messages and their positions |
| 765 | The `SyntaxWarning` for `return`/`break`/`continue` in `finally` |
| 686 | Default encoding of `open()` without an `encoding=` argument |
| 810 | `lazy` imports visible in `sys.lazy_modules`, reified on access |
| 594, 632 | `ModuleNotFoundError` for the removed modules |

Each is tested with a differential case whose stdout is byte-identical under
`python3.15` and `bin/gpython`.

### Build checks

The build rules are the Makefile's (`make check` is the gate; CI passes
`-tags=ci` to every go command):

| Check | What it proves |
|---|---|
| `make fmt-check` | `gofmt -l -s` is clean except the recorded baseline file `cmd/tokcmp/corpus.go`. |
| `make vet` | `go vet ./...` is clean. |
| `make staticcheck` | `staticcheck` has no new findings; the recorded baseline findings are in the phase entries. |
| `make test` | `go test -tags=ci ./...`; the recorded baseline failures are listed in the plan's phase entries (gpytest detail lines, parser golden drift, compile golden drift). |
| `make difftest` | The differential oracle: files passing on both interpreters, disagreements, oracle failures. |
| `make build` | Every command in the Makefile `CMDS` list builds into `bin/<name>` (`make commands` lists them). |
| `make generate` | Every generator output (arithmetic, grammar, stringer, importlib source) is reproducible. |

The current measured values of every gate are kept in `IMPLEMENTATION_PLAN.md`
and in the phase entries, not copied here, because they change with each phase.

### Verification

- `make check` and `make difftest` are the two commands. The exit status and the
  counts (not just "ran") go in the phase entry.
- A new PEP enters through the register (Rule 7); a new standard enters this
  file's table and not a code comment.
