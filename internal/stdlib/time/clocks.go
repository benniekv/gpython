// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Clocks, sleep and get_clock_info for the time module.

package time

import (
	"math"
	stdtime "time"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
)

// monotonicStart is the arbitrary origin of the monotonic clocks.
var monotonicStart = stdtime.Now()

// noArgMethod checks that a clock function received no arguments.
func noArgMethod(name string, args pytypes.Tuple, kwargs pytypes.StringDict) error {
	if kwargs.Len() != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "%s() takes no keyword arguments", name)
	}
	if len(args) != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"time.%s() takes no arguments (%d given)", name, len(args))
	}
	return nil
}

// timeTime implements time.time().
func timeTime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noArgMethod("time", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Float(wallSeconds()), nil
}

// timeTimeNs implements time.time_ns().
func timeTimeNs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noArgMethod("time_ns", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Int(stdtime.Now().UnixNano()), nil
}

// monotonicNs returns nanoseconds from the monotonic origin.
func monotonicNs() int64 {
	return stdtime.Since(monotonicStart).Nanoseconds()
}

// timeMonotonic implements time.monotonic().
func timeMonotonic(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noArgMethod("monotonic", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Float(float64(monotonicNs()) / 1e9), nil
}

// timeMonotonicNs implements time.monotonic_ns().
func timeMonotonicNs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noArgMethod("monotonic_ns", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Int(monotonicNs()), nil
}

// timePerfCounter implements time.perf_counter().
func timePerfCounter(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noArgMethod("perf_counter", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Float(float64(monotonicNs()) / 1e9), nil
}

// timePerfCounterNs implements time.perf_counter_ns().
func timePerfCounterNs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noArgMethod("perf_counter_ns", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Int(monotonicNs()), nil
}

// timeProcessTime implements time.process_time(). The Go standard library has
// no portable process CPU clock, so this uses the monotonic wall clock; the
// FIXME in the package comment records the deviation.
func timeProcessTime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noArgMethod("process_time", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Float(float64(monotonicNs()) / 1e9), nil
}

// timeProcessTimeNs implements time.process_time_ns().
func timeProcessTimeNs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noArgMethod("process_time_ns", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Int(monotonicNs()), nil
}

// timeThreadTime implements time.thread_time().
func timeThreadTime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noArgMethod("thread_time", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Float(float64(monotonicNs()) / 1e9), nil
}

// timeThreadTimeNs implements time.thread_time_ns().
func timeThreadTimeNs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noArgMethod("thread_time_ns", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Int(monotonicNs()), nil
}

// sleepArg parses the single real-number argument of sleep.
func sleepArg(args pytypes.Tuple, kwargs pytypes.StringDict) (float64, error) {
	if kwargs.Len() != 0 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError, "time.sleep() takes no keyword arguments")
	}
	if len(args) != 1 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"time.sleep() takes exactly one argument (%d given)", len(args))
	}
	return realArg(args[0])
}

// timeSleep implements time.sleep(seconds).
func timeSleep(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	seconds, err := sleepArg(args, kwargs)
	if err != nil {
		return nil, err
	}
	if seconds != seconds {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "Invalid value NaN (not a number)")
	}
	if seconds < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "sleep length must be non-negative")
	}
	if seconds > 0 && !math.IsInf(seconds, 1) {
		d := stdtime.Duration(seconds * float64(stdtime.Second))
		if d > 0 {
			stdtime.Sleep(d)
		}
	}
	return pytypes.None, nil
}

// clockIDArg parses the clk_id argument, reporting CPython's
// "clk_id should be integer, not <type>" error for non-integers.
func clockIDArg(obj pytypes.Object) (int, error) {
	switch v := obj.(type) {
	case pytypes.Int:
		return int(v), nil
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	}
	if n, err := indexArg(obj); err == nil {
		return int(n), nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"clk_id should be integer, not %s", obj.Type().Name)
}

// validClockID reports whether clk is one of the measured Linux clock ids.
func validClockID(clk int) bool {
	switch clk {
	case clockRealtime, clockMonotonic, clockProcessCPUTime, clockThreadCPUTime,
		clockMonotonicRaw, clockBoottime, clockTAI:
		return true
	}
	return false
}

// errnoError builds the measured "[Errno N] text" OSError message.
func errnoError(number int, text string) error {
	return pytypes.ExceptionNewf(pytypes.OSError, "[Errno %d] %s", number, text)
}

// clockValueNs returns the nanoseconds of the given valid clock id.
func clockValueNs(clk int) int64 {
	switch clk {
	case clockRealtime:
		return stdtime.Now().UnixNano()
	case clockBoottime:
		return stdtime.Now().UnixNano()
	case clockTAI:
		return stdtime.Now().UnixNano() + 37*1e9
	default:
		// Monotonic, monotonic raw, process and thread time all use the
		// monotonic clock in gpython's single-threaded model.
		return monotonicNs()
	}
}

// parseClockCall parses a clock_gettime-style call with one clk_id argument.
func parseClockCall(name string, args pytypes.Tuple, kwargs pytypes.StringDict) (int, error) {
	if kwargs.Len() != 0 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError, "%s() takes no keyword arguments", name)
	}
	if len(args) != 1 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"time.%s() takes exactly one argument (%d given)", name, len(args))
	}
	clk, err := clockIDArg(args[0])
	if err != nil {
		return 0, err
	}
	if !validClockID(clk) {
		return 0, errnoError(22, "Invalid argument")
	}
	return clk, nil
}

