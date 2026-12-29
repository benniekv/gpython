# 01 - The unittest package, reverse engineered (CPython v3.15.2)

## Overview

This is the framework CPython's tests are written against and the first half
of the harness gpython must have: a test case runs because `unittest` drives
it, records the outcome and reports it. Measured from `Lib/unittest` at
`v3.15.2`: 13 modules, 7,198 lines.

## Sources

- `Lib/unittest/` at tag `v3.15.2`: `__init__.py`, `case.py`, `loader.py`,
  `main.py`, `result.py`, `runner.py`, `signals.py`, `suite.py`, `util.py`,
  `async_case.py`, `_log.py`, `mock.py`, `__main__.py`.

## Spec

### The modules

| Module | Lines | Role |
|---|---|---|
| `case.py` | 1,652 | `TestCase`, the 41 assertion methods, skip decorators, `ExpectedFailure` handling, `_Outcome`, `subTest`, module and class cleanup |
| `loader.py` | 491 | `TestLoader`: load from module, class, name, names, and filesystem discovery; the `load_tests` protocol |
| `suite.py` | 391 | `TestSuite` / `BaseTestSuite`, class and module fixture handling, `_ErrorHolder` |
| `runner.py` | 312 | `TextTestRunner`, `TextTestResult`, verbosity, failfast, buffer, warnings, durations |
| `main.py` | 280 | `TestProgram` / `main()`: argument parsing (`-v`, `-q`, `-f`, `-c`, `-b`, `-k`, ...), exit code |
| `result.py` | 259 | `TestResult`: counters and the `add*` hooks |
| `util.py` | 187 | `sorted_list_difference`, `unorderable_list_difference`, `three_way_cmp`, `_common_shorten_repr`, `strclass` |
| `async_case.py` | 158 | `IsolatedAsyncioTestCase` (needs `asyncio`) |
| `_log.py` | 87 | `_AssertLogsContext` used by `assertLogs` / `assertNoLogs` |
| `signals.py` | 71 | `_Python 3.15` lifecycle hooks used by `main` |
| `__init__.py` | 80 | the public exports (`TestCase`, `TestSuite`, `TestLoader`, `TextTestRunner`, `main`, `skip`, `skipIf`, `skipUnless`, `expectedFailure`, `addModuleCleanup`, `enterModuleContext`, `doModuleCleanups`, `SkipTest`, `IsolatedAsyncioTestCase`, ...) |
| `__main__.py` | 18 | `python -m unittest` entry point |
| `mock.py` | 3,212 | `unittest.mock`: `Mock`, `MagicMock`, `patch`, `PropertyMock` and the rest. A test module that imports `unittest.mock` needs it; it is a separate port (stdlib phase 72) |

### The TestCase lifecycle

`TestCase.run(result)` is the single entry point a test case has:

1. `setUpClass` runs once per class (`TestSuite._handleClassSetUp`), then
   `setUpModule` once per module (`_handleModuleFixture`).
2. Per method: `setUp` runs; the method body runs inside `_Outcome`; on exit
   `tearDown` runs; then every `addCleanup` function runs in reverse order;
   `addClassCleanup` items run after the last method of the class.
3. A `skipTest(reason)` call or a `SkipTest` raised in `setUp` records
   `addSkip(result, test, reason)`.
4. An equality failure raises `self.failureException` (`AssertionError`); any
   other exception is an error.
5. `subTest(...)` yields a context manager: each subtest the body fails is
   reported through `addSubTest(test, subtest, err)` and the parent is left
   marked failed.
6. `@expectedFailure` wraps the method: a failure is recorded through
   `addExpectedFailure` (a success in `expectedFailures`), a pass is
   `addUnexpectedSuccess`.
7. `test.id()` is `module.Class.method`; `shortDescription()` is the first
   line of the docstring or `method (module.Class.method)`.
8. `debug()` runs the method with no result, letting exceptions propagate.

### The assertion methods (41)

Every method raises `self.failureException` (default `AssertionError`) with a
standard message when the property does not hold, and returns `None` or a
context manager.

