// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package csv implements CPython's _csv accelerator (Modules/_csv.c) and
// registers the Python module _csv.
//
// The carried Lib/csv.py source loads on this module; it defines the Dialect
// base class, excel/excel-tab/unix dialects, DictReader, DictWriter and
// Sniffer in Python on top of the reader, writer and dialect primitives here.
package csv
