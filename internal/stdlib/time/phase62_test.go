// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 62 time module internals: the struct_time type,
// argument conversions and the local/gmtime tuple parsing.

package time

import (
	"math"
	"math/big"
	"testing"
	stdtime "time"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestValueConversions exercises realArg and indexArg across every accepted
// representation and the CPython error texts.
func TestValueConversions(t *testing.T) {
	if f, err := realArg(pytypes.Int(3)); err != nil || f != 3 {
		t.Errorf("realArg(Int 3) = %v, %v", f, err)
	}
	if f, err := realArg(pytypes.Float(1.5)); err != nil || f != 1.5 {
		t.Errorf("realArg(Float 1.5) = %v, %v", f, err)
	}
	if f, err := realArg(pytypes.True); err != nil || f != 1 {
		t.Errorf("realArg(True) = %v, %v", f, err)
	}
	if f, err := realArg(pytypes.False); err != nil || f != 0 {
		t.Errorf("realArg(False) = %v, %v", f, err)
	}
	bigVal := (*pytypes.BigInt)(big.NewInt(42))
	if f, err := realArg(bigVal); err != nil || f != 42 {
		t.Errorf("realArg(BigInt 42) = %v, %v", f, err)
	}
	huge := (*pytypes.BigInt)(new(big.Int).Lsh(big.NewInt(1), 2000))
	if _, err := realArg(huge); !pytypes.IsException(pytypes.OverflowError, err) {
		t.Errorf("realArg(huge) err = %v, want OverflowError", err)
	}
	if _, err := realArg(pytypes.String("x")); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("realArg(str) err = %v, want TypeError", err)
	}
	if _, err := indexArg(pytypes.Int(-2)); err != nil {
		t.Errorf("indexArg(Int -2) error: %v", err)
	}
	if n, err := indexArg(pytypes.Int(-2)); err != nil || n != -2 {
		t.Errorf("indexArg(Int -2) = %d, %v", n, err)
	}
	if n, err := indexArg(pytypes.True); err != nil || n != 1 {
		t.Errorf("indexArg(True) = %d, %v", n, err)
	}
	if n, err := indexArg(pytypes.False); err != nil || n != 0 {
		t.Errorf("indexArg(False) = %d, %v", n, err)
	}
	if n, err := indexArg(bigVal); err != nil || n != 42 {
		t.Errorf("indexArg(BigInt) = %d, %v", n, err)
	}
	if _, err := indexArg(huge); !pytypes.IsException(pytypes.OverflowError, err) {
		t.Errorf("indexArg(huge) err = %v, want OverflowError", err)
	}
	if _, err := indexArg(pytypes.Float(1)); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("indexArg(float) err = %v, want TypeError", err)
	}
	if _, err := indexArgInt(pytypes.String("x")); err == nil {
		t.Error("indexArgInt(str) succeeded")
	}
}

// TestSecondsToTime covers the floor truncation and NaN/Inf/range errors.
func TestSecondsToTime(t *testing.T) {
	if sec, err := secondsToTime(1.9); err != nil || sec != 1 {
		t.Errorf("secondsToTime(1.9) = %d, %v", sec, err)
	}
	if sec, err := secondsToTime(-0.5); err != nil || sec != -1 {
		t.Errorf("secondsToTime(-0.5) = %d, %v", sec, err)
	}
	if _, err := secondsToTime(math.NaN()); !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("NaN err = %v", err)
	}
	if _, err := secondsToTime(math.Inf(1)); !pytypes.IsException(pytypes.OverflowError, err) {
		t.Errorf("Inf err = %v", err)
	}
	if _, err := secondsToTime(1e20); !pytypes.IsException(pytypes.OverflowError, err) {
		t.Errorf("huge err = %v", err)
	}
	if _, err := secondsToTime(-1e20); !pytypes.IsException(pytypes.OverflowError, err) {
		t.Errorf("-huge err = %v", err)
	}
}

