// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package time implements CPython 3.15's built-in time module.
//
// The module provides the measured 44-name surface of CPython 3.15.3 on
// Linux: the struct_time type with its nine-item tuple contract and
// tm_zone/tm_gmtoff attributes, localtime/gmtime/mktime/asctime/ctime,
// strftime and strptime, the clock_* functions, monotonic/perf_counter/
// process_time/thread_time and their _ns variants, sleep, time, time_ns,
// tzset, get_clock_info and the timezone globals.
//
// Deviations from CPython 3.15.3:
//   - process_time and thread_time use the monotonic wall clock because
//     Go's standard library has no portable CPU-time clock; the values are
//     monotonic with the same resolution contract. FIXME phase 62: a later
//     phase does not own a CPU clock implementation; the parent decides.
//   - time.clock_gettime and friends report gpython's OSError [Errno 22]
//     text directly rather than an errno-carrying OSError, because
//     pytypes' OSError formatting is not implemented yet. FIXME phase 63:
//     the os accelerator owns the errno-carrying OSError surface.
//   - strftime implements the C-locale directives measured on glibc 2.4x;
//     locale-dependent formats for non-C locales wait for the locale module
//     to support them. FIXME phase 62.
//   - The module has a Python CodeSrc body only to drop the __builtins__
//     key the import machinery adds to builtin modules, so dir(time)
//     matches CPython's static builtin time module exactly.
package time

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// Clock identifiers exposed by time, measured on CPython 3.15.3 Linux.
const (
	clockRealtime         = 0
	clockMonotonic        = 1
	clockProcessCPUTime   = 2
	clockThreadCPUTime    = 3
	clockMonotonicRaw     = 4
	clockBoottime         = 7
	clockTAI              = 11
	clockIDUnsupported    = 999999
	structTmItems         = 11
	microsecondsPerSecond = 1e9
)

// timeModule is the time module implementation registered at init.
var timeModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "time",
		Doc:  timeModuleDoc,
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "CLOCK_REALTIME", Value: pytypes.Int(clockRealtime)},
		pytypes.DictItem{Key: "CLOCK_MONOTONIC", Value: pytypes.Int(clockMonotonic)},
		pytypes.DictItem{Key: "CLOCK_PROCESS_CPUTIME_ID", Value: pytypes.Int(clockProcessCPUTime)},
		pytypes.DictItem{Key: "CLOCK_THREAD_CPUTIME_ID", Value: pytypes.Int(clockThreadCPUTime)},
		pytypes.DictItem{Key: "CLOCK_MONOTONIC_RAW", Value: pytypes.Int(clockMonotonicRaw)},
		pytypes.DictItem{Key: "CLOCK_BOOTTIME", Value: pytypes.Int(clockBoottime)},
		pytypes.DictItem{Key: "CLOCK_TAI", Value: pytypes.Int(clockTAI)},
		pytypes.DictItem{Key: "_STRUCT_TM_ITEMS", Value: pytypes.Int(structTmItems)},
		pytypes.DictItem{Key: "struct_time", Value: structTimeType},
	),
	// Drop the __builtins__ key the import machinery adds so dir(time)
	// matches CPython's static built-in time module.
	CodeSrc: "del __builtins__\n",
}

