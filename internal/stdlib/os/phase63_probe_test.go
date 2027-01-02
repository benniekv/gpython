// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Differential probes for the phase 63 os and files modules. Each golden file
// was generated from CPython 3.15.3 and must stay byte-identical under
// bin/gpython.
package os_test

import (
	"testing"

	"github.com/go-python/gpython/internal/gpytest"
)

// probeCases lists the phase 63 probe script names under tests/.
var probeCases = []string{
	"os_probe",
	"surface_probe",
	"posixpath_probe",
	"pathlib_probe",
	"glob_probe",
	"shutil_probe",
	"tempfile_probe",
	"filecmp_probe",
	"fileinput_probe",
	"linecache_probe",
	"accelerators_probe",
}

// TestPhase63Probes runs each phase 63 differential probe against its golden
// output.
func TestPhase63Probes(t *testing.T) {
	for _, name := range probeCases {
		t.Run(name, func(t *testing.T) {
			gpytest.RunScript(t, "tests/"+name+".py")
		})
	}
}
