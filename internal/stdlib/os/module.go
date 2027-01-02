// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package os implements CPython 3.15's posix accelerator module.
//
// CPython's os.py is pure Python over the posix extension module (Modules/
// posixmodule.c); gpython carries Lib/os.py unchanged and registers posix
// here, on Linux x86_64. The package also keeps the Go-side os.urandom
// helper pulled forward for earlier phases.
//
// Recorded deviations from CPython 3.15:
//   - fork and forkpty report OSError(ENOSYS) because Go's runtime cannot
//     safely return twice from fork; phase 64 owns the subprocess/fork
//     contract. FIXME phase 64.
//   - posix_spawn/posix_spawnp implement only path, argv and env; file_actions,
//     scheduler and signal attributes are deferred. FIXME phase 64.
//   - posix constants and the _stat/_errno tables are Linux x86_64 numbers
//     measured from CPython 3.15.3.
//   - statx is built from stat(2) rather than raw statx(2), so btime, mount
//     id and DIO alignment are zero. FIXME phase 63.
//   - The posix structseq and DirEntry types are Go types rather than C
//     PyStructSequence objects; their fields and reprs match.
package os

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// posixModule is the posix module implementation.
var posixModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "posix",
		Doc: "This module provides access to operating system functionality that is\n" +
			"standardized by the C Standard and the POSIX standard (a thinly\n" +
			"disguised Unix interface).  Refer to the library manual and\n" +
			"corresponding Unix manual entries for more information on calls.",
	},
	CodeSrc: "del __builtins__\n",
}

// posixMethod pairs a Python name with its Go implementation.
type posixMethod struct {
	name string
	fn   interface{}
	doc  string
}

// init builds the posix module globals and methods and registers it.
func init() {
	initPosixTypes()
	items := make([]pytypes.DictItem, 0, len(posixConstants)+18)
	for name, value := range posixConstants {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(value)})
	}
	have := pytypes.NewListSized(len(haveFunctions))
	for i, name := range haveFunctions {
		have.Items[i] = pytypes.String(name)
	}
	items = append(items,
		pytypes.DictItem{Key: "error", Value: pytypes.OSError},
		pytypes.DictItem{Key: "environ", Value: environDict()},
		pytypes.DictItem{Key: "confstr_names", Value: confstrNamesObj()},
		pytypes.DictItem{Key: "pathconf_names", Value: pathconfNamesObj()},
		pytypes.DictItem{Key: "sysconf_names", Value: sysconfNamesObj()},
		pytypes.DictItem{Key: "_have_functions", Value: have},
		pytypes.DictItem{Key: "DirEntry", Value: dirEntryType},
		pytypes.DictItem{Key: "stat_result", Value: statResultType},
		pytypes.DictItem{Key: "statvfs_result", Value: statvfsResultType},
		pytypes.DictItem{Key: "statx_result", Value: statxResultType},
		pytypes.DictItem{Key: "uname_result", Value: unameResultType},
		pytypes.DictItem{Key: "times_result", Value: timesResultType},
		pytypes.DictItem{Key: "waitid_result", Value: waitidResultType},
		pytypes.DictItem{Key: "terminal_size", Value: terminalSizeType},
		pytypes.DictItem{Key: "sched_param", Value: schedParamType},
	)
	posixModule.Globals = pytypes.NewStringDictFromItems(items...)
	for _, m := range posixMethods() {
		posixModule.Methods = append(posixModule.Methods,
			pytypes.MustNewMethod(m.name, m.fn, 0, m.doc))
	}
	pytypes.RegisterModule(posixModule)
}

