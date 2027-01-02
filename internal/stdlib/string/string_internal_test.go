// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Internal unit tests for the _string accelerator's parser and field name
// splitter.

package string

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestStringModuleRegistration checks the registered Python module name.
func TestStringModuleRegistration(t *testing.T) {
	if stringModule.Info.Name != "_string" {
		t.Errorf("module name = %q, want _string", stringModule.Info.Name)
	}
	if len(stringModule.Methods) != 2 {
		t.Errorf("methods = %d, want 2", len(stringModule.Methods))
	}
}

// TestNumericValueAndGetInteger checks decimal digit parsing and overflow.
func TestNumericValueAndGetInteger(t *testing.T) {
	if numericValue('7') != 7 || numericValue('a') != -1 || numericValue('\u0663') != 3 {
		t.Error("numericValue wrong")
	}
	if v, ok, err := getInteger([]rune("123"), 0, 3); err != nil || !ok || v != 123 {
		t.Errorf("getInteger(123) = %d, %v, %v", v, ok, err)
	}
	if _, ok, err := getInteger([]rune("12x"), 0, 3); err != nil || ok {
		t.Errorf("getInteger(12x) = ok %v, err %v", ok, err)
	}
	if _, ok, err := getInteger([]rune(""), 0, 0); err != nil || ok {
		t.Errorf("getInteger(empty) = ok %v, err %v", ok, err)
	}
	long := []rune(strings.Repeat("9", 30))
	if _, _, err := getInteger(long, 0, len(long)); !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("getInteger overflow = %v, want ValueError", err)
	}
}

// TestParseFieldErrors checks every malformed field-name error path.
func TestParseFieldErrors(t *testing.T) {
	cases := []struct {
		src string
		msg string
	}{
		{"{a{b}", "unexpected '{' in field name"},
		{"{a", "expected '}' before end of string"},
		{"{!}", "unmatched '{' in format spec"},
		{"{!r", "unmatched '{' in format spec"},
		{"{!rx}", "expected ':' after conversion specifier"},
		{"{!r:}", ""},
	}
	for _, tc := range cases {
		runes := []rune(tc.src)
		it := &formatterIterator{runes: runes}
		obj, err := it.M__next__()
		if tc.msg == "" {
			if err != nil {
				t.Errorf("%q unexpectedly failed: %v", tc.src, err)
			} else if _, ok := obj.(pytypes.Tuple); !ok {
				t.Errorf("%q returned %T", tc.src, obj)
			}
			continue
		}
		if err == nil {
			t.Errorf("%q succeeded, want %q", tc.src, tc.msg)
			continue
		}
		if text := errText(t, err); !strings.Contains(text, tc.msg) {
			t.Errorf("%q error = %q, want %q", tc.src, text, tc.msg)
		}
	}
}

// errText returns the str() text of a Python error.
func errText(t *testing.T, err error) string {
	t.Helper()
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		return err.Error()
	}
	text, strErr := pytypes.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString failed: %v", strErr)
	}
	return text
}

// TestFormatterIteratorChunks checks literal escaping and tuple fields.
func TestFormatterIteratorChunks(t *testing.T) {
	it := &formatterIterator{runes: []rune("a{{b}}c{d!r:>3}")}
	want := []string{
		"('a{', None, None, None)",
		"('b}', None, None, None)",
		"('c', 'd', '>3', 'r')",
	}
	for _, w := range want {
		obj, err := it.M__next__()
		if err != nil {
			t.Fatalf("next failed: %v", err)
		}
		rep, repErr := pytypes.ReprAsString(obj)
		if repErr != nil {
			t.Fatalf("ReprAsString failed: %v", repErr)
		}
		if rep != w {
			t.Errorf("chunk = %s, want %s", rep, w)
		}
	}
	if _, err := it.M__next__(); err != pytypes.StopIteration {
		t.Errorf("end = %v, want StopIteration", err)
	}
	if _, err := it.M__iter__(); err != nil {
		t.Errorf("iter = %v", err)
	}
}

// TestFieldNameIteratorErrors checks the fieldnameiterator failure paths.
func TestFieldNameIteratorErrors(t *testing.T) {
	_, err := formatterFieldNameSplit(pytypes.None, pytypes.Tuple{pytypes.String("foo[1")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("split failed at call time: %v", err)
	}
	p, err := formatterFieldNameSplit(pytypes.None, pytypes.Tuple{pytypes.String("foo[1")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("split failed: %v", err)
	}
	it := p.(pytypes.Tuple)[1].(*fieldNameIterator)
	if _, err := it.M__next__(); err == nil || !strings.Contains(errText(t, err), "Missing ']' in format string") {
		t.Errorf("unterminated bracket error = %v", err)
	}
	p, err = formatterFieldNameSplit(pytypes.None, pytypes.Tuple{pytypes.String("foo.")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("split dot failed: %v", err)
	}
	it = p.(pytypes.Tuple)[1].(*fieldNameIterator)
	if _, err := it.M__next__(); err == nil || !strings.Contains(errText(t, err), "Empty attribute") {
		t.Errorf("empty attribute error = %v", err)
	}
	if _, err := formatterFieldNameSplit(pytypes.None, pytypes.Tuple{pytypes.String("foo]")}, pytypes.StringDict{}); err != nil {
		t.Errorf("plain trailing ] = %v", err)
	}
	rest := &fieldNameIterator{runes: []rune("]"), index: 0, end: 1}
	if _, err := rest.M__next__(); err == nil || !strings.Contains(errText(t, err), "Only '.' or '['") {
		t.Errorf("bad follow char error = %v", err)
	}
	if _, err := rest.M__iter__(); err != nil {
		t.Errorf("field iter = %v", err)
	}
	empty := &fieldNameIterator{runes: nil, index: 0, end: 0}
	if _, err := empty.M__next__(); err != pytypes.StopIteration {
		t.Errorf("empty field iterator = %v", err)
	}
}

// TestFunctionArgumentErrors checks the module function argument errors.
func TestFunctionArgumentErrors(t *testing.T) {
	if _, err := formatterParser(pytypes.None, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("formatter_parser(int) succeeded")
	}
	if _, err := formatterParser(pytypes.None, nil, pytypes.StringDict{}); err == nil {
		t.Error("formatter_parser() succeeded")
	}
	kw := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})
	if _, err := formatterParser(pytypes.None, pytypes.Tuple{pytypes.String("a")}, kw); err == nil {
		t.Error("formatter_parser keyword succeeded")
	}
	if _, err := formatterFieldNameSplit(pytypes.None, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("formatter_field_name_split(int) succeeded")
	}
	if _, err := formatterFieldNameSplit(pytypes.None, nil, pytypes.StringDict{}); err == nil {
		t.Error("formatter_field_name_split() succeeded")
	}
	if _, err := formatterFieldNameSplit(pytypes.None, pytypes.Tuple{pytypes.String("a")}, kw); err == nil {
		t.Error("formatter_field_name_split keyword succeeded")
	}
}
