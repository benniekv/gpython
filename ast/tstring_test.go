// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the CPython 3.15 AST shape of PEP 750 t-strings: TemplateStr
// values, Interpolation value/str/conversion/format_spec, positions, Walk and
// Dump coverage of the new nodes.

package ast_test

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/parser"
	"github.com/go-python/gpython/internal/pytypes"
)

// parseTemplateStr parses src in eval mode and returns its expression, which a
// t-string literal makes a *ast.TemplateStr.
func parseTemplateStr(t *testing.T, src string) *ast.TemplateStr {
	t.Helper()
	mod, err := parser.ParseString(src, pytypes.EvalMode)
	if err != nil {
		t.Fatalf("ParseString(%q) failed: %v", src, err)
	}
	expr, ok := mod.(*ast.Expression)
	if !ok {
		t.Fatalf("ParseString(%q) returned %T, want *ast.Expression", src, mod)
	}
	tstr, ok := expr.Body.(*ast.TemplateStr)
	if !ok {
		t.Fatalf("ParseString(%q) body is %T, want *ast.TemplateStr", src, expr.Body)
	}
	return tstr
}

// templateStrText returns the literal string of an *ast.Str value.
func templateStrText(t *testing.T, expr ast.Expr) string {
	t.Helper()
	s, ok := expr.(*ast.Str)
	if !ok {
		t.Fatalf("value is %T, want *ast.Str", expr)
	}
	return string(s.S)
}

// checkPos checks a node position.
func checkPos(t *testing.T, label string, got ast.Pos, line, col int) {
	t.Helper()
	if got.Lineno != line || got.ColOffset != col {
		t.Errorf("%s pos = %d:%d, want %d:%d", label, got.Lineno, got.ColOffset, line, col)
	}
}

// TestTemplateStrASTPlain checks the TemplateStr/Interpolation fields and
// positions for literal text around one replacement field, matching CPython
// 3.15.2's ast.dump(include_attributes=True) column offsets.
func TestTemplateStrASTPlain(t *testing.T) {
	tstr := parseTemplateStr(t, `t"abc{x}def"`)
	if len(tstr.Values) != 3 {
		t.Fatalf("TemplateStr.Values has %d items, want 3", len(tstr.Values))
	}
	checkPos(t, "TemplateStr", tstr.Pos, 1, 0)
	if got := templateStrText(t, tstr.Values[0]); got != "abc" {
		t.Errorf("Values[0] = %q, want abc", got)
	}
	checkPos(t, "Values[0]", tstr.Values[0].(*ast.Str).Pos, 1, 2)
	interp, ok := tstr.Values[1].(*ast.Interpolation)
	if !ok {
		t.Fatalf("Values[1] is %T, want *ast.Interpolation", tstr.Values[1])
	}
	checkPos(t, "Interpolation", interp.Pos, 1, 5)
	name, ok := interp.Value.(*ast.Name)
	if !ok || string(name.Id) != "x" {
		t.Errorf("Interpolation.Value = %#v, want Name(x)", interp.Value)
	}
	checkPos(t, "Name", name.Pos, 1, 6)
	if interp.Str != "x" {
		t.Errorf("Interpolation.Str = %q, want x", interp.Str)
	}
	if interp.Conversion != -1 {
		t.Errorf("Interpolation.Conversion = %d, want -1", interp.Conversion)
	}
	if interp.FormatSpec != nil {
		t.Errorf("Interpolation.FormatSpec = %#v, want nil", interp.FormatSpec)
	}
	if got := templateStrText(t, tstr.Values[2]); got != "def" {
		t.Errorf("Values[2] = %q, want def", got)
	}
	checkPos(t, "Values[2]", tstr.Values[2].(*ast.Str).Pos, 1, 8)
}

