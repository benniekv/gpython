# 02 - Language, compiler and VM PEPs

## Overview

The 43 PEPs in group **L** change what a Python program parses to, compiles to
or executes as. Every one is normative unless its disposition says otherwise
(`06-register.md`). The table gives the requirement in one line, the spec that
holds the detail, the phase that lands it and the test style
(`01-conformance-rules.md` Rule 6).

The detailed research for these PEPs is in
`02-language-upgrade/01-language-gap.md` (per-version tables, grammar and
opcode changes), `02-language-upgrade/03-web-research-language-semantics.md`
(the measured semantics) and `02-language-upgrade/02-gpython-work-plan.md`
(which layers each feature touches).

## Sources

- `specs/02-language-upgrade/01-language-gap.md`
- `specs/02-language-upgrade/03-web-research-language-semantics.md`
- `specs/02-language-upgrade/02-gpython-work-plan.md`
- `specs/05-peps/06-register.md`
- `https://peps.python.org/` - the PEP pages, metadata checked against the
  index on 2026-12-30.

## Spec

### The requirement table

| PEP | Requirement for gpython | Detailed spec | Phase | Test |
|---:|---|---|---|---|
| 263 | Honour a source encoding cookie on line 1 or 2 (`# coding: ...`); the default stays UTF-8 (3120). | `01-language-gap.md` (lexer) | not named | parser token test with a latin-1 cookie |
| 3120 | Source with no cookie is UTF-8. | `01-language-gap.md` | 33 for the 3.15 default | parser difftest case |
| 3131 | Identifiers accept Unicode XID_Start/XID_Continue, NFKC-normalised. | `01-language-gap.md` | not named | parser and symtable case |
| 448 | `*` and `**` in calls, assignments, displays and subscripts, with the invalid orders rejected. | `01-language-gap.md` G2 | 18 (done) | compile golden + `internal/vm/tests/` |
| 465 | `@` operator: `BINARY_MATRIX_MULTIPLY` and `__matmul__`/`__rmatmul__`/`__imatmul__`. | `01-language-gap.md` | not named | difftest case |
| 468 | `**kwargs` preserves insertion order of the call's keywords. | `01-language-gap.md` | 2 (ordered dict) | unit test in `internal/pytypes/` |
| 479 | A `StopIteration` raised inside a generator becomes `RuntimeError` (3.7 default). | `01-language-gap.md` | not named | difftest case |
| 487 | `__init_subclass__` and `__set_name__` run at class creation. | `01-language-gap.md` | not named | difftest case |
| 492 | `async`/`await`, `async for`, `async with`, coroutine objects, the async iteration builtins. | `01-language-gap.md` | 26 | difftest case |
| 498 | f-strings: `JoinedStr`/`FormattedValue`, conversion, format spec, the `=` debug form. | `03-web-research-language-semantics.md` | 20 (done) | difftest case |
| 515 | Underscores in numeric literals, with the rejection rules. | `01-language-gap.md` | 19 (done) | parser token test + difftest |
| 520 | Class attribute definition order is preserved in the class namespace. | `01-language-gap.md` | 2 (ordered dict) | unit test in `internal/pytypes/` |
| 525 | Async generators: `asend`/`athrow`/`aclose`. | `01-language-gap.md` | 26 is the natural home; no phase names it | difftest case |
| 526 | Variable annotations: `AnnAssign`, `__annotations__` on modules, classes and functions. | `01-language-gap.md` | 21 (done) | compile golden + difftest |
| 530 | Async comprehensions. | `01-language-gap.md` | 26 is the natural home; no phase names it | difftest case |
| 563 | Superseded by 649/749; do not implement the `__future__` string form. | `03-web-research-language-semantics.md` | 30 | covered by 649 |
| 570 | Positional-only parameters (`/`), `posonlyargs`, the runtime signature rules. | `01-language-gap.md` | 21 (done) | compile golden + difftest |
| 572 | Assignment expressions `:=`, target binding, the comprehension and class-body restrictions. | `01-language-gap.md` | 22 (done) | compile golden + difftest |
| 593 | `__annotations__` semantics for function and variable annotations (flexible annotations). | `03-web-research-language-semantics.md` | 21/30 | difftest case |
| 614 | Relaxed decorators: `@` takes any named expression. | `01-language-gap.md` | 37; landed in 16 | compile golden + difftest |
| 617 | The accepted language is the PEG grammar `Grammar/python.gram`; the PEG parser generator is ported to Go and generates the parser (the C generator itself is not adopted). | `02-language-upgrade/10-go-pegen-plan.md` | 87-92 | clean-grammar dump equality, corpus equivalence, performance gate |
| 626 | Precise line numbers: code-object line table, tracebacks, `co_lines`. | `01-language-gap.md` | not named | compile golden |
| 634 | `match` statement: the nine `Match*` nodes, patterns, guards, `__match_args__`. | `03-web-research-language-semantics.md` | 25 | difftest case |
| 635 | The motivation half of 634; no separate requirement. | `03-web-research-language-semantics.md` | 25 | covered by 634 |
| 636 | The tutorial half of 634; no separate requirement. | `03-web-research-language-semantics.md` | 25 | covered by 634 |
| 649 | Deferred annotation evaluation with `__annotate__` and `annotationlib`-style access. | `03-web-research-language-semantics.md` | 30 | difftest case |
| 654 | Exception groups, `BaseExceptionGroup`, `except*`, the group match rules. | `03-web-research-language-semantics.md` | 24 | difftest case |
| 657 | Fine-grained error locations: column offsets and the caret in tracebacks. | `01-language-gap.md` | not named | difftest case |
| 661 | `sentinel` builtin type. | `01-language-gap.md` Gap 6 | 35 | unit test + difftest |
| 667 | Defined `locals()` semantics: optimized scopes return independent snapshots, `frame.f_locals` is a live write-through proxy, `exec`/`eval` see it. | `03-web-research-language-semantics.md` | 36 | difftest case |
| 678 | Exception `__notes__` and `add_note()`. | `01-language-gap.md` | not named | difftest case |
| 686 | UTF-8 mode is the default on every platform (locale and `open()` defaults). | `03-web-research-language-semantics.md` | 33 | difftest case |
| 695 | Type parameters on functions, classes and `type` aliases; annotation scopes. | `03-web-research-language-semantics.md` | 28 | compile golden + difftest |
| 696 | Type parameter defaults. | `01-language-gap.md` | 37 | difftest case |
| 701 | The 3.15 f-string grammar: any expression, same-quote nesting, the `FSTRING_*` tokens. | `03-web-research-language-semantics.md` | 29 | parser tokens + difftest |
| 709 | Comprehensions compile inline (no nested function frame), with the `LOAD_FAST_AND_CLEAR` shape. | `01-language-gap.md` | 23 | compile golden + difftest |
| 749 | The implementation half of 649 (`annotationlib`, the descriptor protocol). | `03-web-research-language-semantics.md` | 30 | difftest case |
| 750 | Template strings: `t`/`T` prefix, `Template`, `Interpolation`, `string.templatelib`. | `03-web-research-language-semantics.md` | 31 | difftest case |
| 758 | `except` and `except*` accept an unparenthesised expression list. | `03-web-research-language-semantics.md` | 37 | difftest case |
| 765 | A `return`/`break`/`continue` that exits a `finally` block raises `SyntaxWarning`. | `01-language-gap.md` | not named | compile warning test |
| 798 | Unpacking in comprehensions (`[*x for ...]`), using `Starred` elements and a `DictComp` with `value=None`; measured CPython 3.15.2 `ast.comprehension._fields` has no unpack flags. | `01-language-gap.md` | 37 | difftest case |
| 800 | Disjoint bases in the type system raise `TypeError` at class creation. | `01-language-gap.md` | not named | difftest case |
| 814 | `frozendict` builtin. | `01-language-gap.md` | 34 | unit test + difftest |