// posixMethods lists every posix function and wait-status macro with the
// implementation registered for it.
func posixMethods() []posixMethod {
	return []posixMethod{
		{"WCOREDUMP", wcoredump, ""},
		{"WEXITSTATUS", wexitstatus, ""},
		{"WIFCONTINUED", wifcontinued, ""},
		{"WIFEXITED", wifexited, ""},
		{"WIFSIGNALED", wifsignaled, ""},
		{"WIFSTOPPED", wifstopped, ""},
		{"WSTOPSIG", wstopsig, ""},
		{"WTERMSIG", wtermsig, ""},
		{"_clearenv", posixClearenv, ""},
		{"_create_environ", posixCreateEnviron, ""},
		{"_exit", posixExit, ""},
		{"_inputhook", posixInputhook, ""},
		{"_is_inputhook_installed", posixIsInputhookInstalled, ""},
		{"_path_normpath", posixPathNormpath, ""},
		{"_path_splitroot_ex", posixPathSplitrootEx, ""},
		{"abort", posixAbort, ""},
		{"access", posixAccess, ""},
		{"chdir", posixChdir, ""},
		{"chmod", posixChmod, ""},
		{"chown", posixChown, ""},
		{"chroot", posixChroot, ""},
		{"close", posixClose, ""},
		{"closerange", posixCloserange, ""},
		{"confstr", posixConfstr, ""},
		{"copy_file_range", posixCopyFileRange, ""},
		{"cpu_count", posixCPUCount, ""},
		{"ctermid", posixCtermid, ""},
		{"device_encoding", posixDeviceEncoding, ""},
		{"dup", posixDup, ""},
		{"dup2", posixDup2, ""},
		{"eventfd", posixEventfd, ""},
		{"eventfd_read", posixEventfdRead, ""},
		{"eventfd_write", posixEventfdWrite, ""},
		{"execv", posixExecv, ""},
		{"execve", posixExecve, ""},
		{"fchdir", posixFchdir, ""},
		{"fchmod", posixFchmod, ""},
		{"fchown", posixFchown, ""},
		{"fdatasync", posixFdatasync, ""},
		{"fork", posixFork, ""},
		{"forkpty", posixForkpty, ""},
		{"fpathconf", posixFpathconf, ""},
		{"fspath", posixFspath, ""},
		{"fstat", posixFstat, ""},
		{"fstatvfs", posixFstatvfs, ""},
		{"fsync", posixFsync, ""},
		{"ftruncate", posixFtruncate, ""},
		{"get_blocking", posixGetBlocking, ""},
		{"get_inheritable", posixGetInheritable, ""},
		{"get_terminal_size", posixGetTerminalSize, ""},
		{"getcwd", posixGetcwd, ""},
		{"getcwdb", posixGetcwdb, ""},
		{"getegid", posixGetegid, ""},
		{"geteuid", posixGeteuid, ""},
		{"getgid", posixGetgid, ""},
		{"getgrouplist", posixGetgrouplist, ""},
		{"getgroups", posixGetgroups, ""},
		{"getloadavg", posixGetloadavg, ""},
		{"getlogin", posixGetlogin, ""},
		{"getpgid", posixGetpgid, ""},
		{"getpgrp", posixGetpgrp, ""},
		{"getpid", posixGetpid, ""},
		{"getppid", posixGetppid, ""},
		{"getpriority", posixGetpriority, ""},
		{"getrandom", posixGetrandom, ""},
		{"getresgid", posixGetresgid, ""},
		{"getresuid", posixGetresuid, ""},
		{"getsid", posixGetsid, ""},
		{"getuid", posixGetuid, ""},
		{"getxattr", posixGetxattr, ""},
		{"grantpt", posixGrantpt, ""},
		{"initgroups", posixInitgroups, ""},
		{"isatty", posixIsatty, ""},
		{"kill", posixKill, ""},
		{"killpg", posixKillpg, ""},
		{"lchown", posixLchown, ""},
		{"link", posixLink, ""},
		{"listdir", posixListdir, ""},
		{"listxattr", posixListxattr, ""},
		{"lockf", posixLockf, ""},
		{"login_tty", posixLoginTty, ""},
		{"lseek", posixLseek, ""},
		{"lstat", posixLstat, ""},
		{"major", posixMajor, ""},
		{"makedev", posixMakedev, ""},
		{"memfd_create", posixMemfdCreate, ""},
		{"minor", posixMinor, ""},
		{"mkdir", posixMkdir, ""},
		{"mkfifo", posixMkfifo, ""},
		{"mknod", posixMknod, ""},
		{"nice", posixNice, ""},
		{"open", posixOpen, ""},
		{"openpty", posixOpenpty, ""},
		{"pathconf", posixPathconf, ""},
		{"pidfd_open", posixPidfdOpen, ""},
		{"pipe", posixPipe, ""},
		{"pipe2", posixPipe2, ""},
		{"posix_fadvise", posixPosixFadvise, ""},
		{"posix_fallocate", posixPosixFallocate, ""},
		{"posix_openpt", posixOpenPT, ""},
		{"posix_spawn", posixSpawn, ""},
		{"posix_spawnp", posixSpawnp, ""},
		{"pread", posixPread, ""},
		{"preadv", posixPreadv, ""},
		{"ptsname", posixPtsname, ""},
		{"putenv", posixPutenv, ""},
		{"pwrite", posixPwrite, ""},
		{"pwritev", posixPwritev, ""},
		{"read", posixRead, ""},
		{"readinto", posixReadinto, ""},
		{"readlink", posixReadlink, ""},
		{"readv", posixReadv, ""},
		{"register_at_fork", posixRegisterAtFork, ""},
		{"remove", posixRemove, ""},
		{"removexattr", posixRemovexattr, ""},
		{"rename", posixRename, ""},
		{"replace", posixRename, ""},
		{"rmdir", posixRmdir, ""},
		{"scandir", posixScandir, ""},
		{"sched_get_priority_max", posixSchedPriorityMax, ""},
		{"sched_get_priority_min", posixSchedPriorityMin, ""},
		{"sched_getaffinity", posixSchedGetaffinity, ""},
		{"sched_getparam", posixSchedGetparam, ""},
		{"sched_getscheduler", posixSchedGetscheduler, ""},
		{"sched_rr_get_interval", posixSchedRRGetInterval, ""},
		{"sched_setaffinity", posixSchedSetaffinity, ""},
		{"sched_setparam", posixSchedSetparam, ""},
		{"sched_setscheduler", posixSchedSetscheduler, ""},
		{"sched_yield", posixSchedYield, ""},
		{"sendfile", posixSendfile, ""},
		{"set_blocking", posixSetBlocking, ""},
		{"set_inheritable", posixSetInheritable, ""},
		{"setegid", posixSetegid, ""},
		{"seteuid", posixSeteuid, ""},
		{"setgid", posixSetgid, ""},
		{"setgroups", posixSetgroups, ""},
		{"setns", posixSetns, ""},
		{"setpgid", posixSetpgid, ""},
		{"setpgrp", posixSetpgrp, ""},
		{"setpriority", posixSetpriority, ""},
		{"setregid", posixSetregid, ""},
		{"setresgid", posixSetresgid, ""},
		{"setresuid", posixSetresuid, ""},
		{"setreuid", posixSetreuid, ""},
		{"setsid", posixSetsid, ""},
		{"setuid", posixSetuid, ""},
		{"setxattr", posixSetxattr, ""},
		{"splice", posixSplice, ""},
		{"stat", posixStat, ""},
		{"statvfs", posixStatvfs, ""},
		{"statx", posixStatx, ""},
		{"strerror", posixStrerror, ""},
		{"symlink", posixSymlink, ""},
		{"sync", posixSync, ""},
		{"sysconf", posixSysconf, ""},
		{"system", posixSystem, ""},
		{"tcgetpgrp", posixTcgetpgrp, ""},
		{"tcsetpgrp", posixTcsetpgrp, ""},
		{"timerfd_create", posixTimerfdCreate, ""},
		{"timerfd_gettime", posixTimerfdGettime, ""},
		{"timerfd_gettime_ns", posixTimerfdGettimeNs, ""},
		{"timerfd_settime", posixTimerfdSettime, ""},
		{"timerfd_settime_ns", posixTimerfdSettimeNs, ""},
		{"times", posixTimes, ""},
		{"truncate", posixTruncate, ""},
		{"ttyname", posixTtyname, ""},
		{"umask", posixUmask, ""},
		{"uname", posixUname, ""},
		{"unlink", posixRemove, ""},
		{"unlockpt", posixUnlockpt, ""},
		{"unsetenv", posixUnsetenv, ""},
		{"unshare", posixUnshare, ""},
		{"urandom", urandom, ""},
		{"utime", posixUtime, ""},
		{"wait", posixWait, ""},
		{"wait3", posixWait3, ""},
		{"wait4", posixWait4, ""},
		{"waitid", posixWaitid, ""},
		{"waitpid", posixWaitpid, ""},
		{"waitstatus_to_exitcode", posixWaitstatusToExitcode, ""},
		{"write", posixWrite, ""},
		{"writev", posixWritev, ""},
	}
}
