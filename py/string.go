// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// String objects
//
// Note that string objects in Python are arrays of unicode
// characters.  However we are using the native Go string which is
// UTF-8 encoded.  This makes very little difference most of the time,
// but care is needed when indexing, slicing or iterating through
// strings.

package py

import (
	"bytes"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type String string

var StringType = ObjectType.NewType("str",
	`str(object='') -> str
str(bytes_or_buffer[, encoding[, errors]]) -> str

Create a new string object from the given object. If encoding or
errors is specified, then the object must expose a data buffer
that will be decoded using the given encoding and error handler.
Otherwise, returns the result of object.__str__() (if defined)
or repr(object).
encoding defaults to sys.getdefaultencoding().
errors defaults to 'strict'.`, StrNew, nil)

// StringEscape escapes a string for repr when ascii is false, or the way
// ascii() escapes its argument when ascii is true: printable ASCII (including
// the quotes of a repr) is kept and every non-ASCII or non-printable character
// becomes a \x, \u or \U escape.
func StringEscape(a String, ascii bool) string {
	s := string(a)
	var out bytes.Buffer
	quote := '\''
	if strings.ContainsRune(s, '\'') && !strings.ContainsRune(s, '"') {
		quote = '"'
	}
	if !ascii {
		out.WriteRune(quote)
	}
	for _, c := range s {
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
		case !ascii && c < 0x7F:
			if c == '\\' || (quote == '\'' && c == '\'') || (quote == '"' && c == '"') {
				out.WriteRune('\\')
			}
			out.WriteRune(c)
		case c < 0x100:
			if ascii {
				// !a and ascii() escape every non-ASCII character, but
				// keep printable ASCII (including the quotes of a repr).
				if c < 0x80 && strconv.IsPrint(c) {
					out.WriteRune(c)
				} else {
					fmt.Fprintf(&out, "\\x%02x", c)
				}
			} else if strconv.IsPrint(c) {
				out.WriteRune(c)
			} else {
				fmt.Fprintf(&out, "\\x%02x", c)
			}
		case c < 0x10000:
			if !ascii && strconv.IsPrint(c) {
				out.WriteRune(c)
			} else {
				fmt.Fprintf(&out, "\\u%04x", c)
			}
		default:
			if !ascii && strconv.IsPrint(c) {
				out.WriteRune(c)
			} else {
				fmt.Fprintf(&out, "\\U%08x", c)
			}
		}
	}
	if !ascii {
		out.WriteRune(quote)
	}
	return out.String()
}

// standard golang strings.Fields doesn't have a 'first N' argument
func fieldsN(s string, n int) []string {
	out := []string{}
	cur := []rune{}
	for _, c := range s {
		//until we have covered the first N elements, multiple white-spaces are 'merged'
		if n < 0 || len(out) < n {
			if unicode.IsSpace(c) {
				if len(cur) > 0 {
					out = append(out, string(cur))
					cur = []rune{}
				}
			} else {
				cur = append(cur, c)
			}
			//until we see the next letter, after collecting the first N fields, continue to merge whitespaces
		} else if len(out) == n && len(cur) == 0 {
			if !unicode.IsSpace(c) {
				cur = append(cur, c)
			}
			//now that enough words have been collected, just copy into the last element
		} else {
			cur = append(cur, c)
		}
	}
	if len(cur) > 0 {
		out = append(out, string(cur))
	}
	return out
}

func init() {
	StringType.Dict.Set("endswith", MustNewMethod("endswith", func(self Object, args Tuple) (Object, error) {
		selfStr := string(self.(String))
		suffix := []string{}
		if len(args) > 0 {
			if s, ok := args[0].(String); ok {
				suffix = append(suffix, string(s))
			} else if s, ok := args[0].(Tuple); ok {
				for _, t := range s {
					if v, ok := t.(String); ok {
						suffix = append(suffix, string(v))
					}
				}
			} else {
				return nil, ExceptionNewf(TypeError, "endswith first arg must be str, unicode, or tuple, not %s", args[0].Type())
			}
		} else {
			return nil, ExceptionNewf(TypeError, "endswith() takes at least 1 argument (0 given)")
		}
		for _, s := range suffix {
			if strings.HasSuffix(selfStr, s) {
				return Bool(true), nil
			}
		}
		return Bool(false), nil
	}, 0, "endswith(suffix[, start[, end]]) -> bool"))

	StringType.Dict.Set("count", MustNewMethod("count", func(self Object, args Tuple) (Object, error) {
		return self.(String).Count(args)
	}, 0, `count(sub[, start[, end]]) -> int
Return the number of non-overlapping occurrences of substring sub in
string S[start:end].  Optional arguments start and end are
interpreted as in slice notation.`))

	StringType.Dict.Set("find", MustNewMethod("find", func(self Object, args Tuple) (Object, error) {
		return self.(String).find(args)
	}, 0, `find(...)
S.find(sub[, start[, end]]) -> int

Return the lowest index in S where substring sub is found,
such that sub is contained within S[start:end].  Optional
arguments start and end are interpreted as in slice notation.

Return -1 on failure.`))

	StringType.Dict.Set("replace", MustNewMethod("replace", func(self Object, args Tuple) (Object, error) {
		return self.(String).Replace(args)
	}, 0, `replace(self, old, new, count=-1) -> return a copy with all occurrences of substring old replaced by new.

  count
    Maximum number of occurrences to replace.
    -1 (the default value) means replace all occurrences.

If the optional argument count is given, only the first count occurrences are
replaced.`))

	StringType.Dict.Set("split", MustNewMethod("split", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Split(args, kwargs)
	}, 0, "split(sub) -> split string with sub."))

	StringType.Dict.Set("startswith", MustNewMethod("startswith", func(self Object, args Tuple) (Object, error) {
		selfStr := string(self.(String))
		prefix := []string{}
		if len(args) > 0 {
			if s, ok := args[0].(String); ok {
				prefix = append(prefix, string(s))
			} else if s, ok := args[0].(Tuple); ok {
				for _, t := range s {
					if v, ok := t.(String); ok {
						prefix = append(prefix, string(v))
					}
				}
			} else {
				return nil, ExceptionNewf(TypeError, "startswith first arg must be str, unicode, or tuple, not %s", args[0].Type())
			}
		} else {
			return nil, ExceptionNewf(TypeError, "startswith() takes at least 1 argument (0 given)")
		}
		if len(args) > 1 {
			if s, ok := args[1].(Int); ok {
				selfStr = selfStr[s:]
			}
		}

		for _, s := range prefix {
			if strings.HasPrefix(selfStr, s) {
				return Bool(true), nil
			}
		}
		return Bool(false), nil
	}, 0, "startswith(prefix[, start[, end]]) -> bool"))

	StringType.Dict.Set("strip", MustNewMethod("strip", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Strip(args)
	}, 0, "strip(chars) -> replace chars from begining and end of string"))

	StringType.Dict.Set("rstrip", MustNewMethod("rstrip", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).RStrip(args)
	}, 0, "rstrip(chars) -> replace chars from end of string"))

	StringType.Dict.Set("lstrip", MustNewMethod("lstrip", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).LStrip(args)
	}, 0, "lstrip(chars) -> replace chars from begining of string"))

	StringType.Dict.Set("upper", MustNewMethod("upper", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Upper()
	}, 0, "upper() -> a copy of the string converted to uppercase"))

	StringType.Dict.Set("lower", MustNewMethod("lower", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Lower()
	}, 0, "lower() -> a copy of the string converted to lowercase"))

	StringType.Dict.Set("join", MustNewMethod("join", func(self Object, args Tuple) (Object, error) {
		return self.(String).Join(args)
	}, 0, "join(iterable) -> return a string which is the concatenation of the strings in iterable"))
}

// Type of this object
func (s String) Type() *Type {
	return StringType
}

// StrNew
func StrNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	var (
		sObj     Object = String("")
		encoding Object
		errors   Object
	)
	// FIXME ignoring encoding and errors
	err := ParseTupleAndKeywords(args, kwargs, "|OOO:str", []string{"bytes_or_buffer", "encoding", "errors"}, &sObj, &encoding, &errors)
	if err != nil {
		return nil, err
	}
	// FIXME ignoring encoding
	// FIXME ignoring buffer protocol
	return Str(sObj)
}

// Intern s possibly returning a reference to an already interned string
func (s String) Intern() String {
	// fmt.Printf("FIXME interning %q\n", s)
	return s
}

func (a String) M__str__() (Object, error) {
	return a, nil
}

func (a String) M__repr__() (Object, error) {
	out := StringEscape(a, false)
	return String(out), nil
}

func (s String) M__bool__() (Object, error) {
	return NewBool(len(s) > 0), nil
}

// len returns length of the string in unicode characters
func (s String) len() int {
	return utf8.RuneCountInString(string(s))
}

func (s String) M__len__() (Object, error) {
	return Int(s.len()), nil
}

func (a String) M__add__(other Object) (Object, error) {
	if b, ok := other.(String); ok {
		return a + b, nil
	}
	return NotImplemented, nil
}

func (a String) M__radd__(other Object) (Object, error) {
	if b, ok := other.(String); ok {
		return b + a, nil
	}
	return NotImplemented, nil
}

func (a String) M__iadd__(other Object) (Object, error) {
	return a.M__add__(other)
}

func (a String) M__mul__(other Object) (Object, error) {
	if b, ok := convertToInt(other); ok {
		if b < 0 {
			b = 0
		}
		var out bytes.Buffer
		for i := 0; i < int(b); i++ {
			out.WriteString(string(a))
		}
		return String(out.String()), nil
	}
	return NotImplemented, nil
}

func (a String) M__rmul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

func (a String) M__imul__(other Object) (Object, error) {
	return a.M__mul__(other)
}

// Convert an Object to an String
//
// Returns ok as to whether the conversion worked or not
func convertToString(other Object) (String, bool) {
	switch b := other.(type) {
	case String:
		return b, true
	}
	return "", false
}

// Rich comparison

func (a String) M__lt__(other Object) (Object, error) {
	if b, ok := convertToString(other); ok {
		return NewBool(a < b), nil
	}
	return NotImplemented, nil
}

func (a String) M__le__(other Object) (Object, error) {
	if b, ok := convertToString(other); ok {
		return NewBool(a <= b), nil
	}
	return NotImplemented, nil
}

func (a String) M__eq__(other Object) (Object, error) {
	if b, ok := convertToString(other); ok {
		return NewBool(a == b), nil
	}
	return NotImplemented, nil
}

func (a String) M__ne__(other Object) (Object, error) {
	if b, ok := convertToString(other); ok {
		return NewBool(a != b), nil
	}
	return NotImplemented, nil
}

func (a String) M__gt__(other Object) (Object, error) {
	if b, ok := convertToString(other); ok {
		return NewBool(a > b), nil
	}
	return NotImplemented, nil
}

func (a String) M__ge__(other Object) (Object, error) {
	if b, ok := convertToString(other); ok {
		return NewBool(a >= b), nil
	}
	return NotImplemented, nil
}

// % operator

