// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The re.Pattern match/search/findall/split/finditer/scanner methods.

package sre

import (
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/builtin"
)

// clinicArg describes one positional-or-keyword argument of a Pattern or
// Match method for parseClinic.
type clinicArg struct {
	name     string
	required bool
	def      pytypes.Object
}

// parseClinic parses positional and keyword arguments with CPython 3.15
// clinic's error wording: missing required argument with its position,
// unexpected keyword, duplicate value and too many arguments.
func parseClinic(name string, args pytypes.Tuple, kwargs pytypes.StringDict, specs []clinicArg) ([]pytypes.Object, error) {
	if len(args)+kwargs.Len() > len(specs) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes at most %d arguments (%d given)", name, len(specs), len(args)+kwargs.Len())
	}
	out := make([]pytypes.Object, len(specs))
	for _, item := range kwargs.Items() {
		idx := -1
		for i := range specs {
			if specs[i].name == item.Key {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() got an unexpected keyword argument '%s'", name, item.Key)
		}
		if idx < len(args) {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() got multiple values for argument '%s'", name, item.Key)
		}
		out[idx] = item.Value
	}
	for i, arg := range args {
		if i >= len(specs) {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() takes at most %d arguments (%d given)", name, len(specs), len(args)+kwargs.Len())
		}
		out[i] = arg
	}
	for i := range specs {
		if out[i] == nil {
			if specs[i].required {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"%s() missing required argument '%s' (pos %d)", name, specs[i].name, i+1)
			}
			out[i] = specs[i].def
		}
	}
	return out, nil
}

// parseStringPosEnd parses (string, pos=0, endpos=sys.maxsize) for the
// position-taking Pattern and Scanner methods.
func parseStringPosEnd(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, int, int, error) {
	vals, err := parseClinic(name, args, kwargs, []clinicArg{
		{name: "string", required: true},
		{name: "pos", def: pytypes.Int(0)},
		{name: "endpos", def: pytypes.Int(maxSsize)},
	})
	if err != nil {
		return nil, 0, 0, err
	}
	pos, err := parseIndex(vals[1], "pos")
	if err != nil {
		return nil, 0, 0, err
	}
	end, err := parseIndex(vals[2], "endpos")
	if err != nil {
		return nil, 0, 0, err
	}
	return vals[0], pos, end, nil
}

// patternNewMatch wraps match()'s status in a Match or None.
func patternNewMatch(pattern *Pattern, st *sreState, status int) (pytypes.Object, error) {
	if status > 0 {
		return newMatch(pattern, st)
	}
	if status == 0 {
		return pytypes.None, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, "internal error in regular expression engine")
}

// patternPrefixmatch implements Pattern.prefixmatch and its alias match.
func patternPrefixmatch(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	p := self.(*Pattern)
	stringObj, pos, end, err := parseStringPosEnd("prefixmatch", args, kwargs)
	if err != nil {
		return nil, err
	}
	st, err := stateInit(p, stringObj, pos, end)
	if err != nil {
		return nil, err
	}
	st.ptr = st.start
	status, err := st.match(p.code, 0, st.start, true)
	if err != nil {
		return nil, err
	}
	return patternNewMatch(p, st, status)
}

// patternFullmatch implements Pattern.fullmatch.
func patternFullmatch(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	p := self.(*Pattern)
	stringObj, pos, end, err := parseStringPosEnd("fullmatch", args, kwargs)
	if err != nil {
		return nil, err
	}
	st, err := stateInit(p, stringObj, pos, end)
	if err != nil {
		return nil, err
	}
	st.ptr = st.start
	st.matchAll = true
	status, err := st.match(p.code, 0, st.start, true)
	if err != nil {
		return nil, err
	}
	return patternNewMatch(p, st, status)
}

