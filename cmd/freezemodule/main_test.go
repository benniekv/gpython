// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// generatedModule extracts the module name, package flag and marshalled byte
// slice from the generated Go source.
func generatedModule(t *testing.T, src []byte) (string, bool, []byte) {
	t.Helper()
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "frozen.go", src, parser.AllErrors)
	if err != nil {
		t.Fatalf("generated source does not parse: %v", err)
	}
	var name string
	var isPkg bool
	var data []byte
	ast.Inspect(file, func(n ast.Node) bool {
		switch decl := n.(type) {
		case *ast.ValueSpec:
			for i, id := range decl.Names {
				if i >= len(decl.Values) {
					continue
				}
				switch id.Name {
				case "FrozenModuleName":
					if lit, ok := decl.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						name, _ = strconv.Unquote(lit.Value)
					}
				case "FrozenModuleIsPackage":
					if idExpr, ok := decl.Values[i].(*ast.Ident); ok {
						isPkg = idExpr.Name == "true"
					}
				case "FrozenModuleCode":
					if lit, ok := decl.Values[i].(*ast.CompositeLit); ok {
						for _, elt := range lit.Elts {
							bl, ok := elt.(*ast.BasicLit)
							if !ok {
								t.Fatalf("code literal element is %T", elt)
							}
							v, err := strconv.ParseUint(bl.Value, 0, 8)
							if err != nil {
								t.Fatalf("bad byte literal %q: %v", bl.Value, err)
							}
							data = append(data, byte(v))
						}
					}
				}
			}
		}
		return true
	})
	if name == "" || len(data) == 0 {
		t.Fatal("generated source did not contain the frozen module name and data")
	}
	return name, isPkg, data
}

// TestRoundTripThroughRegisterFrozenModule runs freezemodule, extracts the
// emitted table, registers it with pytypes.RegisterFrozenModule and imports and
// executes the module in a gpython context.
func TestRoundTripThroughRegisterFrozenModule(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "frozen_probe.go")
	var stdout, stderr bytes.Buffer
	code := run([]string{"-pkg", "main", "frozenprobe", "testdata/simple.py", out}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("freezemodule = %d, stderr %s", code, stderr.String())
	}
	src, err := os.ReadFile(out)
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	name, isPkg, data := generatedModule(t, src)
	if name != "frozenprobe" || isPkg {
		t.Fatalf("generated module name=%q isPackage=%v", name, isPkg)
	}
	pytypes.RegisterFrozenModule(name, data, isPkg)

	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		if err := ctx.Close(); err != nil {
			t.Errorf("Close failed: %v", err)
		}
	}()
	if err := importbootstrap.Import(ctx, "frozenprobe"); err != nil {
		t.Fatalf("import frozenprobe failed: %v", err)
	}
	mod, err := ctx.Store().GetModule("frozenprobe")
	if err != nil {
		t.Fatalf("GetModule failed: %v", err)
	}
	value, ok := mod.Globals.Get("VALUE")
	if !ok || value != pytypes.Int(41) {
		t.Errorf("VALUE = %v (present %v), want 41", value, ok)
	}
	text, ok := mod.Globals.Get("TEXT")
	if !ok || text != pytypes.String("frozen") {
		t.Errorf("TEXT = %v (present %v), want 'frozen'", text, ok)
	}
	result, ok := mod.Globals.Get("RESULT")
	if !ok || result != pytypes.Int(42) {
		t.Errorf("RESULT = %v (present %v), want 42", result, ok)
	}
}

// TestRunCheckAndErrors exercises the CLI contract: exit 2 for wrong argument
// count, exit 1 for missing input or compile error, exit 0 for success and
// current -check, exit 1 for stale -check.
func TestRunCheckAndErrors(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "frozen.go")
	var stdout, stderr bytes.Buffer
	if code := run(nil, &stdout, &stderr); code != 2 {
		t.Errorf("no args = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "need to specify the name, input and output paths") {
		t.Errorf("usage message = %q", stderr.String())
	}
	stderr.Reset()
	if code := run([]string{"a", "b"}, &stdout, &stderr); code != 2 {
		t.Errorf("two args = %d, want 2", code)
	}
	if code := run([]string{"m", filepath.Join(dir, "missing.py"), out}, &stdout, &stderr); code != 1 {
		t.Errorf("missing input = %d, want 1", code)
	}
	bad := filepath.Join(dir, "bad.py")
	if err := os.WriteFile(bad, []byte("def (:\n"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if code := run([]string{"m", bad, out}, &stdout, &stderr); code != 1 {
		t.Errorf("compile error = %d, want 1", code)
	}
	if code := run([]string{"frozenprobe", "testdata/simple.py", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("success run = %d, stderr %s", code, stderr.String())
	}
	if code := run([]string{"-check", "frozenprobe", "testdata/simple.py", out}, &stdout, &stderr); code != 0 {
		t.Errorf("check current = %d, stderr %s", code, stderr.String())
	}
	if err := os.WriteFile(out, []byte("package main\n"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}
	if code := run([]string{"frozenprobe", "testdata/simple.py", out, "-check"}, &stdout, &stderr); code != 1 {
		t.Errorf("check stale = %d, want 1", code)
	}
}

// TestGeneratedFileCompiles writes the generated module and a trivial main
// into a temporary Go module that replaces gpython with this checkout and
// builds it with the repo's Go toolchain.
func TestGeneratedFileCompiles(t *testing.T) {
	dir := t.TempDir()
	out := filepath.Join(dir, "frozen.go")
	var stdout, stderr bytes.Buffer
	if code := run([]string{"-pkg", "main", "frozenprobe", "testdata/simple.py", out}, &stdout, &stderr); code != 0 {
		t.Fatalf("freezemodule = %d, stderr %s", code, stderr.String())
	}
	repo, err := filepath.Abs(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("Abs failed: %v", err)
	}
	goMod := "module github.com/go-python/gpython/frozenbuild\n\ngo 1.27\n\nrequire github.com/go-python/gpython v0.0.0\n\nreplace github.com/go-python/gpython => " + repo + "\n"
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte(goMod), 0o600); err != nil {
		t.Fatalf("WriteFile(go.mod) failed: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "main.go"), []byte("package main\n\nfunc main() {}\n"), 0o600); err != nil {
		t.Fatalf("WriteFile(main.go) failed: %v", err)
	}
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "GOPROXY=off", "GOFLAGS=-mod=mod")
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("go build of generated file failed: %v\n%s", err, output)
	}
}
