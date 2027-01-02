// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The re.Pattern type: the compiled regular expression object created by
// _sre.compile. It holds the SRE bytecode and the group metadata the Match
// and Scanner methods need.

package sre

import (
	"fmt"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// patternType is the re.Pattern type.
var patternType = pytypes.NewTypeInModule("Pattern", "re", "Compiled regular expression object.")

// Pattern is the compiled regular expression object.
type Pattern struct {
	pattern    pytypes.Object // source pattern (or None)
	flags      int
	groups     int
	groupIndex pytypes.StringDict // empty when there are no named groups
	indexGroup pytypes.Tuple      // nil when there are no named groups
	code       []uint32
	isBytes    int // 1 bytes, 0 str, -1 None
	ctx        pytypes.Context
}

// Type returns the Python type object.
func (p *Pattern) Type() *pytypes.Type {
	return patternType
}

// patternNew is the constructor for re.Pattern; CPython forbids direct
// instantiation of the C type.
func patternNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot create '%s' instances", "re.Pattern")
}

// setupPatternType installs the Pattern methods and attributes.
func setupPatternType() {
	patternType.New = patternNew
	patternType.Dict.Set("pattern", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return self.(*Pattern).pattern, nil
		},
		Fset: func(self, value pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
		},
		Fdel: func(self pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
		},
	})
	patternType.Dict.Set("flags", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return pytypes.Int(self.(*Pattern).flags), nil
		},
		Fset: func(self, value pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
		},
		Fdel: func(self pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
		},
	})
	patternType.Dict.Set("groups", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return pytypes.Int(self.(*Pattern).groups), nil
		},
		Fset: func(self, value pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
		},
		Fdel: func(self pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
		},
	})
	patternType.Dict.Set("groupindex", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			p := self.(*Pattern)
			if p.groupIndex.Len() == 0 {
				return pytypes.NewStringDict(), nil
			}
			return pytypes.NewMappingProxy(p.groupIndex), nil
		},
		Fset: func(self, value pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError,
				"attribute '%s' of '%s' objects is not writable", "groupindex", "re.Pattern")
		},
		Fdel: func(self pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError,
				"attribute '%s' of '%s' objects is not writable", "groupindex", "re.Pattern")
		},
	})

	patternType.Dict.Set("prefixmatch", pytypes.MustNewMethod("prefixmatch", patternPrefixmatch, 0,
		"Matches zero or more characters at the beginning of the string."))
	patternType.Dict.Set("match", pytypes.MustNewMethod("match", patternPrefixmatch, 0,
		"Matches zero or more characters at the beginning of the string."))
	patternType.Dict.Set("fullmatch", pytypes.MustNewMethod("fullmatch", patternFullmatch, 0,
		"Matches against all of the string."))
	patternType.Dict.Set("search", pytypes.MustNewMethod("search", patternSearch, 0,
		"Scan through string looking for a match, and return a corresponding match object instance."))
	patternType.Dict.Set("sub", pytypes.MustNewMethod("sub", patternSub, 0,
		"Return the string obtained by replacing the leftmost non-overlapping occurrences of pattern in string by the replacement repl."))
	patternType.Dict.Set("subn", pytypes.MustNewMethod("subn", patternSubn, 0,
		"Return the tuple (new_string, number_of_subs_made) found by replacing the leftmost non-overlapping occurrences of pattern with the replacement repl."))
	patternType.Dict.Set("findall", pytypes.MustNewMethod("findall", patternFindall, 0,
		"Return a list of all non-overlapping matches of pattern in string."))
	patternType.Dict.Set("split", pytypes.MustNewMethod("split", patternSplit, 0,
		"Split string by the occurrences of pattern."))
	patternType.Dict.Set("finditer", pytypes.MustNewMethod("finditer", patternFinditer, 0,
		"Return an iterator over all non-overlapping matches for the RE pattern in string."))
	patternType.Dict.Set("scanner", pytypes.MustNewMethod("scanner", patternScanner, 0, ""))
	patternType.Dict.Set("__copy__", pytypes.MustNewMethod("__copy__", patternCopy, 0, ""))
	patternType.Dict.Set("__deepcopy__", pytypes.MustNewMethod("__deepcopy__", patternDeepcopy, 0, ""))
	patternType.Dict.Set("__class_getitem__", pytypes.MustNewMethod("__class_getitem__",
		pytypes.GenericAliasClassGetItem, pytypes.METH_CLASS,
		"Patterns are generic over the type of string they handle (str or bytes)"))
}

// patternCopy implements Pattern.__copy__, returning self.
func patternCopy(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "__copy__", 0, 0); err != nil {
		return nil, err
	}
	return self, nil
}

// patternDeepcopy implements Pattern.__deepcopy__(memo), returning self.
func patternDeepcopy(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var memo pytypes.Object
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "O:__deepcopy__", []string{"memo"}, &memo); err != nil {
		return nil, err
	}
	return self, nil
}