// TestInterpolationASTConversionFormatSpec checks conversion and format_spec,
// including a nested format-spec field, against the measured CPython 3.15.2
// column offsets.
func TestInterpolationASTConversionFormatSpec(t *testing.T) {
	tstr := parseTemplateStr(t, `t"{x!r:>10}"`)
	if len(tstr.Values) != 1 {
		t.Fatalf("Values has %d items, want 1", len(tstr.Values))
	}
	interp, ok := tstr.Values[0].(*ast.Interpolation)
	if !ok {
		t.Fatalf("Values[0] is %T, want *ast.Interpolation", tstr.Values[0])
	}
	checkPos(t, "Interpolation", interp.Pos, 1, 2)
	if interp.Str != "x" {
		t.Errorf("Interpolation.Str = %q, want x", interp.Str)
	}
	if interp.Conversion != int('r') {
		t.Errorf("Interpolation.Conversion = %d, want %d", interp.Conversion, int('r'))
	}
	spec, ok := interp.FormatSpec.(*ast.JoinedStr)
	if !ok {
		t.Fatalf("FormatSpec is %T, want *ast.JoinedStr", interp.FormatSpec)
	}
	checkPos(t, "FormatSpec", spec.Pos, 1, 6)
	if len(spec.Values) != 1 || templateStrText(t, spec.Values[0]) != ">10" {
		t.Errorf("FormatSpec.Values = %#v, want one '>10' piece", spec.Values)
	}
	checkPos(t, "FormatSpec.Values[0]", spec.Values[0].(*ast.Str).Pos, 1, 7)

	nested := parseTemplateStr(t, `t"{x:>{w}}"`)
	ninterp := nested.Values[0].(*ast.Interpolation)
	nspec, ok := ninterp.FormatSpec.(*ast.JoinedStr)
	if !ok {
		t.Fatalf("nested FormatSpec is %T, want *ast.JoinedStr", ninterp.FormatSpec)
	}
	checkPos(t, "nested FormatSpec", nspec.Pos, 1, 4)
	if len(nspec.Values) != 2 {
		t.Fatalf("nested FormatSpec has %d values, want 2", len(nspec.Values))
	}
	if got := templateStrText(t, nspec.Values[0]); got != ">" {
		t.Errorf("nested spec Values[0] = %q, want >", got)
	}
	fv, ok := nspec.Values[1].(*ast.FormattedValue)
	if !ok {
		t.Fatalf("nested spec Values[1] is %T, want *ast.FormattedValue", nspec.Values[1])
	}
	checkPos(t, "nested FormattedValue", fv.Pos, 1, 6)
}

// TestInterpolationASTDebug checks the debug '=' Constant and the stripped
// Interpolation.Str for plain, spaced, newline and comment debug fields.
func TestInterpolationASTDebug(t *testing.T) {
	cases := []struct {
		src      string
		wantCons string
		wantStr  string
		wantConv int
		wantSpec bool
	}{
		{`t"{x=}"`, "x=", "x", int('r'), false},
		{`t"{ x = }"`, " x = ", " x ", int('r'), false},
		{`t"{x=!r}"`, "x=", "x", int('r'), false},
		{`t"{x = :>3}"`, "x = ", "x ", -1, true},
		{"t\"\"\"{x # c\n=}\"\"\"", "x \n=", "x \n", int('r'), false},
		{"t\"{x=\n}\"", "x=\n", "x", int('r'), false},
	}
	for _, test := range cases {
		tstr := parseTemplateStr(t, test.src)
		if len(tstr.Values) != 2 {
			t.Errorf("%q: Values has %d items, want 2", test.src, len(tstr.Values))
			continue
		}
		if got := templateStrText(t, tstr.Values[0]); got != test.wantCons {
			t.Errorf("%q: debug Constant = %q, want %q", test.src, got, test.wantCons)
		}
		interp, ok := tstr.Values[1].(*ast.Interpolation)
		if !ok {
			t.Errorf("%q: Values[1] is %T, want *ast.Interpolation", test.src, tstr.Values[1])
			continue
		}
		checkPos(t, test.src+" debug Constant", tstr.Values[0].(*ast.Str).Pos,
			1, strings.Index(test.src, "{")+1)
		if interp.Str != test.wantStr {
			t.Errorf("%q: Interpolation.Str = %q, want %q", test.src, interp.Str, test.wantStr)
		}
		if interp.Conversion != test.wantConv {
			t.Errorf("%q: Conversion = %d, want %d", test.src, interp.Conversion, test.wantConv)
		}
		if (interp.FormatSpec != nil) != test.wantSpec {
			t.Errorf("%q: FormatSpec != nil = %v, want %v", test.src, interp.FormatSpec != nil, test.wantSpec)
		}
	}
}

