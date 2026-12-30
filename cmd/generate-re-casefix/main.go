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

// defaultOut is the carried CPython case-fix module.
const defaultOut = "Lib/re/_casefix.py"

// defaultGoOut is the generated Go table in the phase 54 _sre package.
const defaultGoOut = "internal/stdlib/sre/casefix_gen.go"

// defaultData is the vendored pinned Unicode 17.0.0 UCD directory.
const defaultData = "cmd/generate-re-casefix/testdata/ucd"

// defaultPkg is the package name of the generated Go table.
const defaultPkg = "sre"

// usage prints the command's usage to w.
func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: generate-re-casefix [-out Lib/re/_casefix.py] [-go-out internal/stdlib/sre/casefix_gen.go] [-data DIR] [-pkg sre] [-check]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "-check verifies both the Python module and Go table are current; exit 0 current, 1 stale or error.")
}

// run executes the command with args and writes to stdout and stderr. It
// returns the process exit status.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("generate-re-casefix", flag.ContinueOnError)
	fs.SetOutput(stderr)
	out := fs.String("out", defaultOut, "Lib/re/_casefix.py output file")
	goOut := fs.String("go-out", defaultGoOut, "generated Go table output file")
	data := fs.String("data", defaultData, "UCD directory holding UnicodeData.txt and SpecialCasing.txt")
	pkg := fs.String("pkg", defaultPkg, "package name for the generated Go table")
	check := fs.Bool("check", false, "verify the outputs are current instead of writing them")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		usage(stderr)
		return 2
	}
	db, err := loadUCD(*data)
	if err != nil {
		fmt.Fprintln(stderr, "generate-re-casefix:", err)
		return 1
	}
	mapping, bad, err := computeExtraCases(db)
	if err != nil {
		fmt.Fprintln(stderr, "generate-re-casefix:", err)
		return 1
	}
	if len(bad) > 0 {
		fmt.Fprint(stderr, formatBadCases(db, bad))
		return 1
	}
	pySrc := makePy(db, mapping)
	goSrc, err := makeGo(mapping, *pkg)
	if err != nil {
		fmt.Fprintln(stderr, "generate-re-casefix:", err)
		return 1
	}
	if *check {
		stale := false
		cur, err := os.ReadFile(*out)
		if err != nil || string(cur) != pySrc {
			fmt.Fprintf(stderr, "%s is stale: run generate-re-casefix -out %s\n", *out, *out)
			stale = true
		}
		goCur, err := os.ReadFile(*goOut)
		if err != nil || string(goCur) != string(goSrc) {
			fmt.Fprintf(stderr, "%s is stale: run generate-re-casefix -go-out %s\n", *goOut, *goOut)
			stale = true
		}
		if stale {
			return 1
		}
		fmt.Fprintf(stdout, "%s and %s are current\n", *out, *goOut)
		return 0
	}
	changed, err := updateFile(*out, pySrc)
	if err != nil {
		fmt.Fprintln(stderr, "generate-re-casefix:", err)
		return 1
	}
	if changed {
		fmt.Fprintf(stdout, "%s regenerated\n", *out)
	}
	changed, err = updateFile(*goOut, string(goSrc))
	if err != nil {
		fmt.Fprintln(stderr, "generate-re-casefix:", err)
		return 1
	}
	if changed {
		fmt.Fprintf(stdout, "%s regenerated\n", *goOut)
	}
	return 0
}

// main runs the command and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
