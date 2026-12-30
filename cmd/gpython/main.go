// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Gpython binary

package main

import (
	"flag"
	"fmt"
	"io/fs"
	"log"
	"os"
	"runtime"
	"runtime/pprof"

	gpython "github.com/go-python/gpython"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/repl"
	"github.com/go-python/gpython/internal/repl/cli"

	_ "github.com/go-python/gpython/internal/stdlib"
)

// init registers the embedded carried Lib tree at the virtual sys.path entry
// /lib/python3.15 before main or any test calls xmain and creates a context.
// fs.Sub rejects only a path that is not fs.ValidPath; "Lib" is valid and the
// generated embed directive guarantees Lib exists in gpython.LibFS.
func init() {
	lib, err := fs.Sub(gpython.LibFS, "Lib")
	if err != nil {
		panic(err)
	}
	python.RegisterEmbeddedPath(python.EmbeddedLibPath, lib)
}

var (
	cpuprofile = flag.String("cpuprofile", "", "Write cpu profile to file")
)

// syntaxError prints the syntax
func syntaxError() {
	fmt.Fprintf(os.Stderr, `GPython

A python implementation in Go

Full options:
`)
	flag.PrintDefaults()
}

func main() {
	flag.Usage = syntaxError
	flag.Parse()
	if err := validateUTF8Environment(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if err := applyXOptions(xOptions); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	xmain(flag.Args())
}

func xmain(args []string) {
	opts := python.DefaultContextOpts()
	if len(args) > 0 {
		// `gpython script.py` puts the script's directory in sys.path[0],
		// matching CPython 3.15's script mode.
		opts = python.DefaultContextOptsForScript(args[0])
	}
	opts.SysArgs = args
	ctx := python.NewContext(opts)
	defer ctx.Close()

	if *cpuprofile != "" {
		f, err := os.Create(*cpuprofile)
		if err != nil {
			log.Fatal(err)
		}
		err = pprof.StartCPUProfile(f)
		if err != nil {
			log.Fatal(err)
		}
		defer pprof.StopCPUProfile()
	}

	var err error
	// IF no args, enter REPL mode
	if len(args) == 0 {

		fmt.Printf("Python 3.4.0 (%s, %s)\n", commit, date)
		fmt.Printf("[Gpython %s]\n", version)
		fmt.Printf("- os/arch: %s/%s\n", runtime.GOOS, runtime.GOARCH)
		fmt.Printf("- go version: %s\n", runtime.Version())

		replCtx := repl.New(ctx)
		err = cli.RunREPL(replCtx)
	} else {
		_, err = python.RunFile(ctx, args[0], pytypes.CompileOpts{}, nil)
	}
	if err != nil {
		if pytypes.IsException(pytypes.SystemExit, err) {
			handleSystemExit(err.(pytypes.ExceptionInfo).Value.(*pytypes.Exception))
		}
		pytypes.TracebackDump(err)
		os.Exit(1)
	}
}

func handleSystemExit(exc *pytypes.Exception) {
	args := exc.Args.(pytypes.Tuple)
	if len(args) == 0 {
		os.Exit(0)
	} else if len(args) == 1 {
		if code, ok := args[0].(pytypes.Int); ok {
			c, err := code.GoInt()
			if err != nil {
				fmt.Fprintln(os.Stderr, err)
				os.Exit(1)
			}
			os.Exit(c)
		}
		msg, err := pytypes.ReprAsString(args[0])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		} else {
			fmt.Fprintln(os.Stderr, msg)
		}
		os.Exit(1)
	} else {
		msg, err := pytypes.ReprAsString(args)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
		} else {
			fmt.Fprintln(os.Stderr, msg)
		}
		os.Exit(1)
	}
}