/*
4.7.2. printf-style String Formatting

Note The formatting operations described here exhibit a variety of
quirks that lead to a number of common errors (such as failing to
display tuples and dictionaries correctly). Using the newer
str.format() interface helps avoid these errors, and also provides a
generally more powerful, flexible and extensible approach to
formatting text.

String objects have one unique built-in operation: the % operator
(modulo). This is also known as the string formatting or interpolation
operator. Given format % values (where format is a string), %
conversion specifications in format are replaced with zero or more
elements of values. The effect is similar to using the sprintf() in
the C language.

If format requires a single argument, values may be a single non-tuple
object. [5] Otherwise, values must be a tuple with exactly the number
of items specified by the format string, or a single mapping object
(for example, a dictionary).

A conversion specifier contains two or more characters and has the
following components, which must occur in this order:

The '%' character, which marks the start of the specifier.

Mapping key (optional), consisting of a parenthesised sequence of
characters (for example, (somename)).

Conversion flags (optional), which affect the result of some
conversion types.

Minimum field width (optional). If specified as an '*' (asterisk), the
actual width is read from the next element of the tuple in values, and
the object to convert comes after the minimum field width and optional
precision.

Precision (optional), given as a '.' (dot) followed by the
precision. If specified as '*' (an asterisk), the actual precision is
read from the next element of the tuple in values, and the value to
convert comes after the precision.

Length modifier (optional).

Conversion type.

When the right argument is a dictionary (or other mapping type), then
the formats in the string must include a parenthesised mapping key
into that dictionary inserted immediately after the '%' character. The
mapping key selects the value to be formatted from the mapping. For
example:

>>>
>>> print('%(language)s has %(number)03d quote types.' %
...       {'language': "Python", "number": 2})
Python has 002 quote types.

In this case no * specifiers may occur in a format (since they require
a sequential parameter list).

The conversion flag characters are:

Flag	Meaning
'#'	The value conversion will use the “alternate form” (where defined below).
'0'	The conversion will be zero padded for numeric values.
'-'	The converted value is left adjusted (overrides the '0' conversion if both are given).
' '	(a space) A blank should be left before a positive number (or empty string) produced by a signed conversion.
'+'	A sign character ('+' or '-') will precede the conversion (overrides a “space” flag).

A length modifier (h, l, or L) may be present, but is ignored as it is
not necessary for Python – so e.g. %ld is identical to %d.

The conversion types are:

Conversion	Meaning	Notes
'd'	Signed integer decimal.
'i'	Signed integer decimal.
'o'	Signed octal value.	(1)
'u'	Obsolete type – it is identical to 'd'.	(7)
'x'	Signed hexadecimal (lowercase).	(2)
'X'	Signed hexadecimal (uppercase).	(2)
'e'	Floating point exponential format (lowercase).	(3)
'E'	Floating point exponential format (uppercase).	(3)
'f'	Floating point decimal format.	(3)
'F'	Floating point decimal format.	(3)
'g'	Floating point format. Uses lowercase exponential format if exponent is less than -4 or not less than precision, decimal format otherwise.	(4)
'G'	Floating point format. Uses uppercase exponential format if exponent is less than -4 or not less than precision, decimal format otherwise.	(4)
'c'	Single character (accepts integer or single character string).
'r'	String (converts any Python object using repr()).	(5)
's'	String (converts any Python object using str()).	(5)
'a'	String (converts any Python object using ascii()).	(5)
'%'	No argument is converted, results in a '%' character in the result.
Notes:

The alternate form causes a leading zero ('0') to be inserted between
left-hand padding and the formatting of the number if the leading
character of the result is not already a zero.

The alternate form causes a leading '0x' or '0X' (depending on whether
the 'x' or 'X' format was used) to be inserted between left-hand
padding and the formatting of the number if the leading character of
the result is not already a zero.

The alternate form causes the result to always contain a decimal
point, even if no digits follow it.

The precision determines the number of digits after the decimal point
and defaults to 6.

The alternate form causes the result to always contain a decimal
point, and trailing zeroes are not removed as they would otherwise be.

The precision determines the number of significant digits before and
after the decimal point and defaults to 6.

If precision is N, the output is truncated to N characters.

See PEP 237.  Since Python strings have an explicit length, %s
conversions do not assume that '\0' is the end of the string.

Changed in version 3.1: %f conversions for numbers whose absolute
value is over 1e50 are no longer replaced by %g conversions.
*/
func (a String) M__mod__(other Object) (Object, error) {
	var values Tuple
	switch b := other.(type) {
	case Tuple:
		values = b
	default:
		values = Tuple{other}
	}
	// FIXME not a full implementation ;-)
	params := make([]interface{}, len(values))
	for i := range values {
		params[i] = values[i]
	}
	s := string(a)
	s = strings.Replace(s, "%s", "%v", -1)
	s = strings.Replace(s, "%r", "%#v", -1)
	return String(fmt.Sprintf(s, params...)), nil
}

func (a String) M__rmod__(other Object) (Object, error) {
	switch b := other.(type) {
	case String:
		return b.M__mod__(a)
	}
	return NotImplemented, nil
}

func (a String) M__imod__(other Object) (Object, error) {
	return a.M__mod__(other)
}

// Returns position in string of n-th character
//
// returns end of string if not found
func (s String) pos(n int) int {
	characterNumber := 0
	for i := range s {
		if characterNumber == n {
			return i
		}
		characterNumber++
	}
	return len(s)
}

// slice returns the slice of this string using character positions
//
// length should be the length of the string in unicode characters
func (s String) slice(start, stop, length int) String {
	if start >= stop {
		return String("")
	}
	if length == len(s) {
		return s[start:stop] // ascii only
	}
	if start <= 0 && stop >= length {
		return s
	}
	startI := s.pos(start)
	stopI := s[startI:].pos(stop-start) + startI
	return s[startI:stopI]
}

func (s String) M__getitem__(key Object) (Object, error) {
	length := s.len()
	asciiOnly := length == len(s)
	if slice, ok := key.(*Slice); ok {
		start, stop, step, slicelength, err := slice.GetIndices(length)
		if err != nil {
			return nil, err
		}
		if step == 1 {
			// Return a subslice since strings are immutable
			return s.slice(start, stop, length), nil
		}
		if asciiOnly {
			newString := make([]byte, slicelength)
			for i, j := start, 0; j < slicelength; i, j = i+step, j+1 {
				newString[j] = s[i]
			}
			return String(newString), nil
		}
		// Unpack the string into a []rune to do this for speed
		runeString := []rune(string(s))
		newString := make([]rune, slicelength)
		for i, j := start, 0; j < slicelength; i, j = i+step, j+1 {
			newString[j] = runeString[i]
		}
		return String(newString), nil
	}
	i, err := IndexIntCheck(key, length)
	if err != nil {
		return nil, err
	}
	if asciiOnly {
		return s[i : i+1], nil
	}
	s = s[s.pos(i):]
	_, runeSize := utf8.DecodeRuneInString(string(s))
	return s[:runeSize], nil
}

func (s String) M__contains__(item Object) (Object, error) {
	needle, ok := item.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "'in <string>' requires string as left operand, not %s", item.Type().Name)
	}
	return NewBool(strings.Contains(string(s), string(needle))), nil
}

func (s String) Count(args Tuple) (Object, error) {
	var (
		pysub Object
		pybeg Object = Int(0)
		pyend Object = Int(s.len())
		pyfmt        = "s|ii:count"
	)
	err := ParseTuple(args, pyfmt, &pysub, &pybeg, &pyend)
	if err != nil {
		return nil, err
	}

	var (
		beg  = int(pybeg.(Int))
		end  = int(pyend.(Int))
		size = s.len()
	)
	if beg > size {
		beg = size
	}
	if end < 0 {
		end = size
	}
	if end > size {
		end = size
	}

	var (
		str = string(s.slice(beg, end, s.len()))
		sub = string(pysub.(String))
	)
	return Int(strings.Count(str, sub)), nil
}

func (s String) find(args Tuple) (Object, error) {
	var (
		pysub Object
		pybeg Object = Int(0)
		pyend Object = Int(s.len())
		pyfmt        = "s|ii:find"
	)
	err := ParseTuple(args, pyfmt, &pysub, &pybeg, &pyend)
	if err != nil {
		return nil, err
	}

	var (
		beg  = int(pybeg.(Int))
		end  = int(pyend.(Int))
		size = s.len()
	)
	if beg > size {
		beg = size
	}
	if end < 0 {
		end = size
	}
	if end > size {
		end = size
	}

	var (
		off = s.slice(0, beg, s.len()).len()
		str = string(s.slice(beg, end, s.len()))
		sub = string(pysub.(String))
		idx = strings.Index(str, sub)
	)
	if idx < 0 {
		return Int(idx), nil
	}
	return Int(off + String(str[:idx]).len()), nil
}

func (s String) Split(args Tuple, kwargs StringDict) (Object, error) {
	var (
		pyval Object = None
		pymax Object = Int(-2)
		pyfmt        = "|Oi:split"
		kwlst        = []string{"sep", "maxsplit"}
	)
	err := ParseTupleAndKeywords(args, kwargs, pyfmt, kwlst, &pyval, &pymax)
	if err != nil {
		return nil, err
	}

	var (
		max = pymax.(Int)
		vs  []string
	)
	switch v := pyval.(type) {
	case String:
		vs = strings.SplitN(string(s), string(v), int(max)+1)
	case NoneType:
		vs = fieldsN(string(s), int(max))
	default:
		return nil, ExceptionNewf(TypeError, "Can't convert '%s' object to str implicitly", pyval.Type())
	}
	o := List{}
	for _, j := range vs {
		o.Items = append(o.Items, String(j))
	}
	return &o, nil
}

func (s String) Replace(args Tuple) (Object, error) {
	var (
		pyold Object = None
		pynew Object = None
		pycnt Object = Int(-1)
	)
	err := ParseTuple(args, "ss|i:replace", &pyold, &pynew, &pycnt)
	if err != nil {
		return nil, err
	}

	var (
		old = string(pyold.(String))
		new = string(pynew.(String))
		cnt = int(pycnt.(Int))
	)

	return String(strings.Replace(string(s), old, new, cnt)), nil
}

func stripFunc(args Tuple) (func(rune) bool, error) {
	var (
		pyval Object = None
	)
	err := ParseTuple(args, "|s", &pyval)
	if err != nil {
		return nil, err
	}
	f := unicode.IsSpace
	switch v := pyval.(type) {
	case String:
		chars := []rune(string(v))
		f = func(s rune) bool {
			for _, i := range chars {
				if s == i {
					return true
				}
			}
			return false
		}
	}
	return f, nil
}

func (s String) Strip(args Tuple) (Object, error) {
	f, err := stripFunc(args)
	if err != nil {
		return nil, err
	}
	return String(strings.TrimFunc(string(s), f)), nil
}

func (s String) LStrip(args Tuple) (Object, error) {
	f, err := stripFunc(args)
	if err != nil {
		return nil, err
	}
	return String(strings.TrimLeftFunc(string(s), f)), nil
}

func (s String) RStrip(args Tuple) (Object, error) {
	f, err := stripFunc(args)
	if err != nil {
		return nil, err
	}
	return String(strings.TrimRightFunc(string(s), f)), nil
}

func (s String) Upper() (Object, error) {
	return String(strings.ToUpper(string(s))), nil
}

func (s String) Lower() (Object, error) {
	return String(strings.ToLower(string(s))), nil
}

func (s String) Join(args Tuple) (Object, error) {
	if len(args) != 1 {
		return nil, ExceptionNewf(TypeError, "join() takes exactly one argument (%d given)", len(args))
	}
	var parts []string
	iterable, err := Iter(args[0])
	if err != nil {
		return nil, err
	}
	item, err := Next(iterable)
	for err == nil {
		str, ok := item.(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "sequence item %d: expected str instance, %s found", len(parts), item.Type().Name)
		}
		parts = append(parts, string(str))
		item, err = Next(iterable)
	}
	if err != StopIteration {
		return nil, err
	}
	return String(strings.Join(parts, string(s))), nil
}

// Check stringerface is satisfied
var (
	_ richComparison     = String("")
	_ sequenceArithmetic = String("")
	_ I__mod__           = String("")
	_ I__rmod__          = String("")
	_ I__imod__          = String("")
	_ I__len__           = String("")
	_ I__bool__          = String("")
	_ I__getitem__       = String("")
	_ I__contains__      = String("")
)