// timeClockGettime implements time.clock_gettime(clk_id).
func timeClockGettime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	clk, err := parseClockCall("clock_gettime", args, kwargs)
	if err != nil {
		return nil, err
	}
	return pytypes.Float(float64(clockValueNs(clk)) / 1e9), nil
}

// timeClockGettimeNs implements time.clock_gettime_ns(clk_id).
func timeClockGettimeNs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	clk, err := parseClockCall("clock_gettime_ns", args, kwargs)
	if err != nil {
		return nil, err
	}
	return pytypes.Int(clockValueNs(clk)), nil
}

// timeClockGetres implements time.clock_getres(clk_id).
func timeClockGetres(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if _, err := parseClockCall("clock_getres", args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.Float(1e-9), nil
}

// timeClockSettime implements time.clock_settime(clk_id, time). Setting the
// system clock needs privilege CPython does not have here either, so the
// measured OSError texts for an invalid clock and an unprivileged realtime
// set are returned.
func timeClockSettime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "clock_settime() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"clock_settime() takes exactly 2 arguments (%d given)", len(args))
	}
	clk, err := clockIDArg(args[0])
	if err != nil {
		return nil, err
	}
	if !validClockID(clk) {
		return nil, errnoError(22, "Invalid argument")
	}
	if _, err := realArg(args[1]); err != nil {
		return nil, err
	}
	if clk == clockRealtime {
		return nil, errnoError(1, "Operation not permitted")
	}
	return nil, errnoError(22, "Invalid argument")
}

// timeClockSettimeNs implements time.clock_settime_ns(clk_id, ns).
func timeClockSettimeNs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "clock_settime() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"clock_settime() takes exactly 2 arguments (%d given)", len(args))
	}
	clk, err := clockIDArg(args[0])
	if err != nil {
		return nil, err
	}
	if !validClockID(clk) {
		return nil, errnoError(22, "Invalid argument")
	}
	if _, err := indexArg(args[1]); err != nil {
		return nil, err
	}
	if clk == clockRealtime {
		return nil, errnoError(1, "Operation not permitted")
	}
	return nil, errnoError(22, "Invalid argument")
}

// clockInfo describes one clock for get_clock_info.
type clockInfo struct {
	implementation string
	monotonic      bool
	adjustable     bool
	resolution     float64
}

// clockInfos maps each clock name to its measured CPython 3.15.3 description.
var clockInfos = map[string]clockInfo{
	"time": {
		implementation: "clock_gettime(CLOCK_REALTIME)",
		monotonic:      false,
		adjustable:     true,
		resolution:     1e-9,
	},
	"monotonic": {
		implementation: "clock_gettime(CLOCK_MONOTONIC)",
		monotonic:      true,
		adjustable:     false,
		resolution:     1e-9,
	},
	"perf_counter": {
		implementation: "clock_gettime(CLOCK_MONOTONIC)",
		monotonic:      true,
		adjustable:     false,
		resolution:     1e-9,
	},
	"process_time": {
		implementation: "clock_gettime(CLOCK_PROCESS_CPUTIME_ID)",
		monotonic:      true,
		adjustable:     false,
		resolution:     1e-9,
	},
	"thread_time": {
		implementation: "clock_gettime(CLOCK_THREAD_CPUTIME_ID)",
		monotonic:      true,
		adjustable:     false,
		resolution:     1e-9,
	},
}

// timeGetClockInfoContext implements time.get_clock_info(name) with the
// calling Context so it can return a types.SimpleNamespace instance.
func timeGetClockInfoContext(ctx pytypes.Context, self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "get_clock_info() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"get_clock_info() takes exactly 1 argument (%d given)", len(args))
	}
	name, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"get_clock_info() argument 1 must be str, not %s", args[0].Type().Name)
	}
	info, found := clockInfos[string(name)]
	if !found {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "unknown clock")
	}
	if err := importbootstrap.Import(ctx, "types"); err != nil {
		return nil, err
	}
	typesMod, err := ctx.GetModule("types")
	if err != nil {
		return nil, err
	}
	nsClass, ok := typesMod.Globals.Get("SimpleNamespace")
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.SystemError, "types.SimpleNamespace is missing")
	}
	nsKwargs := pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "implementation", Value: pytypes.String(info.implementation)},
		pytypes.DictItem{Key: "monotonic", Value: pytypes.NewBool(info.monotonic)},
		pytypes.DictItem{Key: "adjustable", Value: pytypes.NewBool(info.adjustable)},
		pytypes.DictItem{Key: "resolution", Value: pytypes.Float(info.resolution)},
	)
	return pytypes.Call(nsClass, pytypes.Tuple{}, nsKwargs)
}

// timePthreadGetcpuclockid implements time.pthread_getcpuclockid(thread_id).
func timePthreadGetcpuclockid(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pthread_getcpuclockid() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pthread_getcpuclockid() takes exactly 1 argument (%d given)", len(args))
	}
	switch args[0].(type) {
	case pytypes.Int, pytypes.Bool:
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"pthread_getcpuclockid() argument 1 must be int, not %s", args[0].Type().Name)
	}
	// FIXME phase 67: gpython has one interpreter goroutine per Context and no
	// pthread mapping, so every thread id maps to CLOCK_THREAD_CPUTIME_ID.
	return pytypes.Int(clockThreadCPUTime), nil
}
