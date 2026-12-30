// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Bytes objects

package pytypes

import (
	"bytes"
	"fmt"
	"strings"
	"unicode/utf8"
)

var BytesType = ObjectType.NewType("bytes",
	`bytes(iterable_of_ints) -> bytes
bytes(string, encoding[, errors]) -> bytes
bytes(bytes_or_buffer) -> immutable copy of bytes_or_buffer
bytes(int) -> bytes object of size given by the parameter initialized with null bytes
bytes() -> empty bytes object

Construct an immutable array of bytes from:
  - an iterable yielding integers in range(256)
  - a text string encoded using the specified encoding
  - any object implementing the buffer API.
  - an integer`, BytesNew, nil)

type Bytes []byte

// Type of this Bytes object
func (o Bytes) Type() *Type {
	return BytesType
}

// BytesNew
func BytesNew(metatype *Type, args Tuple, kwargs StringDict) (res Object, err error) {
	var x Object
	var encoding Object
	var errors Object
	var New Object
	kwlist := []string{"source", "encoding", "errors"}

	err = ParseTupleAndKeywords(args, kwargs, "|Oss:bytes", kwlist, &x, &encoding, &errors)
	if err != nil {
		return nil, err
	}
	if x == nil {
		if encoding != nil || errors != nil {
			return nil, ExceptionNewf(TypeError, "encoding or errors without sequence argument")
		}
		return Bytes{}, nil
	}

	if s, ok := x.(String); ok {
		// Encode via the codec registry
		if encoding == nil {
			return nil, ExceptionNewf(TypeError, "string argument without an encoding")
		}
		encodingStr := strings.ToLower(string(encoding.(String)))
		if encodingStr == "utf-8" || encodingStr == "utf8" {
			return Bytes([]byte(s)), nil
		}
		// FIXME
		// New = PyUnicode_AsEncodedString(x, encoding, errors)
		// assert(PyBytes_Check(New))
		// return New
		return nil, ExceptionNewf(NotImplementedError, "String decode for %q not implemented", encodingStr)
	}

	// We'd like to call PyObject_Bytes here, but we need to check for an
	// integer argument before deferring to PyBytes_FromObject, something
	// PyObject_Bytes doesn't do.
	var ok bool
	if I, ok := x.(I__bytes__); ok {
		New, err = I.M__bytes__()
		if err != nil {
			return nil, err
		}
	} else if New, ok, err = TypeCall0(x, "__bytes__"); ok {
		if err != nil {
			return nil, err
		}
	} else {
		goto no_bytes_method
	}
	if _, ok = New.(Bytes); !ok {
		return nil, ExceptionNewf(TypeError, "__bytes__ returned non-bytes (type %s)", New.Type().Name)
	}
no_bytes_method:

	// Is it an integer?
	_, isInt := x.(Int)
	_, isBigInt := x.(*BigInt)
	if isInt || isBigInt {
		size, err := MakeGoInt(x)
		if err != nil {
			return nil, err
		}
		if size < 0 {
			return nil, ExceptionNewf(ValueError, "negative count")
		}
		return make(Bytes, size), nil
	}

	// If it's not unicode, there can't be encoding or errors
	if encoding != nil || errors != nil {
		return nil, ExceptionNewf(TypeError, "encoding or errors without a string argument")
	}

	return BytesFromObject(x)
}

// Converts an object into bytes
func BytesFromObject(x Object) (Bytes, error) {
	// Look for special cases
	// FIXME implement converting from any object implementing the buffer API.
	switch z := x.(type) {
	case Bytes:
		// Immutable type so just return what was passed in
		return z, nil
	case String:
		return nil, ExceptionNewf(TypeError, "cannot convert unicode object to bytes")
	}
	// Otherwise iterate through the whatever converting it into ints
	b := Bytes{}
	var loopErr error
	iterErr := Iterate(x, func(item Object) bool {
		var value int
		value, loopErr = IndexInt(item)
		if loopErr != nil {
			return true
		}
		if value < 0 || value >= 256 {
			loopErr = ExceptionNewf(ValueError, "bytes must be in range(0, 256)")
			return true
		}
		b = append(b, byte(value))
		return false
	})
	if iterErr != nil {
		return nil, iterErr
	}
	if loopErr != nil {
		return nil, loopErr
	}
	return b, nil
}

func (a Bytes) M__str__() (Object, error) {
	return a.M__repr__()
}

func (a Bytes) M__repr__() (Object, error) {
	// FIXME combine this with internal/parser/stringescape.go into file in py?
	var out bytes.Buffer
	quote := '\''
	if bytes.IndexByte(a, byte('\'')) >= 0 && !(bytes.IndexByte(a, byte('"')) >= 0) {
		quote = '"'
	}
	out.WriteRune('b')
	out.WriteRune(quote)
	for _, c := range a {
		switch {
		case c < 0x20:
			switch c {
			case '\t':
				out.WriteString(`\t`)
			case '\n':
				out.WriteString(`\n`)
			case '\r':
				out.WriteString(`\r`)
			default:
				fmt.Fprintf(&out, `\x%02x`, c)
			}
		case c < 0x7F:
			if c == '\\' || (quote == '\'' && c == '\'') || (quote == '"' && c == '"') {
				out.WriteRune('\\')
			}
			out.WriteByte(c)
		default:
			fmt.Fprintf(&out, "\\x%02x", c)
		}
	}
	out.WriteRune(quote)
	return String(out.String()), nil
}

// Convert an Object to an Bytes
//
// Returns ok as to whether the conversion worked or not
func convertToBytes(other Object) (Bytes, bool) {
	switch b := other.(type) {
	case Bytes:
		return b, true
	}
	return []byte(nil), false
}

// Rich comparison

func (a Bytes) M__lt__(other Object) (Object, error) {
	if b, ok := convertToBytes(other); ok {
		return NewBool(bytes.Compare(a, b) < 0), nil
	}
	return NotImplemented, nil
}

func (a Bytes) M__le__(other Object) (Object, error) {
	if b, ok := convertToBytes(other); ok {
		return NewBool(bytes.Compare(a, b) <= 0), nil
	}
	return NotImplemented, nil
}

func (a Bytes) M__eq__(other Object) (Object, error) {
	if b, ok := convertToBytes(other); ok {
		return NewBool(bytes.Equal(a, b)), nil
	}
	return NotImplemented, nil
}

func (a Bytes) M__ne__(other Object) (Object, error) {
	if b, ok := convertToBytes(other); ok {
		return NewBool(!bytes.Equal(a, b)), nil
	}
	return NotImplemented, nil
}

func (a Bytes) M__gt__(other Object) (Object, error) {
	if b, ok := convertToBytes(other); ok {
		return NewBool(bytes.Compare(a, b) > 0), nil
	}
	return NotImplemented, nil
}

func (a Bytes) M__ge__(other Object) (Object, error) {
	if b, ok := convertToBytes(other); ok {
		return NewBool(bytes.Compare(a, b) >= 0), nil
	}
	return NotImplemented, nil
}

func (a Bytes) M__add__(other Object) (Object, error) {
	if b, ok := convertToBytes(other); ok {
		o := make([]byte, len(a)+len(b))
		copy(o[:len(a)], a)
		copy(o[len(a):], b)
		return Bytes(o), nil
	}
	return NotImplemented, nil
}

func (a Bytes) M__iadd__(other Object) (Object, error) {
	if b, ok := convertToBytes(other); ok {
		a = append(a, b...)
		return a, nil
	}
	return NotImplemented, nil
}

func (a Bytes) Replace(args Tuple) (Object, error) {
	var (
		pyold Object = None
		pynew Object = None
		pycnt Object = Int(-1)
	)
	err := ParseTuple(args, "yy|i:replace", &pyold, &pynew, &pycnt)
	if err != nil {
		return nil, err
	}

	var (
		old = []byte(pyold.(Bytes))
		new = []byte(pynew.(Bytes))
		cnt = int(pycnt.(Int))
	)

	return Bytes(bytes.Replace([]byte(a), old, new, cnt)), nil
}

// bytesNoKeywordArgs rejects keyword arguments for a bytes method that takes
// none, using CPython 3.15's "bytes.<name>() takes no keyword arguments".
func bytesNoKeywordArgs(name string, kwargs StringDict) error {
	if kwargs.Len() != 0 {
		return ExceptionNewf(TypeError, "bytes.%s() takes no keyword arguments", name)
	}
	return nil
}

