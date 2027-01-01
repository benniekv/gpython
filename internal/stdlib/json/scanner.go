// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// JSON scanning: scanstring and the Scanner type behind make_scanner.

package json

import (
	"fmt"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
)

// scannerType is the _json.Scanner type exposed as _json.make_scanner.
var scannerType = pytypes.NewTypeInModule("Scanner", "_json", "JSON scanner object")

// Scanner is the callable object returned by _json.make_scanner.
type Scanner struct {
	strict        pytypes.Object
	strictBool    bool
	parseFloat    pytypes.Object
	parseInt      pytypes.Object
	parseConstant pytypes.Object
	objectHook    pytypes.Object
	pairsHook     pytypes.Object
	arrayHook     pytypes.Object
	ctx           pytypes.Context
}

// Type returns the Scanner type.
func (sc *Scanner) Type() *pytypes.Type { return scannerType }

// isJSONSpace reports whether r is JSON whitespace.
func isJSONSpace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
}

// isDigit reports whether r is an ASCII decimal digit.
func isDigit(r rune) bool { return r >= '0' && r <= '9' }

// jsonError builds CPython 3.15's JSONDecodeError through json.decoder when
// the module is loaded (importing it lazily as CPython does), falling back to
// a plain ValueError when no context or decoder class is available.
func jsonError(ctx pytypes.Context, msg string, doc []rune, pos int) error {
	if ctx != nil {
		var mod *pytypes.Module
		if m, err := ctx.Store().GetModule("json.decoder"); err == nil {
			mod = m
		} else {
			obj, ierr := importbootstrap.ImportModuleLevelObject(ctx, "json.decoder",
				pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
			if ierr == nil {
				mod, _ = obj.(*pytypes.Module)
			}
		}
		if mod != nil {
			if excType, err := pytypes.GetAttrString(mod, "JSONDecodeError"); err == nil {
				res, cerr := pytypes.Call(excType, pytypes.Tuple{
					pytypes.String(msg), pytypes.String(runesToString(doc)), pytypes.Int(pos),
				}, pytypes.NewStringDict())
				if cerr == nil {
					if exc, ok := res.(*pytypes.Exception); ok {
						// gpython's Python-defined exception __init__ does
						// not update Exception.Args from ValueError.__init__,
						// so set CPython's formatted message directly.
						lineno := 1
						lastNL := -1
						for i := 0; i < pos && i < len(doc); i++ {
							if doc[i] == '\n' {
								lineno++
								lastNL = i
							}
						}
						colno := pos - lastNL
						exc.Args = pytypes.Tuple{pytypes.String(
							fmt.Sprintf("%s: line %d column %d (char %d)", msg, lineno, colno, pos))}
						return exc
					}
				}
			}
		}
	}
	return pytypes.ExceptionNewf(pytypes.ValueError, "%s", msg)
}

// stopIteration builds the StopIteration(idx) raised by the scanner when no
// value starts at idx.
func stopIteration(idx int) error {
	res, err := pytypes.ExceptionNew(pytypes.StopIteration,
		pytypes.Tuple{pytypes.Int(idx)}, pytypes.NewStringDict())
	if err == nil {
		if exc, ok := res.(*pytypes.Exception); ok {
			return exc
		}
	}
	return pytypes.ExceptionNewf(pytypes.StopIteration, "%d", idx)
}

// scanStringInternal scans a JSON string in runes starting at end (the index
// just after the opening quote), returning the decoded string and the index
// after the closing quote.
func scanStringInternal(r []rune, end int, strict bool, ctx pytypes.Context) (string, int, error) {
	if end < 0 || end > len(r) {
		return "", 0, pytypes.ExceptionNewf(pytypes.ValueError, "end is out of bounds")
	}
	begin := end - 1
	var out []rune
	for {
		if end >= len(r) {
			return "", 0, jsonError(ctx, "Unterminated string starting at", r, begin)
		}
		c := r[end]
		if c == '"' {
			return runesToString(out), end + 1, nil
		}
		if c != '\\' {
			if c < 0x20 && strict {
				return "", 0, jsonError(ctx, "Invalid control character at", r, end)
			}
			out = append(out, c)
			end++
			continue
		}
		escPos := end
		end++
		if end >= len(r) {
			return "", 0, jsonError(ctx, "Unterminated string starting at", r, begin)
		}
		esc := r[end]
		switch esc {
		case '"':
			out = append(out, '"')
			end++
		case '\\':
			out = append(out, '\\')
			end++
		case '/':
			out = append(out, '/')
			end++
		case 'b':
			out = append(out, '\b')
			end++
		case 'f':
			out = append(out, '\f')
			end++
		case 'n':
			out = append(out, '\n')
			end++
		case 'r':
			out = append(out, '\r')
			end++
		case 't':
			out = append(out, '\t')
			end++
		case 'u':
			uPos := end
			if end+4 >= len(r) {
				return "", 0, jsonError(ctx, "Invalid \\uXXXX escape", r, uPos)
			}
			uni := 0
			for k := 1; k <= 4; k++ {
				d := hexDigit(r[end+k])
				if d < 0 {
					return "", 0, jsonError(ctx, "Invalid \\uXXXX escape", r, uPos)
				}
				uni = uni<<4 | d
			}
			end += 5
			if uni >= 0xd800 && uni <= 0xdbff && end+1 < len(r) && r[end] == '\\' && r[end+1] == 'u' {
				u2Pos := end + 1
				if end+5 < len(r) {
					uni2 := 0
					ok := true
					for k := 1; k <= 4; k++ {
						d := hexDigit(r[end+1+k])
						if d < 0 {
							ok = false
							break
						}
						uni2 = uni2<<4 | d
					}
					if !ok {
						return "", 0, jsonError(ctx, "Invalid \\uXXXX escape", r, u2Pos)
					}
					if uni2 >= 0xdc00 && uni2 <= 0xdfff {
						uni = 0x10000 + ((uni - 0xd800) << 10) + (uni2 - 0xdc00)
						end += 6
					}
				}
			}
			out = append(out, rune(uni))
		default:
			return "", 0, jsonError(ctx, "Invalid \\escape", r, escPos)
		}
	}
}

// hexDigit returns the value of a hex rune or -1.
func hexDigit(r rune) int {
	switch {
	case r >= '0' && r <= '9':
		return int(r - '0')
	case r >= 'a' && r <= 'f':
		return int(r-'a') + 10
	case r >= 'A' && r <= 'F':
		return int(r-'A') + 10
	}
	return -1
}

// scanstringMethod implements _json.scanstring(s, end, strict=True).
func scanstringMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_json.scanstring() takes no keyword arguments")
	}
	if len(args) < 2 || len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"scanstring() takes 2 to 3 positional arguments (%d given)", len(args))
	}
	s, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"scanstring() argument 1 must be str, not %s", args[0].Type().Name)
	}
	end, err := pytypes.IndexInt(args[1])
	if err != nil {
		return nil, err
	}
	strict := true
	if len(args) == 3 {
		strict, err = boolValue(args[2])
		if err != nil {
			return nil, err
		}
	}
	var ctx pytypes.Context
	if m, ok := self.(*pytypes.Module); ok {
		ctx = m.Context
	}
	out, newEnd, err := scanStringInternal([]rune(string(s)), end, strict, ctx)
	if err != nil {
		return nil, err
	}
	return pytypes.Tuple{pytypes.String(out), pytypes.Int(newEnd)}, nil
}

