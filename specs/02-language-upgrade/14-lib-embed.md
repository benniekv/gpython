# 14 - Embedding the CPython Lib Tree with go:embed

## Overview

**Research and proposal (2026-12-30).** gpython carries CPython **v3.15.2**'s
`Lib/` tree at the repository root (`specs/02-language-upgrade/12-cpython-lib.md`,
`Lib/MANIFEST.md`). This spec investigates how to include that tree in the
gpython executable with Go 1.27's `go:embed` directive and an `embed.FS`
variable, with measured probes for the embed rules, the binary-size and
build-time cost, the `Lib/test` question, the placement options, and the
runtime import-machinery integration.

**This task is research only.** No production code, no `Lib/` file, no
`IMPLEMENTATION_PLAN.md` and no `specs/README.md` is changed by this spec.
Everything marked **Proposal** is a design proposal for the implementation
phase, not an invented fact. Everything marked **Measured** comes from a
command run on 2026-12-30 against HEAD `87490a4` with Go 1.27.5 and is
reproducible from the commands recorded below.

**Phase 94 implementation (2026-12-30).** The recommended non-test pattern
list was implemented at HEAD `0013218`; the measured results, implementation
choices and deviations are recorded in "Phase 94 implementation results" at
the end of this file. Later the same day the user chose a single
`//go:embed all:Lib` directive in place of the pattern list: see "Change
2026-12-30 (second decision)" below. The design sections below stay as the
research record.

Short answer: `go:embed` can carry `Lib/` only from a Go package whose
directory contains `Lib/`. There is no Go package at the repository root today,
so a **root package `gpython` with a generated `//go:embed` pattern list**
(one pattern per top-level `Lib/` entry, excluding `test` and `MANIFEST.md`)
is the recommended placement. Measured at the real 52 MB tree:

- `//go:embed all:Lib` adds **52,316,758 bytes** to `bin/gpython`
  (9,513,745 -> 61,830,503 bytes).
- The 180-pattern directive omitting `Lib/test` and `Lib/MANIFEST.md` adds
  **15,600,070 bytes** (9,513,745 -> 25,113,815 bytes).
- Cold build wall time does not change measurably at either size
  (baseline 4.847 s, full 4.873 s, non-test 5.016 s with fresh `GOCACHE`).
- `all:` is **required**: without it 324 files, including `Lib/_pyio.py`,
  `Lib/__future__.py`, every `__init__.py`, and `Lib/test/.ruff.toml`, are
  dropped.
- `embed.FS` stores the bytes uncompressed (binary delta tracks the embedded
  byte count), is read-only, uses forward-slash paths, and supports
  `fs.Sub`/`fs.WalkDir`.

The runtime proposal mounts the embedded tree as the virtual `sys.path` entry
`/lib/python3.15`, reusing the existing virtual-path convention of
`internal/importlib`, with an FS-backed `FileFinder` and `SourceFileLoader`.
On-disk `Lib/` remains the development override; the embedded path is the
shipped default.

## Sources

All read or fetched on **2026-12-30 (UTC)**.

| Source | URL / command | Used for |
|---|---|---|
| Go 1.27.5 `embed` package documentation | `go version` -> `go1.27.5 linux/amd64`; `go doc embed` and `go doc embed.FS` from the installed toolchain | The rule table; exact wording and semantics of `//go:embed`, pattern syntax, `all:`, symlinks, `embed.FS` |
| Go package docs (web) | `https://pkg.go.dev/embed` | Cross-check of the installed `go doc embed` text (Go 1.27.5 docs page) |
| Go blog | `https://go.dev/blog/embedding` returned HTTP 404 on 2026-12-30; no blog post was used | Confirms there is no live "Embedding files in Go" post at that URL |
| CPython v3.15.2 freeze machinery | `https://raw.githubusercontent.com/python/cpython/v3.15.2/Tools/build/freeze_modules.py`, `https://raw.githubusercontent.com/python/cpython/v3.15.2/Tools/build/deepfreeze.py` | What CPython actually freezes versus keeps on disk; deepfreeze output is C bytecode, not `Lib/` |
| PyInstaller documentation | `https://pyinstaller.org/en/stable/operating-mode.html`, `https://pyinstaller.org/en/stable/advanced-topics.html` | How PyInstaller's PYZ (ZlibArchive) and CArchive compare with raw embedding |
| Carried tree contract | `specs/02-language-upgrade/12-cpython-lib.md`, `Lib/MANIFEST.md`, `internal/stdlib/lib_tree_test.go` | Tree counts, exclusions, `Lib/test` must be carried, test enforcement |
| Repository layout and house style | `HERMES.md`, `specs/00-hard-requirements.md`, `specs/02-language-upgrade/07-repository-guide.md`, `specs/02-language-upgrade/10-go-pegen-plan.md` Part 1 | Style, dependency graph, generator conventions, phase definition shape |
| Runtime code | `internal/importbootstrap/finder.go`, `internal/importbootstrap/loader.go`, `internal/importbootstrap/import.go`, `internal/python/module.go`, `internal/importbootstrap/spec.go`, `internal/stdlib/frozenimportlib/frozenimportlib.go`, `internal/python/run.go`, `internal/stdlib/stdlib.go`, `internal/importlib/importlib.go`, `internal/importlib/gen_importlib.go`, `internal/importlib/sources.go`, `internal/gpytest/runtests.go` | Current import behaviour and the integration points proposed below |

## Measured properties of `Lib/`

The measured tree at HEAD `87490a4` (commands and expected outputs in
Verification 2):

| Measure | Value |
|---|---:|
| Files excluding `MANIFEST.md` | 2,608 |
| Files including `MANIFEST.md` | 2,609 |
| Total file bytes excluding `MANIFEST.md` | 52,070,491 |
| Total file bytes including `MANIFEST.md` (7,560 bytes) | 52,078,051 |
| Subdirectories below `Lib/` | 236 |
| Top-level entries excluding `MANIFEST.md` | 181 (145 `.py` files, 36 directories) |
| Top-level entries excluding `test` and `MANIFEST.md` | 180 (145 files, 35 directories) |
| `Lib/test/` files | 1,819 (1,302 `.py`) |
| `Lib/test/` bytes | 36,554,552 |
| Non-test files excluding `MANIFEST.md` | 789 |
| Non-test bytes excluding `MANIFEST.md` | 15,515,939 |
| Files whose name begins with `_` | 272 (127 outside `Lib/test/`) |
| Files whose name begins with `.` | 1 (`Lib/test/.ruff.toml`) |
| Symlinks | 0 |
| Empty directories | 0 |
| File names with embed-prohibited punctuation (double quote, star, angle brackets, question mark, backtick, apostrophe, pipe, slash, backslash, colon) or spaces | 0 |

The 272 underscore files include `_pyio.py`, `_pydatetime.py`,
`_pymalloc`-style support files, and every package's `__init__.py`
(`Lib/asyncio/__init__.py`, `Lib/encodings/__init__.py`, ...). Underscore-named
directories (`Lib/_pyrepl`, `Lib/__phello__`, `Lib/compression/_common`,
`Lib/zipfile/_path`, ...) are also skipped by a non-`all:` directory pattern,
which is why the non-`all:` probe loses 324 files rather than only 273.

## Spec

### Part 1 - The Go 1.27 go:embed rules and what each means for `Lib/`

The rule column quotes the installed Go 1.27.5 `embed` documentation
(`go doc embed`, matching `pkg.go.dev/embed`). The last column cites the probe
in Part 2 that demonstrates the consequence.

