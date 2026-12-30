// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package stdio implements Python's _io accelerator and the io module.
//
// The CPython extension module name is _io; that name is not a good Go
// identifier here because a directory beginning with an underscore is skipped
// by the go tool's ./... patterns, so the Go package is called stdio and
// lives in internal/stdlib/stdio. The Python modules _io and io are both
// registered from this package in init().
//
// Every _io object is represented by one Go type, Stream, whose kind field
// selects the Python class it reports through Type(). A single representation
// lets the legacy internal/pyio facade name the same type as *pyio.File
// without duplicating the object model: OpenTextFile and NewTextFile return
// Stream values whose Type() reports the historic file type, while open()
// returns Stream values whose Type() reports FileIO, BufferedReader,
// BufferedWriter, BufferedRandom or TextIOWrapper.
//
// Recorded deviations from CPython 3.15.2:
//   - TextIOWrapper decodes the remaining buffered data on the first read and
//     keeps the decoded runes in memory instead of the incremental decoder.
//     For the small streams gpython handles the visible results, newlines
//     tracking and tell positions match CPython; seek only supports a start
//     position and the cookie values tell() returned.
//   - readinto and readinto1 raise UnsupportedOperation because gpython has
//     no bytearray/memoryview buffer protocol yet.
//   - open() and FileIO() reject a non-None opener with NotImplementedError
//     "opener not implemented yet", preserving the phase 33 contract.
//   - Binary buffering=1 is accepted without CPython's RuntimeWarning because
//     gpython has no warnings module yet (phase 56).
package stdio