// bytesNoArgs rejects keyword arguments and positional arguments for a
// zero-argument bytes method, matching CPython's error wording.
func bytesNoArgs(name string, args Tuple, kwargs StringDict) error {
	if err := bytesNoKeywordArgs(name, kwargs); err != nil {
		return err
	}
	if len(args) != 0 {
		return ExceptionNewf(TypeError, "bytes.%s() takes no arguments (%d given)", name, len(args))
	}
	return nil
}

// bytesArgRange checks positional argument counts using CPython's
// "<name> expected at least/at most N argument(s), got M" wording.
func bytesArgRange(name string, args Tuple, min, max int) error {
	n := len(args)
	if n < min {
		noun := "arguments"
		if min == 1 {
			noun = "argument"
		}
		return ExceptionNewf(TypeError, "%s expected at least %d %s, got %d", name, min, noun, n)
	}
	if n > max {
		noun := "arguments"
		if max == 1 {
			noun = "argument"
		}
		return ExceptionNewf(TypeError, "%s expected at most %d %s, got %d", name, max, noun, n)
	}
	return nil
}

// bytesExactOneArg checks for exactly one positional argument using CPython's
// "bytes.<name>() takes exactly one argument (N given)" wording.
func bytesExactOneArg(name string, args Tuple) error {
	if len(args) != 1 {
		return ExceptionNewf(TypeError, "bytes.%s() takes exactly one argument (%d given)", name, len(args))
	}
	return nil
}

// bytesLikeError returns CPython 3.15's TypeError for an argument that must
// be a bytes-like object. gpython has no bytearray type, so "bytes-like"
// means Bytes only here; this is a recorded deviation until bytearray exists.
func bytesLikeError(obj Object) error {
	return ExceptionNewf(TypeError, "a bytes-like object is required, not '%s'", obj.Type().Name)
}

// requireBytesArg returns obj as Bytes or CPython's bytes-like TypeError.
func requireBytesArg(obj Object) (Bytes, error) {
	if b, ok := obj.(Bytes); ok {
		return b, nil
	}
	return nil, bytesLikeError(obj)
}

// bytesSliceIndex converts an optional start/end slice argument. nil and None
// select def; any __index__ value is accepted. gpython has no full index
// coercion error text for slices, so both are matched to CPython's
// "slice indices must be integers or have an __index__ method" here.
func bytesSliceIndex(obj Object, def int) (int, error) {
	if obj == nil {
		return def, nil
	}
	if _, ok := obj.(NoneType); ok {
		return def, nil
	}
	index, ok := obj.(I__index__)
	if !ok {
		return 0, ExceptionNewf(TypeError, "slice indices must be integers or have an __index__ method")
	}
	v, err := index.M__index__()
	if err != nil {
		return 0, err
	}
	if Int(int(v)) != v {
		return 0, ExceptionNewf(IndexError, "cannot fit %d into an index-sized integer", v)
	}
	return int(v), nil
}

// parseBytesFillArg validates the optional fill byte of center, ljust and
// rjust. nil means the default space byte, and CPython's two TypeError messages
// are reproduced exactly, including the colon only in the length message.
func parseBytesFillArg(name string, obj Object) (byte, error) {
	if obj == nil {
		return ' ', nil
	}
	b, ok := obj.(Bytes)
	if !ok {
		typeName := obj.Type().Name
		if _, isNone := obj.(NoneType); isNone {
			typeName = "None"
		}
		return 0, ExceptionNewf(TypeError, "%s() argument 2 must be a byte string of length 1, not %s", name, typeName)
	}
	if len(b) != 1 {
		return 0, ExceptionNewf(TypeError, "%s(): argument 2 must be a byte string of length 1, not a bytes object of length %d", name, len(b))
	}
	return b[0], nil
}

// isBytesSpace reports whether b is ASCII whitespace, which is the only
// whitespace bytes.split(), bytes.strip() and bytes.fromhex() recognise.
func isBytesSpace(b byte) bool {
	return b == ' ' || (b >= '\t' && b <= '\r')
}

