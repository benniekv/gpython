# 10 - The Go pegen Plan

## Overview

**Decision (2026-12-30).** gpython ports CPython's PEG parser generator,
`pegen` (the tool behind `make regen-pegen`), to Go, and generates the Python
parser from CPython 3.15.2's `Grammar/python.gram` instead of extending the
goyacc grammar `internal/parser/grammar.y`. The generated Go parser is written in the
hand-written recursive-descent style of "Handwritten Parsers & Lexers in Go"
(Gopher Academy, 2014): a scanner producing `(token, literal)` pairs, a parser
holding a small token buffer, one function per grammar rule, no tables and no
cgo.

This supersedes:

- `09-hand-written-parser-plan.md` Part 9, which recommended using
  `grammar.y` as the generator's source;
- `02-gpython-work-plan.md` Layer 3 and "What is explicitly out of scope",
  which recommended against porting the PEG generator.

The carried inputs `Grammar/python.gram`, `Grammar/Tokens` and
`Grammar/metagrammar.gram` are CPython's own sources, not this project's
code: they are copied verbatim and must never be edited (sha256 pinned by
`TestCarriedGrammarSHA256` and the directory contents by
`TestGrammarDirectoryIsUnmodifiedCarry`, both in `internal/pegen/grammar_test.go`;
see `Grammar/README.md`). A change to one of them is a re-carry from a new
CPython tag recorded here and in `Grammar/README.md`.

The goyacc parser stays in the tree as the oracle (`ParseGoyacc`/
`ParseStringGoyacc`). It was the production parser until phase 92's gate;
after the gate failed, the user decision of 2026-12-30 switched production to
the pegen-generated parser anyway and recorded the 9.75x slowdown as accepted
(see the switch section at the end of this file).

This file is the plan. The method it builds on is
`08-hand-written-parsers.md` Parts 2 and 3 and the article; the existing
scanner and token layer (`internal/parser/tokens.go`, `internal/parser/scanner.go`,
`cmd/tokcmp/`, phases 38 and 39) are the token source the generated parser
consumes.

## Sources

CPython v3.15.2, `Tools/peg_generator/pegen/`, fetched 2026-12-30 (sizes in
bytes from the GitHub contents API):

| File | Bytes | Role in the port |
|---|---:|---|
| `tokenizer.py` | 3,747 | Filters Python's `tokenize` for the .gram meta-language. |
| `grammar.py` | 9,050 | Grammar model: `Grammar`, `Rule`, `Rhs`, `Alt`, `NamedItem`, `NameLeaf`, `StringLeaf`, `Action`, lookaheads, `Opt`, `Repeat0`, `Repeat1`, `Group`, `Gather`, `Cut`, `Forced`; the `clean`/flatten pass. |
| `grammar_parser.py` | 18,722 | Generated parser for the metagrammar (what `regen-pegen-metaparser` writes). |
| `metagrammar.gram` | 3,702 | The grammar of the .gram language itself, with Python actions. |
| `parser.py` | 12,297 | PEG runtime: `mark`/`reset`, `expect_token`, `expect_soft_keyword`, `positive_lookahead`/`negative_lookahead`, memoization, `call_invalid_rule`, error accounting. |
| `parser_generator.py` | 12,453 | The `.pea` pass: lowers groups, loops, lookaheads, cuts and left recursion; inserts memoization; computes first sets. |
| `c_generator.py` | 33,539 | CPython's C backend: the shape the Go backend replaces. |
| `first_sets.py` | 4,307 | First-set computation on the model. |
| `validator.py` | 3,111 | Rule reference and other checks. |
| `sccutils.py` | 2,636 | Strongly connected components, used for left recursion. |
| `__main__.py` | 6,009 | CLI and the `c` / `python` subcommands. |
| `keywordgen.py` | 2,142 | Generates keyword tables for the C backend. |
| `build.py`, `testutil.py`, `ast_dump.py`, `grammar_visualizer.py`, `python_generator.py` | - | Build helpers, tests and the Python backend; not ported. |

The inputs, from the same tag, carried into the repository in phase 87:

| File | Lines | Bytes | sha256 |
|---|---:|---:|---|
| `Grammar/python.gram` | 1,653 | 76,067 | `36722c947a268326f585c12c1be2b7be62cb8034ad0ccebc85807b41795a30e6` |
| `Grammar/Tokens` | 78 | 1,893 | `df3d2cdd8228a17594316b6feda01e3ea5c3fc2c679778cd7864398540bb3423` |
| `Tools/peg_generator/pegen/metagrammar.gram` | 136 | 3,702 | `5c9603321dda9aea083ddb6c31ab2cfec924fd97c65aae2de18c1aa26db2a18d` |

Measured properties of `Grammar/python.gram` at v3.15.2 (2026-12-30, corrected
2026-12-30 during phase 87):

- **278 rules**: 69 are `invalid_*` special-error rules, 20 carry the
  `(memo)` marker, and **685 alternatives** are in the grammar model. The
  clean dump has 669 lines: the `Clean Grammar:` header plus 668 body lines
  made of 278 rule lines and 390 continuation alternative lines. The 668
  figure originally recorded here counted those body lines, not the model's
  alternatives; both 685 (model alternatives) and 668 (dump body lines) are
  asserted by the phase 87 tests.
- **The actions are C, not Python.** The file references `_PyAST_` 170 times,
  `RAISE_` 167, `EXTRA` 172 and `CHECK_VERSION` 25. `08-hand-written-parsers.md`
  Part 5 and `09-hand-written-parser-plan.md` Part 9 say the actions are
  Python; that is wrong for CPython 3.15, and this file supersedes them.
- The metagrammar (`metagrammar.gram`) has Python actions because it generates
  pegen's own Python parser; the Go port needs Go actions for it.

The oracle commands (they need only `python3.15` and the `Tools/peg_generator`
tree; both were run on 2026-12-30):

