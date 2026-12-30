// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The tokcmp command compares the hand-written scanner with CPython.
//
// It runs the same Python source through two tokenizers:
//
//   - CPython's own tokenize module, in a CPython interpreter
//   - gpython's hand-written scanner, in this process
//
// and reports where the two disagree.
//
// The CPython interpreter is not fixed. Any CPython that the tool can
// find on the machine can be selected with the -python flag, and the
// tool reports the version it used. This matters because the token
// rules changed between versions. The soft keyword rules arrived in
// 3.10, the f-string token rules changed in 3.12, and the indentation
// rules changed in 3.9. A scanner that matches one version does not
// necessarily match another.
//
// The tool compares against every Python file it is given, or against
// a built-in corpus if no file is given.
//
// Usage:
//
//	tokcmp                     Compare the built-in corpus
//	tokcmp file.py dir/...     Compare the given files
//	tokcmp -python python3.12 Use a specific CPython
//	tokcmp -list              List the CPythons the tool found
//	tokcmp -versions          Compare against every CPython found
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

func main() {
	var (
		pythonFlag = flag.String("python", "", "The CPython interpreter to compare against, for example python3.12")
		listFlag   = flag.Bool("list", false, "List the CPython interpreters that were found, and exit")
		allFlag    = flag.Bool("versions", false, "Compare against every CPython interpreter that was found")
		quietFlag  = flag.Bool("quiet", false, "Report only the files that differ, not every file")
		corpusFlag = flag.Bool("corpus", true, "Use the built-in corpus when no file is given")
	)
	flag.Parse()

	pythons := findPythons()

	if *listFlag {
		if len(pythons) == 0 {
			fmt.Println("No CPython interpreter was found.")
			fmt.Println()
			fmt.Println("Install one, or put it on the PATH. The uv tool can fetch one:")
			fmt.Println("    uv python install 3.13")
			fmt.Println("    uv python install 3.12")
			os.Exit(1)
		}
		for _, p := range pythons {
			fmt.Printf("%-24s %s\n", p.Path, p.Version)
		}
		return
	}

	if len(pythons) == 0 {
		fmt.Println("No CPython interpreter was found, so there is nothing to compare against.")
		fmt.Println()
		fmt.Println("Install one, or put it on the PATH. The uv tool can fetch one:")
		fmt.Println("    uv python install 3.13")
		fmt.Println("    uv python install 3.12")
		os.Exit(1)
	}

	// Work out which interpreters to compare against.
	var selected []cpython
	switch {
	case *allFlag:
		selected = pythons
	case *pythonFlag != "":
		found := false
		for _, p := range pythons {
			if matchesPython(p, *pythonFlag) {
				selected = append(selected, p)
				found = true
			}
		}
		if !found {
			fmt.Printf("No CPython interpreter matched %q.\n", *pythonFlag)
			fmt.Println()
			fmt.Println("The interpreters that were found:")
			for _, p := range pythons {
				fmt.Printf("    %-24s %s\n", p.Path, p.Version)
			}
			fmt.Println()
			fmt.Println("Install another one with the uv tool:")
			fmt.Println("    uv python install 3.13")
			os.Exit(1)
		}
	default:
		// The newest interpreter that is not an alpha or a beta.
		selected = append(selected, newestStable(pythons))
	}

	// Gather the sources to compare.
	sources, err := gatherSources(flag.Args(), *corpusFlag)
	if err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
	if len(sources) == 0 {
		fmt.Println("There was nothing to compare.")
		os.Exit(1)
	}

	totalBad := 0
	for _, py := range selected {
		fmt.Printf("== %s (%s)\n", py.Path, py.Version)
		bad := compareWith(py, sources, *quietFlag)
		totalBad += bad
		fmt.Printf("   %d of %d sources differ\n", bad, len(sources))
		fmt.Println()
	}

	if totalBad > 0 {
		os.Exit(1)
	}
}

// cpython is one CPython interpreter that was found on the machine.
type cpython struct {
	Path    string
	Version string
	// Major and Minor are the version numbers, for the report.
	Major int
	Minor int
	// Pre is true for an alpha or a beta release.
	Pre bool
}

// matchesPython reports whether p matches the name the user gave.
func matchesPython(p cpython, name string) bool {
	base := filepath.Base(p.Path)
	return base == name || strings.HasPrefix(base, name) || p.Version == name
}

