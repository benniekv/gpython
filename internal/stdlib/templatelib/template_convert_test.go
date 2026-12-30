// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 31 string.templatelib.convert helper and the exported Go
// builders the VM uses, measured against CPython 3.15.2.

package templatelib_test

import (
	"testing"

	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/stdlib/templatelib"
)

// TestTemplateConvert checks string.templatelib.convert semantics and its
// argument and conversion errors.
func TestTemplateConvert(t *testing.T) {
	globals := templateRunSource(t, `
from string.templatelib import convert
def call(label, fn):
    try:
        return (label, 'OK', repr(fn()))
    except Exception as e:
        return (label, type(e).__name__, str(e))
results = [
    call('none', lambda: convert('Café', None)),
    call('s', lambda: convert('Café', 's')),
    call('r', lambda: convert('Café', 'r')),
    call('a', lambda: convert('Café', 'a')),
    call('kw', lambda: convert(1, conversion='s')),
    call('z', lambda: convert(1, 'z')),
    call('int', lambda: convert(1, 1)),
    call('missing0', lambda: convert()),
    call('missing1', lambda: convert(1)),
    call('missing_obj', lambda: convert(conversion='s')),
    call('too_many', lambda: convert(1, 's', 3)),
    call('obj_kw', lambda: convert(obj=1, conversion='s')),
    call('bad_kw', lambda: convert(1, foo='s')),
    call('multiple', lambda: convert(1, 's', conversion='r')),
]
`)
	obj, ok := globals.Get("results")
	if !ok {
		t.Fatal("results missing")
	}
	list, ok := obj.(*python.List)
	if !ok {
		t.Fatalf("results = %T, want *python.List", obj)
	}
	if len(list.Items) != 14 {
		t.Fatalf("results len = %d, want 14", len(list.Items))
	}
	want := [][]string{
		{"none", "OK", "'Café'"},
		{"s", "OK", "'Café'"},
		{"r", "OK", "\"'Café'\""},
		{"a", "OK", "\"'Caf\\\\xe9'\""},
		{"kw", "OK", "'1'"},
		{"z", "ValueError", "invalid conversion specifier: z"},
		{"int", "ValueError", "invalid conversion specifier: 1"},
		{"missing0", "TypeError", "convert() missing 2 required positional arguments: 'obj' and 'conversion'"},
		{"missing1", "TypeError", "convert() missing 1 required positional argument: 'conversion'"},
		{"missing_obj", "TypeError", "convert() missing 1 required positional argument: 'obj'"},
		{"too_many", "TypeError", "convert() takes 2 positional arguments but 3 were given"},
		{"obj_kw", "TypeError", "convert() got some positional-only arguments passed as keyword arguments: 'obj'"},
		{"bad_kw", "TypeError", "convert() got an unexpected keyword argument 'foo'"},
		{"multiple", "TypeError", "convert() got multiple values for argument 'conversion'"},
	}
	for i, wantRow := range want {
		tuple, ok := list.Items[i].(python.Tuple)
		if !ok || len(tuple) != 3 {
			t.Errorf("results[%d] = %#v, want 3-tuple", i, list.Items[i])
			continue
		}
		for j, wantText := range wantRow {
			got, err := python.StrAsString(tuple[j])
			if err != nil {
				t.Errorf("results[%d][%d] StrAsString failed: %v", i, j, err)
				continue
			}
			if got != wantText {
				t.Errorf("results[%d][%d] = %q, want %q", i, j, got, wantText)
			}
		}
	}
}

// TestTemplateConvertErrorPaths checks convert propagates a failing __repr__
// in the 'a' and 'r' conversions and a failing __str__ of the conversion
// argument, matching CPython's ValueError texts.
func TestTemplateConvertErrorPaths(t *testing.T) {
	globals := templateRunSource(t, `
from string.templatelib import convert
class BadRepr:
    def __repr__(self):
        raise ValueError('boom')
class BadStr:
    def __str__(self):
        raise ValueError('boomstr')
def call(fn):
    try:
        return 'OK|' + repr(fn())
    except Exception as e:
        return type(e).__name__ + '|' + str(e)
bad_repr_a = call(lambda: convert(BadRepr(), 'a'))
bad_repr_r = call(lambda: convert(BadRepr(), 'r'))
bad_str_conv = call(lambda: convert(1, BadStr()))
`)
	for name, want := range map[string]string{
		"bad_repr_a":   "ValueError|boom",
		"bad_repr_r":   "ValueError|boom",
		"bad_str_conv": "ValueError|boomstr",
	} {
		if got := templateStr(t, globals, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

// TestTemplateGoBuilders checks the exported Go helpers the VM uses:
// BuildInterpolation conversion codes, its bad-code SystemError and
// BuildTemplate.
func TestTemplateGoBuilders(t *testing.T) {
	interp, err := templatelib.BuildInterpolation(python.Int(7), python.String("x"), 2, python.String(">4"))
	if err != nil {
		t.Fatalf("BuildInterpolation failed: %v", err)
	}
	pi, ok := interp.(*templatelib.Interpolation)
	if !ok {
		t.Fatalf("BuildInterpolation = %T, want *templatelib.Interpolation", interp)
	}
	if pi.Value != python.Int(7) || pi.Expression != python.String("x") ||
		pi.Conversion != python.String("r") || pi.FormatSpec != python.String(">4") {
		t.Errorf("BuildInterpolation = %+v", pi)
	}
	for code, want := range map[int]python.Object{
		0: python.None, 1: python.String("s"), 2: python.String("r"), 3: python.String("a"),
	} {
		got, err := templatelib.BuildInterpolation(python.Int(1), python.String(""), code, python.String(""))
		if err != nil {
			t.Errorf("BuildInterpolation code %d failed: %v", code, err)
			continue
		}
		if conv := got.(*templatelib.Interpolation).Conversion; conv != want {
			t.Errorf("conversion code %d = %v, want %v", code, conv, want)
		}
	}
	if _, err := templatelib.BuildInterpolation(python.Int(1), python.String(""), 9, python.String("")); !python.IsException(python.SystemError, err) {
		t.Errorf("bad conversion error = %v, want SystemError", err)
	}
	tpl := templatelib.BuildTemplate(python.Tuple{python.String("a")}, python.Tuple{pi})
	if tpl.Strings[0] != python.String("a") || tpl.Interpolations[0] != pi {
		t.Errorf("BuildTemplate = %+v", tpl)
	}
	if templatelib.TemplateType.Module != "string.templatelib" ||
		templatelib.InterpolationType.Module != "string.templatelib" ||
		templatelib.TemplateIterType.Module != "string.templatelib" {
		t.Errorf("t-string type modules = %q %q %q",
			templatelib.TemplateType.Module, templatelib.InterpolationType.Module, templatelib.TemplateIterType.Module)
	}
}
