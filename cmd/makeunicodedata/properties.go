// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"encoding/binary"
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
)

// getSize returns the smallest unsigned element size in bytes for data,
// mirroring makeunicodedata.py's getsize.
func getSize(data []int) int {
	maxData := 0
	for _, v := range data {
		if v > maxData {
			maxData = v
		}
	}
	if maxData < 256 {
		return 1
	}
	if maxData < 65536 {
		return 2
	}
	return 4
}

// intsKey encodes ints as a comparable map key.
func intsKey(vals []int) string {
	buf := make([]byte, len(vals)*4)
	for i, v := range vals {
		binary.BigEndian.PutUint32(buf[i*4:], uint32(v))
	}
	return string(buf)
}

// splitbins splits a table into a two-level table, mirroring
// makeunicodedata.py's splitbins. traceOut receives trace output when trace
// is non-zero.
func splitbins(t []int, trace int, traceOut io.Writer) ([]int, []int, int, error) {
	if traceOut == nil {
		traceOut = io.Discard
	}
	if trace > 0 {
		fmt.Fprintf(traceOut, "Size of original table: %d bytes\n", len(t)*getSize(t))
	}
	n := len(t) - 1
	maxshift := 0
	if n > 0 {
		for n>>1 != 0 {
			n >>= 1
			maxshift++
		}
	}
	maxInt := int(^uint(0) >> 1)
	bestBytes := maxInt
	var bestT1, bestT2 []int
	bestShift := 0
	for shift := 0; shift <= maxshift; shift++ {
		size := 1 << shift
		var t1, t2 []int
		bincache := make(map[string]int)
		for i := 0; i < len(t); i += size {
			end := i + size
			if end > len(t) {
				end = len(t)
			}
			bin := t[i:end]
			key := intsKey(bin)
			index, ok := bincache[key]
			if !ok {
				index = len(t2)
				bincache[key] = index
				t2 = append(t2, bin...)
			}
			t1 = append(t1, index>>shift)
		}
		b := len(t1)*getSize(t1) + len(t2)*getSize(t2)
		if trace > 1 {
			fmt.Fprintf(traceOut, "%d+%d bins at shift %d; %d bytes\n", len(t1), len(t2), shift, b)
		}
		if b < bestBytes {
			bestT1, bestT2, bestShift = t1, t2, shift
			bestBytes = b
		}
	}
	if bestT1 == nil {
		bestT1 = []int{}
		bestT2 = []int{}
	}
	mask := (1 << bestShift) - 1
	for i := range t {
		got := bestT2[(bestT1[i>>bestShift]<<bestShift)+(i&mask)]
		if got != t[i] {
			return nil, nil, 0, fmt.Errorf("splitbins decomposition failed at %d", i)
		}
	}
	if trace > 0 {
		fmt.Fprintf(traceOut, "Best: %d+%d bins at shift %d; %d bytes\n",
			len(bestT1), len(bestT2), bestShift, bestBytes)
	}
	return bestT1, bestT2, bestShift, nil
}

// The Unicode character type masks, matching Objects/unicodectype.c.
const (
	alphaMask         = 0x01
	decimalMask       = 0x02
	digitMask         = 0x04
	lowerMask         = 0x08
	linebreakMask     = 0x10
	spaceMask         = 0x20
	titleMask         = 0x40
	upperMask         = 0x80
	xidStartMask      = 0x100
	xidContinueMask   = 0x200
	printableMask     = 0x400
	numericMask       = 0x800
	caseIgnorableMask = 0x1000
	casedMask         = 0x2000
	extendedCaseMask  = 0x4000
)

// dbRecord is one row of the unique database record table.
type dbRecord struct {
	Category           uint8
	Combining          uint8
	Bidirectional      uint8
	Mirrored           uint8
	EastAsianWidth     uint8
	QuickCheck         uint8
	GraphemeBreak      uint8
	IndicConjunctBreak uint8
	ExtPict            uint8
}

// database is the computed Modules/unicodedata_db.h equivalent.
type database struct {
	Records         []dbRecord
	BlockNames      []string
	Blocks          []blockOut
	DecompPrefixes  []string
	Index1, Index2  []int
	Shift           int
	DecompData      []int
	DecompIndex1    []int
	DecompIndex2    []int
	DecompShift     int
	CompFirstRanges []compRange
	CompLastRanges  []compRange
	CompIndex       []int
	CompData        []int
	CompShift       int
	Changed         []changedOut
	// Stats printed by the generator.
	UniqueProperties int
	DecompEntries    int
	DecompBytes      int
	TotalFirst       int
	TotalLast        int
	NFCPairs         int
}

