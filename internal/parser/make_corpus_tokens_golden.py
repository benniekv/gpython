#!/usr/bin/env python3

# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""
Write testdata/corpus_tokens_golden.jsonl for TestScannerCorpus.

The golden records CPython's tokenize token stream for every Python file in
the parser corpus, the same roots the pegen comparators walk. It is generated
from CPython, never from gpython, and needs a CPython 3.15 interpreter: the
committed golden was produced by CPython 3.15.2. This script is not part of
`make generate`.

    /path/to/python3.15 make_corpus_tokens_golden.py

Three tokens are dropped from every stream: COMMENT, NL and ENCODING. The
scanner deliberately discards comments and non-logical newlines, and
tokenize's generate_tokens never emits ENCODING. Every other token keeps
CPython's kind name and source text unchanged. A file that tokenize cannot
read is an error, never an empty record.
"""

import datetime
import hashlib
import io
import json
import os
import platform
import sys
import tokenize

# ROOTS are the corpus roots in the order pegen_compare_test.go and
# pegen_bench_test.go list them. Every *.py file under a root is included.
ROOTS = [
    "internal/pytypes/tests",
    "internal/vm/tests",
    "internal/stdlib",
    "testdata",
    "examples",
]


def corpus_files():
    """Return the sorted corpus paths, relative to the repository root."""
    files = []
    for root in ROOTS:
        for dirpath, _dirnames, filenames in os.walk(root):
            for name in filenames:
                if name.endswith(".py"):
                    files.append(os.path.join(dirpath, name))
    files.sort()
    return files


def file_tokens(source):
    """Return CPython's tokenize token stream for source.

    Each token is a [kind, text] pair with CPython's tok_name kind. The
    COMMENT, NL and ENCODING tokens are dropped because the scanner discards
    comments, discards non-logical newlines and has no encoding token.
    """
    tokens = []
    for tok in tokenize.generate_tokens(io.StringIO(source).readline):
        if tok.type in (tokenize.COMMENT, tokenize.NL, tokenize.ENCODING):
            continue
        tokens.append([tokenize.tok_name[tok.type], tok.string])
    return tokens


def record_lines():
    """Return the JSONL record lines, one per corpus file."""
    lines = []
    for path in corpus_files():
        with open(path, encoding="utf-8") as f:
            source = f.read()
        rec = {"path": path, "tokens": file_tokens(source)}
        lines.append(json.dumps(rec, ensure_ascii=True))
    return lines


def main():
    """Write testdata/corpus_tokens_golden.jsonl."""
    if sys.version_info[:2] != (3, 15):
        sys.exit(
            "make_corpus_tokens_golden.py needs a CPython 3.15 interpreter, got %s"
            % platform.python_version()
        )
    here = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
    os.chdir(here)
    lines = record_lines()
    payload = "\n".join(lines) + "\n"
    digest = hashlib.sha256(payload.encode("utf-8")).hexdigest()
    token_count = sum(len(json.loads(line)["tokens"]) for line in lines)
    header = [
        "# corpus tokens golden v1, generated from CPython %s" % platform.python_version(),
        "# oracle: %s" % sys.executable,
        "# python: %s (build at %s)" % (platform.python_version(), sys.base_prefix),
        "# date: %s" % datetime.date.today().isoformat(),
        "# command: %s internal/parser/make_corpus_tokens_golden.py" % sys.executable,
        "# corpus roots: %s" % ", ".join(ROOTS),
        "# format: one JSON record per line {\"path\": ..., \"tokens\": [[kind, text], ...]}",
        "# files: %d" % len(lines),
        "# tokens: %d" % token_count,
        "# sha256: %s (of the record lines below)" % digest,
        "# normalisation: COMMENT, NL and ENCODING tokens are dropped (the scanner discards comments and non-logical newlines, and generate_tokens emits no ENCODING); keywords are NAME and operators OP with their source text, as tokenize emits them; NEWLINE, INDENT, DEDENT and ENDMARKER are compared by kind alone; every other token keeps CPython's kind name and source text unchanged",
        "# the golden comes from CPython's tokenize module, never from gpython",
    ]
    path = os.path.join("internal", "parser", "testdata", "corpus_tokens_golden.jsonl")
    print("Writing %s" % path)
    with open(path, "w", encoding="utf-8") as f:
        f.write("\n".join(header) + "\n" + payload)


if __name__ == "__main__":
    main()
