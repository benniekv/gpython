// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package gpytest

import (
	"bytes"
	"flag"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/google/go-cmp/cmp"

	"github.com/go-python/gpython/internal/pyio"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// RegenTestData makes RunTestTasks rewrite each golden file from the current
// test run when the -regen flag is set. It is only for a stdlib module's own
// golden output, never for the CPython-generated compile, symtable or grammar
// goldens.
var RegenTestData = flag.Bool("regen", false, "Regenerate golden files from current testdata.")

var gContext = python.NewContext(python.DefaultContextOpts())

// Compile the program in the file prog to code in the module that is returned
func compileProgram(t testing.TB, prog string) (*pytypes.Module, *pytypes.Code) {
	f, err := os.Open(prog)
	if err != nil {
		t.Fatalf("%s: Open failed: %v", prog, err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			t.Fatalf("%s: Close failed: %v", prog, err)
		}
	}()

	str, err := io.ReadAll(f)
	if err != nil {
		t.Fatalf("%s: ReadAll failed: %v", prog, err)
	}
	return CompileSrc(t, gContext, string(str), prog)
}

// CompileSrc compiles pySrc as the program named prog and returns the new
// module and its code in ctx. A compile or module failure fails t.
func CompileSrc(t testing.TB, ctx pytypes.Context, pySrc string, prog string) (*pytypes.Module, *pytypes.Code) {
	code, err := compile.Compile(string(pySrc), prog, pytypes.ExecMode, 0, true)
	if err != nil {
		t.Fatalf("%s: Compile failed: %v", prog, err)
	}

	module, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			FileDesc: prog,
		},
	})
	if err != nil {
		t.Fatalf("%s: NewModule failed: %v", prog, err)
	}

	return module, code
}

// Run the code in the module
func run(t testing.TB, module *pytypes.Module, code *pytypes.Code) {
	_, err := gContext.RunCode(code, module.Globals, module.Globals, nil)
	if err != nil {
		if wantErrObj, ok := module.Globals.Get("err"); ok {
			gotExc, ok := err.(pytypes.ExceptionInfo)
			if !ok {
				t.Fatalf("got err is not ExceptionInfo: %#v", err)
			}
			if gotExc.Value.Type() != wantErrObj.Type() {
				t.Fatalf("Want exception %v got %v", wantErrObj, gotExc.Value)
			}
			// t.Logf("matched exception")
			return
		} else {
			pytypes.TracebackDump(err)
			doc, _ := module.Globals.Get("doc")
			t.Fatalf("Run failed: %v at %q", err, doc)
		}
	}

	// t.Logf("%s: Return = %v", prog, res)
	if doc, ok := module.Globals.Get("doc"); ok {
		if docStr, ok := doc.(pytypes.String); ok {
			if string(docStr) != "finished" {
				t.Fatalf("Didn't finish at %q", docStr)
			}
		} else {
			t.Fatalf("Set doc variable to non string: %#v", doc)
		}
	} else {
		t.Fatalf("Didn't set doc variable at all")
	}
}

// find the python files in the directory passed in
func findFiles(t testing.TB, testDir string) (names []string) {
	files, err := os.ReadDir(testDir)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	for _, f := range files {
		name := f.Name()
		if !strings.HasPrefix(name, "lib") && strings.HasSuffix(name, ".py") {
			names = append(names, name)
		}
	}
	return names
}

// RunTests runs the tests in the directory passed in
func RunTests(t *testing.T, testDir string) {
	for _, name := range findFiles(t, testDir) {
		t.Run(name, func(t *testing.T) {
			module, code := compileProgram(t, path.Join(testDir, name))
			run(t, module, code)
		})
	}
}

// RunBenchmarks runs the benchmarks in the directory passed in
func RunBenchmarks(b *testing.B, testDir string) {
	for _, name := range findFiles(b, testDir) {
		module, code := compileProgram(b, path.Join(testDir, name))
		b.Run(name, func(b *testing.B) {
			for i := 0; i < b.N; i++ {
				run(b, module, code)
			}
		})
	}
}

// RunScript runs the provided path to a script.
// RunScript captures the stdout and stderr while executing the script
// and compares it to a golden file, blocking until completion.
//
//	RunScript("./testdata/foo.py")
//
// will compare the output with "./testdata/foo_golden.txt".
func RunScript(t *testing.T, fname string) {

	RunTestTasks(t, []*Task{
		{
			PyFile: fname,
		},
	})
}

