// Copyright 2022 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package binascii provides the implementation of the python's 'binascii' module.
package binascii

import (
	"bytes"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"hash/crc32"
	"io"
	"mime/quotedprintable"

	"github.com/go-python/gpython/internal/pytypes"
)

var (
	Incomplete = pytypes.ExceptionType.NewType("binascii.Incomplete", "", nil, nil)
	Error      = pytypes.ValueError.NewType("binascii.Error", "", nil, nil)
)

func init() {
	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "binascii",
			Doc:  "Conversion between binary data and ASCII",
		},
		Methods: []*pytypes.Method{
			pytypes.MustNewMethod("a2b_base64", a2b_base64, 0, "Decode a line of base64 data."),
			pytypes.MustNewMethod("b2a_base64", b2a_base64, 0, "Base64-code line of data."),
			pytypes.MustNewMethod("a2b_hex", a2b_hex, 0, a2b_hex_doc),
			pytypes.MustNewMethod("b2a_hex", b2a_hex, 0, b2a_hex_doc),
			pytypes.MustNewMethod("crc32", crc32_, 0, "Compute CRC-32 incrementally."),
			pytypes.MustNewMethod("unhexlify", a2b_hex, 0, unhexlify_doc),
			pytypes.MustNewMethod("hexlify", b2a_hex, 0, hexlify_doc),
			pytypes.MustNewMethod("a2b_qp", a2b_qp, 0, a2b_qp_doc),
			pytypes.MustNewMethod("b2a_qp", b2a_qp, 0, b2a_qp_doc),
		},
		Globals: pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "Incomplete", Value: Incomplete}, pytypes.DictItem{Key: "Error", Value: Error}),
	})
}

func b2a_base64(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pydata pytypes.Object
		pynewl pytypes.Object = pytypes.True
	)
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "y*|p:binascii.b2a_base64", []string{"data", "newline"}, &pydata, &pynewl)
	if err != nil {
		return nil, err
	}

	var (
		buf     = []byte(pydata.(pytypes.Bytes))
		newline = bool(pynewl.(pytypes.Bool))
	)

	out := base64.StdEncoding.EncodeToString(buf)
	if newline {
		out += "\n"
	}
	return pytypes.Bytes(out), nil
}

func a2b_base64(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var pydata pytypes.Object
	err := pytypes.ParseTuple(args, "s:binascii.a2b_base64", &pydata)
	if err != nil {
		return nil, err
	}

	out, err := base64.StdEncoding.DecodeString(string(pydata.(pytypes.String)))
	if err != nil {
		return nil, pytypes.ExceptionNewf(Error, "could not decode base64 data: %+v", err)
	}

	return pytypes.Bytes(out), nil
}

func crc32_(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var (
		pydata pytypes.Object
		pycrc  pytypes.Object = pytypes.Int(0)
	)

	err := pytypes.ParseTuple(args, "y*|i:binascii.crc32", &pydata, &pycrc)
	if err != nil {
		return nil, err
	}

	crc := crc32.Update(uint32(pycrc.(pytypes.Int)), crc32.IEEETable, []byte(pydata.(pytypes.Bytes)))
	return pytypes.Int(crc), nil

}

const a2b_hex_doc = `Binary data of hexadecimal representation.

hexstr must contain an even number of hex digits (upper or lower case).
This function is also available as "unhexlify()".`

func a2b_hex(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var (
		hexErr hex.InvalidByteError
		pydata pytypes.Object
		src    string
	)
	err := pytypes.ParseTuple(args, "s*:binascii.a2b_hex", &pydata)
	if err != nil {
		return nil, err
	}

	switch v := pydata.(type) {
	case pytypes.String:
		src = string(v)
	case pytypes.Bytes:
		src = string(v)
	}

	o, err := hex.DecodeString(src)
	if err != nil {
		switch {
		case errors.Is(err, hex.ErrLength):
			return nil, pytypes.ExceptionNewf(Error, "Odd-length string")
		case errors.As(err, &hexErr):
			return nil, pytypes.ExceptionNewf(Error, "Non-hexadecimal digit found")
		default:
			return nil, pytypes.ExceptionNewf(Error, "could not decode hex data: %+v", err)
		}
	}

	return pytypes.Bytes(o), nil
}

const b2a_hex_doc = `Hexadecimal representation of binary data.

The return value is a bytes object.  This function is also
available as "hexlify()".`

func b2a_hex(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var pydata pytypes.Object
	err := pytypes.ParseTuple(args, "y*:binascii.b2a_hex", &pydata)
	if err != nil {
		return nil, err
	}

	o := hex.EncodeToString([]byte(pydata.(pytypes.Bytes)))
	return pytypes.Bytes(o), nil
}

const unhexlify_doc = `Binary data of hexadecimal representation.

hexstr must contain an even number of hex digits (upper or lower case).`

const hexlify_doc = `Hexadecimal representation of binary data.

The return value is a bytes object.  This function is also
available as "b2a_hex()".`

const a2b_qp_doc = `Decode a string of qp-encoded data.`

func a2b_qp(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pydata pytypes.Object
		pyhdr  pytypes.Object = pytypes.Bool(false)
	)
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "y*|p:binascii.a2b_qp", []string{"data", "header"}, &pydata, &pyhdr)
	if err != nil {
		return nil, err
	}

	// TODO(sbinet)
	if pyhdr.(pytypes.Bool) {
		return nil, pytypes.NotImplementedError
	}

	o := new(bytes.Buffer)
	r := quotedprintable.NewReader(bytes.NewReader([]byte(pydata.(pytypes.Bytes))))
	_, err = io.Copy(o, r)
	if err != nil {
		// FIXME(sbinet): decorate the error somehow?
		return nil, err
	}
	return pytypes.Bytes(o.Bytes()), nil
}

const b2a_qp_doc = `Encode a string using quoted-printable encoding.

On encoding, when istext is set, newlines are not encoded, and white
space at end of lines is.  When istext is not set, \r and \n (CR/LF)
are both encoded.  When quotetabs is set, space and tabs are encoded.`

func b2a_qp(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pydata  pytypes.Object
		pyqtabs pytypes.Object = pytypes.Bool(false)
		pyistxt pytypes.Object = pytypes.Bool(true)
		pyhdr   pytypes.Object = pytypes.Bool(false)
	)
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "y*|ppp:binascii.b2a_qp", []string{"data", "quotetabs", "istext", "header"}, &pydata, &pyqtabs, &pyistxt, &pyhdr)
	if err != nil {
		return nil, err
	}

	if pyqtabs.(pytypes.Bool) {
		return nil, pytypes.NotImplementedError
	}

	if !pyistxt.(pytypes.Bool) {
		return nil, pytypes.NotImplementedError
	}

	if pyhdr.(pytypes.Bool) {
		return nil, pytypes.NotImplementedError
	}

	o := new(bytes.Buffer)
	w := quotedprintable.NewWriter(o)
	_, err = w.Write([]byte(pydata.(pytypes.Bytes)))
	if err != nil {
		// FIXME(sbinet): decorate the error somehow?
		return nil, err
	}
	err = w.Close()
	if err != nil {
		// FIXME(sbinet): decorate the error somehow?
		return nil, err
	}
	return pytypes.Bytes(o.Bytes()), nil
}
