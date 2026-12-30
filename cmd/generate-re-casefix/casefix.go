// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package main implements generate-re-casefix, the Go port of CPython's
// Tools/build/generate_re_casefix.py. It generates or checks Lib/re/_casefix.py
// and the Go case-folding equivalence table.
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

// ucdRecord is the part of a UnicodeData.txt row this generator needs.
type ucdRecord struct {
	name  string
	gc    string
	upper rune // simple uppercase mapping, 0 when absent
	lower rune // simple lowercase mapping, 0 when absent
}

// ucdDB holds the Unicode data needed to reproduce Python's single-character
// str.upper()/str.lower() and unicodedata.name() over the full code space.
type ucdDB struct {
	recs      []ucdRecord
	has       []bool
	upperFull map[int][]rune
	lowerFull map[int][]rune
}

// loadUCD reads UnicodeData.txt and SpecialCasing.txt from dir.
func loadUCD(dir string) (*ucdDB, error) {
	db := &ucdDB{
		recs:      make([]ucdRecord, 0x110000),
		has:       make([]bool, 0x110000),
		upperFull: make(map[int][]rune),
		lowerFull: make(map[int][]rune),
	}
	if err := db.loadUnicodeData(filepath.Join(dir, "UnicodeData.txt")); err != nil {
		return nil, err
	}
	if err := db.loadSpecialCasing(filepath.Join(dir, "SpecialCasing.txt")); err != nil {
		return nil, err
	}
	return db, nil
}

// loadUnicodeData parses the 15-field rows of UnicodeData.txt.
func (db *ucdDB) loadUnicodeData(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1024*1024), 1024*1024)
	lineno := 0
	for sc.Scan() {
		lineno++
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, ";")
		if len(fields) < 15 {
			return fmt.Errorf("%s:%d: expected 15 fields, got %d", path, lineno, len(fields))
		}
		cp, err := strconv.ParseInt(strings.TrimSpace(fields[0]), 16, 32)
		if err != nil || cp < 0 || cp >= 0x110000 {
			return fmt.Errorf("%s:%d: bad code point %q", path, lineno, fields[0])
		}
		rec := ucdRecord{
			name: strings.TrimSpace(fields[1]),
			gc:   strings.TrimSpace(fields[2]),
		}
		rec.upper, err = parseOptCodePoint(strings.TrimSpace(fields[12]))
		if err != nil {
			return fmt.Errorf("%s:%d: bad simple uppercase mapping: %w", path, lineno, err)
		}
		rec.lower, err = parseOptCodePoint(strings.TrimSpace(fields[13]))
		if err != nil {
			return fmt.Errorf("%s:%d: bad simple lowercase mapping: %w", path, lineno, err)
		}
		db.recs[cp] = rec
		db.has[cp] = true
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return nil
}

// parseOptCodePoint parses an optional hex code point field; empty means 0.
func parseOptCodePoint(s string) (rune, error) {
	if s == "" {
		return 0, nil
	}
	v, err := strconv.ParseInt(s, 16, 32)
	if err != nil {
		return 0, err
	}
	return rune(v), nil
}

// loadSpecialCasing parses the unconditional entries of SpecialCasing.txt.
// Conditional entries (a non-empty fifth field) are ignored, matching
// makeunicodedata.py's special_casing table.
func (db *ucdDB) loadSpecialCasing(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	lineno := 0
	for sc.Scan() {
		lineno++
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, ";")
		if len(fields) < 4 {
			return fmt.Errorf("%s:%d: expected at least 4 fields, got %d", path, lineno, len(fields))
		}
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		if len(fields) >= 5 && fields[4] != "" {
			continue
		}
		cp, err := parseOptCodePoint(fields[0])
		if err != nil {
			return fmt.Errorf("%s:%d: bad code point %q", path, lineno, fields[0])
		}
		lower, err := parseCodePointList(fields[1])
		if err != nil {
			return fmt.Errorf("%s:%d: bad lowercase mapping: %w", path, lineno, err)
		}
		upper, err := parseCodePointList(fields[3])
		if err != nil {
			return fmt.Errorf("%s:%d: bad uppercase mapping: %w", path, lineno, err)
		}
		db.lowerFull[int(cp)] = lower
		db.upperFull[int(cp)] = upper
	}
	if err := sc.Err(); err != nil {
		return err
	}
	return nil
}

