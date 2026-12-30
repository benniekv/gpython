# var-access-benchmark

`var_access_benchmark.py` is CPython v3.15.2's
`Tools/scripts/var_access_benchmark.py`, carried byte-identical (sha256
`ff0fd735a9a548cebce4380d9e1e7660f5f86a3d2ca3c240e4314a1231a27ea9`,
11,912 bytes).

It is a carried Python benchmark, not Go code: it measures local, nonlocal,
global, builtin, attribute and container access speeds with `timeit`, so
running it under CPython 3.15.2 and under gpython on the same host gives a
direct per-operation comparison.

## Run

```sh
make build
bin/gpython cmd/var-access-benchmark/var_access_benchmark.py
python3.15 cmd/var-access-benchmark/var_access_benchmark.py
```

It takes no arguments and prints section headings and one `ns` line per
benchmark function. Timings are host-dependent; there is no golden output.

## Prerequisites

`collections.deque`, `collections.namedtuple` and `timeit.Timer`, plus
classes, `__slots__`, closures and `nonlocal`. Any construct gpython does not
support is a recorded blocker for its owning phase, not a reason to change
the carried script.