// isAsciiAlpha reports whether b is an ASCII letter, the only kind bytes
// predicates and case methods treat as alphabetic.
func isAsciiAlpha(b byte) bool {
	return (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
}

// isAsciiDigit reports whether b is an ASCII decimal digit.
func isAsciiDigit(b byte) bool {
	return b >= '0' && b <= '9'
}

// bytesSubArg converts the search argument of find, rfind, index, rindex and
// count. CPython 3.15 accepts a bytes-like object or an integer byte value;
// an out-of-range integer raises ValueError("byte must be in range(0, 256)").
func bytesSubArg(obj Object) (Bytes, error) {
	if b, ok := obj.(Bytes); ok {
		return b, nil
	}
	if _, ok := obj.(I__index__); ok {
		n, err := IndexInt(obj)
		if err != nil {
			return nil, err
		}
		if n < 0 || n > 255 {
			return nil, ExceptionNewf(ValueError, "byte must be in range(0, 256)")
		}
		return Bytes{byte(n)}, nil
	}
	return nil, ExceptionNewf(TypeError, "argument should be integer or bytes-like object, not '%s'", obj.Type().Name)
}

// parseBytesSubArgs parses (sub[, start[, end]]) for find, rfind, index,
// rindex and count, returning adjusted bounds and the needle.
func parseBytesSubArgs(name string, a Bytes, args Tuple, kwargs StringDict) (sub Bytes, start, end int, err error) {
	if err = bytesNoKeywordArgs(name, kwargs); err != nil {
		return nil, 0, 0, err
	}
	if err = bytesArgRange(name, args, 1, 3); err != nil {
		return nil, 0, 0, err
	}
	if sub, err = bytesSubArg(args[0]); err != nil {
		return nil, 0, 0, err
	}
	start = 0
	end = len(a)
	if len(args) > 1 {
		if start, err = bytesSliceIndex(args[1], 0); err != nil {
			return nil, 0, 0, err
		}
	}
	if len(args) > 2 {
		if end, err = bytesSliceIndex(args[2], len(a)); err != nil {
			return nil, 0, 0, err
		}
	}
	return sub, start, end, nil
}

// bytesFind returns the lowest index of sub in a[start:end] or -1. The
// CPython ADJUST_INDICES rules are applied through adjustIndices, and an
// empty sub is found at start unless start > end.
func (a Bytes) bytesFind(sub Bytes, start, end int) int {
	start, end = adjustIndices(start, end, len(a))
	if start > end {
		return -1
	}
	hay := a[start:end]
	if len(sub) == 0 {
		return start
	}
	idx := bytes.Index(hay, sub)
	if idx < 0 {
		return -1
	}
	return start + idx
}

// bytesRfind returns the highest index of sub in a[start:end] or -1, with an
// empty sub found at end unless start > end.
func (a Bytes) bytesRfind(sub Bytes, start, end int) int {
	start, end = adjustIndices(start, end, len(a))
	if start > end {
		return -1
	}
	hay := a[start:end]
	if len(sub) == 0 {
		return end
	}
	idx := bytes.LastIndex(hay, sub)
	if idx < 0 {
		return -1
	}
	return start + idx
}

// bytesSplitWhitespace implements bytes.split() with sep=None, splitting on
// runs of ASCII whitespace, ignoring leading/trailing runs around the split
// point and preserving the rest of the input after maxsplit splits.
func bytesSplitWhitespace(a Bytes, maxsplit int) []Bytes {
	n := len(a)
	i := 0
	for i < n && isBytesSpace(a[i]) {
		i++
	}
	if i == n {
		return nil
	}
	if maxsplit == 0 {
		return []Bytes{a[i:]}
	}
	var parts []Bytes
	for {
		j := i
		for j < n && !isBytesSpace(a[j]) {
			j++
		}
		parts = append(parts, a[i:j])
		k := j
		for k < n && isBytesSpace(a[k]) {
			k++
		}
		if maxsplit >= 0 && len(parts) == maxsplit {
			if k < n {
				parts = append(parts, a[k:])
			}
			return parts
		}
		if k == n {
			return parts
		}
		i = k
	}
}

// bytesRsplitWhitespace implements bytes.rsplit() with sep=None, keeping the
// leading whitespace in the unsplit remainder.
func bytesRsplitWhitespace(a Bytes, maxsplit int) []Bytes {
	n := len(a)
	end := n
	for end > 0 && isBytesSpace(a[end-1]) {
		end--
	}
	if end == 0 {
		return nil
	}
	if maxsplit == 0 {
		return []Bytes{a[:end]}
	}
	var rev []Bytes
	i := end
	for {
		j := i
		for j > 0 && !isBytesSpace(a[j-1]) {
			j--
		}
		rev = append(rev, a[j:i])
		k := j
		for k > 0 && isBytesSpace(a[k-1]) {
			k--
		}
		if maxsplit >= 0 && len(rev) == maxsplit {
			if k > 0 {
				rev = append(rev, a[:k])
			}
			break
		}
		if k == 0 {
			break
		}
		i = k
	}
	parts := make([]Bytes, len(rev))
	for idx := range rev {
		parts[idx] = rev[len(rev)-1-idx]
	}
	return parts
}

// bytesSplitSep splits a on an explicit non-empty separator at most maxsplit
// times, from the left or right, preserving empty fields.
func bytesSplitSep(a, sep Bytes, maxsplit int, right bool) []Bytes {
	if maxsplit == 0 {
		return []Bytes{a}
	}
	var parts []Bytes
	remaining := a
	splits := 0
	for maxsplit < 0 || splits < maxsplit {
		idx := bytes.Index(remaining, sep)
		if right {
			idx = bytes.LastIndex(remaining, sep)
		}
		if idx < 0 {
			break
		}
		if right {
			parts = append(parts, remaining[idx+len(sep):])
			remaining = remaining[:idx]
		} else {
			parts = append(parts, remaining[:idx])
			remaining = remaining[idx+len(sep):]
		}
		splits++
	}
	if right {
		parts = append(parts, remaining)
		for i, j := 0, len(parts)-1; i < j; i, j = i+1, j-1 {
			parts[i], parts[j] = parts[j], parts[i]
		}
		return parts
	}
	parts = append(parts, remaining)
	return parts
}

// splitImpl implements bytes.split() and bytes.rsplit().
func (a Bytes) splitImpl(args Tuple, kwargs StringDict, right bool) (Object, error) {
	name := "split"
	if right {
		name = "rsplit"
	}
	var sepObj, maxObj Object
	err := ParseTupleAndKeywords(args, kwargs, "|OO:"+name, []string{"sep", "maxsplit"}, &sepObj, &maxObj)
	if err != nil {
		return nil, err
	}
	maxsplit := -1
	if maxObj != nil {
		maxsplit, err = argToIndex(maxObj)
		if err != nil {
			return nil, err
		}
		if maxsplit < 0 {
			maxsplit = -1
		}
	}
	var sep Bytes
	useWhitespace := false
	switch s := sepObj.(type) {
	case nil, NoneType:
		useWhitespace = true
	case Bytes:
		if len(s) == 0 {
			return nil, ExceptionNewf(ValueError, "empty separator")
		}
		sep = s
	default:
		return nil, bytesLikeError(sepObj)
	}
	var parts []Bytes
	if useWhitespace {
		if right {
			parts = bytesRsplitWhitespace(a, maxsplit)
		} else {
			parts = bytesSplitWhitespace(a, maxsplit)
		}
	} else {
		parts = bytesSplitSep(a, sep, maxsplit, right)
	}
	list := NewListSized(len(parts))
	for i, p := range parts {
		list.Items[i] = p
	}
	return list, nil
}

// bytesHasAffix implements startswith and endswith against a bytes prefix or
// suffix, a tuple of them, or raises CPython's first-arg TypeError. Tuple
// elements are checked lazily, so an early match hides a bad later element
// exactly as CPython does.
func bytesHasAffix(name string, first Object, hay Bytes, suffix bool) (bool, error) {
	matches := func(prefix []byte) bool {
		if suffix {
			return bytes.HasSuffix(hay, prefix)
		}
		return bytes.HasPrefix(hay, prefix)
	}
	switch v := first.(type) {
	case Bytes:
		return matches(v), nil
	case Tuple:
		for _, item := range v {
			b, ok := item.(Bytes)
			if !ok {
				return false, bytesLikeError(item)
			}
			if matches(b) {
				return true, nil
			}
		}
		return false, nil
	default:
		return false, ExceptionNewf(TypeError, "%s first arg must be bytes or a tuple of bytes, not %s", name, first.Type().Name)
	}
}

// bytesAffixImpl implements startswith and endswith with optional start/end
// arguments.
func (a Bytes) bytesAffixImpl(args Tuple, kwargs StringDict, name string, suffix bool) (Object, error) {
	if err := bytesNoKeywordArgs(name, kwargs); err != nil {
		return nil, err
	}
	if err := bytesArgRange(name, args, 1, 3); err != nil {
		return nil, err
	}
	first := args[0]
	// Validate the first argument's kind before the slice indices, as CPython
	// reports a bad prefix type before a bad start/end.
	switch first.(type) {
	case Bytes, Tuple:
	default:
		return nil, ExceptionNewf(TypeError, "%s first arg must be bytes or a tuple of bytes, not %s", name, first.Type().Name)
	}
	start := 0
	end := len(a)
	var err error
	if len(args) > 1 {
		if start, err = bytesSliceIndex(args[1], 0); err != nil {
			return nil, err
		}
	}
	if len(args) > 2 {
		if end, err = bytesSliceIndex(args[2], len(a)); err != nil {
			return nil, err
		}
	}
	start, end = adjustIndices(start, end, len(a))
	if start > end {
		return False, nil
	}
	ok, err := bytesHasAffix(name, first, a[start:end], suffix)
	if err != nil {
		return nil, err
	}
	return NewBool(ok), nil
}

// bytesStripImpl implements strip, lstrip and rstrip for bytes. The default
// (and None) strips ASCII whitespace; an explicit bytes argument strips any
// byte it contains, and an empty argument strips nothing.
func (a Bytes) bytesStripImpl(args Tuple, kwargs StringDict, name string, left, right bool) (Object, error) {
	if err := bytesNoKeywordArgs(name, kwargs); err != nil {
		return nil, err
	}
	if err := bytesArgRange(name, args, 0, 1); err != nil {
		return nil, err
	}
	var inSet [256]bool
	if len(args) == 0 {
		for i := 0; i < 256; i++ {
			if isBytesSpace(byte(i)) {
				inSet[i] = true
			}
		}
	} else if _, ok := args[0].(NoneType); ok {
		for i := 0; i < 256; i++ {
			if isBytesSpace(byte(i)) {
				inSet[i] = true
			}
		}
	} else {
		chars, err := requireBytesArg(args[0])
		if err != nil {
			return nil, err
		}
		for _, c := range chars {
			inSet[c] = true
		}
	}
	start, end := 0, len(a)
	if left {
		for start < end && inSet[a[start]] {
			start++
		}
	}
	if right {
		for end > start && inSet[a[end-1]] {
			end--
		}
	}
	return a[start:end], nil
}

// Capitalize returns a copy of a with its first ASCII letter uppercased and
// the remaining ASCII letters lowercased. Non-ASCII bytes are unchanged,
// matching CPython 3.15 bytes.capitalize().
func (a Bytes) Capitalize() (Object, error) {
	out := make(Bytes, len(a))
	copy(out, a)
	if len(out) == 0 {
		return out, nil
	}
	if out[0] >= 'a' && out[0] <= 'z' {
		out[0] -= 'a' - 'A'
	}
	for i := 1; i < len(out); i++ {
		if out[i] >= 'A' && out[i] <= 'Z' {
			out[i] += 'a' - 'A'
		}
	}
	return out, nil
}

// Center returns a centered in a field of width bytes using fill (default
// space), matching CPython 3.15 bytes.center(), including its padding
// distribution and its rejection of keyword arguments.
func (a Bytes) Center(args Tuple, kwargs StringDict) (Object, error) {
	if err := bytesNoKeywordArgs("center", kwargs); err != nil {
		return nil, err
	}
	if err := bytesArgRange("center", args, 1, 2); err != nil {
		return nil, err
	}
	width, err := argToIndex(args[0])
	if err != nil {
		return nil, err
	}
	var fillObj Object
	if len(args) > 1 {
		fillObj = args[1]
	}
	fill, err := parseBytesFillArg("center", fillObj)
	if err != nil {
		return nil, err
	}
	if width <= len(a) {
		return a, nil
	}
	marg := width - len(a)
	left := marg/2 + (marg & width & 1)
	right := marg - left
	out := make(Bytes, 0, width)
	for i := 0; i < left; i++ {
		out = append(out, fill)
	}
	out = append(out, a...)
	for i := 0; i < right; i++ {
		out = append(out, fill)
	}
	return out, nil
}

// Count returns the number of non-overlapping occurrences of sub in
// a[start:end], matching CPython 3.15 bytes.count(). sub may be a bytes-like
// object or an integer byte value, and start/end accept None and __index__.
func (a Bytes) Count(args Tuple, kwargs StringDict) (Object, error) {
	sub, start, end, err := parseBytesSubArgs("count", a, args, kwargs)
	if err != nil {
		return nil, err
	}
	start, end = adjustIndices(start, end, len(a))
	if start > end {
		return Int(0), nil
	}
	hay := a[start:end]
	if len(sub) == 0 {
		return Int(len(hay) + 1), nil
	}
	count := 0
	for {
		idx := bytes.Index(hay, sub)
		if idx < 0 {
			break
		}
		count++
		hay = hay[idx+len(sub):]
	}
	return Int(count), nil
}

// Decode decodes a into a str. CPython 3.15 delegates to the codec registry;
// gpython has no codecs module yet, so this implements UTF-8 (default), ASCII
// and latin-1/iso-8859-1 directly and raises LookupError("unknown encoding:
// <name>") for everything else. The strict, replace and ignore handlers are
// honoured; the handler name is resolved lazily on the first invalid byte
// like CPython, unlike str.encode which validates eagerly. FIXME phase 53
// (codecs and encodings): replace with the codec registry once _codecs exists.
func (a Bytes) Decode(args Tuple, kwargs StringDict) (Object, error) {
	var encObj, errObj Object
	err := ParseTupleAndKeywords(args, kwargs, "|OO:decode", []string{"encoding", "errors"}, &encObj, &errObj)
	if err != nil {
		return nil, err
	}
	encodingName := "utf-8"
	if encObj != nil {
		s, ok := encObj.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "decode() argument 'encoding' must be str, not %s", encObj.Type().Name)
		}
		encodingName = string(s)
	}
	errorsHandler := "strict"
	if errObj != nil {
		s, ok := errObj.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "decode() argument 'errors' must be str, not %s", errObj.Type().Name)
		}
		errorsHandler = string(s)
	}
	codec, err := ResolveEncodingName(encodingName)
	if err != nil {
		return nil, err
	}
	// handler is resolved on the first decoding error so that an unknown
	// handler name is ignored for input that decodes cleanly, as in CPython.
	handler := ""
	resolveHandler := func() (string, error) {
		if handler == "" {
			h, err := ResolveErrorHandlerName(errorsHandler)
			if err != nil {
				return "", err
			}
			handler = h
		}
		return handler, nil
	}
	switch codec {
	case "latin-1":
		runes := make([]rune, len(a))
		for i, b := range a {
			runes[i] = rune(b)
		}
		return String(string(runes)), nil
	case "ascii":
		var out strings.Builder
		for i := 0; i < len(a); i++ {
			b := a[i]
			if b < 0x80 {
				out.WriteByte(b)
				continue
			}
			h, err := resolveHandler()
			if err != nil {
				return nil, err
			}
			if h == "strict" {
				return nil, ExceptionNewf(UnicodeDecodeError,
					"'ascii' codec can't decode byte 0x%02x in position %d: ordinal not in range(128)", b, i)
			}
			if h == "replace" {
				out.WriteString("\uFFFD")
			}
		}
		return String(out.String()), nil
	}
	// UTF-8: validate sequences by hand so the error reason matches CPython
	// (invalid start byte / invalid continuation byte / unexpected end of
	// data) and replace/ignore consume the maximal invalid subpart.
	var out strings.Builder
	for i := 0; i < len(a); {
		c := a[i]
		if c < 0x80 {
			out.WriteByte(c)
			i++
			continue
		}
		var size int
		switch {
		case c >= 0xC2 && c <= 0xDF:
			size = 2
		case c >= 0xE0 && c <= 0xEF:
			size = 3
		case c >= 0xF0 && c <= 0xF4:
			size = 4
		default:
			h, err := resolveHandler()
			if err != nil {
				return nil, err
			}
			if h == "strict" {
				return nil, ExceptionNewf(UnicodeDecodeError,
					"'utf-8' codec can't decode byte 0x%02x in position %d: invalid start byte", c, i)
			}
			if h == "replace" {
				out.WriteString("\uFFFD")
			}
			i++
			continue
		}
		valid := true
		span := 0
		reason := "invalid continuation byte"
		for j := 1; j < size; j++ {
			if i+j >= len(a) {
				valid = false
				span = len(a) - i
				reason = "unexpected end of data"
				break
			}
			b := a[i+j]
			ok := b >= 0x80 && b <= 0xBF
			if ok && j == 1 {
				switch c {
				case 0xE0:
					ok = b >= 0xA0
				case 0xED:
					ok = b <= 0x9F
				case 0xF0:
					ok = b >= 0x90
				case 0xF4:
					ok = b <= 0x8F
				}
			}
			if !ok {
				valid = false
				span = j
				break
			}
		}
		if !valid {
			h, err := resolveHandler()
			if err != nil {
				return nil, err
			}
			if h == "strict" {
				if span == 1 {
					return nil, ExceptionNewf(UnicodeDecodeError,
						"'utf-8' codec can't decode byte 0x%02x in position %d: %s", c, i, reason)
				}
				return nil, ExceptionNewf(UnicodeDecodeError,
					"'utf-8' codec can't decode bytes in position %d-%d: %s", i, i+span-1, reason)
			}
			if h == "replace" {
				out.WriteString("\uFFFD")
			}
			i += span
			continue
		}
		r, _ := utf8.DecodeRune(a[i : i+size])
		out.WriteRune(r)
		i += size
	}
	return String(out.String()), nil
}

