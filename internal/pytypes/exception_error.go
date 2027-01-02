// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Exception string formatting and the UnicodeEncodeError, UnicodeDecodeError
// and UnicodeTranslateError argument model.
//
// CPython's unicode error types store a fixed argument tuple (encoding,
// object, start, end, reason for the encode and decode errors; object, start,
// end, reason for translate) and format str(e) from it, escaping even
// printable characters as \xNN. gpython constructed those errors from a
// single preformatted message until the _codecs accelerator needed handlers to
// read .start/.end/.encoding; both forms are supported, the five- and
// four-argument canonical form and the one-message form used by older code.

package pytypes

import "fmt"

// Error implements Go's error interface for an exception. Unicode errors whose
// arguments follow CPython's canonical layout render str(e), so tracebacks and
// Go callers see the same text Python does.
func (e *Exception) Error() string {
	if text, ok := unicodeErrorText(e); ok {
		name := ""
		if e.Base != nil {
			name = e.Base.Name
		}
		return name + ": " + text
	}
	// FIXME is this really how exceptions get their message stored?
	// should it be in the dict??
	message := e.Base.Name
	if args, ok := e.Args.(Tuple); ok {
		for i, arg := range args {
			if i == 0 {
				message += ": "
			} else {
				message += ", "
			}
			repr, err := ReprAsString(arg)
			if err == nil {
				message += repr
			} else {
				message += "?"
			}
		}
	}
	// FIXME Print out special stuff for things which look like SyntaxErrors
	if lineno, ok := e.Dict.Get("lineno"); ok && lineno != nil {
		filename, _ := e.Dict.Get("filename")
		offset, _ := e.Dict.Get("offset")
		line, _ := e.Dict.Get("line")
		message = fmt.Sprintf("\n  File \"%v\", line %v, offset %v\n    %s\n\n", filename, lineno, offset, line) + message
	}
	return message
}

// M__str__ renders an exception like CPython 3.15. Three faults were fixed
// here: str(ValueError()) panicked by indexing Args[0] of an empty tuple
// (CPython returns ""); str(KeyError('k')) returned "k" (CPython reprs the
// single key as "'k'"); and multi-argument exceptions returned only the first
// argument instead of the Python tuple repr "('a', 'b')". ExceptionGroup has
// its own "message (N sub-exception[s])" format, and the Unicode codec errors
// format from their canonical arguments when present.
func (e *Exception) M__str__() (Object, error) {
	if e.Base.IsSubtype(ExceptionGroup) {
		return exceptionGroupStr(e), nil
	}
	if text, ok := unicodeErrorText(e); ok {
		return String(text), nil
	}
	if text, ok := osErrorText(e); ok {
		return String(text), nil
	}
	args, ok := e.Args.(Tuple)
	if !ok {
		return Str(e.Args)
	}
	switch len(args) {
	case 0:
		return String(""), nil
	case 1:
		if e.Base.IsSubtype(KeyError) {
			repr, err := ReprAsString(args[0])
			if err != nil {
				return nil, err
			}
			return String(repr), nil
		}
		s, err := StrAsString(args[0])
		if err != nil {
			return nil, err
		}
		return String(s), nil
	default:
		s, err := StrAsString(args)
		if err != nil {
			return nil, err
		}
		return String(s), nil
	}
}

// prepareUnicodeErrorForNew is prepareUnicodeError installed from init so
// ExceptionNew (the BaseException constructor) does not reach the Unicode error
// type variables during package initialization, which would be an
// initialization cycle.
var prepareUnicodeErrorForNew func(*Type, Tuple) error

func init() {
	prepareUnicodeErrorForNew = prepareUnicodeError
}

// isUnicodeErrorName reports whether name is one of the three Unicode codec
// error class names. ExceptionNew tests the class by name because referencing
// the Unicode codec error type variables from a function reachable during
// package initialization would create an initialization cycle with
// BaseException.New.
func isUnicodeErrorName(name string) bool {
	return name == "UnicodeEncodeError" || name == "UnicodeDecodeError" || name == "UnicodeTranslateError"
}

