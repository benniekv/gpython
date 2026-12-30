// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 36 frame locals semantics (PEP 667): Frame builtin/snapshot
// views and the write-through FrameLocalsProxy core mapping operations.

package pytypes

import "testing"

// newPEP667TestFrame builds an optimized frame with fast locals a=1, unbound
// b, cell argument p=5, hidden temporary, cell c=3 and free variable f=4.
func newPEP667TestFrame() *Frame {
	hidden := "<save>x#1"
	code := &Code{
		Nlocals:        4,
		Varnames:       []string{"a", "b", "p", hidden},
		Cellvars:       []string{"c", "p"},
		Freevars:       []string{"f"},
		Flags:          CO_OPTIMIZED | CO_NEWLOCALS,
		HiddenVarnames: map[string]bool{hidden: true},
	}
	alloc := make([]Object, 4+2+1)
	alloc[0] = Int(1)
	alloc[2] = nil // cell argument p has its value in the cell
	alloc[3] = Int(99)
	alloc[4] = NewCell(Int(3))
	alloc[5] = NewCell(Int(5))
	alloc[6] = NewCell(Int(4))
	return &Frame{
		Code:            code,
		Localsplus:      alloc,
		LocalVars:       Tuple(alloc[:4]),
		CellAndFreeVars: Tuple(alloc[4:]),
		Locals:          NewStringDict(),
		Globals:         NewStringDict(),
		Builtins:        NewStringDict(),
	}
}

// pep667WantError fails unless err is a *Exception of wantType with wantText
// as its first string argument.
func pep667WantError(t *testing.T, err error, wantType *Type, wantText string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s: %q, got nil", wantType.Name, wantText)
	}
	exc, ok := err.(*Exception)
	if !ok {
		t.Fatalf("error is %T (%v), want *Exception", err, err)
	}
	if exc.Base != wantType {
		t.Errorf("error type = %s, want %s", exc.Base.Name, wantType.Name)
	}
	args, ok := exc.Args.(Tuple)
	if !ok || len(args) == 0 {
		t.Fatalf("error args = %#v, want non-empty tuple", exc.Args)
	}
	text, _ := args[0].(String)
	if string(text) != wantText {
		t.Errorf("error text = %q, want %q", string(text), wantText)
	}
}

// TestFrameLocalsViews checks IsOptimized, FLocals, BuiltinLocals and
// LocalsSnapshot for optimized and module/class style frames.
func TestFrameLocalsViews(t *testing.T) {
	frame := newPEP667TestFrame()
	if !frame.IsOptimized() {
		t.Error("IsOptimized = false for CO_OPTIMIZED frame")
	}
	if (&Frame{Code: &Code{Flags: CO_NEWLOCALS}}).IsOptimized() {
		t.Error("IsOptimized = true for non-optimized frame")
	}
	if (&Frame{}).IsOptimized() {
		t.Error("IsOptimized = true for nil Code")
	}

	snap := frame.LocalsSnapshot()
	gotKeys := snap.Keys()
	wantKeys := []string{"a", "p", "c", "f"}
	if len(gotKeys) != len(wantKeys) {
		t.Fatalf("snapshot keys = %v, want %v", gotKeys, wantKeys)
	}
	for i := range wantKeys {
		if gotKeys[i] != wantKeys[i] {
			t.Errorf("snapshot keys[%d] = %q, want %q", i, gotKeys[i], wantKeys[i])
		}
	}
	for key, want := range map[string]int{"a": 1, "p": 5, "c": 3, "f": 4} {
		got, ok := snap.Get(key)
		if !ok || got != Int(want) {
			t.Errorf("snapshot[%s] = %#v (ok %v), want %d", key, got, ok, want)
		}
	}
	if _, ok := snap.Get("b"); ok {
		t.Error("snapshot contains unbound local b")
	}
	if _, ok := snap.Get("<save>x#1"); ok {
		t.Error("snapshot contains hidden temporary")
	}
	if snap.Same(frame.LocalsSnapshot()) {
		t.Error("two snapshots share backing storage, want independent")
	}
	snap.Set("a", Int(100))
	if frame.Localsplus[0] != Int(1) {
		t.Errorf("mutating snapshot changed fast local to %#v", frame.Localsplus[0])
	}

	if built := frame.BuiltinLocals(); built.Same(snap) {
		t.Error("BuiltinLocals reused prior snapshot storage")
	}
	if got, ok := frame.BuiltinLocals().Get("a"); !ok || got != Int(1) {
		t.Errorf("BuiltinLocals snapshot a = %#v (ok %v), want 1", got, ok)
	}

	first := frame.FLocals()
	p1, ok := first.(*FrameLocalsProxy)
	if !ok {
		t.Fatalf("FLocals optimized = %T, want *FrameLocalsProxy", first)
	}
	second := frame.FLocals()
	p2, ok := second.(*FrameLocalsProxy)
	if !ok || p1 == p2 {
		t.Errorf("FLocals must return a new proxy, got p1=%p p2=%p", p1, p2)
	}

	// Non-optimized frames expose their live namespace dict.
	module := &Frame{Code: &Code{Flags: CO_NOFREE}, Globals: NewStringDict()}
	module.Locals = module.Globals
	module.Globals.Set("g", Int(7))
	live := module.BuiltinLocals()
	if !live.Same(module.Globals) {
		t.Error("BuiltinLocals for module does not return the live globals dict")
	}
	live.Set("g", Int(8))
	if got, _ := module.Globals.Get("g"); got != Int(8) {
		t.Errorf("module live locals write = %#v, want 8", got)
	}
	if got, ok := module.FLocals().(StringDict); !ok || !got.Same(module.Globals) {
		t.Errorf("FLocals non-optimized = %#v, want live StringDict", module.FLocals())
	}
	zero := &Frame{Code: &Code{}}
	if got, ok := zero.FLocals().(StringDict); !ok || got.IsZero() {
		t.Errorf("FLocals zero-locals frame = %#v, want allocated empty StringDict", zero.FLocals())
	}
	zero2 := &Frame{Code: &Code{}}
	if got := zero2.BuiltinLocals(); got.IsZero() {
		t.Error("BuiltinLocals zero-locals frame returned zero dict")
	}

	// The f_locals property returns the same views.
	prop, ok := FrameType.Dict.Get("f_locals")
	if !ok {
		t.Fatal("Frame.f_locals property not installed")
	}
	res, err := prop.(*Property).Fget(frame)
	if err != nil {
		t.Fatalf("f_locals Fget failed: %v", err)
	}
	if _, ok := res.(*FrameLocalsProxy); !ok {
		t.Errorf("f_locals optimized = %T, want *FrameLocalsProxy", res)
	}
}

