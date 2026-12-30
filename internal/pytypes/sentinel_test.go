// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 35 sentinel runtime type (PEP 661): type metadata,
// construction, repr/str, identity/equality/hash and the measured CPython
// 3.15.2 and 3.15.3 error texts.

package pytypes

import "testing"

// sentinelTestWantError fails unless err is the expected Python exception
// type with the exact first message argument.
func sentinelTestWantError(t *testing.T, err error, wantName, wantText string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s: %q, got nil", wantName, wantText)
	}
	exc, ok := err.(*Exception)
	if !ok {
		t.Fatalf("error is %T, want *Exception: %v", err, err)
	}
	text := ""
	if args, ok := exc.Args.(Tuple); ok && len(args) > 0 {
		if s, ok := args[0].(String); ok {
			text = string(s)
		}
	}
	if exc.Base.Name != wantName || text != wantText {
		t.Errorf("error = %s: %q, want %s: %q", exc.Base.Name, text, wantName, wantText)
	}
}

// sentinelTestNew calls sentinel() through the Python call path.
func sentinelTestNew(t *testing.T, args Tuple, kwargs StringDict) *Sentinel {
	t.Helper()
	obj, err := Call(SentinelType, args, kwargs)
	if err != nil {
		t.Fatalf("sentinel call failed: %v", err)
	}
	s, ok := obj.(*Sentinel)
	if !ok {
		t.Fatalf("sentinel() returned %T, want *Sentinel", obj)
	}
	return s
}

// sentinelTestCall invokes a named attribute of obj.
func sentinelTestCall(t *testing.T, obj Object, name string, args Tuple, kwargs StringDict) (Object, error) {
	t.Helper()
	fn, err := GetAttrString(obj, name)
	if err != nil {
		return nil, err
	}
	return Call(fn, args, kwargs)
}

// TestSentinelTypeMetadata checks the sentinel type object's measured
// metadata and that it is an immutable builtin type without BASETYPE.
func TestSentinelTypeMetadata(t *testing.T) {
	if SentinelType.Name != "sentinel" {
		t.Errorf("SentinelType.Name = %q, want sentinel", SentinelType.Name)
	}
	if SentinelType.Doc != sentinelDoc {
		t.Errorf("SentinelType.Doc = %q, want measured doc", SentinelType.Doc)
	}
	if SentinelType.Type() != TypeType {
		t.Errorf("SentinelType.Type() = %v, want type", SentinelType.Type())
	}
	if SentinelType.Flags&TPFLAGS_BASETYPE != 0 {
		t.Error("SentinelType has TPFLAGS_BASETYPE, want unset")
	}
	if len(SentinelType.Mro) != 2 || SentinelType.Mro[0] != SentinelType || SentinelType.Mro[1] != ObjectType {
		t.Errorf("SentinelType.Mro = %v, want [sentinel object]", SentinelType.Mro)
	}
	if SentinelType.New == nil {
		t.Fatal("SentinelType.New is nil")
	}
	for attr, want := range map[string]string{
		"__name__":     "sentinel",
		"__qualname__": "sentinel",
		"__module__":   "builtins",
		"__doc__":      sentinelDoc,
	} {
		got, err := GetAttrString(SentinelType, attr)
		if err != nil {
			t.Fatalf("sentinel.%s failed: %v", attr, err)
		}
		if got != Object(String(want)) {
			t.Errorf("sentinel.%s = %v, want %q", attr, got, want)
		}
	}
	// Subclassing a sentinel type is refused with CPython 3.15's text.
	_, err := Call(TypeType, Tuple{String("Sub"), Tuple{SentinelType}, NewStringDict()}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "type 'sentinel' is not an acceptable base type")
}

