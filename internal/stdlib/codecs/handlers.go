// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The built-in codec error handlers and the shared handler invocation helper.

package codecs

import (
	"fmt"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// builtinHandlerNames lists the error handlers CPython registers in C.
var builtinHandlerNames = []string{
	"strict", "ignore", "replace", "backslashreplace",
	"xmlcharrefreplace", "namereplace", "surrogateescape", "surrogatepass",
}

// builtinHandlers maps an error-handler name to its built-in callable. The
// function names match CPython's (strict_errors, ignore_errors, ...).
var builtinHandlers = map[string]*pytypes.Method{}

// init creates the shared built-in handler method objects.
func init() {
	builtinHandlers["strict"] = pytypes.MustNewMethod("strict_errors", strictErrorsMethod, 0, "")
	builtinHandlers["ignore"] = pytypes.MustNewMethod("ignore_errors", ignoreErrorsMethod, 0, "")
	builtinHandlers["replace"] = pytypes.MustNewMethod("replace_errors", replaceErrorsMethod, 0, "")
	builtinHandlers["backslashreplace"] = pytypes.MustNewMethod("backslashreplace_errors", backslashreplaceErrorsMethod, 0, "")
	builtinHandlers["xmlcharrefreplace"] = pytypes.MustNewMethod("xmlcharrefreplace_errors", xmlcharrefreplaceErrorsMethod, 0, "")
	builtinHandlers["namereplace"] = pytypes.MustNewMethod("namereplace_errors", namereplaceErrorsMethod, 0, "")
	builtinHandlers["surrogateescape"] = pytypes.MustNewMethod("surrogateescape", surrogateescapeMethod, 0, "")
	builtinHandlers["surrogatepass"] = pytypes.MustNewMethod("surrogatepass", surrogatepassMethod, 0, "")
}

// builtinErrorHandlerMap returns a fresh map seeding a new registry with the
// built-in handlers.
func builtinErrorHandlerMap() map[string]pytypes.Object {
	m := make(map[string]pytypes.Object, len(builtinHandlers))
	for name, h := range builtinHandlers {
		m[name] = h
	}
	return m
}

// isBuiltinErrorHandlerName reports whether name is one of the built-in error
// handler names, which _unregister_error refuses to remove.
func isBuiltinErrorHandlerName(name string) bool {
	for _, n := range builtinHandlerNames {
		if n == name {
			return true
		}
	}
	return false
}

// lookupErrorHandler resolves an error handler name in ctx (or the built-in
// table when ctx is nil).
func lookupErrorHandler(ctx pytypes.Context, name string) (pytypes.Object, error) {
	if ctx == nil {
		if h, ok := builtinHandlers[name]; ok {
			return h, nil
		}
		return nil, pytypes.ExceptionNewf(pytypes.LookupError, "unknown error handler name '%s'", name)
	}
	reg := registryFor(ctx)
	reg.mu.Lock()
	h, ok := reg.errors[name]
	reg.mu.Unlock()
	if ok {
		return h, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.LookupError, "unknown error handler name '%s'", name)
}

// handlerReply is the validated result of calling an error handler.
type handlerReply struct {
	text    string
	raw     []byte
	isBytes bool
	pos     int
}

// callErrorHandler calls handler with exc and validates the reply for an
// encode or decode operation over input of inputLen code units.
func callErrorHandler(handler pytypes.Object, exc *pytypes.Exception, decode bool, inputLen int) (handlerReply, error) {
	res, err := pytypes.Call(handler, pytypes.Tuple{exc}, pytypes.StringDict{})
	if err != nil {
		return handlerReply{}, err
	}
	kind := "encoding error handler must return (str/bytes, int) tuple"
	if decode {
		kind = "decoding error handler must return (str, int) tuple"
	}
	tup, ok := res.(pytypes.Tuple)
	if !ok || len(tup) != 2 {
		return handlerReply{}, pytypes.ExceptionNewf(pytypes.TypeError, "%s", kind)
	}
	_, isInt := tup[1].(pytypes.Int)
	_, isBig := tup[1].(*pytypes.BigInt)
	if !isInt && !isBig {
		return handlerReply{}, pytypes.ExceptionNewf(pytypes.TypeError, "%s", kind)
	}
	pos, convErr := pytypes.MakeGoInt(tup[1])
	if convErr != nil {
		return handlerReply{}, pytypes.ExceptionNewf(pytypes.TypeError, "%s", kind)
	}
	if pos < 0 || pos > inputLen {
		return handlerReply{}, pytypes.ExceptionNewf(pytypes.IndexError,
			"position %d from error handler out of bounds", pos)
	}
	reply := handlerReply{pos: pos}
	switch rep := tup[0].(type) {
	case pytypes.String:
		reply.text = string(rep)
	case pytypes.Bytes:
		if decode {
			return handlerReply{}, pytypes.ExceptionNewf(pytypes.TypeError, "%s", kind)
		}
		reply.raw = []byte(rep)
		reply.isBytes = true
	default:
		return handlerReply{}, pytypes.ExceptionNewf(pytypes.TypeError, "%s", kind)
	}
	return reply, nil
}

// errorKind classifies a Unicode codec error instance.
func errorKind(e *pytypes.Exception) string {
	if e == nil || e.Base == nil {
		return ""
	}
	return e.Base.Name
}

// errorSpan extracts start and end from a UnicodeEncodeError,
// UnicodeDecodeError or UnicodeTranslateError.
func errorSpan(e *pytypes.Exception) (int, int) {
	name := errorKind(e)
	args, ok := e.Args.(pytypes.Tuple)
	if !ok {
		return 0, 0
	}
	switch name {
	case "UnicodeEncodeError", "UnicodeDecodeError":
		if len(args) == 5 {
			s, _ := pytypes.MakeGoInt(args[2])
			t, _ := pytypes.MakeGoInt(args[3])
			return s, t
		}
	case "UnicodeTranslateError":
		if len(args) == 4 {
			s, _ := pytypes.MakeGoInt(args[1])
			t, _ := pytypes.MakeGoInt(args[2])
			return s, t
		}
	}
	return 0, 0
}

// errorObjectText returns the object text of an encode/translate error.
func errorObjectText(e *pytypes.Exception) string {
	args, ok := e.Args.(pytypes.Tuple)
	if !ok || len(args) == 0 {
		return ""
	}
	if s, ok := args[0].(pytypes.String); ok && errorKind(e) == "UnicodeTranslateError" {
		return string(s)
	}
	if len(args) > 1 {
		if s, ok := args[1].(pytypes.String); ok {
			return string(s)
		}
	}
	return ""
}

// errorObjectBytes returns the object bytes of a decode error.
func errorObjectBytes(e *pytypes.Exception) []byte {
	args, ok := e.Args.(pytypes.Tuple)
	if !ok || len(args) < 2 {
		return nil
	}
	if b, ok := args[1].(pytypes.Bytes); ok {
		return []byte(b)
	}
	return nil
}

// parseHandlerException checks the single exception argument of a built-in
// error handler.
func parseHandlerException(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (*pytypes.Exception, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s() takes no keyword arguments", name)
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s() takes exactly one argument (%d given)", name, len(args))
	}
	exc, ok := args[0].(*pytypes.Exception)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s() argument must be an exception, not %s", name, args[0].Type().Name)
	}
	return exc, nil
}

