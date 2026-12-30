// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// defaultOut is the phase 59 generated-table package directory.
const defaultOut = "internal/stdlib/unicodedata"

// defaultPkg is the package name of the generated tables.
const defaultPkg = "unicodedata"

// file names inside the output directory.
const (
	databaseFile = "unicodedata_gen.go"
	typeFile     = "unicodetype_gen.go"
	nameFile     = "unicodename_gen.go"
)

// usage prints the command's usage to w.
func usage(w io.Writer) {
	fmt.Fprintln(w, "usage: makeunicodedata -data DIR [-out DIR] [-pkg unicodedata] [-download] [-check] [-trace N]")
	fmt.Fprintln(w, "")
	fmt.Fprintln(w, "-data DIR    UCD files (UnicodeData-17.0.0.txt, UnicodeData-3.2.0.txt, ...);")
	fmt.Fprintln(w, "             required; -download fetches missing files from unicode.org")
	fmt.Fprintln(w, "-out DIR     generated Go package directory (default internal/stdlib/unicodedata)")
	fmt.Fprintln(w, "-check       verify the generated files are current; exit 0 current, 1 stale/error")
	fmt.Fprintln(w, "-trace N     splitbins trace level written to stderr")
}

// generateAll loads the current and old UCD versions and builds the three
// table sets.
func generateAll(dataDir string, download bool, trace int, traceOut io.Writer) (*database, *unicodetype, *nameData, error) {
	loader := &ucdLoader{dir: dataDir, download: download}
	ud, err := loader.loadUnicodeData(unidataVersion, true)
	if err != nil {
		return nil, nil, nil, err
	}
	for _, version := range oldVersions {
		old, err := loader.loadUnicodeData(version, false)
		if err != nil {
			return nil, nil, nil, fmt.Errorf("loading %s: %w", version, err)
		}
		if err := mergeOldVersion(version, ud, old); err != nil {
			return nil, nil, nil, err
		}
	}
	nd, err := makeUnicodename(ud, trace, traceOut)
	if err != nil {
		return nil, nil, nil, err
	}
	db, err := makeDatabase(ud, trace, traceOut)
	if err != nil {
		return nil, nil, nil, err
	}
	ut, err := makeUnicodetype(ud, trace, traceOut)
	if err != nil {
		return nil, nil, nil, err
	}
	return db, ut, nd, nil
}

// run executes the command with args and writes to stdout and stderr. It
// returns the process exit status.
func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("makeunicodedata", flag.ContinueOnError)
	fs.SetOutput(stderr)
	data := fs.String("data", "", "UCD data directory (required)")
	out := fs.String("out", defaultOut, "generated Go package directory")
	pkg := fs.String("pkg", defaultPkg, "package name for the generated files")
	download := fs.Bool("download", false, "download missing UCD files from unicode.org")
	check := fs.Bool("check", false, "verify the generated files are current instead of writing them")
	trace := fs.Int("trace", 0, "splitbins trace level written to stderr")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		usage(stderr)
		return 2
	}
	if *data == "" {
		fmt.Fprintln(stderr, "makeunicodedata: -data DIR is required")
		usage(stderr)
		return 1
	}
	if *download {
		if err := downloadAll(*data); err != nil {
			fmt.Fprintln(stderr, "makeunicodedata: download failed:", err)
			return 1
		}
	}
	db, ut, nd, err := generateAll(*data, *download, *trace, stderr)
	if err != nil {
		fmt.Fprintln(stderr, "makeunicodedata:", err)
		return 1
	}
	dbSrc, err := renderDatabaseGo(db, *pkg)
	if err != nil {
		fmt.Fprintln(stderr, "makeunicodedata:", err)
		return 1
	}
	typeSrc, err := renderTypeGo(ut, *pkg)
	if err != nil {
		fmt.Fprintln(stderr, "makeunicodedata:", err)
		return 1
	}
	nameSrc, err := renderNameGo(nd, *pkg)
	if err != nil {
		fmt.Fprintln(stderr, "makeunicodedata:", err)
		return 1
	}
	files := []struct {
		name    string
		content []byte
	}{
		{databaseFile, dbSrc},
		{typeFile, typeSrc},
		{nameFile, nameSrc},
	}
	summary := fmt.Sprintf("unicodedata %s: database records=%d, decomp entries=%d, decomp bytes=%d, first=%d last=%d nfc pairs=%d; type records=%d, numeric values=%d, extra casing=%d; dawg bytes=%d, names=%d, aliases=%d, named sequences=%d, derived ranges=%d",
		unidataVersion, db.UniqueProperties, db.DecompEntries, db.DecompBytes,
		db.TotalFirst, db.TotalLast, db.NFCPairs, ut.UniqueTypes, len(ut.Numeric),
		ut.ExtraCasingSize, nd.DawgSizeBytes, nd.NameCount, nd.AliasCount,
		nd.NamedSeqCount, nd.DerivedRangeNum)
	if *check {
		stale := false
		for _, f := range files {
			path := filepath.Join(*out, f.name)
			cur, err := os.ReadFile(path)
			if err != nil || string(cur) != string(f.content) {
				fmt.Fprintf(stderr, "%s is stale: run makeunicodedata -data %s -out %s\n", path, *data, *out)
				stale = true
			}
		}
		if stale {
			return 1
		}
		fmt.Fprintln(stdout, summary)
		fmt.Fprintf(stdout, "%s is current\n", *out)
		return 0
	}
	changed := 0
	for _, f := range files {
		path := filepath.Join(*out, f.name)
		written, err := writeFileIfChanged(path, string(f.content))
		if err != nil {
			fmt.Fprintln(stderr, "makeunicodedata:", err)
			return 1
		}
		if written {
			fmt.Fprintf(stdout, "%s regenerated\n", path)
			changed++
		}
	}
	fmt.Fprintln(stdout, summary)
	return 0
}

// main runs the command and exits with its status.
func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
