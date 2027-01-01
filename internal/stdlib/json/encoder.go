// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _json.Encoder type behind make_encoder and its JSON encoding engine.

package json

import (
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// encoderType is the _json.Encoder type exposed as _json.make_encoder.
var encoderType = pytypes.NewTypeInModule("Encoder", "_json",
	"Encoder(markers, default, encoder, indent, key_separator, item_separator, sort_keys, skipkeys, allow_nan)")

// Encoder is the callable object returned by _json.make_encoder.
type Encoder struct {
	markers    pytypes.Object
	defaultFn  pytypes.Object
	encoderFn  pytypes.Object
	indent     pytypes.Object
	keySep     string
	itemSep    string
	sortKeys   bool
	skipKeys   bool
	allowNan   bool
	hasIndent  bool
	indentText string
}

// Type returns the Encoder type.
func (e *Encoder) Type() *pytypes.Type { return encoderType }

// encoderArgNames are the clinic parameter names of make_encoder.
var encoderArgNames = []string{
	"markers", "default", "encoder", "indent", "key_separator",
	"item_separator", "sort_keys", "skipkeys", "allow_nan",
}

// jsonTypeName returns CPython's type name for an argument object: None for
// the None singleton, DisplayName otherwise.
func jsonTypeName(obj pytypes.Object) string {
	if obj == pytypes.Object(pytypes.None) {
		return "None"
	}
	return obj.Type().DisplayName()
}

// encoderNew implements _json.make_encoder(...).
func encoderNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > len(encoderArgNames) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"make_encoder() takes at most 9 arguments (%d given)", len(args))
	}
	vals := make([]pytypes.Object, len(encoderArgNames))
	copy(vals, args)
	for _, item := range kwargs.Items() {
		idx := -1
		for i, name := range encoderArgNames {
			if name == item.Key {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"make_encoder() got an unexpected keyword argument '%s'", item.Key)
		}
		if idx < len(args) {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"make_encoder() got multiple values for argument '%s'", item.Key)
		}
		vals[idx] = item.Value
	}
	for i, name := range encoderArgNames {
		if vals[i] == nil {
			continue
		}
		switch i {
		case 0:
			if vals[0] != pytypes.None {
				if _, ok := vals[0].(pytypes.StringDict); !ok {
					if _, ok := vals[0].(*pytypes.FrozenDict); !ok {
						return nil, pytypes.ExceptionNewf(pytypes.TypeError,
							"make_encoder() argument 1 must be dict or None, not %s", vals[0].Type().Name)
					}
				}
			}
		case 3:
			if vals[3] != pytypes.None {
				if _, ok := vals[3].(pytypes.String); !ok {
					return nil, pytypes.ExceptionNewf(pytypes.TypeError,
						"make_encoder() argument 4 must be str or None, not %s", jsonTypeName(vals[3]))
				}
			}
		case 4:
			if _, ok := vals[4].(pytypes.String); !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"make_encoder() argument 5 must be str, not %s", jsonTypeName(vals[4]))
			}
		case 5:
			if _, ok := vals[5].(pytypes.String); !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"make_encoder() argument 6 must be str, not %s", jsonTypeName(vals[5]))
			}
		}
		_ = name
	}
	for i, name := range encoderArgNames {
		if vals[i] == nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"make_encoder() missing required argument '%s' (pos %d)", name, i+1)
		}
	}
	keySep := vals[4].(pytypes.String)
	itemSep := vals[5].(pytypes.String)
	sortKeys, err := boolValue(vals[6])
	if err != nil {
		return nil, err
	}
	skipKeys, err := boolValue(vals[7])
	if err != nil {
		return nil, err
	}
	allowNan, err := boolValue(vals[8])
	if err != nil {
		return nil, err
	}
	e := &Encoder{
		markers: vals[0], defaultFn: vals[1], encoderFn: vals[2], indent: vals[3],
		keySep: string(keySep), itemSep: string(itemSep),
		sortKeys: sortKeys, skipKeys: skipKeys, allowNan: allowNan,
	}
	if vals[3] != pytypes.None {
		e.hasIndent = true
		e.indentText = string(vals[3].(pytypes.String))
	}
	return e, nil
}

