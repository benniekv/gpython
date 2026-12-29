#!/usr/bin/env python3

# Copyright 2018 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""
Check all the tests work with python3.15 and gpython

This is a differential harness: it finds every directory named ``tests`` in
the repository, runs each ``.py`` file in it under CPython 3.15 (the oracle)
and under gpython, and reports every file where the two interpreters
disagree.  A disagreement is one interpreter exiting zero while the other
exits non-zero, or both failing with different output.

The CPython interpreter of the target version is the oracle.  It is found as
``python3.15`` on ``$PATH``, in ``/opt/python3.15/bin`` or in
``$HOME/bin/python3.15/bin``.  The gpython binary is taken from the ``GPYTHON``
environment variable when it is set, and from ``$PATH`` otherwise; the
Makefile sets ``GPYTHON`` to ``bin/gpython`` so the target tests the binary
just built.

Note that this isn't quite the same as running the unit tests - the
unit tests should be preferred.  This is a quick check to make sure
the tests run with python3.15 and that gpython agrees with it.
"""

import os
import sys
from subprocess import Popen, PIPE, STDOUT
from collections import defaultdict

# The CPython version whose behaviour gpython must match.
py_version = "python3.15"

opt_install = "/opt/" + py_version

# The binary under test.  The Makefile's difftest target points this at
# bin/gpython so that the freshly built interpreter is the one that runs.
gpython = os.environ.get("GPYTHON", "gpython")

bin_dirs = os.environ["PATH"].split(os.pathsep) + [
    opt_install + "/bin",
    os.path.join(os.environ["HOME"], "bin/" + py_version + "/bin"),
]


def find_python():
    """Find the CPython 3.15 interpreter, which is the oracle."""
    for bin_dir in bin_dirs:
        path = os.path.join(bin_dir, py_version)
        if os.path.exists(path):
            return path
    print("Couldn't find " + py_version + " on $PATH or " + " or ".join(bin_dirs[-2:]))
    print("Install " + py_version + " by doing:")
    print("  sudo mkdir -p " + opt_install)
    print("  sudo chown $USER " + opt_install)
    print("  ./bin/install-python.sh " + opt_install + '"')
    sys.exit(1)


testwith = [find_python(), gpython]


def run_file(cmd, fullpath):
    """Run one test file with one interpreter and return (returncode, output)."""
    p = Popen([cmd, fullpath], stdin=PIPE, stdout=PIPE, stderr=STDOUT, close_fds=True)
    stdout, stderr = p.communicate("")
    return p.returncode, stdout.decode("utf-8", "replace")


def runtests(dirpath, filenames, results):
    """Run the tests found accumulating results per interpreter."""
    print("Running tests in %s" % dirpath)
    for name in filenames:
        if not name.endswith(".py") or name.startswith("lib") or name.startswith("raise"):
            continue
        fullpath = os.path.join(dirpath, name)
        for cmd in testwith:
            results[fullpath][cmd] = run_file(cmd, fullpath)
    return results


def main():
    binary = os.path.abspath(__file__)
    home = os.path.dirname(binary)
    os.chdir(home)
    print("Scanning %s for tests" % home)
    print("Oracle: %s, port: %s" % tuple(testwith))

    results = defaultdict(dict)
    for dirpath, dirnames, filenames in os.walk("."):
        if os.path.basename(dirpath) == "tests":
            runtests(dirpath, sorted(filenames), results)

    if not results:
        print("No tests found")
        sys.exit(1)

    # One section per file where the two interpreters disagree.  The oracle
    # failing on its own test is reported first because it means the test
    # itself does not describe the 3.15 contract.
    oracle_broken = []
    disagree = []
    both_pass = 0
    both_fail = 0
    for fullpath in sorted(results):
        oracle_cmd, port_cmd = testwith
        oracle_rc, oracle_out = results[fullpath][oracle_cmd]
        port_rc, port_out = results[fullpath][port_cmd]
        if oracle_rc != 0 and port_rc == 0:
            oracle_broken.append(fullpath)
        elif oracle_rc != port_rc or oracle_out != port_out:
            disagree.append(fullpath)
        elif oracle_rc == 0:
            both_pass += 1
        else:
            both_fail += 1

    sep = "=" * 60 + "\n"
    sep2 = "-" * 60 + "\n"

    for fullpath in oracle_broken:
        oracle_cmd, port_cmd = testwith
        print(sep + "Oracle failed on its own test: " + fullpath)
        sys.stdout.write(results[fullpath][oracle_cmd][1])
        print(sep)

    for fullpath in disagree:
        oracle_cmd, port_cmd = testwith
        oracle_rc, oracle_out = results[fullpath][oracle_cmd]
        port_rc, port_out = results[fullpath][port_cmd]
        print(sep + "Disagreement in " + fullpath)
        print(sep2 + "Oracle %s (exit %d):" % (oracle_cmd, oracle_rc))
        sys.stdout.write(oracle_out)
        print(sep2 + "Port %s (exit %d):" % (port_cmd, port_rc))
        sys.stdout.write(port_out)
        print(sep)

    print("Ran %d test files: %d pass on both, %d fail on both, %d disagree, %d oracle failures" % (
        len(results), both_pass, both_fail, len(disagree), len(oracle_broken)))

    if oracle_broken or disagree:
        sys.exit(1)
    print("All OK")


if __name__ == "__main__":
    main()
