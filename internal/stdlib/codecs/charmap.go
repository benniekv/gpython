// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The charmap codec primitives and the EncodingMap object.

package codecs

import (
	"fmt"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// EncodingMap is the object _codecs.charmap_build returns for a decoding
// table that starts with NUL (every carried Lib/encodings table does). It maps
// a code point to the byte that encodes it.
//
// Deviation from CPython 3.15.2: charmap_build of a string that does not start
// with NUL returns a plain Python dict there; because gpython's dict keys are
// strings only, this implementation returns an EncodingMap for every table.
type EncodingMap struct {
	mapping map[rune]int
	size    int
}

// EncodingMapType is the builtins.EncodingMap type of charmap_build results.
var EncodingMapType = pytypes.NewTypeInModule("EncodingMap", "builtins",
	"Mapping object for a character mapping codec.")

// init readies the EncodingMap type and registers its size method.
func init() {
	EncodingMapType.Dict.Set("size", pytypes.MustNewMethod("size", encodingMapSize, 0, ""))
	if err := EncodingMapType.Ready(); err != nil {
		panic(err)
	}
}

// Type of this EncodingMap object.
func (m *EncodingMap) Type() *pytypes.Type { return EncodingMapType }

// M__repr__ renders an EncodingMap like CPython 3.15.
func (m *EncodingMap) M__repr__() (pytypes.Object, error) {
	return pytypes.String(fmt.Sprintf("<EncodingMap object at %p>", m)), nil
}

// encodingMapSize implements EncodingMap.size(). Deviation: CPython 3.15
// returns an internal table size (63, 207 or 335); gpython returns the number
// of mapped code points.
func encodingMapSize(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	m, ok := self.(*EncodingMap)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "descriptor 'size' requires an EncodingMap object")
	}
	return pytypes.Int(m.size), nil
}

// mapLookup looks key up in a Python mapping, treating KeyError, IndexError
// and LookupError as "not present" the way CPython's charmap primitives do.
func mapLookup(mapping pytypes.Object, key int) (pytypes.Object, bool, error) {
	v, err := pytypes.GetItem(mapping, pytypes.Int(key))
	if err != nil {
		if pytypes.IsException(pytypes.KeyError, err) || pytypes.IsException(pytypes.IndexError, err) ||
			pytypes.IsException(pytypes.LookupError, err) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return v, true, nil
}

// charmapBuild builds an EncodingMap from the first 256 code points of table.
// U+FFFE marks an undefined entry, as in the carried decoding tables.
func charmapBuild(table string) *EncodingMap {
	runes := []rune(table)
	m := &EncodingMap{mapping: make(map[rune]int)}
	n := len(runes)
	if n > 256 {
		n = 256
	}
	for i := 0; i < n; i++ {
		r := runes[i]
		if r == 0xFFFE {
			continue
		}
		m.mapping[r] = i
	}
	m.size = len(m.mapping)
	return m
}

// charmapBuildMethod implements _codecs.charmap_build(map).
func charmapBuildMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if _, err := moduleContext(self); err != nil {
		return nil, err
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_codecs.charmap_build() takes exactly one argument (%d given)", len(args))
	}
	s, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"charmap_build() argument must be str, not %s", args[0].Type().Name)
	}
	if len([]rune(string(s))) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "bad argument type for built-in operation")
	}
	return charmapBuild(string(s)), nil
}

// charmapEncodeValue reads one encoding mapping value: an int in 0..255, a
// bytes object emitted verbatim, or None for undefined.
func charmapEncodeValue(v pytypes.Object) (raw []byte, ok bool, err error) {
	switch x := v.(type) {
	case pytypes.NoneType:
		return nil, false, nil
	case pytypes.Int:
		n := int(x)
		if n < 0 || n > 255 {
			return nil, false, pytypes.ExceptionNewf(pytypes.TypeError, "character mapping must be in range(256)")
		}
		return []byte{byte(n)}, true, nil
	case pytypes.Bool:
		if x {
			return []byte{1}, true, nil
		}
		return []byte{0}, true, nil
	case pytypes.Bytes:
		return []byte(x), true, nil
	default:
		return nil, false, pytypes.ExceptionNewf(pytypes.TypeError,
			"character mapping must return integer, bytes or None, not %s", v.Type().Name)
	}
}

