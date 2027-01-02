// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// sys.hash_info for Python 3.15 numeric hashing.
//
// The code in internal/pytypes/hash.go follows CPython's _Py_HashDouble,
// _Py_HashComplex and long hash modulo 2**61-1, so the parameters CPython
// reports for a 64-bit siphash13 build are also the ones gpython uses. The
// value is a struct sequence: the nine fields are available as read-only
// attributes and as a tuple-like sequence. This file is named to sort after
// sys.go so its init runs after the sys module has been registered.

package sys

import (
	"fmt"

	"github.com/go-python/gpython/internal/pytypes"
)

// hashInfoType is the type of sys.hash_info.
var hashInfoType = newHashInfoType()

// newHashInfoType builds the hash_info type object named sys.hash_info.
func newHashInfoType() *pytypes.Type {
	t := pytypes.NewType("hash_info", "sys.hash_info(width, modulus, inf, nan, imag, algorithm, hash_bits, seed_bits, cutoff)")
	t.Module = "sys"
	return t
}

// The sys.hash_info field values measured from CPython 3.15.3 on linux/amd64.
const (
	hashWidth     = 64
	hashModulus   = 2305843009213693951
	hashInf       = 314159
	hashNan       = 0
	hashImag      = 1000003
	hashAlgorithm = "siphash13"
	hashBits      = 64
	hashSeedBits  = 128
	hashCutoff    = 0
)

// hashInfo is a sys.hash_info value.
type hashInfo struct{}

// Type returns sys.hash_info.
func (h *hashInfo) Type() *pytypes.Type { return hashInfoType }

// fields returns the nine fields in CPython's sequence order.
func (h *hashInfo) fields() pytypes.Tuple {
	return pytypes.Tuple{
		pytypes.Int(hashWidth),
		pytypes.Int(hashModulus),
		pytypes.Int(hashInf),
		pytypes.Int(hashNan),
		pytypes.Int(hashImag),
		pytypes.String(hashAlgorithm),
		pytypes.Int(hashBits),
		pytypes.Int(hashSeedBits),
		pytypes.Int(hashCutoff),
	}
}

// M__getattr__ exposes width, modulus, inf, nan, imag, algorithm, hash_bits,
// seed_bits and cutoff.
func (h *hashInfo) M__getattr__(name string) (pytypes.Object, error) {
	switch name {
	case "width":
		return pytypes.Int(hashWidth), nil
	case "modulus":
		return pytypes.Int(hashModulus), nil
	case "inf":
		return pytypes.Int(hashInf), nil
	case "nan":
		return pytypes.Int(hashNan), nil
	case "imag":
		return pytypes.Int(hashImag), nil
	case "algorithm":
		return pytypes.String(hashAlgorithm), nil
	case "hash_bits":
		return pytypes.Int(hashBits), nil
	case "seed_bits":
		return pytypes.Int(hashSeedBits), nil
	case "cutoff":
		return pytypes.Int(hashCutoff), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError, "'sys.hash_info' object has no attribute '%s'", name)
}

// M__len__ implements len(sys.hash_info).
func (h *hashInfo) M__len__() (pytypes.Object, error) {
	return pytypes.Int(9), nil
}

// M__iter__ iterates the nine fields.
func (h *hashInfo) M__iter__() (pytypes.Object, error) {
	return pytypes.NewIterator(h.fields()), nil
}

// M__getitem__ implements indexing and slicing of the field sequence.
func (h *hashInfo) M__getitem__(key pytypes.Object) (pytypes.Object, error) {
	return pytypes.GetItem(h.fields(), key)
}

// M__repr__ returns CPython's sys.hash_info(...) repr.
func (h *hashInfo) M__repr__() (pytypes.Object, error) {
	return pytypes.String(fmt.Sprintf(
		"sys.hash_info(width=%d, modulus=%d, inf=%d, nan=%d, imag=%d, algorithm='%s', hash_bits=%d, seed_bits=%d, cutoff=%d)",
		hashWidth, hashModulus, hashInf, hashNan, hashImag, hashAlgorithm, hashBits, hashSeedBits, hashCutoff)), nil
}

// M__str__ returns the same text as repr.
func (h *hashInfo) M__str__() (pytypes.Object, error) { return h.M__repr__() }

// sequenceOther returns the nine-field tuple of other when other is a tuple
// or a sys.hash_info, and ok false otherwise.
func (h *hashInfo) sequenceOther(other pytypes.Object) (pytypes.Tuple, bool) {
	switch o := other.(type) {
	case pytypes.Tuple:
		return o, true
	case *hashInfo:
		return o.fields(), true
	}
	return nil, false
}

// M__eq__ compares the hash_info fields with a tuple or another hash_info.
func (h *hashInfo) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := h.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return pytypes.Tuple(h.fields()).M__eq__(b)
}

// M__ne__ compares the hash_info fields with a tuple or another hash_info.
func (h *hashInfo) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := h.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return pytypes.Tuple(h.fields()).M__ne__(b)
}

// M__lt__ implements sys.hash_info < tuple, lexicographically.
func (h *hashInfo) M__lt__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := h.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return pytypes.Tuple(h.fields()).M__lt__(b)
}

// M__le__ implements sys.hash_info <= tuple, lexicographically.
func (h *hashInfo) M__le__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := h.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return pytypes.Tuple(h.fields()).M__le__(b)
}

// M__gt__ implements sys.hash_info > tuple, lexicographically.
func (h *hashInfo) M__gt__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := h.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return pytypes.Tuple(h.fields()).M__gt__(b)
}

// M__ge__ implements sys.hash_info >= tuple, lexicographically.
func (h *hashInfo) M__ge__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := h.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return pytypes.Tuple(h.fields()).M__ge__(b)
}

// init adds hash_info to the registered sys module. sys.go sorts before this
// file, so the module implementation already exists.
func init() {
	impl := pytypes.GetModuleImpl("sys")
	if impl != nil {
		impl.Globals.Set("hash_info", &hashInfo{})
	}
}

// Interface checks for hashInfo.
var (
	_ pytypes.Object       = (*hashInfo)(nil)
	_ pytypes.I__getattr__ = (*hashInfo)(nil)
	_ pytypes.I__len__     = (*hashInfo)(nil)
	_ pytypes.I__iter__    = (*hashInfo)(nil)
	_ pytypes.I__getitem__ = (*hashInfo)(nil)
	_ pytypes.I__repr__    = (*hashInfo)(nil)
	_ pytypes.I__str__     = (*hashInfo)(nil)
	_ pytypes.I__eq__      = (*hashInfo)(nil)
	_ pytypes.I__ne__      = (*hashInfo)(nil)
	_ pytypes.I__lt__      = (*hashInfo)(nil)
	_ pytypes.I__le__      = (*hashInfo)(nil)
	_ pytypes.I__gt__      = (*hashInfo)(nil)
	_ pytypes.I__ge__      = (*hashInfo)(nil)
)
