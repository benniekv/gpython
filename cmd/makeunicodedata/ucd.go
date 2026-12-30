// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package main implements makeunicodedata, the Go port of CPython's
// Tools/unicode/makeunicodedata.py and Tools/unicode/dawg.py. It builds the
// Unicode 17.0.0 property, name and type tables as Go data for the phase 59
// unicodedata package.
package main

import (
	"archive/zip"
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Unicode constants, matching makeunicodedata.py.
const (
	unidataVersion      = "17.0.0"
	nameMaxLen          = 256
	nameAliasesStart    = 0xF0000
	namedSequencesStart = 0xF0200
)

// oldVersions are the compatibility versions makeunicodedata.py records
// change records for.
var oldVersions = []string{"3.2.0"}

// UCD file templates (one %s for the version suffix in local filenames).
const (
	tplUnicodeData      = "UnicodeData%s.txt"
	tplCompositionExcl  = "CompositionExclusions%s.txt"
	tplEastAsianWidth   = "EastAsianWidth%s.txt"
	tplUnihan           = "Unihan%s.zip"
	tplDerivedBidiClass = "extracted/DerivedBidiClass%s.txt"
	tplDerivedCoreProps = "DerivedCoreProperties%s.txt"
	tplDerivedNormProps = "DerivedNormalizationProps%s.txt"
	tplLineBreak        = "LineBreak%s.txt"
	tplNameAliases      = "NameAliases%s.txt"
	tplNamedSequences   = "NamedSequences%s.txt"
	tplSpecialCasing    = "SpecialCasing%s.txt"
	tplCaseFolding      = "CaseFolding%s.txt"
	tplGraphemeBreak    = "auxiliary/GraphemeBreakProperty%s.txt"
	tplEmojiData        = "emoji/emoji-data%s.txt"
	tplBlocks           = "Blocks%s.txt"
)

// CategoryNames, BidirectionalNames, and related name tables are copied from
// makeunicodedata.py verbatim, including the duplicate "Cn" entry that keeps
// index 0 as unassigned.
var categoryNames = []string{
	"Cn", "Lu", "Ll", "Lt", "Mn", "Mc", "Me", "Nd",
	"Nl", "No", "Zs", "Zl", "Zp", "Cc", "Cf", "Cs", "Co", "Cn", "Lm",
	"Lo", "Pc", "Pd", "Ps", "Pe", "Pi", "Pf", "Po", "Sm", "Sc", "Sk",
	"So",
}

var bidirectionalNames = []string{
	"", "L", "LRE", "LRO", "R", "AL", "RLE", "RLO",
	"PDF", "EN", "ES", "ET", "AN", "CS", "NSM", "BN", "B", "S", "WS",
	"ON", "LRI", "RLI", "FSI", "PDI",
}

var bidiLongNames = map[string]string{
	"Left_To_Right":           "L",
	"Right_To_Left":           "R",
	"Arabic_Letter":           "AL",
	"European_Number":         "EN",
	"European_Separator":      "ES",
	"European_Terminator":     "ET",
	"Arabic_Number":           "AN",
	"Common_Separator":        "CS",
	"Nonspacing_Mark":         "NSM",
	"Boundary_Neutral":        "BN",
	"Paragraph_Separator":     "B",
	"Segment_Separator":       "S",
	"White_Space":             "WS",
	"Other_Neutral":           "ON",
	"Left_To_Right_Embedding": "LRE",
	"Left_To_Right_Override":  "LRO",
	"Right_To_Left_Embedding": "RLE",
	"Right_To_Left_Override":  "RLO",
	"Pop_Directional_Format":  "PDF",
	"Left_To_Right_Isolate":   "LRI",
	"Right_To_Left_Isolate":   "RLI",
	"First_Strong_Isolate":    "FSI",
	"Pop_Directional_Isolate": "PDI",
}

var graphemeClusterNames = []string{
	"Other", "Prepend", "CR", "LF", "Control",
	"Extend", "Regional_Indicator", "SpacingMark", "L", "V", "T", "LV", "LVT",
	"ZWJ",
}

var indicConjunctBreakNames = []string{"None", "Linker", "Consonant", "Extend"}

var eastAsianWidthNames = []string{"N", "H", "W", "Na", "A", "F"}

var mandatoryLineBreaks = map[string]bool{"BK": true, "CR": true, "LF": true, "NL": true}

// Derived name range prefixes, in the order makeunicodedata.py assigns ids.
var derivedNameRangeNames = [][2]string{
	{"Hangul Syllable", "HANGUL SYLLABLE "},
	{"CJK Ideograph", "CJK UNIFIED IDEOGRAPH-"},
	{"Tangut Ideograph", "TANGUT IDEOGRAPH-"},
}

// PUA ranges used for the name-alias/named-sequence storage trick.
var pua15 = [2]int{0xF0000, 0xFFFFE}

// ucdRecord is one row of UnicodeData.txt plus the properties loaded from the
// other UCD files, mirroring the dataclass in makeunicodedata.py.
type ucdRecord struct {
	CodePoint            int
	CodePointText        string
	Name                 string
	GeneralCategory      string
	CanonicalCombining   string
	BidiClass            string
	DecompositionType    string
	DecompositionMapping string
	NumericType          string
	NumericValue         string
	BidiMirrored         string
	Unicode1Name         string
	ISOComment           string
	SimpleUppercase      string
	SimpleLowercase      string
	SimpleTitlecase      string

	EastAsianWidth   string
	BinaryProperties map[string]bool
	QuickCheck       int
	InCB             string
}

// fromRow builds a record from the 15 UnicodeData.txt fields.
func fromRow(fields []string) (*ucdRecord, error) {
	if len(fields) < 15 {
		return nil, fmt.Errorf("expected 15 fields, got %d", len(fields))
	}
	cp, err := strconv.ParseInt(strings.TrimSpace(fields[0]), 16, 32)
	if err != nil {
		return nil, fmt.Errorf("bad code point %q", fields[0])
	}
	return &ucdRecord{
		CodePoint:            int(cp),
		CodePointText:        strings.TrimSpace(fields[0]),
		Name:                 strings.TrimSpace(fields[1]),
		GeneralCategory:      strings.TrimSpace(fields[2]),
		CanonicalCombining:   strings.TrimSpace(fields[3]),
		BidiClass:            strings.TrimSpace(fields[4]),
		DecompositionType:    strings.TrimSpace(fields[5]),
		DecompositionMapping: strings.TrimSpace(fields[6]),
		NumericType:          strings.TrimSpace(fields[7]),
		NumericValue:         strings.TrimSpace(fields[8]),
		BidiMirrored:         strings.TrimSpace(fields[9]),
		Unicode1Name:         strings.TrimSpace(fields[10]),
		ISOComment:           strings.TrimSpace(fields[11]),
		SimpleUppercase:      strings.TrimSpace(fields[12]),
		SimpleLowercase:      strings.TrimSpace(fields[13]),
		SimpleTitlecase:      strings.TrimSpace(fields[14]),
		BinaryProperties:     make(map[string]bool),
		InCB:                 "None",
	}, nil
}

// derivedRange is one derived name range: start and end code points and the
// prefix id.
type derivedRange struct {
	Start    int
	End      int
	PrefixID int
}

// aliasEntry is one NameAliases.txt row.
type aliasEntry struct {
	Name string
	Char int
}

// namedSeqEntry is one NamedSequences.txt row.
type namedSeqEntry struct {
	Name string
	Seq  []int
}

// blockEntry is one Blocks.txt row.
type blockEntry struct {
	Start int
	End   int
	Name  string
}

// unicodeData is the loaded UCD, mirroring the Python UnicodeData class.
type unicodeData struct {
	Table         []*ucdRecord // nil means unassigned
	Chars         []int
	DerivedRanges []derivedRange
	DerivedPrefix map[string]int
	DerivedPre    []string
	Aliases       []aliasEntry
	NamedSeq      []namedSeqEntry
	Exclusions    map[int]bool
	Widths        []string
	BidiClasses   []string
	GraphemeBreak []string
	ExtPicts      []bool
	Blocks        []blockEntry
	SpecialCasing map[int]*caseMapping
	CaseFolding   map[int][]int
	Changed       []changedSet
}

// caseMapping holds the conditional-free SpecialCasing mapping (lower, title,
// upper).
type caseMapping struct {
	Lower []int
	Title []int
	Upper []int
}

// changedSet is one old-version change table (merge_old_version result):
// one change record per code point plus the normalization changes.
type changedSet struct {
	Version     string
	Table       []changeRecord
	Normalizing []normalizationChange
}

// changeRecord is one row of the old-version change table.
type changeRecord struct {
	Bidi           uint8
	Category       uint8
	Decimal        uint8
	Mirrored       uint8
	EastAsianWidth uint8
	Numeric        float64
}

// normalizationChange maps a code point to the old decomposition target.
type normalizationChange struct {
	From int
	To   int
}

// ucdLoader reads the UCD files from a data directory, using CPython's
// version-suffixed local file names.
type ucdLoader struct {
	dir      string
	download bool
}

// localPath returns the local path for template at version. The template's
// single %s becomes "-<version>", matching CPython's Tools/unicode/data/
// layout (UnicodeData-17.0.0.txt, UnicodeData-3.2.0.txt, ...).
func (l *ucdLoader) localPath(template, version string) string {
	rel := strings.Replace(template, "%s", "-"+version, 1)
	return filepath.Join(l.dir, filepath.FromSlash(rel))
}

// open opens a UCD file, downloading it first when the loader was created
// with download enabled and the file is missing.
func (l *ucdLoader) open(template, version string) (io.ReadCloser, error) {
	path := l.localPath(template, version)
	if _, err := os.Stat(path); err != nil && l.download {
		if err := downloadUCD(l.dir, template, version); err != nil {
			return nil, err
		}
	}
	return os.Open(path)
}

// records returns the UCD records of a file: '#' comments stripped, blank
// lines skipped and fields split on ';' with spaces trimmed.
func (l *ucdLoader) records(template, version string) ([][]string, error) {
	rc, err := l.open(template, version)
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	sc := bufio.NewScanner(rc)
	sc.Buffer(make([]byte, 1024*1024), 4*1024*1024)
	var out [][]string
	for sc.Scan() {
		line := sc.Text()
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Split(line, ";")
		for i := range fields {
			fields[i] = strings.TrimSpace(fields[i])
		}
		out = append(out, fields)
	}
	if err := sc.Err(); err != nil {
		return nil, err
	}
	return out, nil
}

// expanded returns the records of a range-based UCD file, expanding each
// code point range.
func (l *ucdLoader) expanded(template, version string) ([]expandedRecord, error) {
	recs, err := l.records(template, version)
	if err != nil {
		return nil, err
	}
	var out []expandedRecord
	for _, rec := range recs {
		if len(rec) == 0 {
			continue
		}
		start, end, err := parseRange(rec[0])
		if err != nil {
			return nil, err
		}
		for cp := start; cp <= end; cp++ {
			out = append(out, expandedRecord{Char: cp, Fields: rec[1:]})
		}
	}
	return out, nil
}

// expandedRecord is one expanded UCD record.
type expandedRecord struct {
	Char   int
	Fields []string
}

// parseRange expands a UCD code point range "XXXX" or "XXXX..YYYY".
func parseRange(s string) (int, int, error) {
	if i := strings.Index(s, ".."); i >= 0 {
		a, err := strconv.ParseInt(strings.TrimSpace(s[:i]), 16, 32)
		if err != nil {
			return 0, 0, err
		}
		b, err := strconv.ParseInt(strings.TrimSpace(s[i+2:]), 16, 32)
		if err != nil {
			return 0, 0, err
		}
		return int(a), int(b), nil
	}
	v, err := strconv.ParseInt(strings.TrimSpace(s), 16, 32)
	if err != nil {
		return 0, 0, err
	}
	return int(v), int(v), nil
}

// loadUnicodeData loads the full UCD for version, mirroring UnicodeData's
// constructor. ideographCheck is accepted for parity with the Python
// constructor, which no longer uses it.
func (l *ucdLoader) loadUnicodeData(version string, ideographCheck bool) (*unicodeData, error) {
	_ = ideographCheck
	ud := &unicodeData{
		Table:         make([]*ucdRecord, 0x110000),
		Chars:         make([]int, 0x110000),
		DerivedPrefix: make(map[string]int),
		Exclusions:    make(map[int]bool),
		SpecialCasing: make(map[int]*caseMapping),
		CaseFolding:   make(map[int][]int),
	}
	for i := range ud.Chars {
		ud.Chars[i] = i
	}
	for i, pair := range derivedNameRangeNames {
		ud.DerivedPrefix[pair[1]] = i
		ud.DerivedPre = append(ud.DerivedPre, pair[1])
	}

	recs, err := l.records(tplUnicodeData, version)
	if err != nil {
		return nil, err
	}
	for _, s := range recs {
		rec, err := fromRow(s)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", tplUnicodeData, err)
		}
		if rec.CodePoint < 0 || rec.CodePoint >= 0x110000 {
			return nil, fmt.Errorf("code point out of range: %X", rec.CodePoint)
		}
		ud.Table[rec.CodePoint] = rec
	}

	// Expand <..., First>/<..., Last> ranges and derive name ranges.
	var field []string
	for i := 0; i < 0x110000; i++ {
		s := ud.Table[i]
		if s != nil {
			if strings.HasSuffix(s.Name, "First>") {
				s.Name = ""
				field = recordFields15(s)
			} else if strings.HasSuffix(s.Name, "Last>") {
				for j, pair := range derivedNameRangeNames {
					if strings.HasPrefix(s.Name, "<"+pair[0]) {
						if field == nil {
							return nil, fmt.Errorf("last range without first at U+%04X", i)
						}
						start, err := strconv.ParseInt(field[0], 16, 32)
						if err != nil {
							return nil, err
						}
						ud.DerivedRanges = append(ud.DerivedRanges, derivedRange{
							Start: int(start), End: s.CodePoint, PrefixID: j,
						})
						break
					}
				}
				s.Name = ""
				field = nil
			} else {
				cpText := s.CodePointText
				if strings.HasSuffix(s.Name, cpText) {
					prefix := s.Name[:len(s.Name)-len(cpText)]
					j, ok := ud.DerivedPrefix[prefix]
					if !ok {
						j = len(ud.DerivedPre)
						ud.DerivedPrefix[prefix] = j
						ud.DerivedPre = append(ud.DerivedPre, prefix)
					}
					if n := len(ud.DerivedRanges); n > 0 &&
						ud.DerivedRanges[n-1].PrefixID == j &&
						ud.DerivedRanges[n-1].End == i-1 {
						ud.DerivedRanges[n-1].End = s.CodePoint
					} else {
						ud.DerivedRanges = append(ud.DerivedRanges, derivedRange{
							Start: s.CodePoint, End: s.CodePoint, PrefixID: j,
						})
					}
					s.Name = ""
				}
			}
		} else if field != nil {
			fields := append([]string{fmt.Sprintf("%04X", i)}, field[1:]...)
			rec, err := fromRow(fields)
			if err != nil {
				return nil, err
			}
			ud.Table[i] = rec
		}
	}

	if version != "3.2.0" {
		aliases, err := l.records(tplNameAliases, version)
		if err != nil {
			return nil, err
		}
		puaIndex := nameAliasesStart
		for _, row := range aliases {
			ch, err := strconv.ParseInt(row[0], 16, 32)
			if err != nil {
				return nil, err
			}
			ud.Aliases = append(ud.Aliases, aliasEntry{Name: row[1], Char: int(ch)})
			if puaIndex >= len(ud.Table) || ud.Table[puaIndex] == nil {
				return nil, fmt.Errorf("name alias PUA slot U+%04X is unassigned", puaIndex)
			}
			ud.Table[puaIndex].Name = row[1]
			puaIndex++
		}
		if puaIndex-nameAliasesStart != len(ud.Aliases) {
			return nil, fmt.Errorf("alias count mismatch")
		}
		if puaIndex >= namedSequencesStart {
			return nil, fmt.Errorf("aliases overflow into named sequences")
		}
		seqs, err := l.records(tplNamedSequences, version)
		if err != nil {
			return nil, err
		}
		puaIndex = namedSequencesStart
		for _, row := range seqs {
			chars, err := parseHexList(row[1])
			if err != nil {
				return nil, err
			}
			if len(chars) < 2 || len(chars) > 4 {
				return nil, fmt.Errorf("named sequence %q length %d out of range", row[0], len(chars))
			}
			for _, ch := range chars {
				if ch > 0xFFFF {
					return nil, fmt.Errorf("named sequence %q has code point above 0xFFFF", row[0])
				}
			}
			ud.NamedSeq = append(ud.NamedSeq, namedSeqEntry{Name: row[0], Seq: chars})
			if puaIndex >= len(ud.Table) || ud.Table[puaIndex] == nil {
				return nil, fmt.Errorf("named sequence PUA slot U+%04X is unassigned", puaIndex)
			}
			ud.Table[puaIndex].Name = row[0]
			puaIndex++
		}
		if puaIndex-namedSequencesStart != len(ud.NamedSeq) {
			return nil, fmt.Errorf("named sequence count mismatch")
		}
	}

	excl, err := l.records(tplCompositionExcl, version)
	if err != nil {
		return nil, err
	}
	for _, row := range excl {
		ch, err := strconv.ParseInt(row[0], 16, 32)
		if err != nil {
			return nil, err
		}
		ud.Exclusions[int(ch)] = true
	}

	widthRows, err := l.expanded(tplEastAsianWidth, version)
	if err != nil {
		return nil, err
	}
	widths := make([]string, 0x110000)
	for _, row := range widthRows {
		if len(row.Fields) > 0 {
			widths[row.Char] = row.Fields[0]
		}
	}
	for i := 0; i < 0x110000; i++ {
		if ud.Table[i] != nil {
			ud.Table[i].EastAsianWidth = widths[i]
		}
	}
	ud.Widths = widths

	bidiClasses := make([]string, 0x110000)
	for i := 0; i < 0x110000; i++ {
		if ud.Table[i] != nil {
			bidiClasses[i] = ud.Table[i].BidiClass
		}
	}
	if version != "3.2.0" {
		rc, err := l.open(tplDerivedBidiClass, version)
		if err != nil {
			return nil, err
		}
		missingRe := regexp.MustCompile(`^# @missing: ([0-9A-F]+\.\.[0-9A-F]+); (\w+)`)
		sc := bufio.NewScanner(rc)
		sc.Buffer(make([]byte, 1024*1024), 4*1024*1024)
		for sc.Scan() {
			m := missingRe.FindStringSubmatch(sc.Text())
			if m == nil {
				continue
			}
			short, ok := bidiLongNames[m[2]]
			if !ok {
				rc.Close()
				return nil, fmt.Errorf("unknown bidi class long name %q", m[2])
			}
			start, end, err := parseRange(m[1])
			if err != nil {
				rc.Close()
				return nil, err
			}
			for i := start; i <= end; i++ {
				bidiClasses[i] = short
			}
		}
		if err := sc.Err(); err != nil {
			rc.Close()
			return nil, err
		}
		rc.Close()
		bidiRows, err := l.expanded(tplDerivedBidiClass, version)
		if err != nil {
			return nil, err
		}
		for _, row := range bidiRows {
			if len(row.Fields) > 0 {
				bidiClasses[row.Char] = row.Fields[0]
			}
		}
	}
	ud.BidiClasses = bidiClasses

	coreRows, err := l.expanded(tplDerivedCoreProps, version)
	if err != nil {
		return nil, err
	}
	for _, row := range coreRows {
		if len(row.Fields) == 0 {
			continue
		}
		propName := row.Fields[0]
		propInfo := row.Fields[1:]
		if len(propInfo) == 0 {
			if ud.Table[row.Char] != nil {
				ud.Table[row.Char].BinaryProperties[propName] = true
			}
		} else if propName == "InCB" {
			if ud.Table[row.Char] == nil {
				return nil, fmt.Errorf("unassigned U+%04X has an InCB property", row.Char)
			}
			ud.Table[row.Char].InCB = propInfo[0]
		}
	}

	lbRows, err := l.records(tplLineBreak, version)
	if err != nil {
		return nil, err
	}
	for _, row := range lbRows {
		if len(row) < 2 || !mandatoryLineBreaks[row[1]] {
			continue
		}
		start, end, err := parseRange(row[0])
		if err != nil {
			return nil, err
		}
		for ch := start; ch <= end; ch++ {
			if ud.Table[ch] != nil {
				ud.Table[ch].BinaryProperties["Line_Break"] = true
			}
		}
	}

	quickchecks := make([]int, 0x110000)
	qcOrder := []string{"NFD_QC", "NFKD_QC", "NFC_QC", "NFKC_QC"}
	normRows, err := l.records(tplDerivedNormProps, version)
	if err != nil {
		return nil, err
	}
	for _, s := range normRows {
		if len(s) < 2 {
			continue
		}
		qcIdx := -1
		for i, name := range qcOrder {
			if s[1] == name {
				qcIdx = i
				break
			}
		}
		if qcIdx < 0 {
			continue
		}
		if len(s) < 3 || len(s[2]) == 0 {
			continue
		}
		pos := strings.Index("MN", s[2][:1])
		if pos < 0 {
			continue
		}
		quickcheck := pos + 1
		shift := qcIdx * 2
		quickcheck <<= shift
		start, end, err := parseRange(s[0])
		if err != nil {
			return nil, err
		}
		for ch := start; ch <= end; ch++ {
			if quickchecks[ch]&(3<<shift) != 0 {
				return nil, fmt.Errorf("overlapping quick check at U+%04X", ch)
			}
			quickchecks[ch] |= quickcheck
		}
	}
	for i := 0; i < 0x110000; i++ {
		if ud.Table[i] != nil {
			ud.Table[i].QuickCheck = quickchecks[i]
		}
	}

	if err := l.loadUnihan(ud, version); err != nil {
		return nil, err
	}

	scRows, err := l.records(tplSpecialCasing, version)
	if err != nil {
		return nil, err
	}
	for _, row := range scRows {
		if len(row) < 4 {
			continue
		}
		if len(row) >= 5 && row[4] != "" {
			continue
		}
		cp, err := strconv.ParseInt(row[0], 16, 32)
		if err != nil {
			return nil, err
		}
		lower, err := parseHexList(row[1])
		if err != nil {
			return nil, err
		}
		title, err := parseHexList(row[2])
		if err != nil {
			return nil, err
		}
		upper, err := parseHexList(row[3])
		if err != nil {
			return nil, err
		}
		ud.SpecialCasing[int(cp)] = &caseMapping{Lower: lower, Title: title, Upper: upper}
	}

	if version != "3.2.0" {
		cfRows, err := l.records(tplCaseFolding, version)
		if err != nil {
			return nil, err
		}
		for _, row := range cfRows {
			if len(row) < 3 || len(row[1]) == 0 || !strings.Contains("CF", row[1][:1]) {
				continue
			}
			cp, err := strconv.ParseInt(row[0], 16, 32)
			if err != nil {
				return nil, err
			}
			mapping, err := parseHexList(row[2])
			if err != nil {
				return nil, err
			}
			ud.CaseFolding[int(cp)] = mapping
		}

		gbRows, err := l.expanded(tplGraphemeBreak, version)
		if err != nil {
			return nil, err
		}
		gb := make([]string, 0x110000)
		for _, row := range gbRows {
			if len(row.Fields) > 0 {
				gb[row.Char] = row.Fields[0]
			}
		}
		ud.GraphemeBreak = gb

		emRows, err := l.expanded(tplEmojiData, version)
		if err != nil {
			return nil, err
		}
		ext := make([]bool, 0x110000)
		for _, row := range emRows {
			if len(row.Fields) > 0 && row.Fields[0] == "Extended_Pictographic" {
				ext[row.Char] = true
			}
		}
		ud.ExtPicts = ext

		blockRows, err := l.records(tplBlocks, version)
		if err != nil {
			return nil, err
		}
		for _, row := range blockRows {
			if len(row) < 2 {
				continue
			}
			start, end, err := parseRange(row[0])
			if err != nil {
				return nil, err
			}
			ud.Blocks = append(ud.Blocks, blockEntry{Start: start, End: end, Name: row[1]})
		}
		sort.Slice(ud.Blocks, func(i, j int) bool {
			if ud.Blocks[i].Start != ud.Blocks[j].Start {
				return ud.Blocks[i].Start < ud.Blocks[j].Start
			}
			if ud.Blocks[i].End != ud.Blocks[j].End {
				return ud.Blocks[i].End < ud.Blocks[j].End
			}
			return ud.Blocks[i].Name < ud.Blocks[j].Name
		})
	}
	return ud, nil
}