// Endswith returns whether a[start:end] ends with suffix, where suffix is a
// bytes-like object or a tuple of them; start and end accept None and
// __index__. It matches CPython 3.15 bytes.endswith().
func (a Bytes) Endswith(args Tuple, kwargs StringDict) (Object, error) {
	return a.bytesAffixImpl(args, kwargs, "endswith", true)
}

// Expandtabs replaces tab bytes with spaces to the next multiple of tabsize
// (default 8), resetting the column at \n and \r, matching CPython 3.15
// bytes.expandtabs(). A tabsize of zero or less removes tabs.
func (a Bytes) Expandtabs(args Tuple, kwargs StringDict) (Object, error) {
	var tabObj Object
	err := ParseTupleAndKeywords(args, kwargs, "|O:expandtabs", []string{"tabsize"}, &tabObj)
	if err != nil {
		return nil, err
	}
	tabsize := 8
	if tabObj != nil {
		tabsize, err = argToIndex(tabObj)
		if err != nil {
			return nil, err
		}
	}
	var out Bytes
	col := 0
	for _, b := range a {
		switch b {
		case '\t':
			if tabsize > 0 {
				n := tabsize - col%tabsize
				for i := 0; i < n; i++ {
					out = append(out, ' ')
				}
				col += n
			}
		case '\n', '\r':
			out = append(out, b)
			col = 0
		default:
			out = append(out, b)
			col++
		}
	}
	return out, nil
}

// Find returns the lowest index of sub in a[start:end], or -1, matching
// CPython 3.15 bytes.find(). sub may be a bytes-like object or an integer
// byte value.
func (a Bytes) Find(args Tuple, kwargs StringDict) (Object, error) {
	sub, start, end, err := parseBytesSubArgs("find", a, args, kwargs)
	if err != nil {
		return nil, err
	}
	return Int(a.bytesFind(sub, start, end)), nil
}

// bytesFromhex implements bytes.fromhex(string): it skips ASCII whitespace
// between byte pairs and rejects odd digit counts and non-hex characters
// with CPython 3.15's exact ValueError messages. Accepts str or bytes-like.
func bytesFromhex(args Tuple, kwargs StringDict) (Object, error) {
	if err := bytesNoKeywordArgs("fromhex", kwargs); err != nil {
		return nil, err
	}
	if err := bytesExactOneArg("fromhex", args); err != nil {
		return nil, err
	}
	var seq []rune
	switch v := args[0].(type) {
	case String:
		seq = []rune(string(v))
	case Bytes:
		seq = make([]rune, len(v))
		for i, b := range v {
			seq[i] = rune(b)
		}
	default:
		return nil, ExceptionNewf(TypeError, "fromhex() argument must be str or bytes-like, not %s", args[0].Type().Name)
	}
	hexVal := func(r rune) (byte, bool) {
		switch {
		case r >= '0' && r <= '9':
			return byte(r - '0'), true
		case r >= 'a' && r <= 'f':
			return byte(r - 'a' + 10), true
		case r >= 'A' && r <= 'F':
			return byte(r - 'A' + 10), true
		}
		return 0, false
	}
	// Read byte pairs in order, allowing ASCII whitespace only between pairs.
	// A bad first nibble reports its own position; a missing or bad second
	// nibble reports the even-digit message only at end of input, otherwise
	// CPython's second-pass non-hexadecimal error at that position.
	out := make(Bytes, 0, len(seq)/2)
	i := 0
	for {
		for i < len(seq) && seq[i] < 128 && isBytesSpace(byte(seq[i])) {
			i++
		}
		if i >= len(seq) {
			break
		}
		hi, ok := hexVal(seq[i])
		if !ok {
			return nil, ExceptionNewf(ValueError, "non-hexadecimal number found in fromhex() arg at position %d", i)
		}
		if i+1 >= len(seq) {
			return nil, ExceptionNewf(ValueError, "fromhex() arg must contain an even number of hexadecimal digits")
		}
		lo, ok := hexVal(seq[i+1])
		if !ok {
			return nil, ExceptionNewf(ValueError, "non-hexadecimal number found in fromhex() arg at position %d", i+1)
		}
		out = append(out, hi<<4|lo)
		i += 2
	}
	return out, nil
}