// strictErrorsMethod implements the built-in strict handler: re-raise the
// error unchanged.
func strictErrorsMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	exc, err := parseHandlerException("strict_errors", args, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	return nil, exc
}

// ignoreErrorsMethod implements the built-in ignore handler.
func ignoreErrorsMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	exc, err := parseHandlerException("ignore_errors", args, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	_, end := errorSpan(exc)
	return pytypes.Tuple{pytypes.String(""), pytypes.Int(end)}, nil
}

// replaceErrorsMethod implements the built-in replace handler: '?' for encode
// errors and U+FFFD for decode errors.
func replaceErrorsMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	exc, err := parseHandlerException("replace_errors", args, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	_, end := errorSpan(exc)
	repl := "?"
	if errorKind(exc) == "UnicodeDecodeError" {
		repl = "\uFFFD"
	}
	return pytypes.Tuple{pytypes.String(repl), pytypes.Int(end)}, nil
}

// backslashEscapeRune renders one code point the way backslashreplace does:
// short escapes for tab, newline, carriage return and backslash, printable
// ASCII literally and everything else as \xNN, \uNNNN or \UNNNNNNNN.
func backslashEscapeRune(r rune, shortEscapes bool) string {
	switch r {
	case '\t':
		return `\t`
	case '\n':
		return `\n`
	case '\r':
		return `\r`
	case '\\':
		if shortEscapes {
			return `\\`
		}
		return `\`
	}
	if r >= 0x20 && r < 0x7f {
		return string(r)
	}
	if r < 0x100 {
		return fmt.Sprintf(`\x%02x`, r)
	}
	if r < 0x10000 {
		return fmt.Sprintf(`\u%04x`, r)
	}
	return fmt.Sprintf(`\U%08x`, r)
}

// backslashreplaceErrorsMethod implements the built-in backslashreplace
// handler for encode and decode errors.
func backslashreplaceErrorsMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	exc, err := parseHandlerException("backslashreplace_errors", args, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	start, end := errorSpan(exc)
	var b strings.Builder
	switch errorKind(exc) {
	case "UnicodeDecodeError":
		obj := errorObjectBytes(exc)
		if start < 0 {
			start = 0
		}
		if end > len(obj) {
			end = len(obj)
		}
		if start > end {
			start = end
		}
		for _, c := range obj[start:end] {
			fmt.Fprintf(&b, `\x%02x`, c)
		}
	default:
		obj := errorObjectText(exc)
		runes := []rune(obj)
		if start < 0 {
			start = 0
		}
		if end > len(runes) {
			end = len(runes)
		}
		if start > end {
			start = end
		}
		for _, r := range runes[start:end] {
			b.WriteString(backslashEscapeRune(r, true))
		}
	}
	return pytypes.Tuple{pytypes.String(b.String()), pytypes.Int(end)}, nil
}

// xmlcharrefreplaceErrorsMethod implements the built-in xmlcharrefreplace
// handler for encode errors; it rejects decode errors with CPython's
// TypeError.
func xmlcharrefreplaceErrorsMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	exc, err := parseHandlerException("xmlcharrefreplace_errors", args, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	start, end := errorSpan(exc)
	if errorKind(exc) == "UnicodeDecodeError" {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"don't know how to handle UnicodeDecodeError in error callback")
	}
	var b strings.Builder
	runes := []rune(errorObjectText(exc))
	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start > end {
		start = end
	}
	for _, r := range runes[start:end] {
		fmt.Fprintf(&b, "&#%d;", r)
	}
	return pytypes.Tuple{pytypes.String(b.String()), pytypes.Int(end)}, nil
}

// namereplaceErrorsMethod implements the built-in namereplace handler for
// encode errors, falling back to backslashreplace when the code point has no
// Unicode name.
func namereplaceErrorsMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	exc, err := parseHandlerException("namereplace_errors", args, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	start, end := errorSpan(exc)
	if errorKind(exc) == "UnicodeDecodeError" {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"don't know how to handle UnicodeDecodeError in error callback")
	}
	var b strings.Builder
	runes := []rune(errorObjectText(exc))
	if start < 0 {
		start = 0
	}
	if end > len(runes) {
		end = len(runes)
	}
	if start > end {
		start = end
	}
	for _, r := range runes[start:end] {
		if name, ok := codepointToName(r); ok {
			b.WriteString(`\N{`)
			b.WriteString(name)
			b.WriteString(`}`)
		} else {
			b.WriteString(backslashEscapeRune(r, true))
		}
	}
	return pytypes.Tuple{pytypes.String(b.String()), pytypes.Int(end)}, nil
}

// surrogateescapeMethod implements the built-in surrogateescape handler. On
// encode it maps lone low surrogates U+DC80..U+DCFF back to bytes and raises
// the error for anything else; on decode it maps bytes 0x80..0xFF to
// U+DC80..U+DCFF. gpython's str cannot hold lone surrogates, so decoded bytes
// yield U+FFFD (recorded deviation in the package doc).
func surrogateescapeMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	exc, err := parseHandlerException("surrogateescape", args, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	start, end := errorSpan(exc)
	if errorKind(exc) == "UnicodeDecodeError" {
		obj := errorObjectBytes(exc)
		if start < 0 {
			start = 0
		}
		if end > len(obj) {
			end = len(obj)
		}
		if start > end {
			start = end
		}
		var b strings.Builder
		for _, c := range obj[start:end] {
			if c >= 0x80 {
				b.WriteString("\uFFFD")
			} else {
				b.WriteByte(c)
			}
		}
		return pytypes.Tuple{pytypes.String(b.String()), pytypes.Int(end)}, nil
	}
	runes := []rune(errorObjectText(exc))
	if start < 0 || end > len(runes) || start > end {
		return nil, exc
	}
	out := make([]byte, 0, end-start)
	for _, r := range runes[start:end] {
		if r < 0xDC80 || r > 0xDCFF {
			return nil, exc
		}
		out = append(out, byte(r-0xDC00))
	}
	return pytypes.Tuple{pytypes.Bytes(out), pytypes.Int(end)}, nil
}

// surrogatepassMethod implements the built-in surrogatepass handler. Codec
// implementations that support lone surrogates consult the error handler; in
// gpython a Go string cannot carry one, so non-surrogate errors are re-raised.
func surrogatepassMethod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	exc, err := parseHandlerException("surrogatepass", args, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	start, end := errorSpan(exc)
	if errorKind(exc) == "UnicodeDecodeError" {
		obj := errorObjectBytes(exc)
		if start < 0 {
			start = 0
		}
		if end > len(obj) {
			end = len(obj)
		}
		if start > end {
			start = end
		}
		var b strings.Builder
		for _, c := range obj[start:end] {
			if c >= 0x80 {
				b.WriteString("\uFFFD")
			} else {
				b.WriteByte(c)
			}
		}
		return pytypes.Tuple{pytypes.String(b.String()), pytypes.Int(end)}, nil
	}
	return nil, exc
}
