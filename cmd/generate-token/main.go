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

// defaultTokensPath is the carried CPython token source.
const defaultTokensPath = "Grammar/Tokens"

// defaultPyOut is the carried Lib/token.py path.
const defaultPyOut = "Lib/token.py"

// defaultGoOut is the generated Go token table path.
const defaultGoOut = "internal/parser/token_table_gen.go"

// defaultGoPkg is the package name of the generated Go table.
const defaultGoPkg = "parser"

// usage prints the command's usage to w.
func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: generate-token [py|go|check] [-tokens Grammar/Tokens] [-out file] [-go-out file] [-pkg parser] [-check]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "  py     regenerate Lib/token.py (default -out)")
	fmt.Fprintln(w, "  go     regenerate the Go token table (default -go-out internal/parser/token_table_gen.go)")
	fmt.Fprintln(w, "  check  verify both files are current; exit 0 current, 1 stale")
	fmt.Fprintln(w, "-check checks both files regardless of the operation; -out overrides the")
	fmt.Fprintln(w, "Python file and -go-out the Go table.")
}

// run executes the command with args and writes to stdout and stderr. It
// returns the process exit status.
func run(args []string, stdout, stderr io.Writer) int {
	op := ""
	if len(args) > 0 && (args[0] == "py" || args[0] == "go" || args[0] == "check") {
		op = args[0]
		args = args[1:]
	}
	fs := flag.NewFlagSet("generate-token", flag.ContinueOnError)
	fs.SetOutput(stderr)
	tokensPath := fs.String("tokens", defaultTokensPath, "CPython Grammar/Tokens file")
	out := fs.String("out", "", "output file for the py operation (default Lib/token.py)")
	goOut := fs.String("go-out", defaultGoOut, "output file for the Go token table")
	pkg := fs.String("pkg", defaultGoPkg, "package name for the generated Go table")
	check := fs.Bool("check", false, "verify the outputs are current instead of writing them")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		usage(stderr)
		return 2
	}
	if *check || op == "check" {
		op = "check"
	}
	if op == "" {
		usage(stderr)
		return 2
	}
	pyOut := *out
	if pyOut == "" {
		pyOut = defaultPyOut
	}

	data, err := loadTokens(*tokensPath)
	if err != nil {
		fmt.Fprintln(stderr, "generate-token:", err)
		return 1
	}
	goSrc, err := makeGo(data, *pkg)
	if err != nil {
		fmt.Fprintln(stderr, "generate-token:", err)
		return 1
	}
	pySrc := makePy(data)

	switch op {
	case "py":
		changed, err := updateFile(pyOut, pySrc)
		if err != nil {
			fmt.Fprintln(stderr, "generate-token:", err)
			return 1
		}
		if changed {
			fmt.Fprintf(stdout, "%s regenerated from %s\n", pyOut, *tokensPath)
		}
		return 0
	case "go":
		changed, err := updateFile(*goOut, string(goSrc))
		if err != nil {
			fmt.Fprintln(stderr, "generate-token:", err)
			return 1
		}
		if changed {
			fmt.Fprintf(stdout, "%s regenerated from %s\n", *goOut, *tokensPath)
		}
		return 0
	case "check":
		stale := false
		cur, err := os.ReadFile(pyOut)
		if err != nil || string(cur) != pySrc {
			fmt.Fprintf(stderr, "%s is stale: run generate-token py -tokens %s\n", pyOut, *tokensPath)
			stale = true
		}
		goCur, err := os.ReadFile(*goOut)
		if err != nil || !equalBytes(goCur, goSrc) {
			fmt.Fprintf(stderr, "%s is stale: run generate-token go -tokens %s\n", *goOut, *tokensPath)
			stale = true
		}
		if stale {
			return 1
		}
		fmt.Fprintf(stdout, "%s and %s are current\n", pyOut, *goOut)
		return 0
	}
	usage(stderr)
	return 2
}

// main runs the command and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