// prepareUnicodeError validates the arguments of a Unicode codec error
// constructed from Python and reports CPython's argument-count and type
// errors. A non-Unicode type is left alone.
func prepareUnicodeError(metatype *Type, args Tuple) error {
	switch metatype.Name {
	case "UnicodeEncodeError":
		if len(args) != 5 {
			return ExceptionNewf(TypeError, "function takes exactly 5 arguments (%d given)", len(args))
		}
		if _, ok := args[0].(String); !ok {
			return ExceptionNewf(TypeError, "must be str, not %s", args[0].Type().Name)
		}
		if _, ok := args[1].(String); !ok {
			return ExceptionNewf(TypeError, "must be str, not %s", args[1].Type().Name)
		}
		if _, ok := args[4].(String); !ok {
			return ExceptionNewf(TypeError, "must be str, not %s", args[4].Type().Name)
		}
		if !unicodeErrorIndexOK(args[2]) || !unicodeErrorIndexOK(args[3]) {
			return ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", args[2].Type().Name)
		}
	case "UnicodeDecodeError":
		if len(args) != 5 {
			return ExceptionNewf(TypeError, "function takes exactly 5 arguments (%d given)", len(args))
		}
		if _, ok := args[0].(String); !ok {
			return ExceptionNewf(TypeError, "must be str, not %s", args[0].Type().Name)
		}
		if _, ok := args[1].(Bytes); !ok {
			return ExceptionNewf(TypeError, "a bytes-like object is required, not '%s'", args[1].Type().Name)
		}
		if _, ok := args[4].(String); !ok {
			return ExceptionNewf(TypeError, "must be str, not %s", args[4].Type().Name)
		}
		if !unicodeErrorIndexOK(args[2]) || !unicodeErrorIndexOK(args[3]) {
			return ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", args[2].Type().Name)
		}
	case "UnicodeTranslateError":
		if len(args) != 4 {
			return ExceptionNewf(TypeError, "function takes exactly 4 arguments (%d given)", len(args))
		}
		if _, ok := args[0].(String); !ok {
			return ExceptionNewf(TypeError, "must be str, not %s", args[0].Type().Name)
		}
		if _, ok := args[3].(String); !ok {
			return ExceptionNewf(TypeError, "must be str, not %s", args[3].Type().Name)
		}
		if !unicodeErrorIndexOK(args[1]) || !unicodeErrorIndexOK(args[2]) {
			return ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", args[1].Type().Name)
		}
	}
	return nil
}

// unicodeErrorIndexOK reports whether o is an integer usable as a start or end
// index in a Unicode codec error.
func unicodeErrorIndexOK(o Object) bool {
	switch o.(type) {
	case Int, *BigInt:
		return true
	}
	return false
}

// populateUnicodeErrorAttrs copies the canonical arguments of a Unicode codec
// error into its instance dictionary as the .encoding, .object, .start, .end
// and .reason attributes CPython exposes.
func populateUnicodeErrorAttrs(e *Exception) {
	args, ok := e.Args.(Tuple)
	if !ok || e.Base == nil {
		return
	}
	switch {
	case e.Base.Name == "UnicodeEncodeError" && len(args) == 5:
		e.Dict.Set("encoding", args[0])
		e.Dict.Set("object", args[1])
		e.Dict.Set("start", args[2])
		e.Dict.Set("end", args[3])
		e.Dict.Set("reason", args[4])
	case e.Base.Name == "UnicodeDecodeError" && len(args) == 5:
		e.Dict.Set("encoding", args[0])
		e.Dict.Set("object", args[1])
		e.Dict.Set("start", args[2])
		e.Dict.Set("end", args[3])
		e.Dict.Set("reason", args[4])
	case e.Base.Name == "UnicodeTranslateError" && len(args) == 4:
		e.Dict.Set("object", args[0])
		e.Dict.Set("start", args[1])
		e.Dict.Set("end", args[2])
		e.Dict.Set("reason", args[3])
	}
}

// NewUnicodeEncodeError builds CPython's five-argument UnicodeEncodeError with
// its canonical .encoding, .object, .start, .end and .reason attributes.
func NewUnicodeEncodeError(encoding string, object String, start, end int, reason string) *Exception {
	e := exceptionNew(UnicodeEncodeError, Tuple{String(encoding), object, Int(start), Int(end), String(reason)})
	populateUnicodeErrorAttrs(e)
	return e
}

