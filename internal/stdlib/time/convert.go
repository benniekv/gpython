// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Local time, GMT, mktime, asctime, ctime and the timezone globals.

package time

import (
	"fmt"
	"math"
	"os"
	stdtime "time"

	"github.com/go-python/gpython/internal/pytypes"
)

// timeZoneOffset, altZoneOffset, daylightFlag and tzNames hold the C
// timezone/altzone/daylight/tzname values for the current local zone.
var (
	timeZoneOffset int
	altZoneOffset  int
	daylightFlag   int
	tzNames        [2]string
)

// localZone returns the Go location for TZ or the system local zone, reloading
// TZ on each call so time.tzset sees an environment change.
func localZone() *stdtime.Location {
	if tz := os.Getenv("TZ"); tz != "" {
		if len(tz) > 0 && tz[0] == ':' {
			tz = tz[1:]
		}
		if loc, err := stdtime.LoadLocation(tz); err == nil {
			return loc
		}
	}
	return stdtime.Local
}

// computeTimezoneVars computes CPython's timezone, altzone, daylight and
// tzname values from the offsets and names of January 1 and July 1 in loc.
func computeTimezoneVars(now stdtime.Time) (int, int, int, [2]string) {
	loc := localZone()
	year := now.In(loc).Year()
	jan := stdtime.Date(year, 1, 1, 12, 0, 0, 0, loc)
	jul := stdtime.Date(year, 7, 1, 12, 0, 0, 0, loc)
	janName, janOff := jan.Zone()
	julName, julOff := jul.Zone()
	stdOff, dstOff := janOff, julOff
	stdName, dstName := janName, julName
	if julOff < janOff {
		stdOff, dstOff = julOff, janOff
		stdName, dstName = julName, janName
	}
	daylight := 0
	if dstOff != stdOff {
		daylight = 1
	} else {
		dstName = stdName
	}
	// CPython's time.timezone is the offset of standard time west of UTC.
	return -stdOff, -dstOff, daylight, [2]string{stdName, dstName}
}

// setTimezoneGlobals stores the computed timezone globals in globals.
func setTimezoneGlobals(globals pytypes.StringDict) {
	globals.Set("timezone", pytypes.Int(timeZoneOffset))
	globals.Set("altzone", pytypes.Int(altZoneOffset))
	globals.Set("daylight", pytypes.Int(daylightFlag))
	globals.Set("tzname", pytypes.Tuple{pytypes.String(tzNames[0]), pytypes.String(tzNames[1])})
}

// refreshTimezoneVars recomputes timezone, altzone, daylight and tzname from
// Go's local time zone and stores them in the time module template globals.
func refreshTimezoneVars() {
	timeZoneOffset, altZoneOffset, daylightFlag, tzNames = computeTimezoneVars(stdtime.Now())
	setTimezoneGlobals(timeModule.Globals)
}

// timeTzset refreshes the timezone globals from the environment. CPython's
// tzset takes no arguments and returns None.
func timeTzset(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"tzset() takes no arguments (%d given)", len(args))
	}
	timeZoneOffset, altZoneOffset, daylightFlag, tzNames = computeTimezoneVars(stdtime.Now())
	setTimezoneGlobals(moduleGlobals(self))
	return pytypes.None, nil
}

// secondsArg parses the optional "|O:name" argument of gmtime, localtime and
// ctime: zero arguments or None mean now, anything else must be a real number.
func secondsArg(args pytypes.Tuple, kwargs pytypes.StringDict, name string) (float64, error) {
	if kwargs.Len() != 0 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError, "%s() takes no keyword arguments", name)
	}
	if len(args) == 0 {
		return wallSeconds(), nil
	}
	if len(args) > 1 {
		return 0, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes at most 1 argument (%d given)", name, len(args))
	}
	if args[0] == pytypes.None {
		return wallSeconds(), nil
	}
	return realArg(args[0])
}

// wallSeconds returns the current time in seconds since the epoch.
func wallSeconds() float64 {
	return float64(stdtime.Now().UnixNano()) / 1e9
}

// secondsToTime converts a Python timestamp to a Go time, applying CPython's
// floor truncation and NaN/Inf/range errors.
func secondsToTime(seconds float64) (int64, error) {
	if math.IsNaN(seconds) {
		return 0, pytypes.ExceptionNewf(pytypes.ValueError, "Invalid value NaN (not a number)")
	}
	if math.IsInf(seconds, 0) {
		return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
			"timestamp out of range for platform time_t")
	}
	floored := math.Floor(seconds)
	if floored > math.MaxInt64 || floored < math.MinInt64 {
		return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
			"timestamp out of range for platform time_t")
	}
	return int64(floored), nil
}

// newStructTime builds a struct_time from the nine sequence fields plus zone
// and gmtoff.
func newStructTime(items [9]int, zone string, gmtoff int) *structTime {
	seq := make(pytypes.Tuple, 9)
	for i := range items {
		seq[i] = pytypes.Int(items[i])
	}
	return &structTime{
		items:  seq,
		zone:   pytypes.String(zone),
		gmtoff: pytypes.Int(gmtoff),
	}
}