// TestParseTimeTuple covers a nine-tuple, a struct_time and every rejection.
func TestParseTimeTuple(t *testing.T) {
	tuple := pytypes.Tuple{pytypes.Int(2020), pytypes.Int(1), pytypes.Int(2),
		pytypes.Int(3), pytypes.Int(4), pytypes.Int(5), pytypes.Int(3),
		pytypes.Int(2), pytypes.Int(0)}
	p, err := parseTimeTuple(tuple, "f")
	if err != nil || p.fields[0] != 2020 || p.hasSTM {
		t.Errorf("parse tuple = %+v, %v", p, err)
	}
	st := newStructTime([9]int{2020, 1, 2, 3, 4, 5, 3, 2, 0}, "UTC", 3600)
	p, err = parseTimeTuple(st, "f")
	if err != nil || !p.hasSTM || p.zone != pytypes.Object(pytypes.String("UTC")) ||
		p.gmtoff != pytypes.Object(pytypes.Int(3600)) {
		t.Errorf("parse struct_time = %+v, %v", p, err)
	}
	if _, err := parseTimeTuple(pytypes.Tuple{pytypes.Int(1)}, "f"); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("short tuple err = %v", err)
	}
	if _, err := parseTimeTuple(pytypes.String("x"), "f"); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("str err = %v", err)
	}
	bad := pytypes.Tuple{pytypes.Float(1), pytypes.Int(2), pytypes.Int(3),
		pytypes.Int(4), pytypes.Int(5), pytypes.Int(6), pytypes.Int(0),
		pytypes.Int(1), pytypes.Int(0)}
	if _, err := parseTimeTuple(bad, "f"); !pytypes.IsException(pytypes.TypeError, err) {
		t.Errorf("float element err = %v", err)
	}
}

// TestTimezoneVars checks the timezone globals for a fixed UTC zone.
func TestTimezoneVars(t *testing.T) {
	t.Setenv("TZ", "UTC")
	now := stdtime.Date(2020, 6, 1, 12, 0, 0, 0, stdtime.UTC)
	zone, alt, daylight, names := computeTimezoneVars(now)
	if zone != 0 || alt != 0 || daylight != 0 || names != [2]string{"UTC", "UTC"} {
		t.Errorf("UTC vars = %d %d %d %v", zone, alt, daylight, names)
	}
	t.Setenv("TZ", ":UTC")
	if localZone() == nil {
		t.Error("localZone returned nil")
	}
	t.Setenv("TZ", ":/no/such/zone")
	if localZone() == nil {
		t.Error("invalid TZ localZone returned nil")
	}
	t.Setenv("TZ", "UTC")
	refreshTimezoneVars()
	if v, _ := timeModule.Globals.Get("timezone"); v != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("timezone = %v, want 0", v)
	}
	if v, _ := timeModule.Globals.Get("daylight"); v != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("daylight = %v, want 0", v)
	}
}

