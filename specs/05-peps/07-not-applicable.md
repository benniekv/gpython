# 07 - PEPs recorded as not applicable to gpython

## Overview

48 of the 156 tracked PEPs are marked **Not applicable**. The mark never means
"ignored": every one is recorded because the spec tree or the plan cites it,
and the table below says which of the project's decisions makes it moot. Each
row is re-checked when a PEP changes status or when the target moves.

A PEP is not applicable when it fails all three questions:

1. Does it define behaviour a running gpython program can observe? (A Go VM
   with no C API, no GIL, no subinterpreters and no C extensions.)
2. Does it constrain how gpython is built or tested? (Those PEPs are group B,
   `05-building-and-testing.md`.)
3. Does it constrain the version gpython targets? (Release schedules are
   recorded for their dates only.)

A PEP that fails question 1 but is normative for the language accepted by the
CPython 3.15 grammar is still tracked: PEP 617 is listed here because the PEG
generator is not adopted, while its language is the subject of
`02-language-upgrade/01-language-gap.md` and
`02-language-upgrade/09-hand-written-parser-plan.md`.

## Sources

- `specs/05-peps/06-register.md` - the register, with the category in the
  Disposition column.
- `specs/01-module-system/02-module-object-model.md` - gpython's module
  implementation is a Go `ModuleImpl`, not a C `PyModuleDef`.
- `specs/03-c-modules/01-c-module-inventory.md` - why there is no C extension
  path.
- `specs/02-language-upgrade/06-porting-and-build-system.md` - the Go target
  and the VM.

## Spec

### C API (18)

gpython has no Python C API: modules are Go `ModuleImpl` values or Python
source, there is no `PyObject*`, no ABI and no extension loading (a recorded
deviation of phase 16 is `_imp.extension_suffixes() == []`). A PEP that changes
the C API or the stable ABI changes nothing a gpython program can observe.

| PEP | Title | Why not applicable |
|---:|---|---|
| 384 | Defining a Stable ABI | Defines the C ABI; gpython has no ABI. |
| 573 | Module State Access from C Extension Methods | C extension method state; no C extensions. |
| 587 | Python Initialization Configuration | The C embedding API; gpython embeds through its Go API. |
| 590 | Vectorcall: a fast calling protocol for CPython | A C calling convention inside CPython. |
| 623 | Remove wstr from Unicode | Removes a C-level Unicode representation field. |
| 624 | Remove Py_UNICODE encoder APIs | C API removal; no Python-visible change. |
| 644 | Require OpenSSL 1.1.1 or newer | A CPython build requirement; gpython's ssl is Go crypto (phase 69). |
| 652 | Maintaining the Stable ABI | ABI policy. |
| 670 | Convert macros to functions in the Python C API | C API organisation. |
| 689 | Unstable C API tier | C API tiering. |
| 699 | Remove private dict version field added in PEP 509 | Removes a private C field; Python-level dict behaviour is unchanged. |
| 741 | Python Configuration C API | C embedding API. |
| 768 | Safe external debugger interface for CPython | C debugger hook. |
| 782 | Add PyBytesWriter C API | C API for building bytes objects. |
| 788 | Protecting the C API from Interpreter Finalization | C API lifetime rule. |
| 793 | PyModExport: A new entry point for C extension modules | C extension entry point. |
| 803 | "abi3t": Stable ABI for Free-Threaded Builds | ABI for the free-threaded build. |
| 820 | PySlot: Unified slot system for the C API | C type slot mechanism (the spec's `02-module-object-model.md` reads it for CPython's layout; gpython uses Go interfaces). |

### CPython internals (9)

These describe how CPython's own interpreter executes: its adaptive bytecode,
its object lifetime rules, its GIL and its JIT. gpython's VM is its own
bytecode interpreter in Go (phase 17 records that gpython bytecode is not
CPython bytecode; the opcodes are gpython-owned numbers), so none of this is
observable. Where a PEP leaks a Python-visible guarantee, the guarantee is in
another tracked PEP: PEP 684 and 703's interpreter isolation and PEP 779's
support status do not add language rules that the 3.15 language reference does
not already state.

| PEP | Title | Why not applicable |
|---:|---|---|
| 509 | Add a private version to dict | A private C field for CPython's own versioning; PEP 699 removes it, and neither is Python-visible. |
| 659 | Specializing Adaptive Interpreter | CPython dispatch optimisation. |
| 669 | Low Impact Monitoring for CPython | CPython monitoring API for debuggers and profilers. |
| 683 | Immortal Objects, Using a Fixed Refcount | Refcount lifetime optimisation. |
| 684 | A Per-Interpreter GIL | Requires the C runtime's GIL; gpython has no GIL. |
| 703 | Making the Global Interpreter Lock Optional in CPython | The free-threaded build; deviations recorded in the phase entries. |
| 744 | JIT Compilation | Draft; CPython's JIT. |
| 779 | Criteria for supported status for free-threaded Python | Release-support criteria for the free-threaded build. |
| 831 | Frame Pointers Everywhere | A CPython build flag for C stack observability. |

