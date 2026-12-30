// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/pyio"
	"github.com/go-python/gpython/internal/python"
)

// openTestResetMode restores the cached UTF-8 mode after the test.
func openTestResetMode(t *testing.T) {
	t.Helper()
	was := pycodec.UTF8Mode()
	t.Cleanup(func() { pycodec.SetUTF8Mode(was) })
}

// openTestCall invokes builtin_open with positional args and keyword items.
func openTestCall(t *testing.T, args python.Tuple, kwargs ...python.DictItem) (python.Object, error) {
	t.Helper()
	return builtin_open(nil, args, python.NewStringDictFromItems(kwargs...))
}

// openTestCallError returns the str() of an exception returned as a Go error.
func openTestCallError(t *testing.T, err error) string {
	t.Helper()
	exc, ok := err.(*python.Exception)
	if !ok {
		t.Fatalf("error is %T (%v), want *python.Exception", err, err)
	}
	obj, strErr := python.Str(exc)
	if strErr != nil {
		t.Fatalf("Str(exception) failed: %v", strErr)
	}
	s, ok := obj.(python.String)
	if !ok {
		t.Fatalf("str(exception) is %T, want python.String", obj)
	}
	return string(s)
}

// openTestAttr returns obj's named attribute as a string.
func openTestAttr(t *testing.T, obj python.Object, name string) string {
	t.Helper()
	got, err := python.GetAttrString(obj, name)
	if err != nil {
		t.Fatalf("GetAttrString(%q) failed: %v", name, err)
	}
	s, ok := got.(python.String)
	if !ok {
		t.Fatalf("GetAttrString(%q) = %T, want python.String", name, got)
	}
	return string(s)
}

// TestOpenDefaultEncoding checks the PEP 686 default, the non-UTF-8 C locale
// default and the UTF-8 locale coercion with UTF-8 mode off.
func TestOpenDefaultEncoding(t *testing.T) {
	openTestResetMode(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "t.txt")

	pycodec.SetUTF8Mode(true)
	t.Setenv("LC_ALL", "C")
	obj, err := openTestCall(t, python.Tuple{python.String(path), python.String("w")})
	if err != nil {
		t.Fatalf("open(w) failed: %v", err)
	}
	if got := openTestAttr(t, obj, "encoding"); got != "utf-8" {
		t.Errorf("open(w).encoding = %q, want utf-8", got)
	}
	if got := openTestAttr(t, obj, "errors"); got != "strict" {
		t.Errorf("open(w).errors = %q, want strict", got)
	}
	if _, err := obj.(*pyio.File).Write(python.String("caf\u00e9 \u20ac")); err != nil {
		t.Errorf("Write failed: %v", err)
	}
	if _, err := obj.(*pyio.File).Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(raw) != "caf\u00e9 \u20ac" {
		t.Errorf("written bytes = %q, want UTF-8", raw)
	}

	pycodec.SetUTF8Mode(false)
	obj, err = openTestCall(t, python.Tuple{python.String(path), python.String("w")})
	if err != nil {
		t.Fatalf("open(w) utf8 off failed: %v", err)
	}
	if got := openTestAttr(t, obj, "encoding"); got != "ANSI_X3.4-1968" {
		t.Errorf("open(w).encoding in C locale utf8 off = %q, want ANSI_X3.4-1968", got)
	}
	if _, err := obj.(*pyio.File).Write(python.String("caf\u00e9")); err == nil {
		t.Fatal("Write non-ASCII under ascii locale succeeded, want UnicodeEncodeError")
	} else if got := openTestCallError(t, err); got != "'ascii' codec can't encode character '\\xe9' in position 3: ordinal not in range(128)" {
		t.Errorf("ascii encode error = %q", got)
	}
	if _, err := obj.(*pyio.File).Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}

	// UTF-8 mode off outside the C locale coerces to UTF-8 with CPython's
	// "UTF-8" open() spelling.
	t.Setenv("LC_ALL", "")
	t.Setenv("LANG", "en_US.UTF-8")
	obj, err = openTestCall(t, python.Tuple{python.String(path), python.String("w")})
	if err != nil {
		t.Fatalf("open(w) utf8-off non-C failed: %v", err)
	}
	if got := openTestAttr(t, obj, "encoding"); got != "UTF-8" {
		t.Errorf("open(w).encoding with UTF-8 mode off outside C locale = %q, want UTF-8", got)
	}
	if _, err := obj.(*pyio.File).Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

