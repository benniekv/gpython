// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// os.urandom, pulled forward for phase 60.
//
// random.Random.seed(None), random.SystemRandom, secrets and uuid read
// system entropy through os.urandom. Phase 63 owns the full os 3.15 module,
// so this file carries only the minimal urandom surface those modules need.

package os

import (
	"crypto/rand"

	"github.com/go-python/gpython/internal/pytypes"
)

// urandom_doc is CPython 3.15's os.urandom docstring first line.
const urandom_doc = `urandom(size) -> bytes

Return a bytes object containing random bytes suitable for cryptographic use.`

// urandom implements os.urandom(size): a bytes object of size cryptographically
// strong random bytes. It mirrors CPython's PyLong_AsSsize_t errors.
//
// FIXME phase 63: phase 63 owns the full os 3.15 rewrite and the remaining
// os attributes; only urandom is pulled forward here for phase 60.
func urandom(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"urandom() takes exactly one argument (%d given)", len(args))
	}
	size, err := urandomSize(args[0])
	if err != nil {
		return nil, err
	}
	if size < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "size cannot be negative")
	}
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
	}
	return pytypes.Bytes(buf), nil
}

// urandomSize converts the size argument to a Go int with CPython's
// PyLong_AsSsize_t type error text.
func urandomSize(obj pytypes.Object) (int, error) {
	switch v := obj.(type) {
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case pytypes.Int:
		return int(v), nil
	case *pytypes.BigInt:
		if _, err := v.GoInt64(); err != nil {
			return 0, err
		}
		n, err := v.GoInt()
		if err != nil {
			return 0, err
		}
		return n, nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"'%s' object cannot be interpreted as an integer", obj.Type().Name)
}
