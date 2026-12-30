# 04 - Runtime, builtins and stdlib PEPs

## Overview

The 49 PEPs in group **R** change the object model, the builtin types and the
standard library. Most are stdlib additions that land in the stdlib phases 51
to 78 of `IMPLEMENTATION_PLAN.md`; the rest change the runtime (GC, annotations
at runtime, `dict` operators, exception notes, warnings). The table gives one
requirement line per PEP, the phase that lands it and the test style. Where a
PEP has no phase named for it, the entry says so, as in
`02-language-and-compiler.md`.

The stdlib port order and per-module inventories are in
`03-c-modules/01-c-module-inventory.md` and phases 51 to 78 of the plan.

## Sources

- `specs/02-language-upgrade/01-language-gap.md` (the per-version stdlib and
  runtime tables)
- `specs/03-c-modules/01-c-module-inventory.md`
- `specs/04-cpython-testing/05-test-suite-inventory.md`
- `specs/05-peps/06-register.md`
- `https://peps.python.org/` - metadata checked against the index 2026-12-30.

## Spec

### The requirement table

| PEP | Requirement for gpython | Phase | Test |
|---:|---|---|---|
| 378 | The `,` thousands separator and `_` grouping in the format mini-language. | not named; `str.format` work | difftest case |
| 428 | `pathlib`: `Path`, the `os.PathLike` protocol, the 3.15 PEP 428 path semantics. | 63 | difftest case + recreated `test_pathlib` |
| 435 | `enum`: `Enum`, `IntEnum`, `Flag`, `auto`, the functional API. | 56 | difftest case |
| 441 | `zipapp`: `create_archive`, `get_interpreter`. | 77 | difftest case |
| 442 | Safe object finalization: an object with `__del__` in a reference cycle is collected, not abandoned. gpython's collection is Go's GC; the Python-visible deviation (`__del__` timing) is recorded. | deviation (phase 2/3 record the GC model) | deviation test |
| 461 | `%` formatting on `bytes` and `bytearray` (`%b`, `%s`, `%d`, `%x`...). | 6 is the natural home | difftest case |
| 471 | `os.scandir()` returning `DirEntry` with `is_dir`, `is_file`, `stat`, `path`. | 63 | recreated `test_os` case |
| 484 | `typing`: the `TypeVar`/`Generic` runtime, `get_type_hints`, `__annotations__` typing forms. | 57 | recreated `test_typing` |
| 495 | `datetime`/`time` local time disambiguation (`fold` attribute, PEP 495 rules). | 62 | recreated `test_datetime` |
| 506 | `secrets` module on top of `os.urandom`. | 60 | difftest case |
| 519 | `os.PathLike` and `__fspath__` accepted by path-taking functions. | 63 | difftest case |
| 524 | `os.urandom()` blocks until the kernel CSPRNG is seeded on Linux; gpython uses Go's `crypto/rand`, recorded as a deviation. | deviation (phase 63) | deviation test |
| 540 | UTF-8 mode: `-X utf8`, `sys.flags.utf8_mode`, the locale-independent defaults. | 33 (with 686) | difftest case |
| 553 | Builtin `breakpoint()` and `sys.breakpointhook`. | 4 (done) | unit test in `internal/pytypes/` |
| 557 | `dataclasses`: `@dataclass`, fields, defaults, frozen, ordering, `asdict`, `replace`, slots. | 57 | recreated `test_dataclasses` |
| 560 | The `typing` generic machinery: `Generic[...]`, `__class_getitem__`, `TypeVar`. | 57 | recreated `test_typing` |
| 564 | The nanosecond time functions (`time.time_ns`, `time_ns`, `perf_counter_ns`). | 62 | difftest case |
| 567 | `contextvars`: `ContextVar`, `Context`, `copy_context`, `Token`. | 67 | recreated `test_contextvars` |
| 574 | `pickle` protocol 5 and out-of-band buffers (`PickleBuffer`, `buffer_callback`). | 66 | recreated `test_pickle` |
| 578 | Runtime audit hooks: `sys.addaudithook`, `sys.audit`, the import audit event. | 13 for the import event; `sys.audit` surface not named | `internal/pytypes/` unit test |
| 584 | `dict` union operators `|` and `|=` (3.9). | not named; phase 8 is the natural home | difftest case |
| 585 | Builtin generic aliases: `list[int]`, `dict[str, int]`, the `types.GenericAlias` type. | 27 | difftest case |
| 594 | The 19 "dead batteries" removed in 3.11 must not be ported (and must not resolve as modules). | the removal list applies to phases 51 to 78 | absence test |
| 597 | `EncodingWarning` and the `-X warn_default_encoding` flag. | 33 | difftest case |
| 604 | The union type operator `X | Y` and `types.UnionType`. | 27 | difftest case |
| 612 | `typing.ParamSpec`, `Concatenate`, `P.args`, `P.kwargs`. | 57 | recreated `test_typing` |
| 613 | `typing.TypeAlias` and the explicit alias annotation. | 57 | recreated `test_typing` |
| 615 | `zoneinfo`: `ZoneInfo`, the TZ database lookup, `ZoneInfoNotFoundError`. | 62 | recreated `test_zoneinfo` |
| 616 | `str.removeprefix` and `str.removesuffix`. | 5 (in the missing-method list) | difftest case |
| 618 | `zip(..., strict=True)` and its `ValueError` text. | not named | difftest case |
| 632 | `distutils` is deprecated in 3.10 and removed in 3.12: it must not be provided by the 3.15 target. | 77 (records the decision not to port) | absence test |
| 646 | `typing.TypeVarTuple` and `Unpack`. | 57 | recreated `test_typing` |
| 647 | `typing.TypeGuard`. | 57 | recreated `test_typing` |
| 655 | `typing.TypedDict` required/optional item markers. | 57 | recreated `test_typing` |
| 673 | `typing.Self`. | 57 | recreated `test_typing` |
| 675 | `typing.LiteralString`. | 57 | recreated `test_typing` |
| 680 | `tomllib`: `loads`, `load`, the TOML 1.0 surface. | 59 | recreated `test_tomllib` |
| 681 | `dataclasses` transforms (`__dataclass_transform__`). | 57 | recreated `test_typing` |
| 688 | The buffer protocol from Python (`memoryview`). gpython has no `memoryview`; recorded as a deviation in phase 16 (`_imp.find_frozen` returns `bytes`). | deviation | deviation test |
| 692 | `typing.Unpack[TypedDict]` for `**kwargs`. | 57 | recreated `test_typing` |
| 698 | `typing.override` and `@override`. | 57 | recreated `test_typing` |
| 702 | `warnings.deprecated` decorator and the `deprecated` class decorator. | 56 | difftest case |
| 705 | `typing.ReadOnly` and the read-only item protocol. | 57 | recreated `test_typing` |
| 728 | `TypedDict` with typed extra items (`closed`/`extra_items`). | 57 | recreated `test_typing` |
| 734 | `concurrent.interpreters` and the `_interpreters`/`_interpchannels`/`_interpqueues` modules; gpython's multi-context model maps the interpreter pieces. | 73 | difftest case |
| 742 | `typing.TypeIs`. | 57 | recreated `test_typing` |
| 747 | `typing.TypeForm` and the type-form annotation rules. | 57, 75 (`annotationlib`) | recreated `test_typing` |
| 784 | `compression.zstd` and the `_zstd` accelerator. | 68 | difftest case |
| 799 | The `profiling` package (3.15). | 76 | difftest case |