// boolValue converts a Python object to bool with MakeBool.
func boolValue(obj pytypes.Object) (bool, error) {
	res, err := pytypes.MakeBool(obj)
	if err != nil {
		return false, err
	}
	return res == pytypes.Object(pytypes.True), nil
}

// scannerNew implements the _json.make_scanner(context) constructor.
func scannerNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"make_scanner() takes at most 1 argument (%d given)", len(args))
	}
	var contextObj pytypes.Object
	if len(args) == 1 {
		contextObj = args[0]
	}
	for _, item := range kwargs.Items() {
		if item.Key != "context" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"make_scanner() got an unexpected keyword argument '%s'", item.Key)
		}
		if contextObj != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"make_scanner() got multiple values for argument 'context'")
		}
		contextObj = item.Value
	}
	if contextObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"make_scanner() missing required argument 'context' (pos 1)")
	}
	get := func(name string) (pytypes.Object, error) {
		v, gerr := pytypes.GetAttrString(contextObj, name)
		if gerr != nil && pytypes.IsException(pytypes.AttributeError, gerr) {
			return nil, pytypes.ExceptionNewf(pytypes.AttributeError,
				"'%s' object has no attribute '%s'", contextObj.Type().DisplayName(), name)
		}
		return v, gerr
	}
	strictObj, err := get("strict")
	if err != nil {
		return nil, err
	}
	parseFloat, err := get("parse_float")
	if err != nil {
		return nil, err
	}
	parseInt, err := get("parse_int")
	if err != nil {
		return nil, err
	}
	parseConstant, err := get("parse_constant")
	if err != nil {
		return nil, err
	}
	objectHook, err := get("object_hook")
	if err != nil {
		return nil, err
	}
	pairsHook, err := get("object_pairs_hook")
	if err != nil {
		return nil, err
	}
	arrayHook, err := get("array_hook")
	if err != nil {
		return nil, err
	}
	strictBool, err := boolValue(strictObj)
	if err != nil {
		return nil, err
	}
	var ctx pytypes.Context
	for _, name := range []string{"parse_object", "parse_array", "parse_string"} {
		attr, gerr := get(name)
		if gerr == nil {
			if fn, ok := attr.(*pytypes.Function); ok && fn.Context != nil {
				ctx = fn.Context
				break
			}
		}
	}
	sc := &Scanner{
		strict: strictObj, strictBool: strictBool,
		parseFloat: parseFloat, parseInt: parseInt, parseConstant: parseConstant,
		objectHook: objectHook, pairsHook: pairsHook, arrayHook: arrayHook,
		ctx: ctx,
	}
	return sc, nil
}

