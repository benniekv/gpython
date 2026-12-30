// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	// Register the Go stdlib modules so isProvidedModule recognizes them and
	// the walker's registry matches the generated binary's engine.
	gpython "github.com/go-python/gpython"
	"github.com/go-python/gpython/internal/python"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// freezeOptions holds the parsed command options for one freeze run.
type freezeOptions struct {
	// Script is the entry script path.
	Script string
	// Output is the output executable path; empty derives it from Script.
	Output string
	// Modules are extra modules to include regardless of static imports.
	Modules []string
	// Exclude are modules (or package prefixes) not to collect.
	Exclude []string
	// Minimal embeds only the module closure instead of the root LibFS.
	Minimal bool
	// Keep leaves the staging directory on disk for inspection.
	Keep bool
	// GpythonRoot is the gpython repository root; empty discovers it.
	GpythonRoot string
}

// freezeResult reports what a freeze run collected and built.
type freezeResult struct {
	// Closure is the collected module closure.
	Closure *closure
	// StagingDir is the temporary Go module directory used for the build.
	StagingDir string
	// Output is the absolute path of the output executable.
	Output string
	// Kept reports whether StagingDir was left on disk.
	Kept bool
}

// defaultOutput derives the output name from the entry script name: the base
// name with a trailing .py removed.
func defaultOutput(script string) string {
	base := filepath.Base(script)
	base = strings.TrimSuffix(base, filepath.Ext(base))
	if base == "" || base == "." || base == string(filepath.Separator) {
		base = "a.out"
	}
	return base
}

// isGpythonRoot reports whether dir holds a go.mod for this module.
func isGpythonRoot(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "go.mod"))
	if err != nil {
		return false
	}
	for _, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "module github.com/go-python/gpython" {
			return true
		}
	}
	return false
}

// findGpythonRoot returns the gpython repository root from flagRoot when
// given, otherwise the first ancestor of the current directory that holds
// this module's go.mod.
func findGpythonRoot(flagRoot string) (string, error) {
	if flagRoot != "" {
		abs, err := filepath.Abs(flagRoot)
		if err != nil {
			return "", err
		}
		if !isGpythonRoot(abs) {
			return "", fmt.Errorf("%s is not a gpython repository (no go.mod for github.com/go-python/gpython)", abs)
		}
		return abs, nil
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	dir := cwd
	for {
		if isGpythonRoot(dir) {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	return "", fmt.Errorf("cannot find the gpython repository from %s; pass -gpython-root", cwd)
}

// discoverLibTree finds the carried Lib tree for the closure walk: the
// repository's Lib/ when -gpython-root is explicit, otherwise the phase 93
// discovery (GPYTHON_LIB, executable-relative checkout, cwd checkout), and
// finally the embedded LibFS of this freeze tool.
func discoverLibTree(root string, explicitRoot bool) (string, fs.FS, error) {
	var dir string
	if explicitRoot {
		cand := filepath.Join(root, "Lib")
		if info, err := os.Stat(cand); err == nil && info.IsDir() {
			dir = cand
		}
	} else {
		dir = python.FindCarriedLib()
	}
	if dir != "" {
		abs, err := filepath.Abs(dir)
		if err != nil {
			return "", nil, err
		}
		return abs, nil, nil
	}
	sub, err := fs.Sub(gpython.LibFS, "Lib")
	if err != nil {
		return "", nil, fmt.Errorf("embedded LibFS: %w", err)
	}
	return "", sub, nil
}

// freezeApp walks the import closure, stages the Go module, and runs go build
// once to produce the output executable.
func freezeApp(opts freezeOptions) (*freezeResult, error) {
	scriptAbs, err := filepath.Abs(opts.Script)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(scriptAbs)
	if err != nil {
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a directory, not a script", scriptAbs)
	}
	root, err := findGpythonRoot(opts.GpythonRoot)
	if err != nil {
		return nil, err
	}
	libDir, libFS, err := discoverLibTree(root, opts.GpythonRoot != "")
	if err != nil {
		return nil, err
	}
	closure, err := walkClosure(walkOptions{
		Script:       scriptAbs,
		ExtraModules: opts.Modules,
		Exclude:      opts.Exclude,
		LibDir:       libDir,
		LibFS:        libFS,
	})
	if err != nil {
		return nil, err
	}
	output := opts.Output
	if output == "" {
		output = defaultOutput(scriptAbs)
	}
	outputAbs, err := filepath.Abs(output)
	if err != nil {
		return nil, err
	}
	stagingDir, err := os.MkdirTemp("", "gpython-freeze-*")
	if err != nil {
		return nil, err
	}
	keep := opts.Keep
	cleanup := func() {
		if !keep {
			_ = os.RemoveAll(stagingDir)
		}
	}
	if _, err := stageClosure(stagingDir, closure, opts.Minimal, root); err != nil {
		cleanup()
		return nil, err
	}
	if err := runGoBuild(stagingDir, outputAbs); err != nil {
		if keep {
			return nil, fmt.Errorf("%w (staging directory kept at %s)", err, stagingDir)
		}
		cleanup()
		return nil, err
	}
	cleanup()
	return &freezeResult{
		Closure:    closure,
		StagingDir: stagingDir,
		Output:     outputAbs,
		Kept:       keep,
	}, nil
}

// runGoBuild runs the single go build invocation for a staged module. The
// compiler output is returned in the error when the build fails.
func runGoBuild(stagingDir, output string) error {
	cmd := exec.Command("go", "build", "-o", output, ".")
	cmd.Dir = stagingDir
	cmd.Env = append(os.Environ(), "GOWORK=off")
	outputText, err := cmd.CombinedOutput()
	if err != nil {
		text := strings.TrimRight(string(outputText), "\n")
		if text == "" {
			return fmt.Errorf("go build failed: %w", err)
		}
		return fmt.Errorf("go build failed: %w\n%s", err, text)
	}
	return nil
}