// M__call__ implements the Encoder call (obj, _current_indent_level).
func (e *Encoder) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_iterencode() takes at most 2 arguments (%d given)", len(args))
	}
	var obj pytypes.Object
	var levelObj pytypes.Object
	if len(args) > 0 {
		obj = args[0]
	}
	if len(args) > 1 {
		levelObj = args[1]
	}
	for _, item := range kwargs.Items() {
		if item.Key == "_current_indent_level" && levelObj == nil {
			levelObj = item.Value
		}
	}
	if obj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_iterencode() missing required argument 'obj' (pos 1)")
	}
	if levelObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_iterencode() missing required argument '_current_indent_level' (pos 2)")
	}
	for _, item := range kwargs.Items() {
		if item.Key != "_current_indent_level" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"_iterencode() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	level, err := pytypes.IndexInt(levelObj)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	visited := map[interface{}]bool{}
	if err := e.encodeValue(&b, obj, level, visited); err != nil {
		return nil, err
	}
	return pytypes.Tuple{pytypes.String(b.String())}, nil
}

// markerKey returns a comparable identity key for container objects.
func markerKey(obj pytypes.Object) (interface{}, bool) {
	switch v := obj.(type) {
	case *pytypes.List:
		return v, true
	case pytypes.StringDict:
		return v, true
	case *pytypes.FrozenDict:
		return v, true
	}
	return nil, false
}

// encodeString calls the configured string encoder on a Python string.
func (e *Encoder) encodeString(s string) (string, error) {
	res, err := pytypes.Call(e.encoderFn, pytypes.Tuple{pytypes.String(s)}, pytypes.NewStringDict())
	if err != nil {
		return "", err
	}
	out, ok := res.(pytypes.String)
	if !ok {
		return "", pytypes.ExceptionNewf(pytypes.TypeError,
			"encoder returned non-str, not %s", res.Type().Name)
	}
	return string(out), nil
}

// encodeIndent writes the newline and indent for a given level.
func (e *Encoder) encodeIndent(b *strings.Builder, level int) {
	b.WriteByte('\n')
	for i := 0; i < level; i++ {
		b.WriteString(e.indentText)
	}
}

// encodeValue appends the JSON encoding of v to b.
func (e *Encoder) encodeValue(b *strings.Builder, v pytypes.Object, level int, visited map[interface{}]bool) error {
	switch val := v.(type) {
	case pytypes.String:
		s, err := e.encodeString(string(val))
		if err != nil {
			return err
		}
		b.WriteString(s)
		return nil
	case pytypes.NoneType:
		b.WriteString("null")
		return nil
	case pytypes.Bool:
		if val {
			b.WriteString("true")
		} else {
			b.WriteString("false")
		}
		return nil
	case pytypes.Int:
		b.WriteString(strconv.FormatInt(int64(val), 10))
		return nil
	case *pytypes.BigInt:
		s, err := pytypes.StrAsString(val)
		if err != nil {
			return err
		}
		b.WriteString(s)
		return nil
	case pytypes.Float:
		return e.encodeFloat(b, val)
	case *pytypes.List:
		return e.encodeSequence(b, val.Items, level, visited, val)
	case pytypes.Tuple:
		return e.encodeSequence(b, val, level, visited, val)
	case pytypes.StringDict:
		return e.encodeDict(b, val.ObjectItems(), level, visited, val)
	case *pytypes.FrozenDict:
		items := val.Items()
		pairs := make([]pytypes.DictPair, len(items))
		for i, item := range items {
			pairs[i] = pytypes.DictPair{Key: pytypes.String(item.Key), Value: item.Value}
		}
		return e.encodeDict(b, pairs, level, visited, val)
	}
	// The default hook converts unknown objects; a None default still gets
	// called, producing CPython's "'NoneType' object is not callable".
	res, err := pytypes.Call(e.defaultFn, pytypes.Tuple{v}, pytypes.NewStringDict())
	if err != nil {
		return err
	}
	return e.encodeValue(b, res, level, visited)
}

// encodeFloat writes a float using CPython's floatstr rules.
func (e *Encoder) encodeFloat(b *strings.Builder, f pytypes.Float) error {
	x := float64(f)
	if math.IsNaN(x) {
		if !e.allowNan {
			return pytypes.ExceptionNewf(pytypes.ValueError,
				"Out of range float values are not JSON compliant: nan")
		}
		b.WriteString("NaN")
		return nil
	}
	if math.IsInf(x, 1) {
		if !e.allowNan {
			return pytypes.ExceptionNewf(pytypes.ValueError,
				"Out of range float values are not JSON compliant: inf")
		}
		b.WriteString("Infinity")
		return nil
	}
	if math.IsInf(x, -1) {
		if !e.allowNan {
			return pytypes.ExceptionNewf(pytypes.ValueError,
				"Out of range float values are not JSON compliant: -inf")
		}
		b.WriteString("-Infinity")
		return nil
	}
	if x == 0 && math.Signbit(x) {
		b.WriteString("-0.0")
		return nil
	}
	rep, err := pytypes.ReprAsString(f)
	if err != nil {
		return err
	}
	b.WriteString(rep)
	return nil
}