| # | Rule (Go 1.27.5 `go doc embed`) | Consequence for `Lib/` | Evidence |
|---:|---|---|---|
| 1 | "Go source files that import `embed` can use the `//go:embed` directive to initialize a variable of type `string`, `[]byte`, or `FS`"; "The directive must immediately precede a line containing the declaration of a single variable. Only blank lines and `//` line comments are permitted between the directive and the declaration." | One embedding file, one package-scope variable per directive. A `var LibFS embed.FS` declaration is the shape for a tree. Cannot embed into a struct field, local variable or multiple variables. | Build probe source in Part 2 |
| 2 | "The `//go:embed` directive requires importing `embed`, even when using a `string` or `[]byte`. In source files that don't refer to `embed.FS`, use a blank import (`import _ "embed"`)." | The root embedding file imports `embed` normally because it declares an `embed.FS`. | Part 2 rule probe: omitting `embed` fails with `go:embed requires import "embed"` |
| 3 | "The patterns are interpreted relative to the package directory containing the source file. The path separator is a forward slash, even on Windows systems. Patterns may not contain `.` or `..` or empty path elements, nor may they begin or end with a slash. To match everything in the current directory, use `*` instead of `.`." | A package in `internal/...` cannot embed `../../Lib`: the package directory must **contain** `Lib/`. The only existing directory containing `Lib/` is the repository root; a package inside `Lib/` is the only other location, and that violates the `Lib/` carry rule (Part 3). Patterns and the virtual `__file__` paths use `/`, never `filepath`. | Part 2 rule probe: `//go:embed ../Lib/argparse.py` fails `invalid pattern syntax` |
| 4 | "Patterns must not match files outside the package's module, such as `.git/*`, symbolic links, `vendor/`, or any directories containing `go.mod`." | `Lib/` is inside the module and has no nested `go.mod`. `Tools/` and `Programs/` are repository-root symlinks but are not matched by a `Lib/`-rooted pattern. | Tree check: 0 symlinks in `Lib/`; `Tools`/`Programs` outside `Lib/` |
| 5 | "If a pattern names a directory, all files in the subtree rooted at that directory are embedded (recursively), except that files with names beginning with `.` or `_` are excluded. ... If a pattern begins with the prefix `all:`, then the rule for walking directories is changed to include those files beginning with `.` or `_`." | **`all:` is required.** `//go:embed Lib` omits `_pyio.py`, `__future__.py`, every `__init__.py`, `Lib/test/.ruff.toml`, and the contents of underscore-named directories. `//go:embed all:Lib` includes them. | Part 2 no-`all:` vs `all:` probes: 2,285/46,307,684 bytes vs 2,609/52,078,051 bytes; missing/present file table |
| 6 | "The `//go:embed` directive accepts multiple space-separated patterns for brevity, but it can also be repeated, to avoid very long lines when there are many patterns." | A 180-pattern list excluding `Lib/test` and `Lib/MANIFEST.md` can be written as 180 repeated `//go:embed all:Lib/<entry>` lines above one `var LibFS embed.FS` declaration. | Part 2 pattern-list probe builds and reports 789 files / 15,515,939 bytes |
| 7 | "After that, each pattern in a `//go:embed` line must match at least one file or non-empty directory. ... If any patterns are invalid or have invalid matches, the build will fail." and patterns use `path.Match` syntax; there is no negation or exclusion syntax. | There is **no** `!`/exclude operator: `!Lib/test` is not a negation but a pattern that matches nothing. A subdirectory cannot be excluded by a wildcard; avoiding `Lib/test` requires one pattern per non-test top-level entry (180 patterns) or moving the files. A pattern whose `Lib/` entry is deleted fails the build; a new `Lib/` entry added without a pattern is not caught by the build and needs a tree-sync test. Empty directories are ignored (and `Lib/` has 0). | Part 2 rule probe `!data/sub` fails `no matching files found`; pattern-list probe |
| 8 | Patterns may not match files whose names include the special punctuation characters: double quote, star, angle brackets, question mark, backtick, apostrophe, pipe, slash, backslash and colon. / spaces allowed only with a quoted pattern literal | `Lib/` has no such file names and no spaces, so every top-level pattern is a plain identifier-like entry. | Tree check: 0 matching names |
| 9 | "Patterns must not match ... symbolic links." A symlink matched directly is an error; symlinks inside a matched directory are skipped ("cannot embed irregular file" for the direct case; silently omitted inside a directory). | Today `Lib/` has 0 symlinks, so the current tree embeds exactly. A future symlink under `Lib/` would silently vanish from the binary unless a test checks the tree, or fail the build if listed as a top-level pattern. | Part 2 symlink probes: directory has 2 of 4 entries; direct symlink pattern fails `cannot embed irregular file` |
| 10 | `embed.FS` is read-only; it "implements `fs.FS`"; safe to use from multiple goroutines and safe to assign. `fs.Sub`, `fs.WalkDir`, `fs.ReadFile`, `fs.ReadDir` all work on it. | The runtime loader can read source from `embed.FS`/`fs.Sub` with the standard `io/fs` API. It has no write method, so no `.pyc` can be written into the embed and no mutable state lives there. Multiple gpython contexts can share one FS safely. | Part 2 `sub_readdir`/`sub_read_pyio` probe; `go doc embed.FS` |
| 11 | No compression is applied by the compiler; the embedded bytes are linked into the binary. | Binary size grows by approximately the embedded file bytes (plus small metadata/code): full +52,316,758 for 52,078,051 payload bytes; non-test +15,600,070 for 15,515,939 payload bytes. Compressing requires a different mechanism (Part 2, Part 3). | Part 2 binary-size measurements and gzip/zip measurements |

### Part 2 - Measured probes (Go 1.27.5, 2026-12-30)

All probe code was written only under the session scratch directory
(`/home/bennie/.hermes/cache/scratch/libembed-probe`); nothing in the
repository was modified by a probe. `Lib` copies were made with `cp -a` from
the repository's `Lib/` (including `MANIFEST.md`).

#### 2.1 Probe tree and common command

The probe module has no dependencies, so it builds offline:

```go
package main

import (
	"embed"
	"fmt"
	"io/fs"
)

//go:embed all:Lib
var libFS embed.FS

func main() {
	paths := []string{
		"Lib/_pyio.py",
		"Lib/argparse.py",
		"Lib/__future__.py",
		"Lib/test/test_math.py",
		"Lib/test/.ruff.toml",
		"Lib/test/__init__.py",
		"Lib/MANIFEST.md",
	}
	for _, p := range paths {
		data, err := libFS.ReadFile(p)
		fmt.Printf("%-28s present=%v bytes=%d\n", p, err == nil, len(data))
	}
	files, bytes := 0, 0
	err := fs.WalkDir(libFS, "Lib", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			files++
			info, err := d.Info()
			if err != nil {
				return err
			}
			bytes += int(info.Size())
		}
		return nil
	})
	fmt.Printf("walk_err=%v files=%d bytes=%d\n", err, files, bytes)
	sub, err := fs.Sub(libFS, "Lib")
	if err != nil {
		fmt.Println("sub err:", err)
		return
	}
	ent, err := fs.ReadDir(sub, ".")
	fmt.Printf("sub_readdir_err=%v top_entries=%d\n", err, len(ent))
	data, err := fs.ReadFile(sub, "_pyio.py")
	fmt.Printf("sub_read_pyio=%v bytes=%d\n", err == nil, len(data))
}
```

The `all:` module is built and run with:

```sh
mkdir -p "$S/all" && cp -a Lib "$S/all/Lib"
cd "$S/all"
GOCACHE="$S/gcache-all" GOPROXY=off bash -c \
  'TIMEFORMAT="COLD real=%3R user=%3U sys=%3S"; time go build -o "$S/bin-all" .'
stat -c '%s' "$S/bin-all"
"$S/bin-all"
```

Observed output:

```
Lib/_pyio.py                 present=true bytes=96790
Lib/argparse.py              present=true bytes=114307
Lib/__future__.py            present=true bytes=5218
Lib/test/test_math.py        present=true bytes=123799
Lib/test/.ruff.toml          present=true bytes=1281
Lib/test/__init__.py         present=true bytes=47
Lib/MANIFEST.md              present=true bytes=7560
walk_err=<nil> files=2609 bytes=52078051
sub_readdir_err=<nil> top_entries=182
sub_read_pyio=true bytes=96790
```

The `noall` module is the same program with the single directive
`//go:embed Lib` (no `all:`). Observed output:

```
Lib/_pyio.py                 present=false
Lib/argparse.py              present=true
Lib/__future__.py            present=false
Lib/test/test_math.py        present=true
Lib/test/.ruff.toml          present=false
Lib/test/__init__.py         present=false
Lib/MANIFEST.md              present=true
walk_err=<nil> files=2285 bytes=46307684
```

#### 2.2 Build-time and binary-size measurements

`base` is a `main.go` that prints a line and has no embed directive. Every
build used a fresh empty `GOCACHE` directory (`GOPROXY=off`). Wall time is
bash's `time` `real`; user/sys are omitted for brevity (they were in the same
probe output). Warm is the immediate identical rebuild with the same cache.

| Probe (scratch module) | Directive | Embedded files / bytes | Binary bytes | Delta vs base | Cold wall (s) | Warm wall (s) |
|---|---|---:|---:|---:|---:|---:|
| `base` | none | 0 / 0 | 2,350,689 | - | 2.186 | 0.036 |
| `noall` | `//go:embed Lib` | 2,285 / 46,307,684 | 49,079,766 | +46,729,077 | 2.331 | 0.090 |
| `all` | `//go:embed all:Lib` | 2,609 / 52,078,051 | 54,899,284 | +52,548,595 | 2.192 | 0.096 |
| `glob` | `//go:embed all:Lib/*.py` | 145 / 4,716,741 | 7,311,118 | +4,960,429 | 2.256 | - |
| `notest` | 180 `//go:embed all:Lib/<entry>` lines | 789 / 15,515,939 | 18,161,118 | +15,810,429 | 2.095 | - |

The `glob` probe shows what a single top-level glob covers: `Lib/_pyio.py` and
`Lib/argparse.py` are present, `Lib/encodings/__init__.py` and
`Lib/test/test_math.py` are absent; it covers only top-level `.py` files and
loses every package directory.

The `notest` probe's directive has one line for each of the 180 top-level
entries of `Lib/` except `test` and `MANIFEST.md`:

```
//go:embed all:Lib/__future__.py
//go:embed all:Lib/_aix_support.py
...
//go:embed all:Lib/zoneinfo
var libFS embed.FS
```

Observed:

```
Lib/_pyio.py                   present=true
Lib/argparse.py                present=true
Lib/encodings/__init__.py      present=true
Lib/test/test_math.py          present=false
Lib/MANIFEST.md                present=false
files=789 bytes=15515939
```

**Reading the size numbers.** The `all` binary delta (+52,548,595) is the
52,078,051 payload bytes plus 470,544 bytes of Go embed metadata, symbol/code
layout and probe program growth. The `notest` probe delta (+15,810,429) is the
15,515,939 payload plus 294,490 bytes. In the real gpython build the deltas
are +52,316,758 and +15,600,070 (Part 2.3). In every case the delta is at least
the payload size and there is no compression. The cold wall time is dominated
by compiling/linking the Go program, not by the payload: adding 52 MB to the
build cost 0.026 s in the real repository build.

#### 2.3 Real repository layout in a scratch copy

A scratch copy of the repository (`.git` and `bin` removed) was built as
`go build -o "$S/bin-gpython-<variant>" ./cmd/gpython` with a fresh `GOCACHE`
per variant. The root `embed.go` added in the scratch copy declares
`package gpython` at `github.com/go-python/gpython`:

```go
// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package gpython exposes the carried CPython Lib tree to the gpython
// binary (probe copy).
package gpython

import "embed"

//go:embed all:Lib
var LibFS embed.FS
```

