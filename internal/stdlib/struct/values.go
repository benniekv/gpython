// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Value conversion between Python objects and the struct field encodings.

package pystruct

import (
	"math"
	"math/big"

	"github.com/go-python/gpython/internal/pytypes"
)

// structValueError raises a struct.error with the given message.
func structValueError(format string, args ...interface{}) error {
	return pytypes.ExceptionNewf(structError, format, args...)
}

// indexValue converts a Python integer-like object to a Go int, matching
// CPython 3.15's PyNumber_AsSsize_t error text.
func indexValue(obj pytypes.Object) (int, error) {
	switch v := obj.(type) {
	case pytypes.Int:
		return int(v), nil
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case *pytypes.BigInt:
		return v.GoInt()
	}
	if _, ok := obj.(pytypes.I__index__); ok {
		n, err := pytypes.IndexInt(obj)
		if err != nil {
			return 0, err
		}
		return n, nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"'%s' object cannot be interpreted as an integer", obj.Type().Name)
}

// intObject converts a Python object to a big.Int for integer format packing.
// Only int, bool and bigint are accepted; other objects raise CPython's
// "required argument is not an integer" struct.error.
func intObject(obj pytypes.Object) (*big.Int, error) {
	switch v := obj.(type) {
	case pytypes.Bool:
		if v {
			return big.NewInt(1), nil
		}
		return big.NewInt(0), nil
	case pytypes.Int:
		return big.NewInt(int64(v)), nil
	case *pytypes.BigInt:
		return (*big.Int)(v), nil
	}
	return nil, structValueError("required argument is not an integer")
}

// floatObject converts a Python object to a float64 for e/f/d packing.
func floatObject(obj pytypes.Object) (float64, error) {
	switch v := obj.(type) {
	case pytypes.Float:
		return float64(v), nil
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case pytypes.Int:
		return float64(v), nil
	case *pytypes.BigInt:
		f, err := v.Float()
		if err != nil {
			return 0, err
		}
		return float64(f), nil
	}
	return 0, structValueError("required argument is not a float")
}

// intFromBig turns a mathematical integer into pytypes.Int when it fits the
// Go int, otherwise a pytypes.BigInt.
func intFromBig(x *big.Int) pytypes.Object {
	if x.IsInt64() {
		return pytypes.Int(x.Int64())
	}
	return (*pytypes.BigInt)(x)
}

// float16ToFloat64 decodes IEEE 754 binary16.
func float16ToFloat64(h uint16) float64 {
	sign := uint64(h>>15) << 63
	exp := int((h >> 10) & 0x1f)
	mant := uint64(h & 0x3ff)
	if exp == 0x1f {
		if mant != 0 {
			bits := sign | uint64(0x7ff0000000000000) | (mant << 42)
			return math.Float64frombits(bits)
		}
		return math.Float64frombits(sign | uint64(0x7ff0000000000000))
	}
	if exp == 0 {
		if mant == 0 {
			return math.Float64frombits(sign)
		}
		f := math.Ldexp(float64(mant), -24)
		if sign != 0 {
			f = -f
		}
		return f
	}
	f := math.Ldexp(float64(1024+mant), exp-25)
	if sign != 0 {
		f = -f
	}
	return f
}

// float64ToFloat16 encodes value as IEEE 754 binary16 with round-to-nearest,
// ties-to-even, raising CPython 3.15's OverflowError above the finite range.
func float64ToFloat16(f float64) (uint16, error) {
	bits := math.Float64bits(f)
	sign := uint16((bits >> 48) & 0x8000)
	exp := int((bits>>52)&0x7ff) - 1023
	mant := bits & 0x000fffffffffffff
	if (bits>>52)&0x7ff == 0x7ff {
		return sign | 0x7c00 | uint16(mant>>42)&0x3ff, nil
	}
	if bits<<1 == 0 {
		return sign, nil
	}
	if exp > 15 {
		return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
			"float too large to pack with e format")
	}
	if exp >= -14 {
		halfMant := mant >> 42
		rem := mant & ((uint64(1) << 42) - 1)
		half := uint64(1) << 41
		if rem > half || (rem == half && halfMant&1 == 1) {
			halfMant++
			if halfMant == 1<<10 {
				halfMant = 0
				exp++
				if exp > 15 {
					return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
						"float too large to pack with e format")
				}
			}
		}
		return sign | uint16(exp+15)<<10 | uint16(halfMant), nil
	}
	// Subnormal half: round (2^52 + mant) / 2^(28-exp).
	shift := uint(28 - exp)
	if shift >= 54 {
		return sign, nil
	}
	sig := (uint64(1) << 52) | mant
	q := sig >> shift
	rem := sig & ((uint64(1) << shift) - 1)
	half := uint64(1) << (shift - 1)
	if rem > half || (rem == half && q&1 == 1) {
		q++
	}
	if q >= 0x400 {
		return sign | 0x0400, nil
	}
	return sign | uint16(q), nil
}

