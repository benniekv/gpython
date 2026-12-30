// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for _sre.template expansion and the Pattern, Match and Scanner
// Go types.

package sre

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestTemplateSurface exercises _sre.template construction and errors.
func TestTemplateSurface(t *testing.T) {
	call := func(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return sreTemplateMethod(nil, args, kwargs)
	}
	list := pytypes.NewListFromItems([]pytypes.Object{
		pytypes.String("a"), pytypes.Int(1), pytypes.String(""),
		pytypes.Int(2), pytypes.Bytes("b"),
	})
	obj, err := call(pytypes.Tuple{pytypes.String("(a)(b)"), list}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("template failed: %v", err)
	}
	tmpl := obj.(*Template)
	if tmpl.literal != pytypes.String("a") || len(tmpl.items) != 2 || tmpl.chunks != 4 {
		t.Errorf("template = %+v", tmpl)
	}
	if tmpl.items[0].index != 1 || tmpl.items[0].literal != nil {
		t.Errorf("item0 = %+v, want index 1 with skipped empty literal", tmpl.items[0])
	}
	if tmpl.items[1].index != 2 || string(tmpl.items[1].literal.(pytypes.Bytes)) != "b" {
		t.Errorf("item1 = %+v", tmpl.items[1])
	}
	for _, tc := range []struct {
		name string
		args pytypes.Tuple
		kw   pytypes.StringDict
		want string
	}{
		{"short", pytypes.Tuple{pytypes.String("p")}, pytypes.NewStringDict(), "template expected 2 arguments, got 1"},
		{"long", pytypes.Tuple{pytypes.String("p"), list, pytypes.Int(1)}, pytypes.NewStringDict(), "template expected 2 arguments, got 3"},
		{"kw", pytypes.Tuple{}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "pattern", Value: pytypes.String("p")}, pytypes.DictItem{Key: "template", Value: list}), "takes no keyword arguments"},
		{"notlist", pytypes.Tuple{pytypes.String("p"), pytypes.Tuple{pytypes.String("a")}}, pytypes.NewStringDict(), "argument 2 must be list"},
		{"even", pytypes.Tuple{pytypes.String("p"), pytypes.NewListFromItems([]pytypes.Object{pytypes.String("a"), pytypes.String("b")})}, pytypes.NewStringDict(), "invalid template"},
		{"empty", pytypes.Tuple{pytypes.String("p"), pytypes.NewList()}, pytypes.NewStringDict(), "invalid template"},
		{"negative", pytypes.Tuple{pytypes.String("p"), pytypes.NewListFromItems([]pytypes.Object{pytypes.String("a"), pytypes.Int(-1), pytypes.String("b")})}, pytypes.NewStringDict(), "invalid template"},
		{"index type", pytypes.Tuple{pytypes.String("p"), pytypes.NewListFromItems([]pytypes.Object{pytypes.String("a"), pytypes.String("x"), pytypes.String("b")})}, pytypes.NewStringDict(), "an integer is required"},
		{"bool index", pytypes.Tuple{pytypes.String("p"), pytypes.NewListFromItems([]pytypes.Object{pytypes.String("a"), pytypes.True, pytypes.String("b")})}, pytypes.NewStringDict(), ""},
	} {
		_, err := call(tc.args, tc.kw)
		if tc.want == "" {
			if err != nil {
				t.Errorf("%s: unexpected error %v", tc.name, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("%s: succeeded, want error %q", tc.name, tc.want)
			continue
		}
		if !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s: error = %q, want substring %q", tc.name, err.Error(), tc.want)
		}
	}
}