// RunTestTasks runs each given task in a newly created pytypes.Context concurrently.
// If a fatal error is encountered, the given testing.T is signaled.
func RunTestTasks(t *testing.T, tasks []*Task) {
	onCompleted := make(chan *Task)

	numTasks := len(tasks)
	for ti := 0; ti < numTasks; ti++ {
		task := tasks[ti]
		go func() {
			err := task.run()
			task.Err = err
			onCompleted <- task
		}()
	}

	tasks = tasks[:0]
	for ti := 0; ti < numTasks; ti++ {
		task := <-onCompleted
		if task.Err != nil {
			t.Error(task.Err)
		}
		tasks = append(tasks, task)
	}
}

var (
	taskCounter int32
)

// Task is one script or Go task for RunTestTasks. It runs in a fresh
// interpreter context and its combined stdout and stderr is compared with
// GoldFile.
type Task struct {
	num      int32                           // Assigned when this task is run
	ID       string                          // unique key identifying this task.  If empty, autogenerated from the basename of PyFile
	PyFile   string                          // If set, this file pathname is executed in a newly created ctx
	PyTask   func(ctx pytypes.Context) error // If set, a new created ctx is created and this blocks until completion
	GoldFile string                          // Filename containing the "gold standard" stdout+stderr.  If empty, autogenerated from PyFile or ID
	Err      error                           // Non-nil if a fatal error is encountered with this task
}

func (task *Task) run() error {
	fileBase := ""

	opts := python.DefaultContextOpts()
	if task.PyFile != "" {
		opts.SysArgs = []string{task.PyFile}
		if task.ID == "" {
			ext := filepath.Ext(task.PyFile)
			fileBase = task.PyFile[0 : len(task.PyFile)-len(ext)]
		}
	}

	task.num = atomic.AddInt32(&taskCounter, 1)
	if task.ID == "" {
		if fileBase == "" {
			task.ID = fmt.Sprintf("task-%04d", atomic.AddInt32(&taskCounter, 1))
		} else {
			task.ID = strings.TrimPrefix(fileBase, "./")
		}
	}

	if task.GoldFile == "" {
		task.GoldFile = fileBase + "_golden.txt"
	}

	ctx := python.NewContext(opts)
	defer ctx.Close()

	sys := ctx.Store().MustGetModule("sys")
	tmp, err := os.MkdirTemp("", "gpython-pytest-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	out, err := os.Create(filepath.Join(tmp, "combined"))
	if err != nil {
		return fmt.Errorf("could not create stdout+stderr output file: %w", err)
	}
	defer out.Close()

	sys.Globals.Set("stdout", pyio.NewTextFile(out, pyio.FileWrite, "surrogateescape"))
	sys.Globals.Set("stderr", pyio.NewTextFile(out, pyio.FileWrite, "backslashreplace"))

	if task.PyFile != "" {
		_, err := python.RunFile(ctx, task.PyFile, pytypes.CompileOpts{}, nil)
		if err != nil {
			return fmt.Errorf("could not run target script %q: %w", task.PyFile, err)
		}
	}

	if task.PyTask != nil {
		err := task.PyTask(ctx)
		if err != nil {
			return fmt.Errorf("PyTask %q failed: %w", task.ID, err)
		}
	}

	// Close the ctx explicitly as it may legitimately generate output
	ctx.Close()
	<-ctx.Done()

	err = out.Close()
	if err != nil {
		return fmt.Errorf("could not close output file: %w", err)
	}

	got, err := os.ReadFile(out.Name())
	if err != nil {
		return fmt.Errorf("could not read script output file: %w", err)
	}

	if *RegenTestData {
		err := os.WriteFile(task.GoldFile, got, 0644)
		if err != nil {
			return fmt.Errorf("could not write golden output %q: %w", task.GoldFile, err)
		}
	}

	want, err := os.ReadFile(task.GoldFile)
	if err != nil {
		return fmt.Errorf("could not read golden output %q: %w", task.GoldFile, err)
	}

	want = bytes.ReplaceAll(want, []byte("\r\n"), []byte("\n"))
	diff := cmp.Diff(string(want), string(got))
	if !bytes.Equal(got, want) {
		out := fileBase + ".txt"
		_ = os.WriteFile(out, got, 0644)
		return fmt.Errorf("output differ: -- (-ref +got)\n%s", diff)
	}

	return nil
}
