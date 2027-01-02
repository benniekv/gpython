// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the phase 31 py runtime objects of string.templatelib: the
// Template and Interpolation constructors, attributes, read-only errors,
// iteration, concatenation, identity equality and hashing, the TemplateIter
// type, the module shim, convert and the generic alias support, measured
// against CPython 3.15.2.

package templatelib_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// pyTemplateModuleCounter names each template test module uniquely.
var pyTemplateModuleCounter int

// templateRunSource compiles and runs src and returns its globals.
func templateRunSource(t *testing.T, src string) pytypes.StringDict {
	t.Helper()
	code, err := compile.Compile(src, "<pytemplate>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile failed: %v", err)
	}
	ctx := python.NewContext(python.DefaultContextOpts())
	t.Cleanup(func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	})
	pyTemplateModuleCounter++
	name := fmt.Sprintf("py_template_mod_%d", pyTemplateModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: name, FileDesc: "<pytemplate>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	if _, err := ctx.RunCode(code, mod.Globals, mod.Globals, nil); err != nil {
		t.Fatalf("Runtime error: %v", err)
	}
	return mod.Globals
}

// templateGlobal returns a module global.
func templateGlobal(t *testing.T, globals pytypes.StringDict, name string) pytypes.Object {
	t.Helper()
	obj, ok := globals.Get(name)
	if !ok {
		t.Fatalf("global %q not found", name)
	}
	return obj
}

// templateStr returns the str() of a module global.
func templateStr(t *testing.T, globals pytypes.StringDict, name string) string {
	t.Helper()
	text, err := pytypes.StrAsString(templateGlobal(t, globals, name))
	if err != nil {
		t.Fatalf("StrAsString(%s) failed: %v", name, err)
	}
	return text
}

// templateRepr returns the repr() of a module global.
func templateRepr(t *testing.T, globals pytypes.StringDict, name string) string {
	t.Helper()
	text, err := pytypes.ReprAsString(templateGlobal(t, globals, name))
	if err != nil {
		t.Fatalf("ReprAsString(%s) failed: %v", name, err)
	}
	return text
}

