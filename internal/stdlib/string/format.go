// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _string.formatter_parser and _string.formatter_field_name_split
// implementations, ported from CPython 3.15's Objects/stringlib/unicode_format.h
// (MarkupIterator, parse_field, FieldNameIterator and field_name_split).

package string

import (
	"unicode"

	"github.com/go-python/gpython/internal/pytypes"
)

// formatterIteratorType is the type of objects returned by formatter_parser.
var formatterIteratorType = pytypes.NewTypeInModule("formatteriterator", "builtins", "formatter iterator")

// fieldNameIteratorType is the type of objects returned by
// formatter_field_name_split as its second tuple item.
var fieldNameIteratorType = pytypes.NewTypeInModule("fieldnameiterator", "builtins", "field name iterator")

// formatterIterator walks a format string, returning one parsed chunk per
// next() call.
type formatterIterator struct {
	runes []rune
	pos   int
}

// Type returns the formatteriterator type.
func (it *formatterIterator) Type() *pytypes.Type { return formatterIteratorType }

// M__iter__ returns the iterator itself.
func (it *formatterIterator) M__iter__() (pytypes.Object, error) { return it, nil }

// substring is a [start, end) rune range of text with a valid flag matching
// CPython's SubString with str == NULL when false.
type substring struct {
	runes []rune
	start int
	end   int
	valid bool
}

// object converts the substring to a Python str, or None when invalid.
func (s substring) object() pytypes.Object {
	if !s.valid {
		return pytypes.None
	}
	return pytypes.String(string(s.runes[s.start:s.end]))
}

// objectOrEmpty converts the substring to a Python str, returning "" when
// invalid.
func (s substring) objectOrEmpty() pytypes.Object {
	if !s.valid {
		return pytypes.String("")
	}
	return s.object()
}

// formatterParser implements _string.formatter_parser(format_string).
func formatterParser(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_string.formatter_parser() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_string.formatter_parser() takes exactly one argument (%d given)", len(args))
	}
	s, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"expected str, got %s", args[0].Type().Name)
	}
	return &formatterIterator{runes: []rune(string(s))}, nil
}

// parseField parses one {field!conv:spec} after the opening brace, advancing
// pos past the closing brace. It mirrors CPython's parse_field.
func parseField(runes []rune, pos *int, fieldName, formatSpec *substring, conversion *rune, needsExpanding *bool) error {
	n := len(runes)
	*conversion = 0
	c := rune(0)
	fieldName.runes = runes
	fieldName.valid = true
	fieldName.start = *pos
	for *pos < n {
		c = runes[*pos]
		*pos++
		switch c {
		case '{':
			return pytypes.ExceptionNewf(pytypes.ValueError, "unexpected '{' in field name")
		case '[':
			for *pos < n {
				if runes[*pos] == ']' {
					break
				}
				*pos++
			}
			continue
		case '}':
		case ':':
		case '!':
		default:
			continue
		}
		break
	}
	fieldName.end = *pos - 1
	if c == '!' || c == ':' {
		if c == '!' {
			if *pos >= n {
				return pytypes.ExceptionNewf(pytypes.ValueError,
					"end of string while looking for conversion specifier")
			}
			*conversion = runes[*pos]
			*pos++
			if *pos < n {
				c = runes[*pos]
				*pos++
				if c == '}' {
					return nil
				}
				if c != ':' {
					return pytypes.ExceptionNewf(pytypes.ValueError,
						"expected ':' after conversion specifier")
				}
			}
		}
		formatSpec.runes = runes
		formatSpec.valid = true
		formatSpec.start = *pos
		count := 1
		for *pos < n {
			c = runes[*pos]
			*pos++
			switch c {
			case '{':
				*needsExpanding = true
				count++
			case '}':
				count--
				if count == 0 {
					formatSpec.end = *pos - 1
					return nil
				}
			}
		}
		return pytypes.ExceptionNewf(pytypes.ValueError, "unmatched '{' in format spec")
	}
	if c != '}' {
		return pytypes.ExceptionNewf(pytypes.ValueError, "expected '}' before end of string")
	}
	return nil
}

// M__next__ parses and returns the next (literal, field_name, format_spec,
// conversion) tuple or raises StopIteration.
func (it *formatterIterator) M__next__() (pytypes.Object, error) {
	runes := it.runes
	n := len(runes)
	literal := substring{}
	fieldName := substring{}
	formatSpec := substring{}
	conversion := rune(0)
	needsExpanding := false
	fieldPresent := false
	if it.pos >= n {
		return nil, pytypes.StopIteration
	}
	start := it.pos
	var c rune
	markupFollows := false
	for it.pos < n {
		c = runes[it.pos]
		it.pos++
		if c == '{' || c == '}' {
			markupFollows = true
			break
		}
	}
	atEnd := it.pos >= n
	length := it.pos - start
	if c == '}' && (atEnd || runes[it.pos] != '}') {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"Single '}' encountered in format string")
	}
	if atEnd && c == '{' {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"Single '{' encountered in format string")
	}
	if !atEnd {
		if c == runes[it.pos] {
			it.pos++
			markupFollows = false
		} else {
			length--
		}
	}
	literal = substring{runes: runes, start: start, end: start + length, valid: true}
	if !markupFollows {
		return pytypes.Tuple{literal.object(), pytypes.None, pytypes.None, pytypes.None}, nil
	}
	fieldPresent = true
	if err := parseField(runes, &it.pos, &fieldName, &formatSpec, &conversion, &needsExpanding); err != nil {
		return nil, err
	}
	var conversionObj pytypes.Object = pytypes.None
	if conversion != 0 {
		conversionObj = pytypes.String(string(conversion))
	}
	var formatSpecObj pytypes.Object
	if fieldPresent {
		formatSpecObj = formatSpec.objectOrEmpty()
	} else {
		formatSpecObj = formatSpec.object()
	}
	return pytypes.Tuple{literal.object(), fieldName.object(), formatSpecObj, conversionObj}, nil
}

