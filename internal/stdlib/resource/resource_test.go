// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package resource

import (
	"syscall"
	"testing"

	"github.com/go-python/gpython/internal/pystructseq"
	"github.com/go-python/gpython/internal/pytypes"
)

// TestResourceModule exercises rlimits, rusage, prlimit and argument checks.
func TestResourceModule(t *testing.T) {
	if pytypes.GetModuleImpl("resource") == nil {
		t.Fatal("resource module not registered")
	}
	if got, err := getpagesize(nil, nil); err != nil || got.(pytypes.Int) <= 0 {
		t.Errorf("getpagesize() = %v, %v", got, err)
	}
	lim, err := getrlimit(nil, pytypes.Tuple{pytypes.Int(resourceConstants["RLIMIT_NOFILE"])})
	if err != nil {
		t.Fatalf("getrlimit(NOFILE): %v", err)
	}
	if len(lim.(pytypes.Tuple)) != 2 {
		t.Errorf("getrlimit = %v; want 2-tuple", lim)
	}
	parsed, err := parseLimits(pytypes.Tuple{pytypes.Int(64), pytypes.Int(128)})
	if err != nil || parsed.Cur != 64 || parsed.Max != 128 {
		t.Errorf("parseLimits = %+v, %v", parsed, err)
	}
	parsed, err = parseLimits(pytypes.Tuple{pytypes.Int(-1), pytypes.Int(-1)})
	if err != nil || parsed.Cur == 0 || parsed.Max == 0 {
		t.Errorf("parseLimits(-1) = %+v, %v", parsed, err)
	}
	if _, err := parseLimits(pytypes.Tuple{pytypes.Int(64)}); err == nil {
		t.Error("parseLimits(short) accepted")
	}
	if _, err := parseLimits(pytypes.Int(64)); err == nil {
		t.Error("parseLimits(int) accepted")
	}
	if _, err := uintArg("x", pytypes.Int(-5)); err == nil {
		t.Error("uintArg(-5) accepted")
	}
	if _, err := uintArg("x", pytypes.String("s")); err == nil {
		t.Error("uintArg(str) accepted")
	}
	if _, err := intArg("x", pytypes.String("s")); err == nil {
		t.Error("intArg(str) accepted")
	}
	if err := checkCount("x", nil, 0); err != nil {
		t.Errorf("checkCount(0) = %v", err)
	}
	if err := checkCount("x", pytypes.Tuple{pytypes.Int(1)}, 0); err == nil {
		t.Error("checkCount accepted an argument")
	}
	ru, err := getrusage(nil, pytypes.Tuple{pytypes.Int(resourceConstants["RUSAGE_SELF"])})
	if err != nil {
		t.Fatalf("getrusage: %v", err)
	}
	if n, err := ru.(*pystructseq.Object).M__len__(); err != nil || n != pytypes.Object(pytypes.Int(16)) {
		t.Errorf("getrusage len = %v, %v; want 16", n, err)
	}
	if v, err := pytypes.GetAttrString(ru, "ru_maxrss"); err != nil || v.(pytypes.Int) <= 0 {
		t.Errorf("ru_maxrss = %v, %v", v, err)
	}
	if _, err := getrusage(nil, pytypes.Tuple{pytypes.Int(9999)}); err == nil {
		t.Error("getrusage(bad) accepted")
	}
	if _, err := setrlimit(nil, pytypes.Tuple{pytypes.Int(9999),
		pytypes.Tuple{pytypes.Int(1), pytypes.Int(1)}}); err == nil {
		t.Error("setrlimit(bad) accepted")
	}
	if _, err := prlimit(nil, pytypes.Tuple{pytypes.Int(0),
		pytypes.Int(resourceConstants["RLIMIT_NOFILE"])}); err != nil {
		t.Errorf("prlimit(0, NOFILE) = %v", err)
	}
	if _, err := getrlimit(nil, pytypes.Tuple{pytypes.Int(9999)}); err == nil {
		t.Error("getrlimit(bad) accepted")
	}
	if v, ok := rlimitValue(^uint64(0)).(*pytypes.BigInt); !ok || v == nil {
		t.Errorf("rlimitValue(inf) = %v", rlimitValue(^uint64(0)))
	}
	if tv := timevalSeconds(syscall.Timeval{Sec: 1, Usec: 500000}); tv != pytypes.Float(1.5) {
		t.Errorf("timevalSeconds = %v", tv)
	}
}
