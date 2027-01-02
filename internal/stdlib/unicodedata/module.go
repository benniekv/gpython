// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The unicodedata module table, the UCD type for the 3.2.0 database and the
// module-only functions block, grapheme_cluster_break, indic_conjunct_break,
// extended_pictographic, isxidstart, isxidcontinue and iter_graphemes.

package unicodedata

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// moduleDoc is CPython 3.15's unicodedata.__doc__ with the generated
// UnicodeDataVersion substituted.
var moduleDoc = "This module provides access to the Unicode Character Database which\n" +
	"defines character properties for all Unicode characters. The data in\n" +
	"this database is based on the UnicodeData.txt file version\n" +
	UnicodeDataVersion + " which is publicly available from ftp://ftp.unicode.org/.\n" +
	"\n" +
	"The module uses the same names and symbols as defined by the\n" +
	"UnicodeData File Format " + UnicodeDataVersion + "."

// ucdType is unicodedata.UCD, the PreviousDBVersion type. It is not
// instantiable from Python; the module provides the ucd_3_2_0 instance.
var ucdType = pytypes.NewTypeInModule("UCD", "unicodedata",
	"unicodedata.UCD database version 3.2.0")

// UCD is an instance of the previous-version database (ucd_3_2_0).
type UCD struct{}

// Type returns unicodedata.UCD.
func (u *UCD) Type() *pytypes.Type { return ucdType }

// blockMethod implements block(chr).
func blockMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "block", args, kwargs)
	if err != nil {
		return nil, err
	}
	lo, hi := 0, len(Blocks)-1
	for lo <= hi {
		mid := (lo + hi) / 2
		blk := Blocks[mid]
		if int(code) < blk.Start {
			hi = mid - 1
		} else if int(code) > blk.End {
			lo = mid + 1
		} else {
			return pytypes.String(BlockNames[blk.Name]), nil
		}
	}
	return pytypes.String("No_Block"), nil
}

// graphemeClusterBreakMethod implements grapheme_cluster_break(chr).
func graphemeClusterBreakMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "grapheme_cluster_break", args, kwargs)
	if err != nil {
		return nil, err
	}
	index := int(getRecord(int(code)).GraphemeBreak)
	return pytypes.String(GraphemeBreakNames[index]), nil
}

// indicConjunctBreakMethod implements indic_conjunct_break(chr).
func indicConjunctBreakMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "indic_conjunct_break", args, kwargs)
	if err != nil {
		return nil, err
	}
	index := int(getRecord(int(code)).IndicConjunctBreak)
	return pytypes.String(IndicConjunctBreakNames[index]), nil
}

// extendedPictographicMethod implements extended_pictographic(chr).
func extendedPictographicMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "extended_pictographic", args, kwargs)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(getRecord(int(code)).ExtPict != 0), nil
}

// xidFlag returns whether code has the given XID type flag.
func xidFlag(code rune, mask uint32) bool {
	if code < 0 || code >= 0x110000 {
		return false
	}
	return getTypeRecord(int(code)).Flags&mask != 0
}

// isXidStartMethod implements isxidstart(chr).
func isXidStartMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "isxidstart", args, kwargs)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(xidFlag(code, xidStartMask)), nil
}

// isXidContinueMethod implements isxidcontinue(chr).
func isXidContinueMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "isxidcontinue", args, kwargs)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(xidFlag(code, xidContinueMask)), nil
}

// iterGraphemesMethod implements iter_graphemes(unistr, start=0, end=maxsize).
func iterGraphemesMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noKeywords(self, "iter_graphemes", kwargs); err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"iter_graphemes expected at least 1 argument, got 0")
	}
	if len(args) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"iter_graphemes expected at most 3 arguments, got %d", len(args))
	}
	text, err := stringArg("iter_graphemes", 1, args[0])
	if err != nil {
		return nil, err
	}
	runes := []rune(text)
	start := 0
	end := len(runes)
	if len(args) >= 2 {
		n, err := pytypes.MakeGoInt64(args[1])
		if err != nil {
			return nil, err
		}
		start = int(n)
	}
	if len(args) == 3 {
		n, err := pytypes.MakeGoInt64(args[2])
		if err != nil {
			return nil, err
		}
		end = int(n)
	}
	if end > len(runes) {
		end = len(runes)
	} else if end < 0 {
		end += len(runes)
		if end < 0 {
			end = 0
		}
	}
	if start < 0 {
		start += len(runes)
		if start < 0 {
			start = 0
		}
	}
	return &graphemeBreakIterator{runes: runes, start: start, pos: start, end: end}, nil
}

// sharedFunction is one of the 13 functions shared by the module and UCD.
type sharedFunction struct {
	name string
	fn   func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error)
	doc  string
}

