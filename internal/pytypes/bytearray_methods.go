// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// bytearray methods needed by the carried standard library.
//
// bytearray.translate is pulled forward from phase 59: Lib/re/_compiler.py
// calls bytes.translate on a bytearray (bits.translate(_BITS_TRANS)) when it
// compiles a charset that needs a bitmap, which Lib/json/encoder.py triggers
// while importing json. The full 3.15 bytearray method surface is still owned
// by the later phase that completes bytearray.

package pytypes

// byteArrayTranslate implements bytearray.translate(table, /, delete=b”).
// SMOKE-FIX: `import json` failed in Lib/re/_compiler.py _mk_bitmap with
// AttributeError "'bytearray' has no attribute 'translate'" on
// bits.translate(_BITS_TRANS).
//
// The table must be a 256-byte bytes-like object; delete may be given
// positionally or as a keyword and its bytes are dropped from the result,
// matching CPython 3.15 bytes.translate/bytearray.translate.
func byteArrayTranslate(self Object, args Tuple, kwargs StringDict) (Object, error) {
	a, ok := self.(*ByteArray)
	if !ok {
		return nil, ExceptionNewf(TypeError,
			"descriptor 'translate' for 'bytearray' objects doesn't apply to a '%s' object", self.Type().Name)
	}
	if len(args) == 0 {
		return nil, ExceptionNewf(TypeError, "translate() takes at least 1 positional argument (0 given)")
	}
	if len(args)+kwargs.Len() > 2 {
		return nil, ExceptionNewf(TypeError, "translate() takes at most 2 arguments (%d given)", len(args)+kwargs.Len())
	}
	for _, item := range kwargs.Items() {
		if item.Key != "delete" {
			return nil, ExceptionNewf(TypeError, "translate() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	table, err := byteArrayTranslateData(args[0])
	if err != nil {
		return nil, err
	}
	if len(table) != 256 {
		return nil, ExceptionNewf(ValueError, "translation table must be 256 characters long")
	}
	var deleteObj Object
	if len(args) > 1 {
		deleteObj = args[1]
	}
	if v, ok := kwargs.Get("delete"); ok {
		if deleteObj != nil {
			return nil, ExceptionNewf(TypeError, "translate() got multiple values for argument 'delete'")
		}
		deleteObj = v
	}
	var delSet [256]bool
	if deleteObj != nil {
		del, err := byteArrayTranslateData(deleteObj)
		if err != nil {
			return nil, err
		}
		for _, c := range del {
			delSet[c] = true
		}
	}
	out := make([]byte, 0, len(a.data))
	for _, c := range a.data {
		if !delSet[c] {
			out = append(out, table[c])
		}
	}
	return &ByteArray{data: out}, nil
}

// byteArrayTranslateData extracts the bytes of a translate table or delete
// argument: bytes, bytearray, memoryview or None (identity table).
func byteArrayTranslateData(obj Object) ([]byte, error) {
	if obj == Object(None) {
		table := make([]byte, 256)
		for i := 0; i < 256; i++ {
			table[i] = byte(i)
		}
		return table, nil
	}
	if data, ok := byteArrayData(obj); ok {
		return data, nil
	}
	if mv, ok := obj.(*MemoryView); ok {
		b, err := mv.M__bytes__()
		if err != nil {
			return nil, err
		}
		return []byte(b.(Bytes)), nil
	}
	return nil, bytesLikeError(obj)
}

// byteArrayCopy implements bytearray.copy().
//
// SMOKE-FIX: copy.copy(bytearray(b'abc')) failed with AttributeError "'type'
// has no attribute 'copy'" because Lib/copy.py calls cls.copy(x) for its
// builtin container list; the receiver helper accepts both the bound call and
// the unbound bytearray.copy(x) form.
func byteArrayCopy(self Object, args Tuple) (Object, error) {
	recv, rest, err := dunderReceiver("copy", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 0 {
		return nil, ExceptionNewf(TypeError, "copy() takes no arguments (%d given)", len(rest))
	}
	a, ok := recv.(*ByteArray)
	if !ok {
		return nil, ExceptionNewf(TypeError,
			"descriptor 'copy' for 'bytearray' objects doesn't apply to a '%s' object", recv.Type().Name)
	}
	out := make([]byte, len(a.data))
	copy(out, a.data)
	return &ByteArray{data: out}, nil
}

// init registers the pulled-forward bytearray methods.
func init() {
	ByteArrayType.Dict.Set("translate", MustNewMethod("translate", byteArrayTranslate, 0,
		"translate(table, /, delete=b'') -> bytearray"))
	ByteArrayType.Dict.Set("copy", MustNewMethod("copy", byteArrayCopy, 0,
		"Return a copy of the bytearray."))
}
