# 09 - Hand-written Parser and Lexer: the Plan

## Overview

**The decision: keep goyacc running, and build our own hand-written parser
and lexer alongside it. Both will exist.**

> **Superseded in part, 2026-12-30.** The user directed that CPython's
> `pegen` (regen-pegen) be ported to Go and used to generate the parser from
> `Grammar/python.gram` in the hand-written style of the Gopher Academy
> article, instead of extending `grammar.y`. See
> `10-go-pegen-plan.md`. The goyacc parser stays as the oracle until the new
> parser passes the equivalence tests and the performance gate, as this plan
> already requires; Part 9 below ("use `grammar.y` as the source") is
> superseded by that direction.

goyacc stays as the current, working parser. It is the reference
implementation, the oracle, and the fallback. The hand-written parser is
the new path, built to replace it when it is ready.

**The two will be compared against each other on every test.** That
comparison is the safety net that makes the rewrite safe.

**The switch criterion is performance, not correctness.** The hand-written
parser replaces goyacc only when it is measurably faster. Correctness
equivalence is a precondition, not the gate: the hand-written parser must
pass the equivalence test before it is allowed to compete, and it must keep
passing it for as long as both parsers exist. The gate is the profiler
comparison in Part 10.

**Locked 2026-11-19.** The user set the gate: profile the code produced by
each parser and compare, and switch only when the hand-written parser
outperforms goyacc.

This file is the plan. The research that led to it is in
`08-hand-written-parsers.md`.

## Sources

### Web, fetched 2026-11-19

| URL | Used for |
|---|---|
| `https://blog.gopheracademy.com/advent-2014/parsers-lexers/` | The method: hand-written scanner and recursive-descent parser in Go, by Ben Johnson. |
| `https://eli.thegreenplace.net/2012/08/02/parsing-expressions-by-precedence-climbing` | Precedence climbing for expressions. |
| `https://github.com/python/cpython/blob/main/InternalDocs/parser.md` | CPython's PEG parser, packrat memoization, the `invalid_*` mechanism. |
| `https://github.com/python/cpython/blob/main/InternalDocs/compiler.md` | How the rule functions are generated, and the two-pass error recovery. |

### The gpython checkout

| Path | Measured |
|---|---|
| `internal/parser/lexer.go` | 993 lines, hand-written already |
| `internal/parser/grammar.y` | 1,987 lines, 129 rules |
| `internal/parser/y.go` | 3,155 lines, generated |
| `internal/parser/lexer_test.go` | 708 lines |
| `internal/parser/grammar_data_test.go` | 334 lines, the CPython oracle |

## Spec

### Part 1 - The architecture

**The new code lives beside the old code, in the same package, under
distinct names.**

```
internal/parser/
  lexer.go        the current hand-written lexer, used by goyacc
  grammar.y       the current grammar
  y.go            the current generated parser
  y.output        the current generated debug output

  scanner.go      NEW: the scanner
  tokens.go       NEW: the token types
  parser.go       NEW: the recursive-descent parser
  ast_build.go    NEW: the AST builders
  parser_new_test.go  NEW: the tests
```

**Why the same package and not a new one.** The new parser must produce
the *same* `ast.Mod` values as the old one, from the *same* `python.CompileMode`.
That means it must share the `ast` package, the `python` package, and the
`compile` mode constants. Sharing the package avoids a conversion layer
that would have to be written and tested separately.

**Why not replace the old files in place.** The old parser is the oracle
while the new one is being written. They must both be runnable at the
same time, from the same tree, and compared.

### Part 2 - The token layer

**The new parser uses its own token type, not the goyacc token
constants.**

The goyacc tokens are `int` constants generated into `y.go`:

```go
const NEWLINE = 57346
const ENDMARKER = 57347
// ... 80 more
```

They are unexported to the package's users but they are tied to the
grammar file. A hand-written parser should not depend on a generated
file's constants.

**The new token type:**

