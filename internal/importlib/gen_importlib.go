// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build ignore
// +build ignore

// gen_importlib generates the carried importlib sources from the CPython 3.15
// importlib package.
//
// Run it through `make generate-importlib`. It reads the importlib package of
// the CPython interpreter named by -python (default python3.15) and writes Go
// files that carry each module's source as a string, so the package is
// compiled into the binary and compiled by gpython's own parser and compiler
// when it is imported.
//
// The generated files are committed (see the Makefile), so a build needs no
// CPython installation.
//
// The base file named by -o (sources.go) holds the module table and the
// sourceModule type. Each module's source lines are written to sibling files
// named sources_<module>.go next to it, at most maxSourceLinesPerFile source
// lines per file, because every Go file in the repository stays under 500
// lines. A module whose source is longer than that budget is split across
// numbered part files and its Lines value joins the parts with srcJoinLines.
//
// Every module of the 3.15 importlib package is carried except the bootstrap
// halves (_bootstrap.py and _bootstrap_external.py): gpython provides
// _frozen_importlib and _frozen_importlib_external in Go
// (internal/stdlib/frozenimportlib/frozenimportlib.go), so those two sources
// would never be imported.
package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// virtualPrefix is the path prefix the carried modules report as their
// __file__. CPython's files live under the installation prefix, which does
// not exist for a gpython binary; the virtual path is absolute and keeps the
// package's __path__ and __file__ shaped like CPython's.
const virtualPrefix = "/lib/python3.15/importlib"

// maxSourceLinesPerFile is the largest number of Python source lines one
// generated Go file carries. With the file header and the variable
// declaration kept, a generated file stays well under the repository's
// 500-line Go source limit.
const maxSourceLinesPerFile = 380

// module is one carried module: its dotted name, its file relative to the
// importlib directory, and whether it is a package.
type module struct {
	name      string
	file      string
	isPackage bool
}

// modules lists the carried files in the order CPython's package defines
// them. The package itself is first so that an import of importlib registers
// the package before any submodule.
var modules = []module{
	{"importlib", "__init__.py", true},
	{"importlib._abc", "_abc.py", false},
	{"importlib.abc", "abc.py", false},
	{"importlib.machinery", "machinery.py", false},
	{"importlib.util", "util.py", false},
	{"importlib.readers", "readers.py", false},
	{"importlib.simple", "simple.py", false},
	{"importlib.resources", "resources/__init__.py", true},
	{"importlib.resources._adapters", "resources/_adapters.py", false},
	{"importlib.resources._common", "resources/_common.py", false},
	{"importlib.resources._functional", "resources/_functional.py", false},
	{"importlib.resources._itertools", "resources/_itertools.py", false},
	{"importlib.resources.abc", "resources/abc.py", false},
	{"importlib.resources.readers", "resources/readers.py", false},
	{"importlib.resources.simple", "resources/simple.py", false},
	{"importlib.metadata", "metadata/__init__.py", true},
	{"importlib.metadata._adapters", "metadata/_adapters.py", false},
	{"importlib.metadata._collections", "metadata/_collections.py", false},
	{"importlib.metadata._context", "metadata/_context.py", false},
	{"importlib.metadata._functools", "metadata/_functools.py", false},
	{"importlib.metadata._itertools", "metadata/_itertools.py", false},
	{"importlib.metadata._meta", "metadata/_meta.py", false},
	{"importlib.metadata._text", "metadata/_text.py", false},
	{"importlib.metadata._typing", "metadata/_typing.py", false},
	{"importlib.metadata.diagnose", "metadata/diagnose.py", false},
}

// part is one generated file: a named []string variable holding a slice of
// one module's source lines.
type part struct {
	// ident is the Go variable name of the line slice.
	ident string
	// file is the base name of the generated file holding the variable.
	file string
	// lines is the slice content, one entry per Python source line.
	lines []string
	// part and total describe the module's chunking, both 1 for a module
	// whose source fits in a single file.
	part  int
	total int
}

