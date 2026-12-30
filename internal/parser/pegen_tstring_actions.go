// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Parser actions for PEP 750 template strings (t-strings): the TemplateStr and
// Interpolation nodes, their debug '=' handling and the concatenation of
// adjacent t-strings.  This file is the t-string counterpart of the f-string
// actions in pegen_actions_helpers.go and keeps the new action code out of the
// already oversized action files.
package parser

import (
	"strings"
	"unicode"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// actInterpolation is _PyPegen_interpolation.  It builds the Interpolation
// node covering the whole replacement field, with Str set to the expression
// source text the scanner recorded on the field's delimiter token ('!', ':' or
// '}'): the metadata is taken from the conversion token when there is a
// conversion, else from the format-spec colon, else from the closing brace.
// For a debug field the trailing whitespace and '=' are stripped from Str
// while the Constant keeps the metadata verbatim.
//
// When a debug '=' is present the action returns a JoinedStr wrapper holding
// the debug Constant followed by the Interpolation, exactly as
// _PyPegen_interpolation does; actTemplateStr flattens the wrapper.  As for a
// FormattedValue, a debug field without a conversion or format spec defaults
// its conversion to 'r'.
func actInterpolation(p *pegenrt.Parser, expression any, debug pegenrt.Token, conversion any, format any, rbrace pegenrt.Token, pos ast.Pos) ast.Expr {
	conv := -1
	var conversionMeta *actResultTokenWithMetadata
	if m, ok := conversion.(*actResultTokenWithMetadata); ok && m != nil {
		conversionMeta = m
		if name, ok := m.result.(*ast.Name); ok && len(name.Id) == 1 {
			conv = int(name.Id[0])
		}
	} else if actTokenPresent(debug) && format == nil {
		// No conversion is specified, use !r for debug expressions.
		conv = int('r')
	}
	var spec ast.Expr
	var formatMeta *actResultTokenWithMetadata
	if m, ok := format.(*actResultTokenWithMetadata); ok && m != nil {
		formatMeta = m
		spec = actExpr(m.result)
	}
	metadata := rbrace.Metadata
	if conversionMeta != nil {
		metadata = conversionMeta.debugText
	} else if formatMeta != nil {
		metadata = formatMeta.debugText
	}
	strText := metadata
	if actTokenPresent(debug) {
		strText = stripInterpolationDebugExpr(metadata)
	}
	interp := &ast.Interpolation{
		ExprBase:   ast.ExprBase{Pos: pos},
		Value:      actExpr(expression),
		Str:        strText,
		Conversion: conv,
		FormatSpec: spec,
	}
	if !actTokenPresent(debug) {
		return interp
	}
	// The debug Constant sits at the character after the opening '{'.
	startPos := ast.Pos{Lineno: pos.Lineno, ColOffset: pos.ColOffset + 1}
	debugConstant := &ast.Str{ExprBase: ast.ExprBase{Pos: startPos}, S: pytypes.String(metadata)}
	return &ast.JoinedStr{
		ExprBase: ast.ExprBase{Pos: pos},
		Values:   []ast.Expr{debugConstant, interp},
	}
}

// stripInterpolationDebugExpr is _strip_interpolation_debug_expr: it discards
// whitespace and explicit line continuations after the debug '=' while
// preserving whitespace before it, then drops the '=' itself.  Unexpected
// metadata that does not end in '=' is returned unchanged.
func stripInterpolationDebugExpr(expr string) string {
	r := []rune(expr)
	n := len(r)
	for n > 0 {
		hasNewline := false
		for n > 0 {
			c := r[n-1]
			if !isInterpolationWhitespace(c) {
				break
			}
			if c == '\r' || c == '\n' {
				hasNewline = true
			}
			n--
		}
		if !hasNewline || n == 0 || r[n-1] != '\\' {
			break
		}
		n--
	}
	if n == 0 || r[n-1] != '=' {
		return expr
	}
	return string(r[:n-1])
}

// isInterpolationWhitespace reports whether c is whitespace for CPython's
// _PyUnicode_IsWhitespace, which the debug-expression stripper uses.  It adds
// the file/group/record/unit separators 0x1c..0x1f that Go's unicode.IsSpace
// does not classify as space.
func isInterpolationWhitespace(c rune) bool {
	if c >= 0x1c && c <= 0x1f {
		return true
	}
	return unicode.IsSpace(c)
}

// actTemplateStr is _PyPegen_template_str with _get_resized_exprs for the
// TSTRING_* token stream: it flattens the debug JoinedStr wrappers without
// decoding their literal, decodes the raw TSTRING_MIDDLE constants using the
// raw flag of the TSTRING_START token, drops pieces that decode to the empty
// string, and folds adjacent literal pieces into one *ast.Str.
func actTemplateStr(start pegenrt.Token, rawValues []ast.Expr) ast.Expr {
	raw := strings.ContainsAny(start.Text, "rR")
	var out []ast.Expr
	for _, v := range rawValues {
		if js, ok := v.(*ast.JoinedStr); ok {
			out = append(out, js.Values...)
			continue
		}
		if s, ok := v.(*ast.Str); ok {
			decoded := actDecodeFStringPart(s, raw)
			if decoded == nil {
				continue
			}
			out = append(out, decoded)
			continue
		}
		if actIsNil(v) {
			continue
		}
		out = append(out, v)
	}
	return &ast.TemplateStr{
		ExprBase: ast.ExprBase{Pos: actTokenPos(start)},
		Values:   actFlattenJoinedValues(out),
	}
}

// actConcatenateTStrings is _PyPegen_concatenate_tstrings: it flattens the
// values of every adjacent TemplateStr (and JoinedStr) element, drops empty
// literal pieces and folds adjacent literals into one *ast.Str keeping the
// first piece's position, then wraps the result in a TemplateStr at pos.
func actConcatenateTStrings(p *pegenrt.Parser, exprs []ast.Expr, pos ast.Pos) ast.Expr {
	var flat []ast.Expr
	for _, e := range exprs {
		switch v := e.(type) {
		case *ast.TemplateStr:
			flat = append(flat, v.Values...)
		case *ast.JoinedStr:
			flat = append(flat, v.Values...)
		default:
			flat = append(flat, e)
		}
	}
	var out []ast.Expr
	for _, e := range flat {
		if s, ok := e.(*ast.Str); ok {
			if len(s.S) == 0 {
				continue
			}
			if len(out) > 0 {
				if last, ok := out[len(out)-1].(*ast.Str); ok {
					out[len(out)-1] = &ast.Str{ExprBase: last.ExprBase, S: last.S + s.S}
					continue
				}
			}
		}
		out = append(out, e)
	}
	return &ast.TemplateStr{ExprBase: ast.ExprBase{Pos: pos}, Values: out}
}
