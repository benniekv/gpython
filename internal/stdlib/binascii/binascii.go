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

	"github.com/go-python/gpython/internal/python"
)

var (
	Incomplete = python.ExceptionType.NewType("binascii.Incomplete", "", nil, nil)
	Error      = python.ValueError.NewType("binascii.Error", "", nil, nil)
)

func init() {
	python.RegisterModule(&python.ModuleImpl{
		Info: python.ModuleInfo{
			Name: "binascii",
			Doc:  "Conversion between binary data and ASCII",
		},
		Methods: []*python.Method{
			python.MustNewMethod("a2b_base64", a2b_base64, 0, "Decode a line of base64 data."),
			python.MustNewMethod("b2a_base64", b2a_base64, 0, "Base64-code line of data."),
			python.MustNewMethod("a2b_hex", a2b_hex, 0, a2b_hex_doc),
			python.MustNewMethod("b2a_hex", b2a_hex, 0, b2a_hex_doc),
			python.MustNewMethod("crc32", crc32_, 0, "Compute CRC-32 incrementally."),
			python.MustNewMethod("unhexlify", a2b_hex, 0, unhexlify_doc),
			python.MustNewMethod("hexlify", b2a_hex, 0, hexlify_doc),
			python.MustNewMethod("a2b_qp", a2b_qp, 0, a2b_qp_doc),
			python.MustNewMethod("b2a_qp", b2a_qp, 0, b2a_qp_doc),
		},
		Globals: python.NewStringDictFromItems(python.DictItem{Key: "Incomplete", Value: Incomplete}, python.DictItem{Key: "Error", Value: Error}),
	})
}

func b2a_base64(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		pydata python.Object
		pynewl python.Object = python.True
	)
	err := python.ParseTupleAndKeywords(args, kwargs, "y*|p:binascii.b2a_base64", []string{"data", "newline"}, &pydata, &pynewl)
	if err != nil {
		return nil, err
	}

	var (
		buf     = []byte(pydata.(python.Bytes))
		newline = bool(pynewl.(python.Bool))
	)

	out := base64.StdEncoding.EncodeToString(buf)
	if newline {
		out += "\n"
	}
	return python.Bytes(out), nil
}

func a2b_base64(self python.Object, args python.Tuple) (python.Object, error) {
	var pydata python.Object
	err := python.ParseTuple(args, "s:binascii.a2b_base64", &pydata)
	if err != nil {
		return nil, err
	}

	out, err := base64.StdEncoding.DecodeString(string(pydata.(python.String)))
	if err != nil {
		return nil, python.ExceptionNewf(Error, "could not decode base64 data: %+v", err)
	}

	return python.Bytes(out), nil
}

func crc32_(self python.Object, args python.Tuple) (python.Object, error) {
	var (
		pydata python.Object
		pycrc  python.Object = python.Int(0)
	)

	err := python.ParseTuple(args, "y*|i:binascii.crc32", &pydata, &pycrc)
	if err != nil {
		return nil, err
	}

	crc := crc32.Update(uint32(pycrc.(python.Int)), crc32.IEEETable, []byte(pydata.(python.Bytes)))
	return python.Int(crc), nil

}

const a2b_hex_doc = `Binary data of hexadecimal representation.

hexstr must contain an even number of hex digits (upper or lower case).
This function is also available as "unhexlify()".`

func a2b_hex(self python.Object, args python.Tuple) (python.Object, error) {
	var (
		hexErr hex.InvalidByteError
		pydata python.Object
		src    string
	)
	err := python.ParseTuple(args, "s*:binascii.a2b_hex", &pydata)
	if err != nil {
		return nil, err
	}

	switch v := pydata.(type) {
	case python.String:
		src = string(v)
	case python.Bytes:
		src = string(v)
	}

	o, err := hex.DecodeString(src)
	if err != nil {
		switch {
		case errors.Is(err, hex.ErrLength):
			return nil, python.ExceptionNewf(Error, "Odd-length string")
		case errors.As(err, &hexErr):
			return nil, python.ExceptionNewf(Error, "Non-hexadecimal digit found")
		default:
			return nil, python.ExceptionNewf(Error, "could not decode hex data: %+v", err)
		}
	}

	return python.Bytes(o), nil
}

const b2a_hex_doc = `Hexadecimal representation of binary data.

The return value is a bytes object.  This function is also
available as "hexlify()".`

func b2a_hex(self python.Object, args python.Tuple) (python.Object, error) {
	var pydata python.Object
	err := python.ParseTuple(args, "y*:binascii.b2a_hex", &pydata)
	if err != nil {
		return nil, err
	}

	o := hex.EncodeToString([]byte(pydata.(python.Bytes)))
	return python.Bytes(o), nil
}

const unhexlify_doc = `Binary data of hexadecimal representation.

hexstr must contain an even number of hex digits (upper or lower case).`

const hexlify_doc = `Hexadecimal representation of binary data.

The return value is a bytes object.  This function is also
available as "b2a_hex()".`

const a2b_qp_doc = `Decode a string of qp-encoded data.`

func a2b_qp(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		pydata python.Object
		pyhdr  python.Object = python.Bool(false)
	)
	err := python.ParseTupleAndKeywords(args, kwargs, "y*|p:binascii.a2b_qp", []string{"data", "header"}, &pydata, &pyhdr)
	if err != nil {
		return nil, err
	}

	// TODO(sbinet)
	if pyhdr.(python.Bool) {
		return nil, python.NotImplementedError
	}

	o := new(bytes.Buffer)
	r := quotedprintable.NewReader(bytes.NewReader([]byte(pydata.(python.Bytes))))
	_, err = io.Copy(o, r)
	if err != nil {
		// FIXME(sbinet): decorate the error somehow?
		return nil, err
	}
	return python.Bytes(o.Bytes()), nil
}

const b2a_qp_doc = `Encode a string using quoted-printable encoding.

On encoding, when istext is set, newlines are not encoded, and white
space at end of lines is.  When istext is not set, \r and \n (CR/LF)
are both encoded.  When quotetabs is set, space and tabs are encoded.`

func b2a_qp(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		pydata  python.Object
		pyqtabs python.Object = python.Bool(false)
		pyistxt python.Object = python.Bool(true)
		pyhdr   python.Object = python.Bool(false)
	)
	err := python.ParseTupleAndKeywords(args, kwargs, "y*|ppp:binascii.b2a_qp", []string{"data", "quotetabs", "istext", "header"}, &pydata, &pyqtabs, &pyistxt, &pyhdr)
	if err != nil {
		return nil, err
	}

	if pyqtabs.(python.Bool) {
		return nil, python.NotImplementedError
	}

	if !pyistxt.(python.Bool) {
		return nil, python.NotImplementedError
	}

	if pyhdr.(python.Bool) {
		return nil, python.NotImplementedError
	}

	o := new(bytes.Buffer)
	w := quotedprintable.NewWriter(o)
	_, err = w.Write([]byte(pydata.(python.Bytes)))
	if err != nil {
		// FIXME(sbinet): decorate the error somehow?
		return nil, err
	}
	err = w.Close()
	if err != nil {
		// FIXME(sbinet): decorate the error somehow?
		return nil, err
	}
	return python.Bytes(o.Bytes()), nil
}
