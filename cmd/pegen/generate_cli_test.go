// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateStdoutReproducesCommittedMetagrammar runs pegen generate on the
// carried metagrammar with the flags of the go:generate entry and writes to
// stdout; the output must equal the committed metagrammar_gen.go byte for
// byte.
func TestGenerateStdoutReproducesCommittedMetagrammar(t *testing.T) {
	want, err := os.ReadFile("../../internal/pegen/metagrammar_gen.go")
	if err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{
		"generate", "-pkg", "pegen", "-memo-all",
		"../../Grammar/metagrammar.gram",
	}, &out, &errOut)
	if code != 0 {
		t.Fatalf("run(generate) exit %d, stderr: %s", code, errOut.String())
	}
	if !bytes.Equal(out.Bytes(), want) {
		t.Fatalf("generate stdout differs from the committed metagrammar_gen.go: %d bytes vs %d bytes", out.Len(), len(want))
	}
}

// TestGenerateOutputFile checks that -o writes the file and prints nothing to
// stdout, and that the file matches the stdout form.
func TestGenerateOutputFile(t *testing.T) {
	dir := t.TempDir()
	grammar := filepath.Join(dir, "small.gram")
	if err := os.WriteFile(grammar, []byte("start: NAME NUMBER\n"), 0644); err != nil {
		t.Fatal(err)
	}
	outFile := filepath.Join(dir, "parser_gen.go")
	var out, errOut bytes.Buffer
	code := run([]string{"generate", "-pkg", "main", "-concurrency", "off", "-o", outFile, grammar}, &out, &errOut)
	if code != 0 {
		t.Fatalf("run(generate -o) exit %d, stderr: %s", code, errOut.String())
	}
	if out.Len() != 0 {
		t.Errorf("-o also wrote %d bytes to stdout", out.Len())
	}
	written, err := os.ReadFile(outFile)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parser.ParseFile(token.NewFileSet(), outFile, written, parser.ParseComments); err != nil {
		t.Fatalf("written file does not parse as Go: %v", err)
	}
	if !bytes.Contains(written, []byte("func (p *PegParser) parseStart()")) {
		t.Error("written file lacks the start rule method")
	}
	// The default concurrency mode (ab) adds ParseParallel.
	out.Reset()
	errOut.Reset()
	code = run([]string{"generate", "-pkg", "main", grammar}, &out, &errOut)
	if code != 0 {
		t.Fatalf("run(generate default) exit %d, stderr: %s", code, errOut.String())
	}
	if !bytes.Contains(out.Bytes(), []byte("func ParseParallel(")) {
		t.Error("default concurrency mode did not emit ParseParallel")
	}
	if !bytes.Contains(out.Bytes(), []byte("func pegenParseStream(")) {
		t.Error("default concurrency mode did not emit the pipeline")
	}
}

// TestGenerateSkipActionsAndFlags checks -skip-actions, -concurrency and the
// flag=value forms.
func TestGenerateSkipActionsAndFlags(t *testing.T) {
	dir := t.TempDir()
	grammar := filepath.Join(dir, "act.gram")
	if err := os.WriteFile(grammar, []byte("start: NAME { f ( x ) }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	code := run([]string{"generate", "-pkg=main", "-skip-actions", "-concurrency=a", "-o=" + filepath.Join(dir, "gen.go"), grammar}, &out, &errOut)
	if code != 0 {
		t.Fatalf("run exit %d, stderr: %s", code, errOut.String())
	}
	data, err := os.ReadFile(filepath.Join(dir, "gen.go"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "actionStart0") {
		t.Error("-skip-actions emitted an action call")
	}
	if !strings.Contains(string(data), "func ParseParallel(") {
		t.Error("-concurrency=a did not emit ParseParallel")
	}
	if strings.Contains(string(data), "func pegenParseStream(") {
		t.Error("-concurrency=a emitted the pipeline")
	}
}

// TestGenerateUsageErrors checks the exit codes for bad generate arguments.
func TestGenerateUsageErrors(t *testing.T) {
	dir := t.TempDir()
	grammar := filepath.Join(dir, "g.gram")
	if err := os.WriteFile(grammar, []byte("start: NAME\n"), 0644); err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		args []string
		want int
	}{
		{"no grammar", []string{"generate"}, 2},
		{"too many positionals", []string{"generate", grammar, grammar, grammar}, 2},
		{"unknown flag", []string{"generate", "-bogus", grammar}, 2},
		{"missing flag value", []string{"generate", "-pkg"}, 2},
		{"missing concurrency value", []string{"generate", "-concurrency"}, 2},
		{"bad concurrency", []string{"generate", "-concurrency", "nope", grammar}, 1},
		{"missing file", []string{"generate", filepath.Join(dir, "absent.gram")}, 1},
		{"malformed grammar", []string{"generate", filepath.Join(dir, "bad.gram")}, 1},
		{"missing tokens file", []string{"generate", grammar, filepath.Join(dir, "absent.tokens")}, 1},
		{"dangling token reference", []string{"generate", filepath.Join(dir, "dangling.gram"), filepath.Join(dir, "tokens.txt")}, 1},
	}
	if err := os.WriteFile(filepath.Join(dir, "bad.gram"), []byte("start:\n    | a\n    |\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "tokens.txt"), []byte("NAME\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "dangling.gram"), []byte("start: NAME NUMBER\n"), 0644); err != nil {
		t.Fatal(err)
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if code := run(tc.args, &out, &errOut); code != tc.want {
				t.Errorf("run(%v) exit %d, want %d (stderr %q)", tc.args, code, tc.want, errOut.String())
			}
			if tc.want != 0 && errOut.Len() == 0 {
				t.Errorf("run(%v) wrote no stderr", tc.args)
			}
		})
	}
}

// TestGenerateTokensArgument checks that a Tokens file is validated and used
// by the generate subcommand.
func TestGenerateTokensArgument(t *testing.T) {
	dir := t.TempDir()
	grammar := filepath.Join(dir, "g.gram")
	tokens := filepath.Join(dir, "Tokens")
	if err := os.WriteFile(grammar, []byte("start: NUMBER\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tokens, []byte("NUMBER\n"), 0644); err != nil {
		t.Fatal(err)
	}
	var out, errOut bytes.Buffer
	if code := run([]string{"generate", "-pkg", "main", "-skip-actions", grammar, tokens}, &out, &errOut); code != 0 {
		t.Fatalf("run exit %d, stderr: %s", code, errOut.String())
	}
	if !strings.Contains(out.String(), `p.ExpectKind("NUMBER")`) {
		t.Error("generated parser does not match the NUMBER token")
	}
}

// TestCAndPythonBackendsReported checks that the c and python subcommands
// still exit 1 with a pointer to the Go backend.
func TestCAndPythonBackendsReported(t *testing.T) {
	for _, cmd := range []string{"c", "python"} {
		var out, errOut bytes.Buffer
		if code := run([]string{cmd}, &out, &errOut); code != 1 {
			t.Errorf("run(%q) exit %d, want 1", cmd, code)
		}
		if !strings.Contains(errOut.String(), "generate") {
			t.Errorf("run(%q) stderr %q does not point at generate", cmd, errOut.String())
		}
	}
}
