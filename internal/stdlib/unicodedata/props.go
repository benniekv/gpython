// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The 13 unicodedata/UCD character functions: decimal, digit, numeric,
// category, bidirectional, combining, mirrored, east_asian_width,
// decomposition, name, lookup, normalize and is_normalized.

package unicodedata

import (
	"fmt"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// isOld reports whether self is a UCD (3.2.0) instance rather than the module.
func isOld(self pytypes.Object) bool {
	_, ok := self.(*UCD)
	return ok
}

// decimalMethod implements decimal(chr[, default]).
func decimalMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, def, hasDef, err := charWithDefault(self, "decimal", args, kwargs)
	if err != nil {
		return nil, err
	}
	rc := -1
	haveOld := false
	if isOld(self) {
		old := getOldRecord(int(code))
		if old.Category == 0 {
			haveOld = true
			rc = -1
		} else if old.Decimal != 0xFF {
			haveOld = true
			rc = int(old.Decimal)
		}
	}
	if !haveOld {
		tr := getTypeRecord(int(code))
		if tr.Flags&decimalMask != 0 {
			rc = int(tr.Decimal)
		} else {
			rc = -1
		}
	}
	if rc < 0 {
		if hasDef {
			return def, nil
		}
		return nil, valueError("not a decimal")
	}
	return pytypes.Int(rc), nil
}

// digitMethod implements digit(chr[, default]).
func digitMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, def, hasDef, err := charWithDefault(self, "digit", args, kwargs)
	if err != nil {
		return nil, err
	}
	rc := -1
	tr := getTypeRecord(int(code))
	if tr.Flags&digitMask != 0 {
		rc = int(tr.Digit)
	}
	if rc < 0 {
		if hasDef {
			return def, nil
		}
		return nil, valueError("not a digit")
	}
	return pytypes.Int(rc), nil
}

// numericMethod implements numeric(chr[, default]).
func numericMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, def, hasDef, err := charWithDefault(self, "numeric", args, kwargs)
	if err != nil {
		return nil, err
	}
	rc := -1.0
	haveOld := false
	if isOld(self) {
		old := getOldRecord(int(code))
		if old.Category == 0 {
			haveOld = true
			rc = -1.0
		} else if old.Numeric != 0 {
			haveOld = true
			rc = old.Numeric
		}
	}
	if !haveOld {
		if v, ok := numericValueForCode(int(code)); ok {
			rc = v
		} else {
			rc = -1.0
		}
	}
	if rc == -1.0 {
		if hasDef {
			return def, nil
		}
		return nil, valueError("not a numeric character")
	}
	return pytypes.Float(rc), nil
}

// categoryMethod implements category(chr).
func categoryMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "category", args, kwargs)
	if err != nil {
		return nil, err
	}
	index := int(getRecord(int(code)).Category)
	if isOld(self) {
		old := getOldRecord(int(code))
		if old.Category != 0xFF {
			index = int(old.Category)
		}
	}
	return pytypes.String(CategoryNames[index]), nil
}

// bidirectionalMethod implements bidirectional(chr).
func bidirectionalMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "bidirectional", args, kwargs)
	if err != nil {
		return nil, err
	}
	index := int(getRecord(int(code)).Bidirectional)
	if isOld(self) {
		old := getOldRecord(int(code))
		if old.Category == 0 {
			index = 0
		} else if old.Bidi != 0xFF {
			index = int(old.Bidi)
		}
	}
	return pytypes.String(BidirectionalNames[index]), nil
}

// combiningMethod implements combining(chr).
func combiningMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "combining", args, kwargs)
	if err != nil {
		return nil, err
	}
	index := int(getRecord(int(code)).Combining)
	if isOld(self) && getOldRecord(int(code)).Category == 0 {
		index = 0
	}
	return pytypes.Int(index), nil
}

// mirroredMethod implements mirrored(chr).
func mirroredMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "mirrored", args, kwargs)
	if err != nil {
		return nil, err
	}
	index := int(getRecord(int(code)).Mirrored)
	if isOld(self) {
		old := getOldRecord(int(code))
		if old.Category == 0 {
			index = 0
		} else if old.Mirrored != 0xFF {
			index = int(old.Mirrored)
		}
	}
	return pytypes.Int(index), nil
}

