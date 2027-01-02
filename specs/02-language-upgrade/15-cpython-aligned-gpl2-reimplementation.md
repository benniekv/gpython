# 15 - CPython-Aligned GPL-2.0 Reimplementation

## Overview

The person's directive of 2027-01-01: reimplement every previous BSD-licensed Go file
with newer GPL-2.0-licensed Go code that is more aligned with the equivalent CPython
3.15.2 component. The research is recorded here; the 126 legacy Go files are replaced,
file by file, by new GPL-2.0-only files, never by editing a BSD header in place.

This specification is the contract for Part L (phases 104 to 114) of
`IMPLEMENTATION_PLAN.md`. Part L was added to the plan in commit `dd4b1f6` and points
at this file. Where a path or a count in the plan disagrees with this file, this file
is the measured source and the plan is corrected in a later documentation commit (this
specification does not edit the plan).

**Measured starting point** (all counts pinned to git HEAD; see Sources):

- **126 legacy Go files** carry the old `Copyright 2015/2018/2019/2022/2023 The
  go-python Authors` + `BSD-style license` header, **66,521 lines** in total.
- Header years: 2018 = 100 files, 2019 = 1, 2022 = 21, 2023 = 4.
- **32 of the 126 files exceed the 500-line rule** (largest: `compile_data_test.go`
  5,711; `y.go` 3,864; `eval.go` 3,821; `compile.go` 3,772; `string.go` 2,981).
- **619 Go files at HEAD `dd4b1f6`** carry `Copyright 2026` and the same BSD header
  (a working-tree grep gave 622 while another agent was editing the tree). They are
  not part of the 126 and are not migrated by phases 104 to 114.
- Across all tracked files at HEAD, **204 files** match the old-header regular
  expression: 126 `.go`, 73 `.py` scripts/tests, `internal/parser/grammar.y`,
  a golden `.jsonl`, and text references in two specs and the Makefile template.
- The repository root `LICENSE` is the 23-line BSD-3-Clause text, `Copyright (c)2015
  The go-python Authors`. There is no `LICENSE.GPL-2.0`, no `COPYING`, and no SPDX
  identifier anywhere in the project's own Go files (measured `grep`).
- CPython 3.15.2 source oracle: `/home/bennie/.hermes/cache/scratch/cpy315/cpython-3.15.2`
  (extracted from `cpython-3.15.2.tgz`; `Include/patchlevel.h:30` reads
  `#define PY_VERSION "3.15.2"`). Every CPython line count and source citation below
  was measured there with `wc -l` and `grep`.
- The host also has CPython 3.15.3 at
  `/home/linuxbrew/.linuxbrew/Cellar/python@3.15/3.15.3` (interpreter, headers and
  `lib/python3.15`; no C sources). Phase 0 of the plan records that this host's
  runtime oracle is 3.15.3, not 3.15.2.

## Sources

| Method | Used for |
|---|---|
| `git grep -lE 'Copyright (2015\|2018\|2019\|2022\|2023) The go' HEAD -- '*.go'` | The 126-file legacy list (HEAD `dd4b1f6`, also `f7c9703` for these paths) |
| `git show HEAD:<path> \| wc -l` / `wc -l` on the checkout | Go line counts (HEAD is authoritative; the working tree changed during research) |
| `wc -l` over the CPython 3.15.2 tree | CPython line counts in the inventory and component sections |
| `grep` for `typedef struct`, `PyErr_SetString`/`PyErr_Format`, `PyMethodDef`, `PyDoc_STRVAR` | Struct fields, error texts, method tables and docstrings in the component sections |
| `grep -n` over `IMPLEMENTATION_PLAN.md` phase State entries | Recorded deviations the reimplementation must preserve |
| `/home/bennie/.hermes/cache/scratch/cpy315/cpython-3.15.2/LICENSE` and repo `LICENSE` | Licence facts |
| `specs/03-c-modules/01-c-module-inventory.md` | CPython C-module inventory and Go-implemented module rows |
| `specs/01-module-system/01-import-pipeline.md`, `02-module-object-model.md`, `03-import-bytecodes.md`, `04-cpython-import-architecture.md` | Import and module-model component mapping |
| `specs/02-language-upgrade/05-code-gap-analysis.md`, `07-repository-guide.md`, `10-go-pegen-plan.md`, `11-go-concurrency.md`, `12-cpython-lib.md`, `13-cpython-tools.md`, `14-lib-embed.md` | Layout, dependency order, measured gaps, parser and Lib boundaries |
| `specs/04-cpython-testing/00-overview.md` and `data/` | CPython test-suite counterparts |
| Carried `Lib/` and `Grammar/` in the repository | Confirm which CPython modules are carried vs Go-implemented; measured `Lib/tokenize.py` 644 and `Lib/ast.py` 718 match CPython 3.15.2; `Lib/glob.py`, `Lib/string.py`, `Lib/tempfile.py`, `Lib/os.py` are absent because Go implements them |

**Baseline note.** During this research another agent was editing the working tree
(it had deleted `internal/stdlib/string/string.go` and added `Lib/string/` and
`internal/stdlib/string/*.go`; HEAD also advanced from `f7c9703` to `dd4b1f6`, the
Part L documentation commit). All 126-file inventory counts and line counts in this
file were taken from git HEAD / the clean tree at the start of research, and the
inventory is pinned to commit `dd4b1f6`. A phase landing must re-measure against its
own HEAD before touching a file.

## Part 1 - Licence plan

### 1.1 Current measured licence state

| Item | Measured state |
|---|---|
| Root `LICENSE` | 23 lines, BSD-3-Clause: `Copyright (c)2015 The go-python Authors. All rights reserved.` plus the three conditions and disclaimer. Required to remain while BSD files remain, because BSD-3-Clause requires retaining the notice and disclaimer in source redistributions. |
| Legacy Go files | 126 files, old header variants: `// Copyright 2018 The go-python Authors.  All rights reserved.` then `// Use of this source code is governed by a BSD-style` / `// license that can be found in the LICENSE file.` Years 2018 (100), 2019 (1), 2022 (21), 2023 (4). |
| 2026 Go files | 619 at HEAD, same BSD-style header with `Copyright 2026`. Out of scope of the 126; they stay BSD-3-Clause in phases 104-114. |
| Non-Go old-header files | 73 `.py`, `internal/parser/grammar.y`, `internal/parser/testdata/corpus_tokens_golden.jsonl`, and text references in 2 specs + the Makefile template. Out of scope of the 126 Go files; see section 1.4 and risks. |
| Existing licence text | No `LICENSE.GPL-2.0`, no `COPYING`, no SPDX tag in any project Go file. |
| CPython licence | `internal/gpytest/testdata/cpython/v3.15.2/LICENSE` is PSF-2.0; its table states Python 2.2 and above are GPL-compatible. It is not the project licence and is never edited. |
| Carried `Lib/` | CPython 3.15.2 source, PSF-2.0; never modified or relicensed. |

### 1.2 The exact per-file header for new GPL-2.0-only files

Settled 2027-01-02 (person answers to questions 1 and 2): the copyright line is
`Copyright 2027 The go-python Authors.  All rights reserved.` and the licence is
GPL-2.0-only **plus an LGPL licence compatible with GPL-2.0-only**, recorded below
as the `GPL-2.0-only OR LGPL-2.1-only` option. LGPL-2.1-only is the LGPL version
whose section 3 permits conversion to GPL version 2 (the FSF compatibility list
records LGPLv2.1 as compatible with GPLv2).

Every file created by a Part L phase carries this exact header, byte for byte, as
the first lines of the file, before any package comment, build tag, doc comment or
code, with one blank line after the notice:

```go
// SPDX-License-Identifier: GPL-2.0-only OR LGPL-2.1-only
// Copyright 2027 The go-python Authors.  All rights reserved.
//
// This program is free software; you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation; version 2 of the License.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License along
// with this program; if not, write to the Free Software Foundation, Inc.,
// 51 Franklin Street, Fifth Floor, Boston, MA 02110-1301 USA.
//
// Alternatively, this program may be used, copied, modified and
// distributed under the terms of the GNU Lesser General Public License
// version 2.1, which is compatible with GPL version 2: LGPL-2.1 section 3
// permits conversion to GPL version 2 or any later version.
//
// The full licence texts are in LICENSE.GPL-2.0 and LICENSE.LGPL-2.1 at the
// repository root.
```

The `OR` in the SPDX tag is the standard dual-licence expression for the person's
answer: the recipient may take the file under GPL-2.0-only or under LGPL-2.1-only
(the LGPL option is what keeps the new library code usable from code that cannot
take a GPL-2.0-only obligation). A single-licence variant without the LGPL lines
(`SPDX-License-Identifier: GPL-2.0-only`) stays valid for a file the person
explicitly excludes from the LGPL option; open question 9 in section 1.6 asks
whether the option covers every Part L file or only the library packages.

Rules for the header, each with a reason:

- The SPDX tag is line 1, and the LGPL alternative is in the same tag
  (`GPL-2.0-only OR LGPL-2.1-only`) so a machine licence scanner sees both
  options; there is no `GPL-2.0` (ambiguous), no `GPL-2.0-or-later` and no
  LGPL "or any later version" clause (the LGPL option is `LGPL-2.1-only`: the
  conversion wording in section 3 of LGPL-2.1 belongs to the LGPL text, not a
  later-version grant).
- The GPL notice says `version 2 of the License` without the FSF template's
  optional "or (at your option) any later version" clause. That removes any "or
  later" grant from the GPL option.
- The copyright line is `Copyright 2027 The go-python Authors.  All rights reserved.`
  (two spaces before `All`, matching the repository's existing house style). It is
  settled (section 1.6 question 1, answered 2027-01-02).
- The final lines point at `LICENSE.GPL-2.0` and `LICENSE.LGPL-2.1`, so the source
  distribution satisfies "You should have received a copy of the ... License".
- For a non-Go new file (a `.py` helper or shell script, if a phase creates one),
  use the same text with `#` comment prefixes and the same line order.
- **Never** change a BSD header in an existing file into this header. The old file
  is retired in the same change that adds the new GPL-2.0 file (`git rm` of the old
  path), and the ledger records the replacement.

For generated files the header is prepended by the generator/`make`, not typed by
hand: `make generate-arithmetic`, `make generate-stringer`, `make generate-grammar`
call `_add-license` after running the generator. Today `Makefile` lines 40-41 and
200-223 have one `LICENSE_HEADER` template that emits the BSD header and an
`_add-license` that looks only for a first line matching `^// Copyright`. Phase 104
adds a `LICENSE_HEADER_GPL` template with the exact header above, makes `_add-license`
accept an SPDX first line or a copyright first line, and selects the GPL template
per generated file when that file is in the GPL ledger. Generated Go files in the
legacy set are `internal/pytypes/arithmetic.go`, `internal/vm/stringer.go`,
`internal/symtable/stringer.go` and `internal/parser/y.go`; their generators must
emit (or `_add-license` must prepend) the GPL header only when the generated file is
migrated, never by editing the existing BSD header in place.

The seven commands that currently carry a `licenseHeader` constant (measured
`grep licenseHeader`: `cmd/freezemodule/freeze.go`, `cmd/genlibembed/main.go`,
`cmd/generate-re-casefix/format.go`, `cmd/generate-sre-constants/emit.go`,
`cmd/generate-stdlib-module-names/emit.go`, `cmd/generate-token/emit.go`,
`cmd/makeunicodedata/emit.go`) are 2026 BSD files. They keep their own BSD header;
a phase that migrates a generated output adds a GPL template branch in the generator
(or changes `_add-license` selection) without relicensing the generator source.

### 1.3 Where `LICENSE.GPL-2.0` and `COPYING` live

- `LICENSE.GPL-2.0` lives at the repository root: the complete, verbatim GNU General
  Public License version 2 text (the FSF canonical text), unmodified. The host has a
  reference copy at `/usr/share/licenses/spdx/GPL-2.0-only.txt` (117 lines, sha256
  `aaf135472f81c5b4a0dca9367e5bb5e9750032b5bebe5442b36e4c0a47430df3`) for comparison
  in phase 104; the person confirms the exact canonical copy to check in (formatting
  variants differ between distributions) and a test pins its sha256.
- `COPYING` lives at the repository root and is a byte-identical copy of
  `LICENSE.GPL-2.0` (`cmp LICENSE.GPL-2.0 COPYING` must succeed). GPL-2.0 tooling and
  distributors look for `COPYING` at the root; keeping both at the root satisfies
  both the SPDX/file-name convention and the GPL's "accompany the program" clause.
  If the person prefers a single file, use `COPYING.GPL-2.0` or a root `COPYING`
  pointer, and record the choice in phase 104; the plan's phase 104 permits
  "`LICENSE.GPL-2.0` or `COPYING.GPL-2.0`". The recommended default is both root
  files, identical.
- `LICENSE.LGPL-2.1` lives at the repository root: the complete, verbatim GNU Lesser
  General Public License version 2.1 text (the FSF canonical text), unmodified, with
  its sha256 pinned by the phase 104 test and a byte-identical `COPYING.LESSER` if
  the person prefers the LGPL's conventional file name (the recommended default is
  both root files, identical, mirroring `LICENSE.GPL-2.0`/`COPYING`). It exists
  because the settled answer to question 2 adds the `LGPL-2.1-only` option to the
  `GPL-2.0-only` licence.
- Neither file may live inside `Lib/`, `Grammar/`, `internal/gpytest/testdata/`, or
  any generated subtree; those trees are carried CPython material with their own
  licence (`internal/gpytest/testdata/cpython/v3.15.2/LICENSE`).
- The root `LICENSE` (BSD-3-Clause) **stays at the root, unchanged**, while any BSD
  file remains in the repository. It is not replaced or renamed by a GPL file.
  **Settled 2027-01-02 (question 4, option c):** when the last legacy BSD Go file is
  migrated (phase 114's ledger check proves it), the BSD `LICENSE` is archived into
  a `licences/` directory (recommended `licences/LICENSE.BSD-3-Clause`) in the same
  documentation commit, with a root `licences/README.md` naming the remaining BSD
  files (the `Copyright 2026` files) that the archived notice still covers.

### 1.4 The per-file migration rule and provenance ledger

**Rule.** A legacy file is migrated by reimplementing it as a new GPL-2.0-only file
with the header in section 1.2, not by editing the BSD header in place. The old BSD
file is retired in the same commit (`git rm`), never left beside its replacement.

Why: editing only the header would purport to relicense existing BSD code, which
this directive does not do; reimplementation creates a new work authored under
GPL-2.0-only. The old file remains accessible in git history, and the ledger records
the provenance.

**Provenance ledger.** Phase 104 creates
`specs/02-language-upgrade/15-provenance-ledger.tsv` (one row per legacy file) with
at least these columns:

`legacy_path`, `legacy_lines`, `legacy_sha256`, `legacy_year`, `phase`,
`cpython_components` (semicolon-separated paths), `new_paths` (after migration,
semicolon-separated), `code_commit`, `test_commit`, `notes`.

The 126-row table in Part 3 of this file is the initial ledger content; phase 104
promotes it to the TSV and adds a check (`make licence-check` or a Go test in a
small stdlib-only package, e.g. `internal/licence`) that:

1. lists every tracked `.go` file whose header matches the 2015-2023 BSD regex and
   asserts it is either in the legacy set (not yet migrated) or covered by a
   recorded exception;
2. asserts every file marked migrated carries the exact
   `GPL-2.0-only OR LGPL-2.1-only` header on its first lines and does not carry
   a BSD `Use of this source code...` line;
3. asserts a BSD header is never found on a file the ledger marks migrated (so a
   header-only edit fails the gate);
4. asserts each ledger row's `legacy_path` no longer exists once its phase is
   marked done, and each `new_paths` entry exists with the GPL header;
5. asserts `LICENSE.GPL-2.0` and `COPYING` exist, are byte-identical and match the
   recorded sha256, and `LICENSE` still matches its recorded BSD sha256.

The check is a test (commit it apart from production code; plan rule 3). It does not
modify files.

The ledger also records the adjacent non-Go legacy files (73 `.py` scripts/tests,
`internal/parser/grammar.y`, the golden `.jsonl` whose content quotes the header) as
"pending person decision"; phases 104-114 do not migrate them unless a phase needs
one to make a generated file's GPL header sound (phase 112 handles `grammar.y` for
`y.go`; see phase 112 and the open questions).

### 1.5 Mixed-distribution statement

The repository becomes a **mixed-licence distribution**:

- Each **GPL-2.0-only file** is licensed under GPL-2.0-only only. Its header and
  `LICENSE.GPL-2.0` govern it.
- Each **GPL-2.0-only OR LGPL-2.1-only file** (the settled default header in
  section 1.2) is offered under either licence at the recipient's option;
  `LICENSE.GPL-2.0` and `LICENSE.LGPL-2.1` carry both texts. The LGPL-2.1-only
  option is compatible with GPL-2.0-only, so a GPL-2.0-only consumer may take the
  file under GPL-2.0-only and an LGPL consumer may take it under LGPL-2.1-only.
- Each **BSD-3-Clause file** remains licensed under BSD-3-Clause. Its copyright
  notice, conditions and disclaimer stay in the file and in the root `LICENSE`.
- BSD-3-Clause is GPL-compatible (permissive). The GPL-2.0-only files and the BSD
  files may therefore be combined and distributed together. For the combined work
  as distributed, the GPL-2.0-only terms govern the GPL-covered files and the
  distribution as a whole must satisfy GPL-2.0 obligations (source availability,
  licence notice, no additional restrictions on the GPL files); the BSD-3-Clause
  terms continue to apply to the BSD files and their notices must be retained.
