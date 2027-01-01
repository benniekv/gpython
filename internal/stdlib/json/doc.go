// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package json implements CPython's _json accelerator (Modules/_json.c) and
// registers the Python module _json.
//
// The carried Lib/json package (decoder.py, encoder.py, scanner.py) loads on
// this module. It provides encode_basestring, encode_basestring_ascii,
// scanstring, the Encoder type behind make_encoder, and the Scanner type
// behind make_scanner.
package json