// TestTemplateModuleShim checks the string.templatelib builtin shim and its
// type metadata against CPython 3.15.2.
func TestTemplateModuleShim(t *testing.T) {
	globals := templateRunSource(t, `
import string
import string.templatelib as tl
from string.templatelib import Template, Interpolation
same_t = (tl.Template is Template)
same_i = (tl.Interpolation is Interpolation)
mod = tl.__name__
moddoc = tl.__doc__
path_is_list = isinstance(string.__path__, list)
tmod = Template.__module__
tname = Template.__name__
tqual = Template.__qualname__
tdoc = Template.__doc__
imod = Interpolation.__module__
iname = Interpolation.__name__
iqual = Interpolation.__qualname__
idoc = Interpolation.__doc__
has_convert = (tl.convert is not None)
has_unpickle = hasattr(tl, '_template_unpickle')
match_args = Interpolation.__match_args__
`)
	for name, want := range map[string]string{
		"same_t":       "True",
		"same_i":       "True",
		"mod":          "string.templatelib",
		"moddoc":       "Support for template string literals (t-strings).",
		"path_is_list": "True",
		"tmod":         "string.templatelib",
		"tname":        "Template",
		"tqual":        "Template",
		"tdoc":         "Template object",
		"imod":         "string.templatelib",
		"iname":        "Interpolation",
		"iqual":        "Interpolation",
		"idoc":         "Interpolation object",
		"has_convert":  "True",
		"match_args":   "('value', 'expression', 'conversion', 'format_spec')",
	} {
		if got := templateStr(t, globals, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
	if got := templateRepr(t, globals, "match_args"); got != "('value', 'expression', 'conversion', 'format_spec')" {
		t.Errorf("match_args repr = %q", got)
	}
	// The carried Lib/string/templatelib.py (phase 59) defines
	// _template_unpickle; the phase 31 shim did not.
	if got := templateStr(t, globals, "has_unpickle"); got != "True" {
		t.Errorf("has_unpickle = %q, want True (phase 59 carry)", got)
	}
}

// TestTemplateConstruction checks the measured constructor interleaving rules
// and attribute values.
func TestTemplateConstruction(t *testing.T) {
	globals := templateRunSource(t, `
from string.templatelib import Template, Interpolation
empty = Template()
r_empty = repr(empty)
single = Template('a')
r_single = repr(single)
merged = Template('Hello', ', ', Interpolation('Maria', 'name', None, ''), '!')
m_strings = merged.strings
m_interps = merged.interpolations
m_values = merged.values
m_repr = repr(merged)
only = Template(Interpolation('Maria', 'name', None, ''))
o_strings = only.strings
prepend = Template(Interpolation('Maria', 'name', None, ''), ' is my name')
p_strings = prepend.strings
append = Template('Hello, ', Interpolation('Maria', 'name', None, ''))
a_strings = append.strings
two = Template(Interpolation('Maria', 'name', None, ''), Interpolation('Python', 'language', None, ''))
t_strings = two.strings
t_values = two.values
t_repr = repr(two)
emptyr = Template()
`)
	want := map[string]string{
		"r_empty":   "Template(strings=('',), interpolations=())",
		"r_single":  "Template(strings=('a',), interpolations=())",
		"m_strings": "('Hello, ', '!')",
		"m_interps": "(Interpolation('Maria', 'name', None, ''),)",
		"m_values":  "('Maria',)",
		"m_repr":    "Template(strings=('Hello, ', '!'), interpolations=(Interpolation('Maria', 'name', None, ''),))",
		"o_strings": "('', '')",
		"p_strings": "('', ' is my name')",
		"a_strings": "('Hello, ', '')",
		"t_strings": "('', '', '')",
		"t_values":  "('Maria', 'Python')",
		"t_repr":    "Template(strings=('', '', ''), interpolations=(Interpolation('Maria', 'name', None, ''), Interpolation('Python', 'language', None, '')))",
		"emptyr":    "Template(strings=('',), interpolations=())",
	}
	for name, wantVal := range want {
		if got := templateStr(t, globals, name); got != wantVal {
			t.Errorf("%s = %q, want %q", name, got, wantVal)
		}
	}
}

// TestInterpolationConstruction checks the constructor defaults, keyword
// arguments and every measured argument error.
func TestInterpolationConstruction(t *testing.T) {
	globals := templateRunSource(t, `
from string.templatelib import Interpolation
full = Interpolation('42', 'y', 'r', '>8')
r_full = repr(full)
f_value = full.value
f_expr = full.expression
f_conv = full.conversion
f_spec = full.format_spec
default = Interpolation(5)
r_default = repr(default)
d_expr = default.expression
d_conv = default.conversion
d_spec = default.format_spec
kw = Interpolation(value=1, expression='x', conversion='s', format_spec='')
r_kw = repr(kw)
expr_only = Interpolation(1, expression='x')
r_expr_only = repr(expr_only)
conv_kw = Interpolation(1, conversion='a')
r_conv_kw = repr(conv_kw)
conv_none = Interpolation(1, conversion=None)
r_conv_none = repr(conv_none)
convs = []
for c in ('s', 'a', 'r', None):
    convs.append(Interpolation(1, 'x', c, '').conversion)
str(convs)
`)
	want := map[string]string{
		"r_full":      "Interpolation('42', 'y', 'r', '>8')",
		"r_default":   "Interpolation(5, '', None, '')",
		"r_kw":        "Interpolation(1, 'x', 's', '')",
		"r_expr_only": "Interpolation(1, 'x', None, '')",
		"r_conv_kw":   "Interpolation(1, '', 'a', '')",
		"r_conv_none": "Interpolation(1, '', None, '')",
	}
	for name, wantVal := range want {
		if got := templateStr(t, globals, name); got != wantVal {
			t.Errorf("%s = %q, want %q", name, got, wantVal)
		}
	}
	for name, wantVal := range map[string]string{
		"f_value": "42", "f_expr": "y", "f_conv": "r", "f_spec": ">8",
		"d_expr": "", "d_conv": "None", "d_spec": "",
	} {
		if got := templateStr(t, globals, name); got != wantVal {
			t.Errorf("%s = %q, want %q", name, got, wantVal)
		}
	}
	if got := templateStr(t, globals, "convs"); got != "['s', 'a', 'r', None]" {
		t.Errorf("convs = %q", got)
	}

	errCases := []struct {
		expr string
		typ  string
		msg  string
	}{
		{"Interpolation()", "TypeError", "Interpolation() missing required argument 'value' (pos 1)"},
		{"Interpolation(1, 'x', 'r', 'f', 'z')", "TypeError", "Interpolation() takes at most 4 arguments (5 given)"},
		{"Interpolation(1, foo=2)", "TypeError", "Interpolation() got an unexpected keyword argument 'foo'"},
		{"Interpolation(1, value=2)", "TypeError", "argument for Interpolation() given by name ('value') and position (1)"},
		{"Interpolation(1, 2)", "TypeError", "Interpolation() argument 'expression' must be str, not int"},
		{"Interpolation(1, None)", "TypeError", "Interpolation() argument 'expression' must be str, not None"},
		{"Interpolation(1, 'x', 123, '')", "TypeError", "Interpolation() argument 'conversion' must be str, not int"},
		{"Interpolation(1, 'x', 'z', '')", "ValueError", "Interpolation() argument 'conversion' must be one of 's', 'a' or 'r'"},
		{"Interpolation(1, 'x', '', '')", "ValueError", "Interpolation() argument 'conversion' must be one of 's', 'a' or 'r'"},
		{"Interpolation(1, 'x', 'R', '')", "ValueError", "Interpolation() argument 'conversion' must be one of 's', 'a' or 'r'"},
		{"Interpolation(1, 'x', 'r', None)", "TypeError", "Interpolation() argument 'format_spec' must be str, not None"},
	}
	// Run each error expression in its own source so the direct call is
	// evaluated and its exception text recorded.
	for _, test := range errCases {
		src := "from string.templatelib import Interpolation\nresult = ''\ntry:\n    " + test.expr +
			"\nexcept Exception as e:\n    result = type(e).__name__ + '|' + str(e)\n"
		g := templateRunSource(t, src)
		got := templateStr(t, g, "result")
		wantVal := test.typ + "|" + test.msg
		if got != wantVal {
			t.Errorf("%s error = %q, want %q", test.expr, got, wantVal)
		}
	}
}

// TestTemplateAttributesAndReadonly checks the looked-up attributes, dir()
// and the measured read-only assignment and deletion errors.
func TestTemplateAttributesAndReadonly(t *testing.T) {
	globals := templateRunSource(t, `
from string.templatelib import Template, Interpolation
x = 42
t = t"a{x!r:>8}b"
i = t.interpolations[0]
dirt = sorted([n for n in dir(t) if not n.startswith('__')])
diri = sorted([n for n in dir(i) if not n.startswith('__')])
def setter(obj, name, value):
    try:
        setattr(obj, name, value)
        return 'OK'
    except Exception as e:
        return type(e).__name__ + '|' + str(e)
def deleter(obj, name):
    try:
        delattr(obj, name)
        return 'OK'
    except Exception as e:
        return type(e).__name__ + '|' + str(e)
set_strings = setter(t, 'strings', 1)
set_interps = setter(t, 'interpolations', 1)
del_strings = deleter(t, 'strings')
set_values = setter(t, 'values', 1)
del_values = deleter(t, 'values')
set_value = setter(i, 'value', 1)
set_expr = setter(i, 'expression', 1)
set_conv = setter(i, 'conversion', 1)
set_spec = setter(i, 'format_spec', 1)
del_value = deleter(i, 'value')
`)
	want := map[string]string{
		"set_strings": "AttributeError|readonly attribute",
		"set_interps": "AttributeError|readonly attribute",
		"del_strings": "AttributeError|readonly attribute",
		"set_values":  "AttributeError|attribute 'values' of 'string.templatelib.Template' objects is not writable",
		"del_values":  "AttributeError|attribute 'values' of 'string.templatelib.Template' objects is not writable",
		"set_value":   "AttributeError|readonly attribute",
		"set_expr":    "AttributeError|readonly attribute",
		"set_conv":    "AttributeError|readonly attribute",
		"set_spec":    "AttributeError|readonly attribute",
		"del_value":   "AttributeError|readonly attribute",
	}
	for name, wantVal := range want {
		if got := templateStr(t, globals, name); got != wantVal {
			t.Errorf("%s = %q, want %q", name, got, wantVal)
		}
	}
	for name, wantVal := range map[string]string{
		"dirt": "['interpolations', 'strings', 'values']",
		"diri": "['conversion', 'expression', 'format_spec', 'value']",
	} {
		if got := templateStr(t, globals, name); got != wantVal {
			t.Errorf("%s = %q, want %q", name, got, wantVal)
		}
	}
}

// TestTemplateIterationAndConcat checks Template iteration, the exhausted
// iterator, concatenation and the measured identity equality, hashing and
// subtraction of the read-only error surfaces.
func TestTemplateIterationAndConcat(t *testing.T) {
	globals := templateRunSource(t, `
from string.templatelib import Template, Interpolation
x = 1
items = list(iter(t"abc {x} yz"))
i0 = items[0]
i1 = items[1].value
i2 = items[1].expression
i3 = items[1].conversion
i4 = items[1].format_spec
i5 = items[2]
it = iter(t"{1}")
first = type(next(it)).__name__
def next_error(it):
    try:
        next(it)
        return 'OK'
    except Exception as e:
        return type(e).__name__
second = next_error(it)
third = next_error(it)
ittype = (type(iter(Template())).__name__, type(iter(Template())).__module__)
def ctor_iter():
    try:
        type(iter(Template()))()
        return 'OK'
    except Exception as e:
        return type(e).__name__ + '|' + str(e)
ctor_iter_err = ctor_iter()
t = Template('a', Interpolation('42', 'y', 'r', '>8'), 'b')
r_add_right = repr(t + Template('c'))
r_add_left = repr(Template('c') + t)
r_add_empty = repr(Template('a') + Template())
r_add_empty_right = repr(Template() + Template('a'))
def add_str():
    try:
        t + 'x'
        return 'OK'
    except Exception as e:
        return type(e).__name__ + '|' + str(e)
def mul_int():
    try:
        t * 2
        return 'OK'
    except Exception as e:
        return type(e).__name__ + '|' + str(e)
add_str_err = add_str()
mul_int_err = mul_int()
eq_same = (t == t)
eq_new = (t == Template('a', Interpolation('42', 'y', 'r', '>8'), 'b'))
ne_new = (t != Template('a', Interpolation('42', 'y', 'r', '>8'), 'b'))
eq_int = (t == 1)
hash_int = isinstance(hash(t), int)
interp = Interpolation(1)
interp_eq = (interp == interp)
interp_new = (interp == Interpolation(1))
interp_hash = isinstance(hash(interp), int)
str_t = str(t)
fstring_t = f"{t}"
`)
	want := map[string]string{
		"i0":                "abc ",
		"i1":                "1",
		"i2":                "x",
		"i3":                "None",
		"i4":                "",
		"i5":                " yz",
		"first":             "Interpolation",
		"second":            "StopIteration",
		"third":             "StopIteration",
		"ctor_iter_err":     "TypeError|cannot create 'string.templatelib.TemplateIter' instances",
		"r_add_right":       "Template(strings=('a', 'bc'), interpolations=(Interpolation('42', 'y', 'r', '>8'),))",
		"r_add_left":        "Template(strings=('ca', 'b'), interpolations=(Interpolation('42', 'y', 'r', '>8'),))",
		"r_add_empty":       "Template(strings=('a',), interpolations=())",
		"r_add_empty_right": "Template(strings=('a',), interpolations=())",
		"add_str_err":       `TypeError|can only concatenate string.templatelib.Template (not "str") to string.templatelib.Template`,
		"eq_same":           "True",
		"eq_new":            "False",
		"ne_new":            "True",
		"eq_int":            "False",
		"hash_int":          "True",
		"interp_eq":         "True",
		"interp_new":        "False",
		"interp_hash":       "True",
		"str_t":             "Template(strings=('a', 'b'), interpolations=(Interpolation('42', 'y', 'r', '>8'),))",
		"fstring_t":         "Template(strings=('a', 'b'), interpolations=(Interpolation('42', 'y', 'r', '>8'),))",
	}
	for name, wantVal := range want {
		if got := templateStr(t, globals, name); got != wantVal {
			t.Errorf("%s = %q, want %q", name, got, wantVal)
		}
	}
	// gpython's generic operator error prints the plain type name; CPython
	// prints the module-qualified name (documented deviation).
	if got := templateStr(t, globals, "mul_int_err"); !strings.Contains(got, "TypeError|unsupported operand type(s) for *: 'Template' and 'int'") {
		t.Errorf("mul_int_err = %q", got)
	}
	if got := templateStr(t, globals, "ittype"); got != "('TemplateIter', 'string.templatelib')" {
		t.Errorf("ittype repr = %q", got)
	}
}

// TestTemplateSubclassRejected checks that Template, Interpolation and
// TemplateIter are not acceptable base types, matching CPython's error.
func TestTemplateSubclassRejected(t *testing.T) {
	globals := templateRunSource(t, `
from string.templatelib import Template, Interpolation
def sub(base):
    try:
        class Sub(base):
            pass
        return 'OK'
    except Exception as e:
        return type(e).__name__ + '|' + str(e)
sub_template = sub(Template)
sub_interp = sub(Interpolation)
sub_iter = sub(type(iter(Template())))
`)
	for name, want := range map[string]string{
		"sub_template": "TypeError|type 'Template' is not an acceptable base type",
		"sub_interp":   "TypeError|type 'Interpolation' is not an acceptable base type",
		"sub_iter":     "TypeError|type 'TemplateIter' is not an acceptable base type",
	} {
		if got := templateStr(t, globals, name); got != want {
			t.Errorf("%s = %q, want %q", name, got, want)
		}
	}
}

// TestTemplateGenericAliasAndMatchArgs checks __class_getitem__ and
// Interpolation.__match_args__ (and Template has no __match_args__).
func TestTemplateGenericAliasAndMatchArgs(t *testing.T) {
	globals := templateRunSource(t, `
from string.templatelib import Template, Interpolation
tr = repr(Template[int])
ir = repr(Interpolation[int])
targs = Template[int].__args__
def missing_match_args():
    try:
        Template.__match_args__
        return 'OK'
    except Exception as e:
        return type(e).__name__
no_t = missing_match_args()
imatch = Interpolation.__match_args__
`)
	want := map[string]string{
		"tr":     "string.templatelib.Template[int]",
		"ir":     "string.templatelib.Interpolation[int]",
		"targs":  "(<class 'int'>,)",
		"no_t":   "AttributeError",
		"imatch": "('value', 'expression', 'conversion', 'format_spec')",
	}
	for name, wantVal := range want {
		if got := templateStr(t, globals, name); got != wantVal {
			t.Errorf("%s = %q, want %q", name, got, wantVal)
		}
	}
}
