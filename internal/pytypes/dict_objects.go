// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Non-string keys in StringDict.
//
// StringDict keeps string keys in its Go-facing map and ordered entries; the
// Python dict protocol accepts any hashable key, which Lib/enum.py needs for
// its value-to-member maps. Non-string entries live in the same insertion
// order slice and are matched by Python equality.

package pytypes

// RestrictKeysToString marks d as accepting only string keys. A non-string
// key passed to any dict operation then raises the KeyError the string-only
// StringDict raised before phase 56.
func (d StringDict) RestrictKeysToString() {
	if d.data != nil {
		d.data.stringKeyOnly = true
	}
}

// keyTypeError returns the non-string key error when d is string-key only.
func (d StringDict) keyTypeError(key Object) error {
	if d.data != nil && d.data.stringKeyOnly {
		if _, ok := key.(String); !ok {
			return ExceptionNewf(KeyError, "FIXME can only have string keys!: %v", key)
		}
	}
	return nil
}

// DictPair is one key/value pair of a StringDict with either a string or a
// non-string Python key.
type DictPair struct {
	Key   Object
	Value Object
}

// ObjectItems returns every entry in insertion order with its Python key.
func (d StringDict) ObjectItems() []DictPair {
	if d.data == nil {
		return nil
	}
	out := make([]DictPair, 0, len(d.data.order))
	for _, e := range d.data.order {
		if e.isObj {
			out = append(out, DictPair{Key: e.keyObj, Value: e.value})
		} else {
			out = append(out, DictPair{Key: String(e.keyStr), Value: d.data.values[e.keyStr]})
		}
	}
	return out
}

// hashableKey validates a non-string Python dict key, returning CPython's
// unhashable type TypeError when the key cannot be hashed.
func hashableKey(key Object) error {
	if _, err := hashObject(key); err != nil {
		return err
	}
	return nil
}

// keysEqual reports whether two dict keys are the same key under Python
// equality.
func keysEqual(a, b Object) bool {
	if a == nil || b == nil {
		return a == b
	}
	if as, ok := a.(String); ok {
		bs, ok := b.(String)
		return ok && as == bs
	}
	if _, ok := b.(String); ok {
		return false
	}
	if objectIdentical(a, b) {
		return true
	}
	res, err := Eq(a, b)
	if err != nil {
		return false
	}
	return res == True
}

// GetObject looks key up in d using Python dict key rules.
func (d StringDict) GetObject(key Object) (Object, bool, error) {
	if s, ok := key.(String); ok {
		obj, found := d.Get(string(s))
		return obj, found, nil
	}
	if err := d.keyTypeError(key); err != nil {
		return nil, false, err
	}
	if err := hashableKey(key); err != nil {
		return nil, false, err
	}
	if d.data == nil {
		return nil, false, nil
	}
	for _, e := range d.data.order {
		if e.isObj && keysEqual(e.keyObj, key) {
			return e.value, true, nil
		}
	}
	return nil, false, nil
}

// SetObject stores value under key using Python dict key rules.
func (d *StringDict) SetObject(key Object, value Object) error {
	if s, ok := key.(String); ok {
		d.Set(string(s), value)
		return nil
	}
	if err := d.keyTypeError(key); err != nil {
		return err
	}
	if err := hashableKey(key); err != nil {
		return err
	}
	if d.data == nil {
		d.data = &stringDictData{values: make(map[string]Object)}
	}
	if d.data.values == nil {
		d.data.values = make(map[string]Object)
	}
	for i := range d.data.order {
		e := &d.data.order[i]
		if e.isObj && keysEqual(e.keyObj, key) {
			e.value = value
			return nil
		}
	}
	d.data.order = append(d.data.order, dictEntry{keyObj: key, value: value, isObj: true})
	return nil
}

// DeleteObject removes key using Python dict key rules and reports whether it
// was present.
func (d *StringDict) DeleteObject(key Object) (bool, error) {
	if s, ok := key.(String); ok {
		return d.Delete(string(s)), nil
	}
	if err := d.keyTypeError(key); err != nil {
		return false, err
	}
	if err := hashableKey(key); err != nil {
		return false, err
	}
	if d.data == nil {
		return false, nil
	}
	for i := range d.data.order {
		e := d.data.order[i]
		if e.isObj && keysEqual(e.keyObj, key) {
			copy(d.data.order[i:], d.data.order[i+1:])
			d.data.order = d.data.order[:len(d.data.order)-1]
			return true, nil
		}
	}
	return false, nil
}

// ContainsObject reports whether key is present using Python dict key rules.
func (d StringDict) ContainsObject(key Object) (bool, error) {
	_, found, err := d.GetObject(key)
	return found, err
}