// newestStable returns the newest interpreter that is not a preview.
func newestStable(pythons []cpython) cpython {
	best := pythons[0]
	for _, p := range pythons[1:] {
		if p.Pre && !best.Pre {
			continue
		}
		if !p.Pre && best.Pre {
			best = p
			continue
		}
		if p.Major > best.Major || (p.Major == best.Major && p.Minor > best.Minor) {
			best = p
		}
	}
	return best
}

// findPythons returns the CPython interpreters that are on the PATH,
// and any that uv has installed.
func findPythons() []cpython {
	seen := map[string]bool{}
	var found []cpython

	add := func(path string) {
		if seen[path] {
			return
		}
		seen[path] = true
		major, minor, pre, version := probePython(path)
		if major == 0 {
			return
		}
		found = append(found, cpython{
			Path:    path,
			Version: version,
			Major:   major,
			Minor:   minor,
			Pre:     pre,
		})
	}

	// The interpreters that are on the PATH.
	for _, name := range []string{
		"python3.15", "python3.14", "python3.13", "python3.12",
		"python3.11", "python3.10", "python3.9", "python3.8",
		"python3.7", "python3.6", "python3.5", "python3.4",
		"python3", "python",
	} {
		path, err := exec.LookPath(name)
		if err != nil {
			continue
		}
		add(path)
	}

	// The interpreters that uv has installed but that are not on the
	// PATH.
	if uv, err := exec.LookPath("uv"); err == nil {
		out, err := exec.Command(uv, "python", "list", "--only-installed").Output()
		if err == nil {
			for _, line := range strings.Split(string(out), "\n") {
				for _, field := range strings.Fields(line) {
					if !strings.HasPrefix(field, "/") {
						continue
					}
					if _, err := os.Stat(field); err != nil {
						continue
					}
					add(field)
				}
			}
		}
	}

	sort.Slice(found, func(i, j int) bool {
		if found[i].Major != found[j].Major {
			return found[i].Major > found[j].Major
		}
		return found[i].Minor > found[j].Minor
	})
	return found
}

// probePython runs the interpreter and asks for its version.
func probePython(path string) (major, minor int, pre bool, version string) {
	out, err := exec.Command(path, "-c",
		"import sys; v=sys.version_info; print('%d %d %d %s' % (v.major, v.minor, v.releaselevel != 'final', sys.version.split()[0]))").Output()
	if err != nil {
		return 0, 0, false, ""
	}
	fields := strings.Fields(string(out))
	if len(fields) < 4 {
		return 0, 0, false, ""
	}
	fmt.Sscanf(fields[0], "%d", &major)
	fmt.Sscanf(fields[1], "%d", &minor)
	return major, minor, fields[2] == "True", fields[3]
}

// source is one Python file to compare.
type source struct {
	Name string
	Text string
}

// gatherSources returns the sources to compare.
func gatherSources(args []string, useCorpus bool) ([]source, error) {
	if len(args) == 0 {
		if !useCorpus {
			return nil, nil
		}
		return corpus(), nil
	}

	var out []source
	for _, arg := range args {
		info, err := os.Stat(arg)
		if err != nil {
			return nil, fmt.Errorf("%v", err)
		}
		if !info.IsDir() {
			text, err := os.ReadFile(arg)
			if err != nil {
				return nil, fmt.Errorf("%v", err)
			}
			out = append(out, source{Name: arg, Text: string(text)})
			continue
		}
		err = filepath.Walk(arg, func(path string, fi os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if fi.IsDir() || !strings.HasSuffix(path, ".py") {
				return nil
			}
			text, err := os.ReadFile(path)
			if err != nil {
				return nil
			}
			out = append(out, source{Name: path, Text: string(text)})
			return nil
		})
		if err != nil {
			return nil, fmt.Errorf("%v", err)
		}
	}
	return out, nil
}