// noArgsMethod returns the TypeError CPython raises when a str method that
// takes no arguments is given any.
func noArgsMethod(name string, args Tuple) error {
	if len(args) != 0 {
		return ExceptionNewf(TypeError, "%s() takes no arguments (%d given)", name, len(args))
	}
	return nil
}

// argToIndex converts a Python index argument to a Go int using the same
// __index__ protocol as IndexInt, but with CPython's TypeError text for a
// value that has no __index__.
func argToIndex(obj Object) (int, error) {
	if I, ok := obj.(I__index__); ok {
		i, err := I.M__index__()
		if err != nil {
			return 0, err
		}
		if Int(int(i)) != i {
			return 0, ExceptionNewf(IndexError, "cannot fit %d into an index-sized integer", i)
		}
		return int(i), nil
	}
	return 0, ExceptionNewf(TypeError, "'%s' object cannot be interpreted as an integer", obj.Type().Name)
}

// parseFillArg validates the optional fillchar argument of center, ljust and
// rjust. nil means the default space, and CPython's two TypeError messages are
// reproduced exactly.
func parseFillArg(obj Object) (rune, error) {
	if obj == nil {
		return ' ', nil
	}
	s, ok := obj.(String)
	if !ok {
		return 0, ExceptionNewf(TypeError, "The fill character must be a unicode character, not %s", obj.Type().Name)
	}
	runes := []rune(string(s))
	if len(runes) != 1 {
		return 0, ExceptionNewf(TypeError, "The fill character must be exactly one character long")
	}
	return runes[0], nil
}

// adjustIndices applies CPython's ADJUST_INDICES slicing rules to the optional
// start and end arguments of the substring search methods. The upper bound of
// start is deliberately not clamped, so start > len makes the slice empty
// while an empty substring still reports CPython's -1.
func adjustIndices(start, end, length int) (int, int) {
	if end > length {
		end = length
	} else if end < 0 {
		end += length
		if end < 0 {
			end = 0
		}
	}
	if start < 0 {
		start += length
		if start < 0 {
			start = 0
		}
	}
	return start, end
}

// inRuneRanges reports whether r lies in one of the inclusive ranges.
func inRuneRanges(r rune, ranges [][2]rune) bool {
	for _, rg := range ranges {
		if r >= rg[0] && r <= rg[1] {
			return true
		}
	}
	return false
}

// lowerRuneString returns CPython's full lowercase mapping of r, including the
// one multi-rune mapping (U+0130). The tables are in
// string_unicode_tables.go.
func lowerRuneString(r rune) string {
	if s, ok := stringLowerSpecial[r]; ok {
		return s
	}
	return string(unicode.ToLower(r))
}

// upperRuneString returns CPython's full uppercase mapping of r, including the
// multi-rune mappings such as sharp s -> SS.
func upperRuneString(r rune) string {
	if s, ok := stringUpperSpecial[r]; ok {
		return s
	}
	return string(unicode.ToUpper(r))
}

// titleRuneString returns CPython's titlecase mapping of r, including sharp s
// -> Ss and the ligatures.
func titleRuneString(r rune) string {
	if s, ok := stringTitleSpecial[r]; ok {
		return s
	}
	return string(unicode.ToTitle(r))
}

// isLowerRune reports whether r has the Unicode Lowercase property CPython
// uses for islower.
func isLowerRune(r rune) bool {
	return unicode.IsLower(r) || unicode.Is(unicode.Other_Lowercase, r)
}

// isUpperRune reports whether r has the Unicode Uppercase property CPython
// uses for isupper.
func isUpperRune(r rune) bool {
	return unicode.IsUpper(r) || unicode.Is(unicode.Other_Uppercase, r)
}

// isCasedRune reports whether r has the Unicode Cased property, which decides
// word boundaries in title() and istitle().
func isCasedRune(r rune) bool {
	return isLowerRune(r) || isUpperRune(r) || unicode.IsTitle(r)
}

// isSpaceRune reports whether r is whitespace for str.isspace(). CPython
// includes the four information separators U+001C..U+001F that Go's
// unicode.IsSpace does not.
func isSpaceRune(r rune) bool {
	switch {
	case r >= '	' && r <= '\r':
		return true
	case r >= 0x1c && r <= 0x20:
		return true
	case r == 0x85 || r == 0xa0 || r == 0x1680:
		return true
	case r >= 0x2000 && r <= 0x200a:
		return true
	case r == 0x2028 || r == 0x2029 || r == 0x202f || r == 0x205f || r == 0x3000:
		return true
	}
	return false
}

// isXIDStart reports whether r can start a Python identifier. Go lacks the
// XID_Start table, so ID_Start is computed from the unicode tables and the
// code points XID_Start removes are subtracted from the generated table.
func isXIDStart(r rune) bool {
	if inRuneRanges(r, stringXIDStartExclusions) {
		return false
	}
	return r == '_' || unicode.IsLetter(r) || unicode.Is(unicode.Nl, r) || unicode.Is(unicode.Other_ID_Start, r)
}

// isXIDContinue reports whether r can continue a Python identifier.
func isXIDContinue(r rune) bool {
	if inRuneRanges(r, stringXIDContinueExclusions) {
		return false
	}
	return isXIDStart(r) || unicode.IsDigit(r) || unicode.Is(unicode.Mn, r) ||
		unicode.Is(unicode.Mc, r) || unicode.Is(unicode.Pc, r) ||
		unicode.Is(unicode.Other_ID_Continue, r)
}

// isDigitRune reports whether r satisfies str.isdigit(). CPython's digit
// property is Nd plus 128 extra code points such as superscript two.
func isDigitRune(r rune) bool {
	return unicode.IsDigit(r) || inRuneRanges(r, stringDigitOnlyRanges)
}

// isNumericRune reports whether r satisfies str.isnumeric(). CPython counts
// 99 CJK ideographs with numeric values that are category Lo, not N.
func isNumericRune(r rune) bool {
	return unicode.IsNumber(r) || inRuneRanges(r, stringNumericOnlyRanges)
}

// Check if a string contains a given UTF-8 substring at rune index boundaries.
// The helpers below work on []rune so positions are CPython code point offsets.

// indexRunes returns the lowest rune index of needle in hay, or -1.
func indexRunes(hay, needle []rune) int {
	if len(needle) == 0 {
		return 0
	}
	for i := 0; i+len(needle) <= len(hay); i++ {
		match := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// lastIndexRunes returns the highest rune index of needle in hay, or -1.
func lastIndexRunes(hay, needle []rune) int {
	if len(needle) == 0 {
		return len(hay)
	}
	for i := len(hay) - len(needle); i >= 0; i-- {
		match := true
		for j := range needle {
			if hay[i+j] != needle[j] {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}

// parseSubStartEnd parses (sub[, start[, end]]) for index, rfind and rindex.
// Only Int/BigInt/Bool indices are accepted, matching CPython's slice
// coercion through __index__ for these methods.
func parseSubStartEnd(name string, s String, args Tuple) (sub string, start, end int, err error) {
	var (
		pysub   Object
		pystart Object = Int(0)
		pyend   Object = Int(s.len())
	)
	err = ParseTuple(args, "s|OO:"+name, &pysub, &pystart, &pyend)
	if err != nil {
		return "", 0, 0, err
	}
	start, err = argToIndex(pystart)
	if err != nil {
		return "", 0, 0, err
	}
	end, err = argToIndex(pyend)
	if err != nil {
		return "", 0, 0, err
	}
	return string(pysub.(String)), start, end, nil
}

// adjustSearchSlice computes the rune slice searched by find/rfind/index/rindex
// and the base rune offset, or ok=false when start > end.
func adjustSearchSlice(s String, start, end int) (slice []rune, base int, ok bool) {
	runes := []rune(string(s))
	start, end = adjustIndices(start, end, len(runes))
	if start > end {
		return nil, 0, false
	}
	return runes[start:end], start, true
}

// Capitalize returns a copy of s with its first character titlecased and the
// rest lowercased, matching CPython 3.15 str.capitalize(). It uses CPython's
// full Unicode case tables, including ß -> Ss.
func (s String) Capitalize() (Object, error) {
	runes := []rune(string(s))
	if len(runes) == 0 {
		return String(""), nil
	}
	var out strings.Builder
	out.WriteString(titleRuneString(runes[0]))
	for _, r := range runes[1:] {
		out.WriteString(lowerRuneString(r))
	}
	return String(out.String()), nil
}

// Casefold returns a case-folded copy of s, matching CPython 3.15
// str.casefold() through the generated Unicode 17 full case-folding table.
func (s String) Casefold() (Object, error) {
	var out strings.Builder
	for _, r := range string(s) {
		if folded, ok := stringCasefoldSpecial[r]; ok {
			out.WriteString(folded)
		} else {
			out.WriteString(lowerRuneString(r))
		}
	}
	return String(out.String()), nil
}

// Center returns s centered in a field of width characters using fill.
// It matches CPython's argument validation and its padding distribution,
// which differs from format()'s '^' alignment by one character for odd
// margins, and like CPython takes no keyword arguments.
func (s String) Center(args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "str.center() takes no keyword arguments")
	}
	var widthObj, fillObj Object
	err := ParseTuple(args, "O|O:center", &widthObj, &fillObj)
	if err != nil {
		return nil, err
	}
	width, err := argToIndex(widthObj)
	if err != nil {
		return nil, err
	}
	fill, err := parseFillArg(fillObj)
	if err != nil {
		return nil, err
	}
	runes := []rune(string(s))
	n := len(runes)
	if width <= n {
		return s, nil
	}
	marg := width - n
	left := marg/2 + (marg & width & 1)
	right := marg - left
	var out strings.Builder
	out.Grow(width)
	out.WriteString(strings.Repeat(string(fill), left))
	out.WriteString(string(s))
	out.WriteString(strings.Repeat(string(fill), right))
	return String(out.String()), nil
}

// Ljust returns s left-justified in a field of width characters, padded on the
// right with fill, matching CPython 3.15 str.ljust() including its rejection
// of keyword arguments.
func (s String) Ljust(args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "str.ljust() takes no keyword arguments")
	}
	var widthObj, fillObj Object
	err := ParseTuple(args, "O|O:ljust", &widthObj, &fillObj)
	if err != nil {
		return nil, err
	}
	width, err := argToIndex(widthObj)
	if err != nil {
		return nil, err
	}
	fill, err := parseFillArg(fillObj)
	if err != nil {
		return nil, err
	}
	n := utf8.RuneCountInString(string(s))
	if width <= n {
		return s, nil
	}
	return String(string(s) + strings.Repeat(string(fill), width-n)), nil
}

// Rjust returns s right-justified in a field of width characters, padded on the
// left with fill, matching CPython 3.15 str.rjust() including its rejection
// of keyword arguments.
func (s String) Rjust(args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "str.rjust() takes no keyword arguments")
	}
	var widthObj, fillObj Object
	err := ParseTuple(args, "O|O:rjust", &widthObj, &fillObj)
	if err != nil {
		return nil, err
	}
	width, err := argToIndex(widthObj)
	if err != nil {
		return nil, err
	}
	fill, err := parseFillArg(fillObj)
	if err != nil {
		return nil, err
	}
	n := utf8.RuneCountInString(string(s))
	if width <= n {
		return s, nil
	}
	return String(strings.Repeat(string(fill), width-n) + string(s)), nil
}