- A recipient may not treat a GPL-2.0-only file as BSD-licensed, and may not remove
  the GPL notice or the BSD notice. The licence of a file is the licence in that
  file's header; the presence of both `LICENSE` and `LICENSE.GPL-2.0` at the root
  tells the recipient the distribution is mixed.
- CPython source under `Lib/`, `Grammar/` and `internal/gpytest/testdata/cpython/`
  remains PSF-2.0 (its own `LICENSE` file); it is not relicensed by this directive.
  **Settled 2027-01-02 (question 5):** CPython-derived material stays PSF-2.0 until
  it is replaced too: the carried files above and every docstring and error text
  reproduced from CPython in a new Part L file carry a provenance ledger row with
  the CPython source file and line and are marked PSF-2.0 in the ledger (CPython's
  own `LICENSE` table records that Python 2.2 and above are GPL-compatible, so the
  combination is distributable). A later phase may replace those strings with
  non-CPython-derived wording; until then they are PSF-2.0, not GPL-2.0-only. No
  CPython C implementation code is copied: the new Go files are Go
  reimplementations from the reverse-engineered behaviour, names and texts.

### 1.6 What the person must decide or confirm

Settled questions (2027-01-02, person answers; numbering kept stable for references):

| # | Question | Settled answer |
|---|---|---|
| 1 | Authority and copyright line | `Copyright 2027 The go-python Authors.  All rights reserved.` (option a) |
| 2 | GPL variant | GPL-2.0-only (not "or later") plus an LGPL licence compatible with GPL-2.0-only: LGPL-2.1-only, recorded as the SPDX tag `GPL-2.0-only OR LGPL-2.1-only` in section 1.2 |
| 4 | BSD `LICENSE` retention | Option c: the root BSD `LICENSE` stays unchanged while any BSD file remains and is archived once the last of the 126 legacy Go files is migrated (a `licences/` directory or `LICENSE.BSD`; recorded in the phase 114 ledger); phases 104-114 cover only the 126 legacy files and the 619 `Copyright 2026` BSD Go files stay BSD for now |
| 5 | CPython docstrings and error texts | PSF-2.0 for files and text taken over from CPython (carried `Lib/`, `Grammar/`, `internal/gpytest/testdata/cpython/`, and the docstrings and error texts reproduced from CPython) until they are replaced too: those strings are recorded with a PSF-2.0 provenance row (source file and line) in the ledger, are not relicensed by Part L, and a later phase replaces them; no CPython C code is copied |
| 7 | Dead code | Option a: `internal/compile/legacy.go` ("Compile with python3.4 - not used any more") is retired without a GPL replacement in phase 111 |

Still open:

3. **Licence file layout.** Confirm root `LICENSE.GPL-2.0` plus byte-identical
   `COPYING` (recommended), or `COPYING.GPL-2.0`, and confirm which canonical GPL-2.0
   text/sha256 is checked in.
6. **Non-Go legacy files.** Decide whether the 73 `.py` files with the old header,
   `internal/parser/grammar.y` and the golden `.jsonl` are migrated in a follow-on
   licence phase. Phase 112 needs a decision on `grammar.y` to give the regenerated
   `y.go` a sound GPL provenance.
8. **Plan path corrections.** This file corrects the plan's CPython path names:
   3.15.2 has `Python/bltinmodule.c` (not `Modules/bltinmodule.c`),
   `Python/sysmodule.c` (not `Modules/sysmodule.c`) and `Python/marshal.c` (not
   `Modules/_marshal.c`); phase 110's `Python/opcode_targets` is
   `Python/opcode_targets.h`; phase 114 also names `cmd/tokcmp/corpus.go` which this
   ledger assigns to phase 112 (see phase 112/114 notes). These corrections are
   recorded in the docs commit `0e0067e`; confirm they stand.
9. **Scope of the LGPL-2.1-only option (follows from settled question 2).** Does the
   `OR LGPL-2.1-only` option cover every Part L file (the recommended default, one
   uniform header in section 1.2), or only the library packages (all new Part L
   packages except `cmd/`)? If only the library packages, name the excluded paths so
   the ledger can record which files use the single-licence `GPL-2.0-only` header.

## Part 2 - The alignment rule

"More aligned with the equivalent CPython 3.15.2 component" means the following
concrete rules, in priority order. Behaviour is the first gate: no phase changes
observable behaviour, and the existing tests, golden data and `make difftest` stay
the gate. Within that constraint, structure and naming must follow CPython.

### 2.1 One Go file per CPython component file where practical

A CPython component file maps to a Go file of the same component name (the task's
examples, extended with the measured 3.15.2 names):

| CPython 3.15.2 component | Go reimplementation file(s) |
|---|---|
| `Objects/object.c` | `object.go` |
| `Objects/typeobject.c` | `typeobject.go` (split into `typeobject.go`, `typeobject_new.go`, `typeobject_slots.go`, `typeobject_mro.go`, ... to stay under 500 lines) |
| `Objects/abstract.c` | `abstract.go` |
| `Objects/longobject.c` | `longobject.go` |
| `Objects/floatobject.c` | `floatobject.go` |
| `Objects/complexobject.c` | `complexobject.go` |
| `Objects/boolobject.c` | `boolobject.go` |
| `Objects/unicodeobject.c` / `unicode_format.c` | `unicodeobject.go` / `unicode_format.go` |
| `Objects/bytesobject.c` / `bytearrayobject.c` / `memoryobject.c` | `bytesobject.go` / `bytearrayobject.go` / `memoryobject.go` |
| `Objects/sliceobject.c` | `sliceobject.go` |
| `Objects/tupleobject.c` / `listobject.c` / `dictobject.c` / `setobject.c` / `rangeobject.c` | `tupleobject.go` / `listobject.go` / `dictobject.go` / `setobject.go` / `rangeobject.go` |
| `Objects/funcobject.c` / `methodobject.c` / `classobject.c` / `descrobject.c` / `cellobject.c` | `funcobject.go` / `methodobject.go` / `classobject.go` / `descrobject.go` / `cellobject.go` |
| `Objects/codeobject.c` / `frameobject.c` / `genobject.c` / `iterobject.c` | `codeobject.go` / `frameobject.go` / `genobject.go` / `iterobject.go` |
| `Python/traceback.c` / `getargs.c` | `traceback.go` / `getargs.go` |
| `Objects/moduleobject.c` | `moduleobject.go` |
| `Objects/exceptions.c` / `Python/errors.c` | `exceptions.go` / `errors.go` |
| `Python/ceval.c` / `Python/bytecodes.c` / `Python/bltinmodule.c` | `ceval.go` / `bytecodes.go` / `bltinmodule.go` |
| `Python/compile.c` / `Python/codegen.c` / `Python/assemble.c` / `Python/flowgraph.c` / `Python/symtable.c` | `compile_state.go` / `compile_codegen.go` / `compile_assemble.go` / `compile_flowgraph.go` / `symtable_core.go` |
| `Parser/tokenizer/*.c` / `Parser/lexer/*.c` | `tokenizer.go` / `lexer.go` (the hand-written scanner stays split into `scanner.go` etc. where it already is) |
| `Python/sysmodule.c` | `sysmodule.go` |
| `Modules/mathmodule.c` + `mathintegermodule.c` | `mathmodule.go` |
| `Modules/posixmodule.c` | `posixmodule.go` |
| `Modules/timemodule.c` | `timemodule.go` |
| `Modules/arraymodule.c` | `arraymodule.go` |
| `Python/marshal.c` | `marshal.go` |
| `Lib/glob.py` / `Lib/string/__init__.py` / `Lib/tempfile.py` | `glob.go` / `stringmodule.go` (or `string.go` under the package) / `tempfile.go` |

The concrete rule: a legacy Go file whose CPython component is `X.c` becomes one or
more Go files whose names are the `X` stem (`object.go`, `typeobject.go`,
`unicodeobject.go`, `ceval.go`, `compile_state.go`, `symtable_core.go`,
`sysmodule.go`, ...). When the component is too large for 500 lines, split by
component sub-topic using the CPython stem as a prefix (`typeobject_new.go`,
`unicodeobject_methods.go`, `ceval_dispatch.go`), never by inventing an unrelated
name. Package names and import paths stay as the layout in
`07-repository-guide.md` requires (`internal/pytypes` is the leaf; commands stay in
`cmd/`); the file names align, not the package boundaries.

### 2.2 CPython names for concepts, functions and struct fields

- **Struct fields:** use CPython's field names converted mechanically to Go
  camelCase: keep the CPython prefix, remove underscores, capitalise each following
  word. Measured examples: `ob_type` -> `obType`, `ob_refcnt` -> `obRefcnt`,
  `tp_name` -> `tpName`, `tp_basicsize` -> `tpBasicsize`, `tp_itemsize` ->
  `tpItemsize`, `tp_flags` -> `tpFlags`, `tp_doc` -> `tpDoc`, `tp_as_number` ->
  `tpAsNumber`, `long_value` -> `longValue`, `lv_tag` -> `lvTag`, `ob_fval` ->
  `obFval`, `ob_item` -> `obItem`, `co_argcount` -> `coArgcount`,
  `co_posonlyargcount` -> `coPosonlyargcount`, `f_lasti` -> `fLasti`,
  `tb_lineno` -> `tbLineno`, `ma_used` -> `maUsed`, `ste_symbols` -> `steSymbols`,
  `u_ste` -> `uSte`, `c_filename` -> `cFilename`, `func_globals` -> `funcGlobals`,
  `im_func` -> `imFunc`, `m_ml` -> `mMl`. Each field carries a doc comment naming
  the CPython field and source file when the mapping is not obvious.
- **Struct types:** use CPython's type names (`PyTypeObject`, `PyObject`,
  `PyVarObject`, `PyLongObject`, `PyASCIIObject`, `PyCompactUnicodeObject`,
  `PyUnicodeObject`, `PyDictObject`, `PySetObject`, `PyTupleObject`,
  `PyListObject`, `PyBytesObject`, `PyFloatObject`, `PyComplexObject`,
  `PySliceObject`, `PyFunctionObject`, `PyMethodObject`, `PyCFunctionObject`,
  `PyCellObject`, `PyCodeObject`, `PyFrameObject`, `PyTracebackObject`,
  `PyBaseExceptionObject`, ...). When a name collides with Go builtins or another
  package, prefix Go-idiomatically (for example `PyLongValue`, `PyComplex`), and
  document the CPython name in the type comment.
- **Functions and methods:** CPython's `PyObject_Repr`, `PyType_Ready`,
  `PyLong_FromString`, `PyUnicode_FromString`, `PyDict_GetItem`, `PyList_New`,
  `PyEval_EvalFrameDefault` map to Go exported names with the stuttering `Py`/`_Py`
  prefix dropped and the stem kept: `ObjectRepr`, `TypeReady`, `LongFromString`,
  `UnicodeFromString`, `DictGetItem`, `ListNew`, `EvalEvalFrameDefault` (or
  `EvalFrameDefault` where the package makes it unambiguous). Keep the existing Go
  names only where a recorded deviation or the public API requires them, and document
  the CPython counterpart. Unexported helpers start lowercase with the same stem.
- **Concepts:** use CPython's vocabulary in identifiers and comments: `tp_*` slots
  are slots (not "methods map"), `PyType_Ready` is readying, `ma_keys`/`ma_values`
  are the dict keys/values tables, `co_*` are code attributes, `ste_*` are symbol
  table entries, `f_*` are frame fields, `tok_state` is the tokenizer state,
  `Parser` is the pegen parser state, `compiler_unit` and `compiler` are the
  compiler state, `PyException_HEAD` is the exception head.

### 2.3 CPython's error texts and docstrings

- Every error message that CPython 3.15.2 produces is reproduced verbatim. This is
  measured per component from the CPython tree (`grep 'PyErr_SetString'` /
  `PyErr_Format` / `_PyCompile_Error` / `RAISE_SYNTAX_ERROR`), and the phase's new
  test asserts the text against a CPython-derived expectation. Examples already in
  the inventory: `Objects/longobject.c` "Python int too large to convert to C long",
  "Cannot convert negative int", "Exceeds the limit (%d digits) for integer string
  conversion..."; `Objects/unicodeobject.c` "string index out of range", "embedded
  null character", "unsupported error handler", "position %zd from error handler
  out of bounds"; `Objects/listobject.c` "pop from empty list", "pop index out of
  range", "list.index(x): x not in list", "list.remove(x): x not in list";
  `Objects/setobject.c` "pop from an empty set"; `Objects/dictobject.c`
  "popitem(): dictionary is empty"; `Modules/mathmodule.c` "math domain error",
  "math range error", "divide by zero", "-inf + inf in fsum";
  `Modules/timemodule.c` "year out of range", "month out of range",
  "day of month out of range", "hour out of range", "minute out of range",
  "seconds out of range", "Invalid format string", "unknown clock";
  `Modules/posixmodule.c` "path too long", "illegal environment variable name";
  `Python/ceval.c` "__import__ not found", "frame does not exist", "depth must be >= 0";
  `Python/compile.c` "too many statically nested blocks"; `Python/codegen.c`
  "'return' outside function", "'break' outside loop", "'continue' not properly in
  loop", "default 'except:' must be last", "keyword argument repeated: %U",
  "'yield' outside function", "'yield from' inside async function";
  `Python/symtable.c` "cannot assign to __debug__", "cannot delete __debug__";
  `Parser/pegen_errors.c` "unexpected EOF while parsing", "unindent does not match
  any outer indentation level", "inconsistent use of tabs and spaces in indentation",
  "too many levels of indentation", "invalid token", "unknown parsing error".
- Docstrings: reproduce CPython's docstrings (from `PyDoc_STRVAR` / the method
  tables in the component source) for the public functions/types/modules being
  reimplemented, including trailing newline conventions where they are part of the
  observable `__doc__`. Record the CPython file and line in the provenance ledger
  for each copied docstring block; the PSF-2.0 licence allows this and is
  GPL-compatible per CPython's LICENSE table, but the person must confirm (section
  1.6).
- Existing recorded deviations in `IMPLEMENTATION_PLAN.md` that intentionally avoid
  a CPython error text stay as recorded until a spec change says otherwise; they are
  listed per component in Part 4.

### 2.4 The boundary: what is not aligned

These are non-negotiable and override "alignment with CPython" where they clash:

1. **Bytecode is not CPython bytecode.** gpython's instruction set and opcode
   numbers are its own (plan phase 17: original 3.4 numbers kept, newer opcodes at
   gpython-owned numbers 149-174 and later additions; expanded `BINARY_*`/`INPLACE_*`
   set; `BINARY_OP` absent; `LIST_TO_TUPLE` retained; `SET_UPDATE` added;
   `FORMAT_VALUE` absent; no CPython adaptive specialisation). `ceval.go`,
   `bytecodes.go`, `opcodes.go` align on names, per-opcode semantics, stack effects
   and error texts, **not** on CPython 3.15 instruction numbers or bytecode layout.
   The compile/symtable golden data and the phase 18 recorded oracle drift stay as
   the plan records them.
2. **The production parser is pegen-generated from the carried `Grammar/`** (plan
   phases 87-92). `Grammar/python.gram`, `Grammar/Tokens` and
   `Grammar/metagrammar.gram` are carried CPython v3.15.2 files pinned by
   `TestCarriedGrammarSHA256` and are **never modified** by Part L. The generated
   `internal/parser/parser_gen.go` is not modified by the reimplementation
   (`go generate -run pegen` must leave it byte-identical). The legacy `lexer.go`,
   `y.go`, `grammar.y` stay as the goyacc oracle until phase 112 replaces/retires
   their BSD files; the goyacc grammar is the legacy 3.4 grammar, not CPython 3.15's
   `Parser/parser.c`.
3. **The carried `Lib/` tree stays unmodified.** Go-implemented stdlib modules live
   under `internal/stdlib/`; the carried `Lib/` does not contain them (measured:
   `Lib/glob.py`, `Lib/string.py`, `Lib/tempfile.py`, `Lib/os.py` are absent from
   the repository's carried tree while CPython 3.15.2 has `Lib/glob.py` 553,
   `Lib/string/__init__.py` 323, `Lib/tempfile.py` 1057, `Lib/os.py` 1217). Part L
   does not add Go replacements into `Lib/` or edit `Lib/`.
4. **Golden data is read-only.** `compile_data_test.go`, `symtable_data_test.go`,
   `grammar_data_test.go` and the scanner/token goldens under
   `internal/parser/testdata/` are CPython-generated oracles; never regenerate them
   with `-regen` from gpython. Any test-only reimplementation keeps the golden bytes
   untouched.
5. **Carried tools and generated strings.** `internal/importlib/` carried sources,
   `ast/Python-ast.go` if generated, `internal/parser/token_table_gen.go`,
   `internal/stdlib/sys/stdlib_module_names_gen.go`, the sre generated files and
   `embed.go` are not part of the 126 and are not changed by Part L.

### 2.5 How alignment is verified

Each phase adds (in the test commit) a CPython-alignment test for its component:

- A checked-in manifest (or a test table derived from the Part 3/4 tables) mapping
  each new Go file to its CPython component file(s), asserting the file exists, the
  GPL header is present and the expected CPython-named types/functions/fields exist
  (for example `Type` has `tpName`, `tpFlags`, `tpBase`, `tpMro` fields; `Code` has
  `coArgcount`/`coPosonlyargcount`; `Code` tests assert the exact CPython error
  strings).