// cpythonTokens runs CPython's tokenize module over the sources and
// returns the token text for each one.
//
// The text is compared, not the token name, because the two tokenizers
// name the same thing differently. CPython calls every operator OP and
// every keyword NAME, and keeps the source text beside it. gpython
// names the token after the source text. Comparing the text compares
// the same thing on both sides.
func cpythonTokens(py cpython, sources []source) ([][]string, error) {
	// The script is sent on the standard input, and the sources are
	// sent as JSON on the standard input too, so the script and the
	// data would collide. The script is passed with -c and the data
	// comes from the file that -c names, so the data goes to a
	// temporary file instead.
	tmp, err := os.CreateTemp("", "tokcmp-*.json")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp.Name())

	enc := json.NewEncoder(tmp)
	if err := enc.Encode(sources); err != nil {
		tmp.Close()
		return nil, err
	}
	tmp.Close()

	script := `
import io, json, sys, tokenize

with open(sys.argv[1]) as f:
    sources = json.load(f)

out = []
for src in sources:
    toks = []
    try:
        gen = tokenize.generate_tokens(io.StringIO(src["Text"]).readline)
        for t in gen:
            # A comment is not part of the token stream that the
            # parser sees.
            if t.type == tokenize.COMMENT:
                continue
            if t.type == tokenize.ENCODING:
                continue
            # An NL is a newline that does not end a logical line,
            # such as a newline inside brackets. The grammar ignores
            # it, and gpython's scanner does not produce it.
            if t.type == tokenize.NL:
                continue
            if t.type == tokenize.ENDMARKER:
                toks.append("EOF")
                break
            if t.type == tokenize.INDENT:
                toks.append("INDENT")
                continue
            if t.type == tokenize.DEDENT:
                toks.append("DEDENT")
                continue
            if t.type == tokenize.NEWLINE:
                toks.append("NEWLINE")
                continue
            # From 3.12 an f-string is tokenised into its parts.
            # gpython produces one STRING token for it. The parts are
            # joined back together here, so that the comparison is
            # against the grammar's view of the source.
            fstart = getattr(tokenize, "FSTRING_START", -1)
            fend = getattr(tokenize, "FSTRING_END", -1)
            if t.type == fstart:
                parts = [t.string]
                depth = 1
                while depth > 0:
                    t2 = next(gen, None)
                    if t2 is None:
                        break
                    parts.append(t2.string)
                    if t2.type == fstart:
                        depth += 1
                    elif t2.type == fend:
                        depth -= 1
                toks.append("".join(parts))
                continue
            toks.append(t.string)
    except Exception as e:
        toks.append("ERR:" + type(e).__name__)
    out.append(toks)

print(json.dumps(out))
`

	cmd := exec.Command(py.Path, "-c", script, tmp.Name())
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("%s: %v: %s", py.Path, err, stderr.String())
	}

	var result [][]string
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		return nil, fmt.Errorf("%s: cannot read the token output: %v", py.Path, err)
	}
	return result, nil
}

// compareWith compares the sources with the given interpreter and
// returns the number that differ.
func compareWith(py cpython, sources []source, quiet bool) int {
	cpTokens, err := cpythonTokens(py, sources)
	if err != nil {
		fmt.Printf("   ERROR %v\n", err)
		return len(sources)
	}

	bad := 0
	for i, src := range sources {
		got := scanTokens(src.Text)
		want := cpTokens[i]

		if sameTokens(got, want) {
			if !quiet {
				fmt.Printf("   ok   %s\n", src.Name)
			}
			continue
		}
		bad++
		fmt.Printf("   DIFF %s\n", src.Name)
		printDiff(want, got)
	}
	return bad
}

// sameTokens reports whether the two token streams are the same.
func sameTokens(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// printDiff prints the first place where the two token streams differ.
func printDiff(want, got []string) {
	n := len(want)
	if len(got) < n {
		n = len(got)
	}
	at := n
	for i := 0; i < n; i++ {
		if want[i] != got[i] {
			at = i
			break
		}
	}
	start := at - 3
	if start < 0 {
		start = 0
	}
	fmt.Printf("        first difference at token %d\n", at)
	fmt.Printf("        cpython: %s\n", strings.Join(want[start:min(at+4, len(want))], " "))
	fmt.Printf("        gpython: %s\n", strings.Join(got[start:min(at+4, len(got))], " "))
	if len(want) != len(got) {
		fmt.Printf("        length: cpython %d, gpython %d\n", len(want), len(got))
	}
}

// min returns the smaller of two ints.
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// readLines reads a file and returns its lines. It is used by the
// corpus.
func readLines(path string) []string {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	s := bufio.NewScanner(f)
	for s.Scan() {
		out = append(out, s.Text())
	}
	return out
}
