// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package mmap implements CPython 3.15's mmap accelerator module.
//
// The module exposes the measured 38 Linux constants and the mmap class,
// matching Modules/mmapmodule.c. Mappings use syscall.Mmap/Munmap; flush and
// resize (mremap) use the Linux msync and mremap syscalls.
package mmap

import (
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// mmapType is mmap.mmap.
var mmapType = pytypes.NewTypeInModule("mmap", "mmap", "Windows: mmap(fileno, length[, tagname[, access[, offset]]])")

// mmapModule is the mmap module implementation.
var mmapModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "mmap",
		Doc:  "This module provides a class mmap, which provides an interface to memory mapped files.",
		// CPython loads mmap from lib-dynload, so dir(mmap) has __file__.
		FileDesc: "<builtin mmap>",
	},
	CodeSrc: "del __builtins__\n",
}

// init registers the module globals and the mmap type.
func init() {
	items := make([]pytypes.DictItem, 0, len(mmapConstants)+3)
	for name, value := range mmapConstants {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(value)})
	}
	items = append(items,
		pytypes.DictItem{Key: "error", Value: pytypes.OSError},
		pytypes.DictItem{Key: "mmap", Value: mmapType},
		pytypes.DictItem{Key: "__file__", Value: pytypes.String("<builtin mmap>")},
	)
	mmapModule.Globals = pytypes.NewStringDictFromItems(items...)
	mmapType.New = mmapNew
	for name, fn := range map[string]interface{}{
		"close":      mmapClose,
		"find":       mmapFind,
		"flush":      mmapFlush,
		"madvise":    mmapMadvise,
		"move":       mmapMove,
		"read":       mmapRead,
		"read_byte":  mmapReadByte,
		"readline":   mmapReadline,
		"resize":     mmapResize,
		"rfind":      mmapRfind,
		"seek":       mmapSeek,
		"seekable":   mmapSeekable,
		"set_name":   mmapSetName,
		"size":       mmapSize,
		"tell":       mmapTell,
		"write":      mmapWrite,
		"write_byte": mmapWriteByte,
	} {
		mmapType.Dict.Set(name, pytypes.MustNewMethod(name, fn, 0, ""))
	}
	if err := mmapType.Ready(); err != nil {
		panic(err)
	}
	pytypes.RegisterModule(mmapModule)
}

// mmapObject is a Python mmap.mmap instance.
type mmapObject struct {
	data   []byte
	pos    int
	access int
	anon   bool
	closed bool
	name   string
	fd     int
	offset int64
	prot   int
	flags  int
}

// Type returns mmap.mmap.
func (m *mmapObject) Type() *pytypes.Type { return mmapType }

// M__getattr__ exposes the read-only closed property.
func (m *mmapObject) M__getattr__(name string) (pytypes.Object, error) {
	if name == "closed" {
		return pytypes.NewBool(m.closed), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError,
		"'mmap.mmap' object has no attribute '%s'", name)
}

// errClosed returns CPython's closed-mapping error.
func errClosed() error {
	return pytypes.ExceptionNewf(pytypes.ValueError, "mmap closed or invalid")
}

// argInt converts one integer argument.
func argInt(name string, obj pytypes.Object) (int, error) {
	n, err := pytypes.MakeGoInt(obj)
	if err != nil {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", obj.Type().Name)
	}
	return n, nil
}

// mmapNew implements the mmap.mmap constructor.
func mmapNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		filenoObj = pytypes.Object(pytypes.Int(-1))
		lengthObj = pytypes.Object(pytypes.Int(0))
		flagsObj  = pytypes.Object(pytypes.Int(mmapConstants["MAP_SHARED"]))
		protObj   = pytypes.Object(pytypes.Int(mmapConstants["PROT_READ"] | mmapConstants["PROT_WRITE"]))
		accessObj = pytypes.Object(pytypes.Int(mmapConstants["ACCESS_DEFAULT"]))
		offsetObj = pytypes.Object(pytypes.Int(0))
	)
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "ii|iiii:mmap",
		[]string{"fileno", "length", "flags", "prot", "access", "offset"},
		&filenoObj, &lengthObj, &flagsObj, &protObj, &accessObj, &offsetObj)
	if err != nil {
		return nil, err
	}
	fileno, err := argInt("mmap", filenoObj)
	if err != nil {
		return nil, err
	}
	length, err := argInt("mmap", lengthObj)
	if err != nil {
		return nil, err
	}
	flags, err := argInt("mmap", flagsObj)
	if err != nil {
		return nil, err
	}
	prot, err := argInt("mmap", protObj)
	if err != nil {
		return nil, err
	}
	access, err := argInt("mmap", accessObj)
	if err != nil {
		return nil, err
	}
	offset, err := argInt("mmap", offsetObj)
	if err != nil {
		return nil, err
	}
	if access != mmapConstants["ACCESS_DEFAULT"] {
		switch access {
		case mmapConstants["ACCESS_READ"]:
			prot = mmapConstants["PROT_READ"]
			flags = mmapConstants["MAP_SHARED"]
		case mmapConstants["ACCESS_WRITE"]:
			prot = mmapConstants["PROT_READ"] | mmapConstants["PROT_WRITE"]
			flags = mmapConstants["MAP_SHARED"]
		case mmapConstants["ACCESS_COPY"]:
			prot = mmapConstants["PROT_READ"] | mmapConstants["PROT_WRITE"]
			flags = mmapConstants["MAP_PRIVATE"]
		default:
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"mmap invalid access parameter.")
		}
	}
	if fileno < 0 {
		flags |= mmapConstants["MAP_ANONYMOUS"]
	}
	if length < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.OverflowError,
			"memory mapped length must be positive")
	}
	if length == 0 {
		if fileno < 0 {
			return nil, pytypes.NewOSError(int(syscall.EINVAL),
				pytypes.OSErrorStrerror(int(syscall.EINVAL)), nil)
		}
		var st syscall.Stat_t
		if err := syscall.Fstat(fileno, &st); err != nil {
			return nil, mmapError(err)
		}
		length = int(st.Size)
		if length == 0 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"cannot mmap an empty file")
		}
	}
	if offset%mmapConstants["ALLOCATIONGRANULARITY"] != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"offset must be a multiple of the allocation granularity")
	}
	data, err := syscall.Mmap(fileno, int64(offset), length, prot, flags)
	if err != nil {
		return nil, mmapError(err)
	}
	return &mmapObject{data: data, access: access, anon: fileno < 0,
		fd: fileno, offset: int64(offset), prot: prot, flags: flags}, nil
}