```go
// Token is a lexical token type.
type Token int

const (
	ILLEGAL Token = iota
	EOF
	NEWLINE
	INDENT
	DEDENT
	NAME
	NUMBER
	STRING
	// operators
	ADD
	SUB
	...
	// keywords
	AND
	AS
	...
)
```

**Two problems with this, and the answers.**

**Problem 1: the token names would collide with the goyacc ones.** The
goyacc `y.go` defines `NAME`, `NUMBER`, `STRING`, `NEWLINE`, `INDENT`,
`DEDENT` and every operator and keyword as package-level constants.

**The answer: prefix every new token.** `tokName`, `tokNumber`,
`tokNewline`, `tokAdd`, `tokAnd`. Verbose, but it removes the collision
entirely and makes it obvious at every call site which parser a token
belongs to.

**Problem 2: the AST builders need the token values.** The AST for a
keyword argument, for example, needs to know which keyword it was.

**The answer: a map from the new tokens to the AST's own keyword
representation.** gpython's `ast` package already has a keyword
representation. The mapping lives in one place.

### Part 3 - The scanner

**The scanner follows Ben Johnson's structure exactly**, because it is
the structure gpython's existing lexer already uses.

```go
// Scanner is a lexical scanner for Python source.
type Scanner struct {
	r        *bufio.Reader
	filename string
	mode     python.CompileMode
	pos      ast.Pos
	line     string
	...
}

// Scan returns the next token and its literal value.
func (s *Scanner) Scan() (tok Token, lit string) { ... }

// scanIdent consumes an identifier or a keyword.
func (s *Scanner) scanIdent() (tok Token, lit string) { ... }

// scanNumber consumes a numeric literal.
func (s *Scanner) scanNumber() (tok Token, lit string) { ... }

// scanString consumes a string literal.
func (s *Scanner) scanString() (tok Token, lit string) { ... }
```

**The scanner reads whole lines, not runes.** This is the one place
where gpython's design differs from the article, and it is deliberate.

Python's lexer is **line-oriented**. The indentation at the start of a
logical line determines the `INDENT` and `DEDENT` tokens, and a
backslash continuation and a bracket continuation both span lines. A
rune-at-a-time scanner cannot produce those tokens without a separate
line-buffering layer.

gpython's existing lexer already solves this: it reads a line at a time
into `x.line`, tracks `indentStack`, and queues `INDENT`/`DEDENT` and
`NEWLINE` tokens.

**So the new scanner reuses that line-oriented design.** It is not a
rewrite of the lexer; it is a rewrite of the lexer *plus* a parser, with
the lexer's line handling kept.

#### The number scanner, without regexp

**The existing lexer uses six compiled regexps for numbers.** The new
scanner will not.

```go
// scanNumber consumes a numeric literal.
func (s *Scanner) scanNumber() (tok Token, lit string) {
	start := s.offset
	...
}
```

The rules, in the order Python applies them:

| Form | Example | Notes |
|---|---|---|
| Binary | `0b1010` | Python 3, not 3.4 |
| Octal | `0o777` | Python 3, not 3.4 |
| Hex | `0xFF` | |
| Decimal | `123` | |
| Float | `1.5`, `.5`, `1.`, `1e10`, `1.5e-3` | |
| Imaginary | `1j`, `1.5j` | Python 3, not 3.4 |
| Legacy octal | `0777` | Python 3 raises a `SyntaxError` for this |

**The legacy octal case is a 3.15 change.** Python 3.12 deprecated it and
Python 3.15 removes it, so the new scanner must reject `0777`. The
existing lexer has the `illegalDecimalInteger` regexp for exactly this.

#### The string scanner

The existing `internal/parser/stringescape.go` (147 lines) handles the escape
sequences, and `internal/parser/lexer.go` has `readString`. The new scanner
reuses `stringescape.go` unchanged.

**The 3.15 additions:** f-strings (PEP 701, already in 3.12 but
rewritten in 3.15), t-strings (PEP 750), and the `f`/`t`/`b`/`r`/`u`
prefix combinations.

