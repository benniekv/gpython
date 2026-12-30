// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The open() builtin. Since phase 52 it delegates to the Go _io accelerator
// in internal/stdlib/stdio so builtins.open, _io.open and io.open share one
// implementation, including the PEP 686 default encoding and newline
// translation.

package builtin

import (
	"github.com/go-python/gpython/internal/pytypes"
	stdio "github.com/go-python/gpython/internal/stdlib/stdio"
)

const open_doc = `open(file, mode='r', buffering=-1, encoding=None, errors=None, newline=None, closefd=True, opener=None) -> file object

Open a file using the file() type, returns a file object.  This is the
preferred way to open a file.  See file.__doc__ for further information.`

// builtin_open implements open(). It delegates to stdio.Open, the _io stack's
// open(): the default text encoding comes from pycodec.DefaultTextEncoding()
// (UTF-8 in PEP 686 UTF-8 mode), explicit encodings are validated after the
// OS file is opened, and newline translation and the binary-mode keyword
// checks match CPython 3.15.2.
func builtin_open(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return stdio.Open(args, kwargs)
}
