// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Command pegen is the Go port of CPython's pegen CLI.  "pegen dump" parses a
// .gram file, validates it and prints its clean grammar in pegen's format;
// "pegen generate" writes a Go parser for the grammar.  The C and Python
// backends of CPython's pegen are not part of the Go port.
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-python/gpython/internal/pegen"
)

// usage prints the command's usage to w.
func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: pegen dump <grammar> [tokens]")
	fmt.Fprintln(w, "       pegen generate [-pkg name] [-o file] [-skip-actions] [-memo-all] [-concurrency mode] <grammar> [tokens]")
	fmt.Fprintln(w, "       pegen -dump <grammar> [tokens]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "generate writes a Go parser for the grammar to -o, or to stdout when -o is")
	fmt.Fprintln(w, "omitted.  -pkg names the generated package (default main); -skip-actions")
	fmt.Fprintln(w, "emits no action calls; -memo-all memoizes every rule; -concurrency selects")
	fmt.Fprintln(w, "off, a, ab (default) or abc; -memo-all memoizes every rule.")
	fmt.Fprintln(w, "The c and python backends of CPython's pegen are not part of the Go port.")
}

// usageGenerate prints the generate subcommand's usage to w.
func usageGenerate(w io.Writer) {
	fmt.Fprintln(w, "usage: pegen generate [-pkg name] [-o file] [-skip-actions] [-memo-all] [-concurrency off|a|ab|abc] <grammar> [tokens]")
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
	case "c", "python":
		fmt.Fprintln(stderr, "pegen: the c and python backends are not part of the Go port; the Go backend landed in phase 88 of the pegen port (use 'pegen generate')")
		return 1
	case "generate":
		return runGenerate(args[1:], stdout, stderr)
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

// runGenerate implements "pegen generate": it parses the grammar, validates
// and lowers it, writes the Go parser to the -o file or to stdout, and
// returns the process exit status.
func runGenerate(args []string, stdout, stderr io.Writer) int {
	pkg := "main"
	outFile := ""
	concurrency := "ab"
	skipActions := false
	memoAll := false
	var pos []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "-pkg" || a == "--pkg":
			if i+1 >= len(args) {
				usageGenerate(stderr)
				return 2
			}
			i++
			pkg = args[i]
		case strings.HasPrefix(a, "-pkg="):
			pkg = strings.TrimPrefix(a, "-pkg=")
		case strings.HasPrefix(a, "--pkg="):
			pkg = strings.TrimPrefix(a, "--pkg=")
		case a == "-o" || a == "--output":
			if i+1 >= len(args) {
				usageGenerate(stderr)
				return 2
			}
			i++
			outFile = args[i]
		case strings.HasPrefix(a, "-o="):
			outFile = strings.TrimPrefix(a, "-o=")
		case strings.HasPrefix(a, "--output="):
			outFile = strings.TrimPrefix(a, "--output=")
		case a == "-skip-actions":
			skipActions = true
		case a == "-memo-all":
			memoAll = true
		case a == "-concurrency":
			if i+1 >= len(args) {
				usageGenerate(stderr)
				return 2
			}
			i++
			concurrency = args[i]
		case strings.HasPrefix(a, "-concurrency="):
			concurrency = strings.TrimPrefix(a, "-concurrency=")
		case strings.HasPrefix(a, "-"):
			fmt.Fprintf(stderr, "pegen: unknown flag %s\n", a)
			usageGenerate(stderr)
			return 2
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) < 1 || len(pos) > 2 {
		usageGenerate(stderr)
		return 2
	}
	g, err := pegen.ParseFile(pos[0])
	if err != nil {
		fmt.Fprintln(stderr, "pegen:", err)
		return 1
	}
	var tokens *pegen.TokenDefinitions
	if len(pos) == 2 {
		data, err := os.ReadFile(pos[1])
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
	opts := pegen.GenerateOptions{
		Pkg:         pkg,
		Source:      filepath.Base(pos[0]),
		SkipActions: skipActions,
		Concurrency: concurrency,
		MemoAll:     memoAll,
	}
	// The pegen package is the self-hosting target: its grammar model types
	// are the Go types in this package.
	if pkg == "pegen" {
		opts.TypeMap = pegen.MetaTypes()
		opts.RuleTypes = pegen.MetaRuleTypes()
	}
	var buf bytes.Buffer
	if err := pegen.Generate(&buf, g, tokens, opts); err != nil {
		fmt.Fprintln(stderr, "pegen:", err)
		return 1
	}
	if outFile != "" {
		if err := os.WriteFile(outFile, buf.Bytes(), 0644); err != nil {
			fmt.Fprintln(stderr, "pegen:", err)
			return 1
		}
		return 0
	}
	if _, err := stdout.Write(buf.Bytes()); err != nil {
		fmt.Fprintln(stderr, "pegen:", err)
		return 1
	}
	return 0
}

// main runs the command.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
