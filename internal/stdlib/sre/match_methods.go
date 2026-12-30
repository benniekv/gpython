// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The re.Match methods: group, start, end, span, groups, groupdict, expand
// and the copy hooks.

package sre

import "github.com/go-python/gpython/internal/pytypes"

// matchGetIndex implements match_getindex: it maps a group number or name to
// a 0-based group index, raising IndexError("no such group") on a bad group.
func (m *Match) matchGetIndex(index pytypes.Object) (int, error) {
	if index == nil {
		return 0, nil
	}
	var i int
	isIndex := false
	switch v := index.(type) {
	case pytypes.Int:
		i = int(v)
		isIndex = true
	case pytypes.Bool:
		if v {
			i = 1
		}
		isIndex = true
	default:
		if _, ok := index.(pytypes.I__index__); ok {
			n, err := pytypes.IndexInt(index)
			if err != nil {
				return -1, err
			}
			i = n
			isIndex = true
		}
	}
	if !isIndex {
		i = -1
		if s, ok := index.(pytypes.String); ok && m.pattern.groupIndex.Len() > 0 {
			if v, found := m.pattern.groupIndex.Get(string(s)); found {
				if iv, ok := v.(pytypes.Int); ok {
					i = int(iv)
				}
			}
		}
	}
	if i < 0 || i >= m.groups {
		return -1, pytypes.ExceptionNewf(pytypes.IndexError, "no such group")
	}
	return i, nil
}

// getslice implements match_getslice: resolve index then return the slice or
// def for an undefined group.
func (m *Match) getslice(index pytypes.Object, def pytypes.Object) (pytypes.Object, error) {
	i, err := m.matchGetIndex(index)
	if err != nil {
		return nil, err
	}
	return m.getsliceByIndex(i, def)
}

// matchGroup implements Match.group(*group).
func matchGroup(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Match.group() takes no keyword arguments")
	}
	m := self.(*Match)
	switch len(args) {
	case 0:
		return m.getslice(pytypes.Int(0), pytypes.None)
	case 1:
		return m.getslice(args[0], pytypes.None)
	default:
		result := make(pytypes.Tuple, len(args))
		for i, arg := range args {
			item, err := m.getslice(arg, pytypes.None)
			if err != nil {
				return nil, err
			}
			result[i] = item
		}
		return result, nil
	}
}

// parseMatchGroup parses the optional positional-only group argument of
// start/end/span.
func parseMatchGroup(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Match.%s() takes no keyword arguments", name)
	}
	if len(args) == 0 {
		return pytypes.Int(0), nil
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s expected at most 1 argument, got %d", name, len(args))
	}
	return args[0], nil
}

// matchStart implements Match.start(group=0).
func matchStart(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	group, err := parseMatchGroup("start", args, kwargs)
	if err != nil {
		return nil, err
	}
	m := self.(*Match)
	index, err := m.matchGetIndex(group)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(m.mark[index*2]), nil
}

// matchEnd implements Match.end(group=0).
func matchEnd(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	group, err := parseMatchGroup("end", args, kwargs)
	if err != nil {
		return nil, err
	}
	m := self.(*Match)
	index, err := m.matchGetIndex(group)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(m.mark[index*2+1]), nil
}

// matchSpan implements Match.span(group=0).
func matchSpan(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	group, err := parseMatchGroup("span", args, kwargs)
	if err != nil {
		return nil, err
	}
	m := self.(*Match)
	index, err := m.matchGetIndex(group)
	if err != nil {
		return nil, err
	}
	return pytypes.Tuple{pytypes.Int(m.mark[index*2]), pytypes.Int(m.mark[index*2+1])}, nil
}

// matchGroups implements Match.groups(default=None).
func matchGroups(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	vals, err := parseClinic("groups", args, kwargs, []clinicArg{
		{name: "default", def: pytypes.None},
	})
	if err != nil {
		return nil, err
	}
	def := vals[0]
	m := self.(*Match)
	result := make(pytypes.Tuple, m.groups-1)
	for index := 1; index < m.groups; index++ {
		item, err := m.getsliceByIndex(index, def)
		if err != nil {
			return nil, err
		}
		result[index-1] = item
	}
	return result, nil
}

// matchGroupdict implements Match.groupdict(default=None).
func matchGroupdict(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	vals, err := parseClinic("groupdict", args, kwargs, []clinicArg{
		{name: "default", def: pytypes.None},
	})
	if err != nil {
		return nil, err
	}
	def := vals[0]
	m := self.(*Match)
	result := pytypes.NewStringDict()
	if m.pattern.groupIndex.Len() == 0 {
		return result, nil
	}
	for _, key := range m.pattern.groupIndex.Keys() {
		raw, _ := m.pattern.groupIndex.Get(key)
		value := def
		if idx, ok := raw.(pytypes.Int); ok {
			item, err := m.getsliceByIndex(int(idx), def)
			if err != nil {
				return nil, err
			}
			value = item
		}
		result.Set(key, value)
	}
	return result, nil
}

// matchExpand implements Match.expand(template).
func matchExpand(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	vals, err := parseClinic("expand", args, kwargs, []clinicArg{
		{name: "template", required: true},
	})
	if err != nil {
		return nil, err
	}
	template := vals[0]
	m := self.(*Match)
	tmpl, err := compileTemplate(m.pattern, template)
	if err != nil {
		return nil, err
	}
	return expandTemplate(tmpl, m)
}

// matchCopy implements Match.__copy__, returning self.
func matchCopy(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "__copy__", 0, 0); err != nil {
		return nil, err
	}
	return self, nil
}

// matchDeepcopy implements Match.__deepcopy__(memo), returning self.
func matchDeepcopy(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var memo pytypes.Object
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "O:__deepcopy__",
		[]string{"memo"}, &memo); err != nil {
		return nil, err
	}
	return self, nil
}
