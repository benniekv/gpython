# 02 - The test.support package, reverse engineered (CPython v3.15.2)

## Overview

`test.support` is the standard library's test helper package: the guard
decorators that decide whether a test may run, the resource model that
`libregrtest` sets, and the helpers that make tests portable (temporary files,
subprocesses, warnings, threads, sockets). It is 10,626 lines in 25 modules;
`__init__.py` alone is 3,503 lines with 172 top-level names.

A gpython harness that intends to run CPython's test modules unmodified needs
this package ported, at least the parts the selected modules import. A test
that imports a helper that does not exist fails at import, which is why the
manifests record the oracle outcome and the route.

## Sources

- `Lib/test/support/` at tag `v3.15.2` (25 modules).

## Spec

### The modules

| Module | Lines | Top-level names | Purpose |
|---|---|---|---|
| `__init__.py` | 3,503 | 172 | the guard decorators, the resource flags, `captured_output` and the stdout recorders, `check_impl_detail`, `run_code`, `check_syntax_error`, `referenced`, `swap_attr`, `swap_item`, `PythonSymlink`, `SuppressCrashReport`, the size calculators |
| `os_helper.py` | 910 | 28 | `TESTFN`, `temp_dir`, `temp_cwd`, `change_cwd`, `create_empty_file`, `can_symlink`, `can_hardlink`, `can_xattr`, `unlink`, `rmtree`, `skip_unless_symlink`, `skip_unless_working_chmod` |
| `import_helper.py` | 464 | 24 | `import_module`, `import_fresh_module`, `CleanImport`, `DirsOnSysPath`, `isolated_modules`, `modules_setup`, `modules_cleanup`, `unload`, `forget`, `ensure_lazy_imports`, `make_legacy_pyc`, `frozen_modules` |
| `isolation.py` | 403 | 18 | `run_in_subprocess` and its decorators: runs a test in a fresh child process and replays its outcome |
| `script_helper.py` | 324 | 13 | `assert_python_ok`, `assert_python_failure`, `spawn_python`, `kill_python`, `make_script`, `make_zip_script`, `make_pkg`, `run_test_script` |
| `socket_helper.py` | 343 | 11 | `find_unused_port`, `bind_port`, `bind_unix_socket`, `transient_internet`, `tcp_blackhole`, `skip_unless_bind_unix_socket` |
| `threading_helper.py` | 291 | 10 | `threading_setup`, `threading_cleanup`, `start_threads`, `join_thread`, `run_concurrently`, `requires_working_threading` |
| `warnings_helper.py` | 219 | 11 | `check_warnings`, `check_no_warnings`, `check_no_resource_warning`, `WarningsRecorder`, `import_deprecated`, `check_syntax_warning` |
| `bytecode_helper.py` | 158 | 6 | `BytecodeTestCase.assertInBytecode`, `assertNotInBytecode`, `get_disassembly`, `CompilationStepTestCase`, `CodegenTestCase`, `CfgOptimizationTestCase` |
| `channels.py` | 278 | 8 | `_interpchannels` helpers for tests of cross-interpreter communication |
| `strace_helper.py` | 209 | 9 | `strace_python`, `get_events`, `get_syscalls`, `requires_strace` |
| `pty_helper.py` | 88 | 2 | `run_pty` on a pseudo-terminal |
| `venv.py` | 81 | 2 | `VirtualEnvironment` and its mixin for `venv` tests |
| `subprocess_runner.py` | 79 | 2 | runs one test method in a subprocess and reports the outcome |
| `testcase.py` | 65 | 3 | `ExceptionIsLikeMixin`, `FloatsAreIdenticalMixin`, `ComplexesAreIdenticalMixin` |
| `hypothesis_helper.py` | 53 | 0 | helpers for the optional Hypothesis tests (CI job) |
| `i18n_helper.py` | 63 | 5 | gettext translation snapshot helpers |
| `logging_helper.py` | 29 | 1 | `TestHandler` |
| `refleak_helper.py` | 8 | 1 | `hunting_for_refleaks` decorator |
| `ast_helper.py` | 46 | 1 | `ASTTestMixin` |
| `numbers.py` | 80 | 0 | `LARGEST`, `SMALLEST`, `HUGE` and friends used by numeric tests |
| `hashlib_helper.py` | 1,095 | 50 | OpenSSL and hash implementation probing |
| `asynchat.py`, `asyncore.py`, `smtpd.py` | 1,837 | 3, 13, 8 | copies of removed stdlib modules kept for the tests of the deprecated networking code |

Counts are from `ast` on the v3.15.2 files.

### The exceptions

| Name | Meaning |
|---|---|
| `Error` | base of the support exceptions |
| `TestFailed` | a failure raised from a helper rather than an assertion |
| `TestFailedWithDetails` | carries the error/failure list from a sub-run |
| `TestDidNotRun` | the test was never started (raised by the runner) |
| `ResourceDenied` | raised by `requires`; the runner treats it as a skip |

