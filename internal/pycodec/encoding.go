// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The process-wide encoding defaults for Python 3.15 (PEP 686).
//
// This file is the single runtime source of truth for UTF-8 mode, the open()
// default text encoding and the filesystem encoding. Values measured against
// CPython 3.15.2 and 3.15.3 on this host:
//
//   - UTF-8 mode is on by default. PYTHONUTF8=0 turns it off, PYTHONUTF8=1
//     and -X utf8 force it on, and -X utf8=0 overrides PYTHONUTF8=1. cmd/gpython
//     applies the -X option through SetUTF8Mode.
//   - sys.getdefaultencoding() is always "utf-8".
//   - Under LC_ALL=C or POSIX with UTF-8 mode off, sys.getfilesystemencoding()
//     is "ascii" and open()'s default encoding is "ANSI_X3.4-1968". With UTF-8
//     mode off in any other environment CPython's locale coercion gives UTF-8:
//     the filesystem encoding is "utf-8" and open()'s default encoding is
//     "UTF-8".
//   - With UTF-8 mode on both encodings are "utf-8".
//
// The locale is read from LC_ALL when queried. CPython 3.15 coerces the C
// locale to UTF-8 unless LC_ALL itself is C or POSIX (measured: unset, empty,
// LANG=C and LC_CTYPE=C all report utf-8 with PYTHONUTF8=0), so only LC_ALL
// selects the non-UTF-8 C locale here. Recorded deviation from the phase
// brief, which mapped unset/empty LC_ALL/LC_CTYPE/LANG to the C locale.

// Package pycodec holds the process-wide Python 3.15 encoding defaults: UTF-8
// mode (PEP 686), the open() default text encoding and the filesystem
// encoding. It imports only the Go standard library.
package pycodec

import (
	"os"
	"sync"
)

// encodingModeMu guards the cached PEP 686 UTF-8 mode state.
var (
	encodingModeMu       sync.Mutex
	encodingModeResolved bool
	encodingModeEnabled  bool
)

// utf8ModeFromEnvironment reads PYTHONUTF8. Only "0" disables UTF-8 mode and
// "1" forces it; any other value (the unset/empty default included) leaves
// PEP 686's default enabled state. cmd/gpython reports CPython's fatal
// preconfiguration error for invalid non-empty values before using this.
func utf8ModeFromEnvironment() bool {
	switch os.Getenv("PYTHONUTF8") {
	case "0":
		return false
	case "1":
		return true
	default:
		return true
	}
}

// UTF8Mode reports whether Python's UTF-8 mode (PEP 686) is enabled. The mode
// is resolved from PYTHONUTF8 once per process on first use and then cached
// until SetUTF8Mode changes it.
func UTF8Mode() bool {
	encodingModeMu.Lock()
	defer encodingModeMu.Unlock()
	if !encodingModeResolved {
		encodingModeEnabled = utf8ModeFromEnvironment()
		encodingModeResolved = true
	}
	return encodingModeEnabled
}

// SetUTF8Mode sets UTF-8 mode explicitly. cmd/gpython calls it for the -X
// utf8, -X utf8=0 and -X utf8=1 options, which override PYTHONUTF8; tests use
// it to exercise both modes in one process.
func SetUTF8Mode(enabled bool) {
	encodingModeMu.Lock()
	encodingModeEnabled = enabled
	encodingModeResolved = true
	encodingModeMu.Unlock()
}

// resetEncodingModeForTest clears the cached mode so the next UTF8Mode call
// re-reads PYTHONUTF8. It exists for tests in package pycodec only.
func resetEncodingModeForTest() {
	encodingModeMu.Lock()
	encodingModeResolved = false
	encodingModeMu.Unlock()
}

// localeIsC reports whether the active locale is the C/POSIX locale. CPython
// 3.15 coerces a C locale selected through LANG or LC_CTYPE to UTF-8, so only
// LC_ALL=C or LC_ALL=POSIX selects the non-UTF-8 C locale, as measured on
// CPython 3.15.2 and 3.15.3.
func localeIsC() bool {
	lcAll := os.Getenv("LC_ALL")
	return lcAll == "C" || lcAll == "POSIX"
}

// DefaultTextEncoding returns the encoding open() uses when no encoding
// argument is given, in the spelling CPython 3.15 reports as file.encoding:
// "utf-8" in UTF-8 mode, "ANSI_X3.4-1968" in the C locale with UTF-8 mode
// off, and "UTF-8" in every other locale.
func DefaultTextEncoding() string {
	if UTF8Mode() {
		return "utf-8"
	}
	if localeIsC() {
		return "ANSI_X3.4-1968"
	}
	return "UTF-8"
}

// FilesystemEncoding returns sys.getfilesystemencoding(): "ascii" in the C
// locale with UTF-8 mode off and "utf-8" otherwise. sys.stdout, sys.stderr and
// sys.stdin report the same value as their encoding, which matches the
// measured oracle in every mode.
func FilesystemEncoding() string {
	if UTF8Mode() || !localeIsC() {
		return "utf-8"
	}
	return "ascii"
}

// FilesystemEncodeErrors returns sys.getfilesystemencodeerrors(). CPython
// 3.15.2 and 3.15.3 report "surrogateescape" in both UTF-8 and non-UTF-8
// mode. FIXME phase 62 (locale): the value is fixed until the locale layer
// negotiates a different filesystem error handler.
func FilesystemEncodeErrors() string {
	return "surrogateescape"
}
