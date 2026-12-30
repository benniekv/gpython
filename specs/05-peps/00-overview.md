# 05 - The PEPs gpython adheres to

## Overview

This spec set is the authoritative list of Python Enhancement Proposals (PEPs)
that gpython must adhere to when it is built and tested, going forward. It has
two jobs:

1. Name every PEP the project depends on, with the metadata the official index
   at `https://peps.python.org/` serves (number, title, status, type, version,
   canonical URL), so a claim about a PEP can be checked against the source in
   one step.
2. State the conformance rules: when a PEP becomes an obligation for gpython,
   how the obligation is turned into code, a test and a recorded deviation, and
   what to do with a PEP that is not a requirement.

The target is **CPython 3.15.2** (the tag pinned by the whole spec tree) with
`python3.15` (3.15.3) as the installed oracle. gpython started at Python 3.4,
so the window is 3.4 to 3.15, plus the older PEPs whose rules are still in
force in 3.15 (source encoding, identifiers, imports, style).

Existing spec files already cite PEPs where they describe a behaviour
(`01-language-gap.md` has the per-version tables, `03-web-research-language-semantics.md`
has the normative semantics, `01-module-system/` has the import PEPs,
`04-cpython-testing/` has the test-suite work). Those files remain the detailed
specifications. This set does not repeat their research; it is the register and
the rules of adherence.

## Sources

| Source | Read on | Use |
|---|---|---|
| `https://peps.python.org/api/peps.json` | 2026-12-30 | The official machine-readable index: every PEP's number, title, authors, status, type, topic, version and URL. 750 entries at retrieval, sha256 `03bdca75a84dd32300394b664c8de83d445f761fe4b346112b41c60dbeac16a4`. |
| `https://peps.python.org/pep-0000/` | 2026-12-30 | The rendered index of PEPs. |
| `https://peps.python.org/pep-0810/` | 2026-12-30 | Sampled page to confirm the rendered metadata agrees with the JSON (Final, Standards Track, 3.15). |
| `https://peps.python.org/pep-0008/`, `pep-0257/`, `pep-0399/` | 2026-12-30 | The building and testing standards (`05-building-and-testing.md`). |
| The whole gpython spec tree and `IMPLEMENTATION_PLAN.md` | 2026-12-30 | The 140 PEP numbers the project already cites. |

Every row of `06-register.md` carries the URL from the index, in the form
`https://peps.python.org/pep-NNNN/`.

## Files

| File | What it covers |
|---|---|
| `00-overview.md` | This file: scope, sources, the tracked set, how to use the set. |
| `01-conformance-rules.md` | When a PEP is an obligation, status handling, superseded and rejected PEPs, the oracle rule, deviations, how an obligation becomes a test. |
| `02-language-and-compiler.md` | The language, parser, compiler and VM PEPs (group L). |
| `03-imports-and-modules.md` | The import system, module model and startup PEPs (group I). |
| `04-runtime-and-stdlib.md` | The runtime, builtins, typing and stdlib PEPs (group R). |
| `05-building-and-testing.md` | The standards gpython is built and tested to (group B) and the test-oracle rule. |
| `06-register.md` | The generated register: all 156 tracked PEPs with official metadata, group and disposition. |
| `07-not-applicable.md` | The PEPs recorded as not applicable, each with its reason. |
| `gen_register.py` | The generator that produces `06-register.md` from `peps.json`. |

## The tracked set

`06-register.md` holds **156** PEPs: the 140 numbers the existing spec tree and
the plan cite, plus 16 foundational PEPs the tree relies on without citing by
number:

- `0` and `1` - the PEP index and the PEP process (how the register is read).
- `8` and `257` - code style and docstring conventions (PEP 8 is the style the
  repo follows; 257 governs docstrings).
- `263`, `3120`, `3131` - source encodings and identifiers (the 3.15 default
  encoding rests on them; PEP 686 changes the default, not the coding cookie).
- `328`, `338`, `366` - absolute and relative imports, running a module as a
  script, and the explicit relative import rule for `__main__`.
- `399` - pure Python and C accelerator compatibility: an accelerator must not
  change observable behaviour, so gpython implements the pure-Python semantics
  once and needs no accelerator.
- `387` - the backwards-compatibility policy (how CPython marks deprecations).
- `435` - `enum`, the first stdlib module whose behaviour depends on a PEP.
- `442` - safe object finalization (the 3.4 GC rule gpython inherits).
- `451` - `ModuleSpec`, the type the 3.15 import pipeline is built on.
- `509` - the private dict version, recorded because PEP 699 removes it.

No PEP cited anywhere in the tree is left out of the register.

## How to use this set

- **Before implementing a feature**, find its PEP in `06-register.md`. If its
  status is Final or Accepted and its group is L, I or R, the behaviour is
  required unless a deviation is recorded. Read the requirement row in the
  group file for the parts the existing specs do not cover.
- **Before writing a test**, read `01-conformance-rules.md`. The oracle is
  CPython 3.15.2's measured behaviour, not the PEP's prose where the two differ.
- **Before reporting a phase done**, check that every PEP the phase claims
  appears in the register with its disposition, and that any PEP without code
  is listed as open in the plan.
- **When adding a PEP**, add it to `gen_register.py`'s group assignment, add
  its requirement row to the group file, re-run the generator, and update the
  table row in `specs/README.md` only if a whole file is added.

## Recorded limits

- The register is a snapshot. The index changes when PEPs are created, change
  status, or change version; the retrieval date and the sha256 above pin the
  snapshot. Re-run `gen_register.py` to move it forward.
- The register classifies PEPs by group for this project only. It is not the
  official topic classification; the `topic` field of the index is not used
  because most PEPs the project needs have an empty topic.
- A PEP with status Active, Draft, Deferred or Provisional is not a gpython
  requirement. Where one is listed, its disposition says so.
