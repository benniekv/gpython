// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the _sre module surface, the Pattern/Match/Scanner/Template
// Go entry points, validation and the Unicode character helpers.

package sre

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// mustCompile calls _sre.compile directly with the given values.
func mustCompile(t *testing.T, pattern pytypes.Object, flags int, code []uint32, groups int,
	gi pytypes.StringDict, ig pytypes.Tuple) *Pattern {
	t.Helper()
	list := &pytypes.List{}
	for _, v := range code {
		list.Items = append(list.Items, pytypes.Int(v))
	}
	args := pytypes.Tuple{pattern, pytypes.Int(flags), list, pytypes.Int(groups), gi, ig}
	obj, err := sreCompileMethod(nil, args, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("compile(%v) failed: %v", code, err)
	}
	return obj.(*Pattern)
}

// TestModuleSurface checks the registered _sre module constants and methods.
func TestModuleSurface(t *testing.T) {
	if pytypes.GetModuleImpl("_sre") != sreModule {
		t.Fatal("_sre is not registered with pytypes.RegisterModule")
	}
	impl := pytypes.GetModuleImpl("_sre")
	if impl.Info.Name != "_sre" {
		t.Errorf("module name = %q, want _sre", impl.Info.Name)
	}
	globals := []struct {
		name string
		want pytypes.Object
	}{
		{"MAGIC", pytypes.Int(SREMagic)},
		{"CODESIZE", pytypes.Int(4)},
		{"MAXREPEAT", pytypes.Int(maxRepeat)},
		{"MAXGROUPS", pytypes.Int(maxGroups)},
		{"copyright", pytypes.String(copyrightText)},
	}
	for _, g := range globals {
		got, ok := impl.Globals.Get(g.name)
		if !ok {
			t.Errorf("_sre has no %s global", g.name)
			continue
		}
		if got != g.want {
			t.Errorf("_sre.%s = %v, want %v", g.name, got, g.want)
		}
	}
	if SREMagic != 20230612 {
		t.Errorf("SREMagic = %d, want 20230612", SREMagic)
	}
	methods := map[string]bool{}
	for _, m := range impl.Methods {
		methods[m.Name] = true
	}
	for _, name := range []string{"compile", "template", "getcodesize",
		"ascii_iscased", "unicode_iscased", "ascii_tolower", "unicode_tolower"} {
		if !methods[name] {
			t.Errorf("_sre has no %s method", name)
		}
	}
	// The exported Go types exist and cannot be instantiated from Python.
	for _, tc := range []struct {
		typ  *pytypes.Type
		name string
	}{
		{patternType, "Pattern"},
		{matchType, "Match"},
		{scannerType, "SRE_Scanner"},
		{templateType, "SRE_Template"},
	} {
		if tc.typ.Name != tc.name {
			t.Errorf("type Name = %q, want %q", tc.typ.Name, tc.name)
		}
		if _, err := pytypes.Call(tc.typ, pytypes.Tuple{}, pytypes.NewStringDict()); err == nil {
			t.Errorf("calling %s() directly succeeded, want TypeError", tc.name)
		}
	}
}

