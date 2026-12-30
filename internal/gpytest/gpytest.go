// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package gpytest is the one Go test harness for gpython. It has two parts.
//
// The recreated-case harness runs test cases recreated from CPython's test
// suite against this port. A case is a Python expression plus the assertion in
// which CPython's test method asserted it. The case is described in the spec
// tree under specs/04-cpython-testing and is generated into a Go table by
// internal/gpytest/gen/make_go_cases.python. RunCases evaluates each case in a fresh
// interpreter context and reports a failure when the port does not satisfy
// the assertion the CPython case makes.
//
// The RunTests harness in runtests.go runs gpython's own Python test files.
// RunTests runs a directory of .py tests that finish by setting doc to
// "finished"; RunScript and RunTestTasks run a script or task and compare its
// combined stdout and stderr with a golden file; RunBenchmarks runs a
// directory under testing.B; and CompileSrc compiles a program for a Go test.
// It moved here from the former pytest package, which no longer exists, and
// its API and behaviour are unchanged.
package gpytest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"

	_ "github.com/go-python/gpython/internal/stdlib"
)

// Op is the assertion operation a recreated case performs.
type Op string

// The assertion operations of the harness. Each one mirrors the CPython
// assertion method named in the comment.
const (
	OpEqual     Op = "equal"     // assertEqual(Expr, Want)
	OpNotEqual  Op = "notequal"  // assertNotEqual(Expr, Want)
	OpTrue      Op = "true"      // assertTrue(Expr)
	OpFalse     Op = "false"     // assertFalse(Expr)
	OpIsNone    Op = "isnone"    // assertIsNone(Expr)
	OpIsNotNone Op = "isnotnone" // assertIsNotNone(Expr)
	OpIn        Op = "in"        // assertIn(Want, Expr)
	OpNotIn     Op = "notin"     // assertNotIn(Want, Expr)
	OpRaises    Op = "raises"    // assertRaises(Raises, Expr)
)

// Case is one test case recreated from a CPython v3.15.2 test method.
type Case struct {
	// Case is the CPython test id: dotted module, class, method.
	Case string
	// Span is the source file and line range in CPython v3.15.2, for the
	// spec table entry the case was generated from.
	Span string
	// Op is the assertion operation.
	Op Op
	// Imports is the Python import preamble the expression needs, in order.
	Imports []string
	// Expr is the Python expression under test.
	Expr string
	// Want is the expected value expression for the binary operations.
	Want string
	// Raises is the exception class expression the call must raise, for
	// OpRaises. It is written into an except clause, so a subclass of the
	// named class also satisfies the case, as assertRaises does.
	Raises string
}

// Script builds the Python source that evaluates the case and stores the
// assertion result in the module global __gpytest_ok__.
func (c Case) Script() string {
	var b strings.Builder
	for _, line := range c.Imports {
		b.WriteString(line)
		b.WriteString("\n")
	}
	if c.Op == OpRaises {
		b.WriteString("__gpytest_ok__ = False\n")
		b.WriteString("try:\n")
		for _, line := range strings.Split(c.Expr, "\n") {
			b.WriteString("    ")
			b.WriteString(line)
			b.WriteString("\n")
		}
		fmt.Fprintf(&b, "except %s:\n", c.Raises)
		b.WriteString("    __gpytest_ok__ = True\n")
		b.WriteString("except BaseException:\n")
		b.WriteString("    __gpytest_ok__ = False\n")
		return b.String()
	}
	fmt.Fprintf(&b, "__gpytest_ok__ = not not (\n    %s\n)\n", c.check())
	return b.String()
}

// check returns the Python expression that decides a non-raising assertion.
func (c Case) check() string {
	switch c.Op {
	case OpEqual:
		return fmt.Sprintf("(%s)\n    == (%s)", c.Expr, c.Want)
	case OpNotEqual:
		return fmt.Sprintf("(%s)\n    != (%s)", c.Expr, c.Want)
	case OpTrue:
		return c.Expr
	case OpFalse:
		return fmt.Sprintf("not (%s)", c.Expr)
	case OpIsNone:
		return fmt.Sprintf("(%s) is None", c.Expr)
	case OpIsNotNone:
		return fmt.Sprintf("(%s) is not None", c.Expr)
	case OpIn:
		return fmt.Sprintf("(%s) in (%s)", c.Want, c.Expr)
	case OpNotIn:
		return fmt.Sprintf("(%s) not in (%s)", c.Want, c.Expr)
	default:
		return "False"
	}
}