| Group | Methods |
|---|---|
| Truth | `assertTrue`, `assertFalse`, `fail` |
| Equality | `assertEqual`, `assertNotEqual`, `assertAlmostEqual`, `assertNotAlmostEqual`, `assertCountEqual` |
| Ordering | `assertLess`, `assertLessEqual`, `assertGreater`, `assertGreaterEqual` |
| Sequences and containers | `assertSequenceEqual`, `assertListEqual`, `assertTupleEqual`, `assertSetEqual`, `assertDictEqual`, `assertMultiLineEqual` |
| Membership and identity | `assertIn`, `assertNotIn`, `assertIs`, `assertIsNot`, `assertIsNone`, `assertIsNotNone` |
| Types and attributes | `assertIsInstance`, `assertNotIsInstance`, `assertIsSubclass`, `assertNotIsSubclass`, `assertHasAttr`, `assertNotHasAttr` |
| Text | `assertRegex`, `assertNotRegex`, `assertStartsWith`, `assertNotStartsWith`, `assertEndsWith`, `assertNotEndsWith` |
| Exceptions | `assertRaises`, `assertRaisesRegex` (both as callable and as context manager; the context manager exposes `.exception`) |
| Warnings | `assertWarns`, `assertWarnsRegex` |
| Logging | `assertLogs`, `assertNoLogs` |
| Subtests | `subTest` |

The type-specific comparisons use `_type_equality_funcs`: `assertEqual` on a
`str`, `list`, `tuple`, `dict`, `set` or `frozenset` dispatches to the
type-specific method, which is the behaviour the CPython test modules rely on
for the richer diff messages.

### Skip and expectation decorators

| Name | Behaviour |
|---|---|
| `skip(reason)` | raises `SkipTest(reason)` when the decorated function or class is called |
| `skipIf(condition, reason)` | skips only when `condition` is true |
| `skipUnless(condition, reason)` | skips when `condition` is false |
| `expectedFailure` | marks the test an expected failure |
| `TestCase.skipTest(reason)` | raises `SkipTest` from inside a test |
| `SkipTest` | an `Exception` subclass; the runner turns it into `addSkip` |

A decorator applied to a class skips every method of the class. The reason
text is carried in the result (`result.skipped` entries are
`(test, reason)` pairs).

### TestResult

`TestResult` is the recorder. Attributes: `testsRun`, `failures`, `errors`,
`skipped`, `expectedFailures`, `unexpectedSuccesses`, `shouldStop`.
Methods: `startTest`, `stopTest`, `startTestRun`, `stopTestRun`,
`addSuccess`, `addError`, `addFailure`, `addSkip`, `addExpectedFailure`,
`addUnexpectedSuccess`, `addSubTest`, `addDuration`, `wasSuccessful`,
`stop`, `printErrors`.

`wasSuccessful()` is true when `failures`, `errors` and `unexpectedSuccesses`
are all empty. `TextTestResult` adds the printed status (`ok`, `FAIL`,
`ERROR`, `skipped 'reason'`, `expected failure`, `unexpected success`) and
`TextTestRunner` adds `verbosity` (0, 1, 2), `failfast`, `buffer`, `warnings`,
`tb_locals` and `durations`.

### TestLoader

- `testMethodPrefix = 'test'`, `sortTestMethodsUsing = str.__lt__` (methods
  run in name order), `testNamePatterns = None`, `suiteClass = TestSuite`.
- `loadTestsFromModule(module, pattern=None)`: every `TestCase` subclass
  defined in the module; honours `load_tests(loader, tests, pattern)` when
  the module defines it.
- `loadTestsFromTestCase`, `loadTestsFromName`, `loadTestsFromNames`.
- `discover(start_dir, pattern='test*.py', top_level_dir=None)`: walks a
  package tree; imports modules; skips directories without `__init__.py`
  unless `top_level_dir` is given.
- The `load_tests` protocol is how the `test_*` packages (`test_os`,
  `test_string`, `test_ast`, ...) load their submodules: their `__init__.py`
  defines `load_tests` as `support.load_package_tests(os.path.dirname(__file__), *args)`.

### What the gpython harness must implement

The harness (`gpytest` Go package) needs this subset first, because the
selected test modules use it:

1. `TestCase` with the 41 assertion methods and their context-manager forms.
2. `skip`, `skipIf`, `skipUnless`, `expectedFailure`, `SkipTest`, `subTest`.
3. `TestResult` with the counters and `wasSuccessful`, `TextTestRunner` and
   `TestLoader` for direct execution of a module.
4. `load_tests` support, so a package's submodules are discovered.
5. `python -m unittest` argument parsing for parity only when the harness is
   driven from the Python side; the Go runner calls the loader directly.

`unittest.mock` is a separate port; a module that imports it is blocked until
stdlib phase 72.
