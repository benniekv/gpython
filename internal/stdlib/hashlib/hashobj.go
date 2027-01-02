// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The shared Python hash object and type setup used by the phase 60 hash
// accelerators (_md5, _sha1, _sha2, _sha3, _blake2 and _hashlib).

package hashlib

import (
	"encoding/hex"
	"fmt"
	"io"
	"math/big"

	"github.com/go-python/gpython/internal/pytypes"
)

// Hash is a Python hash object backed by a HashCore or an XOFStream.
type Hash struct {
	typ        *pytypes.Type
	name       string
	blockSize  int
	digestSize int
	core       HashCore
	xof        XOFStream
}

// Type returns the Python type object of the hash.
func (h *Hash) Type() *pytypes.Type { return h.typ }

// Name returns the algorithm name exposed by the name attribute.
func (h *Hash) Name() string { return h.name }

// DigestSize returns the digest_size attribute in bytes.
func (h *Hash) DigestSize() int { return h.digestSize }

// BlockSize returns the block_size attribute in bytes.
func (h *Hash) BlockSize() int { return h.blockSize }

// M__repr__ returns CPython's address-style repr.
func (h *Hash) M__repr__() (pytypes.Object, error) {
	if h.typ.Module == "_hashlib" {
		return pytypes.String(fmt.Sprintf("<%s %s object @ %p>", h.name, h.typ.DisplayName(), h)), nil
	}
	return pytypes.String(fmt.Sprintf("<%s object at %p>", h.typ.DisplayName(), h)), nil
}

// NewFixedHashType creates the Python type of a fixed-length hash object.
// extra holds constant attributes (for example the BLAKE2 MAX_* values and the
// SHA-3 _capacity_bits/_rate_bits/_suffix values) exposed on the type and its
// instances. The type cannot be instantiated directly; the owning accelerator
// installs its constructor.
func NewFixedHashType(typeName, module, doc, updateDoc string, extra map[string]pytypes.Object) *pytypes.Type {
	return newHashType(typeName, module, doc, updateDoc, extra, false)
}

// NewXOFHashType creates the Python type of an extendable-output hash object.
func NewXOFHashType(typeName, module, doc, updateDoc string, extra map[string]pytypes.Object) *pytypes.Type {
	return newHashType(typeName, module, doc, updateDoc, extra, true)
}

// newHashType builds a hash type and installs its methods and attributes.
func newHashType(typeName, module, doc, updateDoc string, extra map[string]pytypes.Object, xof bool) *pytypes.Type {
	t := pytypes.NewTypeInModule(typeName, module, doc)
	fullName := module + "." + typeName
	t.Dict.Set("update", pytypes.MustNewMethod("update", hashUpdateMethod, 0, updateDoc))
	if xof {
		t.Dict.Set("digest", pytypes.MustNewMethod("digest", hashXOFTakeMethod("digest"), 0,
			"Return the digest value as a bytes object."))
		t.Dict.Set("hexdigest", pytypes.MustNewMethod("hexdigest", hashXOFTakeMethod("hexdigest"), 0,
			"Return the digest value as a string of hexadecimal digits."))
	} else {
		t.Dict.Set("digest", pytypes.MustNewMethod("digest", hashDigestMethod, 0,
			"Return the digest value as a bytes object."))
		t.Dict.Set("hexdigest", pytypes.MustNewMethod("hexdigest", hashHexdigestMethod, 0,
			"Return the digest value as a string of hexadecimal digits."))
	}
	t.Dict.Set("copy", pytypes.MustNewMethod("copy", hashCopyMethod, 0, ""))
	t.Dict.Set("name", readonlyProperty(fullName, "name", func(h *Hash) pytypes.Object {
		return pytypes.String(h.name)
	}))
	t.Dict.Set("block_size", readonlyProperty(fullName, "block_size", func(h *Hash) pytypes.Object {
		return pytypes.Int(h.blockSize)
	}))
	t.Dict.Set("digest_size", readonlyProperty(fullName, "digest_size", func(h *Hash) pytypes.Object {
		return pytypes.Int(h.digestSize)
	}))
	for name, value := range extra {
		t.Dict.Set(name, value)
	}
	t.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot create '%s' instances", fullName)
	}
	return t
}

// ReadOnlyConstant returns a read-only property exposing value with CPython's
// not-writable AttributeError text for fullName and attr.
func ReadOnlyConstant(fullName, attr string, value pytypes.Object) *pytypes.Property {
	notWritable := func() error {
		return pytypes.ExceptionNewf(pytypes.AttributeError,
			"attribute '%s' of '%s' objects is not writable", attr, fullName)
	}
	return &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return value, nil },
		Fset: func(self, v pytypes.Object) error { return notWritable() },
		Fdel: func(self pytypes.Object) error { return notWritable() },
	}
}