// TestConvertFunctions covers gmtime, localtime, mktime, asctime, ctime and
// tzset including their argument errors.
func TestConvertFunctions(t *testing.T) {
	t.Setenv("TZ", "UTC")
	if obj, err := timeGmtime(nil, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("gmtime() error: %v", err)
	} else if st := obj.(*structTime); st.items[0] != pytypes.Object(pytypes.Int(2027)) &&
		st.items[0] == pytypes.None {
		t.Errorf("gmtime() = %v", obj)
	}
	if _, err := timeGmtime(nil, pytypes.Tuple{pytypes.Int(0)}, pytypes.StringDict{}); err != nil {
		t.Errorf("gmtime(0) error: %v", err)
	}
	if _, err := timeGmtime(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("gmtime(\"x\") succeeded")
	}
	if _, err := timeLocaltime(nil, pytypes.Tuple{pytypes.Int(0)}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "a", Value: pytypes.Int(1)})); err == nil {
		t.Error("localtime kw succeeded")
	}
	if obj, err := timeLocaltime(nil, pytypes.Tuple{pytypes.Int(0)}, pytypes.StringDict{}); err != nil {
		t.Errorf("localtime(0) error: %v", err)
	} else if st := obj.(*structTime); st.zone != pytypes.Object(pytypes.String("UTC")) {
		t.Errorf("localtime zone = %v", st.zone)
	}
	tup := pytypes.Tuple{pytypes.Int(2020), pytypes.Int(1), pytypes.Int(2),
		pytypes.Int(3), pytypes.Int(4), pytypes.Int(5), pytypes.Int(3),
		pytypes.Int(2), pytypes.Int(0)}
	if v, err := timeMktime(nil, pytypes.Tuple{tup}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.Float(1577934245)) {
		t.Errorf("mktime = %v, %v", v, err)
	}
	if _, err := timeMktime(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("mktime() succeeded")
	}
	if _, err := timeMktime(nil, pytypes.Tuple{tup}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("mktime kw succeeded")
	}
	if v, err := timeAsctime(nil, pytypes.Tuple{tup}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("Thu Jan  2 03:04:05 2020")) {
		t.Errorf("asctime = %v, %v", v, err)
	}
	if v, err := timeAsctime(nil, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("asctime() error: %v", err)
	} else if len(v.(pytypes.String)) < 20 {
		t.Errorf("asctime() = %q", v)
	}
	if _, err := timeAsctime(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("asctime(int) succeeded")
	}
	if _, err := timeAsctime(nil, pytypes.Tuple{tup, tup}, pytypes.StringDict{}); err == nil {
		t.Error("asctime(two args) succeeded")
	}
	if v, err := timeCtime(nil, pytypes.Tuple{pytypes.Int(0)}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("Thu Jan  1 00:00:00 1970")) {
		t.Errorf("ctime = %v, %v", v, err)
	}
	if _, err := timeCtime(nil, pytypes.Tuple{pytypes.Int(0), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("ctime two args succeeded")
	}
	mod := &pytypes.Module{Globals: pytypes.NewStringDict()}
	if v, err := timeTzset(mod, pytypes.Tuple{}, pytypes.StringDict{}); err != nil || v != pytypes.None {
		t.Errorf("tzset = %v, %v", v, err)
	}
	if _, ok := mod.Globals.Get("timezone"); !ok {
		t.Error("tzset did not set timezone on the module")
	}
	if _, err := timeTzset(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("tzset(1) succeeded")
	}
	if got := formatAsctime([9]int{2020, 1, 2, 3, 4, 5, 3, 2, 0}); got != "Thu Jan  2 03:04:05 2020" {
		t.Errorf("formatAsctime = %q", got)
	}
}