// numericValue returns the decimal digit value of r, or -1 when r is not a
// Unicode decimal digit. It mirrors CPython's Py_UNICODE_TODECIMAL in
// get_integer.
func numericValue(r rune) int {
	if r >= '0' && r <= '9' {
		return int(r - '0')
	}
	if !unicode.Is(unicode.Nd, r) {
		return -1
	}
	for _, rng := range unicode.Nd.R16 {
		if uint32(r) >= uint32(rng.Lo) && uint32(r) <= uint32(rng.Hi) {
			return int((uint32(r) - uint32(rng.Lo)) % 10)
		}
	}
	for _, rng := range unicode.Nd.R32 {
		if uint32(r) >= rng.Lo && uint32(r) <= rng.Hi {
			return int((uint32(r) - rng.Lo) % 10)
		}
	}
	return -1
}

// getInteger parses a decimal integer substring the way CPython's
// get_integer does: an empty or non-decimal run returns -1 with ok false, and
// overflow returns the ValueError "Too many decimal digits in format string".
func getInteger(runes []rune, start, end int) (int, bool, error) {
	if start >= end {
		return -1, false, nil
	}
	acc := 0
	maxInt := int(^uint(0) >> 1)
	for i := start; i < end; i++ {
		d := numericValue(runes[i])
		if d < 0 {
			return -1, false, nil
		}
		if acc > (maxInt-d)/10 {
			return -1, false, pytypes.ExceptionNewf(pytypes.ValueError,
				"Too many decimal digits in format string")
		}
		acc = acc*10 + d
	}
	return acc, true, nil
}

// fieldNameIterator walks the attribute and item accesses after the first
// part of a format field name.
type fieldNameIterator struct {
	runes []rune
	index int
	end   int
}

// Type returns the fieldnameiterator type.
func (it *fieldNameIterator) Type() *pytypes.Type { return fieldNameIteratorType }

// M__iter__ returns the iterator itself.
func (it *fieldNameIterator) M__iter__() (pytypes.Object, error) { return it, nil }

// attrName reads an attribute name up to the next '.' or '['.
func (it *fieldNameIterator) attrName() (start, end int) {
	start = it.index
	for it.index < it.end {
		c := it.runes[it.index]
		it.index++
		if c == '[' || c == '.' {
			it.index--
			break
		}
	}
	return start, it.index
}

// itemName reads an item name up to ']' and returns its bounds and integer
// index when the text is a plain decimal integer.
func (it *fieldNameIterator) itemName() (start, end, idx int, err error) {
	start = it.index
	bracketSeen := false
	for it.index < it.end {
		c := it.runes[it.index]
		it.index++
		if c == ']' {
			bracketSeen = true
			break
		}
	}
	if !bracketSeen {
		return 0, 0, -1, pytypes.ExceptionNewf(pytypes.ValueError,
			"Missing ']' in format string")
	}
	end = it.index - 1
	idx, ok, err := getInteger(it.runes, start, end)
	if err != nil {
		return 0, 0, -1, err
	}
	if !ok {
		idx = -1
	}
	return start, end, idx, nil
}

// M__next__ returns the next (is_attribute, value) pair or raises
// StopIteration.
func (it *fieldNameIterator) M__next__() (pytypes.Object, error) {
	if it.index >= it.end {
		return nil, pytypes.StopIteration
	}
	c := it.runes[it.index]
	it.index++
	isAttr := false
	idx := -1
	var start, end int
	var err error
	switch c {
	case '.':
		isAttr = true
		start, end = it.attrName()
	case '[':
		start, end, idx, err = it.itemName()
		if err != nil {
			return nil, err
		}
	default:
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"Only '.' or '[' may follow ']' in format field specifier")
	}
	if start == end {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"Empty attribute in format string")
	}
	var value pytypes.Object
	if idx != -1 {
		value = pytypes.Int(idx)
	} else {
		value = pytypes.String(string(it.runes[start:end]))
	}
	return pytypes.Tuple{pytypes.NewBool(isAttr), value}, nil
}

// formatterFieldNameSplit implements
// _string.formatter_field_name_split(field_name).
func formatterFieldNameSplit(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_string.formatter_field_name_split() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_string.formatter_field_name_split() takes exactly one argument (%d given)", len(args))
	}
	s, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"expected str, got %s", args[0].Type().Name)
	}
	runes := []rune(string(s))
	i := 0
	for i < len(runes) {
		c := runes[i]
		i++
		if c == '[' || c == '.' {
			i--
			break
		}
	}
	idx, isInt, err := getInteger(runes, 0, i)
	if err != nil {
		return nil, err
	}
	var first pytypes.Object
	if isInt {
		first = pytypes.Int(idx)
	} else {
		first = pytypes.String(string(runes[0:i]))
	}
	rest := &fieldNameIterator{runes: runes, index: i, end: len(runes)}
	return pytypes.Tuple{first, rest}, nil
}