// Expandtabs replaces tab characters with spaces to the next multiple of
// tabsize (default 8), resetting the column at \n and \r, matching CPython
// 3.15 str.expandtabs(). A tabsize of zero or less removes tabs.
func (s String) Expandtabs(args Tuple, kwargs StringDict) (Object, error) {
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
	var out strings.Builder
	col := 0
	for _, r := range string(s) {
		switch r {
		case '	':
			if tabsize > 0 {
				n := tabsize - col%tabsize
				out.WriteString(strings.Repeat(" ", n))
				col += n
			}
		case '\n', '\r':
			out.WriteRune(r)
			col = 0
		default:
			out.WriteRune(r)
			col++
		}
	}
	return String(out.String()), nil
}

// Encode returns the bytes encoding of s. CPython 3.15 delegates to the codec
// registry; gpython has no codecs module yet, so this implements UTF-8
// (default), ASCII and latin-1/iso-8859-1 directly and raises
// LookupError("unknown encoding: <name>") for everything else. The errors
// handler honours strict, replace and ignore. FIXME phase 53 (codecs and
// encodings): replace this with the codec registry once _codecs exists.
func (s String) Encode(args Tuple, kwargs StringDict) (Object, error) {
	var encObj, errObj Object
	err := ParseTupleAndKeywords(args, kwargs, "|ss:encode", []string{"encoding", "errors"}, &encObj, &errObj)
	if err != nil {
		return nil, err
	}
	encodingName := "utf-8"
	if encObj != nil {
		encodingName = string(encObj.(String))
	}
	errorsHandler := "strict"
	if errObj != nil {
		errorsHandler = string(errObj.(String))
	}
	codec, err := resolveEncodingName(encodingName)
	if err != nil {
		return nil, err
	}
	errorsLower, err := resolveErrorHandlerName(errorsHandler)
	if err != nil {
		return nil, err
	}
	if codec == "utf-8" {
		// FIXME phase 53: invalid UTF-8 and lone surrogates need the codec
		// error machinery; valid Go strings encode directly.
		return Bytes([]byte(s)), nil
	}
	limit := 128
	if codec == "latin-1" {
		limit = 256
	}
	runes := []rune(string(s))
	out := make([]byte, 0, len(runes))
	for i := 0; i < len(runes); {
		r := runes[i]
		if int(r) < limit {
			out = append(out, byte(r))
			i++
			continue
		}
		// CPython reports the first run of consecutive unencodable
		// characters as one error span.
		j := i + 1
		for j < len(runes) && int(runes[j]) >= limit {
			j++
		}
		if errorsLower == "strict" {
			reason := fmt.Sprintf("ordinal not in range(%d)", limit)
			if j-i == 1 {
				return nil, ExceptionNewf(UnicodeEncodeError,
					"'%s' codec can't encode character '%s' in position %d: %s",
					codec, escapeEncodeRune(r), i, reason)
			}
			return nil, ExceptionNewf(UnicodeEncodeError,
				"'%s' codec can't encode characters in position %d-%d: %s",
				codec, i, j-1, reason)
		}
		if errorsLower == "replace" {
			for k := i; k < j; k++ {
				out = append(out, '?')
			}
		}
		i = j
	}
	return Bytes(out), nil
}

// resolveEncodingName maps an encoding name to one of the codecs gpython
// implements directly: utf-8, ascii and latin-1. It accepts the same alias
// set str.encode supports and raises LookupError("unknown encoding: <name>")
// for anything else. FIXME phase 53 (codecs and encodings): replace this with
// the codec registry once _codecs exists.
func resolveEncodingName(encodingName string) (string, error) {
	normalized := strings.ToLower(strings.ReplaceAll(encodingName, "_", "-"))
	switch normalized {
	case "utf-8", "utf8", "u8", "utf":
		return "utf-8", nil
	case "ascii", "us-ascii", "646":
		return "ascii", nil
	case "latin-1", "latin1", "iso-8859-1", "iso8859-1", "l1":
		return "latin-1", nil
	default:
		return "", ExceptionNewf(LookupError, "unknown encoding: %s", encodingName)
	}
}

// resolveErrorHandlerName validates an errors handler name against the
// handlers gpython implements (strict, replace and ignore), returning the
// lowercased name or CPython's LookupError for an unknown handler.
func resolveErrorHandlerName(errorsHandler string) (string, error) {
	errorsLower := strings.ToLower(errorsHandler)
	switch errorsLower {
	case "strict", "replace", "ignore":
		return errorsLower, nil
	default:
		return "", ExceptionNewf(LookupError, "unknown error handler name '%s'", errorsHandler)
	}
}

