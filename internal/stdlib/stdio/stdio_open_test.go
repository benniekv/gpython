// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package stdio

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/pytypes"
)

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
