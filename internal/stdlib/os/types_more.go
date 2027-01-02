// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Extra posix value constructors and rusage result type.

package os

import (
	"github.com/go-python/gpython/internal/pystructseq"
	"github.com/go-python/gpython/internal/pytypes"
)

// newTerminalSize builds an os.terminal_size value.
func newTerminalSize(cols, lines int) pytypes.Object {
	return pystructseq.New(terminalSizeType, []pytypes.Object{
		pytypes.Int(cols), pytypes.Int(lines),
	})
}

// rusageResultType mirrors resource.struct_rusage for os.wait3/wait4. It is a
// separate type object from resource.struct_rusage; FIXME phase 63: share the
// resource module type once resource exports its constructor.
var rusageResultType = pystructseq.NewType(pystructseq.Spec{
	Name:   "struct_rusage",
	Module: "resource",
	Doc:    "struct_rusage: Result from wait4.",
	Fields: []string{
		"ru_utime", "ru_stime", "ru_maxrss", "ru_ixrss", "ru_idrss",
		"ru_isrss", "ru_minflt", "ru_majflt", "ru_nswap", "ru_inblock",
		"ru_oublock", "ru_msgsnd", "ru_msgrcv", "ru_nsignals",
		"ru_nvcsw", "ru_nivcsw",
	},
	SeqLen: 16,
})

// pystructseqNewUname builds posix.uname_result.
func pystructseqNewUname(sysname, nodename, release, version, machine pytypes.Object) pytypes.Object {
	return pystructseq.New(unameResultType, []pytypes.Object{sysname, nodename, release, version, machine})
}

// pystructseqNewTimes builds posix.times_result.
func pystructseqNewTimes(user, system, childUser, childSystem, elapsed pytypes.Object) pytypes.Object {
	return pystructseq.New(timesResultType, []pytypes.Object{user, system, childUser, childSystem, elapsed})
}

// pystructseqNewWaitid builds posix.waitid_result.
func pystructseqNewWaitid(pid, uid, signo, status, code pytypes.Object) pytypes.Object {
	return pystructseq.New(waitidResultType, []pytypes.Object{pid, uid, signo, status, code})
}

// pystructseqNewSchedParam builds posix.sched_param.
func pystructseqNewSchedParam(prio int) pytypes.Object {
	return pystructseq.New(schedParamType, []pytypes.Object{pytypes.Int(prio)})
}

// pystructseqNewRusage builds a resource.struct_rusage value.
func pystructseqNewRusage(vals ...pytypes.Object) pytypes.Object {
	return pystructseq.New(rusageResultType, vals)
}
