# 01 - Conformance rules

## Overview

A PEP is a design document, not a test oracle. These rules say when a PEP
obliges gpython, which source wins when the PEP text and CPython disagree, how
an obligation becomes a test, and how a deviation is recorded. They apply to
every phase of `IMPLEMENTATION_PLAN.md` and to every spec file in this tree.

## Sources

- `specs/00-hard-requirements.md` - the four hard rules this file serves.
- `specs/02-language-upgrade/04-code-style-and-testing.md` - the five test
  styles and the golden-data rule.
- `specs/02-language-upgrade/03-web-research-language-semantics.md` - the
  measured semantics of the web-researched PEPs.
- `specs/02-language-upgrade/06-porting-and-build-system.md` - why the VM is
  gpython's own bytecode, not CPython's.
- `https://peps.python.org/pep-0001/` - what the status values mean.

## Spec

### Rule 1 - The normative set

A PEP obliges gpython when all three hold:

1. Its status in `06-register.md` is **Final** or **Accepted**.
2. Its group is **L** (language, compiler, VM), **I** (import system) or **R**
   (runtime, builtins, stdlib): it changes something a program can observe.
3. Its version is at most the target, 3.15, and at least the gpython baseline
   where the baseline does not already have the behaviour.

A PEP in group **B** (`00-overview.md`, `05-building-and-testing.md`) governs
how the code and tests are written, not what the interpreter computes.

A PEP in group **N** (`07-not-applicable.md`) is recorded and does not oblige
gpython. It is either a CPython implementation detail (C API, ABI, GIL,
interpreter internals, platform encodings), a release schedule, a packaging or
governance document, or a PEP whose status is Withdrawn, Rejected or Draft.

### Rule 2 - CPython 3.15.2 wins over the PEP prose

Where the PEP text and CPython 3.15.2's observable behaviour disagree, the
measured behaviour of CPython 3.15.2 is the requirement. This is the same rule
as the golden-data rule: the oracle is the implementation, never gpython's own
output and never a summary of a PEP.

Consequences:

- Where a PEP was amended after acceptance, the requirement is the amended
  behaviour as CPython 3.15.2 implements it (PEP 498 was amended for `=` and
  again formalised by PEP 701; PEP 649 was implemented by PEP 749).
- Where a PEP gives a grammar sketch and CPython's PEG grammar differs in a
  detail, the grammar is `Grammar/python.gram` at tag `v3.15.2` (see
  `02-language-upgrade/01-language-gap.md`).
- Where a PEP defines an error or a message, the test asserts CPython's exact
  text measured with `python3.15`, not the wording in the PEP.
- A difference between a PEP and CPython 3.15.2 is recorded in the spec of the
  feature that hits it, so a later reader does not re-discover it.

### Rule 3 - Status handling

| Status in the index | What gpython does |
|---|---|
| Final, Accepted | Obligation if group L, I or R; otherwise a standard or not applicable. |
| Superseded | Follow the successor. PEP 563 is superseded by PEP 649/749; the requirement is deferred evaluation with `__annotate__`, not the `__future__` stringised annotations. `06-register.md` names the successor. |
| Withdrawn | Not a requirement. PEP 577 (augmented assignment expressions) is the only one in the register. |
| Rejected | Not a requirement. PEP 642 (explicit pattern syntax) and PEP 743 (`Py_OMIT_LEGACY_API`) are recorded so the rejection is not re-litigated. |
| Draft | Not a requirement. PEP 711 (PyBI) and PEP 744 (JIT) are Draft and CPython-implementation work; both are in group N. |
| Deferred, Provisional | Not a requirement. None is tracked today. |
| Active, Informational | Guide the project (PEP 0, 1, 8, 257, 387), never a behaviour requirement. |
| Active, Standards Track (release schedules) | Record dates only: PEP 569, 602, 693, 719, 745, 790, 826. The 3.15 release date and the 3.16 schedule come from PEP 790 and 826. |

### Rule 4 - One obligation, one phase, one test, one document

Every obligation lands through the four hard rules of
`specs/00-hard-requirements.md`:

- **Code and doc** in one commit: the doc comment at the site states the PEP
  and the behaviour it requires, and the spec of the feature carries the
  requirement.
- **Test** in a separate commit, written against the requirement, with the
  oracle where there is one.
- **Plan** row updated: the phase that lands the PEP names it, as the phase 16
  entry names PEP 614 (pulled forward from phase 37) and PEP 810 (phase 15,
  32).
- An obligation with no test is a recorded gap, listed in the phase entry and
  in the plan's state table, not something to leave implied.

### Rule 5 - Deviation is a recorded decision, not a shortcut

A PEP may be deviated from only when the Go target cannot express the CPython
machinery, or when CPython's own behaviour depends on a feature gpython
deliberately does not have. Each deviation:

1. Is recorded as a numbered item in the doc comment at the site (the style is
   the `Recorded deviations from CPython 3.15` list in `internal/stdlib/imp/imp.go` and
   `internal/stdlib/frozenimportlib/frozenimportlib.go`, introduced by phase 16).
2. Is repeated in the spec of the feature and in the `IMPLEMENTATION_PLAN.md`
   phase entry.
3. Is tested as a deviation: a test asserts the gpython behaviour and says in a
   comment that CPython does otherwise, so a later change cannot silently
   widen it.
4. Names the phase or condition that would lift it, if one exists (for example
   `EXTENSION_SUFFIXES == []` because gpython cannot load C extensions, and
   `InspectLoader.source_to_code` waiting on `compile(..., module=)`).

The recorded deviations known today are in the phase entries of the plan; the
largest group is the `_imp` and `_frozen_importlib` surface of phase 16, and
the second is the absence of C extensions, subinterpreters and the
free-threaded build.

### Rule 6 - How an obligation is tested

Each group has a default test style, from `04-code-style-and-testing.md`:

| Group | Default test | Oracle |
|---|---|---|
| L language and compiler | style 4 (parser, symtable, compile golden data) plus a differential case under `internal/vm/tests/` or `internal/pytypes/tests/` | CPython 3.15.2 generated golden data; `make difftest` over `python3.15` |
| I import system | Go unit tests in `internal/pytypes/` and `internal/importbootstrap/` (style 2) plus differential cases in `internal/pytypes/tests/import_pipeline.py` and `internal/pytypes/tests/module_spec.py` | `python3.15` for the probe values |
| R runtime and stdlib | style 1 for `python`, style 3 for a stdlib module (`testdata/test_golden.txt`), recreated cases from `04-cpython-testing/` | CPython 3.15 test suite and `python3.15` |
| B building and testing | `make check` (fmt, vet, staticcheck, test) | the Makefile and CI, not CPython |

A differential case is added to `internal/pytypes/tests/` or `internal/vm/tests/` and must print the
same stdout under `python3.15` and `bin/gpython`; the harness is `make difftest`.
A case whose output differs because of a recorded deviation asserts the
deviation explicitly and does not print the CPython-only value.

Golden data is generated from CPython 3.15.2 only (`make generate-testdata`),
never with `-regen` from gpython's own output. `-regen` is only for a stdlib
module's `testdata/test_golden.txt`.

### Rule 7 - A new PEP enters through the register

Adding a PEP to this set is three edits in one commit:

1. `specs/05-peps/gen_register.py`: the number in its group's `assign` call,
   plus a disposition override when the status is not normative.
2. The group file: a requirement row that says what gpython must do, where the
   detailed spec is, which phase lands it and which test proves it.
3. Re-run `gen_register.py` to regenerate `06-register.md` from the current
   `peps.json`.

If the PEP is not applicable, add it to `07-not-applicable.md` with the reason
instead of a requirement row.

### What is not in this set

- **CPython's test suite.** The recreated cases, the 433-module inventory and
  the libregrtest work are `04-cpython-testing/`. This set names the PEPs those
  tests encode, not the tests themselves.
- **The CPython source**. Line-level citations live in the spec of each
  feature, against tag `v3.15.2`.
- **The plan**. Phases, order and exit criteria are `IMPLEMENTATION_PLAN.md`;
  the group tables name the phase that lands each PEP.