// TestFrameLocalsSnapshotNilCode and helper edge cases check nil Code handling.
func TestFrameLocalsSnapshotNilCode(t *testing.T) {
	empty := &Frame{}
	if got := empty.LocalsSnapshot(); got.Len() != 0 {
		t.Errorf("LocalsSnapshot nil Code keys = %v, want empty", got.Keys())
	}
	if entries := empty.localEntries(); len(entries) != 0 {
		t.Errorf("localEntries nil Code = %v, want empty", entries)
	}
	if _, ok := empty.localSlot(localFast, 0); ok {
		t.Error("localSlot nil Code = ok, want false")
	}
	empty.setLocalValue(localFast, 0, Int(1))
	empty.setLocalValue(localCell, 0, Int(1))
	empty.setLocalValue(localNone, 0, Int(1))
	if _, _, found := empty.localSymbol("x"); found {
		t.Error("localSymbol nil Code found x")
	}
}

// TestFrameLocalsProxyMapping checks the proxy's core Mapping protocol.
func TestFrameLocalsProxyMapping(t *testing.T) {
	frame := newPEP667TestFrame()
	proxy := NewFrameLocalsProxy(frame)
	if proxy.Type() != FrameLocalsProxyType {
		t.Errorf("proxy.Type() = %v, want FrameLocalsProxyType", proxy.Type())
	}
	if FrameLocalsProxyType.Name != "FrameLocalsProxy" {
		t.Errorf("FrameLocalsProxyType.Name = %q", FrameLocalsProxyType.Name)
	}

	if n, err := proxy.M__len__(); err != nil || n != Int(4) {
		t.Errorf("len = %v (%v), want 4", n, err)
	}
	it, err := proxy.M__iter__()
	if err != nil {
		t.Fatalf("iter failed: %v", err)
	}
	var keys []string
	for {
		item, err := Next(it)
		if err == StopIteration {
			break
		}
		if err != nil {
			t.Fatalf("Next failed: %v", err)
		}
		keys = append(keys, string(item.(String)))
	}
	if got, want := len(keys), 4; got != want || keys[0] != "a" || keys[1] != "p" || keys[2] != "c" || keys[3] != "f" {
		t.Errorf("iter keys = %v, want [a p c f]", keys)
	}

	for _, tc := range []struct {
		key  Object
		want bool
	}{
		{String("a"), true},
		{String("b"), false}, // unbound local
		{String("p"), true},  // cell argument
		{String("c"), true},
		{String("f"), true},
		{String("missing"), false},
		{Int(7), false},
	} {
		got, err := proxy.M__contains__(tc.key)
		if err != nil || got != Bool(tc.want) {
			t.Errorf("contains(%#v) = %v (%v), want %v", tc.key, got, err, tc.want)
		}
	}
	if _, err := proxy.M__contains__(NewListFromItems([]Object{Int(1)})); err == nil {
		t.Error("contains(list) succeeded, want unhashable TypeError")
	}

	for key, want := range map[string]Object{"a": Int(1), "p": Int(5), "c": Int(3), "f": Int(4)} {
		got, err := proxy.M__getitem__(String(key))
		if err != nil || got != want {
			t.Errorf("getitem(%s) = %#v (%v), want %#v", key, got, err, want)
		}
	}
	_, err = proxy.M__getitem__(String("b"))
	pep667WantError(t, err, KeyError, "local variable ''b'' is not defined")
	_, err = proxy.M__getitem__(String("zzz"))
	pep667WantError(t, err, KeyError, "local variable ''zzz'' is not defined")
	_, err = proxy.M__getitem__(Int(7))
	pep667WantError(t, err, KeyError, "local variable '7' is not defined")

	// Writes update fast locals, cell arguments, cells and free variables.
	if _, err := proxy.M__setitem__(String("a"), Int(10)); err != nil {
		t.Fatalf("set a failed: %v", err)
	}
	if frame.Localsplus[0] != Int(10) {
		t.Errorf("fast a = %#v, want 10", frame.Localsplus[0])
	}
	if _, err := proxy.M__setitem__(String("b"), Int(11)); err != nil {
		t.Fatalf("set b failed: %v", err)
	}
	if frame.Localsplus[1] != Int(11) {
		t.Errorf("bound b = %#v, want 11", frame.Localsplus[1])
	}
	if _, err := proxy.M__setitem__(String("p"), Int(12)); err != nil {
		t.Fatalf("set p failed: %v", err)
	}
	if got, _ := frame.CellAndFreeVars[1].(*Cell).Get(), true; got != Int(12) {
		t.Errorf("cell p = %#v, want 12", got)
	}
	if _, err := proxy.M__setitem__(String("c"), Int(13)); err != nil {
		t.Fatalf("set c failed: %v", err)
	}
	if frame.CellAndFreeVars[0].(*Cell).Get() != Int(13) {
		t.Errorf("cell c = %#v, want 13", frame.CellAndFreeVars[0].(*Cell).Get())
	}
	if _, err := proxy.M__setitem__(String("f"), Int(14)); err != nil {
		t.Fatalf("set f failed: %v", err)
	}
	if frame.CellAndFreeVars[2].(*Cell).Get() != Int(14) {
		t.Errorf("free f = %#v, want 14", frame.CellAndFreeVars[2].(*Cell).Get())
	}

	// Extra keys are shared between proxies and appear in Snapshot.
	proxy2 := NewFrameLocalsProxy(frame)
	if _, err := proxy.M__setitem__(String("extra"), Int(20)); err != nil {
		t.Fatalf("set extra failed: %v", err)
	}
	if got, err := proxy2.M__getitem__(String("extra")); err != nil || got != Int(20) {
		t.Errorf("proxy2 extra = %#v (%v), want 20", got, err)
	}
	if _, err := proxy.M__setitem__(Int(1), String("one")); err != nil {
		t.Fatalf("set int extra failed: %v", err)
	}
	if got, err := proxy.M__getitem__(Int(1)); err != nil || got != String("one") {
		t.Errorf("int extra = %#v (%v), want 'one'", got, err)
	}
	snap := proxy.Snapshot()
	if got, _ := snap.Get("extra"); got != Int(20) {
		t.Errorf("snapshot extra = %#v, want 20", got)
	}
	if _, ok := snap.Get("1"); ok {
		t.Error("StringDict snapshot contains non-string extra key")
	}
	if _, err := proxy.M__setitem__(NewListFromItems([]Object{Int(1)}), Int(1)); err == nil {
		t.Error("setting unhashable extra succeeded")
	}

	// Deletion of local symbols is refused; extras delete normally.
	for _, key := range []Object{String("a"), String("b"), String("zzz")} {
		_, err := proxy.M__delitem__(key)
		if key == String("zzz") {
			pep667WantError(t, err, KeyError, "zzz")
		} else {
			pep667WantError(t, err, ValueError, "cannot remove local variables from FrameLocalsProxy")
		}
	}
	if _, err := proxy.M__delitem__(String("extra")); err != nil {
		t.Fatalf("delete extra failed: %v", err)
	}
	if _, err := proxy.M__delitem__(Int(1)); err != nil {
		t.Fatalf("delete int extra failed: %v", err)
	}
	_, err = proxy.M__delitem__(Int(42))
	if err == nil {
		t.Fatal("delete missing int succeeded")
	}
	exc := err.(*Exception)
	if exc.Base != KeyError || exc.Args.(Tuple)[0] != Int(42) {
		t.Errorf("delete missing int error = %#v, want KeyError(42) with original key", exc.Args)
	}

	_, err = GetAttrString(proxy, "clear")
	pep667WantError(t, err, AttributeError, "'FrameLocalsProxy' object has no attribute 'clear'")
}