// readonlyProperty builds a read-only property with CPython's not-writable
// AttributeError text for module.typeName.
func readonlyProperty(fullName, attr string, get func(*Hash) pytypes.Object) *pytypes.Property {
	notWritable := func() error {
		return pytypes.ExceptionNewf(pytypes.AttributeError,
			"attribute '%s' of '%s' objects is not writable", attr, fullName)
	}
	return &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return get(self.(*Hash)), nil
		},
		Fset: func(self, value pytypes.Object) error { return notWritable() },
		Fdel: func(self pytypes.Object) error { return notWritable() },
	}
}

// NewHash creates a fresh instance of typ for the algorithm alg.
func NewHash(typ *pytypes.Type, alg *Alg) *Hash {
	if alg.NewXOF != nil {
		return &Hash{typ: typ, name: alg.Name, blockSize: alg.BlockSize,
			digestSize: alg.DigestSize, xof: alg.NewXOF()}
	}
	return &Hash{typ: typ, name: alg.Name, blockSize: alg.BlockSize,
		digestSize: alg.DigestSize, core: alg.New()}
}

// NewFixedHash creates a hash instance for a custom algorithm with an already
// built core, used by _blake2 for its parameterised constructors.
func NewFixedHash(typ *pytypes.Type, name string, blockSize, digestSize int, core HashCore) *Hash {
	return &Hash{typ: typ, name: name, blockSize: blockSize, digestSize: digestSize, core: core}
}

// WriteHashData absorbs data into h.
func WriteHashData(h *Hash, data []byte) error {
	if h.xof != nil {
		_, err := h.xof.Write(data)
		return err
	}
	_, err := h.core.Write(data)
	return err
}

// hashOf extracts the Hash receiver of a bound hash method.
func hashOf(self pytypes.Object) *Hash {
	return self.(*Hash)
}

// hashUpdateMethod implements hash.update(data).
func hashUpdateMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	h := hashOf(self)
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s.update() takes no keyword arguments", h.typ.Name)
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s.update() takes exactly one argument (%d given)", h.typ.Name, len(args))
	}
	data, err := BytesLikeHash(args[0])
	if err != nil {
		return nil, err
	}
	if h.xof != nil {
		if _, err := h.xof.Write(data); err != nil {
			return nil, err
		}
	} else if _, err := h.core.Write(data); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// hashDigestMethod implements hash.digest() for fixed-length hashes.
func hashDigestMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	h := hashOf(self)
	if err := noArgs(h.typ.Name, "digest", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Bytes(h.core.Sum(nil)), nil
}

// hashHexdigestMethod implements hash.hexdigest() for fixed-length hashes.
func hashHexdigestMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	h := hashOf(self)
	if err := noArgs(h.typ.Name, "hexdigest", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.String(hex.EncodeToString(h.core.Sum(nil))), nil
}

// noArgs raises CPython's argument errors for a no-argument hash method.
func noArgs(typeName, method string, args pytypes.Tuple, kwargs pytypes.StringDict) error {
	if kwargs.Len() != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"%s.%s() takes no keyword arguments", typeName, method)
	}
	if len(args) != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"%s.%s() takes no arguments (%d given)", typeName, method, len(args))
	}
	return nil
}

// hashCopyMethod implements hash.copy().
func hashCopyMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	h := hashOf(self)
	if h.typ.Module == "_hashlib" {
		if err := noArgs(h.typ.Name, "copy", args, kwargs); err != nil {
			return nil, err
		}
	} else if len(args) != 0 || kwargs.Len() != 0 {
		// SMOKE-FIX: HASH.copy(1) said "HASH.copy() takes no arguments (1
		// given)" while md5/sha3/blake2 said "copy() takes no arguments";
		// keep the per-family messages measured on python3.15 (covered by
		// hashlib_probe.py and blake2_probe.py).
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "copy() takes no arguments")
	}
	clone := *h
	if h.xof != nil {
		clone.xof = h.xof.Clone()
	} else {
		clone.core = h.core.Clone()
	}
	return &clone, nil
}

// hashXOFTakeMethod builds the digest(length) or hexdigest(length) method of
// an extendable-output hash.
func hashXOFTakeMethod(method string) func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		h := hashOf(self)
		// SMOKE-FIX: SHAKE digest/length argument errors differed from
		// CPython (digest(1,2) reported "positional argument (2 given)" and
		// digest(size=2) reported "unexpected keyword argument 'size'");
		// match CPython's clinic messages (covered by sha3_probe.py).
		if total := len(args) + kwargs.Len(); total > 1 {
			if len(args) == 0 {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"%s() takes at most 1 keyword argument (%d given)", method, kwargs.Len())
			}
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() takes at most 1 argument (%d given)", method, total)
		}
		var lengthObj pytypes.Object
		if len(args) == 1 {
			lengthObj = args[0]
		} else if v, ok := kwargs.Get("length"); ok {
			lengthObj = v
		}
		if lengthObj == nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() missing required argument 'length' (pos 1)", method)
		}
		length, err := lengthArg(lengthObj)
		if err != nil {
			return nil, err
		}
		clone := h.xof.Clone()
		out := make([]byte, length)
		if _, err := io.ReadFull(xofReader{clone}, out); err != nil {
			return nil, err
		}
		if method == "hexdigest" {
			return pytypes.String(hex.EncodeToString(out)), nil
		}
		return pytypes.Bytes(out), nil
	}
}