// blockOut is one emitted block entry with a resolved name index.
type blockOut struct {
	Start int
	End   int
	Name  int
}

// compRange is one reindex range for NFC composition tables.
type compRange struct {
	Start int
	Count int
	Index int
}

// changedOut is the emitted form of one old-version change table.
type changedOut struct {
	VersionTag  string
	Records     []changeRecord
	Index1      []int
	Index2      []int
	Shift       int
	Normalizing []normalizationChange
}

// makeDatabase computes the database tables, mirroring makeunicodedata.py's
// makeunicodedata.
func makeDatabase(ud *unicodeData, trace int, traceOut io.Writer) (*database, error) {
	db := &database{}
	dummy := dbRecord{}
	table := []dbRecord{dummy}
	cache := map[dbRecord]int{dummy: 0}
	index := make([]int, 0x110000)

	for _, char := range ud.Chars {
		rec := ud.Table[char]
		width := ud.Widths[char]
		if width == "" {
			width = "N"
		}
		eawIdx, err := indexOfString(eastAsianWidthNames, width)
		if err != nil {
			return nil, err
		}
		gbName := ud.GraphemeBreak[char]
		if gbName == "" {
			gbName = "Other"
		}
		gbIdx, err := indexOfString(graphemeClusterNames, gbName)
		if err != nil {
			return nil, err
		}
		extpict := 0
		if char < len(ud.ExtPicts) && ud.ExtPicts[char] {
			extpict = 1
		}
		bidiIdx, err := indexOfString(bidirectionalNames, ud.BidiClasses[char])
		if err != nil {
			return nil, err
		}
		var item dbRecord
		if rec != nil {
			catIdx, err := indexOfString(categoryNames, rec.GeneralCategory)
			if err != nil {
				return nil, fmt.Errorf("U+%04X: %w", char, err)
			}
			combining, err := strconv.Atoi(rec.CanonicalCombining)
			if err != nil || combining < 0 || combining > 255 {
				return nil, fmt.Errorf("U+%04X: bad combining class %q", char, rec.CanonicalCombining)
			}
			mirrored := 0
			if rec.BidiMirrored == "Y" {
				mirrored = 1
			}
			incbName := rec.InCB
			if incbName == "" {
				incbName = "None"
			}
			incbIdx, err := indexOfString(indicConjunctBreakNames, incbName)
			if err != nil {
				return nil, fmt.Errorf("U+%04X: %w", char, err)
			}
			item = dbRecord{
				Category:           uint8(catIdx),
				Combining:          uint8(combining),
				Bidirectional:      uint8(bidiIdx),
				Mirrored:           uint8(mirrored),
				EastAsianWidth:     uint8(eawIdx),
				QuickCheck:         uint8(rec.QuickCheck),
				GraphemeBreak:      uint8(gbIdx),
				IndicConjunctBreak: uint8(incbIdx),
				ExtPict:            uint8(extpict),
			}
		} else {
			if eawIdx != 0 || gbIdx != 0 || extpict != 0 || bidiIdx != 0 {
				item = dbRecord{
					Bidirectional:  uint8(bidiIdx),
					EastAsianWidth: uint8(eawIdx),
					GraphemeBreak:  uint8(gbIdx),
					ExtPict:        uint8(extpict),
				}
			} else {
				continue
			}
		}
		i, ok := cache[item]
		if !ok {
			i = len(table)
			cache[item] = i
			table = append(table, item)
		}
		index[char] = i
	}

	// Decomposition data.
	decompCache := make(map[string]int)
	decompData := []int{0}
	decompPrefixes := []string{""}
	decompIndex := make([]int, 0x110000)
	compFirstMark := make([]bool, 0x110000)
	compLastMark := make([]bool, 0x110000)
	type compPair struct{ l, r, char int }
	var compPairs []compPair
	decompSize := 0
	for _, char := range ud.Chars {
		rec := ud.Table[char]
		if rec == nil {
			continue
		}
		if rec.DecompositionType == "" {
			continue
		}
		decomp := strings.Fields(rec.DecompositionType)
		if len(decomp) > 19 {
			return nil, fmt.Errorf("character %x has a decomposition too large for nfd_nfkd", char)
		}
		prefixText := ""
		if strings.HasPrefix(decomp[0], "<") {
			prefixText = decomp[0]
			decomp = decomp[1:]
		}
		prefixIdx := -1
		for i, p := range decompPrefixes {
			if p == prefixText {
				prefixIdx = i
				break
			}
		}
		if prefixIdx < 0 {
			prefixIdx = len(decompPrefixes)
			decompPrefixes = append(decompPrefixes, prefixText)
		}
		if prefixIdx >= 256 {
			return nil, fmt.Errorf("decomposition prefix index out of range: %d", prefixIdx)
		}
		content := []int{prefixIdx + (len(decomp) << 8)}
		for _, s := range decomp {
			v, err := parseHexValue(s)
			if err != nil {
				return nil, fmt.Errorf("U+%04X: bad decomposition code point %q", char, s)
			}
			content = append(content, v)
		}
		if prefixIdx == 0 && len(content) == 3 && !ud.Exclusions[char] {
			target := ud.Table[content[1]]
			if target != nil && target.CanonicalCombining == "0" {
				l, r := content[1], content[2]
				compFirstMark[l] = true
				compLastMark[r] = true
				compPairs = append(compPairs, compPair{l: l, r: r, char: char})
			}
		}
		key := intsKey(content)
		i, ok := decompCache[key]
		if !ok {
			i = len(decompData)
			decompData = append(decompData, content...)
			decompSize += len(content) * 2
			decompCache[key] = i
		} else if intsKey(decompData[i:i+len(content)]) != key {
			return nil, fmt.Errorf("decomposition cache mismatch at U+%04X", char)
		}
		decompIndex[char] = i
	}

	compFirst := make([]int, 0x110000)
	compLast := make([]int, 0x110000)
	f, l := 0, 0
	var firstRanges, lastRanges []compRange
	fStart, lStart := -1, -1
	prevF, prevL := -1, -1
	for i := 0; i < 0x110000; i++ {
		if compFirstMark[i] {
			compFirst[i] = f
			f++
			if fStart < 0 {
				fStart = i
			} else if prevF+1 != i {
				firstRanges = append(firstRanges, compRange{Start: fStart, Count: prevF - fStart, Index: compFirst[fStart]})
				fStart = i
			}
			prevF = i
		}
		if compLastMark[i] {
			compLast[i] = l
			l++
			if lStart < 0 {
				lStart = i
			} else if prevL+1 != i {
				lastRanges = append(lastRanges, compRange{Start: lStart, Count: prevL - lStart, Index: compLast[lStart]})
				lStart = i
			}
			prevL = i
		}
	}
	if fStart >= 0 {
		firstRanges = append(firstRanges, compRange{Start: fStart, Count: prevF - fStart, Index: compFirst[fStart]})
	}
	if lStart >= 0 {
		lastRanges = append(lastRanges, compRange{Start: lStart, Count: prevL - lStart, Index: compLast[lStart]})
	}
	totalFirst, totalLast := f, l
	compData := make([]int, totalFirst*totalLast)
	for _, p := range compPairs {
		fi := compFirst[p.l]
		li := compLast[p.r]
		compData[fi*totalLast+li] = p.char
	}

	index1, index2, shift, err := splitbins(index, trace, traceOut)
	if err != nil {
		return nil, err
	}
	decompIndex1, decompIndex2, decompShift, err := splitbins(decompIndex, trace, traceOut)
	if err != nil {
		return nil, err
	}
	compIndex, compData2, compShift, err := splitbins(compData, trace, traceOut)
	if err != nil {
		return nil, err
	}

	// Blocks: deduplicate names in block order.
	var blockNames []string
	nameToIndex := make(map[string]int)
	var blocks []blockOut
	for _, b := range ud.Blocks {
		idx, ok := nameToIndex[b.Name]
		if !ok {
			idx = len(blockNames)
			nameToIndex[b.Name] = idx
			blockNames = append(blockNames, b.Name)
		}
		blocks = append(blocks, blockOut{Start: b.Start, End: b.End, Name: idx})
	}

	// Old version change tables.
	var changed []changedOut
	for _, set := range ud.Changed {
		records := []changeRecord{set.Table[0]}
		rcache := map[changeRecord]int{set.Table[0]: 0}
		idx := make([]int, len(set.Table))
		for i, rec := range set.Table {
			n, ok := rcache[rec]
			if !ok {
				n = len(records)
				rcache[rec] = n
				records = append(records, rec)
			}
			idx[i] = n
		}
		c1, c2, cshift, err := splitbins(idx, trace, traceOut)
		if err != nil {
			return nil, err
		}
		changed = append(changed, changedOut{
			VersionTag:  goVersionTag(set.Version),
			Records:     records,
			Index1:      c1,
			Index2:      c2,
			Shift:       cshift,
			Normalizing: set.Normalizing,
		})
	}

	db.Records = table
	db.BlockNames = blockNames
	db.Blocks = blocks
	db.DecompPrefixes = decompPrefixes
	db.Index1, db.Index2, db.Shift = index1, index2, shift
	db.DecompData = decompData
	db.DecompIndex1, db.DecompIndex2, db.DecompShift = decompIndex1, decompIndex2, decompShift
	db.CompFirstRanges, db.CompLastRanges = firstRanges, lastRanges
	db.CompIndex, db.CompData, db.CompShift = compIndex, compData2, compShift
	db.Changed = changed
	db.UniqueProperties = len(table)
	db.DecompEntries = len(decompData)
	db.DecompBytes = decompSize
	db.TotalFirst = totalFirst
	db.TotalLast = totalLast
	db.NFCPairs = len(compPairs)
	return db, nil
}

