// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pycodec"
)

// encodingTestRestoreMode restores pycodec's cached UTF-8 mode after a test.
func encodingTestRestoreMode(t *testing.T) {
	t.Helper()
	was := pycodec.UTF8Mode()
	t.Cleanup(func() { pycodec.SetUTF8Mode(was) })
}

// TestXOptionList checks the flag.Value wrapper appends every -X value and
// joins them for flag.Usage without rejecting unknown options.
func TestXOptionList(t *testing.T) {
	var list xOptionList
	if got := list.String(); got != "" {
		t.Errorf("empty xOptionList.String() = %q, want empty", got)
	}
	if err := list.Set("utf8"); err != nil {
		t.Fatalf("Set(utf8) failed: %v", err)
	}
	if err := list.Set("bogus"); err != nil {
		t.Fatalf("Set(bogus) failed: %v", err)
	}
	if got := list.String(); got != "utf8,bogus" {
		t.Errorf("xOptionList.String() = %q, want utf8,bogus", got)
	}
	if len(list) != 2 || list[0] != "utf8" || list[1] != "bogus" {
		t.Errorf("xOptionList contents = %q, want [utf8 bogus]", []string(list))
	}
}

// TestValidateUTF8Environment checks the accepted PYTHONUTF8 values and the
// exact measured CPython fatal error text for an invalid one.
func TestValidateUTF8Environment(t *testing.T) {
	const wantFatal = "Fatal Python error: preconfig_init_utf8_mode: invalid PYTHONUTF8 environment variable value\nPython runtime state: preinitializing\n"
	for _, value := range []string{"", "0", "1"} {
		t.Setenv("PYTHONUTF8", value)
		if err := validateUTF8Environment(); err != nil {
			t.Errorf("validateUTF8Environment with PYTHONUTF8=%q = %v, want nil", value, err)
		}
	}
	for _, value := range []string{"yes", "2", "true"} {
		t.Setenv("PYTHONUTF8", value)
		err := validateUTF8Environment()
		if err == nil {
			t.Errorf("validateUTF8Environment with PYTHONUTF8=%q = nil, want fatal error", value)
			continue
		}
		if err.Error() != wantFatal {
			t.Errorf("validateUTF8Environment with PYTHONUTF8=%q = %q, want %q", value, err.Error(), wantFatal)
		}
	}
}

// TestApplyXOptions checks -X utf8, -X utf8=0, -X utf8=1, option order, the
// ignored unknown options and the measured fatal error for invalid utf8
// values.
func TestApplyXOptions(t *testing.T) {
	encodingTestRestoreMode(t)
	const wantFatal = "Fatal Python error: preconfig_init_utf8_mode: invalid -X utf8 option value\nPython runtime state: preinitializing\n"

	cases := []struct {
		name    string
		initial bool
		options []string
		want    bool
	}{
		{"utf8-on", false, []string{"utf8"}, true},
		{"utf8=1", false, []string{"utf8=1"}, true},
		{"utf8=0", true, []string{"utf8=0"}, false},
		{"unknown-ignored", false, []string{"bogus"}, false},
		{"colon-ignored", true, []string{"utf8:0"}, true},
		{"last-wins-off", true, []string{"utf8=0", "utf8=0"}, false},
		{"last-wins-on", false, []string{"utf8=0", "utf8"}, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			pycodec.SetUTF8Mode(tc.initial)
			if err := applyXOptions(tc.options); err != nil {
				t.Fatalf("applyXOptions(%q) failed: %v", tc.options, err)
			}
			if got := pycodec.UTF8Mode(); got != tc.want {
				t.Errorf("UTF8Mode() after %q = %v, want %v", tc.options, got, tc.want)
			}
		})
	}
	for _, bad := range []string{"utf8=yes", "utf8=", "utf8=2", "utf8=false"} {
		pycodec.SetUTF8Mode(true)
		err := applyXOptions([]string{bad})
		if err == nil {
			t.Errorf("applyXOptions(%q) = nil, want fatal error", bad)
			continue
		}
		if err.Error() != wantFatal {
			t.Errorf("applyXOptions(%q) error = %q, want %q", bad, err.Error(), wantFatal)
		}
	}
}

