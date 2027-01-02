// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// math.tau, pulled forward for phase 60.
//
// The carried Lib/random.py imports math.tau. Phase 61 owns the full math and
// cmath 3.15 rewrite, so tau is added to the registered math module's globals
// here without editing the oversized math.go.

package math

import (
	stdmath "math"

	"github.com/go-python/gpython/internal/pytypes"
)

// init adds tau to the already-registered math module globals.
//
// FIXME phase 61: phase 61 owns the full math/cmath 3.15 surface and should
// fold tau into its math module table; only the constant is pulled forward
// here for phase 60.
func init() {
	impl := pytypes.GetModuleImpl("math")
	if impl != nil {
		impl.Globals.Set("tau", pytypes.Float(2*stdmath.Pi))
	}
}
