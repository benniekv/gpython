// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The posix structseq types and their value constructors.

package os

import (
	"strings"
	"syscall"

	"github.com/go-python/gpython/internal/pystructseq"
	"github.com/go-python/gpython/internal/pytypes"
)

// statResultType is os.stat_result.
var statResultType = pystructseq.NewType(pystructseq.Spec{
	Name:   "stat_result",
	Module: "os",
	Doc: "stat_result: Result from stat, fstat, or lstat.\n\n" +
		"This object may be accessed either as a tuple of\n" +
		"  (mode, ino, dev, nlink, uid, gid, size, atime, mtime, ctime)\n" +
		"or via the attributes st_mode, st_ino, st_dev, st_nlink, and so on.",
	Fields: []string{
		"st_mode", "st_ino", "st_dev", "st_nlink", "st_uid", "st_gid",
		"st_size", "st_atime", "st_mtime", "st_ctime", "st_atime_ns",
		"st_mtime_ns", "st_ctime_ns", "st_blksize", "st_blocks", "st_rdev",
	},
	SeqLen:   10,
	NFields:  19,
	NUnnamed: 3,
})

// statvfsResultType is os.statvfs_result.
var statvfsResultType = pystructseq.NewType(pystructseq.Spec{
	Name:   "statvfs_result",
	Module: "os",
	Doc:    "statvfs_result: Result from statvfs or fstatvfs.",
	Fields: []string{
		"f_bsize", "f_frsize", "f_blocks", "f_bfree", "f_bavail",
		"f_files", "f_ffree", "f_favail", "f_flag", "f_namemax", "f_fsid",
	},
	SeqLen: 10,
})

// unameResultType is posix.uname_result.
var unameResultType = pystructseq.NewType(pystructseq.Spec{
	Name:   "uname_result",
	Module: "posix",
	Doc:    "uname_result: Result from os.uname().",
	Fields: []string{"sysname", "nodename", "release", "version", "machine"},
	SeqLen: 5,
})

// timesResultType is posix.times_result.
var timesResultType = pystructseq.NewType(pystructseq.Spec{
	Name:   "times_result",
	Module: "posix",
	Doc:    "times_result: Result from os.times().",
	Fields: []string{"user", "system", "children_user", "children_system", "elapsed"},
	SeqLen: 5,
})

// waitidResultType is posix.waitid_result.
var waitidResultType = pystructseq.NewType(pystructseq.Spec{
	Name:   "waitid_result",
	Module: "posix",
	Doc:    "waitid_result: Result from os.waitid().",
	Fields: []string{"si_pid", "si_uid", "si_signo", "si_status", "si_code"},
	SeqLen: 5,
})

// terminalSizeType is os.terminal_size.
var terminalSizeType = pystructseq.NewType(pystructseq.Spec{
	Name:   "terminal_size",
	Module: "os",
	Doc:    "A tuple of (columns, lines) for holding terminal window size",
	Fields: []string{"columns", "lines"},
	SeqLen: 2,
})

// schedParamType is posix.sched_param.
var schedParamType = pystructseq.NewType(pystructseq.Spec{
	Name:   "sched_param",
	Module: "posix",
	Doc:    "Currently has only one field: sched_priority",
	Fields: []string{"sched_priority"},
	SeqLen: 1,
})

// statxResultType is os.statx_result, a plain attribute object.
var statxResultType = pytypes.NewTypeInModule("statx_result", "os",
	"statx_result: Result from os.statx().")

// statxResult holds the statx_result fields.
type statxResult struct {
	fields pytypes.StringDict
}

// Type returns os.statx_result.
func (s *statxResult) Type() *pytypes.Type { return statxResultType }

// M__getattr__ exposes the statx_result fields.
func (s *statxResult) M__getattr__(name string) (pytypes.Object, error) {
	if v, ok := s.fields.Get(name); ok {
		return v, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError,
		"'os.statx_result' object has no attribute '%s'", name)
}

// M__repr__ renders the statx_result repr.
func (s *statxResult) M__repr__() (pytypes.Object, error) {
	names := []string{
		"stx_mask", "stx_blksize", "stx_attributes", "stx_nlink",
		"stx_uid", "stx_gid", "stx_mode", "stx_ino", "stx_size",
		"stx_blocks", "stx_attributes_mask", "stx_atime", "stx_btime",
		"stx_ctime", "stx_mtime", "stx_rdev_major", "stx_rdev_minor",
		"stx_dev_major", "stx_dev_minor", "stx_mnt_id", "stx_dio_mem_align",
		"stx_dio_offset_align",
	}
	var b strings.Builder
	b.WriteString("os.statx_result(")
	for i, n := range names {
		if i > 0 {
			b.WriteString(", ")
		}
		v, _ := s.fields.Get(n)
		rep, err := pytypes.ReprAsString(v)
		if err != nil {
			return nil, err
		}
		b.WriteString(n)
		b.WriteByte('=')
		b.WriteString(rep)
	}
	b.WriteByte(')')
	return pytypes.String(b.String()), nil
}