- Error-text tests: every error string listed for that component in Part 4 is
  asserted from the Go implementation and compared with the CPython 3.15.2 oracle
  (the host 3.15.3 interpreter where the behavior is identical, or a recorded
  CPython-source expectation for C-only messages).
- Docstring tests for the public surface: `dir()`, `__doc__` and the module's method
  table match CPython 3.15.2 where the phase claims alignment.
- A negative check that no BSD old header remains in a migrated file and that the
  legacy path is gone.

Alignment tests are tests, not production code; they land in the test commit under
the two-commit rule.

## Part 3 - Complete legacy-BSD inventory

**Oracle path checked:** `/home/bennie/.hermes/cache/scratch/cpy315/cpython-3.15.2`
(CPython 3.15.2, `PY_VERSION "3.15.2"`). CPython line counts come from `wc -l` on
that tree. Legacy line counts come from git HEAD `dd4b1f6` (126 files, 66,521 lines;
the working tree was dirty during the research and is not used for counts).
`internal/stdlib/string/string.go` (107 lines) is present at HEAD and listed below
even though a concurrent working-tree edit had deleted it during the research.

### 3.1 Summary by phase

| Phase | Group | Legacy files | Legacy lines | CPython files (unique) | CPython lines (unique) |
|---|---|---|---|---|---|
| 104 | Licence groundwork | 0 | 0 | - | - |
| 105 | Object model core | 9 | 5870 | 11 | 34710 |
| 106 | Scalar types | 11 | 8545 | 19 | 41256 |
| 107 | Containers | 11 | 3791 | 14 | 24791 |
| 108 | Callables and execution state | 15 | 3808 | 26 | 32517 |
| 109 | Exceptions | 1 | 669 | 3 | 6895 |
| 110 | Evaluation loop | 7 | 5174 | 8 | 32526 |
| 111 | Compiler and symtable | 10 | 15141 | 10 | 21526 |
| 112 | Parser and AST | 20 | 12269 | 23 | 75299 |
| 113 | Legacy stdlib modules | 26 | 8719 | 27 | 68958 |
| 114 | Entry points, tools, repl, gpytest, examples | 16 | 2535 | 26 | 41711 |

Totals: **126 legacy files, 66,521 lines**; **10 phases (105-114) carry 126 files**;
phase 104 carries the licence groundwork and no legacy file. CPython component sets
overlap across phases where two legacy files map to the same CPython file; the
per-phase unique counts above de-duplicate within a phase, not across phases.

### 3.2 Complete per-file table (126 rows)

Column meanings: `Go lines` = `wc -l` at HEAD; `CPython 3.15.2 component(s)` =
measured CPython files with their `wc -l` in parentheses; `Role / note` = what the
legacy file is and the component correspondence.

| Phase | Legacy Go file | Go lines | CPython 3.15.2 component(s) | Role / note |
|---|---|---|---|---|
| 105 | `internal/pytypes/arithmetic.go` | 1462 | `Objects/abstract.c` (2961); `Objects/typeobject.c` (13173) | generated arithmetic/operator methods |
| 105 | `internal/pytypes/context.go` | 70 | `Include/pystate.h` (155); `Python/pystate.c` (3716); `Include/compile.h` (22) | Context, CompileMode/CompileOpts/CompileOut |
| 105 | `internal/pytypes/gen.go` | 285 | `Objects/abstract.c` (2961); `Objects/typeobject.c` (13173) | arithmetic.go generator |
| 105 | `internal/pytypes/internal.go` | 667 | `Objects/abstract.c` (2961); `Objects/object.c` (3526) | Go-side object/protocol helpers |
| 105 | `internal/pytypes/object.go` | 76 | `Objects/object.c` (3526); `Include/object.h` (804); `Include/cpython/object.h` (600) | PyObject protocol: Repr/Str/IsTrue/GetAttr |
| 105 | `internal/pytypes/py.go` | 1073 | `Include/Python.h` (153); `Include/object.h` (804); `Objects/object.c` (3526) | package-wide object/type globals |
| 105 | `internal/pytypes/py_test.go` | 15 | `Objects/object.c` (3526); `Lib/test/test_builtin.py` (3248) | gpytest runner for pytypes/tests |
| 105 | `internal/pytypes/type.go` | 2147 | `Objects/typeobject.c` (13173); `Include/cpython/object.h` (600) | PyTypeObject, type_new, PyType_Ready, MRO/slots |
| 105 | `internal/pytypes/type_test.go` | 75 | `Objects/typeobject.c` (13173); `Lib/test/test_descr.py` (6352) | type tests |
| 106 | `internal/pytypes/bigint.go` | 593 | `Objects/longobject.c` (7009); `Include/cpython/longintrepr.h` (150) | arbitrary-precision integers (math/big) |
| 106 | `internal/pytypes/bool.go` | 135 | `Objects/boolobject.c` (227) | bool type |
| 106 | `internal/pytypes/bytes.go` | 1915 | `Objects/bytesobject.c` (4099); `Include/cpython/bytesobject.h` (85) | bytes type and methods |
| 106 | `internal/pytypes/complex.go` | 396 | `Objects/complexobject.c` (1442); `Include/cpython/complexobject.h` (34) | complex type |
| 106 | `internal/pytypes/ellipsis.go` | 47 | `Objects/sliceobject.c` (713); `Include/sliceobject.h` (56) | Ellipsis singleton/type |
| 106 | `internal/pytypes/float.go` | 804 | `Objects/floatobject.c` (2224); `Include/cpython/floatobject.h` (27) | float type |
| 106 | `internal/pytypes/int.go` | 1264 | `Objects/longobject.c` (7009); `Include/longobject.h` (216) | int type; Int int64 plus BigInt promotion |
| 106 | `internal/pytypes/none.go` | 64 | `Objects/object.c` (3526) | None singleton/type |
| 106 | `internal/pytypes/slice.go` | 200 | `Objects/sliceobject.c` (713); `Include/cpython/sliceobject.h` (20) | slice type |
| 106 | `internal/pytypes/string.go` | 2981 | `Objects/unicodeobject.c` (15106); `Objects/unicode_format.c` (1114); `Include/cpython/unicodeobject.h` (781) | str type, methods, formatting |
| 106 | `internal/pytypes/string_test.go` | 146 | `Objects/unicodeobject.c` (15106); `Lib/test/string_tests.py` (1598); `Lib/test/test_str.py` (2829) | str tests |
| 107 | `internal/pyrange/range.go` | 322 | `Objects/rangeobject.c` (1384); `Include/rangeobject.h` (27) | range object/iterator |
| 107 | `internal/pyrange/range_repr110.go` | 43 | `Objects/rangeobject.c` (1384) | range repr (go1.10 tag) |
| 107 | `internal/pyrange/range_repr19.go` | 42 | `Objects/rangeobject.c` (1384) | range repr (!go1.10 tag) |
| 107 | `internal/pytypes/dict.go` | 493 | `Objects/dictobject.c` (8574); `Include/cpython/dictobject.h` (108) | dict/StringDict type and order |
| 107 | `internal/pytypes/dict_methods.go` | 428 | `Objects/dictobject.c` (8574) | dict methods and update helpers |
| 107 | `internal/pytypes/dict_test.go` | 200 | `Objects/dictobject.c` (8574); `Lib/test/test_dict.py` (2125) | dict/StringDict tests |
| 107 | `internal/pytypes/iterator.go` | 62 | `Objects/iterobject.c` (542); `Include/iterobject.h` (24) | iterator objects/callable_iterator |
| 107 | `internal/pytypes/list.go` | 813 | `Objects/listobject.c` (4335); `Include/cpython/listobject.h` (53) | list type and methods |
| 107 | `internal/pytypes/sequence.go` | 176 | `Objects/abstract.c` (2961) | PySequence_* protocol helpers |
| 107 | `internal/pytypes/set.go` | 923 | `Objects/setobject.c` (3218); `Include/cpython/setobject.h` (71) | set/frozenset type and methods |
| 107 | `internal/pytypes/tuple.go` | 289 | `Objects/tupleobject.c` (1325); `Include/cpython/tupleobject.h` (44) | tuple type |
| 108 | `internal/pyexec/generator.go` | 205 | `Objects/genobject.c` (2621); `Include/cpython/genobject.h` (56) | generator objects |
| 108 | `internal/pytypes/args.go` | 655 | `Python/getargs.c` (3006) | ParseTupleAndKeywords (PyArg_ParseTupleAndKeywords) |
| 108 | `internal/pytypes/args_test.go` | 328 | `Python/getargs.c` (3006); `Lib/test/test_capi/test_getargs.py` (1461) | argument parsing tests |
| 108 | `internal/pytypes/boundmethod.go` | 53 | `Objects/classobject.c` (533); `Include/cpython/classobject.h` (71) | bound method (PyMethodObject) |
| 108 | `internal/pytypes/cell.go` | 65 | `Objects/cellobject.c` (212); `Include/cpython/cellobject.h` (50) | cell object |
| 108 | `internal/pytypes/classmethod.go` | 76 | `Objects/funcobject.c` (2020); `Include/cpython/funcobject.h` (186) | classmethod descriptor |
| 108 | `internal/pytypes/code.go` | 301 | `Objects/codeobject.c` (3572); `Include/cpython/code.h` (331) | code object |
| 108 | `internal/pytypes/frame.go` | 446 | `Objects/frameobject.c` (2451); `Include/cpython/frameobject.h` (35); `Include/internal/pycore_frame.h` (61) | frame object and block stack |
| 108 | `internal/pytypes/function.go` | 401 | `Objects/funcobject.c` (2020); `Include/cpython/funcobject.h` (186) | function type and annotations |
| 108 | `internal/pytypes/method.go` | 333 | `Objects/methodobject.c` (578); `Include/methodobject.h` (146); `Include/cpython/methodobject.h` (66) | builtin method (PyCFunctionObject) |
| 108 | `internal/pytypes/module.go` | 448 | `Objects/moduleobject.c` (1833); `Include/moduleobject.h` (124) | module object model, ModuleImpl, frozen/inittab |
| 108 | `internal/pytypes/modulestore.go` | 97 | `Python/import.c` (5674); `Python/pystate.c` (3716) | ModuleStore registry and creation primitives |
| 108 | `internal/pytypes/property.go` | 203 | `Objects/descrobject.c` (2110); `Include/descrobject.h` (104) | property/getset descriptor |
| 108 | `internal/pytypes/staticmethod.go` | 70 | `Objects/funcobject.c` (2020); `Include/cpython/funcobject.h` (186) | staticmethod descriptor |
| 108 | `internal/pytypes/traceback.go` | 127 | `Python/traceback.c` (1479); `Include/cpython/traceback.h` (21) | traceback object |
| 109 | `internal/pytypes/exception.go` | 669 | `Objects/exceptions.c` (4658); `Python/errors.c` (2104); `Include/cpython/pyerrors.h` (133) | exception classes, groups, state |
| 110 | `internal/vm/builtin.go` | 109 | `Python/bltinmodule.c` (3596) | builtin eval/exec |
| 110 | `internal/vm/eval.go` | 3821 | `Python/ceval.c` (3769); `Python/bytecodes.c` (6691); `Python/generated_cases.c.h` (13246) | opcode dispatch loop |
| 110 | `internal/vm/jumptable.go` | 232 | `Python/ceval.c` (3769); `Python/generated_cases.c.h` (13246) | jump table dispatch |
| 110 | `internal/vm/opcodes.go` | 503 | `Include/opcode_ids.h` (266); `Include/internal/pycore_opcode_metadata.h` (2172); `Python/bytecodes.c` (6691) | OpCode constants and HAS_ARG helpers |
| 110 | `internal/vm/stringer.go` | 368 | `Include/internal/pycore_opcode_metadata.h` (2172); `Python/bytecodes.c` (6691) | generated String() for vmStatus/OpCode |
| 110 | `internal/vm/vm.go` | 46 | `Python/ceval.c` (3769); `Include/ceval.h` (145) | VM entry and frame evaluation |
| 110 | `internal/vm/vm_test.go` | 95 | `Python/ceval.c` (3769); `Lib/test/test_dis.py` (2641) | VM tests |
| 111 | `internal/compile/compile.go` | 3772 | `Python/compile.c` (1808); `Python/codegen.c` (6698); `Python/flowgraph.c` (4260) | AST-to-bytecode compiler |
| 111 | `internal/compile/compile_data_test.go` | 5711 | `Python/compile.c` (1808); `Lib/test/test_compile.py` (3055) | CPython-generated compile golden data |
| 111 | `internal/compile/compile_test.go` | 208 | `Python/compile.c` (1808); `Lib/test/test_compile.py` (3055) | compiler tests |
| 111 | `internal/compile/instructions.go` | 646 | `Python/assemble.c` (803); `Python/instruction_sequence.c` (490); `Include/internal/pycore_instruction_sequence.h` (84) | instruction sequence, labels, assembly, stack depth |
| 111 | `internal/compile/instructions_test.go` | 60 | `Python/assemble.c` (803); `Lib/test/test_compile.py` (3055) | instruction/assembler tests |
| 111 | `internal/compile/legacy.go` | 69 | `Python/compile.c` (1808) | dead 3.4 compile path; no 3.15 counterpart |
| 111 | `internal/symtable/stringer.go` | 57 | `Python/symtable.c` (3391) | generated String() for Scope/BlockType |
| 111 | `internal/symtable/symtable.go` | 1790 | `Python/symtable.c` (3391); `Include/internal/pycore_symtable.h` (209) | symbol table construction and scope analysis |
| 111 | `internal/symtable/symtable_data_test.go` | 2598 | `Python/symtable.c` (3391); `Lib/test/test_symtable.py` (728) | CPython-generated symtable golden data |
| 111 | `internal/symtable/symtable_test.go` | 230 | `Python/symtable.c` (3391); `Lib/test/test_symtable.py` (728) | symtable tests |
| 112 | `ast/ast.go` | 1385 | `Parser/Python.asdl` (154); `Python/Python-ast.c` (18527); `Include/internal/pycore_ast.h` (948) | AST node types from Python.asdl |
| 112 | `ast/dump.go` | 161 | `Lib/ast.py` (718); `Python/ast_unparse.c` (1035) | AST dump |
| 112 | `ast/dump_test.go` | 39 | `Lib/ast.py` (718); `Lib/test/test_ast/test_ast.py` (3879) | AST dump tests |
| 112 | `ast/walk.go` | 620 | `Lib/ast.py` (718) | AST walker (NodeVisitor/NodeTransformer) |
| 112 | `ast/walk_test.go` | 106 | `Lib/ast.py` (718); `Lib/test/test_ast/test_ast.py` (3879) | AST walk tests |
| 112 | `cmd/testparser/testparser.go` | 69 | `Parser/peg_api.c` (42); `Parser/parser.c` (39572) | parser test command |
| 112 | `cmd/tokcmp/corpus.go` | 125 | `Lib/tokenize.py` (644); `Lib/test/test_tokenize.py` (3495) | built-in token corpus |
| 112 | `cmd/tokcmp/main.go` | 497 | `Lib/tokenize.py` (644); `Parser/tokenizer/file_tokenizer.c` (487) | token comparison command |
| 112 | `internal/parser/grammar_data_test.go` | 334 | `Parser/parser.c` (39572); `Lib/test/test_grammar.py` (2068) | CPython-generated grammar golden data |
| 112 | `internal/parser/grammar_test.go` | 55 | `Parser/parser.c` (39572); `Lib/test/test_grammar.py` (2068) | grammar/goyacc tests |
| 112 | `internal/parser/lexer.go` | 2176 | `Parser/lexer/lexer.c` (1599); `Parser/tokenizer/file_tokenizer.c` (487) | goyacc oracle lexer (legacy 3.4 lexer) |
| 112 | `internal/parser/lexer_test.go` | 710 | `Parser/lexer/lexer.c` (1599); `Lib/test/test_tokenize.py` (3495) | oracle lexer tests |
| 112 | `internal/parser/parser.go` | 20 | `Parser/parser.c` (39572); `Parser/peg_api.c` (42) | go:generate directive for goyacc/pegen |
| 112 | `internal/parser/scanner.go` | 1002 | `Parser/tokenizer/file_tokenizer.c` (487); `Parser/tokenizer/helpers.c` (650); `Parser/tokenizer/string_tokenizer.c` (148); `Parser/tokenizer/readline_tokenizer.c` (131); `Parser/tokenizer/utf8_tokenizer.c` (55); `Parser/lexer/lexer.c` (1599) | production hand-written scanner |
| 112 | `internal/parser/scanner_api.go` | 95 | `Parser/token.c` (250); `Parser/tokenizer/tokenizer.h` (14) | exported scanner API |
| 112 | `internal/parser/scanner_test.go` | 409 | `Parser/tokenizer/file_tokenizer.c` (487); `Lib/test/test_tokenize.py` (3495) | scanner tests |
| 112 | `internal/parser/stringescape.go` | 147 | `Parser/string_parser.c` (339) | DecodeEscape (decode_unicode_with_escapes) |
| 112 | `internal/parser/stringescape_test.go` | 142 | `Parser/string_parser.c` (339); `Lib/test/test_string_literals.py` (356) | string escape tests |
| 112 | `internal/parser/tokens.go` | 313 | `Grammar/Tokens` (78); `Include/internal/pycore_token.h` (110) | token type definitions |
| 112 | `internal/parser/y.go` | 3864 | `Parser/parser.c` (39572); `Parser/peg_api.c` (42) | goyacc-generated oracle parser from grammar.y |
| 113 | `internal/stdlib/array/array.go` | 760 | `Modules/arraymodule.c` (3604) | array module |
| 113 | `internal/stdlib/array/array_test.go` | 15 | `Modules/arraymodule.c` (3604); `Lib/test/test_array.py` (1910) | array tests |
| 113 | `internal/stdlib/binascii/binascii_test.go` | 15 | `Modules/binascii.c` (2825); `Lib/test/test_binascii.py` (1642) | binascii tests (no legacy production file) |
| 113 | `internal/stdlib/builtin/builtin.go` | 1872 | `Python/bltinmodule.c` (3596) | builtins module globals and functions |
| 113 | `internal/stdlib/builtin/builtin_test.go` | 15 | `Python/bltinmodule.c` (3596); `Lib/test/test_builtin.py` (3248) | builtins tests |
| 113 | `internal/stdlib/builtin/call_iterator.go` | 55 | `Objects/iterobject.c` (542) | callable_iterator |
| 113 | `internal/stdlib/builtin/enumerate.go` | 92 | `Objects/enumobject.c` (574) | enumerate object |
| 113 | `internal/stdlib/builtin/filter.go` | 76 | `Python/bltinmodule.c` (3596) | filter object |
| 113 | `internal/stdlib/builtin/map.go` | 64 | `Python/bltinmodule.c` (3596) | map object |
| 113 | `internal/stdlib/builtin/zip.go` | 70 | `Python/bltinmodule.c` (3596) | zip object |
| 113 | `internal/stdlib/glob/glob.go` | 64 | `Lib/glob.py` (553) | glob module (pure Python in CPython) |
| 113 | `internal/stdlib/glob/glob_test.go` | 15 | `Lib/glob.py` (553); `Lib/test/test_glob.py` (487) | glob tests |
| 113 | `internal/stdlib/marshal/marshal.go` | 626 | `Python/marshal.c` (2223) | marshal module and .pyc reader |
| 113 | `internal/stdlib/math/math.go` | 1358 | `Modules/mathmodule.c` (3132); `Modules/mathintegermodule.c` (1297) | math module |
| 113 | `internal/stdlib/math/math_test.go` | 15 | `Modules/mathmodule.c` (3132); `Lib/test/test_math.py` (2855) | math tests |
| 113 | `internal/stdlib/os/os.go` | 489 | `Modules/posixmodule.c` (19130); `Lib/os.py` (1217) | os module (POSIX surface) |
| 113 | `internal/stdlib/os/os_test.go` | 15 | `Modules/posixmodule.c` (19130); `Lib/test/test_os/__init__.py` (6) | os tests |
| 113 | `internal/stdlib/stdlib.go` | 391 | `Python/pylifecycle.c` (4018); `Modules/config.c.in` (65) | stdlib bootstrap registration and Context wiring |
| 113 | `internal/stdlib/stdlib_test.go` | 135 | `Python/pylifecycle.c` (4018); `Lib/test/test_sys.py` (2512) | stdlib registration tests |
| 113 | `internal/stdlib/string/string.go` | 107 | `Lib/string/__init__.py` (323) | string module (pure Python in CPython) |
| 113 | `internal/stdlib/string/string_test.go` | 15 | `Lib/string/__init__.py` (323); `Lib/test/string_tests.py` (1598) | string tests |
| 113 | `internal/stdlib/sys/sys.go` | 1031 | `Python/sysmodule.c` (4752) | sys module |
| 113 | `internal/stdlib/tempfile/tempfile.go` | 281 | `Lib/tempfile.py` (1057) | tempfile module (pure Python in CPython) |
| 113 | `internal/stdlib/tempfile/tempfile_test.go` | 15 | `Lib/tempfile.py` (1057); `Lib/test/test_tempfile.py` (2144) | tempfile tests |
| 113 | `internal/stdlib/time/time.go` | 1113 | `Modules/timemodule.c` (2407) | time module |
| 113 | `internal/stdlib/time/time_test.go` | 15 | `Modules/timemodule.c` (2407); `Lib/test/test_time.py` (1241) | time tests |
| 114 | `cmd/gpython/main.go` | 143 | `Programs/python.c` (17); `Modules/main.c` (893) | gpython binary entry point |
| 114 | `cmd/gpython/main_test.go` | 62 | `Modules/main.c` (893); `Lib/test/test_cmd_line.py` (1460) | binary tests |
| 114 | `cmd/gpython/version.go` | 11 | `Python/getversion.c` (34); `Include/patchlevel.h` (64) | version string |
| 114 | `cmd/web/main.go` | 99 | `Programs/python.c` (17); `Tools/wasm/wasi.py` (5) | wasm web REPL (no direct CPython source component) |
| 114 | `examples/embedding/main.go` | 55 | `Programs/_testembed.c` (3245) | embedding example |
| 114 | `examples/embedding/main_test.go` | 15 | `Programs/_testembed.c` (3245) | embedding example test |
| 114 | `examples/embedding/mylib.module.go` | 176 | `Modules/xxmodule.c` (414) | example extension module |
| 114 | `examples/multi-context/main.go` | 141 | `Programs/_testembed.c` (3245) | multi-context example |
| 114 | `internal/gpytest/runtests.go` | 298 | `Lib/test/libregrtest/main.py` (796); `Lib/unittest/main.py` (280) | Go golden test harness |
| 114 | `internal/gpytest/runtests_test.go` | 33 | `Lib/test/libregrtest/main.py` (796); `Lib/unittest/main.py` (280) | harness tests |
| 114 | `internal/importbootstrap/import.go` | 477 | `Python/import.c` (5674); `Python/importdl.c` (528); `Lib/importlib/_bootstrap.py` (1553); `Lib/importlib/_bootstrap_external.py` (1591) | Go import pipeline |
| 114 | `internal/pyio/file.go` | 60 | `Modules/_io/_iomodule.c` (747); `Modules/_io/fileio.c` (1349); `Modules/_io/bufferedio.c` (2788); `Modules/_io/textio.c` (3548) | compat facade over Go _io stack |
| 114 | `internal/python/run.go` | 417 | `Python/pylifecycle.c` (4018); `Python/initconfig.c` (5033); `Python/pathconfig.c` (477); `Modules/main.c` (893) | startup, sys.path discovery, run helpers |
| 114 | `internal/pyutil/util.go` | 239 | `Objects/abstract.c` (2961); `Objects/object.c` (3526) | GetLen/GetInt/LoadTuple/LoadAttr helpers |
| 114 | `internal/repl/cli/cli.go` | 161 | `Lib/code.py` (396); `Lib/_pyrepl/console.py` (295) | CLI REPL |
| 114 | `internal/repl/repl.go` | 148 | `Lib/code.py` (396); `Lib/_pyrepl/__init__.py` (19) | REPL core |

