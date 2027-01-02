// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The shared HMAC hash object used by the _hmac and _hashlib accelerators.

package hashlib

import (
	"encoding/hex"
	"fmt"

	"github.com/go-python/gpython/internal/pytypes"
)

// HMAC is a Python HMAC hash object backed by two fresh HashCore states.
type HMAC struct {
	typ        *pytypes.Type
	alg        *Alg
	blockSize  int
	digestSize int
	inner      HashCore
	outer      HashCore
}

// Type returns the Python type object of the HMAC hash.
func (h *HMAC) Type() *pytypes.Type { return h.typ }

// M__repr__ returns CPython's HMAC repr, which names the underlying digest
// algorithm rather than the HMAC class.
func (h *HMAC) M__repr__() (pytypes.Object, error) {
	return pytypes.String(fmt.Sprintf("<%s HMAC object @ %p>", h.alg.Name, h)), nil
}

// NewHMACType creates the Python type of an HMAC hash object with CPython's
// shared HMAC method surface.
func NewHMACType(typeName, module, doc string) *pytypes.Type {
	t := pytypes.NewTypeInModule(typeName, module, doc)
	fullName := module + "." + typeName
	t.Dict.Set("update", pytypes.MustNewMethod("update", hmacUpdateMethod, 0,
		"Update this hashing object with the string msg."))
	t.Dict.Set("digest", pytypes.MustNewMethod("digest", hmacDigestMethod, 0,
		"Return the hash value of this hashing object."))
	t.Dict.Set("hexdigest", pytypes.MustNewMethod("hexdigest", hmacHexdigestMethod, 0,
		"Like digest() except the digest is returned as a string of hexadecimal digits."))
	t.Dict.Set("copy", pytypes.MustNewMethod("copy", hmacCopyMethod, 0,
		"Return a separate copy of this hashing object."))
	t.Dict.Set("name", hmacReadonlyProperty(fullName, "name", func(h *HMAC) pytypes.Object {
		return pytypes.String("hmac-" + h.alg.Name)
	}))
	t.Dict.Set("block_size", hmacReadonlyProperty(fullName, "block_size", func(h *HMAC) pytypes.Object {
		return pytypes.Int(h.blockSize)
	}))
	t.Dict.Set("digest_size", hmacReadonlyProperty(fullName, "digest_size", func(h *HMAC) pytypes.Object {
		return pytypes.Int(h.digestSize)
	}))
	t.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cannot create '%s' instances", fullName)
	}
	return t
}

// hmacReadonlyProperty builds a read-only HMAC property with CPython's error
// text.
func hmacReadonlyProperty(fullName, attr string, get func(*HMAC) pytypes.Object) *pytypes.Property {
	notWritable := func() error {
		return pytypes.ExceptionNewf(pytypes.AttributeError,
			"attribute '%s' of '%s' objects is not writable", attr, fullName)
	}
	return &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return get(self.(*HMAC)), nil
		},
		Fset: func(self, value pytypes.Object) error { return notWritable() },
		Fdel: func(self pytypes.Object) error { return notWritable() },
	}
}

// NewHMAC creates an HMAC state for alg, key and the optional initial msg.
func NewHMAC(typ *pytypes.Type, alg *Alg, key, msg []byte, hasMsg bool) (*HMAC, error) {
	if alg.New == nil {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"unsupported hash algorithm %s", alg.Name)
	}
	blockSize := alg.BlockSize
	digestSize := alg.DigestSize
	k := key
	if len(k) > blockSize {
		h := alg.New()
		_, _ = h.Write(k)
		k = h.Sum(nil)
	}
	ipad := make([]byte, blockSize)
	opad := make([]byte, blockSize)
	for i := 0; i < blockSize; i++ {
		var kb byte
		if i < len(k) {
			kb = k[i]
		}
		ipad[i] = kb ^ 0x36
		opad[i] = kb ^ 0x5c
	}
	inner := alg.New()
	outer := alg.New()
	_, _ = inner.Write(ipad)
	_, _ = outer.Write(opad)
	if hasMsg {
		_, _ = inner.Write(msg)
	}
	return &HMAC{typ: typ, alg: alg, blockSize: blockSize, digestSize: digestSize,
		inner: inner, outer: outer}, nil
}

// hmacUpdateMethod implements HMAC.update(msg).
func hmacUpdateMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	h := self.(*HMAC)
	// SMOKE-FIX: _hmac's update(msg=b"x") failed with "takes no keyword
	// arguments" and update(b"a",b"b") used the wrong message; accept the
	// msg keyword and use CPython's "at most 1 argument" text (covered by
	// hmac_probe.py).
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"update() takes at most 1 argument (%d given)", len(args))
	}
	var msgObj pytypes.Object
	if len(args) == 1 {
		msgObj = args[0]
	}
	for _, item := range kwargs.Items() {
		if item.Key != "msg" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"update() got an unexpected keyword argument '%s'", item.Key)
		}
		if msgObj != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"update() got multiple values for argument 'msg'")
		}
		msgObj = item.Value
	}
	if msgObj == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"update() missing required argument 'msg' (pos 1)")
	}
	data, err := BytesLikeHash(msgObj)
	if err != nil {
		return nil, err
	}
	if _, err := h.inner.Write(data); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// hmacSum returns the current HMAC digest without altering the state.
func (h *HMAC) hmacSum() []byte {
	innerDigest := h.inner.Clone().Sum(nil)
	outer := h.outer.Clone()
	_, _ = outer.Write(innerDigest)
	return outer.Sum(nil)
}

// hmacDigestMethod implements HMAC.digest().
func hmacDigestMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	h := self.(*HMAC)
	if err := noArgs(h.typ.Name, "digest", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Bytes(h.hmacSum()), nil
}

// hmacHexdigestMethod implements HMAC.hexdigest().
func hmacHexdigestMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	h := self.(*HMAC)
	if err := noArgs(h.typ.Name, "hexdigest", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.String(hex.EncodeToString(h.hmacSum())), nil
}

// hmacCopyMethod implements HMAC.copy().
func hmacCopyMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	h := self.(*HMAC)
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "copy() takes no arguments")
	}
	return &HMAC{typ: h.typ, alg: h.alg, blockSize: h.blockSize, digestSize: h.digestSize,
		inner: h.inner.Clone(), outer: h.outer.Clone()}, nil
}

// HMACDigest computes a one-shot HMAC over msg with key for alg.
func HMACDigest(alg *Alg, key, msg []byte) ([]byte, error) {
	h, err := NewHMAC(nil, alg, key, msg, true)
	if err != nil {
		return nil, err
	}
	return h.hmacSum(), nil
}
