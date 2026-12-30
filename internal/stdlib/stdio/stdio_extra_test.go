// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stdio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestNewlineDecoder checks IncrementalNewlineDecoder and its method wrappers.
func TestNewlineDecoder(t *testing.T) {
	obj, err := IncrementalNewlineDecoderNew(IncrementalNewlineDecoderType,
		pytypes.Tuple{pytypes.None, pytypes.Bool(true)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("IncrementalNewlineDecoderNew failed: %v", err)
	}
	s := obj.(*Stream)
	got, err := mDecoderDecode(s, pytypes.Tuple{pytypes.String("a\r\nb\rc\n")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("decode failed: %v", err)
	}
	decoded := got.(pytypes.Tuple)[0]
	if decoded != pytypes.Object(pytypes.String("a\nb\nc\n")) {
		t.Errorf("decoded = %q", decoded)
	}
	if got, err := mDecoderDecode(s, pytypes.Tuple{pytypes.Bytes("a\r\n")}, pytypes.StringDict{}); err != nil {
		t.Errorf("decode bytes failed: %v", err)
	} else if got.(pytypes.Tuple)[0] != pytypes.Object(pytypes.String("a\n")) {
		t.Errorf("decoded bytes = %v", got)
	}
	if _, err := mDecoderDecode(s, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Fatal("decode int succeeded")
	}
	if _, err := mDecoderGetState(s, nil, pytypes.StringDict{}); err != nil {
		t.Errorf("getstate failed: %v", err)
	}
	if _, err := mDecoderSetState(s, pytypes.Tuple{pytypes.Tuple{}}, pytypes.StringDict{}); err != nil {
		t.Errorf("setstate failed: %v", err)
	}
	if _, err := mDecoderReset(s, nil, pytypes.StringDict{}); err != nil {
		t.Errorf("reset failed: %v", err)
	}
}

// TestModuleRegistration checks the _io and io modules are registered with
// the documented surface.
func TestModuleRegistration(t *testing.T) {
	for _, name := range []string{"_io", "io"} {
		if impl := pytypes.GetModuleImpl(name); impl == nil {
			t.Fatalf("module %q is not registered", name)
		}
	}
	impl := pytypes.GetModuleImpl("io")
	items := impl.Globals.Items()
	names := []string{}
	for _, item := range items {
		names = append(names, item.Key)
	}
	joined := strings.Join(names, ",")
	for _, want := range []string{"IOBase", "BytesIO", "TextIOWrapper", "SEEK_SET", "__all__"} {
		if !strings.Contains(joined, want) {
			t.Errorf("io globals missing %q", want)
		}
	}
}

// TestClosedErrorKinds checks the per-kind closed-file messages.
func TestClosedErrorKinds(t *testing.T) {
	cases := []struct {
		name string
		s    *Stream
		op   string
		want string
	}{
		{"bytesio", &Stream{kind: kindBytesIO, closed: true}, "read", "I/O operation on closed file."},
		{"stringio", &Stream{kind: kindStringIO, closed: true}, "read", "I/O operation on closed file"},
		{"fileio", &Stream{kind: kindFileIO, closed: true}, "read", "I/O operation on closed file"},
		{"fileio-flush", &Stream{kind: kindFileIO, closed: true}, "flush", "I/O operation on closed file."},
		{"reader", &Stream{kind: kindBufferedReader, closed: true}, "read", "read of closed file"},
		{"reader-peek", &Stream{kind: kindBufferedReader, closed: true}, "peek", "peek of closed file"},
		{"reader-seek", &Stream{kind: kindBufferedReader, closed: true}, "seek", "seek of closed file"},
		{"reader-tell", &Stream{kind: kindBufferedReader, closed: true}, "tell", "I/O operation on closed file."},
		{"writer", &Stream{kind: kindBufferedWriter, closed: true}, "write", "write to closed file"},
		{"writer-flush", &Stream{kind: kindBufferedWriter, closed: true}, "flush", "flush of closed file"},
		{"random-read", &Stream{kind: kindBufferedRandom, closed: true}, "read", "read of closed file"},
		{"random-write", &Stream{kind: kindBufferedRandom, closed: true}, "write", "write to closed file"},
		{"text", &Stream{kind: kindTextIOWrapper, closed: true}, "read", "I/O operation on closed file."},
		{"pair", &Stream{kind: kindBufferedRWPair, closed: true}, "read", "I/O operation on closed file."},
	}
	for _, tc := range cases {
		err := tc.s.checkClosed(tc.op)
		if err == nil {
			t.Errorf("%s: checkClosed(%q) = nil", tc.name, tc.op)
			continue
		}
		wantExc(t, err, pytypes.ValueError, tc.want)
	}
}

// TestLegacyWriteAndDetachEdges covers the remaining Go Write branches,
// buffered detach and peek(0), plus small helpers.
func TestLegacyWriteAndDetachEdges(t *testing.T) {
	// Stream.Write on StringIO, TextIOWrapper and the legacy type.
	si := &Stream{kind: kindStringIO, typ: StringIOType}
	if got, err := si.Write(pytypes.String("abc")); err != nil || got != pytypes.Object(pytypes.Int(3)) {
		t.Errorf("StringIO Write = %v, %v", got, err)
	}
	if _, err := si.Write(pytypes.Int(1)); err == nil {
		t.Fatal("StringIO Write(int) succeeded")
	} else {
		wantExc(t, err, pytypes.TypeError, "expected a string or other character buffer object")
	}
	if _, err := si.Write(pytypes.Bytes("x")); err == nil {
		t.Fatal("StringIO Write(bytes) succeeded")
	} else {
		wantExc(t, err, pytypes.TypeError, "write() argument must be str, not bytes")
	}
	tw := &Stream{kind: kindTextIOWrapper, typ: TextIOWrapperType, buffer: newBytesIO(nil)}
	if got, err := tw.Write(pytypes.String("xy")); err != nil || got != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("TextIOWrapper Write = %v, %v", got, err)
	}
	if _, err := tw.Write(pytypes.Int(1)); err == nil {
		t.Fatal("TextIOWrapper Write(int) succeeded")
	}
	if _, err := tw.Write(pytypes.Bytes("x")); err == nil {
		t.Fatal("TextIOWrapper Write(bytes) succeeded")
	}
	f, err := os.Create(filepath.Join(t.TempDir(), "w.txt"))
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	lf := NewLegacyTextFile(f, FileWrite, "")
	if _, err := lf.Write(pytypes.Int(1)); err == nil {
		t.Fatal("legacy Write(int) succeeded")
	} else {
		wantExc(t, err, pytypes.TypeError, "expected a string or other character buffer object")
	}
	lf.closefd = false
	if err := lf.closeStream(); err != nil {
		t.Errorf("close failed: %v", err)
	}
	_ = f.Close()

	// Buffered detach returns the raw stream and marks the wrapper detached.
	raw := newBytesIO([]byte("abc"))
	br := &Stream{kind: kindBufferedReader, typ: BufferedReaderType, raw: raw}
	got, err := mDetach(br, nil, pytypes.StringDict{})
	if err != nil || got != pytypes.Object(raw) {
		t.Errorf("buffered detach = %v, %v", got, err)
	}
	if _, err := br.M__getattr__("closed"); err == nil {
		t.Fatal("detached buffered closed succeeded")
	}
	// peek(0) fills from the raw stream using the default buffer size.
	br2 := &Stream{kind: kindBufferedReader, typ: BufferedReaderType, raw: newBytesIO([]byte("abcd"))}
	if peek, err := br2.peekImpl(0); err != nil || string(peek.(pytypes.Bytes)) != "abcd" {
		t.Errorf("peek(0) = %q, %v", peek, err)
	}
	if peek, err := br2.peekImpl(0); err != nil || string(peek.(pytypes.Bytes)) != "abcd" {
		t.Errorf("peek(0) buffered = %q, %v", peek, err)
	}
	// Small helpers.
	if newBytesIO(nil).nameOrPath() != pytypes.Object(pytypes.None) {
		t.Error("nameOrPath for unnamed stream is not None")
	}
	if pyReprPath(pytypes.Bytes("x")) != "b'x'" || pyReprPath(pytypes.Int(1)) != "1" ||
		pyReprPath(pytypes.None) != "'NoneType'" {
		t.Error("pyReprPath variants wrong")
	}
	if charLen(pytypes.String("caf\u00e9")) != 4 || charLen(pytypes.Bytes("abc")) != 3 || charLen(pytypes.None) != 0 {
		t.Error("charLen wrong")
	}
}

// TestFileIOExtraPaths covers bytes paths, truncate without size, and the
// unsupported/mode error branches of FileIO and the buffered constructors.
func TestFileIOExtraPaths(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "b.bin")
	if err := os.WriteFile(path, []byte("abcdef"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	obj, err := FileIONew(FileIOType, pytypes.Tuple{pytypes.Bytes(path), pytypes.String("r+")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("FileIO(bytes path) failed: %v", err)
	}
	s := obj.(*Stream)
	if _, err := s.seekImpl(3, 0); err != nil {
		t.Fatalf("seek failed: %v", err)
	}
	if n, err := s.truncateImpl(0, false); err != nil || n != 3 {
		t.Errorf("truncate(None) = %d, %v; want 3", n, err)
	}
	_ = s.closeStream()
	if _, err := FileIONew(FileIOType, pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err == nil {
		t.Fatal("FileIO(None) succeeded")
	} else {
		wantExc(t, err, pytypes.TypeError, "expected str, bytes or os.PathLike object, not NoneType")
	}
	// Missing bytes path error prints the b'...' repr.
	_, err = FileIONew(FileIOType, pytypes.Tuple{pytypes.Bytes(filepath.Join(dir, "missing"))}, pytypes.StringDict{})
	if err == nil || !strings.Contains(excText(t, err), "b'") {
		t.Errorf("missing bytes path error = %v", err)
	}
	// Invalid buffer_size and non-stream arguments.
	if _, err := BufferedReaderNew(BufferedReaderType,
		pytypes.Tuple{newBytesIO(nil), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Fatal("buffer_size=0 succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "buffer size must be strictly positive")
	}
	if _, err := BufferedReaderNew(BufferedReaderType,
		pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Fatal("BufferedReader(int) succeeded")
	} else {
		wantExc(t, err, pytypes.TypeError, "argument 1 must be an IOBase object, not int")
	}
	if _, err := BufferedRWPairNew(BufferedRWPairType,
		pytypes.Tuple{pytypes.Int(1), newBytesIO(nil)}, pytypes.StringDict{}); err == nil {
		t.Fatal("BufferedRWPair(int, ...) succeeded")
	}
	if _, err := BufferedRWPairNew(BufferedRWPairType,
		pytypes.Tuple{newBytesIO(nil), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Fatal("BufferedRWPair(..., int) succeeded")
	}
}