### Group notes

- **Removal PEPs are requirements too.** PEP 594 and PEP 632 say what must be
  gone in 3.15: gpython must not provide `distutils` or the dead batteries, and
  a test asserts the import fails with `ModuleNotFoundError`.
- **Deviations recorded here**: PEP 442 (`__del__` timing under Go's GC), PEP
  524 (Go `crypto/rand`), PEP 688 (no `memoryview`). Each is recorded at the
  site and in the phase entry, as Rule 5 requires.
- **Open obligations** (no phase named in the plan): 378, 461, 584, 618, and
  the `sys.audit` half of 578. Each needs a plan row, likely beside a stdlib
  phase that already exists: 378 with the `str` format work (phase 5), 461 with
  bytes methods (phase 6), 584 with `dict` (phase 8), 618 with builtins
  (phase 4), 578 with the audit surface (phase 74).
- The typing PEPs (484, 560, 612, 613, 646, 647, 655, 673, 675, 681, 692, 698,
  702, 705, 728, 742, 747) all land with the `typing` module in phase 57,
  except 702 (`warnings`, phase 56) and 747's `annotationlib` half (phase 75).

### Verification

- `go test -tags=ci ./internal/stdlib/... ./internal/pytypes/ ./internal/python/ ./internal/importbootstrap/`: the stdlib golden-file style 3 tests
  and the `python` unit tests.
- `make difftest`: the differential stdlib cases; `make test` runs the
  recreated cases of `04-cpython-testing/` via `gpytest`.
- An absence test for every removal PEP (594, 632), run in the stdlib tests.
- A deviation test for 442, 524 and 688, each asserting the gpython behaviour
  with a comment naming CPython's.