// halfBytes returns the two bytes of h in the format's byte order.
func halfBytes(h uint16, little bool) (byte, byte) {
	if little {
		return byte(h), byte(h >> 8)
	}
	return byte(h >> 8), byte(h)
}

// parseHalfBytes decodes two bytes in the format's byte order.
func parseHalfBytes(hi, lo byte, little bool) uint16 {
	if little {
		return uint16(hi) | uint16(lo)<<8
	}
	return uint16(lo) | uint16(hi)<<8
}

// describeIntRange returns CPython's min/max text for an integer field.
func intRange(code byte, native bool) (signed bool, bits int) {
	signed = true
	switch code {
	case 'b', 'h', 'i', 'q', 'n':
		signed = true
	case 'B', 'H', 'I', 'Q', 'N', 'P':
		signed = false
	case 'l':
		if native {
			bits = 64
		} else {
			bits = 32
		}
		return true, bits
	case 'L':
		if native {
			bits = 64
		} else {
			bits = 32
		}
		return false, bits
	}
	size, _, _ := sizeAlign(code, native)
	bits = size * 8
	return signed, bits
}

// checkIntRange validates value for a field and returns its encoded bits.
func checkIntRange(code byte, native bool, value *big.Int) (uint64, error) {
	signed, bits := intRange(code, native)
	var minVal, maxVal *big.Int
	one := big.NewInt(1)
	if signed {
		maxVal = new(big.Int).Sub(new(big.Int).Lsh(one, uint(bits-1)), one)
		minVal = new(big.Int).Neg(new(big.Int).Lsh(one, uint(bits-1)))
	} else {
		maxVal = new(big.Int).Sub(new(big.Int).Lsh(one, uint(bits)), one)
		minVal = big.NewInt(0)
	}
	if value.Cmp(minVal) < 0 || value.Cmp(maxVal) > 0 {
		return 0, structValueError("'%c' format requires %s <= number <= %s",
			rune(code), minVal.String(), maxVal.String())
	}
	if value.Sign() < 0 {
		mod := new(big.Int).Lsh(one, uint(bits))
		pos := new(big.Int).Add(value, mod)
		return pos.Uint64(), nil
	}
	return value.Uint64(), nil
}

// encodeInt writes value in the format's byte order into buf.
func encodeInt(buf []byte, code byte, native, little bool, value *big.Int) error {
	u, err := checkIntRange(code, native, value)
	if err != nil {
		return err
	}
	size, _, _ := sizeAlign(code, native)
	for i := 0; i < size; i++ {
		if little {
			buf[i] = byte(u >> (8 * uint(i)))
		} else {
			buf[size-1-i] = byte(u >> (8 * uint(i)))
		}
	}
	return nil
}

// decodeInt reads an integer field from buf.
func decodeInt(buf []byte, code byte, native, little bool) pytypes.Object {
	size, _, _ := sizeAlign(code, native)
	var u uint64
	for i := 0; i < size; i++ {
		var b byte
		if little {
			b = buf[i]
		} else {
			b = buf[size-1-i]
		}
		u |= uint64(b) << (8 * uint(i))
	}
	signed, bits := intRange(code, native)
	x := new(big.Int)
	if !signed {
		x.SetUint64(u)
		return intFromBig(x)
	}
	if bits < 64 {
		shift := uint(64 - bits)
		s := int64(u<<shift) >> shift
		return pytypes.Int(s)
	}
	s := int64(u)
	if s < 0 {
		x.SetInt64(s)
	} else {
		x.SetUint64(u)
	}
	return intFromBig(x)
}

// bytesLikeData returns the bytes of a buffer argument (bytes, bytearray or
// memoryview), with CPython's TypeError text for anything else.
func bytesLikeData(obj pytypes.Object) ([]byte, error) {
	switch v := obj.(type) {
	case pytypes.Bytes:
		return []byte(v), nil
	case *pytypes.ByteArray:
		return v.SreBuffer(), nil
	case *pytypes.MemoryView:
		b, err := v.M__bytes__()
		if err != nil {
			return nil, err
		}
		return []byte(b.(pytypes.Bytes)), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.TypeError,
		"a bytes-like object is required, not '%s'", obj.Type().Name)
}

// structStringData returns the bytes argument of an s/p format. CPython 3.15
// accepts bytes and bytearray here but not memoryview.
func structStringData(obj pytypes.Object, code byte) ([]byte, error) {
	switch v := obj.(type) {
	case pytypes.Bytes:
		return []byte(v), nil
	case *pytypes.ByteArray:
		return v.SreBuffer(), nil
	}
	return nil, structValueError("argument for '%c' must be a bytes object", rune(code))
}