```sh
# the clean grammar dump: 669 lines, 278 rule headers
PYTHONPATH=Tools/peg_generator python3.15 -m pegen c Grammar/python.gram Grammar/Tokens > clean.txt
# the generated C parser (with actions); add -q for quiet, --skip-actions to drop them
PYTHONPATH=Tools/peg_generator python3.15 -m pegen -q c Grammar/python.gram Grammar/Tokens -o parser.c
# regenerate the metagrammar parser
PYTHONPATH=Tools/peg_generator python3.15 -m pegen -q python pegen/metagrammar.gram -o grammar_parser.py
```

The article: `https://blog.gopheracademy.com/advent-2014/parsers-lexers/`
(Ben Johnson, "Handwritten Parsers & Lexers in Go", fetched 2026-12-30). Its
method: a `Token` enum, a `Scanner` over a `bufio.Reader` with `read`/`unread`
and `Scan() (tok, lit)`, a `Parser` with a one-token buffer (`scan`/`unscan`),
and one `Parse`-style function per construct that returns a typed value or an
error naming the literal it found and the token it expected.

## Spec

### Part 1 - What the port produces

One Go package `internal/pegen` (the generator library) and one command
`cmd/pegen` (the CLI), plus the generated parser and its runtime
in `internal/parser/`:

| Piece | Source in pegen | Go location |
|---|---|---|
| Grammar scanner | `tokenizer.py` | `internal/pegen/scan.go` |
| Metagrammar parser | `grammar_parser.py` from `metagrammar.gram` | `internal/pegen/metagrammar_gen.go`, generated by the Go pegen itself from `metagrammar.gram`; `meta.go` holds `Parse` and the scanner hook `scanSource`, the hand-written parser is the comparison oracle in `meta_oracle_test.go` |
| Metagrammar actions | Python actions in `metagrammar.gram` | `internal/pegen/meta_actions.go`, one Go action per alternative |
| Grammar model and clean pass | `grammar.py` | `internal/pegen/grammar.go` |
| Validation, first sets, SCCs | `validator.py`, `first_sets.py`, `sccutils.py` | `internal/pegen/analysis.go` |
| Parser generator (.pea pass) | `parser_generator.py` | `internal/pegen/generate.go` |
| Go backend | `c_generator.py` + `python_generator.py` | `internal/pegen/gogen.go` |
| PEG runtime for generated code | `parser.py` + `pegen.c` | `internal/pegenrt/runtime.go` (cursor, mark/reset, expect, lookahead, memo, errors) |
| CLI | `__main__.py` | `cmd/pegen/main.go` |
| Actions | C in `python.gram` | `internal/parser/pegen_actions*.go`, the 453 action entry points and the ported action bodies (phase 90) |

Generated outputs are committed, as `internal/parser/y.go` is today, and regenerated by
a `make` target (`generate-pegen-parser`, phase 88). Building gpython needs no
Python installation and no CPython checkout: `python.gram`, `Tokens` and the
metagrammar are carried in `Grammar/` with the sha256 above.

The generation is wired with `go:generate` entries, as the rest of the repo
does (`internal/parser/parser.go` has the `goyacc` entry today):

| Package | Directive (go:generate) | Output |
|---|---|---|
| `internal/parser` | `go run ../../cmd/pegen generate -pkg parser -o parser_gen.go ../../Grammar/python.gram ../../Grammar/Tokens` | `internal/parser/parser_gen.go` |
| `internal/pegen` | `go run ../../cmd/pegen generate -pkg pegen -memo-all -o metagrammar_gen.go ../../Grammar/metagrammar.gram` | `internal/pegen/metagrammar_gen.go` |

The CLI contract the entries fix: `pegen generate [-pkg name] [-o file]
[-skip-actions] [-memo-all] [-concurrency off|a|ab|abc] <grammar> [<Tokens>]`
writes Go source for the named package to `-o` (stdout when omitted). The
`-memo-all` flag was added in phase 88 (measured fact: `metagrammar.gram` has
no `(memo)` flags and CPython's metagrammar parser is generated by the Python
backend, which memoizes every rule; without it the metagrammar parse of
python.gram took 11 s against 0.26 s for the hand-written parser, and with it
20 ms). `-concurrency` is the flag of Part 8. `go generate -run pegen
./internal/pegen/` reproduces the committed `metagrammar_gen.go` byte for byte.
The `internal/parser/parser.go` entry generates the action parser and writes
the committed `internal/parser/parser_gen.go` (761,820 bytes at phase 90;
phase 91 regenerates it to 783,218 bytes after the action-nil and
`_without_invalid` generator changes, gofmt-clean, sha256
`05484ca8773179abff701a4836e2680c194966218f5fed6ad4c9848ab459c466`);
phase 89 added the `scanSource` adapter with `-skip-actions`, and phase 90
switched the entry to the action layer (the `-skip-actions` mode remains
available to the generator).  `make generate-pegen-parser` runs the same two
commands and is not part of `make generate` until the phase 92 switch (a bare
`go generate ./internal/parser/` also runs the pre-existing
`make_grammar_test.py` entry, which needs python3.4 and is out of this work).
Generated files are never hand-edited.

### Part 2 - The grammar-source question

The user's direction is "just use `python.gram`". That is taken literally:

- `Grammar/python.gram` and `Grammar/Tokens` are carried **verbatim** from
  CPython v3.15.2 (the sha256 above pins them). No hand-edited copy, no
  conversion to yacc.
- The grammar front end reads the file as it is, including the C action
  bodies. An action body is kept as an opaque source string in the model.
- The Go backend does not translate C. For each alternative with an action it
  emits a call to a Go action function keyed by (rule, alternative index) and
  passes the alt's named bindings as arguments. The action
  functions are Go ports of CPython's C actions (`_PyAST_*` builders,
  `CHECK_VERSION`, `RAISE_SYNTAX_ERROR`, `EXTRA`), written and reviewed rule
  by rule in phase 90, not machine-translated. This is the same work as
  phase 42 ("AST builders matching the grammar actions"), now driven by
  `python.gram` instead of `grammar.y`.
- A `--skip-actions` mode generates the parser with no action calls, so the
  structure (accept/reject, rule spans, positions) can be tested in phase 89
  before the actions exist.

### Part 3 - The generated Go shape (the article's method)