### Part 4 - The parser

**One function per grammar rule, mutually recursive.** This is the
structure Ben Johnson's article describes and the structure CPython's PEG
parser has.

```go
// parseFileInput parses a file_input rule.
func (p *Parser) parseFileInput() (ast.Stmt, error) { ... }

// parseStatement parses a statement.
func (p *Parser) parseStatement() (ast.Stmt, error) { ... }

// parseExpr parses an expression.
func (p *Parser) parseExpr() (ast.Expr, error) { ... }
```

**The expression parser uses precedence climbing.** The algorithm and
the 17 precedence levels are in `08-hand-written-parsers.md`, Part 3.

```go
// parseExprPrec parses an expression with the given minimum precedence.
func (p *Parser) parseExprPrec(minPrec int) (ast.Expr, error) {
	lhs, err := p.parseUnary()
	if err != nil {
		return nil, err
	}
	for {
		tok := p.current()
		prec, ok := binaryPrec[tok]
		if !ok || prec < minPrec {
			return lhs, nil
		}
		p.next()
		nextMin := prec + 1
		if !leftAssoc[tok] {
			nextMin = prec
		}
		rhs, err := p.parseExprPrec(nextMin)
		if err != nil {
			return nil, err
		}
		lhs = p.makeBinary(tok, lhs, rhs)
	}
}
```

**The `**` special case.** Python's `**` binds tighter than unary minus
on the left and looser on the right: `-2**2` is `-(2**2)` but `2**-1` is
`2**(-1)`. A precedence number cannot express this, so the power rule
handles the right-hand side specially.

**The `await` and `lambda` cases.** `await` binds tighter than `**`, and
`lambda` is an atom rather than an operator. Both are special-cased.

**The soft keywords.** `match`, `case`, `type` and `lazy` are only
keywords in context. The scanner emits them as distinct tokens, and the
parser accepts them as identifiers where the context allows.

**The context check is in the parser, not the scanner.** The scanner
cannot know whether `match` is a keyword, because that depends on what
follows it. The parser, at the point where it has just read a `NAME` and
is about to treat it as an identifier, asks: "is this soft keyword in a
context where it is an identifier?" If so, it reclassifies the token.

### Part 5 - The equivalence test

**This is the most important part of the plan.** The new parser is
correct when it produces the *same AST* as the old one, for the same
input.

**The test harness:**

```go
// TestParserEquivalence parses every test file with both parsers and
// compares the ASTs.
func TestParserEquivalence(t *testing.T) {
	for _, name := range testFiles {
		oldAST, oldErr := parseWithGoyacc(name)
		newAST, newErr := parseWithHandwritten(name)
		...
	}
}
```

**Comparing ASTs needs a comparison function.** gpython's `ast` package
has `ast.Dump`, but a textual dump is a weak comparison: it will not
catch a difference in a field that `Dump` skips.

**The comparison must be structural.** Two options:

| Option | Detail |
|---|---|
| **A. Extend `ast.Dump`** | Make it cover every field. Risk: `Dump` is used elsewhere, so changing it changes behaviour. |
| **B. Write a reflective comparator** | Walk the AST with `reflect` and compare every exported field. |

**Option B is the right one.** A reflective comparator is a few dozen
lines, compares every field by construction, and cannot fall out of date
when a field is added to the AST.

**The comparison must ignore the positions** for the first version,
because the two parsers will not agree on `ColOffset` for the same
construct until both are tuned. The positions are compared in a separate
test.

### Part 6 - The test corpus

**The corpus is the existing test data.** The repository already has
Python source files to parse:

| Source | Count | Use |
|---|---|---|
| `internal/parser/tests/*.py` | - | The parser's own test files |
| `internal/stdlib/*/tests/*.py` | - | The stdlib module tests |
| `internal/pytypes/tests/*.py` | - | The runtime tests |
| `internal/vm/tests/*.py` | - | The VM tests |
| `testdata/` | - | The golden data |
| `Grammar/python.gram` | - | **Not Python source**, but a stress case |

