// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 60 os.urandom prerequisite.

package os

import (
	"math/big"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestUrandom checks os.urandom argument handling and returned lengths.
func TestUrandom(t *testing.T) {
	if pytypes.GetModuleImpl("os") == nil {
		t.Fatal("os not registered")
	}
	out, err := urandom(nil, pytypes.Tuple{pytypes.Int(0)})
	if err != nil {
		t.Fatalf("urandom(0): %v", err)
	}
	if b, ok := out.(pytypes.Bytes); !ok || len(b) != 0 {
		t.Errorf("urandom(0) = %v", out)
	}
	out, err = urandom(nil, pytypes.Tuple{pytypes.Int(8)})
	if err != nil || len(out.(pytypes.Bytes)) != 8 {
		t.Errorf("urandom(8) = %v, %v", out, err)
	}
	out, err = urandom(nil, pytypes.Tuple{(*pytypes.BigInt)(big.NewInt(2))})
	if err != nil || len(out.(pytypes.Bytes)) != 2 {
		t.Errorf("urandom(BigInt 2) = %v, %v", out, err)
	}
	if _, err := urandom(nil, pytypes.Tuple{pytypes.Int(-1)}); err == nil ||
		!strings.Contains(err.Error(), "size cannot be negative") {
		t.Errorf("urandom(-1) = %v", err)
	}
	if _, err := urandom(nil, pytypes.Tuple{pytypes.String("x")}); err == nil ||
		!strings.Contains(err.Error(), "cannot be interpreted as an integer") {
		t.Errorf("urandom(str) = %v", err)
	}
	if _, err := urandom(nil, nil); err == nil ||
		!strings.Contains(err.Error(), "takes exactly one argument") {
		t.Errorf("urandom() = %v", err)
	}
	if _, err := urandom(nil, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}); err == nil {
		t.Error("urandom(1,2) accepted")
	}
	huge := (*pytypes.BigInt)(new(big.Int).Lsh(big.NewInt(1), 100))
	if _, err := urandomSize(huge); err == nil {
		t.Error("urandomSize(huge) accepted")
	}
}
