// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Argument parsing for the unicodedata module and its UCD methods, matching
// CPython 3.15 clinic messages.

package unicodedata

import "github.com/go-python/gpython/internal/pytypes"

// valueError builds a ValueError with msg as its text.
func valueError(msg string) error {
	return pytypes.ExceptionNewf(pytypes.ValueError, "%s", msg)
}

// pyKeyError builds a KeyError with msg as its argument.
func pyKeyError(msg string) error {
	return pytypes.ExceptionNewf(pytypes.KeyError, "%s", msg)
}

// owner returns the qualifier CPython uses in method error texts: UCD for a
// UCD instance and unicodedata for module functions.
func owner(self pytypes.Object) string {
	if _, ok := self.(*UCD); ok {
		return "UCD"
	}
	return "unicodedata"
}

// noKeywords rejects positional-only keyword arguments with CPython's text.
func noKeywords(self pytypes.Object, name string, kwargs pytypes.StringDict) error {
	if kwargs.Len() != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"%s.%s() takes no keyword arguments", owner(self), name)
	}
	return nil
}

// typeName returns CPython's tp_name spelling for an object in argument
// errors. None reports "None" in CPython 3.15.
func typeName(obj pytypes.Object) string {
	if obj == pytypes.Object(pytypes.None) {
		return "None"
	}
	return obj.Type().Name
}

// stringOf returns the Go string of a Python str or str subclass.
func stringOf(obj pytypes.Object) (string, bool) {
	if s, ok := obj.(pytypes.String); ok {
		return string(s), true
	}
	if t, ok := obj.(*pytypes.Type); ok && t.ObjectType != nil && t.ObjectType != pytypes.TypeType {
		if t.ObjectType.IsSubtype(pytypes.StringType) {
			return string(t.StrVal), true
		}
	}
	return "", false
}

// charArg converts one positional argument to a Unicode code point. The
// withNumber form is the message of the functions that take a default_value
// (name, decimal, digit, numeric); the other shared functions omit the
// "argument 1".
func charArg(fn string, obj pytypes.Object, withNumber bool) (rune, error) {
	if s, ok := stringOf(obj); ok {
		runes := []rune(s)
		if len(runes) != 1 {
			if withNumber {
				return 0, pytypes.ExceptionNewf(pytypes.TypeError,
					"%s(): argument 1 must be a unicode character, not a string of length %d", fn, len(runes))
			}
			return 0, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s(): argument must be a unicode character, not a string of length %d", fn, len(runes))
		}
		return runes[0], nil
	}
	if withNumber {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() argument 1 must be a unicode character, not %s", fn, typeName(obj))
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"%s() argument must be a unicode character, not %s", fn, typeName(obj))
}

// charWithDefault parses fn(chr[, default]) and returns the code point, the
// default object and whether a default was supplied.
func charWithDefault(self pytypes.Object, fn string, args pytypes.Tuple, kwargs pytypes.StringDict) (rune, pytypes.Object, bool, error) {
	if err := noKeywords(self, fn, kwargs); err != nil {
		return 0, nil, false, err
	}
	if len(args) < 1 {
		return 0, nil, false, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s expected at least 1 argument, got 0", fn)
	}
	if len(args) > 2 {
		return 0, nil, false, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s expected at most 2 arguments, got %d", fn, len(args))
	}
	code, err := charArg(fn, args[0], true)
	if err != nil {
		return 0, nil, false, err
	}
	if len(args) == 2 {
		return code, args[1], true, nil
	}
	return code, nil, false, nil
}

// charSingle parses fn(chr) for the one-character functions and rejects
// keyword arguments and wrong argument counts with CPython's texts.
func charSingle(self pytypes.Object, fn string, args pytypes.Tuple, kwargs pytypes.StringDict) (rune, error) {
	if err := noKeywords(self, fn, kwargs); err != nil {
		return 0, err
	}
	if len(args) != 1 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s.%s() takes exactly one argument (%d given)", owner(self), fn, len(args))
	}
	return charArg(fn, args[0], false)
}

// stringArg converts an argument to a str with CPython's "argument N must be
// str, not T" text.
func stringArg(fn string, argNum int, obj pytypes.Object) (string, error) {
	if s, ok := stringOf(obj); ok {
		return s, nil
	}
	return "", pytypes.ExceptionNewf(pytypes.TypeError,
		"%s() argument %d must be str, not %s", fn, argNum, typeName(obj))
}
