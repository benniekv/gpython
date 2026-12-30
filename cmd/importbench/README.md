# importbench

`importbench.py` is CPython v3.15.2's `Tools/importbench/importbench.py`,
carried byte-identical (sha256
`0f8472aa2692380c82ab4202995f7956445fb656f08999b9c87df50f78abd531`,
9,129 bytes) along with its original `README` (sha256
`06b810ec97d10f68f5cedc6b9a970dee9a3bdef4e14d48018acc1e3dec93bcf8`,
322 bytes).

It is a carried Python benchmark, not Go code: the point is to measure
gpython's own import implementation running CPython's benchmark script.

## Run

```sh
make build
bin/gpython cmd/importbench/importbench.py -w /tmp/importbench.json
bin/gpython cmd/importbench/importbench.py -r /tmp/importbench.json
```

Flags are CPython's: `-b/--builtin` (use builtin `__import__`), `-r/--read
FILE` (previous JSON results), `-w/--write FILE` (write JSON results), and
`--benchmark NAME` (run one benchmark; unknown names exit 1).

## Prerequisites and blockers

The script imports `test.test_importlib.util`, `decimal`, `importlib`,
`importlib.machinery`, `json`, `os`, `py_compile`, `sys`, `tabnanny`,
`timeit` and `types`. It creates and removes temporary modules and `.pyc`
files, so it needs writable temp storage. Any benchmark whose prerequisite
module is missing under gpython is recorded as a blocker with the phase that
owns it, not removed from the script.