// TestOpenExplicitEncodings checks the accepted encoding spellings, the
// unknown and empty encoding errors, the exact .encoding report and raw bytes.
func TestOpenExplicitEncodings(t *testing.T) {
	openTestResetMode(t)
	pycodec.SetUTF8Mode(true)
	path := filepath.Join(t.TempDir(), "t.txt")

	for _, enc := range []string{"utf-8", "utf8", "UTF-8", "ascii", "latin-1", "iso-8859-1"} {
		obj, err := openTestCall(t,
			python.Tuple{python.String(path), python.String("w")},
			python.DictItem{Key: "encoding", Value: python.String(enc)})
		if err != nil {
			t.Fatalf("open(encoding=%q) failed: %v", enc, err)
		}
		if got := openTestAttr(t, obj, "encoding"); got != enc {
			t.Errorf("open(encoding=%q).encoding = %q", enc, got)
		}
		if _, err := obj.(*pyio.File).Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}
	}

	f, err := openTestCall(t,
		python.Tuple{python.String(path), python.String("w")},
		python.DictItem{Key: "encoding", Value: python.String("latin-1")})
	if err != nil {
		t.Fatalf("open(latin-1) failed: %v", err)
	}
	if _, err := f.(*pyio.File).Write(python.String("caf\u00e9")); err != nil {
		t.Fatalf("Write(latin-1) failed: %v", err)
	}
	if _, err := f.(*pyio.File).Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(raw) != "caf\xe9" {
		t.Errorf("latin-1 bytes = %q, want caf\\xe9", raw)
	}

	if _, err := openTestCall(t,
		python.Tuple{python.String(path), python.String("w")},
		python.DictItem{Key: "encoding", Value: python.String("nope")}); err == nil {
		t.Fatal("open(encoding=nope) succeeded, want LookupError")
	} else if !python.IsException(python.LookupError, err) || openTestCallError(t, err) != "unknown encoding: nope" {
		t.Errorf("open(encoding=nope) error = %v", err)
	}
	if _, err := openTestCall(t,
		python.Tuple{python.String(path), python.String("w")},
		python.DictItem{Key: "encoding", Value: python.String("")}); err == nil || openTestCallError(t, err) != "unknown encoding: " {
		t.Errorf("open(encoding=empty) error = %v, want unknown encoding: ", err)
	}
}

// TestOpenInvalidMode checks FileModeFrom errors are returned from open().
func TestOpenInvalidMode(t *testing.T) {
	openTestResetMode(t)
	pycodec.SetUTF8Mode(true)
	path := filepath.Join(t.TempDir(), "t.txt")
	if _, err := openTestCall(t, python.Tuple{python.String(path), python.String("rw")}); err == nil {
		t.Fatal("open(rw) succeeded, want ValueError")
	} else if !python.IsException(python.ValueError, err) {
		t.Errorf("open(rw) error = %v, want ValueError", err)
	}
}

// TestOpenBinaryModeArguments checks CPython's ValueError texts for the
// text-layer keyword arguments in binary mode.
func TestOpenBinaryModeArguments(t *testing.T) {
	openTestResetMode(t)
	pycodec.SetUTF8Mode(true)
	path := filepath.Join(t.TempDir(), "t.bin")
	cases := []struct {
		name string
		k    python.DictItem
		want string
	}{
		{"encoding", python.DictItem{Key: "encoding", Value: python.String("utf-8")}, "binary mode doesn't take an encoding argument"},
		{"errors", python.DictItem{Key: "errors", Value: python.String("strict")}, "binary mode doesn't take an errors argument"},
		{"newline-empty", python.DictItem{Key: "newline", Value: python.String("")}, "binary mode doesn't take a newline argument"},
		{"newline-lf", python.DictItem{Key: "newline", Value: python.String("\n")}, "binary mode doesn't take a newline argument"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := openTestCall(t, python.Tuple{python.String(path), python.String("wb")}, tc.k)
			if err == nil {
				t.Fatal("open(wb, text arg) succeeded, want ValueError")
			}
			if !python.IsException(python.ValueError, err) {
				t.Errorf("error = %v, want ValueError", err)
			}
			if got := openTestCallError(t, err); got != tc.want {
				t.Errorf("error text = %q, want %q", got, tc.want)
			}
		})
	}
	// None for all three is accepted in binary mode.
	obj, err := openTestCall(t, python.Tuple{python.String(path), python.String("wb")},
		python.DictItem{Key: "encoding", Value: python.None},
		python.DictItem{Key: "errors", Value: python.None},
		python.DictItem{Key: "newline", Value: python.None})
	if err != nil {
		t.Fatalf("open(wb, None args) failed: %v", err)
	}
	if _, err := obj.(*pyio.File).Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}
}

// TestOpenNewlineValidation checks the accepted newline values and the
// measured illegal newline ValueError.
func TestOpenNewlineValidation(t *testing.T) {
	openTestResetMode(t)
	pycodec.SetUTF8Mode(true)
	path := filepath.Join(t.TempDir(), "t.txt")
	for _, nl := range []string{"", "\n", "\r", "\r\n"} {
		obj, err := openTestCall(t, python.Tuple{python.String(path), python.String("w")},
			python.DictItem{Key: "newline", Value: python.String(nl)})
		if err != nil {
			t.Fatalf("open(newline=%q) failed: %v", nl, err)
		}
		if _, err := obj.(*pyio.File).Close(); err != nil {
			t.Fatalf("Close failed: %v", err)
		}
	}
	_, err := openTestCall(t, python.Tuple{python.String(path), python.String("w")},
		python.DictItem{Key: "newline", Value: python.String("bogus")})
	if err == nil || openTestCallError(t, err) != "illegal newline value: bogus" {
		t.Errorf("open(newline=bogus) error = %v, want illegal newline value: bogus", err)
	}
}

