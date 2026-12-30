// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package main implements generate-stdlib-module-names, the Go port of
// CPython's Tools/build/generate_stdlib_module_names.python. It builds the sorted
// sys.stdlib_module_names list from Lib/ and the Go-provided module table and
// emits the Go table used by the sys module.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	_ "github.com/go-python/gpython/internal/importlib"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// ignoreNames is CPython's IGNORE set from
// Tools/build/generate_stdlib_module_names.python.
var ignoreNames = map[string]bool{
	"__init__":            true,
	"__pycache__":         true,
	"site-packages":       true,
	"__hello__":           true,
	"__phello__":          true,
	"__hello_alias__":     true,
	"__phello_alias__":    true,
	"__hello_only__":      true,
	"_ctypes_test":        true,
	"_testbuffer":         true,
	"_testcapi":           true,
	"_testclinic":         true,
	"_testclinic_limited": true,
	"_testconsole":        true,
	"_testimportmultiple": true,
	"_testinternalcapi":   true,
	"_testlimitedcapi":    true,
	"_testmultiphase":     true,
	"_testsinglephase":    true,
	"_xxtestfuzz":         true,
	"idlelib.idle_test":   true,
	"test":                true,
	"xxlimited":           true,
	"xxlimited_35":        true,
	"xxlimited_3_13":      true,
	"xxsubtype":           true,
}

// allowTestModules is CPython's ALLOW_TEST_MODULES set.
var allowTestModules = map[string]bool{
	"doctest":  true,
	"unittest": true,
}

// scanLib collects top-level Lib/*.py module names and the names of
// directories directly containing at least one .py file.
func scanLib(libDir string) (map[string]bool, error) {
	entries, err := os.ReadDir(libDir)
	if err != nil {
		return nil, err
	}
	names := make(map[string]bool)
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			if ignoreNames[name] {
				continue
			}
			children, err := os.ReadDir(filepath.Join(libDir, name))
			if err != nil {
				return nil, err
			}
			for _, child := range children {
				if !child.IsDir() && strings.HasSuffix(child.Name(), ".py") {
					names[name] = true
					break
				}
			}
			continue
		}
		if strings.HasSuffix(name, ".py") {
			names[strings.TrimSuffix(name, ".py")] = true
		}
	}
	return names, nil
}

// goProvidedNames returns the module names registered by gpython's Go
// packages: the builtin/inittab table plus the top-level importlib module
// registered as carried source.
//
// The blank imports of internal/stdlib and internal/importlib in this file
// run their init() functions so pytypes.Inittab() and pytypes.GetModuleImpl see the
// entire Go-provided table.
func goProvidedNames() []string {
	var names []string
	for _, entry := range pytypes.Inittab() {
		names = append(names, entry.Name)
	}
	if pytypes.GetModuleImpl("importlib") != nil {
		names = append(names, "importlib")
	}
	return names
}

// buildModuleNames unions the Lib/ scan and the Go-provided names, applies the
// ignore rules and the sanity checks, and returns the sorted list.
func buildModuleNames(libDir string) ([]string, error) {
	names, err := scanLib(libDir)
	if err != nil {
		return nil, err
	}
	for _, name := range goProvidedNames() {
		names[name] = true
	}
	for name := range names {
		packageName := strings.SplitN(name, ".", 2)[0]
		if ignoreNames[packageName] {
			delete(names, name)
		}
	}
	for name := range names {
		if strings.Contains(name, ".") {
			return nil, fmt.Errorf("sub-modules must not be listed: %s", name)
		}
		if (strings.Contains(name, "test") || strings.Contains(name, "xx")) && !allowTestModules[name] {
			return nil, fmt.Errorf("test modules must not be listed: %s", name)
		}
	}
	out := make([]string, 0, len(names))
	for name := range names {
		out = append(out, name)
	}
	sort.Strings(out)
	return out, nil
}
