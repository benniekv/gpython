// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCarriedCaseFixMatches checks that computing the case-fix table from the
// vendored Unicode 17.0.0 UCD reproduces the carried Lib/re/_casefix.py
// byte-for-byte.
func TestCarriedCaseFixMatches(t *testing.T) {
	db, err := loadUCD("testdata/ucd")
	if err != nil {
		t.Fatalf("loadUCD failed: %v", err)
	}
	mapping, bad, err := computeExtraCases(db)
	if err != nil {
		t.Fatalf("computeExtraCases failed: %v", err)
	}
	if len(bad) != 0 {
		t.Fatalf("unexpected bad code points: %v", bad)
	}
	if len(mapping) != 50 {
		t.Errorf("len(mapping) = %d, want 50", len(mapping))
	}
	got := makePy(db, mapping)
	want, err := os.ReadFile(filepath.Join("..", "..", "Lib", "re", "_casefix.py"))
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if got != string(want) {
		t.Fatalf("makePy differs from Lib/re/_casefix.py (got %d bytes, want %d)", len(got), len(want))
	}
}

// TestMakeGoDeterministic checks the Go table is deterministic, gofmt-clean
// and carries the expected entries.
func TestMakeGoDeterministic(t *testing.T) {
	db, err := loadUCD("testdata/ucd")
	if err != nil {
		t.Fatalf("loadUCD failed: %v", err)
	}
	mapping, bad, err := computeExtraCases(db)
	if err != nil || len(bad) != 0 {
		t.Fatalf("computeExtraCases failed: %v bad=%v", err, bad)
	}
	first, err := makeGo(mapping, "sre")
	if err != nil {
		t.Fatalf("makeGo failed: %v", err)
	}
	second, err := makeGo(mapping, "sre")
	if err != nil {
		t.Fatalf("makeGo second call failed: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("makeGo is not deterministic")
	}
	text := string(first)
	for _, want := range []string{
		"package sre",
		"const CaseFixUnicodeVersion = \"17.0.0\"",
		"0x0069: {0x0131}",
		"0x0345: {0x03b9, 0x1fbe}",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("makeGo output missing %q", want)
		}
	}
}

// writeSyntheticUCD writes a tiny UCD directory with three characters that
// share the same uppercase, two of them above 0xFFFF, to exercise rejection.
func writeSyntheticUCD(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	// Field layout: code;name;gc;ccc;bidi;decomp;dec;digit;num;mirrored;
	// old;comment;upper;lower;title
	data := strings.Join([]string{
		"E0001;TEST UPPER ONE;Lu;0;L;;;;;N;;;;;E0002;",
		"E0002;TEST LOWER TWO;Ll;0;L;;;;;N;;;E0001;;E0001",
		"E0003;TEST LOWER THREE;Ll;0;L;;;;;N;;;E0001;;E0001",
	}, "\n") + "\n"
	if err := os.WriteFile(filepath.Join(dir, "UnicodeData.txt"), []byte(data), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "SpecialCasing.txt"), nil, 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	return dir
}

// TestAboveFFFFRejected checks that a case-folding equivalence above 0xFFFF
// is reported and rejected, mirroring generate_re_casefix.py's exit 1 path.
func TestAboveFFFFRejected(t *testing.T) {
	db, err := loadUCD(writeSyntheticUCD(t))
	if err != nil {
		t.Fatalf("loadUCD failed: %v", err)
	}
	_, bad, err := computeExtraCases(db)
	if err != nil {
		t.Fatalf("computeExtraCases failed: %v", err)
	}
	if len(bad) == 0 {
		t.Fatal("computeExtraCases did not report the >0xFFFF case")
	}
	msg := formatBadCases(db, bad)
	if !strings.Contains(msg, "Case-insensitive matching may not work correctly") {
		t.Errorf("bad-case message = %q", msg)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-data", writeSyntheticUCD(t)}, &stdout, &stderr); code != 1 {
		t.Errorf("run on bad UCD = %d, want 1", code)
	}
}

// TestRunCheckAndWrite exercises writing, current check, stale check and
// missing input exit codes.
func TestRunCheckAndWrite(t *testing.T) {
	dir := t.TempDir()
	pyOut := filepath.Join(dir, "casefix.py")
	goOut := filepath.Join(dir, "casefix_gen.go")
	data := "testdata/ucd"
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-data", data, "-out", pyOut, "-go-out", goOut}, &stdout, &stderr); code != 0 {
		t.Fatalf("write run = %d, stderr %s", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-data", data, "-out", pyOut, "-go-out", goOut, "-check"}, &stdout, &stderr); code != 0 {
		t.Fatalf("check current = %d, stderr %s", code, stderr.String())
	}
	if err := os.WriteFile(pyOut, []byte("stale\n"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-data", data, "-out", pyOut, "-go-out", goOut, "-check"}, &stdout, &stderr); code != 1 {
		t.Errorf("check stale = %d, want 1", code)
	}
	if code := run([]string{"-data", filepath.Join(dir, "missing")}, &stdout, &stderr); code != 1 {
		t.Errorf("missing data = %d, want 1", code)
	}
	if code := run([]string{"extra"}, &stdout, &stderr); code != 2 {
		t.Errorf("extra arg = %d, want 2", code)
	}
}

// TestCommittedFilesCurrent checks the carried Python module and committed Go
// table are current.
func TestCommittedFilesCurrent(t *testing.T) {
	root := filepath.Join("..", "..")
	var stdout, stderr bytes.Buffer
	if code := run([]string{
		"-data", "testdata/ucd",
		"-out", filepath.Join(root, "Lib", "re", "_casefix.py"),
		"-go-out", filepath.Join(root, "internal", "stdlib", "sre", "casefix_gen.go"),
		"-check",
	}, &stdout, &stderr); code != 0 {
		t.Fatalf("committed check = %d, stderr %s", code, stderr.String())
	}
}
