// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// usage prints the command's usage to w.
func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: freezemodule [-pkg main] [-is-package] [-check] <name> <inpath> <outpath>")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Compiles the Python file at inpath as the dotted module name and writes a Go")
	fmt.Fprintln(w, "source file at outpath holding the marshalled code object and its")
	fmt.Fprintln(w, "pytypes.RegisterFrozenModule call. -check verifies outpath is current instead of")
	fmt.Fprintln(w, "writing it; exit 0 current/success, 1 error, 2 wrong argument count.")
}

// run executes the command with args and writes to stdout and stderr. It
// returns the process exit status.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("freezemodule", flag.ContinueOnError)
	fs.SetOutput(stderr)
	pkg := fs.String("pkg", "main", "package name of the generated Go file")
	isPackage := fs.Bool("is-package", false, "mark the frozen module as a package")
	check := fs.Bool("check", false, "verify the output file is current instead of writing it")
	// Accept flags on either side of the three positional arguments: the C
	// contract is `freezemodule name inpath outpath`, so peel flags first.
	flags, positional, err := splitFlags(args, fs)
	if err != nil {
		return 2
	}
	if err := fs.Parse(flags); err != nil {
		return 2
	}
	if len(positional) != 3 {
		fmt.Fprintln(stderr, "need to specify the name, input and output paths")
		usage(stderr)
		return 2
	}
	name, inpath, outpath := positional[0], positional[1], positional[2]
	src, err := os.ReadFile(inpath)
	if err != nil {
		fmt.Fprintln(stderr, "freezemodule:", err)
		return 1
	}
	data, err := compileAndMarshal(name, string(src))
	if err != nil {
		fmt.Fprintln(stderr, "freezemodule:", err)
		return 1
	}
	out, err := renderGo(name, *isPackage, data, *pkg)
	if err != nil {
		fmt.Fprintln(stderr, "freezemodule:", err)
		return 1
	}
	if *check {
		cur, err := os.ReadFile(outpath)
		if err != nil || string(cur) != string(out) {
			fmt.Fprintf(stderr, "%s is stale: run freezemodule %s %s %s\n", outpath, name, inpath, outpath)
			return 1
		}
		fmt.Fprintf(stdout, "%s is current\n", outpath)
		return 0
	}
	if _, err := updateFile(outpath, string(out)); err != nil {
		fmt.Fprintln(stderr, "freezemodule:", err)
		return 1
	}
	return 0
}

// splitFlags partitions args into flag-like arguments and positional ones so
// that the C contract's positional order works with Go's flag package.
func splitFlags(args []string, fs *flag.FlagSet) (flags, positional []string, err error) {
	needsValue := make(map[string]bool)
	fs.VisitAll(func(f *flag.Flag) {
		if bf, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && bf.IsBoolFlag() {
			return
		}
		needsValue["-"+f.Name] = true
		needsValue["--"+f.Name] = true
	})
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if len(a) > 0 && a[0] == '-' && a != "-" {
			flags = append(flags, a)
			name := a
			if eq := strings.IndexByte(a, '='); eq >= 0 {
				name = a[:eq]
			}
			if needsValue[name] && strings.IndexByte(a, '=') < 0 {
				if i+1 >= len(args) {
					return nil, nil, fmt.Errorf("flag %s needs a value", a)
				}
				i++
				flags = append(flags, args[i])
			}
			continue
		}
		positional = append(positional, a)
	}
	return flags, positional, nil
}

// main runs the command and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
