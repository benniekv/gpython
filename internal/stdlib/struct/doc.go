// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package pystruct implements CPython's _struct accelerator
// (Modules/_struct.c) and registers the Python module _struct.
//
// The Python module struct itself is the carried Lib/struct.py source, which
// re-exports this module's names unchanged. This package provides the format
// parser, the pack/unpack engines and the Struct type of CPython 3.15.
package pystruct
