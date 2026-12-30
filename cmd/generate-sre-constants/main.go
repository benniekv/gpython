// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

// defaultIn is the carried CPython SRE constants source.
const defaultIn = "Lib/re/_constants.py"

// defaultOut is the generated Go constants file in the phase 54 _sre package.
const defaultOut = "internal/stdlib/sre/constants_gen.go"

// defaultPkg is the package name of the generated file.
const defaultPkg = "sre"

// usage prints the command's usage to w.
func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: generate-sre-constants [-in Lib/re/_constants.py] [-out internal/stdlib/sre/constants_gen.go] [-pkg sre] [-check]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "-check verifies the output file is current; exit 0 current, 1 stale or error.")
}

// run executes the command with args and writes to stdout and stderr. It
// returns the process exit status.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("generate-sre-constants", flag.ContinueOnError)
	fs.SetOutput(stderr)
	in := fs.String("in", defaultIn, "Lib/re/_constants.py input file")
	out := fs.String("out", defaultOut, "generated Go constants file")
	pkg := fs.String("pkg", defaultPkg, "package name for the generated file")
	check := fs.Bool("check", false, "verify the output is current instead of writing it")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		usage(stderr)
		return 2
	}
	data, err := loadSREConstants(*in)
	if err != nil {
		fmt.Fprintln(stderr, "generate-sre-constants:", err)
		return 1
	}
	src, err := makeGo(data, *pkg)
	if err != nil {
		fmt.Fprintln(stderr, "generate-sre-constants:", err)
		return 1
	}
	if *check {
		cur, err := os.ReadFile(*out)
		if err != nil || string(cur) != string(src) {
			fmt.Fprintf(stderr, "%s is stale: run generate-sre-constants -in %s -out %s\n", *out, *in, *out)
			return 1
		}
		fmt.Fprintf(stdout, "%s is current\n", *out)
		return 0
	}
	changed, err := updateFile(*out, string(src))
	if err != nil {
		fmt.Fprintln(stderr, "generate-sre-constants:", err)
		return 1
	}
	if changed {
		fmt.Fprintf(stdout, "%s regenerated from %s\n", *out, *in)
	}
	return 0
}

// main runs the command and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