// makeStatResult builds os.stat_result from a syscall.Stat_t.
func makeStatResult(st *syscall.Stat_t) pytypes.Object {
	timeSec := func(ts syscall.Timespec) pytypes.Object {
		return pytypes.Float(float64(ts.Sec) + float64(ts.Nsec)/1e9)
	}
	timeNs := func(ts syscall.Timespec) pytypes.Object {
		return pytypes.Int(ts.Sec*1_000_000_000 + ts.Nsec)
	}
	values := []pytypes.Object{
		pytypes.Int(st.Mode),
		pytypes.Int(st.Ino),
		pytypes.Int(st.Dev),
		pytypes.Int(st.Nlink),
		pytypes.Int(st.Uid),
		pytypes.Int(st.Gid),
		pytypes.Int(st.Size),
		timeSec(st.Atim),
		timeSec(st.Mtim),
		timeSec(st.Ctim),
		timeNs(st.Atim),
		timeNs(st.Mtim),
		timeNs(st.Ctim),
		pytypes.Int(st.Blksize),
		pytypes.Int(st.Blocks),
		pytypes.Int(st.Rdev),
	}
	return pystructseq.New(statResultType, values)
}

// makeStatvfsResult builds os.statvfs_result from a syscall.Statfs_t.
func makeStatvfsResult(st *syscall.Statfs_t) pytypes.Object {
	values := []pytypes.Object{
		pytypes.Int(st.Bsize),
		pytypes.Int(st.Frsize),
		pytypes.Int(st.Blocks),
		pytypes.Int(st.Bfree),
		pytypes.Int(st.Bavail),
		pytypes.Int(st.Files),
		pytypes.Int(st.Ffree),
		pytypes.Int(st.Ffree),
		pytypes.Int(st.Flags),
		pytypes.Int(st.Namelen),
		pytypes.Int(st.Fsid.X__val[0]),
	}
	return pystructseq.New(statvfsResultType, values)
}

// makeStatxResult builds os.statx_result from a syscall.Stat_t. The times are
// exact to the nanosecond; fields Linux statx has but stat does not carry
// (btime, mount id, DIO alignment) are zero, matching gpython's stat-only
// fallback. FIXME phase 63: raw statx(2) is not issued.
func makeStatxResult(st *syscall.Stat_t) pytypes.Object {
	timeObj := func(ts syscall.Timespec) (pytypes.Object, pytypes.Object) {
		sec := pytypes.Tuple{pytypes.Int(ts.Sec), pytypes.Int(ts.Nsec)}
		return sec, pytypes.Int(ts.Sec*1_000_000_000 + ts.Nsec)
	}
	atime, atimeNs := timeObj(st.Atim)
	ctime, ctimeNs := timeObj(st.Ctim)
	mtime, mtimeNs := timeObj(st.Mtim)
	zeroTime := pytypes.Tuple{pytypes.Int(0), pytypes.Int(0)}
	fields := pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "stx_mask", Value: pytypes.Int(2047)},
		pytypes.DictItem{Key: "stx_blksize", Value: pytypes.Int(st.Blksize)},
		pytypes.DictItem{Key: "stx_attributes", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "stx_nlink", Value: pytypes.Int(st.Nlink)},
		pytypes.DictItem{Key: "stx_uid", Value: pytypes.Int(st.Uid)},
		pytypes.DictItem{Key: "stx_gid", Value: pytypes.Int(st.Gid)},
		pytypes.DictItem{Key: "stx_mode", Value: pytypes.Int(st.Mode)},
		pytypes.DictItem{Key: "stx_ino", Value: pytypes.Int(st.Ino)},
		pytypes.DictItem{Key: "stx_size", Value: pytypes.Int(st.Size)},
		pytypes.DictItem{Key: "stx_blocks", Value: pytypes.Int(st.Blocks)},
		pytypes.DictItem{Key: "stx_attributes_mask", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "stx_atime", Value: atime},
		pytypes.DictItem{Key: "stx_atime_ns", Value: atimeNs},
		pytypes.DictItem{Key: "stx_btime", Value: zeroTime},
		pytypes.DictItem{Key: "stx_btime_ns", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "stx_ctime", Value: ctime},
		pytypes.DictItem{Key: "stx_ctime_ns", Value: ctimeNs},
		pytypes.DictItem{Key: "stx_mtime", Value: mtime},
		pytypes.DictItem{Key: "stx_mtime_ns", Value: mtimeNs},
		pytypes.DictItem{Key: "stx_rdev_major", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "stx_rdev_minor", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "stx_rdev", Value: pytypes.Int(st.Rdev)},
		pytypes.DictItem{Key: "stx_dev_major", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "stx_dev_minor", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "stx_dev", Value: pytypes.Int(st.Dev)},
		pytypes.DictItem{Key: "stx_mnt_id", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "stx_dio_mem_align", Value: pytypes.Int(0)},
		pytypes.DictItem{Key: "stx_dio_offset_align", Value: pytypes.Int(0)},
	)
	return &statxResult{fields: fields}
}