// eastAsianWidthMethod implements east_asian_width(chr).
func eastAsianWidthMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "east_asian_width", args, kwargs)
	if err != nil {
		return nil, err
	}
	index := int(getRecord(int(code)).EastAsianWidth)
	if isOld(self) {
		old := getOldRecord(int(code))
		if old.Category == 0 {
			index = 0
		} else if old.EastAsianWidth != 0xFF {
			index = int(old.EastAsianWidth)
		}
	}
	return pytypes.String(EastAsianWidthNames[index]), nil
}

// decompositionMethod implements decomposition(chr).
func decompositionMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, err := charSingle(self, "decomposition", args, kwargs)
	if err != nil {
		return nil, err
	}
	if isOld(self) && getOldRecord(int(code)).Category == 0 {
		return pytypes.String(""), nil
	}
	codeInt := int(code)
	if codeInt >= hangulSBase && codeInt < hangulSBase+hangulSCount {
		sIndex := codeInt - hangulSBase
		l := hangulLBase + sIndex/hangulNCount
		v := hangulVBase + (sIndex%hangulNCount)/hangulTCount
		t := hangulTBase + sIndex%hangulTCount
		if t != hangulTBase {
			return pytypes.String(fmt.Sprintf("%04X %04X %04X", l, v, t)), nil
		}
		return pytypes.String(fmt.Sprintf("%04X %04X", l, v)), nil
	}
	index, prefix, count := getDecompRecord(false, codeInt)
	var b strings.Builder
	if prefix < len(DecompPrefixes) {
		b.WriteString(DecompPrefixes[prefix])
	}
	for count > 0 {
		if b.Len() > 0 {
			b.WriteByte(' ')
		}
		b.WriteString(fmt.Sprintf("%04X", DecompData[index]))
		index++
		count--
	}
	return pytypes.String(b.String()), nil
}

// nameMethod implements name(chr[, default]).
func nameMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	code, def, hasDef, err := charWithDefault(self, "name", args, kwargs)
	if err != nil {
		return nil, err
	}
	name, ok := getUcName(isOld(self), int(code))
	if !ok {
		if hasDef {
			return def, nil
		}
		return nil, valueError("no such name")
	}
	return pytypes.String(name), nil
}

// lookupArg converts lookup's argument to a name string.
func lookupArg(obj pytypes.Object) (string, error) {
	switch v := obj.(type) {
	case pytypes.String:
		return string(v), nil
	case pytypes.Bytes:
		return string(v), nil
	case *pytypes.ByteArray:
		return "", pytypes.ExceptionNewf(pytypes.TypeError,
			"lookup() argument must be read-only bytes-like object, not bytearray")
	}
	if s, ok := stringOf(obj); ok {
		return s, nil
	}
	return "", pytypes.ExceptionNewf(pytypes.TypeError,
		"a bytes-like object is required, not '%s'", typeName(obj))
}

// lookupMethod implements lookup(name).
func lookupMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noKeywords(self, "lookup", kwargs); err != nil {
		return nil, err
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s.lookup() takes exactly one argument (%d given)", owner(self), len(args))
	}
	name, err := lookupArg(args[0])
	if err != nil {
		return nil, err
	}
	result, err := lookupName(isOld(self), name)
	if err != nil {
		return nil, err
	}
	return pytypes.String(result), nil
}

// normalizeMethod implements normalize(form, unistr).
func normalizeMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noKeywords(self, "normalize", kwargs); err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"normalize expected 2 arguments, got %d", len(args))
	}
	form, err := stringArg("normalize", 1, args[0])
	if err != nil {
		return nil, err
	}
	input, err := stringArg("normalize", 2, args[1])
	if err != nil {
		return nil, err
	}
	out, err := normalizeForm(isOld(self), form, []rune(input))
	if err != nil {
		return nil, err
	}
	return pytypes.String(string(out)), nil
}

// isNormalizedMethod implements is_normalized(form, unistr).
func isNormalizedMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noKeywords(self, "is_normalized", kwargs); err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"is_normalized expected 2 arguments, got %d", len(args))
	}
	form, err := stringArg("is_normalized", 1, args[0])
	if err != nil {
		return nil, err
	}
	input, err := stringArg("is_normalized", 2, args[1])
	if err != nil {
		return nil, err
	}
	result, err := isNormalizedForm(isOld(self), form, []rune(input))
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(result), nil
}
