// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for FOR_ITER propagating non-StopIteration exceptions.

package vm_test

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestForIterPropagatesError checks that a for loop raises an error from
// __next__ instead of treating it as the end of the loop.
func TestForIterPropagatesError(t *testing.T) {
	src := `
class Boom:
    def __iter__(self):
        return self
    def __next__(self):
        raise ValueError('boom')
caught = None
for item in Boom():
    pass
`
	_, err := runSmallGrammarSource(t, src)
	if err == nil {
		t.Fatal("for loop swallowed the ValueError")
	}
	if !pytypes.IsException(pytypes.ValueError, err) {
		t.Fatalf("error = %v, want ValueError", err)
	}
	src2 := `
seen = []
for item in [1, 2, 3]:
    seen.append(item)
done = seen == [1, 2, 3]
`
	globals, err := runSmallGrammarSource(t, src2)
	if err != nil {
		t.Fatalf("normal loop failed: %v", err)
	}
	if done, ok := globals.Get("done"); !ok || done != pytypes.True {
		t.Errorf("normal loop done = %v, %v", done, ok)
	}
}
