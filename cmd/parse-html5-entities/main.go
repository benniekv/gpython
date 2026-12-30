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

// defaultJSON is the vendored pinned WHATWG entities.json snapshot.
const defaultJSON = "cmd/parse-html5-entities/testdata/entities.json"

// defaultFile is the carried Lib/html/entities.py file.
const defaultFile = "Lib/html/entities.py"

// usage prints the command's usage to w.
func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: parse-html5-entities [-json cmd/parse-html5-entities/testdata/entities.json] [-file Lib/html/entities.py] [-check | -create | -patch]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "  -check   verify the carried file matches the pinned snapshot (default)")
	fmt.Fprintln(w, "  -create  print the generated html5 section to stdout")
	fmt.Fprintln(w, "  -patch   rewrite the html5 section in the carried file")
	fmt.Fprintln(w, "Exit 0 current/success, 1 diff or error.")
}

// run executes the command with args and writes to stdout and stderr. It
// returns the process exit status.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("parse-html5-entities", flag.ContinueOnError)
	fs.SetOutput(stderr)
	jsonPath := fs.String("json", defaultJSON, "local entities.json snapshot")
	file := fs.String("file", defaultFile, "html entities.py file")
	check := fs.Bool("check", false, "verify the file matches the snapshot (default)")
	create := fs.Bool("create", false, "print the generated section to stdout")
	patch := fs.Bool("patch", false, "rewrite the carried file's html5 section")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		usage(stderr)
		return 2
	}
	modes := 0
	for _, on := range []bool{*check, *create, *patch} {
		if on {
			modes++
		}
	}
	if modes > 1 {
		usage(stderr)
		return 2
	}
	newEntities, err := loadEntitiesJSON(*jsonPath)
	if err != nil {
		fmt.Fprintln(stderr, "parse-html5-entities:", err)
		return 1
	}
	if *create {
		fmt.Fprint(stdout, renderSection(newEntities))
		return 0
	}
	if *patch {
		if _, err := patchFile(*file, newEntities); err != nil {
			fmt.Fprintln(stderr, "parse-html5-entities:", err)
			return 1
		}
		return 0
	}
	content, err := os.ReadFile(*file)
	if err != nil {
		fmt.Fprintln(stderr, "parse-html5-entities:", err)
		return 1
	}
	oldSection, err := extractSection(string(content))
	if err != nil {
		fmt.Fprintln(stderr, "parse-html5-entities:", err)
		return 1
	}
	if oldSection == renderSection(newEntities) {
		fmt.Fprintln(stdout, "The current dictionary is updated.")
		return 0
	}
	oldEntities, err := parseEntitiesFromPy(string(content))
	if err != nil {
		fmt.Fprintln(stderr, "parse-html5-entities:", err)
		return 1
	}
	fmt.Fprint(stdout, compareEntities(oldEntities, newEntities))
	fmt.Fprintln(stdout, "Run \"generate\" with -patch to update the file or -create to see the generated dictionary.")
	return 1
}

// main runs the command and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
