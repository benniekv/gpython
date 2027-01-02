// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 62 time module internals: strftime, the clocks,
// sleep, get_clock_info's argument checks and strptime's wrapper errors.

package time

import (
	"strings"
	"testing"
	stdtime "time"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestStrftimeInternals exercises the padding, directives, zone/offset
// rendering and the composite expansions.
func TestStrftimeInternals(t *testing.T) {
	if got := padNumeric(7, 0, 3, '0'); got != "007" {
		t.Errorf("padNumeric default = %q", got)
	}
	if got := padNumeric(7, '-', 3, '0'); got != "7" {
		t.Errorf("padNumeric dash = %q", got)
	}
	if got := padNumeric(7, '_', 3, '0'); got != "  7" {
		t.Errorf("padNumeric space = %q", got)
	}
	if got := padNumeric(-7, '0', 4, '0'); got != "-007" {
		t.Errorf("padNumeric negative zero = %q", got)
	}
	if got := padNumeric(-7, '_', 4, '0'); got != "  -7" {
		t.Errorf("padNumeric negative space = %q", got)
	}
	if got := padNumeric(7, '-', 0, '0'); got != "7" {
		t.Errorf("padNumeric no width = %q", got)
	}
	p := &parsedTuple{
		fields: [9]int{2020, 1, 2, 15, 4, 5, 3, 2, 0},
		zone:   pytypes.String("UTC"),
		gmtoff: pytypes.Int(7200),
		hasSTM: true,
	}
	checks := map[string]string{
		"%Y-%m-%d":             "2020-01-02",
		"%a %A %b %B":          "Thu Thursday Jan January",
		"%e|%d|%j|%H|%I|%p|%P": " 2|02|002|15|03|PM|pm",
		"%U|%W|%V|%G|%g|%u|%w": "00|00|01|2020|20|4|4",
		"%C|%y|%k|%l":          "20|20|15| 3",
		"%c":                   "Thu Jan  2 15:04:05 2020",
		"%x|%X":                "01/02/20|15:04:05",
		"%D|%F|%r|%R|%T":       "01/02/20|2020-01-02|03:04:05 PM|15:04|15:04:05",
		"%h|%n|%t|%%":          "Jan|\n|\t|%",
		"%Z|%z|%s":             "UTC|+0200|1577970245",
		"%-d|%_d|%0e|%3Y|%^a":  "2| 2|02|2020|THU",
		"%Q|%f":                "%Q|%f",
	}
	for format, want := range checks {
		got, err := formatStrftime(format, p)
		if err != nil || got != want {
			t.Errorf("formatStrftime(%q) = %q, %v; want %q", format, got, err, want)
		}
	}
	if got, err := formatStrftime("trail%", p); err != nil || got != "trail%" {
		t.Errorf("trailing %% = %q, %v", got, err)
	}
	if got, err := formatStrftime("%5", p); err != nil || got != "%5" {
		t.Errorf("truncated width = %q, %v", got, err)
	}
	q := &parsedTuple{fields: [9]int{2020, 1, 2, 3, 4, 5, 3, 2, 1}}
	if got := zoneNameForStrftime(q); got == "" {
		t.Error("zoneNameForStrftime empty")
	}
	if got := formatGmtoffForStrftime(q); got != "+0000" {
		t.Errorf("plain gmtoff = %q", got)
	}
	neg := &parsedTuple{fields: [9]int{2020, 1, 2, 3, 4, 5, 3, 2, 0},
		zone: pytypes.Int(1), gmtoff: pytypes.Int(-19800), hasSTM: true}
	if got := formatGmtoffForStrftime(neg); got != "-0530" {
		t.Errorf("negative gmtoff = %q", got)
	}
	if got := zoneNameForStrftime(neg); got == "" {
		t.Error("non-string struct zone fallback empty")
	}
	if got := formatAsctime([9]int{1, 12, 31, 23, 59, 59, 6, 366, 0}); got != "Sun Dec 31 23:59:59 1" {
		t.Errorf("formatAsctime year 1 = %q", got)
	}
	if text, ok, err := formatTimeField('Q', 0, 0, p); err != nil || ok || text != "" {
		t.Errorf("formatTimeField unknown = %q, %v", text, err)
	}
	if _, err := timeStrftime(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("strftime() with no args succeeded")
	}
	if _, err := timeStrftime(nil, pytypes.Tuple{pytypes.String("%Y"), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("strftime bad tuple succeeded")
	}
	if _, err := timeStrftime(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("strftime int format succeeded")
	}
	if _, err := timeStrftime(nil, pytypes.Tuple{pytypes.String("%Y")}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("strftime kw succeeded")
	}
	if out, err := timeStrftime(nil, pytypes.Tuple{pytypes.String("%Y")}, pytypes.StringDict{}); err != nil ||
		len(out.(pytypes.String)) != 4 {
		t.Errorf("strftime() = %v, %v", out, err)
	}
}

// TestStrftimeNowTuple covers the tuple-argument branch of timeStrftime.
func TestStrftimeNowTuple(t *testing.T) {
	tup := pytypes.Tuple{pytypes.Int(2020), pytypes.Int(1), pytypes.Int(2),
		pytypes.Int(3), pytypes.Int(4), pytypes.Int(5), pytypes.Int(3),
		pytypes.Int(2), pytypes.Int(0)}
	if out, err := timeStrftime(nil, pytypes.Tuple{pytypes.String("%Y"), tup}, pytypes.StringDict{}); err != nil ||
		out != pytypes.Object(pytypes.String("2020")) {
		t.Errorf("strftime tuple = %v, %v", out, err)
	}
}

// TestClocksAndSleep covers the clock functions' argument rules, clock id
// validation and sleep's error paths.
func TestClocksAndSleep(t *testing.T) {
	if err := noArgMethod("f", pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("noArgMethod accepted kwargs")
	}
	if err := noArgMethod("f", pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("noArgMethod accepted an argument")
	}
	if v, err := timeTime(nil, pytypes.Tuple{}, pytypes.StringDict{}); err != nil || v.(pytypes.Float) <= 0 {
		t.Errorf("time() = %v, %v", v, err)
	}
	if _, err := timeTime(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("time(1) succeeded")
	}
	if v, err := timeTimeNs(nil, pytypes.Tuple{}, pytypes.StringDict{}); err != nil || v.(pytypes.Int) <= 0 {
		t.Errorf("time_ns() = %v, %v", v, err)
	}
	if _, err := timeTimeNs(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("time_ns(1) succeeded")
	}
	for name, fn := range map[string]func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error){
		"monotonic":       timeMonotonic,
		"monotonic_ns":    timeMonotonicNs,
		"perf_counter":    timePerfCounter,
		"perf_counter_ns": timePerfCounterNs,
		"process_time":    timeProcessTime,
		"process_time_ns": timeProcessTimeNs,
		"thread_time":     timeThreadTime,
		"thread_time_ns":  timeThreadTimeNs,
	} {
		if _, err := fn(nil, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
			t.Errorf("%s() error: %v", name, err)
		}
		if _, err := fn(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
			t.Errorf("%s(1) succeeded", name)
		}
	}
	if monotonicNs() < 0 {
		t.Error("monotonicNs negative")
	}
	for _, clk := range []int{clockRealtime, clockMonotonic, clockProcessCPUTime,
		clockThreadCPUTime, clockMonotonicRaw, clockBoottime, clockTAI} {
		if !validClockID(clk) {
			t.Errorf("validClockID(%d) = false", clk)
		}
		_ = clockValueNs(clk)
	}
	if validClockID(clockIDUnsupported) {
		t.Error("validClockID accepted 999999")
	}
	if v, err := clockIDArg(pytypes.Int(1)); err != nil || v != 1 {
		t.Errorf("clockIDArg(Int 1) = %d, %v", v, err)
	}
	if v, err := clockIDArg(pytypes.True); err != nil || v != 1 {
		t.Errorf("clockIDArg(True) = %d, %v", v, err)
	}
	if _, err := clockIDArg(pytypes.String("x")); err == nil ||
		!strings.Contains(err.Error(), "clk_id should be integer") {
		t.Errorf("clockIDArg(str) err = %v", err)
	}
	if _, err := clockIDArg(pytypes.Float(1)); err == nil {
		t.Error("clockIDArg(float) succeeded")
	}
	if _, err := parseClockCall("f", pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("parseClockCall accepted kwargs")
	}
	if _, err := parseClockCall("f", pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.StringDict{}); err == nil {
		t.Error("parseClockCall accepted 2 args")
	}
	if v, err := timeClockGettime(nil, pytypes.Tuple{pytypes.Int(clockRealtime)}, pytypes.StringDict{}); err != nil || v.(pytypes.Float) <= 0 {
		t.Errorf("clock_gettime = %v, %v", v, err)
	}
	if v, err := timeClockGettimeNs(nil, pytypes.Tuple{pytypes.Int(clockRealtime)}, pytypes.StringDict{}); err != nil || v.(pytypes.Int) <= 0 {
		t.Errorf("clock_gettime_ns = %v, %v", v, err)
	}
	if v, err := timeClockGetres(nil, pytypes.Tuple{pytypes.Int(clockRealtime)}, pytypes.StringDict{}); err != nil || v != pytypes.Object(pytypes.Float(1e-9)) {
		t.Errorf("clock_getres = %v, %v", v, err)
	}
	for _, fn := range []func(pytypes.Object, pytypes.Tuple, pytypes.StringDict) (pytypes.Object, error){
		timeClockGettime, timeClockGettimeNs, timeClockGetres,
	} {
		if _, err := fn(nil, pytypes.Tuple{pytypes.Int(clockIDUnsupported)}, pytypes.StringDict{}); err == nil ||
			!strings.Contains(err.Error(), "[Errno 22] Invalid argument") {
			t.Errorf("unsupported clock err = %v", err)
		}
	}
	if _, err := timeClockSettime(nil, pytypes.Tuple{pytypes.Int(clockIDUnsupported), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("clock_settime unsupported succeeded")
	}
	if _, err := timeClockSettime(nil, pytypes.Tuple{pytypes.Int(clockRealtime), pytypes.Int(0)}, pytypes.StringDict{}); err == nil ||
		!strings.Contains(err.Error(), "Operation not permitted") {
		t.Errorf("clock_settime realtime err = %v", err)
	}
	if _, err := timeClockSettime(nil, pytypes.Tuple{pytypes.Int(clockMonotonic), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("clock_settime monotonic succeeded")
	}
	if _, err := timeClockSettime(nil, pytypes.Tuple{pytypes.Int(clockMonotonic)}, pytypes.StringDict{}); err == nil {
		t.Error("clock_settime one arg succeeded")
	}
	if _, err := timeClockSettime(nil, pytypes.Tuple{pytypes.Int(clockMonotonic), pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("clock_settime str time succeeded")
	}
	if _, err := timeClockSettime(nil, pytypes.Tuple{pytypes.Int(clockMonotonic), pytypes.Int(0)}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("clock_settime kw succeeded")
	}
	if _, err := timeClockSettimeNs(nil, pytypes.Tuple{pytypes.Int(clockRealtime), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("clock_settime_ns realtime succeeded")
	}
	if _, err := timeClockSettimeNs(nil, pytypes.Tuple{pytypes.Int(clockIDUnsupported), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("clock_settime_ns unsupported succeeded")
	}
	if _, err := timeClockSettimeNs(nil, pytypes.Tuple{pytypes.Int(clockMonotonic), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("clock_settime_ns monotonic succeeded")
	}
	if _, err := timeClockSettimeNs(nil, pytypes.Tuple{pytypes.Int(clockMonotonic)}, pytypes.StringDict{}); err == nil {
		t.Error("clock_settime_ns one arg succeeded")
	}
	if _, err := timeClockSettimeNs(nil, pytypes.Tuple{pytypes.Int(clockMonotonic), pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("clock_settime_ns str succeeded")
	}
	if _, err := timeClockSettimeNs(nil, pytypes.Tuple{pytypes.Int(clockMonotonic), pytypes.Int(0)}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("clock_settime_ns kw succeeded")
	}
	if len(clockInfos) != 5 {
		t.Errorf("clockInfos has %d entries, want 5", len(clockInfos))
	}
	if _, err := timeGetClockInfoContext(nil, nil, pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("get_clock_info kw succeeded")
	}
	if _, err := timeGetClockInfoContext(nil, nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("get_clock_info no args succeeded")
	}
	if _, err := timeGetClockInfoContext(nil, nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("get_clock_info int succeeded")
	}
	if _, err := timeGetClockInfoContext(nil, nil, pytypes.Tuple{pytypes.String("nope")}, pytypes.StringDict{}); err == nil ||
		!strings.Contains(err.Error(), "unknown clock") {
		t.Errorf("get_clock_info unknown err = %v", err)
	}
	if _, err := timeSleep(nil, pytypes.Tuple{pytypes.Int(-1)}, pytypes.StringDict{}); err == nil {
		t.Error("sleep(-1) succeeded")
	}
	if _, err := timeSleep(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("sleep(str) succeeded")
	}
	if _, err := timeSleep(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("sleep() succeeded")
	}
	if _, err := timeSleep(nil, pytypes.Tuple{pytypes.Int(0), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("sleep(0,0) succeeded")
	}
	if _, err := timeSleep(nil, pytypes.Tuple{pytypes.Int(0)}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "seconds", Value: pytypes.Int(0)})); err == nil {
		t.Error("sleep kw succeeded")
	}
	if _, err := timeSleep(nil, pytypes.Tuple{pytypes.Float(0)}, pytypes.StringDict{}); err != nil {
		t.Errorf("sleep(0.0) error: %v", err)
	}
	if _, err := timePthreadGetcpuclockid(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("pthread_getcpuclockid str succeeded")
	}
	if _, err := timePthreadGetcpuclockid(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("pthread_getcpuclockid no args succeeded")
	}
	if _, err := timePthreadGetcpuclockid(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("pthread_getcpuclockid kw succeeded")
	}
	if v, err := timePthreadGetcpuclockid(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.Int(clockThreadCPUTime)) {
		t.Errorf("pthread_getcpuclockid = %v, %v", v, err)
	}
	_ = stdtime.Now()
}

// TestStrptimeContextErrors covers the argument validation of the strptime
// ContextPyCFunction before the _strptime import is needed.
func TestStrptimeContextErrors(t *testing.T) {
	if _, err := timeStrptimeContext(nil, nil, pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "string", Value: pytypes.String("x")})); err == nil {
		t.Error("strptime kwargs succeeded")
	}
	if _, err := timeStrptimeContext(nil, nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("strptime() succeeded")
	}
	if _, err := timeStrptimeContext(nil, nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("strptime(int) succeeded")
	}
	if _, err := timeStrptimeContext(nil, nil, pytypes.Tuple{pytypes.String("x"), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("strptime(str, int) succeeded")
	}
	if _, err := timeStrptimeContext(nil, nil, pytypes.Tuple{pytypes.String("x"), pytypes.String("%Y"), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("strptime 3 args succeeded")
	}
}
