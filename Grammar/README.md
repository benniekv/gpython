# Carried pegen grammar inputs

These files are the unmodified CPython v3.15.2 grammar sources for the Go
pegen port, carried at the repository root in `Grammar/`.  They are pinned by
sha256 so a regeneration can prove it read exactly these bytes.  They were
copied on 2026-12-30 from a CPython v3.15.2 source tree.

| File | CPython path | Lines | Bytes | sha256 |
|---|---|---:|---:|---|
| `python.gram` | `Grammar/python.gram` | 1,653 | 76,067 | `36722c947a268326f585c12c1be2b7be62cb8034ad0ccebc85807b41795a30e6` |
| `Tokens` | `Grammar/Tokens` | 78 | 1,893 | `df3d2cdd8228a17594316b6feda01e3ea5c3fc2c679778cd7864398540bb3423` |
| `metagrammar.gram` | `Tools/peg_generator/pegen/metagrammar.gram` | 136 | 3,702 | `5c9603321dda9aea083ddb6c31ab2cfec924fd97c65aae2de18c1aa26db2a18d` |

Raw URLs at tag `v3.15.2`:

- <https://raw.githubusercontent.com/python/cpython/v3.15.2/Grammar/python.gram>
- <https://raw.githubusercontent.com/python/cpython/v3.15.2/Grammar/Tokens>
- <https://raw.githubusercontent.com/python/cpython/v3.15.2/Tools/peg_generator/pegen/metagrammar.gram>

The oracle commands were run on 2026-12-30 with the pegen sources from the
v3.15.2 tree and the host's `python3.15` (CPython 3.15.3).  They are
development-time oracles only; no Python runs at build or test time.

```sh
# the Clean Grammar dump (669 lines)
PYTHONPATH=Tools/peg_generator python3.15 -m pegen c Grammar/python.gram Grammar/Tokens

# the Clean Grammar dump of the metagrammar
PYTHONPATH=Tools/peg_generator python3.15 -m pegen python Tools/peg_generator/pegen/metagrammar.gram -o /tmp/grammar_parser.py

# the model with types, binding names and actions (SIMPLE_STR = False)
PYTHONPATH=Tools/peg_generator python3.15 -c "import tokenize, pegen.grammar as g; from pegen.tokenizer import Tokenizer; from pegen.grammar_parser import GeneratedParser; f = open('Grammar/python.gram'); gr = GeneratedParser(Tokenizer(tokenize.generate_tokens(f.readline))).start(); g.SIMPLE_STR = False; print(str(gr))"
```

The Go test `TestCarriedGrammarSHA256` checks the three sha256 values above,
and `TestGrammarDirectoryIsUnmodifiedCarry` (both in
`internal/pegen/grammar_test.go`) also checks that this directory holds only
these three files and this README.

## Do not modify the carried files

`python.gram`, `Tokens` and `metagrammar.gram` are CPython's own sources, not
this project's code. Do not edit them, reformat them or add lines to them.
Their sha256 values are pinned by `TestCarriedGrammarSHA256`, so an edit
breaks the build. A change to one of them is a re-carry from a new CPython
tag: copy the new file verbatim, update the table above and the pinned
values in `internal/pegen/grammar_test.go`, and record the re-carry in
`specs/02-language-upgrade/10-go-pegen-plan.md`. `Grammar/README.md` is the
only file in this directory written by this project.
