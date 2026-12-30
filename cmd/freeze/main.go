// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package main implements freeze, a gpython-native equivalent of CPython's
// Tools/freeze. It walks a Python entry script's static import closure,
// stages a temporary Go module that embeds the collected sources with
// //go:embed, and runs go build to produce a single executable.
//
// Recorded deviations from CPython's Tools/freeze:
//   - only static imports are followed; dynamic imports are recorded as
//     warnings and must be listed by hand with -m;
//   - gpython has no C extensions, so the Go stdlib modules are linked into
//     the binary and no C compiler or libpython is involved;
//   - the Go toolchain (not a C compiler) is required on the build machine;
//   - the frozen program does not have a JIT.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

// errUsage reports a command-line usage error; run maps it to exit status 2.
var errUsage = errors.New("usage error")

// stringList is a repeatable string command-line flag.
type stringList []string

// String implements flag.Value and joins the collected values with commas.
func (s *stringList) String() string { return strings.Join(*s, ",") }

// Set implements flag.Value and appends v to the list.
func (s *stringList) Set(v string) error {
	*s = append(*s, v)
	return nil
}

// usage prints the command's usage to w.
func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: freeze [flags] script.py [module...]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Freeze a Python application and its static import closure into one Go executable.")
	fmt.Fprintln(w, "Positional modules after script.py are extra modules to include, like -m.")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  -o file           output executable (default: script name without .py)")
	fmt.Fprintln(w, "  -m module         extra module to include (repeatable)")
	fmt.Fprintln(w, "  -x module         module to exclude (repeatable)")
	fmt.Fprintln(w, "  -minimal          embed only the module closure, not the root gpython LibFS")
	fmt.Fprintln(w, "  -keep             keep the temporary staging directory for inspection")
	fmt.Fprintln(w, "  -gpython-root dir gpython repository root when it cannot be found from the cwd")
}

// parseOptions parses the command-line arguments into freeze options.
func parseOptions(args []string, stderr io.Writer) (freezeOptions, error) {
	fs := flag.NewFlagSet("freeze", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() { usage(stderr) }
	output := fs.String("o", "", "output executable (default derived from the script name)")
	var modules, exclude stringList
	fs.Var(&modules, "m", "extra module to include (repeatable)")
	fs.Var(&exclude, "x", "module to exclude (repeatable)")
	minimal := fs.Bool("minimal", false, "embed only the module closure instead of the root gpython LibFS")
	keep := fs.Bool("keep", false, "keep the temporary staging directory")
	root := fs.String("gpython-root", "", "gpython repository root when it cannot be found from the cwd")
	if err := fs.Parse(args); err != nil {
		return freezeOptions{}, err
	}
	pos := fs.Args()
	if len(pos) == 0 {
		usage(stderr)
		return freezeOptions{}, errUsage
	}
	modules = append(modules, pos[1:]...)
	return freezeOptions{
		Script:      pos[0],
		Output:      *output,
		Modules:     []string(modules),
		Exclude:     []string(exclude),
		Minimal:     *minimal,
		Keep:        *keep,
		GpythonRoot: *root,
	}, nil
}

// run executes the command with args and writes to stdout and stderr. It
// returns the process exit status: 0 success, 1 freeze or build error, 2
// usage error.
func run(args []string, stdout, stderr io.Writer) int {
	opts, err := parseOptions(args, stderr)
	if err != nil {
		return 2
	}
	res, err := freezeApp(opts)
	if err != nil {
		fmt.Fprintln(stderr, "freeze:", err)
		return 1
	}
	fmt.Fprintf(stdout, "wrote %s (%d app files, %d lib files)\n",
		res.Output, len(res.Closure.AppFiles), len(res.Closure.LibFiles))
	if res.Kept {
		fmt.Fprintf(stdout, "kept staging directory %s\n", res.StagingDir)
	}
	return 0
}

// main runs the command and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
