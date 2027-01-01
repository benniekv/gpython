// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Table-driven Go tests for the _json accelerator internals.

package json

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// jkw builds a one-entry keyword dict for the JSON tests.
func jkw(k string, v pytypes.Object) pytypes.StringDict {
	return pytypes.NewStringDictFromItems(pytypes.DictItem{Key: k, Value: v})
}

// jsonErrText returns the exception text of a pytypes error.
func jsonErrText(t *testing.T, err error) string {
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

// TestEncodeBasestring checks the two JSON string encoders.
func TestEncodeBasestring(t *testing.T) {
	cases := []struct {
		in    string
		plain string
		ascii string
	}{
		{"", `""`, `""`},
		{"abc", `"abc"`, `"abc"`},
		{"a\"b\\c", `"a\"b\\c"`, `"a\"b\\c"`},
		{"a\n\r\t\b\f", `"a\n\r\t\b\f"`, `"a\n\r\t\b\f"`},
		{"\x00\x1f", `"\u0000\u001f"`, `"\u0000\u001f"`},
		{"é", "\"é\"", `"\u00e9"`},
		{"😀", "\"😀\"", `"\ud83d\ude00"`},
	}
	for _, tc := range cases {
		if got := encodeBasestring(tc.in); got != tc.plain {
			t.Errorf("encodeBasestring(%q) = %s, want %s", tc.in, got, tc.plain)
		}
		if got := encodeBasestringASCII(tc.in); got != tc.ascii {
			t.Errorf("encodeBasestringASCII(%q) = %s, want %s", tc.in, got, tc.ascii)
		}
	}
	if _, err := stringMethodArg("encode_basestring", pytypes.Tuple{pytypes.Bytes("x")}, pytypes.StringDict{}); err == nil {
		t.Error("encode_basestring(bytes) accepted")
	}
	if _, err := stringMethodArg("encode_basestring", pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("encode_basestring() accepted no args")
	}
	if _, err := stringMethodArg("encode_basestring", pytypes.Tuple{pytypes.String("x")}, jkw("x", pytypes.Int(1))); err == nil {
		t.Error("encode_basestring accepted keyword")
	}
	if _, err := encodeBasestringMethod(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}); err != nil {
		t.Errorf("encodeBasestringMethod: %v", err)
	}
	if _, err := encodeBasestringAsciiMethod(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}); err != nil {
		t.Errorf("encodeBasestringAsciiMethod: %v", err)
	}
}

