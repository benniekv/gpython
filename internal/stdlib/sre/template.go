// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The SRE_Template object, _sre.template, template compilation through
// re._compile_template and template expansion, matching the TemplateObject
// parts of Modules/_sre/sre.c.

package sre

import (
	"strings"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
)

// templateType is _sre.SRE_Template.
var templateType = pytypes.NewTypeInModule("SRE_Template", "_sre", "")

// templateItem is one group reference and the literal that follows it.
type templateItem struct {
	index   int
	literal pytypes.Object // nil when the literal is empty
}

// Template is the compiled replacement template returned by _sre.template.
type Template struct {
	chunks  int
	literal pytypes.Object
	items   []templateItem
}

// Type returns the Python type object.
func (t *Template) Type() *pytypes.Type {
	return templateType
}

// templateFromList builds the Template from the interleaved literal/group
// list returned by re._parser.parse_template.
func templateFromList(patternObj, listObj pytypes.Object) (pytypes.Object, error) {
	list, ok := listObj.(*pytypes.List)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "template() argument 2 must be list, not %s", listObj.Type().Name)
	}
	n := len(list.Items)
	if n&1 == 0 || n < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "invalid template")
	}
	count := n / 2
	tmpl := &Template{chunks: 1 + 2*count, literal: list.Items[0]}
	tmpl.items = make([]templateItem, count)
	for i := 0; i < count; i++ {
		index, err := templateIndex(list.Items[2*i+1])
		if err != nil {
			return nil, err
		}
		if index < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "invalid template")
		}
		literal := list.Items[2*i+2]
		empty := false
		switch v := literal.(type) {
		case pytypes.String:
			empty = len(v) == 0
		case pytypes.Bytes:
			empty = len(v) == 0
		}
		if empty {
			literal = nil
			tmpl.chunks--
		}
		tmpl.items[i] = templateItem{index: index, literal: literal}
	}
	return tmpl, nil
}

// templateIndex converts one group index of a template list, matching
// _sre_template_impl's PyLong_AsSsize_t conversion ("an integer is
// required" for a non-integer).
func templateIndex(obj pytypes.Object) (int, error) {
	switch v := obj.(type) {
	case pytypes.Int:
		return int(v), nil
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	}
	if _, ok := obj.(pytypes.I__index__); ok {
		return pytypes.IndexInt(obj)
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError, "an integer is required")
}

// compileTemplate implements compile_template in sre.c: it calls the
// carried re._compile_template(pattern, template) function and requires a
// Template result.
func compileTemplate(pattern *Pattern, template pytypes.Object) (*Template, error) {
	ctx := pattern.ctx
	if ctx == nil {
		return nil, pytypes.ExceptionNewf(pytypes.SystemError, "regular expression has no context")
	}
	var modObj pytypes.Object
	if m, ok := ctx.Store().LookupSysModule("re"); ok && m != nil && m != pytypes.None {
		modObj = m
	} else {
		if err := importbootstrap.Import(ctx, "re"); err != nil {
			return nil, err
		}
		m, ok := ctx.Store().LookupSysModule("re")
		if !ok || m == nil || m == pytypes.None {
			return nil, pytypes.ExceptionNewf(pytypes.ImportError, "cannot import name '_compile_template' from 're'")
		}
		modObj = m
	}
	fn, err := pytypes.GetAttrString(modObj, "_compile_template")
	if err != nil {
		return nil, err
	}
	result, err := pytypes.Call(fn, pytypes.Tuple{pattern, template}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	tmpl, ok := result.(*Template)
	if !ok || result.Type() != templateType {
		return nil, pytypes.ExceptionNewf(pytypes.RuntimeError,
			"the result of compiling a replacement string is %s", result.Type().Name)
	}
	return tmpl, nil
}

// expandTemplate implements expand_template: it substitutes each group
// reference in the template with the match's slice and joins the pieces.
func expandTemplate(tmpl *Template, match *Match) (pytypes.Object, error) {
	if len(tmpl.items) == 0 {
		return tmpl.literal, nil
	}
	isText := false
	if _, ok := tmpl.literal.(pytypes.String); ok {
		isText = true
	}
	chunks := make([]pytypes.Object, 0, tmpl.chunks)
	chunks = append(chunks, tmpl.literal)
	for _, item := range tmpl.items {
		if item.index >= match.groups {
			return nil, pytypes.ExceptionNewf(pytypes.IndexError, "no such group")
		}
		part, err := match.getsliceByIndex(item.index, pytypes.None)
		if err != nil {
			return nil, err
		}
		if part != pytypes.None {
			chunks = append(chunks, part)
		}
		if item.literal != nil {
			chunks = append(chunks, item.literal)
		}
	}
	if isText {
		var b strings.Builder
		for _, chunk := range chunks {
			s, ok := chunk.(pytypes.String)
			if !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sequence item: expected str instance, %s found", chunk.Type().Name)
			}
			b.WriteString(string(s))
		}
		return pytypes.String(b.String()), nil
	}
	var out []byte
	for _, chunk := range chunks {
		switch v := chunk.(type) {
		case pytypes.Bytes:
			out = append(out, []byte(v)...)
		default:
			if buf, ok := chunk.(interface{ SreBuffer() []byte }); ok {
				out = append(out, buf.SreBuffer()...)
			} else {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sequence item: expected bytes-like object, %s found", chunk.Type().Name)
			}
		}
	}
	return pytypes.Bytes(out), nil
}