// escapeEncodeRune renders a code point the way CPython's codec error message
// does: ASCII characters are literal, everything else is backslash-escaped.
func escapeEncodeRune(r rune) string {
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

// Index returns the lowest index of sub in s[start:end] or raises
// ValueError("substring not found"), matching CPython 3.15 str.index().
func (s String) Index(args Tuple) (Object, error) {
	sub, start, end, err := parseSubStartEnd("index", s, args)
	if err != nil {
		return nil, err
	}
	hay, base, ok := adjustSearchSlice(s, start, end)
	if !ok {
		return nil, ExceptionNewf(ValueError, "substring not found")
	}
	needle := []rune(sub)
	var idx int
	if len(needle) == 0 {
		idx = 0
	} else {
		idx = indexRunes(hay, needle)
	}
	if idx < 0 {
		return nil, ExceptionNewf(ValueError, "substring not found")
	}
	return Int(base + idx), nil
}

// Rfind returns the highest index of sub in s[start:end], or -1, matching
// CPython 3.15 str.rfind().
func (s String) Rfind(args Tuple) (Object, error) {
	sub, start, end, err := parseSubStartEnd("rfind", s, args)
	if err != nil {
		return nil, err
	}
	hay, base, ok := adjustSearchSlice(s, start, end)
	if !ok {
		return Int(-1), nil
	}
	needle := []rune(sub)
	var idx int
	if len(needle) == 0 {
		idx = len(hay)
	} else {
		idx = lastIndexRunes(hay, needle)
	}
	if idx < 0 {
		return Int(-1), nil
	}
	return Int(base + idx), nil
}

// Rindex returns the highest index of sub in s[start:end] or raises
// ValueError("substring not found"), matching CPython 3.15 str.rindex().
func (s String) Rindex(args Tuple) (Object, error) {
	res, err := s.Rfind(args)
	if err != nil {
		return nil, err
	}
	if idx := res.(Int); idx < 0 {
		return nil, ExceptionNewf(ValueError, "substring not found")
	}
	return res, nil
}

// Isalnum reports whether s is non-empty and every character is alphanumeric,
// matching CPython 3.15 str.isalnum().
func (s String) Isalnum() (Object, error) {
	runes := []rune(string(s))
	if len(runes) == 0 {
		return False, nil
	}
	for _, r := range runes {
		if !unicode.IsLetter(r) && !isNumericRune(r) {
			return False, nil
		}
	}
	return True, nil
}

// Isalpha reports whether s is non-empty and every character is a Unicode
// letter, matching CPython 3.15 str.isalpha().
func (s String) Isalpha() (Object, error) {
	runes := []rune(string(s))
	if len(runes) == 0 {
		return False, nil
	}
	for _, r := range runes {
		if !unicode.IsLetter(r) {
			return False, nil
		}
	}
	return True, nil
}

// Isascii reports whether every character of s is ASCII; the empty string is
// ASCII, matching CPython 3.15 str.isascii().
func (s String) Isascii() (Object, error) {
	for _, r := range string(s) {
		if r >= 128 {
			return False, nil
		}
	}
	return True, nil
}

// Isdecimal reports whether s is non-empty and every character is a decimal
// digit (Unicode Nd), matching CPython 3.15 str.isdecimal().
func (s String) Isdecimal() (Object, error) {
	runes := []rune(string(s))
	if len(runes) == 0 {
		return False, nil
	}
	for _, r := range runes {
		if !unicode.IsDigit(r) {
			return False, nil
		}
	}
	return True, nil
}

// Isdigit reports whether s is non-empty and every character is a digit
// (decimal or superscript/other digit), matching CPython 3.15 str.isdigit().
func (s String) Isdigit() (Object, error) {
	runes := []rune(string(s))
	if len(runes) == 0 {
		return False, nil
	}
	for _, r := range runes {
		if !isDigitRune(r) {
			return False, nil
		}
	}
	return True, nil
}

// Isidentifier reports whether s is a valid Python identifier, matching
// CPython 3.15 str.isidentifier() including the XID_Start/XID_Continue
// Unicode 17 tables.
func (s String) Isidentifier() (Object, error) {
	runes := []rune(string(s))
	if len(runes) == 0 {
		return False, nil
	}
	if !isXIDStart(runes[0]) {
		return False, nil
	}
	for _, r := range runes[1:] {
		if !isXIDContinue(r) {
			return False, nil
		}
	}
	return True, nil
}

// Islower reports whether s contains at least one cased character and no
// uppercase or titlecase character, matching CPython 3.15 str.islower().
func (s String) Islower() (Object, error) {
	hasCased := false
	for _, r := range string(s) {
		if isUpperRune(r) || unicode.IsTitle(r) {
			return False, nil
		}
		if isLowerRune(r) {
			hasCased = true
		}
	}
	return NewBool(hasCased), nil
}

// Isnumeric reports whether s is non-empty and every character has the
// Unicode numeric property, matching CPython 3.15 str.isnumeric().
func (s String) Isnumeric() (Object, error) {
	runes := []rune(string(s))
	if len(runes) == 0 {
		return False, nil
	}
	for _, r := range runes {
		if !isNumericRune(r) {
			return False, nil
		}
	}
	return True, nil
}

// Isprintable reports whether s contains only printable characters; the empty
// string is printable, matching CPython 3.15 str.isprintable().
func (s String) Isprintable() (Object, error) {
	for _, r := range string(s) {
		if !unicode.IsPrint(r) {
			return False, nil
		}
	}
	return True, nil
}

// Isspace reports whether s is non-empty and every character is whitespace
// using CPython's definition (including U+001C..U+001F), matching CPython 3.15
// str.isspace().
func (s String) Isspace() (Object, error) {
	runes := []rune(string(s))
	if len(runes) == 0 {
		return False, nil
	}
	for _, r := range runes {
		if !isSpaceRune(r) {
			return False, nil
		}
	}
	return True, nil
}

// Istitle reports whether s is titlecased: at least one cased character and
// uppercase/titlecase characters only at word starts, matching CPython 3.15
// str.istitle().
func (s String) Istitle() (Object, error) {
	prevCased := false
	hasCased := false
	for _, r := range string(s) {
		switch {
		case isUpperRune(r) || unicode.IsTitle(r):
			if prevCased {
				return False, nil
			}
			prevCased = true
			hasCased = true
		case isLowerRune(r):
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

// Isupper reports whether s contains at least one cased character and no
// lowercase or titlecase character, matching CPython 3.15 str.isupper().
func (s String) Isupper() (Object, error) {
	hasCased := false
	for _, r := range string(s) {
		if isLowerRune(r) || unicode.IsTitle(r) {
			return False, nil
		}
		if isUpperRune(r) {
			hasCased = true
		}
	}
	return NewBool(hasCased), nil
}

// Partition splits s at the first occurrence of sep into a 3-tuple (before,
// sep, after). If sep is not found the result is (s, "", ""). An empty
// separator raises ValueError("empty separator"), matching CPython 3.15
// str.partition().
func (s String) Partition(args Tuple) (Object, error) {
	var sepObj Object
	if err := ParseTuple(args, "s:partition", &sepObj); err != nil {
		return nil, err
	}
	sep := string(sepObj.(String))
	if sep == "" {
		return nil, ExceptionNewf(ValueError, "empty separator")
	}
	idx := strings.Index(string(s), sep)
	if idx < 0 {
		return Tuple{s, String(""), String("")}, nil
	}
	return Tuple{String(string(s)[:idx]), String(sep), String(string(s)[idx+len(sep):])}, nil
}

// Rpartition splits s at the last occurrence of sep into a 3-tuple (before,
// sep, after). If sep is not found the result is ("", "", s). An empty
// separator raises ValueError("empty separator"), matching CPython 3.15
// str.rpartition().
func (s String) Rpartition(args Tuple) (Object, error) {
	var sepObj Object
	if err := ParseTuple(args, "s:rpartition", &sepObj); err != nil {
		return nil, err
	}
	sep := string(sepObj.(String))
	if sep == "" {
		return nil, ExceptionNewf(ValueError, "empty separator")
	}
	idx := strings.LastIndex(string(s), sep)
	if idx < 0 {
		return Tuple{String(""), String(""), s}, nil
	}
	return Tuple{String(string(s)[:idx]), String(sep), String(string(s)[idx+len(sep):])}, nil
}

// Removeprefix returns s without prefix if s starts with it, matching CPython
// 3.15 str.removeprefix().
func (s String) Removeprefix(args Tuple) (Object, error) {
	var prefixObj Object
	if err := ParseTuple(args, "s:removeprefix", &prefixObj); err != nil {
		return nil, err
	}
	prefix := string(prefixObj.(String))
	if strings.HasPrefix(string(s), prefix) {
		return String(string(s)[len(prefix):]), nil
	}
	return s, nil
}

// Removesuffix returns s without suffix if s ends with it, matching CPython
// 3.15 str.removesuffix().
func (s String) Removesuffix(args Tuple) (Object, error) {
	var suffixObj Object
	if err := ParseTuple(args, "s:removesuffix", &suffixObj); err != nil {
		return nil, err
	}
	suffix := string(suffixObj.(String))
	if strings.HasSuffix(string(s), suffix) {
		return String(string(s)[:len(string(s))-len(suffix)]), nil
	}
	return s, nil
}

// Rsplit splits s from the right on sep (default whitespace), at most
// maxsplit times, matching CPython 3.15 str.rsplit(). With sep None runs of
// whitespace separate words and leading whitespace is preserved only in a
// remainder that was not split; with an explicit separator empty fields are
// kept and an empty separator raises ValueError("empty separator").
func (s String) Rsplit(args Tuple, kwargs StringDict) (Object, error) {
	var sepObj, maxObj Object
	err := ParseTupleAndKeywords(args, kwargs, "|OO:rsplit", []string{"sep", "maxsplit"}, &sepObj, &maxObj)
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
	var parts []string
	switch sep := sepObj.(type) {
	case nil, NoneType:
		runes := []rune(string(s))
		end := len(runes)
		for end > 0 && isSpaceRune(runes[end-1]) {
			end--
		}
		if end == 0 {
			return NewList(), nil
		}
		if maxsplit == 0 {
			parts = []string{string(runes[:end])}
			break
		}
		var rev []string
		i := end
		splits := 0
		for i > 0 && (maxsplit < 0 || splits < maxsplit) {
			j := i
			for j > 0 && isSpaceRune(runes[j-1]) {
				j--
			}
			if j == 0 {
				i = 0
				break
			}
			k := j
			for k > 0 && !isSpaceRune(runes[k-1]) {
				k--
			}
			rev = append(rev, string(runes[k:j]))
			splits++
			i = k
		}
		remEnd := i
		for remEnd > 0 && isSpaceRune(runes[remEnd-1]) {
			remEnd--
		}
		if remEnd > 0 {
			rev = append(rev, string(runes[:remEnd]))
		}
		for i := len(rev) - 1; i >= 0; i-- {
			parts = append(parts, rev[i])
		}
	case String:
		sepStr := string(sep)
		if sepStr == "" {
			return nil, ExceptionNewf(ValueError, "empty separator")
		}
		if maxsplit == 0 {
			parts = []string{string(s)}
			break
		}
		remaining := string(s)
		var rev []string
		splits := 0
		for maxsplit < 0 || splits < maxsplit {
			idx := strings.LastIndex(remaining, sepStr)
			if idx < 0 {
				break
			}
			rev = append(rev, remaining[idx+len(sepStr):])
			remaining = remaining[:idx]
			splits++
		}
		rev = append(rev, remaining)
		for i := len(rev) - 1; i >= 0; i-- {
			parts = append(parts, rev[i])
		}
	default:
		return nil, ExceptionNewf(TypeError, "must be str or None, not %s", sepObj.Type().Name)
	}
	list := NewListSized(len(parts))
	for i, p := range parts {
		list.Items[i] = String(p)
	}
	return list, nil
}

// Splitlines splits s at line boundaries (\n, \r, \r\n, \v, \f, \x1c, \x1d,
// \x1e, \x85, U+2028, U+2029), keeping the line endings when keepends is true,
// matching CPython 3.15 str.splitlines().
func (s String) Splitlines(args Tuple, kwargs StringDict) (Object, error) {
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
	runes := []rune(string(s))
	var lines []string
	start := 0
	for i := 0; i < len(runes); {
		var next int
		switch runes[i] {
		case '\r':
			if i+1 < len(runes) && runes[i+1] == '\n' {
				next = i + 2
			} else {
				next = i + 1
			}
		case '\n', '\v', '\f', 0x1c, 0x1d, 0x1e, 0x85, 0x2028, 0x2029:
			next = i + 1
		default:
			i++
			continue
		}
		contentEnd := i
		if keepends {
			contentEnd = next
		}
		lines = append(lines, string(runes[start:contentEnd]))
		start = next
		i = next
	}
	if start < len(runes) {
		lines = append(lines, string(runes[start:]))
	}
	list := NewListSized(len(lines))
	for i, line := range lines {
		list.Items[i] = String(line)
	}
	return list, nil
}

// Swapcase returns a copy of s with lowercase characters uppercased and
// uppercase/titlecase characters lowercased, using CPython's full Unicode case
// mappings (including ß -> SS), matching CPython 3.15 str.swapcase().
func (s String) Swapcase() (Object, error) {
	var out strings.Builder
	for _, r := range string(s) {
		switch {
		case isLowerRune(r):
			out.WriteString(upperRuneString(r))
		case isUpperRune(r) || unicode.IsTitle(r):
			out.WriteString(lowerRuneString(r))
		default:
			out.WriteRune(r)
		}
	}
	return String(out.String()), nil
}

// Title returns a titlecased copy of s: the first cased character after an
// uncased character is titlecased and the remaining cased characters are
// lowercased, matching CPython 3.15 str.title() (so "they're" becomes
// "They'Re").
func (s String) Title() (Object, error) {
	var out strings.Builder
	prevCased := false
	for _, r := range string(s) {
		if prevCased {
			out.WriteString(lowerRuneString(r))
		} else {
			out.WriteString(titleRuneString(r))
		}
		prevCased = isCasedRune(r)
	}
	return String(out.String()), nil
}

// Zfill returns s left-padded with zeros to width characters. A leading sign
// stays before the zeros, matching CPython 3.15 str.zfill().
func (s String) Zfill(args Tuple) (Object, error) {
	var widthObj Object
	if err := ParseTuple(args, "O:zfill", &widthObj); err != nil {
		return nil, err
	}
	width, err := argToIndex(widthObj)
	if err != nil {
		return nil, err
	}
	runes := []rune(string(s))
	if width <= len(runes) {
		return s, nil
	}
	pad := strings.Repeat("0", width-len(runes))
	if len(runes) > 0 && (runes[0] == '+' || runes[0] == '-') {
		return String(string(runes[0]) + pad + string(runes[1:])), nil
	}
	return String(pad + string(s)), nil
}

// isLookupError reports whether err is a Python LookupError (KeyError or
// IndexError included), which str.translate treats as "no mapping".
func isLookupError(err error) bool {
	return IsException(LookupError, err)
}

// getItem retrieves obj[key] for format field indexing and format_map.
func getItem(obj, key Object) (Object, error) {
	if I, ok := obj.(I__getitem__); ok {
		return I.M__getitem__(key)
	}
	fn, err := GetAttrString(obj, "__getitem__")
	if err != nil {
		return nil, ExceptionNewf(TypeError, "'%s' object is not subscriptable", obj.Type().Name)
	}
	return Call(fn, Tuple{key}, StringDict{})
}

// lookupTranslation looks up the translation for r in table, accepting any
// object with __getitem__ (a mapping keyed by code point or a 256-character
// sequence table). A LookupError is reported as "not found" like CPython.
func lookupTranslation(table Object, r rune) (Object, bool, error) {
	res, err := getItem(table, Int(r))
	if err != nil {
		if isLookupError(err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return res, true, nil
}

// Translate returns a copy of s translated through table, matching CPython
// 3.15 str.translate(): table is a mapping keyed by code point or a
// 256-character translation table (any object with __getitem__), entries may
// be str, int, or None (delete). Tables returned by gpython's str.maketrans
// are sequences indexed by code point, so they work here.
func (s String) Translate(args Tuple) (Object, error) {
	var table Object
	if err := ParseTuple(args, "O:translate", &table); err != nil {
		return nil, err
	}
	var out strings.Builder
	for _, r := range string(s) {
		val, found, err := lookupTranslation(table, r)
		if err != nil {
			return nil, err
		}
		if !found {
			out.WriteRune(r)
			continue
		}
		switch v := val.(type) {
		case NoneType:
			// deleted
		case Int:
			cp := int(v)
			if cp < 0 || cp > unicode.MaxRune {
				return nil, ExceptionNewf(ValueError, "character mapping must be in range(0x110000)")
			}
			out.WriteRune(rune(cp))
		case *BigInt:
			cp, err := v.GoInt()
			if err != nil || cp < 0 || cp > unicode.MaxRune {
				return nil, ExceptionNewf(ValueError, "character mapping must be in range(0x110000)")
			}
			out.WriteRune(rune(cp))
		case String:
			out.WriteString(string(v))
		default:
			return nil, ExceptionNewf(TypeError, "character mapping must return integer, None or str")
		}
	}
	return String(out.String()), nil
}

// strMaketrans implements str.maketrans(x[, y[, z]]) for the static method.
// CPython returns a dict keyed by integer code points; gpython's dict only
// accepts string keys today, so this returns a 256-entry (or longer when a
// mapped code point exceeds 255) list used as a translation table by
// translate(). FIXME phase 8 (dict methods and key types): return a dict with
// integer keys once dict supports them. Deviation: one-argument mappings are
// gpython StringDicts keyed by 1-character strings rather than code point ints.
func strMaketrans(args Tuple) (Object, error) {
	if len(args) < 1 {
		return nil, ExceptionNewf(TypeError, "maketrans expected at least 1 argument, got %d", len(args))
	}
	if len(args) > 3 {
		return nil, ExceptionNewf(TypeError, "maketrans expected at most 3 arguments, got %d", len(args))
	}
	buildTable := func(size int) *List {
		l := NewListSized(size)
		for i := 0; i < size; i++ {
			l.Items[i] = String(string(rune(i)))
		}
		return l
	}
	if len(args) == 1 {
		mapping, ok := args[0].(StringDict)
		if !ok {
			return nil, ExceptionNewf(TypeError, "if you give only one argument to maketrans it must be a dict")
		}
		maxOrd := 255
		type pair struct {
			ord rune
			val Object
		}
		var pairs []pair
		for _, item := range mapping.Items() {
			key := item.Key
			runes := []rune(key)
			if len(runes) != 1 {
				return nil, ExceptionNewf(ValueError, "string keys in translatetable must be of length 1")
			}
			ord := runes[0]
			if int(ord) > maxOrd {
				maxOrd = int(ord)
			}
			pairs = append(pairs, pair{ord: ord, val: item.Value})
		}
		table := buildTable(maxOrd + 1)
		for _, p := range pairs {
			table.Items[p.ord] = p.val
		}
		return table, nil
	}
	xObj, ok := args[0].(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "maketrans() argument 1 must be str, not %s", args[0].Type().Name)
	}
	yObj, ok := args[1].(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "maketrans() argument 2 must be str, not %s", args[1].Type().Name)
	}
	x := []rune(string(xObj))
	y := []rune(string(yObj))
	if len(x) != len(y) {
		return nil, ExceptionNewf(ValueError, "the first two maketrans arguments must have equal length")
	}
	maxOrd := 255
	for _, r := range x {
		if int(r) > maxOrd {
			maxOrd = int(r)
		}
	}
	var z []rune
	if len(args) == 3 {
		zObj, ok := args[2].(String)
		if !ok {
			return nil, ExceptionNewf(TypeError, "maketrans() argument 3 must be str, not %s", args[2].Type().Name)
		}
		z = []rune(string(zObj))
		for _, r := range z {
			if int(r) > maxOrd {
				maxOrd = int(r)
			}
		}
	}
	table := buildTable(maxOrd + 1)
	for i, rx := range x {
		table.Items[rx] = String(string(y[i]))
	}
	for _, rz := range z {
		table.Items[rz] = None
	}
	return table, nil
}

// asciiEscapeString escapes non-ASCII runes of a repr string the way !a does.
func asciiEscapeString(s string) string {
	var out strings.Builder
	for _, r := range s {
		switch {
		case r < 0x80:
			out.WriteRune(r)
		case r < 0x100:
			fmt.Fprintf(&out, `\x%02x`, r)
		case r < 0x10000:
			fmt.Fprintf(&out, `\u%04x`, r)
		default:
			fmt.Fprintf(&out, `\U%08x`, r)
		}
	}
	return out.String()
}

func init() {
	StringType.Dict.Set("capitalize", MustNewMethod("capitalize", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("capitalize", args); err != nil {
			return nil, err
		}
		return self.(String).Capitalize()
	}, 0, `capitalize() -> str
Return a capitalized version of the string: the first character is
titlecased and the remaining characters are lowercased.`))

	StringType.Dict.Set("casefold", MustNewMethod("casefold", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("casefold", args); err != nil {
			return nil, err
		}
		return self.(String).Casefold()
	}, 0, `casefold() -> str
Return a version of the string suitable for caseless comparisons.`))

	StringType.Dict.Set("center", MustNewMethod("center", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Center(args, kwargs)
	}, 0, `center(width[, fillchar]) -> str
Return S centered in a string of length width. Padding is done using the
specified fill character (default is a space).`))

	StringType.Dict.Set("encode", MustNewMethod("encode", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Encode(args, kwargs)
	}, 0, `encode(encoding='utf-8', errors='strict') -> bytes
Encode the string using the given encoding. Only utf-8, ascii and latin-1
are implemented until the codecs module exists (phase 53).`))

	StringType.Dict.Set("expandtabs", MustNewMethod("expandtabs", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Expandtabs(args, kwargs)
	}, 0, `expandtabs(tabsize=8) -> str
Return a copy of the string where all tab characters are expanded using
spaces.`))

	StringType.Dict.Set("format", MustNewMethod("format", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Format(args, kwargs)
	}, 0, `format(*args, **kwargs) -> str
Return a formatted version of the string, using substitutions from args and
kwargs. Nested format specifications and custom __format__ are not implemented
(they raise NotImplementedError).`))

	StringType.Dict.Set("format_map", MustNewMethod("format_map", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).FormatMap(args, kwargs)
	}, 0, `format_map(mapping) -> str
Return a formatted version of the string, using substitutions from mapping.`))

	StringType.Dict.Set("index", MustNewMethod("index", func(self Object, args Tuple) (Object, error) {
		return self.(String).Index(args)
	}, 0, `index(sub[, start[, end]]) -> int
Return the lowest index in S where substring sub is found. Raise ValueError
if the substring is not found.`))

	StringType.Dict.Set("isalnum", MustNewMethod("isalnum", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("isalnum", args); err != nil {
			return nil, err
		}
		return self.(String).Isalnum()
	}, 0, `isalnum() -> bool
Return True if the string is an alpha-numeric string and is not empty.`))

	StringType.Dict.Set("isalpha", MustNewMethod("isalpha", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("isalpha", args); err != nil {
			return nil, err
		}
		return self.(String).Isalpha()
	}, 0, `isalpha() -> bool
Return True if the string is an alphabetic string and is not empty.`))

	StringType.Dict.Set("isascii", MustNewMethod("isascii", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("isascii", args); err != nil {
			return nil, err
		}
		return self.(String).Isascii()
	}, 0, `isascii() -> bool
Return True if all characters in the string are ASCII.`))

	StringType.Dict.Set("isdecimal", MustNewMethod("isdecimal", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("isdecimal", args); err != nil {
			return nil, err
		}
		return self.(String).Isdecimal()
	}, 0, `isdecimal() -> bool
Return True if the string is a decimal string and is not empty.`))

	StringType.Dict.Set("isdigit", MustNewMethod("isdigit", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("isdigit", args); err != nil {
			return nil, err
		}
		return self.(String).Isdigit()
	}, 0, `isdigit() -> bool
Return True if the string is a digit string and is not empty.`))

	StringType.Dict.Set("isidentifier", MustNewMethod("isidentifier", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("isidentifier", args); err != nil {
			return nil, err
		}
		return self.(String).Isidentifier()
	}, 0, `isidentifier() -> bool
Return True if the string is a valid Python identifier.`))

	StringType.Dict.Set("islower", MustNewMethod("islower", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("islower", args); err != nil {
			return nil, err
		}
		return self.(String).Islower()
	}, 0, `islower() -> bool
Return True if all cased characters in the string are lowercase and there is
at least one cased character.`))

	StringType.Dict.Set("isnumeric", MustNewMethod("isnumeric", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("isnumeric", args); err != nil {
			return nil, err
		}
		return self.(String).Isnumeric()
	}, 0, `isnumeric() -> bool
Return True if the string is a numeric string and is not empty.`))

	StringType.Dict.Set("isprintable", MustNewMethod("isprintable", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("isprintable", args); err != nil {
			return nil, err
		}
		return self.(String).Isprintable()
	}, 0, `isprintable() -> bool
Return True if all characters in the string are printable.`))

	StringType.Dict.Set("isspace", MustNewMethod("isspace", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("isspace", args); err != nil {
			return nil, err
		}
		return self.(String).Isspace()
	}, 0, `isspace() -> bool
Return True if the string is a whitespace string and is not empty.`))

	StringType.Dict.Set("istitle", MustNewMethod("istitle", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("istitle", args); err != nil {
			return nil, err
		}
		return self.(String).Istitle()
	}, 0, `istitle() -> bool
Return True if the string is a titlecased string and there is at least one
character.`))

	StringType.Dict.Set("isupper", MustNewMethod("isupper", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("isupper", args); err != nil {
			return nil, err
		}
		return self.(String).Isupper()
	}, 0, `isupper() -> bool
Return True if all cased characters in the string are uppercase and there is
at least one cased character.`))

	StringType.Dict.Set("ljust", MustNewMethod("ljust", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Ljust(args, kwargs)
	}, 0, `ljust(width[, fillchar]) -> str
Return S left-justified in a string of length width.`))

	StringType.Dict.Set("maketrans", MustNewMethod("maketrans", func(self Object, args Tuple) (Object, error) {
		return strMaketrans(args)
	}, METH_STATIC, `maketrans(x[, y[, z]]) -> table
Return a translation table usable for str.translate(). Deviation: gpython
returns a sequence translation table rather than a dict with int keys.`))

	StringType.Dict.Set("partition", MustNewMethod("partition", func(self Object, args Tuple) (Object, error) {
		return self.(String).Partition(args)
	}, 0, `partition(sep) -> (left, sep, right)
Search for sep and return the part before it, sep itself and the part after.`))

	StringType.Dict.Set("removeprefix", MustNewMethod("removeprefix", func(self Object, args Tuple) (Object, error) {
		return self.(String).Removeprefix(args)
	}, 0, `removeprefix(prefix) -> str
Return a str with the given prefix string removed if present.`))

	StringType.Dict.Set("removesuffix", MustNewMethod("removesuffix", func(self Object, args Tuple) (Object, error) {
		return self.(String).Removesuffix(args)
	}, 0, `removesuffix(suffix) -> str
Return a str with the given suffix string removed if present.`))

	StringType.Dict.Set("rfind", MustNewMethod("rfind", func(self Object, args Tuple) (Object, error) {
		return self.(String).Rfind(args)
	}, 0, `rfind(sub[, start[, end]]) -> int
Return the highest index in S where substring sub is found, or -1.`))

	StringType.Dict.Set("rindex", MustNewMethod("rindex", func(self Object, args Tuple) (Object, error) {
		return self.(String).Rindex(args)
	}, 0, `rindex(sub[, start[, end]]) -> int
Return the highest index in S where substring sub is found. Raise ValueError
if the substring is not found.`))

	StringType.Dict.Set("rjust", MustNewMethod("rjust", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Rjust(args, kwargs)
	}, 0, `rjust(width[, fillchar]) -> str
Return S right-justified in a string of length width.`))

	StringType.Dict.Set("rpartition", MustNewMethod("rpartition", func(self Object, args Tuple) (Object, error) {
		return self.(String).Rpartition(args)
	}, 0, `rpartition(sep) -> (left, sep, right)
Search for the last occurrence of sep and return the three parts.`))

	StringType.Dict.Set("rsplit", MustNewMethod("rsplit", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Rsplit(args, kwargs)
	}, 0, `rsplit(sep=None, maxsplit=-1) -> list of strings
Return a list of the words in the string, splitting from the right.`))

	StringType.Dict.Set("splitlines", MustNewMethod("splitlines", func(self Object, args Tuple, kwargs StringDict) (Object, error) {
		return self.(String).Splitlines(args, kwargs)
	}, 0, `splitlines(keepends=False) -> list of strings
Return a list of the lines in the string, breaking at line boundaries.`))

	StringType.Dict.Set("swapcase", MustNewMethod("swapcase", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("swapcase", args); err != nil {
			return nil, err
		}
		return self.(String).Swapcase()
	}, 0, `swapcase() -> str
Return a copy of the string with uppercase characters converted to lowercase
and vice versa.`))

	StringType.Dict.Set("title", MustNewMethod("title", func(self Object, args Tuple) (Object, error) {
		if err := noArgsMethod("title", args); err != nil {
			return nil, err
		}
		return self.(String).Title()
	}, 0, `title() -> str
Return a titlecased version of the string.`))

	StringType.Dict.Set("translate", MustNewMethod("translate", func(self Object, args Tuple) (Object, error) {
		return self.(String).Translate(args)
	}, 0, `translate(table) -> str
Return a copy of the string where each character is mapped through table,
which is a mapping keyed by code point or a sequence translation table.`))

	StringType.Dict.Set("zfill", MustNewMethod("zfill", func(self Object, args Tuple) (Object, error) {
		return self.(String).Zfill(args)
	}, 0, `zfill(width) -> str
Pad a numeric string with zeros on the left to fill a field of the specified
width.`))
}