// sharedFunctions lists the 13 functions shared by module and UCD.
func sharedFunctions() []sharedFunction {
	return []sharedFunction{
		{"decimal", decimalMethod, "Converts a Unicode character into its equivalent decimal value."},
		{"digit", digitMethod, "Converts a Unicode character into its equivalent digit value."},
		{"numeric", numericMethod, "Converts a Unicode character into its equivalent numeric value."},
		{"category", categoryMethod, "Returns the general category assigned to the character chr as string."},
		{"bidirectional", bidirectionalMethod, "Returns the bidirectional class assigned to the character chr as string."},
		{"combining", combiningMethod, "Returns the canonical combining class assigned to the character chr as integer."},
		{"mirrored", mirroredMethod, "Returns the mirrored property assigned to the character chr as integer."},
		{"east_asian_width", eastAsianWidthMethod, "Returns the east asian width assigned to the character chr as string."},
		{"decomposition", decompositionMethod, "Returns the character decomposition mapping assigned to the character chr as string."},
		{"name", nameMethod, "Returns the name assigned to the character chr as a string."},
		{"lookup", lookupMethod, "Look up character by name."},
		{"is_normalized", isNormalizedMethod, "Return whether the Unicode string unistr is in the normal form 'form'."},
		{"normalize", normalizeMethod, "Return the normal form 'form' for the Unicode string unistr."},
	}
}

// unicodedataModule is the unicodedata ModuleImpl registered at package init.
var unicodedataModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "unicodedata",
		Doc:  moduleDoc,
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "unidata_version", Value: pytypes.String(UnicodeDataVersion)},
		pytypes.DictItem{Key: "UCD", Value: ucdType},
		pytypes.DictItem{Key: "ucd_3_2_0", Value: &UCD{}},
		// FIXME phase 59: gpython has no PyCapsule or C ABI, so the
		// _ucnhash_CAPI export is None rather than a capsule carrying the
		// name lookup C function pointers.
		pytypes.DictItem{Key: "_ucnhash_CAPI", Value: pytypes.None},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("block", blockMethod, 0, "Return block assigned to the character chr."),
		pytypes.MustNewMethod("grapheme_cluster_break", graphemeClusterBreakMethod, 0,
			"Returns the Grapheme_Cluster_Break property assigned to the character."),
		pytypes.MustNewMethod("indic_conjunct_break", indicConjunctBreakMethod, 0,
			"Returns the Indic_Conjunct_Break property assigned to the character."),
		pytypes.MustNewMethod("extended_pictographic", extendedPictographicMethod, 0,
			"Returns the Extended_Pictographic property assigned to the character, as boolean."),
		pytypes.MustNewMethod("iter_graphemes", iterGraphemesMethod, 0,
			"Returns an iterator to iterate over grapheme clusters."),
		pytypes.MustNewMethod("isxidstart", isXidStartMethod, 0,
			"Return True if the character has the XID_Start property, else False."),
		pytypes.MustNewMethod("isxidcontinue", isXidContinueMethod, 0,
			"Return True if the character has the XID_Continue property, else False."),
		pytypes.MustNewMethod("decimal", decimalMethod, 0, "Converts a Unicode character into its equivalent decimal value."),
		pytypes.MustNewMethod("digit", digitMethod, 0, "Converts a Unicode character into its equivalent digit value."),
		pytypes.MustNewMethod("numeric", numericMethod, 0, "Converts a Unicode character into its equivalent numeric value."),
		pytypes.MustNewMethod("category", categoryMethod, 0, "Returns the general category assigned to the character chr as string."),
		pytypes.MustNewMethod("bidirectional", bidirectionalMethod, 0, "Returns the bidirectional class assigned to the character chr as string."),
		pytypes.MustNewMethod("combining", combiningMethod, 0, "Returns the canonical combining class assigned to the character chr as integer."),
		pytypes.MustNewMethod("mirrored", mirroredMethod, 0, "Returns the mirrored property assigned to the character chr as integer."),
		pytypes.MustNewMethod("east_asian_width", eastAsianWidthMethod, 0, "Returns the east asian width assigned to the character chr as string."),
		pytypes.MustNewMethod("decomposition", decompositionMethod, 0, "Returns the character decomposition mapping assigned to the character chr as string."),
		pytypes.MustNewMethod("name", nameMethod, 0, "Returns the name assigned to the character chr as a string."),
		pytypes.MustNewMethod("lookup", lookupMethod, 0, "Look up character by name."),
		pytypes.MustNewMethod("is_normalized", isNormalizedMethod, 0, "Return whether the Unicode string unistr is in the normal form 'form'."),
		pytypes.MustNewMethod("normalize", normalizeMethod, 0, "Return the normal form 'form' for the Unicode string unistr."),
	},
}

// init installs the UCD type's shared methods and read-only
// unidata_version member, then registers the module.
//
// FIXME phase 59: dir(unicodedata) exposes __builtins__ where CPython's
// builtin module has __file__. This is the common gpython builtin-module
// attribute difference (importbootstrap adds __builtins__ and exposes no
// __file__ for Go modules); the public surface count is 30 in both.
func init() {
	ucdType.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot create 'unicodedata.UCD' instances")
	}
	for _, sf := range sharedFunctions() {
		ucdType.Dict.Set(sf.name, pytypes.MustNewMethod(sf.name, sf.fn, 0, sf.doc))
	}
	ucdType.Dict.Set("unidata_version", &pytypes.Property{
		// FIXME phase 59: CPython exposes this as a member descriptor on the
		// UCD type; gpython uses a Property with the same attribute and
		// read-only behaviour.
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return pytypes.String("3.2.0"), nil
		},
		Fset: func(self, value pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
		},
		Fdel: func(self pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
		},
	})
	pytypes.RegisterModule(unicodedataModule)
}
