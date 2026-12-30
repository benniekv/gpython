// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _sre module: _sre.compile, _sre.template, the case helpers and the
// module constants, matching Modules/_sre/sre.c.

package sre

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// copyrightText is CPython's _sre.copyright constant.
const copyrightText = " SRE 2.2.2 Copyright (c) 1997-2002 by Secret Labs AB "

// sreModule is the _sre ModuleImpl registered at package init.
var sreModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{Name: "_sre"},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "__doc__", Value: pytypes.None},
		pytypes.DictItem{Key: "MAGIC", Value: pytypes.Int(SREMagic)},
		pytypes.DictItem{Key: "CODESIZE", Value: pytypes.Int(4)},
		pytypes.DictItem{Key: "MAXREPEAT", Value: pytypes.Int(maxRepeat)},
		pytypes.DictItem{Key: "MAXGROUPS", Value: pytypes.Int(maxGroups)},
		pytypes.DictItem{Key: "copyright", Value: pytypes.String(copyrightText)},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("compile", sreCompileMethod, 0,
			"compile(pattern, flags, code, groups, groupindex, indexgroup)"),
		pytypes.MustNewMethod("template", sreTemplateMethod, 0,
			"template(pattern, template, /)"),
		pytypes.MustNewMethod("getcodesize", sreGetCodeSizeMethod, 0, "getcodesize() -> int"),
		pytypes.MustNewMethod("ascii_iscased", sreAsciiIsCasedMethod, 0, "ascii_iscased(character, /) -> bool"),
		pytypes.MustNewMethod("unicode_iscased", sreUnicodeIsCasedMethod, 0, "unicode_iscased(character, /) -> bool"),
		pytypes.MustNewMethod("ascii_tolower", sreAsciiToLowerMethod, 0, "ascii_tolower(character, /) -> int"),
		pytypes.MustNewMethod("unicode_tolower", sreUnicodeToLowerMethod, 0, "unicode_tolower(character, /) -> int"),
	},
}

// mustReady readies a package Type or panics; the types are created after
// pytypes' own TypeMakeReady pass has already run.
func mustReady(t *pytypes.Type) {
	if err := t.Ready(); err != nil {
		panic(err)
	}
}

// init wires up the Go types and registers the _sre module.
func init() {
	setupPatternType()
	setupMatchType()
	setupScannerType()
	setupTemplateType()
	mustReady(patternType)
	mustReady(matchType)
	mustReady(scannerType)
	mustReady(templateType)
	pytypes.RegisterModule(sreModule)
}

// setupTemplateType marks the internal template type non-instantiable.
func setupTemplateType() {
	templateType.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot create '%s' instances", "_sre.SRE_Template")
	}
}

// moduleContext returns the Context owning the _sre module self.
func moduleContext(self pytypes.Object) pytypes.Context {
	if m, ok := self.(*pytypes.Module); ok && m != nil {
		return m.Context
	}
	return nil
}

// parseUnsignedCode converts one element of the code list to an SRE_CODE
// (uint32), reproducing the overflow checks of _sre.compile.
func parseUnsignedCode(obj pytypes.Object) (uint32, error) {
	var v int64
	switch o := obj.(type) {
	case pytypes.Int:
		v = int64(o)
	case pytypes.Bool:
		if o {
			v = 1
		}
	default:
		n, err := pytypes.MakeGoInt64(obj)
		if err != nil {
			return 0, err
		}
		v = n
	}
	if v < 0 {
		return 0, pytypes.ExceptionNewf(pytypes.OverflowError, "can't convert negative value to unsigned int")
	}
	if v >= 0 && v > int64(0xffffffff) {
		return 0, pytypes.ExceptionNewf(pytypes.OverflowError, "regular expression code size limit exceeded")
	}
	return uint32(v), nil
}

// parseCompilePattern checks the compile pattern argument and returns its
// isbytes kind (1 bytes, 0 str, -1 None).
func parseCompilePattern(obj pytypes.Object) (int, error) {
	switch obj.(type) {
	case pytypes.String:
		return 0, nil
	case pytypes.Bytes:
		return 1, nil
	default:
		if _, ok := obj.(sreBuffer); ok {
			return 1, nil
		}
	}
	if obj == pytypes.None {
		return -1, nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"expected string or bytes-like object, got '%s'", obj.Type().Name)
}

