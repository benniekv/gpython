// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package tomllib carries the tests for the Python module tomllib.
// The module itself is the carried Lib/tomllib source.
//
// FIXME phase 59: dir(tomllib) includes _re, while CPython 3.15 leaves the
// lazy `from ._re import ...` deferred so _re is absent until first use. This
// is the recorded eager IMPORT_FROM deviation of internal/importbootstrap's
// PEP 810 lazy imports (phase 15/32); fixing it there would change the phase
// 32 runtime tests.
package tomllib
