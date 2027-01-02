// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package string implements the Go _string accelerator module (CPython's
// Objects/unicodeobject.c _string helper surface: formatter_parser and
// formatter_field_name_split) and holds the tests for the carried
// Lib/string package and its string.templatelib submodule.
//
// Phase 59 replaced the old Go `string` module with the carried CPython
// 3.15 Lib/string package. The _string accelerator the carried package
// imports lives here, under the package name without the underscore as the
// Go tool requires.
package string