// charmapEncode maps s through mapping.
func charmapEncode(ctx pytypes.Context, s pytypes.String, errors string, mapping pytypes.Object) ([]byte, error) {
	runes := []rune(string(s))
	encodeRune := func(r rune) ([]byte, bool, error) {
		if mapping == nil || mapping == pytypes.None {
			if r >= 0 && r < 256 {
				return []byte{byte(r)}, true, nil
			}
			return nil, false, nil
		}
		if em, ok := mapping.(*EncodingMap); ok {
			idx, found := em.mapping[r]
			if !found {
				return nil, false, nil
			}
			return []byte{byte(idx)}, true, nil
		}
		v, found, err := mapLookup(mapping, int(r))
		if err != nil || !found {
			return nil, false, err
		}
		return charmapEncodeValue(v)
	}
	var out []byte
	for i := 0; i < len(runes); {
		raw, ok, err := encodeRune(runes[i])
		if err != nil {
			return nil, err
		}
		if ok {
			out = append(out, raw...)
			i++
			continue
		}
		// Group consecutive unmapped characters into one error span.
		j := i + 1
		for j < len(runes) {
			_, okj, errj := encodeRune(runes[j])
			if errj != nil {
				return nil, errj
			}
			if okj {
				break
			}
			j++
		}
		exc := pytypes.NewUnicodeEncodeError("charmap", s, i, j, "character maps to <undefined>")
		if errors == "strict" {
			return nil, exc
		}
		handler, err := lookupErrorHandler(ctx, errors)
		if err != nil {
			return nil, err
		}
		reply, err := callErrorHandler(handler, exc, false, len(runes))
		if err != nil {
			return nil, err
		}
		pos := reply.pos
		if pos <= i {
			pos = j
		}
		if reply.isBytes {
			out = append(out, reply.raw...)
			i = pos
			continue
		}
		// A str replacement must itself be encodable through the table.
		for _, rr := range reply.text {
			rawr, okr, errr := encodeRune(rr)
			if errr != nil {
				return nil, errr
			}
			if !okr {
				return nil, exc
			}
			out = append(out, rawr...)
		}
		i = pos
	}
	return out, nil
}

// charmapDecodeValue reads one decoding mapping value: None for undefined, an
// int code point, or a str appended verbatim.
func charmapDecodeValue(v pytypes.Object) (string, bool, error) {
	switch x := v.(type) {
	case pytypes.NoneType:
		return "", false, nil
	case pytypes.Int:
		n := int(x)
		if n < 0 || n > 0x10FFFF {
			return "", false, pytypes.ExceptionNewf(pytypes.TypeError, "character mapping must be in range(0x110000)")
		}
		return string(rune(n)), true, nil
	case pytypes.String:
		return string(x), true, nil
	default:
		return "", false, pytypes.ExceptionNewf(pytypes.TypeError,
			"character mapping must return integer, None or str")
	}
}

// charmapDecode maps input bytes through mapping.
func charmapDecode(ctx pytypes.Context, input []byte, errors string, mapping pytypes.Object) (string, error) {
	decodeByte := func(b byte) (string, bool, error) {
		if mapping == nil || mapping == pytypes.None {
			return string(rune(b)), true, nil
		}
		if table, ok := mapping.(pytypes.String); ok {
			runes := []rune(string(table))
			if int(b) >= len(runes) {
				return "", false, nil
			}
			r := runes[b]
			if r == 0xFFFE {
				return "", false, nil
			}
			return string(r), true, nil
		}
		v, found, err := mapLookup(mapping, int(b))
		if err != nil || !found {
			return "", false, err
		}
		return charmapDecodeValue(v)
	}
	var out strings.Builder
	for i := 0; i < len(input); {
		text, ok, err := decodeByte(input[i])
		if err != nil {
			return "", err
		}
		if ok {
			out.WriteString(text)
			i++
			continue
		}
		repl, pos, err := applyDecodeError(ctx, "charmap", input, i, i+1, "character maps to <undefined>", errors)
		if err != nil {
			return "", err
		}
		out.WriteString(repl)
		if pos <= i {
			pos = i + 1
		}
		i = pos
	}
	return out.String(), nil
}

// charmapEncodeMethod implements _codecs.charmap_encode(str, errors='strict',
// map=None).
func charmapEncodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	s, err := wantString("charmap_encode", args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("charmap_encode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	var mapping pytypes.Object
	if len(args) > 2 {
		mapping = args[2]
	} else if v, ok := kwargs.Get("mapping"); ok {
		mapping = v
	}
	b, err := charmapEncode(ctx, pytypes.String(s), errors, mapping)
	if err != nil {
		return nil, err
	}
	return bytesResult(b, len([]rune(s))), nil
}

// charmapDecodeMethod implements _codecs.charmap_decode(data,
// errors='strict', map=None).
func charmapDecodeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ctx, err := moduleContext(self)
	if err != nil {
		return nil, err
	}
	b, err := wantBytes(args, 0)
	if err != nil {
		return nil, err
	}
	errors, err := optionalStringArg("charmap_decode", args, kwargs, 1, "errors", "strict")
	if err != nil {
		return nil, err
	}
	var mapping pytypes.Object
	if len(args) > 2 {
		mapping = args[2]
	} else if v, ok := kwargs.Get("mapping"); ok {
		mapping = v
	}
	out, err := charmapDecode(ctx, []byte(b), errors, mapping)
	if err != nil {
		return nil, err
	}
	return strResult(out, len(b)), nil
}
