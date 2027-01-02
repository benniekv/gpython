// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syslog

import (
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestSyslog covers masks, openlog, setlogmask and argument validation.
func TestSyslog(t *testing.T) {
	if pytypes.GetModuleImpl("syslog") == nil {
		t.Fatal("syslog module not registered")
	}
	mask, err := syslogLogMask(nil, pytypes.Tuple{pytypes.Int(syslogConstants["LOG_ERR"])})
	if err != nil || mask != pytypes.Object(pytypes.Int(1<<3)) {
		t.Errorf("LOG_MASK(ERR) = %v, %v", mask, err)
	}
	upto, err := syslogLogUpto(nil, pytypes.Tuple{pytypes.Int(syslogConstants["LOG_WARNING"])})
	if err != nil || upto != pytypes.Object(pytypes.Int(31)) {
		t.Errorf("LOG_UPTO(WARNING) = %v, %v", upto, err)
	}
	if _, err := syslogLogMask(nil, pytypes.Tuple{pytypes.String("x")}); err == nil {
		t.Error("LOG_MASK(str) accepted")
	}
	if _, err := syslogLogUpto(nil, pytypes.Tuple{}); err == nil {
		t.Error("LOG_UPTO() accepted")
	}
	old, err := syslogSetlogmask(nil, pytypes.Tuple{pytypes.Int(15)})
	if err != nil {
		t.Fatalf("setlogmask: %v", err)
	}
	if _, err := syslogSetlogmask(nil, pytypes.Tuple{old}); err != nil {
		t.Errorf("setlogmask restore: %v", err)
	}
	if _, err := syslogSetlogmask(nil, pytypes.Tuple{pytypes.String("x")}); err == nil {
		t.Error("setlogmask(str) accepted")
	}
	if _, err := syslogOpenlog(nil, pytypes.Tuple{pytypes.String("gpy63"), pytypes.Int(1), pytypes.Int(8)}); err != nil {
		t.Errorf("openlog: %v", err)
	}
	if _, err := syslogOpenlog(nil, pytypes.Tuple{pytypes.Int(1)}); err == nil {
		t.Error("openlog(int ident) accepted")
	}
	if _, err := syslogOpenlog(nil, pytypes.Tuple{pytypes.String("x"), pytypes.String("bad")}); err == nil {
		t.Error("openlog(str option) accepted")
	}
	if _, err := syslogSyslog(nil, pytypes.Tuple{}); err == nil {
		t.Error("syslog() accepted")
	}
	if _, err := syslogSyslog(nil, pytypes.Tuple{pytypes.String("bad priority"), pytypes.String("m")}); err == nil {
		t.Error("syslog(str priority, str) accepted")
	}
	if _, err := syslogSyslog(nil, pytypes.Tuple{pytypes.Int(6), pytypes.String("probe")}); err != nil {
		t.Errorf("syslog: %v", err)
	}
	if _, err := syslogSyslog(nil, pytypes.Tuple{pytypes.Int(6), pytypes.Int(1)}); err == nil {
		t.Error("syslog(int message) accepted")
	}
	if _, err := syslogCloselog(nil, nil); err != nil {
		t.Errorf("closelog: %v", err)
	}
	if syslogConstants["LOG_WARNING"] != 4 || syslogConstants["LOG_PID"] != 1 {
		t.Errorf("syslog constants = %v", syslogConstants)
	}
}
