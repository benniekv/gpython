// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stdio

import "github.com/go-python/gpython/internal/pytypes"

// mFileno implements fileno().
func mFileno(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "fileno", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	switch s.kind {
	case kindFileIO:
		fd, err := s.fileIOFileno()
		if err != nil {
			return nil, err
		}
		return pytypes.Int(fd), nil
	case kindLegacyText:
		if err := s.checkClosed("fileno"); err != nil {
			return nil, err
		}
		return pytypes.Int(s.file.Fd()), nil
	case kindTextIOWrapper:
		// SMOKE-FIX: phase 63's mmap probe called fileno() on a text-mode
		// file; TextIOWrapper returned UnsupportedOperation instead of
		// delegating to the buffered layer and raw file descriptor.
		if err := s.checkClosed("fileno"); err != nil {
			return nil, err
		}
		if s.buffer == nil {
			return nil, errUnsupported("fileno")
		}
		inner, err := pytypes.GetAttrString(s.buffer, "fileno")
		if err != nil {
			return nil, err
		}
		return pytypes.Call(inner, nil, pytypes.StringDict{})
	case kindBufferedReader, kindBufferedWriter, kindBufferedRandom:
		if err := s.checkClosed("fileno"); err != nil {
			return nil, err
		}
		if s.raw == nil {
			return nil, errUnsupported("fileno")
		}
		inner, err := pytypes.GetAttrString(s.raw, "fileno")
		if err != nil {
			return nil, err
		}
		return pytypes.Call(inner, nil, pytypes.StringDict{})
	case kindBufferedRWPair:
		if err := s.checkClosed("fileno"); err != nil {
			return nil, err
		}
		if s.reader == nil {
			return nil, errUnsupported("fileno")
		}
		inner, err := pytypes.GetAttrString(s.reader, "fileno")
		if err != nil {
			return nil, err
		}
		return pytypes.Call(inner, nil, pytypes.StringDict{})
	default:
		if err := s.checkClosed("fileno"); err != nil {
			return nil, err
		}
		return nil, errUnsupported("fileno")
	}
}