// TestModuleHelpers exercises getcodesize and the four case helpers,
// including their CPython argument errors.
func TestModuleHelpers(t *testing.T) {
	call := func(fn func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error), args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return fn(nil, args, kwargs)
	}
	obj, err := call(sreGetCodeSizeMethod, pytypes.Tuple{}, pytypes.NewStringDict())
	if err != nil || obj != pytypes.Int(4) {
		t.Fatalf("getcodesize = %v, %v; want 4", obj, err)
	}
	if _, err := call(sreGetCodeSizeMethod, pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(err.Error(), "takes no arguments") {
		t.Errorf("getcodesize(1) error = %v", err)
	}
	if _, err := call(sreGetCodeSizeMethod, pytypes.Tuple{}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("getcodesize(x=1) succeeded")
	}

	if v, err := call(sreAsciiIsCasedMethod, pytypes.Tuple{pytypes.Int('A')}, pytypes.NewStringDict()); err != nil || v != pytypes.True {
		t.Errorf("ascii_iscased('A') = %v, %v", v, err)
	}
	if v, err := call(sreAsciiIsCasedMethod, pytypes.Tuple{pytypes.Int('0')}, pytypes.NewStringDict()); err != nil || v != pytypes.False {
		t.Errorf("ascii_iscased('0') = %v, %v", v, err)
	}
	if v, err := call(sreUnicodeIsCasedMethod, pytypes.Tuple{pytypes.Int(0xdf)}, pytypes.NewStringDict()); err != nil || v != pytypes.True {
		t.Errorf("unicode_iscased(0xdf) = %v, %v", v, err)
	}
	if v, err := call(sreUnicodeIsCasedMethod, pytypes.Tuple{pytypes.Int(0x110000)}, pytypes.NewStringDict()); err != nil || v != pytypes.False {
		t.Errorf("unicode_iscased(0x110000) = %v, %v", v, err)
	}
	if v, err := call(sreAsciiToLowerMethod, pytypes.Tuple{pytypes.Int('Q')}, pytypes.NewStringDict()); err != nil || v != pytypes.Int('q') {
		t.Errorf("ascii_tolower('Q') = %v, %v", v, err)
	}
	if v, err := call(sreAsciiToLowerMethod, pytypes.Tuple{pytypes.Int(-1)}, pytypes.NewStringDict()); err != nil || v != pytypes.Int(-1) {
		t.Errorf("ascii_tolower(-1) = %v, %v", v, err)
	}
	if v, err := call(sreUnicodeToLowerMethod, pytypes.Tuple{pytypes.Int(0x130)}, pytypes.NewStringDict()); err != nil || v != pytypes.Int('i') {
		t.Errorf("unicode_tolower(0x130) = %v, %v", v, err)
	}
	if v, err := call(sreUnicodeToLowerMethod, pytypes.Tuple{pytypes.Int(-1)}, pytypes.NewStringDict()); err != nil || v != pytypes.Int(-1) {
		t.Errorf("unicode_tolower(-1) = %v, %v", v, err)
	}
	for _, tc := range []struct {
		name string
		fn   func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error)
	}{
		{"ascii_iscased", sreAsciiIsCasedMethod},
		{"unicode_iscased", sreUnicodeIsCasedMethod},
		{"ascii_tolower", sreAsciiToLowerMethod},
		{"unicode_tolower", sreUnicodeToLowerMethod},
	} {
		if _, err := call(tc.fn, pytypes.Tuple{}, pytypes.NewStringDict()); err == nil || !strings.Contains(err.Error(), "takes exactly one argument") {
			t.Errorf("%s() no args error = %v", tc.name, err)
		}
		if _, err := call(tc.fn, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.NewStringDict()); err == nil {
			t.Errorf("%s(1, 2) succeeded", tc.name)
		}
		if _, err := call(tc.fn, pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "character", Value: pytypes.Int(1)})); err == nil ||
			!strings.Contains(err.Error(), "takes no keyword arguments") {
			t.Errorf("%s(character=1) error = %v", tc.name, err)
		}
		if _, err := call(tc.fn, pytypes.Tuple{pytypes.String("a")}, pytypes.NewStringDict()); err == nil ||
			!strings.Contains(err.Error(), "cannot be interpreted as an integer") {
			t.Errorf("%s('a') error = %v", tc.name, err)
		}
	}
}

