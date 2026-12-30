// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package main implements generate-sre-constants, the Go port of CPython's
// Tools/build/generate_sre_constants.py. It reads Lib/re/_constants.py and
// emits the Go _sre opcode, position, category and flag constants.
package main

import (
	"fmt"
	"os"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// sreConstants is the data read from Lib/re/_constants.py.
type sreConstants struct {
	// Magic is the SRE_MAGIC value.
	Magic int
	// Opcodes are the opcode names in token-value order.
	Opcodes []string
	// Atcodes are the position names in value order.
	Atcodes []string
	// Chcodes are the category names in value order.
	Chcodes []string
	// Flags are the SRE_FLAG_* names and values sorted by value then name.
	Flags []namedValue
	// Infos are the SRE_INFO_* names and values sorted by value then name.
	Infos []namedValue
}

// namedValue is a named constant assignment from Lib/re/_constants.py.
type namedValue struct {
	Name  string
	Value int
}

// loadSREConstants reads and parses Lib/re/_constants.py without executing it.
func loadSREConstants(path string) (*sreConstants, error) {
	src, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseSREConstants(string(src), path)
}

// parseSREConstants parses the literal assignments of Lib/re/_constants.py.
//
// The file is Python source, but the generator only needs MAGIC, the
// _makecodes(...) lists and the SRE_FLAG_*/SRE_INFO_* integer assignments. It
// parses those directly so no Python interpreter is involved.
func parseSREConstants(src, path string) (*sreConstants, error) {
	magic, err := parseMagic(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	opcodes, err := parseMakeCodes(src, "OPCODES")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if deleteLastTwo(src, "OPCODES") {
		if len(opcodes) < 2 {
			return nil, fmt.Errorf("%s: OPCODES has fewer than two entries to delete", path)
		}
		opcodes = opcodes[:len(opcodes)-2]
	}
	atcodes, err := parseMakeCodes(src, "ATCODES")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	chcodes, err := parseMakeCodes(src, "CHCODES")
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	flags, infos, err := parseFlags(src)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := checkContiguous("OPCODES", opcodes); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := checkContiguous("ATCODES", atcodes); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if err := checkContiguous("CHCODES", chcodes); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(opcodes) == 0 {
		return nil, fmt.Errorf("%s: OPCODES is empty", path)
	}
	return &sreConstants{
		Magic:   magic,
		Opcodes: opcodes,
		Atcodes: atcodes,
		Chcodes: chcodes,
		Flags:   flags,
		Infos:   infos,
	}, nil
}

// parseMagic finds the integer MAGIC assignment.
func parseMagic(src string) (int, error) {
	re := regexp.MustCompile(`(?m)^MAGIC[ \t]*=[ \t]*([0-9]+)[ \t]*(?:#.*)?$`)
	m := re.FindStringSubmatch(src)
	if m == nil {
		return 0, fmt.Errorf("MAGIC assignment not found")
	}
	v, err := strconv.Atoi(m[1])
	if err != nil {
		return 0, fmt.Errorf("bad MAGIC value %q: %w", m[1], err)
	}
	return v, nil
}

// parseMakeCodes parses the string arguments of a `NAME = _makecodes(...)`
// assignment. Comments and blank space between the strings are ignored.
func parseMakeCodes(src, name string) ([]string, error) {
	re := regexp.MustCompile(`(?m)^` + regexp.QuoteMeta(name) + `[ \t]*=[ \t]*_makecodes[ \t]*\(`)
	loc := re.FindStringIndex(src)
	if loc == nil {
		return nil, fmt.Errorf("%s = _makecodes(...) not found", name)
	}
	rest := src[loc[1]:]
	var names []string
	for i := 0; i < len(rest); {
		c := rest[i]
		switch {
		case c == ')':
			return names, nil
		case c == '#':
			for i < len(rest) && rest[i] != '\n' {
				i++
			}
		case c == '\'' || c == '"':
			lit, next, err := readPythonString(rest, i)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			names = append(names, lit)
			i = next
		case c == ' ' || c == '\t' || c == '\n' || c == '\r' || c == ',':
			i++
		default:
			return nil, fmt.Errorf("%s: unexpected character %q in _makecodes", name, c)
		}
	}
	return nil, fmt.Errorf("%s = _makecodes(...) is not terminated", name)
}

// readPythonString reads a single- or double-quoted Python string literal at
// s[i]. Only the escapes that appear in _constants.py (none, in practice) are
// decoded.
func readPythonString(s string, i int) (string, int, error) {
	quote := s[i]
	i++
	var b strings.Builder
	for i < len(s) {
		c := s[i]
		if c == quote {
			return b.String(), i + 1, nil
		}
		if c == '\n' {
			return "", i, fmt.Errorf("unterminated string literal")
		}
		if c == '\\' && i+1 < len(s) {
			i++
			switch s[i] {
			case '\\', '\'', '"':
				b.WriteByte(s[i])
			case 'n':
				b.WriteByte('\n')
			case 't':
				b.WriteByte('\t')
			default:
				b.WriteByte(s[i])
			}
			i++
			continue
		}
		b.WriteByte(c)
		i++
	}
	return "", i, fmt.Errorf("unterminated string literal")
}

// deleteLastTwo reports whether src contains `del NAME[-2:]`.
func deleteLastTwo(src, name string) bool {
	re := regexp.MustCompile(`(?m)^del[ \t]+` + regexp.QuoteMeta(name) + `\[-2:\]`)
	return re.MatchString(src)
}

// parseFlags reads the SRE_FLAG_* and SRE_INFO_* integer assignments, sorted
// by value and then name as generate_sre_constants.py's dump2 does.
func parseFlags(src string) ([]namedValue, []namedValue, error) {
	lineRe := regexp.MustCompile(`(?m)^(SRE_(?:FLAG|INFO)_[A-Z0-9_]+)[ \t]*=[ \t]*([0-9]+)[ \t]*(?:#.*)?$`)
	var flags, infos []namedValue
	for _, m := range lineRe.FindAllStringSubmatch(src, -1) {
		v, err := strconv.Atoi(m[2])
		if err != nil {
			return nil, nil, fmt.Errorf("bad value for %s: %w", m[1], err)
		}
		nv := namedValue{Name: m[1], Value: v}
		if strings.HasPrefix(m[1], "SRE_FLAG_") {
			flags = append(flags, nv)
		} else {
			infos = append(infos, nv)
		}
	}
	sortNamedValues(flags)
	sortNamedValues(infos)
	return flags, infos, nil
}

// sortNamedValues orders values by Value then Name.
func sortNamedValues(vs []namedValue) {
	sort.Slice(vs, func(i, j int) bool {
		if vs[i].Value != vs[j].Value {
			return vs[i].Value < vs[j].Value
		}
		return vs[i].Name < vs[j].Name
	})
}

// checkContiguous verifies that the slice index equals the opcode id, which is
// the invariant generate_sre_constants.py asserts in dump_gotos.
func checkContiguous(name string, names []string) error {
	if len(names) == 0 {
		return fmt.Errorf("%s is empty", name)
	}
	seen := make(map[string]bool, len(names))
	for i, n := range names {
		if seen[n] {
			return fmt.Errorf("%s has duplicate name %q", name, n)
		}
		seen[n] = true
		if i < 0 {
			return fmt.Errorf("%s has negative id", name)
		}
	}
	return nil
}