// parseCodePointList parses a space-separated list of hex code points.
func parseCodePointList(s string) ([]rune, error) {
	if s == "" {
		return nil, nil
	}
	parts := strings.Fields(s)
	out := make([]rune, 0, len(parts))
	for _, p := range parts {
		v, err := strconv.ParseInt(p, 16, 32)
		if err != nil {
			return nil, err
		}
		out = append(out, rune(v))
	}
	return out, nil
}

// upper returns Python's single-character str.upper() for c.
func (db *ucdDB) upper(c rune) []rune {
	if m, ok := db.upperFull[int(c)]; ok {
		return m
	}
	if db.has[c] && db.recs[c].upper != 0 {
		return []rune{db.recs[c].upper}
	}
	return []rune{c}
}

// lower returns Python's single-character str.lower() for c.
func (db *ucdDB) lower(c rune) []rune {
	if m, ok := db.lowerFull[int(c)]; ok {
		return m
	}
	if db.has[c] && db.recs[c].lower != 0 {
		return []rune{db.recs[c].lower}
	}
	return []rune{c}
}

// name returns unicodedata.name(chr(c), default) with CPython's fallback.
func (db *ucdDB) name(c rune) string {
	if c >= 0 && c < 0x110000 && db.has[c] {
		n := db.recs[c].name
		if n != "" && !strings.HasPrefix(n, "<") {
			return n
		}
	}
	return fmt.Sprintf("U+%04X", c)
}

// isAlpha reports whether Python's chr(c).isalpha() is true: the general
// category is one of Lu, Ll, Lt, Lm, Lo.
func (db *ucdDB) isAlpha(c rune) bool {
	if c < 0 || c >= 0x110000 || !db.has[c] {
		return false
	}
	return strings.HasPrefix(db.recs[c].gc, "L")
}

// runeKey encodes a rune sequence into a map key. Go's string(rune) turns a
// surrogate into U+FFFD, which would merge every surrogate into one uppercase
// group, so the code points are packed directly instead.
func runeKey(rs []rune) string {
	buf := make([]byte, len(rs)*4)
	for i, r := range rs {
		v := uint32(r)
		buf[i*4] = byte(v >> 24)
		buf[i*4+1] = byte(v >> 16)
		buf[i*4+2] = byte(v >> 8)
		buf[i*4+3] = byte(v)
	}
	return string(buf)
}

// computeExtraCases reproduces generate_re_casefix.py's grouping.
//
// It returns the mapping from lowercased code point to the other lowercased
// code points with the same uppercase, and the list of offending code points
// above 0xFFFF when the limitation triggers.
func computeExtraCases(db *ucdDB) (map[int][]int, []int, error) {
	groups := make(map[string][]rune)
	var order []string
	for r := rune(0); r <= 0x10FFFF; r++ {
		u := runeKey(db.upper(r))
		if _, seen := groups[u]; !seen {
			order = append(order, u)
		}
		groups[u] = append(groups[u], r)
	}
	var equivalentLowers [][]int
	for _, key := range order {
		chars := groups[key]
		if len(chars) <= 1 {
			continue
		}
		set := make(map[int]bool)
		for _, c := range chars {
			l := db.lower(c)
			if len(l) != 1 {
				return nil, nil, fmt.Errorf("lowercase mapping of U+%04X is not a single character", c)
			}
			set[int(l[0])] = true
		}
		if len(set) <= 1 {
			continue
		}
		codes := make([]int, 0, len(set))
		for code := range set {
			codes = append(codes, code)
		}
		sort.Ints(codes)
		equivalentLowers = append(equivalentLowers, codes)
	}
	var bad []int
	for _, t := range equivalentLowers {
		for _, i := range t {
			if i > 0xffff {
				bad = append(bad, t...)
				u := db.upper(rune(i))
				if len(u) == 1 {
					bad = append(bad, int(u[0]))
				}
				break
			}
		}
	}
	if len(bad) > 0 {
		sort.Ints(bad)
		return nil, bad, nil
	}
	mapping := make(map[int][]int)
	for _, t := range equivalentLowers {
		for _, i := range t {
			others := make([]int, 0, len(t)-1)
			for _, j := range t {
				if i != j {
					others = append(others, j)
				}
			}
			mapping[i] = others
		}
	}
	return mapping, nil, nil
}
