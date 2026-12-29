# 03 - The libregrtest runner, reverse engineered (CPython v3.15.2)

## Overview

`python -m test` runs `Lib/test/libregrtest`, the runner that CI, the
buildbots and a developer use for the stdlib suite. It is not `unittest`
discovery: it finds the test modules, decides which to run, runs each module
in a fresh interpreter (optionally several in parallel), interprets the
module's exit state, re-runs failures, and reports. Measured from
`Lib/test/libregrtest`: 21 modules, 5,674 lines.

## Sources

- `Lib/test/libregrtest/*.py` at tag `v3.15.2`
- `Lib/test/regrtest.py` (the `python -m test` entry shim)
- `Makefile.pre.in`: the `test`, `ci`, `buildbottest`, `cleantest`,
  `pythoninfo` targets
- `https://devguide.python.org/testing/run-write-tests/`

## Spec

### The modules

| Module | Lines | Role |
|---|---|---|
| `main.py` | 796 | the `Regrtest` class: options, test selection, serial and parallel runs, re-run of failures, bisect, summary; `main()` |
| `cmdline.py` | 595 | `argparse` definition of every flag; `--fast-ci` / `--slow-ci` expansion; `-u` resource parsing |
| `run_workers.py` | 631 | the parallel runner: spawns worker processes, reads their JSON results |
| `utils.py` | 752 | `RESOURCE_NAMES`, `ALL_RESOURCES`, `TestFilter`, duration formatting, the temporary test directory helpers |
| `results.py` | 325 | `TestResult` per module, `TestResults` collection, the summary |
| `refleak.py` | 290 | the `-R` reference-leak loop: run N warmups and M repeats, compare `sys.gettotalrefcount()` |
| `runtests.py` | 232 | `RunTests`: the per-module timing record and the worker JSON protocol (`WorkerRunTests`) |
| `single.py` | 262 | runs one test module in this process: `loadTestsFromName`, the `TestResult`, the outcome mapping |
| `result.py` | 252 | `TestStats`, the `State` constants, `TestResult` serialisation |
| `testresult.py` | 193 | `RegressionTestResult`, the `unittest.TextTestResult` subclass, with `--junit-xml` support |
| `setup.py` | 157 | `setup_tests()`: sets `support.use_resources`, `test.support.test_support`, temp directories |
| `worker.py` | 141 | a worker process: runs one module and writes the JSON result |
| `findtests.py` | 113 | test discovery in `Lib/test` from `test_*` names and `-x` exclusions |
| `ran_workers.py` (see `run_workers.py`) | - | - |
| `parallel_case.py` | 78 | one case in parallel mode |
| `logger.py` | 89 | logging |
| `filter.py` | 77 | `--match` / `--ignore` / `--matchfile` / `--ignorefile` filtering |
| `pgo.py` | 55 | the profile-guided-optimization test list |
| `tsan.py` | 51 | the ThreadSanitizer suppressions |
| `win_utils.py` | 128 | Windows job objects and process handling |
| `save_env.py` | 357 | `SaveEnv`: snapshots the environment before a test and reports changes (`--fail-env-changed`) |

### The test selection and run pipeline

1. `cmdline.parse_args` builds the namespace. `--fast-ci` and `--slow-ci` are
   expanded here, not in the caller.
2. `Regrtest.find_tests()` selects the names: the positional arguments, or
   `findtests` over `Lib/test`; applies `-x` (exclude), `-f` fromfile,
   `-m` match, `-i` ignore, and the exclude list.
3. Serial run: `run_tests_sequentially()` calls `single.run_single_test` per
   module in this process.
4. Parallel run: `_run_tests_mp()` spawns `-j` workers through
   `run_workers.py`; each worker runs `worker.py`, which invokes
   `single.run_single_test` and returns a JSON `WorkerRunTests` record.
5. `single.run_single_test` loads the module with `unittest`'s loader, filters
   with `_filter_suite` (match pattern), runs it under `RegressionTestResult`
   and maps the result to a `State`.
6. `finalize_tests()`: re-run failed tests (`-w` / `--verbose2`), check the
   environment (`--fail-env-changed`), then `display_summary()`.
7. `Regrtest.main()` returns the exit status: non-zero when any test fails.

### The result states

`libregrtest.result.State` has the exact values a module outcome can take:

| State | Meaning |
|---|---|
| `PASSED` | every case passed or skipped |
| `FAILED` | a test failed |
| `SKIPPED` | the whole module was skipped |
| `UNCAUGHT_EXC` | the module raised outside a test |
| `REFLEAK` | the `-R` check found a leak |
| `ENV_CHANGED` | the module changed the environment (`--fail-env-changed`) |
| `RESOURCE_DENIED` | the module raised `ResourceDenied` |
| `INTERRUPTED` | the run was interrupted |
| `WORKER_FAILED` | a worker exited non-zero |
| `WORKER_BUG` | the worker itself raised |
| `DID_NOT_RUN` | the test did not start (`support.TestDidNotRun`) |
| `TIMEOUT` | the per-module `--timeout` expired |

