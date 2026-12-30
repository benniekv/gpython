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

// defaultLib is the carried CPython Lib tree.
const defaultLib = "Lib"

// defaultOut is the generated Go table in the sys module package.
const defaultOut = "internal/stdlib/sys/stdlib_module_names_gen.go"

// defaultPkg is the package name of the generated table.
const defaultPkg = "sys"

// usage prints the command's usage to w.
func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: generate-stdlib-module-names [-lib Lib] [-out internal/stdlib/sys/stdlib_module_names_gen.go] [-pkg sys] [-check]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "-check verifies the output file is current; exit 0 current, 1 stale or error.")
}

// run executes the command with args and writes to stdout and stderr. It
// returns the process exit status.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("generate-stdlib-module-names", flag.ContinueOnError)
	fs.SetOutput(stderr)
	lib := fs.String("lib", defaultLib, "carried CPython Lib directory")
	out := fs.String("out", defaultOut, "generated Go table file")
	pkg := fs.String("pkg", defaultPkg, "package name for the generated table")
	check := fs.Bool("check", false, "verify the output is current instead of writing it")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		usage(stderr)
		return 2
	}
	names, err := buildModuleNames(*lib)
	if err != nil {
		fmt.Fprintln(stderr, "generate-stdlib-module-names:", err)
		return 1
	}
	src, err := makeGo(names, *pkg)
	if err != nil {
		fmt.Fprintln(stderr, "generate-stdlib-module-names:", err)
		return 1
	}
	if *check {
		cur, err := os.ReadFile(*out)
		if err != nil || string(cur) != string(src) {
			fmt.Fprintf(stderr, "%s is stale: run generate-stdlib-module-names -lib %s -out %s\n", *out, *lib, *out)
			return 1
		}
		fmt.Fprintf(stdout, "%s is current (%d names)\n", *out, len(names))
		return 0
	}
	changed, err := updateFile(*out, string(src))
	if err != nil {
		fmt.Fprintln(stderr, "generate-stdlib-module-names:", err)
		return 1
	}
	if changed {
		fmt.Fprintf(stdout, "%s regenerated from %s (%d names)\n", *out, *lib, len(names))
	}
	return 0
}

// main runs the command and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