// strFormatSpec is the parsed form of the [[fill]align][sign][z][#][0][width]
// [grouping_option][.precision][type] format mini-language used by str.format
// and str.format_map.
type strFormatSpec struct {
	fill      rune
	fillSet   bool
	align     byte
	sign      byte
	z         bool
	alt       bool
	zero      bool
	width     int
	grouping  byte
	precision int
	typ       byte
}

// isAlignByte reports whether c is one of the format alignment characters.
func isAlignByte(c rune) bool {
	return c == '<' || c == '>' || c == '=' || c == '^'
}

// parseStrFormatSpec parses the format mini-language. It returns CPython's
// ValueError for malformed specifications, naming the type of the object
// being formatted ("Invalid format specifier '...' for object of type '...'");
// unknown type codes are left for the per-type formatter so that the error
// names the object's type as well.
func parseStrFormatSpec(spec, typeName string) (strFormatSpec, error) {
	sp := strFormatSpec{precision: -1}
	r := []rune(spec)
	i := 0
	if len(r) >= 2 && isAlignByte(r[1]) {
		sp.fill = r[0]
		sp.fillSet = true
		sp.align = byte(r[1])
		i = 2
	} else if len(r) >= 1 && isAlignByte(r[0]) {
		sp.align = byte(r[0])
		i = 1
	}
	if i < len(r) && (r[i] == '+' || r[i] == '-' || r[i] == ' ') {
		sp.sign = byte(r[i])
		i++
	}
	if i < len(r) && r[i] == 'z' {
		sp.z = true
		i++
	}
	if i < len(r) && r[i] == '#' {
		sp.alt = true
		i++
	}
	if i < len(r) && r[i] == '0' {
		sp.zero = true
		i++
	}
	start := i
	for i < len(r) && r[i] >= '0' && r[i] <= '9' {
		i++
	}
	if i > start {
		w, err := strconv.Atoi(string(r[start:i]))
		if err != nil {
			return sp, ExceptionNewf(ValueError, "Invalid format specifier '%s' for object of type '%s'", spec, typeName)
		}
		sp.width = w
	}
	if i < len(r) && (r[i] == ',' || r[i] == '_') {
		sp.grouping = byte(r[i])
		i++
	}
	if i < len(r) && r[i] == '.' {
		i++
		start = i
		for i < len(r) && r[i] >= '0' && r[i] <= '9' {
			i++
		}
		if i == start {
			return sp, ExceptionNewf(ValueError, "Format specifier missing precision")
		}
		p, err := strconv.Atoi(string(r[start:i]))
		if err != nil {
			return sp, ExceptionNewf(ValueError, "Invalid format specifier '%s' for object of type '%s'", spec, typeName)
		}
		sp.precision = p
	}
	if i < len(r) {
		if i != len(r)-1 {
			return sp, ExceptionNewf(ValueError, "Invalid format specifier '%s' for object of type '%s'", spec, typeName)
		}
		sp.typ = byte(r[i])
	}
	return sp, nil
}