### 3.3 Adjacent legacy non-Go files (pending person decision)

Measured `git grep -lE 'Copyright (2015|2018|2019|2022|2023) The go' HEAD` gives
204 files: the 126 Go files above plus:

- **73 `.py` files** with the old BSD header (examples and test scripts under
  `internal/vm/tests/`, `examples/`, `internal/gpytest/testdata/`, the
  `make_*_test.py` scripts under `internal/parser`, `internal/compile`,
  `internal/symtable`, `internal/gpytest/gen/`, and `internal/stdlib/math/tests/`).
- **`internal/parser/grammar.y`** (the goyacc grammar input carrying the old header;
  its generated `y.go` is in the 126). Phase 112 must handle this input's provenance
  for `y.go`'s GPL header.
- **`internal/parser/testdata/corpus_tokens_golden.jsonl`** (golden data whose
  content quotes the header; treated as data, never edited).
- Text references in `specs/02-language-upgrade/04-code-style-and-testing.md`,
  `specs/02-language-upgrade/07-repository-guide.md`, and the Makefile's
  `LICENSE_HEADER` template line (not file headers).

These are recorded in the phase 104 ledger as "pending person decision" and are not
migrated by phases 104-114 unless the person opts in (open question 6). The Makefile
and generator header templates are tooling changed by phase 104 without relicensing
the 2026 BSD tool sources.

## Part 4 - Component mapping and measured gaps

Each subsection lists the CPython 3.15.2 layout (files, line counts, key structs,
key functions, error texts), the current Go stand-in (legacy files and line counts),
and the measured gap including the deviations recorded in `IMPLEMENTATION_PLAN.md`
that the phase must preserve (or fix only with a spec change).

### 4.1 Object model core - phase 105

**CPython layout.** `Include/object.h` (804) defines `struct _object` (`ob_refcnt`,
`ob_type` in the non-free-threaded build) and `PyVarObject` (`ob_base`, `ob_size`)
(lines 127-179). `Include/cpython/object.h` (600) defines `PyTypeObject` (line 148)
with the slots `tp_name`, `tp_basicsize`, `tp_itemsize`, `tp_dealloc`,
`tp_vectorcall_offset`, `tp_getattr`, `tp_setattr`, `tp_as_async`, `tp_repr`,
`tp_as_number`, `tp_as_sequence`, `tp_as_mapping`, `tp_hash`, `tp_call`, `tp_str`,
`tp_getattro`, `tp_setattro`, `tp_as_buffer`, `tp_flags`, `tp_doc`, `tp_traverse`,
`tp_clear`, `tp_richcompare`, `tp_weaklistoffset`, `tp_iter`, `tp_iternext`,
`tp_methods`, `tp_members`, `tp_getset`, `tp_base`, `tp_dict`, `tp_descr_get`,
`tp_descr_set`, `tp_dictoffset`, `tp_init`, `tp_alloc`, `tp_new`, `tp_free`,
`tp_is_gc`, `tp_bases`, `tp_mro`, `tp_cache`, `tp_subclasses`, `tp_weaklist`,
`tp_del`, `tp_version_tag`, `tp_finalize`, `tp_vectorcall`. `Objects/object.c`
(3,526) holds `_PyNone_Type` (line 2359), `_PyNotImplemented_Type` (2459),
`Py_Is*`, `PyObject_Print`, `PyRefTracer_SetTracer`; `Objects/typeobject.c` (13,173)
holds `PyType_Type`, `type_new`, `PyType_Ready`, slot lookup/update and MRO;
`Objects/abstract.c` (2,961) holds the number/sequence/mapping protocol
(`PyNumber_*`, `PySequence_*`, `PyObject_GetItem`, ...); `Include/Python.h` (153).

**Current Go.** `internal/pytypes/object.go` (76; `ObjectGetAttr`, `ObjectRepr`,
`ObjectIsTrue`, `ObjectIsSequence`), `type.go` (2,147; `Type` struct with
`ObjectType`, `Name`, `Module`, `Doc`, `Base`, `Dict StringDict`, `Bases`, `Mro`,
`New`, `Init`, `Flags`, `Qualname`, `TupleVal`, `DictVal`, `StrVal`, `IntVal`; the
CPython `tp_*` field list is present only as a comment at lines 127-207),
`internal.go` (667), `py.go` (1,073), `context.go` (70),
`internal/pytypes/gen.go` (285) and generated `arithmetic.go` (1,462), `pyutil/util.go`
is phase 114; tests `type_test.go` (75), `py_test.go` (15).

**Measured gap.** (a) `Type` is a Go struct with Go callbacks (`NewFunc`, `InitFunc`)
rather than CPython's `PyTypeObject` slot table; the `tp_*` fields are commented out
and there are no `PyNumberMethods`/`PySequenceMethods`/`PyMappingMethods`/
`PyBufferProcs`/`PyAsyncMethods` suite structs; operator methods exist as Go
`M__add__` methods generated by `gen.go` into `arithmetic.go` and registered in
`Dict`, not as slot dispatch in `abstract.c`/`typeobject.c`. (b) No `tp_traverse`,
`tp_clear`, `tp_weaklist*`, `tp_finalize`, `tp_version_tag`/type cache (Go GC
replaces refcounting; weakref is a phase 74 concern). (c) Attribute lookup is the
Go `StringDict` + `M__getattr__` model; `__slots__` is a recorded FIXME. (d) Naming diverges (`ObjectType`, `Dict`, `Ready` vs CPython's `PyType_Ready`); `arithmetic.go` is generated
by `gen.go` with Go method names. **Recorded deviations to preserve:** the `Type`
instance model and the `__slots__` FIXME (plan phase 105), the phase 55/56 metaclass
and class-ops behaviour, the phase 61 big-int hash FIXME (`hash.go`), and every
phase 1-22/24-37 deviation listed in the plan (for example phase 17 bytecode, phase
18 `CALL_KW` stack shape, phase 5/6 codec limits, phase 23 hidden fast locals).
`gen.go`/`arithmetic.go` splitting must follow the 500-line rule including generator
output.

### 4.2 Scalar types - phase 106

**CPython layout.** `Objects/longobject.c` (7,009): `_PyLongValue` (`lv_tag`,
`ob_digit[1]`), `struct _longobject { PyObject_HEAD; _PyLongValue long_value; }`
(`Include/cpython/longintrepr.h`), `PyLong_FromString`, `_PyLong_New`,
long arithmetic, errors "Python int too large to convert to C long"/"C int"/
"C ssize_t"/"C size_t", "Cannot convert negative int", "Exceeds the limit (%d
digits) for integer string conversion: ..." and `_MAX_STR_DIGITS_ERROR_FMT_TO_STR`.
`Objects/floatobject.c` (2,224): `PyFloatObject {ob_fval}`, `PyFloat_FromDouble`,
`PyFloat_AsDouble`, packing helpers. `Objects/complexobject.c` (1,442): `Py_complex
{real, imag}`, `PyComplexObject {cval}`, `_Py_c_sum`/`_Py_c_diff`/`_Py_c_prod`/
`_Py_c_quot`/`_Py_c_pow`. `Objects/boolobject.c` (227). `Objects/unicodeobject.c`
(15,106): `PyASCIIObject {length, hash, state}`, `PyCompactUnicodeObject {_base,
utf8_length, utf8}`, `PyUnicodeObject {_base, data}`; `unicode_encode_utf8`,
`unicode_decode_utf8`, `raise_encode_exception`, error texts "string index out of
range", "embedded null character", "embedded null byte", "unsupported error
handler", "position %zd from error handler out of bounds", "character out of
range". `Objects/unicode_format.c` (1,114). `Objects/bytesobject.c` (4,099):
`PyBytesObject {ob_shash, ob_sval[1]}`; `Objects/bytearrayobject.c` (3,195);
`Objects/memoryobject.c` (3,737); `Objects/sliceobject.c` (713): `PySliceObject
{start, stop, step}` and `PyEllipsis_Type` (line 70). `None`/`NotImplemented` live
in `Objects/object.c` (`_PyNone_Type` 2359, `_PyNotImplemented_Type` 2459).

**Current Go.** `int.go` (1,264; `type Int int64`, `IntNew`, `IntFromString`,
`CantConvert`), `bigint.go` (593; `type BigInt big.Int`, `BigIntCheckExact`,
`overflowError`/`overflowErrorGo`/`overflowErrorFloat`/`expectingBigInt`, FIXME
"should be checking subclasses"), `float.go` (804; `type Float float64`),
`complex.go` (396; `type Complex complex128`), `bool.go` (135), `string.go` (2,981;
`type String string`, `StringEscape`, all methods), `bytes.go` (1,915; `type Bytes
[]byte`), `none.go` (64), `ellipsis.go` (47), `slice.go` (200), `string_test.go`
(146). `bytearray.go` and `memoryview.go` are 2026 files, not in the 126, named in
phase 106's title as alignment targets.

**Measured gap.** (a) CPython has one arbitrary-precision `PyLongObject`; Go splits
users into `Int int64` and `*BigInt` with promotion and separate error variables,
and `BigIntCheck` has a subclass FIXME. (b) CPython strings are PEP 393 compact
ASCII/1-/2-/4-byte kind objects with `length`, `hash` and state bits; Go `String` is
a UTF-8 Go string with no kind/compact/ascii state and no `PyASCIIObject` fields.
(c) CPython bytes has `ob_shash`/`ob_sval` and a buffer protocol; Go is a byte slice.
(d) The documented phase deviations must be preserved: phase 5 `encode` handles
UTF-8/ASCII/latin-1 only and raises `LookupError` otherwise; phase 6 `bytes.decode`
accepts only UTF-8/ASCII/latin-1; phase 7 unbound calls through the type
(`int.bit_count(5)`) have recorded deviations; phase 5 `maketrans` returns a
code-point indexed sequence, not a dict with integer keys (phase 8 dict key types);
`float_repr.go` (2026) already fixed CPython spelling of `-0.0`. `memoryview` is
still minimal.

### 4.3 Container types - phase 107

