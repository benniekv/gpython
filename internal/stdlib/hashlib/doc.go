// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package hashlib implements the Go _hashlib accelerator module, the shared
// hash-object machinery used by the other phase 60 hash accelerators, and
// holds the tests for the carried Lib/hashlib.py module.
//
// CPython's _hashlib is the OpenSSL binding; this implementation provides the
// same Python surface on Go's crypto packages plus local BLAKE2, SM3,
// RIPEMD-160, MD5-SHA1 and scrypt implementations so the carried
// Lib/hashlib.py loads unchanged.
//
// Deviations recorded for phase 60:
//   - FIXME phase 60: the carried Lib/hashlib.py is CPython v3.15.2; v3.15.3
//     adds a lazy io import, so dir(hashlib) has 32 names here against the
//     oracle's 33. The carried source is not edited.
//   - FIXME phase 60: hashlib.file_digest works for a binary object with
//     readable/readinto; gpython's own io.BytesIO and binary files still raise
//     UnsupportedOperation from readinto/getbuffer in internal/stdlib/stdio
//     (phase 52 deviations), so file_digest on them is untestable until the
//     bytearray/memoryview buffer protocol lands.
//   - get_fips_mode returns 0 because the Go implementation has no OpenSSL
//     FIPS provider.
package hashlib
