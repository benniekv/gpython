// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The TemplateIter iterator of PEP 750 string.templatelib, split from
// template.go so both files stay focused.
package templatelib

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// TemplateIter is the iterator Template.__iter__ returns: it alternates the
// strings and interpolations tuples and skips empty strings.
type TemplateIter struct {
	// Strings is the Template's strings tuple.
	Strings pytypes.Tuple
	// Interpolations is the Template's interpolations tuple.
	Interpolations pytypes.Tuple
	// stringIndex is the next strings entry.
	stringIndex int
	// interpIndex is the next interpolations entry.
	interpIndex int
	// fromStrings reports that the next step reads Strings first; it is
	// CPython's templateiterobject.from_strings.
	fromStrings bool
}

// Type returns the Python type object of the TemplateIter.
func (it *TemplateIter) Type() *pytypes.Type { return TemplateIterType }

// M__iter__ returns the TemplateIter itself.
func (it *TemplateIter) M__iter__() (pytypes.Object, error) {
	return it, nil
}

// M__next__ yields the next item of the template: it alternates the strings
// tuple with the interpolations tuple, replacing an empty string with the
// next interpolation the way CPython's templateiter_next does.
func (it *TemplateIter) M__next__() (pytypes.Object, error) {
	if it.fromStrings {
		if it.stringIndex >= len(it.Strings) {
			return nil, pytypes.StopIteration
		}
		item := it.Strings[it.stringIndex]
		it.stringIndex++
		it.fromStrings = false
		s, ok := item.(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.SystemError, "TemplateIter strings item is not a str")
		}
		if len(s) == 0 {
			return it.nextInterpolation()
		}
		return s, nil
	}
	return it.nextInterpolation()
}

// nextInterpolation returns the next interpolation and switches the iterator
// back to reading strings, matching CPython's templateiter_next.
func (it *TemplateIter) nextInterpolation() (pytypes.Object, error) {
	it.fromStrings = true
	if it.interpIndex >= len(it.Interpolations) {
		return nil, pytypes.StopIteration
	}
	item := it.Interpolations[it.interpIndex]
	it.interpIndex++
	return item, nil
}
