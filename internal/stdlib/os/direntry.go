// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The posix.DirEntry type, stdos.scandir iterator and type registration.

package os

import (
	stdos "os"
	"strings"
	"syscall"

	"github.com/go-python/gpython/internal/pytypes"
)

// dirEntryType is posix.DirEntry.
var dirEntryType = pytypes.NewTypeInModule("DirEntry", "posix",
	"Returned by stdos.scandir().")

// dirEntry is one stdos.DirEntry value.
type dirEntry struct {
	name    string
	path    string
	isBytes bool
	dirPath string
}

// Type returns posix.DirEntry.
func (d *dirEntry) Type() *pytypes.Type { return dirEntryType }

// nameObj returns the entry name as str or bytes.
func (d *dirEntry) nameObj() pytypes.Object { return pathResult(d.name, d.isBytes) }

// pathObj returns the entry path as str or bytes.
func (d *dirEntry) pathObj() pytypes.Object { return pathResult(d.path, d.isBytes) }

// joinEntryPath joins a directory path and a name preserving bytes selectors.
func joinEntryPath(dir, name string) string {
	if dir == "" {
		return name
	}
	if strings.HasSuffix(dir, "/") {
		return dir + name
	}
	return dir + "/" + name
}

// dirEntryName implements DirEntry.name.
func dirEntryName(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "name() takes no arguments")
	}
	return self.(*dirEntry).nameObj(), nil
}

// dirEntryPath implements DirEntry.path.
func dirEntryPath(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "path() takes no arguments")
	}
	return self.(*dirEntry).pathObj(), nil
}

// dirEntryInode implements DirEntry.inode().
func dirEntryInode(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "inode() takes no arguments")
	}
	d := self.(*dirEntry)
	var st syscall.Stat_t
	if err := syscall.Lstat(d.path, &st); err != nil {
		return nil, osErr(err, d.pathObj())
	}
	return pytypes.Int(st.Ino), nil
}

// dirEntryIs implements is_dir/is_file/is_symlink/is_junction.
func dirEntryIs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict,
	kind string) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s() takes no positional arguments", kind)
	}
	if err := checkKeywords(kind, kwargs, "follow_symlinks"); err != nil {
		return nil, err
	}
	follow := true
	if v, ok := kwargs.Get("follow_symlinks"); ok {
		b, err := optionalBool(v, true)
		if err != nil {
			return nil, err
		}
		follow = b
	}
	d := self.(*dirEntry)
	var st syscall.Stat_t
	var err error
	if follow || kind == "is_dir" || kind == "is_file" || kind == "is_junction" {
		if kind == "is_symlink" {
			err = syscall.Lstat(d.path, &st)
		} else if follow {
			err = syscall.Stat(d.path, &st)
		} else {
			err = syscall.Lstat(d.path, &st)
		}
	} else {
		err = syscall.Lstat(d.path, &st)
	}
	if err != nil {
		if _, ok := errnoOf(err); ok {
			if kind == "is_symlink" {
				return pytypes.False, nil
			}
			return pytypes.False, nil
		}
		return nil, osErr(err, d.pathObj())
	}
	switch kind {
	case "is_dir":
		return pytypes.NewBool(st.Mode&0o170000 == 0o040000), nil
	case "is_file":
		return pytypes.NewBool(st.Mode&0o170000 == 0o100000), nil
	case "is_symlink":
		return pytypes.NewBool(st.Mode&0o170000 == 0o120000), nil
	case "is_junction":
		return pytypes.False, nil
	}
	return pytypes.False, nil
}

// dirEntryIsDir implements DirEntry.is_dir.
func dirEntryIsDir(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return dirEntryIs(self, args, kwargs, "is_dir")
}

// dirEntryIsFile implements DirEntry.is_file.
func dirEntryIsFile(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return dirEntryIs(self, args, kwargs, "is_file")
}

// dirEntryIsSymlink implements DirEntry.is_symlink.
func dirEntryIsSymlink(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return dirEntryIs(self, args, kwargs, "is_symlink")
}

// dirEntryIsJunction implements DirEntry.is_junction.
func dirEntryIsJunction(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return dirEntryIs(self, args, kwargs, "is_junction")
}