A second file in the scratch copy's `cmd/gpython` referenced
`gpython.LibFS.ReadFile("Lib/_pyio.py")` in `init()` so the linker retained
the embedded FS.

| Repository build (scratch copy) | Root embed directive | Binary bytes | Delta vs baseline | Cold wall (s) |
|---|---|---:|---:|---:|
| baseline | no root package | 9,513,745 | - | 4.847 |
| full | `//go:embed all:Lib` | 61,830,503 | +52,316,758 | 4.873 |
| non-test | 180 `//go:embed all:Lib/<entry>` lines (excludes `test`, `MANIFEST.md`) | 25,113,815 | +15,600,070 | 5.016 |

The baseline binary starts (`bin-gpython-all` printed the normal banner), so
embedding does not break the repository build. The cold build time is
effectively unchanged: 4.847 s baseline, 4.873 s with 52 MB embedded, 5.016 s
with 15.6 MB embedded. The binary cost is the important cost.

#### 2.4 Rule-failure probes

Small standalone modules under the scratch directory produced these exact
compiler errors (all with `GOPROXY=off go build`):

| Probe | Directive / source | Result |
|---|---|---|
| missing import | directive present, no `import "embed"` | `main.go:5:3: go:embed requires import "embed" (or import _ "embed", if package is not used)` (exit 1) |
| parent path | `//go:embed ../Lib/argparse.py` | `main.go:8:12: pattern ../Lib/argparse.py: invalid pattern syntax` (exit 1) |
| negation attempt | `//go:embed all:data !data/sub` | `main.go:8:21: pattern !data/sub: no matching files found` (exit 1) |
| symlink inside a directory | `//go:embed all:data`, where `data/link.txt` -> `../outside.txt` and `data/linkdir` -> `real` | Builds; WalkDir prints only `data/a.txt` and `data/real/r.txt` (`files: 2`); the symlinks are silently skipped |
| symlink matched directly | `//go:embed data/link.txt` | `main.go:8:12: pattern data/link.txt: cannot embed irregular file data/link.txt` (exit 1) |

#### 2.5 Compression comparison

Measured with the repository `Lib/` copy (`repo-copy/Lib`), full means all 2,609
files including `MANIFEST.md` and `test`, non-test means the same tree without
`test` and `MANIFEST.md`:

```sh
cd "$S"
tar -C repo-copy/Lib -cf - . | gzip -9 > lib-full.tar.gz
tar -C repo-copy/Lib --exclude=test --exclude=MANIFEST.md -cf - . | gzip -9 > lib-notest.tar.gz
(cd repo-copy && zip -qr "$S/lib-full.zip" Lib)
(cd repo-copy && zip -qr "$S/lib-notest.zip" Lib -x 'Lib/test/*' 'Lib/MANIFEST.md')
stat -c '%n %s' lib-full.tar.gz lib-notest.tar.gz lib-full.zip lib-notest.zip
```

| Artifact | Bytes | Decompression / archive read (Go probe, warm cache) |
|---|---:|---|
| `lib-full.tar.gz` (gzip -9) | 12,796,979 | gzip stream 54,261,760 output bytes in 151 ms |
| `lib-notest.tar.gz` (gzip -9) | 5,192,335 | gzip stream 16,158,720 output bytes in 53 ms |
| `lib-full.zip` (zip default deflate) | 14,004,669 | 2,609 files, 52,078,051 output bytes in 222 ms |
| `lib-notest.zip` (zip default deflate) | 5,634,379 | 789 files, 15,515,939 output bytes in 72 ms |

A Go program using `compress/gzip` + `io.Copy(io.Discard, ...)` and a Go
program using `archive/zip` (`zip.OpenReader`, open and read every member)
produced the timing column. These are single-process measurements on one host
and are not a startup promise; they show the order of magnitude of a
decompress-everything startup. A zip can instead read one member on demand, so
its relevant per-import cost is one member's inflate, not the whole archive.

**What CPython does instead (measured from its source, not guessed).**
CPython ships `Lib/` as source files on disk under its installation prefix;
the standard `FileFinder` reads them and writes `.pyc` caches into
`__pycache__/`. It freezes only a small startup/bootstrap subset to C bytecode
arrays: `Tools/build/freeze_modules.py` (v3.15.2) lists
`importlib._bootstrap`, `importlib._bootstrap_external`, `zipimport` in the
import-system section, and startup modules such as `abc`, `codecs`, `io`,
`_collections_abc`, `_sitebuiltins`, `genericpath`, `ntpath`, `posixpath`,
`os`, `site`, `stat`, `linecache`, `importlib.util`, `importlib.machinery`
and `runpy`. `Tools/build/deepfreeze.py` turns marshalled code objects into C
source (`deepfreeze.c`) for those frozen modules. The rest of `Lib/` stays on
disk; CPython does not embed the full standard library into its executable.

**PyInstaller-style embedding** (PyInstaller 6.22.3 docs, fetched 2026-12-30):
a PYZ/ZlibArchive stores compressed `.pyc` files with a dictionary table of
contents, and the runtime imports by a dictionary lookup plus "a seek, a read
and a decompress"; a CArchive is appended to the executable, holds support
files with optional per-member compression ("very much like a `.zip` file"),
and the one-file bootloader uncompresses support files into a temporary
folder. gpython's proposed `go:embed` approach differs in all three ways:
source is embedded raw, not compiled to `.pyc` at build time; nothing is
extracted to disk; and gpython compiles the source with its own parser on
import.

### Part 3 - Placement options and recommendation

A package can embed only files in its own directory tree (Part 1 rule 3).
`Lib/` sits at the repository root, so the only directories that can hold an
embedding package today are the repository root and a new directory inside
`Lib/`.

| Option | Where the Go package lives | Embeds `Lib/`? | Advantages | Costs / violations | Verdict |
|---|---|---:|---|---|---|
| A. Root package + generated pattern list (or `all:Lib`) | `embed.go` in a new root package `package gpython` at `github.com/go-python/gpython` | Yes, with 180 top-level patterns or `all:Lib` | Compiler-native `go:embed`; no copy of the tree; no third-party dependency; FS is read-only and concurrent-safe; pattern list excludes `Lib/test` without touching `Lib/`; `fs.Sub` gives the loader a clean root. | Adds the first Go package at the repository root (12-cpython-lib.md currently notes there is none); root package is public API surface and needs docs/tests per hard rules; `go test ./...` gains a package; must ensure the root package is imported only by the binary/opt-in embedders, not by `python` (keeps `python` the base and keeps `go test` binaries small). | **Recommended** |
| B. Package inside `Lib/` (e.g. `Lib/libembed/`) | `Lib/libembed/embed.go` | Yes | No root package. | Violates the `Lib/` rule ("carries only Python stdlib modules that are not Go libraries", `Lib/MANIFEST.md` says only `MANIFEST.md` may be added, every other entry byte-identical to v3.15.2); `lib_tree_test` and provenance checks would need weakening; Python would see `Lib/libembed` as a namespace package on `sys.path`; a Go package inside the carried tree confuses Python file discovery. | Rejected |
| C. Move `Lib/` or `Lib/test/` under a Go package directory | e.g. `internal/lib/Lib` | Yes | Package lives under `internal/`; excludes `test` by relocation. | Changes the decided location `Lib/` and the path `../../Lib` used by `internal/stdlib/lib_tree_test.go`; moving `Lib/test` violates "Lib/test must be carried" (12-cpython-lib.md, MANIFEST); a copy duplicates 52 MB in the repository and needs a sync check; a symlink is not followed by `go:embed` (Part 1 rule 9, verified `cannot embed irregular file`). | Rejected |
| D. Generated Go data file (source strings), `internal/importlib` style | `internal/libdata/sources.go` generated by a Go generator | Yes, as Go literals | Package under `internal/`; no root package; can exclude `Lib/test` and compress; no `go:embed` rules or underscore pitfalls. | `internal/importlib/sources.go` is 34,916 bytes for 5 modules; scaling to 2,608 files/52 MB (or 789 files/15.5 MB) means a tracked generated Go source of the same order, ~50 MB of quoted string literals, a huge tracked diff, gofmt/compile cost, and review difficulty; the generation step must be committed and kept in step; loses direct file fidelity. | Fallback if the root package is unacceptable |
| E. Generated compressed blob (gzip/zlib) | Generated `.go` with a `[]byte` literal or a separate embedded/blob loader | Yes, during generation | Smallest repository data could be ~5.2 MB gzip non-test / 12.8 MB full; can index; no root package. | Startup or first-import must decompress/seek; generated tracked blob (~5-13 MB); needs an index format; same generator/sync burden as D; no `go:embed`; full gzip decompress measured 53 ms non-test / 151 ms full just to discard; zip read-all 72 ms non-test / 222 ms full. | Not chosen; later optimization option |
| F. `go:embed` a committed zip archive + `archive/zip` reader | Root or internal package embeds a zip file | The zip is embedded, not `Lib/` directly | Small binary: measured zip 5,634,379 bytes non-test, 14,004,669 full; `archive/zip` gives per-member random access and inflate without extracting to disk; `embed.FS` can hold the zip bytes or string. | Requires a generated, committed zip tracked beside `Lib/` (5.6-14 MB) and a test proving it matches the carried tree; duplicate artifact/regeneration drift; two formats to audit; still needs a package at a location that can embed the zip (root or generated inside internal). | Alternative if binary size becomes a hard target |