// TestSentinelConstruction covers the constructor forms and every measured
// argument error, including the keyword-only repr argument.
func TestSentinelConstruction(t *testing.T) {
	s := sentinelTestNew(t, Tuple{String("MISSING")}, NewStringDict())
	if s.Type() != SentinelType {
		t.Errorf("sentinel().Type() = %v, want sentinel", s.Type())
	}
	custom := sentinelTestNew(t, Tuple{String("WITH_REPR")}, NewStringDictFromItems(DictItem{"repr", String("custom")}))
	if got, _ := ReprAsString(custom); got != "custom" {
		t.Errorf("custom repr = %q", got)
	}
	if got, _ := StrAsString(custom); got != "custom" {
		t.Errorf("custom str = %q", got)
	}
	if name, _ := GetAttrString(custom, "__name__"); name != String("WITH_REPR") {
		t.Errorf("custom __name__ = %v, want WITH_REPR", name)
	}
	noneRepr := sentinelTestNew(t, Tuple{String("NO_REPR")}, NewStringDictFromItems(DictItem{"repr", None}))
	if got, _ := ReprAsString(noneRepr); got != "NO_REPR" {
		t.Errorf("repr=None repr = %q, want NO_REPR", got)
	}

	for _, tc := range []struct {
		name     string
		args     Tuple
		kwargs   StringDict
		wantName string
		wantText string
	}{
		{"noargs", Tuple{}, NewStringDict(), "TypeError", "sentinel() takes exactly 1 positional argument (0 given)"},
		{"name-kw", Tuple{}, NewStringDictFromItems(DictItem{"name", String("x")}), "TypeError", "sentinel() takes exactly 1 positional argument (0 given)"},
		{"repr-only", Tuple{}, NewStringDictFromItems(DictItem{"repr", String("X")}), "TypeError", "sentinel() takes exactly 1 positional argument (0 given)"},
		{"two-positional", Tuple{String("a"), String("b")}, NewStringDict(), "TypeError", "sentinel() takes exactly 1 positional argument (2 given)"},
		{"three-positional", Tuple{String("a"), String("b"), String("c")}, NewStringDict(), "TypeError", "sentinel() takes at most 2 arguments (3 given)"},
		{"two-kwargs", Tuple{String("a")}, NewStringDictFromItems(DictItem{"repr", String("b")}, DictItem{"foo", Int(1)}), "TypeError", "sentinel() takes at most 2 arguments (3 given)"},
		{"unknown-kw", Tuple{String("a")}, NewStringDictFromItems(DictItem{"foo", Int(1)}), "TypeError", "sentinel() got an unexpected keyword argument 'foo'"},
		{"int-name", Tuple{Int(1)}, NewStringDict(), "TypeError", "sentinel() argument 1 must be str, not int"},
		{"none-name", Tuple{None}, NewStringDict(), "TypeError", "sentinel() argument 1 must be str, not None"},
		{"bytes-name", Tuple{Bytes("x")}, NewStringDict(), "TypeError", "sentinel() argument 1 must be str, not bytes"},
		{"int-repr", Tuple{String("a")}, NewStringDictFromItems(DictItem{"repr", Int(1)}), "TypeError", "sentinel() argument 'repr' must be str or None, not int"},
		{"bool-repr", Tuple{String("a")}, NewStringDictFromItems(DictItem{"repr", True}), "TypeError", "sentinel() argument 'repr' must be str or None, not bool"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Call(SentinelType, tc.args, tc.kwargs)
			sentinelTestWantError(t, err, tc.wantName, tc.wantText)
		})
	}

	// A non-sentinel metatype is refused like CPython's sentinel.__new__.
	_, err := SentinelNew(IntType, Tuple{String("a")}, NewStringDict())
	sentinelTestWantError(t, err, "TypeError", "sentinel.__new__(int): int is not a subtype of sentinel")
}

// TestSentinelModuleCapture checks CallWithGlobals records the caller's
// __name__ (any object value, or None when absent) and falls through for a
// non-sentinel callable.
func TestSentinelModuleCapture(t *testing.T) {
	globals := NewStringDictFromItems(DictItem{"__name__", String("mymod")})
	obj, err := CallWithGlobals(SentinelType, Tuple{String("a")}, NewStringDict(), globals)
	if err != nil {
		t.Fatalf("CallWithGlobals failed: %v", err)
	}
	if got, _ := GetAttrString(obj, "__module__"); got != String("mymod") {
		t.Errorf("__module__ = %v, want mymod", got)
	}
	// A non-string __name__ is preserved as-is.
	nonString := NewStringDictFromItems(DictItem{"__name__", Int(42)})
	obj, err = CallWithGlobals(SentinelType, Tuple{String("b")}, NewStringDict(), nonString)
	if err != nil {
		t.Fatalf("CallWithGlobals non-string __name__ failed: %v", err)
	}
	if got, _ := GetAttrString(obj, "__module__"); got != Int(42) {
		t.Errorf("__module__ = %v, want 42", got)
	}
	// Missing __name__ and the frame-less form both report None.
	noName := NewStringDictFromItems(DictItem{"x", Int(1)})
	obj, err = CallWithGlobals(SentinelType, Tuple{String("c")}, NewStringDict(), noName)
	if err != nil {
		t.Fatalf("CallWithGlobals without __name__ failed: %v", err)
	}
	if got, _ := GetAttrString(obj, "__module__"); got != None {
		t.Errorf("__module__ without __name__ = %v, want None", got)
	}
	direct := sentinelTestNew(t, Tuple{String("d")}, NewStringDict())
	if got, _ := GetAttrString(direct, "__module__"); got != None {
		t.Errorf("frame-less __module__ = %v, want None", got)
	}
	// A non-sentinel callable takes the ordinary Call path.
	got, err := CallWithGlobals(IntType, Tuple{String("7")}, NewStringDict(), globals)
	if err != nil || got != Int(7) {
		t.Errorf("CallWithGlobals(int) = %v, %v, want 7", got, err)
	}
}

