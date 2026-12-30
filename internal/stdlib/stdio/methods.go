// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Registration and wrappers for the Python-visible methods of the _io types.

package stdio

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// addMethod installs a Python method on t.
func addMethod(t *pytypes.Type, name, doc string, fn interface{}) {
	t.Dict.Set(name, pytypes.MustNewMethod(name, fn, 0, doc))
}

// registerAllMethods registers every method on the base and concrete classes.
func registerAllMethods() {
	// IOBase methods shared by every stream class.
	addMethod(IOBaseType, "close", "Close the stream.", mClose)
	addMethod(IOBaseType, "flush", "Flush write buffers, if applicable.", mFlush)
	addMethod(IOBaseType, "fileno", "Return the underlying file descriptor.", mFileno)
	addMethod(IOBaseType, "isatty", "Return True if the stream is interactive.", mIsatty)
	addMethod(IOBaseType, "readable", "Return whether the object is readable.", mReadable)
	addMethod(IOBaseType, "writable", "Return whether the object is writable.", mWritable)
	addMethod(IOBaseType, "seekable", "Return whether the object is seekable.", mSeekable)
	addMethod(IOBaseType, "readline", "Read and return one line from the stream.", mReadline)
	addMethod(IOBaseType, "readlines", "Return a list of lines from the stream.", mReadlines)
	addMethod(IOBaseType, "writelines", "Write a list of lines to the stream.", mWritelines)
	addMethod(IOBaseType, "seek", "Change the stream position.", mSeek)
	addMethod(IOBaseType, "tell", "Return the current stream position.", mTell)
	addMethod(IOBaseType, "truncate", "Truncate the stream to size bytes.", mTruncate)

	// RawIOBase and BufferedIOBase add the byte-transfer methods.
	addMethod(RawIOBaseType, "read", "Read up to size bytes from the stream.", mRead)
	addMethod(RawIOBaseType, "readall", "Read all remaining bytes.", mReadall)
	addMethod(RawIOBaseType, "readinto", "Read bytes into a pre-allocated buffer.", mReadinto)
	addMethod(RawIOBaseType, "write", "Write the given bytes to the stream.", mWrite)

	addMethod(BufferedIOBaseType, "read", "Read up to size bytes from the stream.", mRead)
	addMethod(BufferedIOBaseType, "read1", "Read up to size bytes with at most one raw read.", mRead1)
	addMethod(BufferedIOBaseType, "readinto", "Read bytes into a pre-allocated buffer.", mReadinto)
	addMethod(BufferedIOBaseType, "readinto1", "Read bytes into a pre-allocated buffer.", mReadinto)
	addMethod(BufferedIOBaseType, "write", "Write the given bytes to the stream.", mWrite)
	addMethod(BufferedIOBaseType, "detach", "Separate the underlying raw stream from the buffer.", mDetach)

	// TextIOBase adds the text-transfer methods.
	addMethod(TextIOBaseType, "read", "Read up to size characters from the stream.", mRead)
	addMethod(TextIOBaseType, "write", "Write the given text to the stream.", mWrite)
	addMethod(TextIOBaseType, "detach", "Separate the underlying buffer from the text stream.", mDetach)

	// Class-specific methods.
	addMethod(BytesIOType, "getvalue", "Return the contents of the buffer as bytes.", mGetValue)
	addMethod(BytesIOType, "getbuffer", "Return a readable and writable view of the buffer.", mGetBuffer)
	addMethod(StringIOType, "getvalue", "Return the contents of the buffer as str.", mGetValue)
	addMethod(BufferedReaderType, "peek", "Return buffered bytes without advancing the position.", mPeek)
	addMethod(BufferedRandomType, "peek", "Return buffered bytes without advancing the position.", mPeek)
	addMethod(BufferedRWPairType, "peek", "Return buffered bytes from the reader.", mPeek)

	// IncrementalNewlineDecoder.
	addMethod(IncrementalNewlineDecoderType, "decode", "Decode input, translating newlines when enabled.", mDecoderDecode)
	addMethod(IncrementalNewlineDecoderType, "getstate", "Return the decoder state.", mDecoderGetState)
	addMethod(IncrementalNewlineDecoderType, "setstate", "Set the decoder state.", mDecoderSetState)
	addMethod(IncrementalNewlineDecoderType, "reset", "Reset the decoder state.", mDecoderReset)
}