**The grammar file is the best stress test available.** It is 1,653
lines of real Python-shaped syntax with every edge case the language has.
It is not a Python program, but it must *parse*.

**The stdlib test files are the best functional test.** They are real
Python that gpython already runs.

**The corpus must grow.** Every Python file that gpython fails to parse
is a test case for the new parser too, because the new parser has to
handle whatever the old one handles.

### Part 7 - The build integration

**The new parser is behind a build tag or a separate entry point**, so
the existing build is not disturbed.

```go
// Parse parses Python source with the goyacc parser.
func Parse(in io.Reader, filename string, mode python.CompileMode) (ast.Mod, error)

// ParseHandwritten parses Python source with the hand-written parser.
func ParseHandwritten(in io.Reader, filename string, mode python.CompileMode) (ast.Mod, error)
```

**The first target is not to replace `Parse`.** It is to have both, and
to be able to compare them. The replacement comes later, once the
equivalence test passes on the whole corpus.

**A Makefile target runs the comparison:**

```make
.PHONY: test-parser-equivalence
test-parser-equivalence: ## Compare the two parsers on the whole corpus
	$(GO) test $(TAGS) -run TestParserEquivalence ./internal/parser/...
```

### Part 8 - The order of work

| Step | What | Depends on |
|---|---|---|
| 1 | The token layer and the scanner | - |
| 2 | The scanner tests: the scanner alone against the corpus | 1 |
| 3 | The expression parser with precedence climbing | 1 |
| 4 | The statement parser | 3 |
| 5 | The AST builders, matching `grammar.y`'s actions | 3, 4 |
| 6 | The reflective AST comparator | - |
| 7 | The equivalence test over the corpus | 2-6 |
| 8 | The position comparison test | 7 |
| 9 | The soft keyword handling for PEP 634 | 4 |
| 10 | The error message quality, matching CPython | 4 |
| 11 | The parser benchmarks for both parsers, over the corpus | 7 |
| 12 | The profiler comparison and the performance gate | 11 |
| 13 | The switch, once the gate passes | 12 |

**Steps 11 to 13 are the performance gate.** Step 7 must pass before step
11 means anything, because a benchmark of a wrong parser is a benchmark of
nothing. Step 12 applies the pass condition from Part 10. Step 13 is the
switch, and it does not happen until step 12 passes.

**Step 5 is the largest.** The `grammar.y` actions build the AST. There
are 129 rules, and each one has an action that has to be reproduced in
Go by hand or generated.

### Part 9 - The code generator, revisited

The generator idea from `08-hand-written-parsers.md` Part 5 fits into
this plan at **step 5**.

**The generator would read `Grammar/python.gram` and emit the Go AST
builders.** The obstacle is that `python.gram` has C actions and `grammar.y`
has Go actions (measured at v3.15.2; see `10-go-pegen-plan.md`).

**The practical answer: use `grammar.y` as the source, not
`python.gram`.**

`grammar.y` is already a grammar with Go actions. A generator that reads
`grammar.y` and emits Go functions would turn the 129 rules into 129
functions mechanically, instead of by hand.

**That is a smaller and more tractable generator** than one that reads
`python.gram`:

| | From `python.gram` | From `grammar.y` |
|---|---|---|
| The actions to translate | Python to Go | Go to Go |
| The work | A Python-to-Go translator | A yacc-to-Go translator |
| The output | A new parser | A new parser, same actions |
| Risk | The actions do not match | The grammar has LALR-specific constructs |

**A yacc-to-Go translator is still a parser generator**, and it is not
small.

**The recommendation: do steps 1 to 4 by hand first.** The hand-written
parser is the deliverable that matters. The generator is an optimisation
for maintaining it, and it should be built once the hand-written
version works and the shape of the output is known.

### Part 10 - The performance gate

**This part defines how the hand-written parser earns the switch.** It is
the criterion the user set on 2026-11-19.

