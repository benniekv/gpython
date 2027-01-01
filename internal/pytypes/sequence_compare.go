// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Lexicographic ordering for list and tuple.
//
// gpython's list and tuple implemented equality but not the rich comparison
// operators, so heapq.nlargest/nsmallest (which compare (value, order) tuples)
// failed with "unsupported operand type(s) for <: 'tuple' and 'tuple'". The
// implementations follow CPython 3.15's list_richcompare and tuple_richcompare:
// first unequal item decides, a proper prefix is smaller, and a comparison
// with a different type returns NotImplemented.

package pytypes

// sequenceLess compares item slices lexicographically, returning -1, 0 or 1.
// eqCompares reports whether an equality (rather than ordering) comparison is
// being done, which decides how a NotImplemented element result is treated.
func sequenceLess(a, b []Object, wantEq bool) (int, Object, error) {
	n := len(a)
	if len(b) < n {
		n = len(b)
	}
	for i := 0; i < n; i++ {
		eq, err := Eq(a[i], b[i])
		if err != nil {
			return 0, nil, err
		}
		if eq == NotImplemented {
			return 0, NotImplemented, nil
		}
		if eq != True {
			if wantEq {
				// An element comparison that is unequal means the
				// sequences are unequal; report "not equal" via lt.
				lt, err := Lt(a[i], b[i])
				if err != nil {
					return 0, nil, err
				}
				if lt == NotImplemented {
					return 0, NotImplemented, nil
				}
				if lt == True {
					return 1, nil, nil
				}
				return -1, nil, nil
			}
			lt, err := Lt(a[i], b[i])
			if err != nil {
				return 0, nil, err
			}
			if lt == NotImplemented {
				return 0, NotImplemented, nil
			}
			if lt == True {
				return -1, nil, nil
			}
			return 1, nil, nil
		}
	}
	switch {
	case len(a) < len(b):
		return -1, nil, nil
	case len(a) > len(b):
		return 1, nil, nil
	}
	return 0, nil, nil
}

// listCompare implements <, <=, > and >= for List against another List.
func listCompare(a *List, other Object, op string) (Object, error) {
	b, ok := other.(*List)
	if !ok {
		return NotImplemented, nil
	}
	return sequenceCompareResult(a.Items, b.Items, op)
}

// tupleCompare implements <, <=, > and >= for Tuple against another Tuple.
func tupleCompare(a Tuple, other Object, op string) (Object, error) {
	b, ok := other.(Tuple)
	if !ok {
		return NotImplemented, nil
	}
	return sequenceCompareResult([]Object(a), []Object(b), op)
}

// sequenceCompareResult turns the lexicographic result into the Python answer
// for op.
func sequenceCompareResult(a, b []Object, op string) (Object, error) {
	cmp, notImplemented, err := sequenceLess(a, b, false)
	if err != nil {
		return nil, err
	}
	if notImplemented != nil {
		return notImplemented, nil
	}
	var res bool
	switch op {
	case "<":
		res = cmp < 0
	case "<=":
		res = cmp <= 0
	case ">":
		res = cmp > 0
	case ">=":
		res = cmp >= 0
	}
	return NewBool(res), nil
}

// M__lt__ implements list.__lt__.
func (a *List) M__lt__(other Object) (Object, error) { return listCompare(a, other, "<") }

// M__le__ implements list.__le__.
func (a *List) M__le__(other Object) (Object, error) { return listCompare(a, other, "<=") }

// M__gt__ implements list.__gt__.
func (a *List) M__gt__(other Object) (Object, error) { return listCompare(a, other, ">") }

// M__ge__ implements list.__ge__.
func (a *List) M__ge__(other Object) (Object, error) { return listCompare(a, other, ">=") }

// M__lt__ implements tuple.__lt__.
func (a Tuple) M__lt__(other Object) (Object, error) { return tupleCompare(a, other, "<") }

// M__le__ implements tuple.__le__.
func (a Tuple) M__le__(other Object) (Object, error) { return tupleCompare(a, other, "<=") }

// M__gt__ implements tuple.__gt__.
func (a Tuple) M__gt__(other Object) (Object, error) { return tupleCompare(a, other, ">") }

// M__ge__ implements tuple.__ge__.
func (a Tuple) M__ge__(other Object) (Object, error) { return tupleCompare(a, other, ">=") }