// M__call__ implements scan_once(string, idx).
func (sc *Scanner) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"scan_once() takes at most 2 arguments (%d given)", len(args))
	}
	var sObj, idxObj pytypes.Object
	if len(args) > 0 {
		sObj = args[0]
	}
	if len(args) > 1 {
		idxObj = args[1]
	}
	for _, item := range kwargs.Items() {
		switch item.Key {
		case "string":
			if sObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"scan_once() got multiple values for argument 'string'")
			}
			sObj = item.Value
		case "idx":
			if idxObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"scan_once() got multiple values for argument 'idx'")
			}
			idxObj = item.Value
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"scan_once() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	if sObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"scan_once() missing required argument 'string' (pos 1)")
	}
	if idxObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"scan_once() missing required argument 'idx' (pos 2)")
	}
	s, ok := sObj.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"scan_once() argument 1 must be str, not %s", sObj.Type().Name)
	}
	idx, err := pytypes.IndexInt(idxObj)
	if err != nil {
		return nil, err
	}
	value, end, err := sc.scanOnce([]rune(string(s)), idx)
	if err != nil {
		return nil, err
	}
	return pytypes.Tuple{value, pytypes.Int(end)}, nil
}

// scanOnce scans one JSON value at idx.
func (sc *Scanner) scanOnce(r []rune, idx int) (pytypes.Object, int, error) {
	if idx < 0 || idx >= len(r) {
		return nil, 0, stopIteration(idx)
	}
	switch c := r[idx]; c {
	case '"':
		out, end, err := scanStringInternal(r, idx+1, sc.strictBool, sc.ctx)
		if err != nil {
			return nil, 0, err
		}
		return pytypes.String(out), end, nil
	case '{':
		return sc.parseObject(r, idx+1)
	case '[':
		return sc.parseArray(r, idx+1)
	case 'n':
		if hasPrefix(r, idx, "null") {
			return pytypes.None, idx + 4, nil
		}
	case 't':
		if hasPrefix(r, idx, "true") {
			return pytypes.True, idx + 4, nil
		}
	case 'f':
		if hasPrefix(r, idx, "false") {
			return pytypes.False, idx + 5, nil
		}
	case 'N':
		if hasPrefix(r, idx, "NaN") {
			v, err := pytypes.Call(sc.parseConstant, pytypes.Tuple{pytypes.String("NaN")}, pytypes.NewStringDict())
			if err != nil {
				return nil, 0, err
			}
			return v, idx + 3, nil
		}
	case 'I':
		if hasPrefix(r, idx, "Infinity") {
			v, err := pytypes.Call(sc.parseConstant, pytypes.Tuple{pytypes.String("Infinity")}, pytypes.NewStringDict())
			if err != nil {
				return nil, 0, err
			}
			return v, idx + 8, nil
		}
	case '-':
		if hasPrefix(r, idx, "-Infinity") {
			v, err := pytypes.Call(sc.parseConstant, pytypes.Tuple{pytypes.String("-Infinity")}, pytypes.NewStringDict())
			if err != nil {
				return nil, 0, err
			}
			return v, idx + 9, nil
		}
	}
	if end, isFloat, ok := matchNumber(r, idx); ok {
		text := string(r[idx:end])
		fn := sc.parseInt
		if isFloat {
			fn = sc.parseFloat
		}
		v, err := pytypes.Call(fn, pytypes.Tuple{pytypes.String(text)}, pytypes.NewStringDict())
		if err != nil {
			return nil, 0, err
		}
		return v, end, nil
	}
	return nil, 0, stopIteration(idx)
}

// setupScannerType installs the Scanner properties.
func setupScannerType() {
	props := []struct {
		name string
		get  func(*Scanner) pytypes.Object
	}{
		{"strict", func(sc *Scanner) pytypes.Object { return sc.strict }},
		{"parse_float", func(sc *Scanner) pytypes.Object { return sc.parseFloat }},
		{"parse_int", func(sc *Scanner) pytypes.Object { return sc.parseInt }},
		{"parse_constant", func(sc *Scanner) pytypes.Object { return sc.parseConstant }},
		{"object_hook", func(sc *Scanner) pytypes.Object { return sc.objectHook }},
		{"object_pairs_hook", func(sc *Scanner) pytypes.Object { return sc.pairsHook }},
		{"array_hook", func(sc *Scanner) pytypes.Object { return sc.arrayHook }},
	}
	for _, p := range props {
		p := p
		scannerType.Dict.Set(p.name, &pytypes.Property{
			Fget: func(self pytypes.Object) (pytypes.Object, error) {
				return p.get(self.(*Scanner)), nil
			},
			Fset: func(self, value pytypes.Object) error {
				return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
			},
		})
	}
}
