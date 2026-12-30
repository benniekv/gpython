// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Text-mode transcoding for the stdio stream classes (PEP 686).
//
// Since phase 53 the encoding primitives and the error handlers come from the
// Go codec engine in internal/stdlib/codecs, the same engine the _codecs
// accelerator exposes. The Go-native codecs are UTF-8, ASCII and latin-1; the
// full Python codec registry is not reachable from the _io layer because
// stream objects carry no interpreter Context, so open(..., encoding="cp1252")
// and similar Python-level codecs still raise LookupError here (recorded
// deviation; see the phase 53 state). The error handler name is resolved
// lazily on the first unencodable character or invalid byte, matching
// CPython's open() (where open(..., errors="bogus") succeeds until an error
// actually occurs).

package stdio

import (
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/codecs"
)

// encodeText encodes s for a text-mode file using encodingName and
// errorsName. The error handler is looked up only when a rune cannot be
// represented, like CPython's TextIOWrapper.
func encodeText(s pytypes.String, encodingName, errorsName string) ([]byte, error) {
	return codecs.EncodeText(s, encodingName, errorsName)
}

// decodeText decodes b for a text-mode file using encodingName and
// errorsName, reporting CPython's UnicodeDecodeError text for invalid input
// and resolving the error handler lazily on the first invalid byte.
func decodeText(b []byte, encodingName, errorsName string) (pytypes.String, error) {
	return codecs.DecodeText(b, encodingName, errorsName)
}
