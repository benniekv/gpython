// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// hashObject returns the Python hash of the hashable object types.

package pytypes

import (
	"math"
	"math/big"
	"reflect"
)

// hashFloat returns CPython 3.15's float hash, _Py_HashDouble: integral
// floats hash like the equal Int and other floats use the 28-bit chunking
// algorithm modulo 2**61-1.
//
// SMOKE-FIX: random.Random(1.5) seeded a different sequence and hash(1.5)
// returned a value unrelated to CPython's 1152921504606846977; replaced the
// old FNV fallback with CPython's _Py_HashDouble algorithm (covered by
// phase60_prereqs_test.go TestHashFloatCPython and random_probe.py).
func hashFloat(f float64) int64 {
	if f == 0 {
		return 0
	}
	if math.IsInf(f, 1) {
		return 314159
	}
	if math.IsInf(f, -1) {
		return -314159
	}
	if math.IsNaN(f) {
		// Deviation from CPython 3.15: CPython hashes a NaN from the address
		// of the converted double, which varies between processes. gpython
		// hashes the bit pattern instead so hash(nan) is deterministic.
		// FIXME phase 61: no process-stable CPython NaN hash exists; kept as a
		// documented deviation (probes never print a NaN hash).
		bits := math.Float64bits(f)
		var h uint64 = 14695981039346656037
		for i := 0; i < 8; i++ {
			h ^= (bits >> (8 * uint(i))) & 0xff
			h *= 1099511628211
		}
		return int64(h)
	}
	const hashBits = 61
	const modulus uint64 = (1 << hashBits) - 1
	m, e := math.Frexp(f)
	neg := false
	if m < 0 {
		neg = true
		m = -m
	}
	var x uint64
	for m != 0 {
		x = ((x << 28) & modulus) | (x >> (hashBits - 28))
		m *= 268435456.0
		e -= 28
		y := uint64(m)
		m -= float64(y)
		x += y
		if x >= modulus {
			x -= modulus
		}
	}
	var shift int
	if e >= 0 {
		shift = e % hashBits
	} else {
		shift = hashBits - 1 - ((-1 - e) % hashBits)
	}
	x = ((x << uint(shift)) & modulus) | (x >> uint(hashBits-shift))
	h := int64(x)
	if neg {
		h = -h
	}
	if h == -1 {
		h = -2
	}
	return h
}

// pyHashModulus is CPython's _PyHASH_MODULUS, the prime 2**61-1 used for
// integer and float hashing on a 64-bit platform.
const pyHashModulus = int64(1<<61 - 1)

// hashLong returns CPython's hash for the integer value x: the absolute value
// reduced modulo 2**61-1, negated for a negative x, with -1 mapped to -2.
func hashLong(x *big.Int) int64 {
	if x.Sign() == 0 {
		return 0
	}
	neg := x.Sign() < 0
	m := new(big.Int).Abs(x)
	m.Mod(m, big.NewInt(pyHashModulus))
	h := int64(m.Uint64())
	if neg {
		h = -h
	}
	if h == -1 {
		h = -2
	}
	return h
}

// hashBigInt returns CPython 3.15's hash for a BigInt through the shared
// big-integer modular hash.
func hashBigInt(v *BigInt) int64 {
	return hashLong((*big.Int)(v))
}

// hashComplex returns CPython 3.15's _Py_HashComplex: the real hash plus
// _PyHASH_IMAG (1000003) times the imaginary hash, wrapped to a signed word,
// with -1 mapped to -2.
func hashComplex(z complex128) int64 {
	re := hashFloat(real(z))
	im := hashFloat(imag(z))
	h := uint64(re) + 1000003*uint64(im)
	if int64(h) == -1 {
		return -2
	}
	return int64(h)
}

// pointerHash returns a stable identity-based hash for a Go-backed object
// whose CPython counterpart is hashable by identity (functions, bound methods
// and builtin method objects). It is used by the M__hash__ implementations of
// those types; equal objects must be the same instance.
func pointerHash(obj Object) (Object, error) {
	return Int(reflect.ValueOf(obj).Pointer()), nil
}

// hashObject computes a stable hash for the runtime objects gpython can hash.
// CPython 3.15 uses SipHash for strings and object addresses for types;
// gpython's values are not bit-identical (hash() for strings is not
// randomised), but equal GenericAlias and UnionType values hash equal, which
// is the contract equality/hash tests rely on.
func hashObject(obj Object) (int64, error) {
	switch v := obj.(type) {
	case *GenericAlias:
		h0, err := hashObject(v.Origin)
		if err != nil {
			return 0, err
		}
		h1, err := hashObject(v.Args)
		if err != nil {
			return 0, err
		}
		return h0 ^ h1, nil
	case *UnionType:
		var h int64
		for _, arg := range v.Args {
			ah, err := hashObject(arg)
			if err != nil {
				return 0, err
			}
			// XOR each argument's skewed hash so unions with the same
			// arguments in any order hash equal, as CPython's frozenset hash
			// requires. The combination must not depend on the previous
			// accumulated value to stay commutative.
			h ^= ah * 1000003
		}
		return h, nil
	case *Type:
		// A Python class instance with a __hash__ attribute uses it: a
		// method is called, and None means the class is unhashable. Classes
		// without one keep the Go identity hash.
		if v.ObjectType != nil && v.ObjectType != TypeType && !v.IsClass() {
			if attr := v.ObjectType.Lookup("__hash__"); attr != nil {
				if attr == None {
					return 0, ExceptionNewf(TypeError, "unhashable type: '%s'", v.ObjectType.DisplayName())
				}
				fn := attr
				if getter, ok := attr.(I__get__); ok {
					bound, err := getter.M__get__(v, v.ObjectType)
					if err != nil {
						return 0, err
					}
					fn = bound
				}
				out, err := Call(fn, nil, StringDict{})
				if err != nil {
					return 0, err
				}
				if i, ok := out.(Int); ok {
					return int64(i), nil
				}
			}
		}
		return int64(reflect.ValueOf(v).Pointer()), nil
	case NoneType:
		return 0x4e6f6e65, nil
	case EllipsisType:
		return 0x456c6c69, nil
	case Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case Int:
		return hashLong(big.NewInt(int64(v))), nil
	case Float:
		return hashFloat(float64(v)), nil
	case *BigInt:
		return hashBigInt(v), nil
	case Complex:
		return hashComplex(complex128(v)), nil
	case String:
		// FNV-1a; deterministic, unlike CPython's randomised SipHash.
		var h uint64 = 14695981039346656037
		for i := 0; i < len(v); i++ {
			h ^= uint64(v[i])
			h *= 1099511628211
		}
		return int64(h), nil
	case Bytes:
		// FNV-1a, like String; bytes is hashable in CPython and re.Pattern
		// hashes its source pattern.
		var h uint64 = 14695981039346656037
		for i := 0; i < len(v); i++ {
			h ^= uint64(v[i])
			h *= 1099511628211
		}
		return int64(h), nil
	case Tuple:
		var h int64 = 0x345678
		for _, item := range v {
			ih, err := hashObject(item)
			if err != nil {
				return 0, err
			}
			h = (h * 1000003) ^ ih
		}
		return h, nil
	}
	if h, ok := obj.(I__hash__); ok {
		res, err := h.M__hash__()
		if err != nil {
			return 0, err
		}
		if i, ok := res.(Int); ok {
			return int64(i), nil
		}
	}
	return 0, ExceptionNewf(TypeError, "unhashable type: '%s'", obj.Type().Name)
}
