// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Pattern.sub and Pattern.subn (pattern_subx in Modules/_sre/sre.c).

package sre

import (
	"bytes"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// subFilterKind is the kind of replacement pattern_subx applies.
type subFilterKind int

const (
	subFilterLiteral subFilterKind = iota
	subFilterTemplate
	subFilterCallable
)

// isCallable reports whether obj can be called from Python.
func isCallable(obj pytypes.Object) bool {
	if obj == nil || obj == pytypes.None {
		return false
	}
	if _, ok := obj.(pytypes.I__call__); ok {
		return true
	}
	if t := obj.Type(); t != nil {
		return t.GetAttrOrNil("__call__") != nil
	}
	return false
}

// hasBackslash reports whether the string or bytes replacement contains a
// backslash character.
func hasBackslash(obj pytypes.Object) bool {
	switch v := obj.(type) {
	case pytypes.String:
		return strings.IndexByte(string(v), '\\') >= 0
	case pytypes.Bytes:
		return bytes.IndexByte([]byte(v), '\\') >= 0
	default:
		if buf, ok := obj.(sreBuffer); ok {
			return bytes.IndexByte(buf.SreBuffer(), '\\') >= 0
		}
	}
	return false
}

// replacementFilter keeps the compiled form of a replacement argument.
type replacementFilter struct {
	kind subFilterKind
	obj  pytypes.Object
	tmpl *Template
}

// prepareFilter classifies repl as a callable, a literal string/bytes or a
// compiled template, matching the filter selection in pattern_subx.
func prepareFilter(pattern *Pattern, repl pytypes.Object) (replacementFilter, error) {
	if isCallable(repl) {
		return replacementFilter{kind: subFilterCallable, obj: repl}, nil
	}
	isStringLike := false
	switch repl.(type) {
	case pytypes.String, pytypes.Bytes:
		isStringLike = true
	default:
		if _, ok := repl.(sreBuffer); ok {
			isStringLike = true
		}
	}
	if isStringLike && !hasBackslash(repl) {
		return replacementFilter{kind: subFilterLiteral, obj: repl}, nil
	}
	tmpl, err := compileTemplate(pattern, repl)
	if err != nil {
		return replacementFilter{}, err
	}
	if len(tmpl.items) == 0 {
		return replacementFilter{kind: subFilterLiteral, obj: tmpl.literal}, nil
	}
	return replacementFilter{kind: subFilterTemplate, obj: tmpl, tmpl: tmpl}, nil
}

// joinSubChunks joins the replacement chunks with an empty separator of the
// subject's type, reproducing PyUnicode_Join/PyBytes_Join type errors.
func joinSubChunks(isBytes bool, chunks []pytypes.Object) (pytypes.Object, error) {
	if isBytes {
		var out []byte
		for i, chunk := range chunks {
			switch v := chunk.(type) {
			case pytypes.Bytes:
				out = append(out, []byte(v)...)
			default:
				if buf, ok := chunk.(sreBuffer); ok {
					out = append(out, buf.SreBuffer()...)
				} else {
					return nil, pytypes.ExceptionNewf(pytypes.TypeError,
						"sequence item %d: expected a bytes-like object, %s found", i, chunk.Type().Name)
				}
			}
		}
		if out == nil {
			out = []byte{}
		}
		return pytypes.Bytes(out), nil
	}
	var b strings.Builder
	for i, chunk := range chunks {
		s, ok := chunk.(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"sequence item %d: expected str instance, %s found", i, chunk.Type().Name)
		}
		b.WriteString(string(s))
	}
	return pytypes.String(b.String()), nil
}

// patternSubx implements pattern_subx; subn selects the (result, count)
// return form.
func patternSubx(p *Pattern, repl, stringObj pytypes.Object, count int, subn bool) (pytypes.Object, error) {
	filter, err := prepareFilter(p, repl)
	if err != nil {
		return nil, err
	}
	st, err := stateInit(p, stringObj, 0, maxSsize)
	if err != nil {
		return nil, err
	}
	var chunks []pytypes.Object
	i := 0
	n := 0
	for count == 0 || n < count {
		st.reset()
		st.ptr = st.start
		status, err := st.search(p.code)
		if err != nil {
			return nil, err
		}
		if status <= 0 {
			if status == 0 {
				break
			}
			return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, "internal error in regular expression engine")
		}
		b := st.start
		e := st.ptr
		if i < b {
			chunks = append(chunks, st.getSlice(stringObj, i, b))
		}
		var item pytypes.Object
		if filter.kind != subFilterLiteral {
			matchObj, err := newMatch(p, st)
			if err != nil {
				return nil, err
			}
			if filter.kind == subFilterTemplate {
				item, err = expandTemplate(filter.tmpl, matchObj)
			} else {
				item, err = pytypes.Call(filter.obj, pytypes.Tuple{matchObj}, pytypes.StringDict{})
			}
			if err != nil {
				return nil, err
			}
		} else {
			item = filter.obj
		}
		if item != pytypes.None {
			chunks = append(chunks, item)
		}
		i = e
		n++
		st.mustAdvance = st.ptr == st.start
		st.start = st.ptr
	}
	if i < st.endpos {
		chunks = append(chunks, st.getSlice(stringObj, i, st.endpos))
	}
	result, err := joinSubChunks(st.isBytes, chunks)
	if err != nil {
		return nil, err
	}
	if subn {
		return pytypes.Tuple{result, pytypes.Int(n)}, nil
	}
	return result, nil
}

// parseSubArgs parses (repl, string, count=0).
func parseSubArgs(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, pytypes.Object, int, error) {
	vals, err := parseClinic(name, args, kwargs, []clinicArg{
		{name: "repl", required: true},
		{name: "string", required: true},
		{name: "count", def: pytypes.Int(0)},
	})
	if err != nil {
		return nil, nil, 0, err
	}
	count, err := parseIndex(vals[2], "count")
	if err != nil {
		return nil, nil, 0, err
	}
	return vals[0], vals[1], count, nil
}

// patternSub implements Pattern.sub.
func patternSub(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	repl, stringObj, count, err := parseSubArgs("sub", args, kwargs)
	if err != nil {
		return nil, err
	}
	return patternSubx(self.(*Pattern), repl, stringObj, count, false)
}

// patternSubn implements Pattern.subn.
func patternSubn(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	repl, stringObj, count, err := parseSubArgs("subn", args, kwargs)
	if err != nil {
		return nil, err
	}
	return patternSubx(self.(*Pattern), repl, stringObj, count, true)
}
