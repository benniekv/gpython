// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pyio

import (
	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/pytypes"
	"os"
	"path/filepath"
	"testing"
)

// fileTestGetAttr returns the named attribute of obj as a String.
func fileTestGetAttr(t *testing.T, obj pytypes.Object, name string) string {
	t.Helper()
	got, err := pytypes.GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("GetAttrString(%q) failed: %v", name, err)
	}
	s, ok := got.(pytypes.String)
	if !ok {
		t.Fatalf("GetAttrString(%q) = %T, want String", name, got)
	}
	return string(s)
}

// TestNewTextFileAttributes checks the standard-stream constructor exposes
// encoding, errors and newlines and follows the runtime encoding mode.
func TestNewTextFileAttributes(t *testing.T) {
	encodingTestReset(t)
	pycodec.SetUTF8Mode(true)
	t.Setenv("LC_ALL", "C")
	f, err := os.CreateTemp(t.TempDir(), "gpy-textfile-*")
	if err != nil {
		t.Fatalf("CreateTemp failed: %v", err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	tf := NewTextFile(f, FileWrite, "surrogateescape")
	if got := fileTestGetAttr(t, tf, "encoding"); got != "utf-8" {
		t.Errorf("encoding = %q, want utf-8", got)
	}
	if got := fileTestGetAttr(t, tf, "errors"); got != "surrogateescape" {
		t.Errorf("errors = %q, want surrogateescape", got)
	}
	if got, err := pytypes.GetAttrString(tf, "newlines"); err != nil {
		t.Fatalf("GetAttrString(newlines) failed: %v", err)
	} else if got != pytypes.None {
		t.Errorf("newlines = %#v, want None", got)
	}
	pycodec.SetUTF8Mode(false)
	if got := fileTestGetAttr(t, tf, "encoding"); got != "ascii" {
		t.Errorf("encoding with UTF-8 mode off under LC_ALL=C = %q, want ascii", got)
	}
	if _, err := pytypes.GetAttrString(tf, "nope"); err == nil {
		t.Fatal("GetAttrString(nope) succeeded, want AttributeError")
	} else if got := exceptionText(t, err); got != "'file' object has no attribute 'nope'" {
		t.Errorf("unknown attribute error = %q", got)
	}

	// An empty errors argument to NewTextFile means strict.
	strict := NewTextFile(f, FileWrite, "")
	if got := fileTestGetAttr(t, strict, "errors"); got != "strict" {
		t.Errorf("empty NewTextFile errors = %q, want strict", got)
	}
}

// TestOpenTextFileTranscode checks default UTF-8 write/read, latin-1 raw
// bytes, ASCII strict error and the unknown-encoding truncation order.
func TestOpenTextFileTranscode(t *testing.T) {
	encodingTestReset(t)
	pycodec.SetUTF8Mode(true)
	t.Setenv("LC_ALL", "C")
	dir := t.TempDir()
	path := filepath.Join(dir, "t.txt")

	obj, err := OpenTextFile(path, "w", -1, pycodec.DefaultTextEncoding(), "strict")
	if err != nil {
		t.Fatalf("OpenTextFile(w) failed: %v", err)
	}
	f := obj.(*File)
	if n, err := f.Write(pytypes.String("caf\u00e9 \u20ac")); err != nil {
		t.Fatalf("Write failed: %v", err)
	} else if n != pytypes.Int(6) {
		t.Errorf("Write returned %v, want 6 characters", n)
	}
	if fileTestGetAttr(t, f, "encoding") != "utf-8" || fileTestGetAttr(t, f, "errors") != "strict" {
		t.Errorf("file enc/errors = %q/%q, want utf-8/strict", fileTestGetAttr(t, f, "encoding"), fileTestGetAttr(t, f, "errors"))
	}
	if _, err := f.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(raw) != "caf\u00e9 \u20ac" {
		t.Errorf("written bytes = %q, want UTF-8 of caf\u00e9 \u20ac", raw)
	}
	robj, err := OpenTextFile(path, "r", -1, pycodec.DefaultTextEncoding(), "strict")
	if err != nil {
		t.Fatalf("OpenTextFile(r) failed: %v", err)
	}
	rf := robj.(*File)
	got, err := rf.Read(pytypes.Tuple{pytypes.None}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if got != pytypes.Object(pytypes.String("caf\u00e9 \u20ac")) {
		t.Errorf("Read = %#v, want caf\u00e9 \u20ac", got)
	}
	// ReadLine decodes too.
	line, err := rf.ReadLine(pytypes.Tuple{pytypes.None}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("ReadLine after EOF failed: %v", err)
	}
	if line != pytypes.Object(pytypes.String("")) {
		t.Errorf("ReadLine at EOF = %#v, want empty string", line)
	}
	if _, err := rf.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	lobj, err := OpenTextFile(path, "w", -1, "latin-1", "strict")
	if err != nil {
		t.Fatalf("OpenTextFile(latin-1) failed: %v", err)
	}
	lf := lobj.(*File)
	if _, err := lf.Write(pytypes.String("caf\u00e9")); err != nil {
		t.Fatalf("latin-1 Write failed: %v", err)
	}
	if _, err := lf.Close(); err != nil {
		t.Fatalf("latin-1 Close failed: %v", err)
	}
	raw, err = os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(raw) != "caf\xe9" {
		t.Errorf("latin-1 bytes = %q, want caf\\xe9", raw)
	}

	// An unknown encoding truncates an existing "w" file before failing,
	// matching CPython 3.15.2's measured order.
	if err := os.WriteFile(path, []byte("keep"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	_, err = OpenTextFile(path, "w", -1, "nope", "strict")
	if err == nil || exceptionText(t, err) != "unknown encoding: nope" {
		t.Fatalf("OpenTextFile(nope) error = %v, want LookupError unknown encoding: nope", err)
	}
	raw, err = os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if len(raw) != 0 {
		t.Errorf("file after failed unknown encoding = %q, want truncated", raw)
	}
}

// TestFileWriteTypesAndClosed checks text and binary write type errors and the
// closed-file ValueError path.
func TestFileWriteTypesAndClosed(t *testing.T) {
	encodingTestReset(t)
	pycodec.SetUTF8Mode(true)
	dir := t.TempDir()
	path := filepath.Join(dir, "t.txt")

	tobj, err := OpenTextFile(path, "w", -1, pycodec.DefaultTextEncoding(), "strict")
	if err != nil {
		t.Fatalf("OpenTextFile text failed: %v", err)
	}
	tf := tobj.(*File)
	if _, err := tf.Write(pytypes.Bytes("abc")); err == nil {
		t.Fatal("text Write(Bytes) succeeded, want TypeError")
	} else if got := exceptionText(t, err); got != "write() argument must be str, not bytes" {
		t.Errorf("text Write(Bytes) error = %q", got)
	}
	if _, err := tf.Write(pytypes.Int(42)); err == nil {
		t.Fatal("text Write(int) succeeded, want TypeError")
	} else if got := exceptionText(t, err); got != "expected a string or other character buffer object" {
		t.Errorf("text Write(int) error = %q", got)
	}
	if _, err := tf.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	if _, err := tf.Write(pytypes.String("")); err == nil {
		t.Fatal("text Write on closed file succeeded, want ValueError")
	} else if got := exceptionText(t, err); got != "I/O operation on closed file." {
		t.Errorf("closed text Write error = %q", got)
	}

	bobj, err := OpenTextFile(path, "wb", -1, "ignored", "ignored")
	if err != nil {
		t.Fatalf("OpenTextFile binary failed: %v", err)
	}
	bf := bobj.(*File)
	if _, err := bf.Write(pytypes.String("abc")); err == nil {
		t.Fatal("binary Write(String) succeeded, want TypeError")
	} else if got := exceptionText(t, err); got != "a bytes-like object is required, not 'str'" {
		t.Errorf("binary Write(String) error = %q", got)
	}
	if _, err := bf.Write(pytypes.Int(42)); err == nil {
		t.Fatal("binary Write(int) succeeded, want TypeError")
	} else if got := exceptionText(t, err); got != "expected a string or other character buffer object" {
		t.Errorf("binary Write(int) error = %q", got)
	}
	for _, attr := range []string{"encoding", "errors", "newlines"} {
		if _, err := pytypes.GetAttrString(bf, attr); err == nil {
			t.Errorf("binary .%s succeeded, want AttributeError", attr)
		}
	}
	if _, err := bf.Write(pytypes.Bytes("abc")); err != nil {
		t.Fatalf("binary Write(Bytes) failed: %v", err)
	}
	if _, err := bf.Close(); err != nil {
		t.Fatalf("binary Close failed: %v", err)
	}
	if _, err := bf.Write(pytypes.Bytes("x")); err == nil {
		t.Fatal("binary Write on closed file succeeded, want ValueError")
	} else if got := exceptionText(t, err); got != "I/O operation on closed file." {
		t.Errorf("closed binary Write error = %q", got)
	}
}

// TestFileReadInvalidUTF8AndHandlers checks decoding errors on read, the
// replace/ignore handlers and latin-1 decoding.
func TestFileReadInvalidUTF8AndHandlers(t *testing.T) {
	encodingTestReset(t)
	pycodec.SetUTF8Mode(true)
	dir := t.TempDir()
	path := filepath.Join(dir, "bad.txt")
	if err := os.WriteFile(path, []byte("caf\xe9"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	obj, err := OpenTextFile(path, "r", -1, pycodec.DefaultTextEncoding(), "strict")
	if err != nil {
		t.Fatalf("OpenTextFile failed: %v", err)
	}
	f := obj.(*File)
	if _, err := f.Read(pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err == nil {
		t.Fatal("Read on invalid UTF-8 succeeded, want UnicodeDecodeError")
	} else if got := exceptionText(t, err); got != "'utf-8' codec can't decode byte 0xe9 in position 3: unexpected end of data" {
		t.Errorf("decode error = %q", got)
	}
	if _, err := f.Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}

	for _, tc := range []struct {
		encoding string
		errors   string
		want     string
	}{
		{pycodec.DefaultTextEncoding(), "replace", "caf\ufffd"},
		{pycodec.DefaultTextEncoding(), "ignore", "caf"},
		{"latin-1", "strict", "caf\u00e9"},
	} {
		obj, err := OpenTextFile(path, "r", -1, tc.encoding, tc.errors)
		if err != nil {
			t.Fatalf("OpenTextFile(%q, %q) failed: %v", tc.encoding, tc.errors, err)
		}
		f := obj.(*File)
		got, err := f.Read(pytypes.Tuple{pytypes.None}, pytypes.StringDict{})
		if err != nil {
			t.Fatalf("Read(%q, %q) failed: %v", tc.encoding, tc.errors, err)
		}
		if got != pytypes.Object(pytypes.String(tc.want)) {
			t.Errorf("Read(%q, %q) = %#v, want %q", tc.encoding, tc.errors, got, tc.want)
		}
		if _, err := f.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}
}

// TestOpenFileWrapper checks the legacy OpenFile wrapper uses the runtime
// default encoding and the strict error handler.
func TestOpenFileWrapper(t *testing.T) {
	encodingTestReset(t)
	pycodec.SetUTF8Mode(true)
	path := filepath.Join(t.TempDir(), "wrapper.txt")
	obj, err := OpenFile(path, "w", -1)
	if err != nil {
		t.Fatalf("OpenFile(w) failed: %v", err)
	}
	f := obj.(*File)
	if got := fileTestGetAttr(t, f, "encoding"); got != "utf-8" {
		t.Errorf("OpenFile encoding = %q, want utf-8", got)
	}
	if got := fileTestGetAttr(t, f, "errors"); got != "strict" {
		t.Errorf("OpenFile errors = %q, want strict", got)
	}
	if _, err := f.Write(pytypes.String("ok")); err != nil {
		t.Fatalf("Write failed: %v", err)
	}
	if _, err := f.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

// TestOpenTextFileBinaryReadResult checks binary reads return Bytes unchanged.
func TestOpenTextFileBinaryReadResult(t *testing.T) {
	encodingTestReset(t)
	pycodec.SetUTF8Mode(true)
	path := filepath.Join(t.TempDir(), "b.bin")
	if err := os.WriteFile(path, []byte{0xc3, 0xa9}, 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	obj, err := OpenTextFile(path, "rb", -1, "", "")
	if err != nil {
		t.Fatalf("OpenTextFile(rb) failed: %v", err)
	}
	f := obj.(*File)
	got, err := f.Read(pytypes.Tuple{pytypes.None}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("Read failed: %v", err)
	}
	if b, ok := got.(pytypes.Bytes); !ok || string(b) != "\xc3\xa9" {
		t.Errorf("Read(binary) = %#v, want bytes c3 a9", got)
	}
	// read(0) returns empty Bytes in binary mode.
	empty, err := f.Read(pytypes.Tuple{pytypes.Int(0)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("Read(0) failed: %v", err)
	}
	if b, ok := empty.(pytypes.Bytes); !ok || len(b) != 0 {
		t.Errorf("Read(0) = %#v, want empty Bytes", empty)
	}
	if _, err := f.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	// Text read(0) returns the empty string.
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	tobj, err := OpenTextFile(path, "r", -1, pycodec.DefaultTextEncoding(), "strict")
	if err != nil {
		t.Fatalf("OpenTextFile(r) failed: %v", err)
	}
	tf := tobj.(*File)
	emptyText, err := tf.Read(pytypes.Tuple{pytypes.Int(0)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("text Read(0) failed: %v", err)
	}
	if s, ok := emptyText.(pytypes.String); !ok || s != "" {
		t.Errorf("text Read(0) = %#v, want empty String", emptyText)
	}
	if _, err := tf.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

// encodingTestReset saves and restores the process UTF-8 mode around a test.
// It replaces the core package's private reset helper now that the text file
// layer lives in pyio and cannot see pycodec's unexported test hook.
func encodingTestReset(t *testing.T) {
	t.Helper()
	was := pycodec.UTF8Mode()
	t.Cleanup(func() { pycodec.SetUTF8Mode(was) })
}