// TestScanString checks scanStringInternal values, errors and bounds.
func TestScanString(t *testing.T) {
	cases := []struct {
		in     string
		end    int
		strict bool
		out    string
		newEnd int
	}{
		{`"hi"`, 1, true, "hi", 4},
		{`""`, 1, true, "", 2},
		{"\"a\\n\"", 1, true, "a\n", 5},
		{"\"a\\t\"", 1, true, "a\t", 5},
		{`"a\u00e9b"`, 1, true, "aéb", 10},
		{`"\ud83d\ude00"`, 1, true, "😀", 14},
		{`"a` + "\x01" + `b"`, 1, false, "a\x01b", 5},
	}
	for _, tc := range cases {
		out, end, err := scanStringInternal([]rune(tc.in), tc.end, tc.strict, nil)
		if err != nil {
			t.Errorf("scanString(%q): %v", tc.in, err)
			continue
		}
		if out != tc.out || end != tc.newEnd {
			t.Errorf("scanString(%q) = (%q,%d), want (%q,%d)", tc.in, out, end, tc.out, tc.newEnd)
		}
	}
	bad := []struct {
		in  string
		msg string
	}{
		{`"a` + "\x01" + `b"`, "Invalid control character at"},
		{`"a\qb"`, "Invalid \\escape"},
		{`"a\u12x4"`, "Invalid \\uXXXX escape"},
		{`"abc`, "Unterminated string starting at"},
		{`"a\`, "Unterminated string starting at"},
	}
	for _, tc := range bad {
		_, _, err := scanStringInternal([]rune(tc.in), 1, true, nil)
		if err == nil || jsonErrText(t, err) != tc.msg {
			t.Errorf("scanString(%q) error = %v, want %s", tc.in, err, tc.msg)
		}
	}
	for _, end := range []int{-1, 5} {
		if _, _, err := scanStringInternal([]rune(`"a"`), end, true, nil); err == nil ||
			jsonErrText(t, err) != "end is out of bounds" {
			t.Errorf("scanString end=%d error = %v", end, err)
		}
	}
	if _, _, err := scanStringInternal([]rune(`"a"`), 0, true, nil); err != nil {
		t.Errorf("scanString end=0: %v", err)
	}
	// scanstring method wrapper checks.
	if _, err := scanstringMethod(nil, pytypes.Tuple{pytypes.String(`"a"`), pytypes.Int(1)}, pytypes.StringDict{}); err != nil {
		t.Errorf("scanstringMethod: %v", err)
	}
	if _, err := scanstringMethod(nil, pytypes.Tuple{pytypes.String(`"a"`), pytypes.Int(1), pytypes.False}, pytypes.StringDict{}); err != nil {
		t.Errorf("scanstringMethod strict: %v", err)
	}
	if _, err := scanstringMethod(nil, pytypes.Tuple{pytypes.Bytes("x"), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("scanstring accepted bytes")
	}
	if _, err := scanstringMethod(nil, pytypes.Tuple{pytypes.String(`"a"`)}, pytypes.StringDict{}); err == nil {
		t.Error("scanstring accepted one arg")
	}
	if _, err := scanstringMethod(nil, pytypes.Tuple{pytypes.String(`"a"`), pytypes.Int(1)}, jkw("x", pytypes.Int(1))); err == nil {
		t.Error("scanstring accepted keyword")
	}
	if _, err := scanstringMethod(nil, pytypes.Tuple{pytypes.String(`"a"`), pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("scanstring accepted str end")
	}
}

// TestMatchNumber checks the JSON number prefix matcher.
func TestMatchNumber(t *testing.T) {
	cases := []struct {
		in      string
		idx     int
		ok      bool
		isFloat bool
		end     int
	}{
		{"123", 0, true, false, 3},
		{"-1.5e2", 0, true, true, 6},
		{"01", 0, true, false, 1},
		{"+1", 0, false, false, 0},
		{"-", 0, false, false, 0},
		{"1e", 0, true, false, 1},
		{"x", 0, false, false, 0},
	}
	for _, tc := range cases {
		end, isFloat, ok := matchNumber([]rune(tc.in), tc.idx)
		if ok != tc.ok || isFloat != tc.isFloat || (ok && end != tc.end) {
			t.Errorf("matchNumber(%q) = (%d,%v,%v), want (%d,%v,%v)",
				tc.in, end, isFloat, ok, tc.end, tc.isFloat, tc.ok)
		}
	}
}

// jsonTestCallable builds a pytypes method wrapping fn.

// TestScanner checks the Scanner constructor, attributes and parsing.
func TestScanner(t *testing.T) {
	parseInt := jsonTestCallable("parse_int", func(args pytypes.Tuple) (pytypes.Object, error) {
		s, _ := pytypes.StrAsString(args[0])
		n, err := pytypes.IntFromString(s, 10)
		return n, err
	})
	parseFloat := jsonTestCallable("parse_float", func(args pytypes.Tuple) (pytypes.Object, error) {
		s, _ := pytypes.StrAsString(args[0])
		f, err := pytypes.FloatFromString(s)
		return f, err
	})
	parseConst := jsonTestCallable("parse_constant", func(args pytypes.Tuple) (pytypes.Object, error) {
		s, _ := pytypes.StrAsString(args[0])
		return pytypes.String("C" + s), nil
	})
	objHook := jsonTestCallable("object_hook", func(args pytypes.Tuple) (pytypes.Object, error) {
		return pytypes.String("OH"), nil
	})
	pairsHook := jsonTestCallable("pairs_hook", func(args pytypes.Tuple) (pytypes.Object, error) {
		return pytypes.String("PH"), nil
	})
	arrHook := jsonTestCallable("array_hook", func(args pytypes.Tuple) (pytypes.Object, error) {
		return pytypes.String("AH"), nil
	})
	ctx := pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "strict", Value: pytypes.True},
		pytypes.DictItem{Key: "parse_float", Value: parseFloat},
		pytypes.DictItem{Key: "parse_int", Value: parseInt},
		pytypes.DictItem{Key: "parse_constant", Value: parseConst},
		pytypes.DictItem{Key: "object_hook", Value: pytypes.None},
		pytypes.DictItem{Key: "object_pairs_hook", Value: pytypes.None},
		pytypes.DictItem{Key: "array_hook", Value: pytypes.None},
	)
	sObj, err := scannerNew(scannerType, pytypes.Tuple{ctx}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("scannerNew: %v", err)
	}
	sc := sObj.(*Scanner)
	cases := []struct {
		in  string
		out string
		end int
	}{
		{"123", "123", 3},
		{"-1.5e2", "-150.0", 6},
		{`"hi"`, "'hi'", 4},
		{"true", "True", 4},
		{"false", "False", 5},
		{"null", "None", 4},
		{"NaN", "'CNaN'", 3},
		{"Infinity", "'CInfinity'", 8},
		{"-Infinity", "'C-Infinity'", 9},
		{"[1, 2]", "[1, 2]", 6},
		{`{"a":1}`, "{'a': 1}", 7},
		{"{}", "{}", 2},
		{"[]", "[]", 2},
	}
	for _, tc := range cases {
		res, err := sc.M__call__(pytypes.Tuple{pytypes.String(tc.in), pytypes.Int(0)}, pytypes.StringDict{})
		if err != nil {
			t.Errorf("scanOnce(%q): %v", tc.in, err)
			continue
		}
		pair := res.(pytypes.Tuple)
		rep, _ := pytypes.ReprAsString(pair[0])
		if rep != tc.out || pair[1] != pytypes.Object(pytypes.Int(tc.end)) {
			t.Errorf("scanOnce(%q) = (%s,%v), want (%s,%d)", tc.in, rep, pair[1], tc.out, tc.end)
		}
	}
	// Error paths.
	badErrs := []struct {
		in  string
		msg string
	}{
		{"x", "0"},
		{"", "0"},
		{"{", "Expecting property name enclosed in double quotes"},
		{"{,}", "Expecting property name enclosed in double quotes"},
		{`{"a"}`, "Expecting ':' delimiter"},
		{`{"a":1,}`, "Illegal trailing comma before end of object"},
		{"[1,]", "Illegal trailing comma before end of array"},
		{"[1 2]", "Expecting ',' delimiter"},
		{"[1", "Expecting ',' delimiter"},
		{`"bad`, "Unterminated string starting at"},
	}
	for _, tc := range badErrs {
		_, err := sc.M__call__(pytypes.Tuple{pytypes.String(tc.in), pytypes.Int(0)}, pytypes.StringDict{})
		if err == nil || !strings.Contains(jsonErrText(t, err), tc.msg) {
			t.Errorf("scanOnce(%q) error = %v, want substring %q", tc.in, err, tc.msg)
		}
	}
	// StopIteration carries the index argument.
	_, err = sc.M__call__(pytypes.Tuple{pytypes.String("x"), pytypes.Int(4)}, pytypes.StringDict{})
	if err == nil || !strings.Contains(jsonErrText(t, err), "4") {
		t.Errorf("scanOnce index error = %v", err)
	}
	// Hooks are called by the fallback parser.
	hookCtx := pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "strict", Value: pytypes.True},
		pytypes.DictItem{Key: "parse_float", Value: parseFloat},
		pytypes.DictItem{Key: "parse_int", Value: parseInt},
		pytypes.DictItem{Key: "parse_constant", Value: parseConst},
		pytypes.DictItem{Key: "object_hook", Value: objHook},
		pytypes.DictItem{Key: "object_pairs_hook", Value: pytypes.None},
		pytypes.DictItem{Key: "array_hook", Value: arrHook},
	)
	hObj, err := scannerNew(scannerType, pytypes.Tuple{hookCtx}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("scannerNew hooks: %v", err)
	}
	hsc := hObj.(*Scanner)
	res, err := hsc.M__call__(pytypes.Tuple{pytypes.String(`{"a": [1]}`), pytypes.Int(0)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("hook scan: %v", err)
	}
	pair := res.(pytypes.Tuple)
	if pair[0] != pytypes.Object(pytypes.String("OH")) {
		t.Errorf("object_hook result = %v", pair[0])
	}
	pairsCtx := pytypes.NewStringDict()
	for _, item := range hookCtx.Items() {
		pairsCtx.Set(item.Key, item.Value)
	}
	pairsCtx.Set("object_pairs_hook", pairsHook)
	pObj, err := scannerNew(scannerType, pytypes.Tuple{pairsCtx}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("scannerNew pairs: %v", err)
	}
	res, err = pObj.(*Scanner).M__call__(pytypes.Tuple{pytypes.String(`{"a":1}`), pytypes.Int(0)}, pytypes.StringDict{})
	if err != nil || res.(pytypes.Tuple)[0] != pytypes.Object(pytypes.String("PH")) {
		t.Errorf("pairs hook = %v, %v", res, err)
	}
	// Constructor and call validation.
	if _, err := scannerNew(scannerType, pytypes.Tuple{}, pytypes.StringDict{}); err == nil ||
		!strings.Contains(jsonErrText(t, err), "missing required argument 'context'") {
		t.Errorf("make_scanner() error = %v", err)
	}
	if _, err := scannerNew(scannerType, pytypes.Tuple{ctx, ctx}, pytypes.StringDict{}); err == nil {
		t.Error("make_scanner accepted two args")
	}
	if _, err := scannerNew(scannerType, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil ||
		!strings.Contains(jsonErrText(t, err), "has no attribute 'strict'") {
		t.Errorf("make_scanner(int) error = %v", err)
	}
	if _, err := scannerNew(scannerType, pytypes.Tuple{}, jkw("context", ctx)); err != nil {
		t.Errorf("make_scanner(context=): %v", err)
	}
	if _, err := scannerNew(scannerType, pytypes.Tuple{}, jkw("bad", ctx)); err == nil {
		t.Error("make_scanner accepted unknown keyword")
	}
	if _, err := scannerNew(scannerType, pytypes.Tuple{ctx}, jkw("context", ctx)); err == nil {
		t.Error("make_scanner accepted duplicate context")
	}
	if _, err := sc.M__call__(pytypes.Tuple{pytypes.String("1")}, pytypes.StringDict{}); err == nil {
		t.Error("scan_once accepted one arg")
	}
	if _, err := sc.M__call__(pytypes.Tuple{pytypes.String("1"), pytypes.Int(0), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("scan_once accepted three args")
	}
	if _, err := sc.M__call__(pytypes.Tuple{pytypes.String("1")}, jkw("idx", pytypes.Int(0))); err != nil {
		t.Errorf("scan_once idx keyword: %v", err)
	}
	if _, err := sc.M__call__(pytypes.Tuple{pytypes.String("1")}, jkw("bad", pytypes.Int(0))); err == nil {
		t.Error("scan_once accepted unknown keyword")
	}
	if _, err := sc.M__call__(pytypes.Tuple{pytypes.String("1"), pytypes.Int(0)}, jkw("idx", pytypes.Int(0))); err == nil {
		t.Error("scan_once accepted duplicate idx")
	}
	if _, err := sc.M__call__(pytypes.Tuple{pytypes.Bytes("1"), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("scan_once accepted bytes")
	}
	if _, err := sc.M__call__(pytypes.Tuple{pytypes.String("1"), pytypes.String("0")}, pytypes.StringDict{}); err == nil {
		t.Error("scan_once accepted str idx")
	}
	// Properties.
	for _, name := range []string{"strict", "parse_float", "parse_int", "parse_constant", "object_hook", "object_pairs_hook", "array_hook"} {
		p, ok := scannerType.Dict.Get(name)
		if !ok {
			t.Errorf("Scanner missing property %s", name)
			continue
		}
		prop := p.(*pytypes.Property)
		if _, err := prop.Fget(sc); err != nil {
			t.Errorf("Scanner.%s get: %v", name, err)
		}
		if err := prop.Fset(sc, pytypes.None); err == nil {
			t.Errorf("Scanner.%s set accepted", name)
		}
	}
}

// TestJSONMethods checks the module method wrappers directly.
func TestJSONMethods(t *testing.T) {
	if _, err := encodeBasestringMethod(nil, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{}); err != nil {
		t.Errorf("encode_basestring: %v", err)
	}
	if _, err := encodeBasestringAsciiMethod(nil, pytypes.Tuple{pytypes.String("é")}, pytypes.StringDict{}); err != nil {
		t.Errorf("encode_basestring_ascii: %v", err)
	}
	if _, err := boolValue(pytypes.Int(1)); err != nil {
		t.Errorf("boolValue: %v", err)
	}
}
