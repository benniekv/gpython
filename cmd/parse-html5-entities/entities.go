// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package main implements parse-html5-entities, the Go port of CPython's
// Tools/build/parse_html5_entities.py. It compares, creates or patches the
// HTML5 named-entity table in Lib/html/entities.py from a pinned entities.json
// snapshot, and checks it by default.
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"sort"
	"strings"
)

// entities is the name -> characters mapping with the leading '&' stripped.
type entities map[string]string

// loadEntitiesJSON reads a WHATWG entities.json file.
func loadEntitiesJSON(path string) (entities, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	return parseEntitiesJSON(data)
}

// parseEntitiesJSON decodes entities.json bytes.
func parseEntitiesJSON(data []byte) (entities, error) {
	var raw map[string]struct {
		Characters string `json:"characters"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	out := make(entities, len(raw))
	for name, value := range raw {
		out[strings.TrimLeft(name, "&")] = value.Characters
	}
	return out, nil
}

// sortedKeys returns the keys in CPython's write_items order: case-sensitive
// sort first, then a stable sort by lower-case key, so uppercase precedes
// lowercase for equal lower-case keys.
func sortedKeys(e entities) []string {
	keys := make([]string, 0, len(e))
	for k := range e {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	sort.SliceStable(keys, func(i, j int) bool {
		return strings.ToLower(keys[i]) < strings.ToLower(keys[j])
	})
	return keys
}

// extractSection returns the HTML5 section of a Lib/html/entities.py file.
func extractSection(content string) (string, error) {
	lines := strings.SplitAfter(content, "\n")
	start := -1
	for i, line := range lines {
		if strings.HasPrefix(line, html5SectionStart) {
			start = i
			break
		}
	}
	if start < 0 {
		return "", fmt.Errorf("section marker %q not found", html5SectionStart)
	}
	for i := start; i < len(lines); i++ {
		if strings.HasPrefix(lines[i], "}") {
			return strings.Join(lines[start:i+1], ""), nil
		}
	}
	return "", fmt.Errorf("unterminated html5 section")
}

// parseEntitiesFromPy parses the html5 dict entries from a entities.py file
// for diff reporting.
func parseEntitiesFromPy(content string) (entities, error) {
	section, err := extractSection(content)
	if err != nil {
		return nil, err
	}
	out := make(entities)
	for _, line := range strings.Split(section, "\n") {
		trimmed := strings.TrimSpace(line)
		if !strings.HasPrefix(trimmed, "'") {
			continue
		}
		colon := strings.Index(trimmed, ":")
		if colon < 0 {
			continue
		}
		name, err := parsePyString(strings.TrimSpace(trimmed[:colon]))
		if err != nil {
			return nil, err
		}
		valPart := strings.TrimSpace(trimmed[colon+1:])
		valPart = strings.TrimSuffix(valPart, ",")
		val, err := parsePyString(valPart)
		if err != nil {
			return nil, err
		}
		out[name] = val
	}
	return out, nil
}

// parsePyString decodes a Python single- or double-quoted string literal
// emitted by pythonAscii.
func parsePyString(lit string) (string, error) {
	lit = strings.TrimSpace(lit)
	if len(lit) < 2 {
		return "", fmt.Errorf("bad Python string literal %q", lit)
	}
	quote := lit[0]
	if quote != '\'' && quote != '"' {
		return "", fmt.Errorf("bad Python string literal %q", lit)
	}
	var b strings.Builder
	for i := 1; i < len(lit)-1; i++ {
		c := lit[i]
		if c != '\\' {
			b.WriteByte(c)
			continue
		}
		i++
		if i >= len(lit)-1 {
			return "", fmt.Errorf("bad escape in %q", lit)
		}
		switch lit[i] {
		case '\\', '\'', '"':
			b.WriteByte(lit[i])
		case 't':
			b.WriteByte('\t')
		case 'n':
			b.WriteByte('\n')
		case 'r':
			b.WriteByte('\r')
		case 'x':
			r, next, err := parseHexEscape(lit, i+1, 2)
			if err != nil {
				return "", err
			}
			b.WriteRune(r)
			i = next - 1
		case 'u':
			r, next, err := parseHexEscape(lit, i+1, 4)
			if err != nil {
				return "", err
			}
			b.WriteRune(r)
			i = next - 1
		case 'U':
			r, next, err := parseHexEscape(lit, i+1, 8)
			if err != nil {
				return "", err
			}
			b.WriteRune(r)
			i = next - 1
		default:
			return "", fmt.Errorf("unknown escape \\%c in %q", lit[i], lit)
		}
	}
	return b.String(), nil
}

// parseHexEscape parses n hex digits of a Python escape starting at i.
func parseHexEscape(s string, i, n int) (rune, int, error) {
	if i+n > len(s) {
		return 0, i, fmt.Errorf("short hex escape in %q", s)
	}
	var v rune
	for j := 0; j < n; j++ {
		c := s[i+j]
		v <<= 4
		switch {
		case c >= '0' && c <= '9':
			v |= rune(c - '0')
		case c >= 'a' && c <= 'f':
			v |= rune(c-'a') + 10
		case c >= 'A' && c <= 'F':
			v |= rune(c-'A') + 10
		default:
			return 0, i, fmt.Errorf("bad hex escape in %q", s)
		}
	}
	return v, i + n, nil
}

// compareEntities returns the CPython-style diff text between old and new.
func compareEntities(old, new entities) string {
	var b strings.Builder
	var added, removed []string
	for k := range new {
		if _, ok := old[k]; !ok {
			added = append(added, k)
		}
	}
	for k := range old {
		if _, ok := new[k]; !ok {
			removed = append(removed, k)
		}
	}
	sort.Strings(added)
	sort.Strings(removed)
	if len(added) > 0 {
		fmt.Fprintf(&b, "%d entitie(s) have been added:\n", len(added))
		for _, name := range added {
			fmt.Fprintf(&b, "  %s: %s\n", pyAscii(name), pyAscii(new[name]))
		}
	}
	if len(removed) > 0 {
		fmt.Fprintf(&b, "%d entitie(s) have been removed:\n", len(removed))
		for _, name := range removed {
			fmt.Fprintf(&b, "  %s: %s\n", pyAscii(name), pyAscii(old[name]))
		}
	}
	var changed []string
	for name := range old {
		if nv, ok := new[name]; ok && old[name] != nv {
			changed = append(changed, name)
		}
	}
	sort.Strings(changed)
	if len(changed) > 0 {
		fmt.Fprintf(&b, "%d entitie(s) have been modified:\n", len(changed))
		for _, name := range changed {
			fmt.Fprintf(&b, "  %s: %s -> %s\n", pyAscii(name), pyAscii(old[name]), pyAscii(new[name]))
		}
	}
	return b.String()
}