// recordFields15 returns the first 15 field values of a record, in
// UnicodeData.txt order.
func recordFields15(s *ucdRecord) []string {
	return []string{
		s.CodePointText, s.Name, s.GeneralCategory, s.CanonicalCombining,
		s.BidiClass, s.DecompositionType, s.DecompositionMapping,
		s.NumericType, s.NumericValue, s.BidiMirrored, s.Unicode1Name,
		s.ISOComment, s.SimpleUppercase, s.SimpleLowercase, s.SimpleTitlecase,
	}
}

// parseHexList parses a space-separated list of hex code points.
func parseHexList(s string) ([]int, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil, nil
	}
	parts := strings.Fields(s)
	out := make([]int, 0, len(parts))
	for _, p := range parts {
		v, err := strconv.ParseInt(p, 16, 32)
		if err != nil {
			return nil, err
		}
		out = append(out, int(v))
	}
	return out, nil
}

// parseHexValue parses a single hex code point value.
func parseHexValue(s string) (int, error) {
	v, err := strconv.ParseInt(strings.TrimSpace(s), 16, 32)
	return int(v), err
}

// loadUnihan patches NumericValue from the Unihan zip, mirroring
// makeunicodedata.py.
func (l *ucdLoader) loadUnihan(ud *unicodeData, version string) error {
	path := l.localPath(tplUnihan, version)
	if _, err := os.Stat(path); err != nil && l.download {
		if err := downloadUCD(l.dir, tplUnihan, version); err != nil {
			return err
		}
	}
	zr, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer zr.Close()
	member := "Unihan_NumericValues.txt"
	if version == "3.2.0" {
		member = "Unihan-3.2.0.txt"
	}
	var data []byte
	for _, f := range zr.File {
		if f.Name == member {
			rc, err := f.Open()
			if err != nil {
				return err
			}
			data, err = io.ReadAll(rc)
			rc.Close()
			if err != nil {
				return err
			}
			break
		}
	}
	if data == nil {
		return fmt.Errorf("%s: member %s not found", path, member)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if !strings.HasPrefix(line, "U+") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 3 {
			continue
		}
		code := fields[0][2:]
		tag := fields[1]
		if tag != "kAccountingNumeric" && tag != "kPrimaryNumeric" && tag != "kOtherNumeric" {
			continue
		}
		value := strings.ReplaceAll(strings.TrimSpace(fields[2]), ",", "")
		i, err := strconv.ParseInt(code, 16, 32)
		if err != nil {
			return err
		}
		if i >= 0 && int(i) < len(ud.Table) && ud.Table[i] != nil {
			ud.Table[i].NumericValue = value
		}
	}
	return nil
}