// pep667BadRepr is an Object whose repr fails, exercising repr error paths.
type pep667BadRepr struct{}

// Type returns ObjectType so repr dispatch can find M__repr__.
func (pep667BadRepr) Type() *Type { return ObjectType }

// M__repr__ always fails with a TypeError.
func (pep667BadRepr) M__repr__() (Object, error) {
	return nil, ExceptionNewf(TypeError, "bad repr")
}

// TestFrameLocalsEdgeBranches covers hidden-name lookup, non-optimized free
// variable omission, nil-cell creation, unhashable deletion and repr errors.
func TestFrameLocalsEdgeBranches(t *testing.T) {
	frame := newPEP667TestFrame()
	proxy := NewFrameLocalsProxy(frame)
	if _, _, found := frame.localSymbol("<save>x#1"); found {
		t.Error("localSymbol found hidden temporary")
	}
	if got, err := proxy.M__contains__(String("<save>x#1")); err != nil || got != False {
		t.Errorf("contains hidden = %v (%v), want False", got, err)
	}
	if _, err := proxy.M__delitem__(NewListFromItems([]Object{Int(1)})); err == nil {
		t.Error("delete unhashable key succeeded")
	} else {
		pep667WantError(t, err, TypeError, "unhashable type: 'list'")
	}

	nonopt := &Frame{Code: &Code{Varnames: []string{"x"}, Nlocals: 1, Freevars: []string{"f"}}}
	alloc := make([]Object, 2)
	alloc[0] = Int(1)
	alloc[1] = NewCell(Int(2))
	nonopt.Localsplus = alloc
	nonopt.LocalVars = Tuple(alloc[:1])
	if got := nonopt.LocalsSnapshot(); len(got.Keys()) != 1 || got.Keys()[0] != "x" {
		t.Errorf("non-optimized snapshot keys = %v, want [x] without freevar", got.Keys())
	}

	nilCells := &Frame{Code: &Code{Nlocals: 0, Cellvars: []string{"c"}, Freevars: []string{"f"}}}
	nilCells.Localsplus = make([]Object, 2)
	nilCells.setLocalValue(localCell, 0, Int(5))
	nilCells.setLocalValue(localFree, 0, Int(6))
	if got, ok := nilCells.localSlot(localCell, 0); !ok || got != Int(5) {
		t.Errorf("created cell = %#v (%v), want 5", got, ok)
	}
	if got, ok := nilCells.localSlot(localFree, 0); !ok || got != Int(6) {
		t.Errorf("created free cell = %#v (%v), want 6", got, ok)
	}
	nilCells.setLocalValue(localFast, 5, Int(7))
	nilCells.setLocalValue(localCell, 9, Int(7))
	nilCells.setLocalValue(localFree, 9, Int(7))

	bad := &Frame{Code: &Code{Nlocals: 1, Varnames: []string{"x"}, Flags: CO_OPTIMIZED}}
	badAlloc := []Object{pep667BadRepr{}}
	bad.Localsplus = badAlloc
	bad.LocalVars = Tuple(badAlloc)
	if _, err := NewFrameLocalsProxy(bad).M__repr__(); err == nil {
		t.Error("repr with failing value succeeded")
	}
	if localVariableKeyError(pep667BadRepr{}) == nil {
		t.Error("localVariableKeyError with failing repr succeeded")
	}

	target := NewFrameLocalsProxy(newPEP667TestFrame())
	sourceFrame := newPEP667TestFrame()
	sourceFrame.extraLocals = append(sourceFrame.extraLocals, localsProxyEntry{
		key:   NewListFromItems([]Object{Int(1)}),
		value: Int(1),
	})
	if err := target.updateFromProxy(NewFrameLocalsProxy(sourceFrame)); err == nil {
		t.Error("updateFromProxy with unhashable source key succeeded")
	}
}