// encodingTestEnv builds a minimal process environment from os.Environ with
// the locale and PYTHONUTF8 variables removed, then applies overrides.
func encodingTestEnv(overrides map[string]string) []string {
	var env []string
	for _, entry := range os.Environ() {
		name := entry
		if i := strings.IndexByte(entry, '='); i >= 0 {
			name = entry[:i]
		}
		switch name {
		case "LC_ALL", "LC_CTYPE", "LANG", "PYTHONUTF8":
			continue
		}
		env = append(env, entry)
	}
	for name, value := range overrides {
		env = append(env, name+"="+value)
	}
	return env
}

// encodingTestBuild builds the gpython binary once for the subprocess tests.
func encodingTestBuild(t *testing.T) string {
	t.Helper()
	exe := filepath.Join(t.TempDir(), "gpython-test")
	cmd := exec.Command("go", "build", "-o", exe, ".")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to build gpython test binary: %v", err)
	}
	return exe
}

// encodingTestScript writes a probe script printing the encoding state and a
// file write attempt, returning the script path and the output file path.
func encodingTestScript(t *testing.T) (string, string) {
	t.Helper()
	outPath := filepath.Join(t.TempDir(), "probe.txt")
	script := `import sys
print("default", sys.getdefaultencoding())
print("fs", sys.getfilesystemencoding())
print("mode", sys.flags.utf8_mode)
print("stdout", sys.stdout.encoding)
f = open(` + strconv.Quote(outPath) + `, "w")
print("openenc", f.encoding)
try:
    f.write("caf\u00e9 \u20ac")
    print("write", "OK")
except UnicodeEncodeError:
    print("write", "UnicodeEncodeError")
f.close()
`
	scriptPath := filepath.Join(t.TempDir(), "probe.py")
	if err := os.WriteFile(scriptPath, []byte(script), 0o600); err != nil {
		t.Fatalf("WriteFile(script) failed: %v", err)
	}
	return scriptPath, outPath
}

// encodingTestExpected builds the expected probe output for the given mode.
func encodingTestExpected(fsEncoding string, utf8Mode int, openEncoding, writeResult string) string {
	stdout := fsEncoding
	return fmt.Sprintf("default utf-8\nfs %s\nmode %d\nstdout %s\nopenenc %s\nwrite %s\n",
		fsEncoding, utf8Mode, stdout, openEncoding, writeResult)
}