// Hex returns the lowercase hexadecimal representation of a as a str,
// matching CPython 3.15 bytes.hex(sep=”, bytes_per_sep=1). A supplied sep
// must be a single ASCII character (str or bytes) and is inserted every
// bytes_per_sep bytes, counted from the right when positive and from the
// left when negative. Default (unpassed) sep inserts nothing; an explicitly
// empty sep raises ValueError("sep must be length 1.").
func (a Bytes) Hex(args Tuple, kwargs StringDict) (Object, error) {
	var sepObj, bpsObj Object
	err := ParseTupleAndKeywords(args, kwargs, "|OO:hex", []string{"sep", "bytes_per_sep"}, &sepObj, &bpsObj)
	if err != nil {
		return nil, err
	}
	sepSet := sepObj != nil
	var sepVal byte
	if sepSet {
		switch s := sepObj.(type) {
		case String:
			runes := []rune(string(s))
			if len(runes) != 1 {
				return nil, ExceptionNewf(ValueError, "sep must be length 1.")
			}
			if runes[0] >= 128 {
				return nil, ExceptionNewf(ValueError, "sep must be ASCII.")
			}
			sepVal = byte(runes[0])
		case Bytes:
			if len(s) != 1 {
				return nil, ExceptionNewf(ValueError, "sep must be length 1.")
			}
			if s[0] >= 128 {
				return nil, ExceptionNewf(ValueError, "sep must be ASCII.")
			}
			sepVal = s[0]
		default:
			switch sepObj.(type) {
			case Int, *BigInt, Bool, Float, NoneType:
				return nil, ExceptionNewf(TypeError, "object of type '%s' has no len()", sepObj.Type().Name)
			default:
				return nil, ExceptionNewf(TypeError, "sep must be str or bytes.")
			}
		}
	}
	bps := 1
	if bpsObj != nil {
		bps, err = argToIndex(bpsObj)
		if err != nil {
			return nil, err
		}
	}
	const hexDigits = "0123456789abcdef"
	n := len(a)
	var out strings.Builder
	out.Grow(n * 2)
	step := bps
	if step < 0 {
		step = -step
	}
	for i, c := range a {
		if i > 0 && sepSet && step != 0 {
			if bps > 0 {
				if (n-i)%step == 0 {
					out.WriteByte(sepVal)
				}
			} else if i%step == 0 {
				out.WriteByte(sepVal)
			}
		}
		out.WriteByte(hexDigits[c>>4])
		out.WriteByte(hexDigits[c&0x0f])
	}
	return String(out.String()), nil
}

// Index returns the lowest index of sub in a[start:end] or raises
// ValueError("subsection not found"), matching CPython 3.15 bytes.index().
func (a Bytes) Index(args Tuple, kwargs StringDict) (Object, error) {
	sub, start, end, err := parseBytesSubArgs("index", a, args, kwargs)
	if err != nil {
		return nil, err
	}
	idx := a.bytesFind(sub, start, end)
	if idx < 0 {
		return nil, ExceptionNewf(ValueError, "subsection not found")
	}
	return Int(idx), nil
}

// Isalnum reports whether a is non-empty and every byte is an ASCII letter
// or digit. The empty bytes is False, matching CPython 3.15 bytes.isalnum().
func (a Bytes) Isalnum() (Object, error) {
	if len(a) == 0 {
		return False, nil
	}
	for _, b := range a {
		if !isAsciiAlpha(b) && !isAsciiDigit(b) {
			return False, nil
		}
	}
	return True, nil
}

// Isalpha reports whether a is non-empty and every byte is an ASCII letter;
// the empty bytes is False, matching CPython 3.15 bytes.isalpha().
func (a Bytes) Isalpha() (Object, error) {
	if len(a) == 0 {
		return False, nil
	}
	for _, b := range a {
		if !isAsciiAlpha(b) {
			return False, nil
		}
	}
	return True, nil
}

// Isascii reports whether every byte of a is ASCII; the empty bytes is True,
// matching CPython 3.15 bytes.isascii().
func (a Bytes) Isascii() (Object, error) {
	for _, b := range a {
		if b >= 128 {
			return False, nil
		}
	}
	return True, nil
}

// Isdigit reports whether a is non-empty and every byte is an ASCII decimal
// digit; the empty bytes is False, matching CPython 3.15 bytes.isdigit().
func (a Bytes) Isdigit() (Object, error) {
	if len(a) == 0 {
		return False, nil
	}
	for _, b := range a {
		if !isAsciiDigit(b) {
			return False, nil
		}
	}
	return True, nil
}

// Islower reports whether a contains at least one ASCII lowercase letter and
// no ASCII uppercase letter. Non-ASCII bytes are ignored as uncased, matching
// CPython 3.15 bytes.islower().
func (a Bytes) Islower() (Object, error) {
	hasLower := false
	for _, b := range a {
		if b >= 'A' && b <= 'Z' {
			return False, nil
		}
		if b >= 'a' && b <= 'z' {
			hasLower = true
		}
	}
	return NewBool(hasLower), nil
}

// Isspace reports whether a is non-empty and every byte is ASCII whitespace,
// matching CPython 3.15 bytes.isspace(). Non-ASCII whitespace such as \xa0 is
// not accepted.
func (a Bytes) Isspace() (Object, error) {
	if len(a) == 0 {
		return False, nil
	}
	for _, b := range a {
		if !isBytesSpace(b) {
			return False, nil
		}
	}
	return True, nil
}

// Istitle reports whether a is titlecased: at least one ASCII letter and
// uppercase letters only at the start of words, matching CPython 3.15
// bytes.istitle(). Non-ASCII bytes act as uncased word separators.
func (a Bytes) Istitle() (Object, error) {
	prevCased := false
	hasCased := false
	for _, b := range a {
		switch {
		case b >= 'A' && b <= 'Z':
			if prevCased {
				return False, nil
			}
			prevCased = true
			hasCased = true
		case b >= 'a' && b <= 'z':
			if !prevCased {
				return False, nil
			}
			prevCased = true
			hasCased = true
		default:
			prevCased = false
		}
	}
	return NewBool(hasCased), nil
}

// Isupper reports whether a contains at least one ASCII uppercase letter and
// no ASCII lowercase letter. Non-ASCII bytes are ignored as uncased, matching
// CPython 3.15 bytes.isupper().
func (a Bytes) Isupper() (Object, error) {
	hasUpper := false
	for _, b := range a {
		if b >= 'a' && b <= 'z' {
			return False, nil
		}
		if b >= 'A' && b <= 'Z' {
			hasUpper = true
		}
	}
	return NewBool(hasUpper), nil
}

// Join returns the concatenation of the bytes-like items of iterable,
// separated by a. It accepts any iterable, raises CPython 3.15's
// "sequence item N: expected a bytes-like object, <type> found" for a
// non-bytes item, and rejects keyword arguments.
func (a Bytes) Join(args Tuple, kwargs StringDict) (Object, error) {
	if err := bytesNoKeywordArgs("join", kwargs); err != nil {
		return nil, err
	}
	if err := bytesExactOneArg("join", args); err != nil {
		return nil, err
	}
	iterable, err := Iter(args[0])
	if err != nil {
		return nil, ExceptionNewf(TypeError, "can only join an iterable")
	}
	out := Bytes{}
	index := 0
	for {
		item, err := Next(iterable)
		if err == StopIteration {
			break
		}
		if err != nil {
			return nil, err
		}
		b, ok := item.(Bytes)
		if !ok {
			return nil, ExceptionNewf(TypeError, "sequence item %d: expected a bytes-like object, %s found", index, item.Type().Name)
		}
		if index > 0 {
			out = append(out, a...)
		}
		out = append(out, b...)
		index++
	}
	return out, nil
}

