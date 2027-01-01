// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Set and frozenset rich comparisons (subset and superset).
//
// CPython 3.15's set and frozenset implement <= (subset), < (proper subset),
// >= (superset) and > (proper superset) between set and frozenset operands.
// Lib/typing.py uses set <= set in _generic_init_subclass. A non-set operand
// returns NotImplemented so the interpreter raises CPython 3.15's
// "'<=' not supported between instances of 'set' and 'list'" TypeError.

package pytypes

// setSubset reports whether every element of a is in b, comparing with Eq.
func setSubset(a, b *Set) (bool, error) {
	for _, i := range a.items {
		found := false
		for _, j := range b.items {
			eq, err := Eq(i, j)
			if err != nil {
				return false, err
			}
			if eq == True {
				found = true
				break
			}
		}
		if !found {
			return false, nil
		}
	}
	return true, nil
}

// setProperSubset reports whether a is a strict subset of b.
func setProperSubset(a, b *Set) (bool, error) {
	if len(a.items) >= len(b.items) {
		return false, nil
	}
	return setSubset(a, b)
}

// M__le__ implements set <= other (subset).
func (s *Set) M__le__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	subset, err := setSubset(s, b)
	if err != nil {
		return nil, err
	}
	return NewBool(subset), nil
}

// M__lt__ implements set < other (proper subset).
func (s *Set) M__lt__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	subset, err := setProperSubset(s, b)
	if err != nil {
		return nil, err
	}
	return NewBool(subset), nil
}

// M__ge__ implements set >= other (superset).
func (s *Set) M__ge__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	subset, err := setSubset(b, s)
	if err != nil {
		return nil, err
	}
	return NewBool(subset), nil
}

// M__gt__ implements set > other (proper superset).
func (s *Set) M__gt__(other Object) (Object, error) {
	b, ok := setOperand(other)
	if !ok {
		return NotImplemented, nil
	}
	subset, err := setProperSubset(b, s)
	if err != nil {
		return nil, err
	}
	return NewBool(subset), nil
}

// Make sure the comparison interfaces are satisfied. FrozenSet embeds Set, so
// the *Set methods are promoted and used for frozenset operands too.
var (
	_ I__le__ = (*Set)(nil)
	_ I__lt__ = (*Set)(nil)
	_ I__ge__ = (*Set)(nil)
	_ I__gt__ = (*Set)(nil)
)

// M__repr__ implements frozenset's repr: "frozenset()" when empty and
// "frozenset({...})" otherwise, matching CPython 3.15. The embedded Set's
// repr would print the bare braces of a set.
func (s *FrozenSet) M__repr__() (Object, error) {
	if len(s.items) == 0 {
		return String("frozenset()"), nil
	}
	inner, err := s.Set.M__repr__()
	if err != nil {
		return nil, err
	}
	return String("frozenset(" + string(inner.(String)) + ")"), nil
}
