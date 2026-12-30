// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package marshal_test

import (
	"bytes"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/stdlib/marshal"
)

// TestWriteObjectRoundTrip compiles a small module, marshals its code object
// with WriteObject and reads it back with ReadObject, checking the fields and
// constants survive.
func TestWriteObjectRoundTrip(t *testing.T) {
	src := "x = 41\ny = 'hello'\nz = 1.5\ndef f(a):\n    return a + x\n"
	code, err := compile.Compile(src, "<marshal_test>", pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("Compile failed: %v", err)
	}
	var buf bytes.Buffer
	if err := marshal.WriteObject(&buf, code); err != nil {
		t.Fatalf("WriteObject failed: %v", err)
	}
	obj, err := marshal.ReadObject(&buf)
	if err != nil {
		t.Fatalf("ReadObject failed: %v", err)
	}
	got, ok := obj.(*pytypes.Code)
	if !ok {
		t.Fatalf("ReadObject returned %T, want *pytypes.Code", obj)
	}
	if got.Name != code.Name || got.Filename != code.Filename || got.Firstlineno != code.Firstlineno {
		t.Errorf("code metadata = %q/%q/%d, want %q/%q/%d",
			got.Name, got.Filename, got.Firstlineno, code.Name, code.Filename, code.Firstlineno)
	}
	if got.Code != code.Code {
		t.Errorf("code bytes differ: got %d bytes, want %d", len(got.Code), len(code.Code))
	}
	if len(got.Consts) != len(code.Consts) {
		t.Errorf("len(Consts) = %d, want %d", len(got.Consts), len(code.Consts))
	}
	if got.Lnotab != code.Lnotab {
		t.Errorf("Lnotab = %q, want %q", got.Lnotab, code.Lnotab)
	}
}

// TestWritePrimitiveValues checks the primitive marshal encodings round-trip.
func TestWritePrimitiveValues(t *testing.T) {
	values := []pytypes.Object{
		pytypes.None,
		pytypes.True,
		pytypes.False,
		pytypes.Ellipsis,
		pytypes.Int(7),
		pytypes.Int(-9),
		pytypes.Float(2.5),
		pytypes.Complex(complex(1, 2)),
		pytypes.String("héllo"),
		pytypes.Tuple{pytypes.Int(1), pytypes.String("two")},
	}
	for _, v := range values {
		var buf bytes.Buffer
		if err := marshal.WriteObject(&buf, v); err != nil {
			t.Errorf("WriteObject(%#v) failed: %v", v, err)
			continue
		}
		got, err := marshal.ReadObject(&buf)
		if err != nil {
			t.Errorf("ReadObject(%#v) failed: %v", v, err)
			continue
		}
		if wantTuple, ok := v.(pytypes.Tuple); ok {
			gotTuple, ok := got.(pytypes.Tuple)
			if !ok || len(gotTuple) != len(wantTuple) || gotTuple[0] != wantTuple[0] || gotTuple[1] != wantTuple[1] {
				t.Errorf("tuple round trip = %#v, want %#v", got, v)
			}
			continue
		}
		if got != v {
			t.Errorf("round trip = %#v, want %#v", got, v)
		}
	}
}

// TestWriteUnsupported checks an unsupported object is reported.
func TestWriteUnsupported(t *testing.T) {
	var buf bytes.Buffer
	if err := marshal.WriteObject(&buf, pytypes.NewSet()); err == nil {
		t.Error("WriteObject accepted a set")
	}
}