// mClose implements close().
func mClose(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "close", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	if err := s.closeStream(); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// mFlush implements flush().
func mFlush(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "flush", 0, 0); err != nil {
		return nil, err
	}
	if err := self.(*Stream).flushStream(); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// mFileno implements fileno().
func mFileno(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "fileno", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	switch s.kind {
	case kindFileIO:
		fd, err := s.fileIOFileno()
		if err != nil {
			return nil, err
		}
		return pytypes.Int(fd), nil
	case kindLegacyText:
		if err := s.checkClosed("fileno"); err != nil {
			return nil, err
		}
		return pytypes.Int(s.file.Fd()), nil
	default:
		if err := s.checkClosed("fileno"); err != nil {
			return nil, err
		}
		return nil, errUnsupported("fileno")
	}
}

// mIsatty implements isatty().
func mIsatty(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "isatty", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	if err := s.checkClosed("isatty"); err != nil {
		return nil, err
	}
	return pytypes.False, nil
}

// mReadable implements readable().
func mReadable(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "readable", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	if err := s.checkClosed("readable"); err != nil {
		return nil, err
	}
	return pytypes.Bool(s.readableImpl()), nil
}

// mWritable implements writable().
func mWritable(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "writable", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	if err := s.checkClosed("writable"); err != nil {
		return nil, err
	}
	return pytypes.Bool(s.writableImpl()), nil
}

// mSeekable implements seekable().
func mSeekable(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "seekable", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	if err := s.checkClosed("seekable"); err != nil {
		return nil, err
	}
	return pytypes.Bool(s.seekableImpl()), nil
}

// sizeArg parses an optional size argument, where None or absence is -1.
func sizeArg(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (int64, error) {
	var arg pytypes.Object = pytypes.None
	if err := pytypes.UnpackTuple(args, kwargs, name, 0, 1, &arg); err != nil {
		return 0, err
	}
	if arg == pytypes.None {
		return -1, nil
	}
	n, err := pytypes.MakeGoInt64(arg)
	if err != nil {
		return 0, err
	}
	return n, nil
}

// mRead implements read(size=-1).
func mRead(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	n, err := sizeArg("read", args, kwargs)
	if err != nil {
		return nil, err
	}
	return self.(*Stream).readImpl(n)
}

// mRead1 implements read1(size=-1).
func mRead1(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	n, err := sizeArg("read1", args, kwargs)
	if err != nil {
		return nil, err
	}
	return self.(*Stream).readImpl(n)
}

// mReadall implements readall().
func mReadall(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "readall", 0, 0); err != nil {
		return nil, err
	}
	return self.(*Stream).readImpl(-1)
}

// mReadinto implements readinto(b) by raising UnsupportedOperation until a
// writable buffer type exists in gpython.
func mReadinto(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var buf pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "readinto", 1, 1, &buf); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	if err := s.checkClosed("readinto"); err != nil {
		return nil, err
	}
	return nil, errUnsupported("readinto")
}

// writeObject implements the Python write() argument checking and dispatch.
func writeObject(s *Stream, obj pytypes.Object) (int, error) {
	switch s.kind {
	case kindStringIO:
		if err := s.checkClosed("write"); err != nil {
			return 0, err
		}
		text, ok := obj.(pytypes.String)
		if !ok {
			return 0, pytypes.ExceptionNewf(pytypes.TypeError,
				"string argument expected, got '%s'", obj.Type().Name)
		}
		return s.stringIOWrite(string(text))
	case kindTextIOWrapper:
		if err := s.checkClosed("write"); err != nil {
			return 0, err
		}
		text, ok := obj.(pytypes.String)
		if !ok {
			return 0, pytypes.ExceptionNewf(pytypes.TypeError,
				"write() argument must be str, not %s", obj.Type().Name)
		}
		return s.textWrite(string(text))
	case kindLegacyText:
		if err := s.checkClosed("write"); err != nil {
			return 0, err
		}
		text, ok := obj.(pytypes.String)
		if !ok {
			return 0, pytypes.ExceptionNewf(pytypes.TypeError,
				"write() argument must be str, not %s", obj.Type().Name)
		}
		res, err := s.legacyWrite(string(text))
		if err != nil {
			return 0, err
		}
		return int(res.(pytypes.Int)), nil
	default:
		b, err := bytesArg(obj)
		if err != nil {
			return 0, err
		}
		return s.writeImplBytes([]byte(b))
	}
}

// mWrite implements write(obj).
func mWrite(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var obj pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "write", 1, 1, &obj); err != nil {
		return nil, err
	}
	n, err := writeObject(self.(*Stream), obj)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(n), nil
}

// mReadline implements readline(size=-1).
func mReadline(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	n, err := sizeArg("readline", args, kwargs)
	if err != nil {
		return nil, err
	}
	return self.(*Stream).readlineImpl(n)
}

// readlineImpl dispatches readline across the text and binary classes.
func (s *Stream) readlineImpl(size int64) (pytypes.Object, error) {
	switch s.kind {
	case kindTextIOWrapper:
		return s.textReadline(size)
	case kindStringIO:
		return s.stringIOReadline(size)
	case kindLegacyText:
		return s.legacyReadLine(size)
	case kindBufferedWriter:
		if err := s.checkClosed("readline"); err != nil {
			return nil, err
		}
		return nil, errUnsupported("read")
	default:
		return s.readlineBytes(size)
	}
}