// TestGPythonEncodingFlags runs the built gpython binary with LC_ALL=C and
// combinations of PYTHONUTF8 and -X utf8, checking the PEP 686 mode, locale
// mapping, stdout and open() encoding, and the fatal error paths.
func TestGPythonEncodingFlags(t *testing.T) {
	exe := encodingTestBuild(t)
	scriptPath, _ := encodingTestScript(t)

	utf8Out := encodingTestExpected("utf-8", 1, "utf-8", "OK")
	asciiOut := encodingTestExpected("ascii", 0, "ANSI_X3.4-1968", "UnicodeEncodeError")
	localeUTF8Out := encodingTestExpected("utf-8", 0, "UTF-8", "OK")

	cases := []struct {
		name string
		env  map[string]string
		args []string
		want string
	}{
		{"lc-all-c-default", map[string]string{"LC_ALL": "C"}, nil, utf8Out},
		{"pythonutf8-zero", map[string]string{"LC_ALL": "C", "PYTHONUTF8": "0"}, nil, asciiOut},
		{"pythonutf8-zero-x-utf8", map[string]string{"LC_ALL": "C", "PYTHONUTF8": "0"}, []string{"-X", "utf8"}, utf8Out},
		{"pythonutf8-zero-x-utf8-1", map[string]string{"LC_ALL": "C", "PYTHONUTF8": "0"}, []string{"-X", "utf8=1"}, utf8Out},
		{"pythonutf8-one-x-utf8-0", map[string]string{"LC_ALL": "C", "PYTHONUTF8": "1"}, []string{"-X", "utf8=0"}, asciiOut},
		{"pythonutf8-one-x-utf8-0-then-utf8", map[string]string{"LC_ALL": "C", "PYTHONUTF8": "1"}, []string{"-X", "utf8=0", "-X", "utf8"}, utf8Out},
		{"unknown-x-ignored", map[string]string{"LC_ALL": "C", "PYTHONUTF8": "0"}, []string{"-X", "bogus"}, asciiOut},
		{"unknown-x-then-utf8", map[string]string{"LC_ALL": "C", "PYTHONUTF8": "0"}, []string{"-X", "bogus", "-X", "utf8"}, utf8Out},
		{"colon-x-ignored", map[string]string{"LC_ALL": "C", "PYTHONUTF8": "0"}, []string{"-X", "utf8:0"}, asciiOut},
		{"pythonutf8-zero-utf8-locale", map[string]string{"LC_ALL": "en_US.UTF-8", "PYTHONUTF8": "0"}, nil, localeUTF8Out},
		{"pythonutf8-zero-empty-lc-all", map[string]string{"LC_ALL": "", "PYTHONUTF8": "0"}, nil, localeUTF8Out},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			args := append(append([]string{}, tc.args...), scriptPath)
			cmd := exec.Command(exe, args...)
			cmd.Env = encodingTestEnv(tc.env)
			out, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("gpython %q failed: %v\n%s", args, err, out)
			}
			if string(out) != tc.want {
				t.Errorf("gpython %q output:\ngot:\n%s\nwant:\n%s", args, out, tc.want)
			}
		})
	}

	fatalCases := []struct {
		name string
		env  map[string]string
		args []string
		want string
	}{
		{
			name: "invalid-env",
			env:  map[string]string{"LC_ALL": "C", "PYTHONUTF8": "yes"},
			want: "Fatal Python error: preconfig_init_utf8_mode: invalid PYTHONUTF8 environment variable value\nPython runtime state: preinitializing\n\n",
		},
		{
			name: "invalid-x-value",
			env:  map[string]string{"LC_ALL": "C"},
			args: []string{"-X", "utf8=yes"},
			want: "Fatal Python error: preconfig_init_utf8_mode: invalid -X utf8 option value\nPython runtime state: preinitializing\n\n",
		},
		{
			name: "invalid-x-empty-value",
			env:  map[string]string{"LC_ALL": "C"},
			args: []string{"-X", "utf8="},
			want: "Fatal Python error: preconfig_init_utf8_mode: invalid -X utf8 option value\nPython runtime state: preinitializing\n\n",
		},
	}
	for _, tc := range fatalCases {
		t.Run(tc.name, func(t *testing.T) {
			args := append(append([]string{}, tc.args...), scriptPath)
			cmd := exec.Command(exe, args...)
			cmd.Env = encodingTestEnv(tc.env)
			var stdout, stderr bytes.Buffer
			cmd.Stdout = &stdout
			cmd.Stderr = &stderr
			err := cmd.Run()
			if err == nil {
				t.Fatalf("gpython %q succeeded, want exit 1", args)
			}
			exitErr, ok := err.(*exec.ExitError)
			if !ok || exitErr.ExitCode() != 1 {
				t.Errorf("gpython %q error = %v, want exit status 1", args, err)
			}
			if stdout.Len() != 0 {
				t.Errorf("gpython %q stdout = %q, want empty", args, stdout.String())
			}
			if stderr.String() != tc.want {
				t.Errorf("gpython %q stderr = %q, want %q", args, stderr.String(), tc.want)
			}
		})
	}
}
