// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package tokenize

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestTokenizerIter covers the _tokenize module registration, constructor
// validation, iterator identity and the phase 65 placeholder __next__.
func TestTokenizerIter(t *testing.T) {
	if pytypes.GetModuleImpl("_tokenize") == nil {
		t.Fatal("_tokenize module not registered")
	}
	if tokenizerIterType.DisplayName() != "_tokenize.TokenizerIter" {
		t.Errorf("DisplayName = %q", tokenizerIterType.DisplayName())
	}
	obj, err := tokenizerIterNew(tokenizerIterType,
		pytypes.Tuple{pytypes.Tuple{pytypes.String("x")}}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("TokenizerIter(source): %v", err)
	}
	it := obj.(*tokenizerIter)
	if it.encoding != pytypes.Object(pytypes.None) || it.extraToken {
		t.Errorf("defaults = %v, %v", it.encoding, it.extraToken)
	}
	if same, err := it.M__iter__(); err != nil || same != pytypes.Object(it) {
		t.Errorf("__iter__ = %v, %v", same, err)
	}
	if _, err := it.M__next__(); err == nil {
		t.Error("__next__ succeeded")
	} else if !pytypes.IsException(pytypes.NotImplementedError, err) {
		t.Errorf("__next__ error = %v; want NotImplementedError", err)
	}
	obj, err = tokenizerIterNew(tokenizerIterType,
		pytypes.Tuple{pytypes.Tuple{pytypes.String("x")}, pytypes.String("utf-8"), pytypes.True},
		pytypes.StringDict{})
	if err != nil {
		t.Fatalf("TokenizerIter(source, encoding, extra_tokens): %v", err)
	}
	it = obj.(*tokenizerIter)
	if it.encoding != pytypes.Object(pytypes.String("utf-8")) || !it.extraToken {
		t.Errorf("explicit args = %v, %v", it.encoding, it.extraToken)
	}
	if _, err := tokenizerIterNew(tokenizerIterType, nil, pytypes.StringDict{}); err == nil {
		t.Error("TokenizerIter() accepted")
	}
	if v, _ := tokenizerIterType.Dict.Get("__next__"); v == nil {
		t.Error("TokenizerIter.__next__ method missing")
	}
	if _, err := pytypes.GetAttrString(it, "__next__"); err != nil {
		t.Errorf("__next__ attribute: %v", err)
	}
}