**Recommendation (Proposal).** Option A: add a root package `gpython` with a
generated `embed.go` declaring `var LibFS embed.FS` and a `//go:embed` block
of 180 `all:Lib/<entry>` patterns (every top-level entry except `test` and
`MANIFEST.md`). This is the only option that keeps `Lib/` untouched, uses the
Go toolchain's own embedding, and avoids a 50 MB generated Go source file or
a compressed artifact to maintain. The generator is Go code reading `Lib/`
top-level entries (no Python at build or test time); the generated file is
tracked like the repository's other generated Go files and gets the standard
two-line licence header. A test compares the directive set with the actual
`Lib/` top-level entries (excluding `test` and `MANIFEST.md`), so a new or
removed entry cannot silently drift; a stale pattern already fails the build
(Part 1 rule 7). If a single simple directive is preferred over 180 lines,
`//go:embed all:Lib` is valid and works, at the measured cost of +52.3 MB
instead of +15.6 MB and including `Lib/test` and `Lib/MANIFEST.md`.

### Part 4 - Runtime integration design

#### 4.1 What the code does today (Measured)

- `internal/importbootstrap/finder.go:387-461` (`PathFinder.findSpec`) first checks
  `lookupEmbeddedSourceImpl(fullname)`; if found it builds a source spec with
  `newSourceSpecForPath(fullname, impl.Info.FileDesc)`, whose origin is the
  registered virtual path (`/lib/python3.15/importlib/...`). Otherwise it
  walks `sys.path` entries, looks each up in `sys.path_importer_cache` and
  calls the entry finder's `find_spec`.
- `internal/importbootstrap/finder.go:255-289` (`fileFinderPathHook.M__call__`) accepts a path only
  when `os.Stat` says it is a directory; otherwise it raises
  `ImportError("only directories are supported")`. A virtual path that does
  not exist on disk therefore gets a cached `None` finder.
- `internal/importbootstrap/finder.go:113-173` (`FileFinder.fillCache`/`findSpecFor`) uses
  `os.ReadDir`/`os.Stat`/`isRegularFile`; `newFileModuleSpec` builds a
  `SourceFileLoader` (`.py`) or `SourcelessFileLoader` (`.pyc`) spec with
  `SetFileattr = true`, origin the path, and `submodule_search_locations` the
  package directory for `__init__.py`.
- `internal/importbootstrap/finder.go:653-666` (`initSysImportState`) installs
  `sys.path_hooks` as the single FileFinder path hook; `internal/python/meta_path_test.go:198`
  asserts `len(sys.path_hooks) == 1`, and `internal/pytypes/tests/meta_path.py:37` asserts
  at least one with the FileFinder hook last.
- `internal/importbootstrap/loader.go:66-123` (`SourceFileLoader`) has `Name`/`Path` and
  `get_filename`, `get_source` (`os.ReadFile(loader.Path)` at line 201),
  `is_package` and `GetDoc` (returns `None`). `get_data` does not exist yet.
- `internal/python/module.go:138-174` (`RegisterSourceModule`/`lookupEmbeddedSourceImpl`)
  marks registered source modules with `embeddedSource = true`, stores
  `CodeSrc`, excludes them from the inittab (`internal/python/module.go:205`, `internal/python/module.go:250`),
  and gives them `FileDesc` = virtual path. `internal/python/module.go:439-460`
  (`newSourceSpecForPath`) makes `__init__.py` a package with
  `submodule_search_locations` set to the containing directory and
  `SetFileattr = true`.
- `internal/importbootstrap/import.go:596-601` (`moduleImplForSpec`): a `SourceFileLoader` spec
  reuses the registered embedded-source `ModuleImpl` when name and path match,
  otherwise returns a fresh `ModuleImpl` with `FileDesc = loader.Path`.
  `internal/importbootstrap/import.go:658-676` (`loadUnlocked`): an `embeddedSource` module skips
  `ResolveAndCompile` and is compiled from `CodeSrc` later by
  `PrepareModuleImpl`; a normal source module calls
  `ctx.ResolveAndCompile(loader.Path, ...)`. `internal/stdlib/frozenimportlib/frozenimportlib.go:329-349`
  (`shimExecWithLoader`) repeats the same `SourceFileLoader` dispatch for the
  Python-visible importlib shims.
- `internal/importbootstrap/spec.go:40-46` and `internal/python/module.go:522-529`: `__file__` is set when
  `SetFileattr` and origin is non-None; `__cached__` is set only when
  `SetFileattr` and `spec.Cached` is non-None. `spec.Cached` stays `None`
  today (no `.pyc` cache implementation yet).
- `internal/stdlib/stdlib.go:155-235` (`ResolveAndCompile`) is the only
  compile path for source files and is disk-only (`os.Stat`, `os.ReadFile`,
  `os.Open` for `.pyc`, `python.Compile`). `PrepareModuleImpl`
  (`internal/stdlib/stdlib.go:104-125`) compiles `CodeSrc` with
  `python.Compile(string(impl.CodeSrc), impl.Info.FileDesc, ...)`, so the
  virtual path becomes the compiled code's filename.
- `internal/python/run.go:75-151`: `DefaultCoreSysPaths` is `[".", "lib"]`,
  `DefaultAuxSysPaths` is the fixed host list `["/usr/lib/python3.15",
  "/usr/local/lib/python3.15/dist-packages", "/usr/lib/python3/dist-packages"]`,
  `DefaultContextOpts` appends the user site-packages when it exists, and
  `DefaultContextOptsForScript` replaces `sys.path[0]` with the script
  directory. `internal/stdlib/stdlib.go:268-270` (`defaultPaths`) is `["."]`.
  The repository `Lib/` is not on `sys.path` by default today.
- `internal/importlib/importlib.go:49-52` registers the five carried
  importlib modules with virtual paths under `/lib/python3.15/importlib`.
  `Lib/importlib/` is intentionally absent from `Lib/` (12-cpython-lib.md),
  so embedding `Lib/` must not recreate it; `PathFinder`'s embedded-source
  branch still wins for those five names.
- `internal/gpytest/runtests.go:32,205-247` creates contexts with
  `python.DefaultContextOpts()` and runs scripts from disk; tests that inspect
  `Lib/test` read the file tree directly. `internal/stdlib/lib_tree_test.go`
  walks `../../Lib` on disk and enforces the exclusions and presence of
  `Lib/test`.

#### 4.2 Proposed mount and finder design

All items below are **Proposals**, with provisional names; the implementation
phase decides exact identifiers and tests them.

1. **Virtual mount path `/lib/python3.15`.**
   Reuse the virtual prefix already used by `internal/importlib`
   (`/lib/python3.15/importlib/...`). Mount the embedded tree with
   `fs.Sub(LibFS, "Lib")` under the virtual directory `/lib/python3.15`, so
   `/lib/python3.15/argparse.py` resolves to `argparse.py` in the sub-FS and
   `/lib/python3.15/encodings/__init__.py` to `encodings/__init__.py`.
   All virtual path arithmetic uses the `path` package (forward slashes),
   never `filepath`, so it matches `embed.FS` and works on Windows. Rationale:
   it gives `__file__`, `__spec__.origin` and package `__path__` the same
   absolute-looking CPython-shaped virtual paths as `importlib` already has
   (recorded deviation: the path is not a file on disk).

2. **Registration API in `python`.**
   Add a read-only mount registry to the `python` runtime (alongside
   `ModuleImpls`/`FrozenModules` in `internal/python/module.go`, guarded by the same
   mutex or a dedicated one), with a function such as
   `python.RegisterEmbeddedPath(virtualPath string, fsys fs.FS)` (provisional
   name). `fsys` is an `fs.FS` (not necessarily `embed.FS`) so `python` does not
   depend on the root package and tests can use small `testing/fstest.MapFS`
   trees. Mounts are immutable and shared; `embed.FS` is documented safe for
   concurrent use, so multiple contexts can share one mount. A test helper or
   unique test prefix is needed if a test registers a mount; consider an
   internal unregister or per-test prefix to avoid cross-test state.

3. **FS-backed `FileFinder` without adding a second path hook.**
   Extend `FileFinder` with an optional `fs.FS` backing and an FS-relative
   root (or add an unexported `FSFileFinder` returned through the same
   `FileFinder` path hook; the exact type split is a phase decision). Keep
   `sys.path_hooks` at one entry (the existing `fileFinderPathHook`), so
   `internal/python/meta_path_test.go:198` and the documented deviation
   "sys.path_hooks has only the FileFinder hook" stay true. The path hook, on
   seeing a path equal to or beneath a registered mount, returns an FS-backed
   finder for that virtual directory. The finder's `find_spec` mirrors
   `FileFinder.findSpecFor` using `fs.ReadDir`/`fs.Stat`/`fs.ValidPath`:
   package (`__init__.py`), plain module (`.py`), namespace package directory
   without `__init__.py`, checking `.py`/`.pyc` suffixes. Its directory cache
   is either read each time (embed.FS is cheap) or cached with
   `invalidate_caches` as a no-op; `invalidate_caches()` on the finder must
   not fail. `repr` can stay `FileFinder('/lib/python3.15')`; a virtual path
   is presented as a directory to the Python layer, analogous to CPython's
   `zipimport` entry finder but without a separate module. Package
   `submodule_search_locations` and `__path__` are virtual directory paths
   such as `/lib/python3.15/encodings`.

4. **FS-backed `SourceFileLoader`.**
   Extend `SourceFileLoader` with optional unexported FS fields (for example
   the `fs.FS` and a virtual-to-FS path mapping) and a constructor used by the
   FS finder. `Path` remains the virtual origin (`/lib/python3.15/x.py`),
   so `get_filename`, `__file__`, `spec.origin` and the compiled code's
   filename all agree. `get_source(fullname)` reads from the FS when backed;
   `GetDoc` remains `None`. Add `get_data(path)` (currently absent) that maps
   the virtual path under the mount to an FS path and returns the bytes, with
   a proper error for a missing path or directory; this is the hook
   `importlib.resources` will use later (phase 51 owns the full resources
   reader). `is_package` keeps the `__init__.py` basename rule. No write or
   `set_data` operation exists because `embed.FS` is read-only and no `.pyc`
   is embedded.

