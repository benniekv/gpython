# 11 - Go Concurrency in gpython

## Overview

**Decision (2026-12-30).** gpython has no GIL: Go goroutines and Go's garbage
collector replace CPython's threads and reference counts. That does **not**
make Python objects safe to touch from two goroutines. Go's memory model
requires synchronisation for any concurrent access to shared mutable state, a
concurrent map write is a fatal runtime error rather than a Python exception,
and `python.Context` documents (in `internal/python/run.go`) that a context may not be used
concurrently.

This file records what gpython's execution model actually shares, what the
race detector says about it today, what the prior art (Jython, IronPython,
CPython's free-threaded build from PEP 703) did, and the design decision:

- **Option C** - a `python.Context` is owned by one goroutine; interpreters run in
  parallel as separate contexts; work is handed between them by channel, and
  only immutable objects (`*python.Code`, a prepared `*python.ModuleImpl`, readied
  `*python.Type`, tuples, bytes, strings) cross the boundary. This is the model
  the `examples/multi-context` program and `gpytest.RunTestTasks` already use.
- **Option D** - non-VM work that does not touch a context (compiling, and
  later regex, hashing, byte processing) runs on goroutines over immutable or
  copy-on-write inputs.
- **Option A** (one process-wide runtime lock) is rejected: it recreates the
  GIL. **Option B** (per-object locking, PEP 703 style) is rejected as the
  default: it costs a lock header on every container for a parallelism the
  context model already gives, and it needs a deadlock rule that Python code
  cannot see. Both are kept as recorded alternatives, not as dead ends.

The recommendation is in Part 3, the prior art in Part 5, the safety contract
in Part 6, the gpython-only concurrency modules (`_gochan`, `_gosync`) in
Part 7, and the phases in Part 8. The open questions follow Verification.

The extension modules of Part 7 are the answer to "make concurrency a language
extension": Go channels, locks, `Once`, a wait group, an event, a condition, a
semaphore, atomics and a goroutine runner are exposed to Python as two builtin
modules, registered the way every Go-implemented module in this repository is
registered, and marked as a deviation because CPython has no such modules.

## Sources

### Local, measured in the gpython checkout at `3a36436` (2026-12-30)

(The measurement was taken before phases 87 and 88 landed; `internal/pegen` does
not touch `internal/python/`, so the inventory and the race results stand. Checkout HEAD
when the file was written: `feed063`.)

| Path | Used for |
|---|---|
| `internal/python/run.go` | The `Context` interface and its concurrency contract (lines 20-31) |
| `internal/python/module.go` | `ModuleStore`, `Module`, `ModuleImpl`, `Runtime`/`gRuntime` |
| `internal/python/type.go`, `internal/python/exception.go`, `internal/python/py.go` | Type objects, `delayedReady`, `TypeMakeReady`, exception classes |
| `internal/python/dict.go`, `internal/python/list.go`, `internal/python/set.go`, `internal/python/bytes.go`, `internal/python/code.go` | The map/slice containers and their fields |
| `internal/python/frame.go`, `internal/vm/eval.go`, `internal/vm/vm.go` | Frame and `Vm` lifetime; `RunFrame` creates one `Vm` |
| `internal/stdlib/imp/imp.go` | The process-global import-lock counter |
| `internal/importbootstrap/import.go` | `loadUnlocked` calls `PrepareModuleImpl` on the shared `ModuleImpl` |
| `internal/stdlib/stdlib.go` | The `context` implementation, `PrepareModuleImpl`, `Close`/`Done` |
| `internal/gpytest/runtests.go` | `RunTestTasks`: one goroutine and one new context per task |
| `examples/multi-context/main.go` | The documented sharing model for `*python.Code` and contexts |
| `Makefile` | `test-race` target (`go test $(TAGS) $(GOFLAGS) -race $(GOPKGS)`) |
| `specs/02-language-upgrade/05-code-gap-analysis.md`, `specs/01-module-system/02-module-object-model.md` | The multi-context model and the module store; the "Go design notes" mapping used in Part 7 |
| `specs/01-module-system/01-import-pipeline.md` | `BuiltinImporter` in `sys.meta_path`, the inittab, `_imp.is_builtin` (Part 7.2) |
| `specs/02-language-upgrade/07-repository-guide.md` | The `internal/stdlib/` layout, the `stdlib -> compile, py` dependency rule, the module style and test patterns (Part 7) |
| `specs/03-c-modules/01-c-module-inventory.md` | The extension-module naming convention (`_thread`, `_io`) and the "Process and concurrency" table |
| `specs/05-peps/03-imports-and-modules.md` | PEP 451 `__spec__` for a builtin module (Part 7.2) |
| `internal/stdlib/frozenimportlib/frozenimportlib.go`, `internal/stdlib/sys/sys.go`, `internal/stdlib/binascii/binascii.go`, `internal/python/iterator.go`, `internal/pyio/file.go` | `BuiltinModuleNames`, `sys.builtin_module_names`, the `RegisterModule` + `init()` example, `M__`/`I__` dunder registration, `__enter__`/`__exit__` |

### Commands run (2026-12-30, `go version go1.27.5 linux/amd64`)

| Command | Result |
|---|---|
| `go test -tags=ci -race ./internal/python/ ./internal/vm/ ./internal/compile/` | exit 1, **0** `DATA RACE` reports; `TestImportPipelineErrorTexts`, `TestVm`, `TestCompile` fail |
| `go test -tags=ci ./internal/python/ ./internal/vm/ ./internal/compile/` | exit 1, the **same three** failures - the race build adds no failure |
| `go test -tags=ci -race ./internal/gpytest/ ./internal/stdlib/... ./internal/parser/ ./internal/symtable/ ./ast/ ./internal/importlib/` | 0 `DATA RACE`; `parser` fails `TestGrammar` and `TestScannerTokens`; every other package `ok` |
| `go run -race` probes in a scratch module with `replace` to the checkout | see the probe table in Part 1.4 |

### Web, all fetched 2026-12-30

| URL | Used for |
|---|---|
| `https://peps.python.org/pep-0703/` and `https://raw.githubusercontent.com/python/peps/main/peps/pep-0703.rst` | PEP 703: status Final (3.13), biased reference counting, per-object mutex `PyMutex ob_mutex`, Python critical sections, optimistic `dict`/`list` reads, `Py_mod_gil`, measured overhead 5-6% single-thread / 7-8% multi-thread on pyperformance 1.0.6 (Intel Skylake / AMD Zen 3) |
| `https://peps.python.org/pep-0779/` | Status Final (3.14); three phases of free-threading rollout, Phase II = supported but optional |
| `https://peps.python.org/pep-0684/` | Per-interpreter GIL: runtime state moves out of C globals into `PyInterpreterState`; shared builtin types are immutable except `__subclasses__` |
| `https://docs.python.org/3/howto/free-threading-python.html` | Free-threading HOWTO: single-thread overhead about 1% (macOS aarch64) to 8% (x86-64 Linux); GIL re-enabled on importing an extension that lacks `Py_mod_gil`; iterators and `frame.f_locals` documented unsafe |
| `https://docs.python.org/3/builtins/threadsafety.html` | Thread-safety levels (Incompatible / Compatible / Safe on distinct objects / Atomic) and the per-type `list`/`dict`/`set`/`bytearray`/`memoryview` atomicity rules; "operations that involve multiple accesses, as well as iteration, are never atomic" |
| `https://go.dev/ref/mem` | Go memory model: "Programs that modify data being simultaneously accessed by multiple goroutines must serialize such access"; DRF-SC; a data race is a write concurrent with a read or write |
| `https://go.dev/doc/articles/race_detector` | `-race` usage, report format, "concurrent reads and writes of the same map are not safe", typical race on a global map; runtime overhead 5-10x memory, 2-20x time |
| `https://jython.readthedocs.io/en/latest/Concurrency/` | *Definitive Guide to Jython* ch. 19: Jython threads are Java threads, `dict`/`set` are `ConcurrentHashMap`, the import lock is global for the runtime, "Jython ensures that its underlying mutable collection types - dict, list, and set - cannot be corrupted. But updates still might get lost" |
| `https://raw.githubusercontent.com/jython/jython/master/README.txt` | Jython targets CPython **2.7** |
| `https://raw.githubusercontent.com/jython/jython/master/src/org/python/core/PyDictionary.java` | `ConcurrentMap internalMap` = `ConcurrentHashMap`; `synchronized(internalMap)` around `merge*` |
| `https://raw.githubusercontent.com/jython/jython/master/src/org/python/core/PyList.java` | `ArrayList` backing; 64 `synchronized` occurrences (per-object monitor) |
| `https://raw.githubusercontent.com/jython/jython/master/src/org/python/core/PySet.java`, `.../util/Generic.java` | `Generic.concurrentSet()` = `Collections.newSetFromMap(ConcurrentHashMap(16, 0.75, 2))` |
| `https://raw.githubusercontent.com/jython/jython/master/src/org/python/core/ThreadState.java`, `ThreadStateMapping.java`, `.../core/Py.java` | `ThreadState` per Java thread (`[frame, exception, call_depth, tracing, tracefunc...]`), looked up through a `ThreadLocal<Object[]>` plus weak-keyed maps |
| `https://raw.githubusercontent.com/jython/jython/master/Lib/threading.py` | `Thread(JavaThread)` wraps `java.lang.Thread`; `Lock`/`RLock`/`Condition` from `_threading`; `Semaphore` from `java.util.concurrent` |
| `https://raw.githubusercontent.com/jython/jython/master/src/org/python/modules/thread/PyLocal.java`, `PyLock.java`, `thread.java` | `threading.local` = `ThreadLocal<Object[]>`; `PyLock` uses `synchronized`/`wait`/`notifyAll`; `start_new_thread` starts a `FunctionThread` |
| `https://raw.githubusercontent.com/IronLanguages/ironpython3/main/src/core/IronPython/Runtime/PythonContext.cs` | Shared engine state: `lock (_moduleState)`, `lock (_setAttrSites)` etc. for call-site dictionaries, `Interlocked.CompareExchange` lazy init, `ImportLock` "the global import lock (_imp.acquire_lock), re-entrant and owned by a thread", `ThreadLocal` traceback listeners, `ConcurrentDictionary` error handlers |
| `https://raw.githubusercontent.com/IronLanguages/ironpython3/main/src/core/IronPython/Runtime/CommonDictionaryStorage.cs`, `DictionaryStorage.cs` | "This dictionary storage is thread safe for multiple readers or writers"; writes `lock (this)`, reads lock-free, buckets replaced atomically |
| `https://raw.githubusercontent.com/IronLanguages/ironpython3/main/src/core/IronPython/Runtime/PythonList.cs` | `volatile object?[] _data`; `lock (this)`; the monitor is released around user-code calls (`MonitorUtils.Exit` before `PythonOps.IsOrEqualsRetBool`) |
| `https://raw.githubusercontent.com/IronLanguages/ironpython3/main/src/core/IronPython/Runtime/Operations/PythonOps.cs` | `[ThreadStatic]` exception state, function/frame stack, `InfiniteRepr` |
| `https://raw.githubusercontent.com/IronLanguages/ironpython3/main/src/core/IronPython.Modules/_thread.cs` | `start_new_thread` starts a .NET `Thread`; `get_ident` = `Environment.CurrentManagedThreadId`; `@lock` uses `Interlocked.CompareExchange` + `AutoResetEvent`; `[ThreadStatic] _sentinelLocks` |
| `https://raw.githubusercontent.com/IronLanguages/ironpython3/main/tests/suite/test_threadsafety.py` | The engine's concurrency test: class/dict/list/type-creation churn against a reader |
| `https://api.github.com/repos/IronLanguages/ironpython3/git/trees/main?recursive=1` | Tree listing: no `threading.py` in the repo (`tests/suite/stdlib/test_threading.py` only) |
| `https://ironpython.net/documentation/dotnet/` | The .NET integration doc; measured: it contains no threading or thread-safety section |
| `https://raw.githubusercontent.com/IronLanguages/ironpython3/main/docs/differences-from-c-python.md` | Measured: no mention of threads, GIL or locks |

Not measured and marked so below: the DLR's own light-lambda/call-site
caching lives in the `Microsoft.Dynamic`/DLR assemblies, not in the IronPython
repository tree, so it was not inspected; Jython's `Lib/test` results were not
run; the gpython probe results are from one date on one host.

## Spec

### Part 1 - gpython's execution model today

#### 1.1 The objects

| Concept | Go type | Where | Lifetime |
|---|---|---|---|
| Interpreter environment | `stdlib.context` implementing `python.Context` | `internal/stdlib/stdlib.go` | per context; holds `store *python.ModuleStore` |
| Module store | `python.ModuleStore` | `internal/python/module.go` | per context: `modules map[string]*Module`, `sysModules StringDict`, `Builtins`, `Importlib`, `lazyMode`, `lazyFilter`, `lazyModules`, `lazyPending`, `lazyResolving` |
| Module instance | `python.Module` | `internal/python/module.go` | per context; `Globals StringDict` is `impl.Globals.Copy()` (shallow) |
| Module prototype | `python.ModuleImpl` | `internal/python/module.go`, registered in `gRuntime` | process-wide, shared by every context; `Code` written by `PrepareModuleImpl` |
| Frame | `python.Frame` | `internal/python/frame.go` | per call: `Stack []Object`, `Localsplus []Object`, `Blockstack []TryBlock`, `Globals`/`Locals`/`Builtins` `StringDict` |
| VM | `vm.Vm` | `internal/vm/eval.go` | per `RunFrame` call (`var vm = Vm{...}` at `internal/vm/eval.go:2466`); holds `frame`, `curexc`, `exc`, `context` |
| Code | `python.Code` | `internal/python/code.go` | created by `python.Compile`, no context; `examples/multi-context` treats it as shared read-only |
| Type | `python.Type` | `internal/python/type.go` | package-level builtins created at init; Python classes created per class statement |

The `Context` interface doc comment is the current contract, verbatim:

```go
// If you access a Context from multiple groutines, you are responsible that access is not concurrent,
// with the exception of Close() and Done().
```

`gpytest.RunTestTasks` already runs **each task in its own context in a new
goroutine** (`internal/gpytest/runtests.go`, `go func() { task.run() ... }()` and
`NewContext` inside `task.run`). That is the one concurrent-context code path
the test suite exercises today.

#### 1.2 The shared-state inventory

Measured by reading the sources (`grep` over the non-test files) and by the
probes in 1.4. "Scope" is `global` (one per Go process) or `context` (one per
`python.Context`) or `object` (one per Python object).

| Structure | Where | Scope | Guarded? | Concurrent access |
|---|---|---|---|---|
| `gRuntime` (`Runtime{mu sync.RWMutex; ModuleImpls map[string]*ModuleImpl; FrozenModules map[string]FrozenModuleEntry}`) | `internal/python/module.go:256-265` | global | `mu` on every read and write | safe for the maps; it hands out pointers to shared `*ModuleImpl` |
| `*ModuleImpl` fields: `Info`, `Methods`, `Globals`, `CodeSrc`, `CodeBuf`, **`Code`** | `internal/python/module.go:41-53` | global (registry entry) | none | **unsafe**: `Code` is written by `PrepareModuleImpl` (measured race, 1.4 probe 2); `Globals` is copied shallowly so objects it holds are shared |
| `delayedReady []*Type` | `internal/python/type.go:237` | global | none | appended by `TypeDelayReady` from `NewType*`; read and cleared by `TypeMakeReady` in `python`'s `init`; `internal/stdlib/binascii`, `internal/stdlib/array` create types at their package init, after `python`'s `init` (`grep NewType internal/stdlib/`), so those types are never readied eagerly - a latent race, not observed under `-race` |
| Package-level `*Type` values (39 top-level `var X = ...NewType...` lines in `internal/python/`, plus `var (...)` entries; `Type.Dict` is a `StringDict`, `Type.Mro`/`Bases` are `Tuple`) | `internal/python/*.go` | global | writes only at init and `Ready()` | read-safe after `Ready()`; a shared type must never be readied twice concurrently |
| `impImportLockMu sync.Mutex` + `impImportLockDepth int` | `internal/stdlib/imp/imp.go:53-56` | global | mutex per access | safe, but **one depth counter for the whole process**, not one per context |
| Singleton exception objects (`errClosed`, `expectingDict`, `floatDivisionByZero`, `NotImplemented`, `None`, `True`, `False`) | `internal/python/exception.go`, `internal/python/float.go`, `internal/pyio/file.go` | global | none | shared `*Exception` with a mutable `Dict StringDict`; safe only if no Python code sets attributes on the instance |
| `VmEvalCode`, `VmRunFrame`, `NewContext`, `Compile`, `InputHook`, `DefaultContextOpts` | `internal/python/py.go`, `internal/python/run.go` | global function variables | none | written once at init (`vm`, `stdlib`), `InputHook` set by `repl`; read on every call |
| `DefaultCoreSysPaths`, `DefaultAuxSysPaths` | `internal/python/run.go:75-93` | global slices, exported | none | read (copied) by `DefaultContextOpts`; an embedder mutating them races with readers |
| Unicode tables `stringLowerSpecial`, `stringUpperSpecial`, `stringTitleSpecial`, `stringCasefoldSpecial` (maps) | `internal/stdlib/unicodedata/stringtables.go` | global | never written after init | read-safe |
| `ModuleStore` fields (see 1.1) | `internal/python/module.go:80-108` | context | none | **unsafe** if two goroutines touch one context |
| `Module.Globals`, `Module.Context` | `internal/python/module.go:285-289` | context (object) | none | unsafe if shared; the `Globals` copy shares values with the prototype |
| `Frame`, `Vm` | `internal/python/frame.go`, `internal/vm/vm.go` | context/object | none | safe while owned by the executing goroutine only |
| `py.context` fields `closeOnce sync.Once`, `closing`, `closed`, `running sync.WaitGroup`, `done chan struct{}` | `internal/stdlib/stdlib.go:45-53` | context | `sync.Once` for `Close` | `Close()` and `Done()` are documented safe; `closing`/`closed` are read by `pushBusy` without a lock |
| `gpytest.taskCounter int32` | `internal/gpytest/runtests.go` | global | `atomic.AddInt32` | safe |
| `parser.tokenToString`, `parser.tokens`, `parser.keywords`, `parser.softKeywords`, `parser.lexer.operators`, `internal/parser/scanner.scannerOperators`, `compile`/`symtable` tables | `internal/parser/*.go` | global | written in `init` | read-safe |
| `examples/multi-context` shared `*python.Code` | `examples/multi-context/main.go` | global via the example | none | read-only by convention; `Code.Weakreflist *List` is never assigned today |

Counts measured by `grep` over the non-test files: **2** `sync.*` uses in
`internal/python/` (`sync.RWMutex` in `module.go`) and `internal/stdlib/imp/imp.go` (`sync.Mutex`), **2** in
`internal/stdlib/` (`sync.Once`, `sync.WaitGroup` per context), **0** goroutines in
`internal/python/`, `internal/vm/`, `internal/compile/`, `internal/parser/`, `internal/symtable/`; **1** `go func` in `gpytest`
(`RunTestTasks`) and **2** in `examples/multi-context`; **15** `&ModuleImpl{`
prototypes and **24** `RegisterModule`/`RegisterSourceModule`/
`RegisterFrozenModule` call sites in `internal/python/`, `internal/stdlib/`, `internal/importlib/`.

#### 1.3 Object model: which core types are Go maps or slices

A concurrent map write in Go is a fatal runtime error ("fatal error: concurrent
map writes"), not a panic that `recover` can catch and not a Python exception;
the interpreter process dies. Concurrent slice append races corrupt the length
and the backing array.

| Python type | Go representation | File | Hazard |
|---|---|---|---|
| `dict` (string keys), module `Globals`, `Type.Dict`, `sys.modules` | `StringDict{data *stringDictData{keys []string; values map[string]Object}}` | `internal/python/dict.go:405-422` | map write + slice append: fatal map error or torn `keys`/`values` |
| `set`, `frozenset` | `Set{items map[Object]SetValue}` | `internal/python/set.go:33` | fatal map error |
| `list` | `List{Items []Object}` | `internal/python/list.go:24` | slice header and backing array race |
| `bytes` | `Bytes []byte` | `internal/python/bytes.go:29` | immutable by convention; the slice is exported, so a Go embedder can alias it |
| `bytearray`, `memoryview` | **do not exist** in gpython yet | `internal/python/bytes.go:334` records the deviation | nothing to protect; both are documented mutable/atomic-path types in free-threaded CPython |
| `tuple` | `Tuple []Object` | `internal/python/tuple.go` | immutable by convention |
| frame stack / locals | `Frame.Stack []Object`, `Frame.Localsplus []Object`, `Frame.Blockstack []TryBlock` | `internal/python/frame.go:27-71` | per-frame; must stay on one goroutine |
| function / generator state | `Function{Globals, ...}`, `Generator{Frame}` | `internal/python/function.go`, `internal/pyexec/generator.go` | per object |
| `Code` | `Code{Code string, Consts Tuple, Names/Varnames/... []string, Weakreflist *List}` | `internal/python/code.go:21-48` | read-only today; `Weakreflist` is the one mutable field and is never set |
| `type` | `Type{Base *Type, Dict StringDict, Bases Tuple, Mro Tuple, Flags uint, ...}` | `internal/python/type.go:82-108` | `Ready()` writes `Base`, `Mro`, `Flags`, `Dict` lazily |

The `Object` interface is `interface{ Type() *Type }` (`internal/python/py.go:15`). There
is no lock or header field on any object: option B would have to add one to
each of the 40-odd Go-defined types or wrap them.

#### 1.4 Probes under the race detector

A scratch module (`go.mod` with `replace github.com/go-python/gpython =>
/home/bennie/Desktop/ansible/gpython`) ran the scenarios below with
`go run -race . -mode <mode>` on 2026-12-30. Nothing in the repository was
changed for the probes.

| Probe | What it does | Result |
|---|---|---|
| `same-context` | two goroutines run `x = x + 1` 100 times in **one** context | **3 `WARNING: DATA RACE`**: read at `python.StringDict.Get` (`internal/python/dict.go:430`) in `vm.do_LOAD_NAME` vs write at `py.(*StringDict).Set` (`internal/python/dict.go:444`) in `vm.do_STORE_NAME`; without `-race` the same probe exits 0 (a race is not guaranteed to be observed in one run) |
| `two-contexts` | two goroutines call `python.NewContext` and run code | **DATA RACE**: read `stdlib.(*context).PrepareModuleImpl` (`internal/stdlib/stdlib.go:106`) vs write (`internal/stdlib/stdlib.go:107`), reached from `importbootstrap.loadUnlocked` (`internal/importbootstrap/findload.go`) during `NewContext`'s `python.Import(ctx, "builtins", "sys")` |
| `shared-globals`, `two-contexts-class`, `import-same` | two goroutines create contexts, build dicts/lists, define classes, import `importlib` | the same `PrepareModuleImpl` race in every one (each of them calls `NewContext` concurrently) |
| `seq-create-run` | contexts created **sequentially**, then run `s = s + i` 2000 times concurrently | clean, exit 0 |
| `parallel-compile` | 4 goroutines call `python.Compile` on the same source | clean, exit 0 |
| `binascii` | contexts created sequentially, then `import binascii` and `binascii.Error('boom')` concurrently | clean, exit 0 |

The finding that matters: **concurrent context creation is unsafe today**, and
the race is in the source-module preparation path, not in the VM. The existing
test suite passes `-race` because `gpytest.RunTestTasks` is called with one
task at a time, so contexts are created one after another.

### Part 2 - Why gpython needs no GIL, and what that buys

1. **No reference counts.** Go's collector owns object lifetime. CPython's GIL
   exists mainly to make `ob_refcnt` updates atomic (PEP 703's own motivation
   and the Jython book's explanation). gpython has nothing analogous to
   protect, so there is no per-operation increment to serialise and no
   "deferred reference counting" or "biased reference counting" to emulate.
   PEP 703's `ob_ref_local`/`ob_ref_shared`/`ob_tid` fields and its
   immortalisation work are all about CPython's refcounts and have no gpython
   counterpart.
2. **Blocking calls yield goroutines.** A Go goroutine blocked in a file read
   or a timer parks on the netpoller and the OS thread runs another goroutine.
   A CPython thread blocked in `read` releases the GIL; gpython gets the same
   effect without any release protocol.
3. **Parallel Python execution is real** - as long as mutation is protected.
   Two contexts, or two goroutines obeying the ownership rule, run bytecode on
   two cores at once; the race detector is the proof tool.
4. **What does not go away.** Go's memory model still says: "Programs that
   modify data being simultaneously accessed by multiple goroutines must
   serialize such access" (`https://go.dev/ref/mem`). CPython's atomicity
   contract under the GIL (a single `dict.__setitem__`, a single
   `list.append`) is a property gpython does not get for free and cannot get
   without per-object locks (option B). The Python-level contract for gpython
   is therefore: **objects are not shared between threads unless the program
   locks them or they are immutable**.

What replaces PEP 703 in the spec register (`05-peps/07-not-applicable.md`
records 684/703/779 as not applicable because gpython has no GIL): Parts 3 to
6 of this file. The parts of PEP 703 that *do* transfer are the atomicity
question and the lock-ordering question for option B; the parts that do not
are refcounting (biased/deferred/immortal), mimalloc and QSBR, the
`Py_mod_gil` slot (no C extensions), and the free-threaded ABI.

### Part 3 - Design options with trade-offs

#### Option A - a global runtime lock

One `sync.RWMutex` or `sync.Mutex` held around `RunCode` (a GIL under another
name).

- **Buys:** Python-level atomicity of every operation, exactly the CPython
  semantics a Python program may rely on; a small diff; the simplest thing to
  reason about; existing code that shares objects accidentally keeps working.
- **Costs:** no CPU parallelism for Python code at all; it is the thing
  gpython does not need; `-race` would be clean only by serialising everything,
  hiding rather than fixing the map-write hazard if the lock is ever missed.
- **internal/python/ impact:** none on the containers. A missed lock path is a silent race.
- **Verdict:** rejected as the design. Acceptable only as a temporary guard
  around one known-unsafe region.

#### Option B - per-object locking, PEP 703 style

A mutex per mutable object (a 1-byte `PyMutex` equivalent), acquired around
each mutation and, for reads, optimistically skipped with a retry; plus
"Python critical sections" that suspend outer locks when a nested operation
would block or would acquire a lock that is already held.

- **Buys:** true parallel Python threads over shared objects; CPython 3.13+
  free-threading semantics, so `test_threading` cases that mutate a shared
  list from two threads could pass; a future `threading` module whose threads
  share one interpreter context.
- **Costs:** a lock field or wrapper on every one of the ~40 Go-defined types
  and every container; every `StringDict`/`List`/`Set` method pays an
  acquire/release; lock-order rules and deadlocks that Python code cannot see
  (PEP 703 needed a whole critical-section design for this, and Jython's
  `PyList` and IronPython's `PythonList` both had to release the monitor
  around user callbacks for the same reason); `Ready()`/`Dict` lazy
  initialisation would need the same protection; and Go's fatal concurrent map
  write means a missed lock kills the process, not just corrupts a result.
- **internal/python/ impact:** invasive in `internal/python/` (the base package) and all containers.
- **Measured cost reference:** PEP 703 reports 5-6% single-thread and 7-8%
  multi-thread overhead on pyperformance 1.0.6; the free-threading HOWTO
  reports 1-8% depending on platform; Jython's `dict` is concurrent at the
  cost of a `ConcurrentHashMap`, its `list` locks on every method.
- **Verdict:** rejected as the default; keep as an opt-in for a specific
  shared object only if a real workload demands it (open question 4).

#### Option C - per-context ownership with channel passing

Each `python.Context` is owned by exactly one goroutine. Parallelism is **between
contexts**. Values cross a channel only if they are immutable or by copying.

- **Buys:** the model `internal/python/run.go` already documents and `examples/multi-context`
  already demonstrates; no lock on any `StringDict`, `List`, `Set` or frame; a
  `-race`-provable safety argument (one goroutine owns the context, the only
  shared state is `gRuntime`, the registry, and immutable objects); the VM
  loop stays a plain switch; full CPU parallelism for independent workloads.
- **Costs:** no Python-level shared mutable objects between threads (a
  `threading` module implemented this way cannot share a dict the way CPython
  can); two contexts cannot see each other's modules; the shared `*ModuleImpl`
  and `*Type` paths must be made genuinely immutable (the measured
  `PrepareModuleImpl` race is exactly this boundary); starting a context costs
  a `python.Import(ctx, "builtins", "sys")` plus the module preparation.
- **internal/python/ impact:** fix the shared-`ModuleImpl` write; document `*Code` and
  prepared `*ModuleImpl` as immutable; no container changes.
- **Verdict:** **recommended default**.

#### Option D - parallel non-VM work

`python.Compile` takes no context (measured: `parallel-compile` probe is clean
under `-race`); parsing, symtable and compilation are pure functions of the
source text plus package-level read-only tables. Regex (phase 54), hashing
(phase 60), bytes/str processing over large inputs and file I/O in the stdlib
have the same property: the heavy work does not touch a `Context`.

- **Buys:** immediate speedups with no semantic risk: parallel compilation of
  the modules a program imports; parallel test compilation; regex/hash on big
  inputs; I/O concurrency for file/socket operations.
- **Costs:** the result must be immutable or copied; anything that also writes
  a shared cache (like `ModuleImpl.Code`) reintroduces the measured race;
  goroutine startup for tiny inputs is pure loss, so a size threshold is
  needed.
- **Verdict:** **recommended, alongside C**.

#### Recommendation

**Option C plus Option D.** C for anything that touches a `Context`; D for
compilation and other pure work. Reasons: the context model is already the
documented contract and already used by the test harness and the example; the
containers have no lock and Go's fatal map write makes any shared-mutable
design a process-killer; the race detector can actually prove C (one owner
per context, immutable hand-off) while it can only sample B; and the measured
race in `PrepareModuleImpl` shows the work C needs is small and local.

### Part 4 - Where goroutines can actually win, ranked

| Rank | Opportunity | Gain | Why |
|---:|---|---|---|
| 1 | Blocking I/O in the stdlib: `pyio.File`, `os`, `time.sleep` (today), `socket`/`subprocess` (phases 64, 69) | **large** | a CPython thread blocked in a syscall releases the GIL; in Go a blocked goroutine costs a parked goroutine. A program that reads N files with N `threading` threads becomes I/O-parallel for free once the `threading` module exists |
| 2 | Concurrent contexts for parallel test execution (`gpytest`) | **large** (wall clock of the suite) | `RunTestTasks` already spawns a goroutine per task; the tests are independent contexts. Blocked today only by the `PrepareModuleImpl` race and by one-task-per-call usage |
| 3 | Parallel module compilation at startup and on import | **medium** | `python.Compile` is context-free (probe clean); a program importing many modules can compile them on several cores; the compile golden and difftest oracles are unaffected because the output is the same `*Code` |
| 4 | Parallel import of independent modules | **medium** | per-context stores already isolate the module state; the shared `*ModuleImpl.Code` write must move behind a once-per-impl preparation with an atomic publish (measured race) |
| 5 | The `threading` module as goroutines (phase 67) | **medium**, mostly compatibility | needed to run CPython's `test_threading` and library code that imports `threading`; the threads run Python in parallel only when they obey the ownership rule (which is the deviation to document) |
| 6 | Pure-computation stdlib accelerators: `re` (`_sre`, phase 54), `hashlib` (phase 60), large `bytes`/`str` operations | **medium** | the same Option D property: no `Context`, input immutable, output fresh |
| - | Per-opcode parallelism inside one frame | **none** | the opcode handlers mutate a shared operand stack and `Frame` by design; splitting work per opcode is a redesign of the VM |
| - | The VM interpreter loop (speculative parallel fetch/execute, parallel dispatch) | **none** | a switch over 102 opcodes with a shared stack; there is nothing independent to run |
| - | Making every container operation atomic (option B) to let threads share objects | **negative** | every `dict`/`list`/`set` operation pays a lock to buy a mode the context model does not need; PEP 703 measured the cost at 5-8% even before contention, Jython pays a `ConcurrentHashMap` on every `dict` and a monitor on every `list` method |

Stated as a rule: **parallelism is coarse-grained and at the context or
module level; nothing inside one frame is parallel.**

### Part 5 - Prior art: Jython and IronPython

Both are GIL-free Python implementations on managed runtimes with real
garbage collectors, so they are the closest prior art. PEP 703's own Related
Work section cites them: "Some alternative Python implementations like Jython
and IronPython do not have a global interpreter lock. However, they do not
support CPython extensions."

#### 5.1 Jython (fetched 2026-12-30, `master`; targets CPython 2.7)

- **Search for the GIL:** none; `threading.Thread` subclasses `JavaThread`,
  which wraps a `java.lang.Thread` (`Lib/threading.py`). The book states
  "all Python threads are mapped to Java threads and use standard Java garbage
  collection support".
- **What is shared:** one `PySystemState` by default for the whole runtime
  (`Py.defaultSystemState`), so `sys.modules` (a `PyDictionary`, i.e. a
  `ConcurrentHashMap`) and all module globals are shared by every thread.
  `PyDictionary.internalMap` is `ConcurrentMap<PyObject, PyObject>` =
  `new ConcurrentHashMap<>(16, 0.75f, 2)`.
- **What is per-thread:** `ThreadState` (`frame`, `exception`,
  `call_depth`, `tracing`, `tracefunc`, `profilefunc`, `compareStateDict`),
  obtained from `ThreadStateMapping`: a `ThreadLocal<Object[]>` for the
  in-call state plus weak-keyed `Map<Thread, ThreadState>` and
  `Map<ThreadState, Thread>` maps. `threading.local` (`PyLocal`) is a
  `ThreadLocal<Object[]>` holding a `PyDictionary`. A thread can be bound to a
  different `PySystemState` (`Py.setSystemState`).
- **What is locked and how:**
  - `dict`: a `ConcurrentHashMap` - fine-grained striped locking inside the
    JDK; `merge`/`mergeFromKeys`/`mergeFromSeq` take `synchronized(internalMap)`
    as a coarse lock (3 sites in `PyDictionary.java`).
  - `set`: `Generic.concurrentSet()` = `Collections.newSetFromMap(new
    ConcurrentHashMap<>(...))`.
  - `list`: **not** a concurrent collection. `PyList` is an `ArrayList` whose
    methods are `synchronized` on the `PyList` object (64 `synchronized`
    occurrences in `PyList.java`) - a per-object monitor.
  - `thread.Lock` (`PyLock`): `synchronized`/`wait`/`notifyAll`;
    `threading.Lock`/`RLock`/`Condition` are the Java implementations in
    `org.python.modules._threading`.
  - The import lock is "global for the entire Jython runtime" (book, "Module
    Import Lock").
- **What is documented as not thread-safe:** "Jython ensures that its
  underlying mutable collection types - dict, list, and set - cannot be
  corrupted. But updates still might get lost in a data race"; "iterations are
  not atomic, even on a ConcurrentHashMap"; user code shared between threads
  still needs locking; other Java collections such as `LinkedHashMap` are not
  protected. Thread locals "make using a thread pool problematic".
- **The cost:** every dict operation goes through `ConcurrentHashMap`
  (memory overhead per entry and per map, and a smaller default concurrency
  level of 2 chosen "to reduce allocation cost"); every list method takes a
  monitor, and iteration does not; the documented workaround for a hot import
  is to do it in a background thread; and the version gap - Jython is the
  Python 2.7 language, not 3.15, so its semantics are a guide and not an
  oracle.

#### 5.2 IronPython (fetched 2026-12-30, `IronLanguages/ironpython3` `main`)

- **Search for the GIL:** none. `_thread.start_new_thread` creates a .NET
  `Thread` (`src/core/IronPython.Modules/_thread.cs`); `get_ident` returns
  `Environment.CurrentManagedThreadId`.
- **What is shared:** the `PythonContext` (the engine/runtime): module state
  (`lock (_moduleState)`), the builtin-module cache (`lock (this)` in
  `GetBuiltinModule`), the `ImportLock` ("The global import lock
  (`_imp.acquire_lock`), re-entrant and owned by a thread" -
  `PythonContext.cs:696`), the `ConcurrentDictionary` error handlers, and the
  DLR call-site caches: `_setAttrSites`, `_deleteAttrSites`,
  `_binarySites`, `_implicitConvertSites`, `_systemSiteCache`, each a
  `Dictionary<...>` created lazily with `Interlocked.CompareExchange` and then
  guarded by `lock (_setAttrSites)` and friends. Those caches are shared by
  every thread using the same engine.
- **What is per-thread:** `[ThreadStatic]` fields in `PythonOps`:
  `CurrentExceptionState` (what `sys.exc_info()` sees), the function/frame
  stack `_funcStack` (`PushFrame`), `InfiniteRepr`; `[ThreadStatic]
  _sentinelLocks` in `_thread.cs`; and a `Microsoft.Scripting.Utils.ThreadLocal`
  for traceback listeners on the context. The frame stack being thread-static
  is the direct analogue of CPython's `PyThreadState`.
- **What is locked and how:**
  - `dict`: `CommonDictionaryStorage` is documented "thread safe for multiple
    readers or writers. Mutations to the dictionary involves a simple locking
    strategy of locking on the DictionaryStorage object... Reads against the
    dictionary happen lock free." Buckets are replaced atomically on resize.
  - `list`: `PythonList` has `volatile object?[] _data` and `lock (this)` on
    the mutating and compound operations; `__contains__` releases the monitor
    around `PythonOps.IsOrEqualsRetBool` (`MonitorUtils.Exit`/`Enter`)
    because that call can run Python code (an `__eq__`) - the same deadlock
    problem PEP 703 solves with critical sections.
  - `_thread.@lock`: `Interlocked.CompareExchange` for the fast path plus an
    `AutoResetEvent` when blocking.
  - `PythonContext` shared caches: per-dictionary `lock`, no lock for the
    public call sites after they are published.
- **What is documented as not thread-safe:** the repository's own docs do not
  state a thread-safety contract: `docs/differences-from-c-python.md` has no
  mention of threads, GIL or locks (measured), and
  `ironpython.net/documentation/dotnet/` has no threading section (measured).
  The contract is in the source comments (`CommonDictionaryStorage`, the
  `ImportLock` remark) and in the test `tests/suite/test_threadsafety.py`,
  whose header says it is there "to verify the thread safety of the IronPython
  engine": reader threads race writer threads that create classes, add and
  delete attributes, build lists and derive new types, with the comment
  "verify mro / base classes update atomically" - the same test shape Jython's
  book shows for its own collections.
- **The cost:** per-object locks on containers (a `lock` on every `PyList`
  mutation, a monitor on every `CommonDictionaryStorage` write), a
  `DictionaryStorage` subclass indirection, `[ThreadStatic]` lookups on every
  exception and frame push, and a lock on every call-site dictionary lookup
  when a new attribute name is first seen.

#### 5.3 Comparison

| | Jython 2.7 | IronPython 3 | CPython free-threaded (PEP 703) | gpython A (runtime lock) | gpython B (per-object locks) | gpython C (context ownership) | gpython D (parallel pure work) |
|---|---|---|---|---|---|---|---|
| Unit of parallel Python execution | Java thread | .NET thread | OS thread | one thread at a time | OS thread | goroutine per context | goroutine per unit of work |
| Shared interpreter state | `PySystemState` (shared by default) | `PythonContext` (per engine) | interpreter state | whole runtime | whole runtime | none across contexts | none (no context) |
| Per-thread state | `ThreadState` + `ThreadLocal` | `[ThreadStatic]` frame/exception stacks | `PyThreadState` | none | thread state | the context itself | stack only |
| `dict` | `ConcurrentHashMap` | lock on writes, lock-free reads | per-object lock + optimistic reads | plain map, GIL-equivalent via the lock | per-object lock | plain map, one owner | n/a |
| `list` | `ArrayList` + `synchronized` methods | `volatile` array + `lock (this)` | per-object lock, atomic `append`/`getitem` | plain slice | per-object lock | plain slice, one owner | input immutable |
| Import lock | global to the runtime | per context (`ImportLock`, thread-owned) | per module, with a per-module lock | global | global | per context | n/a |
| Lazy caches (call sites, types) | JVM class/JIT | `lock`ed dictionaries on the context | optimistic + lock | global | global + lock | global, made immutable; prepared once | per result |
| Correctness proof available | JVM/concurrent collections + tests | engine tests + locks | TSan + PEP 779 criteria | the lock | the locks (TSan samples) | the race detector + one owner | the race detector |
| Python-level atomicity of `d[k] = v` | yes | yes (per-op) | yes | yes | yes | no - only via the owner | n/a |
| Cost on single-threaded code | CHM per dict | lock per write | 5-8% (PEP 703 measurement) | lock per call | lock per op (5-8% reference) | none | none |
| Maps to gpython's fatal map write | JDK protects the map | lock protects the map | lock protects the map | the lock hides it | the lock protects it | no sharing at all | no sharing |

#### 5.4 Which prior art gpython should follow

**Follow IronPython's *split*, not its locks.** IronPython is the closest
shape: one shared engine context, per-thread frame/exception stacks,
thread-safe dictionaries and lists, and a thread-owned import lock. gpython
already has the split (`python.Context` against per-call `Frame`/`Vm`), and
`internal/python/run.go` already takes the next step IronPython did not: it declares a
context **single-goroutine**. So gpython's prior art is IronPython minus the
per-container locks, which is option C.

**Jython's `ConcurrentHashMap` approach is the tempting one and the wrong
one here.** On the JVM a data race on a `HashMap` is undefined behaviour that
usually corrupts silently; a `ConcurrentHashMap` is the ready-made fix. In Go
a concurrent map access is a process-killing runtime error and the race
detector names the two stacks. That is a *stronger* safety net than the JVM's
memory model gives Jython, and it makes a silent-corruption defence
unnecessary: gpython can prove the ownership rule instead of paying for
concurrent containers. It also means the JVM's "corruption is possible, so
use a concurrent map" argument does not transfer; and the memory overhead of a
`ConcurrentHashMap` with concurrency level 2 on every `dict` in the
interpreter is a real cost the gpython data model (`StringDict` with an
insertion-order slice) would have to take on for no parallelism gain.

**What to copy from both:**

- IronPython: per-thread exception and frame state, a thread-owned import
  lock (gpython's `impImportLockDepth` should become per-context), releasing a
  lock before running user code (the `MonitorUtils.Exit` pattern) if option B
  is ever implemented, and a `test_threadsafety.py`-shaped contended test.
- Jython: the documented atomicity list and the rule that iteration is never
  atomic; an import lock per runtime is known to hurt (the book's warning
  about `from foo import bar` in a hot loop) - gpython should have one per
  context, not one per process.
- PEP 703: the critical-section idea (suspend outer locks across nested
  operations and blocking calls) is the solution to the lock-ordering problem
  if option B lands; the refcounting half is replaced by Go's GC and needs no
  gpython equivalent. PEP 779's phase structure is a useful framing for
  gpython too: today gpython is at "experimental" (probes race), the exit from
  phase 97 is its phase I.

### Part 6 - The safety contract and the tests

#### 6.1 The contract

1. **A `python.Context` has one owner goroutine.** `RunCode`, `ModuleInit`,
   `ResolveAndCompile`, `GetModule`, `Store()` are called from that goroutine
   only. `Close()` and `Done()` remain the only safe cross-goroutine calls
   (the existing `Context` doc comment).
2. **Objects that cross goroutines are immutable or copied.** Today that
   means `*python.Code` (read-only after `Compile`; `Weakreflist` must stay
   unassigned or become owner-only), `*python.ModuleImpl` *after* preparation
   (its `Code` is published once), readied `*python.Type` objects, `Tuple`,
   `Bytes`, `String` and the package-level Go tables.
3. **A mutable Python object (`dict`, `list`, `set`, module `Globals`, a
   class `Dict`) belongs to one context and must not be reached from another
   goroutine.** A program that wants to share one must lock it with a Python
   `threading.Lock` - and that only protects the accesses the program wrote;
   the interpreter's own concurrent use of the same object is the program's
   problem.
4. **The shared registries are the only global mutable state.** `gRuntime`
   keeps its mutex. `delayedReady` must either be made thread-safe or be
   emptied before any goroutine can create a type (see phase 97).
   `impImportLockDepth` becomes per context.
5. **The race detector is the enforcement.** `make test-race` (already in the
   `Makefile`, and named in phase 85) must pass with `-race`, and the
   concurrent probes of 6.2 must be tests, not one-off programs.

#### 6.2 Concurrency tests and probes

A `internal/python/concurrency_test.go` and a `internal/stdlib/concurrency_test.go` (new tests, in
their own commit per hard requirement 2) should carry the probes from Part
1.4 as table-driven tests, plus:

| Probe | Expected under the contract |
|---|---|
| N goroutines, N contexts, each compiling and running a loop, plus a dict/list build | clean under `-race` |
| concurrent `python.NewContext` × N (today races; phase 97 must make it clean) | clean |
| concurrent `python.Compile` of the same source from N goroutines | clean; the resulting `*Code` equal to the sequential one |
| one `*Code` run in N contexts concurrently | clean; same output per context |
| the `same-context` probe as a **documented negative test** with `//go:build race`? - no: it must not run in the normal suite | it documents the hazard; the positive test is that `Context` is single-owner. Keep the probe in `specs/` (or in a `-race`-guarded test with `t.Skip` naming the contract), not as a passing test that proves the wrong thing |
| N contexts created sequentially, N tasks in parallel - the `examples/multi-context` shape | clean |

Differential probes against `python3.15` are needed for the *observable*
behaviour of the threading module once phase 100 lands, and only there, because
option C makes process-level concurrency a Go concern and not a Python
observable. The differential set:

- `threading.Thread` attributes: `name`, `daemon`, `ident`, `is_alive()`,
  `join()` result, `Thread(target, args, kwargs, name=..., daemon=...)`.
- `threading.get_ident()` and `_thread.get_ident()`: non-zero integers,
  distinct for live threads, stable for the life of the thread.
- `threading.Lock`/`RLock`: `acquire(blocking=False)`, `timeout`,
  `locked()`, `release()` on an unlocked lock raises `RuntimeError`, re-entry
  on `RLock`.
- `threading.Condition`, `Event`, `Semaphore`, `BoundedSemaphore`, `Barrier`.
- `threading.local` per-thread attribute isolation.
- `threading.active_count()`, `enumerate()`, `current_thread()`.
- `sys.setswitchinterval` (accepted; no effect - recorded deviation).
- `_thread.start_new_thread`, `_thread.allocate_lock`, `_thread.LockType`.

These are oracle-checked against `python3.15` exactly as the rest of the
suite is: the probes print and assert, the runs must agree, and where gpython
cannot agree the difference is recorded as a deviation rather than papered
over.

#### 6.3 What must be documented as a deviation

| Deviation | Why | Consequence for Python code |
|---|---|---|
| Thread identity is a goroutine, not an OS thread | Go schedules goroutines over threads; `runtime` gives no stable OS-thread id | `get_ident()` returns the integer the `threading` module assigns and stores per logical thread; `os.gettid()`-style use, `pthread`-keyed code and `threading.get_native_id()` have no native equivalent |
| No GIL, so no switch interval | there is no interpreter-wide lock to release | `sys.setswitchinterval()` is accepted and stored with no effect; a tight loop can starve other threads (Go's preemption is the only fairness) |
| Container operations are not atomic across threads | no per-object locks (option C/B not implemented) | `d[k] = v`, `lst.append(x)` from two threads on the same object is a Go data race, fatal on a map write; CPython-under-GIL programs that rely on the accidental atomicity must add a lock. Iteration was never atomic and still is not |
| A `Context` is single-owner | `internal/python/run.go` contract, kept | two Python threads cannot share one interpreter's modules unless option B is added; `threading` threads in gpython are independent contexts or share nothing |
| The import lock is per context after phase 97 | Jython's is per runtime and the book documents the cost | two contexts may import different modules concurrently; a single context's concurrent imports do not exist because a context is single-owner |
| `_imp.lock_held()` / `acquire_lock()` | today a process-global depth counter | after phase 97, per context; the CPython test that checks `_imp.lock_held()` after an import still matches |
| The free-threaded PEP 703 behaviour (atomic containers, `Py_mod_gil`, per-thread refcounts) | no refcounts, no C extensions | free-threading test cases that assert atomicity of shared containers are recorded as not applicable, with the reason |

#### 6.4 `threading` module identity to goroutines

| Python object | Go object | Notes |
|---|---|---|
| `threading.Thread` | a struct holding a `sync.WaitGroup`/done channel and a goroutine handle | `start()` starts one goroutine running the target in a context (option C) or in a shared context when option B lands (phase 103, only if open question 4 says yes); `join()` waits on the done channel; `daemon` cannot force-kill a goroutine, so `daemon=True` threads end when the process ends (deviation: CPython kills daemon threads at shutdown) |
| `thread.ident` | an integer assigned by the module (`atomic.AddInt64` at `start()`) | returned by `_thread.get_ident()` for the current goroutine through the module's own goroutine-local lookup (a `sync.Map` keyed by a goroutine identifier, or a context value on the thread's context) |
| `threading.Lock` | `sync.Mutex` plus an owner/acquired flag for `locked()` and `release()`'s `RuntimeError` | no reentrancy (matches CPython's `Lock`) |
| `threading.RLock` | a `sync.Mutex` + owner id + count | ownership by thread id; `release()` by a non-owner raises `RuntimeError` |
| `threading.Condition` | `sync.Cond` over a `sync.Mutex` | `wait(timeout)` maps to a timer + broadcast |
| `threading.Event` | `sync.Cond` + bool | |
| `queue.Queue` | mutex + `sync.Cond` (or a buffered channel with a second lock for `qsize`) | `task_done`/`join` need an unfinished counter |
| `threading.local` | a map keyed by the logical thread id, holding a `StringDict` per thread | `ThreadLocal<Object[]>` in Jython, `[ThreadStatic]` in IronPython - both per OS thread; gpython's key must be the logical thread id |
| `contextvars` | per logical thread's context | free-threaded CPython 3.15 sets `sys.flags.thread_inherit_context` true by default; the recorded deviation is that a gpython thread starts with an empty context unless phase 100 says otherwise |

### Part 7 - Exposing Go concurrency to Python: the `_gochan` and `_gosync` modules

A concurrency module that is not in CPython is a *language extension*, and
gpython already has an approved way to add a Go-implemented module. This part
names it, then designs the module family on top of it.

#### 7.1 One module or a family, and the names

**Decision: a small family of two flat builtin modules under a `_go` prefix -
`_gochan` for channels and goroutine spawning, `_gosync` for the
synchronisation primitives.** The reasons, against the repository's own
conventions:

- **The stdlib layout is one directory per module.** `internal/stdlib/` has one package
  per module (`internal/stdlib/math/`, `internal/stdlib/time/`, `internal/stdlib/binascii/`, ...) and the
  package's `init()` registers a module whose name equals the directory
  (`specs/02-language-upgrade/07-repository-guide.md`, layout table). A family
  is therefore two directories, `internal/stdlib/_gochan/` and `internal/stdlib/_gosync/`.
- **Builtins are flat names.** `python.RegisterModule` keys a module by
  `ModuleImpl.Info.Name` in one map (`gRuntime.ModuleImpls`), and
  `sys.builtin_module_names` is the sorted list of those flat names
  (`internal/stdlib/frozenimportlib/frozenimportlib.go:BuiltinModuleNames`). CPython has no builtin
  submodules; a dotted name such as `_go.chan` would need a parent package
  with `__path__` and a different registration path, and would be a
  deviation that buys nothing. Two flat names fit the builtin route exactly.
- **The leading underscore is the repo's and CPython's mark of a private,
  implementation-level extension** (`_thread`, `_io`, `_sre`, and the already
  present `_imp`; `specs/03-c-modules/01-c-module-inventory.md`). It also
  keeps clear of the 206 CPython 3.15 importable names: neither `_gochan` nor
  `_gosync` collides with one.
- **The shared `_go` prefix is the namespace.** `sys.builtin_module_names` is
  sorted, so the family appears adjacent (`_frozen_importlib`, `_gochan`,
  `_gosync`, `_imp`, ...), and one search for `_go` finds the whole extension.
  A single module holding channels, locks, atomics and an executor would be
  one `internal/stdlib/_gochan/` package with a misleading name (the locks are not
  channels) and one giant module docstring; the high-level Python face of
  locks is `threading` (phase 67/100), so the Go primitive module wants to be
  separate from the channel module and small enough to test on its own.
- **Why not put the primitives in `_thread`?** `_thread` is a CPython module
  with a fixed 3.15 surface (`start_new_thread`, `allocate_lock`, `LockType`,
  `get_ident`, ...) that the standard library and CPython's own tests import;
  adding `sync.Once` or an atomic counter to it would corrupt that surface.
  The extensions must be separate names.

Both modules are **deviations from CPython 3.15**: CPython has neither, so
`sys.builtin_module_names` differs and `_imp.is_builtin` returns 1 for both.

#### 7.2 The approved standard way to add a Go-implemented module

Measured in this repository, the way is: **a package under `internal/stdlib/<name>/`
whose `init()` calls `python.RegisterModule(&python.ModuleImpl{...})`**, blank-imported
by `internal/stdlib/stdlib.go`. The citations:

- `specs/01-module-system/02-module-object-model.md`, "Go design notes": the
  mapping table (`PyModuleDef` -> a Go `ModuleImpl`, `PyModuleDef.m_methods` ->
  `[]*python.Method` built with `MustNewMethod`, `Py_mod_exec` -> the context-bound
  module initialisation) and the statement that a module's state is its single
  `__dict__`, i.e. `python.Module.Globals`.
- `specs/01-module-system/01-import-pipeline.md`: `sys.meta_path` starts with
  `BuiltinImporter`, "Modules built into the interpreter (via
  `PyImport_Inittab`)"; `_imp.is_builtin` tests whether a name is a builtin.
- `specs/02-language-upgrade/07-repository-guide.md`: `internal/stdlib/` holds the
  Python modules, the dependency graph is `stdlib -> compile, py` (a new
  module imports `python` and nothing else), the licence header and the
  `I__dunder__` naming convention, and the stdlib test pattern
  (`internal/stdlib/<mod>/<mod>_test.go` + `tests/*.py` via `gpytest.RunTests`, or
  `testdata/test.py` + a golden file).
- `specs/03-c-modules/01-c-module-inventory.md`: the extension-module naming
  convention (`_thread`, `_io`, `_imp` - a leading underscore for a
  C-implemented module) and the "Process and concurrency" table.
- `specs/05-peps/03-imports-and-modules.md` (PEP 451): the module's `__spec__`
  is a `ModuleSpec`; for a builtin, `internal/python/module.go:newModuleSpecForImpl` gives
  origin `"built-in"` and loader `BuiltinImporter`.

The working example is `internal/stdlib/binascii/binascii.go`: `func init()` calls
`python.RegisterModule(&python.ModuleImpl{Info: python.ModuleInfo{Name, Doc}, Methods:
[]*python.Method{python.MustNewMethod(...)}, Globals: python.NewStringDictFromItems(...)})`.
`python.RegisterModule` puts it in `gRuntime.ModuleImpls` under the mutex
(`internal/python/module.go:267-271`); `python.Inittab()` and `python.BuiltinModuleNames()` derive
the tuple exposed as `sys.builtin_module_names` (`internal/stdlib/frozenimportlib/frozenimportlib.go:948-961`,
`internal/stdlib/sys/sys.go:936`); every context's `ModuleStore.NewModule` makes its own
`python.Module` with a shallow copy of `Globals` and its own bound copies of
`Methods` (`internal/python/module.go:579-594`); the module body runs per context from
`Code`/`CodeSrc`. A Go type in the module is a `python.NewType`/`NewTypeX` value
registered at init, and its Python protocol methods are Go methods named
`M__<dunder>` implementing the `I__<dunder>` interfaces, or `Type.Dict.Set`
entries (`internal/python/iterator.go:33-47` shows `M__iter__`/`M__next__`; `internal/pyio/file.go:201-207`
shows `M__enter__`/`M__exit__`; `internal/python/dict.go:34` shows the `Dict.Set` form).

Checklist to add either module the approved way:

1. `internal/stdlib/<name>/<name>.go` with the licence header, a package comment, and
   `func init()` calling `python.RegisterModule`. Two packages: `internal/stdlib/_gochan/`
   and `internal/stdlib/_gosync/`.
2. One blank import per package in `internal/stdlib/stdlib.go`
   (`_ "github.com/go-python/gpython/internal/stdlib/_gochan"`,
   `_ "github.com/go-python/gpython/internal/stdlib/_gosync"`). The `importlib`
   blank-import comment in that file records why: a package nothing imports
   never runs its `init()`.
3. `python.RegisterModule` runs at package init, so it must not create a type at
   run time; every type (`Channel`, `Future`, `Lock`, ...) is a package-level
   `python.NewTypeX` value, and its methods are registered in `init`. The new
   types inherit the `delayedReady` hazard of Part 1.2 (`internal/stdlib/binascii` and
   `internal/stdlib/array` do the same thing today), which is why phase 103 depends on
   phase 97.
4. Errors are Python exceptions through `python.ExceptionNewf` with the message as
   an argument (Go 1.27 vet, `07-repository-guide.md`), never a Go panic
   escaping into the VM. The two places Go panics on purpose - send on a
   closed channel, double close, negative `make` size, negative `WaitGroup`
   counter - are caught and mapped (7.7).
5. Documentation is part of the registration (hard requirement 1): the module
   docstring is `ModuleInfo.Doc` (it becomes the module's `__doc__` through
   `loaderGetDoc`/`initModuleAttrs`, `internal/python/module.go:603-609`), the type
   docstrings are the `doc` argument of `python.NewTypeX`, and each method's
   docstring is the fourth argument of `python.MustNewMethod`. No method is
   registered with an empty doc.
6. Tests: `internal/stdlib/<name>/<name>_test.go` and `internal/stdlib/<name>/tests/<name>.py`
   run with `gpytest.RunTests` (asserts plus a `doc = "finished"` marker).
   `testdata/test_golden.txt` is **not** suitable: its oracle is CPython, and
   CPython cannot produce output for a module it does not have (see 7.9).

What the registration route requires, per module:

| | `_gochan` | `_gosync` |
|---|---|---|
| directory | `internal/stdlib/_gochan/` | `internal/stdlib/_gosync/` |
| `ModuleImpl.Info.Name` | `"_gochan"` | `"_gosync"` |
| `ModuleImpl.Info.Doc` | the module docstring: one paragraph on channels and spawning, and a sentence naming the CPython deviation | the module docstring: one paragraph on the Go synchronisation primitives, and the deviation |
| `ModuleImpl.Globals` | `Channel`, `Future`, `TaskGroup`, `Closed`, `Empty`, `Full` | `Lock`, `RWLock`, `Once`, `WaitGroup`, `Event`, `Condition`, `Semaphore`, `AtomicInt`, `AtomicValue` |
| `ModuleImpl.Methods` | `channel`, `select`, `select_nowait`, `spawn` | none (the surface is the types); `wait_all` if a free function is kept |
| inittab effect | `sys.builtin_module_names` gains `_gochan`; `_imp.is_builtin("_gochan") == 1` | gains `_gosync`; `_imp.is_builtin("_gosync") == 1` |
| import spec | origin `"built-in"`, loader `BuiltinImporter`, `__package__` `""`, `__file__` absent (`newModuleSpecForImpl`, `internal/python/module.go:421-437`) | identical |
| `ModuleImpl.Code` | nil: the module body is Go, not Python; nothing runs per context except the `Globals` copy | nil, same |
| imports | `python` only (the dependency graph allows no other internal import; `07-repository-guide.md`) | `python` only |
| new `go.mod` dependency | none (`sync`, `sync/atomic`, `time`, `runtime` are standard library) | none |

**Recorded deviation.** Because the modules are registered in the inittab,
`sys.builtin_module_names` gains `_gochan` and `_gosync` and
`_imp.is_builtin("_gochan")` / `_imp.is_builtin("_gosync")` return 1, where
CPython 3.15 has neither. Any differential probe that compares
`sys.builtin_module_names` filters the `_go` prefix and records the difference.
The alternative registration path, `python.RegisterSourceModule`, exists for Python
source carried as source (the 3.15 importlib package) and does not fit a Go
implementation; it would be wrong to use it just to hide a name.

#### 7.3 `_gochan`: the module surface

**`_gochan`**, a builtin Go module. `_thread` is the pattern to imitate
because it is the same kind of module (a Go-side concurrency primitive exposed
to Python). No pure-Python `gochan.py` facade is proposed: there is nothing to
wrap.

| Name | Kind | Meaning |
|---|---|---|
| `_gochan.channel(name, capacity=0)` | function | returns the named `Channel`, creating it with `capacity` on first call; the same name returns the same object; a different capacity raises `ValueError` |
| `_gochan.Channel` | type | the channel object; `Channel(capacity)` makes an unnamed one (usable within one context) |
| `_gochan.Closed` | exception (subclass of `ValueError`) | raised for send on a closed channel and for close-too-many-times |
| `_gochan.Future` | type | the result handle returned by `spawn` and `TaskGroup.submit` (7.5) |
| `_gochan.spawn(func, *args, **kwargs)` | function | runs a callable on a goroutine in a new context and returns a `Future` (7.5) |
| `_gochan.select(cases, timeout=None, default=None)` | function | the multi-channel `select` (7.4) |
| `_gochan.Empty` / `_gochan.Full` | exceptions | raised by `recv_nowait` on an empty channel and `send_nowait` on a full one (the `queue.Empty`/`queue.Full` names belong to the `queue` module of phase 67; `_gochan` defines its own so it does not depend on it) |

Existing builtin exceptions are used for the other cases and were measured
present in `internal/python/exception.go`: `EOFError` (line 67), `TimeoutError` (93),
`BlockingIOError` (79), `StopIteration` (42).

#### 7.4 `_gochan`: the `Channel` object and its protocols

```go
// Channel is the Go side of a Python channel. The Go channel and the closed
// flag are the only state; both are safe for concurrent use, which is what
// makes a Channel a Python object that may be shared between contexts.
type Channel struct {
    ch      chan Object
    closed  atomic.Bool
    name    string
}
```

| Python protocol | Go implementation | Behaviour |
|---|---|---|
| `send(value, timeout=None)` | `select` of `ch <- v`, `time.After`, and a closed check | returns `None`; blocks until a receiver (or buffer space); `TimeoutError` on timeout; `_gochan.Closed` if the channel is closed (Go's "send on closed channel" panic is caught and turned into the exception, never a crash) |
| `recv(timeout=None)` | `select` of `v, ok := <-ch` and `time.After` | returns the value; `EOFError` when the channel is closed and drained; `TimeoutError` on timeout |
| `send_nowait(value)`, `recv_nowait()` | the same `select` with `default:` | `_gochan.Full` / `_gochan.Empty` instead of blocking |
| `close()` | CAS `closed` then `close(ch)` once | `None`; a second close raises `_gochan.Closed` (Go panics on double close) |
| `closed` (property) | `atomic.Bool.Load` | `bool` |
| `len(ch)` | `len(ch)` | number of buffered items; Go guarantees this is safe concurrently |
| `capacity` (property) | `cap(ch)` | buffer size, 0 for unbuffered; a `channel(name, 0)` is unbuffered and `send` blocks until a receiver arrives |
| `__iter__()` / `__next__()` | `__iter__` returns self, `__next__` = `recv` and converts `EOFError` to `StopIteration` | `for x in ch:` drains until close |
| `__enter__()` / `__exit__(...)` | returns self; `__exit__` calls `close()` | `with _gochan.channel("jobs") as ch:` closes on exit |
| `__repr__()` | `<gochan Channel 'name' open/closed, len N/cap M>` | the house repr style |
| `_gochan.select(cases, timeout=None, default=None)` | a Go `select` built from `("recv", ch)` and `("send", ch, value)` cases, a `default:` clause when `default` is not `None`, and a timer when `timeout` is not `None` | returns `(index, value)`: `index` is the case list position, `value` the received item (`None` for a send case); if the `default` clause fires it returns exactly the `default` argument; if the timeout expires with no case ready it raises `TimeoutError`; a closed channel's recv case is always ready (Go semantics, and `recv` on it yields `EOFError` if it is drained) |
| `_gochan.select_nowait(cases)` | the same `select` with `default: return nil` | returns `(index, value)` or `None` when nothing is ready |

Two deliberate details. `default` is an explicit argument rather than a
`default` key in `cases` because "the value to return" and "a case to run"
must not be conflated. `select` takes the case list, not `*args`, so the
result's `index` refers to a stable position.

`Channel(capacity)` with a negative capacity maps Go's `make` panic to
`ValueError("capacity must be >= 0")`. Every method takes `kwargs
StringDict` where CPython accepts keywords (`timeout=`), matching the
`MustNewMethod` forms the stdlib modules use.

#### 7.5 `_gochan.spawn` and the `Future`

The goroutine-spawning function. **The option C constraint decides its
signature**: a Python callable closes over the `Globals` of the context that
created it, and a `python.Context` has one owner goroutine (Part 6), so
`spawn(func, ...)` cannot run `func` on a second goroutine in the same context.

| Name | Behaviour |
|---|---|
| `_gochan.spawn(func, *args, **kwargs)` | starts a goroutine in a **new `python.Context`** and returns a `Future`. `func` must be a module-level `python.Function` whose globals are a module the new context can import (it is found by `func.Module`/`__module__` and `__qualname__`), or a builtin/Go function; a closure or a function defined in `__main__` raises `TypeError("cannot spawn a closure or __main__ function: the new context cannot import it")`. Arguments and the result must be immutable or copied (Part 6). `kwargs` is passed through. |
| `Future` | the result handle: a `sync/atomic` done flag plus a `chan` of size 1 holding the result or the exception |
| `future.result(timeout=None)` | blocks the calling goroutine until the spawn completes, then returns the value or **re-raises the exception** in the caller (the `concurrent.futures` convention); `TimeoutError` on timeout |
| `future.done()` | `bool` |
| `future.exception(timeout=None)` | the exception object, or `None` if the call returned |
| `future.cancel()` | always `False`: a goroutine cannot be cancelled once started, and the deviation is recorded (CPython's `ThreadPoolExecutor` can only cancel a not-yet-started task) |
| `__repr__` | `<gochan Future done|pending>` |

`Future` is shareable across contexts (its state is atomic and its channel is a
Go channel). The spawned function sees a **fresh module state**: it re-imports
its module in its own context, so mutations the caller made to that module's
globals are not visible. That is the recorded deviation from
`concurrent.futures.ThreadPoolExecutor`, where the worker thread shares the
interpreter's modules. A program that wants the caller and the callee to share
state uses `_gochan.channel` (7.8) rather than module globals.

`_gochan.TaskGroup` is the structured alternative to `spawn`: a context
manager that submits several module-level callables, waits for all of them on
exit, and raises their exceptions together in an `ExceptionGroup` (the
exception types exist in gpython, `internal/python/exception.go`, `BaseExceptionGroup` and
`ExceptionGroup`).

| `_gochan.TaskGroup()` | Go `WaitGroup` + a result slice | `submit(func, *args, **kwargs) -> Future`, `__enter__`/`__exit__` | the `with` waits for every submitted future, then raises one `ExceptionGroup` if any failed; a `submit` after exit raises `RuntimeError("TaskGroup is closed")`; a task that raises is recorded in the group and does not stop the others | never blocks the caller inside `submit`; `__exit__` parks until every task finishes |
|---|---|---|---|---|

`TaskGroup` lives in `_gochan` rather than `_gosync` so that it can return a
`Future` without `internal/stdlib/_gosync` importing `internal/stdlib/_gochan`: the repository's
dependency graph allows a stdlib package `python` and nothing else
(`07-repository-guide.md`). `_gosync.WaitGroup` stays the raw Go counter.

#### 7.6 `_gosync`: the other Go concurrency mechanisms

**`_gosync`** exposes the Go synchronisation primitives that have no channel
shape. Every object is a thin wrapper over one standard-library Go value, and
every object is shareable across contexts because the Go value is.

| Python name | Go value | Python surface | `with` protocol | Misuse exceptions | Blocking |
|---|---|---|---|---|---|
| `Lock()` | `sync.Mutex` | `acquire(blocking=True, timeout=None) -> bool`, `release()`, `locked() -> bool`, `__repr__` | `__enter__` = `acquire()`, `__exit__` = `release()` | `release()` when not held: `RuntimeError("release unlocked lock")` (the `threading.Lock` wording, to be confirmed against `python3.15` in the probe); a second `acquire()` on the same goroutine with `blocking=True` **deadlocks that context** (a Go `Mutex` is not reentrant) - documented, not catchable; negative timeout `ValueError` | `acquire` parks the goroutine; `acquire(blocking=False)` acts like `TryLock` and returns `False` |
| `RWLock()` | `sync.RWMutex` | `read_lock() -> ReadLock`, `write_lock() -> WriteLock`; each has `acquire`/`release`/`__enter__`/`__exit__`; `RLock`-style methods on the parent (`acquire_read`, `acquire_write`) as sugar | the returned sub-lock | releasing a write lock held by another goroutine: `RuntimeError`; recursive read lock on the same goroutine is **forbidden** by Go (`RWMutex` docs) and deadlocks under a pending writer - documented | the same as `Lock`; readers proceed in parallel |
| `Once()` | `sync.Once` | `do(func) -> result`, `done() -> bool` | none | `do` with a different callable after the first succeeds: the first result is kept and the argument is ignored (documented); no exception | the first caller runs `func`; concurrent callers park until it returns; if `func` raises, the exception is stored and re-raised to every caller and `done()` stays `False` (Go's `Once` marks done even on panic: the wrapper records the panic as an exception and marks done, so the callable never runs twice) |
| `WaitGroup()` | `sync.WaitGroup` | `add(n=1)`, `done()`, `wait(timeout=None)`, `count() -> int` | `__enter__` returns self; `__exit__` = `wait()` | `done()` when the counter is zero: `ValueError("negative WaitGroup counter")` (Go panics); negative `add`: `ValueError`; `wait` timeout: `TimeoutError`; reusing a `WaitGroup` while another `wait` is in progress is Go misuse and documented as illegal | `wait` parks the goroutine until the count reaches 0 |
| `Event()` | a `chan struct{}` plus a `sync.Mutex` | `set()`, `clear()`, `is_set() -> bool`, `wait(timeout=None) -> bool` | none | none; `set()` twice is a no-op | `wait` parks until set or timeout; returns `True` if set |
| `Condition(lock)` | `sync.Cond` over `lock` (a `_gosync.Lock`) | `wait(timeout=None)`, `notify()`, `notify_all()` | `__enter__`/`__exit__` on the condition acquire/release the underlying lock (CPython's `threading.Condition` shape) | `wait` without holding the lock, `notify` without holding it: `RuntimeError("cannot wait on un-acquired lock")`; a `Condition` with anything but a `_gosync.Lock`: `TypeError` | `wait` releases the lock and parks until notified or timeout; Go's `Cond.Wait` has no timeout, so a timer calls `notify_all`/broadcast |
| `Semaphore(value=1)` | a buffered `chan struct{}` of size `value` (the Go idiom; no new dependency) | `acquire(blocking=True, timeout=None) -> bool`, `release()`, `value` (property, current count), `__enter__`/`__exit__` | `__enter__` = `acquire()`, `__exit__` = `release()` | `release()` above the initial value: `ValueError("semaphore released too many times")`; `value < 0`: `ValueError` | `acquire` parks until a slot is free or the timeout |
| `AtomicInt(value=0)` | `sync/atomic.Int64` | `load()`, `store(v)`, `add(delta=1) -> new value`, `sub(delta=1) -> new value`, `swap(v) -> old`, `compare_and_swap(old, new) -> bool` | none | non-int argument: `TypeError` | never blocks |
| `AtomicValue(value=None)` | `sync/atomic.Pointer[Object]` | `load()`, `store(v)`, `swap(v) -> old`, `compare_and_swap(old, new) -> bool` | none | none | never blocks |

Two naming decisions:

- **`RWLock`, not `RLock`, for the readers-writer lock.** In Python `RLock`
  means *re-entrant* (`threading.RLock`), not *read*; naming a
  readers-writer lock `RLock` would collide with that meaning. The re-entrant
  lock stays `threading.RLock` (phase 100), implemented on `_gosync.Lock` with
  an owner id and a count. `_gosync.RWLock` is the Go `RWMutex`, whose
  read-lock is shared and write-lock is exclusive.
- **One class per Go value, no polymorphism.** `AtomicInt` and `AtomicValue`
  are separate because Go's `atomic.Int64` and `atomic.Pointer[T]` are
  separate types; a single `Atomic` with type dispatch would add a branch to
  every operation for nothing.

`threading.Lock`, `threading.RLock`, `threading.Semaphore`,
`threading.Event`, `threading.Condition` (phase 100) and `queue.Queue`
(phase 67) are the Python-facing names; they can be implemented on these Go
primitives, and their behaviour is what the `python3.15` differential probes
check. `_gosync` is the primitive layer, `threading` is the compatible layer.

#### 7.7 Blocking, close, exceptions and behaviour across contexts

The rules that hold for every object in both modules:

- **The VM goroutine may block, and only its own context stops.** Under the
  Part 6 contract a `python.Context` is owned by one goroutine, so a blocking
  operation (`recv`, `send` on an unbuffered or full channel, `Lock.acquire`,
  `Condition.wait`, `Event.wait`, `WaitGroup.wait`, `Future.result`,
  `Semaphore.acquire`) parks that goroutine and **no other Python code in that
  context runs** until it unblocks or times out. That is CPython's behaviour
  for a thread blocked in `queue.Queue.get()`, and it differs only in that
  there is no GIL to release, so other contexts keep running on other cores.
  No lock of the module is held while parked, except the mutex a program
  itself asked to wait on: a blocked context cannot block another context.
- **A timeout must not leak a timer.** `time.NewTimer(d)` and `timer.Stop()`
  on every path; the timeout is a `float` seconds argument as in
  `threading.Lock.acquire(timeout=...)`, with `None` meaning wait forever, and
  a negative timeout raises `ValueError`.
- **Go panics never escape.** Go panics on purpose in four places: send on a
  closed channel, `close` twice, a negative `make` size, a negative
  `WaitGroup` counter. Each wrapper checks first (atomic `closed` flag,
  `value >= 0`, `count > 0`) and raises the Python exception of the table
  above; a `recover` in the send path catches the remaining race between a
  send and a close (`_gochan.Closed`). The documented rule stays Go's rule: a
  program must not close a channel another thread may still send on.
- **A closed channel is not `None`.** `None` is a legal Python value, so the
  end-of-stream signal is `EOFError` from `recv` (and `StopIteration` from
  `__next__`), never a sentinel value. The deviation from `queue.Queue.get()`
  is the exception class (`EOFError` vs `queue.Empty`); a close is an
  end-of-stream, not a timeout.
- **Cross-context behaviour.** Every object of the two modules is a Go value
  behind an atomic or a mutex or a channel, so it may be held by two contexts:
  `Channel`, `Future`, `Lock`, `RWLock`, `Once`, `WaitGroup`, `TaskGroup`,
  `Event`, `Condition`, `Semaphore`, `AtomicInt`, `AtomicValue`. Its Python
  *payload* does not travel with it: a value stored in an `AtomicValue`, sent
  through a `Channel` or returned by a `Future` is an ordinary `python.Object`
  and obeys Part 6 (immutable, or ownership transferred). The embedder hands a
  shared object to two contexts through the module's own registry
  (`_gochan.channel(name)` / `_gosync.named(name)`), or by placing the same
  Go pointer in both contexts' globals - the module never reaches into another
  context by itself.
- **A name registry for each module.** `_gochan.channel(name, capacity=0)`
  returns the same `Channel` for the same name; `_gosync` has the equivalent
  `lock(name)` / `event(name)` / `semaphore(name, value)` / `counter(name)`
  factories if named primitives are wanted. Each registry is a
  `map[string]*T` guarded by a `sync.RWMutex` - the new process-global state
  both modules add, to be entered in the Part 1.2 inventory when phase 103
  lands. A named object is never collected; unnamed ones are collected with
  the context that made them.

#### 7.8 Thread affinity and sharing rules

- A `Channel`, a `Future` and every `_gosync` object are the **deliberate
  exceptions** to the ownership rule of Part 6: two contexts may hold the same
  object because every field it mutates is a Go atomic, a Go mutex, or a Go
  channel operation. No method writes an unprotected Python field.
- Everything else obeys Part 6: immutable values (`Tuple`, `Bytes`, `String`,
  `Int`, `Float`, `Bool`, `None`) or a transfer of ownership. Passing a `list`
  or `dict` through a channel is an ownership transfer by convention: the
  sender must not touch it afterwards, because those are a Go slice and a Go
  map and a cross-context touch is a fatal map write the race detector
  reports.
- A `Channel` must not be closed while another goroutine may still send on it;
  a program that needs that serialises the close with a `_gosync.Lock` (phase
  100's `threading.Lock`) or with `_gochan.select`.
- The goroutine a `spawn` starts runs its own context; it inherits none of the
  caller's globals (7.5). A `Future` is the channel it returns; a `TaskGroup`
  is the structured join over several of them.

#### 7.9 Tests and the differential oracle

- Go tests in `internal/stdlib/_gochan/` and `internal/stdlib/_gosync/`: for `_gochan`,
  capacity validation, send/recv, close, double close, `recv` after close,
  timeout, `nowait` variants, `select` with two channels, `select` with a
  `default`, `select` timeout, iteration, context manager, `repr`, and the
  `TaskGroup` `ExceptionGroup` path; for
  `_gosync`, each primitive's misuse exceptions, its `with` protocol, its
  timeout path.
- A `-race` test with two contexts exchanging values on
  `_gochan.channel("pair")` (the phase 98 helper for a two-context program),
  and a second with two contexts sharing a `_gosync.Lock`, a `_gosync.Event`
  and a `_gosync.AtomicInt`; these are the tests that prove the sharing rules
  of 7.7 and 7.8.
- Python tests `internal/stdlib/_gochan/tests/gochan.py` and
  `internal/stdlib/_gosync/tests/gosync.py` run by `gpytest.RunTests` (asserts plus
  `doc = "finished"`), because a golden file whose oracle is CPython cannot
  exist for a module CPython does not have.
- **The differential pair.** CPython has no `_gochan`/`_gosync`, so the oracle
  is a *program*, not an interpreter run:
  `internal/stdlib/_gochan/testdata/queue_version.py` is the same program written with
  `queue.Queue`/`threading.Thread` and is run under `python3.15`;
  `internal/stdlib/_gochan/tests/gochan.py` is the `_gochan` version run under gpython;
  their outputs must be the same modulo the ordering of concurrent prints
  (printed under a lock, or sorted by the test). The same shape covers
  `_gosync.Event`/`_gosync.Semaphore` against `threading.Event`/
  `threading.Semaphore`. This is the same idea as the `threading` differential
  probes of 6.2, and it records the one thing that cannot be differential:
  `sys.builtin_module_names` and `_imp.is_builtin("_gochan")` /
  `_imp.is_builtin("_gosync")`.

#### 7.10 Phase

**Phase 103 - the `_gochan` and `_gosync` modules** (row added to Part 8). It
depends on phases 97 and 98 (the registry fix and the ownership contract) and
is independent of phase 100 (`threading`); `_gochan.select` and
`_gochan.TaskGroup` are the last sub-tasks of the phase and may slip to a
follow-on if the phase must land on time.

### Part 8 - Proposed implementation phases

These phases are recorded in `IMPLEMENTATION_PLAN.md` Part J (phases 97 to 103).
Each phase has an exit and a benchmark, consistent with the plan's style.

| Phase | Goal | Touch | Exit | Benchmark that proves it |
|---:|---|---|---|---|
| 97 | Make the shared registry immutable and the import lock per context | `internal/python/module.go` (prepare-once for `ModuleImpl.Code` under a mutex or `sync.Once` with atomic publish), `internal/python/type.go` (thread-safe `delayedReady`/eager ready for stdlib types), `internal/stdlib/imp/imp.go` (per-context depth), `internal/stdlib/stdlib.go` (compile under the once) | `go test -tags=ci -race ./...` clean; the `two-contexts` probe clean; the 3 pre-existing failures unchanged; `make test-race` added to `make check` | wall time of N concurrent `NewContext` calls: N=8 must finish in less than 8× the sequential time (it currently races); record the numbers |
| 98 | The context-ownership contract and its tests (option C) | new `*_test.go` concurrent probes (Part 6.2), `internal/python/run.go` doc comments, `examples/multi-context` README note | the probe table of Part 6.2 is in the suite, `-race` clean, and the `same-context` hazard is documented not asserted | benchmark: one Python workload run in 1, 2, 4, 8 contexts; speedup must grow with core count (record the curve) |
| 99 | Blocking I/O without a lock: file I/O and `os`/`time` audit | `internal/pyio/file.go`, `internal/stdlib/os`, `internal/stdlib/time` (`time.sleep` -> `time.Sleep`), list of operations that block | every blocking stdlib call is documented as yielding; an N-goroutine file-read probe does not serialise | wall time of reading N files sequentially vs N goroutines (must approach min(N, cores) speedup, and must beat the sequential time) |
| 100 | `_thread` and `threading` on goroutines (the phase 67 sub-phase) | `internal/stdlib/thread` (new), `internal/stdlib/threading.py` / CPython's stdlib module, `python` identity hooks | the Part 6.2 differential probes match `python3.15` (or are recorded deviations); CPython's `test_threading` cases that fit option C pass | benchmark: `threading.Thread` with blocking I/O vs sequential; and `Lock` contention micro-benchmark recorded for the record, not a win |
| 101 | Parallel compilation and parallel import | `internal/importbootstrap/import.go` (prepare-once applied to the import path), a compile worker for independent modules, `stdlib` startup | `make difftest` unchanged; the parallel-compile probe stays `-race` clean; `-race` clean on the whole suite | benchmark: compile the corpus of phase 48/92 on 1..N goroutines and report the ratio; import a set of independent modules on 1..N contexts and report the ratio |
| 102 | Parallel test execution in `gpytest` | `internal/gpytest/`, `gpytest.RunTestTasks` batching | `gpytest` runs cases in parallel contexts under `-race` with identical outcomes | wall time of the gpytest suite with 1..N workers, recorded |
| 103 | `_gochan` and `_gosync`: the Go concurrency modules of Part 7 | new `internal/stdlib/_gochan/` and `internal/stdlib/_gosync/`, two blank imports in `internal/stdlib/stdlib.go`, tests and the `queue.Queue`/`threading` differential pairs | the Part 7 surface (channels, `select` with default, `spawn`/`Future`, `Lock`/`RWLock`, `Once`, `WaitGroup`/`TaskGroup`, `Event`, `Condition`, `Semaphore`, atomics) works under `-race`; the two-context channel and primitive tests are clean; the differential pairs agree; the `sys.builtin_module_names` deviation recorded | benchmark: producer/consumer over `_gochan.channel` with 1, 2, 4 contexts against a sequential loop over a list (and against the same program with `queue.Queue` under gpython once phase 100 exists) |

Option B (per-object locks for a shared container) is **not** proposed for
this block: only if an open question 4 answer says a workload needs shared
mutable objects.

### Part 9 - Verification

```bash
cd /home/bennie/Desktop/ansible/gpython
# 1. the race gate (today: 0 races, 3 known failures)
go test -tags=ci -race ./internal/python/ ./internal/vm/ ./internal/compile/
# 2. the race gate over the rest (today: 0 races, parser fails 2 tests)
go test -tags=ci -race ./internal/gpytest/ ./internal/stdlib/... ./internal/parser/ ./internal/symtable/ ./ast/ ./internal/importlib/
# 3. the shared-state inventory counts
grep -rn "sync\." --include=*.go internal/python/ internal/vm/ internal/stdlib/ | grep -v _test | wc -l     # 4
grep -rn "go func" --include=*.go internal/python/ internal/vm/ internal/compile/ internal/stdlib/ | grep -v _test | wc -l  # 0
grep -n "type StringDict struct" -A 3 internal/python/dict.go
grep -n "type Set struct" -A 3 internal/python/set.go
grep -n "Items \[\]Object" internal/python/list.go
# 4. the contract is documented
grep -n "If you access a Context from multiple" -A 2 internal/python/run.go
# 5. the concurrent-context probe is in the suite (after phase 97)
go test -tags=ci -race -run 'TestConcurrent' ./internal/python/ ./internal/stdlib/
```

**2. Confirm the shared-registry race is gone (after phase 97).** The
scratch probe of Part 1.4 (`go run -race . -mode two-contexts`) must print
`two-contexts finished` with no `WARNING: DATA RACE`.

**3. Confirm the compile path is still context-free.**

```bash
grep -n "func Compile" internal/python/run.go
# no Context parameter; the parallel-compile probe stays clean
```

**4. Confirm the prior-art claims against the fetched sources.**

```bash
curl -s https://raw.githubusercontent.com/jython/jython/master/src/org/python/core/PyDictionary.java \
  | grep -n "ConcurrentHashMap\|synchronized(internalMap)"
curl -s https://raw.githubusercontent.com/IronLanguages/ironpython3/main/src/core/IronPython/Runtime/CommonDictionaryStorage.cs \
  | grep -n "thread safe\|lock (this)"
```

**5. Confirm the `_gochan` and `_gosync` modules are registered the approved
way (after phase 103).** Each has a `RegisterModule` call in `init()` and a
blank import in `internal/stdlib/stdlib.go`; the module docstring is non-empty; the
names appear in `sys.builtin_module_names` and `_imp.is_builtin` says 1 for
both; the two-context `-race` tests are clean.

```bash
grep -n "RegisterModule" internal/stdlib/_gochan/*.go internal/stdlib/_gosync/*.go
grep -n "_gochan\|_gosync" internal/stdlib/stdlib.go
./bin/gpython -c 'import sys, _imp; print(sorted(n for n in sys.builtin_module_names if n.startswith("_go"))); print(_imp.is_builtin("_gochan"), _imp.is_builtin("_gosync"))'
go test -tags=ci -race ./internal/stdlib/_gochan/ ./internal/stdlib/_gosync/
```

**6. Confirm the module is a deviation and is recorded as one.**

```bash
./bin/gpython -c 'import _gochan; print(_gochan.__spec__.origin, _gochan.__doc__ is not None)'
python3.15 -c 'import _gochan'   # ModuleNotFoundError: CPython has no such module
```

## Settled questions (2026-12-30, user answers)

| # | Question | Decision |
|---:|---|---|
| 1 | `threading` before or after the ownership hardening (phases 97-98) | **after** - hardening first; a `threading` module on a context model that still races on `NewContext` would ship a public API whose first use hits a process-fatal race |
| 2 | Option A (process-wide runtime lock) as a fallback for a shared context | **no** - it is a GIL with the same throughput ceiling and hides missed locks from the race detector |
| 3 | `_imp.lock_held()` / `acquire_lock()`: process-wide or per context | **per context** (default) - a field on the context or kept in the store; measure the differential probe against python3.15 in phase 97 |
| 4 | Does any workload need option B (per-object locks) for shared containers | **no for this block** (default) - revisit only with a benchmark that shows a program not expressible as contexts; if ever added, follow PEP 703's critical-section rule |
| 5 | What `_thread.get_ident()` returns | **an integer assigned at thread start** (default), kept in the logical-thread table; never a pointer or address; recorded deviation from CPython's `pthread_self()`-derived id |
| 6 | `sys.setswitchinterval()` / `getswitchinterval()`: no-op or raise | **exist, validate, store per context and act as a no-op** (default) - CPython's `test.support.setswitchinterval` wraps it with no fallback and the suite calls it widely, and the recreated `test_sys.test_switchinterval` cases require `TypeError` for bad arguments and `ValueError` for `<= 0`; `getswitchinterval()` returns the stored value (0.005 initially); documented as a deviation because Go's runtime does the scheduling |
| 7 | Race detector as a hard gate in `make check` | **yes, for phase 85** (default) - criterion is "no `DATA RACE` report", not "exit 0", with the three pre-existing failures (`TestImportPipelineErrorTexts`, `TestVm`, `TestCompile`) and the two parser failures recorded as known-failing, not races, until diagnosed with the person per hard requirement 3 |
| 8 | `PrepareModuleImpl`: compile once per `ModuleImpl` or per context | **once per `ModuleImpl` behind a `sync.Once`, publishing `Code` atomically** (default) - the `*Code` is already documented as shareable and phase 101 needs it; this is the fix for the measured `NewContext` race |
| 9 | One concurrency module or the `_gochan`/`_gosync` family | **the two-module family** (default) - each registered as a builtin through `python.RegisterModule`; a single module would be named for one half and carry one docstring for both surfaces |
| 10 | Where the goroutine spawner lives, and whether it may run a closure | **`_gochan.spawn`, restricted to a module-level function of an importable module** (default) - a closure over the caller's `Globals` in a second goroutine would break the single-owner contract of Part 6; the Python-level spawn is `threading.Thread` (phase 100), a new context under option C |
| 11 | `_gosync.Lock` and `threading.Lock`: both or one | **both, with `threading.Lock` implemented on `_gosync.Lock`** (default) - `_gosync` is the primitive layer and `threading` the CPython-compatible layer; the differential probes check `threading`, not `_gosync` |

All eleven questions are settled (2026-12-30). The phase block 97-103 is in
`IMPLEMENTATION_PLAN.md` Part J, with the decisions above folded into the
phases (per-context import lock in 97, the `sync.Once` prepare in 97, the
race gate in 85, the `_gochan`/`_gosync` family in 103, `threading` after the
hardening in 100, `setswitchinterval` as a validated no-op with `_thread`).