// patternFlagNames lists the flags in pattern_repr order.
var patternFlagNames = []struct {
	name  string
	value int
}{
	{"re.IGNORECASE", SreFlagIgnorecase},
	{"re.LOCALE", SreFlagLocale},
	{"re.MULTILINE", SreFlagMultiline},
	{"re.DOTALL", SreFlagDotall},
	{"re.UNICODE", SreFlagUnicode},
	{"re.VERBOSE", SreFlagVerbose},
	{"re.DEBUG", SreFlagDebug},
	{"re.ASCII", SreFlagAscii},
}

// M__repr__ implements pattern_repr.
func (p *Pattern) M__repr__() (pytypes.Object, error) {
	flags := p.flags
	if p.isBytes == 0 && flags&(SreFlagLocale|SreFlagUnicode|SreFlagAscii) == SreFlagUnicode {
		flags &^= SreFlagUnicode
	}
	var names []string
	for _, f := range patternFlagNames {
		if flags&f.value != 0 {
			names = append(names, f.name)
			flags &^= f.value
		}
	}
	if flags != 0 {
		names = append(names, fmt.Sprintf("0x%x", flags))
	}
	patternRepr, err := pytypes.ReprAsString(p.pattern)
	if err != nil {
		return nil, err
	}
	if len(names) > 0 {
		return pytypes.String("re.compile(" + patternRepr + ", " + strings.Join(names, "|") + ")"), nil
	}
	return pytypes.String("re.compile(" + patternRepr + ")"), nil
}

// M__hash__ implements pattern_hash. The exact numeric value differs from
// CPython's process-randomised SipHash but equal patterns hash equally.
func (p *Pattern) M__hash__() (pytypes.Object, error) {
	hObj, err := pytypes.Hash(p.pattern)
	if err != nil {
		return nil, err
	}
	h := int64(hObj.(pytypes.Int))
	var hc uint64 = 14695981039346656037
	for _, word := range p.code {
		hb := uint64(word)
		for i := 0; i < 4; i++ {
			hc ^= (hb >> (8 * uint(i))) & 0xff
			hc *= 1099511628211
		}
	}
	h ^= int64(hc)
	h ^= int64(p.flags)
	h ^= int64(p.isBytes)
	h ^= int64(len(p.code))
	if h == -1 {
		h = -2
	}
	return pytypes.Int(h), nil
}

// patternEqual implements the equality comparison of pattern_richcompare.
func patternEqual(left, right *Pattern) (bool, error) {
	if left == right {
		return true, nil
	}
	if left.flags != right.flags || left.isBytes != right.isBytes || len(left.code) != len(right.code) {
		return false, nil
	}
	for i := range left.code {
		if left.code[i] != right.code[i] {
			return false, nil
		}
	}
	res, err := pytypes.Eq(left.pattern, right.pattern)
	if err != nil {
		return false, err
	}
	switch v := res.(type) {
	case pytypes.Bool:
		return bool(v), nil
	default:
		// RichCompareBool treats a non-bool result through truthiness.
		return pytypes.ObjectIsTrue(res)
	}
}

// M__eq__ implements Pattern equality; only another exact re.Pattern can be
// equal.
func (p *Pattern) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	r, ok := other.(*Pattern)
	if !ok || other.Type() != patternType {
		return pytypes.NotImplemented, nil
	}
	eq, err := patternEqual(p, r)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(eq), nil
}

// M__ne__ is the negation of M__eq__.
func (p *Pattern) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	r, ok := other.(*Pattern)
	if !ok || other.Type() != patternType {
		return pytypes.NotImplemented, nil
	}
	eq, err := patternEqual(p, r)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(!eq), nil
}

// parseIndex parses pos/endpos-style arguments with CPython's
// PyNumber_AsSsize_t error text.
func parseIndex(obj pytypes.Object, name string) (int, error) {
	switch v := obj.(type) {
	case pytypes.Int:
		n := int64(v)
		if int(n) != int(v) {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
				"Python int too large to convert to C ssize_t")
		}
		return int(n), nil
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	}
	// SMOKE-FIX: importing Lib/_strptime.py failed with
	// "'_ZeroSentinel' object cannot be interpreted as an integer" because
	// parseIndex only checked the Go I__index__ interface; a heap subclass of
	// int (Lib/re/__init__.py's _ZeroSentinel default for sub()/split()) is a
	// *Type whose value lives in IntVal, so pytypes.IndexInt unwraps it. A
	// genuine non-int still gets the CPython wording below.
	if t := obj.Type(); t != nil && t.IsSubtype(pytypes.IntType) {
		n, err := pytypes.IndexInt(obj)
		if err != nil {
			return 0, err
		}
		return n, nil
	}
	if _, ok := obj.(pytypes.I__index__); ok {
		n, err := pytypes.IndexInt(obj)
		if err != nil {
			return 0, err
		}
		return n, nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"'%s' object cannot be interpreted as an integer", obj.Type().Name)
}