// groupDigits inserts sep every groupSize digits from the right.
func groupDigits(digits string, groupSize int, sep byte) string {
	n := len(digits)
	if n <= groupSize {
		return digits
	}
	first := n % groupSize
	if first == 0 {
		first = groupSize
	}
	var out strings.Builder
	out.WriteString(digits[:first])
	for i := first; i < n; i += groupSize {
		out.WriteByte(sep)
		out.WriteString(digits[i : i+groupSize])
	}
	return out.String()
}

// padNumeric applies the alignment, fill character and width of sp to a
// numeric result split into signPrefix (sign and 0x/0o/0b prefix) and digits.
// '=' alignment inserts the fill between the sign/prefix and the digits, which
// is what the zero flag means for numbers.
func padNumeric(signPrefix, digits string, sp strFormatSpec) string {
	align := sp.align
	fill := ' '
	if sp.fillSet {
		fill = sp.fill
	}
	if align == 0 {
		if sp.zero {
			align = '='
			if !sp.fillSet {
				fill = '0'
			}
		} else {
			align = '>'
		}
	}
	body := signPrefix + digits
	pad := sp.width - utf8.RuneCountInString(body)
	if pad <= 0 {
		return body
	}
	switch align {
	case '<':
		return body + strings.Repeat(string(fill), pad)
	case '>':
		return strings.Repeat(string(fill), pad) + body
	case '^':
		left := pad / 2
		right := pad - left
		return strings.Repeat(string(fill), left) + body + strings.Repeat(string(fill), right)
	case '=':
		return signPrefix + strings.Repeat(string(fill), pad) + digits
	}
	return body
}

// allZeroDigits reports whether the formatted magnitude contains no non-zero
// digit, which is how the 'z' flag detects negative zero after rounding.
func allZeroDigits(s string) bool {
	for _, r := range s {
		if r >= '1' && r <= '9' {
			return false
		}
	}
	return true
}

// groupFloatMag inserts the grouping separator into the integer part of a
// fixed-point magnitude, leaving a trailing percent sign in place.
func groupFloatMag(mag string, sep byte) string {
	suffix := ""
	if strings.HasSuffix(mag, "%") {
		suffix = "%"
		mag = mag[:len(mag)-1]
	}
	intPart := mag
	frac := ""
	if idx := strings.IndexByte(mag, '.'); idx >= 0 {
		intPart = mag[:idx]
		frac = mag[idx:]
	}
	return groupDigits(intPart, 3, sep) + frac + suffix
}

// reprFloatAbs reproduces CPython's repr/str formatting of a finite
// non-negative float: shortest round-trip digits, fixed notation unless the
// decimal exponent is below -4 or at least 16, and a trailing .0 for integral
// values in fixed notation.
func reprFloatAbs(v float64) string {
	e := strconv.FormatFloat(v, 'e', -1, 64)
	idx := strings.IndexByte(e, 'e')
	mant := e[:idx]
	exp, _ := strconv.Atoi(e[idx+1:])
	if len(mant) >= 2 && strings.HasSuffix(mant, ".") {
		// unreachable with Go's shortest formatting, kept for safety
		mant = mant[:len(mant)-1]
	}
	if exp < -4 || exp >= 16 {
		return e
	}
	f := strconv.FormatFloat(v, 'f', -1, 64)
	if !strings.Contains(f, ".") {
		f += ".0"
	}
	return f
}

// formatFloatSpec formats a float for str.format using the parsed spec. Types
// e, E, f, F, g, G and % use Go's strconv formatting, whose shortest/exponent
// rules match CPython; the empty type uses CPython's repr rules via
// reprFloatAbs.
func formatFloatSpec(v float64, sp strFormatSpec, typeName string) (string, error) {
	typ := sp.typ
	switch typ {
	case 0, 'e', 'E', 'f', 'F', 'g', 'G', '%', 'n':
	default:
		return "", ExceptionNewf(ValueError, "Unknown format code '%c' for object of type '%s'", typ, typeName)
	}
	neg := math.Signbit(v)
	magAbs := math.Abs(v)
	upper := typ == 'E' || typ == 'F' || typ == 'G'
	var mag string
	if math.IsInf(magAbs, 0) || math.IsNaN(magAbs) {
		if math.IsNaN(magAbs) {
			if upper {
				mag = "NAN"
			} else {
				mag = "nan"
			}
		} else {
			if upper {
				mag = "INF"
			} else {
				mag = "inf"
			}
		}
		if typ == '%' {
			mag += "%"
		}
	} else {
		prec := sp.precision
		effTyp := typ
		if typ == 'n' {
			effTyp = 'g'
		}
		switch effTyp {
		case 0:
			if prec >= 0 {
				p := prec
				if p == 0 {
					p = 1
				}
				mag = strconv.FormatFloat(magAbs, 'g', p, 64)
				if !strings.ContainsAny(mag, ".eE") {
					mag += ".0"
				}
			} else {
				mag = reprFloatAbs(magAbs)
			}
		case 'e', 'E':
			p := 6
			if prec >= 0 {
				p = prec
			}
			mag = strconv.FormatFloat(magAbs, 'e', p, 64)
			if typ == 'E' {
				mag = strings.Replace(mag, "e", "E", 1)
			}
		case 'f', 'F':
			p := 6
			if prec >= 0 {
				p = prec
			}
			mag = strconv.FormatFloat(magAbs, 'f', p, 64)
		case 'g', 'G':
			p := 6
			if prec >= 0 {
				p = prec
			}
			if p == 0 {
				p = 1
			}
			mag = strconv.FormatFloat(magAbs, 'g', p, 64)
			if typ == 'G' {
				mag = strings.Replace(mag, "e", "E", 1)
			}
		case '%':
			p := 6
			if prec >= 0 {
				p = prec
			}
			mag = strconv.FormatFloat(magAbs*100, 'f', p, 64) + "%"
		}
		if sp.grouping != 0 && !strings.ContainsAny(mag, "eE") {
			mag = groupFloatMag(mag, sp.grouping)
		}
	}
	sign := ""
	if neg {
		sign = "-"
	} else if sp.sign == '+' {
		sign = "+"
	} else if sp.sign == ' ' {
		sign = " "
	}
	if sp.z && sign == "-" && !math.IsInf(magAbs, 0) && !math.IsNaN(magAbs) && allZeroDigits(mag) {
		sign = ""
	}
	return padNumeric(sign, mag, sp), nil
}

// formatIntSpec formats an integer (Int, BigInt or Bool) for str.format.
func formatIntSpec(n *big.Int, sp strFormatSpec, typeName string) (string, error) {
	typ := sp.typ
	if typ == 0 {
		typ = 'd'
	}
	switch typ {
	case 'd', 'b', 'o', 'x', 'X', 'n', 'c':
	default:
		return "", ExceptionNewf(ValueError, "Unknown format code '%c' for object of type '%s'", typ, typeName)
	}
	if sp.z {
		return "", ExceptionNewf(ValueError, "Negative zero coercion (z) not allowed in integer format specifier")
	}
	if sp.precision >= 0 {
		return "", ExceptionNewf(ValueError, "Precision not allowed in integer format specifier")
	}
	if typ == 'c' {
		if sp.sign != 0 {
			return "", ExceptionNewf(ValueError, "Sign not allowed with integer format specifier 'c'")
		}
		if sp.alt {
			return "", ExceptionNewf(ValueError, "Alternate form (#) not allowed with integer format specifier 'c'")
		}
		if sp.grouping != 0 {
			return "", ExceptionNewf(ValueError, "Cannot specify '%c' with 'c'.", sp.grouping)
		}
		if !n.IsInt64() {
			return "", ExceptionNewf(OverflowError, "%%c arg not in range(0x110000)")
		}
		cp := n.Int64()
		if cp < 0 || cp > 0x10FFFF {
			return "", ExceptionNewf(OverflowError, "%%c arg not in range(0x110000)")
		}
		return padNumeric("", string(rune(cp)), sp), nil
	}
	neg := n.Sign() < 0
	abs := new(big.Int).Abs(n)
	base := 10
	switch typ {
	case 'b':
		base = 2
	case 'o':
		base = 8
	case 'x', 'X':
		base = 16
	}
	digits := abs.Text(base)
	if typ == 'X' {
		digits = strings.ToUpper(digits)
	}
	prefix := ""
	if sp.alt {
		switch typ {
		case 'b':
			prefix = "0b"
		case 'o':
			prefix = "0o"
		case 'x':
			prefix = "0x"
		case 'X':
			prefix = "0X"
		}
	}
	sign := ""
	if neg {
		sign = "-"
	} else if sp.sign == '+' {
		sign = "+"
	} else if sp.sign == ' ' {
		sign = " "
	}
	if sp.grouping != 0 {
		gsize := 3
		switch typ {
		case 'b', 'o', 'x', 'X':
			gsize = 4
		}
		if sp.zero && (sp.align == 0 || sp.align == '=') && !sp.fillSet {
			for utf8.RuneCountInString(sign+prefix+groupDigits(digits, gsize, sp.grouping)) < sp.width {
				digits = "0" + digits
			}
		}
		digits = groupDigits(digits, gsize, sp.grouping)
	}
	return padNumeric(sign+prefix, digits, sp), nil
}

