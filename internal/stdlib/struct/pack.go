// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The struct pack and unpack engines.

package pystruct

import (
	"math"

	"github.com/go-python/gpython/internal/pytypes"
)

// packValueCount returns the number of Python values a format consumes.
func packValueCount(p *parsedFormat) int {
	n := 0
	for _, f := range p.fields {
		if f.code != 'x' {
			n++
		}
	}
	return n
}

// putUint writes the low size bytes of u into buf in the given byte order.
func putUint(buf []byte, u uint64, size int, little bool) {
	for i := 0; i < size; i++ {
		if little {
			buf[i] = byte(u >> (8 * uint(i)))
		} else {
			buf[size-1-i] = byte(u >> (8 * uint(i)))
		}
	}
}

// packIntoBuffer packs values according to p into buf, which must be at least
// p.size bytes long.
func packIntoBuffer(p *parsedFormat, buf []byte, values pytypes.Tuple) error {
	want := packValueCount(p)
	if len(values) != want {
		return structValueError("pack expected %d items for packing (got %d)", want, len(values))
	}
	vi := 0
	for _, f := range p.fields {
		if f.code == 'x' {
			continue
		}
		val := values[vi]
		vi++
		off := f.offset
		switch f.code {
		case 'c':
			b, ok := val.(pytypes.Bytes)
			if !ok || len(b) != 1 {
				return structValueError("char format requires a bytes object of length 1")
			}
			buf[off] = b[0]
		case 's':
			data, err := structStringData(val, f.code)
			if err != nil {
				return err
			}
			n := len(data)
			if n > f.count {
				n = f.count
			}
			copy(buf[off:off+n], data[:n])
		case 'p':
			data, err := structStringData(val, f.code)
			if err != nil {
				return err
			}
			maxLen := f.count - 1
			if maxLen < 0 {
				maxLen = 0
			}
			n := len(data)
			if n > maxLen {
				n = maxLen
			}
			if f.count > 0 {
				buf[off] = byte(n)
				copy(buf[off+1:off+1+n], data[:n])
			}
		case '?':
			truth, err := pytypes.MakeBool(val)
			if err != nil {
				return err
			}
			if truth == pytypes.Object(pytypes.True) {
				buf[off] = 1
			}
		case 'e':
			x, err := floatObject(val)
			if err != nil {
				return err
			}
			h, err := float64ToFloat16(x)
			if err != nil {
				return err
			}
			hi, lo := halfBytes(h, p.little())
			buf[off] = hi
			buf[off+1] = lo
		case 'f':
			x, err := floatObject(val)
			if err != nil {
				return err
			}
			putUint(buf[off:off+4], uint64(math.Float32bits(float32(x))), 4, p.little())
		case 'd':
			x, err := floatObject(val)
			if err != nil {
				return err
			}
			putUint(buf[off:off+8], math.Float64bits(x), 8, p.little())
		default:
			x, err := intObject(val)
			if err != nil {
				return err
			}
			size, _, _ := sizeAlign(f.code, p.native())
			enc := make([]byte, size)
			if err := encodeInt(enc, f.code, p.native(), p.little(), x); err != nil {
				return err
			}
			copy(buf[off:off+size], enc)
		}
	}
	return nil
}

// packValues packs values into a new bytes object.
func packValues(p *parsedFormat, values pytypes.Tuple) (pytypes.Bytes, error) {
	buf := make([]byte, p.size)
	if err := packIntoBuffer(p, buf, values); err != nil {
		return nil, err
	}
	return pytypes.Bytes(buf), nil
}

// getUint reads a little or big endian unsigned integer from data.
func getUint(data []byte, little bool) uint64 {
	var u uint64
	n := len(data)
	for i := 0; i < n; i++ {
		var b byte
		if little {
			b = data[i]
		} else {
			b = data[n-1-i]
		}
		u |= uint64(b) << (8 * uint(i))
	}
	return u
}

// unpackValues unpacks a buffer of exactly p.size bytes into a tuple.
func unpackValues(p *parsedFormat, data []byte) (pytypes.Tuple, error) {
	values := make(pytypes.Tuple, 0, packValueCount(p))
	for _, f := range p.fields {
		if f.code == 'x' {
			continue
		}
		off := f.offset
		switch f.code {
		case 'c':
			values = append(values, pytypes.Bytes([]byte{data[off]}))
		case 's':
			out := make([]byte, f.count)
			copy(out, data[off:off+f.count])
			values = append(values, pytypes.Bytes(out))
		case 'p':
			n := int(data[off])
			maxLen := f.count - 1
			if maxLen < 0 {
				maxLen = 0
			}
			if n > maxLen {
				n = maxLen
			}
			out := make([]byte, n)
			copy(out, data[off+1:off+1+n])
			values = append(values, pytypes.Bytes(out))
		case '?':
			values = append(values, pytypes.NewBool(data[off] != 0))
		case 'e':
			h := parseHalfBytes(data[off], data[off+1], p.little())
			values = append(values, pytypes.Float(float16ToFloat64(h)))
		case 'f':
			u := uint32(getUint(data[off:off+4], p.little()))
			values = append(values, pytypes.Float(math.Float32frombits(u)))
		case 'd':
			u := getUint(data[off:off+8], p.little())
			values = append(values, pytypes.Float(math.Float64frombits(u)))
		default:
			size, _, _ := sizeAlign(f.code, p.native())
			values = append(values, decodeInt(data[off:off+size], f.code, p.native(), p.little()))
		}
	}
	return values, nil
}

// unpackExact unpacks data, which must have exactly p.size bytes.
func unpackExact(p *parsedFormat, data []byte) (pytypes.Tuple, error) {
	if len(data) != p.size {
		return nil, structValueError("unpack requires a buffer of %d bytes", p.size)
	}
	return unpackValues(p, data)
}

// checkOffset normalises a negative offset against length, following
// CPython's _struct offset rules.
func checkOffset(obj pytypes.Object, length int) (int, error) {
	off, err := indexValue(obj)
	if err != nil {
		return 0, err
	}
	if off < 0 {
		off += length
	}
	return off, nil
}

// unpackFromSlice unpacks p from data at offset.
func unpackFromSlice(p *parsedFormat, data []byte, offsetObj pytypes.Object) (pytypes.Tuple, error) {
	off, err := checkOffset(offsetObj, len(data))
	if err != nil {
		return nil, err
	}
	if off < 0 || off+p.size > len(data) {
		return nil, structValueError(
			"unpack_from requires a buffer of at least %d bytes for unpacking %d bytes at offset %d (actual buffer size is %d)",
			off+p.size, p.size, off, len(data))
	}
	return unpackValues(p, data[off:off+p.size])
}

// packIntoSlice writes packed values into data at offset.
func packIntoSlice(p *parsedFormat, data []byte, offsetObj pytypes.Object, values pytypes.Tuple) error {
	off, err := checkOffset(offsetObj, len(data))
	if err != nil {
		return err
	}
	if off < 0 || off+p.size > len(data) {
		return structValueError(
			"pack_into requires a buffer of at least %d bytes for packing %d bytes at offset %d (actual buffer size is %d)",
			off+p.size, p.size, off, len(data))
	}
	return packIntoBuffer(p, data[off:], values)
}