// patternSearch implements Pattern.search.
func patternSearch(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	p := self.(*Pattern)
	stringObj, pos, end, err := parseStringPosEnd("search", args, kwargs)
	if err != nil {
		return nil, err
	}
	st, err := stateInit(p, stringObj, pos, end)
	if err != nil {
		return nil, err
	}
	status, err := st.search(p.code)
	if err != nil {
		return nil, err
	}
	return patternNewMatch(p, st, status)
}

// patternFindall implements Pattern.findall.
func patternFindall(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	p := self.(*Pattern)
	stringObj, pos, end, err := parseStringPosEnd("findall", args, kwargs)
	if err != nil {
		return nil, err
	}
	st, err := stateInit(p, stringObj, pos, end)
	if err != nil {
		return nil, err
	}
	list := pytypes.NewList()
	for st.start <= st.end {
		st.reset()
		st.ptr = st.start
		status, err := st.search(p.code)
		if err != nil {
			return nil, err
		}
		if status <= 0 {
			if status == 0 {
				break
			}
			return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, "internal error in regular expression engine")
		}
		var item pytypes.Object
		switch p.groups {
		case 0:
			item = st.getSlice(stringObj, st.start, st.ptr)
		case 1:
			item, err = st.stateGetSlice(1, stringObj, true)
			if err != nil {
				return nil, err
			}
		default:
			tuple := make(pytypes.Tuple, p.groups)
			for i := 0; i < p.groups; i++ {
				o, err := st.stateGetSlice(i+1, stringObj, true)
				if err != nil {
					return nil, err
				}
				tuple[i] = o
			}
			item = tuple
		}
		list.Append(item)
		st.mustAdvance = st.ptr == st.start
		st.start = st.ptr
	}
	return list, nil
}

// patternSplit implements Pattern.split.
func patternSplit(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	p := self.(*Pattern)
	vals, err := parseClinic("split", args, kwargs, []clinicArg{
		{name: "string", required: true},
		{name: "maxsplit", def: pytypes.Int(0)},
	})
	if err != nil {
		return nil, err
	}
	stringObj := vals[0]
	maxsplit, err := parseIndex(vals[1], "maxsplit")
	if err != nil {
		return nil, err
	}
	st, err := stateInit(p, stringObj, 0, maxSsize)
	if err != nil {
		return nil, err
	}
	list := pytypes.NewList()
	last := st.start
	n := 0
	for maxsplit == 0 || n < maxsplit {
		st.reset()
		st.ptr = st.start
		status, err := st.search(p.code)
		if err != nil {
			return nil, err
		}
		if status <= 0 {
			if status == 0 {
				break
			}
			return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, "internal error in regular expression engine")
		}
		item := st.getSlice(stringObj, last, st.start)
		list.Append(item)
		for i := 0; i < p.groups; i++ {
			item, err := st.stateGetSlice(i+1, stringObj, false)
			if err != nil {
				return nil, err
			}
			list.Append(item)
		}
		n++
		st.mustAdvance = st.ptr == st.start
		last = st.ptr
		st.start = st.ptr
	}
	list.Append(st.getSlice(stringObj, last, st.endpos))
	return list, nil
}

// patternFinditer implements Pattern.finditer by wrapping a Scanner's search
// method in the builtin callable_iterator.
func patternFinditer(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	p := self.(*Pattern)
	stringObj, pos, end, err := parseStringPosEnd("finditer", args, kwargs)
	if err != nil {
		return nil, err
	}
	scannerObj, err := newScanner(p, stringObj, pos, end)
	if err != nil {
		return nil, err
	}
	searchFn, err := pytypes.GetAttrString(scannerObj, "search")
	if err != nil {
		return nil, err
	}
	return builtin.NewCallIterator(searchFn, pytypes.None), nil
}

// patternScanner implements Pattern.scanner.
func patternScanner(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	p := self.(*Pattern)
	stringObj, pos, end, err := parseStringPosEnd("scanner", args, kwargs)
	if err != nil {
		return nil, err
	}
	return newScanner(p, stringObj, pos, end)
}
