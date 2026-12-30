// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Encoding queries on the sys module for Python 3.15 (PEP 686).

package sys

import (
	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/pytypes"
)

const getdefaultencoding_doc = `getdefaultencoding() -> string

Return the current default string encoding used by the Unicode 
implementation.`

// sys_getdefaultencoding implements sys.getdefaultencoding(). CPython 3.15
// always returns "utf-8", even when UTF-8 mode is disabled (measured on
// 3.15.2 and 3.15.3 with LC_ALL=C PYTHONUTF8=0).
func sys_getdefaultencoding(self pytypes.Object) (pytypes.Object, error) {
	return pytypes.String("utf-8"), nil
}

const getfilesystemencoding_doc = `getfilesystemencoding() -> string

Return the encoding used to convert Unicode filenames in
operating system filenames.`

// sys_getfilesystemencoding implements sys.getfilesystemencoding(). The value
// comes from pycodec.FilesystemEncoding: "ascii" in the C locale with UTF-8 mode
// off, "utf-8" otherwise.
func sys_getfilesystemencoding(self pytypes.Object) (pytypes.Object, error) {
	return pytypes.String(pycodec.FilesystemEncoding()), nil
}

const getfilesystemencodeerrors_doc = `getfilesystemencodeerrors() -> string

Return the error mode used to convert Unicode filenames in
operating system filenames.`

// sys_getfilesystemencodeerrors implements sys.getfilesystemencodeerrors().
// CPython 3.15.2 and 3.15.3 report "surrogateescape" in both UTF-8 modes.
func sys_getfilesystemencodeerrors(self pytypes.Object) (pytypes.Object, error) {
	return pytypes.String(pycodec.FilesystemEncodeErrors()), nil
}