// encodeSequence writes a list or tuple.
func (e *Encoder) encodeSequence(b *strings.Builder, items []pytypes.Object, level int, visited map[interface{}]bool, self pytypes.Object) error {
	if key, ok := markerKey(self); ok && e.markers != pytypes.Object(pytypes.None) {
		if visited[key] {
			return pytypes.ExceptionNewf(pytypes.ValueError, "Circular reference detected")
		}
		visited[key] = true
		defer delete(visited, key)
	}
	if len(items) == 0 {
		b.WriteString("[]")
		return nil
	}
	b.WriteByte('[')
	for i, item := range items {
		if i > 0 {
			b.WriteString(e.itemSep)
		}
		if e.hasIndent {
			e.encodeIndent(b, level+1)
		}
		if err := e.encodeValue(b, item, level+1, visited); err != nil {
			return err
		}
	}
	if e.hasIndent {
		e.encodeIndent(b, level)
	}
	b.WriteByte(']')
	return nil
}

// dictKeyString converts a dict key to its JSON key text, following
// CPython's skipkeys/bool/None rules.
func dictKeyString(key pytypes.Object, skipKeys bool) (string, bool, error) {
	switch k := key.(type) {
	case pytypes.String:
		return string(k), false, nil
	case pytypes.Bool:
		if k {
			return "true", false, nil
		}
		return "false", false, nil
	case pytypes.NoneType:
		return "null", false, nil
	case pytypes.Int:
		return strconv.FormatInt(int64(k), 10), false, nil
	case *pytypes.BigInt:
		s, err := pytypes.StrAsString(k)
		return s, false, err
	case pytypes.Float:
		s, err := pytypes.ReprAsString(k)
		return s, false, err
	}
	if skipKeys {
		return "", true, nil
	}
	return "", false, pytypes.ExceptionNewf(pytypes.TypeError,
		"keys must be str, int, float, bool or None, not %s", key.Type().Name)
}

// encodeDict writes a dict with its hooks, sorting and separators.
func (e *Encoder) encodeDict(b *strings.Builder, pairs []pytypes.DictPair, level int, visited map[interface{}]bool, self pytypes.Object) error {
	if key, ok := markerKey(self); ok && e.markers != pytypes.Object(pytypes.None) {
		if visited[key] {
			return pytypes.ExceptionNewf(pytypes.ValueError, "Circular reference detected")
		}
		visited[key] = true
		defer delete(visited, key)
	}
	if len(pairs) == 0 {
		b.WriteString("{}")
		return nil
	}
	if e.sortKeys {
		var sortErr error
		sort.SliceStable(pairs, func(i, j int) bool {
			if sortErr != nil {
				return false
			}
			res, err := pytypes.Lt(pairs[i].Key, pairs[j].Key)
			if err != nil {
				sortErr = pytypes.ExceptionNewf(pytypes.TypeError,
					"'<' not supported between instances of '%s' and '%s'",
					pairs[i].Key.Type().DisplayName(), pairs[j].Key.Type().DisplayName())
				return false
			}
			return res == pytypes.Object(pytypes.True)
		})
		if sortErr != nil {
			return sortErr
		}
	}
	b.WriteByte('{')
	wrote := 0
	for _, pair := range pairs {
		keyStr, skip, err := dictKeyString(pair.Key, e.skipKeys)
		if err != nil {
			return err
		}
		if skip {
			continue
		}
		if wrote > 0 {
			b.WriteString(e.itemSep)
		}
		if e.hasIndent {
			e.encodeIndent(b, level+1)
		}
		encKey, err := e.encodeString(keyStr)
		if err != nil {
			return err
		}
		b.WriteString(encKey)
		b.WriteString(e.keySep)
		if err := e.encodeValue(b, pair.Value, level+1, visited); err != nil {
			return err
		}
		wrote++
	}
	if e.hasIndent && wrote > 0 {
		e.encodeIndent(b, level)
	}
	b.WriteByte('}')
	return nil
}

// setupEncoderType prepares the Encoder type.
func setupEncoderType() {
	// The Encoder type is instantiated only through make_encoder; calling
	// the type directly runs encoderNew and needs no extra members.
}
