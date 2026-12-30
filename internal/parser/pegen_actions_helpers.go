// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file is the Go counterpart of the helper half of CPython 3.15's
// Parser/action_helpers.c for the actions of Grammar/python.gram.  The
// action dispatcher and the per-rule actions pass their bindings as []any
// because every python.gram rule type maps to Go's any in package parser;
// the helpers here decode tokens, normalise binding values and build the
// same ast nodes the goyacc actions build.

import (
	"bytes"
	"fmt"
	"strings"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/internal/pegenrt"
	"github.com/go-python/gpython/internal/pytypes"
)

// actPos returns the ast position of the alternative currently being
// reduced: pegen's EXTRA start_lineno and start_col_offset.  pegenrt's
// columns are 1-based while ast's ColOffset is 0-based.
func actPos(p *pegenrt.Parser) ast.Pos {
	sp := p.AltSpan()
	line := sp.StartLine
	if line == 0 {
		line = 1
	}
	col := sp.StartCol - 1
	if col < 0 {
		col = 0
	}
	return ast.Pos{Lineno: line, ColOffset: col}
}

// actTokenPos converts a pegen token's start position to ast.Pos.
func actTokenPos(tok pegenrt.Token) ast.Pos {
	line := tok.Line
	if line == 0 {
		line = 1
	}
	col := tok.Col - 1
	if col < 0 {
		col = 0
	}
	return ast.Pos{Lineno: line, ColOffset: col}
}

// actArg returns binding i or nil when it is missing.
func actArg(args []any, i int) any {
	if i < 0 || i >= len(args) {
		return nil
	}
	return args[i]
}

// actToken returns binding i as a pegen token, or the zero token.
func actToken(args []any, i int) pegenrt.Token {
	if tok, ok := actArg(args, i).(pegenrt.Token); ok {
		return tok
	}
	return pegenrt.Token{}
}

// actTokenPresent reports whether a bound token is not the zero token.
func actTokenPresent(tok pegenrt.Token) bool {
	return tok.Kind != "" || tok.Text != ""
}

// actOptToken returns an optional token binding and whether it is present.
func actOptToken(args []any, i int) (pegenrt.Token, bool) {
	tok := actToken(args, i)
	return tok, actTokenPresent(tok)
}

// actOptExpr returns an optional expression binding, where absent is either
// nil or the zero token.
func actOptExpr(v any) ast.Expr {
	if v == nil {
		return nil
	}
	if tok, ok := v.(pegenrt.Token); ok && !actTokenPresent(tok) {
		return nil
	}
	return actExpr(v)
}

// actExpr normalises an expression binding.  Default actions in the
// generated parser pass token bindings through (atom: NAME, NUMBER and
// dotted_name: NAME have no action in python.gram), so a NAME, NUMBER or
// STRING token is turned into the ast node CPython's generated parser builds
// with _PyPegen_name_token/_PyPegen_number_token.
func actExpr(v any) ast.Expr {
	switch x := v.(type) {
	case nil:
		return nil
	case ast.Expr:
		return x
	case pegenrt.Token:
		return actExprFromToken(x)
	}
	return nil
}

// actExprFromToken converts a NAME, NUMBER or STRING token passed through a
// default action into its ast expression node.
func actExprFromToken(tok pegenrt.Token) ast.Expr {
	pos := actTokenPos(tok)
	switch tok.Kind {
	case "NAME":
		if !actTokenPresent(tok) {
			return nil
		}
		return &ast.Name{ExprBase: ast.ExprBase{Pos: pos}, Id: ast.Identifier(tok.Text), Ctx: ast.Load}
	case "NUMBER":
		if !actTokenPresent(tok) {
			return nil
		}
		return &ast.Num{ExprBase: ast.ExprBase{Pos: pos}, N: actNumberValue(tok.Text)}
	case "STRING":
		if !actTokenPresent(tok) {
			return nil
		}
		return actStringExpr(tok)
	}
	return nil
}

// actNumberValue parses a valid numeric literal exactly as the goyacc lexer
// does.  The hand-written scanner has already validated the literal.
func actNumberValue(lit string) pytypes.Object {
	return new(yyLex).numberValue(lit)
}