// TestOpenErrorsHandlers checks lazy handler resolution, the implemented
// handlers on write and the unknown-handler LookupError on an actual error.
func TestOpenErrorsHandlers(t *testing.T) {
	openTestResetMode(t)
	pycodec.SetUTF8Mode(true)
	path := filepath.Join(t.TempDir(), "t.txt")

	cases := []struct {
		handler string
		want    string
	}{
		{"replace", "caf? ?"},
		{"ignore", "caf "},
		{"backslashreplace", `caf\xe9 \u20ac`},
		{"xmlcharrefreplace", "caf&#233; &#8364;"},
	}
	for _, tc := range cases {
		t.Run(tc.handler, func(t *testing.T) {
			obj, err := openTestCall(t, python.Tuple{python.String(path), python.String("w")},
				python.DictItem{Key: "encoding", Value: python.String("ascii")},
				python.DictItem{Key: "errors", Value: python.String(tc.handler)})
			if err != nil {
				t.Fatalf("open failed: %v", err)
			}
			f := obj.(*pyio.File)
			if got := openTestAttr(t, f, "errors"); got != tc.handler {
				t.Errorf("errors = %q, want %q", got, tc.handler)
			}
			if _, err := f.Write(python.String("caf\u00e9 \u20ac")); err != nil {
				t.Fatalf("Write with errors=%q failed: %v", tc.handler, err)
			}
			if _, err := f.Close(); err != nil {
				t.Fatalf("Close failed: %v", err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("ReadFile failed: %v", err)
			}
			if string(raw) != tc.want {
				t.Errorf("bytes = %q, want %q", raw, tc.want)
			}
		})
	}

	// Explicit errors="" is reported as "" and fails lazily on the first error.
	emptyObj, err := openTestCall(t, python.Tuple{python.String(path), python.String("w")},
		python.DictItem{Key: "encoding", Value: python.String("ascii")},
		python.DictItem{Key: "errors", Value: python.String("")})
	if err != nil {
		t.Fatalf("open(errors=empty) failed: %v", err)
	}
	emptyFile := emptyObj.(*pyio.File)
	if got := openTestAttr(t, emptyFile, "errors"); got != "" {
		t.Errorf("errors = %q, want empty", got)
	}
	if _, err := emptyFile.Write(python.String("caf\u00e9")); err == nil {
		t.Fatal("Write non-ASCII with errors=empty succeeded, want LookupError")
	} else if got := openTestCallError(t, err); got != "unknown error handler name ''" {
		t.Errorf("empty handler error = %q", got)
	}
	if _, err := emptyFile.Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}

	// Unknown handler on clean input succeeds and is resolved only on error.
	obj, err := openTestCall(t, python.Tuple{python.String(path), python.String("w")},
		python.DictItem{Key: "encoding", Value: python.String("ascii")},
		python.DictItem{Key: "errors", Value: python.String("bogus")})
	if err != nil {
		t.Fatalf("open(errors=bogus) failed: %v", err)
	}
	f := obj.(*pyio.File)
	if _, err := f.Write(python.String("abc")); err != nil {
		t.Errorf("Write ASCII with errors=bogus failed: %v", err)
	}
	if _, err := f.Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}
	obj, err = openTestCall(t, python.Tuple{python.String(path), python.String("w")},
		python.DictItem{Key: "encoding", Value: python.String("ascii")},
		python.DictItem{Key: "errors", Value: python.String("bogus")})
	if err != nil {
		t.Fatalf("open(errors=bogus) failed: %v", err)
	}
	f = obj.(*pyio.File)
	if _, err := f.Write(python.String("caf\u00e9")); err == nil {
		t.Fatal("Write non-ASCII with errors=bogus succeeded, want LookupError")
	} else if got := openTestCallError(t, err); got != "unknown error handler name 'bogus'" {
		t.Errorf("bogus error = %q", got)
	}
	if _, err := f.Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}
}

// TestOpenOpenerNotImplemented checks the pre-existing opener error is kept.
func TestOpenOpenerNotImplemented(t *testing.T) {
	openTestResetMode(t)
	pycodec.SetUTF8Mode(true)
	path := filepath.Join(t.TempDir(), "t.txt")
	_, err := openTestCall(t, python.Tuple{python.String(path), python.String("w")},
		python.DictItem{Key: "opener", Value: python.None})
	if err != nil {
		t.Fatalf("open(opener=None) failed: %v", err)
	}
	_, err = openTestCall(t, python.Tuple{python.String(path), python.String("w")},
		python.DictItem{Key: "opener", Value: python.String("x")})
	if err == nil || !python.IsException(python.NotImplementedError, err) {
		t.Errorf("open(opener=str) error = %v, want NotImplementedError", err)
	}
}
