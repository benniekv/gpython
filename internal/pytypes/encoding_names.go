// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Codec name resolution and error-message escaping shared by str.encode,
// bytes.decode and the text-mode file layer.

package pytypes

import (
	"fmt"
	"strings"
)

// ResolveEncodingName maps an encoding name to one of the codecs gpython
// implements directly: utf-8, ascii and latin-1. It accepts the same alias
// set str.encode supports plus the POSIX C-locale codec name
// ANSI_X3.4-1968, which CPython 3.15 reports as the open() default encoding
// under LC_ALL=C when UTF-8 mode is off, and raises
// LookupError("unknown encoding: <name>") for anything else. FIXME phase 53
// (codecs and encodings): replace this with the codec registry once _codecs
// exists.
func ResolveEncodingName(encodingName string) (string, error) {
	normalized := strings.ToLower(strings.ReplaceAll(encodingName, "_", "-"))
	switch normalized {
	case "utf-8", "utf8", "u8", "utf":
		return "utf-8", nil
	case "ascii", "us-ascii", "646", "ansi-x3.4-1968":
		return "ascii", nil
	case "latin-1", "latin1", "iso-8859-1", "iso8859-1", "l1":
		return "latin-1", nil
	default:
		return "", ExceptionNewf(LookupError, "unknown encoding: %s", encodingName)
	}
}

// ResolveErrorHandlerName validates an errors handler name against the
// handlers gpython implements for str.encode and bytes.decode (strict,
// replace and ignore), returning the lowercased name or CPython's LookupError
// for an unknown handler.
func ResolveErrorHandlerName(errorsHandler string) (string, error) {
	errorsLower := strings.ToLower(errorsHandler)
	switch errorsLower {
	case "strict", "replace", "ignore":
		return errorsLower, nil
	default:
		return "", ExceptionNewf(LookupError, "unknown error handler name '%s'", errorsHandler)
	}
}

// EscapeEncodeRune renders a code point the way CPython's codec error message
// does: ASCII characters are literal, everything else is backslash-escaped.
func EscapeEncodeRune(r rune) string {
	switch {
	case r < 0x20 || r == 0x7f:
		return fmt.Sprintf(`\x%02x`, r)
	case r < 0x7f:
		return string(r)
	case r < 0x100:
		return fmt.Sprintf(`\x%02x`, r)
	case r < 0x10000:
		return fmt.Sprintf(`\u%04x`, r)
	default:
		return fmt.Sprintf(`\U%08x`, r)
	}
}