// actStringExpr decodes a STRING token's raw spelling into an ast.Str or
// ast.Bytes node, mirroring the goyacc lexer's readString and
// stringAstNode.
func actStringExpr(tok pegenrt.Token) ast.Expr {
	text := tok.Text
	prefixLen := 0
	for prefixLen < len(text) && isASCIILetter(text[prefixLen]) {
		prefixLen++
	}
	prefix := text[:prefixLen]
	body := text[prefixLen:]
	raw := strings.ContainsAny(prefix, "rR")
	bytesStr := strings.ContainsAny(prefix, "bB")
	quote := ""
	switch {
	case strings.HasPrefix(body, `"""`):
		quote = `"""`
	case strings.HasPrefix(body, `'''`):
		quote = `'''`
	case strings.HasPrefix(body, `"`):
		quote = `"`
	case strings.HasPrefix(body, `'`):
		quote = `'`
	}
	content := body
	if quote != "" && len(body) >= 2*len(quote) && strings.HasSuffix(body, quote) {
		content = body[len(quote) : len(body)-len(quote)]
	}
	buf := bytes.NewBufferString(content)
	var err error
	if !raw {
		buf, err = DecodeEscape(buf, bytesStr)
		if err != nil {
			return &ast.Str{ExprBase: ast.ExprBase{Pos: actTokenPos(tok)}, S: pytypes.String(content)}
		}
	}
	if bytesStr {
		return &ast.Bytes{ExprBase: ast.ExprBase{Pos: actTokenPos(tok)}, S: pytypes.Bytes(buf.Bytes())}
	}
	return &ast.Str{ExprBase: ast.ExprBase{Pos: actTokenPos(tok)}, S: pytypes.String(buf.String())}
}