// importlibDir asks python for the directory of the importlib package.
func importlibDir(python string) (string, string, error) {
	out, err := exec.Command(python, "-c",
		"import importlib, sys; print(sys.version.split()[0]); print(importlib.__file__)").Output()
	if err != nil {
		return "", "", fmt.Errorf("running %s: %w", python, err)
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) != 2 {
		return "", "", fmt.Errorf("unexpected python output %q", string(out))
	}
	return lines[0], filepath.Dir(lines[1]), nil
}

// sourceLines splits a module's source into one entry per line, each keeping
// its trailing newline. The empty entry after a final newline is dropped, so
// concatenating the entries reproduces the source.
func sourceLines(src string) []string {
	if !strings.HasSuffix(src, "\n") {
		src += "\n"
	}
	lines := strings.SplitAfter(src, "\n")
	return lines[:len(lines)-1]
}

// quoteLines returns lines as the body of a Go interpreted string slice
// literal, one entry per Python source line, so a diff of a generated file
// stays local to the changed line.
func quoteLines(lines []string) string {
	var b strings.Builder
	b.WriteString("[]string{\n")
	for _, line := range lines {
		b.WriteString("\t")
		b.WriteString(strconv.Quote(line))
		b.WriteString(",\n")
	}
	b.WriteString("}")
	return b.String()
}

// identBase returns the Go identifier prefix for a dotted module name: one
// capitalised component per dot-separated part. A leading underscore renders
// as "Priv" so importlib._abc and importlib.abc get distinct identifiers.
func identBase(name string) string {
	var b strings.Builder
	for _, comp := range strings.Split(name, ".") {
		if strings.HasPrefix(comp, "_") {
			b.WriteString("Priv")
			comp = strings.TrimPrefix(comp, "_")
		}
		if comp == "" {
			continue
		}
		b.WriteString(strings.ToUpper(comp[:1]))
		b.WriteString(comp[1:])
	}
	return "src" + b.String()
}

// moduleParts returns the generated parts for one module: its source lines
// split into chunks of at most maxSourceLinesPerFile lines, one file each.
func moduleParts(m module, src string) []part {
	lines := sourceLines(src)
	base := identBase(m.name)
	slug := strings.ReplaceAll(m.name, ".", "_")
	total := (len(lines) + maxSourceLinesPerFile - 1) / maxSourceLinesPerFile
	if total < 1 {
		total = 1
	}
	parts := make([]part, 0, total)
	for n, start := 1, 0; n <= total; n++ {
		end := start + maxSourceLinesPerFile
		if end > len(lines) {
			end = len(lines)
		}
		p := part{
			ident: base + "Lines",
			file:  "sources_" + slug + ".go",
			lines: lines[start:end],
			part:  n,
			total: total,
		}
		if n > 1 {
			p.ident += strconv.Itoa(n)
			p.file = "sources_" + slug + "_" + strconv.Itoa(n) + ".go"
		}
		parts = append(parts, p)
		start = end
	}
	return parts
}

// writeHeader writes the licence, generation marker and package clause of a
// generated file.
//
// The marker names the CPython major.minor release, not the patch release
// the generator ran under: the carried 3.15 importlib sources are identical
// across 3.15.x, so the files do not churn when a 3.15.3 interpreter
// regenerates what a 3.15.2 interpreter wrote.
func writeHeader(w *bytes.Buffer, version string) {
	fmt.Fprintf(w, `// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Code generated by internal/importlib/gen_importlib.go; DO NOT EDIT.
// Generated from the importlib package of CPython %s.

package importlib

`, version)
}

// writePart writes one generated part file to w.
func writePart(w *bytes.Buffer, version string, m module, p part) {
	writeHeader(w, version)
	if p.total == 1 {
		fmt.Fprintf(w, "// %s holds the %d source lines of importlib module %s (%s).\n",
			p.ident, len(p.lines), m.name, m.file)
	} else {
		fmt.Fprintf(w, "// %s holds part %d of %d of the source lines of importlib module\n// %s (%s).\n",
			p.ident, p.part, p.total, m.name, m.file)
	}
	fmt.Fprintf(w, "var %s = %s\n", p.ident, quoteLines(p.lines))
}