// TestSentinelReprStrBool checks repr, str, custom and empty repr and
// truthiness through the Python-level conditional.
func TestSentinelReprStrBool(t *testing.T) {
	s := sentinelTestNew(t, Tuple{String("MISSING")}, NewStringDict())
	if got, _ := ReprAsString(s); got != "MISSING" {
		t.Errorf("repr = %q, want MISSING", got)
	}
	if got, _ := StrAsString(s); got != "MISSING" {
		t.Errorf("str = %q, want MISSING", got)
	}
	empty := sentinelTestNew(t, Tuple{String("E")}, NewStringDictFromItems(DictItem{"repr", String("")}))
	if got, _ := ReprAsString(empty); got != "" {
		t.Errorf("empty repr = %q, want empty", got)
	}
	if truth, err := ObjectIsTrue(s); err != nil || !truth {
		t.Errorf("truth(s) = %v, %v, want true", truth, err)
	}
}

// TestSentinelIdentityEqualityHash checks that two same-name sentinels are
// distinct, equality and inequality use identity, and hashes differ.
func TestSentinelIdentityEqualityHash(t *testing.T) {
	a := sentinelTestNew(t, Tuple{String("x")}, NewStringDict())
	b := sentinelTestNew(t, Tuple{String("x")}, NewStringDict())
	if a == b {
		t.Fatal("two sentinel() calls returned the same object")
	}
	if eq, err := Eq(a, a); err != nil || eq != True {
		t.Errorf("a == a = %v, %v, want True", eq, err)
	}
	if eq, err := Eq(a, b); err != nil || eq != False {
		t.Errorf("a == b = %v, %v, want False", eq, err)
	}
	if ne, err := Ne(a, a); err != nil || ne != False {
		t.Errorf("a != a = %v, %v, want False", ne, err)
	}
	if ne, err := Ne(a, b); err != nil || ne != True {
		t.Errorf("a != b = %v, %v, want True", ne, err)
	}
	if eq, err := Eq(a, Int(1)); err != nil || eq != False {
		t.Errorf("a == 1 = %v, %v, want False", eq, err)
	}
	if ne, err := Ne(a, Int(1)); err != nil || ne != True {
		t.Errorf("a != 1 = %v, %v, want True", ne, err)
	}
	if got, _ := a.M__eq__(b); got != Object(NotImplemented) {
		t.Errorf("a.__eq__(b) = %v, want NotImplemented", got)
	}
	if got, _ := a.M__eq__(a); got != True {
		t.Errorf("a.__eq__(a) = %v, want True", got)
	}
	if got, _ := a.M__ne__(b); got != Object(NotImplemented) {
		t.Errorf("a.__ne__(b) = %v, want NotImplemented", got)
	}
	if got, _ := a.M__ne__(a); got != False {
		t.Errorf("a.__ne__(a) = %v, want False", got)
	}
	ha, err := Hash(a)
	if err != nil {
		t.Fatalf("hash(a) failed: %v", err)
	}
	hb, err := Hash(b)
	if err != nil {
		t.Fatalf("hash(b) failed: %v", err)
	}
	if ha == hb {
		t.Errorf("hash(a) == hash(b) == %v, want distinct", ha)
	}
	if mh, _ := a.M__hash__(); mh != ha {
		t.Errorf("a.__hash__() = %v, want %v", mh, ha)
	}
}
