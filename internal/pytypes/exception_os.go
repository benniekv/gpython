// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// OSError errno attributes, subclass mapping and formatting for the os
// accelerator (phase 63).

package pytypes

// prepareOSErrorForNew is installed from init so ExceptionNew avoids an
// initialization cycle through BigInt.GoInt and OverflowError.
var prepareOSErrorForNew func(*Type, Tuple) (*Exception, bool)

// init installs the OSError constructor hook and errno subclass map.
func init() {
	prepareOSErrorForNew = prepareOSErrorNew
	initOSErrorSubclasses()
}

// osErrorSubclassByErrno maps Linux errno values to the OSError subclass
// CPython 3.15 constructs when OSError(errno, strerror) is called, measured
// on CPython 3.15.3. Values outside the map construct a plain OSError.
var osErrorSubclassByErrno = map[int]*Type{}

// initOSErrorSubclasses fills the errno-to-subclass table after the exception
// type variables exist. It runs from init in exception.go's package order.
func initOSErrorSubclasses() {
	for _, pair := range []struct {
		errno int
		typ   *Type
	}{
		{11, BlockingIOError},
		{114, BlockingIOError},
		{115, BlockingIOError},
		{32, BrokenPipeError},
		{108, BrokenPipeError},
		{10, ChildProcessError},
		{103, ConnectionAbortedError},
		{111, ConnectionRefusedError},
		{104, ConnectionResetError},
		{17, FileExistsError},
		{2, FileNotFoundError},
		{4, InterruptedError},
		{21, IsADirectoryError},
		{20, NotADirectoryError},
		{13, PermissionError},
		{1, PermissionError},
		{3, ProcessLookupError},
		{110, TimeoutError},
	} {
		osErrorSubclassByErrno[pair.errno] = pair.typ
	}
}

// osErrorText renders str(e) for OSError and its subclasses using CPython's
// measured "[Errno N] message: 'filename' -> 'filename2'" layout.
func osErrorText(e *Exception) (string, bool) {
	if e == nil || e.Base == nil || !e.Base.IsSubtype(OSError) {
		return "", false
	}
	args, ok := e.Args.(Tuple)
	if !ok || len(args) < 2 {
		return "", false
	}
	errnoText, err := StrAsString(args[0])
	if err != nil {
		return "", false
	}
	msgText, err := StrAsString(args[1])
	if err != nil {
		return "", false
	}
	text := "[Errno " + errnoText + "] " + msgText
	if filename, ok := e.Dict.Get("filename"); ok && filename != nil && filename != Object(None) {
		rep, err := ReprAsString(filename)
		if err != nil {
			return "", false
		}
		text += ": " + rep
		if filename2, ok := e.Dict.Get("filename2"); ok && filename2 != nil && filename2 != Object(None) {
			rep2, err := ReprAsString(filename2)
			if err != nil {
				return "", false
			}
			text += " -> " + rep2
		}
	}
	return text, true
}

// prepareOSErrorNew implements the OSError constructor contract: two to five
// arguments select the errno subclass and populate errno, strerror, filename
// and filename2, while the stored .args keeps the two leading arguments.
func prepareOSErrorNew(metatype *Type, args Tuple) (*Exception, bool) {
	if metatype == nil || !metatype.IsSubtype(OSError) {
		return nil, false
	}
	if len(args) < 2 {
		return nil, false
	}
	base := metatype
	if metatype == OSError {
		if errnoValue, ok := args[0].(Int); ok {
			if mapped := osErrorSubclassByErrno[int(errnoValue)]; mapped != nil {
				base = mapped
			}
		} else if big, ok := args[0].(*BigInt); ok {
			if n, err := big.GoInt(); err == nil {
				if mapped := osErrorSubclassByErrno[n]; mapped != nil {
					base = mapped
				}
			}
		}
	}
	e := &Exception{
		Base: base,
		Args: Tuple{args[0], args[1]},
		Dict: NewStringDict(),
	}
	e.Dict.Set("errno", args[0])
	e.Dict.Set("strerror", args[1])
	if len(args) >= 3 {
		e.Dict.Set("filename", args[2])
	}
	if len(args) >= 4 {
		e.Dict.Set("winerror", args[3])
	}
	if len(args) >= 5 {
		e.Dict.Set("filename2", args[4])
	}
	return e, true
}

// NewOSError builds an OSError from a numeric errno, its message and up to two
// filename attributes, choosing the CPython errno subclass. filename may be
// nil when the operation has no path (for example dup2). It is the shared
// constructor the os and other accelerators use.
func NewOSError(errno int, strerror string, filename Object) *Exception {
	args := Tuple{Int(errno), String(strerror)}
	if filename != nil && filename != Object(None) {
		args = append(args, filename)
	}
	e, _ := prepareOSErrorNew(OSError, args)
	if e == nil {
		e = ExceptionNewf(OSError, "%s", strerror)
	}
	return e
}

// OSErrorStrerror returns the Python-visible strerror text for errno using the
// process message table; it is provided for accelerators and tests.
func OSErrorStrerror(errno int) string {
	return strerrorText(errno)
}