// TestFrameLocalsProxyReprEquality checks repr/str with recursion guard,
// equality and union operators directly.
func TestFrameLocalsProxyReprEquality(t *testing.T) {
	code := &Code{Nlocals: 2, Varnames: []string{"x", "y"}, Flags: CO_OPTIMIZED}
	alloc := make([]Object, 2)
	alloc[0], alloc[1] = Int(1), Int(2)
	frame := &Frame{Code: code, Localsplus: alloc, LocalVars: Tuple(alloc)}
	p := NewFrameLocalsProxy(frame)
	if got, err := p.M__repr__(); err != nil || got != String("{'x': 1, 'y': 2}") {
		t.Errorf("repr = %#v (%v), want simple dict", got, err)
	}
	if got, err := p.M__str__(); err != nil || got != String("{'x': 1, 'y': 2}") {
		t.Errorf("str = %#v (%v), want simple dict", got, err)
	}
	alloc[0] = p
	if got, err := p.M__repr__(); err != nil || got != String("{'x': {...}, 'y': 2}") {
		t.Errorf("recursive repr = %#v (%v), want placeholder", got, err)
	}

	otherFrame := &Frame{Code: code, Localsplus: make([]Object, 2), LocalVars: make(Tuple, 2)}
	q := NewFrameLocalsProxy(otherFrame)
	if eq, err := p.M__eq__(p); err != nil || eq != True {
		t.Errorf("p == p = %v (%v), want True", eq, err)
	}
	if eq, err := p.M__eq__(NewFrameLocalsProxy(frame)); err != nil || eq != True {
		t.Errorf("same-frame proxies == = %v (%v), want True", eq, err)
	}
	if eq, err := p.M__eq__(q); err != nil || eq != False {
		t.Errorf("different-frame proxies == = %v (%v), want False", eq, err)
	}
	if eq, err := p.M__eq__(StringDict{}); err != nil || eq != NotImplemented {
		t.Errorf("proxy == dict = %v (%v), want NotImplemented", eq, err)
	}
	if ne, err := p.M__ne__(p); err != nil || ne != False {
		t.Errorf("p != p = %v (%v), want False", ne, err)
	}
	if ne, err := p.M__ne__(q); err != nil || ne != True {
		t.Errorf("p != q = %v (%v), want True", ne, err)
	}
	if ne, err := p.M__ne__(StringDict{}); err != nil || ne != NotImplemented {
		t.Errorf("proxy != dict = %v (%v), want NotImplemented", ne, err)
	}

	dict := NewStringDictFromItems(DictItem{Key: "z", Value: Int(9)})
	orRes, err := p.M__or__(dict)
	if err != nil {
		t.Fatalf("M__or__ dict failed: %v", err)
	}
	if got := orRes.(StringDict); len(got.Keys()) != 3 || got.Keys()[0] != "x" || got.Keys()[2] != "z" {
		t.Errorf("proxy | dict keys = %v, want x y z", got.Keys())
	}
	if orRes, err := p.M__or__(q); err != nil || orRes == nil {
		t.Errorf("proxy | proxy = %#v (%v)", orRes, err)
	}
	if rorRes, err := p.M__ror__(dict); err != nil {
		t.Fatalf("dict | proxy failed: %v", err)
	} else if got := rorRes.(StringDict); got.Keys()[0] != "z" || got.Keys()[1] != "x" {
		t.Errorf("dict | proxy keys = %v, want z x y", got.Keys())
	}
	if rorRes, err := p.M__ror__(q); err != nil || rorRes == nil {
		t.Errorf("proxy | proxy ror = %#v (%v)", rorRes, err)
	}
	if res, err := p.M__or__(Int(1)); err != nil || res != NotImplemented {
		t.Errorf("proxy | 1 = %#v (%v), want NotImplemented", res, err)
	}
	if res, err := p.M__ror__(Int(1)); err != nil || res != NotImplemented {
		t.Errorf("1 | proxy = %#v (%v), want NotImplemented", res, err)
	}
	if res, err := p.M__ior__(dict); err != nil || res != p {
		t.Errorf("proxy |= dict = %#v (%v), want self", res, err)
	}
	if got, err := p.M__getitem__(String("z")); err != nil || got != Int(9) {
		t.Errorf("after |= z = %#v (%v), want 9", got, err)
	}
	_, err = p.M__ior__(NewListFromItems([]Object{Int(1)}))
	pep667WantError(t, err, TypeError, "update() argument must be dict or another FrameLocalsProxy")
}
