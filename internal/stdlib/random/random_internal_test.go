// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the MT19937 core, the _random.Random type and its argument
// conversion helpers.

package random

import (
	"errors"
	"math/big"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// kw builds a one-entry keyword dict.
func kw(k string, v pytypes.Object) pytypes.StringDict {
	return pytypes.NewStringDictFromItems(pytypes.DictItem{Key: k, Value: v})
}

// callMethod calls a Python method on obj.
func callMethod(t *testing.T, obj pytypes.Object, name string, args ...pytypes.Object) (pytypes.Object, error) {
	t.Helper()
	attr, err := pytypes.GetAttrString(obj, name)
	if err != nil {
		return nil, err
	}
	return pytypes.Call(attr, pytypes.Tuple(args), pytypes.NewStringDict())
}

// errText returns the message of a pytypes error.
func errText(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if exc, ok := err.(*pytypes.Exception); ok {
		s, _ := pytypes.StrAsString(exc)
		return s
	}
	return err.Error()
}

// TestMTSequence checks the exact CPython MT19937 sequence for fixed seeds.
func TestMTSequence(t *testing.T) {
	r := &Random{}
	if err := seedWith(&r.st, pytypes.Int(42)); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if got := r.st.randomFloat(); got != 0.6394267984578837 {
		t.Errorf("Random(42).random() = %v", got)
	}
	r = &Random{}
	if err := seedWith(&r.st, pytypes.Int(42)); err != nil {
		t.Fatalf("seed: %v", err)
	}
	wantWords := []uint32{2746317213, 478163327, 107420369, 3184935163, 1181241943}
	for i, want := range wantWords {
		if got := r.st.uint32(); got != want {
			t.Errorf("word %d = %d, want %d", i, got, want)
		}
	}
	r = &Random{}
	if err := seedWith(&r.st, pytypes.Int(0)); err != nil {
		t.Fatalf("seed0: %v", err)
	}
	if got := r.st.randomFloat(); got != 0.8444218515250481 {
		t.Errorf("Random(0).random() = %v", got)
	}
	// BigInt seeding splits into little-endian 32-bit chunks.
	b := &Random{}
	if err := seedWith(&b.st, (*pytypes.BigInt)(new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 100), big.NewInt(12345)))); err != nil {
		t.Fatalf("big seed: %v", err)
	}
	if got := b.st.getrandbits(32); got != pytypes.Object(pytypes.Int(1910715478)) {
		t.Errorf("big seed getrandbits(32) = %v", got)
	}
	neg := &Random{}
	if err := seedWith(&neg.st, pytypes.Int(-42)); err != nil {
		t.Fatalf("negative seed: %v", err)
	}
	pos := &Random{}
	if err := seedWith(&pos.st, pytypes.Int(42)); err != nil {
		t.Fatalf("positive seed: %v", err)
	}
	if neg.st.state != pos.st.state {
		t.Error("negative seed does not match absolute value seed")
	}
}

// TestSeedArgTypes checks seedArg for the supported argument types and an
// unhashable object.
func TestSeedArgTypes(t *testing.T) {
	st := &mtState{}
	if err := st.seedArg(pytypes.True); err != nil {
		t.Fatalf("seed bool: %v", err)
	}
	if st.state[0] != 0x80000000 || st.index != mtN {
		t.Errorf("bool seed state = %x %d", st.state[0], st.index)
	}
	if err := st.seedArg(pytypes.Float(1.5)); err != nil {
		t.Fatalf("seed float: %v", err)
	}
	if got := st.randomFloat(); got != 0.551763726942059 {
		t.Errorf("float seed random = %v", got)
	}
	list := pytypes.NewListFromStrings([]string{"a"})
	if err := st.seedArg(list); err == nil || !strings.Contains(errText(t, err), "unhashable type") {
		t.Errorf("list seed error = %v", err)
	}
}

// TestSeedUrandomAndFallback checks system seeding and the time/pid fallback.
func TestSeedUrandomAndFallback(t *testing.T) {
	st := &mtState{}
	st.seedUrandom()
	if st.state[0] != 0x80000000 {
		t.Errorf("urandom seed state[0] = %x", st.state[0])
	}
	old := randRead
	randRead = func(p []byte) (int, error) { return 0, errors.New("no entropy") }
	defer func() { randRead = old }()
	st = &mtState{}
	st.seedUrandom()
	if st.state[0] != 0x80000000 || st.index != mtN {
		t.Errorf("fallback seed state = %x %d", st.state[0], st.index)
	}
}

