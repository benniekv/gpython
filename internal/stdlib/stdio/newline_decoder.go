// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// IncrementalNewlineDecoder: the newline-translating wrapper exposed by _io.

package stdio

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// IncrementalNewlineDecoderNew constructs an IncrementalNewlineDecoder. The
// wrapped decoder object is accepted for signature compatibility; gpython
// decodes strings and UTF-8 bytes directly.
func IncrementalNewlineDecoderNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		decoder   pytypes.Object
		translate pytypes.Object
		errorsObj pytypes.Object = pytypes.String("strict")
	)
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "Op|O:IncrementalNewlineDecoder",
		[]string{"decoder", "translate", "errors"},
		&decoder, &translate, &errorsObj); err != nil {
		return nil, err
	}
	tr := false
	switch v := translate.(type) {
	case pytypes.Bool:
		tr = bool(v)
	case pytypes.Int:
		tr = v != 0
	}
	return &Stream{
		kind:         kindIncrementalNewlineDecoder,
		typ:          IncrementalNewlineDecoderType,
		decTranslate: tr,
	}, nil
}

// mDecoderDecode implements IncrementalNewlineDecoder.decode(input, final).
func mDecoderDecode(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		input pytypes.Object
		final pytypes.Object = pytypes.Bool(false)
	)
	if err := pytypes.UnpackTuple(args, kwargs, "decode", 1, 2, &input, &final); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	var runes []rune
	switch v := input.(type) {
	case pytypes.String:
		runes = []rune(string(v))
	case pytypes.Bytes:
		decoded, err := decodeText([]byte(v), "utf-8", "strict")
		if err != nil {
			return nil, err
		}
		runes = []rune(string(decoded))
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"decoder input must be str or bytes, not %s", input.Type().Name)
	}
	if s.decTranslate {
		runes = translateUniversal(runes)
	}
	for i := 0; i < len(runes); i++ {
		switch runes[i] {
		case '\r':
			if i+1 < len(runes) && runes[i+1] == '\n' {
				s.decSeenCRLF = true
				i++
			} else {
				s.decSeenCR = true
			}
		case '\n':
			s.decSeenLF = true
		}
	}
	out := pytypes.Tuple{pytypes.String(string(runes)), pytypes.Int(0)}
	return out, nil
}

// mDecoderGetState implements IncrementalNewlineDecoder.getstate.
func mDecoderGetState(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "getstate", 0, 0); err != nil {
		return nil, err
	}
	return pytypes.Tuple{pytypes.String(""), pytypes.Int(0)}, nil
}

// mDecoderSetState implements IncrementalNewlineDecoder.setstate.
func mDecoderSetState(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var state pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "setstate", 1, 1, &state); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// mDecoderReset implements IncrementalNewlineDecoder.reset.
func mDecoderReset(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "reset", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	s.decSeenCR, s.decSeenLF, s.decSeenCRLF = false, false, false
	return pytypes.None, nil
}
