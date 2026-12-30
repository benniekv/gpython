// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The open() builtin for Python 3.15 (PEP 686): text encoding, errors and
// newline argument handling.

package builtin

import (
	"github.com/go-python/gpython/internal/py"
	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/pyio"
)

const open_doc = `open(file, mode='r', buffering=-1, encoding=None, errors=None, newline=None, closefd=True, opener=None) -> file object

Open a file using the file() type, returns a file object.  This is the
preferred way to open a file.  See file.__doc__ for further information.`

// builtin_open implements open(). The default text encoding comes from
// pycodec.DefaultTextEncoding() (UTF-8 in PEP 686 UTF-8 mode); explicit encodings
// are validated by pyio.OpenTextFile and the error handler is resolved lazily
// on the first transcoding error, matching CPython 3.15. Newline values are
// validated but no newline translation is performed yet.
func builtin_open(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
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
		filename  py.Object
		mode      py.Object = py.String("r")
		buffering py.Object = py.Int(-1)
		encoding  py.Object = py.None
		errors    py.Object = py.None
		newline   py.Object = py.None
		closefd   py.Object = py.Bool(true)
		opener    py.Object = py.None
	)

	err := py.ParseTupleAndKeywords(args, kwargs, "s|sizzzpO:open", kwlist,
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

	modeStr := string(mode.(py.String))
	perm, _, _, err := pyio.FileModeFrom(modeStr)
	if err != nil {
		return nil, err
	}

	// Binary files reject the text-layer keyword arguments with CPython
	// 3.15's ValueError texts, including newline="" (measured).
	if perm&pyio.FileBinary != 0 {
		if encoding != py.None {
			return nil, py.ExceptionNewf(py.ValueError, "binary mode doesn't take an encoding argument")
		}
		if errors != py.None {
			return nil, py.ExceptionNewf(py.ValueError, "binary mode doesn't take an errors argument")
		}
		if newline != py.None {
			return nil, py.ExceptionNewf(py.ValueError, "binary mode doesn't take a newline argument")
		}
	}

	encodingStr := pycodec.DefaultTextEncoding()
	if encoding != py.None {
		encodingStr = string(encoding.(py.String))
	}
	errorsStr := "strict"
	if errors != py.None {
		errorsStr = string(errors.(py.String))
	}
	if newline != py.None {
		nl := string(newline.(py.String))
		switch nl {
		case "", "\n", "\r", "\r\n":
			// Valid values; translation is not implemented in phase 33.
		default:
			return nil, py.ExceptionNewf(py.ValueError, "illegal newline value: %s", nl)
		}
	}

	if opener != py.None {
		return nil, py.ExceptionNewf(py.NotImplementedError, "opener not implemented yet")
	}

	return pyio.OpenTextFile(string(filename.(py.String)),
		modeStr,
		int(buffering.(py.Int)),
		encodingStr,
		errorsStr)
}
