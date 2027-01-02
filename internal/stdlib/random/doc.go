// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package random implements the Go _random accelerator module and holds the
// tests for the carried Lib/random.py module and Lib/secrets.py.
//
// Deviation recorded for phase 60: FIXME phase 60: the carried Lib/random.py
// is CPython v3.15.2, which lacks the v3.15.3 _randint_cli helper, so
// dir(random) has 69 names here against the oracle's 70. The carried source is
// not edited.
package random
