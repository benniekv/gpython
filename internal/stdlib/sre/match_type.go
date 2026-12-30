// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The re.Match type and the objects pattern_new_match creates.

package sre

import (
	"fmt"

	"github.com/go-python/gpython/internal/pytypes"
)

// matchType is the re.Match type.
var matchType = pytypes.NewTypeInModule("Match", "re",
	"The result of re.search(), re.prefixmatch(), and re.fullmatch().\nMatch objects always have a boolean value of True.")

// Match is the result of a successful match or search. mark holds pairs of
// character offsets, mark[0]/mark[1] for the whole match and
// mark[2*i]/mark[2*i+1] for group i, with -1 for an unset group.
type Match struct {
	subject   pytypes.Object
	regs      *pytypes.Tuple
	pattern   *Pattern
	pos       int
	endpos    int
	lastindex int
	groups    int
	mark      []int
}

// Type returns the Python type object.
func (m *Match) Type() *pytypes.Type {
	return matchType
}

// newMatch implements pattern_new_match for a successful status.
func newMatch(pattern *Pattern, st *sreState) (*Match, error) {
	groups := pattern.groups + 1
	m := &Match{
		subject:   st.subject,
		pattern:   pattern,
		pos:       st.pos,
		endpos:    st.endpos,
		lastindex: st.lastindex,
		groups:    groups,
		mark:      make([]int, 2*groups),
	}
	for i := range m.mark {
		m.mark[i] = -1
	}
	m.mark[0] = st.start
	m.mark[1] = st.ptr
	for i, j := 0, 0; i < pattern.groups; i, j = i+1, j+2 {
		if j+1 <= st.lastmark && j+1 < len(st.mark) &&
			st.mark[j] >= 0 && st.mark[j+1] >= 0 {
			m.mark[j+2] = st.mark[j]
			m.mark[j+3] = st.mark[j+1]
			if m.mark[j+2] > m.mark[j+3] {
				return nil, pytypes.ExceptionNewf(pytypes.SystemError,
					"The span of capturing group is wrong, please report a bug for the re module.")
			}
		} else {
			m.mark[j+2] = -1
			m.mark[j+3] = -1
		}
	}
	return m, nil
}

// setupMatchType installs the Match methods and attributes.
func setupMatchType() {
	matchType.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot create '%s' instances", "re.Match")
	}
	readonlyProp := func(get func(*Match) pytypes.Object, attr string) *pytypes.Property {
		return &pytypes.Property{
			Fget: func(self pytypes.Object) (pytypes.Object, error) {
				return get(self.(*Match)), nil
			},
			Fset: func(self, value pytypes.Object) error {
				return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
			},
			Fdel: func(self pytypes.Object) error {
				return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
			},
		}
	}
	matchType.Dict.Set("string", readonlyProp(func(m *Match) pytypes.Object { return m.subject }, "string"))
	matchType.Dict.Set("re", readonlyProp(func(m *Match) pytypes.Object { return m.pattern }, "re"))
	matchType.Dict.Set("pos", readonlyProp(func(m *Match) pytypes.Object { return pytypes.Int(m.pos) }, "pos"))
	matchType.Dict.Set("endpos", readonlyProp(func(m *Match) pytypes.Object { return pytypes.Int(m.endpos) }, "endpos"))

	getset := func(get func(*Match) (pytypes.Object, error), attr string) *pytypes.Property {
		return &pytypes.Property{
			Fget: func(self pytypes.Object) (pytypes.Object, error) {
				return get(self.(*Match))
			},
			Fset: func(self, value pytypes.Object) error {
				return pytypes.ExceptionNewf(pytypes.AttributeError,
					"attribute '%s' of 're.Match' objects is not writable", attr)
			},
			Fdel: func(self pytypes.Object) error {
				return pytypes.ExceptionNewf(pytypes.AttributeError,
					"attribute '%s' of 're.Match' objects is not writable", attr)
			},
		}
	}
	matchType.Dict.Set("lastindex", getset(func(m *Match) (pytypes.Object, error) {
		if m.lastindex >= 0 {
			return pytypes.Int(m.lastindex), nil
		}
		return pytypes.None, nil
	}, "lastindex"))
	matchType.Dict.Set("lastgroup", getset(func(m *Match) (pytypes.Object, error) {
		return m.lastgroup(), nil
	}, "lastgroup"))
	matchType.Dict.Set("regs", getset(func(m *Match) (pytypes.Object, error) {
		return m.getRegs()
	}, "regs"))

	matchType.Dict.Set("group", pytypes.MustNewMethod("group", matchGroup, 0, matchGroupDoc))
	matchType.Dict.Set("start", pytypes.MustNewMethod("start", matchStart, 0,
		"Return index of the start of the substring matched by group."))
	matchType.Dict.Set("end", pytypes.MustNewMethod("end", matchEnd, 0,
		"Return index of the end of the substring matched by group."))
	matchType.Dict.Set("span", pytypes.MustNewMethod("span", matchSpan, 0,
		"For match object m, return the 2-tuple (m.start(group), m.end(group))."))
	matchType.Dict.Set("groups", pytypes.MustNewMethod("groups", matchGroups, 0,
		"Return a tuple containing all the subgroups of the match, from 1."))
	matchType.Dict.Set("groupdict", pytypes.MustNewMethod("groupdict", matchGroupdict, 0,
		"Return a dictionary containing all the named subgroups of the match, keyed by the subgroup name."))
	matchType.Dict.Set("expand", pytypes.MustNewMethod("expand", matchExpand, 0,
		"Return the string obtained by doing backslash substitution on the string template, as done by the sub() method."))
	matchType.Dict.Set("__copy__", pytypes.MustNewMethod("__copy__", matchCopy, 0, ""))
	matchType.Dict.Set("__deepcopy__", pytypes.MustNewMethod("__deepcopy__", matchDeepcopy, 0, ""))
	matchType.Dict.Set("__class_getitem__", pytypes.MustNewMethod("__class_getitem__",
		pytypes.GenericAliasClassGetItem, pytypes.METH_CLASS,
		"Matches are generic over the type of string which was matched (str or bytes)"))
}