### What the table shows

- The parser, compiler and VM obligations already landed are 448, 498, 515, 526,
  570, 572, 614 (landed early in phase 16) and 709, 654, 661, 667, 686, 695,
  701, 750, 758, 798, 814 are scheduled in phases 23 to 37.
- The PEPs whose feature has no phase named for it yet: 263, 3120 and 3131
  (lexer rules), 465, 479, 487, 520, 525, 530, 593, 626, 657, 678, 765 and 800.
  Some are small and belong beside an existing phase: 465 with phase 17's
  opcodes, 520 with phase 2's ordered dict, 525 and 530 with phase 26, 593 with
  phases 21/30, 626 and 657 with the traceback work, 678 with phase 3's
  exception types. Each needs a plan row before it can be called done.
- 563, 635 and 636 carry no separate work; they are the superseded PEP and the
  rationale and tutorial of 634.

### The language that comes from the grammar, not the PEPs

A few 3.15 grammar rules are in `Grammar/python.gram` and in no PEP: the
`except`/`except*` parenthesisation, type-parameter syntax details, the `lazy`
soft keyword of PEP 810 (group I), and the soft-keyword rule for `match`,
`case`, `type`, `lazy` (phase 46). `01-language-gap.md` records the grammar
differences; a grammar change with no PEP is still a requirement because the
oracle is CPython 3.15.2 (Rule 2).

### Verification

The group is checked by:

- `make difftest`: every differential file under `internal/vm/tests/` and `internal/pytypes/tests/`
  gives identical stdout under `python3.15` and `bin/gpython`.
- `go test -tags=ci ./internal/parser/ ./internal/compile/ ./internal/symtable/ ./internal/vm/`: the golden-data
  style 4 tests. Known golden drift is recorded in the phase entries (hard rule
  3).
- A probe script per PEP in the phase that lands it, with its measured output
  pasted into the phase entry, as phase 16 did for importlib.
