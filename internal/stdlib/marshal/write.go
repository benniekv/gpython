// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package marshal

import (
	"encoding/binary"
	"fmt"
	"io"
	"math"
	"math/big"

	"github.com/go-python/gpython/internal/pytypes"
)

// WriteObject writes obj to w in gpython's marshal format, the inverse of
// ReadObject.
//
// The format is the reader's 3.4-style format without FLAG_REF sharing;
// objects are written as trees. The supported values are None, True, False,
// Ellipsis, pytypes.Int, pytypes.BigInt, pytypes.Float, pytypes.Complex, pytypes.String, pytypes.Bytes,
// pytypes.Tuple, pytypes.List and *pytypes.Code. Set and FrozenSet are rejected because the
// marshal reader does not reconstruct them and their Go item maps are not
// exported; pytypes.Bytes is written as TYPE_STRING, which the current reader
// decodes as pytypes.String.
func WriteObject(w io.Writer, obj pytypes.Object) error {
	switch v := obj.(type) {
	case nil:
		return fmt.Errorf("marshal: cannot write nil object")
	case pytypes.NoneType:
		return writeByte(w, TYPE_NONE)
	case pytypes.Bool:
		if bool(v) {
			return writeByte(w, TYPE_TRUE)
		}
		return writeByte(w, TYPE_FALSE)
	case pytypes.EllipsisType:
		return writeByte(w, TYPE_ELLIPSIS)
	case pytypes.Int:
		if v < math.MinInt32 || v > math.MaxInt32 {
			return writeLong(w, big.NewInt(int64(v)))
		}
		return writeSmallInt(w, int32(v))
	case *pytypes.BigInt:
		return writeLong(w, (*big.Int)(v))
	case pytypes.Float:
		if err := writeByte(w, TYPE_BINARY_FLOAT); err != nil {
			return err
		}
		return binary.Write(w, binary.LittleEndian, math.Float64bits(float64(v)))
	case pytypes.Complex:
		if err := writeByte(w, TYPE_BINARY_COMPLEX); err != nil {
			return err
		}
		if err := binary.Write(w, binary.LittleEndian, math.Float64bits(real(complex128(v)))); err != nil {
			return err
		}
		return binary.Write(w, binary.LittleEndian, math.Float64bits(imag(complex128(v))))
	case pytypes.String:
		if err := writeByte(w, TYPE_UNICODE); err != nil {
			return err
		}
		if err := writeInt32(w, int32(len(v))); err != nil {
			return err
		}
		_, err := io.WriteString(w, string(v))
		return err
	case pytypes.Bytes:
		if err := writeByte(w, TYPE_STRING); err != nil {
			return err
		}
		if err := writeInt32(w, int32(len(v))); err != nil {
			return err
		}
		_, err := w.Write([]byte(v))
		return err
	case pytypes.Tuple:
		if err := writeByte(w, TYPE_TUPLE); err != nil {
			return err
		}
		if err := writeInt32(w, int32(len(v))); err != nil {
			return err
		}
		for _, item := range v {
			if err := WriteObject(w, item); err != nil {
				return err
			}
		}
		return nil
	case *pytypes.List:
		if err := writeByte(w, TYPE_LIST); err != nil {
			return err
		}
		if err := writeInt32(w, int32(len(v.Items))); err != nil {
			return err
		}
		for _, item := range v.Items {
			if err := WriteObject(w, item); err != nil {
				return err
			}
		}
		return nil
	case *pytypes.Code:
		return writeCode(w, v)
	default:
		return fmt.Errorf("marshal: unsupported type %T", obj)
	}
}

// writeByte writes one type byte.
func writeByte(w io.Writer, b byte) error {
	_, err := w.Write([]byte{b})
	return err
}

// writeInt32 writes a little-endian int32.
func writeInt32(w io.Writer, v int32) error {
	return binary.Write(w, binary.LittleEndian, v)
}

// writeSmallInt writes a TYPE_INT object.
func writeSmallInt(w io.Writer, v int32) error {
	if err := writeByte(w, TYPE_INT); err != nil {
		return err
	}
	return writeInt32(w, v)
}

// writeLong writes a non-negative big.Int as TYPE_LONG using 15-bit digits.
func writeLong(w io.Writer, v *big.Int) error {
	if v.Sign() < 0 {
		return fmt.Errorf("marshal: negative big integers are not supported")
	}
	if v.IsInt64() {
		n := v.Int64()
		if n >= math.MinInt32 && n <= math.MaxInt32 {
			return writeSmallInt(w, int32(n))
		}
	}
	// Collect 15-bit digits least significant first, then reverse to match
	// ReadObject, which consumes digits most significant first.
	base := big.NewInt(1 << PyLong_MARSHAL_SHIFT)
	q := new(big.Int).Set(v)
	var digits []int16
	for q.Sign() > 0 {
		r := new(big.Int)
		q.QuoRem(q, base, r)
		digits = append(digits, int16(r.Int64()))
	}
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}
	if err := writeByte(w, TYPE_LONG); err != nil {
		return err
	}
	if err := writeInt32(w, int32(len(digits))); err != nil {
		return err
	}
	for _, d := range digits {
		if err := binary.Write(w, binary.LittleEndian, d); err != nil {
			return err
		}
	}
	return nil
}

// writeCode writes a *pytypes.Code in the field order ReadObject expects.
func writeCode(w io.Writer, c *pytypes.Code) error {
	if err := writeByte(w, TYPE_CODE); err != nil {
		return err
	}
	for _, n := range []int32{c.Argcount, c.Kwonlyargcount, c.Nlocals, c.Stacksize, c.Flags} {
		if err := writeInt32(w, n); err != nil {
			return err
		}
	}
	if err := WriteObject(w, pytypes.String(c.Code)); err != nil {
		return err
	}
	if err := WriteObject(w, c.Consts); err != nil {
		return err
	}
	for _, names := range [][]string{c.Names, c.Varnames, c.Freevars, c.Cellvars} {
		tuple := make(pytypes.Tuple, len(names))
		for i, n := range names {
			tuple[i] = pytypes.String(n)
		}
		if err := WriteObject(w, tuple); err != nil {
			return err
		}
	}
	if err := WriteObject(w, pytypes.String(c.Filename)); err != nil {
		return err
	}
	if err := WriteObject(w, pytypes.String(c.Name)); err != nil {
		return err
	}
	if err := writeInt32(w, c.Firstlineno); err != nil {
		return err
	}
	return WriteObject(w, pytypes.String(c.Lnotab))
}
