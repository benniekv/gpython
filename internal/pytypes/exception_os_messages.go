// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// errno string messages shared by OSError formatting and os.strerror.

package pytypes

import (
	"fmt"
	"syscall"
	"unicode"
	"unicode/utf8"
)

// strerrorText returns CPython os.strerror(errno) text. The common Linux
// messages come from Go's syscall table with the first letter capitalised, as
// glibc spells them; unknown values use CPython's "Unknown error N" text.
func strerrorText(errno int) string {
	if errno < 0 || errno > 4095 {
		return fmt.Sprintf("Unknown error %d", errno)
	}
	text := syscall.Errno(errno).Error()
	if text == fmt.Sprintf("errno %d", errno) || text == "unknown error" {
		return fmt.Sprintf("Unknown error %d", errno)
	}
	r, size := utf8.DecodeRuneInString(text)
	if r == utf8.RuneError || size == 0 {
		return text
	}
	return string(unicode.ToUpper(r)) + text[size:]
}
