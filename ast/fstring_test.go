// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the CPython 3.15 AST shape of basic PEP 498 f-strings:
// JoinedStr with values and FormattedValue with value, conversion and
// format_spec, plus Walk and Dump coverage of the new nodes.

package ast_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// parseFString parses src in eval mode and returns its expression, which an
// f-string literal makes a *ast.JoinedStr.
func parseFString(t *testing.T, src string) *ast.JoinedStr {
	t.Helper()
	mod, err := parser.ParseString(src, pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	expr, ok := mod.(*ast.Expression)
	if !ok {
		t.Fatalf("ParseString(%q) returned %T, want *ast.Expression", src, mod)
	}
	joined, ok := expr.Body.(*ast.JoinedStr)
	if !ok {
		t.Fatalf("ParseString(%q) body is %T, want *ast.JoinedStr", src, expr.Body)
	}
	return joined
}

// fstringStr returns the literal string of an *ast.Str value.
func fstringStr(t *testing.T, expr ast.Expr) string {
	t.Helper()
	s, ok := expr.(*ast.Str)
	if !ok {
		t.Fatalf("value is %T, want *ast.Str", expr)
	}
	return string(s.S)
}

// TestFStringASTPlain checks the JoinedStr/FormattedValue fields for literal
// text around one replacement field.
func TestFStringASTPlain(t *testing.T) {
	joined := parseFString(t, `f"a{x}b"`)
	if len(joined.Values) != 3 {
		t.Fatalf("JoinedStr.Values has %d items, want 3", len(joined.Values))
	}
	if got := fstringStr(t, joined.Values[0]); got != "a" {
		t.Errorf("Values[0] = %q, want %q", got, "a")
	}
	fv, ok := joined.Values[1].(*ast.FormattedValue)
	if !ok {
		t.Fatalf("Values[1] is %T, want *ast.FormattedValue", joined.Values[1])
	}
	name, ok := fv.Value.(*ast.Name)
	if !ok || name.Id != "x" {
		t.Errorf("FormattedValue.Value = %#v, want Name(x)", fv.Value)
	}
	if fv.Conversion != -1 {
		t.Errorf("FormattedValue.Conversion = %d, want -1", fv.Conversion)
	}
	if fv.FormatSpec != nil {
		t.Errorf("FormattedValue.FormatSpec = %#v, want nil", fv.FormatSpec)
	}
	if got := fstringStr(t, joined.Values[2]); got != "b" {
		t.Errorf("Values[2] = %q, want %q", got, "b")
	}
}

// TestFStringASTConversions checks that !s, !r and !a store the conversion
// character's ASCII code and no conversion stores -1.
func TestFStringASTConversions(t *testing.T) {
	tests := []struct {
		src  string
		want int
	}{
		{`f"{x}"`, -1},
		{`f"{x!s}"`, int('s')},
		{`f"{x!r}"`, int('r')},
		{`f"{x!a}"`, int('a')},
	}
	for _, test := range tests {
		joined := parseFString(t, test.src)
		if len(joined.Values) != 1 {
			t.Fatalf("%s: Values has %d items, want 1", test.src, len(joined.Values))
		}
		fv, ok := joined.Values[0].(*ast.FormattedValue)
		if !ok {
			t.Fatalf("%s: value is %T, want *ast.FormattedValue", test.src, joined.Values[0])
		}
		if fv.Conversion != test.want {
			t.Errorf("%s: Conversion = %d, want %d", test.src, fv.Conversion, test.want)
		}
	}
}

// TestFStringASTFormatSpec checks the format_spec JoinedStr, including nested
// replacement fields and the empty spec from a bare colon.
func TestFStringASTFormatSpec(t *testing.T) {
	joined := parseFString(t, `f"{x!r:>10}"`)
	fv, ok := joined.Values[0].(*ast.FormattedValue)
	if !ok {
		t.Fatalf("value is %T, want *ast.FormattedValue", joined.Values[0])
	}
	if fv.Conversion != int('r') {
		t.Errorf("Conversion = %d, want %d", fv.Conversion, int('r'))
	}
	spec, ok := fv.FormatSpec.(*ast.JoinedStr)
	if !ok {
		t.Fatalf("FormatSpec is %T, want *ast.JoinedStr", fv.FormatSpec)
	}
	if len(spec.Values) != 1 || fstringStr(t, spec.Values[0]) != ">10" {
		t.Errorf("FormatSpec.Values = %#v, want one literal >10", spec.Values)
	}

	nested := parseFString(t, `f"{x:{w}.{p}f}"`)
	nfv, ok := nested.Values[0].(*ast.FormattedValue)
	if !ok {
		t.Fatalf("nested value is %T, want *ast.FormattedValue", nested.Values[0])
	}
	nspec, ok := nfv.FormatSpec.(*ast.JoinedStr)
	if !ok {
		t.Fatalf("nested FormatSpec is %T, want *ast.JoinedStr", nfv.FormatSpec)
	}
	if len(nspec.Values) != 4 {
		t.Fatalf("nested FormatSpec.Values has %d items, want 4", len(nspec.Values))
	}
	for i, wantName := range []string{"w", "", "p", ""} {
		if wantName == "" {
			if _, ok := nspec.Values[i].(*ast.Str); !ok {
				t.Errorf("nested spec Values[%d] is %T, want *ast.Str", i, nspec.Values[i])
			}
			continue
		}
		f, ok := nspec.Values[i].(*ast.FormattedValue)
		if !ok {
			t.Errorf("nested spec Values[%d] is %T, want *ast.FormattedValue", i, nspec.Values[i])
			continue
		}
		name, ok := f.Value.(*ast.Name)
		if !ok || string(name.Id) != wantName {
			t.Errorf("nested spec Values[%d].Value = %#v, want Name(%s)", i, f.Value, wantName)
		}
	}
	if got := fstringStr(t, nspec.Values[1]); got != "." {
		t.Errorf("nested spec separator = %q, want %q", got, ".")
	}
	if got := fstringStr(t, nspec.Values[3]); got != "f" {
		t.Errorf("nested spec type = %q, want %q", got, "f")
	}

	empty := parseFString(t, `f"{x:}"`)
	efv, ok := empty.Values[0].(*ast.FormattedValue)
	if !ok {
		t.Fatalf("empty-spec value is %T, want *ast.FormattedValue", empty.Values[0])
	}
	espec, ok := efv.FormatSpec.(*ast.JoinedStr)
	if !ok {
		t.Fatalf("empty FormatSpec is %T, want *ast.JoinedStr", efv.FormatSpec)
	}
	if len(espec.Values) != 0 {
		t.Errorf("empty FormatSpec.Values has %d items, want 0", len(espec.Values))
	}
}

// TestFStringASTEscapesAndRaw checks empty f-strings, doubled braces, raw
// literal pieces and triple-quoted literals.
func TestFStringASTEscapesAndRaw(t *testing.T) {
	if joined := parseFString(t, `f""`); len(joined.Values) != 0 {
		t.Errorf(`f"": Values has %d items, want 0`, len(joined.Values))
	}
	braces := parseFString(t, `f"{{}}"`)
	if len(braces.Values) != 1 || fstringStr(t, braces.Values[0]) != "{}" {
		t.Errorf(`f"{{}}": Values = %#v, want one "{}" literal`, braces.Values)
	}
	raw := parseFString(t, `rf"\n{x}"`)
	if len(raw.Values) != 2 || fstringStr(t, raw.Values[0]) != `\n` {
		t.Errorf(`rf"\n{x}": Values = %#v, want literal \n then field`, raw.Values)
	}
	if _, ok := raw.Values[1].(*ast.FormattedValue); !ok {
		t.Errorf(`rf"\n{x}": Values[1] is %T, want *ast.FormattedValue`, raw.Values[1])
	}
	triple := parseFString(t, "f\"\"\"a\n{x}\"\"\"")
	if len(triple.Values) != 2 || fstringStr(t, triple.Values[0]) != "a\n" {
		t.Errorf("triple f-string Values = %#v, want literal a\\n then field", triple.Values)
	}
}

// TestFStringASTDebug checks the 3.8 '=' debug form: the literal prefix keeps
// the raw expression text through '=', the default conversion is repr without
// a spec, and a spec leaves conversion at -1.
func TestFStringASTDebug(t *testing.T) {
	joined := parseFString(t, `f"{x=}"`)
	if len(joined.Values) != 2 {
		t.Fatalf(`f"{x=}": Values has %d items, want 2`, len(joined.Values))
	}
	if got := fstringStr(t, joined.Values[0]); got != "x=" {
		t.Errorf(`f"{x=}": literal = %q, want %q`, got, "x=")
	}
	fv, ok := joined.Values[1].(*ast.FormattedValue)
	if !ok {
		t.Fatalf(`f"{x=}": Values[1] is %T, want *ast.FormattedValue`, joined.Values[1])
	}
	if fv.Conversion != int('r') {
		t.Errorf(`f"{x=}": Conversion = %d, want %d`, fv.Conversion, int('r'))
	}

	spaced := parseFString(t, `f"{x = }"`)
	if got := fstringStr(t, spaced.Values[0]); got != "x = " {
		t.Errorf(`f"{x = }": literal = %q, want %q`, got, "x = ")
	}

	withSpec := parseFString(t, `f"{x=:>10}"`)
	sfv, ok := withSpec.Values[1].(*ast.FormattedValue)
	if !ok {
		t.Fatalf(`f"{x=:>10}": Values[1] is %T, want *ast.FormattedValue`, withSpec.Values[1])
	}
	if sfv.Conversion != -1 {
		t.Errorf(`f"{x=:>10}": Conversion = %d, want -1`, sfv.Conversion)
	}
	if sfv.FormatSpec == nil {
		t.Errorf(`f"{x=:>10}": FormatSpec is nil, want JoinedStr`)
	}
}

// TestFStringASTConcat checks PEP 498's implicit concatenation of f-strings
// with plain string literals and other f-strings.
func TestFStringASTConcat(t *testing.T) {
	joined := parseFString(t, `f"a{x}" "b"`)
	if len(joined.Values) != 3 {
		t.Fatalf("f-string + string: Values has %d items, want 3", len(joined.Values))
	}
	if got := fstringStr(t, joined.Values[0]); got != "a" {
		t.Errorf("Values[0] = %q, want a", got)
	}
	if _, ok := joined.Values[1].(*ast.FormattedValue); !ok {
		t.Errorf("Values[1] is %T, want *ast.FormattedValue", joined.Values[1])
	}
	if got := fstringStr(t, joined.Values[2]); got != "b" {
		t.Errorf("Values[2] = %q, want b", got)
	}

	two := parseFString(t, `f"{x}" f"{y}"`)
	if len(two.Values) != 2 {
		t.Fatalf("f-string + f-string: Values has %d items, want 2", len(two.Values))
	}
	for i, want := range []string{"x", "y"} {
		fv, ok := two.Values[i].(*ast.FormattedValue)
		if !ok {
			t.Fatalf("Values[%d] is %T, want *ast.FormattedValue", i, two.Values[i])
		}
		name, ok := fv.Value.(*ast.Name)
		if !ok || string(name.Id) != want {
			t.Errorf("Values[%d].Value = %#v, want Name(%s)", i, fv.Value, want)
		}
	}
}

// TestFStringWalkAndDump checks that Walk descends into JoinedStr values,
// FormattedValue.Value and FormattedValue.FormatSpec, and that Dump names the
// format_spec field like CPython.
func TestFStringWalkAndDump(t *testing.T) {
	joined := parseFString(t, `f"a{x!r:>{w}}"`)
	seenTypes := map[string]bool{}
	seenNames := map[string]bool{}
	var dumps []string
	ast.Walk(joined, func(node ast.Ast) bool {
		seenTypes[ast.Dump(node)] = true
		dumps = append(dumps, ast.Dump(node))
		if name, ok := node.(*ast.Name); ok {
			seenNames[string(name.Id)] = true
		}
		return true
	})
	if !seenNames["x"] || !seenNames["w"] {
		t.Errorf("Walk saw names %v, want x and w", seenNames)
	}
	joinedDump := strings.Join(dumps, "\n")
	for _, want := range []string{"JoinedStr(", "FormattedValue(", "format_spec="} {
		if !strings.Contains(joinedDump, want) {
			t.Errorf("Dump output missing %q:\n%s", want, joinedDump)
		}
	}
	if len(seenTypes) == 0 {
		t.Error("Walk visited no nodes")
	}
}