**CPython layout.** `Objects/tupleobject.c` (1,325): `PyTupleObject {ob_hash,
ob_item[1]}`. `Objects/listobject.c` (4,335): `PyListObject {ob_item, allocated}`;
errors "expected a list", "pop from empty list", "pop index out of range", "list
modified during sort", "list.index(x): x not in list", "list.remove(x): x not in
list". `Objects/dictobject.c` (8,574): `PyDictObject {ma_used, _ma_watcher_tag,
ma_keys, ma_values}`, `PyDictKeysObject`, `PyDictValues`, `PyFrozenDict_Type`
(error at line 2729 "frozendict object does ...", "popitem(): dictionary is
empty"); `Objects/odictobject.c` (2,383) is the OrderedDict C type. `Objects/
setobject.c` (3,218): `setentry {key, hash}`, `PySetObject {fill, used, mask,
table, smalltable, ...}`, error "pop from an empty set". `Objects/rangeobject.c`
(1,384). `Python/hamt.c` (2,897) backs frozendict; phase 34 added frozendict in a
2026 file.

**Current Go.** `tuple.go` (289), `list.go` (813; `type List struct { Items []Object
}`), `dict.go` (493; `StringDict` is `struct { data *stringDictData }` with
`stringDictData {values map[string]Object, order []dictEntry, stringKeyOnly bool}`
and `DictItem`), `dict_methods.go` (428), `set.go` (923; "FIXME preliminary
implementation only"; `setKeyOf` builds string keys and accepts unhashable values),
`sequence.go` (176), `iterator.go` (62), `internal/pyrange/range.go` (322) plus
`range_repr110.go` (43) / `range_repr19.go` (42), `dict_test.go` (200).

**Measured gap.** (a) Dict is an insertion-ordered Go map plus order slice: matches
CPython 3.7+ iteration order (phase 2), but not CPython 3.15's `ma_keys`/`ma_values`
split, compact key/value tables, watcher tag, version tag or frozendict/odict C
implementation (2026 `dict_objects.go`/`dict_subclass.go`/`frozendict.go` are
separate files). `StringDict` is still string-keyed for Go fast paths with a
`stringKeyOnly` flag for `os.environ`; phase 8 recorded: StringDict keys are strings
only, so `fromkeys` and update paths have recorded deviations. (b) Set stores
elements in a Go map keyed by `setKeyOf` (reflection/recursive key strings), not
Python hash+equality; recorded phase 9 deviation: elements such as `1` and `1.0` are
distinct, unhashable lists are accepted, and the method lookups inherit it. (c)
Tuple one-element repr is `"(1)"` instead of `"(1,)"` (recorded in phases 3/8); list
keyword-argument rejection wording deviates (phase 8). (d) Range repr is split by
old Go build tags (`range_repr110.go`/`range_repr19.go`); CPython has one
`rangeobject.c` and no build-tag split. **Preserve** the phase 2 insertion-order
behaviour, phase 8 StringDict deviations, phase 9 set deviations and phase 34/55/56
frozendict/collection behaviour.

### 4.4 Callables and execution state - phase 108

**CPython layout.** `Objects/funcobject.c` (2,020): `PyFunctionObject` with
`_Py_COMMON_FIELDS(func_)` (`func_globals`, `func_builtins`, `func_name`,
`func_qualname`, `func_code`, `func_defaults`, `func_kwdefaults`, `func_closure`),
plus `func_doc`, `func_dict`, `func_weakreflist`, `func_module`, `func_annotations`,
`func_annotate`, `func_typeparams`, `vectorcall`, `func_version`;
`PyClassMethod_Type` (line 1684), `PyStaticMethod_Type` (1950).
`Objects/methodobject.c` (578): `PyCFunctionObject {m_ml, m_self, m_module,
m_weakreflist, vectorcall}`, `PyCMethodObject {mm_class}`.
`Objects/classobject.c` (533): `PyMethodObject {im_func, im_self, im_weakreflist,
vectorcall}`. `Objects/descrobject.c` (2,110): `PyProperty_Type` (2068).
`Objects/cellobject.c` (212): `PyCellObject {ob_ref}`. `Objects/codeobject.c`
(3,572) and `Include/cpython/code.h` (331): `_PyCode_DEF` with `co_name`,
`co_argcount`, `co_posonlyargcount`, `co_kwonlyargcount`, `co_nlocals`,
`co_stacksize`, `co_flags`, `co_firstlineno`, `co_consts`, `co_names`,
`co_localsplusnames`, location/line tables. `Objects/frameobject.c` (2,451) and
`Include/cpython/frameobject.h` (35), `Include/internal/pycore_frame.h` (61):
`PyFrameObject` and `_PyInterpreterFrame`. `Python/traceback.c` (1,479) and
`Include/cpython/traceback.h` (12): `struct _traceback {tb_next, tb_frame,
tb_lasti, tb_lineno}`. `Python/getargs.c` (3,006): `PyArg_ParseTuple`,
`PyArg_ParseTupleAndKeywords`, the format-string parser and its errors.
`Objects/genobject.c` (2,621) and `Include/cpython/genobject.h`: generator/coroutine
objects. `Objects/iterobject.c` (542): iterator objects and `callable_iterator`
(line 279). `Objects/moduleobject.c` (1,833) and `Include/moduleobject.h` (124):
`PyModuleObject`/`PyModuleDef`. `Include/pystate.h` (155) and `Python/pystate.c`
(3,716): interpreter/thread state and error indicator stack.

**Current Go.** `function.go` (401), `method.go` (333), `boundmethod.go` (53),
`classmethod.go` (76), `staticmethod.go` (70), `property.go` (203), `cell.go` (65),
`code.go` (301; `Code` has `Argcount`, `Kwonlyargcount`, `Posonlyargcount` with a
comment "CPython 3.15 calls this co_posonlyargcount. The 3.4 NewCode constructor does
not take it", `Nlocals`, `Stacksize`, `Flags`, `Code string`, `Consts`, `Names`,
`Varnames`, `Freevars`, `Cellvars`, `Lnotab string`, `HiddenVarnames`), `frame.go`
(446; `Frame {Context, Code, Builtins, Globals, Locals, Stack, LocalVars,
CellAndFreeVars, Yielded, Lasti, Blockstack, Block, Localsplus, Namespace,
extraLocals, SendIter, SendTarget, PendingException}`; many CPython `f_*` fields are
commented out), `traceback.go` (127), `args.go` (655), `args_test.go` (328),
`iterator.go` (62), `internal/pyexec/generator.go` (205), `module.go` (448;
`ModuleInfo`, `ModuleImpl`, `FrozenModuleEntry`, `InittabEntry`, `ModuleStore`),
`modulestore.go` (97). The spec adds `module.go` and `modulestore.go` to this phase
(the plan's phase 108 list omits them; they are the module object model and registry
from `Objects/moduleobject.c`/`Python/import.c`/`pystate.c`).

**Measured gap.** (a) `Code` carries 3.4 field names and a string `Lnotab`; CPython
3.15 has `co_posonlyargcount`, `co_qualname`, location tables and a different
constructor (the phase 2/3-era comments record the 3.4 marshal-format limitation).
(b) `Frame` is a Go struct with separate stacks and local slices plus phase 26/36
fields (`SendIter`, `SendTarget`, `PendingException`, `Namespace`, `extraLocals`)
instead of CPython's `_PyInterpreterFrame`/`f_*` layout; `FrameType` exposes only
`f_code`, `f_locals`, `f_globals` properties; phase 36 records `sys._getframe`
remains a `NotImplementedError` stub. (c) `args.go` implements a Go
`ParseTupleAndKeywords` (format characters `s`, `z`, `O`, `i`, ...) rather than
`getargs.c`'s state machine and error texts. (d) `module.go`/`modulestore.go` use
`ModuleImpl`/`ModuleInfo`/`ModuleStore` and Go registries, with
`FrozenModuleEntry`/`InittabEntry` explicitly mirroring CPython's `_frozen`/
`_inittab`; phase 10-16 recorded deviations (frozen table/inittab/file `findSpec`,
`__loader__`/`__name__` always-set, dir registration, no per-module locking, lazy
import type Go-only, virtual `__file__`) must be preserved. **Preserve** phase 23
hidden varnames, phase 26 coroutine contracts, phase 30 annotation contracts, phase
36 frame/locals proxy contracts, phase 37 grammar additions.

### 4.5 Exceptions - phase 109

**CPython layout.** `Objects/exceptions.c` (4,658) builds the hierarchy with
`SimpleExtendsException`/`ComplexExtendsException` (lines 658/692): BaseException,
Exception, TypeError, StopAsyncIteration, StopIteration, GeneratorExit, SystemExit,
BaseExceptionGroup (1758), KeyboardInterrupt, OSError (2492), EOFError, RuntimeError,
RecursionError, PythonFinalizationError, NotImplementedError, NameError (2640),
AttributeError (2774), SyntaxError (2976), LookupError, IndexError, KeyError
(3037), ValueError, UnicodeError, AssertionError, ArithmeticError,
FloatingPointError, OverflowError, ZeroDivisionError, SystemError, ReferenceError,
BufferError, Warning and the warning subclasses (UserWarning, DeprecationWarning,
PendingDeprecationWarning, SyntaxWarning, RuntimeWarning, FutureWarning,
ImportWarning, UnicodeWarning, BytesWarning, EncodingWarning, ResourceWarning).
`Include/cpython/pyerrors.h` (133): `PyBaseExceptionObject` (`PyException_HEAD`),
`PyBaseExceptionGroupObject {msg, excs, excs_str}`, `PySyntaxErrorObject {msg,
filename, lineno, offset, end_lineno, end_offset, text, print_file_and_line,
metadata}`, `PyImportErrorObject {msg, name, path, name_from}`, the Unicode error
object `{encoding, object, start, end, reason}`, `PySystemExitObject {code}`,
`PyOSErrorObject {myerrno, strerror, filename, filename2, winerror, written}`,
`PyStopIterationObject {value}`, `PyNameErrorObject {name}`,
`PyAttributeErrorObject {obj, name}`. `Python/errors.c` (2,104): `_PyErr_Restore`,
`_PyErr_SetObject`, `_PyErr_SetString`, `PyErr_Occurred`,
`PyErr_GivenExceptionMatches`, `_PyErr_NormalizeException`, `PyErr_Fetch`,
`PyErr_Clear`, `PyErr_GetExcInfo`, `PyErr_GetHandledException`, etc.

**Current Go.** `internal/pytypes/exception.go` (669): `Exception {Base *Type, Args
Object, Traceback Object, Context Object, Cause Object, SuppressContext bool, Dict
StringDict}`, `ExceptionInfo {Type *Type, Value Object, Traceback *Traceback}`,
`ExceptionNew`/`ExceptionNewf`, `MakeException`, `MakeSyntaxError`,
`ExceptionGivenMatches`, `IsException`, `M__getattr__`, `M__repr__`; the exception
types are `*Type` values built with `NewTypeFlags`; the 2026 `exceptiongroup.go`,
`exception_error.go`, `exception_init.go` hold later phases' work; `Builtin` tests
and specs assert the messages.

**Measured gap.** (a) One generic `Exception` struct stands in for CPython's
per-type structs (`PySyntaxErrorObject`, `PyOSErrorObject`, `PyImportErrorObject`,
`PyStopIterationObject`, ...); typed fields (`msg`, `filename`, `lineno`, `offset`,
`end_lineno`, `end_offset`, `text`, `metadata`, `excs_str`, `myerrno`, `strerror`,
`written`, `name_from`) are not present as fields; `M__getattr__` emulates them.
(b) The struct has `Base/Args/Traceback/Context/Cause/SuppressContext/Dict` and lacks
CPython's `notes`/`add_note` list (the 2026 `exceptiongroup.go` comment records
"exception notes (add_note/__notes__) are not implemented" as a deviation). (c) Go
uses errors-as-return-values and `ExceptionInfo`; there is no `errors.c`-style
error-indicator/thread-state API. (d) Phase 3 recorded deviations: `ExceptionGroup`
construction raises CPython's ValueError/TypeError texts, BaseExceptionGroup downcast,
`str(KeyError('k'))` quoting, `__traceback__`/`StopIteration.value` properties, and
the alias behaviour of `EnvironmentError`/`IOError`; phase 109 must keep every
exception message text in the specs unchanged. ExceptionGroup construction and
subgroup code lives partly in the 2026 `exceptiongroup.go`; phase 109 reimplements
`exception.go` in GPL-2.0 files (e.g. `exceptions.go`, split `exceptions_group.go`,
`errors.go`) without changing behaviour.

### 4.6 Evaluation loop and builtins - phases 110 and 113

**CPython layout.** `Python/ceval.c` (3,769): `_PyEval_EvalFrameDefault` (line
1242), frame evaluation, exception/generator unwinding, `__import__ not found`,
"frame does not exist", "depth must be >= 0". `Python/bytecodes.c` (6,691) defines
96 `inst(...)` instructions with stack effects and error texts;
`Python/generated_cases.c.h` (13,246; 235 `TARGET(` cases measured) is the generated
dispatch; `Python/opcode_targets.h` (1,295); `Include/opcode_ids.h` (266);
`Include/internal/pycore_opcode_metadata.h` (2,172); `Include/ceval.h` (145).
`Python/bltinmodule.c` (3,596): `builtin_methods` (line 3446) with
`__build_class__`, `__import__`, `__lazy_import__`, `abs`, `all`, `any`, `ascii`,
`bin`, `breakpoint`, `callable`, `chr`, `compile`, `delattr`, `dir`, `divmod`,
`eval`, `exec`, `format`, `getattr`, `globals`, `hasattr`, `hash`, `hex`, `id`,
`input`, `isinstance`, `issubclass`, `iter`, `aiter`, `len`, `locals`, `max`, `min`,
`next`, `anext`, `oct`, `ord`, `pow`, `print`, `repr`, `round`, `setattr`,
`sorted`, `sum`, `vars`; filter/map/zip types live here; error examples "locals must
be a mapping", "expected an AST". `Objects/iterobject.c` (542) has
`callable_iterator`; `Objects/enumobject.c` (574) has `enumerate`.

**Current Go.** `internal/vm/vm.go` (46), `eval.go` (3,821; one dispatch file with
`STACK_LEVEL`, `TOP`, `SECOND`, `DROP`, `PUSH`, `AddTraceback`, `SetException`),
`opcodes.go` (503; `OpCode byte`, `HAS_ARG`, `ImportNameArg`; header comment
"Opcodes from opcodes.h"), `jumptable.go` (232), `builtin.go` (109; eval/exec),
`stringer.go` (368, generated), `vm_test.go` (95). The builtins module is in phase 113:
`internal/stdlib/builtin/builtin.go` (1,872), `builtin_test.go` (15),
`call_iterator.go` (55), `enumerate.go` (92), `filter.go` (76), `map.go` (64),
`zip.go` (70).

**Measured gap.** (a) **Bytecode boundary:** gpython has its own opcode numbers and
instruction shapes (plan phase 17: 3.4 numbers kept, 149-174 and later additions,
expanded `BINARY_*`/`INPLACE_*`, no `BINARY_OP`, `LIST_TO_TUPLE` retained,
`SET_UPDATE` added, no `FORMAT_VALUE`, no CPython adaptive specialisation). The
reimplementation aligns semantics, names and error texts per opcode, not the
encoding; `generated_cases.c.h`/`bytecodes.c` are reference for behaviour only.
(b) `eval.go` is a monolithic Go switch rather than CPython's generated TARGET
computed-goto dispatch; phase 110 splits it by component sub-topic under 500 lines
(`ceval.go`, `ceval_dispatch.go`, ...). (c) `opcodes.go` comes from 3.4's
`opcodes.h`, not CPython 3.15's `opcode_ids.h`/metadata, by design. (d) Builtins:
Go registration uses `pytypes.RegisterModule`/`ModuleImpl`; recorded phase 4
deviations (aiter does not validate `__anext__`, anext direct call,
`sys.breakpointhook` only honours `PYTHONBREAKPOINT=0`, `help` banner/docstring
only, `license` short summary), phase 5-9 method deviations, phase 18 `CALL_KW`
stack shape, phase 24 exception groups, phase 25 match, phase 32 lazy import. The
plan phase 113 goal's `Modules/bltinmodule.c` and `Modules/sysmodule.c` paths are
wrong for CPython 3.15.2; the measured files are `Python/bltinmodule.c` (3,596) and
`Python/sysmodule.c` (4,752).

### 4.7 Compiler and symtable - phase 111

**CPython layout.** `Python/compile.c` (1,808): `struct compiler_unit` (line 56:
`u_ste`, `u_scope_type`, `u_private`, `u_static_attributes`,
`u_deferred_annotations`, `u_conditional_annotation_indices`,
`u_next_conditional_annotation_index`, `u_instr_sequence`,
`u_stashed_instr_sequence`, `u_nfblocks`, `u_in_inlined_comp`,
`u_in_conditional_block`, `u_fblock[CO_MAXBLOCKS]`, `u_metadata`), `compiler`
(line 91: `c_filename`, `c_st`, `c_future`, `c_flags`, `c_optimize`,
`c_interactive`, `c_const_cache`, `u`, `c_stack`, `c_save_nested_seqs`,
`c_disable_warning`, `c_module`), `compiler_setup`, `compiler_free`,
`compiler_codegen`, `compiler_mod`; error "too many statically nested blocks".
`Python/codegen.c` (6,698): `_PyCompile_Error` texts "'return' outside function",
"'return' with value in async generator", "'break' outside loop", "'continue' not
properly in loop", "default 'except:' must be last", "keyword argument repeated:
%U", "'yield' outside function", "'yield from' outside function", "'yield from'
inside async function", "alternative patterns bind different names", "too many
sub-patterns in mapping pattern". `Python/assemble.c` (803; `struct assembler` line
50), `Python/flowgraph.c` (4,260), `Python/instruction_sequence.c` (490) and
`Include/internal/pycore_instruction_sequence.h` (84), `Python/optimizer.c` (2,298),
`Python/optimizer_analysis.c` (831), `Python/optimizer_bytecodes.c` (2,755).
`Python/symtable.c` (3,391): `struct symtable` (`st_filename`, `st_cur`, `st_top`,
`st_blocks`, `st_stack`, `st_global`, `st_nblocks`, `st_private`, `st_future`),
`struct _symtable_entry` (`ste_id`, `ste_symbols`, `ste_name`,
`ste_function_name`, `ste_varnames`, `ste_children`, `ste_directives`,
`ste_mangled_names`, `ste_type`), `symtable_enter_block`/`symtable_exit_block`/
`symtable_visit_stmt`/`symtable_visit_expr`/`symtable_analyze`; errors "cannot
assign to __debug__", "cannot delete __debug__", "asynchronous comprehension
outside of ...". `Include/internal/pycore_symtable.h` (209).

**Current Go.** `internal/compile/compile.go` (3,772; `compiler` struct with
`Code`, `Filename`, `Lineno`, `OpCodes`, `loops`, `SymTable`, `scopeType`,
`qualname`, `private`, `parent`, `depth`, `interactive`, `compVarMap`, `hiddenID`,
`annotationEntries`, `annotationIndex`, `source`, `inTryElse`, `staticAttributes`),
`instructions.go` (646; `Instructions`, `Instruction` interface, `Resolver`, `Op`,
`OpArg`, `Pass`, `Assemble`, `StackDepth`), `legacy.go` (69; "Compile with python3.4
- not used any more but keep for the moment!"), `compile_test.go` (208),
`compile_data_test.go` (5,711, generated from CPython), `instructions_test.go`
(60); `internal/symtable/symtable.go` (1,790; `Scope`, `Symbol {Scope, Flags,
Lineno, ColOffset}`, `SymTable {Type, Name, Filename, Lineno, Unoptimized, Nested,
Free, ChildFree, Generator, Coroutine, returnValueNode, Varargs, Varkeywords,
ReturnsValue, NeedsClassClosure, HasAnnotations, TmpName, Private, Symbols, Global,
Parent, Varnames, Children, LookupChild, ...}`; `AnnotationBlock` noted at lines
76-79 as a phase 28/30 addition, with comment lines 202-207 about `__annotate__`),
`stringer.go` (57, generated), `symtable_test.go` (230), `symtable_data_test.go`
(2,598, generated from CPython).

**Measured gap.** (a) The Go compiler struct does not follow CPython's
`compiler_unit`/`compiler` field layout; it uses an `Instruction` interface with
`Pass`-based stack depth and a string `Lnotab`, while CPython 3.15 uses
`instruction_sequence`, `assemble.c` and the `flowgraph.c`/`optimizer.c` pipeline.
(b) `legacy.go` is dead 3.4 code with no CPython 3.15 counterpart (open question 7:
retire or GPL-reimplement). (c) Symtable is an AST-keyed Go model (`LookupChild
map[ast.Ast]*SymTable`) rather than `ste_*` entry structs; the phase 28/30
annotation block work is recorded in the plan and must be preserved; phase 87-92
parser changes do not alter symtable goldens. (d) **Golden data:** compile and
symtable golden data are generated from CPython, not gpython; phase 111 must not
regenerate them, and the phase 18 recorded oracle drift (12 compile golden
disagreements) remains as the plan records it. The `stringer.go` must regenerate
from the GPL symtable source via `make generate-stringer`.

### 4.8 Parser and AST - phase 112

**CPython layout.** `Parser/lexer/lexer.c` (1,599), `Parser/lexer/buffer.c` (80),
`Parser/lexer/state.c` (137); `Parser/tokenizer/file_tokenizer.c` (487),
`Parser/tokenizer/helpers.c` (650), `Parser/tokenizer/readline_tokenizer.c` (131),
`Parser/tokenizer/string_tokenizer.c` (148), `Parser/tokenizer/utf8_tokenizer.c`
(55), `Parser/tokenizer/tokenizer.h`; `Parser/token.c` (250);
`Parser/string_parser.c` (339, `decode_unicode_with_escapes`); `Parser/parser.c`
(39,572, pegen-generated from `Grammar/python.gram`); `Parser/pegen.c` (1,096):
`Memo {type, node, mark, next}`, `Token {type, bytes, level, lineno, col_offset,
end_lineno, end_col_offset, memo, metadata}`, `KeywordToken {str, type}`, `Parser
{tok, tokens, mark, fill, size, arena, keywords, soft_keywords, n_keyword_lists,
start_rule, errcode, parsing_started, normalize, starting_lineno,
starting_col_offset, error_indicator, flags, feature_version,
type_ignore_comments, known_err_token, level, call_invalid_rules, debug,
last_stmt_location}`; `Parser/pegen_errors.c` (432) with "invalid token",
"unexpected EOF while parsing", "unindent does not match any outer indentation
level", "inconsistent use of tabs and spaces in indentation", "too many levels of
indentation", "unexpected character after line continuation character", "Parser
column offset overflow - source line is too big", "unknown parsing error", "error
at start before reading any input"; `Parser/action_helpers.c` (2,134);
`Parser/peg_api.c` (42); `Grammar/Tokens` (78); `Include/internal/pycore_token.h`
(110); `Parser/Python.asdl` (154); `Python/Python-ast.c` (18,527);
`Include/internal/pycore_ast.h` (948); `Lib/ast.py` (718, `dump` and
`NodeVisitor`).

**Current Go.** `internal/parser/lexer.go` (2,176; `yyLex` goyacc oracle lexer,
`NewLex`, `Lex`, `ParseGoyacc`), `scanner.go` (1,002; `Scanner` hand-written
production scanner with `indentStack`, `pending`, `bracketStack`, `fstringModes`,
`source`, `lineStarts`, `lineHasNewline`), `scanner_api.go` (95), `stringescape.go`
(147), `tokens.go` (313; hand-written `Token` set `tokIllegal`...), `y.go` (3,864,
goyacc-generated oracle from `grammar.y`), `parser.go` (20; `go:generate` for
goyacc and pegen), tests `lexer_test.go` (710), `scanner_test.go` (409),
`stringescape_test.go` (142), `grammar_test.go` (55), `grammar_data_test.go` (334,
CPython-generated); `cmd/tokcmp/corpus.go` (125), `cmd/tokcmp/main.go` (497),
`cmd/testparser/testparser.go` (69) (assigned to this phase, see phase notes);
`ast/ast.go` (1,385; 111 `type` declarations measured, 94 structs including
`TypeAlias` 332, `TryStar` 441, `Match` 452, `Num` 647, `Str` 652, `NameConstant`
662, `JoinedStr` 675, match patterns 838-893, `TypeVar` 918, `TypeVarTuple` 927),
`ast/dump.go` (161), `ast/walk.go` (620), tests `dump_test.go` (39),
`walk_test.go` (106).

**Measured gap.** (a) `lexer.go` and `y.go` are the legacy 3.4 goyacc oracle, not
CPython 3.15's tokenizer/lexer/pegen parser; `scanner.go` is a hand-written scanner
whose token stream must match CPython `tokenize`, and the production parser is the
pegen-generated `parser_gen.go` from phases 87-92 (carried `Grammar/` pinned by
sha256; `go generate -run pegen` byte-identical). (b) `tokens.go` is a hand-written
token set, not the generated `Include/internal/pycore_token.h` table (the 2026
`token_table_gen.go` is generated from `Grammar/Tokens`; it stays). (c) `ast.go` was
written against the 3.4 AST and later phases added nodes; CPython's AST definitions
are generated from `Parser/Python.asdl` (154 lines) into `Python-ast.c` (18,527)
and `pycore_ast.h` (948), and `ast.dump`/walkers live in carried `Lib/ast.py` (718).
The phase aligns node/field names and the dump/walk behavior with `Python.asdl` and
`Lib/ast.py`; carried `Grammar/`, `parser_gen.go`, golden data and scanner goldens
are untouched. (d) `grammar.y` (legacy .y file with old header) feeds `y.go`; phase
112 must settle its GPL provenance (open question 6) before `y.go` is given a GPL
header via `make generate-grammar`. The phase also reimplements
`cmd/tokcmp/{main,corpus}.go` and `cmd/testparser/testparser.go` (plan phase 112
touches them; the plan's phase 114 list also names `cmd/tokcmp/corpus.go`, which
this ledger assigns to 112 because it is a tokenizer comparison tool).

### 4.9 Legacy stdlib Go modules - phase 113

**CPython layout.** `Python/sysmodule.c` (4,752; `sys_methods` 2912,
`breakpointhook` 2916, `sys_flags` table 3483, `make_sys_argv` 4505, `sys.hash_info`
1547, version info 1626; errors "no sys module", "lost sys.%s", "args must be
tuple, got %s"); `Modules/mathmodule.c` (3,132; `math_methods` 3047, `inf`/`nan`
3012/3015; errors "math domain error", "math range error", "divide by zero",
"-inf + inf in fsum"); `Modules/mathintegermodule.c` (1,297);
`Modules/posixmodule.c` (19,130; stat fields 2410+, posix method table, errors
"path too long", "illegal environment variable name", "execv() arg 2 must not be
empty", "execve: argv must not be empty"); `Modules/timemodule.c` (2,407; time
methods 1916+, `struct tm` fields 421-431, errors "year out of range", "month out
of range", "day of month out of range", "hour/minute/seconds out of range",
"Invalid format string", "unknown clock"); `Modules/arraymodule.c` (3,604; `struct
arrayobject` 46, type-code table 771-788 `b B u w h H i I l L q Q e f d Zf Zd`,
buffer protocol); `Modules/binascii.c` (2,825; clinic-generated methods, only the
test file is legacy); `Python/marshal.c` (2,223; `TYPE_*` tags including
`TYPE_INT 'i'`, `TYPE_COMPLEX 'x'`, `TYPE_FLOAT 'f'`, version 3 references,
version 4 unicode special case, version 5 additions, writer error codes `WFERR_*`,
`_PyMarshal_WriteObjectToString`); `Lib/glob.py` (553; `glob`, `iglob`, `_iglob`,
`_glob0/1/2`, `_rlistdir`, `escape`, `translate`, `_compile_pattern`, `has_magic`);
`Lib/string/__init__.py` (323; `capwords`, `_TemplatePattern`, `Template`,
`Formatter`); `Lib/tempfile.py` (1,057; `_RandomNameSequence`,
`_candidate_tempdir_list`, `_get_default_tempdir`, `_mkstemp_inner`, `gettempdir`,
`mkstemp`, `mkdtemp`, `mktemp`, `_TemporaryFileWrapper`, `NamedTemporaryFile`,
`SpooledTemporaryFile`); `Lib/os.py` (1,217, path/environ surface); `Modules/
config.c.in` (65) and `Python/pylifecycle.c` (4,018) for `stdlib.go`.

**Current Go.** `internal/stdlib/stdlib.go` (391) and `stdlib_test.go` (135);
`builtin/` (builtin.go 1,872, builtin_test.go 15, call_iterator.go 55, enumerate.go
92, filter.go 76, map.go 64, zip.go 70); `sys/sys.go` (1,031); `math/math.go`
(1,358) + `math_test.go` (15); `os/os.go` (489) + `os_test.go` (15);
`time/time.go` (1,113) + `time_test.go` (15); `array/array.go` (760) +
`array_test.go` (15); `marshal/marshal.go` (626); `glob/glob.go` (64) +
`glob_test.go` (15); `string/string.go` (107 at HEAD; `capwords` and constants only)
+ `string_test.go` (15); `tempfile/tempfile.go` (281) + `tempfile_test.go` (15);
`binascii/binascii_test.go` (15).

**Measured gap.** Line-count ratio is the first measured gap: os 489 vs
`posixmodule.c` 19,130; sys 1,031 vs 4,752; math 1,358 vs 4,429; time 1,113 vs
2,407; array 760 vs 3,604; marshal 626 vs 2,223; glob 64 vs `Lib/glob.py` 553;
string 107 vs `Lib/string/__init__.py` 323; tempfile 281 vs `Lib/tempfile.py`
1,057; builtins 1,872 vs `Python/bltinmodule.c` 3,596. The Go modules implement
subsets (some functions are in other 2026 files: `os/fdopen.go`, `builtin/open.go`,
etc.). CPython's `sys` and `builtins` are `Python/*.c`, not `Modules/*.c`; the plan
phase 113 names `Modules/bltinmodule.c`, `Modules/sysmodule.c` and
`Modules/_marshal.c`, which do not exist in 3.15.2; this spec corrects them to
`Python/bltinmodule.c`, `Python/sysmodule.c` and `Python/marshal.c`. Recorded
deviations to preserve: phase 4 aiter/anext/breakpoint/help/license; phase 33
UTF-8 default encoding; phase 36 `sys._getframe` stub; phase 52 `io` is a Go
module, not carried; phase 53 codecs; phase 55/56/57/58 module work; phase 59 text
and data helpers; spec `03-c-modules/01-c-module-inventory.md` Go-implemented
module rows; the carried `Lib/` omits Go-implemented modules. Phase 113 reimplements
`internal/stdlib/string/string.go` at HEAD; the concurrent working tree already has
a different `Lib/string/` and `internal/stdlib/string/` change, so the phase must
re-base the ledger on its own HEAD.

### 4.10 Entry points, tools, repl, gpytest, examples and import runtime - phase 114

**CPython layout.** `Programs/python.c` (17), `Modules/main.c` (893),
`Python/getversion.c` (34), `Include/patchlevel.h` (`PY_VERSION "3.15.2"`),
`Python/pylifecycle.c` (4,018), `Python/initconfig.c` (5,033),
`Python/pathconfig.c` (477), `Python/import.c` (5,674), `Python/importdl.c` (528),
`Lib/importlib/_bootstrap.py` (1,553),
`Lib/importlib/_bootstrap_external.py` (1,591), `Lib/code.py` (396),
`Lib/_pyrepl/` (30 files, 8,961 lines measured), `Lib/test/libregrtest/main.py`
(796), `Lib/unittest/main.py` (280), `Programs/_testembed.c` (3,245),
`Modules/xxmodule.c` (414), `Lib/tokenize.py` (644), `Lib/ast.py` (718),
`Parser/peg_api.c` (42), `Parser/parser.c` (39,572), `Tools/wasm/wasi.py` (closest
to `cmd/web`; no direct C source component), `Modules/_io/_iomodule.c` (747),
`Modules/_io/fileio.c` (1,349), `Modules/_io/bufferedio.c` (2,788),
`Modules/_io/textio.c` (3,548) for `internal/pyio/file.go`.

**Current Go.** `cmd/gpython/main.go` (143), `main_test.go` (62), `version.go` (11);
`cmd/web/main.go` (99); `internal/repl/repl.go` (148), `internal/repl/cli/cli.go`
(161); `internal/gpytest/runtests.go` (298), `runtests_test.go` (33);
`internal/python/run.go` (417); `internal/importbootstrap/import.go` (477);
`internal/pyio/file.go` (60); `internal/pyutil/util.go` (239);
`examples/embedding/main.go` (55), `main_test.go` (15), `mylib.module.go` (176),
`examples/multi-context/main.go` (141). `cmd/tokcmp` and `cmd/testparser` are in
phase 112 per the ledger note above.

**Measured gap.** (a) `run.go` implements gpython's own startup/sys.path discovery
(`CarriedLibEnv`, embedded Lib virtual paths, `ContextOpts`, `RunFile`/`RunSrc`/
`RunCode`) rather than CPython's `PyConfig`/`PyPreConfig`/`initconfig.c`/
`pylifecycle.c` (the PyConfig C API is explicitly out of plan scope). (b)
`importbootstrap/import.go` is a Go port of the import pipeline, not
`Python/import.c`/`importdl.c`/`_bootstrap.py`; the phase aligns names, lookup
order, error texts and protocol with the import architecture spec
(`01-module-system/04-cpython-import-architecture.md`) while preserving phases
10-16 recorded deviations (frozen table/inittab/file `findSpec`, no per-module
locking, ancestor lock order, `LazyImportType` Go-only, virtual `__file__`,
`importlib.machinery`/`util` carried; lazy import runtime; phase 16 bootstrap) and
the phase 97-103 concurrency ownership contract (shared registry immutable,
per-context import lock, race-detector gate). (c) `gpytest` is the custom Go golden
harness from `specs/04-cpython-testing/`, not `libregrtest`/`unittest`; `repl` is
a Go REPL, not `Lib/code.py`/`_pyrepl`; `cmd/web` is the wasm REPL (phase 79).
(d) `pyio/file.go` is a thin compatibility facade over the phase 52 Go `_io` stack
and `internal/stdlib/stdio`; `pyutil/util.go` is the `GetLen`/`GetInt`/`LoadTuple`/
`LoadAttr` helper layer; CPython counterparts are `Python/getargs.c`/`abstract.c`
concepts and `_io`'s `fileio.c`/`bufferedio.c`/`textio.c`. (e) Examples map to
`Programs/_testembed.c` and `Modules/xxmodule.c`; `cmd/web` has no direct CPython
source component.

## Part 5 - Proposed phases 104 to 114

These phase numbers and groups match Part L of `IMPLEMENTATION_PLAN.md` (commit
`dd4b1f6`). Where the plan's phase text differs from the measured CPython layout,
this spec is the source (section 1.6 item 8). The plan's phase 0-103 never change.
Every phase below states the standing hard rules explicitly.

### Standing hard rules (apply to every phase 104-114)

1. **Documentation:** every function, type, method and non-obvious block created or
   modified carries documentation; exported Go identifiers have doc comments that
   start with the identifier name; changed behaviour updates the doc comment so it
   never contradicts the code.
2. **Tests and code in separate commits:** a commit changes either production code
   or tests, never both. A phase lands at least a code commit (with doc comments),
   a test commit, and a documentation commit updating the plan state; test-only
   commits say why. Never modify tests and code at the same time.
3. **Tests come from the spec and the CPython 3.15.2 oracle:** every behaviour under
   test has a spec pointer; golden data is generated from CPython, never `-regen`
   from gpython. Every function has a test unless a person declares it untestable.
4. **A failing test is diagnosed, never weakened:** do not delete, skip or rewrite a
   failing test; diagnose it with the person.
5. **500-line limit:** every new or modified Go source file stays under 500 lines;
   split oversized files (including generator output) into focused files in the
   same package as they are touched. The legacy files already exceed the limit
   (32 measured); the phase splits them while reimplementing.
6. **No behaviour change, preserve recorded deviations:** existing Go tests, Python
   tests, golden data and `make difftest` are the gate; recorded deviations in the
   plan are preserved unless a spec change says otherwise.
7. **No dependency change:** `internal/pytypes` stays a Go-stdlib-only leaf; no new
   `go.mod` dependency without a clear reason in the commit message; the dependency
   graph in `07-repository-guide.md` stays intact.
8. **No in-place licence edits:** migrate by adding a new GPL-2.0-only file and
   retiring the old BSD file in the same code change; never edit a BSD header.

### Phase 104 - Licence groundwork: GPL-2.0-only header, provenance ledger and the per-file migration rule

- **Goal:** make the licence posture enforceable: add root `LICENSE.GPL-2.0` and
  byte-identical `COPYING`; add the exact GPL-2.0-only per-file header template
  (section 1.2) and GPL-aware header tooling; create the 126-row provenance ledger
  `specs/02-language-upgrade/15-provenance-ledger.tsv`; add the header/ledger check
  (`internal/licence` or a Go test package, stdlib-only leaf); record the adjacent
  non-Go legacy files as pending decisions.
- **Touches (no legacy `.go` file is reimplemented):** new `LICENSE.GPL-2.0` and
  `COPYING`; new ledger; the header/ledger checker and its tests; `Makefile` (add
  `LICENSE_HEADER_GPL`, make `_add-license` SPDX/`Copyright`-aware, add a
  `licence-check` target; do not change the BSD template for existing BSD files);
  generator header plumbing where needed without relicensing 2026 BSD generators;
  `specs/SOURCES.md` and this specification. No file under `internal/pytypes`,
  `internal/stdlib`, `internal/vm`, `internal/compile`, `internal/symtable`,
  `internal/parser`, `ast/` is touched in this phase.
- **Depends on:** none (Part L starts after the other parts land on their files).
- **Exit gate:** `LICENSE.GPL-2.0` and `COPYING` exist, are byte-identical, and
  match the recorded sha256; the checker passes: 126 legacy files are listed with
  path/lines/sha256/year/phase/CPython components; a fixture with a BSD header on a
  ledger-migrated file is rejected; a migrated fixture with the exact GPL header is
  accepted; the initial migrated set is empty so no legacy file has the GPL header
  yet; `make check` green; `make difftest` unchanged from the phase-start record; no
  existing file's BSD header was edited; all new Go files <500 lines and documented.
- **Verify:** `go test -tags=ci ./internal/licence/` (or the chosen checker
  package); `make licence-check`; `make check`; `make difftest`; `git diff --exit-code
  LICENSE Lib Grammar`; the ledger row count equals 126.
- **Standing rules:** standing hard rules 1-8 apply (code/tests separate commits;
  tests from this spec; failing tests diagnosed; <500 lines; doc comments; generated
  files via generators; no in-place header edits).
- **Spec:** this file, Part 1 and Part 3.

### Phase 105 - Object model core: `object` and `type` (Objects/object.c, Objects/typeobject.c)

- **Goal:** reimplement `internal/pytypes/object.go` (76), `type.go` (2,147),
  `internal.go` (667), `py.go` (1,073), `context.go` (70) and the `arithmetic.go`
  (1,462) generator/hand-maintained parts (`gen.go`, 285) as GPL-2.0-only files
  aligned with CPython `Objects/object.c` (3,526), `Objects/typeobject.c` (13,173),
  `Objects/abstract.c` (2,961), `Include/object.h` (804), `Include/cpython/object.h`
  (600), `Include/Python.h` (153), `Include/pystate.h`/`Python/pystate.c` (context),
  and `Include/compile.h`. New file names follow section 2.1 (`object.go`,
  `typeobject.go`, `abstract.go`, ...), split under 500 lines; the `tp_*` field
  names and `PyTypeObject` concepts are aligned.
- **Touches:** `internal/pytypes/object.go`, `type.go`, `internal.go`, `py.go`,
  `context.go`, `gen.go`, `arithmetic.go` (and regenerated output through
  `make generate-arithmetic`), legacy tests `type_test.go` (75), `py_test.go` (15).
  `sequence.go` is phase 107; `pyutil/util.go` is phase 114.
- **Depends on:** 104.
- **Exit gate:** all reimplemented/split files carry the exact GPL-2.0-only header
  and no old BSD header; old legacy paths are removed in the code commit; `go build
  ./...`, `go vet ./...`, `gofmt -l -s .` clean; `internal/pytypes` existing tests
  pass unchanged; new tests from Part 4.1/2.5 pass (type/field/error alignment);
  every file <500 lines; `make difftest` unchanged; `make generate-arithmetic`
  reproduces the generated files with the GPL header and no BSD header was
  hand-edited; recorded deviations (Type instance model, `__slots__` FIXME, phase
  17 bytecode, phase 18 `CALL_KW`, phase 23 hidden locals, phase 55/56 class ops,
  phase 61 hash FIXME) preserved.
- **Verify:** `go test -tags=ci ./internal/pytypes/`; `go build ./...`; `go vet
  ./...`; `gofmt -l -s .`; `make generate-arithmetic`; `make difftest`; `make
  licence-check`.
- **Standing rules:** standing hard rules 1-8 apply.
- **Spec:** this file, sections 2.1-2.5 and 4.1.

### Phase 106 - Scalar types: int, float, complex, bool, unicode, bytes, bytearray, memoryview, slice and the singletons

- **Goal:** reimplement `internal/pytypes/int.go` (1,264), `bigint.go` (593),
  `float.go` (804), `complex.go` (396), `bool.go` (135), `string.go` (2,981),
  `bytes.go` (1,915), `none.go` (64), `ellipsis.go` (47), `slice.go` (200) as
  GPL-2.0-only files aligned with `Objects/longobject.c` (7,009), `floatobject.c`
  (2,224), `complexobject.c` (1,442), `boolobject.c` (227), `unicodeobject.c`
  (15,106) + `unicode_format.c` (1,114), `bytesobject.c` (4,099),
  `bytearrayobject.c` (3,195), `memoryobject.c` (3,737), `sliceobject.c` (713), and
  the `Objects/object.c` singletons (`_PyNone_Type` 2,359, `_PyNotImplemented_Type`
  2,459). Target file names: `longobject.go`, `floatobject.go`, `complexobject.go`,
  `boolobject.go`, `unicodeobject.go`/`unicode_format.go`, `bytesobject.go`,
  `bytearrayobject.go`, `memoryobject.go`, `sliceobject.go`, and the none/ellipsis
  constants placed with their CPython component; `bytearray.go` and `memoryview.go`
  (2026 files, not legacy) are aligned in the same family when touched. Preserve
  the 1-`Int`/`*BigInt` model and its recorded deviations.
- **Touches:** the ten legacy scalar files and `string_test.go` (146).
- **Depends on:** 104, 105.
- **Exit gate:** GPL header on every new/split file; legacy paths gone; build/vet/
  gofmt clean; existing `internal/pytypes` tests unchanged; new alignment/error
  tests (long/unicode/bytes/slice error texts of Part 4.2, docstrings) pass; every
  file <500 lines; `make difftest` unchanged; recorded phase 5/6/7 deviations
  (UTF-8/ASCII/latin-1 codec limits, `maketrans` sequence return, unbound calls)
  preserved; bytearray/memoryview behaviour unchanged.
- **Verify:** `go test -tags=ci ./internal/pytypes/`; scalar probes under
  `python3.15` and `bin/gpython`; `gofmt -l -s .`; `make difftest`; `make
  licence-check`.
- **Standing rules:** standing hard rules 1-8 apply.
- **Spec:** this file, sections 2 and 4.2.

### Phase 107 - Container types: tuple, list, dict, set, frozenset, range

- **Goal:** reimplement `internal/pytypes/tuple.go` (289), `list.go` (813),
  `dict.go` (493), `dict_methods.go` (428), `set.go` (923), `sequence.go` (176),
  `iterator.go` (62) and `internal/pyrange/range.go` (322), `range_repr110.go`
  (43), `range_repr19.go` (42) as GPL-2.0-only files aligned with
  `Objects/tupleobject.c` (1,325), `listobject.c` (4,335), `dictobject.c` (8,574),
  `odictobject.c` (2,383), `setobject.c` (3,218), `rangeobject.c` (1,384), and
  `Objects/abstract.c`'s sequence helpers. Target names: `tupleobject.go`,
  `listobject.go`, `dictobject.go`, `setobject.go`, `rangeobject.go`, split under
  500 lines; keep the insertion-ordered `StringDict` and its recorded deviations.
- **Touches:** the eleven legacy files above (including `dict_test.go`, 200).
- **Depends on:** 104, 105.
- **Exit gate:** GPL header on new/split files; legacy paths gone; build/vet/gofmt
  clean; existing tests unchanged; new error/alignment tests (`pop from empty list`,
  `list.index(x): x not in list`, `pop from an empty set`, `popitem(): dictionary is
  empty`, etc.) pass; every file <500 lines; `make difftest` unchanged; recorded
  phase 2 insertion-order, phase 8 StringDict key-type and `fromkeys` deviations,
  phase 9 set equality Go-map deviation, one-element tuple repr `(1)` and list
  keyword wording preserved; range behavior identical after merging the old Go
  build-tag split.
- **Verify:** `go test -tags=ci ./internal/pytypes/ ./internal/pyrange/`;
  `gofmt -l -s .`; `make difftest`; `make licence-check`.
- **Standing rules:** standing hard rules 1-8 apply.
- **Spec:** this file, sections 2 and 4.3.

### Phase 108 - Callables and execution state: function, method, cell, code, frame, traceback, args, generator

- **Goal:** reimplement `function.go` (401), `boundmethod.go` (53), `method.go`
  (333), `classmethod.go` (76), `staticmethod.go` (70), `property.go` (203),
  `cell.go` (65), `code.go` (301), `frame.go` (446), `traceback.go` (127), `args.go`
  (655), `internal/pyexec/generator.go` (205) and the module object model
  `module.go` (448), `modulestore.go` (97) as GPL-2.0-only files aligned with
  `Objects/funcobject.c` (2,020), `methodobject.c` (578), `classobject.c` (533),
  `descrobject.c` (2,110), `cellobject.c` (212), `codeobject.c` (3,572),
  `frameobject.c` (2,451), `Python/traceback.c` (1,479), `Python/getargs.c`
  (3,006), `Objects/genobject.c` (2,621), `Objects/iterobject.c` (542),
  `Objects/moduleobject.c` (1,833), `Include/cpython/code.h` (331),
  `Include/cpython/frameobject.h` (35), `Include/internal/pycore_frame.h` (61),
  `Include/cpython/traceback.h` (12), `Include/cpython/genobject.h`,
  `Include/moduleobject.h` (124), `Include/cpython/classobject.h`,
  `Include/methodobject.h` and `Python/pystate.c` (3,716). Target names:
  `funcobject.go`, `methodobject.go`, `classobject.go`, `descrobject.go`,
  `cellobject.go`, `codeobject.go`, `frameobject.go`, `traceback.go`, `getargs.go`,
  `genobject.go`, `iterobject.go`, `moduleobject.go`, split under 500 lines.
- **Touches:** the fifteen legacy files above (including `args_test.go`, 328), with
  `module.go`/`modulestore.go` added to the plan's phase 108 group by this spec to
  cover the whole 126 (section 4.4). `context.go` is phase 105.
- **Depends on:** 104, 105.
- **Exit gate:** GPL header; legacy paths gone; build/vet/gofmt clean; existing
  tests unchanged; new alignment/error tests for code/frame/traceback/getargs
  messages and docstrings; every file <500 lines; `make difftest` unchanged;
  recorded phase 23 hidden varnames, phase 26 coroutine, phase 30 annotation, phase
  36 frame/locals-proxy contracts, phase 10-16 module model deviations preserved;
  `sys._getframe` remains the recorded stub unless a spec change says otherwise.
- **Verify:** `go test -tags=ci ./internal/pytypes/ ./internal/pyexec/`;
  `gofmt -l -s .`; `make difftest`; `make licence-check`.
- **Standing rules:** standing hard rules 1-8 apply.
- **Spec:** this file, sections 2 and 4.4.

### Phase 109 - Exceptions and the exception model (Objects/exceptions.c)

- **Goal:** reimplement `internal/pytypes/exception.go` (669) as GPL-2.0-only files
  aligned with `Objects/exceptions.c` (4,658), `Python/errors.c` (2,104) and
  `Include/cpython/pyerrors.h` (133): the per-type exception structs (SyntaxError,
  OSError, ImportError, UnicodeError, StopIteration, NameError, AttributeError,
  ExceptionGroup), `PyException_HEAD` fields, the base chains, `args`, `str`/`repr`,
  the subclass instantiation rule and the exception-group helpers that live in this
  file. Target files: `exceptions.go` (split `exceptions_group.go`, ...),
  `errors.go`; preserve the 2026 `exceptiongroup.go`/`exception_error.go`/
  `exception_init.go` behaviour.
- **Touches:** `internal/pytypes/exception.go` (and split siblings it needs); no
  legacy test file exists for this file (tests are added from this spec).
- **Depends on:** 105, 108.
- **Exit gate:** GPL header; legacy path gone; build/vet/gofmt clean; existing
  `internal/pytypes` and `internal/stdlib/builtin` tests unchanged; every exception
  message text in the specs unchanged and new tests assert CPython 3.15.2 texts;
  every file <500 lines; `make difftest` unchanged; phase 3 deviations (ValueError
  for `ExceptionGroup('m', [1])`/empty list, BaseExceptionGroup downcast, KeyError
  quoting, aliases) preserved; `add_note` gap recorded as the 2026 comment does.
- **Verify:** `go test -tags=ci ./internal/pytypes/ ./internal/stdlib/builtin/`;
  `gofmt -l -s .`; `make difftest`; `make licence-check`.
- **Standing rules:** standing hard rules 1-8 apply.
- **Spec:** this file, sections 2 and 4.5.

### Phase 110 - The evaluation loop: ceval, opcodes, jumptable and bltinmodule

- **Goal:** reimplement `internal/vm/vm.go` (46), `eval.go` (3,821),
  `jumptable.go` (232), `opcodes.go` (503), `builtin.go` (109) and regenerate
  `stringer.go` (368) through `make generate-stringer` as GPL-2.0-only files aligned
  with `Python/ceval.c` (3,769), `Python/bytecodes.c` (6,691),
  `Python/generated_cases.c.h` (13,246), `Python/opcode_targets.h` (1,295),
  `Include/opcode_ids.h` (266), `Include/internal/pycore_opcode_metadata.h`
  (2,172), `Include/ceval.h` (145), and `Python/bltinmodule.c` (3,596) for
  `eval`/`exec`. Target names: `ceval.go`, `bytecodes.go`, `opcodes.go`,
  `jumptable.go`/`ceval_dispatch.go`, `bltinmodule.go`, split under 500 lines.
  **Bytecode boundary is absolute:** gpython opcode numbers and instruction shapes
  stay as phase 17 records; only names, semantics, error texts and docstrings align.
- **Touches:** the seven legacy `internal/vm/` files above (including `vm_test.go`,
  95); the builtins package is phase 113.
- **Depends on:** 108, 109.
- **Exit gate:** GPL header; legacy paths gone; build/vet/gofmt clean; existing
  VM tests unchanged; new per-opcode error/alignment tests from Part 4.6; every
  file <500 lines including the regenerated `stringer.go`; `make generate-stringer`
  reproduces the generated file with the GPL header; `make difftest` unchanged;
  phase 17 recorded deviations (opcode numbering, expanded `BINARY_*`, no
  `BINARY_OP`, `LIST_TO_TUPLE`, `SET_UPDATE`, no `FORMAT_VALUE`, no CPython
  specialisation) and all later opcode additions preserved.
- **Verify:** `go test -tags=ci ./internal/vm/`; `make generate-stringer`; `gofmt
  -l -s .`; `make difftest`; `make licence-check`.
- **Standing rules:** standing hard rules 1-8 apply.
- **Spec:** this file, sections 2.4 and 4.6.

### Phase 111 - Compiler and symtable: compile, assemble and symtable

- **Goal:** reimplement `internal/compile/compile.go` (3,772), `instructions.go`
  (646), `legacy.go` (69), `compile_test.go` (208), `compile_data_test.go`
  (5,711), `instructions_test.go` (60), `internal/symtable/symtable.go` (1,790),
  `symtable_test.go` (230), `symtable_data_test.go` (2,598), and regenerate
  `symtable/stringer.go` (57) as GPL-2.0-only files aligned with `Python/compile.c`
  (1,808), `Python/codegen.c` (6,698), `Python/assemble.c` (803),
  `Python/flowgraph.c` (4,260), `Python/instruction_sequence.c` (490),
  `Python/optimizer.c` (2,298), `Python/optimizer_analysis.c` (831),
  `Python/optimizer_bytecodes.c` (2,755), `Python/symtable.c` (3,391) and
  `Include/internal/pycore_instruction_sequence.h` (84)/
  `Include/internal/pycore_symtable.h` (209). Target names: `compile_state.go`,
  `compile_codegen.go`, `compile_assemble.go`, `compile_flowgraph.go`,
  `symtable_core.go`, split under 500 lines. `legacy.go` is dead 3.4 code with no
  3.15 counterpart: retire it (`git rm`) in the code commit or reimplement it only
  if the person requires (open question 7).
- **Touches:** the ten legacy files above.
- **Depends on:** 108.
- **Exit gate:** GPL header; legacy paths gone (`legacy.go` retired or replaced);
  build/vet/gofmt clean; existing compile/symtable tests unchanged; new alignment
  and error-text tests from Part 4.7; every file <500 lines including regenerated
  `stringer.go`; **compile and symtable golden data untouched** (never regenerated
  from gpython; plan rule 7); `make difftest` unchanged; phase 18 oracle drift and
  phase 28/30 symtable annotation work preserved; `make generate-stringer`
  reproduces the GPL output.
- **Verify:** `go test -tags=ci ./internal/compile/ ./internal/symtable/`; `git diff
  --exit-code internal/compile/*data_test.go internal/symtable/*data_test.go`; `make
  generate-stringer`; `gofmt -l -s .`; `make difftest`; `make licence-check`.
- **Standing rules:** standing hard rules 1-8 apply.
- **Spec:** this file, sections 2.4-2.5 and 4.7.

### Phase 112 - Parser layer: tokenizer, pegen generator/actions and the goyacc oracle

- **Goal:** reimplement `internal/parser/parser.go` (20), `lexer.go` (2,176),
  `tokens.go` (313), `scanner.go` (1,002), `scanner_api.go` (95),
  `stringescape.go` (147), the goyacc `y.go` (3,864, regenerated through `make
  generate-grammar`), their legacy tests (`lexer_test.go` 710, `scanner_test.go`
  409, `stringescape_test.go` 142, `grammar_test.go` 55, `grammar_data_test.go`
  334), the AST legacy files `ast/ast.go` (1,385), `ast/walk.go` (620),
  `ast/dump.go` (161) and tests (`dump_test.go` 39, `walk_test.go` 106), and the
  parser tools `cmd/tokcmp/corpus.go` (125), `cmd/tokcmp/main.go` (497),
  `cmd/testparser/testparser.go` (69) as GPL-2.0-only files aligned with
  `Parser/tokenizer/{file_tokenizer.c 487, helpers.c 650, readline_tokenizer.c 131,
  string_tokenizer.c 148, utf8_tokenizer.c 55}`, `Parser/lexer/{lexer.c 1,599,
  buffer.c 80, state.c 137}`, `Parser/token.c` (250), `Parser/string_parser.c`
  (339), `Parser/parser.c` (39,572, pegen-generated), `Parser/pegen.c` (1,096),
  `Parser/pegen_errors.c` (432), `Parser/action_helpers.c` (2,134),
  `Parser/peg_api.c` (42), `Parser/Python.asdl` (154), `Python/Python-ast.c`
  (18,527), `Include/internal/pycore_ast.h` (948), `Include/internal/pycore_token.h`
  (110) and `Lib/ast.py` (718). **Boundary:** carried `Grammar/` and generated
  `internal/parser/parser_gen.go` are never modified; `go generate -run pegen` is
  byte-identical; the scanner goldens pass; `y.go` is the goyacc oracle regenerated
  with the GPL header through `make generate-grammar` (and `grammar.y`'s provenance
  settled per open question 6).
- **Touches:** the twenty legacy files in the Part 3 table for phase 112 (including
  `cmd/tokcmp/{main,corpus}.go` and `cmd/testparser/testparser.go`; the plan's
  phase 114 list also names `cmd/tokcmp/corpus.go`, corrected by this ledger as
  explained in section 4.8).
- **Depends on:** 104.
- **Exit gate:** GPL header; legacy paths gone; build/vet/gofmt clean; existing
  parser/AST tests unchanged; new alignment/error tests from Part 4.8 (`pegen_errors`
  texts, token set, AST fields/docstrings); every file <500 lines including
  `y.go`/`parser.go` splits; `Grammar/`, `parser_gen.go`, golden data and scanner
  goldens untouched (`go generate -run pegen` byte-identical); `make difftest`
  unchanged; recorded phase 38/87-92 parser deviations (scanner f-string/t-string
  prefixes, classified deviations, goyacc oracle kept) preserved.
- **Verify:** `go test -tags=ci ./internal/parser/ ./ast/ ./cmd/tokcmp/
  ./cmd/testparser/`; `go generate -run pegen ./internal/parser/ && git diff
  --exit-code Grammar internal/parser/parser_gen.go`; `make generate-grammar`; `make
  difftest`; `make licence-check`.
- **Standing rules:** standing hard rules 1-8 apply.
- **Spec:** this file, sections 2.4-2.5 and 4.8.

### Phase 113 - Legacy stdlib Go modules: builtin, sys, math, os, time, array, marshal, glob, string, tempfile

- **Goal:** reimplement `internal/stdlib/stdlib.go` (391), `stdlib_test.go` (135),
  and the legacy packages `builtin` (`builtin.go` 1,872, `builtin_test.go` 15,
  `call_iterator.go` 55, `enumerate.go` 92, `filter.go` 76, `map.go` 64,
  `zip.go` 70), `sys` (`sys.go` 1,031), `math` (`math.go` 1,358,
  `math_test.go` 15), `os` (`os.go` 489, `os_test.go` 15), `time` (`time.go`
  1,113, `time_test.go` 15), `array` (`array.go` 760, `array_test.go` 15),
  `marshal` (`marshal.go` 626), `glob` (`glob.go` 64, `glob_test.go` 15), `string`
  (`string.go` 107 at HEAD, `string_test.go` 15), `tempfile` (`tempfile.go` 281,
  `tempfile_test.go` 15), `binascii/binascii_test.go` (15) as GPL-2.0-only files
  aligned with `Python/bltinmodule.c` (3,596), `Python/sysmodule.c` (4,752),
  `Modules/mathmodule.c` (3,132) + `Modules/mathintegermodule.c` (1,297),
  `Modules/posixmodule.c` (19,130), `Modules/timemodule.c` (2,407),
  `Modules/arraymodule.c` (3,604), `Modules/binascii.c` (2,825),
  `Python/marshal.c` (2,223), `Lib/glob.py` (553), `Lib/string/__init__.py` (323),
  `Lib/tempfile.py` (1,057), `Lib/os.py` (1,217), `Modules/config.c.in` (65) and
  `Python/pylifecycle.c` (4,018). Target names: `bltinmodule.go`, `sysmodule.go`,
  `mathmodule.go`, `posixmodule.go`, `timemodule.go`, `arraymodule.go`,
  `marshal.go`, `glob.go`, `stringmodule.go`/`tempfile.go`, split under 500 lines.
  Packages already replaced by Part F (2026 files such as `stdio`, `codecs`,
  `sre`, `collections`, etc.) stay as they are.
- **Touches:** the 26 legacy files in the Part 3 table for phase 113.
- **Depends on:** 105.
- **Exit gate:** GPL header; legacy paths gone; build/vet/gofmt clean; existing
  stdlib tests unchanged; each module's `dir()` and differential probe unchanged;
  new CPython error/docstring/alignment tests from Part 4.9; every file <500 lines;
  `make difftest` unchanged; recorded phase 4/33/36/52/53/55-59 deviations and the
  Go-implemented module table in `03-c-modules/01-c-module-inventory.md` preserved;
  carried `Lib/` untouched (the Go modules stay out of `Lib/`).
- **Verify:** `go test -tags=ci ./internal/stdlib/...`; `make difftest`; `gofmt -l
  -s .`; `make licence-check`.
- **Standing rules:** standing hard rules 1-8 apply.
- **Spec:** this file, sections 2 and 4.9.

### Phase 114 - Entry points, tools, repl, gpytest and examples

- **Goal:** reimplement the remaining legacy files: `cmd/gpython/main.go` (143),
  `main_test.go` (62), `version.go` (11), `cmd/web/main.go` (99),
  `internal/repl/repl.go` (148), `internal/repl/cli/cli.go` (161),
  `internal/gpytest/runtests.go` (298), `runtests_test.go` (33),
  `internal/python/run.go` (417), `internal/importbootstrap/import.go` (477),
  `internal/pyio/file.go` (60), `internal/pyutil/util.go` (239), and the examples
  `examples/embedding/main.go` (55), `main_test.go` (15), `mylib.module.go` (176),
  `examples/multi-context/main.go` (141) as GPL-2.0-only files aligned with
  `Programs/python.c` (17), `Modules/main.c` (893), `Python/getversion.c` (34),
  `Include/patchlevel.h`, `Python/pylifecycle.c` (4,018), `Python/initconfig.c`
  (5,033), `Python/pathconfig.c` (477), `Python/import.c` (5,674),
  `Python/importdl.c` (528), `Lib/importlib/_bootstrap.py` (1,553) +
  `_bootstrap_external.py` (1,591), `Lib/code.py` (396), `Lib/_pyrepl/` (30 files,
  8,961 lines), `Lib/test/libregrtest/main.py` (796), `Lib/unittest/main.py` (280),
  `Programs/_testembed.c` (3,245), `Modules/xxmodule.c` (414), `Modules/_io/
  {_iomodule.c 747, fileio.c 1,349, bufferedio.c 2,788, textio.c 3,548}`, and
  `Lib/tokenize.py`/`Lib/ast.py` where the tools use them. Target names follow
  section 2.1: `main.go`/`version.go`, `run.go`, `import.go`/`importdl.go`,
  `runtests.go`, `repl.go`/`cli.go`, `fileio.go`/`iomodule.go`, `util.go`,
  `testembed` examples, split under 500 lines.
- **Touches:** the 16 legacy files in the Part 3 table for phase 114 (the plan
  phase 114 entry's `cmd/tokcmp/corpus.go` is in phase 112 per this ledger).
- **Depends on:** 104.
- **Exit gate:** GPL header; legacy paths gone; build/vet/gofmt clean; existing
  tests unchanged; new alignment tests from Part 4.10; every file <500 lines;
  `make difftest` unchanged; `internal/importbootstrap/bootstrap.go` and the 2026
  API untouched, with the recorded phase 10-16 import deviations and phase 79 wasm
  and phase 97-103 concurrency ownership contract preserved; the ledger's list of
  migrated files is complete for the legacy set (no Go file with a 2015-2023 BSD
  header remains outside recorded exceptions); the ledger check passes.
- **Verify:** `go test -tags=ci ./cmd/... ./internal/repl/ ./internal/gpytest/
  ./internal/python/ ./internal/importbootstrap/ ./internal/pyio/ ./internal/pyutil/
  ./examples/...`; `make difftest`; `make licence-check`; `go test -race -tags=ci
  ./internal/importbootstrap/ ./internal/python/`; `gofmt -l -s .`.
- **Standing rules:** standing hard rules 1-8 apply.
- **Spec:** this file, sections 2, 4.10 and the complete inventory in Part 3.

## Part 6 - Risks and non-negotiable constraints

1. **No behaviour change.** Existing Go tests, all Python test files under
   `tests/` (`make difftest`), the golden data and the phase's probes are the gate.
   Each phase records the phase-start `make difftest` counts and requires the same
   counts at exit (or a documented, person-diagnosed oracle drift, not a silent
   change). Reimplementation changes structure, names, error texts and docstrings,
   not observable behaviour unless a spec change says so.
2. **Recorded deviations are preserved.** The plan has many recorded deviations;
   the reimplementation must preserve them (or fix only with a spec change). The
   principal ones per component are listed in Part 4: phase 2 dict order, phase 5/6
   codec limits and `maketrans`, phase 7 unbound calls, phase 8 StringDict keys and
   tuple/keyword wording, phase 9 set equality, phase 10-16 import/module model,
   phase 17 bytecode, phase 18 `CALL_KW`/oracle drift, phase 23 hidden locals,
   phase 24 exception groups, phase 25 match, phase 26 async, phase 27 generic
   alias, phase 28/30 symtable annotation/annotations, phase 33 encoding, phase 36
   `sys._getframe` frame proxy, phase 37 grammar, phases 38/87-92 parser, phase 52
   `io`, phase 53 codecs, phase 54 sre, phase 55-59 stdlib, phases 97-103
   concurrency. A phase that finds a contradiction corrects the spec first.
3. **Carried and generated files must not change.** `Lib/` (0 edits in phase 58,
   now 2,608+ carried files; `Git diff --exit-code Lib` at each phase), `Grammar/`
   (`TestCarriedGrammarSHA256` pins the three files), `internal/parser/parser_gen.go`
   (`go generate -run pegen` byte-identical), golden data (`compile_data_test.go`,
   `symtable_data_test.go`, `grammar_data_test.go`, `scanner_tokens_golden.jsonl`,
   `corpus_tokens_golden.jsonl`), `embed.go`, the generated sre/token/stdlib-module
   files and `internal/importlib/sources*.go`. Never hand-edit generated files; use
   `make generate-*`.
4. **Generated files must still regenerate.** `arithmetic.go` from `gen.go`
   (`make generate-arithmetic`), `vm/stringer.go` and `symtable/stringer.go` from
   stringer (`make generate-stringer`), `y.go` from `grammar.y` (`make
   generate-grammar`). The Makefile `_add-license` currently prepends the BSD template
   (first line `^// Copyright`); phase 104 must make it select the GPL header for
   migrated generated files without changing existing BSD generated files. The
   generated output must be reproducible with the GPL header, and generated files
   must respect the 500-line limit (split generator output too, per `HERMES.md`).
5. **The dependency graph and go.mod.** `internal/pytypes` is the leaf and imports
   only the Go standard library; `internal/python` imports `internal/pytypes`;
   other `internal/py*` packages import `internal/pytypes`; reverse imports are
   errors; stdlib-homed code stays under `internal/stdlib/`; commands under `cmd/`.
   The new licence/alignment checker must be a stdlib-only leaf (or a test inside
   `internal/pytypes`) so it does not create a cycle. Do not add a `go.mod`
   dependency without a clear reason; keep Go 1.26/1.27 builds and `-tags=ci`.
6. **Phase order and other parts.** Part L starts after the other parts have landed
   on the files it touches. The plan defines phase dependencies: 105 after 104; 106
   and 107 after 104,105; 108 after 104,105; 109 after 105,108; 110 after 108,109;
   111 after 108; 112 after 104; 113 after 105; 114 after 104. The reimplementation
   of a legacy file must not collide with a phase in Parts A-K still editing it;
   re-measure HEAD and the ledger before starting a phase.
7. **Concurrent-working-tree risk.** During this research the tree changed under
   the agent (a sibling commit `dd4b1f6` added Part L to the plan; the working tree
   had deleted `internal/stdlib/string/string.go` and added `Lib/string/` and other
   files; `internal/pytypes/dict.go` and others were modified). The 126-file
   inventory here is pinned to HEAD `dd4b1f6`/`f7c9703`; each phase must re-read the
   current HEAD and the ledger, and never touch files belonging to a concurrent
   part. The concurrent `internal/stdlib/string` change is particularly relevant to
   phase 113 and must be reconciled with the ledger before that phase lands.
8. **Legal/scope risks.** Never edit a BSD header in place. Do not copy CPython C
   code; reproduce names, struct layouts, error texts and docstrings with ledger
   provenance only. CPython's PSF-2.0 is GPL-compatible per its own LICENSE table,
   but the person must confirm (section 1.6). The 619 `Copyright 2026` Go files, the
   73 `.py` old-header files, `grammar.y`, the golden `.jsonl` and the carried
   `Lib/`/`Grammar/` are outside the 126 and must not be accidentally relicensed by
   a bulk header edit or a generator change.
9. **Open questions** are listed in section 1.6 (authority/copyright line,
   GPL-2.0-only wording, licence file layout, BSD `LICENSE` retention, PSF docstring
   compatibility, non-Go legacy scope, `legacy.go` retirement, plan path
   corrections). No phase that depends on an open question may silently choose;
   record the person's decision in this spec and the plan before acting.

## Appendix - Measurement commands

```sh
# 126 legacy Go files at HEAD
git grep -lE 'Copyright (2015|2018|2019|2022|2023) The go' HEAD -- '*.go' | wc -l   # 126
git grep -l 'Copyright 2026' HEAD -- '*.go' | wc -l                                  # 619
git grep -lE 'Copyright (2015|2018|2019|2022|2023) The go' HEAD | wc -l             # 204

# Per-file lines
for f in $(git grep -lE 'Copyright (2015|2018|2019|2022|2023) The go' HEAD -- '*.go' | sed 's|^HEAD:||'); do
  printf '%5d %s\n' "$(git show HEAD:$f | wc -l)" "$f"
done

# CPython 3.15.2 oracle
head -30 /home/bennie/.hermes/cache/scratch/cpy315/cpython-3.15.2/Include/patchlevel.h | grep PY_VERSION
wc -l /home/bennie/.hermes/cache/scratch/cpy315/cpython-3.15.2/Objects/object.c \
      /home/bennie/.hermes/cache/scratch/cpy315/cpython-3.15.2/Objects/typeobject.c

# Licence state
head -25 LICENSE
wc -l /usr/share/licenses/spdx/GPL-2.0-only.txt
sha256sum /usr/share/licenses/spdx/GPL-2.0-only.txt
```
