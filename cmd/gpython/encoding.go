// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command line encoding configuration for Python 3.15 (PEP 686): the -X
// utf8 options and PYTHONUTF8 validation.

package main

import (
	"flag"
	"os"
	"strings"

	"github.com/go-python/gpython/internal/pycodec"
)

// The two CPython 3.15 fatal preconfiguration messages measured from
// python3.15 -X utf8=yes and PYTHONUTF8=yes. The text matches CPython byte for
// byte, including its capitalisation and trailing newline.
const (
	invalidUTF8EnvFatal  = "Fatal Python error: preconfig_init_utf8_mode: invalid PYTHONUTF8 environment variable value\nPython runtime state: preinitializing\n"
	invalidUTF8XOptFatal = "Fatal Python error: preconfig_init_utf8_mode: invalid -X utf8 option value\nPython runtime state: preinitializing\n"
)

// fatalEncodingError carries one of CPython's fatal preconfiguration messages
// without going through errors.New, so the mandated message text (capitalised
// and ending in a newline) does not trip staticcheck ST1005.
type fatalEncodingError struct {
	msg string
}

// Error returns the exact fatal message.
func (e fatalEncodingError) Error() string {
	return e.msg
}

// xOptionList collects the raw -X option values in command line order.
type xOptionList []string

// String returns the collected options joined for the flag package's usage
// output.
func (x *xOptionList) String() string {
	return strings.Join(*x, ",")
}

// Set appends one -X value. The option is validated after flag parsing so an
// unknown option is ignored (matching CPython 3.15.2 and 3.15.3) instead of
// making the Go flag package reject the command line.
func (x *xOptionList) Set(value string) error {
	*x = append(*x, value)
	return nil
}

// xOptions holds every -X value passed on the command line.
var xOptions xOptionList

// init registers the -X flag with the standard flag command line.
func init() {
	flag.Var(&xOptions, "X", "set implementation-specific option")
}

// validateUTF8Environment checks PYTHONUTF8 the way CPython 3.15's
// preconfiguration does. Only "0", "1", the empty string and an unset
// variable are accepted; any other value returns CPython's measured fatal
// error text (without the final newline added when printing).
func validateUTF8Environment() error {
	switch os.Getenv("PYTHONUTF8") {
	case "", "0", "1":
		return nil
	default:
		return fatalEncodingError{msg: invalidUTF8EnvFatal}
	}
}

// applyXOptions applies the collected -X options in order. "utf8" enables
// UTF-8 mode, "utf8=0" disables it and "utf8=1" enables it, overriding
// PYTHONUTF8 as CPython 3.15 does. Other -X options are ignored, matching the
// measured CPython 3.15.2 and 3.15.3 behaviour; an invalid utf8 value returns
// CPython's measured fatal error text.
func applyXOptions(options []string) error {
	for _, option := range options {
		switch {
		case option == "utf8":
			pycodec.SetUTF8Mode(true)
		case strings.HasPrefix(option, "utf8="):
			switch strings.TrimPrefix(option, "utf8=") {
			case "0":
				pycodec.SetUTF8Mode(false)
			case "1":
				pycodec.SetUTF8Mode(true)
			default:
				return fatalEncodingError{msg: invalidUTF8XOptFatal}
			}
		default:
			// CPython 3.15 ignores unknown -X options silently (measured
			// with -X bogus); gpython does the same.
		}
	}
	return nil
}
