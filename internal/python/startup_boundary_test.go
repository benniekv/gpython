// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package python_test

import (
	"testing"

	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// Compile-time checks that the startup symbols stay in internal/python while
// the object-model types they name live in internal/pytypes.
var (
	_ func(python.ContextOpts) pytypes.Context                                                 = python.NewContext
	_ func(string, string, pytypes.CompileMode, int, bool) (*pytypes.Code, error)              = python.Compile
	_ func(pytypes.Context, string, pytypes.CompileOpts, interface{}) (*pytypes.Module, error) = python.RunFile
	_ func(pytypes.Context, string, string, interface{}) (*pytypes.Module, error)              = python.RunSrc
	_ func(pytypes.Context, *pytypes.Code, string, interface{}) (*pytypes.Module, error)       = python.RunCode
	_ func(string) python.ContextOpts                                                          = python.DefaultContextOptsForScript
	_ func() string                                                                            = python.FindCarriedLib
)

// TestStartupBoundarySymbols checks that importing internal/stdlib wires the
// startup NewContext variable and that the startup defaults use the pytypes
// compile-mode types.
func TestStartupBoundarySymbols(t *testing.T) {
	if python.NewContext == nil {
		t.Fatal("python.NewContext is nil after importing internal/stdlib")
	}
	opts := python.DefaultContextOpts()
	if len(opts.SysPaths) == 0 {
		t.Fatal("DefaultContextOpts returned no sys.path entries")
	}
	if pytypes.ExecMode != "exec" || pytypes.EvalMode != "eval" || pytypes.SingleMode != "single" {
		t.Errorf("compile modes moved unexpectedly: %q %q %q", pytypes.ExecMode, pytypes.EvalMode, pytypes.SingleMode)
	}
}