// timeToStruct converts a Go time to a struct_time. local selects local-time
// fields and isdst; gmtime passes 0 and the GMT zone name.
func timeToStruct(t stdtime.Time, local bool) *structTime {
	zone := "GMT"
	gmtoff := 0
	isdst := 0
	if local {
		name, offset := t.Zone()
		zone = name
		gmtoff = offset
		if daylightFlag != 0 && offset != -timeZoneOffset {
			isdst = 1
		}
		if zone == "" {
			zone = tzNames[0]
		}
	}
	var fields [9]int
	fields[0] = t.Year()
	fields[1] = int(t.Month())
	fields[2] = t.Day()
	fields[3] = t.Hour()
	fields[4] = t.Minute()
	fields[5] = t.Second()
	fields[6] = (int(t.Weekday()) + 6) % 7
	fields[7] = t.YearDay()
	fields[8] = isdst
	return newStructTime(fields, zone, gmtoff)
}

// localStructTime converts seconds since the epoch to a local struct_time.
func localStructTime(seconds float64) (*structTime, error) {
	sec, err := secondsToTime(seconds)
	if err != nil {
		return nil, err
	}
	return timeToStruct(stdtime.Unix(sec, 0).In(localZone()), true), nil
}

// gmStructTime converts seconds since the epoch to a GMT struct_time.
func gmStructTime(seconds float64) (*structTime, error) {
	sec, err := secondsToTime(seconds)
	if err != nil {
		return nil, err
	}
	return timeToStruct(stdtime.Unix(sec, 0).UTC(), false), nil
}

// timeGmtime implements time.gmtime([seconds]).
func timeGmtime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	seconds, err := secondsArg(args, kwargs, "gmtime")
	if err != nil {
		return nil, err
	}
	return gmStructTime(seconds)
}

// timeLocaltime implements time.localtime([seconds]).
func timeLocaltime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	seconds, err := secondsArg(args, kwargs, "localtime")
	if err != nil {
		return nil, err
	}
	return localStructTime(seconds)
}

// parsedTuple holds the nine parsed integer fields of a time tuple plus the
// struct_time zone and gmtoff when the argument was a struct_time.
type parsedTuple struct {
	fields [9]int
	zone   pytypes.Object
	gmtoff pytypes.Object
	hasSTM bool
}

// parseTimeTuple parses the tuple or struct_time argument of mktime, asctime
// and strftime. CPython accepts a 9-tuple or a struct_time; other containers
// and sequences of another length raise the measured error texts.
func parseTimeTuple(obj pytypes.Object, name string) (*parsedTuple, error) {
	var items pytypes.Tuple
	hasSTM := false
	switch v := obj.(type) {
	case pytypes.Tuple:
		// tupleInstanceItems is unexported; a plain Tuple argument is the
		// common form and must have exactly nine fields.
		if len(v) != 9 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s(): illegal time tuple argument", name)
		}
		items = v
	case *structTime:
		items = v.items
		hasSTM = true
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Tuple or struct_time argument required")
	}
	p := &parsedTuple{hasSTM: hasSTM}
	for i := 0; i < 9; i++ {
		n, err := indexArgInt(items[i])
		if err != nil {
			return nil, err
		}
		p.fields[i] = n
	}
	if hasSTM {
		st := obj.(*structTime)
		p.zone = st.zone
		p.gmtoff = st.gmtoff
	}
	return p, nil
}

// timeMktime implements time.mktime(t). It interprets the fields in the local
// zone and returns the Unix timestamp as a float.
func timeMktime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "mktime() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"mktime() takes exactly 1 argument (%d given)", len(args))
	}
	p, err := parseTimeTuple(args[0], "mktime")
	if err != nil {
		return nil, err
	}
	f := p.fields
	loc := localZone()
	t := stdtime.Date(f[0], stdtime.Month(f[1]), f[2], f[3], f[4], f[5], 0, loc)
	return pytypes.Float(float64(t.Unix())), nil
}

// formatAsctime formats the nine fields as CPython's asctime string.
func formatAsctime(f [9]int) string {
	wd := ((f[6] % 7) + 7) % 7
	mo := ((f[1]-1)%12 + 12) % 12
	return fmt.Sprintf("%s %s %2d %02d:%02d:%02d %d",
		weekdayAbbr[wd], monthAbbr[mo], f[2], f[3], f[4], f[5], f[0])
}

// timeAsctime implements time.asctime([tuple]).
func timeAsctime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "asctime() takes no keyword arguments")
	}
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"asctime() takes at most 1 argument (%d given)", len(args))
	}
	if len(args) == 0 {
		st, err := localStructTime(wallSeconds())
		if err != nil {
			return nil, err
		}
		var fields [9]int
		for i := 0; i < 9; i++ {
			fields[i] = int(st.items[i].(pytypes.Int))
		}
		return pytypes.String(formatAsctime(fields)), nil
	}
	p, err := parseTimeTuple(args[0], "asctime")
	if err != nil {
		return nil, err
	}
	return pytypes.String(formatAsctime(p.fields)), nil
}

// timeCtime implements time.ctime([seconds]).
func timeCtime(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	seconds, err := secondsArg(args, kwargs, "ctime")
	if err != nil {
		return nil, err
	}
	st, err := localStructTime(seconds)
	if err != nil {
		return nil, err
	}
	var fields [9]int
	for i := 0; i < 9; i++ {
		fields[i] = int(st.items[i].(pytypes.Int))
	}
	return pytypes.String(formatAsctime(fields)), nil
}
