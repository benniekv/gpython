// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestSnapshotPinned checks the vendored WHATWG snapshot has the recorded
// sha256 and size.
func TestSnapshotPinned(t *testing.T) {
	data, err := os.ReadFile("testdata/entities.json")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if len(data) != 145897 {
		t.Errorf("snapshot size = %d, want 145897", len(data))
	}
	sum := sha256.Sum256(data)
	const want = "d741d877ac77c4194c4ad526b5b4a19aef8dfe411ab840a466891cdbb9f362e6"
	if got := hex.EncodeToString(sum[:]); got != want {
		t.Errorf("snapshot sha256 = %s, want %s", got, want)
	}
}

// TestRenderMatchesCarried checks that the section rendered from the pinned
// snapshot is byte-identical to the carried Lib/html/entities.py section.
func TestRenderMatchesCarried(t *testing.T) {
	e, err := loadEntitiesJSON("testdata/entities.json")
	if err != nil {
		t.Fatalf("loadEntitiesJSON failed: %v", err)
	}
	if len(e) != 2231 {
		t.Errorf("entity count = %d, want 2231", len(e))
	}
	content, err := os.ReadFile(filepath.Join("..", "..", "Lib", "html", "entities.py"))
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	got, err := extractSection(string(content))
	if err != nil {
		t.Fatalf("extractSection failed: %v", err)
	}
	want := renderSection(e)
	if got != want {
		t.Fatalf("carried section differs from rendered section (got %d bytes, want %d)", len(got), len(want))
	}
	old, err := parseEntitiesFromPy(string(content))
	if err != nil {
		t.Fatalf("parseEntitiesFromPy failed: %v", err)
	}
	if len(old) != len(e) {
		t.Fatalf("parsed %d carried entities, want %d", len(old), len(e))
	}
}

// TestOrderAndEscaping checks the stable case-insensitive ordering and the
// Python ascii escaping of quotes, backslashes and non-ASCII characters.
func TestOrderAndEscaping(t *testing.T) {
	e := entities{
		"aacute":   "\u00e1",
		"Aacute":   "\u00c1",
		"apos;":    "'",
		"bsol;":    "\\",
		"amp":      "&",
		"quot":     "\"",
		"NewLine;": "\n",
		"ny":       "\u00e9",
		"big":      "\U0001d504",
	}
	keys := sortedKeys(e)
	wantOrder := []string{"Aacute", "aacute", "amp", "apos;", "big", "bsol;", "NewLine;", "ny", "quot"}
	for i := range wantOrder {
		if keys[i] != wantOrder[i] {
			t.Fatalf("sortedKeys = %v, want %v", keys, wantOrder)
		}
	}
	cases := []struct{ in, want string }{
		{"'", `"'"`},
		{`\`, `'\\'`},
		{"\u00e1", `'\xe1'`},
		{"\u0102", `'\u0102'`},
		{"\U0001d504", `'\U0001d504'`},
		{"\n", `'\n'`},
		{"&", `'&'`},
	}
	for _, c := range cases {
		if got := pyAscii(c.in); got != c.want {
			t.Errorf("pyAscii(%q) = %s, want %s", c.in, got, c.want)
		}
	}
	lit, err := parsePyString(pyAscii("\U0001d504"))
	if err != nil || lit != "\U0001d504" {
		t.Errorf("parsePyString round trip = %q, %v", lit, err)
	}
}

// TestCompareEntities checks the diff reports added, removed and changed.
func TestCompareEntities(t *testing.T) {
	old := entities{"a": "x", "b": "y"}
	new := entities{"a": "z", "c": "w"}
	diff := compareEntities(old, new)
	for _, want := range []string{"1 entitie(s) have been added", "'c': 'w'", "1 entitie(s) have been removed", "'b': 'y'", "1 entitie(s) have been modified", "'a': 'x' -> 'z'"} {
		if !strings.Contains(diff, want) {
			t.Errorf("diff missing %q:\n%s", want, diff)
		}
	}
}

// TestRunModes exercises check current, check stale, create, patch on a temp
// file and error exit codes.
func TestRunModes(t *testing.T) {
	dir := t.TempDir()
	snap := filepath.Join("testdata", "entities.json")
	// Build a file with the marker plus a small old section and a tail.
	file := filepath.Join(dir, "entities.py")
	oldContent := "before\n# HTML5 named character references\n# old\nhtml5 = {\n    'a': 'x',\n}\n\nafter\n"
	if err := os.WriteFile(file, []byte(oldContent), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-json", snap, "-file", file, "-check"}, &stdout, &stderr); code != 1 {
		t.Fatalf("stale check = %d, want 1", code)
	}
	if !strings.Contains(stdout.String(), "entitie(s)") {
		t.Errorf("stale check output = %q", stdout.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-json", snap, "-file", file, "-patch"}, &stdout, &stderr); code != 0 {
		t.Fatalf("patch = %d, stderr %s", code, stderr.String())
	}
	patched, err := os.ReadFile(file)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if !strings.HasPrefix(string(patched), "before\n") || !strings.HasSuffix(string(patched), "}\n\nafter\n") {
		t.Error("patch did not preserve the surrounding file content")
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-json", snap, "-file", file, "-check"}, &stdout, &stderr); code != 0 {
		t.Fatalf("current check after patch = %d, stderr %s", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-json", snap, "-create"}, &stdout, &stderr); code != 0 {
		t.Fatalf("create = %d, stderr %s", code, stderr.String())
	}
	if !strings.HasPrefix(stdout.String(), html5SectionStart+"\n") {
		t.Error("create output does not start with the marker line")
	}
	if code := run([]string{"-json", filepath.Join(dir, "missing")}, &stdout, &stderr); code != 1 {
		t.Errorf("missing json = %d, want 1", code)
	}
	if code := run([]string{"extra"}, &stdout, &stderr); code != 2 {
		t.Errorf("extra arg = %d, want 2", code)
	}
	if code := run([]string{"-check", "-create"}, &stdout, &stderr); code != 2 {
		t.Errorf("conflicting modes = %d, want 2", code)
	}
}

// TestCommittedCheck checks the carried Lib/html/entities.py is current
// against the vendored snapshot.
func TestCommittedCheck(t *testing.T) {
	root := filepath.Join("..", "..")
	var stdout, stderr bytes.Buffer
	if code := run([]string{
		"-json", "testdata/entities.json",
		"-file", filepath.Join(root, "Lib", "html", "entities.py"),
		"-check",
	}, &stdout, &stderr); code != 0 {
		t.Fatalf("committed check = %d, stderr %s", code, stderr.String())
	}
}