// TestExpandTemplateDirect exercises expandTemplate on str and bytes matches.
func TestExpandTemplateDirect(t *testing.T) {
	code := []uint32{
		SREOpMark, 0, SREOpLiteral, 'a', SREOpMark, 1,
		SREOpRepeat, 9, 0, 1, SREOpMark, 2, SREOpLiteral, 'b',
		SREOpMark, 3, SREOpMaxUntil, SREOpSuccess,
	}
	p := mustCompile(t, pytypes.String("ab"), 0, code, 2,
		pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "b", Value: pytypes.Int(2)}),
		pytypes.Tuple{pytypes.None, pytypes.String("b")})
	mObj, err := patternPrefixmatch(p, pytypes.Tuple{pytypes.String("a")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("match failed: %v", err)
	}
	m := mObj.(*Match)
	tmpl := &Template{chunks: 3, literal: pytypes.String("<")}
	tmpl.items = []templateItem{{index: 0}, {index: 2, literal: pytypes.String(">")}}
	got, err := expandTemplate(tmpl, m)
	if err != nil || got != pytypes.String("<a>") {
		t.Errorf("expand = %v, %v; want '<a>'", got, err)
	}
	// Empty template returns the literal.
	empty := &Template{chunks: 1, literal: pytypes.String("only")}
	got, err = expandTemplate(empty, m)
	if err != nil || got != pytypes.String("only") {
		t.Errorf("empty expand = %v, %v", got, err)
	}
	// Out-of-range group index raises IndexError.
	bad := &Template{chunks: 1, literal: pytypes.String("")}
	bad.items = []templateItem{{index: 9}}
	if _, err := expandTemplate(bad, m); err == nil || !strings.Contains(err.Error(), "no such group") {
		t.Errorf("bad index error = %v", err)
	}
	// Type mismatch on join raises TypeError.
	bytesTmpl := &Template{chunks: 2, literal: pytypes.Bytes("x")}
	bytesTmpl.items = []templateItem{{index: 0, literal: pytypes.String("bad")}}
	if _, err := expandTemplate(bytesTmpl, m); err == nil || !strings.Contains(err.Error(), "expected bytes-like object") {
		t.Errorf("bytes mismatch error = %v", err)
	}
	// Bytes template with an int-like literal error path.
	badBytes := &Template{chunks: 2, literal: pytypes.Bytes("x")}
	badBytes.items = []templateItem{{index: 0, literal: pytypes.Int(1)}}
	if _, err := expandTemplate(badBytes, m); err == nil {
		t.Error("bytes template with int literal succeeded")
	}
	// String template with a non-str chunk (bytes group from a bytes match is
	// impossible, so use a bytes literal from a bytes template against a
	// string match through the matching branch).
	strTmpl := &Template{chunks: 2, literal: pytypes.String("x")}
	strTmpl.items = []templateItem{{index: 0, literal: pytypes.Bytes("bad")}}
	if _, err := expandTemplate(strTmpl, m); err == nil {
		t.Error("str template with bytes literal succeeded")
	}
}

// TestCompileTemplateNoContext checks compileTemplate when the Pattern has no
// interpreter context.
func TestCompileTemplateNoContext(t *testing.T) {
	p := mustCompile(t, pytypes.String("a"), 0, []uint32{SREOpLiteral, 'a', SREOpSuccess}, 0, pytypes.StringDict{}, pytypes.Tuple{})
	if _, err := compileTemplate(p, pytypes.String("x")); err == nil ||
		!strings.Contains(err.Error(), "no context") {
		t.Errorf("compileTemplate without context error = %v", err)
	}
}

// TestPatternEqualityHashAndRepr checks Pattern comparisons, hashes and reprs.
func TestPatternEqualityHashAndRepr(t *testing.T) {
	code := []uint32{SREOpLiteral, 'a', SREOpSuccess}
	p := mustCompile(t, pytypes.String("a"), SreFlagIgnorecase, code, 0, pytypes.StringDict{}, pytypes.Tuple{})
	q := mustCompile(t, pytypes.String("a"), SreFlagIgnorecase, code, 0, pytypes.StringDict{}, pytypes.Tuple{})
	r := mustCompile(t, pytypes.String("b"), SreFlagIgnorecase, code, 0, pytypes.StringDict{}, pytypes.Tuple{})
	diffFlags := mustCompile(t, pytypes.String("a"), 0, code, 0, pytypes.StringDict{}, pytypes.Tuple{})
	diffCode := mustCompile(t, pytypes.String("a"), SreFlagIgnorecase,
		[]uint32{SREOpLiteral, 'b', SREOpSuccess}, 0, pytypes.StringDict{}, pytypes.Tuple{})
	eq, err := p.M__eq__(q)
	if err != nil || eq != pytypes.True {
		t.Errorf("p == q = %v, %v; want True", eq, err)
	}
	for _, other := range []pytypes.Object{r, diffFlags, diffCode, pytypes.String("a")} {
		eq, err := p.M__eq__(other)
		if err != nil {
			t.Errorf("p == %v error: %v", other, err)
		}
		if eq != pytypes.NotImplemented && eq != pytypes.False {
			t.Errorf("p == %v = %v, want False/NotImplemented", other, eq)
		}
		ne, err := p.M__ne__(other)
		if err != nil {
			t.Errorf("p != %v error: %v", other, err)
		}
		if ne != pytypes.NotImplemented && ne != pytypes.True {
			t.Errorf("p != %v = %v, want True/NotImplemented", other, ne)
		}
	}
	if got, err := p.M__eq__(p); err != nil || got != pytypes.True {
		t.Errorf("pattern is not equal to itself: %v, %v", got, err)
	}
	hp, err := p.M__hash__()
	if err != nil {
		t.Fatalf("p hash: %v", err)
	}
	hq, _ := q.M__hash__()
	if hp != hq {
		t.Errorf("equal patterns hash %v and %v", hp, hq)
	}
	hBytes, err := mustCompile(t, pytypes.Bytes("a"), 0, code, 0, pytypes.StringDict{}, pytypes.Tuple{}).M__hash__()
	if err != nil || hBytes == nil {
		t.Errorf("bytes pattern hash = %v, %v", hBytes, err)
	}
	// Repr flags: str patterns omit UNICODE when alone, unknown flags print hex.
	cases := []struct {
		p    *Pattern
		want string
	}{
		{mustCompile(t, pytypes.String("a"), SreFlagUnicode, code, 0, pytypes.StringDict{}, pytypes.Tuple{}), "re.compile('a')"},
		{mustCompile(t, pytypes.String("a"), SreFlagUnicode|SreFlagIgnorecase|SreFlagMultiline, code, 0, pytypes.StringDict{}, pytypes.Tuple{}), "re.compile('a', re.IGNORECASE|re.MULTILINE)"},
		{mustCompile(t, pytypes.String("a"), 1<<10, code, 0, pytypes.StringDict{}, pytypes.Tuple{}), "re.compile('a', 0x400)"},
		{mustCompile(t, pytypes.Bytes("a"), SreFlagLocale, code, 0, pytypes.StringDict{}, pytypes.Tuple{}), "re.compile(b'a', re.LOCALE)"},
	}
	for i, tc := range cases {
		got, err := tc.p.M__repr__()
		if err != nil || got != pytypes.String(tc.want) {
			t.Errorf("repr case %d = %v, %v; want %q", i, got, err, tc.want)
		}
	}
}

