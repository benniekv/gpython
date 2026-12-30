// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stdio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestMethodEdges checks the method wrappers' unsupported operations and the
// remaining attribute paths.
func TestMethodEdges(t *testing.T) {
	b := newBytesIO([]byte("abc"))
	if _, err := mGetBuffer(b, nil, pytypes.StringDict{}); err == nil {
		t.Fatal("getbuffer succeeded")
	}
	if _, err := mReadinto(b, pytypes.Tuple{pytypes.Bytes{}}, pytypes.StringDict{}); err == nil {
		t.Fatal("readinto succeeded")
	}
	if _, err := mDetach(b, nil, pytypes.StringDict{}); err == nil {
		t.Fatal("BytesIO detach succeeded")
	}
	if _, err := mFileno(b, nil, pytypes.StringDict{}); err == nil {
		t.Fatal("BytesIO fileno succeeded")
	}
	if got, err := mIsatty(b, nil, pytypes.StringDict{}); err != nil || got != pytypes.False {
		t.Errorf("isatty = %v, %v", got, err)
	}
	if got, err := mReadable(b, nil, pytypes.StringDict{}); err != nil || got != pytypes.True {
		t.Errorf("readable = %v, %v", got, err)
	}
	if got, err := mWritable(b, nil, pytypes.StringDict{}); err != nil || got != pytypes.True {
		t.Errorf("writable = %v, %v", got, err)
	}
	if _, err := mWritelines(b, pytypes.Tuple{pytypes.NewListFromItems([]pytypes.Object{
		pytypes.Bytes("x"), pytypes.Bytes("y"),
	})}, pytypes.StringDict{}); err != nil {
		t.Fatalf("writelines failed: %v", err)
	}
	if got, err := mReadlines(b, nil, pytypes.StringDict{}); err != nil || len(got.(*pytypes.List).Items) != 1 {
		t.Errorf("readlines = %v, %v", got, err)
	}
	if _, err := b.bytesIOSeek(0, 0); err != nil {
		t.Fatalf("seek failed: %v", err)
	}
	if got, err := mRead1(b, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err != nil ||
		string(got.(pytypes.Bytes)) != "x" {
		t.Errorf("read1 = %q, %v", got, err)
	}
	if _, err := b.M__getattr__("nope"); err == nil {
		t.Fatal("unknown attribute succeeded")
	} else {
		wantExc(t, err, pytypes.AttributeError, "'BytesIO' object has no attribute 'nope'")
	}
	// Buffered attributes delegate name/mode to the raw FileIO.
	dir := t.TempDir()
	path := filepath.Join(dir, "x")
	f, err := os.Create(path)
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	f.Close()
	rawObj, _ := FileIONew(FileIOType, pytypes.Tuple{pytypes.String(path)}, pytypes.StringDict{})
	raw := rawObj.(*Stream)
	brObj, _ := BufferedReaderNew(BufferedReaderType, pytypes.Tuple{raw}, pytypes.StringDict{})
	br := brObj.(*Stream)
	if obj, err := br.M__getattr__("name"); err != nil || obj != pytypes.Object(pytypes.String(path)) {
		t.Errorf("BufferedReader.name = %v, %v", obj, err)
	}
	if obj, err := br.M__getattr__("mode"); err != nil || obj != pytypes.Object(pytypes.String("rb")) {
		t.Errorf("BufferedReader.mode = %v, %v", obj, err)
	}
	if obj, err := br.M__getattr__("raw"); err != nil || obj != pytypes.Object(raw) {
		t.Errorf("BufferedReader.raw = %v, %v", obj, err)
	}
	if _, err := mReadall(raw, nil, pytypes.StringDict{}); err != nil {
		t.Errorf("readall failed: %v", err)
	}
	_ = br.closeStream()
}

// TestLegacyHelpers checks the internal/pyio compatibility constructors and
// their Go methods.
func TestLegacyHelpers(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "legacy.txt")
	obj, err := OpenLegacyTextFile(path, "w", -1, "latin-1", "strict")
	if err != nil {
		t.Fatalf("OpenLegacyTextFile failed: %v", err)
	}
	s := obj.(*Stream)
	if n, err := s.Write(pytypes.String("caf\u00e9")); err != nil || n != pytypes.Object(pytypes.Int(4)) {
		t.Errorf("Write = %v, %v", n, err)
	}
	if _, err := s.Flush(); err != nil {
		t.Errorf("Flush failed: %v", err)
	}
	if _, err := s.Read(pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err != nil {
		// The file is write-only; any error is acceptable here, only the
		// call path is under test.
		t.Logf("Read on write-only legacy file: %v", err)
	}
	if _, err := s.Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}
	if _, err := s.Write(pytypes.String("x")); err == nil {
		t.Fatal("Write on closed legacy file succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "I/O operation on closed file.")
	}
	// Read back text and binary through the Go Read/ReadLine methods.
	robj, err := OpenLegacyTextFile(path, "r", -1, "latin-1", "strict")
	if err != nil {
		t.Fatalf("OpenLegacyTextFile(r) failed: %v", err)
	}
	rs := robj.(*Stream)
	if got, err := rs.Read(pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err != nil ||
		got != pytypes.Object(pytypes.String("caf\u00e9")) {
		t.Errorf("Read = %q, %v", got, err)
	}
	_, _ = rs.Close()
	bobj, err := OpenLegacyFile(path, "rb", -1)
	if err != nil {
		t.Fatalf("OpenLegacyFile failed: %v", err)
	}
	bs := bobj.(*Stream)
	if got, err := bs.Read(pytypes.Tuple{pytypes.Int(2)}, pytypes.StringDict{}); err != nil ||
		string(got.(pytypes.Bytes)) != "ca" {
		t.Errorf("binary Read = %q, %v", got, err)
	}
	if got, err := bs.ReadLine(pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err != nil ||
		string(got.(pytypes.Bytes)) != "f\xe9" {
		t.Errorf("binary ReadLine = %q, %v", got, err)
	}
	_, _ = bs.Close()

	// The legacy stream's Read and ReadLine paths read UTF-8 text.
	asciiPath := filepath.Join(dir, "legacy-read.txt")
	if err := os.WriteFile(asciiPath, []byte("ab\ncd"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	rf, err := os.Open(asciiPath)
	if err != nil {
		t.Fatalf("Open failed: %v", err)
	}
	rl := NewLegacyTextFile(rf, FileRead, "strict")
	if got, err := rl.Read(pytypes.Tuple{pytypes.Int(2)}, pytypes.StringDict{}); err != nil ||
		got != pytypes.Object(pytypes.String("ab")) {
		t.Errorf("legacy Read = %q, %v", got, err)
	}
	if got, err := rl.ReadLine(pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err != nil ||
		got != pytypes.Object(pytypes.String("\n")) {
		t.Errorf("legacy ReadLine = %q, %v", got, err)
	}
	if err := rl.closeStream(); err != nil {
		t.Errorf("legacy read close: %v", err)
	}

	// NewLegacyTextFile exposes the historic file type and dynamic encoding.
	f, err := os.Create(filepath.Join(dir, "stream.txt"))
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	lf := NewLegacyTextFile(f, FileWrite, "")
	if lf.Type().Name != "file" {
		t.Errorf("NewLegacyTextFile type = %q, want file", lf.Type().Name)
	}
	if _, err := lf.Write(pytypes.Bytes("x")); err == nil {
		t.Fatal("legacy Write(bytes) succeeded")
	} else {
		wantExc(t, err, pytypes.TypeError, "write() argument must be str, not bytes")
	}
	if got, err := lf.Write(pytypes.String("hi")); err != nil || got != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("legacy Write = %v, %v", got, err)
	}
	if err := lf.closeStream(); err != nil {
		t.Errorf("legacy close: %v", err)
	}
}

// TestEncodingHelpers exercises the moved transcoding helpers and their error
// handler branches.
func TestEncodingHelpers(t *testing.T) {
	if got, err := encodeText(pytypes.String("caf\u00e9"), "ascii", "replace"); err != nil || string(got) != "caf?" {
		t.Errorf("encode replace = %q, %v", got, err)
	}
	if got, err := encodeText(pytypes.String("caf\u00e9"), "ascii", "ignore"); err != nil || string(got) != "caf" {
		t.Errorf("encode ignore = %q, %v", got, err)
	}
	if got, err := encodeText(pytypes.String("caf\u00e9"), "ascii", "backslashreplace"); err != nil || string(got) != `caf\xe9` {
		t.Errorf("encode backslashreplace = %q, %v", got, err)
	}
	if got, err := encodeText(pytypes.String("caf\u00e9"), "ascii", "xmlcharrefreplace"); err != nil || string(got) != "caf&#233;" {
		t.Errorf("encode xmlcharrefreplace = %q, %v", got, err)
	}
	if _, err := encodeText(pytypes.String("caf\u00e9"), "ascii", "strict"); err == nil {
		t.Fatal("strict encode succeeded")
	} else {
		wantExc(t, err, pytypes.UnicodeEncodeError,
			"'ascii' codec can't encode character '\\xe9' in position 3: ordinal not in range(128)")
	}
	if _, err := encodeText(pytypes.String("caf\u00e9"), "ascii", "bogus"); err == nil {
		t.Fatal("unknown handler encode succeeded")
	} else {
		wantExc(t, err, pytypes.LookupError, "unknown error handler name 'bogus'")
	}
	if got, err := encodeText(pytypes.String("caf\u00e9 \u20ac"), "latin-1", "replace"); err != nil || string(got) != "caf\xe9 ?" {
		t.Errorf("latin-1 replace = %q, %v", got, err)
	}
	if got, err := encodeText(pytypes.String("\u20ac\u20ac"), "latin-1", "strict"); err == nil {
		t.Errorf("multi-rune strict encode = %q, nil; want error", got)
	} else {
		wantExc(t, err, pytypes.UnicodeEncodeError,
			"'latin-1' codec can't encode characters in position 0-1: ordinal not in range(256)")
	}
	// Decoding handlers.
	if got, err := decodeText([]byte{0xe9}, "latin-1", "strict"); err != nil || got != pytypes.Object(pytypes.String("\u00e9")) {
		t.Errorf("decode latin-1 = %q, %v", got, err)
	}
	if got, err := decodeText([]byte{'c', 'a', 'f', 0xe9}, "utf-8", "replace"); err != nil ||
		got != pytypes.Object(pytypes.String("caf\ufffd")) {
		t.Errorf("decode utf-8 replace = %q, %v", got, err)
	}
	if got, err := decodeText([]byte{'c', 'a', 'f', 0xe9}, "utf-8", "ignore"); err != nil ||
		got != pytypes.Object(pytypes.String("caf")) {
		t.Errorf("decode utf-8 ignore = %q, %v", got, err)
	}
	if got, err := decodeText([]byte{'a', 0xe9, 'b'}, "ascii", "backslashreplace"); err != nil ||
		got != pytypes.Object(pytypes.String(`a\xe9b`)) {
		t.Errorf("decode ascii backslashreplace = %q, %v", got, err)
	}
	if got, err := decodeText([]byte{'a', 0xe9}, "ascii", "replace"); err != nil ||
		got != pytypes.Object(pytypes.String("a\ufffd")) {
		t.Errorf("decode ascii replace = %q, %v", got, err)
	}
	if _, err := decodeText([]byte{0x80}, "utf-8", "strict"); err == nil {
		t.Fatal("invalid start byte decode succeeded")
	} else {
		wantExc(t, err, pytypes.UnicodeDecodeError,
			"'utf-8' codec can't decode byte 0x80 in position 0: invalid start byte")
	}
	if _, err := decodeText([]byte{0xc3, 0x28}, "utf-8", "strict"); err == nil {
		t.Fatal("invalid continuation decode succeeded")
	} else {
		wantExc(t, err, pytypes.UnicodeDecodeError,
			"'utf-8' codec can't decode byte 0xc3 in position 0: invalid continuation byte")
	}
	if _, err := decodeText([]byte{'a', 0x80, 'b'}, "ascii", "strict"); err == nil {
		t.Fatal("ascii strict decode succeeded")
	} else {
		wantExc(t, err, pytypes.UnicodeDecodeError,
			"'ascii' codec can't decode byte 0x80 in position 1: ordinal not in range(128)")
	}
	if _, err := decodeText([]byte{0x80}, "utf-8", "xmlcharrefreplace"); err == nil {
		t.Fatal("xmlcharrefreplace decode succeeded")
	} else {
		wantExc(t, err, pytypes.TypeError, "don't know how to handle UnicodeDecodeError in error callback")
	}
}