### Release process and schedule (8)

These fix dates and signing practice for CPython's releases. They are used as
citations for the target versions (PEP 790 for 3.15, PEP 826 for 3.16) and do
not oblige gpython.

| PEP | Title | Why not applicable |
|---:|---|---|
| 569 | Python 3.8 Release Schedule | Dates only. |
| 602 | Annual Release Cycle for Python | CPython's cadence. |
| 693 | Python 3.12 Release Schedule | Dates only. |
| 719 | Python 3.13 Release Schedule | Dates only. |
| 745 | Python 3.14 Release Schedule | Dates only. |
| 761 | Deprecating PGP signatures for CPython artifacts | CPython artifact signing. |
| 790 | Python 3.15 Release Schedule | The 3.15 release date (2026-10-09); a citation, not a requirement. |
| 826 | Python 3.16 Release Schedule | The next target's schedule; gpython targets 3.15.2. |

### Packaging and distribution (5)

These define how Python packages are published, named and annotated for tools.
None of them is interpreter behaviour; the module code gpython ships is Go and
Python source in its own binary, not a wheel.

| PEP | Title | Why not applicable |
|---:|---|---|
| 503 | Simple Repository API | The package index API. |
| 508 | Dependency specification for Python Software Packages | Packaging metadata. |
| 656 | Platform Tag for Linux Distributions Using Musl | Wheel platform tag. |
| 711 | PyBI: a standard format for distributing Python Binaries | Draft binary distribution format. |
| 723 | Inline script metadata | Tool-level metadata in a single-file script; not parsed by the interpreter. |

### Platform encodings (3)

PEP 528 and 529 change the default console and filesystem encoding of the
Windows build; PEP 538 coerces a legacy C locale on POSIX. The target 3.15
makes UTF-8 mode the default (PEP 686, tracked in group L), so the platform
defaults these three PEPs patched no longer decide gpython's behaviour.

| PEP | Title | Why not applicable |
|---:|---|---|
| 528 | Change Windows console encoding to UTF-8 | Windows console default; overridden by PEP 686. |
| 529 | Change Windows filesystem encoding to UTF-8 | Windows filesystem default; overridden by PEP 686. |
| 538 | Coercing the legacy C locale to a UTF-8 based locale | POSIX locale coercion; PEP 686 makes UTF-8 the default. |

### Platform port (1)

| PEP | Title | Why not applicable |
|---:|---|---|
| 776 | Emscripten Support | A CPython platform port; gpython's web target is its own `repl/web` work (phase 79). |

### Parser generator (1)

| PEP | Title | Why not applicable |
|---:|---|---|
| 617 | New PEG parser for CPython | gpython accepts the language the 3.15 grammar defines but uses its own parser: goyacc stays as the oracle and the hand-written parser replaces it only if it outperforms it (phases 38 to 50, `02-language-upgrade/09-hand-written-parser-plan.md`). |

The language PEP 617's grammar defines is normative and tracked:
`02-language-upgrade/01-language-gap.md` records the 3.15 `Grammar/python.gram`
differences that the language PEPs do not show (PEP 614, 695, 696, 701, 750,
758, 798, 810).

### Not accepted (3)

These are listed so the decision not to implement them is recorded, not
re-opened.

| PEP | Title | Status | Why not applicable |
|---:|---|---|---|
| 577 | Augmented Assignment Expressions | Withdrawn | Never accepted; the walrus (PEP 572) is the tracked feature. |
| 642 | Explicit Pattern Syntax for Structural Pattern Matching | Rejected | PEP 634 is the accepted pattern syntax. |
| 743 | Add Py_OMIT_LEGACY_API to the Python C API | Rejected | C API proposal, rejected before acceptance. |

### Moving a PEP out of this list

A PEP leaves this file when one of its three questions becomes true: usually
because a later phase implements a feature that makes it observable (for
example, phase 73's subinterpreter work would make PEP 684's isolation rules
observable, at which point it moves to group R with a deviation for the
missing GIL), or because the target moves to 3.16 and the release PEP 826
becomes the date citation. The move is: reassign the number in
`gen_register.py`, add its requirement row to the group file, remove it from
`07-not-applicable.md`, and regenerate `06-register.md`.