// TestTemplateStrASTEmptyAdjacentAndRaw checks the empty t-string, adjacent
// t-string concatenation, raw middle text, doubled braces and escapes.
func TestTemplateStrASTEmptyAdjacentAndRaw(t *testing.T) {
	empty := parseTemplateStr(t, `t""`)
	if len(empty.Values) != 0 {
		t.Errorf("empty t-string Values = %#v, want none", empty.Values)
	}
	checkPos(t, "empty TemplateStr", empty.Pos, 1, 0)

	adjacent := parseTemplateStr(t, `t"a" t"b"`)
	if len(adjacent.Values) != 1 || templateStrText(t, adjacent.Values[0]) != "ab" {
		t.Errorf("adjacent Values = %#v, want one 'ab' piece", adjacent.Values)
	}
	checkPos(t, "adjacent piece", adjacent.Values[0].(*ast.Str).Pos, 1, 2)
	checkPos(t, "adjacent TemplateStr", adjacent.Pos, 1, 0)

	raw := parseTemplateStr(t, `tr"a\n{x}"`)
	if got := templateStrText(t, raw.Values[0]); got != `a\n` {
		t.Errorf(`raw middle = %q, want a\n`, got)
	}
	decoded := parseTemplateStr(t, `t"a\n{x}"`)
	if got := templateStrText(t, decoded.Values[0]); got != "a\n" {
		t.Errorf("decoded middle = %q, want newline", got)
	}
	braces := parseTemplateStr(t, `t"a{{b}}c"`)
	if len(braces.Values) != 1 || templateStrText(t, braces.Values[0]) != "a{b}c" {
		t.Errorf("doubled braces Values = %#v, want one 'a{b}c' piece", braces.Values)
	}
}

// TestTemplateStrWalkAndDump checks that Walk descends into TemplateStr
// values, Interpolation.Value and Interpolation.FormatSpec, and that Dump
// names the fields the way CPython does.
func TestTemplateStrWalkAndDump(t *testing.T) {
	tstr := parseTemplateStr(t, `t"a{x!r:>{w}}"`)
	seenNames := map[string]bool{}
	var dumps []string
	ast.Walk(tstr, func(node ast.Ast) bool {
		dumps = append(dumps, ast.Dump(node))
		if name, ok := node.(*ast.Name); ok {
			seenNames[string(name.Id)] = true
		}
		return true
	})
	if !seenNames["x"] || !seenNames["w"] {
		t.Errorf("Walk saw names %v, want x and w", seenNames)
	}
	joined := strings.Join(dumps, "\n")
	for _, want := range []string{"TemplateStr(", "Interpolation(", "str='x'", "conversion=114", "format_spec="} {
		if !strings.Contains(joined, want) {
			t.Errorf("Dump output missing %q:\n%s", want, joined)
		}
	}
	wantDump := "TemplateStr(values=[Str(s='a'), Interpolation(value=Name(id='x', ctx=Load()), " +
		"str='x', conversion=114, format_spec=JoinedStr(values=[Str(s='>'), " +
		"FormattedValue(value=Name(id='w', ctx=Load()), conversion=-1, format_spec=None)]))])"
	if got := ast.Dump(tstr); got != wantDump {
		t.Errorf("Dump(t-string) = %q, want %q", got, wantDump)
	}
}

// TestTemplateStrNodeTypes checks the Type() of the new nodes and that they
// satisfy ast.Expr.
func TestTemplateStrNodeTypes(t *testing.T) {
	tstr := &ast.TemplateStr{}
	if tstr.Type() != ast.TemplateStrType {
		t.Errorf("TemplateStr.Type() = %v, want TemplateStrType", tstr.Type())
	}
	interp := &ast.Interpolation{}
	if interp.Type() != ast.InterpolationType {
		t.Errorf("Interpolation.Type() = %v, want InterpolationType", interp.Type())
	}
	var _ ast.Expr = tstr
	var _ ast.Expr = interp
	if got := ast.TemplateStrType.Name; got != "TemplateStr" {
		t.Errorf("TemplateStrType.Name = %q", got)
	}
	if got := ast.InterpolationType.Name; got != "Interpolation" {
		t.Errorf("InterpolationType.Name = %q", got)
	}
}

// TestInterpolationDumpGoString checks that Dump quotes the Go string helper
// for an Interpolation whose Str is empty and prints it when set.
func TestInterpolationDumpGoString(t *testing.T) {
	interp := &ast.Interpolation{
		Value:      &ast.Name{Id: "x", Ctx: ast.Load},
		Str:        "",
		Conversion: -1,
	}
	if got := ast.Dump(interp); !strings.Contains(got, "str=''") {
		t.Errorf("Dump empty Str = %q, want str=''", got)
	}
}