// Ljust returns a left-justified in a field of width bytes padded on the
// right with fill (default space), matching CPython 3.15 bytes.ljust().
func (a Bytes) Ljust(args Tuple, kwargs StringDict) (Object, error) {
	if err := bytesNoKeywordArgs("ljust", kwargs); err != nil {
		return nil, err
	}
	if err := bytesArgRange("ljust", args, 1, 2); err != nil {
		return nil, err
	}
	width, err := argToIndex(args[0])
	if err != nil {
		return nil, err
	}
	var fillObj Object
	if len(args) > 1 {
		fillObj = args[1]
	}
	fill, err := parseBytesFillArg("ljust", fillObj)
	if err != nil {
		return nil, err
	}
	if width <= len(a) {
		return a, nil
	}
	out := make(Bytes, 0, width)
	out = append(out, a...)
	for i := len(a); i < width; i++ {
		out = append(out, fill)
	}
	return out, nil
}

// Lower returns a copy of a with ASCII uppercase letters lowercased,
// leaving every non-ASCII byte unchanged, matching CPython 3.15 bytes.lower().
func (a Bytes) Lower() (Object, error) {
	out := make(Bytes, len(a))
	for i, b := range a {
		if b >= 'A' && b <= 'Z' {
			b += 'a' - 'A'
		}
		out[i] = b
	}
	return out, nil
}

// Lstrip returns a without leading bytes in chars (default ASCII whitespace),
// matching CPython 3.15 bytes.lstrip().
func (a Bytes) Lstrip(args Tuple, kwargs StringDict) (Object, error) {
	return a.bytesStripImpl(args, kwargs, "lstrip", true, false)
}

// bytesMaketrans implements bytes.maketrans(from, to): it returns a 256-byte
// translation table mapping each byte of from to the corresponding byte of to
// and every other byte to itself. CPython 3.15's exact argument-count, type
// and length-mismatch messages are reproduced.
func bytesMaketrans(args Tuple, kwargs StringDict) (Object, error) {
	if err := bytesNoKeywordArgs("maketrans", kwargs); err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, ExceptionNewf(TypeError, "maketrans expected 2 arguments, got %d", len(args))
	}
	from, err := requireBytesArg(args[0])
	if err != nil {
		return nil, err
	}
	to, err := requireBytesArg(args[1])
	if err != nil {
		return nil, err
	}
	if len(from) != len(to) {
		return nil, ExceptionNewf(ValueError, "maketrans arguments must have same length")
	}
	table := make(Bytes, 256)
	for i := range table {
		table[i] = byte(i)
	}
	for i := range from {
		table[from[i]] = to[i]
	}
	return table, nil
}

// Partition splits a at the first occurrence of sep into a 3-tuple (before,
// sep, after); if sep is absent it returns (a, b"", b""). An empty separator
// raises ValueError("empty separator"), matching CPython 3.15
// bytes.partition().
func (a Bytes) Partition(args Tuple, kwargs StringDict) (Object, error) {
	if err := bytesNoKeywordArgs("partition", kwargs); err != nil {
		return nil, err
	}
	if err := bytesExactOneArg("partition", args); err != nil {
		return nil, err
	}
	sep, err := requireBytesArg(args[0])
	if err != nil {
		return nil, err
	}
	if len(sep) == 0 {
		return nil, ExceptionNewf(ValueError, "empty separator")
	}
	idx := bytes.Index(a, sep)
	if idx < 0 {
		return Tuple{a, Bytes{}, Bytes{}}, nil
	}
	return Tuple{a[:idx], sep, a[idx+len(sep):]}, nil
}

// Removeprefix returns a without prefix if a starts with it, matching
// CPython 3.15 bytes.removeprefix(). prefix must be bytes-like.
func (a Bytes) Removeprefix(args Tuple, kwargs StringDict) (Object, error) {
	if err := bytesNoKeywordArgs("removeprefix", kwargs); err != nil {
		return nil, err
	}
	if err := bytesExactOneArg("removeprefix", args); err != nil {
		return nil, err
	}
	prefix, err := requireBytesArg(args[0])
	if err != nil {
		return nil, err
	}
	if bytes.HasPrefix(a, prefix) {
		return a[len(prefix):], nil
	}
	return a, nil
}

// Removesuffix returns a without suffix if a ends with it, matching CPython
// 3.15 bytes.removesuffix(). suffix must be bytes-like.
func (a Bytes) Removesuffix(args Tuple, kwargs StringDict) (Object, error) {
	if err := bytesNoKeywordArgs("removesuffix", kwargs); err != nil {
		return nil, err
	}
	if err := bytesExactOneArg("removesuffix", args); err != nil {
		return nil, err
	}
	suffix, err := requireBytesArg(args[0])
	if err != nil {
		return nil, err
	}
	if bytes.HasSuffix(a, suffix) {
		return a[:len(a)-len(suffix)], nil
	}
	return a, nil
}

// Rfind returns the highest index of sub in a[start:end], or -1, matching
// CPython 3.15 bytes.rfind(). sub may be a bytes-like object or an integer
// byte value.
func (a Bytes) Rfind(args Tuple, kwargs StringDict) (Object, error) {
	sub, start, end, err := parseBytesSubArgs("rfind", a, args, kwargs)
	if err != nil {
		return nil, err
	}
	return Int(a.bytesRfind(sub, start, end)), nil
}

// Rindex returns the highest index of sub in a[start:end] or raises
// ValueError("subsection not found"), matching CPython 3.15 bytes.rindex().
func (a Bytes) Rindex(args Tuple, kwargs StringDict) (Object, error) {
	sub, start, end, err := parseBytesSubArgs("rindex", a, args, kwargs)
	if err != nil {
		return nil, err
	}
	idx := a.bytesRfind(sub, start, end)
	if idx < 0 {
		return nil, ExceptionNewf(ValueError, "subsection not found")
	}
	return Int(idx), nil
}

// Rjust returns a right-justified in a field of width bytes padded on the
// left with fill (default space), matching CPython 3.15 bytes.rjust().
func (a Bytes) Rjust(args Tuple, kwargs StringDict) (Object, error) {
	if err := bytesNoKeywordArgs("rjust", kwargs); err != nil {
		return nil, err
	}
	if err := bytesArgRange("rjust", args, 1, 2); err != nil {
		return nil, err
	}
	width, err := argToIndex(args[0])
	if err != nil {
		return nil, err
	}
	var fillObj Object
	if len(args) > 1 {
		fillObj = args[1]
	}
	fill, err := parseBytesFillArg("rjust", fillObj)
	if err != nil {
		return nil, err
	}
	if width <= len(a) {
		return a, nil
	}
	out := make(Bytes, 0, width)
	for i := len(a); i < width; i++ {
		out = append(out, fill)
	}
	out = append(out, a...)
	return out, nil
}

// Rpartition splits a at the last occurrence of sep into (before, sep,
// after); if sep is absent it returns (b"", b"", a). An empty separator
// raises ValueError("empty separator"), matching CPython 3.15
// bytes.rpartition().
func (a Bytes) Rpartition(args Tuple, kwargs StringDict) (Object, error) {
	if err := bytesNoKeywordArgs("rpartition", kwargs); err != nil {
		return nil, err
	}
	if err := bytesExactOneArg("rpartition", args); err != nil {
		return nil, err
	}
	sep, err := requireBytesArg(args[0])
	if err != nil {
		return nil, err
	}
	if len(sep) == 0 {
		return nil, ExceptionNewf(ValueError, "empty separator")
	}
	idx := bytes.LastIndex(a, sep)
	if idx < 0 {
		return Tuple{Bytes{}, Bytes{}, a}, nil
	}
	return Tuple{a[:idx], sep, a[idx+len(sep):]}, nil
}

// Rsplit splits a from the right on sep (default ASCII whitespace runs), at
// most maxsplit times, matching CPython 3.15 bytes.rsplit(). With an explicit
// separator empty fields are kept and an empty separator raises
// ValueError("empty separator").
func (a Bytes) Rsplit(args Tuple, kwargs StringDict) (Object, error) {
	return a.splitImpl(args, kwargs, true)
}

