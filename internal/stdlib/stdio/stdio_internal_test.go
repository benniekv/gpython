// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the _io accelerator internals and the shared open stack.

package stdio

import (
	"path/filepath"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// newKwargs builds a StringDict from key/value pairs.
func newKwargs(items ...pytypes.DictItem) pytypes.StringDict {
	return pytypes.NewStringDictFromItems(items...)
}

// excText returns the str() of a Python exception error.
func excText(t *testing.T, err error) string {
	t.Helper()
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		t.Fatalf("error is %T (%v), want *pytypes.Exception", err, err)
	}
	text, strErr := pytypes.StrAsString(exc)
	if strErr != nil {
		t.Fatalf("StrAsString failed: %v", strErr)
	}
	return text
}

// wantExc checks the exception class and text.
func wantExc(t *testing.T, err error, class *pytypes.Type, text string) {
	t.Helper()
	if err == nil {
		t.Fatalf("got nil error, want %s %q", class.Name, text)
	}
	if !pytypes.IsException(class, err) {
		t.Fatalf("error = %v, want %s", err, class.Name)
	}
	if got := excText(t, err); got != text {
		t.Errorf("error text = %q, want %q", got, text)
	}
}

// TestParseOpenMode checks the open() mode table and error texts measured on
// CPython 3.15.2.
func TestParseOpenMode(t *testing.T) {
	valid := []struct {
		mode      string
		perm      FileMode
		canonical string
		trunc     bool
		excl      bool
		append    bool
	}{
		{"r", FileRead | FileText, "r", false, false, false},
		{"rb", FileRead | FileBinary, "rb", false, false, false},
		{"br", FileRead | FileBinary, "rb", false, false, false},
		{"r+", FileReadWrite | FileText, "r+", false, false, false},
		{"r+b", FileReadWrite | FileBinary, "rb+", false, false, false},
		{"w", FileWrite | FileText, "w", true, false, false},
		{"w+", FileReadWrite | FileText, "w+", true, false, false},
		{"x", FileWrite | FileText, "x", false, true, false},
		{"a", FileWrite | FileText, "a", false, false, true},
		{"rt", FileRead | FileText, "rt", false, false, false},
	}
	for _, tc := range valid {
		got, err := parseOpenMode(tc.mode)
		if err != nil {
			t.Errorf("parseOpenMode(%q) failed: %v", tc.mode, err)
			continue
		}
		if got.perm != tc.perm || got.canonical != tc.canonical ||
			got.truncate != tc.trunc || got.exclusive != tc.excl ||
			got.appendMode != tc.append {
			t.Errorf("parseOpenMode(%q) = %+v, want perm %v canonical %q", tc.mode, got, tc.perm, tc.canonical)
		}
	}
	invalid := []struct {
		mode string
		want string
	}{
		{"", "Must have exactly one of create/read/write/append mode and at most one plus"},
		{"b", "Must have exactly one of create/read/write/append mode and at most one plus"},
		{"rw", "must have exactly one of create/read/write/append mode"},
		{"tb", "can't have text and binary mode at once"},
		{"rbt", "can't have text and binary mode at once"},
		{"rbb", "invalid mode: 'rbb'"},
		{"r++", "invalid mode: 'r++'"},
		{"q", "invalid mode: 'q'"},
	}
	for _, tc := range invalid {
		_, err := parseOpenMode(tc.mode)
		wantExc(t, err, pytypes.ValueError, tc.want)
	}
}

// TestParseFileIOMode checks FileIO's raw mode parser.
func TestParseFileIOMode(t *testing.T) {
	got, err := parseFileIOMode("rbb")
	if err != nil || got.canonical != "rb" {
		t.Fatalf("parseFileIOMode(rbb) = %+v, %v; want canonical rb", got, err)
	}
	got, err = parseFileIOMode("w+")
	if err != nil || got.canonical != "wb+" || got.perm&FileReadWrite != FileReadWrite {
		t.Fatalf("parseFileIOMode(w+) = %+v, %v", got, err)
	}
	for _, tc := range []struct{ mode, want string }{
		{"", "Must have exactly one of create/read/write/append mode and at most one plus"},
		{"rw", "Must have exactly one of create/read/write/append mode and at most one plus"},
		{"r++", "Must have exactly one of create/read/write/append mode and at most one plus"},
		{"tb", "invalid mode: tb"},
		{"rt", "invalid mode: rt"},
		{"q", "invalid mode: q"},
	} {
		_, err := parseFileIOMode(tc.mode)
		wantExc(t, err, pytypes.ValueError, tc.want)
	}
	perm, trunc, excl, err := FileModeFrom("w+")
	if err != nil || perm&FileReadWrite != FileReadWrite || !trunc || excl {
		t.Errorf("FileModeFrom(w+) = %v, %v, %v, %v", perm, trunc, excl, err)
	}
}

