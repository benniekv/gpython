// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for phase 20 on the VM side: the runtime results of basic PEP 498
// f-strings through FORMAT_SIMPLE, FORMAT_WITH_SPEC, CONVERT_VALUE and
// BUILD_STRING, plus CPython 3.15's TypeError and ValueError texts.

package vm_test

import (
	"fmt"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pyformat"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// fstringModuleCounter gives each runFStringSource module a unique name.
var fstringModuleCounter int

// runFStringSource compiles and executes src in a fresh module and returns its
// globals and the run error.
func runFStringSource(t *testing.T, src string) (pytypes.StringDict, error) {
	t.Helper()
	code, err := compile.Compile(src, "<fstring>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("compile %q failed: %v", src, err)
	}
	opts := python.DefaultContextOpts()
	ctx := python.NewContext(opts)
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	fstringModuleCounter++
	name := fmt.Sprintf("fstring_vm_mod_%d", fstringModuleCounter)
	mod, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{Name: name, FileDesc: "<fstring>"},
	})
	if err != nil {
		t.Fatalf("NewModule failed: %v", err)
	}
	_, err = ctx.RunCode(code, mod.Globals, mod.Globals, nil)
	return mod.Globals, err
}

// fstringErrorParts returns the exception type name and str() text of err.
func fstringErrorParts(t *testing.T, err error) (string, string) {
	t.Helper()
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	var exc *pytypes.Exception
	switch e := err.(type) {
	case *pytypes.Exception:
		exc = e
	case pytypes.ExceptionInfo:
		var ok bool
		exc, ok = e.Value.(*pytypes.Exception)
		if !ok {
			t.Fatalf("error value is %T, want *pytypes.Exception", e.Value)
		}
	default:
		t.Fatalf("error is %T, want *pytypes.Exception or pytypes.ExceptionInfo", err)
	}
	text, strErr := pytypes.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString(exception) failed: %v", strErr)
	}
	return exc.Base.Name, text
}

// TestFStringRuntime checks the values produced by the basic f-string forms.
func TestFStringRuntime(t *testing.T) {
	prelude := "x = 'hi'\ny = 3\nw = 5\np = 2\n" +
		"def double(v):\n    return v * 2\n"
	tests := []struct {
		expr string
		want string
	}{
		{`f"{x}"`, "hi"},
		{`f"a{x}b"`, "ahib"},
		{`f""`, ""},
		{`f"hello"`, "hello"},
		{`f"{{}}"`, "{}"},
		{`f"{{x}}"`, "{x}"},
		{`f"{x}{y}"`, "hi3"},
		{`f"a{x}" "b"`, "ahib"},
		{`f"{x}" f"{y}"`, "hi3"},
		{`f"{x!s}"`, "hi"},
		{`f"{x!r}"`, "'hi'"},
		{`f"{x!a}"`, "'hi'"},
		{`f"{'é'!a}"`, `'\xe9'`},
		{`f"{x:>10}"`, "        hi"},
		{`f"{x!r:>10}"`, "      'hi'"},
		{`f"{y:05d}"`, "00003"},
		{`f"{y:.2f}"`, "3.00"},
		{`f"{y:>6}"`, "     3"},
		{`f"{x:}"`, "hi"},
		{`f"{y:{w}.{p}f}"`, " 3.00"},
		{`f"{x:{y}}"`, "hi "},
		{`f"a\nb{x}"`, "a\nbhi"},
		{`f"""a
{x}"""`, "a\nhi"},
		{`rf"\n{x}"`, `\nhi`},
		{`fr"\n{x}"`, `\nhi`},
		{`f"{x + '!'}"`, "hi!"},
		{`f"{[1, 2, 3][1]}"`, "2"},
		{`f"{double(y)}"`, "6"},
		{`f"{x=}"`, "x='hi'"},
		{`f"{x = }"`, "x = 'hi'"},
		{`f"{x=!s}"`, "x=hi"},
		{`f"{x=:>10}"`, "x=        hi"},
		{`f"{y+1=}"`, "y+1=4"},
	}
	for _, test := range tests {
		src := prelude + "result = " + test.expr + "\n"
		globals, err := runFStringSource(t, src)
		if err != nil {
			typeName, text := fstringErrorParts(t, err)
			t.Errorf("%s: runtime error %s: %s", test.expr, typeName, text)
			continue
		}
		gotObj, ok := globals.Get("result")
		if !ok {
			t.Errorf("%s: result missing", test.expr)
			continue
		}
		str, err := pytypes.StrAsString(gotObj)
		if err != nil {
			t.Errorf("%s: StrAsString(result) failed: %v", test.expr, err)
			continue
		}
		if str != test.want {
			t.Errorf("%s = %q, want %q", test.expr, str, test.want)
		}
	}
}

