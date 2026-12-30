#!/usr/bin/env python3

# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""
Write testdata/scanner_tokens_golden.jsonl for TestScannerTokens.

The golden records CPython's tokenize token stream for each case of the
scanner case table. It is generated from CPython, never from gpython, and
needs a CPython 3.15 interpreter: the committed golden was produced by
CPython 3.15.2. This script is not part of `make generate`.

    /path/to/python3.15 make_scanner_tokens_golden.py

Two tokens are dropped from every stream: COMMENT and NL. The scanner
deliberately discards comments and non-logical newlines, so the golden
would otherwise record tokens the scanner never emits. Every other token
keeps CPython's kind name and source text unchanged.
"""

import datetime
import hashlib
import io
import json
import os
import platform
import sys
import tokenize

# CASES holds one (name, source) pair per TestScannerTokens subtest. The
# names are the subtest names the Go test reports.
CASES = [
    ("empty", ""),
    ("name", "x"),
    ("keyword", "def"),
    ("soft keyword is a name", "match"),
    ("number", "123"),
    ("float", "1.5"),
    ("float with exponent", "1.5e-3"),
    ("leading dot float", ".5"),
    ("hex", "0xFF"),
    ("octal", "0o777"),
    ("binary", "0b1010"),
    ("imaginary", "1j"),
    ("string", '"hello"'),
    ("single quoted string", "'hello'"),
    ("triple quoted string", '"""hello"""'),
    ("raw string", 'r"a\\nb"'),
    ("bytes string", 'b"abc"'),
    ("raw bytes string", 'rb"abc"'),
    ("operators", "+ - * /"),
    ("longest match wins", "**"),
    ("floor division", "//"),
    ("walrus", ":="),
    ("ellipsis", "..."),
    ("arrow", "->"),
    ("comment is skipped", "# a comment\nx"),
    ("newline", "x\ny"),
    ("indent", "if x:\n    y\n"),
    ("two indents", "if x:\n    if y:\n        z\n"),
]


def case_tokens(source):
    """Return CPython's tokenize token stream for source.

    Each token is a [kind, text] pair with CPython's tok_name kind. The
    COMMENT and NL tokens are dropped because the scanner discards comments
    and non-logical newlines.
    """
    tokens = []
    for tok in tokenize.generate_tokens(io.StringIO(source).readline):
        if tok.type in (tokenize.COMMENT, tokenize.NL):
            continue
        tokens.append([tokenize.tok_name[tok.type], tok.string])
    return tokens


def record_lines():
    """Return the JSONL record lines, one per case."""
    lines = []
    for name, source in CASES:
        rec = {"name": name, "src": source, "tokens": case_tokens(source)}
        lines.append(json.dumps(rec, ensure_ascii=True))
    return lines


def main():
    """Write testdata/scanner_tokens_golden.jsonl."""
    if sys.version_info[:2] != (3, 15):
        sys.exit(
            "make_scanner_tokens_golden.py needs a CPython 3.15 interpreter, got %s"
            % platform.python_version()
        )
    here = os.path.dirname(os.path.abspath(__file__))
    path = os.path.join(here, "testdata", "scanner_tokens_golden.jsonl")
    lines = record_lines()
    payload = "\n".join(lines) + "\n"
    digest = hashlib.sha256(payload.encode("utf-8")).hexdigest()
    header = [
        "# scanner tokens golden, generated from CPython %s" % platform.python_version(),
        "# oracle: %s" % sys.executable,
        "# python: %s (build at %s)" % (platform.python_version(), sys.base_prefix),
        "# date: %s" % datetime.date.today().isoformat(),
        "# command: %s internal/parser/make_scanner_tokens_golden.py" % sys.executable,
        "# cases: %d" % len(CASES),
        "# sha256: %s (of the record lines below)" % digest,
        "# normalisation: COMMENT and NL tokens are dropped (the scanner discards comments and non-logical newlines); every other token keeps CPython's kind name and source text unchanged",
        "# the golden comes from CPython's tokenize module, never from gpython",
    ]
    print("Writing %s" % path)
    with open(path, "w") as f:
        f.write("\n".join(header) + "\n" + payload)


if __name__ == "__main__":
    main()
