#!/usr/bin/env python3.15
# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Run one CPython test module under the oracle interpreter and record the
outcome of every test case as JSON.

This script is run by the CPython 3.15.2 oracle interpreter, from the CPython
source root, so that `test.<module>` resolves to the pinned tree.  It writes
{"import_error": ...} or {"cases": {"<test id>": {"outcome": ..., "text": ...}}}
to the file named by the second argument.

Usage:
    <oracle-python> oracle_runner.py <dotted.test.module> <out.json>
"""

import json
import sys
import traceback
import unittest


class Recorder(unittest.TestResult):
    """Record the first outcome of every test case id."""

    def __init__(self):
        super().__init__()
        self.cases = {}

    def _record(self, test, outcome, text=""):
        tid = test.id()
        current = self.cases.get(tid)
        if current is None:
            self.cases[tid] = {"outcome": outcome, "text": text[:400]}
            return
        # A subtest failure turns a pass into a failure; nothing else moves.
        if current["outcome"] == "pass" and outcome in ("fail", "error"):
            self.cases[tid] = {"outcome": outcome, "text": text[:400]}

    @staticmethod
    def _text(err):
        exc_type, exc, _ = err
        return "%s: %s" % (exc_type.__name__, exc)

    def addSuccess(self, test):
        self._record(test, "pass")

    def addError(self, test, err):
        self._record(test, "error", self._text(err))

    def addFailure(self, test, err):
        self._record(test, "fail", self._text(err))

    def addSkip(self, test, reason):
        self._record(test, "skip", str(reason))

    def addExpectedFailure(self, test, err):
        self._record(test, "expectedFailure", self._text(err))

    def addUnexpectedSuccess(self, test):
        self._record(test, "unexpectedSuccess")

    def addSubTest(self, test, subtest, err):
        if err is not None:
            kind = "fail" if issubclass(err[0], test.failureException) else "error"
            self._record(test, kind, self._text(err))


def main():
    module_name, out_path = sys.argv[1], sys.argv[2]
    try:
        loader = unittest.TestLoader()
        suite = loader.loadTestsFromName(module_name)
    except unittest.SkipTest as exc:
        payload = {"module_skip": str(exc)}
        with open(out_path, "w", encoding="utf-8") as fh:
            json.dump(payload, fh, indent=1, sort_keys=True)
        return
    except BaseException:
        payload = {"import_error": traceback.format_exc(limit=8)[-1500:]}
        with open(out_path, "w", encoding="utf-8") as fh:
            json.dump(payload, fh, indent=1, sort_keys=True)
        return
    result = Recorder()
    suite.run(result)
    with open(out_path, "w", encoding="utf-8") as fh:
        json.dump({"cases": result.cases}, fh, indent=1, sort_keys=True)


if __name__ == "__main__":
    main()