// TestStructTimeType covers construction, attributes, sequence operations,
// hashing, comparisons, arithmetic and the field descriptors.
func TestStructTimeType(t *testing.T) {
	st := newStructTime([9]int{2020, 1, 2, 3, 4, 5, 3, 2, 0}, "ZZ", 7)
	if st.Type() != structTimeType || structTimeType.Module != "time" {
		t.Error("structTime Type or module wrong")
	}
	if v, err := st.M__getattr__("tm_zone"); err != nil || v != pytypes.Object(pytypes.String("ZZ")) {
		t.Errorf("tm_zone = %v, %v", v, err)
	}
	if _, err := st.M__getattr__("nope"); !pytypes.IsException(pytypes.AttributeError, err) {
		t.Errorf("unknown attr err = %v", err)
	}
	if v, err := st.M__len__(); err != nil || v != pytypes.Object(pytypes.Int(9)) {
		t.Errorf("len = %v, %v", v, err)
	}
	if v, err := st.M__getitem__(pytypes.Int(0)); err != nil || v != pytypes.Object(pytypes.Int(2020)) {
		t.Errorf("getitem = %v, %v", v, err)
	}
	it, err := st.M__iter__()
	if err != nil {
		t.Fatalf("iter error: %v", err)
	}
	if _, err := pytypes.Next(it); err != nil {
		t.Errorf("iter next error: %v", err)
	}
	if v, err := st.M__contains__(pytypes.Int(2020)); err != nil || v != pytypes.True {
		t.Errorf("contains = %v, %v", v, err)
	}
	if v, err := st.M__contains__(pytypes.Int(9)); err != nil || v != pytypes.False {
		t.Errorf("contains 9 = %v, %v", v, err)
	}
	if v, err := st.M__repr__(); err != nil || v != pytypes.Object(pytypes.String(
		"time.struct_time(tm_year=2020, tm_mon=1, tm_mday=2, tm_hour=3, tm_min=4, tm_sec=5, tm_wday=3, tm_yday=2, tm_isdst=0)")) {
		t.Errorf("repr = %v, %v", v, err)
	}
	if v, err := st.M__str__(); err != nil || v == nil {
		t.Errorf("str = %v, %v", v, err)
	}
	h, err := st.M__hash__()
	if err != nil {
		t.Fatalf("hash error: %v", err)
	}
	th, _ := pytypes.Hash(st.items)
	if h != th {
		t.Errorf("hash = %v, want %v", h, th)
	}
	other := newStructTime([9]int{2020, 1, 2, 3, 4, 5, 3, 2, 0}, "ZZ", 7)
	for _, fn := range []func(pytypes.Object) (pytypes.Object, error){
		st.M__eq__, st.M__ne__, st.M__lt__, st.M__le__, st.M__gt__, st.M__ge__,
	} {
		if _, err := fn(other); err != nil {
			t.Errorf("compare error: %v", err)
		}
		if v, err := fn(pytypes.Int(1)); err != nil || v != pytypes.NotImplemented {
			t.Errorf("compare int = %v, %v", v, err)
		}
	}
	if v, err := st.M__add__(pytypes.Tuple{pytypes.Int(1)}); err != nil ||
		len(v.(pytypes.Tuple)) != 10 {
		t.Errorf("add = %v, %v", v, err)
	}
	if v, err := st.M__radd__(pytypes.Tuple{pytypes.Int(1)}); err != nil ||
		v.(pytypes.Tuple)[0] != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("radd = %v, %v", v, err)
	}
	if v, err := st.M__add__(pytypes.Int(1)); err != nil || v != pytypes.NotImplemented {
		t.Errorf("add int = %v, %v", v, err)
	}
	if v, err := st.M__radd__(pytypes.Int(1)); err != nil || v != pytypes.NotImplemented {
		t.Errorf("radd int = %v, %v", v, err)
	}
	if v, err := st.M__mul__(pytypes.Int(2)); err != nil || len(v.(pytypes.Tuple)) != 18 {
		t.Errorf("mul 2 = %v, %v", v, err)
	}
	if v, err := st.M__mul__(pytypes.Int(0)); err != nil || len(v.(pytypes.Tuple)) != 0 {
		t.Errorf("mul 0 = %v, %v", v, err)
	}
	if v, err := st.M__rmul__(pytypes.Int(1)); err != nil || len(v.(pytypes.Tuple)) != 9 {
		t.Errorf("rmul 1 = %v, %v", v, err)
	}
	if _, err := st.M__mul__(pytypes.String("x")); err == nil {
		t.Error("mul str succeeded")
	}
	if v, err := structTimeCount(st, pytypes.Tuple{pytypes.Int(2)}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("count = %v, %v", v, err)
	}
	if v, err := structTimeIndex(st, pytypes.Tuple{pytypes.Int(4)}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.Int(4)) {
		t.Errorf("index = %v, %v", v, err)
	}
	if _, err := structTimeIndex(st, pytypes.Tuple{pytypes.Int(99)}, pytypes.StringDict{}); !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("index missing err = %v", err)
	}
	if _, err := structTimeCount(st, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("count with no args succeeded")
	}
	if _, err := structTimeIndex(st, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("index with no args succeeded")
	}
	if _, err := structTimeCount(pytypes.Int(1), pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("count wrong receiver succeeded")
	}
	if _, err := structTimeIndex(pytypes.Int(1), pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("index wrong receiver succeeded")
	}
}