// init registers the module and fills the timezone globals.
func init() {
	methods := []*pytypes.Method{
		pytypes.MustNewMethod("asctime", timeAsctime, 0, timeFuncDocs["asctime"]),
		pytypes.MustNewMethod("clock_getres", timeClockGetres, 0, timeFuncDocs["clock_getres"]),
		pytypes.MustNewMethod("clock_gettime", timeClockGettime, 0, timeFuncDocs["clock_gettime"]),
		pytypes.MustNewMethod("clock_gettime_ns", timeClockGettimeNs, 0, timeFuncDocs["clock_gettime_ns"]),
		pytypes.MustNewMethod("clock_settime", timeClockSettime, 0, timeFuncDocs["clock_settime"]),
		pytypes.MustNewMethod("clock_settime_ns", timeClockSettimeNs, 0, timeFuncDocs["clock_settime_ns"]),
		pytypes.MustNewMethod("ctime", timeCtime, 0, timeFuncDocs["ctime"]),
		pytypes.MustNewMethod("get_clock_info", pytypes.ContextPyCFunction(timeGetClockInfoContext), 0, timeFuncDocs["get_clock_info"]),
		pytypes.MustNewMethod("gmtime", timeGmtime, 0, timeFuncDocs["gmtime"]),
		pytypes.MustNewMethod("localtime", timeLocaltime, 0, timeFuncDocs["localtime"]),
		pytypes.MustNewMethod("mktime", timeMktime, 0, timeFuncDocs["mktime"]),
		pytypes.MustNewMethod("monotonic", timeMonotonic, 0, timeFuncDocs["monotonic"]),
		pytypes.MustNewMethod("monotonic_ns", timeMonotonicNs, 0, timeFuncDocs["monotonic_ns"]),
		pytypes.MustNewMethod("perf_counter", timePerfCounter, 0, timeFuncDocs["perf_counter"]),
		pytypes.MustNewMethod("perf_counter_ns", timePerfCounterNs, 0, timeFuncDocs["perf_counter_ns"]),
		pytypes.MustNewMethod("process_time", timeProcessTime, 0, timeFuncDocs["process_time"]),
		pytypes.MustNewMethod("process_time_ns", timeProcessTimeNs, 0, timeFuncDocs["process_time_ns"]),
		pytypes.MustNewMethod("pthread_getcpuclockid", timePthreadGetcpuclockid, 0, timeFuncDocs["pthread_getcpuclockid"]),
		pytypes.MustNewMethod("sleep", timeSleep, 0, timeFuncDocs["sleep"]),
		pytypes.MustNewMethod("strftime", timeStrftime, 0, timeFuncDocs["strftime"]),
		pytypes.MustNewMethod("strptime", pytypes.ContextPyCFunction(timeStrptimeContext), 0, timeFuncDocs["strptime"]),
		pytypes.MustNewMethod("thread_time", timeThreadTime, 0, timeFuncDocs["thread_time"]),
		pytypes.MustNewMethod("thread_time_ns", timeThreadTimeNs, 0, timeFuncDocs["thread_time_ns"]),
		pytypes.MustNewMethod("time", timeTime, 0, timeFuncDocs["time"]),
		pytypes.MustNewMethod("time_ns", timeTimeNs, 0, timeFuncDocs["time_ns"]),
		pytypes.MustNewMethod("tzset", timeTzset, 0, timeFuncDocs["tzset"]),
	}
	timeModule.Methods = methods
	initStructTime()
	refreshTimezoneVars()
	pytypes.RegisterModule(timeModule)
}

// initStructTime fills the struct_time type dictionary and readies it.
func initStructTime() {
	structTimeType.Dict.Set("tm_year", newStructField("tm_year", 0))
	structTimeType.Dict.Set("tm_mon", newStructField("tm_mon", 1))
	structTimeType.Dict.Set("tm_mday", newStructField("tm_mday", 2))
	structTimeType.Dict.Set("tm_hour", newStructField("tm_hour", 3))
	structTimeType.Dict.Set("tm_min", newStructField("tm_min", 4))
	structTimeType.Dict.Set("tm_sec", newStructField("tm_sec", 5))
	structTimeType.Dict.Set("tm_wday", newStructField("tm_wday", 6))
	structTimeType.Dict.Set("tm_yday", newStructField("tm_yday", 7))
	structTimeType.Dict.Set("tm_isdst", newStructField("tm_isdst", 8))
	structTimeType.Dict.Set("tm_zone", newStructField("tm_zone", 9))
	structTimeType.Dict.Set("tm_gmtoff", newStructField("tm_gmtoff", 10))
	structTimeType.Dict.Set("n_fields", pytypes.Int(11))
	structTimeType.Dict.Set("n_sequence_fields", pytypes.Int(9))
	structTimeType.Dict.Set("n_unnamed_fields", pytypes.Int(0))
	structTimeType.Dict.Set("count", pytypes.MustNewMethod("count", structTimeCount, 0,
		"Return number of occurrences of value."))
	structTimeType.Dict.Set("index", pytypes.MustNewMethod("index", structTimeIndex, 0,
		"Return first index of value."))
	if err := structTimeType.Ready(); err != nil {
		panic(err)
	}
}

// moduleGlobals returns the globals of the time module instance self when self
// is a module, else the template globals of timeModule.
func moduleGlobals(self pytypes.Object) pytypes.StringDict {
	if m, ok := self.(*pytypes.Module); ok && m != nil {
		return m.Globals
	}
	return timeModule.Globals
}
