// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package pyio is the compatibility facade over the _io stack in
// internal/stdlib/stdio. The historic file type and its constructors stay
// available so internal/stdlib/sys, internal/gpytest and the pyio tests keep
// working, while open() and any new caller use the real _io classes.
package pyio

import (
	"os"

	"github.com/go-python/gpython/internal/pytypes"
	stdio "github.com/go-python/gpython/internal/stdlib/stdio"
)

// File is the historic file object, now the _io stack's Stream type. The
// names and Go methods match the old pyio.File for existing callers.
type File = stdio.Stream

// FileMode is the mode bit set shared with the _io stack.
type FileMode = stdio.FileMode

// Mode flags for FileMode.
const (
	FileRead      = stdio.FileRead
	FileWrite     = stdio.FileWrite
	FileText      = stdio.FileText
	FileBinary    = stdio.FileBinary
	FileReadWrite = stdio.FileReadWrite
)

// FileType is the historic "file" type returned by NewTextFile.
var FileType = stdio.LegacyFileType

// NewTextFile wraps an open OS file as a Python text-mode file object with
// the runtime filesystem encoding and the given error handler name. An empty
// errors string means "strict".
func NewTextFile(file *os.File, mode FileMode, errors string) *File {
	return stdio.NewLegacyTextFile(file, mode, errors)
}

// OpenFile opens filename in the given mode with the runtime default text
// encoding and the "strict" error handler.
func OpenFile(filename, mode string, buffering int) (pytypes.Object, error) {
	return stdio.OpenLegacyFile(filename, mode, buffering)
}

// OpenTextFile opens filename in the given mode with the given text encoding
// and error handler names on top of the _io stack. Binary modes ignore both
// arguments; text modes validate the encoding after opening the file.
func OpenTextFile(filename, mode string, buffering int, encoding, errors string) (pytypes.Object, error) {
	return stdio.OpenLegacyTextFile(filename, mode, buffering, encoding, errors)
}

// FileModeFrom parses a mode string into the FileMode bit set.
func FileModeFrom(mode string) (perm FileMode, trunc, excl bool, err error) {
	return stdio.FileModeFrom(mode)
}
