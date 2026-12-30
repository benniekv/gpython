// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoadCarriedConstants checks the parsed carried Lib/re/_constants.py:
// MAGIC, opcode ordering, the two deleted parser-only opcodes and the flags.
func TestLoadCarriedConstants(t *testing.T) {
	data, err := loadSREConstants(filepath.Join("..", "..", "Lib", "re", "_constants.py"))
	if err != nil {
		t.Fatalf("loadSREConstants failed: %v", err)
	}
	if data.Magic != 20230612 {
		t.Errorf("Magic = %d, want 20230612", data.Magic)
	}
	if len(data.Opcodes) != 43 {
		t.Errorf("len(Opcodes) = %d, want 43", len(data.Opcodes))
	}
	if data.Opcodes[0] != "FAILURE" || data.Opcodes[1] != "SUCCESS" {
		t.Errorf("first opcodes = %q, %q, want FAILURE, SUCCESS", data.Opcodes[0], data.Opcodes[1])
	}
	if data.Opcodes[len(data.Opcodes)-1] != "RANGE_UNI_IGNORE" {
		t.Errorf("last opcode = %q, want RANGE_UNI_IGNORE (MIN_REPEAT/MAX_REPEAT deleted)", data.Opcodes[len(data.Opcodes)-1])
	}
	if len(data.Atcodes) != 12 {
		t.Errorf("len(Atcodes) = %d, want 12", len(data.Atcodes))
	}
	if len(data.Chcodes) != 18 {
		t.Errorf("len(Chcodes) = %d, want 18", len(data.Chcodes))
	}
	if len(data.Flags) != 8 {
		t.Errorf("len(Flags) = %d, want 8", len(data.Flags))
	}
	if len(data.Infos) != 3 {
		t.Errorf("len(Infos) = %d, want 3", len(data.Infos))
	}
	if data.Flags[0].Name != "SRE_FLAG_IGNORECASE" || data.Flags[0].Value != 2 {
		t.Errorf("first flag = %+v", data.Flags[0])
	}
}

// TestParseErrors checks missing MAGIC and malformed _makecodes are rejected.
func TestParseErrors(t *testing.T) {
	bad := []string{
		"OPCODES = _makecodes('A')\nATCODES = _makecodes('B')\nCHCODES = _makecodes('C')\n",
		"MAGIC = 1\nATCODES = _makecodes('B')\nCHCODES = _makecodes('C')\n",
		"MAGIC = 1\nOPCODES = _makecodes('A'\nATCODES = _makecodes('B')\nCHCODES = _makecodes('C')\n",
		"MAGIC = 1\nOPCODES = _makecodes(123)\nATCODES = _makecodes('B')\nCHCODES = _makecodes('C')\n",
	}
	for i, src := range bad {
		if _, err := parseSREConstants(src, "bad"); err == nil {
			t.Errorf("case %d: parseSREConstants accepted invalid input", i)
		}
	}
}

// TestMakeGoDeterministicFormatted checks deterministic gofmt-clean emission
// and the contiguous opcode ids in the generated constants.
func TestMakeGoDeterministicFormatted(t *testing.T) {
	data, err := loadSREConstants(filepath.Join("..", "..", "Lib", "re", "_constants.py"))
	if err != nil {
		t.Fatalf("loadSREConstants failed: %v", err)
	}
	first, err := makeGo(data, "sre")
	if err != nil {
		t.Fatalf("makeGo failed: %v", err)
	}
	second, err := makeGo(data, "sre")
	if err != nil {
		t.Fatalf("makeGo second call failed: %v", err)
	}
	if !bytes.Equal(first, second) {
		t.Fatal("makeGo is not deterministic")
	}
	formatted, err := format.Source(first)
	if err != nil {
		t.Fatalf("makeGo output does not parse: %v", err)
	}
	if !bytes.Equal(first, formatted) {
		t.Fatal("makeGo output is not gofmt clean")
	}
	text := string(first)
	for _, want := range []string{
		"package sre",
		"const SREMagic = 20230612",
		"SREOpFailure",
		"SREOpSuccess",
		"SREOpRangeUniIgnore",
		"const SREOpcodeCount = 43",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("makeGo output missing %q", want)
		}
	}
}

// TestRunRegenerateAndCheck exercises -out writing, current check and stale
// check exit codes.
func TestRunRegenerateAndCheck(t *testing.T) {
	dir := t.TempDir()
	in := filepath.Join("..", "..", "Lib", "re", "_constants.py")
	out := filepath.Join(dir, "constants_gen.go")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-in", in, "-out", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("write run = %d, stderr %s", code, stderr.String())
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-in", in, "-out", out, "-check"}, &stdout, &stderr); code != 0 {
		t.Fatalf("check current = %d, stderr %s", code, stderr.String())
	}
	if err := os.WriteFile(out, []byte("package sre\n"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	stdout.Reset()
	stderr.Reset()
	if code := run([]string{"-in", in, "-out", out, "-check"}, &stdout, &stderr); code != 1 {
		t.Fatalf("check stale = %d, want 1", code)
	}
	if code := run([]string{"-in", filepath.Join(dir, "missing")}, &stdout, &stderr); code != 1 {
		t.Errorf("missing input = %d, want 1", code)
	}
	if code := run([]string{"extra"}, &stdout, &stderr); code != 2 {
		t.Errorf("extra arg = %d, want 2", code)
	}
}

// TestCommittedFileCurrent checks the committed Go table matches a fresh
// generation from the carried Lib/re/_constants.py.
func TestCommittedFileCurrent(t *testing.T) {
	root := filepath.Join("..", "..")
	var stdout, stderr bytes.Buffer
	if code := run([]string{
		"-in", filepath.Join(root, "Lib", "re", "_constants.py"),
		"-out", filepath.Join(root, "internal", "stdlib", "sre", "constants_gen.go"),
		"-check",
	}, &stdout, &stderr); code != 0 {
		t.Fatalf("committed check = %d, stderr %s", code, stderr.String())
	}
}
