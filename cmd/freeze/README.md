# cmd/freeze

`freeze` is gpython's native equivalent of CPython's `Tools/freeze`: it turns a
Python application and its static import closure into a single Go executable
that needs no Python installation and no on-disk `Lib/` tree at runtime.

```
usage: freeze [flags] script.py [module...]
```

Positional arguments after `script.py` are extra modules to include, like `-m`.

| Flag | Meaning |
|---|---|
| `-o file` | output executable (default: the script base name without `.py`) |
| `-m module` | extra module to include (repeatable); needed for dynamic imports |
| `-x module` | module or package prefix to exclude (repeatable) |
| `-minimal` | embed only the module closure instead of the root `gpython.LibFS` |
| `-keep` | keep the temporary staging directory for inspection |
| `-gpython-root dir` | gpython repository root when it cannot be found from the cwd |

## How it works

1. The entry script is parsed with `internal/parser` (the goyacc parser). Every
   static `import` and `from ... import` is followed recursively through the
   application directory (packages and submodules) and the carried `Lib/` tree
   (phase 93 discovery: `GPYTHON_LIB`, checkout discovery, or the embedded
   `LibFS` of the running freeze tool). Go-provided modules are left to the
   engine. `Lib/test` is never collected. Unknown application imports are
   rejected; imports guarded by `try:`/`except ImportError:` and unresolved
   imports inside carried `Lib` modules are recorded in the walk result.
   Dynamic `__import__`/`import_module` calls with string literals produce a
   warning and must be added with `-m`.
2. A temporary Go module is staged with `go.mod`, `embed.go`, `main.go`, the
   application files under `app/`, and the carried `Lib` closure under `lib/`.
   The staging module path is `github.com/go-python/gpython/frozen/app`, a
   child of the gpython module path so Go's path-based internal-package rule
   allows importing `github.com/go-python/gpython/internal/stdlib`; `go.mod`
   requires gpython `v0.0.0` with a `replace` to the local repository.
3. The generated `main.go` mounts `app/` at `/app` and the carried library at
   `/lib/python3.15`, sets `sys.path` to `["/app", "/lib/python3.15"]`, sets
   `sys.frozen = True`, and runs the entry script as `__main__` with the
   virtual path `/app/<entry>` as `__file__`.
4. `go build -o <output> .` runs once in the staging directory. With
   `-minimal`, `embed.go` also embeds `lib/` and `main.go` does not import the
   root `gpython` package (no 15.6 MB `LibFS`); otherwise the carried library
   comes from `gpython.LibFS`.

## Deviations from CPython freeze

- Static imports only; dynamic imports are listed by hand with `-m`.
- No C extensions: gpython's stdlib modules are Go packages linked into the
  binary.
- The Go toolchain is required on the build machine (it replaces CPython's C
  compiler and libpython link step).
- No JIT.
- The virtual paths (`/app/...`, `/lib/python3.15/...`) are embedded and
  read-only, not files on disk.
- `sys.path` is the two mounted roots; the frozen program does not search the
  host's `PYTHONPATH`, `Lib/`, or site-packages.

## Tests

`go test -tags=ci ./cmd/freeze/` runs the closure-walker tests, the
golden-string staging tests, and (unless `-short`) end-to-end tests that
freeze `testdata/sampleapp`, run `go build`, and execute the binary from an
empty scratch directory with `GPYTHON_LIB` and `PYTHONPATH` unset.
