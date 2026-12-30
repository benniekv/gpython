// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _sre.SRE_Scanner type: the incremental search object returned by
// Pattern.scanner and wrapped by Pattern.finditer.

package sre

import "github.com/go-python/gpython/internal/pytypes"

// scannerType is _sre.SRE_Scanner.
var scannerType = pytypes.NewTypeInModule("SRE_Scanner", "_sre", "")

// Scanner is the incremental match/search state of one pattern on one
// subject.
type Scanner struct {
	pattern   *Pattern
	state     *sreState
	executing bool
	exhausted bool
}

// Type returns the Python type object.
func (s *Scanner) Type() *pytypes.Type {
	return scannerType
}

// newScanner implements pattern_scanner.
func newScanner(p *Pattern, stringObj pytypes.Object, pos, end int) (*Scanner, error) {
	st, err := stateInit(p, stringObj, pos, end)
	if err != nil {
		return nil, err
	}
	return &Scanner{pattern: p, state: st}, nil
}

// setupScannerType installs the Scanner methods and attributes.
func setupScannerType() {
	scannerType.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot create '%s' instances", "_sre.SRE_Scanner")
	}
	scannerType.Dict.Set("pattern", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return self.(*Scanner).pattern, nil
		},
		Fset: func(self, value pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
		},
		Fdel: func(self pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError, "readonly attribute")
		},
	})
	scannerType.Dict.Set("prefixmatch", pytypes.MustNewMethod("prefixmatch", scannerPrefixmatch, 0, ""))
	scannerType.Dict.Set("match", pytypes.MustNewMethod("match", scannerPrefixmatch, 0, ""))
	scannerType.Dict.Set("search", pytypes.MustNewMethod("search", scannerSearch, 0, ""))
}

// scannerBegin implements scanner_begin: it rejects re-entrant calls to the
// same scanner.
func (s *Scanner) begin() error {
	if s.executing {
		return pytypes.ExceptionNewf(pytypes.ValueError, "regular expression scanner already executing")
	}
	s.executing = true
	return nil
}

// scannerPrefixmatch implements Scanner.prefixmatch and its alias match.
func scannerPrefixmatch(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "prefixmatch", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Scanner)
	if err := s.begin(); err != nil {
		return nil, err
	}
	defer func() { s.executing = false }()
	if s.exhausted {
		return pytypes.None, nil
	}
	st := s.state
	st.reset()
	st.ptr = st.start
	status, err := st.match(s.pattern.code, 0, st.start, true)
	if err != nil {
		return nil, err
	}
	matchObj, err := patternNewMatch(s.pattern, st, status)
	if err != nil {
		return nil, err
	}
	if status == 0 {
		s.exhausted = true
	} else {
		st.mustAdvance = st.ptr == st.start
		st.start = st.ptr
	}
	return matchObj, nil
}

// scannerSearch implements Scanner.search.
func scannerSearch(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "search", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Scanner)
	if err := s.begin(); err != nil {
		return nil, err
	}
	defer func() { s.executing = false }()
	if s.exhausted {
		return pytypes.None, nil
	}
	st := s.state
	st.reset()
	st.ptr = st.start
	status, err := st.search(s.pattern.code)
	if err != nil {
		return nil, err
	}
	matchObj, err := patternNewMatch(s.pattern, st, status)
	if err != nil {
		return nil, err
	}
	if status == 0 {
		s.exhausted = true
	} else {
		st.mustAdvance = st.ptr == st.start
		st.start = st.ptr
	}
	return matchObj, nil
}