// TestFStringRuntimeMethods checks __format__ and __str__ dispatch on Python
// classes.
func TestFStringRuntimeMethods(t *testing.T) {
	src := `
class C:
    def __format__(self, spec):
        return "C(" + spec + ")"
class D:
    def __str__(self):
        return "Dstr"
r1 = f"{C()}"
r2 = f"{C():>5}"
r3 = f"{D()}"
`
	globals, err := runFStringSource(t, src)
	if err != nil {
		typeName, text := fstringErrorParts(t, err)
		t.Fatalf("runtime error %s: %s", typeName, text)
	}
	want := map[string]string{"r1": "C()", "r2": "C(>5)", "r3": "Dstr"}
	for name, wantStr := range want {
		obj, ok := globals.Get(name)
		if !ok {
			t.Errorf("%s missing", name)
			continue
		}
		got, err := pytypes.StrAsString(obj)
		if err != nil {
			t.Errorf("StrAsString(%s) failed: %v", name, err)
			continue
		}
		if got != wantStr {
			t.Errorf("%s = %q, want %q", name, got, wantStr)
		}
	}
}

// TestFStringErrorTexts checks CPython 3.15's error types and texts for the
// failing f-string formatting and conversion cases.
func TestFStringErrorTexts(t *testing.T) {
	prelude := "x = 'hi'\ny = 3\na = [1]\n"
	tests := []struct {
		name     string
		src      string
		wantType string
		wantText string
	}{
		{
			name:     "unknown format code",
			src:      prelude + "r = f\"{y:zz}\"\n",
			wantType: "ValueError",
			wantText: "Unknown format code 'z' for object of type 'int'",
		},
		{
			name:     "invalid format specifier",
			src:      prelude + "r = f\"{y:{x}}\"\n",
			wantType: "ValueError",
			wantText: "Invalid format specifier 'hi' for object of type 'int'",
		},
		{
			name:     "unsupported None format",
			src:      prelude + "r = f\"{None:>10}\"\n",
			wantType: "TypeError",
			wantText: "unsupported format string passed to NoneType.__format__",
		},
		{
			name:     "unsupported list format",
			src:      prelude + "r = f\"{a:>10}\"\n",
			wantType: "TypeError",
			wantText: "unsupported format string passed to list.__format__",
		},
		{
			name: "bad __str__ return",
			src: prelude + `
class BadStr:
    def __str__(self):
        return 5
r = f"{BadStr()}"
`,
			wantType: "TypeError",
			wantText: "BadStr.__str__() must return a str, not int",
		},
		{
			name: "bad __repr__ return with !r",
			src: prelude + `
class BadRepr:
    def __repr__(self):
        return 5
r = f"{BadRepr()!r}"
`,
			wantType: "TypeError",
			wantText: "BadRepr.__repr__() must return a str, not int",
		},
		{
			name: "bad __format__ return",
			src: prelude + `
class BadFmt:
    def __format__(self, spec):
        return 5
r = f"{BadFmt()}"
`,
			wantType: "TypeError",
			wantText: "BadFmt.__format__() must return a str, not int",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := runFStringSource(t, test.src)
			if err == nil {
				t.Fatal("source succeeded, want error")
			}
			gotType, gotText := fstringErrorParts(t, err)
			if gotType != test.wantType {
				t.Errorf("exception type = %q, want %q", gotType, test.wantType)
			}
			if gotText != test.wantText {
				t.Errorf("exception text = %q, want %q", gotText, test.wantText)
			}
		})
	}
}

// TestFStringPyFormatDirect checks pyformat.Format's argument validation and
// unsupported-type error directly, the paths the VM handlers call.
func TestFStringPyFormatDirect(t *testing.T) {
	_, err := pyformat.Format(pytypes.Int(5), pytypes.Int(3))
	if err == nil {
		t.Fatal("Format(5, 3) succeeded, want TypeError")
	}
	if text, strErr := pytypes.StrAsString(err.(*pytypes.Exception)); strErr != nil || text != "format() argument 2 must be str, not int" {
		t.Errorf("Format(5, 3) error = %q (%v), want %q", text, strErr, "format() argument 2 must be str, not int")
	}
	_, err = pyformat.Format(pytypes.None, pytypes.String(">10"))
	if err == nil {
		t.Fatal("Format(None, '>10') succeeded, want TypeError")
	}
	if text, strErr := pytypes.StrAsString(err.(*pytypes.Exception)); strErr != nil || text != "unsupported format string passed to NoneType.__format__" {
		t.Errorf("Format(None, '>10') error = %q (%v), want %q", text, strErr,
			"unsupported format string passed to NoneType.__format__")
	}
}