The Go backend emits, for each grammar rule, one function:

```go
func (p *Parser) parseExpression() (ast.Expr, bool)
```

with these rules, taken from the article and from pegen's semantics:

- The token stream comes from gpython's scanner (`internal/parser/scanner.go`,
  `internal/parser/tokens.go`): the generated parser walks a `[]Token`, not characters.
  The scanner in the article (`bufio.Reader`, `read`/`unread`, `Scan()`) is
  the shape of the grammar-file scanner the generator itself uses, and of the
  scanner `internal/parser/scanner.go` already is.
- `mark`/`reset` on the token index replaces the article's `scan`/`unscan`
  for arbitrary backtracking: every alternative is tried from the same mark;
  PEG's ordered choice is an if/else chain that takes the first one that
  returns ok.
- Lookaheads, optionals and repetitions are emitted as the runtime helpers
  compiled from the `.pea` pass (phase 88), not as tables over a generated
  automaton.
- Position capture (`EXTRA` in the C backend) and the start/end token pair
  are passed into the action call, as the article's AST builders receive the
  data they need rather than a global.
- Memoization is applied only to the 20 `(memo)` rules by default, matching
  CPython's C backend.  Corrected in phase 88: CPython generates its own
  metagrammar parser with the Python backend, which memoizes every rule and
  has no `(memo)` flags in `metagrammar.gram`; the `-memo-all` flag gives the
  Go backend that policy for the self-hosted metagrammar parser, and the
  default stays flags-only.  First sets are not used by either pegen backend
  (see Part 9).
- No `unsafe`, no cgo, no reflection in the generated hot path.

The generated code is meant to be idiomatic Go that profiles well: no
interface dispatch per token, no map lookups per node, one allocation for the
AST node and action results returned by value.

### Part 4 - The phases