// TestGetrandbits checks the boundary bit counts and big integer results.
func TestGetrandbits(t *testing.T) {
	st := &mtState{}
	st.initByArray([]uint32{42})
	if got := st.getrandbits(0); got != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("getrandbits(0) = %v", got)
	}
	st.initByArray([]uint32{42})
	if got := st.getrandbits(100); got == nil {
		t.Error("getrandbits(100) nil")
	} else if _, ok := got.(*pytypes.BigInt); !ok && got.(pytypes.Int) >= 0 {
		t.Errorf("getrandbits(100) type = %T", got)
	}
	st.initByArray([]uint32{42})
	if got := st.getrandbits(64); got == nil {
		t.Error("getrandbits(64) nil")
	}
}

// TestRandomPythonSurface checks the Python callable type and methods.
func TestRandomPythonSurface(t *testing.T) {
	obj, err := pytypes.Call(randomType, pytypes.Tuple{pytypes.Int(42)}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("Random(42): %v", err)
	}
	r := obj.(*Random)
	if rep, _ := r.M__repr__(); !strings.HasPrefix(string(rep.(pytypes.String)), "<_random.Random object at") {
		t.Errorf("repr = %v", rep)
	}
	if got, err := callMethod(t, r, "random"); err != nil || got != pytypes.Object(pytypes.Float(0.6394267984578837)) {
		t.Errorf("random() = %v, %v", got, err)
	}
	if got, err := callMethod(t, r, "getrandbits", pytypes.Int(32)); err != nil || got != pytypes.Object(pytypes.Int(107420369)) {
		t.Errorf("getrandbits = %v, %v", got, err)
	}
	state, err := callMethod(t, r, "getstate")
	if err != nil {
		t.Fatalf("getstate: %v", err)
	}
	tuple := state.(pytypes.Tuple)
	if len(tuple) != mtN+1 {
		t.Errorf("state length = %d", len(tuple))
	}
	other, _ := pytypes.Call(randomType, pytypes.Tuple{}, pytypes.NewStringDict())
	if _, err := callMethod(t, other, "setstate", state); err != nil {
		t.Errorf("setstate: %v", err)
	}
	a, _ := callMethod(t, other, "random")
	if _, err := callMethod(t, r, "seed"); err != nil {
		t.Errorf("seed(None): %v", err)
	}
	_ = a
	if _, err := callMethod(t, r, "seed", pytypes.Int(7)); err != nil {
		t.Errorf("seed(7): %v", err)
	}
	if got, err := callMethod(t, r, "getrandbits", pytypes.Int(7)); err != nil || got == nil {
		t.Errorf("getrandbits after seed = %v, %v", got, err)
	}
}