// RunCase evaluates one case in a fresh interpreter context. It returns nil
// when the case holds, and an error that says what happened otherwise.
func RunCase(c Case) error {
	ctx := python.NewContext(python.DefaultContextOpts())
	defer func() {
		// Closing the context on the way out cannot fail the case.
		_ = ctx.Close()
	}()
	code, err := compile.Compile(c.Script(), "<gpytest>", pytypes.ExecMode, 0, true)
	if err != nil {
		return fmt.Errorf("compile: %v", err)
	}
	module, err := importbootstrap.NewModule(ctx.Store(), ctx, &pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{FileDesc: "<gpytest>"},
	})
	if err != nil {
		return fmt.Errorf("new module: %v", err)
	}
	if _, err := ctx.RunCode(code, module.Globals, module.Globals, nil); err != nil {
		return fmt.Errorf("run: %v", err)
	}
	okObj, found := module.Globals.Get("__gpytest_ok__")
	if !found {
		return fmt.Errorf("the case script set no outcome")
	}
	ok, isBool := okObj.(pytypes.Bool)
	if !isBool {
		return fmt.Errorf("the case outcome is %s, not a bool", okObj.Type().Name)
	}
	if ok {
		return nil
	}
	if c.Op == OpRaises {
		return fmt.Errorf("did not raise %s: %s", c.Raises, c.Expr)
	}
	switch c.Op {
	case OpEqual, OpNotEqual, OpIn, OpNotIn:
		return fmt.Errorf("assert %s failed: got %s, want %s", c.Op, c.Expr, c.Want)
	default:
		return fmt.Errorf("assert %s failed: %s", c.Op, c.Expr)
	}
}

// RunCases runs every case as a subtest of t. A failing case reports its
// CPython id and source span so the reader can find the spec entry. The
// subtests run in parallel because each case uses its own interpreter
// context, so the whole table finishes in the time of its slowest case. The
// caller's test is deliberately not parallel, so its subtests get every
// slot of the test parallelism budget instead of sharing it with paused
// parent tests.
func RunCases(t *testing.T, cases []Case) {
	t.Helper()
	for _, c := range cases {
		c := c
		t.Run(c.Case, func(t *testing.T) {
			t.Parallel()
			if err := runCaseIsolated(c); err != nil {
				t.Fatalf("%s (%s): %v", c.Case, c.Span, err)
			}
		})
	}
}

// caseHelperEnv marks a test binary process started by runCaseIsolated to
// evaluate a single case. The process exits from init before the test
// framework runs, and sends its outcome over file descriptor 3.
const caseHelperEnv = "GPYTEST_CASE_HELPER"

// caseTimeout bounds one isolated case. A case whose Python code loops
// forever in the VM is reported as a timeout instead of hanging the suite.
const caseTimeout = 10 * time.Second

// caseOutcome is what an isolated case process reports back to the parent.
type caseOutcome struct {
	// Error is the text RunCase returned, empty when the case holds.
	Error string `json:"error,omitempty"`
}

// init runs a single case when the process was started as a case helper.
// It exits before the test framework so the child does no test work.
func init() {
	if os.Getenv(caseHelperEnv) != "1" {
		return
	}
	runCaseHelper()
	os.Exit(0)
}

// runCaseHelper reads one Case from standard input, evaluates it with
// RunCase, and writes the outcome to file descriptor 3. The process is
// disposable, so a failure to write the outcome just ends the process and
// the parent reports the missing outcome.
func runCaseHelper() {
	out := os.NewFile(3, "case-outcome")
	defer func() {
		// Closing the result pipe cannot change the case outcome.
		_ = out.Close()
	}()
	var c Case
	outcome := caseOutcome{}
	if err := json.NewDecoder(os.Stdin).Decode(&c); err != nil {
		outcome.Error = fmt.Sprintf("decode case: %v", err)
	} else if err := RunCase(c); err != nil {
		outcome.Error = err.Error()
	}
	// The parent treats a missing outcome as a crash, so a write error is
	// reported by the parent rather than here.
	_ = json.NewEncoder(out).Encode(outcome)
}

// runCaseIsolated evaluates c in a child process with a deadline so a case
// that never finishes cannot hang the whole test. It returns the same error
// RunCase would, or a timeout error.
func runCaseIsolated(c Case) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("find test binary: %v", err)
	}
	payload, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("encode case: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), caseTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-test.run=^$")
	cmd.Env = append(os.Environ(), caseHelperEnv+"=1")
	cmd.Stdin = bytes.NewReader(payload)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	r, w, err := os.Pipe()
	if err != nil {
		return fmt.Errorf("make outcome pipe: %v", err)
	}
	defer func() {
		// Closing the read end after the child has exited cannot fail the case.
		_ = r.Close()
	}()
	cmd.ExtraFiles = []*os.File{w}
	if err := cmd.Start(); err != nil {
		// Close the write end on the error path before returning.
		_ = w.Close()
		return fmt.Errorf("start case helper: %v", err)
	}
	// The child owns the write end now; closing the parent's copy lets the
	// read below finish when the child exits.
	_ = w.Close()
	data, readErr := io.ReadAll(r)
	waitErr := cmd.Wait()
	if ctx.Err() == context.DeadlineExceeded {
		return fmt.Errorf("run: timed out after %s", caseTimeout)
	}
	if len(data) == 0 {
		if waitErr != nil {
			return fmt.Errorf("run: case helper failed: %v: %s", waitErr, stderr.String())
		}
		if readErr != nil {
			return fmt.Errorf("run: read case outcome: %v", readErr)
		}
		return fmt.Errorf("run: case helper reported no outcome")
	}
	var outcome caseOutcome
	if err := json.Unmarshal(data, &outcome); err != nil {
		return fmt.Errorf("run: decode case outcome: %v", err)
	}
	if outcome.Error != "" {
		return fmt.Errorf("%s", outcome.Error)
	}
	return nil
}