### The resource model

`libregrtest` sets `support.use_resources` to a dict of the enabled resources;
when it is `None` (a direct run) every resource is assumed enabled.

- `is_resource_enabled(resource)` is true when `use_resources is None` or the
  resource is in the dict.
- `get_resource_value(resource)` returns the value in the dict, or `None`.
- `requires(resource, msg=None)` returns a decorator that raises a
  `unittest.SkipTest` (through `ResourceDenied`) when the resource is denied.
- `requires_resource(resource)` is the same guard for a single resource.

Resource names (`libregrtest.utils`): `ALL_RESOURCES = ('audio', 'console',
'curses', 'largefile', 'network', 'decimal', 'cpu', 'subprocess', 'urlfetch',
'gui', 'walltime')`; `RESOURCE_NAMES` adds `extralargefile`, `tzdata`,
`xpickle`, `wantobjects`. `-u none` is the default; `-u all` enables every
`ALL_RESOURCES` name; `-uall,-cpu` is the CI form.

### The guard decorators

| Decorator | Effect |
|---|---|
| `cpython_only` | skips unless `check_impl_detail(cpython=True)` |
| `impl_detail(cpython=..., pypy=..., **details)` | skips unless the running implementation matches |
| `requires(resource, msg=None)` | skips unless the resource is enabled |
| `requires_resource(resource)` | same, single resource |
| `requires_zlib`, `requires_gzip`, `requires_bz2`, `requires_lzma`, `requires_zstd` | skips when the module is missing |
| `requires_working_socket` | skips when no socket can be created |
| `requires_fork`, `requires_subprocess` | skips without fork / subprocess |
| `requires_debug_ranges`, `has_no_debug_ranges` | debug-range checks |
| `requires_gil_enabled`, `expected_failure_if_gil_disabled` | free-threaded build handling |
| `requires_freebsd_version`, `requires_linux_version`, `requires_mac_ver` | kernel/libc version guards |
| `thread_unsafe` | marks a test for the serial runner |
| `skip_if_buildbot`, `skip_if_sanitizer`, `skip_if_pgo_task`, `skip_if_buggy_ucrt_strfptime`, `skip_if_unlimited_stack_size`, `skip_android_selinux`, `skip_emscripten_stack_overflow`, `skip_wasi_stack_overflow` | environment skips |
| `no_tracing`, `no_rerun`, `refcount_test`, `bigmemtest`, `nomemtest`, `bigaddrspacetest`, `run_with_locale`, `run_with_locales`, `run_with_tz`, `anticipate_failure`, `check_sizeof`, `calcobjsize` | runner-behaviour and measurement decorators |
| `is_resource_enabled`, `get_resource_value`, `check_impl_detail` | plain functions used inside tests |
| `skip(reason)` / `SkipTest` | from `unittest`, re-exported |

`anticipate_failure` is the local "expected failure with a reason" helper: a
failure raised through it is reported as an expected failure with a detail
message, which `libregrtest` records.

### The helper groups used directly by tests

| Group | Functions |
|---|---|
| Captured streams | `captured_output`, `captured_stdout`, `captured_stderr`, `captured_stdin`, `record_original_stdout`, `get_original_stdout`, `flush_std_streams` |
| Garbage collector | `gc_collect`, `disable_gc`, `gc_threshold` |
| Code and compilation | `run_code`, `check_syntax_error`, `check_syntax_warning`, `check_free_after_iterating` |
| Object mutation | `swap_attr`, `swap_item`, `get_attribute` |
| Locale and timezone | `run_with_locale`, `run_with_locales`, `run_with_tz` |
| Memory | `set_memlimit`, `bigmemtest`, `nomemtest`, `bigaddrspacetest`, `get_pagesize`, `calcobjsize`, `calcvobjsize`, `check_sizeof` |
| Subprocess and isolation | `script_helper.*`, `isolation.run_in_subprocess`, `run_test_script`, `reap_children`, `args_from_interpreter_flags` |
| Files | `os_helper.TESTFN`, `temp_dir`, `temp_cwd`, `change_cwd`, `create_empty_file`, `unlink`, `rmtree`, `make_bad_fd` |
| Imports | `import_helper.*` |
| Warnings | `warnings_helper.*` |
| Threads | `threading_helper.*` |
| Sockets | `socket_helper.*`, `transient_internet` |

### What a gpython harness needs from test.support

The harness registers a `test.support` module that supplies the guard
decorators, the resource model and the exceptions, plus `os_helper` and
`import_helper` as far as the selected modules import them. The rest is
ported with the stdlib phase of the feature it tests (`script_helper` needs
subprocess, phase 64; `socket_helper` needs sockets, phase 69;
`bytecode_helper` needs `dis`, phase 65).

A skipped guard is a valid outcome: the harness maps `ResourceDenied` and
`unittest.SkipTest` to the `skip` outcome with the reason text, exactly as the
oracle does.