// mReadlines implements readlines(hint=-1).
func mReadlines(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	hint, err := sizeArg("readlines", args, kwargs)
	if err != nil {
		return nil, err
	}
	s := self.(*Stream)
	items := []pytypes.Object{}
	total := 0
	for {
		line, err := s.readlineImpl(-1)
		if err != nil {
			return nil, err
		}
		if isEmptyResult(line) {
			break
		}
		items = append(items, line)
		total += charLen(line)
		if hint > 0 && int64(total) >= hint {
			break
		}
	}
	return &pytypes.List{Items: items}, nil
}

// mWritelines implements writelines(lines).
func mWritelines(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var lines pytypes.Object
	if err := pytypes.UnpackTuple(args, kwargs, "writelines", 1, 1, &lines); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	iter, err := pytypes.Iter(lines)
	if err != nil {
		return nil, err
	}
	for {
		item, err := pytypes.Next(iter)
		if err == pytypes.StopIteration {
			break
		}
		if err != nil {
			return nil, err
		}
		if _, err := writeObject(s, item); err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

// mSeek implements seek(offset, whence=0).
func mSeek(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		offsetObj pytypes.Object
		whenceObj pytypes.Object = pytypes.Int(0)
	)
	if err := pytypes.UnpackTuple(args, kwargs, "seek", 1, 2, &offsetObj, &whenceObj); err != nil {
		return nil, err
	}
	offset, err := pytypes.MakeGoInt64(offsetObj)
	if err != nil {
		return nil, err
	}
	whence, err := pytypes.MakeGoInt(whenceObj)
	if err != nil {
		return nil, err
	}
	pos, err := self.(*Stream).seekImpl(offset, whence)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(pos), nil
}

// mTell implements tell().
func mTell(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "tell", 0, 0); err != nil {
		return nil, err
	}
	pos, err := self.(*Stream).tellImpl()
	if err != nil {
		return nil, err
	}
	return pytypes.Int(pos), nil
}

// mTruncate implements truncate(size=None).
func mTruncate(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var sizeObj pytypes.Object = pytypes.None
	if err := pytypes.UnpackTuple(args, kwargs, "truncate", 0, 1, &sizeObj); err != nil {
		return nil, err
	}
	hasSize := sizeObj != pytypes.None
	var size int64
	if hasSize {
		var err error
		size, err = pytypes.MakeGoInt64(sizeObj)
		if err != nil {
			return nil, err
		}
	}
	n, err := self.(*Stream).truncateImpl(size, hasSize)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(n), nil
}

// mDetach implements detach().
func mDetach(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "detach", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	switch s.kind {
	case kindTextIOWrapper:
		if err := s.checkClosed("detach"); err != nil {
			return nil, err
		}
		buf := s.buffer
		s.buffer = nil
		s.detached = true
		return buf, nil
	case kindBufferedReader, kindBufferedWriter, kindBufferedRandom:
		if err := s.checkClosed("detach"); err != nil {
			return nil, err
		}
		raw := s.raw
		s.raw = nil
		s.detached = true
		return raw, nil
	default:
		if err := s.checkClosed("detach"); err != nil {
			return nil, err
		}
		return nil, errUnsupported("detach")
	}
}

// mPeek implements peek(n).
func mPeek(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var sizeObj pytypes.Object = pytypes.Int(0)
	if err := pytypes.UnpackTuple(args, kwargs, "peek", 0, 1, &sizeObj); err != nil {
		return nil, err
	}
	n, err := pytypes.MakeGoInt(sizeObj)
	if err != nil {
		return nil, err
	}
	s := self.(*Stream)
	if s.kind == kindBufferedRWPair {
		if err := s.checkClosed("peek"); err != nil {
			return nil, err
		}
		if s.reader == nil {
			return nil, errUnsupported("peek")
		}
		return s.reader.peekImpl(n)
	}
	return s.peekImpl(n)
}

// mGetValue implements getvalue() for BytesIO and StringIO.
func mGetValue(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "getvalue", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	switch s.kind {
	case kindBytesIO:
		return s.bytesIOGetValue()
	case kindStringIO:
		return s.stringIOGetValue()
	default:
		return nil, errUnsupported("getvalue")
	}
}

// mGetBuffer implements getbuffer() as an UnsupportedOperation until the
// buffer protocol exists in gpython.
func mGetBuffer(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := pytypes.UnpackTuple(args, kwargs, "getbuffer", 0, 0); err != nil {
		return nil, err
	}
	s := self.(*Stream)
	if err := s.checkClosed("getbuffer"); err != nil {
		return nil, err
	}
	return nil, errUnsupported("getbuffer")
}