// xofReader adapts an XOFStream to io.Reader.
type xofReader struct{ s XOFStream }

// Read fills p from the XOF stream.
func (r xofReader) Read(p []byte) (int, error) { return r.s.Read(p) }

// lengthArg converts a digest()/hexdigest() length argument: CPython's
// negative check and PyLong conversion errors.
func lengthArg(obj pytypes.Object) (int, error) {
	n, err := intArg(obj)
	if err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, pytypes.ExceptionNewf(pytypes.ValueError, "length cannot be negative")
	}
	if n > int64(^uint(0)>>1) {
		return 0, pytypes.ExceptionNewf(pytypes.OverflowError, "length is too large")
	}
	return int(n), nil
}

// BytesLikeHash converts a hash data or update argument to bytes with
// CPython's hash-object error texts.
func BytesLikeHash(obj pytypes.Object) ([]byte, error) {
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
	case pytypes.String:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Strings must be encoded before hashing")
	}
	return nil, pytypes.ExceptionNewf(pytypes.TypeError, "object supporting the buffer API required")
}

// BytesLike converts a bytes-like argument to bytes with CPython's
// "a bytes-like object is required, not 'type'" error.
func BytesLike(obj pytypes.Object) ([]byte, error) {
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

// ParseSingleDataArg parses the (data=b”, *, usedforsecurity=True) signature
// shared by the _md5, _sha1, _sha2 and _sha3 constructors and returns the
// data bytes. name is the constructor name used in the error texts.
func ParseSingleDataArg(name string, args pytypes.Tuple, kwargs pytypes.StringDict) ([]byte, error) {
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes at most 1 positional argument (%d given)", name, len(args))
	}
	var data pytypes.Object = pytypes.Bytes("")
	dataSet := false
	if len(args) == 1 {
		data = args[0]
		dataSet = true
	}
	for _, item := range kwargs.Items() {
		switch item.Key {
		case "data":
			if dataSet {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"%s() got multiple values for argument 'data'", name)
			}
			data = item.Value
			dataSet = true
		case "usedforsecurity":
			// The Go implementation has no FIPS policy to enforce.
		default:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() got an unexpected keyword argument '%s'", name, item.Key)
		}
	}
	return BytesLikeHash(data)
}

// intArg converts a Python integer-like object to int64 with CPython's
// PyLong conversion errors.
func intArg(obj pytypes.Object) (int64, error) {
	switch v := obj.(type) {
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case pytypes.Int:
		return int64(v), nil
	case *pytypes.BigInt:
		if !(*big.Int)(v).IsInt64() {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError, "Python int too large to convert to C long")
		}
		return (*big.Int)(v).Int64(), nil
	}
	if idx, ok := obj.(pytypes.I__index__); ok {
		i, err := idx.M__index__()
		if err != nil {
			return 0, err
		}
		return int64(i), nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"'%s' object cannot be interpreted as an integer", obj.Type().Name)
}

// intRangeArg converts an integer argument and enforces [lo, hi] with CPython's
// "'name' must be between lo and hi" ValueError.
func intRangeArg(obj pytypes.Object, name string, lo, hi int64) (int64, error) {
	// A float is not accepted by PyLong_AsLong: report the integer error.
	switch obj.(type) {
	case pytypes.Float:
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"'float' object cannot be interpreted as an integer")
	}
	n, err := intArg(obj)
	if err != nil {
		return 0, err
	}
	if n < lo || n > hi {
		return 0, pytypes.ExceptionNewf(pytypes.ValueError,
			"'%s' must be between %d and %d", name, lo, hi)
	}
	return n, nil
}

// uintArg converts a Python integer to uint64, rejecting negatives with
// CPython's "Cannot convert negative int" ValueError and values above hi with
// OverflowError "'name' is too large".
func uintArg(obj pytypes.Object, name string, hi uint64) (uint64, error) {
	switch v := obj.(type) {
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case pytypes.Int:
		if v < 0 {
			return 0, pytypes.ExceptionNewf(pytypes.ValueError, "Cannot convert negative int")
		}
		if uint64(v) > hi {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError, "'%s' is too large", name)
		}
		return uint64(v), nil
	case *pytypes.BigInt:
		bi := (*big.Int)(v)
		if bi.Sign() < 0 {
			return 0, pytypes.ExceptionNewf(pytypes.ValueError, "Cannot convert negative int")
		}
		if !bi.IsUint64() || bi.Uint64() > hi {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError, "'%s' is too large", name)
		}
		return bi.Uint64(), nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"'%s' object cannot be interpreted as an integer", obj.Type().Name)
}

// rmd160CompileCheck keeps the rotate helper referenced in case the block
// file is built alone.
var _ = rotateLeft32
