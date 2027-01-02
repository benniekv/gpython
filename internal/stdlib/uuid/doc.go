// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package uuid carries the tests for the Python module uuid.
// The module itself is the carried Lib/uuid.py source; CPython 3.15.3 has no
// _uuid extension module (its import fails and uuid sets _uuid = None), so
// phase 60 adds no Go accelerator for it.
package uuid