// Rstrip returns a without trailing bytes in chars (default ASCII whitespace),
// matching CPython 3.15 bytes.rstrip().
func (a Bytes) Rstrip(args Tuple, kwargs StringDict) (Object, error) {
	return a.bytesStripImpl(args, kwargs, "rstrip", false, true)
}

// Split splits a on sep (default ASCII whitespace runs), at most maxsplit
// times, matching CPython 3.15 bytes.split(). With an explicit separator
// empty fields are kept and an empty separator raises
// ValueError("empty separator").
func (a Bytes) Split(args Tuple, kwargs StringDict) (Object, error) {
	return a.splitImpl(args, kwargs, false)
}

// Splitlines splits a at the ASCII line boundaries \r, \n and \r\n, keeping
// the endings when keepends is true, matching CPython 3.15
// bytes.splitlines(). Unlike str.splitlines it does not split on \v, \f,
// \x1c, \x1d, \x1e, \x85 or the Unicode line separators.
func (a Bytes) Splitlines(args Tuple, kwargs StringDict) (Object, error) {
	var keepObj Object
	err := ParseTupleAndKeywords(args, kwargs, "|O:splitlines", []string{"keepends"}, &keepObj)
	if err != nil {
		return nil, err
	}
	keepends := false
	if keepObj != nil {
		b, err := MakeBool(keepObj)
		if err != nil {
			return nil, err
		}
		keepends = b == True
	}
	var lines []Bytes
	start := 0
	for i := 0; i < len(a); {
		var next int
		switch a[i] {
		case '\r':
			if i+1 < len(a) && a[i+1] == '\n' {
				next = i + 2
			} else {
				next = i + 1
			}
		case '\n':
			next = i + 1
		default:
			i++
			continue
		}
		contentEnd := i
		if keepends {
			contentEnd = next
		}
		lines = append(lines, a[start:contentEnd])
		start = next
		i = next
	}
	if start < len(a) {
		lines = append(lines, a[start:])
	}
	list := NewListSized(len(lines))
	for i, line := range lines {
		list.Items[i] = line
	}
	return list, nil
}

// Startswith returns whether a[start:end] starts with prefix, where prefix is
// a bytes-like object or a tuple of them; start and end accept None and
// __index__. It matches CPython 3.15 bytes.startswith().
func (a Bytes) Startswith(args Tuple, kwargs StringDict) (Object, error) {
	return a.bytesAffixImpl(args, kwargs, "startswith", false)
}

// Strip returns a without leading and trailing bytes in chars (default ASCII
// whitespace), matching CPython 3.15 bytes.strip().
func (a Bytes) Strip(args Tuple, kwargs StringDict) (Object, error) {
	return a.bytesStripImpl(args, kwargs, "strip", true, true)
}

// Swapcase returns a copy of a with ASCII uppercase letters lowercased and
// ASCII lowercase letters uppercased; non-ASCII bytes are unchanged,
// matching CPython 3.15 bytes.swapcase().
func (a Bytes) Swapcase() (Object, error) {
	out := make(Bytes, len(a))
	for i, b := range a {
		switch {
		case b >= 'a' && b <= 'z':
			b -= 'a' - 'A'
		case b >= 'A' && b <= 'Z':
			b += 'a' - 'A'
		}
		out[i] = b
	}
	return out, nil
}

// Title returns a titlecased copy of a: the first ASCII letter after a
// non-letter is uppercased and subsequent ASCII letters are lowercased,
// matching CPython 3.15 bytes.title(). Non-ASCII bytes count as non-letters.
func (a Bytes) Title() (Object, error) {
	out := make(Bytes, len(a))
	prevCased := false
	for i, b := range a {
		if prevCased {
			if b >= 'A' && b <= 'Z' {
				b += 'a' - 'A'
			}
		} else if b >= 'a' && b <= 'z' {
			b -= 'a' - 'A'
		}
		out[i] = b
		prevCased = (b >= 'A' && b <= 'Z') || (b >= 'a' && b <= 'z')
	}
	return out, nil
}