// TestBytesIOInternals checks the BytesIO buffer operations directly.
func TestBytesIOInternals(t *testing.T) {
	obj, err := BytesIONew(BytesIOType, pytypes.Tuple{pytypes.Bytes("abc")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("BytesIONew failed: %v", err)
	}
	s := obj.(*Stream)
	if got, err := s.bytesIORead(2); err != nil || string(got.(pytypes.Bytes)) != "ab" {
		t.Fatalf("read(2) = %v, %v", got, err)
	}
	if got, err := s.bytesIORead(0); err != nil || len(got.(pytypes.Bytes)) != 0 {
		t.Fatalf("read(0) = %v, %v", got, err)
	}
	if _, err := s.bytesIOSeek(-1, 0); err == nil {
		t.Fatal("seek(-1, 0) succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "negative seek value -1")
	}
	if _, err := s.bytesIOSeek(0, 5); err == nil {
		t.Fatal("seek(0, 5) succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "invalid whence (5, should be 0, 1 or 2)")
	}
	if pos, err := s.bytesIOSeek(-5, 2); err != nil || pos != 0 {
		t.Errorf("seek(-5, 2) = %d, %v; want 0", pos, err)
	}
	if _, err := s.bytesIOWrite([]byte("Z")); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	val, err := s.bytesIOGetValue()
	if err != nil || string(val.(pytypes.Bytes)) != "Zbc" {
		t.Errorf("getvalue = %v, %v; want Zbc", val, err)
	}
	if _, err := s.bytesIOTruncate(1, true); err != nil {
		t.Fatalf("truncate(1) failed: %v", err)
	}
	if pos, err := s.bytesIOTell(); err != nil || pos != 1 {
		t.Errorf("tell = %d, %v; want 1", pos, err)
	}
	if _, err := s.bytesIOTruncate(2, true); err != nil {
		t.Fatalf("truncate grow failed: %v", err)
	}
	if val, _ := s.bytesIOGetValue(); string(val.(pytypes.Bytes)) != "Z\x00" {
		t.Errorf("grown value = %q", val)
	}
	if _, err := s.bytesIOTruncate(-1, true); err == nil {
		t.Fatal("truncate(-1) succeeded")
	}
	if err := s.closeStream(); err != nil {
		t.Fatalf("close failed: %v", err)
	}
	if _, err := s.bytesIORead(1); err == nil {
		t.Fatal("read after close succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "I/O operation on closed file.")
	}
	if _, err := s.bytesIOTell(); err == nil {
		t.Fatal("tell after close succeeded")
	}
	// CPython 3.15.2 accepts BytesIO(None) as an empty buffer.
	if obj, err := BytesIONew(BytesIOType, pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err != nil {
		t.Errorf("BytesIO(None) failed: %v", err)
	} else if len(obj.(*Stream).buf) != 0 {
		t.Errorf("BytesIO(None) buffer = %q, want empty", obj.(*Stream).buf)
	}
}

// TestStringIOInternals checks the StringIO buffer, newline translation and
// error texts.
func TestStringIOInternals(t *testing.T) {
	obj, err := StringIONew(StringIOType, pytypes.Tuple{pytypes.String("a\r\nb\rc\n")},
		pytypes.StringDict{})
	if err != nil {
		t.Fatalf("StringIONew failed: %v", err)
	}
	s := obj.(*Stream)
	if got, err := s.stringIOReadline(-1); err != nil || got != pytypes.Object(pytypes.String("a\r\n")) {
		t.Errorf("readline = %q, %v", got, err)
	}
	if got, err := s.stringIORead(2); err != nil || got != pytypes.Object(pytypes.String("b\r")) {
		t.Errorf("read(2) = %q, %v", got, err)
	}
	if _, err = StringIONew(StringIOType,
		pytypes.Tuple{pytypes.None, pytypes.String("")}, pytypes.StringDict{}); err != nil {
		t.Fatalf("StringIONew(None, newline='') failed: %v", err)
	}
	if _, err := StringIONew(StringIOType,
		pytypes.Tuple{pytypes.String(""), pytypes.String("bad")}, pytypes.StringDict{}); err == nil {
		t.Fatal("StringIO(newline=bad) succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "illegal newline value: 'bad'")
	}
	if _, err := StringIONew(StringIOType,
		pytypes.Tuple{pytypes.Bytes("x")}, pytypes.StringDict{}); err == nil {
		t.Fatal("StringIO(bytes) succeeded")
	} else {
		wantExc(t, err, pytypes.TypeError, "initial_value must be str or None, not bytes")
	}
	// Write translation for newline='\r\n' and None.
	obj, _ = StringIONew(StringIOType,
		pytypes.Tuple{pytypes.String(""), pytypes.String("\r\n")}, pytypes.StringDict{})
	s = obj.(*Stream)
	if n, err := s.stringIOWrite("a\nb\n"); err != nil || n != 4 {
		t.Errorf("write = %d, %v", n, err)
	}
	if val, _ := s.stringIOGetValue(); val != pytypes.Object(pytypes.String("a\r\nb\r\n")) {
		t.Errorf("write translated value = %q", val)
	}
	obj, _ = StringIONew(StringIOType,
		pytypes.Tuple{pytypes.String(""), pytypes.None}, pytypes.StringDict{})
	s = obj.(*Stream)
	if _, err := s.stringIOWrite("a\nb\r\n"); err != nil {
		t.Fatalf("write None failed: %v", err)
	}
	if val, _ := s.stringIOGetValue(); val != pytypes.Object(pytypes.String("a\nb\n")) {
		t.Errorf("None newline write value = %q", val)
	}
	if _, err := s.stringIOSeek(-1, 0); err == nil {
		t.Fatal("StringIO seek negative succeeded")
	}
	if pos, err := s.stringIOSeek(-5, 2); err != nil || pos != 0 {
		t.Errorf("StringIO seek whence2 = %d, %v", pos, err)
	}
	if _, err := s.stringIOTruncate(2, true); err != nil {
		t.Fatalf("StringIO truncate failed: %v", err)
	}
	s.closed = true
	if _, err := s.stringIORead(1); err == nil {
		t.Fatal("StringIO read closed succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "I/O operation on closed file")
	}
}

// TestFileIOInternals checks FileIO through a real temporary file.
func TestFileIOInternals(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "t.bin")
	obj, err := FileIONew(FileIOType, pytypes.Tuple{pytypes.String(path), pytypes.String("w+b")},
		pytypes.StringDict{})
	if err != nil {
		t.Fatalf("FileIONew failed: %v", err)
	}
	s := obj.(*Stream)
	if _, err := s.writeImplBytes([]byte("hello")); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if pos, err := s.tellImpl(); err != nil || pos != 5 {
		t.Errorf("tell = %d, %v; want 5", pos, err)
	}
	if _, err := s.seekImpl(0, 0); err != nil {
		t.Fatalf("seek(0) failed: %v", err)
	}
	if got, err := s.readBytes(-1); err != nil || string(got) != "hello" {
		t.Errorf("readall = %q, %v", got, err)
	}
	if _, err := s.seekImpl(0, 5); err == nil {
		t.Fatal("seek whence 5 succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "invalid whence (5, should be 0, 1 or 2)")
	}
	if _, err := s.seekImpl(-1, 0); err == nil {
		t.Fatal("seek -1 succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "negative seek value -1")
	}
	if n, err := s.truncateImpl(2, true); err != nil || n != 2 {
		t.Errorf("truncate = %d, %v", n, err)
	}
	if fd, err := s.fileIOFileno(); err != nil || fd < 0 {
		t.Errorf("fileno = %d, %v", fd, err)
	}
	if err := s.closeStream(); err != nil {
		t.Fatalf("close failed: %v", err)
	}
	if _, err := s.fileIORead(1); err == nil {
		t.Fatal("read closed succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "I/O operation on closed file")
	}
	if err := s.flushStream(); err == nil {
		t.Fatal("flush closed succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "I/O operation on closed file.")
	}

	// Missing file, directory and closefd=False errors carry CPython texts.
	_, err = FileIONew(FileIOType,
		pytypes.Tuple{pytypes.String(filepath.Join(dir, "nope"))}, pytypes.StringDict{})
	if err == nil || !pytypes.IsException(pytypes.FileNotFoundError, err) {
		t.Errorf("missing file error = %v", err)
	}
	_, err = FileIONew(FileIOType, pytypes.Tuple{pytypes.String(dir)}, pytypes.StringDict{})
	if err == nil || !pytypes.IsException(pytypes.IsADirectoryError, err) {
		t.Errorf("directory error = %v", err)
	}
	_, err = FileIONew(FileIOType,
		pytypes.Tuple{pytypes.String(path), pytypes.String("r"), pytypes.Bool(false)},
		pytypes.StringDict{})
	wantExc(t, err, pytypes.ValueError, "Cannot use closefd=False with file name")
	_, err = FileIONew(FileIOType, pytypes.Tuple{pytypes.Int(42)}, pytypes.StringDict{})
	if err != nil {
		// os.NewFile accepts any fd; a later read fails, matching CPython's
		// lazy EBADF. Only a nil *os.File would fail construction.
		t.Logf("fd 42 construction: %v", err)
	}
	_, err = FileIONew(FileIOType,
		pytypes.Tuple{pytypes.String(path)}, newKwargs(pytypes.DictItem{Key: "opener", Value: pytypes.String("x")}))
	wantExc(t, err, pytypes.NotImplementedError, "opener not implemented yet")
}
