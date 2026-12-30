// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The buffered binary stream classes.

package stdio

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// defaultBufferSize is io.DEFAULT_BUFFER_SIZE in CPython 3.15.
const defaultBufferSize = 131072

// bufferedNew reads the shared (raw, buffer_size) constructor arguments.
func bufferedNew(name string, kind kind, typ *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		rawObj     pytypes.Object
		bufferSize pytypes.Object = pytypes.Int(defaultBufferSize)
	)
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "O|i:"+name,
		[]string{"raw", "buffer_size"}, &rawObj, &bufferSize); err != nil {
		return nil, err
	}
	raw, ok := rawObj.(*Stream)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"argument 1 must be an IOBase object, not %s", rawObj.Type().Name)
	}
	n, err := pytypes.MakeGoInt(bufferSize)
	if err != nil {
		return nil, err
	}
	if n <= 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "buffer size must be strictly positive")
	}
	return &Stream{
		kind:       kind,
		typ:        typ,
		raw:        raw,
		bufferSize: n,
	}, nil
}

// BufferedReaderNew constructs a BufferedReader.
func BufferedReaderNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return bufferedNew("BufferedReader", kindBufferedReader, BufferedReaderType, args, kwargs)
}

// BufferedWriterNew constructs a BufferedWriter.
func BufferedWriterNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return bufferedNew("BufferedWriter", kindBufferedWriter, BufferedWriterType, args, kwargs)
}

// BufferedRandomNew constructs a BufferedRandom.
func BufferedRandomNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return bufferedNew("BufferedRandom", kindBufferedRandom, BufferedRandomType, args, kwargs)
}

// BufferedRWPairNew constructs a BufferedRWPair over a reader and a writer.
func BufferedRWPairNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		readerObj  pytypes.Object
		writerObj  pytypes.Object
		bufferSize pytypes.Object = pytypes.Int(defaultBufferSize)
	)
	if err := pytypes.ParseTupleAndKeywords(args, kwargs, "OO|i:BufferedRWPair",
		[]string{"reader", "writer", "buffer_size"}, &readerObj, &writerObj, &bufferSize); err != nil {
		return nil, err
	}
	reader, ok := readerObj.(*Stream)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"argument 1 must be an IOBase object, not %s", readerObj.Type().Name)
	}
	writer, ok := writerObj.(*Stream)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"argument 2 must be an IOBase object, not %s", writerObj.Type().Name)
	}
	n, err := pytypes.MakeGoInt(bufferSize)
	if err != nil {
		return nil, err
	}
	if n <= 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "buffer size must be strictly positive")
	}
	return &Stream{
		kind:       kindBufferedRWPair,
		typ:        BufferedRWPairType,
		reader:     reader,
		writer:     writer,
		bufferSize: n,
	}, nil
}