`State.is_failed()` is true for `FAILED`, `UNCAUGHT_EXC`, `REFLEAK`,
`WORKER_FAILED`, `WORKER_BUG` and `TIMEOUT`. A module that skips through
`unittest.SkipTest` at import (`test_windows` on Linux) is `SKIPPED`.

`single.py` raises and catches three support exceptions with distinct
meanings: `support.TestFailed` (a helper reported a failure without a
`unittest` assertion), `support.TestFailedWithDetails` (a sub-run carries its
own error and failure lists), and `support.TestDidNotRun` (the module never
started). There is no global list of expected failures in the runner: a
failure is a failure. The per-test expected-failure mechanism is
`unittest.expectedFailure` and `support.anticipate_failure` inside the
module.

### The flags (from `cmdline.py`)

| Group | Flags |
|---|---|
| General | `-h`, `--fast-ci`, `--slow-ci`, `--timeout TIMEOUT`, `--wait`, `-S START`, `-p PYTHON`, `--randseed SEED` |
| Verbosity | `-v`/`--verbose` (repeatable), `-w`/`--rerun`, `--verbose2`, `-W`/`--verbose3`, `-q`/`--quiet`, `-o`/`--slowest`, `--header` |
| Selecting | `-r`/`--randomize`, `--no-randomize`, `--prioritize`, `-f FILE`, `-x`/`--exclude`, `-s`/`--single`, `-m PAT`, `-i PAT`, `--matchfile`, `--ignorefile`, `-G`/`--failfast`, `-u RES`, `-M LIMIT`, `--testdir DIR` |
| Special runs | `-L`/`--runleaks`, `-R RUNCOUNTS`, `-j PROCESSES`, `--single-process`, `--parallel-threads N`, `-T`/`--coverage`, `-D DIR`, `-N`/`--nocoverdir`, `-t THRESHOLD`, `-n`/`--nowindows`, `-F`/`--forever`, `--list-tests`, `--list-cases`, `-P`/`--pgo`, `--pgo-extended`, `--tsan`, `--tsan-parallel`, `--fail-env-changed`, `--fail-rerun`, `--junit-xml FILE`, `--tempdir PATH`, `--cleanup`, `--bisect`, `--pythoninfo`, `--dont-add-python-opts` |

The CI mode expansions, verbatim from `cmdline.py`:

- Both `--fast-ci` and `--slow-ci` set: `-j0` (all CPUs), `--randomize`,
  `--fail-env-changed`, `--rerun`, `--slowest`, `--verbose3`.
- `--slow-ci` adds `-u all` and `--timeout=1200` (20 minutes).
- `--fast-ci` adds `-u all,-cpu` and `--timeout=600` (10 minutes).

The Makefile targets:

| Target | Command |
|---|---|
| `make test` | `$(TESTRUNNER) --fast-ci -u-gui --timeout=$(TESTTIMEOUT)` |
| `make ci` | `$(TESTRUNNER) --fast-ci --timeout=$(TESTTIMEOUT)` |
| `make buildbottest` | `$(TESTRUNNER) --slow-ci --timeout=$(TESTTIMEOUT)` (the buildbot run) |
| `make cleantest` | `$(TESTRUNNER) --cleanup` |
| `make pythoninfo` | `$(TESTRUNNER) --pythoninfo` |
| `make coverage` | `./python -m test --coverage ...` through the `coverage` build |

### The resource flags

`-u` takes a comma-separated list; `none` is the default, `all` enables every
`ALL_RESOURCES` name, `-name` removes one, `resource=value` sets a value:

```
ALL_RESOURCES  = (audio, console, curses, largefile, network, decimal,
                  cpu, subprocess, urlfetch, gui, walltime)
RESOURCE_NAMES = ALL_RESOURCES + (extralargefile, tzdata, xpickle, wantobjects)
```

`setup_tests()` copies the parsed dict into `test.support.use_resources`.

### What the gpython harness takes from this

gpython's runner is the Go test harness, not a port of `libregrtest`. The
parts that carry over and are specified here:

1. One module = one fresh interpreter context, so module state cannot leak
   between modules (the worker model).
2. A per-module outcome with the `State` vocabulary, mapped onto the Go test
   result: `PASSED`, `SKIPPED`, `FAILED`, `TIMEOUT`, `DID_NOT_RUN`.
3. The resource flags: gpython's harness has a `-u`-equivalent resource set
   with the same `ALL_RESOURCES` names, so a `requires("network")` decorator
   behaves the same.
4. `--timeout` per module and `--junit-xml` are runner features to add when
   the harness grows a command-line entry point.
5. `--fail-env-changed` is not meaningful until environment snapshotting
   exists; recorded as not adopted.
