// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// JSON object, array and number parsing used by the _json Scanner.

package json

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// hasPrefix reports whether r at idx starts with prefix.
func hasPrefix(r []rune, idx int, prefix string) bool {
	p := []rune(prefix)
	if idx+len(p) > len(r) {
		return false
	}
	for i, c := range p {
		if r[idx+i] != c {
			return false
		}
	}
	return true
}

// matchNumber matches CPython's NUMBER_RE prefix at idx, returning the end
// index and whether the number has a fraction or exponent.
func matchNumber(r []rune, idx int) (int, bool, bool) {
	i := idx
	if i < len(r) && r[i] == '-' {
		i++
	}
	if i >= len(r) {
		return 0, false, false
	}
	if r[i] == '0' {
		i++
	} else if r[i] >= '1' && r[i] <= '9' {
		for i < len(r) && isDigit(r[i]) {
			i++
		}
	} else {
		return 0, false, false
	}
	isFloat := false
	if i+1 < len(r) && r[i] == '.' && isDigit(r[i+1]) {
		isFloat = true
		i += 2
		for i < len(r) && isDigit(r[i]) {
			i++
		}
	}
	if i < len(r) && (r[i] == 'e' || r[i] == 'E') {
		j := i + 1
		if j < len(r) && (r[j] == '+' || r[j] == '-') {
			j++
		}
		if j < len(r) && isDigit(r[j]) {
			isFloat = true
			i = j + 1
			for i < len(r) && isDigit(r[i]) {
				i++
			}
		}
	}
	return i, isFloat, true
}

// skipSpace advances past JSON whitespace.
func skipSpace(r []rune, end int) int {
	for end < len(r) && isJSONSpace(r[end]) {
		end++
	}
	return end
}

// parseObject parses a JSON object whose '{' precedes end.
func (sc *Scanner) parseObject(r []rune, end int) (pytypes.Object, int, error) {
	end = skipSpace(r, end)
	if end < len(r) && r[end] == '}' {
		return sc.objectResult(nil, end+1)
	}
	if end >= len(r) || r[end] != '"' {
		return nil, 0, jsonError(sc.ctx, "Expecting property name enclosed in double quotes", r, end)
	}
	end++
	var pairs []pytypes.Object
	for {
		key, newEnd, err := scanStringInternal(r, end, sc.strictBool, sc.ctx)
		if err != nil {
			return nil, 0, err
		}
		end = newEnd
		if end >= len(r) || r[end] != ':' {
			end = skipSpace(r, end)
			if end >= len(r) || r[end] != ':' {
				return nil, 0, jsonError(sc.ctx, "Expecting ':' delimiter", r, end)
			}
		}
		end++
		end = skipSpace(r, end)
		value, newEnd, err := sc.scanOnce(r, end)
		if err != nil {
			return nil, 0, err
		}
		end = newEnd
		pairs = append(pairs, pytypes.Tuple{pytypes.String(key), value})
		next := skipSpace(r, end)
		end = next
		if end < len(r) && r[end] == '}' {
			end++
			break
		}
		if end >= len(r) || r[end] != ',' {
			return nil, 0, jsonError(sc.ctx, "Expecting ',' delimiter", r, end)
		}
		commaIdx := end
		end++
		end = skipSpace(r, end)
		if end >= len(r) || r[end] != '"' {
			if end < len(r) && r[end] == '}' {
				return nil, 0, jsonError(sc.ctx, "Illegal trailing comma before end of object", r, commaIdx)
			}
			return nil, 0, jsonError(sc.ctx, "Expecting property name enclosed in double quotes", r, end)
		}
		end++
	}
	return sc.objectResult(pairs, end)
}

// objectResult applies the object hooks to pairs.
func (sc *Scanner) objectResult(pairs []pytypes.Object, end int) (pytypes.Object, int, error) {
	if sc.pairsHook != nil && sc.pairsHook != pytypes.None {
		list := pytypes.NewListFromItems(pairs)
		v, err := pytypes.Call(sc.pairsHook, pytypes.Tuple{list}, pytypes.NewStringDict())
		if err != nil {
			return nil, 0, err
		}
		return v, end, nil
	}
	d := pytypes.NewStringDict()
	for _, p := range pairs {
		pair := p.(pytypes.Tuple)
		key, _ := pytypes.StrAsString(pair[0])
		d.Set(key, pair[1])
	}
	var result pytypes.Object = d
	if sc.objectHook != nil && sc.objectHook != pytypes.None {
		v, err := pytypes.Call(sc.objectHook, pytypes.Tuple{result}, pytypes.NewStringDict())
		if err != nil {
			return nil, 0, err
		}
		result = v
	}
	return result, end, nil
}

// parseArray parses a JSON array whose '[' precedes end.
func (sc *Scanner) parseArray(r []rune, end int) (pytypes.Object, int, error) {
	end = skipSpace(r, end)
	if end < len(r) && r[end] == ']' {
		return sc.arrayResult(nil, end+1)
	}
	var values []pytypes.Object
	for {
		value, newEnd, err := sc.scanOnce(r, end)
		if err != nil {
			return nil, 0, err
		}
		end = newEnd
		values = append(values, value)
		end = skipSpace(r, end)
		if end >= len(r) {
			return nil, 0, jsonError(sc.ctx, "Expecting ',' delimiter", r, end)
		}
		if r[end] == ']' {
			end++
			break
		}
		if r[end] != ',' {
			return nil, 0, jsonError(sc.ctx, "Expecting ',' delimiter", r, end)
		}
		commaIdx := end
		end++
		end = skipSpace(r, end)
		if end < len(r) && r[end] == ']' {
			return nil, 0, jsonError(sc.ctx, "Illegal trailing comma before end of array", r, commaIdx)
		}
	}
	return sc.arrayResult(values, end)
}

// arrayResult applies the array_hook to values.
func (sc *Scanner) arrayResult(values []pytypes.Object, end int) (pytypes.Object, int, error) {
	list := pytypes.NewListFromItems(values)
	if sc.arrayHook != nil && sc.arrayHook != pytypes.None {
		v, err := pytypes.Call(sc.arrayHook, pytypes.Tuple{list}, pytypes.NewStringDict())
		if err != nil {
			return nil, 0, err
		}
		return v, end, nil
	}
	return list, end, nil
}
