// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Grapheme cluster break iteration and the unicodedata.Segment and
// unicodedata.GraphemeBreakIterator types, ported from Modules/unicodedata.c.

package unicodedata

import (
	"fmt"

	"github.com/go-python/gpython/internal/pytypes"
)

// segmentType is unicodedata.Segment, the type of a grapheme cluster slice.
var segmentType = pytypes.NewTypeInModule("Segment", "unicodedata", "Grapheme cluster segment")

// graphemeBreakIteratorType is unicodedata.GraphemeBreakIterator.
var graphemeBreakIteratorType = pytypes.NewTypeInModule("GraphemeBreakIterator", "unicodedata",
	"Grapheme cluster break iterator")

// segment is one grapheme cluster: a rune-slice range [start, end).
type segment struct {
	runes []rune
	start int
	end   int
}

// Type returns unicodedata.Segment.
func (s *segment) Type() *pytypes.Type { return segmentType }

// M__str__ returns the text of the segment.
func (s *segment) M__str__() (pytypes.Object, error) {
	return pytypes.String(string(s.runes[s.start:s.end])), nil
}

// M__repr__ returns CPython's <Segment start:end> representation.
func (s *segment) M__repr__() (pytypes.Object, error) {
	return pytypes.String(fmt.Sprintf("<Segment %d:%d>", s.start, s.end)), nil
}

// graphemeBreakIterator walks the grapheme clusters of a string slice.
type graphemeBreakIterator struct {
	runes     []rune
	start     int
	pos       int
	end       int
	gcb       int
	epState   int
	incbState int
	riFlag    bool
}

// ExtPictState values from unicodedata.c.
const (
	extPictInit = iota
	extPictStarted
	extPictZWJ
	extPictMatched
)

// InCBState values from unicodedata.c.
const (
	incbInit = iota
	incbStarted
	incbLinker
	incbMatched
)

// Type returns unicodedata.GraphemeBreakIterator.
func (it *graphemeBreakIterator) Type() *pytypes.Type { return graphemeBreakIteratorType }

// M__iter__ returns the iterator itself.
func (it *graphemeBreakIterator) M__iter__() (pytypes.Object, error) { return it, nil }

// M__next__ returns the next Segment or raises StopIteration.
func (it *graphemeBreakIterator) M__next__() (pytypes.Object, error) {
	start := it.start
	pos := nextGraphemeBreak(it)
	if pos < 0 {
		return nil, pytypes.StopIteration
	}
	return &segment{runes: it.runes, start: start, end: pos}, nil
}

// updateExtPictState mirrors update_ext_pict_state.
func updateExtPictState(state, gcb int, extPict bool) int {
	if extPict {
		if state == extPictZWJ {
			return extPictMatched
		}
		return extPictStarted
	}
	if state == extPictStarted || state == extPictMatched {
		if gcb == GCBExtend {
			return extPictStarted
		}
		if gcb == GCBZwj {
			return extPictZWJ
		}
	}
	return extPictInit
}

// updateInCBState mirrors update_incb_state.
func updateInCBState(state, incb int) int {
	if incb == InCBConsonant {
		if state == incbLinker {
			return incbMatched
		}
		return incbStarted
	}
	if state != incbInit {
		if incb == InCBExtend {
			if state == incbLinker {
				return incbLinker
			}
			return incbStarted
		}
		if incb == InCBLinker {
			return incbLinker
		}
	}
	return incbInit
}

// updateRIFlag mirrors update_ri_flag.
func updateRIFlag(flag bool, gcb int) bool {
	if gcb == GCBRegionalIndicator {
		return !flag
	}
	return false
}

// graphemeBreak reports whether the extended grapheme cluster rules break
// between the previous and current character, mirroring grapheme_break.
func graphemeBreak(prevGCB, currGCB, epState int, riFlag bool, incbState int) bool {
	// GB3
	if prevGCB == GCBCr && currGCB == GCBLf {
		return false
	}
	// GB4
	if prevGCB == GCBCr || prevGCB == GCBLf || prevGCB == GCBControl {
		return true
	}
	// GB5
	if currGCB == GCBCr || currGCB == GCBLf || currGCB == GCBControl {
		return true
	}
	// GB6
	if prevGCB == GCBL && (currGCB == GCBL || currGCB == GCBV || currGCB == GCBLv || currGCB == GCBLvt) {
		return false
	}
	// GB7
	if (prevGCB == GCBLv || prevGCB == GCBV) && (currGCB == GCBV || currGCB == GCBT) {
		return false
	}
	// GB8
	if (prevGCB == GCBLvt || prevGCB == GCBT) && currGCB == GCBT {
		return false
	}
	// GB9
	if currGCB == GCBExtend || currGCB == GCBZwj {
		return false
	}
	// GB9a
	if currGCB == GCBSpacingmark {
		return false
	}
	// GB9b
	if prevGCB == GCBPrepend {
		return false
	}
	// GB9c
	if incbState == incbMatched {
		return false
	}
	// GB11
	if epState == extPictMatched {
		return false
	}
	// GB12 and GB13
	if prevGCB == GCBRegionalIndicator && currGCB == prevGCB {
		return riFlag
	}
	// GB999
	return true
}

// nextGraphemeBreak advances the iterator and returns the end index of the
// next cluster, or -1 at the end, mirroring _Py_NextGraphemeBreak.
func nextGraphemeBreak(it *graphemeBreakIterator) int {
	if it.start >= it.end {
		return -1
	}
	for it.pos < it.end {
		r := it.runes[it.pos]
		rec := getRecord(int(r))
		gcb := int(rec.GraphemeBreak)
		it.epState = updateExtPictState(it.epState, gcb, rec.ExtPict != 0)
		it.riFlag = updateRIFlag(it.riFlag, gcb)
		it.incbState = updateInCBState(it.incbState, int(rec.IndicConjunctBreak))
		prevGCB := it.gcb
		it.gcb = gcb
		if it.pos != it.start && graphemeBreak(prevGCB, gcb, it.epState, it.riFlag, it.incbState) {
			it.start = it.pos
			ret := it.pos
			it.pos++
			return ret
		}
		it.pos++
	}
	it.start = it.pos
	return it.pos
}

// init sets up the two non-instantiable grapheme types and the Segment
// member descriptors.
func init() {
	segmentType.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"cannot create 'unicodedata.Segment' instances")
	}
	graphemeBreakIteratorType.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"cannot create 'unicodedata.GraphemeBreakIterator' instances")
	}
	setReadonly := func(name string, fget func(*segment) pytypes.Object) {
		segmentType.Dict.Set(name, &pytypes.Property{
			Fget: func(self pytypes.Object) (pytypes.Object, error) {
				return fget(self.(*segment)), nil
			},
			Fset: func(self, value pytypes.Object) error {
				return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
			},
			Fdel: func(self pytypes.Object) error {
				return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
			},
		})
	}
	setReadonly("start", func(s *segment) pytypes.Object { return pytypes.Int(s.start) })
	setReadonly("end", func(s *segment) pytypes.Object { return pytypes.Int(s.end) })
}