// TestScannerReentrantAndExhausted checks scanner state errors.
func TestScannerReentrantAndExhausted(t *testing.T) {
	p := mustCompile(t, pytypes.String("a"), 0, []uint32{SREOpLiteral, 'a', SREOpSuccess}, 0, pytypes.StringDict{}, pytypes.Tuple{})
	sc, err := newScanner(p, pytypes.String("aa"), 0, maxSsize)
	if err != nil {
		t.Fatalf("newScanner: %v", err)
	}
	sc.executing = true
	if _, err := scannerSearch(sc, nil, pytypes.NewStringDict()); err == nil ||
		!strings.Contains(err.Error(), "already executing") {
		t.Errorf("reentrant search error = %v", err)
	}
	sc.executing = false
	if _, err := scannerSearch(sc, nil, pytypes.NewStringDict()); err != nil {
		t.Errorf("search: %v", err)
	}
	if _, err := scannerSearch(sc, nil, pytypes.NewStringDict()); err != nil {
		t.Errorf("search 2: %v", err)
	}
	if obj, err := scannerSearch(sc, nil, pytypes.NewStringDict()); err != nil || obj != pytypes.None {
		t.Errorf("exhausted search = %v, %v; want None", obj, err)
	}
	if obj, err := scannerPrefixmatch(sc, nil, pytypes.NewStringDict()); err != nil || obj != pytypes.None {
		t.Errorf("exhausted match = %v, %v; want None", obj, err)
	}
	if _, err := scannerSearch(sc, pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDict()); err != nil {
		// UnpackTuple accepts a 1-element tuple only through the generic
		// argument path, so this call returns an error; just ensure no panic.
	}
	if _, err := newScanner(p, pytypes.Int(1), 0, maxSsize); err == nil {
		t.Error("newScanner with int subject succeeded")
	}
}

// TestMatchValueSemantics checks Match identity equality, truthiness and
// item access through the Go interfaces.
func TestMatchValueSemantics(t *testing.T) {
	p := mustCompile(t, pytypes.String("a"), 0, []uint32{SREOpLiteral, 'a', SREOpSuccess}, 0, pytypes.StringDict{}, pytypes.Tuple{})
	obj, err := patternPrefixmatch(p, pytypes.Tuple{pytypes.String("a")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("match: %v", err)
	}
	m := obj.(*Match)
	if v, err := m.M__bool__(); err != nil || v != pytypes.True {
		t.Errorf("bool = %v, %v", v, err)
	}
	if v, err := m.M__eq__(m); err != nil || v != pytypes.True {
		t.Errorf("m == m = %v, %v", v, err)
	}
	if v, err := m.M__eq__(pytypes.Int(1)); err != nil || v != pytypes.NotImplemented {
		t.Errorf("m == 1 = %v, %v", v, err)
	}
	if v, err := m.M__ne__(pytypes.Int(1)); err != nil || v != pytypes.NotImplemented {
		t.Errorf("m != 1 = %v, %v", v, err)
	}
	if v, err := m.M__getitem__(pytypes.Int(0)); err != nil || v != pytypes.String("a") {
		t.Errorf("m[0] = %v, %v", v, err)
	}
	if _, err := m.M__getitem__(pytypes.Int(9)); err == nil {
		t.Error("m[9] succeeded")
	}
	// Subject None returns the default for getsliceByIndex.
	m.subject = pytypes.None
	if v, err := m.getsliceByIndex(0, pytypes.String("d")); err != nil || v != pytypes.String("d") {
		t.Errorf("None subject getslice = %v, %v", v, err)
	}
	m.subject = pytypes.String("abc")
	m.mark[0], m.mark[1] = 1, 99
	if v, err := m.getsliceByIndex(0, pytypes.None); err != nil || v != pytypes.String("bc") {
		t.Errorf("clamped getslice = %v, %v", v, err)
	}
	m.mark[0], m.mark[1] = 2, 1
	if v, err := m.getsliceByIndex(0, pytypes.None); err != nil || v != pytypes.String("bc") && v != pytypes.None {
		t.Errorf("inverted getslice = %v, %v", v, err)
	}
}