// matchGroupDoc is CPython's doc string for Match.group.
const matchGroupDoc = "group([group1, ...]) -> str or tuple.\n" +
	"    Return subgroup(s) of the match by indices or names.\n" +
	"    For 0 returns the entire match."

// lastgroup implements the lastgroup getset.
func (m *Match) lastgroup() pytypes.Object {
	if m.pattern.indexGroup != nil && m.lastindex >= 0 && m.lastindex < len(m.pattern.indexGroup) {
		return m.pattern.indexGroup[m.lastindex]
	}
	return pytypes.None
}

// getRegs builds and caches the regs tuple.
func (m *Match) getRegs() (pytypes.Object, error) {
	if m.regs != nil {
		return *m.regs, nil
	}
	regs := make(pytypes.Tuple, m.groups)
	for i := 0; i < m.groups; i++ {
		regs[i] = pytypes.Tuple{pytypes.Int(m.mark[2*i]), pytypes.Int(m.mark[2*i+1])}
	}
	m.regs = &regs
	return regs, nil
}

// subjectLength returns the number of characters/bytes of the subject.
func (m *Match) subjectLength() int {
	switch s := m.subject.(type) {
	case pytypes.String:
		return len([]rune(string(s)))
	case pytypes.Bytes:
		return len(s)
	default:
		if buf, ok := m.subject.(sreBuffer); ok {
			return len(buf.SreBuffer())
		}
	}
	return 0
}

// getsliceByIndex implements match_getslice_by_index: it returns def when the
// group is unset, else the matched slice clamped to the subject length.
func (m *Match) getsliceByIndex(index int, def pytypes.Object) (pytypes.Object, error) {
	idx := index * 2
	if m.subject == nil || m.subject == pytypes.None || idx+1 >= len(m.mark) ||
		m.mark[idx] < 0 || m.mark[idx+1] < 0 {
		return def, nil
	}
	length := m.subjectLength()
	i := m.mark[idx]
	j := m.mark[idx+1]
	if i > length {
		i = length
	}
	if j > length {
		j = length
	}
	if i > j {
		return pytypes.None, nil
	}
	if i == 0 && j == length {
		if b, ok := m.subject.(pytypes.Bytes); ok {
			return b, nil
		}
	}
	if b, ok := m.subject.(pytypes.Bytes); ok {
		return pytypes.Bytes(append([]byte(nil), b[i:j]...)), nil
	}
	if buf, ok := m.subject.(sreBuffer); ok {
		data := append([]byte(nil), buf.SreBuffer()[i:j]...)
		return pytypes.Bytes(data), nil
	}
	runes := []rune(string(m.subject.(pytypes.String)))
	return pytypes.String(string(runes[i:j])), nil
}

// M__repr__ implements match_repr.
func (m *Match) M__repr__() (pytypes.Object, error) {
	group0, err := m.getsliceByIndex(0, pytypes.None)
	if err != nil {
		return nil, err
	}
	groupRepr, err := pytypes.ReprAsString(group0)
	if err != nil {
		return nil, err
	}
	runes := []rune(groupRepr)
	if len(runes) > 50 {
		groupRepr = string(runes[:50])
	}
	return pytypes.String(fmt.Sprintf("<%s object; span=(%d, %d), match=%s>",
		m.Type().DisplayName(), m.mark[0], m.mark[1], groupRepr)), nil
}

// M__eq__ compares Match objects by identity.
func (m *Match) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	if o, ok := other.(*Match); ok {
		return pytypes.NewBool(m == o), nil
	}
	return pytypes.NotImplemented, nil
}

// M__ne__ compares Match objects by identity.
func (m *Match) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	if o, ok := other.(*Match); ok {
		return pytypes.NewBool(m != o), nil
	}
	return pytypes.NotImplemented, nil
}

// M__bool__ makes Match objects always truthy.
func (m *Match) M__bool__() (pytypes.Object, error) {
	return pytypes.True, nil
}

// M__getitem__ implements Match's mapping subscript (m['name'] or m[1]).
func (m *Match) M__getitem__(key pytypes.Object) (pytypes.Object, error) {
	return m.getslice(key, pytypes.None)
}