// TestRandomMethodErrors checks the method argument errors.
func TestRandomMethodErrors(t *testing.T) {
	r := &Random{}
	if err := seedWith(&r.st, pytypes.Int(1)); err != nil {
		t.Fatalf("seed: %v", err)
	}
	if _, err := pytypes.Call(member(t, r, "random"), pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(errText(t, err), "takes no arguments (1 given)") {
		t.Errorf("random arg = %v", err)
	}
	if _, err := pytypes.Call(member(t, r, "random"), nil, kw("x", pytypes.Int(1))); err == nil ||
		!strings.Contains(errText(t, err), "takes no keyword arguments") {
		t.Errorf("random kw = %v", err)
	}
	if _, err := pytypes.Call(member(t, r, "seed"), pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(errText(t, err), "takes at most 1 argument") {
		t.Errorf("seed two = %v", err)
	}
	if _, err := pytypes.Call(member(t, r, "seed"), nil, kw("n", pytypes.Int(1))); err == nil ||
		!strings.Contains(errText(t, err), "takes no keyword arguments") {
		t.Errorf("seed kw = %v", err)
	}
	if _, err := pytypes.Call(member(t, r, "getstate"), pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict()); err == nil {
		t.Error("getstate arg accepted")
	}
	if _, err := pytypes.Call(member(t, r, "getstate"), nil, kw("x", pytypes.Int(1))); err == nil {
		t.Error("getstate kw accepted")
	}
	if _, err := pytypes.Call(member(t, r, "setstate"), nil, pytypes.NewStringDict()); err == nil {
		t.Error("setstate no args accepted")
	}
	if _, err := pytypes.Call(member(t, r, "setstate"), pytypes.Tuple{pytypes.Int(1)}, kw("x", pytypes.Int(1))); err == nil {
		t.Error("setstate kw accepted")
	}
	if _, err := pytypes.Call(member(t, r, "getrandbits"), pytypes.Tuple{pytypes.Int(1)}, kw("k", pytypes.Int(1))); err == nil {
		t.Error("getrandbits kw accepted")
	}
	if _, err := pytypes.Call(member(t, r, "getrandbits"), nil, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(errText(t, err), "takes exactly one argument (0 given)") {
		t.Errorf("getrandbits none = %v", err)
	}
	if _, err := pytypes.Call(member(t, r, "getrandbits"), pytypes.Tuple{pytypes.Int(-1)}, pytypes.NewStringDict()); err == nil ||
		errText(t, err) != "Cannot convert negative int" {
		t.Errorf("getrandbits negative = %v", err)
	}
	if _, err := pytypes.Call(member(t, r, "getrandbits"), pytypes.Tuple{pytypes.String("3")}, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(errText(t, err), "cannot be interpreted as an integer") {
		t.Errorf("getrandbits str = %v", err)
	}
	// Constructor errors.
	if _, err := pytypes.Call(randomType, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(errText(t, err), "Random expected at most 1 argument, got 2") {
		t.Errorf("Random(1,2) = %v", err)
	}
	if _, err := pytypes.Call(randomType, nil, kw("seed", pytypes.Int(1))); err == nil ||
		!strings.Contains(errText(t, err), "Random() takes no keyword arguments") {
		t.Errorf("Random(seed=) = %v", err)
	}
}

// TestStateSetterErrors checks the setstate element and index conversions.
func TestStateSetterErrors(t *testing.T) {
	r := &Random{}
	if err := seedWith(&r.st, pytypes.Int(1)); err != nil {
		t.Fatalf("seed: %v", err)
	}
	state, err := callMethod(t, r, "getstate")
	if err != nil {
		t.Fatalf("getstate: %v", err)
	}
	tuple := state.(pytypes.Tuple)
	bad := append(pytypes.Tuple{}, tuple...)
	bad[mtN] = pytypes.Int(625)
	if _, err := callMethod(t, r, "setstate", bad); err == nil || errText(t, err) != "invalid state" {
		t.Errorf("invalid index = %v", err)
	}
	bad = append(pytypes.Tuple{}, tuple...)
	bad[0] = pytypes.Int(-1)
	if _, err := callMethod(t, r, "setstate", bad); err == nil ||
		errText(t, err) != "can't convert negative value to unsigned int" {
		t.Errorf("negative elem = %v", err)
	}
	bad = append(pytypes.Tuple{}, tuple...)
	bad[0] = pytypes.Int(1 << 40)
	if _, err := callMethod(t, r, "setstate", bad); err != nil {
		t.Errorf("big elem truncation = %v", err)
	}
	bad = append(pytypes.Tuple{}, tuple...)
	bad[0] = pytypes.Float(1.5)
	if _, err := callMethod(t, r, "setstate", bad); err == nil || errText(t, err) != "an integer is required" {
		t.Errorf("float elem = %v", err)
	}
	if _, err := callMethod(t, r, "setstate", pytypes.NewListFromStrings(nil)); err == nil ||
		errText(t, err) != "state vector must be a tuple" {
		t.Errorf("list state = %v", err)
	}
	if _, err := callMethod(t, r, "setstate", pytypes.Tuple{pytypes.Int(1)}); err == nil ||
		errText(t, err) != "state vector is the wrong size" {
		t.Errorf("short state = %v", err)
	}
	// The unsigned/signed conversion helpers on BigInt and bad types.
	if _, err := asUnsignedLong((*pytypes.BigInt)(new(big.Int).Lsh(big.NewInt(1), 100))); err == nil {
		t.Error("asUnsignedLong huge accepted")
	}
	if _, err := asSignedLong((*pytypes.BigInt)(new(big.Int).Lsh(big.NewInt(1), 100))); err == nil {
		t.Error("asSignedLong huge accepted")
	}
	if _, err := asUnsignedLongLong((*pytypes.BigInt)(new(big.Int).Lsh(big.NewInt(1), 100))); err == nil {
		t.Error("asUnsignedLongLong huge accepted")
	}
	if _, err := asUnsignedLongLong(pytypes.Int(-1)); err == nil {
		t.Error("asUnsignedLongLong negative accepted")
	}
	if v, err := asUnsignedLong(pytypes.True); err != nil || v != 1 {
		t.Errorf("asUnsignedLong(True) = %d, %v", v, err)
	}
	if v, err := asUnsignedLong((*pytypes.BigInt)(big.NewInt(9))); err != nil || v != 9 {
		t.Errorf("asUnsignedLong(BigInt) = %d, %v", v, err)
	}
	if v, err := asSignedLong(pytypes.False); err != nil || v != 0 {
		t.Errorf("asSignedLong(False) = %d, %v", v, err)
	}
	if v, err := asUnsignedLongLong((*pytypes.BigInt)(big.NewInt(9))); err != nil || v != 9 {
		t.Errorf("asUnsignedLongLong(BigInt) = %d, %v", v, err)
	}
	if _, err := asSignedLong(pytypes.String("x")); err == nil || errText(t, err) != "an integer is required" {
		t.Errorf("asSignedLong(str) = %v", err)
	}
	if _, err := asUnsignedLongLong(pytypes.String("x")); err == nil {
		t.Error("asUnsignedLongLong(str) accepted")
	}
}

// TestHeapSubclassState checks the state map used by Python subclasses of
// _random.Random, and the no-state errors.
func TestHeapSubclassState(t *testing.T) {
	heapType := &pytypes.Type{ObjectType: randomType, Name: "Sub"}
	s1 := stateOf(heapType)
	if s1 == nil {
		t.Fatal("stateOf(heapType) = nil")
	}
	s1.index = 5
	if s2 := stateOf(heapType); s2 != s1 {
		t.Error("stateOf(heapType) returned different state")
	}
	if stateOf(pytypes.Int(1)) != nil {
		t.Error("stateOf(int) not nil")
	}
	if _, err := randomMethod(pytypes.Int(1), nil, pytypes.NewStringDict()); err == nil {
		t.Error("randomMethod(int) accepted")
	}
	if _, err := seedMethod(pytypes.Int(1), nil, pytypes.NewStringDict()); err == nil {
		t.Error("seedMethod(int) accepted")
	}
	if _, err := getstateMethod(pytypes.Int(1), nil, pytypes.NewStringDict()); err == nil {
		t.Error("getstateMethod(int) accepted")
	}
	if _, err := setstateMethod(pytypes.Int(1), pytypes.Tuple{
		pytypes.Int(0), pytypes.Int(0), pytypes.Int(0),
	}, pytypes.NewStringDict()); err == nil {
		t.Error("setstateMethod(int) short accepted")
	}
	if _, err := getrandbitsMethod(pytypes.Int(1), pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict()); err == nil {
		t.Error("getrandbitsMethod(int) accepted")
	}
	if err := randomInit(pytypes.Int(1), nil, pytypes.NewStringDict()); err == nil {
		t.Error("randomInit(int) accepted")
	}
	if err := seedWith(nil, pytypes.Int(1)); err == nil {
		t.Error("seedWith(nil) accepted")
	}
	// initMethod handles the unbound ObjectInit convention (nil *Module self).
	fresh := &mtState{}
	_ = fresh
	inst := &Random{}
	obj, err := initMethod((*pytypes.Module)(nil), pytypes.Tuple{inst, pytypes.Int(42)}, pytypes.NewStringDict())
	if err != nil || obj != pytypes.Object(pytypes.None) || inst.st.index != mtN {
		t.Errorf("initMethod inherited = %v, %v", obj, err)
	}
}

// member returns a bound attribute of obj.
func member(t *testing.T, obj pytypes.Object, name string) pytypes.Object {
	t.Helper()
	attr, err := pytypes.GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("get %s: %v", name, err)
	}
	return attr
}
