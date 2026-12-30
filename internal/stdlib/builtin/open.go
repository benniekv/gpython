// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The open() builtin for Python 3.15 (PEP 686): text encoding, errors and
// newline argument handling.

package builtin

import (
	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/pyio"
	"github.com/go-python/gpython/internal/pytypes"
)

const open_doc = `open(file, mode='r', buffering=-1, encoding=None, errors=None, newline=None, closefd=True, opener=None) -> file object

Open a file using the file() type, returns a file object.  This is the
preferred way to open a file.  See file.__doc__ for further information.`

// builtin_open implements open(). The default text encoding comes from
// pycodec.DefaultTextEncoding() (UTF-8 in PEP 686 UTF-8 mode); explicit encodings
// are validated by pyio.OpenTextFile and the error handler is resolved lazily
// on the first transcoding error, matching CPython 3.15. Newline values are
// validated but no newline translation is performed yet.
func builtin_open(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	kwlist := []string{
		"file",
		"mode",
		"buffering",
		"encoding",
		"errors",
		"newline",
		"closefd",
		"opener",
	}

	var (
		filename  pytypes.Object
		mode      pytypes.Object = pytypes.String("r")
		buffering pytypes.Object = pytypes.Int(-1)
		encoding  pytypes.Object = pytypes.None
		errors    pytypes.Object = pytypes.None
		newline   pytypes.Object = pytypes.None
		closefd   pytypes.Object = pytypes.Bool(true)
		opener    pytypes.Object = pytypes.None
	)

	err := pytypes.ParseTupleAndKeywords(args, kwargs, "s|sizzzpO:open", kwlist,
		&filename,
		&mode,
		&buffering,
		&encoding,
		&errors,
		&newline,
		&closefd,
		&opener)
	if err != nil {
		return nil, err
	}

	modeStr := string(mode.(pytypes.String))
	perm, _, _, err := pyio.FileModeFrom(modeStr)
	if err != nil {
		return nil, err
	}

	// Binary files reject the text-layer keyword arguments with CPython
	// 3.15's ValueError texts, including newline="" (measured).
	if perm&pyio.FileBinary != 0 {
		if encoding != pytypes.None {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "binary mode doesn't take an encoding argument")
		}
		if errors != pytypes.None {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "binary mode doesn't take an errors argument")
		}
		if newline != pytypes.None {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "binary mode doesn't take a newline argument")
		}
	}

	encodingStr := pycodec.DefaultTextEncoding()
	if encoding != pytypes.None {
		encodingStr = string(encoding.(pytypes.String))
	}
	errorsStr := "strict"
	if errors != pytypes.None {
		errorsStr = string(errors.(pytypes.String))
	}
	if newline != pytypes.None {
		nl := string(newline.(pytypes.String))
		switch nl {
		case "", "\n", "\r", "\r\n":
			// Valid values; translation is not implemented in phase 33.
		default:
			return nil, pytypes.ExceptionNewf(pytypes.ValueError, "illegal newline value: %s", nl)
		}
	}

	if opener != pytypes.None {
		return nil, pytypes.ExceptionNewf(pytypes.NotImplementedError, "opener not implemented yet")
	}

	return pyio.OpenTextFile(string(filename.(pytypes.String)),
		modeStr,
		int(buffering.(pytypes.Int)),
		encodingStr,
		errorsStr)
}