// formatGo formats a generated file the way gofmt would and returns the
// bytes to write.
func formatGo(name string, b []byte) ([]byte, error) {
	formatted, err := format.Source(b)
	if err != nil {
		return nil, fmt.Errorf("formatting %s: %w", name, err)
	}
	return formatted, nil
}

// generate writes the base module table file to basePath and each module's
// part files next to it, returning the names of the files it wrote. The base
// file name is used as given, so it need not be sources.go.
func generate(version, dir, basePath string) ([]string, error) {
	byModule := make([][]part, 0, len(modules))
	for _, m := range modules {
		data, err := os.ReadFile(filepath.Join(dir, m.file))
		if err != nil {
			return nil, err
		}
		byModule = append(byModule, moduleParts(m, string(data)))
	}

	outDir := filepath.Dir(basePath)
	var written []string

	var base bytes.Buffer
	writeHeader(&base, version)
	fmt.Fprintf(&base, `// sourceModule is one carried importlib module.
//
// Name is the dotted module name, Path is the virtual __file__ the module
// reports (it is not a file on disk), IsPackage is true for a package and
// Lines holds the Python source, one entry per source line.
type sourceModule struct {
	Name      string
	Path      string
	IsPackage bool
	Lines     []string
}

// srcJoinLines concatenates the line slices of a module whose source is
// carried in more than one generated file, in part order.
func srcJoinLines(parts ...[]string) []string {
	var lines []string
	for _, part := range parts {
		lines = append(lines, part...)
	}
	return lines
}

// sources lists the carried modules in import order, the package first.
var sources = []sourceModule{
`)
	for i, m := range modules {
		parts := byModule[i]
		idents := make([]string, len(parts))
		for j, p := range parts {
			idents[j] = p.ident
			var buf bytes.Buffer
			writePart(&buf, version, m, p)
			formatted, err := formatGo(p.file, buf.Bytes())
			if err != nil {
				return nil, err
			}
			if err := os.WriteFile(filepath.Join(outDir, p.file), formatted, 0o644); err != nil {
				return nil, err
			}
			written = append(written, p.file)
		}
		linesExpr := idents[0]
		if len(idents) > 1 {
			linesExpr = fmt.Sprintf("srcJoinLines(%s)", strings.Join(idents, ", "))
		}
		fmt.Fprintf(&base, "\t{\n\t\tName:      %q,\n\t\tPath:      %q,\n\t\tIsPackage: %t,\n\t\tLines:     %s,\n\t},\n",
			m.name, virtualPrefix+"/"+m.file, m.isPackage, linesExpr)
	}
	fmt.Fprintf(&base, "}\n")

	formatted, err := formatGo(basePath, base.Bytes())
	if err != nil {
		return nil, err
	}
	if err := os.WriteFile(basePath, formatted, 0o644); err != nil {
		return nil, err
	}
	return append([]string{filepath.Base(basePath)}, written...), nil
}

func main() {
	python := flag.String("python", "python3.15", "the CPython 3.15 interpreter to read importlib from")
	output := flag.String("o", "sources.go", "the Go file holding the module table; the module sources go beside it")
	flag.Parse()

	version, dir, err := importlibDir(*python)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if !strings.HasPrefix(version, "3.15.") {
		fmt.Fprintf(os.Stderr, "%s is CPython %s, want 3.15.x\n", *python, version)
		os.Exit(1)
	}
	// Non-patch releases share the carried sources; naming only the major.minor
	// release in the generated marker keeps the files stable across 3.15.x.
	carriedVersion := version[:strings.LastIndex(version, ".")]
	files, err := generate(carriedVersion, dir, *output)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("  %s (%d files, CPython %s)\n", *output, len(files), version)
}