// TestCompileMethod validates _sre.compile's argument handling and outcome.
func TestCompileMethod(t *testing.T) {
	valid := &pytypes.List{Items: []pytypes.Object{pytypes.Int(SREOpSuccess)}}
	mk := func(pattern, flags, code, groups, gi, ig pytypes.Object) pytypes.Tuple {
		return pytypes.Tuple{pattern, flags, code, groups, gi, ig}
	}
	p, err := sreCompileMethod(nil, mk(pytypes.String("a"), pytypes.Int(0), valid, pytypes.Int(0),
		pytypes.NewStringDict(), pytypes.Tuple{}), pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("valid compile failed: %v", err)
	}
	pat := p.(*Pattern)
	if pat.pattern != pytypes.String("a") || pat.isBytes != 0 || pat.groups != 0 || len(pat.code) != 1 {
		t.Errorf("compiled pattern fields = %+v", pat)
	}
	// Keyword arguments work like the clinic signature.
	p2, err := sreCompileMethod(nil, pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "pattern", Value: pytypes.Bytes("x")},
		pytypes.DictItem{Key: "flags", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "code", Value: valid},
		pytypes.DictItem{Key: "groups", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "groupindex", Value: pytypes.NewStringDict()},
		pytypes.DictItem{Key: "indexgroup", Value: pytypes.Tuple{}},
	))
	if err != nil || p2.(*Pattern).isBytes != 1 {
		t.Errorf("keyword compile = %v, %v", p2, err)
	}
	// A bytearray pattern is accepted through SreBuffer and marked bytes.
	ba := &pytypes.ByteArray{}
	baObj, err := pytypes.Call(pytypes.ByteArrayType, pytypes.Tuple{pytypes.Bytes("ab")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("bytearray() failed: %v", err)
	}
	_ = ba
	p3, err := sreCompileMethod(nil, mk(baObj, pytypes.Int(0), valid, pytypes.Int(0),
		pytypes.NewStringDict(), pytypes.Tuple{}), pytypes.NewStringDict())
	if err != nil || p3.(*Pattern).isBytes != 1 {
		t.Errorf("bytearray pattern = %v, %v", p3, err)
	}
	// pattern None is the internal isbytes -1 form.
	p4, err := sreCompileMethod(nil, mk(pytypes.None, pytypes.Int(0), valid, pytypes.Int(0),
		pytypes.NewStringDict(), pytypes.Tuple{}), pytypes.NewStringDict())
	if err != nil || p4.(*Pattern).isBytes != -1 {
		t.Errorf("None pattern = %v, %v", p4, err)
	}

	errCases := []struct {
		name string
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{"missing", pytypes.Tuple{pytypes.String("a"), pytypes.Int(0)}, pytypes.NewStringDict(), "missing required argument 'code' (pos 3)"},
		{"extra", pytypes.Tuple{pytypes.String("a"), pytypes.Int(0), valid, pytypes.Int(0), pytypes.NewStringDict(), pytypes.Tuple{}, pytypes.Int(1)}, pytypes.NewStringDict(), "takes at most 6 arguments (7 given)"},
		{"badkw", pytypes.Tuple{}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "nope", Value: pytypes.Int(1)}), "unexpected keyword argument 'nope'"},
		{"flags type", mk(pytypes.String("a"), pytypes.String("x"), valid, pytypes.Int(0), pytypes.NewStringDict(), pytypes.Tuple{}), pytypes.NewStringDict(), "cannot be interpreted as an integer"},
		{"code type", mk(pytypes.String("a"), pytypes.Int(0), pytypes.String("x"), pytypes.Int(0), pytypes.NewStringDict(), pytypes.Tuple{}), pytypes.NewStringDict(), "argument 'code' must be list"},
		{"groups type", mk(pytypes.String("a"), pytypes.Int(0), valid, pytypes.String("x"), pytypes.NewStringDict(), pytypes.Tuple{}), pytypes.NewStringDict(), "cannot be interpreted as an integer"},
		{"groupindex type", mk(pytypes.String("a"), pytypes.Int(0), valid, pytypes.Int(0), pytypes.Tuple{}, pytypes.Tuple{}), pytypes.NewStringDict(), "argument 'groupindex' must be dict"},
		{"indexgroup type", mk(pytypes.String("a"), pytypes.Int(0), valid, pytypes.Int(0), pytypes.NewStringDict(), pytypes.NewStringDict()), pytypes.NewStringDict(), "argument 'indexgroup' must be tuple"},
		{"pattern type", mk(pytypes.Int(1), pytypes.Int(0), valid, pytypes.Int(0), pytypes.NewStringDict(), pytypes.Tuple{}), pytypes.NewStringDict(), "expected string or bytes-like object"},
		{"negative code", mk(pytypes.String("a"), pytypes.Int(0), &pytypes.List{Items: []pytypes.Object{pytypes.Int(-1)}}, pytypes.Int(0), pytypes.NewStringDict(), pytypes.Tuple{}), pytypes.NewStringDict(), "negative value"},
		{"code overflow", mk(pytypes.String("a"), pytypes.Int(0), &pytypes.List{Items: []pytypes.Object{pytypes.Int(0x100000000)}}, pytypes.Int(0), pytypes.NewStringDict(), pytypes.Tuple{}), pytypes.NewStringDict(), "code size limit exceeded"},
		{"invalid code", mk(pytypes.String("a"), pytypes.Int(0), &pytypes.List{}, pytypes.Int(0), pytypes.NewStringDict(), pytypes.Tuple{}), pytypes.NewStringDict(), "invalid SRE code"},
		{"negative groups", mk(pytypes.String("a"), pytypes.Int(0), valid, pytypes.Int(-1), pytypes.NewStringDict(), pytypes.Tuple{}), pytypes.NewStringDict(), "invalid SRE code"},
	}
	for _, tc := range errCases {
		_, err := sreCompileMethod(nil, tc.args, tc.kw)
		if err == nil {
			t.Errorf("%s: compile succeeded, want error %q", tc.name, tc.want)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %q, want substring %q", tc.name, err.Error(), tc.want)
		}
	}
}

// TestCompileMethodBooleanCode covers bool elements of the code list and a
// module self with a context.
func TestCompileMethodBooleanCode(t *testing.T) {
	list := &pytypes.List{Items: []pytypes.Object{pytypes.True}}
	mod := &pytypes.Module{}
	pObj, err := sreCompileMethod(mod, pytypes.Tuple{pytypes.String("a"), pytypes.Int(1), list,
		pytypes.Int(0), pytypes.NewStringDict(), pytypes.Tuple{}}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("compile with True code failed: %v", err)
	}
	if got := pObj.(*Pattern).code; len(got) != 1 || got[0] != SREOpSuccess {
		t.Errorf("compiled code = %v, want [SUCCESS]", got)
	}
	if pObj.(*Pattern).ctx != nil {
		t.Error("module with nil Context yielded non-nil Pattern ctx")
	}
}
