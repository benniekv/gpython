// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 59 builtin repr and format helpers.

package builtin

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// badReprObject is an object whose __repr__ returns an int, for the repr()
// validation test.
type badReprObject struct{}

func (badReprObject) Type() *pytypes.Type { return pytypes.ObjectType }
func (badReprObject) M__repr__() (pytypes.Object, error) {
	return pytypes.Int(1), nil
}

// TestBuiltinRepr checks repr validation of __repr__ results.
func TestBuiltinRepr(t *testing.T) {
	got, err := builtin_repr(nil, pytypes.String("a"))
	if err != nil || got != pytypes.String("'a'") {
		t.Errorf("repr('a') = %v, %v", got, err)
	}
	if _, err := builtin_repr(nil, badReprObject{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("repr(non-str repr) = %v, want TypeError", err)
	}
}

// TestBuiltinFormat checks format argument handling and delegation.
func TestBuiltinFormat(t *testing.T) {
	got, err := builtin_format(nil, pytypes.Tuple{pytypes.Int(255), pytypes.String("#x")}, pytypes.StringDict{})
	if err != nil || got != pytypes.String("0xff") {
		t.Errorf("format(255, '#x') = %v, %v", got, err)
	}
	got, err = builtin_format(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{})
	if err != nil || got != pytypes.String("x") {
		t.Errorf("format('x') = %v, %v", got, err)
	}
	if _, err := builtin_format(nil, pytypes.Tuple{}, pytypes.StringDict{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("format() = %v, want TypeError", err)
	}
	if _, err := builtin_format(nil, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.StringDict{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("format(1, 2) = %v, want TypeError", err)
	}
	if _, err := builtin_format(nil, pytypes.Tuple{pytypes.Int(1), pytypes.String(""), pytypes.None}, pytypes.StringDict{}); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("format extra = %v, want TypeError", err)
	}
	kw := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})
	if _, err := builtin_format(nil, pytypes.Tuple{pytypes.Int(1)}, kw); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("format keyword = %v, want TypeError", err)
	}
}