// isASCIILetter reports whether b is an ASCII letter (a string prefix byte).
func isASCIILetter(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// actExprs normalises a sequence binding into a slice of expressions.  It
// accepts a typed []ast.Expr, the generated loops' []any, a single expression
// or a token.
func actExprs(v any) []ast.Expr {
	switch x := v.(type) {
	case nil:
		return nil
	case []ast.Expr:
		return x
	case []any:
		out := make([]ast.Expr, 0, len(x))
		for _, e := range x {
			if ee := actExpr(e); ee != nil {
				out = append(out, ee)
			}
		}
		return out
	case ast.Expr:
		return []ast.Expr{x}
	case pegenrt.Token:
		if e := actExpr(x); e != nil {
			return []ast.Expr{e}
		}
	}
	return nil
}

// actExprList returns a required expression-list binding.
func actExprList(v any) []ast.Expr {
	out := actExprs(v)
	if out == nil {
		out = []ast.Expr{}
	}
	return out
}

// actStmts normalises a statement-sequence binding, flattening the nested
// sequences the grammar's statement rule produces (asdl_stmt_seq* of
// asdl_stmt_seq*).
func actStmts(v any) []ast.Stmt {
	var out []ast.Stmt
	var walk func(any)
	walk = func(x any) {
		switch s := x.(type) {
		case nil:
		case ast.Stmt:
			out = append(out, s)
		case []ast.Stmt:
			out = append(out, s...)
		case []any:
			for _, e := range s {
				walk(e)
			}
		}
	}
	walk(v)
	if out == nil {
		out = []ast.Stmt{}
	}
	return out
}

// actStmt returns a single statement binding.
func actStmt(v any) ast.Stmt {
	if s, ok := v.(ast.Stmt); ok {
		return s
	}
	return nil
}

// actOptStmts returns an optional statement-sequence binding.
func actOptStmts(v any) []ast.Stmt {
	if v == nil {
		return nil
	}
	out := actStmts(v)
	if len(out) == 0 {
		return nil
	}
	return out
}

// actNameID extracts an identifier from a token, an ast.Name or a string.
func actNameID(v any) ast.Identifier {
	switch x := v.(type) {
	case pegenrt.Token:
		return ast.Identifier(x.Text)
	case *ast.Name:
		if x != nil {
			return x.Id
		}
	case string:
		return ast.Identifier(x)
	case ast.Identifier:
		return x
	}
	return ""
}

// actSetCtx returns expr with the expression context ctx, rebuilding the
// nodes CPython's _PyPegen_set_expr_context rebuilds.  The copies inherit the
// original nodes' recorded end positions so an error range still covers the
// whole expression.
func actSetCtx(p *pegenrt.Parser, expr ast.Expr, ctx ast.ExprContext) ast.Expr {
	if expr == nil {
		return nil
	}
	switch x := expr.(type) {
	case *ast.Name:
		n := *x
		n.Ctx = ctx
		actCopyNodeEnd(p, expr, &n)
		return &n
	case *ast.Tuple:
		n := *x
		n.Ctx = ctx
		elts := make([]ast.Expr, len(x.Elts))
		for i, e := range x.Elts {
			elts[i] = actSetCtx(p, e, ctx)
		}
		n.Elts = elts
		actCopyNodeEnd(p, expr, &n)
		return &n
	case *ast.List:
		n := *x
		n.Ctx = ctx
		elts := make([]ast.Expr, len(x.Elts))
		for i, e := range x.Elts {
			elts[i] = actSetCtx(p, e, ctx)
		}
		n.Elts = elts
		actCopyNodeEnd(p, expr, &n)
		return &n
	case *ast.Subscript:
		n := *x
		n.Ctx = ctx
		actCopyNodeEnd(p, expr, &n)
		return &n
	case *ast.Attribute:
		n := *x
		n.Ctx = ctx
		actCopyNodeEnd(p, expr, &n)
		return &n
	case *ast.Starred:
		n := *x
		n.Ctx = ctx
		n.Value = actSetCtx(p, x.Value, ctx)
		actCopyNodeEnd(p, expr, &n)
		return &n
	}
	return expr
}

// actCopyNodeEnd copies the recorded end position from old to new so a copied
// AST node keeps the range of the node it replaces.
func actCopyNodeEnd(p *pegenrt.Parser, old ast.Expr, new ast.Expr) {
	if end, ok := p.NodeEnd(old); ok {
		p.NoteNodeEnd(new, end)
	}
}

// actTokenExprP converts a token binding to an AST expression and records the
// token's end position for later error ranges.
func actTokenExprP(p *pegenrt.Parser, tok pegenrt.Token) ast.Expr {
	e := actExprFromToken(tok)
	if e != nil {
		if _, end, has := p.TokenRange(tok); has {
			p.NoteNodeEnd(e, end)
		}
	}
	return e
}

// actExprP is actExpr, recording a token-derived node's span on p.
func actExprP(p *pegenrt.Parser, v any) ast.Expr {
	if tok, ok := v.(pegenrt.Token); ok {
		return actTokenExprP(p, tok)
	}
	return actExpr(v)
}

// actExprsP is actExprs with actExprP's span recording for token elements.
func actExprsP(p *pegenrt.Parser, v any) []ast.Expr {
	switch x := v.(type) {
	case nil:
		return nil
	case []ast.Expr:
		return x
	case []any:
		out := make([]ast.Expr, 0, len(x))
		for _, e := range x {
			if ee := actExprP(p, e); ee != nil {
				out = append(out, ee)
			}
		}
		return out
	case ast.Expr:
		return []ast.Expr{x}
	case pegenrt.Token:
		if e := actTokenExprP(p, x); e != nil {
			return []ast.Expr{e}
		}
	}
	return nil
}

// actExprListP is actExprList with actExprP's span recording.
func actExprListP(p *pegenrt.Parser, v any) []ast.Expr {
	out := actExprsP(p, v)
	if out == nil {
		out = []ast.Expr{}
	}
	return out
}

// actNameDefaultPair is the Go counterpart of CPython's NameDefaultPair.
type actNameDefaultPair struct {
	arg *ast.Arg
	def ast.Expr
}

// actSlashWithDefault is the Go counterpart of CPython's SlashWithDefault.
type actSlashWithDefault struct {
	plain []*ast.Arg
	pairs []*actNameDefaultPair
}

// actStarEtc is the Go counterpart of CPython's StarEtc.
type actStarEtc struct {
	vararg *ast.Arg
	kwonly []*actNameDefaultPair
	kwarg  *ast.Arg
}

// actCmpopExprPair is the Go counterpart of CPython's CmpopExprPair.
type actCmpopExprPair struct {
	op   ast.CmpOp
	expr ast.Expr
}

// actKeyValuePair is the Go counterpart of CPython's KeyValuePair.
type actKeyValuePair struct {
	key   ast.Expr
	value ast.Expr
}

// actKeywordOrStarred is the Go counterpart of CPython's KeywordOrStarred.
type actKeywordOrStarred struct {
	isKeyword bool
	keyword   *ast.Keyword
	starred   ast.Expr
}

// actArgNode returns a binding as an *ast.Arg.
func actArgNode(v any) *ast.Arg {
	if a, ok := v.(*ast.Arg); ok {
		return a
	}
	return nil
}

// actArgNodes normalises an arg list binding.
func actArgNodes(v any) []*ast.Arg {
	switch x := v.(type) {
	case nil:
		return nil
	case []*ast.Arg:
		return x
	case []any:
		out := make([]*ast.Arg, 0, len(x))
		for _, e := range x {
			if a := actArgNode(e); a != nil {
				out = append(out, a)
			}
		}
		return out
	case *ast.Arg:
		return []*ast.Arg{x}
	}
	return nil
}

// actNameDefaultPairs normalises a name/default pair list binding.
func actNameDefaultPairs(v any) []*actNameDefaultPair {
	switch x := v.(type) {
	case nil:
		return nil
	case []*actNameDefaultPair:
		return x
	case []any:
		out := make([]*actNameDefaultPair, 0, len(x))
		for _, e := range x {
			if p, ok := e.(*actNameDefaultPair); ok && p != nil {
				out = append(out, p)
			}
		}
		return out
	case *actNameDefaultPair:
		return []*actNameDefaultPair{x}
	}
	return nil
}

// actSlashWithDefaultVal normalises a slash_with_default binding.
func actSlashWithDefaultVal(v any) *actSlashWithDefault {
	if s, ok := v.(*actSlashWithDefault); ok {
		return s
	}
	return nil
}

// actStarEtcVal normalises a star_etc binding.
func actStarEtcVal(v any) *actStarEtc {
	if s, ok := v.(*actStarEtc); ok {
		return s
	}
	return nil
}

// actPairList normalises a cmp_op pair list binding.
func actPairList(v any) []*actCmpopExprPair {
	var out []*actCmpopExprPair
	switch x := v.(type) {
	case []*actCmpopExprPair:
		return x
	case []any:
		for _, e := range x {
			if p, ok := e.(*actCmpopExprPair); ok && p != nil {
				out = append(out, p)
			}
		}
	}
	return out
}

// actKVList normalises a KeyValuePair list binding.
func actKVList(v any) []*actKeyValuePair {
	var out []*actKeyValuePair
	switch x := v.(type) {
	case []*actKeyValuePair:
		return x
	case []any:
		for _, e := range x {
			if p, ok := e.(*actKeyValuePair); ok && p != nil {
				out = append(out, p)
			}
		}
	}
	return out
}

// actKeywordOrStarredList normalises a KeywordOrStarred list binding.
func actKeywordOrStarredList(v any) []*actKeywordOrStarred {
	var out []*actKeywordOrStarred
	switch x := v.(type) {
	case []*actKeywordOrStarred:
		return x
	case []any:
		for _, e := range x {
			if p, ok := e.(*actKeywordOrStarred); ok && p != nil {
				out = append(out, p)
			}
		}
	}
	return out
}

// actSeqInsertInFront is _PyPegen_seq_insert_in_front for []any bindings.
func actSeqInsertInFront(a any, seq any) []any {
	out := []any{a}
	out = append(out, actSequence(seq)...)
	return out
}

// actSeqAppendToEnd is _PyPegen_seq_append_to_end.
func actSeqAppendToEnd(seq any, a any) []any {
	out := actSequence(seq)
	out = append(out, a)
	return out
}

// actSingleton returns a one-element []any sequence.
func actSingleton(a any) []any {
	return []any{a}
}

// actSequence returns v as []any.
func actSequence(v any) []any {
	switch s := v.(type) {
	case nil:
		return nil
	case []any:
		return s
	case []ast.Expr:
		out := make([]any, len(s))
		for i, e := range s {
			out[i] = e
		}
		return out
	case []ast.Stmt:
		out := make([]any, len(s))
		for i, e := range s {
			out[i] = e
		}
		return out
	case []*ast.Alias:
		out := make([]any, len(s))
		for i, e := range s {
			out[i] = e
		}
		return out
	case []*ast.Arg:
		out := make([]any, len(s))
		for i, e := range s {
			out[i] = e
		}
		return out
	default:
		return []any{v}
	}
}

// actJoinSequences concatenates two generic sequence bindings.
func actJoinSequences(a, b any) []any {
	return append(actSequence(a), actSequence(b)...)
}

// actNameDefaultPairNew is _PyPegen_name_default_pair; type comments are
// not represented by the ast package, so tc is ignored.
func actNameDefaultPairNew(arg any, def any) *actNameDefaultPair {
	return &actNameDefaultPair{arg: actArgNode(arg), def: actOptExpr(def)}
}

// actSlashWithDefaultNew is _PyPegen_slash_with_default.
func actSlashWithDefaultNew(plain any, pairs any) *actSlashWithDefault {
	return &actSlashWithDefault{plain: actArgNodes(plain), pairs: actNameDefaultPairs(pairs)}
}

// actStarEtcNew is _PyPegen_star_etc.
func actStarEtcNew(vararg any, kwonly any, kwarg any) *actStarEtc {
	return &actStarEtc{vararg: actArgNode(vararg), kwonly: actNameDefaultPairs(kwonly), kwarg: actArgNode(kwarg)}
}

// actEmptyArguments is _PyPegen_empty_arguments.
func actEmptyArguments() *ast.Arguments {
	return &ast.Arguments{}
}

// actMakeArguments is _PyPegen_make_arguments.
func actMakeArguments(p *pegenrt.Parser, slashNoDefault any, slashWithDefault any, plainNames any, namesWithDefault any, starAny any) *ast.Arguments {
	args := &ast.Arguments{Pos: actPos(p)}

	var posonly []*ast.Arg
	if slashNoDefault != nil {
		if v, ok := slashNoDefault.([]any); !ok || len(v) > 0 {
			posonly = actArgNodes(slashNoDefault)
		}
	} else if sw := actSlashWithDefaultVal(slashWithDefault); sw != nil {
		posonly = append(posonly, sw.plain...)
		for _, pair := range sw.pairs {
			posonly = append(posonly, pair.arg)
		}
	}
	if len(posonly) == 0 {
		posonly = nil
	}

	plain := actArgNodes(plainNames)
	pairs := actNameDefaultPairs(namesWithDefault)
	var posargs []*ast.Arg
	posargs = append(posargs, plain...)
	for _, pair := range pairs {
		posargs = append(posargs, pair.arg)
	}
	var defaults []ast.Expr
	if sw := actSlashWithDefaultVal(slashWithDefault); sw != nil {
		for _, pair := range sw.pairs {
			if pair.def != nil {
				defaults = append(defaults, pair.def)
			}
		}
	}
	for _, pair := range pairs {
		if pair.def != nil {
			defaults = append(defaults, pair.def)
		}
	}

	star := actStarEtcVal(starAny)
	var vararg *ast.Arg
	var kwarg *ast.Arg
	var kwonly []*ast.Arg
	var kwdefaults []ast.Expr
	if star != nil {
		vararg = star.vararg
		kwarg = star.kwarg
		for _, pair := range star.kwonly {
			kwonly = append(kwonly, pair.arg)
			kwdefaults = append(kwdefaults, pair.def)
		}
	}

	args.Posonlyargs = posonly
	args.Args = posargs
	args.Vararg = vararg
	args.Kwonlyargs = kwonly
	args.KwDefaults = kwdefaults
	args.Kwarg = kwarg
	args.Defaults = defaults
	return args
}

// actJoinStrings is _PyPegen_concatenate_strings for the ast package's Str
// and Bytes literals; a single string is returned unchanged.
func actJoinStrings(p *pegenrt.Parser, exprs []ast.Expr, pos ast.Pos) ast.Expr {
	if len(exprs) == 0 {
		return nil
	}
	// Bytes literals concatenate only with bytes literals.
	bytesFound := false
	unicodeFound := false
	fstringFound := false
	for _, e := range exprs {
		switch e.(type) {
		case *ast.Bytes:
			bytesFound = true
		case *ast.Str:
			unicodeFound = true
		case *ast.JoinedStr:
			fstringFound = true
		default:
			fstringFound = true
		}
	}
	if (unicodeFound || fstringFound) && bytesFound {
		actRaiseSyntaxError(p, "cannot mix bytes and nonbytes literals")
		return nil
	}
	if bytesFound {
		var buf []byte
		for _, e := range exprs {
			if b, ok := e.(*ast.Bytes); ok {
				buf = append(buf, b.S...)
			}
		}
		return &ast.Bytes{ExprBase: ast.ExprBase{Pos: pos}, S: pytypes.Bytes(buf)}
	}
	if !fstringFound && len(exprs) == 1 {
		return exprs[0]
	}
	if !fstringFound {
		// Adjacent non-f-string literals fold into one Str, with the
		// position of the first literal, matching joinStringExpr.
		var sb strings.Builder
		for _, e := range exprs {
			if s, ok := e.(*ast.Str); ok {
				sb.WriteString(string(s.S))
			}
		}
		return &ast.Str{ExprBase: ast.ExprBase{Pos: pos}, S: pytypes.String(sb.String())}
	}
	// Flatten JoinedStr values and fold adjacent constants.
	var flat []ast.Expr
	for _, e := range exprs {
		if js, ok := e.(*ast.JoinedStr); ok {
			flat = append(flat, js.Values...)
			continue
		}
		flat = append(flat, e)
	}
	var folded []ast.Expr
	for _, e := range flat {
		if s, ok := e.(*ast.Str); ok {
			if len(folded) > 0 {
				if last, ok := folded[len(folded)-1].(*ast.Str); ok {
					folded[len(folded)-1] = &ast.Str{ExprBase: last.ExprBase, S: last.S + s.S}
					continue
				}
			}
		}
		folded = append(folded, e)
	}
	return &ast.JoinedStr{ExprBase: ast.ExprBase{Pos: pos}, Values: folded}
}

// actResultTokenWithMetadata is CPython's ResultTokenWithMetadata: a token
// result plus its source metadata used by the f-string conversion and
// format-spec actions, and the delimiter token itself so the debug '='
// action can find the end of the debug literal.
type actResultTokenWithMetadata struct {
	result   any
	metadata string
	// token is the delimiter token that carried the metadata: the '!' of a
	// conversion or the ':' of a format specification.
	token pegenrt.Token
	// debugText is the scanner's debug expression metadata on token (the
	// raw source between '{' and the delimiter with comments stripped).
	debugText string
}

// actFStringConversion is _PyPegen_check_fstring_conversion.  CPython 3.15
// requires the conversion NAME to be adjacent to the '!' (in the same line,
// starting at its end column) and to be a single s, r or a; the errors use
// the '!' to NAME range and the NAME token's location.  The message prefix is
// CPython's "%c-string", where the letter is the enclosing literal's kind:
// t-string for a conversion inside a t-string.
func actFStringConversion(p *pegenrt.Parser, convToken pegenrt.Token, convName pegenrt.Token) *actResultTokenWithMetadata {
	kind := "f"
	if convToken.StringPrefix == "t" {
		kind = "t"
	}
	convStart := convToken.Col - 1
	convEnd := convStart + len(convToken.Text)
	nameStart := convName.Col - 1
	if convToken.Line != convName.Line || convEnd != nameStart {
		actRaiseSyntaxErrorRange(p, convToken, convName,
			kind+"-string: conversion type must come right after the exclamation mark")
		return nil
	}
	id := convName.Text
	if len(id) != 1 || !strings.ContainsRune("sra", rune(id[0])) {
		actRaiseSyntaxErrorAt(p, convName,
			kind+"-string: invalid conversion character "+actPythonReprString(id)+": expected 's', 'r', or 'a'")
		return nil
	}
	return &actResultTokenWithMetadata{
		result:    &ast.Name{ExprBase: ast.ExprBase{Pos: actTokenPos(convName)}, Id: ast.Identifier(id), Ctx: ast.Load},
		metadata:  convToken.Text,
		token:     convToken,
		debugText: convToken.Metadata,
	}
}

// actPythonReprString renders a short identifier as CPython's %R does in the
// conversion error message (quoted with single quotes and backslashes
// escaped).
func actPythonReprString(s string) string {
	if !strings.ContainsAny(s, "'\\") {
		return "'" + s + "'"
	}
	escaped := strings.ReplaceAll(s, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "'", "\\'")
	return "'" + escaped + "'"
}

// actSetupFullFormatSpec is _PyPegen_setup_full_format_spec.
func actSetupFullFormatSpec(p *pegenrt.Parser, colon pegenrt.Token, spec []ast.Expr, pos ast.Pos) *actResultTokenWithMetadata {
	if spec == nil {
		return nil
	}
	filtered := make([]ast.Expr, 0, len(spec))
	for _, item := range spec {
		if s, ok := item.(*ast.Str); ok && len(s.S) == 0 {
			continue
		}
		filtered = append(filtered, item)
	}
	if len(filtered) == 0 || (len(filtered) == 1 && isConstantExpr(filtered[0])) {
		return &actResultTokenWithMetadata{
			result:    &ast.JoinedStr{ExprBase: ast.ExprBase{Pos: pos}, Values: filtered},
			metadata:  colon.Text,
			token:     colon,
			debugText: colon.Metadata,
		}
	}
	return &actResultTokenWithMetadata{
		result:    actJoinStrings(p, filtered, pos),
		metadata:  colon.Text,
		token:     colon,
		debugText: colon.Metadata,
	}
}

// isConstantExpr reports whether e is a literal constant expression.
func isConstantExpr(e ast.Expr) bool {
	switch e.(type) {
	case *ast.Num, *ast.Str, *ast.Bytes, *ast.NameConstant, *ast.Ellipsis:
		return true
	}
	return false
}

// actFormattedValue is _PyPegen_formatted_value.  The FormattedValue covers
// the whole replacement field.  When the debug '=' is present it also builds
// the debug Constant from the scanner's metadata on the delimiter token ('!',
// ':' or '}'): the raw source between '{' and the delimiter with comments
// stripped the way CPython's tokenizer strips them.  It wraps the constant and
// the FormattedValue in a JoinedStr that actJoinedStr flattens.  When a debug
// '=' is present without an explicit conversion or format spec the conversion
// defaults to 'r'.
func actFormattedValue(p *pegenrt.Parser, expression any, debug pegenrt.Token, conversion any, format any, rbrace pegenrt.Token, pos ast.Pos) ast.Expr {
	conv := -1
	var conversionMeta *actResultTokenWithMetadata
	if m, ok := conversion.(*actResultTokenWithMetadata); ok && m != nil {
		conversionMeta = m
		if name, ok := m.result.(*ast.Name); ok && len(name.Id) == 1 {
			conv = int(name.Id[0])
		}
	} else if actTokenPresent(debug) && format == nil {
		conv = int('r')
	}
	var spec ast.Expr
	var formatMeta *actResultTokenWithMetadata
	if m, ok := format.(*actResultTokenWithMetadata); ok && m != nil {
		formatMeta = m
		spec = actExpr(m.result)
	}
	formatted := &ast.FormattedValue{
		ExprBase:   ast.ExprBase{Pos: pos},
		Value:      actExpr(expression),
		Conversion: conv,
		FormatSpec: spec,
	}
	if !actTokenPresent(debug) {
		return formatted
	}
	debugText := rbrace.Metadata
	if conversionMeta != nil {
		debugText = conversionMeta.debugText
	} else if formatMeta != nil {
		debugText = formatMeta.debugText
	}
	startPos := ast.Pos{Lineno: pos.Lineno, ColOffset: pos.ColOffset + 1}
	debugConstant := &ast.Str{ExprBase: ast.ExprBase{Pos: startPos}, S: pytypes.String(debugText)}
	return &ast.JoinedStr{
		ExprBase: ast.ExprBase{Pos: pos},
		Values:   []ast.Expr{debugConstant, formatted},
	}
}

// actJoinedStr is _PyPegen_joined_str and _get_resized_exprs for the FSTRING_*
// token stream: it flattens the debug JoinedStr wrappers without decoding
// their literal, decodes the raw FSTRING_MIDDLE constants using the raw flag
// of the FSTRING_START token, and drops pieces that decode to the empty
// string.
func actJoinedStr(start pegenrt.Token, rawValues []ast.Expr) ast.Expr {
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
	return &ast.JoinedStr{ExprBase: ast.ExprBase{Pos: actTokenPos(start)}, Values: actFlattenJoinedValues(out)}
}

// actDecodeFStringPart is _PyPegen_decode_fstring_part: an FSTRING_MIDDLE
// constant is decoded unless the f-string is raw or the piece has no
// backslash, and a piece that is exactly "{{" or "}}" collapses to one brace.
func actDecodeFStringPart(s *ast.Str, raw bool) ast.Expr {
	text := string(s.S)
	if raw || !strings.Contains(text, "\\") {
		if text == "{{" || text == "}}" {
			text = text[:1]
		}
		return &ast.Str{ExprBase: s.ExprBase, S: pytypes.String(text)}
	}
	out, err := DecodeEscape(bytes.NewBufferString(text), false)
	if err != nil {
		// Invalid escapes are left as written; CPython reports them as
		// SyntaxWarning at parse time, which gpython does not model.
		return s
	}
	if out.Len() == 0 {
		return nil
	}
	return &ast.Str{ExprBase: s.ExprBase, S: pytypes.String(out.String())}
}

// actConstantFromToken is _PyPegen_constant_from_token: the token's bytes
// are kept verbatim as a Str constant.
func actConstantFromToken(tok pegenrt.Token) ast.Expr {
	return &ast.Str{ExprBase: ast.ExprBase{Pos: actTokenPos(tok)}, S: pytypes.String(tok.Text)}
}

// actDecodedConstantFromToken is _PyPegen_decoded_constant_from_token.  A
// raw f-string's format-spec piece keeps its backslashes; the token's Raw
// flag carries the tokenizer's raw mode to this action.
func actDecodedConstantFromToken(tok pegenrt.Token) ast.Expr {
	pos := actTokenPos(tok)
	text := tok.Text
	if text == "{{" || text == "}}" {
		text = text[:1]
	}
	if tok.Raw || !strings.Contains(text, "\\") {
		return &ast.Str{ExprBase: ast.ExprBase{Pos: pos}, S: pytypes.String(text)}
	}
	buf := bytes.NewBufferString(text)
	if out, err := DecodeEscape(buf, false); err == nil {
		return &ast.Str{ExprBase: ast.ExprBase{Pos: pos}, S: pytypes.String(out.String())}
	}
	return &ast.Str{ExprBase: ast.ExprBase{Pos: pos}, S: pytypes.String(tok.Text)}
}

// actPattern normalises a pattern binding into an ast.Pattern.
func actPattern(v any) ast.Pattern {
	if p, ok := v.(ast.Pattern); ok {
		return p
	}
	return nil
}

// actPatternList normalises a sequence of patterns from the generated parser
// ([]any), a typed slice, or a single pattern.
func actPatternList(v any) []ast.Pattern {
	switch x := v.(type) {
	case nil:
		return nil
	case []ast.Pattern:
		return x
	case []any:
		out := make([]ast.Pattern, 0, len(x))
		for _, e := range x {
			if p := actPattern(e); p != nil {
				out = append(out, p)
			}
		}
		return out
	case ast.Pattern:
		return []ast.Pattern{x}
	}
	return nil
}

// actMatchCaseList normalises the case_block+ sequence of a match statement.
func actMatchCaseList(v any) []*ast.MatchCase {
	switch x := v.(type) {
	case nil:
		return nil
	case []*ast.MatchCase:
		return x
	case []any:
		out := make([]*ast.MatchCase, 0, len(x))
		for _, e := range x {
			if k, ok := e.(*ast.MatchCase); ok && k != nil {
				out = append(out, k)
			}
		}
		return out
	case *ast.MatchCase:
		return []*ast.MatchCase{x}
	}
	return nil
}

// actKeyPatternPair is the Go counterpart of CPython's KeyPatternPair: a
// mapping or keyword pattern holds its key expression next to the pattern it
// introduces.
type actKeyPatternPair struct {
	key     ast.Expr
	pattern ast.Pattern
}

// actKeyPatternPairs normalises a list of KeyPatternPair bindings.
func actKeyPatternPairs(v any) []*actKeyPatternPair {
	switch x := v.(type) {
	case nil:
		return nil
	case []*actKeyPatternPair:
		return x
	case []any:
		out := make([]*actKeyPatternPair, 0, len(x))
		for _, e := range x {
			if p, ok := e.(*actKeyPatternPair); ok && p != nil {
				out = append(out, p)
			}
		}
		return out
	case *actKeyPatternPair:
		return []*actKeyPatternPair{x}
	}
	return nil
}

// actPatternKeys returns the key expressions of a KeyPatternPair list.
func actPatternKeys(pairs []*actKeyPatternPair) []ast.Expr {
	keys := make([]ast.Expr, 0, len(pairs))
	for _, pair := range pairs {
		if pair != nil && pair.key != nil {
			keys = append(keys, pair.key)
		}
	}
	return keys
}

// actPatternValues returns the patterns of a KeyPatternPair list.
func actPatternPatterns(pairs []*actKeyPatternPair) []ast.Pattern {
	patterns := make([]ast.Pattern, 0, len(pairs))
	for _, pair := range pairs {
		if pair != nil && pair.pattern != nil {
			patterns = append(patterns, pair.pattern)
		}
	}
	return patterns
}

// actPatternNames returns the identifier names of a KeyPatternPair list,
// mirroring CPython's _PyPegen_map_names_to_ids.
func actPatternNames(pairs []*actKeyPatternPair) []ast.Identifier {
	names := make([]ast.Identifier, 0, len(pairs))
	for _, pair := range pairs {
		if pair != nil {
			names = append(names, actNameID(pair.key))
		}
	}
	return names
}

// actTokenIsImaginary reports whether a NUMBER token spells an imaginary
// literal, which CPython's tokenizer marks with a trailing j/J.
func actTokenIsImaginary(tok pegenrt.Token) bool {
	if len(tok.Text) == 0 {
		return false
	}
	last := tok.Text[len(tok.Text)-1]
	return last == 'j' || last == 'J'
}

// actEnsureReal is _PyPegen_ensure_real: the real part of a complex literal
// must be a real NUMBER, otherwise CPython raises "real number required in
// complex literal" at the token's range.
func actEnsureReal(p *pegenrt.Parser, tok pegenrt.Token) ast.Expr {
	if actTokenIsImaginary(tok) {
		actRaiseSyntaxErrorAt(p, tok, "real number required in complex literal")
		return nil
	}
	return actTokenExprP(p, tok)
}

// actEnsureImaginary is _PyPegen_ensure_imaginary: the imaginary part of a
// complex literal must be an imaginary NUMBER, otherwise CPython raises
// "imaginary number required in complex literal" at the token's range.
func actEnsureImaginary(p *pegenrt.Parser, tok pegenrt.Token) ast.Expr {
	if !actTokenIsImaginary(tok) {
		actRaiseSyntaxErrorAt(p, tok, "imaginary number required in complex literal")
		return nil
	}
	return actTokenExprP(p, tok)
}

// actSyntaxError records a syntax error at the current alternative start.
// It is the fallback for the action layer's unsupported constructs; the
// invalid_* rules use the actRaise* helpers in pegen_errors.go instead.
func actSyntaxError(p *pegenrt.Parser, msg string) any {
	sp := p.AltSpan()
	line := sp.StartLine
	if line == 0 {
		line = 1
	}
	col := sp.StartCol
	if col == 0 {
		col = 1
	}
	p.SetError(&pegenrt.SyntaxError{
		Type:    pegenrt.SyntaxErr,
		Line:    line,
		Col:     col,
		EndLine: line,
		EndCol:  -1,
		Message: msg,
	})
	return nil
}

// actUnsupported records an error for a python.gram construct the ast
// package has no node for in this phase.
func actUnsupported(p *pegenrt.Parser, what string) any {
	return actSyntaxError(p, fmt.Sprintf("%s is not supported by the ast package yet", what))
}