// TestStructTimeConstructorAndFields covers structTimeNew's keyword, dict and
// sequence-length rules and the structField descriptor.
func TestStructTimeConstructorAndFields(t *testing.T) {
	base := pytypes.Tuple{pytypes.Int(1), pytypes.Int(2), pytypes.Int(3),
		pytypes.Int(4), pytypes.Int(5), pytypes.Int(6), pytypes.Int(0),
		pytypes.Int(1), pytypes.Int(0)}
	obj, err := structTimeNew(structTimeType, pytypes.Tuple{base}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("structTimeNew: %v", err)
	}
	if st := obj.(*structTime); st.zone != pytypes.None || st.gmtoff != pytypes.None {
		t.Errorf("default zone/gmtoff = %v, %v", st.zone, st.gmtoff)
	}
	if _, err := structTimeNew(structTimeType, pytypes.Tuple{base, pytypes.NewStringDict()}, pytypes.StringDict{}); err != nil {
		t.Errorf("second dict arg error: %v", err)
	}
	if _, err := structTimeNew(structTimeType, pytypes.Tuple{base, pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("non-dict second arg succeeded")
	}
	if _, err := structTimeNew(structTimeType, pytypes.Tuple{base, base, base}, pytypes.StringDict{}); err == nil {
		t.Error("three args succeeded")
	}
	if _, err := structTimeNew(structTimeType, pytypes.Tuple{}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "sequence", Value: base})); err != nil {
		t.Errorf("keyword sequence error: %v", err)
	}
	if _, err := structTimeNew(structTimeType, pytypes.Tuple{}, pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("unknown keyword succeeded")
	}
	if _, err := structTimeNew(structTimeType, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("missing sequence succeeded")
	}
	if _, err := structTimeNew(structTimeType, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("int sequence succeeded")
	}
	eleven := append(base.Copy(), pytypes.String("ZZ"), pytypes.Int(7))
	obj, err = structTimeNew(structTimeType, pytypes.Tuple{eleven}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("11-seq error: %v", err)
	}
	if st := obj.(*structTime); st.zone != pytypes.Object(pytypes.String("ZZ")) ||
		st.gmtoff != pytypes.Object(pytypes.Int(7)) {
		t.Errorf("11-seq zone/gmtoff = %v, %v", st.zone, st.gmtoff)
	}
	field := newStructField("tm_year", 0)
	if field.Type() != structFieldType {
		t.Error("structField Type wrong")
	}
	if _, ok := field.GetDict().Get("__doc__"); !ok {
		t.Error("field dict missing __doc__")
	}
	if got, err := field.M__get__(nil, structTimeType); err != nil || got != pytypes.Object(field) {
		t.Errorf("class get = %v, %v", got, err)
	}
	st := obj.(*structTime)
	if got, err := field.M__get__(st, structTimeType); err != nil || got != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("instance get = %v, %v", got, err)
	}
	if _, err := field.M__get__(pytypes.Int(1), structTimeType); err == nil {
		t.Error("field get on int succeeded")
	}
	if rep, err := field.M__repr__(); err != nil || rep != pytypes.Object(pytypes.String("<member 'tm_year' of 'time.struct_time' objects>")) {
		t.Errorf("field repr = %v, %v", rep, err)
	}
	if pytypes.GetModuleImpl("time") != timeModule || timeModule.Info.Name != "time" {
		t.Error("time module registration wrong")
	}
}
