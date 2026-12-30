// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Mapping protocol operations of the PEP 667 FrameLocalsProxy: repr/str,
// identity equality, update/union helpers and the |, | and |= operators.

package pytypes

import (
	"bytes"
)

// M__repr__ renders the mapping like a dict, guarding against a proxy that is
// reachable from its own frame.
func (p *FrameLocalsProxy) M__repr__() (Object, error) {
	if p.reprActive {
		return String("{...}"), nil
	}
	p.reprActive = true
	defer func() { p.reprActive = false }()
	var out bytes.Buffer
	out.WriteString("{")
	for i, entry := range p.frame.localEntries() {
		if i > 0 {
			out.WriteString(", ")
		}
		keyRepr, err := ReprAsString(entry.key)
		if err != nil {
			return nil, err
		}
		valueRepr, err := ReprAsString(entry.value)
		if err != nil {
			return nil, err
		}
		out.WriteString(keyRepr)
		out.WriteString(": ")
		out.WriteString(valueRepr)
	}
	out.WriteString("}")
	return String(out.String()), nil
}

// M__str__ returns the same text as M__repr__.
func (p *FrameLocalsProxy) M__str__() (Object, error) {
	return p.M__repr__()
}

// M__getattr__ reports CPython 3.15's "'FrameLocalsProxy' object has no
// attribute '<name>'" text for attributes the proxy type does not define.
func (p *FrameLocalsProxy) M__getattr__(name string) (Object, error) {
	return nil, ExceptionNewf(AttributeError, "'FrameLocalsProxy' object has no attribute '%s'", name)
}

// M__eq__ compares proxies by frame identity: proxies of the same frame are
// equal, proxies of different frames and non-proxy operands are not.
func (p *FrameLocalsProxy) M__eq__(other Object) (Object, error) {
	q, ok := other.(*FrameLocalsProxy)
	if !ok {
		return NotImplemented, nil
	}
	if p.frame == q.frame {
		return True, nil
	}
	return False, nil
}

// M__ne__ is the negation of M__eq__.
func (p *FrameLocalsProxy) M__ne__(other Object) (Object, error) {
	res, err := p.M__eq__(other)
	if err != nil || res == NotImplemented {
		return res, err
	}
	if res == True {
		return False, nil
	}
	return True, nil
}

// updateFromProxy copies entries from a StringDict or another
// FrameLocalsProxy through M__setitem__, so local variables update in place.
func (p *FrameLocalsProxy) updateFromProxy(arg Object) error {
	switch src := arg.(type) {
	case StringDict:
		for _, item := range src.Items() {
			if _, err := p.M__setitem__(String(item.Key), item.Value); err != nil {
				return err
			}
		}
	case *FrameLocalsProxy:
		for _, entry := range src.frame.localEntries() {
			if _, err := p.M__setitem__(entry.key, entry.value); err != nil {
				return err
			}
		}
	default:
		return ExceptionNewf(TypeError, "update() argument must be dict or another FrameLocalsProxy")
	}
	return nil
}

// M__or__ implements proxy | dict as a plain dict snapshot, matching CPython
// 3.15's mapping union. Non-string extra keys are dropped because gpython's
// dict is string-keyed.
func (p *FrameLocalsProxy) M__or__(other Object) (Object, error) {
	var src StringDict
	switch o := other.(type) {
	case StringDict:
		src = o
	case *FrameLocalsProxy:
		src = o.Snapshot()
	default:
		return NotImplemented, nil
	}
	out := p.Snapshot()
	for _, item := range src.Items() {
		out.Set(item.Key, item.Value)
	}
	return out, nil
}

// M__ror__ implements dict | proxy as a plain dict snapshot.
func (p *FrameLocalsProxy) M__ror__(other Object) (Object, error) {
	switch o := other.(type) {
	case StringDict:
		out := o.Copy()
		for _, item := range p.Snapshot().Items() {
			out.Set(item.Key, item.Value)
		}
		return out, nil
	case *FrameLocalsProxy:
		return o.M__or__(p)
	default:
		return NotImplemented, nil
	}
}

// M__ior__ implements in-place union proxy |= mapping by writing every item
// through the proxy and returning the same proxy.
func (p *FrameLocalsProxy) M__ior__(other Object) (Object, error) {
	if err := p.updateFromProxy(other); err != nil {
		return nil, err
	}
	return p, nil
}