| Phase | Goal | Exit |
|---:|---|---|
| 87 | Grammar front end | `bin/pegen dump` on the carried `python.gram` + `Tokens` produces a clean-grammar dump that is structurally equal to CPython 3.15's pegen dump: the same 278 rule names in the same order, the same alternative structure, the same `invalid_*` and `(memo)` flags; action bodies compare equal as opaque strings. The metagrammar is parsed by the Go parser. `Grammar/python.gram` and `Grammar/Tokens` are in the repo with the sha256 above. |
| 88 | Parser generator, Go backend and runtime | `make generate-pegen-parser` runs the Go pegen over a grammar and writes Go code that compiles. The `.pea` lowering (groups, loops, lookaheads, cuts, left recursion, first sets, memoization) is ported; the runtime is unit-tested (mark/reset, ordered choice, left recursion, `(memo)` caching, cut). The metagrammar is generated by the Go pegen and replaces the hand-written `meta.go`, giving the same parse tree (pegen's own self-hosting bootstrap). The two `go:generate` entries (`internal/parser/parser.go`, `internal/pegen/meta.go`) work and reproduce their committed outputs. The generated code supports the concurrency modes of Part 8: default `ab` (concurrency-safe parser instances plus the scanner-parser pipeline), `ParseParallel` batch entry point, and `c` behind the flag; race-clean tests and the leak check pass. Measured at 88: `metagrammar_gen.go` is reproduced byte for byte; `internal/parser/parser_gen.go` is written gofmt-clean but does not compile until phase 89 adds the scanner hook and phase 90 the action layer, so it is not committed at 88. |
| 89 | `python.gram` structural parser | With `--skip-actions`, the generated Go parser over `python.gram` parses the corpus and agrees with the goyacc parser on accept/reject for valid inputs, on the token span consumed, and on the start/end positions of every rule (the comparators from phases 43 to 45). |
| 90 | AST actions | The C actions of `python.gram` are ported rule by rule to Go builders of the `ast` package; the reflective AST comparator shows the generated parser and the goyacc parser produce equal ASTs over the corpus; `make difftest` stays at or above its baseline. |
| 91 | Error messages | The `invalid_*` rules, `RAISE_SYNTAX_ERROR`, `_PyPegen_expected_token` and the soft-keyword rules reproduce CPython 3.15.2's `SyntaxError` texts and positions (the phase 47 probes, now against `python.gram`). |
| 92 | Performance gate and switch | Parse-only benchmark over the corpus: the generated Go parser against goyacc (a Go comparison) and, separately, a measurement of CPython's C parser on the same input with the same method. The build switches to the generated parser only if it is faster and the equivalence tests of phases 89 to 91 pass. Until then `internal/parser/y.go` stays the build path and the generated parser the competitor. (Superseded by the user decision of 2026-12-30: the switch was applied after the gate failed; y.go is the oracle.) |

Phase 87 starts immediately; 88 to 92 depend on the one before.

### Part 5 - The performance gate

`09-hand-written-parser-plan.md` Part 10 defines the gate: parse only, same
input, same process, same `python.CompileMode`, profiled, switched only when the
new parser is faster. This plan keeps that gate and adds a second comparison
the user asked for: **CPython's own C parser on the same corpus**, so the
claim "faster in Go than the C parser" is measured, not assumed. The C
measurement uses the `pegen`-generated `Parser/parser.c` built into the
CPython 3.15.2 tree already built at
`/home/bennie/.hermes/cache/scratch/cpyt/py3152` (see `SOURCES.md`), parsing
the same files without compiling them.

Recorded honestly: a Go parser that allocates AST nodes will not beat
CPython's `Parser/parser.c` on every file; the gate reports the ratio per file
and the aggregate, and the switch criterion is "faster than goyacc and not
slower than the baseline in `09-hand-written-parser-plan.md` Part 10". The
comparison with C is reported in the phase 92 entry either way.

**User decision (2026-12-30):** the gate is overridden.  The pegen-generated
parser is the production parse path (`parser.Parse`/`parser.ParseString`), the
goyacc entries are `ParseGoyacc`/`ParseStringGoyacc` and remain the oracle,
and the measured 9.75x slowdown is accepted.  The switch details, the
f-string tokenisation and the test outcomes are in Part 11.

### Part 6 - What this plan does not do

- No C backend, no `python` backend, no `build.py` or test harness port.
- No Python at build time: the generator is Go, the inputs are carried.
- No change to `internal/parser/grammar.y`, `internal/parser/y.go` or `make generate-grammar`
  until phase 92.
- The scanner and token layer of phases 38 and 39 are reused, not rewritten;
  phase 38 closed the four `TestScannerTokens` cases with the person by
  replacing the hand-written expectation lists with a CPython 3.15.2
  `tokenize` golden (`internal/parser/testdata/scanner_tokens_golden.jsonl`),
  as hard rule 3 requires; the scanner itself was not changed.

### Part 7 - Phase 87 measured results and recorded deviations

Landed (2026-12-30, uncommitted working tree): `internal/pegen/` with
`scan.go`, `meta.go`, `grammar.go` and `analysis.go`, the CLI
`cmd/pegen` (`make pegen` builds `bin/pegen`), the carried
`Grammar/{python.gram,Tokens,metagrammar.gram}` with
`Grammar/README.md`, and the CPython-generated goldens in
`internal/pegen/testdata/` (`clean_grammar.txt`, `clean_metagrammar.txt`,
`full_grammar.txt` and `README.md`).

Measured evidence (all compared against CPython v3.15.2 pegen with the host's
python3.15, 2026-12-30):

- Token streams: the Go scanner matches pegen's `Tokenizer` token for token on
  both carried grammars: 14,131 tokens for `python.gram` and 979 for
  `metagrammar.gram`, including every type, literal, line and 0-based
  column; the type counts are pinned in `scan_test.go`.
- Clean grammar: `bin/pegen dump Grammar/python.gram Grammar/Tokens` is byte
  identical to the oracle's 669-line clean dump, and the metagrammar clean
  dump is byte identical to its 43-line oracle.
- Full model: `Grammar.StringFull()` with pegen's `SIMPLE_STR = False` is
  byte identical to the oracle's 896-line full dump, so the opaque action
  bodies, binding names and type annotations compare equal.
- Counts: 278 rules, 69 `invalid_*`, 20 `(memo)`, 685 model alternatives;
  668 clean-dump body lines. The trailer (584 bytes) and subheader (403
  bytes) meta values match CPython `ast.literal_eval` (sha256 pinned).
- Analysis: the 278 first sets of `python.gram` match CPython's
  `FirstSetCalculator` exactly; `ComputeLeftRecursives` marks the same 11
  left-recursive rules and 10 leaders; validation and reference checking pass
  on both carried grammars with the carried Tokens file.

Deviations from pegen recorded in the Go code:

- `scan.go`: f-string and t-string prefixes scan as one `TokenString`
  instead of split FSTRING_*/TSTRING_* tokens; malformed numeric literals are
  scanned permissively instead of raising CPython's TokenError. The carried
  grammars contain no f/t strings and every valid number scans identically.
- `meta.go`: the hand-written metagrammar parser does not memoize rule
  results (the parse tree is identical); phase 88 replaces it with the
  pegen-generated parser. `decodeStringLiteral` supports the escapes the
  carried metas need and errors on `\N{...}` and f/t meta values.
- `grammar.go`: every node carries a `Loc Position` (1-based line and column)
  that pegen's model does not have, so a grammar error can report line and
  column.
- `analysis.go`: pegen's quirks are preserved where they affect results
  (`NullableVisitor`'s non-dispatching `visit_LookAhead`, `Gather` visiting
  only its node, the top-level-only SubRule/RaiseRule visits). One deliberate
  difference: `first_sets.py` has no `visit_Forced` and would raise TypeError
  on a forced item in initial position, so Go treats `&&atom` like a
  positive lookahead. SCC ordering is sorted for determinism. Only the
  left-recursion flags and first sets are ported; the `.pea` lowering
  (artificial `_loop`/`_gather` rules, group/loop/lookahead/cut lowering,
  memoization wiring, code emission) is deferred to phase 88.

What phase 88 owed and landed: `parser_generator.py`'s `.pea` pass and rule
lowering in `internal/pegen/generate.go`, the Go backend in
`internal/pegen/gogen.go`, the PEG runtime in `internal/pegenrt/`, the CLI
`generate` subcommand, `make generate-pegen-parser`, and the self-hosted
generated metagrammar parser; see Part 9 for the measured results.  The CLI
`c` and `python` subcommands stay unimplemented: the Go port has the Go
backend only.

### Part 8 - Concurrency in the generated parser

The user's decision of 2026-12-30 (answers to the three gap questions):
**the generator supports all four modes (D), the default generated code uses A
and B**; the generated package exposes a batch API while `Parse` stays
sequential and single-goroutine; the gates are equivalence, race-clean tests and
the benchmarks below.

What the Go backend emits, per `-concurrency` flag value (`ab` default,
`off`, `a`, `ab`, `abc`):

- **A - concurrency-safe parser instances.** No package-level mutable state:
  the parser struct owns the token cursor, the memo table, the error state and
  the current token. Every generated rule is a method on that struct. Two
  parsers can run on two goroutines with no shared mutable object. `Parse`
  stays sequential and is owned by one goroutine. The generated package also
  emits `ParseParallel(sources, workers)`, which runs one parser per source on
  `workers` goroutines (0 means `GOMAXPROCS(0)`), returns one result per source
  in input order, and contains any per-source failure in that source's result.
- **B - scanner-parser pipeline (default, on for large inputs).** The token
  stream is produced by a scanner goroutine over a channel while the parser
  consumes it through its lookahead and history. PEG parsing is forward-only,
  so the parser keeps the tokens it has consumed for `mark`/`reset` and reads
  ahead only. A source at or above a threshold (a generated constant, set from
  the measurement) takes the pipeline; a shorter source takes the slice path,
  which has no goroutine. On an error the parser closes a done channel so the
  scanner goroutine exits; a leak test asserts the goroutine count returns to
  its baseline.
- **C - speculative parallel sub-parse (selectable, off unless `-concurrency`
  enables it).** Selected alternatives of the grammar's choices are attempted
  on goroutines; the result is chosen in grammar order (the first alternative
  that succeeds wins) and the others are cancelled, so PEG ordered-choice
  semantics, error selection and positions are unchanged. Off in the default
  because it burns CPU on lookahead and is not needed to be faster on the
  corpus; it is the mode a benchmark can turn on to test the claim.
- **D - the flags.** `pegen generate [-pkg] [-o] [-skip-actions]
  [-concurrency=off|a|ab|abc] grammar [Tokens]`. The two `go:generate`
  entries keep the default (`ab`).

Gates (the user's answer 3):

- phases 89 to 91 are unchanged: the generated parser stays equivalent to the
  goyacc parser;
- `go test -tags=ci -race` on the generated parser's tests, the pipeline, the
  batch entry point and the speculative mode (when generated) is clean, with
  the goroutine-leak assertion;
- a benchmark records parse wall time over the corpus at 1, 2, 4 and 8 workers
  (the batch API), the single-source time with and without the pipeline, and
  the ratio against phase 88's parser; single-source parse is not slower than
  the phase 88 parser (B is used only where it wins, which the threshold
  encodes).

This work lands in phase 88 (the Go backend and runtime) and is measured in
phase 92; the `ab` default is what phases 89 to 92 use.


### Part 9 - Phase 88 measured results and recorded deviations

Landed (2026-12-30, uncommitted working tree; the production files and the
new test files are listed in the phase 88 entry of `IMPLEMENTATION_PLAN.md`):
`internal/pegen/generate.go` (the `.pea` lowering: artificial `_tmp`, `_loop0`,
`_loop1` and `_gather` rules, groups, repeats, lookaheads, cuts, left
recursion and memoization selection), `internal/pegen/gogen.go` (the Go
backend), `internal/pegen/meta_actions.go` (the Go actions of
metagrammar.gram), the generated `internal/pegen/metagrammar_gen.go`,
`internal/pegenrt/runtime.go` (the PEG runtime), the `pegen generate` CLI, the
`make generate-pegen-parser` target and the phase 88 tests. `Parse` in
`internal/pegen/meta.go` now runs the generated parser; the hand-written
parser lives on only as the comparison oracle in `meta_oracle_test.go`.

Measured evidence (2026-12-30):

- Self-host: the generated metagrammar parser and the hand-written oracle
  produce deeply equal `*Grammar` models (positions included) and equal clean
  and full dumps for both carried grammars; the clean and full dumps still
  match the CPython v3.15.2 goldens.  Parsing python.gram (76 KB, 14,131
  tokens) takes 10.5 ms on the slice path and 9.3 ms through the pipeline
  (the hand-written oracle takes 169 ms; without `-memo-all` the generated
  parser took 11 s).
- Reproducibility: `go generate -run pegen ./internal/pegen/` reproduces
  `metagrammar_gen.go` (60,079 bytes) byte for byte, and the in-process test
  `TestMetagrammarGeneratorIsReproducible` does the same.
  `make generate-pegen-parser` runs the two entry commands and writes the
  same `metagrammar_gen.go` plus `internal/parser/parser_gen.go` (699 KB, gofmt-clean).
- `internal/parser/parser.go` entry: runs and writes `internal/parser/parser_gen.go`, which at
  phase 88 does not compile: it needs `scanSource` (phase 89 adapter) and the
  action functions `actionFile0` etc. (phase 90), and its generated soft
  keyword set is named `pegenSoftKeywords` so it does not collide with the
  existing `softKeywords` in `internal/parser/tokens.go`.  The output is therefore not
  committed; phase 89 owns the scanner adapter and phase 90 the actions.
- Runtime: `go test -tags=ci ./internal/pegenrt/` covers mark/reset,
  expect_token/expect_literal/keyword/soft keyword, ordered choice,
  lookahead, memo lookup/store/cached failure, cut, furthest-failure
  accounting, ForcedError, the streaming parser with early Cancel and the
  goroutine-leak check, and the Clone/Adopt/Cancelled speculation helpers;
  `go test -tags=ci -race` is clean.
- Concurrency (Part 8): implemented in all four `-concurrency` modes;
  default `ab`.  Generated code has no package-level mutable state; each
  `PegParser` embeds its own `*pegenrt.Parser`.  `ParseParallel(sources
  [][]byte, workers int) []ParseResult` returns one result per source in
  input order; the pipeline runs the scanner on its own goroutine with a
  batch channel (`pegenStreamBatch = 4096`) and threshold 32 KiB
  (`pegenPipelineThreshold = 32768`); `abc` emits per-alternative methods
  run on cloned parsers with ordered selection, cut and error propagation,
  and a shared atomic cancel flag.  Benchmarks on the host (Intel Ultra 7
  155H, `go test -bench BenchmarkParse -benchtime=1s ./internal/pegen/`,
  2026-12-30): metagrammar 3.7 KB slice 576 us, pipeline 621 us (below the
  threshold, so it takes the slice path); python.gram 76 KB slice 10.54 ms,
  pipeline 9.29 ms, single-source `Parse` 9.31 ms; `ParseParallel` on eight
  copies of python.gram: 1 worker 75.0 ms, 2 workers 45.6 ms, 4 workers
  27.3 ms, 8 workers 19.5 ms (1.0x, 1.65x, 2.74x, 3.84x).  The speculative
  `abc` parser's results are compared with the sequential parser under
  `-race` in a generated temporary module over ordered-choice, cut and
  action-error inputs, with a goroutine-leak assertion.
- Existing test that now fails: `cmd/pegen/main_test.go`'s
  `TestGenerateBackendDeferred` asserts that a bare `pegen generate` exits 1
  and prints "phase 88"; the command is now implemented and a bare `generate`
  is a usage error (exit 2).  The test is obsolete (it encoded the phase 87
  deferral); it is existing test code, so phase 88 neither edits nor weakens
  it and it is reported for a test-only commit.

Deviations and corrections recorded in phase 88:

- `parser_generator.py` does not compute first sets and neither pegen
  backend uses them in code generation: `first_sets.py` is a standalone
  diagnostic.  The Go backend does not guard alternatives with first sets
  because `FirstSetCalculator.visit_Alt` subtracts a negative lookahead's
  terminals from the whole alternative's set (for example `!NAME NAME` gets
  an empty set), so a guard built from it would reject valid input.
- Memoization: default is the C backend policy (`(memo)` flags only);
  `-memo-all` is the Python backend policy CPython uses for its metagrammar
  parser, and the self-host uses it (see above).
- The Go backend maps a grammar type annotation to a Go type through a type
  map, and an unmapped annotation becomes `any`; the `pegen` package gets the
  metagrammar model map (`MetaTypes`, `MetaRuleTypes`).  Action functions are
  named `action<RuleCamel><AltIndex>` and receive `(p *pegenrt.Parser,
  bindings in grammar order)`.  The generated file relies on a package-level
  scanner hook `scanSource(src []byte, emit func(pegenrt.Token) bool) error`
  that the hosting package provides (phase 88 defines it in
  `internal/pegen/meta.go`).
- The runtime takes `[]pegenrt.Token` (kind name, text, 1-based line and
  column) rather than gpython's `parser.Token` so generated code in any
  package needs no import cycle; the conversion is at the scanner hook.
- The scanner-parser pipeline batches 4096 tokens per channel send; with
  per-token sends it was 7-12% slower than the slice path even at 1 MiB.  The
  32 KiB threshold encodes the measured crossover (metagrammar below it uses
  the slice path; python.gram above it is about 12% faster through the
  pipeline).
- The `action` rule's Go result type is `*Action` (via `RuleTypes`) so the
  model's brace position is kept; `Item`/`Plain`/`LookaheadOrCut` map to the
  model interfaces.  The FSTRING_* alternatives of `target_atom` are
  unreachable with the phase 87 scanner (f-strings scan as one STRING token)
  and are covered by direct action tests.
- Phase 88 makes no change to `internal/parser/grammar.y`, `internal/parser/y.go`,
  `make generate-grammar` or `go.mod`; `internal/parser/grammar.y` remains the build
  path until phase 92.

Phase 89 measured facts (recorded in the phase 89 entry of
`IMPLEMENTATION_PLAN.md`; see there for the file list and counts):
`internal/parser/parser_gen.go` is generated with `-skip-actions` (593,246 bytes) and
compiled beside the goyacc parser; the adapter maps the hand-written scanner
tokens to `pegenrt.Token`, the generated code filters hard keywords from NAME
(`pegenHardKeywords`) and gates `invalid_*` rules behind
`Parser.InvalidRules()`, and in `--skip-actions` mode every matched rule
records its token span through `pegenrt.Parser.NoteRule`.  Over the 85-file
corpus both parsers agree on accept/reject, consumed token span and 1,465,541
rule start/end positions; 141 goyacc AST start positions lie inside f-string
STRING tokens because the phase 38 scanner emits an f-string as one STRING
token (a recorded phase 87 deviation), which does not affect the rule spans.

Phase 90 measured facts (recorded in the phase 90 entry of
`IMPLEMENTATION_PLAN.md`; see there for the file list and counts): the Go
backend emits `action<Rule><AltIndex>(p.Parser, bindings...)`; the action
entry points (`internal/parser/pegen_action_names.go`, 453 of them) take
`args ...any` and dispatch to `runPegenAction` in
`internal/parser/pegen_actions.go`, whose helper half
(`pegen_actions_helpers.go`) ports `Parser/action_helpers.c`.  `EXTRA` is
carried as a `pegenrt.AltSpan` set by `p.SetAltSpan(mark, p.Mark())` just
before the action call (no action signature change); the action parser
records the rule-span trace too, so the phase 89 structural comparator still
passes unchanged.  `TestPegASTComparator` over the 85 corpus files: 85
accepted by both, 83 equal `ast.Dump` trees, 2 classified deviations
(`internal/pytypes/tests/fstrings.py`, `internal/pytypes/tests/walrus.py`) because the phase 38/87 scanner
emits an f-string as one STRING token and the action layer builds `Str` where
goyacc builds `JoinedStr`/`FormattedValue`; 0 unexpected differences.  The
expression name/number default actions are normalized to `ast.Name`/`ast.Num`
(CPython's `_PyPegen_name_token`/`_PyPegen_number_token`); the ast package
lacks the 3.10+ nodes (Match/patterns, TypeAlias/TypeParam, TryStar, Await,
Async*, TemplateStr), whose action cases report an error (async def builds a
plain FunctionDef to keep parse acceptance) and are recorded deviations.  The
`invalid_*` actions raise a generic `*pegenrt.SyntaxError` in phase 90; phase
91 owns the exact texts and the `SetInvalidRules(true)` second pass.

Phase 91 measured facts (recorded in the phase 91 entry of
`IMPLEMENTATION_PLAN.md`; see there for the file list and counts): the
generated parser reproduces CPython 3.15.2's error type, message, line,
offset and end position for 309 of 338 golden probes, with 29 classified
deviations and 0 unexpected; the golden is
`internal/parser/testdata/pegen_error_golden.jsonl` (oracle python3.15.2 at
`/home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15`, generated
2026-12-30, command in the golden header).  The generator now treats a nil
action result as a failed alternative and disables the invalid rules while a
`_without_invalid` rule runs; `parser_gen.go` is 783,218 bytes (sha256 above)
and `metagrammar_gen.go` is unchanged (64,030 bytes, sha256
`39f604665dff1241bca8abb73543462f60845a6c5a4cf90a4d320e915d739d3e`).
Correction recorded in phase 91: CPython 3.15.2 has no
`_PyPegen_expected_token` or `expected_after`; the expectation texts come
from the `invalid_*` rules and the forced-item helpers
`_PyPegen_expect_forced_result`/`_PyPegen_expect_forced_token` (ported with
the token-range location), and the generic fallback is
`_Pypegen_set_syntax_error`'s "invalid syntax" at the last token the first
pass filled.  The phase 91 scanner changes make `scanNumber` use
`scanPythonNumber`, update the unterminated-string texts and report
unmatched/mismatched brackets, line-continuation errors and unindent
mismatches; tab/space consistency (TabError) remains a classified scanner
deviation, as do f/t-string single-token errors, match patterns, type
parameters and except*.  `ParsePeg` keeps its structural no-error-on-mismatch
contract; `ParsePegAST` is the error-reporting entry that runs the two-pass
protocol.

### Part 10 - Phase 92 measured results and the gate verdict (2026-12-30)

The gate failed: the pegen-generated Go parser is 9.75x slower than the
goyacc parser on the 85-file corpus total and loses on all 85 files.  At the
time of measurement the build path stayed on `grammar.y`/`y.go`; the user
decision of 2026-12-30 later switched production to pegen anyway and accepted
the slowdown (Part 11).

Host and versions: Intel Core Ultra 7 155H (22 threads), Go 1.27.5
linux/amd64, CPython 3.15.2 at
`/home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15`.

Harness: `internal/parser/pegen_bench_test.go` adds `BenchmarkParseGoyacc`,
`BenchmarkParsePegen`, `BenchmarkParseBoth` (interleaved per file),
`BenchmarkParsePerFile`, and the env-gated `TestParsePerFileTable`
(`GPYTHON_PARSE_BENCH=1`).  It parses the same 85 files as
`corpusFiles`, in `python.ExecMode`, plus `Grammar/python.gram` as the stress
case (which is not Python source: all three parsers reject it, CPython at
line 3, so its time is the rejection path: goyacc 11.2 us, pegen 145.5 us,
CPython 606.7 us).  The gate constants live in the test:
`parseGateMinMargin = 0.20`, `parseGateMaxLossFrac = 0.10`.

Commands and results:

```bash
go test -tags=ci -run '^$' -bench '^BenchmarkParse(Goyacc|Pegen|Both)$' \
    -benchmem -benchtime=3s ./internal/parser/
GPYTHON_PARSE_BENCH=1 go test -tags=ci -run '^TestParsePerFileTable$' -v ./internal/parser/
```

- `BenchmarkParseGoyacc`: 32.57 ms/op, 8,868,391 B/op, 157,698 allocs/op
  (35.05 ms/op in the profile run).
- `BenchmarkParsePegen`: 437.12 ms/op, 380,936,246 B/op, 486,091 allocs/op.
- `BenchmarkParseBoth`: goyacc 404,912 ns/file, pegen 3,605,373 ns/file,
  `pegen/goyacc` 8.904 (8.9x-9.2x across runs).
- Per-file table: goyacc total 32,422.9 us, pegen total 316,050.0 us,
  aggregate ratio 9.748 (margin -874.8%), pegen wins 0, losses 85
  (100% loss fraction).  Per-file ratios range from 1.89x
  (`examples/embedding/lib/REPL-startup.py`, 4.8 us vs 9.7 us) to 14.4x
  (`internal/pytypes/tests/float.py`); the small files are the least bad and every file
  is slower.
- Allocations: the pegen parser allocates 43x the bytes and 3.1x the objects
  of goyacc over the same corpus.

Profile (`go test -run '^$' -bench '^BenchmarkParsePegen$' -cpuprofile ...`
and `-memprofile`, `go tool pprof -top`): goyacc time is
`yyParserImpl.Parse` 40.05% flat / 88.54% cum and `yyLex.Lex` 39.92% cum
(with `regexp.tryBacktrack` 10.33% cum inside the scanner).  Pegen time and
allocations are dominated by the runtime, not by parsing:
`pegenrt.(*Parser).NoteRule` is 63.86% of allocated bytes and 14.47% of CPU
cum (`memprofile -alloc_space`), and `MemoStore` is 23.93% of allocated
bytes; the map operations behind the memo table and keyword lookups are
16.56% (`mapassign`) and 13.63% (`mapaccess2`) of CPU cum.  The action
dispatch allocates through `runPegenActionBody` (15.70% of allocation
objects) and the scanner adapter's `queueAt` is 18.04% of allocation
objects.  The gate's profile condition (no single function dominating the
loss) also fails: `NoteRule` alone is nearly two thirds of the allocation
volume.

CPython C parser comparison (one-off measurement, not a build or test
dependency): script
`/home/bennie/.hermes/cache/scratch/bench_c_parser.py`, run as

```bash
/home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15 \
    /home/bennie/.hermes/cache/scratch/bench_c_parser.py
```

It parses each of the 85 files with
`compile(src, path, 'exec', ast.PyCF_ONLY_AST)` in a warm loop to at least
50 ms per file.  Output: CPython 3.15.2 total 71,156.6 us.  Go goyacc is
faster than CPython's C parser on 84 of 85 files and 2.20x faster on the
corpus total (32.4 ms vs 71.2 ms); Go pegen is slower than CPython's C
parser on all 85 files and 4.44x slower on the corpus total (316.1 ms vs
71.2 ms).

What would have to change for the generated parser to win: drop the
per-rule trace append from the production action path (`NoteRule`; the
structural comparator can enable it), replace the `map[memoKey]` memo table
with a flat rule/position table, and replace the variadic `args ...any`
string-switch action dispatch with direct typed action calls.  Those are
structural changes across the generator, runtime and action layer, not a
minimal fix, and the gap is 9-10x, so phase 92 records the measurement and
leaves the build on goyacc as the gate requires.

### Part 11 - The switch to pegen (user decision 2026-12-30)

**Decision.** The user decided to stop using the goyacc sources as the primary
parser and switch the production parser to the pegen-generated parser even
though phase 92's performance gate failed.  The measured 9.75x slowdown is
recorded as accepted.  `parser.Parse(in, filename, mode)` and
`parser.ParseString(in, mode)` dispatch to the pegen parser for exec, eval and
single; the goyacc entry points are renamed `ParseGoyacc` and
`ParseStringGoyacc` (behaviour and doc comments kept) and remain the oracle
for the comparators and benchmarks.  `internal/compile`, `cmd/testparser` and
`cmd/freeze` keep calling `parser.Parse` and now use pegen.

**F-string tokenisation.**  The pegen scanner adapter (`scanSource`) now
expands an f-string in the hand-written scanner (`scanner_fstring.go`) into
the token stream `Grammar/python.gram` expects: `FSTRING_START` (prefix and
quote text), `FSTRING_MIDDLE` pieces, each replacement field's ordinary
tokens including `{`/`}`/`:`/`!`/conversion `NAME`/debug `=`, and
`FSTRING_END`.  Nested same-quote strings, nested f-strings, comments and
backslashes in field expressions, doubled-brace escapes, conversions and
nested format-spec fields follow the goyacc scanner's shapes and error texts;
the debug `=` literal (`x=`) is emitted as `FSTRING_MIDDLE` before the field's
`{`.  The `Fstring*` actions now merge adjacent literals and leave the debug
literal to the scanner, so the pegen AST matches goyacc's
`JoinedStr`/`FormattedValue` shape.  `TSTRING_*` stays phase 31: a `t"..."` or
`t'...'` literal remains one `STRING` token and is never classified as an
f-string.  `TestPegASTComparator` over the 85 corpus files: **85 equal, 0
classified deviations, 0 unexpected** (the two f-string entries were removed
from the classified list).  The `TestPegErrorComparator` now matches
`phase47_walrus_30` as well (310 matches, 28 classified).  To align the
structural comparator's token-position oracle with the now-visible f-string
tokens, the goyacc lexer's `appendExprTokens` adds the base column on the
expression's first line and its `}`/`:` past a conversion use the delimiter's
actual position; those are oracle position fixes only.

**Scanner and REPL follow-ups.**  The switch exposed two hand-written scanner
gaps that the goyacc lexer did not have: comment-only lines indented
differently from the enclosing block were treated as INDENT/DEDENT tokens
(now ignored, matching CPython), and single mode lacked the terminating
NEWLINE the interactive grammar's `single_compound_stmt NEWLINE` expects after
a DEDENT (now queued once at EOF).  With those fixes the `Lib/` import probe
is green and `internal/repl` prompts for continuation on pegen's "expected an
indented block" error.  The embedded standard library is the first `sys.path`
entry, spelled with the marker `"..."` (`python.EmbeddedLibMarker`; there is no
GPYTHONPATH); `bin/gpython` imports `importlib` through it.

**Modes and error conversion.**  `ParsePegASTMode(src, mode)` selects the
start rule: `file` for exec (through the generated `pegenParseSource`,
including the scanner-parser pipeline), `eval` for eval and `interactive` for
single (`parseEval`/`parseInteractive`).  All three run the two-pass error
protocol and return `ast.Mod` (`*ast.Module`, `*ast.Expression`,
`*ast.Interactive`).  `Parse` reads the source, calls `ParsePegASTMode` with
the filename so error positions and virtual filenames are right, and converts
a `*pegenrt.SyntaxError` to a
`*python.Exception` of `python.SyntaxError`, `python.IndentationError` or `python.TabError`
carrying CPython 3.15.2's message and `filename`, `lineno`, `offset`, `line`,
`end_lineno` and `end_offset` (python.MakeSyntaxError's contract kept).
`ParseString` dispatches to `Parse` with the virtual filename `<string>`.

**Tests and outcomes after the switch.**  New tests:
`internal/parser/pegen_fstring_test.go` (token stream, nested quotes/nested
f-strings, debug/spec AST, t-string not f-string) and
`internal/parser/pegen_mode_test.go` (eval/single modes, error positions,
`Parse` dispatch, py exception conversion).  Mechanical oracle renames in
`pegen_ast_compare_test.go`, `pegen_compare_test.go`, `pegen_bench_test.go`
and `grammar_test.go` call `ParseStringGoyacc`/`ParseGoyacc`; no existing
assertion was changed.  The f-string and phase47_walrus_30 classifications
were removed because those probes now match.  Full gate: the registered
package test set keeps its baseline failures and adds two: one gpytest case,
`test.test_compile.TestSpecifics.test_debug_assignment` (single-mode pegen
accepts `__debug__ = 1`; gpython has no `__debug__` assignment check and goyacc
happened to reject the input without a trailing newline; gpytest detail lines
555 -> 556), and `internal/repl` `TestREPL` fails only its stale `if` offset
expectation (pegen reports offset 3 vs goyacc's 2; the continuation prompts
pass after the repl.go update).  `internal/compile` `TestCompile` (already
failing) gains three error-text differences for `f() = 1`, `f() += 1`,
`del f()` (CPython 3.15 pegen texts replace the goyacc 3.4 texts).
`TestGrammar`, `TestParserGeneratorIsReproducible` (stale phase 89 test) and
the four `TestScannerTokens` cases are unchanged baseline failures;
`internal/stdlib`'s Lib import probe is green again after the comment-indent
fix.  `make test` and `make difftest` (62 files, 55 pass both, 0 fail both, 1
disagree, 6 oracle failures) stay at the baseline apart from those recorded
differences.

**Verification.**  `go build ./...`, `go vet ./...`, `gofmt -l -s .` (baseline
`cmd/tokcmp/corpus.go` only), staticcheck on the touched packages,
`go generate -run pegen ./internal/parser/ ./internal/pegen/` (both generated
files unchanged; `parser_gen.go` sha256 `05484ca8773179abff701a4836e2680c194966218f5fed6ad4c9848ab459c466`,
`metagrammar_gen.go` `39f604665dff1241bca8abb73543462f60845a6c5a4cf90a4d320e915d739d3e`),
and the real `bin/gpython` probes importing `importlib` and running a small
f-string script all pass.

### Verification

- Phase 87: `go test -tags=ci ./internal/pegen/` including a test that parses
  the carried `python.gram` and compares the clean-grammar dump with a golden
  copy generated from CPython's pegen (`internal/pegen/testdata/clean_grammar.txt`,
  generated 2026-12-30, alongside the command that produced it), the
  metagrammar clean dump and the full model golden.
- Phase 88: `make generate-pegen-parser` reproduces the committed generated
  file byte for byte; `go test ./internal/pegenrt/`.
- Phase 89 to 91: the comparators of phases 43 to 45 and the difftest.
- Phase 92: the benchmark and the profile, with the numbers in the phase entry.