#### The question the gate answers

Not "is the hand-written parser correct?" That is answered by Part 5.
The gate answers: **is the hand-written parser faster than goyacc at
parsing, and by how much?** The switch happens only when the answer is
yes, and the margin must be large enough that the answer survives
measurement noise.

#### What is measured

**The parse only.** The hand-written parser replaces goyacc at exactly one
job: turning Python source into an `ast.Mod`. Everything downstream of
that, the compiler and the VM, is unchanged and shared. So the benchmark
is:

```
parse source -> ast.Mod
```

for both parsers, on the same input, in the same process, with the same
`python.CompileMode`.

**The compiler and the VM are not in the benchmark.** A parser that
produces a slightly different AST shape could make the compiler faster or
slower, but that is a second-order effect and it is measured separately if
it ever matters. Mixing it into the parser benchmark would make the
result depend on the compiler's health, and the compiler is changing at
the same time during the 3.15 upgrade.

**The AST comparison is not in the benchmark.** It is the equivalence
test. The benchmark measures time, the equivalence test measures
correctness, and they must not be mixed.

#### The corpus

**The same corpus as the equivalence test.** Part 6 defines it: the
parser's own test files, the stdlib module tests, the runtime tests, the
VM tests, the golden data, and `Grammar/python.gram` as the stress case.

Using the same corpus for both the equivalence test and the benchmark is
deliberate. It means the benchmark cannot drift away from what is
actually tested, and it means the files measured are the files that matter
for correctness.

**The corpus must be reported per file, not as one aggregate.** A single
total hides the shape of the result. The gate needs to know whether the
hand-written parser is faster on most files and slower on a few, or
uniformly faster. A parser that wins on 95 percent of files and loses
badly on 5 percent is a different engineering problem from one that wins
everywhere.

#### The measurement method

**Go benchmarks, not an external profiler, for the headline numbers.** A
`go test -bench` benchmark is reproducible, runs in CI, and compares the
two parsers under identical conditions. An external profiler gives the
attribution detail for the "why", but the "is it faster" question is
answered by the benchmark.

**Three separate benchmarks, because the two parsers have different
shapes:**

| Benchmark | What it isolates |
|---|---|
| `BenchmarkParseGoyacc` | The goyacc parser alone, over the corpus |
| `BenchmarkParseHandwritten` | The hand-written parser alone, over the corpus |
| `BenchmarkParseBoth` | Both parsers in one benchmark run, interleaved per file |

`BenchmarkParseBoth` matters because it puts the two parsers in the same
process, in the same run, subject to the same machine conditions. Running
them as two separate benchmark invocations invites the classic error where
the second run gets a warmer cache, a busier machine, or a different
CPU governor.

**The profiler comparison runs on top of the benchmark.** The Go CPU
profiler answers where the time goes:

```bash
go test -tags=ci -run XXX -bench BenchmarkParseBoth -cpuprofile /tmp/parse.prof ./internal/parser/...
go tool pprof -top /tmp/parse.prof
```

The profile is what tells us *why* the hand-written parser wins or loses.
Without it, a regression is a mystery. With it, a regression is a
specific function.

#### The pass condition

**The hand-written parser must be faster on the corpus total, by a margin
that clears measurement noise.**

| Condition | Value | Why |
|---|---|---|
| The hand-written parser is faster on the corpus total | Required | The primary condition |
| The margin over the corpus total | At least 20 percent | A margin smaller than the run-to-run variance is not a result |
| The hand-written parser loses on no more than 10 percent of corpus files | Required | A parser that is catastrophically slow on a common construct is not ready, even if the total is favourable |
| The equivalence test passes on the whole corpus | Required | The precondition. A parser that is faster and wrong does not qualify |
| The profile shows no single function dominating the loss | Required | A large single-function cost is a target for optimisation, not a reason to switch |

**The 20 percent margin is a floor, not a target.** It exists to make sure
the result is a measurement and not noise. A larger margin is better, and
the profile should be re-read to find where the remaining time goes.