// formatIntegerOrFloat routes an integer-valued object to the float or integer
// formatter depending on the presentation type.
func formatIntegerOrFloat(n *big.Int, f float64, sp strFormatSpec, typeName string) (string, error) {
	switch sp.typ {
	case 'e', 'E', 'f', 'F', 'g', 'G', '%':
		return formatFloatSpec(f, sp, typeName)
	}
	return formatIntSpec(n, sp, typeName)
}

// formatStringSpec formats a str value for str.format.
func formatStringSpec(s string, sp strFormatSpec) (string, error) {
	if sp.typ != 0 && sp.typ != 's' {
		return "", ExceptionNewf(ValueError, "Unknown format code '%c' for object of type 'str'", sp.typ)
	}
	if sp.sign != 0 {
		return "", ExceptionNewf(ValueError, "Sign not allowed in string format specifier")
	}
	if sp.alt {
		return "", ExceptionNewf(ValueError, "Alternate form (#) not allowed in string format specifier")
	}
	if sp.z {
		return "", ExceptionNewf(ValueError, "Negative zero coercion (z) not allowed in string format specifier")
	}
	if sp.grouping != 0 {
		return "", ExceptionNewf(ValueError, "Cannot specify '%c' with 's'.", sp.grouping)
	}
	if sp.align == '=' {
		return "", ExceptionNewf(ValueError, "'=' alignment not allowed in string format specifier")
	}
	runes := []rune(s)
	if sp.precision >= 0 && sp.precision < len(runes) {
		runes = runes[:sp.precision]
	}
	align := sp.align
	fill := ' '
	if sp.fillSet {
		fill = sp.fill
	}
	if sp.zero && !sp.fillSet {
		fill = '0'
	}
	if align == 0 {
		align = '<'
	}
	body := string(runes)
	pad := sp.width - len(runes)
	if pad <= 0 {
		return body, nil
	}
	switch align {
	case '<':
		return body + strings.Repeat(string(fill), pad), nil
	case '>':
		return strings.Repeat(string(fill), pad) + body, nil
	case '^':
		left := pad / 2
		right := pad - left
		return strings.Repeat(string(fill), left) + body + strings.Repeat(string(fill), right), nil
	}
	return body, nil
}

// formatStrValueTypeName is the type name CPython 3.15 uses in str.format's
// format-spec errors for the builtin types formatStrValue implements.
func formatStrValueTypeName(value Object) string {
	switch value.(type) {
	case String:
		return "str"
	case Bool:
		return "bool"
	case Int, *BigInt:
		return "int"
	case Float:
		return "float"
	default:
		return value.Type().Name
	}
}

// formatStrValue formats one value for str.format with the given raw format
// specification. String, int, bool and float are implemented; any other type
// uses __format__ when it implements the Go interface, and otherwise default
// (empty) formatting uses str() while a non-empty spec raises
// NotImplementedError as recorded in the FIXME below.
func formatStrValue(value Object, rawSpec string) (string, error) {
	sp, err := parseStrFormatSpec(rawSpec, formatStrValueTypeName(value))
	if err != nil {
		return "", err
	}
	switch v := value.(type) {
	case String:
		return formatStringSpec(string(v), sp)
	case Bool:
		if rawSpec == "" {
			if v {
				return "True", nil
			}
			return "False", nil
		}
		n := big.NewInt(0)
		if v {
			n = big.NewInt(1)
		}
		return formatIntegerOrFloat(n, float64(n.Int64()), sp, "bool")
	case Int:
		n := big.NewInt(int64(v))
		return formatIntegerOrFloat(n, float64(v), sp, "int")
	case *BigInt:
		b := (*big.Int)(v)
		n := new(big.Int).Set(b)
		f, _ := b.Float64()
		return formatIntegerOrFloat(n, f, sp, "int")
	case Float:
		return formatFloatSpec(float64(v), sp, "float")
	default:
		// FIXME phase 5 format corner: custom Python classes with
		// __format__ and objects that need a non-empty format spec are not
		// implemented; CPython delegates to type.__format__. Raise
		// NotImplementedError so the gap is visible, and keep this case out
		// of the Python differential tests.
		if rawSpec == "" {
			return StrAsString(value)
		}
		if I, ok := value.(I__format__); ok {
			res, err := I.M__format__(String(rawSpec))
			if err != nil {
				return "", err
			}
			str, ok := res.(String)
			if !ok {
				return "", ExceptionNewf(TypeError, "__format__ must return a str, not %s", res.Type().Name)
			}
			return string(str), nil
		}
		return "", ExceptionNewf(NotImplementedError, "custom __format__ is not implemented for type '%s'", value.Type().Name)
	}
}

// isAllDigitsStr reports whether s is a non-empty run of ASCII digits.
func isAllDigitsStr(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// formatFieldKey parses the text between [ and ] in a format field. All-digit
// (and optionally signed digit) keys are integer indices, anything else is a
// string key.
func formatFieldKey(key string) Object {
	if key != "" {
		digits := key
		if digits[0] == '+' || digits[0] == '-' {
			digits = digits[1:]
		}
		if isAllDigitsStr(digits) {
			if idx, err := strconv.Atoi(key); err == nil {
				return Int(idx)
			}
		}
	}
	return String(key)
}

// resolveFormatField resolves a field name of the form
// arg_name(.attr | [index])* against resolve.
func resolveFormatField(fieldName string, resolve func(string) (Object, error)) (Object, error) {
	baseEnd := 0
	for baseEnd < len(fieldName) && fieldName[baseEnd] != '.' && fieldName[baseEnd] != '[' {
		baseEnd++
	}
	obj, err := resolve(fieldName[:baseEnd])
	if err != nil {
		return nil, err
	}
	rest := fieldName[baseEnd:]
	for rest != "" {
		switch rest[0] {
		case '.':
			rest = rest[1:]
			end := 0
			for end < len(rest) && rest[end] != '.' && rest[end] != '[' {
				end++
			}
			if end == 0 {
				return nil, ExceptionNewf(ValueError, "Empty attribute in format string")
			}
			obj, err = GetAttrString(obj, rest[:end])
			if err != nil {
				return nil, err
			}
			rest = rest[end:]
		case '[':
			rest = rest[1:]
			end := strings.IndexByte(rest, ']')
			if end < 0 {
				return nil, ExceptionNewf(ValueError, "Missing ']' in format string")
			}
			obj, err = getItem(obj, formatFieldKey(rest[:end]))
			if err != nil {
				return nil, err
			}
			rest = rest[end+1:]
		default:
			return nil, ExceptionNewf(ValueError, "Invalid format field")
		}
	}
	return obj, nil
}

// formatWithResolver walks a format string, expanding replacement fields
// through resolve. It handles {{ and }} escapes, !s/!r/!a conversions, and
// raises NotImplementedError for nested format specifications (FIXME phase 5
// format corner).
func formatWithResolver(format string, resolve func(string) (Object, error)) (string, error) {
	var out strings.Builder
	for i := 0; i < len(format); {
		c := format[i]
		if c == '{' {
			if i+1 < len(format) && format[i+1] == '{' {
				out.WriteByte('{')
				i += 2
				continue
			}
			j := i + 1
			depth := 0
			for j < len(format) {
				if format[j] == '{' {
					depth++
				} else if format[j] == '}' {
					if depth == 0 {
						break
					}
					depth--
				}
				j++
			}
			if j >= len(format) {
				return "", ExceptionNewf(ValueError, "Single '{' encountered in format string")
			}
			field := format[i+1 : j]
			nameEnd := 0
			for nameEnd < len(field) && field[nameEnd] != '!' && field[nameEnd] != ':' {
				nameEnd++
			}
			fieldName := field[:nameEnd]
			rest := field[nameEnd:]
			conv := byte(0)
			spec := ""
			if strings.HasPrefix(rest, "!") {
				if len(rest) < 2 {
					return "", ExceptionNewf(ValueError, "end of string while looking for conversion specifier")
				}
				conv = rest[1]
				if conv != 'r' && conv != 's' && conv != 'a' {
					return "", ExceptionNewf(ValueError, "Unknown conversion specifier %c", conv)
				}
				rest = rest[2:]
			}
			if strings.HasPrefix(rest, ":") {
				spec = rest[1:]
				rest = ""
			}
			if rest != "" {
				return "", ExceptionNewf(ValueError, "Invalid format string")
			}
			if strings.ContainsAny(spec, "{}") {
				return "", ExceptionNewf(NotImplementedError, "nested format specifications are not implemented")
			}
			obj, err := resolveFormatField(fieldName, resolve)
			if err != nil {
				return "", err
			}
			if conv != 0 {
				var strVal string
				switch conv {
				case 's':
					strVal, err = StrAsString(obj)
				case 'r':
					strVal, err = ReprAsString(obj)
				case 'a':
					var repr string
					repr, err = ReprAsString(obj)
					if err == nil {
						strVal = asciiEscapeString(repr)
					}
				}
				if err != nil {
					return "", err
				}
				obj = String(strVal)
			}
			formatted, err := formatStrValue(obj, spec)
			if err != nil {
				return "", err
			}
			out.WriteString(formatted)
			i = j + 1
		} else if c == '}' {
			if i+1 < len(format) && format[i+1] == '}' {
				out.WriteByte('}')
				i += 2
				continue
			}
			return "", ExceptionNewf(ValueError, "Single '}' encountered in format string")
		} else {
			out.WriteByte(c)
			i++
		}
	}
	return out.String(), nil
}

// Format implements str.format(*args, **kwargs), supporting automatic,
// positional and keyword fields and the format mini-language. Nested format
// specifications and custom __format__ raise NotImplementedError (see the
// FIXME at formatStrValue); they match CPython's validation and messages for
// all other cases.
func (s String) Format(args Tuple, kwargs StringDict) (Object, error) {
	autoIndex := 0
	autoUsed := false
	manualUsed := false
	resolve := func(name string) (Object, error) {
		if name == "" {
			if manualUsed {
				return nil, ExceptionNewf(ValueError, "cannot switch from manual field specification to automatic field numbering")
			}
			autoUsed = true
			idx := autoIndex
			autoIndex++
			if idx >= len(args) {
				return nil, ExceptionNewf(IndexError, "Replacement index %d out of range for positional args tuple", idx)
			}
			return args[idx], nil
		}
		if isAllDigitsStr(name) {
			if autoUsed {
				return nil, ExceptionNewf(ValueError, "cannot switch from automatic field numbering to manual field specification")
			}
			manualUsed = true
			idx, err := strconv.Atoi(name)
			if err != nil || idx >= len(args) {
				return nil, ExceptionNewf(IndexError, "Replacement index %s out of range for positional args tuple", name)
			}
			return args[idx], nil
		}
		if val, ok := kwargs.Get(name); ok {
			return val, nil
		}
		return nil, ExceptionNewf(KeyError, "%v", String(name))
	}
	result, err := formatWithResolver(string(s), resolve)
	if err != nil {
		return nil, err
	}
	return String(result), nil
}

// FormatMap implements str.format_map(mapping), taking all field names from
// mapping. Positional fields raise ValueError("Format string contains
// positional fields") and a missing key raises KeyError, matching CPython
// 3.15. Nested format specs and custom __format__ share Format's
// NotImplementedError deviations.
func (s String) FormatMap(args Tuple, kwargs StringDict) (Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "format_map() takes exactly one argument (%d given)", len(args))
	}
	mapping := args[0]
	resolve := func(name string) (Object, error) {
		if name == "" || isAllDigitsStr(name) {
			return nil, ExceptionNewf(ValueError, "Format string contains positional fields")
		}
		return getItem(mapping, String(name))
	}
	result, err := formatWithResolver(string(s), resolve)
	if err != nil {
		return nil, err
	}
	return String(result), nil
}
