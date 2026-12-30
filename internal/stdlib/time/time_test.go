// Copyright 2022 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package time_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

func TestTime(t *testing.T) {
	gpytest.RunScript(t, "./testdata/test.py")
}
