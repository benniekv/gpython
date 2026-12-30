// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command pegen is the Go port of CPython's pegen CLI.  In phase 87 it
// implements the grammar front end: "pegen dump grammar [tokens]" parses a
// .gram file, validates it and prints its clean grammar in pegen's format.
// The c and python generators are deferred to phase 88 and report an error.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/go-python/gpython/parser/pegen"
)

// usage prints the command's usage to w.
func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: pegen dump <grammar> [tokens]")
	fmt.Fprintln(w, "       pegen -dump <grammar> [tokens]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "The c and python generator targets are implemented in phase 88.")
}

// run executes the command with args and writes to stdout and stderr.  It
// returns the process exit status.
func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		usage(stderr)
		return 2
	}
	switch args[0] {
	case "-h", "--help", "help":
		usage(stdout)
		return 0
	case "c", "python", "generate":
		fmt.Fprintln(stderr, "pegen: the c and python generator backends are not implemented until phase 88 of the Go pegen port")
		return 1
	case "dump", "-dump", "--dump":
		args = args[1:]
	default:
		usage(stderr)
		return 2
	}
	if len(args) < 1 || len(args) > 2 {
		usage(stderr)
		return 2
	}

	g, err := pegen.ParseFile(args[0])
	if err != nil {
		fmt.Fprintln(stderr, "pegen:", err)
		return 1
	}
	var tokens *pegen.TokenDefinitions
	if len(args) == 2 {
		data, err := os.ReadFile(args[1])
		if err != nil {
			fmt.Fprintln(stderr, "pegen:", err)
			return 1
		}
		tokens, err = pegen.ParseTokens(data)
		if err != nil {
			fmt.Fprintln(stderr, "pegen:", err)
			return 1
		}
	}
	if err := pegen.ValidateRuleNames(g); err != nil {
		fmt.Fprintln(stderr, "pegen:", err)
		return 1
	}
	if tokens != nil {
		if err := pegen.ValidateReferences(g, tokens); err != nil {
			fmt.Fprintln(stderr, "pegen:", err)
			return 1
		}
	}
	if err := pegen.ValidateGrammar(g); err != nil {
		fmt.Fprintln(stderr, "pegen:", err)
		return 1
	}
	fmt.Fprint(stdout, g.DumpClean())
	return 0
}

// main runs the command.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