// dirEntryStat implements DirEntry.stat(*, follow_symlinks=True).
func dirEntryStat(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "stat() takes no positional arguments")
	}
	if err := checkKeywords("stat", kwargs, "follow_symlinks"); err != nil {
		return nil, err
	}
	follow := true
	if v, ok := kwargs.Get("follow_symlinks"); ok {
		b, err := optionalBool(v, true)
		if err != nil {
			return nil, err
		}
		follow = b
	}
	d := self.(*dirEntry)
	var st syscall.Stat_t
	var err error
	if follow {
		err = syscall.Stat(d.path, &st)
	} else {
		err = syscall.Lstat(d.path, &st)
	}
	if err != nil {
		return nil, osErr(err, d.pathObj())
	}
	return makeStatResult(&st), nil
}

// M__fspath__ makes a DirEntry a path-like object.
func (d *dirEntry) M__fspath__() (pytypes.Object, error) { return d.pathObj(), nil }

// M__repr__ renders <DirEntry 'name'>.
func (d *dirEntry) M__repr__() (pytypes.Object, error) {
	rep, err := pytypes.ReprAsString(d.nameObj())
	if err != nil {
		return nil, err
	}
	return pytypes.String("<DirEntry " + rep + ">"), nil
}

// scandirIteratorType is the internal PosixScandir iterator type.
var scandirIteratorType = pytypes.NewTypeInModule("ScandirIterator", "posix", "")

// scandirIterator is the stdos.scandir() iterator.
type scandirIterator struct {
	entries []pytypes.Object
	pos     int
	closed  bool
}

// Type returns the scandir iterator type.
func (it *scandirIterator) Type() *pytypes.Type { return scandirIteratorType }

// M__iter__ returns the iterator itself.
func (it *scandirIterator) M__iter__() (pytypes.Object, error) { return it, nil }

// M__next__ returns the next DirEntry or StopIteration.
func (it *scandirIterator) M__next__() (pytypes.Object, error) {
	if it.closed || it.pos >= len(it.entries) {
		return nil, pytypes.StopIteration
	}
	entry := it.entries[it.pos]
	it.pos++
	return entry, nil
}

// scandirClose implements close().
func scandirClose(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "close() takes no arguments")
	}
	self.(*scandirIterator).closed = true
	return pytypes.None, nil
}

// M__enter__ implements the context manager protocol.
func (it *scandirIterator) M__enter__() (pytypes.Object, error) { return it, nil }

// M__exit__ closes the iterator.
func (it *scandirIterator) M__exit__(excType, excVal, excTb pytypes.Object) (pytypes.Object, error) {
	it.closed = true
	return pytypes.False, nil
}

// buildDirEntries reads dirPath and wraps each entry in a DirEntry.
func buildDirEntries(dirPath string, isBytes bool) ([]pytypes.Object, error) {
	entries, err := stdos.ReadDir(dirPath)
	if err != nil {
		return nil, err
	}
	out := make([]pytypes.Object, len(entries))
	for i, e := range entries {
		name := e.Name()
		out[i] = &dirEntry{
			name:    name,
			path:    joinEntryPath(dirPath, name),
			isBytes: isBytes,
			dirPath: dirPath,
		}
	}
	return out, nil
}

// init registers the DirEntry and iterator type dictionaries.
func initPosixTypes() {
	dirEntryType.Dict.Set("name", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return self.(*dirEntry).nameObj(), nil
		},
	})
	dirEntryType.Dict.Set("path", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return self.(*dirEntry).pathObj(), nil
		},
	})
	for name, fn := range map[string]interface{}{
		"inode":       dirEntryInode,
		"is_dir":      dirEntryIsDir,
		"is_file":     dirEntryIsFile,
		"is_symlink":  dirEntryIsSymlink,
		"is_junction": dirEntryIsJunction,
		"stat":        dirEntryStat,
	} {
		dirEntryType.Dict.Set(name, pytypes.MustNewMethod(name, fn, 0, ""))
	}
	scandirIteratorType.Dict.Set("close", pytypes.MustNewMethod("close", scandirClose, 0, ""))
	for _, t := range []*pytypes.Type{statxResultType, dirEntryType, scandirIteratorType} {
		if err := t.Ready(); err != nil {
			panic(err)
		}
	}
}