// mmapError converts a syscall error to OSError.
func mmapError(err error) error {
	if errno, ok := err.(syscall.Errno); ok {
		return pytypes.NewOSError(int(errno), pytypes.OSErrorStrerror(int(errno)), nil)
	}
	return pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
}

// M__len__ implements len(mapping).
func (m *mmapObject) M__len__() (pytypes.Object, error) {
	if m.closed {
		return nil, errClosed()
	}
	return pytypes.Int(len(m.data)), nil
}

// M__getitem__ implements mapping indexing and slicing.
func (m *mmapObject) M__getitem__(key pytypes.Object) (pytypes.Object, error) {
	if m.closed {
		return nil, errClosed()
	}
	return pytypes.GetItem(pytypes.Bytes(m.data), key)
}

// M__setitem__ implements slice assignment into the mapping. It matches the
// I__setitem__ interface (Object, error) so the VM routes a[k] = v to it.
func (m *mmapObject) M__setitem__(key, value pytypes.Object) (pytypes.Object, error) {
	if m.closed {
		return nil, errClosed()
	}
	if m.access == mmapConstants["ACCESS_READ"] {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"mmap can't modify a readonly memory map.")
	}
	idx, ok := key.(pytypes.Int)
	if ok {
		var val byte
		switch v := value.(type) {
		case pytypes.Int:
			if v < 0 || v > 255 {
				return nil, pytypes.ExceptionNewf(pytypes.ValueError,
					"mmap slice assignment is wrong size")
			}
			val = byte(v)
		default:
			b, err := bytesValue(value)
			if err != nil {
				return nil, err
			}
			if len(b) != 1 {
				return nil, pytypes.ExceptionNewf(pytypes.ValueError,
					"mmap slice assignment is wrong size")
			}
			val = b[0]
		}
		i := int(idx)
		if i < 0 {
			i += len(m.data)
		}
		if i < 0 || i >= len(m.data) {
			return nil, pytypes.ExceptionNewf(pytypes.IndexError, "mmap index out of range")
		}
		m.data[i] = val
		return pytypes.None, nil
	}
	sl, ok := key.(*pytypes.Slice)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "mmap indices must be integers")
	}
	b, err := bytesValue(value)
	if err != nil {
		return nil, err
	}
	start, stop, step, err := sliceBounds(sl, len(m.data))
	if err != nil {
		return nil, err
	}
	if step != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"mmap slice assignment is wrong size")
	}
	if stop-start != len(b) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"mmap slice assignment is wrong size")
	}
	copy(m.data[start:stop], b)
	return pytypes.None, nil
}

// bytesValue converts a bytes-like value to a byte slice.
func bytesValue(obj pytypes.Object) ([]byte, error) {
	switch v := obj.(type) {
	case pytypes.Bytes:
		return []byte(v), nil
	case pytypes.String:
		return []byte(v), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.TypeError,
		"a bytes-like object is required, not '%s'", obj.Type().Name)
}

// sliceBounds resolves a Python slice over n bytes.
func sliceBounds(sl *pytypes.Slice, n int) (start, stop, step int, err error) {
	step = 1
	if sl.Step != nil && sl.Step != pytypes.Object(pytypes.None) {
		step, err = pytypes.MakeGoInt(sl.Step)
		if err != nil {
			return 0, 0, 0, err
		}
		if step == 0 {
			return 0, 0, 0, pytypes.ExceptionNewf(pytypes.ValueError, "slice step cannot be zero")
		}
	}
	start, stop = 0, n
	if step < 0 {
		start, stop = n-1, -1
	}
	if sl.Start != nil && sl.Start != pytypes.Object(pytypes.None) {
		start, err = pytypes.MakeGoInt(sl.Start)
		if err != nil {
			return 0, 0, 0, err
		}
		if start < 0 {
			start += n
		}
		if start < 0 {
			start = 0
		}
	}
	if sl.Stop != nil && sl.Stop != pytypes.Object(pytypes.None) {
		stop, err = pytypes.MakeGoInt(sl.Stop)
		if err != nil {
			return 0, 0, 0, err
		}
		if stop < 0 {
			stop += n
		}
	}
	if stop > n {
		stop = n
	}
	if start > n {
		start = n
	}
	return start, stop, step, nil
}

// checkOpen verifies the mapping is open.
func (m *mmapObject) checkOpen() error {
	if m.closed {
		return errClosed()
	}
	return nil
}

// _ keeps unsafe referenced for the raw syscall helpers in mmap_xfer.go.
var _ = unsafe.Pointer(nil)