// typeRecord is one row of the unique character type table.
type typeRecord struct {
	Upper   int32
	Lower   int32
	Title   int32
	Decimal int32
	Digit   int32
	Flags   uint32
}

// numericEntry is one numeric value and the code points having it.
type numericEntry struct {
	Value      string
	Numeric    float64
	Codepoints []int
}

// unicodetype is the computed Objects/unicodetype_db.h equivalent.
type unicodetype struct {
	Records      []typeRecord
	ExtendedCase []int
	Index1       []int
	Index2       []int
	Shift        int
	Numeric      []numericEntry
	Spaces       []int
	Linebreaks   []int
	// Stats.
	UniqueTypes     int
	NumericChars    int
	SpaceCount      int
	LinebreakCount  int
	ExtraCasingSize int
}

// intsEqual reports whether two int slices are equal.
func intsEqual(a, b []int) bool {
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

// makeUnicodetype computes the character type tables, mirroring
// makeunicodedata.py's makeunicodetype.
func makeUnicodetype(ud *unicodeData, trace int, traceOut io.Writer) (*unicodetype, error) {
	ut := &unicodetype{}
	dummy := typeRecord{}
	table := []typeRecord{dummy}
	cache := map[typeRecord]int{dummy: 0}
	index := make([]int, 0x110000)
	numeric := make(map[string][]int)
	var spaces, linebreaks, extraCasing []int

	for _, char := range ud.Chars {
		rec := ud.Table[char]
		if rec == nil {
			continue
		}
		category := rec.GeneralCategory
		bidirectional := ud.BidiClasses[char]
		props := rec.BinaryProperties
		var flags uint32
		switch category {
		case "Lm", "Lt", "Lu", "Ll", "Lo":
			flags |= alphaMask
		}
		if props["Lowercase"] {
			flags |= lowerMask
		}
		if props["Line_Break"] || bidirectional == "B" {
			flags |= linebreakMask
			linebreaks = append(linebreaks, char)
		}
		if category == "Zs" || bidirectional == "WS" || bidirectional == "B" || bidirectional == "S" {
			flags |= spaceMask
			spaces = append(spaces, char)
		}
		if category == "Lt" {
			flags |= titleMask
		}
		if props["Uppercase"] {
			flags |= upperMask
		}
		if char == int(' ') || (len(category) > 0 && category[0] != 'C' && category[0] != 'Z') {
			flags |= printableMask
		}
		if props["XID_Start"] {
			flags |= xidStartMask
		}
		if props["XID_Continue"] {
			flags |= xidContinueMask
		}
		if props["Cased"] {
			flags |= casedMask
		}
		if props["Case_Ignorable"] {
			flags |= caseIgnorableMask
		}
		sc := ud.SpecialCasing[char]
		cf := ud.CaseFolding[char]
		if cf == nil {
			cf = []int{char}
		}
		upper, lower, title := char, char, char
		if rec.SimpleUppercase != "" {
			v, err := parseHexValue(rec.SimpleUppercase)
			if err != nil {
				return nil, fmt.Errorf("U+%04X: bad uppercase mapping", char)
			}
			upper = v
		}
		if rec.SimpleLowercase != "" {
			v, err := parseHexValue(rec.SimpleLowercase)
			if err != nil {
				return nil, fmt.Errorf("U+%04X: bad lowercase mapping", char)
			}
			lower = v
		}
		if rec.SimpleTitlecase != "" {
			v, err := parseHexValue(rec.SimpleTitlecase)
			if err != nil {
				return nil, fmt.Errorf("U+%04X: bad titlecase mapping", char)
			}
			title = v
		} else {
			title = upper
		}
		if sc == nil && !intsEqual(cf, []int{lower}) {
			sc = &caseMapping{Lower: []int{lower}, Title: []int{title}, Upper: []int{upper}}
		}
		var recUpper, recLower, recTitle int32
		if sc == nil {
			if upper == lower && lower == title {
				recUpper, recLower, recTitle = 0, 0, 0
			} else {
				u, l, t := upper-char, lower-char, title-char
				if absInt(u) > 2147483647 || absInt(l) > 2147483647 || absInt(t) > 2147483647 {
					return nil, fmt.Errorf("case delta out of range at U+%04X", char)
				}
				recUpper, recLower, recTitle = int32(u), int32(l), int32(t)
			}
		} else {
			flags |= extendedCaseMask
			l := len(extraCasing) | (len(sc.Lower) << 24)
			extraCasing = append(extraCasing, sc.Lower...)
			if !intsEqual(cf, sc.Lower) {
				l |= len(cf) << 20
				extraCasing = append(extraCasing, cf...)
			}
			u := len(extraCasing) | (len(sc.Upper) << 24)
			extraCasing = append(extraCasing, sc.Upper...)
			recLower = int32(l)
			recUpper = int32(u)
			if intsEqual(sc.Title, sc.Upper) {
				recTitle = recUpper
			} else {
				t := len(extraCasing) | (len(sc.Title) << 24)
				extraCasing = append(extraCasing, sc.Title...)
				recTitle = int32(t)
			}
		}
		decimal := int32(0)
		if rec.DecompositionMapping != "" {
			flags |= decimalMask
			v, err := strconv.Atoi(rec.DecompositionMapping)
			if err != nil {
				return nil, fmt.Errorf("U+%04X: bad decimal value %q", char, rec.DecompositionMapping)
			}
			decimal = int32(v)
		}
		digit := int32(0)
		if rec.NumericType != "" {
			flags |= digitMask
			v, err := strconv.Atoi(rec.NumericType)
			if err != nil {
				return nil, fmt.Errorf("U+%04X: bad digit value %q", char, rec.NumericType)
			}
			digit = int32(v)
		}
		if rec.NumericValue != "" {
			flags |= numericMask
			numeric[rec.NumericValue] = append(numeric[rec.NumericValue], char)
		}
		item := typeRecord{Upper: recUpper, Lower: recLower, Title: recTitle, Decimal: decimal, Digit: digit, Flags: flags}
		i, ok := cache[item]
		if !ok {
			i = len(table)
			cache[item] = i
			table = append(table, item)
		}
		index[char] = i
	}

	var numericEntries []numericEntry
	numericChars := 0
	keys := make([]string, 0, len(numeric))
	for k := range numeric {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		cps := numeric[k]
		sort.Ints(cps)
		numericChars += len(cps)
		if len(cps) == 0 {
			continue
		}
		f, err := parseNumericValue(k)
		if err != nil {
			return nil, fmt.Errorf("bad numeric value %q: %w", k, err)
		}
		numericEntries = append(numericEntries, numericEntry{Value: k, Numeric: f, Codepoints: cps})
	}
	sort.Ints(spaces)
	sort.Ints(linebreaks)

	index1, index2, shift, err := splitbins(index, trace, traceOut)
	if err != nil {
		return nil, err
	}
	ut.Records = table
	ut.ExtendedCase = extraCasing
	ut.Index1, ut.Index2, ut.Shift = index1, index2, shift
	ut.Numeric = numericEntries
	ut.Spaces = spaces
	ut.Linebreaks = linebreaks
	ut.UniqueTypes = len(table)
	ut.NumericChars = numericChars
	ut.SpaceCount = len(spaces)
	ut.LinebreakCount = len(linebreaks)
	ut.ExtraCasingSize = len(extraCasing)
	return ut, nil
}

// absInt returns the absolute value of n.
func absInt(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
