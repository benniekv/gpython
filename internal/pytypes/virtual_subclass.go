// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

import "sync"

// virtualSubclassMu guards virtualBases, the abc.ABCMeta.register relations.
var (
	virtualSubclassMu sync.RWMutex
	virtualBases      map[*Type][]*Type
)

// RegisterVirtualSubclass records that subclass is a virtual subclass of
// base, as abc.ABCMeta.register does. The relation is consulted by IsSubtype
// and is transitive through both real and virtual bases, so issubclass and
// isinstance see the registration. It was added in phase 52 for the _io ABC
// registrations CPython's io.py performs; the full abc module is phase 56.
func RegisterVirtualSubclass(base, subclass *Type) {
	if base == nil || subclass == nil {
		return
	}
	virtualSubclassMu.Lock()
	defer virtualSubclassMu.Unlock()
	if virtualBases == nil {
		virtualBases = make(map[*Type][]*Type)
	}
	for _, existing := range virtualBases[subclass] {
		if existing == base {
			return
		}
	}
	virtualBases[subclass] = append(virtualBases[subclass], base)
}

// UnregisterVirtualSubclass removes the virtual subclass relation recorded
// by RegisterVirtualSubclass for one base and subclass pair, as
// _abc._reset_registry does when a class registry is cleared.
func UnregisterVirtualSubclass(base, subclass *Type) {
	if base == nil || subclass == nil {
		return
	}
	virtualSubclassMu.Lock()
	defer virtualSubclassMu.Unlock()
	bases := virtualBases[subclass]
	for i, existing := range bases {
		if existing == base {
			copy(bases[i:], bases[i+1:])
			bases = bases[:len(bases)-1]
			if len(bases) == 0 {
				delete(virtualBases, subclass)
			} else {
				virtualBases[subclass] = bases
			}
			return
		}
	}
}

// virtualBasesOf returns a copy of the bases subclass was registered as a
// virtual subclass of. The copy lets the caller release the lock before
// recursing into IsSubtype.
func virtualBasesOf(subclass *Type) []*Type {
	virtualSubclassMu.RLock()
	defer virtualSubclassMu.RUnlock()
	src := virtualBases[subclass]
	if len(src) == 0 {
		return nil
	}
	out := make([]*Type, len(src))
	copy(out, src)
	return out
}

// hasVirtualSupertype reports whether b is reachable from a through real or
// virtual base edges. It is only called when a real MRO walk did not find b.
func hasVirtualSupertype(a, b *Type) bool {
	virtualSubclassMu.RLock()
	empty := len(virtualBases) == 0
	virtualSubclassMu.RUnlock()
	if empty {
		return false
	}
	queue := []*Type{a}
	seen := map[*Type]bool{}
	for len(queue) > 0 {
		x := queue[0]
		queue = queue[1:]
		if x == nil || seen[x] {
			continue
		}
		seen[x] = true
		if x == b {
			return true
		}
		if len(x.Mro) != 0 {
			for _, baseObj := range x.Mro {
				if base, ok := baseObj.(*Type); ok {
					queue = append(queue, base)
				}
			}
		} else if x.Base != nil {
			queue = append(queue, x.Base)
		}
		queue = append(queue, virtualBasesOf(x)...)
	}
	return false
}

// IsSubtype reports whether a is b or a subclass of b. A real MRO walk comes
// first; when it finds no match the abc.ABCMeta.register virtual subclasses
// are followed as well.
func (a *Type) IsSubtype(b *Type) bool {
	mro := a.Mro
	if len(mro) != 0 {
		// Deal with multiple inheritance without recursion
		// by walking the MRO tuple
		for _, baseObj := range mro {
			base := baseObj.(*Type)
			if base == b {
				return true
			}
		}
		return hasVirtualSupertype(a, b)
	} else {
		// a is not completely initilized yet; follow tp_base
		orig := a
		for {
			if a == b {
				return true
			}
			a = a.Base
			if a == nil {
				break
			}
		}
		if b == ObjectType {
			return true
		}
		return hasVirtualSupertype(orig, b)
	}
}