// NewUnicodeDecodeError builds CPython's five-argument UnicodeDecodeError with
// its canonical .encoding, .object, .start, .end and .reason attributes.
func NewUnicodeDecodeError(encoding string, object Bytes, start, end int, reason string) *Exception {
	e := exceptionNew(UnicodeDecodeError, Tuple{String(encoding), object, Int(start), Int(end), String(reason)})
	populateUnicodeErrorAttrs(e)
	return e
}

// unicodeErrorIndex reads an Int or BigInt argument as a small Go int.
func unicodeErrorIndex(o Object) (int, bool) {
	switch v := o.(type) {
	case Int:
		return int(v), true
	case *BigInt:
		n, err := MakeGoInt(v)
		if err != nil {
			return 0, false
		}
		return n, true
	}
	return 0, false
}

// escapeUnicodeErrorRune escapes a code point the way CPython's Unicode codec
// error str() does: always backslash-escaped, never a printable literal.
func escapeUnicodeErrorRune(r rune) string {
	switch {
	case r < 0x100:
		return fmt.Sprintf(`\x%02x`, r)
	case r < 0x10000:
		return fmt.Sprintf(`\u%04x`, r)
	default:
		return fmt.Sprintf(`\U%08x`, r)
	}
}

// unicodeErrorText formats a Unicode codec error from its canonical argument
// tuple, reporting ok false when e is not such an error or carries a
// preformatted single-message argument.
func unicodeErrorText(e *Exception) (string, bool) {
	if e == nil || e.Base == nil || !isUnicodeErrorName(e.Base.Name) {
		return "", false
	}
	args, ok := e.Args.(Tuple)
	if !ok {
		return "", false
	}
	switch e.Base.Name {
	case "UnicodeEncodeError":
		if len(args) != 5 {
			return "", false
		}
		enc, ok0 := args[0].(String)
		obj, ok1 := args[1].(String)
		start, ok2 := unicodeErrorIndex(args[2])
		end, ok3 := unicodeErrorIndex(args[3])
		reason, ok4 := args[4].(String)
		if !ok0 || !ok1 || !ok2 || !ok3 || !ok4 {
			return "", false
		}
		runes := []rune(string(obj))
		if end-start == 1 && start >= 0 && start < len(runes) {
			return fmt.Sprintf("'%s' codec can't encode character '%s' in position %d: %s",
				string(enc), escapeUnicodeErrorRune(runes[start]), start, string(reason)), true
		}
		return fmt.Sprintf("'%s' codec can't encode characters in position %d-%d: %s",
			string(enc), start, end-1, string(reason)), true
	case "UnicodeDecodeError":
		if len(args) != 5 {
			return "", false
		}
		enc, ok0 := args[0].(String)
		obj, ok1 := args[1].(Bytes)
		start, ok2 := unicodeErrorIndex(args[2])
		end, ok3 := unicodeErrorIndex(args[3])
		reason, ok4 := args[4].(String)
		if !ok0 || !ok1 || !ok2 || !ok3 || !ok4 {
			return "", false
		}
		if end-start == 1 && start >= 0 && start < len(obj) {
			return fmt.Sprintf("'%s' codec can't decode byte 0x%02x in position %d: %s",
				string(enc), obj[start], start, string(reason)), true
		}
		return fmt.Sprintf("'%s' codec can't decode bytes in position %d-%d: %s",
			string(enc), start, end-1, string(reason)), true
	case "UnicodeTranslateError":
		if len(args) != 4 {
			return "", false
		}
		obj, ok0 := args[0].(String)
		start, ok1 := unicodeErrorIndex(args[1])
		end, ok2 := unicodeErrorIndex(args[2])
		reason, ok3 := args[3].(String)
		if !ok0 || !ok1 || !ok2 || !ok3 {
			return "", false
		}
		runes := []rune(string(obj))
		if end-start == 1 && start >= 0 && start < len(runes) {
			return fmt.Sprintf("can't translate character '%s' in position %d: %s",
				escapeUnicodeErrorRune(runes[start]), start, string(reason)), true
		}
		return fmt.Sprintf("can't translate characters in position %d-%d: %s",
			start, end-1, string(reason)), true
	}
	return "", false
}
