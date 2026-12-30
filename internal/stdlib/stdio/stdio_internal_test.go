// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the _io accelerator internals and the shared open stack.

package stdio

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pycodec"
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
	obj, err = StringIONew(StringIOType,
		pytypes.Tuple{pytypes.None, pytypes.String("")}, pytypes.StringDict{})
	if err != nil {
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

// TestOpenAndOpenFD checks the shared open stack, PEP 686 defaults, open_code
// and os.fdopen's OpenFD helper.
func TestOpenAndOpenFD(t *testing.T) {
	was := pycodec.UTF8Mode()
	t.Cleanup(func() { pycodec.SetUTF8Mode(was) })
	pycodec.SetUTF8Mode(true)
	dir := t.TempDir()
	path := filepath.Join(dir, "t.txt")

	obj, err := Open(pytypes.Tuple{pytypes.String(path), pytypes.String("w")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("Open(w) failed: %v", err)
	}
	s := obj.(*Stream)
	if _, err := mWrite(s, pytypes.Tuple{pytypes.String("hello\n")}, pytypes.StringDict{}); err != nil {
		t.Fatalf("write failed: %v", err)
	}
	if err := s.closeStream(); err != nil {
		t.Fatalf("close failed: %v", err)
	}
	obj, err = Open(pytypes.Tuple{pytypes.String(path), pytypes.String("r")},
		newKwargs(pytypes.DictItem{Key: "newline", Value: pytypes.String("\n")}))
	if err != nil {
		t.Fatalf("Open(r) failed: %v", err)
	}
	s = obj.(*Stream)
	if got, err := mReadline(s, nil, pytypes.StringDict{}); err != nil || got != pytypes.Object(pytypes.String("hello\n")) {
		t.Errorf("readline = %q, %v", got, err)
	}
	if err := s.closeStream(); err != nil {
		t.Fatalf("close failed: %v", err)
	}

	// open() error paths.
	_, err = Open(pytypes.Tuple{pytypes.String(path), pytypes.String("wb")},
		newKwargs(pytypes.DictItem{Key: "encoding", Value: pytypes.String("utf-8")}))
	wantExc(t, err, pytypes.ValueError, "binary mode doesn't take an encoding argument")
	_, err = Open(pytypes.Tuple{pytypes.String(path), pytypes.String("r"), pytypes.Int(0)}, pytypes.StringDict{})
	wantExc(t, err, pytypes.ValueError, "can't have unbuffered text I/O")
	_, err = Open(pytypes.Tuple{pytypes.String(path), pytypes.String("r")},
		newKwargs(pytypes.DictItem{Key: "opener", Value: pytypes.String("x")}))
	wantExc(t, err, pytypes.NotImplementedError, "opener not implemented yet")
	// Binary buffering=0 returns FileIO.
	obj, err = Open(pytypes.Tuple{pytypes.String(path), pytypes.String("rb"), pytypes.Int(0)}, pytypes.StringDict{})
	if err != nil || obj.(*Stream).kind != kindFileIO {
		t.Errorf("Open(rb, 0) = %v, %v; want FileIO", obj, err)
	} else {
		_ = obj.(*Stream).closeStream()
	}
	// Unknown encoding truncates a "w" file before failing.
	_, err = Open(pytypes.Tuple{pytypes.String(path), pytypes.String("w")},
		newKwargs(pytypes.DictItem{Key: "encoding", Value: pytypes.String("nope")}))
	wantExc(t, err, pytypes.LookupError, "unknown encoding: nope")
	info, statErr := os.Stat(path)
	if statErr != nil || info.Size() != 0 {
		t.Errorf("file after failed encoding: info=%v err=%v, want empty", info, statErr)
	}
	// open_code returns a BufferedReader over the file.
	codeObj, err := openCode(nil, pytypes.Tuple{pytypes.String(path)}, pytypes.StringDict{})
	if err != nil || codeObj.(*Stream).kind != kindBufferedReader {
		t.Errorf("openCode = %v, %v; want BufferedReader", codeObj, err)
	} else {
		_ = codeObj.(*Stream).closeStream()
	}
	// text_encoding reflects UTF-8 mode.
	enc, err := textEncoding(nil, pytypes.Tuple{pytypes.None}, pytypes.StringDict{})
	if err != nil || enc != pytypes.Object(pytypes.String("utf-8")) {
		t.Errorf("text_encoding(None) = %v, %v", enc, err)
	}
	pycodec.SetUTF8Mode(false)
	enc, err = textEncoding(nil, pytypes.Tuple{pytypes.None}, pytypes.StringDict{})
	if err != nil || enc != pytypes.Object(pytypes.String("locale")) {
		t.Errorf("text_encoding(None) utf8 off = %v, %v", enc, err)
	}
	// OpenFD wraps a fresh OS file as a text stream.
	fd, err := os.OpenFile(filepath.Join(dir, "fd.txt"), os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		t.Fatalf("OpenFile failed: %v", err)
	}
	fdObj, err := OpenFD(fd, pytypes.Int(3), "w+", -1, pytypes.None)
	if err != nil {
		t.Fatalf("OpenFD failed: %v", err)
	}
	fs := fdObj.(*Stream)
	if _, err := mWrite(fs, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}); err != nil {
		t.Fatalf("OpenFD write failed: %v", err)
	}
	if err := fs.closeStream(); err != nil {
		t.Fatalf("OpenFD close failed: %v", err)
	}
}

// TestBufferedInternals checks peek lookahead, buffered writes and the pair.
func TestBufferedInternals(t *testing.T) {
	raw := newBytesIO([]byte("abcdef"))
	brObj, err := BufferedReaderNew(BufferedReaderType,
		pytypes.Tuple{raw, pytypes.Int(4)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("BufferedReaderNew failed: %v", err)
	}
	br := brObj.(*Stream)
	if peek, err := br.peekImpl(2); err != nil || string(peek.(pytypes.Bytes)) != "ab" {
		t.Errorf("peek(2) = %q, %v", peek, err)
	}
	if pos, err := br.tellImpl(); err != nil || pos != 0 {
		t.Errorf("tell after peek = %d, %v; want 0", pos, err)
	}
	if got, err := br.readBytes(3); err != nil || string(got) != "abc" {
		t.Errorf("read(3) = %q, %v", got, err)
	}
	if _, err := br.seekImpl(0, 0); err != nil {
		t.Fatalf("seek failed: %v", err)
	}
	if got, err := br.readBytes(-1); err != nil || string(got) != "abcdef" {
		t.Errorf("read all = %q, %v", got, err)
	}
	if _, err := br.writeImplBytes([]byte("x")); err == nil {
		t.Fatal("BufferedReader.write succeeded")
	}
	_ = br.closeStream()
	if _, err := br.readImpl(1); err == nil {
		t.Fatal("closed read succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "read of closed file")
	}
	if err := br.flushStream(); err == nil {
		t.Fatal("closed flush succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "I/O operation on closed file.")
	}

	dst := newBytesIO(nil)
	bwObj, err := BufferedWriterNew(BufferedWriterType,
		pytypes.Tuple{dst, pytypes.Int(4)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("BufferedWriterNew failed: %v", err)
	}
	bw := bwObj.(*Stream)
	if n, err := bw.writeImplBytes([]byte("xy")); err != nil || n != 2 {
		t.Errorf("write = %d, %v", n, err)
	}
	if _, err := bw.truncateImpl(1, true); err != nil {
		t.Fatalf("truncate failed: %v", err)
	}
	if err := bw.flushStream(); err != nil {
		t.Fatalf("flush failed: %v", err)
	}
	if got, _ := dst.bytesIOGetValue(); string(got.(pytypes.Bytes)) != "x" {
		t.Errorf("dst = %q, want x", got)
	}
	_ = bw.closeStream()
	bw.closed = true
	if err := bw.flushStream(); err == nil {
		t.Fatal("closed flush succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "flush of closed file")
	}
	if _, err := bw.writeImplBytes([]byte("z")); err == nil {
		t.Fatal("closed write succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "write to closed file")
	}

	r := newBytesIO([]byte("abc"))
	rbr, err := BufferedReaderNew(BufferedReaderType,
		pytypes.Tuple{r, pytypes.Int(4)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("BufferedReaderNew failed: %v", err)
	}
	w := newBytesIO(nil)
	pairObj, err := BufferedRWPairNew(BufferedRWPairType,
		pytypes.Tuple{rbr, w, pytypes.Int(4)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("BufferedRWPairNew failed: %v", err)
	}
	pair := pairObj.(*Stream)
	if _, err := mPeek(pair, pytypes.Tuple{pytypes.Int(2)}, pytypes.StringDict{}); err != nil {
		t.Fatalf("pair peek failed: %v", err)
	}
	if _, err := pair.seekImpl(0, 0); err == nil {
		t.Fatal("pair seek succeeded")
	}
	if _, err := mTruncate(pair, nil, pytypes.StringDict{}); err == nil {
		t.Fatal("pair truncate succeeded")
	}
	_ = pair.closeStream()
}

// TestTextInternals checks TextIOWrapper seek/tell and truncate, plus newline
// and closed error paths.
func TestTextInternals(t *testing.T) {
	buf := newBytesIO([]byte("h\u00e9llo\n"))
	twObj, err := TextIOWrapperNew(TextIOWrapperType,
		pytypes.Tuple{buf, pytypes.String("utf-8")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("TextIOWrapperNew failed: %v", err)
	}
	tw := twObj.(*Stream)
	if got, err := tw.textRead(1); err != nil || got != pytypes.Object(pytypes.String("h")) {
		t.Errorf("read(1) = %q, %v", got, err)
	}
	if pos, err := tw.textTell(); err != nil || pos != 1 {
		t.Errorf("tell = %d, %v; want 1", pos, err)
	}
	if pos, err := tw.textSeek(1, 0); err != nil || pos != 1 {
		t.Errorf("seek(1) = %d, %v", pos, err)
	}
	if got, err := tw.textRead(1); err != nil || got != pytypes.Object(pytypes.String("\u00e9")) {
		t.Errorf("read after seek = %q, %v", got, err)
	}
	if _, err := tw.textSeek(999, 0); err == nil {
		t.Fatal("seek(999) succeeded")
	}
	if _, err := tw.textSeek(0, 1); err == nil {
		t.Fatal("seek whence 1 succeeded")
	}
	if _, err := tw.textTruncate(1, true); err != nil {
		t.Fatalf("truncate failed: %v", err)
	}
	if err := tw.closeStream(); err != nil {
		t.Fatalf("close failed: %v", err)
	}
	if _, err := tw.textRead(1); err == nil {
		t.Fatal("closed text read succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "I/O operation on closed file.")
	}
	// Detached wrapper errors.
	buf2 := newBytesIO(nil)
	tw2, _ := TextIOWrapperNew(TextIOWrapperType, pytypes.Tuple{buf2}, pytypes.StringDict{})
	ts := tw2.(*Stream)
	if _, err := mDetach(ts, nil, pytypes.StringDict{}); err != nil {
		t.Fatalf("detach failed: %v", err)
	}
	if _, err := ts.M__getattr__("closed"); err == nil {
		t.Fatal("detached closed succeeded")
	} else {
		wantExc(t, err, pytypes.ValueError, "underlying buffer has been detached")
	}
	if _, err := ts.textRead(1); err == nil {
		t.Fatal("detached read succeeded")
	}
}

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
