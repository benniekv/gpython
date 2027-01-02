// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// os.Environ wrapper kept in one file so the posix helpers can import os
// without aliasing it in every caller.

package os

import stdos "os"

// osEnviron returns the current process environment "k=v" strings.
func osEnviron() []string {
	return stdos.Environ()
}
