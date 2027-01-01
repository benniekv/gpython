// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The bisect_left, bisect_right, insort_left and insort_right implementations.

package bisect

import "github.com/go-python/gpython/internal/pytypes"

// bisectArgs holds the parsed arguments of a bisect/insort call.
type bisectArgs struct {
	a   pytypes.Object
	x   pytypes.Object
	lo  int
	hi  int
	key pytypes.Object
}

// parseBisectArgs parses (a, x, lo=0, hi=None, *, key=None). The signature
// follows CPython 3.15's clinic declaration: a and x may be passed by keyword,
// lo and hi too, and key is keyword-only with default None. hi is clamped to
// len(a) when None.
func parseBisectArgs(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (*bisectArgs, error) {
	var (
		aObj   pytypes.Object
		xObj   pytypes.Object
		loObj  pytypes.Object = pytypes.Int(0)
		hiObj  pytypes.Object
		keyObj pytypes.Object = pytypes.None
	)
	err := pytypes.ParseTupleAndKeywords(args, kwargs,
		"OO|OO$O:"+name,
		[]string{"a", "x", "lo", "hi", "key"},
		&aObj, &xObj, &loObj, &hiObj, &keyObj)
	if err != nil {
		return nil, err
	}
	lengthObj, err := pytypes.Len(aObj)
	if err != nil {
		return nil, err
	}
	length, err := pytypes.IndexInt(lengthObj)
	if err != nil {
		return nil, err
	}
	lo, err := pytypes.IndexInt(loObj)
	if err != nil {
		return nil, err
	}
	if lo < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "lo cannot be negative")
	}
	hi := length
	if hiObj != nil {
		hi, err = pytypes.IndexInt(hiObj)
		if err != nil {
			return nil, err
		}
		// SMOKE-FIX: the phase 55 probe showed CPython accepts a negative
		// hi (-1 means len(a), other negatives clamp to 0) instead of raising
		// ValueError; the old check rejected it.
		// CPython's C _bisect uses hi == -1 as the "not supplied"
		// sentinel, so an explicit -1 behaves like len(a); any other
		// negative hi is clamped to 0.
		if hi == -1 {
			hi = length
		} else if hi < 0 {
			hi = 0
		}
	}
	return &bisectArgs{a: aObj, x: xObj, lo: lo, hi: hi, key: keyObj}, nil
}

// itemAt returns a[i].
func (b *bisectArgs) itemAt(i int) (pytypes.Object, error) {
	return pytypes.GetItem(b.a, pytypes.Int(i))
}

// keyOf applies key to v when key is not None, otherwise returns v.
func (b *bisectArgs) keyOf(v pytypes.Object) (pytypes.Object, error) {
	if b.key == pytypes.None {
		return v, nil
	}
	return pytypes.Call(b.key, pytypes.Tuple{v}, pytypes.StringDict{})
}

// bisectLeft implements _bisect.bisect_left(a, x, lo=0, hi=None, *, key=None).
// It finds the first index where a[i] >= x (comparing key(a[i]) < x when a
// key function is given).
func bisectLeft(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	b, err := parseBisectArgs(name, args, kwargs)
	if err != nil {
		return nil, err
	}
	xKey := b.x
	lo, hi := b.lo, b.hi
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		item, err := b.itemAt(mid)
		if err != nil {
			return nil, err
		}
		itemKey, err := b.keyOf(item)
		if err != nil {
			return nil, err
		}
		less, err := pytypes.Lt(itemKey, xKey)
		if err != nil {
			return nil, err
		}
		if less == pytypes.True {
			lo = mid + 1
		} else {
			hi = mid
		}
	}
	return pytypes.Int(lo), nil
}

// bisectRight implements _bisect.bisect_right(a, x, lo=0, hi=None, *, key=None).
// It finds the first index where a[i] > x (comparing x < key(a[i]) when a key
// function is given).
func bisectRight(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	b, err := parseBisectArgs(name, args, kwargs)
	if err != nil {
		return nil, err
	}
	xKey := b.x
	lo, hi := b.lo, b.hi
	for lo < hi {
		mid := int(uint(lo+hi) >> 1)
		item, err := b.itemAt(mid)
		if err != nil {
			return nil, err
		}
		itemKey, err := b.keyOf(item)
		if err != nil {
			return nil, err
		}
		less, err := pytypes.Lt(xKey, itemKey)
		if err != nil {
			return nil, err
		}
		if less == pytypes.True {
			hi = mid
		} else {
			lo = mid + 1
		}
	}
	return pytypes.Int(lo), nil
}

// insort implements the shared body of insort_left and insort_right: locate
// the insertion point and call a.insert(lo, x).
func insort(name string, args pytypes.Tuple, kwargs pytypes.StringDict, right bool) (pytypes.Object, error) {
	b, err := parseBisectArgs(name, args, kwargs)
	if err != nil {
		return nil, err
	}
	var indexObj pytypes.Object
	if right {
		indexObj, err = bisectRight(name, pytypes.Tuple{b.a, b.x, pytypes.Int(b.lo), pytypes.Int(b.hi)}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "key", Value: b.key}))
	} else {
		indexObj, err = bisectLeft(name, pytypes.Tuple{b.a, b.x, pytypes.Int(b.lo), pytypes.Int(b.hi)}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "key", Value: b.key}))
	}
	if err != nil {
		return nil, err
	}
	insert, err := pytypes.GetAttrString(b.a, "insert")
	if err != nil {
		return nil, err
	}
	_, err = pytypes.Call(insert, pytypes.Tuple{indexObj, b.x}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// bisectLeftMethod implements _bisect.bisect_left.
func bisectLeftMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return bisectLeft("bisect_left", args, kwargs)
}

// bisectRightMethod implements _bisect.bisect_right.
func bisectRightMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return bisectRight("bisect_right", args, kwargs)
}

// insortLeftMethod implements _bisect.insort_left.
func insortLeftMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return insort("insort_left", args, kwargs, false)
}

// insortRightMethod implements _bisect.insort_right.
func insortRightMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return insort("insort_right", args, kwargs, true)
}
