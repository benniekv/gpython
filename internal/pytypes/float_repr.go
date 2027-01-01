// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// CPython-compatible float string conversion for the special values.
//
// SMOKE-FIX: json.dumps(float('nan')) printed NaN and json.loads('NaN')
// printed +Inf/NaN (Go's %g spelling) instead of CPython's nan/inf/-inf, and
// repr(-0.0) printed 0.0; floatStr gives CPython 3.15's spelling for the
// special values and negative zero while keeping the existing integer and %g
// formatting for ordinary values.

package pytypes

import (
	"fmt"
	"math"
)

// floatStr returns the CPython-style str/repr text for a Float.
func floatStr(a Float) (Object, error) {
	switch {
	case math.IsNaN(float64(a)):
		return String("nan"), nil
	case math.IsInf(float64(a), 1):
		return String("inf"), nil
	case math.IsInf(float64(a), -1):
		return String("-inf"), nil
	case a == 0 && math.Signbit(float64(a)):
		return String("-0.0"), nil
	}
	if i := int64(a); Float(i) == a {
		return String(fmt.Sprintf("%d.0", i)), nil
	}
	return String(fmt.Sprintf("%g", a)), nil
}
