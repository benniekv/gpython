// Copyright 2022 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"flag"
	"fmt"

	// This initializes gpython for runtime execution and is essential.
	// It defines forward-declared symbols and registers native built-in modules, such as sys and time.
	_ "github.com/go-python/gpython/internal/stdlib"

	// Commonly consumed gpython
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/repl"
	"github.com/go-python/gpython/internal/repl/cli"
)

func main() {
	flag.Parse()
	runWithFile(flag.Arg(0))
}

func runWithFile(pyFile string) error {

	// See type Context interface and related docs
	ctx := python.NewContext(python.DefaultContextOpts())

	// This drives modules being able to perform cleanup and release resources
	defer ctx.Close()

	var err error
	if len(pyFile) == 0 {
		replCtx := repl.New(ctx)

		fmt.Print("\n=======  Entering REPL mode, press Ctrl+D to exit  =======\n")

		_, err = python.RunFile(ctx, "lib/REPL-startup.py", pytypes.CompileOpts{}, replCtx.Module)
		if err == nil {
			cli.RunREPL(replCtx)
		}

	} else {
		_, err = python.RunFile(ctx, pyFile, pytypes.CompileOpts{}, nil)
	}

	if err != nil {
		pytypes.TracebackDump(err)
	}

	return err
}
