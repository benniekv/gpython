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

// hashFloat returns a stable hash for a Float. Integral floats hash like the
// equal Int (hash(1.0) == hash(1)); other floats hash their IEEE 754 bits.
// SMOKE-FIX: json.dumps of a dict with a float key (2.5) failed while building
// the dict literal with TypeError "unhashable type: 'float'" because
// hashObject had no Float case. FIXME phase 61: reproduce CPython's
// _Py_HashDouble exactly (the 28-bit chunking modulo 2^61-1); only equality
// consistency is needed today.
func hashFloat(f float64) int64 {
	if f == 0 {
		return 0
	}
	if f == math.Trunc(f) && f >= -9.007199254740992e15 && f <= 9.007199254740992e15 {
		return int64(f)
	}
	bits := math.Float64bits(f)
	var h uint64 = 14695981039346656037
	for i := 0; i < 8; i++ {
		h ^= (bits >> (8 * uint(i))) & 0xff
		h *= 1099511628211
	}
	return int64(h)
}

// hashBigInt returns a stable hash for a BigInt. Values that fit int64 hash
// like the equal Int; the rest hash their decimal text. SMOKE-FIX: json
// encoding of a dict with a BigInt key needed hashObject to accept BigInt.
// FIXME phase 61: reproduce CPython's big-int modular hash exactly.
func hashBigInt(v *BigInt) int64 {
	if (*big.Int)(v).IsInt64() {
		return (*big.Int)(v).Int64()
	}
	s := (*big.Int)(v).String()
	var h uint64 = 14695981039346656037
	for i := 0; i < len(s); i++ {
		h ^= uint64(s[i])
		h *= 1099511628211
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
		return int64(v), nil
	case Float:
		return hashFloat(float64(v)), nil
	case *BigInt:
		return hashBigInt(v), nil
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