// Translate returns a copy of a mapped through table, a 256-byte translation
// table, optionally deleting the bytes in delete. It matches CPython 3.15
// bytes.translate(): a table of the wrong length raises
// ValueError("translation table must be 256 characters long"), a non-bytes
// table or delete raises the bytes-like TypeError, and delete may be given
// positionally or as a keyword while table is positional-only.
func (a Bytes) Translate(args Tuple, kwargs StringDict) (Object, error) {
	if len(args) == 0 {
		return nil, ExceptionNewf(TypeError, "translate() takes at least 1 positional argument (0 given)")
	}
	if len(args)+kwargs.Len() > 2 {
		return nil, ExceptionNewf(TypeError, "translate() takes at most 2 arguments (%d given)", len(args)+kwargs.Len())
	}
	for _, item := range kwargs.Items() {
		if item.Key != "delete" {
			return nil, ExceptionNewf(TypeError, "translate() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	tableObj := args[0]
	table, ok := tableObj.(Bytes)
	if !ok {
		return nil, bytesLikeError(tableObj)
	}
	if len(table) != 256 {
		return nil, ExceptionNewf(ValueError, "translation table must be 256 characters long")
	}
	var deleteObj Object
	if len(args) > 1 {
		deleteObj = args[1]
	}
	if v, ok := kwargs.Get("delete"); ok {
		if deleteObj != nil {
			return nil, ExceptionNewf(TypeError, "translate() got multiple values for argument 'delete'")
		}
		deleteObj = v
	}
	var delSet [256]bool
	if deleteObj != nil {
		del, ok := deleteObj.(Bytes)
		if !ok {
			return nil, bytesLikeError(deleteObj)
		}
		for _, c := range del {
			delSet[c] = true
		}
	}
	out := make(Bytes, 0, len(a))
	for _, c := range a {
		if !delSet[c] {
			out = append(out, table[c])
		}
	}
	return out, nil
}

// Upper returns a copy of a with ASCII lowercase letters uppercased,
// leaving every non-ASCII byte unchanged, matching CPython 3.15 bytes.upper().
func (a Bytes) Upper() (Object, error) {
	out := make(Bytes, len(a))
	for i, b := range a {
		if b >= 'a' && b <= 'z' {
			b -= 'a' - 'A'
		}
		out[i] = b
	}
	return out, nil
}

// Zfill returns a left-padded with zero bytes to width bytes. A leading '+'
// or '-' byte stays before the zeros, matching CPython 3.15 bytes.zfill().
func (a Bytes) Zfill(args Tuple, kwargs StringDict) (Object, error) {
	if err := bytesNoKeywordArgs("zfill", kwargs); err != nil {
		return nil, err
	}
	if err := bytesExactOneArg("zfill", args); err != nil {
		return nil, err
	}
	width, err := argToIndex(args[0])
	if err != nil {
		return nil, err
	}
	if width <= len(a) {
		return a, nil
	}
	pad := width - len(a)
	if len(a) > 0 && (a[0] == '+' || a[0] == '-') {
		out := make(Bytes, 0, width)
		out = append(out, a[0])
		for i := 0; i < pad; i++ {
			out = append(out, '0')
		}
		out = append(out, a[1:]...)
		return out, nil
	}
	out := make(Bytes, 0, width)
	for i := 0; i < pad; i++ {
		out = append(out, '0')
	}
	out = append(out, a...)
	return out, nil
}

// Check interface is satisfied
var (
	_ richComparison = (Bytes)(nil)
	_ I__add__       = (Bytes)(nil)
	_ I__iadd__      = (Bytes)(nil)
)

// bytesNoArgMethod builds a registered bytes method that takes no arguments.
func bytesNoArgMethod(name string, fn func(Bytes) (Object, error)) *Method {
	return MustNewMethod(name, func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		if err := bytesNoArgs(name, args, kwargs); err != nil {
			return nil, err
		}
		return fn(self.(Bytes))
	}, 0, name+"() -> bytes")
}

func init() {
	BytesType.Dict.Set("replace", MustNewMethod("replace", func(self Object, args Tuple) (Object, error) {
		return self.(Bytes).Replace(args)
	}, 0, `replace(self, old, new, count=-1) -> return a copy with all occurrences of substring old replaced by new.

  count
    Maximum number of occurrences to replace.
    -1 (the default value) means replace all occurrences.

If the optional argument count is given, only the first count occurrences are
replaced.`))

	BytesType.Dict.Set("capitalize", bytesNoArgMethod("capitalize", func(a Bytes) (Object, error) {
		return a.Capitalize()
	}))

	BytesType.Dict.Set("center", MustNewMethod("center", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Center(args, kwargs)
	}, 0, `center(width[, fillbyte]) -> bytes
Return a centered copy of the bytes in a field of the given width.`))

	BytesType.Dict.Set("count", MustNewMethod("count", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Count(args, kwargs)
	}, 0, `count(sub[, start[, end]]) -> int
Return the number of non-overlapping occurrences of sub in bytes[start:end].`))

	BytesType.Dict.Set("decode", MustNewMethod("decode", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Decode(args, kwargs)
	}, 0, `decode(encoding='utf-8', errors='strict') -> str
Decode the bytes using the given encoding. Only utf-8, ascii and latin-1 are
implemented until the codecs module exists (phase 53).`))

	BytesType.Dict.Set("endswith", MustNewMethod("endswith", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Endswith(args, kwargs)
	}, 0, `endswith(suffix[, start[, end]]) -> bool
Return True if the bytes end with the given suffix.`))

	BytesType.Dict.Set("expandtabs", MustNewMethod("expandtabs", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Expandtabs(args, kwargs)
	}, 0, `expandtabs(tabsize=8) -> bytes
Return a copy of the bytes where tab characters are expanded using spaces.`))

	BytesType.Dict.Set("find", MustNewMethod("find", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Find(args, kwargs)
	}, 0, `find(sub[, start[, end]]) -> int
Return the lowest index in the bytes where sub is found, or -1.`))

	BytesType.Dict.Set("fromhex", MustNewMethod("fromhex", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return bytesFromhex(args, kwargs)
	}, METH_STATIC, `fromhex(string) -> bytes
Create bytes from a hexadecimal string, allowing ASCII whitespace between
byte pairs.`))

	BytesType.Dict.Set("hex", MustNewMethod("hex", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Hex(args, kwargs)
	}, 0, `hex([sep[, bytes_per_sep]]) -> str
Return a lowercase hexadecimal string of the bytes, optionally separated.`))

	BytesType.Dict.Set("index", MustNewMethod("index", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Index(args, kwargs)
	}, 0, `index(sub[, start[, end]]) -> int
Return the lowest index where sub is found. Raise ValueError if not found.`))

	BytesType.Dict.Set("isalnum", bytesNoArgMethod("isalnum", func(a Bytes) (Object, error) {
		return a.Isalnum()
	}))

	BytesType.Dict.Set("isalpha", bytesNoArgMethod("isalpha", func(a Bytes) (Object, error) {
		return a.Isalpha()
	}))

	BytesType.Dict.Set("isascii", bytesNoArgMethod("isascii", func(a Bytes) (Object, error) {
		return a.Isascii()
	}))

	BytesType.Dict.Set("isdigit", bytesNoArgMethod("isdigit", func(a Bytes) (Object, error) {
		return a.Isdigit()
	}))

	BytesType.Dict.Set("islower", bytesNoArgMethod("islower", func(a Bytes) (Object, error) {
		return a.Islower()
	}))

	BytesType.Dict.Set("isspace", bytesNoArgMethod("isspace", func(a Bytes) (Object, error) {
		return a.Isspace()
	}))

	BytesType.Dict.Set("istitle", bytesNoArgMethod("istitle", func(a Bytes) (Object, error) {
		return a.Istitle()
	}))

	BytesType.Dict.Set("isupper", bytesNoArgMethod("isupper", func(a Bytes) (Object, error) {
		return a.Isupper()
	}))

	BytesType.Dict.Set("join", MustNewMethod("join", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Join(args, kwargs)
	}, 0, `join(iterable_of_bytes) -> bytes
Concatenate an iterable of bytes-like objects with a separator.`))

	BytesType.Dict.Set("ljust", MustNewMethod("ljust", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Ljust(args, kwargs)
	}, 0, `ljust(width[, fillbyte]) -> bytes
Return a left-justified copy of the bytes in a field of the given width.`))

	BytesType.Dict.Set("lower", bytesNoArgMethod("lower", func(a Bytes) (Object, error) {
		return a.Lower()
	}))

	BytesType.Dict.Set("lstrip", MustNewMethod("lstrip", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Lstrip(args, kwargs)
	}, 0, `lstrip([chars]) -> bytes
Return a copy of the bytes with leading bytes in chars removed.`))

	BytesType.Dict.Set("maketrans", MustNewMethod("maketrans", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return bytesMaketrans(args, kwargs)
	}, METH_STATIC, `maketrans(from, to) -> bytes
Return a 256-byte translation table for bytes.translate().`))

	BytesType.Dict.Set("partition", MustNewMethod("partition", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Partition(args, kwargs)
	}, 0, `partition(sep) -> (left, sep, right)
Search for sep and return the part before it, sep itself and the part after.`))

	BytesType.Dict.Set("removeprefix", MustNewMethod("removeprefix", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Removeprefix(args, kwargs)
	}, 0, `removeprefix(prefix) -> bytes
Return a copy with the given prefix bytes removed if present.`))

	BytesType.Dict.Set("removesuffix", MustNewMethod("removesuffix", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Removesuffix(args, kwargs)
	}, 0, `removesuffix(suffix) -> bytes
Return a copy with the given suffix bytes removed if present.`))

	BytesType.Dict.Set("rfind", MustNewMethod("rfind", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Rfind(args, kwargs)
	}, 0, `rfind(sub[, start[, end]]) -> int
Return the highest index in the bytes where sub is found, or -1.`))

	BytesType.Dict.Set("rindex", MustNewMethod("rindex", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Rindex(args, kwargs)
	}, 0, `rindex(sub[, start[, end]]) -> int
Return the highest index where sub is found. Raise ValueError if not found.`))

	BytesType.Dict.Set("rjust", MustNewMethod("rjust", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Rjust(args, kwargs)
	}, 0, `rjust(width[, fillbyte]) -> bytes
Return a right-justified copy of the bytes in a field of the given width.`))

	BytesType.Dict.Set("rpartition", MustNewMethod("rpartition", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Rpartition(args, kwargs)
	}, 0, `rpartition(sep) -> (left, sep, right)
Search for the last occurrence of sep and return the three parts.`))

	BytesType.Dict.Set("rsplit", MustNewMethod("rsplit", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Rsplit(args, kwargs)
	}, 0, `rsplit(sep=None, maxsplit=-1) -> list of bytes
Return a list of the words in the bytes, splitting from the right.`))

	BytesType.Dict.Set("rstrip", MustNewMethod("rstrip", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Rstrip(args, kwargs)
	}, 0, `rstrip([chars]) -> bytes
Return a copy of the bytes with trailing bytes in chars removed.`))

	BytesType.Dict.Set("split", MustNewMethod("split", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Split(args, kwargs)
	}, 0, `split(sep=None, maxsplit=-1) -> list of bytes
Return a list of the words in the bytes, splitting on sep or ASCII whitespace.`))

	BytesType.Dict.Set("splitlines", MustNewMethod("splitlines", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Splitlines(args, kwargs)
	}, 0, `splitlines(keepends=False) -> list of bytes
Return a list of the lines in the bytes, breaking at ASCII line boundaries.`))

	BytesType.Dict.Set("startswith", MustNewMethod("startswith", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Startswith(args, kwargs)
	}, 0, `startswith(prefix[, start[, end]]) -> bool
Return True if the bytes start with the given prefix.`))

	BytesType.Dict.Set("strip", MustNewMethod("strip", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Strip(args, kwargs)
	}, 0, `strip([chars]) -> bytes
Return a copy of the bytes with leading and trailing bytes in chars removed.`))

	BytesType.Dict.Set("swapcase", bytesNoArgMethod("swapcase", func(a Bytes) (Object, error) {
		return a.Swapcase()
	}))

	BytesType.Dict.Set("title", bytesNoArgMethod("title", func(a Bytes) (Object, error) {
		return a.Title()
	}))

	BytesType.Dict.Set("translate", MustNewMethod("translate", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Translate(args, kwargs)
	}, 0, `translate(table, /, delete=b'') -> bytes
Return a copy with each byte mapped through a 256-byte table and optional
delete bytes removed.`))

	BytesType.Dict.Set("upper", bytesNoArgMethod("upper", func(a Bytes) (Object, error) {
		return a.Upper()
	}))

	BytesType.Dict.Set("zfill", MustNewMethod("zfill", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(Bytes).Zfill(args, kwargs)
	}, 0, `zfill(width) -> bytes
Pad a numeric byte string with zeros on the left to the given width.`))
}