// sreCompileMethod implements _sre.compile(pattern, flags, code, groups,
// groupindex, indexgroup).
func sreCompileMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	vals, err := parseClinic("compile", args, kwargs, []clinicArg{
		{name: "pattern", required: true},
		{name: "flags", required: true},
		{name: "code", required: true},
		{name: "groups", required: true},
		{name: "groupindex", required: true},
		{name: "indexgroup", required: true},
	})
	if err != nil {
		return nil, err
	}
	patternObj, flagsObj, codeObj := vals[0], vals[1], vals[2]
	groupsObj, groupIndexObj, indexGroupObj := vals[3], vals[4], vals[5]
	flags, err := parseIndex(flagsObj, "flags")
	if err != nil {
		return nil, err
	}
	codeList, ok := codeObj.(*pytypes.List)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"compile() argument 'code' must be list, not %s", codeObj.Type().Name)
	}
	groups, err := parseIndex(groupsObj, "groups")
	if err != nil {
		return nil, err
	}
	groupIndex, ok := groupIndexObj.(pytypes.StringDict)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"compile() argument 'groupindex' must be dict, not %s", groupIndexObj.Type().Name)
	}
	indexGroup, ok := indexGroupObj.(pytypes.Tuple)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"compile() argument 'indexgroup' must be tuple, not %s", indexGroupObj.Type().Name)
	}
	isBytes, err := parseCompilePattern(patternObj)
	if err != nil {
		return nil, err
	}
	code := make([]uint32, len(codeList.Items))
	for i, item := range codeList.Items {
		value, err := parseUnsignedCode(item)
		if err != nil {
			return nil, err
		}
		code[i] = value
	}
	if !validateOuter(code, groups) {
		return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, "invalid SRE code")
	}
	p := &Pattern{
		pattern: patternObj,
		flags:   flags,
		groups:  groups,
		code:    code,
		isBytes: isBytes,
		ctx:     moduleContext(self),
	}
	if groupIndex.Len() > 0 {
		p.groupIndex = groupIndex
		if len(indexGroup) > 0 {
			p.indexGroup = indexGroup
		}
	}
	return p, nil
}

// sreTemplateMethod implements _sre.template(pattern, template, /).
func sreTemplateMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_sre.template() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "template expected 2 arguments, got %d", len(args))
	}
	return templateFromList(args[0], args[1])
}

// parseCharArg parses the positional-only int argument of the case helpers.
func parseCharArg(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (int, error) {
	if kwargs.Len() != 0 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError, "_sre.%s() takes no keyword arguments", name)
	}
	if len(args) != 1 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"_sre.%s() takes exactly one argument (%d given)", name, len(args))
	}
	return parseIndex(args[0], "character")
}

// sreGetCodeSizeMethod implements _sre.getcodesize().
func sreGetCodeSizeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_sre.getcodesize() takes no keyword arguments")
	}
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_sre.getcodesize() takes no arguments (%d given)", len(args))
	}
	return pytypes.Int(4), nil
}

// sreAsciiIsCasedMethod implements _sre.ascii_iscased(character).
func sreAsciiIsCasedMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ch, err := parseCharArg("ascii_iscased", args, kwargs)
	if err != nil {
		return nil, err
	}
	u := uint32(ch)
	return pytypes.NewBool(u < 128 && asciiIsAlnum(u) && !asciiIsDigit(u)), nil
}

// sreUnicodeIsCasedMethod implements _sre.unicode_iscased(character).
func sreUnicodeIsCasedMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ch, err := parseCharArg("unicode_iscased", args, kwargs)
	if err != nil {
		return nil, err
	}
	u := uint32(ch)
	if u > 0x10ffff {
		return pytypes.False, nil
	}
	return pytypes.NewBool(pytypes.UnicodeIsCased(rune(u))), nil
}

// sreAsciiToLowerMethod implements _sre.ascii_tolower(character).
func sreAsciiToLowerMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ch, err := parseCharArg("ascii_tolower", args, kwargs)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(int32(lowerASCII(uint32(ch)))), nil
}

// sreUnicodeToLowerMethod implements _sre.unicode_tolower(character).
func sreUnicodeToLowerMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	ch, err := parseCharArg("unicode_tolower", args, kwargs)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(int32(lowerUnicode(uint32(ch)))), nil
}