**The threshold is a constant in the test, not a number in a document.**
The benchmark fails when the margin is not met, so the condition is
enforced by CI rather than asserted once in a chat message.

#### The switch

**The switch is a separate, explicit step.** When the gate passes:

1. The benchmark and the profile are committed alongside the results.
2. `Parse` is repointed at the hand-written parser.
3. The goyacc parser is kept, behind a build tag or an internal name, as
   the oracle for the equivalence test.
4. The golden test data is **not** regenerated. The golden data comes
   from CPython, and the hand-written parser is measured against it, not
   the other way round.

**Step 4 is the trap.** It is easy, after a switch, to regenerate the
golden data from gpython and call the result a fix. That would replace
the oracle with the implementation. The golden data is only ever
regenerated from CPython.

#### What happens if the gate does not pass

**The goyacc parser stays.** That is a success, not a failure. The
hand-written parser still earns its place if it handles constructs goyacc
cannot express, which is the PEP 634 soft keyword blocker. In that case
the two parsers coexist permanently: goyacc for what it can parse,
the hand-written parser for what it cannot.

**The profile tells us what to do next.** The benchmark says which parser
is faster. The profile says which function to work on. Both are needed.

#### The cost of doing this

The gate is not free. It adds a benchmark suite, a profile comparison
workflow, and a threshold constant to maintain. It also means the
hand-written parser has two success criteria to satisfy, correctness and
speed, instead of one.

That cost is worth it. A parser rewrite that is only faster in the
abstract, but never measured, has not shown that it is faster.

## Verification

**1. Confirm the old parser still works.**

```bash
go test -tags=ci ./internal/parser/...
make test
```

**2. Confirm the two parsers are both reachable.**

```bash
grep -n 'func Parse' internal/parser/lexer.go internal/parser/parser_new.go
```

**3. Confirm the equivalence test exists and passes.**

```bash
make test-parser-equivalence
```

**4. Confirm the scanner handles the number forms.**

```bash
go test -tags=ci -run TestScannerNumber ./internal/parser/...
```

**5. Confirm the equivalence test covers the corpus.**

```bash
go test -tags=ci -run TestParserEquivalence -v ./internal/parser/... | grep -c PASS
```

**6. Confirm the hand-written parser handles the grammar file.**

```bash
go test -tags=ci -run TestParserEquivalence ./internal/parser/...
```

The grammar file must be in the corpus.

**7. Confirm the old parser is untouched.**

```bash
git diff --stat internal/parser/lexer.go internal/parser/grammar.y internal/parser/y.go
```

Expect no output.

**8. Confirm the parser benchmarks exist and both parsers are measured.**

```bash
go test -tags=ci -run XXX -bench 'BenchmarkParse' ./internal/parser/...
```

Expect three benchmark families: `BenchmarkParseGoyacc`,
`BenchmarkParseHandwritten` and `BenchmarkParseBoth`.

**9. Confirm the benchmark reports per file, not only a total.**

```bash
go test -tags=ci -run XXX -bench 'BenchmarkParseBoth' -v ./internal/parser/... | grep -c 'ns/op'
```

The count must be at least twice the number of corpus files, because
each file is measured once per parser.

**10. Confirm the profiler runs on the benchmark.**

```bash
go test -tags=ci -run XXX -bench BenchmarkParseBoth -cpuprofile /tmp/parse.prof ./internal/parser/...
go tool pprof -top /tmp/parse.prof | head -20
```

Expect a profile that names the top functions in both parsers.

**11. Confirm the performance gate fails when the margin is not met.**

The gate is a test. It must fail when the hand-written parser is slower,
and it must fail when the margin is below the threshold. A gate that
cannot fail is not a gate.

**12. Confirm the golden data was not regenerated after the switch.**

```bash
git diff --stat testdata/ internal/parser/testdata/ internal/symtable/testdata/ internal/compile/testdata/
```

Expect no output. The golden data comes from CPython, never from
gpython.