5. **Compile source from the FS without importing `compile` into `python`.**
   `python` is the base package and must not import `internal/compile`. Reuse the
   existing `ModuleImpl.CodeSrc` + `PrepareModuleImpl` path
   (`internal/stdlib/stdlib.go:104-125`): when `loadUnlocked` (and
   `internal/stdlib/frozenimportlib/frozenimportlib.go`'s `shimExecWithLoader`) sees a `SourceFileLoader`
   with an FS backing, read the source bytes through the loader, set
   `impl.CodeSrc = string(src)` and skip `ctx.ResolveAndCompile` (which is
   disk-only); `PrepareModuleImpl` then compiles with `python.Compile` using
   `impl.Info.FileDesc` (the virtual path) as the filename. This is the same
   mechanism `RegisterSourceModule` already uses for the five importlib
   modules. A read failure during load should remove the module from
   `sys.modules` and raise the agreed import/OS error (decide and test the
   exact exception type). Disk-backed `SourceFileLoader` keeps its current
   `ResolveAndCompile` path unchanged.

6. **Module attributes from the FS loader.**
   - `__file__` and `__spec__.origin`: the virtual absolute path, for example
     `/lib/python3.15/argparse.py` or
     `/lib/python3.15/encodings/__init__.py`; `spec.has_location` is `True`
     (`SetFileattr`).
   - `__spec__.parent`, `__package__`, `__path__` for packages: derive from
     the virtual path and virtual directory list exactly as
     `newSourceSpecForPath` does today, using slash paths.
   - `__loader__`: the FS-backed `SourceFileLoader` instance; its
     `get_source` returns the embedded text (so `inspect.getsource`,
     `linecache` via module globals, and tests can read it).
   - `__cached__`: **not set** (spec `Cached` stays `None`): there is no
     `.pyc` in the embed and no writable cache directory; this matches the
     existing "Cached stays None" deviation in `internal/importbootstrap/spec.go:40-46` and is
     recorded explicitly for embedded modules. `SourceFileLoader` compiles
     from source on each fresh context; any future in-memory bytecode cache
     is a separate phase.
   - `linecache`: `Lib/linecache.py` resolves a module's source through
     `module.__loader__.get_source` via `_bless_my_loader` for modules whose
     globals carry `__loader__`/`__spec__` (lines 284-324); this works for an
     embedded module when `linecache` is called with module globals (as
     tracebacks do). A bare `linecache.getline("/lib/python3.15/x.py", n)`
     with no module globals falls back to `tokenize.open(filename)` on disk
     (line 197) and cannot open a virtual path; the phase must decide whether
     to document that limitation or add a virtual-path hook. Test both.

7. **Importlib's existing registered modules remain special.**
   `lookupEmbeddedSourceImpl` in `PathFinder.findSpec` runs before the
   `sys.path` search and still serves `importlib`, `importlib._abc`,
   `importlib.abc`, `importlib.machinery` and `importlib.util` from
   `internal/importlib/sources.go`. Because `Lib/importlib` is excluded from
   `Lib/`, the mounted FS has no conflicting directory. If a future full
   CPython Lib tree is mounted, the five registered names still resolve
   through the existing branch; other `importlib` submodules would resolve
   from the mounted FS. No change to `internal/importlib` is needed.

8. **`sys.path` precedence (Proposal; to settle with 12-cpython-lib.md Part 5).**
   - Development checkout: an on-disk `Lib/` path, when found by the decided
     development rule (for example `GPYTHON_LIB`, or `./Lib` relative to a
     development root — exact discovery belongs to the Part 5 sys.path
     decision, not this spec), is placed **earlier** in `sys.path` than the
     virtual `/lib/python3.15` mount. On-disk files then win for modules that
     exist in both, so edits to the carried tree are visible while developing,
     and the embedded mount is the fallback for anything absent on disk.
   - Installed binary: the virtual `/lib/python3.15` path is placed **before**
     `DefaultAuxSysPaths` (`/usr/lib/python3.15`, ...), so a host's Python
     3.15 stdlib cannot shadow the carried v3.15.2 tree; site-packages entries
     and the user site-packages directory remain after it for third-party
     packages. This keeps `DefaultCoreSysPaths`/`DefaultAuxSysPaths` readable
     as the existing contract while making the embedded tree authoritative in
     the shipped binary.
   - Script mode keeps `sys.path[0]` as the absolute script directory
     (`DefaultContextOptsForScript`); embedded/default entries follow.
   - `DefaultContextOpts` should add the virtual mount path only when a mount
     is registered (so `python` tests and embedders without the root package see
     the current `sys.path` unchanged). The exact ordering and env override
     (`GPYTHON_LIB` proposal) must be recorded in 12-cpython-lib.md Part 5 and
     tested for development, installed binary, and script mode.
   - `sys.path_hooks` stays one FileFinder hook; `sys.path_importer_cache`
     caches the FS-backed finder per virtual path in each context, like disk
     directories.

9. **`Lib/test` handling.**
   The repository rule requires `Lib/test` to stay in the tree
   (`lib_tree_test` checks its presence, 12-cpython-lib.md and MANIFEST). The
   recommended binary embed excludes `Lib/test` and `Lib/MANIFEST.md` via the
   180-pattern directive (Part 3). The CPython test-suite phases
   (`specs/04-cpython-testing/`) consume the on-disk `Lib/test/` oracle; the
   Go test harness (`internal/gpytest`) reads test scripts from disk. If a
   self-contained binary must run the test suite, add a separate opt-in
   package/build tag that embeds `all:Lib/test` (or choose `all:Lib` for the
   whole tree); do not move or delete `Lib/test` from the repository. The
   compile/import of `Lib/test` modules is not part of the default package
   load path; no runtime rule should import `test.support` by default.

10. **Linking and opt-in.**
    Put the embed variable in the root package and import/register it in
    `cmd/gpython` (or in a small opt-in package the host imports). Do **not**
    import the root package from `python` or `internal/stdlib`: that would make
    every `go test` binary and every Go program embedding `python` carry 15-52 MB
    of the Python stdlib. A host application that wants the embedded tree
    calls the registration function with the root FS (or its own `fs.FS`);
    `python` remains the base package and the dependency graph stays
    `root -> py` (optionally `cmd -> root, stdlib`), never the reverse. Root
    package tests can use the real embed for tree/pattern integrity; runtime
    tests use `fstest.MapFS` so they stay small and fast. Because the root
    package is new and public, it needs the licence header, package and
    identifier doc comments, and tests per hard requirements 1-4.

### Part 5 - Constraints

- **`Lib/test` is carried in the repository.** `specs/02-language-upgrade/12-cpython-lib.md`
  Part 1/6 and `Lib/MANIFEST.md` require the CPython v3.15.2 test suite at
  `Lib/test/` (1,819 files, 36,554,552 bytes); `internal/stdlib/lib_tree_test.go`
  fails if `Lib/test` is missing. Do not delete, move, or rewrite it. Embedding
  choices may exclude it from the binary only by pattern selection or by
  choosing `all:Lib`; a "move `Lib/test` out of `Lib/`" option is constrained
  out.
- **`Lib/` holds only carried Python stdlib source.** Every entry except
  `Lib/MANIFEST.md` is byte-identical to the v3.15.2 archive; no `.go` file,
  generated Go package, or `__pycache__`/`.pyc` may be placed under `Lib/`.
  `TestLibTreeExclusions` enforces the top-level exclusions and the no-pyc
  rule. The embedding package must live outside `Lib/` (root package).
- **No Python at build or test time.** `go:embed` needs no external tool;
  the optional pattern-list generator and all tests must be Go (use
  `os.ReadDir`/`go/format`, not a `python3.15 -c` helper like
  `internal/importlib/gen_importlib.go`). The repository's existing
  generated importlib file is committed, so a fresh build already needs no
  Python; the embedding work must keep that property.
- **Go 1.27 and standard library only.** `go.mod` says `go 1.27`; CI runs
  1.27.x and 1.26.x per `HERMES.md` (note: `go:embed` semantics used here are
  unchanged from Go 1.16, and the probes ran on Go 1.27.5). Only `embed`,
  `io/fs`, `path`, `os`, `archive/zip`, `compress/gzip` and existing project
  packages are needed; do not add a `go.mod` dependency without a reason.
- **Hard requirements 1-4.** Any new Go code (root package, finder/loader
  changes) needs doc comments, a BSD licence header with the exact two-space
  "Authors.  All rights reserved." line, tests, and no simultaneous
  code/test commit. Do not weaken existing tests (`internal/python/meta_path_test.go`,
  `internal/pytypes/tests/meta_path.py`, `TestLibTreeExclusions`) to accommodate the new
  path; extend them only in a test-only commit if expectations genuinely
  change, and report failures per hard rule 3.
- **Dependency order.** `python` is the base package; `python` must not import the
  root package, `internal/stdlib`, or `internal/compile`. The new mount
  registry and FS loader live in `python` using only `io/fs`; the root package
  imports `embed` (and optionally `python` for an install helper, never the
  reverse). `internal/stdlib`'s disk `ResolveAndCompile` remains the disk
  path; embedded source uses `ModuleImpl.CodeSrc`/`PrepareModuleImpl`.
- **Cross-platform paths.** `embed.FS` paths always use `/`; virtual origins,
  package `__path__` and `get_data` path mapping must use `path`, not
  `filepath`, so Linux/Windows builds agree. `fs.ValidPath` rules (no leading
  slash, no `..`) mean a virtual path must be translated to a relative FS path
  before calling `fs.FS` methods.
- **Repository state.** This research changes only this spec file; it does
  not edit `IMPLEMENTATION_PLAN.md`, `specs/README.md`, `Lib/`, `cmd/`, or any
  Go file, and does not commit or push. The parent adds the phase entry and
  reading-order rows.

### Part 6 - Proposed phase definition (recorded as phase 94)

This is the proposed phase definition; it is recorded in
`IMPLEMENTATION_PLAN.md` as phase 94 (Part K), after the migration phase 93.
The phase is about
shipping `Lib/` inside the gpython binary and mounting it in the import
system, not about migrating C-extension imports (that is the separate
migration phase in `12-cpython-lib.md` Part 6).

**Goal.** `cmd/gpython` is built with an embedded copy of the carried `Lib/`
tree (using `go:embed` and an `embed.FS` variable in a root package, with
`Lib/test` and `Lib/MANIFEST.md` excluded by a generated pattern list unless
the phase records the `all:Lib` choice), and the import machinery resolves
pure-Python modules from that embedded FS through a virtual `sys.path`
entry `/lib/python3.15` with correct `__file__`, `__spec__.origin`,
`__loader__`, `get_source`, package `__path__` and no `__cached__`. An
on-disk `Lib/` takes precedence in development when present; the embedded FS
is the default fallback/installed source. No `Lib/` file is modified, no
Python is needed to build or test, and existing disk-source behaviour and
`sys.path` contracts remain intact.

**Touches.** New root package `embed.go` (and its Go generator/test and
licence header, plus the root package's exported API docs), `internal/importbootstrap/finder.go`
(mount registry/path hook, FS-backed `FileFinder`), `internal/importbootstrap/loader.go`
(FS-backed `SourceFileLoader`, `get_source`, `get_data`), `internal/importbootstrap/import.go`
(FS source compile via `CodeSrc`), `internal/python/module.go`/`internal/importbootstrap/spec.go` as needed for
virtual specs/attributes, `internal/stdlib/frozenimportlib/frozenimportlib.go` for the shim duplicate,
`internal/python/run.go` and `internal/stdlib/stdlib.go` for the `sys.path` ordering
decision (coordinated with `12-cpython-lib.md` Part 5), `cmd/gpython` to
import/register the embed, `Makefile`/`go:generate` for the pattern-list
generator, tests (`*_test.go` and/or `internal/pytypes/tests`), and this spec plus the
Part 5 row in `specs/02-language-upgrade/12-cpython-lib.md` and
`specs/02-language-upgrade/07-repository-guide.md` if the parent asks for the
layout/baseline updates.

**Exit.** The root embed package compiles with `//go:embed` (pattern list or
`all:Lib` as recorded), its tree-integrity test proves the embedded set
matches the carried `Lib/` selection (exact counts/bytes and the top-level
pattern list in step with `Lib/`), and `go list -deps ./py` and
`go list -deps ./internal/stdlib` do not pull in the embed package.
`bin/gpython` built from a directory with no `Lib/` on `sys.path` imports
pure-Python modules (for example `argparse`, `encodings.utf_8`, a package
`__init__.py` and a namespace directory case) from the embedded FS, with
virtual `__file__`/`origin`, `SourceFileLoader` loader, working `get_source`
and `linecache` through module globals, package `__path__`, no `__cached__`,
and correct syntax-error/traceback filenames. A development context with an
on-disk `Lib/` earlier on `sys.path` loads the disk file instead; script mode
keeps `sys.path[0]` as the script directory; multiple contexts can import
from the same embed concurrently. `TestLibTreeExclusions` and
`internal/python/meta_path_test.go`'s `sys.path_hooks` expectation remain green, and
`make check` (or `go test -tags=ci ./...`) is green. No Python interpreter is
invoked by the build or tests; `gofmt`, vet and staticcheck are clean.

**Benchmark/Verification.** Re-run and record, with exact commands and the
host's Go version:

```sh
# 1. go:embed facts and toolchain
go version                                   # expect go1.27.x
go doc embed
# 2. carried tree and pattern list (no manifest / test counts)
find Lib -type f ! -name MANIFEST.md | wc -l                  # 2608
find Lib -type f ! -name MANIFEST.md ! -path 'Lib/test/*' | wc -l  # 789
find Lib -type f | wc -l                                     # 2609 (incl MANIFEST.md)
find Lib -type l | wc -l                                     # 0
find Lib -type f -name '_*' | wc -l                          # 272
find Lib -type d -empty | wc -l                              # 0
# 3. pattern-sync and embedded-content tests added by the phase
go test -tags=ci ./... -run 'TestLibEmbed|TestLibTreeExclusions' -count=1
# 4. full checks
make check
```

Record the measured binary size and cold build time before/after with a fresh
`GOCACHE` (baseline 9,513,745 bytes, 4.847 s; full `all:Lib` 61,830,503 bytes,
4.873 s; non-test pattern list 25,113,815 bytes, 5.016 s on 2026-12-30), and
state the chosen directive. Re-run the import probe from a scratch directory
with no `Lib/` or `sys.path` entry pointing at the repository, verifying
module attrs, `get_source`/`linecache`, package `__path__`, no `__cached__`,
dev on-disk precedence and script mode. Record whether `all:Lib` or the
excluded-test pattern list was chosen and the resulting delta. If a generated
blob or zip is considered later, compare against the measured compressed
sizes (gzip -9: 12,796,979 full / 5,192,335 non-test; zip: 14,004,669 full /
5,634,379 non-test) and the Go read timings (Part 2.5). If a filesystem search
is added for the dev on-disk `Lib/` rule, record its startup cost.

### Decisions the implementation phase must make

- Directive shape: the 180-pattern generated list excluding `test` and
  `MANIFEST.md` (recommended; +15.6 MB) versus `all:Lib` (+52.3 MB, includes
  `Lib/test` and `Lib/MANIFEST.md`). Whether `MANIFEST.md` is excluded is a
  free choice because it is not Python source but it is inside `Lib/`.
- Root package name and API (`package gpython` at the module root, exported
  `LibFS embed.FS` versus a `func Lib() fs.FS`/install helper), and whether
  the root package itself imports `python` or `cmd/gpython` performs the
  registration.
- Runtime mount API (name/location of the registry, whether unregister or a
  test-isolation mechanism exists), and whether FS backing is a field on
  `FileFinder`/`SourceFileLoader` or separate FS types. Preserve the
  single-FileFinder-hook `sys.path_hooks` contract.
- `sys.path` ordering and the development on-disk `Lib/` discovery rule,
  including any environment override (`GPYTHON_LIB` is only a proposal) and
  its integration with `DefaultCoreSysPaths`/`DefaultAuxSysPaths` and
  `DefaultContextOptsForScript`, coordinated with `12-cpython-lib.md` Part 5.
- Exact error type for an embedded-FS read failure during import, `get_data`
  directory/missing semantics, `__cached__` policy (proposal: remain absent,
  no `.pyc` written), and `linecache` behaviour for bare virtual paths.
- Whether `Lib/test` is ever embedded (default proposal: no; test phases use
  on-disk `Lib/test`; optional separate opt-in package if a standalone test
  binary is needed).
- Whether any compression or zip alternative is revisited; the measured raw
  embed is the recommended baseline and needs no new dependency.

## Phase 94 implementation results (2026-12-30)

**State.** Done in the working tree at HEAD `0013218` (uncommitted), measured
with Go 1.27.5 linux/amd64. The recommended 180-pattern directive was chosen
over `all:Lib`; the runtime mount, root package, generator, tests and the
`sys.path` ordering are implemented as described below.

### Chosen directive and embedded tree

- **Directive:** the generated 180-pattern list
  `//go:embed all:Lib/<entry>` for every top-level entry of `Lib/` except
  `test` and `MANIFEST.md`, in generated root `embed.go`
  (`package gpython`, `var LibFS embed.FS`). Chosen over `all:Lib` because it
  excludes `Lib/test` (1,819 files, 36,554,552 bytes) and keeps the binary
  delta at about +15.66 MB rather than +52.3 MB. `all:` remains required for
  the 272 underscore/dot files (`Lib/_pyio.py`, every `__init__.py`).
- **Root package:** `github.com/go-python/gpython` at the module root:
  `doc.go` (package docs and `//go:generate go run ./cmd/genlibembed -o
  embed.go`), generated `embed.go`, and `embed_test.go`. It imports only
  `embed`. `go list -deps ./py ./internal/stdlib | grep -c
  '^github.com/go-python/gpython$'` is **0**; only `cmd/gpython` (and the root
  package's own test) imports it.
- **Generator:** `cmd/genlibembed` (Go only, no Python) reads the top-level
  `Lib/` entries, sorts them, excludes `test` and `MANIFEST.md`, rejects
  embed-prohibited names and emits gofmt-clean `embed.go`. Wired by the
  `go:generate` directive in `doc.go` and `make generate-libembed` (part of
  `make generate`). `cmd/genlibembed/main_test.go` checks selection, rejection,
  determinism and that the committed `embed.go` equals a fresh generation.
- **Embedded set (measured, root test):** **789 files /
  15,515,939 bytes**; `Lib/_pyio.py` present at 96,790 bytes,
  `Lib/encodings/__init__.py` present, `Lib/test`, `Lib/test/test_math.py` and
  `Lib/MANIFEST.md` absent. The root test also parses `embed.go` and asserts
  the pattern list equals the current `Lib/` top-level entries minus `test`
  and `MANIFEST.md` (180 entries).
- **Binary size and cold build time** (fresh empty `GOCACHE`, `GOPROXY=off`,
  `go build -o ... ./cmd/gpython`, same method as Part 2.3):

| Build (2026-12-30) | Binary bytes | Delta | Cold wall (s) |
|---|---:|---:|---:|
| baseline before phase 94 (HEAD `0013218`) | 9,523,865 | - | 4.906 |
| phase 94 non-test 180-pattern directive | 25,188,620 | +15,664,755 | 5.290 |

  The earlier research probe at HEAD `87490a4` measured baseline 9,513,745 /
  4.847 s and non-test 25,113,815 / 5.016 s; the pre-phase binary measured on
  this tree is 9,523,865 bytes. Cold build time is dominated by compiling the
  Go program and varies by a few tenths of a second on this host; the binary
  delta tracks the 15,515,939 payload bytes plus Go embed metadata.

### Runtime mount design and choices

- **Registry (`internal/python/embedfs.go`):** `RegisterEmbeddedPath(virtualPath string,
  fsys fs.FS)` mounts an `fs.FS` at an absolute slash path under a
  `sync.RWMutex`-guarded process-wide table; registering a path again replaces
  it; nil `fsys` or an empty path panics as a programmer error. `unregisterEmbeddedPath`
  is unexported for package `python` test isolation. Lookup takes the longest
  matching prefix and returns the mount-relative `fs.FS` path (`"."` at the
  root), so `/lib/python3.15/argparse.py` maps to `argparse.py` in the mounted
  tree. `python.EmbeddedLibPath` is the constant `"/lib/python3.15"`, reusing the
  virtual prefix `internal/importlib` already reports.
- **Registration (`cmd/gpython/main.go` `init`):**
  `fs.Sub(gpython.LibFS, "Lib")` is registered at `python.EmbeddedLibPath` before
  `main`/`xmain` creates a context. `internal/stdlib/stdlib.go` needed no
  change; it already applies `ContextOpts.SysPaths`.
- **`sys.path` order (`internal/python/run.go`):** `DefaultContextOpts` is core paths,
  non-empty `PYTHONPATH`, the on-disk carried `Lib` (`FindCarriedLib`:
  `GPYTHON_LIB`, development checkout relative to executable, installed
  prefix, cwd checkout), then `EmbeddedLibPath` **only when an exact mount is
  registered**, then `DefaultAuxSysPaths`, then existing user site-packages.
  `DefaultContextOptsForScript` keeps `sys.path[0]` as the absolute script
  directory and the remaining entries follow. A development on-disk `Lib/`
  therefore still wins; `GPYTHON_LIB` names an on-disk directory.
- **Finder (`internal/importbootstrap/finder.go`):** `sys.path_hooks` remains the single
  `fileFinderPathHook` entry (`internal/python/meta_path_test.go` stays green). The hook
  accepts a path equal to or beneath a mount when the corresponding directory
  exists in the FS and returns the same `FileFinder` type with unexported FS
  backing fields (`fsys`, `fsPath`, `fsRoot`). The FS branch of
  `findSpecFor` checks a package `__init__.py`, a plain `.py`, then a
  namespace directory, using slash paths and `fs.Stat`/`fs.ReadDir`; package
  `__path__`, `__file__` and `origin` are virtual paths. `repr` remains
  `FileFinder('/lib/python3.15')`.
- **Loader (`internal/importbootstrap/loader.go`):** `SourceFileLoader` gains unexported FS backing
  (`fsys`, `fsRoot`, `fsPath`, constructor `newFSFileLoader`). `Path` stays
  the virtual origin. `get_filename`/`get_source` read from the FS;
  `is_package` uses slash basename for an embedded loader; `get_data(path)` is
  added and maps a virtual path under the mount into the FS, raising
  `FileNotFoundError` for a missing path or a path outside the mount,
  `IsADirectoryError` for a directory and `OSError` for other read failures
  (the disk loader reads the path directly with the same errors). Identity
  `M__eq__`/`M__ne__` were added to `SourceFileLoader` because
  `linecache._bless_my_loader` compares `module.__loader__` with
  `__spec__.loader` and CPython's default object equality is identity.
- **Compile path (`internal/importbootstrap/import.go`, `internal/stdlib/frozenimportlib/frozenimportlib.go`):**
  `loadUnlocked` and `shimExecWithLoader` read an FS loader's source into
  `ModuleImpl.CodeSrc` and skip disk `Context.ResolveAndCompile`;
  `PrepareModuleImpl` compiles with `impl.Info.FileDesc` (the virtual path) as
  the code filename. Syntax errors carry the virtual path in
  `SyntaxError.filename`, module attributes show the virtual origin and
  tracebacks use that filename. A load-time read failure removes the module
  from `sys.modules` and raises `OSError`/`FileNotFoundError` (tested with a
  failing `fs.FS`).
- **`__cached__`:** stays absent for embedded modules (`spec.Cached` stays
  `None`); no `.pyc` is read from or written to a read-only mount.
  `importlib.reload` of an embedded module re-reads the source from the FS
  (tested).

### Change 2026-12-30: the internal sys.path entry is the marker `...`

Decision (user, 2026-12-30): no `GPYTHONPATH` variable is added. The embedded
standard library is the first entry on `sys.path`, spelled with the marker
`...` (`python.EmbeddedLibMarker`). The marker is an internal path entry only: it
is not an environment-variable token.

- `DefaultContextOpts`: when an exact mount is registered at
  `python.EmbeddedLibPath`, the marker is `sys.path[0]`; then the core paths
  (`.`, `lib`), non-empty `PYTHONPATH`, the on-disk carried `Lib`
  (`FindCarriedLib`), `DefaultAuxSysPaths` and the user site-packages
  directory. The internal standard library appears once: while the mount is
  registered and `GPYTHON_LIB` is unset, the discovered on-disk carried `Lib`
  (the same tree in a source checkout) is not added a second time, and a
  `PYTHONPATH` or `DefaultCoreSysPaths` entry spelled `...` is skipped as a
  duplicate. `GPYTHON_LIB` stays authoritative and is added as given; without
  a mount (embedless host, `go test` binary) the phase 93 order is unchanged.
- `DefaultContextOptsForScript`: the absolute script directory stays at
  `sys.path[0]` and the core `.` entry is dropped, so script mode yields
  `[scriptDir, "...", "lib", ...]` with a mount and `[scriptDir, "lib", ...]`
  without one.
- The embedded `fileFinderPathHook` resolves the marker to the mount at
  `EmbeddedLibPath` while a mount is registered (the finder reports the
  canonical mount path), so `sys.path_importer_cache["..."]` holds a
  `FileFinder` at `/lib/python3.15` and a module loaded through the marker
  keeps `/lib/python3.15/...` as `__file__` and `__spec__.origin`. Without a
  mount the marker is refused like any non-directory (`ImportError: only
  directories are supported`).
- Measured `bin/gpython` (built from HEAD `abbad46` plus this change, with
  `GPYTHON_LIB=` and the script in a scratch directory, run from the source
  checkout):
  `sys.path = [scriptDir, '...', 'lib', '/usr/lib/python3.15',
  '/usr/local/lib/python3.15/dist-packages', '/usr/lib/python3/dist-packages',
  '<home>/.local/lib/python3.15/site-packages']` — the internal standard
  library is on the path once, through the marker; the checkout's `Lib` is
  not listed a second time.
- Tests: `TestDefaultContextOptsEmbeddedMountOrder` and
  `TestDefaultContextOptsForScriptEmbeddedMount` (internal/python/embedfs_internal_test.go)
  assert the marker position, that `EmbeddedLibPath` is not repeated, and that
  the marker disappears with the mount; `TestEmbeddedMarkerNotInsertedTwiceFromSource`
  asserts one marker with `PYTHONPATH=":"-joined "..."`, no second on-disk
  checkout `Lib` while the mount serves it, and that `GPYTHON_LIB` is still
  added; `TestEmbeddedMarkerPathHook` asserts the path-hook resolution, the
  canonical module/package origins and the no-mount `ImportError`.
  `TestOnDiskLibPrecedesEmbeddedMount` uses an explicit `sys.path` and is
  unaffected; an explicit on-disk directory before the marker still wins.

### Change 2026-12-30 (second decision): one `//go:embed all:Lib` directive

Decision (user, 2026-12-30): `embed.go` uses a **single**
`//go:embed all:Lib` directive instead of the 180-pattern list. The embed
package documentation (https://pkg.go.dev/embed) says: "If a pattern names a
directory, all files in the subtree rooted at that directory are embedded
(recursively), except that files with names beginning with `.` or `_` are
excluded. ... If a pattern begins with the prefix `all:`, then the rule for
walking directories is changed to include those files beginning with `.` or
`_`." So one `all:Lib` pattern covers the whole carried tree with nothing
listed by hand, and the `all:` prefix is what makes files and directories
starting with `.` or `_` (`Lib/_pyio.py`, every `__init__.py`,
`Lib/test/.ruff.toml`) present.

- `cmd/genlibembed` now only checks that `Lib` is a directory and writes the
  fixed embed.go (`//go:embed all:Lib` directly above `var LibFS embed.FS`);
  the per-entry selection (`embeddedEntries`) and the name rejection are gone.
- Embedded set: the whole `Lib/` tree, **2,609 files / 52,078,894 bytes**,
  including `Lib/test` (1,819 files) and `Lib/MANIFEST.md`.
  `import test` now resolves from `/lib/python3.15/test/__init__.py` inside
  the binary.
- Measured cost (Go 1.27.5 linux/amd64, cold `GOCACHE`, `GOPROXY=off`):
  `bin/gpython` **64,703,737 bytes** (was 25,188,620 with the 180-pattern
  list), cold build 4.704 s. This matches Part 2.2's `all:Lib` probe
  (+52,316,758 bytes over the pre-embed baseline).
- Tests updated (`embed_test.go`, `cmd/genlibembed/main_test.go`): exactly
  one `//go:embed` directive line and it is `all:Lib`; `Lib/test/test_math.py`,
  `Lib/test/.ruff.toml`, `Lib/MANIFEST.md`, `Lib/_pyio.py`,
  `Lib/encodings/__init__.py` and `Lib/__future__.py` all read from `LibFS`;
  the embedded file count and byte total equal the `Lib/` walk on disk; the
  generator renders deterministically with the directive directly above the
  declaration, reports a missing or non-directory `Lib`, and the committed
  `embed.go` matches a fresh generation.
- `cmd/freeze` already stages single directives (`//go:embed all:app`, and
  `//go:embed all:lib` in `-minimal` mode), which is the same rule: one
  `all:` directory pattern per staged tree.
- Superseded record: the 180-pattern choice and its 15,515,939-byte
  measurement in "Phase 94 implementation results" and Part 2.2 remain as the
  research record; the decision above replaces it.

### Deviations and limitations (phase 94)

- A mounted path is virtual, not a file on disk: `__file__`, `__spec__.origin`,
  package `__path__` and compiled code filenames use `/lib/python3.15/...`, and
  the mount is read-only.
- The FS-backed finder recognises `.py` source only; the embedded tree has no
  `.pyc` files and no bytecode cache is written, so `__cached__` is absent.
- An embedded `get_source` read failure still returns `None` rather than CPython's
  `ImportError` (matching the existing disk loader contract); `get_data`
  rejects a path outside the mount.
- `linecache`'s loader-side lazy cache entry (`_make_lazycache_entry` ->
  `_bless_my_loader` -> `loader.get_source`) works with the FS loader and is
  tested; `linecache.getline(..., module_globals)` succeeds in the test with
  context-local `tokenize`/`os` stubs. The real carried `Lib/tokenize.py` uses
  `lazy import` syntax gpython's parser currently rejects with `SyntaxError`,
  and the Go `os` module has no `stat`; those pre-existing gaps are outside
  the embed mount. Without module globals, `linecache.getline` on a bare
  virtual path returns `""` because the path is not a host file and the
  `FileFinder` carries no archive-style `get_data` hook; this is tested and
  recorded rather than worked around.
- A syntax error's `str()` text remains `"invalid syntax"` because
  `MakeSyntaxError`'s FIXME formatting predates phase 94, but
  `SyntaxError.filename` and the traceback filename are the virtual path.
- `go vet ./...` is clean; `gofmt -l -s .` reports only the pre-existing
  `cmd/tokcmp/corpus.go` (the touched `internal/stdlib/frozenimportlib/frozenimportlib.go` was gofmt-ed,
  removing its old trailing blank line, so it is no longer in the baseline
  pair); staticcheck is clean on the root package, `cmd/genlibembed`,
  `cmd/gpython` and all touched `internal/python/` code, with the pre-existing
  `internal/importbootstrap/lazy_import.go` and `internal/python/string.go` findings unchanged.
- Smoke: the root tests, generator tests, new `internal/python/` tests,
  `internal/stdlib` probes and `TestLibTreeExclusions` pass; the known
  baselines are unchanged (`make test`: 555 `gpytest.go:` detail lines,
  `TestCompile`, `TestGrammar` + 4 `TestScannerTokens` +
  `TestParserGeneratorIsReproducible`, `python`
  `TestImportPipelineErrorTexts`, `internal/vm` `decorators.py`; `make
  difftest`: 62 files, 55 pass both, 0 fail both, 1 disagree, 6 oracle
  failures). The embedded end-to-end run from a scratch directory with
  `GPYTHON_LIB` unset and no repository `Lib/` on `sys.path` printed
  `colorsys.__file__: /lib/python3.15/colorsys.py`,
  `colorsys.origin: /lib/python3.15/colorsys.py`,
  `colorsys.loader: SourceFileLoader`, `colorsys.has_cached: False`,
  `colorsys.get_source: True`, `colorsys.result: (0.0, 1.0, 1)`,
  `email.__file__: /lib/python3.15/email/__init__.py`,
  `email.__path__: ['/lib/python3.15/email']` and
  `email.errors.__file__: /lib/python3.15/email/errors.py`, with `sys.path[0]`
  the absolute scratch directory and `/lib/python3.15` before the aux paths.

**What phase 95 starts from.** The carried `Lib/` tree is present inside
`bin/gpython` via the root package and mounts at `/lib/python3.15` when no
on-disk `Lib/` wins; the root package, `cmd/genlibembed`, `make
generate-libembed`, the single FileFinder path hook and the `sys.path` order
are in place. Phase 95 (carrying the usable CPython Tools/Programs into `cmd/`)
is independent of the embed mount; it starts from the same HEAD plus this
uncommitted phase 94 work.

## Verification

**1. Toolchain and documentation.** The rule table was reproduced from:

```sh
go version                    # go version go1.27.5 linux/amd64
go doc embed
go doc embed.FS
```

The installed `go doc embed` text matches the quotes in Part 1 (rules 1-10).
`https://pkg.go.dev/embed` was fetched on 2026-12-30; the Go blog URL
`https://go.dev/blog/embedding` returned 404 on the same date.

**2. Carried tree counts (measured 2026-12-30, HEAD `87490a4`).**

```sh
cd /home/bennie/Desktop/ansible/gpython
find Lib -type f ! -name MANIFEST.md | wc -l          # 2608
find Lib -mindepth 1 -type d | wc -l                  # 236
ls Lib | grep -v -x MANIFEST.md | wc -l               # 181
find Lib -type f ! -name MANIFEST.md -printf '%s\n' | awk '{s+=$1} END {print s}'   # 52070491
find Lib -type f -printf '%s\n' | awk '{s+=$1} END {print s}'                       # 52078051 (with MANIFEST.md 7560)
find Lib -type f | wc -l                              # 2609
find Lib/test -type f | wc -l                         # 1819
find Lib/test -type f -printf '%s\n' | awk '{s+=$1} END {print s}'                  # 36554552
find Lib -type f ! -name MANIFEST.md ! -path 'Lib/test/*' | wc -l                   # 789
find Lib -type f ! -name MANIFEST.md ! -path 'Lib/test/*' -printf '%s\n' | awk '{s+=$1} END {print s}'  # 15515939
find Lib -type f -name '_*' | wc -l                   # 272
find Lib -type f -name '_*' ! -path 'Lib/test/*' | wc -l  # 127
find Lib -type f -name '.*'                            # Lib/test/.ruff.toml (1)
find Lib -type l | wc -l                              # 0
find Lib -type d -empty | wc -l                       # 0
find Lib -maxdepth 1 -type f -name '*.py' | wc -l      # 145
ls Lib | grep -v -x -e MANIFEST.md -e test | wc -l    # 180
```

No file under `Lib/` has an embed-prohibited punctuation character or a
space (a grep for spaces and the prohibited punctuation returns no lines).
returns nothing).

**3. Re-run the `all:` / no-`all:` probes.** Use the `main.go` in Part 2.1
with a fresh scratch copy of `Lib` for each directive (`//go:embed all:Lib`
and `//go:embed Lib`), and build with an empty `GOCACHE`:

```sh
S=/home/bennie/.hermes/cache/scratch/libembed-probe
# for each variant: mkdir -p "$S/all"; cp -a Lib "$S/all/Lib"; write main.go and go.mod (module probe, go 1.27)
cd "$S/all"
GOCACHE="$S/gcache-all" GOPROXY=off bash -c \
  'TIMEFORMAT="COLD real=%3R user=%3U sys=%3S"; time go build -o "$S/bin-all" .'
stat -c '%s' "$S/bin-all"   # 54899284
"$S/bin-all"                # files=2609 bytes=52078051; _pyio.py present=true bytes=96790
```

The `noall` variant prints `files=2285 bytes=46307684` and `present=false`
for `Lib/_pyio.py`, `Lib/__future__.py`, `Lib/test/.ruff.toml` and
`Lib/test/__init__.py`. The `glob` variant uses `//go:embed all:Lib/*.py` and
prints `files=145 bytes=4716741` with package files and `Lib/test` absent.
The `notest` variant adds the 180 repeated `//go:embed all:Lib/<entry>`
lines (entries from `ls Lib`, excluding `test` and `MANIFEST.md`) and prints
`files=789 bytes=15515939`, `Lib/test/test_math.py present=false`,
`Lib/MANIFEST.md present=false`, with `_pyio.py` and `encodings/__init__.py`
present. Rule-failure probes (Part 2.4) reproduce their exact errors in a
tiny scratch module.

**4. Re-run the repository-scale probe.** Copy the repository to scratch
(without `.git`/`bin`), add the root `embed.go` from Part 2.3 plus the
`cmd/gpython` reference, and build `./cmd/gpython` with a fresh `GOCACHE`:
baseline 9,513,745 bytes / 4.847 s, `all:Lib` 61,830,503 bytes / 4.873 s,
180-pattern non-test 25,113,815 bytes / 5.016 s. Record the resulting `stat
-c %s` value and `time` output for each variant.

**5. Re-run the compression comparison.** Part 2.5's gzip/zip command
produces 12,796,979 / 5,192,335 bytes (tar.gz -9) and 14,004,669 / 5,634,379
bytes (zip), and the Go `compress/gzip`/`archive/zip` probe times are 151/53
ms and 222/72 ms. These are measured on one host and are not used by the
recommended `go:embed` baseline.

**6. Confirm the proposal is only a proposal.** `git status` shows only this
new spec file (`specs/02-language-upgrade/14-lib-embed.md`) as the task output
if the parent has not staged it; no production file, no `Lib/` file, no
`IMPLEMENTATION_PLAN.md` and no `specs/README.md` is edited, and nothing is
committed or pushed.
