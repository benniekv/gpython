// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package importlib carries CPython 3.15's importlib package as Python
// source inside the gpython binary.
//
// CPython has shipped importlib's import machinery as a frozen bytecode blob
// since 3.3; gpython's marshal reads CPython 3.4 bytecode only, so a frozen
// 3.15 blob cannot be loaded. The package is therefore carried as source
// (sources.go plus the generated sources_*.go part files, written by
// gen_importlib.go) and compiled by gpython's own parser and compiler the
// first time it is imported, through pytypes.RegisterSourceModule and
// pytypes.ModuleImpl.CodeSrc.
//
// The carried modules are every module of CPython 3.15's importlib package
// except the bootstrap halves: importlib, importlib._abc, importlib.abc,
// importlib.machinery, importlib.util, importlib.readers, importlib.simple,
// the importlib.resources package (__init__, abc, _adapters, _common,
// _functional, _itertools, readers, simple) and the importlib.metadata
// package (__init__, _adapters, _collections, _context, _functools,
// _itertools, _meta, _text, _typing, diagnose). The bootstrap halves
// (importlib._bootstrap and importlib._bootstrap_external) are not carried:
// they are Go builtins in internal/stdlib/frozenimportlib/frozenimportlib.go
// that stand in for CPython's _frozen_importlib and
// _frozen_importlib_external.
//
// Importing importlib, importlib._abc, importlib.abc, importlib.machinery and
// importlib.util executes the carried source. importlib.util.find_spec also
// resolves importlib.readers, importlib.simple, importlib.resources and
// importlib.metadata (the spec is built from the embedded source without
// executing it), but executing any of those four imports fails today on a
// stdlib prerequisite gpython does not have yet:
//   - importlib.readers, importlib.simple and importlib.resources import
//     contextlib (phase 56), which imports collections (phase 55) and fails
//     at _collections_abc.py's bytes_iterator = type(iter(b”)) with
//     "'bytes' object is not iterable". Behind that sit itertools
//     (phase 55), pathlib (phase 63, which needs _io from phase 52), inspect
//     (phase 65) and typing (phase 57).
//   - importlib.metadata imports collections (phase 55), functools (55),
//     itertools (55), operator (55), pathlib (63), posixpath (63), re (54),
//     textwrap (59), contextlib (56), typing (57) and the types shim (56,
//     which lacks MappingProxyType).
//
// Recorded deviations from CPython 3.15:
//   - each module's __file__ is a virtual path under /lib/python3.15/importlib,
//     not a file on disk under the CPython installation prefix.
//   - importlib is a package whose submodules are found by the path finder's
//     embedded-source branch (internal/importbootstrap/pathfinder.go), not by
//     reading a directory. The importlib.resources and importlib.metadata
//     packages get virtual __path__ entries under
//     /lib/python3.15/importlib/resources and .../metadata the same way.
//   - importlib._bootstrap and importlib._bootstrap_external are the Go
//     shim modules, so their source is not the 3.15 pure-Python bootstrap.
//   - CPython 3.15 freezes importlib.machinery and importlib.util, so their
//     spec origin is "frozen" and their loader is FrozenImporter there; here
//     both are carried source with a SourceFileLoader over the virtual path.
//   - importlib.machinery.__getattr__ for the deprecated
//     DEBUG_BYTECODE_SUFFIXES and OPTIMIZED_BYTECODE_SUFFIXES imports
//     warnings, which gpython does not have yet (phase 56), so those two
//     deprecated lookups raise ModuleNotFoundError today.
package importlib

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// init registers every carried module with the import pipeline.
//
// The package is registered as a source module rather than a frozen one:
// the path finder synthesises a SourceFileLoader spec from the module's
// virtual path, so importlib has an absolute origin, __file__ and, because
// it is a package, __path__. The registration order puts importlib first,
// matching the order CPython's package directory defines.
func init() {
	for _, m := range sources {
		pytypes.RegisterSourceModule(m.Name, m.Path, strings.Join(m.Lines, ""), m.IsPackage)
	}
}
