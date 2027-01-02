// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package stat implements CPython 3.15's _stat accelerator module.
//
// The module exposes the measured 57 Linux constants, the S_IMODE, S_IFMT and
// S_IS* mode predicates and filemode, matching Modules/_stat.c and the
// CPython 3.15.3 oracle surface.
package stat

import "github.com/go-python/gpython/internal/pytypes"

// statModule is the _stat module implementation.
var statModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_stat",
		Doc:  "_stat accelerator module for stat.",
	},
	CodeSrc: "del __builtins__\n",
}

// init builds the module globals and methods and registers _stat.
func init() {
	items := make([]pytypes.DictItem, 0, len(statConstants))
	for name, value := range statConstants {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(value)})
	}
	statModule.Globals = pytypes.NewStringDictFromItems(items...)
	statModule.Methods = []*pytypes.Method{
		pytypes.MustNewMethod("S_IMODE", statSImode, 0, "Return the portion of the file's mode that can be set by chmod()."),
		pytypes.MustNewMethod("S_IFMT", statSIfmt, 0, "Return the portion of the file's mode that describes the file type."),
		pytypes.MustNewMethod("S_ISDIR", statSIsdir, 0, "Return True if mode is from a directory."),
		pytypes.MustNewMethod("S_ISCHR", statSIschr, 0, "Return True if mode is from a character special device file."),
		pytypes.MustNewMethod("S_ISBLK", statSIsblk, 0, "Return True if mode is from a block special device file."),
		pytypes.MustNewMethod("S_ISREG", statSIsreg, 0, "Return True if mode is from a regular file."),
		pytypes.MustNewMethod("S_ISFIFO", statSIsfifo, 0, "Return True if mode is from a FIFO (named pipe)."),
		pytypes.MustNewMethod("S_ISLNK", statSIslnk, 0, "Return True if mode is from a symbolic link."),
		pytypes.MustNewMethod("S_ISSOCK", statSIssock, 0, "Return True if mode is from a socket."),
		pytypes.MustNewMethod("S_ISDOOR", statSIsalwaysfalse, 0, "Return True if mode is from a door."),
		pytypes.MustNewMethod("S_ISPORT", statSIsalwaysfalse, 0, "Return True if mode is from an event port."),
		pytypes.MustNewMethod("S_ISWHT", statSIsalwaysfalse, 0, "Return True if mode is from a whiteout."),
		pytypes.MustNewMethod("filemode", statFilemode, 0,
			"Convert a file mode to a string of the form '-rwxrwxrwx'."),
	}
	pytypes.RegisterModule(statModule)
}

// modeArg extracts the single integer mode argument.
func modeArg(name string, args pytypes.Tuple) (int, error) {
	if len(args) != 1 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes exactly one argument (%d given)", name, len(args))
	}
	n, err := pytypes.MakeGoInt(args[0])
	if err != nil {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", args[0].Type().Name)
	}
	return n, nil
}

// statSImode implements S_IMODE(mode).
func statSImode(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	mode, err := modeArg("S_IMODE", args)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(mode & 0o7777), nil
}

// statSIfmt implements S_IFMT(mode).
func statSIfmt(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	mode, err := modeArg("S_IFMT", args)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(mode & 0o170000), nil
}

// modeIs implements the S_IS* predicates.
func modeIs(name string, want int, args pytypes.Tuple) (pytypes.Object, error) {
	mode, err := modeArg(name, args)
	if err != nil {
		return nil, err
	}
	return pytypes.NewBool(mode&0o170000 == want), nil
}

// statSIsdir implements S_ISDIR(mode).
func statSIsdir(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return modeIs("S_ISDIR", 0o040000, args)
}

// statSIschr implements S_ISCHR(mode).
func statSIschr(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return modeIs("S_ISCHR", 0o020000, args)
}

// statSIsblk implements S_ISBLK(mode).
func statSIsblk(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return modeIs("S_ISBLK", 0o060000, args)
}

// statSIsreg implements S_ISREG(mode).
func statSIsreg(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return modeIs("S_ISREG", 0o100000, args)
}

// statSIsfifo implements S_ISFIFO(mode).
func statSIsfifo(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return modeIs("S_ISFIFO", 0o010000, args)
}

// statSIslnk implements S_ISLNK(mode).
func statSIslnk(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return modeIs("S_ISLNK", 0o120000, args)
}

// statSIssock implements S_ISSOCK(mode).
func statSIssock(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return modeIs("S_ISSOCK", 0o140000, args)
}

// statSIsalwaysfalse implements S_ISDOOR, S_ISPORT and S_ISWHT, which are
// always false on Linux.
func statSIsalwaysfalse(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if _, err := modeArg("S_ISDOOR", args); err != nil {
		return nil, err
	}
	return pytypes.False, nil
}

// statFilemode implements filemode(mode), CPython's stat.filemode.
func statFilemode(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	mode, err := modeArg("filemode", args)
	if err != nil {
		return nil, err
	}
	var first byte
	switch mode & 0o170000 {
	case 0o100000:
		first = '-'
	case 0o040000:
		first = 'd'
	case 0o120000:
		first = 'l'
	case 0o020000:
		first = 'c'
	case 0o060000:
		first = 'b'
	case 0o010000:
		first = 'p'
	case 0o140000:
		first = 's'
	default:
		first = '?'
	}
	perm := []byte("rwxrwxrwx")
	if mode&0o0400 == 0 {
		perm[0] = '-'
	}
	if mode&0o0200 == 0 {
		perm[1] = '-'
	}
	if mode&0o0100 == 0 {
		perm[2] = '-'
	}
	if mode&0o0040 == 0 {
		perm[3] = '-'
	}
	if mode&0o0020 == 0 {
		perm[4] = '-'
	}
	if mode&0o0010 == 0 {
		perm[5] = '-'
	}
	if mode&0o0004 == 0 {
		perm[6] = '-'
	}
	if mode&0o0002 == 0 {
		perm[7] = '-'
	}
	if mode&0o0001 == 0 {
		perm[8] = '-'
	}
	if mode&0o4000 != 0 {
		if mode&0o0100 != 0 {
			perm[2] = 's'
		} else {
			perm[2] = 'S'
		}
	}
	if mode&0o2000 != 0 {
		if mode&0o0010 != 0 {
			perm[5] = 's'
		} else {
			perm[5] = 'S'
		}
	}
	if mode&0o1000 != 0 {
		if mode&0o0001 != 0 {
			perm[8] = 't'
		} else {
			perm[8] = 'T'
		}
	}
	return pytypes.String(string(append([]byte{first}, perm...))), nil
}
