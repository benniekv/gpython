// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unicode character name lookup: the packed name DAWG, derived names (Hangul
// and CJK/Tangut/... ranges), aliases and named sequences, ported from
// Modules/unicodedata.c.

package unicodedata

import "fmt"

// hangulSyllables is CPython's hangul_syllables table: L, V and T spellings.
var hangulSyllables = [28][3]string{
	{"G", "A", ""},
	{"GG", "AE", "G"},
	{"N", "YA", "GG"},
	{"D", "YAE", "GS"},
	{"DD", "EO", "N"},
	{"R", "E", "NJ"},
	{"M", "YEO", "NH"},
	{"B", "YE", "D"},
	{"BB", "O", "L"},
	{"S", "WA", "LG"},
	{"SS", "WAE", "LM"},
	{"", "OE", "LB"},
	{"J", "YO", "LS"},
	{"JJ", "U", "LT"},
	{"C", "WEO", "LP"},
	{"K", "WE", "LH"},
	{"T", "WI", "M"},
	{"P", "YU", "B"},
	{"H", "EU", "BS"},
	{"", "YI", "S"},
	{"", "I", "SS"},
	{"", "", "NG"},
	{"", "", "J"},
	{"", "", "C"},
	{"", "", "K"},
	{"", "", "T"},
	{"", "", "P"},
	{"", "", "H"},
}

// asciiUpperByte uppercases an ASCII byte and leaves all others unchanged,
// matching Py_TOUPPER in the C name lookup.
func asciiUpperByte(b byte) byte {
	if b >= 'a' && b <= 'z' {
		return b - ('a' - 'A')
	}
	return b
}

// asciiEqualFold reports whether a and b are equal ignoring ASCII case.
func asciiEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		if asciiUpperByte(a[i]) != asciiUpperByte(b[i]) {
			return false
		}
	}
	return true
}

// asciiHasPrefixFold reports whether s starts with prefix ignoring ASCII
// case.
func asciiHasPrefixFold(s, prefix string) bool {
	if len(s) < len(prefix) {
		return false
	}
	return asciiEqualFold(s[:len(prefix)], prefix)
}

// isAlias reports whether cp is in the PUA alias range.
func isAlias(cp int) bool {
	return cp >= NameAliasesStart && cp < NameAliasesEnd
}

// isNamedSeq reports whether cp is in the PUA named sequence range.
func isNamedSeq(cp int) bool {
	return cp >= NamedSequencesStart && cp < NamedSequencesEnd
}

// findPrefixID returns the derived name prefix id for code, or -1.
func findPrefixID(code int) int {
	for _, r := range DerivedNameRanges {
		if uint32(code) < r.First {
			return -1
		}
		if uint32(code) <= r.Last {
			return r.PrefixID
		}
	}
	return -1
}

// dawgDecodeVarint decodes an unsigned varint from packed at index and returns
// the next index and the value.
func dawgDecodeVarint(index uint32) (uint32, uint32) {
	var res uint32
	var shift uint
	for {
		b := PackedNameDawg[index]
		res |= uint32(b&0x7f) << shift
		index++
		shift += 7
		if b&0x80 == 0 {
			return index, res
		}
	}
}

// dawgMatchEdge matches one DAWG edge label at namepos.
func dawgMatchEdge(name []byte, size, labelOffset, namepos uint32) int {
	namelen := uint32(len(name))
	if size > 1 && namepos+size > namelen {
		return 0
	}
	for i := uint32(0); i < size; i++ {
		if namepos+i >= namelen {
			return 0
		}
		if PackedNameDawg[labelOffset+i] != asciiUpperByte(name[namepos+i]) {
			if i > 0 {
				return -1
			}
			return 0
		}
	}
	return 1
}

// dawgDecodeEdge decodes one edge and returns lastEdge, -1 for the sentinel
// beyond a final node without outgoing edges.
func dawgDecodeEdge(isFirst bool, prevTarget, edgeOffset uint32) (lastEdge int, size, labelOffset, targetOffset uint32) {
	next, num := dawgDecodeVarint(edgeOffset)
	if num == 0 && isFirst {
		return -1, 0, 0, 0
	}
	last := num & 1
	num >>= 1
	lenIsOne := num & 1
	num >>= 1
	targetOffset = prevTarget + num
	if lenIsOne != 0 {
		size = 1
	} else {
		size = uint32(PackedNameDawg[next])
		next++
	}
	return int(last), size, next, targetOffset
}

// dawgNodeDescendantCount returns the number of names under a node.
func dawgNodeDescendantCount(nodeOffset uint32) uint32 {
	_, num := dawgDecodeVarint(nodeOffset)
	return num >> 1
}

// dawgNodeIsFinal reports whether the node is an accepting state.
func dawgNodeIsFinal(nodeOffset uint32) bool {
	_, num := dawgDecodeVarint(nodeOffset)
	return num&1 != 0
}

// lookupDawgPacked returns the position of name in the packed DAWG, or -1.
func lookupDawgPacked(name []byte) int {
	namelen := uint32(len(name))
	var stringpos uint32
	var nodeOffset uint32
	var result uint32
	for stringpos < namelen {
		final := dawgNodeIsFinal(nodeOffset)
		edgeOffset, _ := dawgDecodeVarint(nodeOffset)
		prevTarget := edgeOffset
		isFirst := true
		for {
			lastEdge, size, labelOffset, targetOffset := dawgDecodeEdge(isFirst, prevTarget, edgeOffset)
			if lastEdge == -1 {
				return -1
			}
			isFirst = false
			prevTarget = targetOffset
			matched := dawgMatchEdge(name, size, labelOffset, stringpos)
			if matched == -1 {
				return -1
			}
			if matched == 1 {
				if final {
					result++
				}
				stringpos += size
				nodeOffset = targetOffset
				break
			}
			if lastEdge == 1 {
				return -1
			}
			result += dawgNodeDescendantCount(targetOffset)
			edgeOffset = labelOffset + size
		}
	}
	if dawgNodeIsFinal(nodeOffset) {
		return int(result)
	}
	return -1
}

// inverseDawgLookup reconstructs the name at position pos of the DAWG.
func inverseDawgLookup(buflen int, pos uint32) (string, bool) {
	buf := make([]byte, 0, buflen)
	var nodeOffset uint32
	for {
		final := dawgNodeIsFinal(nodeOffset)
		edgeOffset, _ := dawgDecodeVarint(nodeOffset)
		if final {
			if pos == 0 {
				if len(buf)+1 == buflen {
					return "", false
				}
				return string(buf), true
			}
			pos--
		}
		prevTarget := edgeOffset
		isFirst := true
		for {
			lastEdge, size, labelOffset, targetOffset := dawgDecodeEdge(isFirst, prevTarget, edgeOffset)
			if lastEdge == -1 {
				return "", false
			}
			isFirst = false
			prevTarget = targetOffset
			descendants := dawgNodeDescendantCount(targetOffset)
			if pos < descendants {
				if len(buf)+int(size) >= buflen {
					return "", false
				}
				for i := uint32(0); i < size; i++ {
					buf = append(buf, PackedNameDawg[labelOffset+i])
				}
				nodeOffset = targetOffset
				break
			} else if lastEdge == 0 {
				pos -= descendants
				edgeOffset = labelOffset + size
			} else {
				return "", false
			}
		}
	}
}

// getUcName returns the Unicode name of code, following _getucname.
func getUcName(old bool, code int) (string, bool) {
	if code < 0 || code >= 0x110000 {
		return "", false
	}
	if isAlias(code) || isNamedSeq(code) {
		return "", false
	}
	if old && getOldRecord(code).Category == 0 {
		return "", false
	}
	prefixID := findPrefixID(code)
	if prefixID == 0 {
		sIndex := code - hangulSBase
		l := sIndex / hangulNCount
		v := (sIndex % hangulNCount) / hangulTCount
		t := sIndex % hangulTCount
		name := "HANGUL SYLLABLE " + hangulSyllables[l][0] + hangulSyllables[v][1] + hangulSyllables[t][2]
		if len(name) >= NameMaxLen {
			return "", false
		}
		return name, true
	}
	if prefixID > 0 {
		prefix := DerivedNamePrefixes[prefixID]
		name := fmt.Sprintf("%s%04X", prefix, code)
		if len(name) >= NameMaxLen {
			return "", false
		}
		return name, true
	}
	index := int(DawgCodepointToPosIndex1[code>>DawgCodepointToPosShift])
	pos := int(DawgCodepointToPosIndex2[(index<<DawgCodepointToPosShift)+(code&((1<<DawgCodepointToPosShift)-1))])
	if pos == DawgCodepointToPosNotFound {
		return "", false
	}
	return inverseDawgLookup(NameMaxLen, uint32(pos))
}

// findSyllable finds the longest matching syllable prefix in one table
// column, mirroring find_syllable.
func findSyllable(s string, count, column int) (length, pos int) {
	length = -1
	pos = -1
	for i := 0; i < count; i++ {
		syllable := hangulSyllables[i][column]
		l := len(syllable)
		if l <= length {
			continue
		}
		if l == 0 || (len(s) >= l && asciiEqualFold(s[:l], syllable)) {
			length = l
			pos = i
		}
	}
	if length == -1 {
		length = 0
	}
	return length, pos
}

// parseHexCode parses a 4 to 6 digit hex suffix for a derived range name.
func parseHexCode(s string) rune {
	if len(s) < 4 || len(s) > 6 {
		return -1
	}
	if s[0] == '0' {
		return -1
	}
	v := 0
	for i := 0; i < len(s); i++ {
		c := asciiUpperByte(s[i])
		v *= 16
		switch {
		case c >= '0' && c <= '9':
			v += int(c - '0')
		case c >= 'A' && c <= 'F':
			v += int(c-'A') + 10
		default:
			return -1
		}
	}
	if v > 0x10ffff {
		return -1
	}
	return rune(v)
}

// getCode looks up the code point for a Unicode character name, mirroring
// _getcode.
func getCode(name string) (rune, bool) {
	prefixIndex := len(DerivedNamePrefixes)
	for i, prefix := range DerivedNamePrefixes {
		if asciiHasPrefixFold(name, prefix) {
			prefixIndex = i
			break
		}
	}
	if prefixIndex == 0 {
		pos := 16
		if len(name) < pos {
			return 0, false
		}
		rest := name[pos:]
		lLen, l := findSyllable(rest, hangulLCount, 0)
		rest = rest[lLen:]
		vLen, v := findSyllable(rest, hangulVCount, 1)
		rest = rest[vLen:]
		tLen, t := findSyllable(rest, hangulTCount, 2)
		rest = rest[tLen:]
		if l != -1 && v != -1 && t != -1 && len(rest) == 0 {
			return rune(hangulSBase + (l*hangulVCount+v)*hangulTCount + t), true
		}
		return 0, false
	}
	if prefixIndex < len(DerivedNamePrefixes) {
		prefixLen := len(DerivedNamePrefixes[prefixIndex])
		v := parseHexCode(name[prefixLen:])
		if v < 0 || findPrefixID(int(v)) != prefixIndex {
			return 0, false
		}
		return v, true
	}
	nameBytes := []byte(name)
	position := lookupDawgPacked(nameBytes)
	if position < 0 || position >= len(DawgPosToCodepoint) {
		return 0, false
	}
	return rune(DawgPosToCodepoint[position]), true
}

// lookupName implements the lookup(name) body: it resolves aliases and named
// sequences and reports the CPython error texts.
func lookupName(old bool, name string) (string, error) {
	if len(name) > NameMaxLen {
		return "", pyKeyError("name too long")
	}
	display := name
	for i := 0; i < len(name); i++ {
		if name[i] == 0 {
			display = name[:i]
			break
		}
	}
	code, ok := getCode(name)
	if !ok {
		return "", pyKeyError(fmt.Sprintf("undefined character name '%s'", display))
	}
	if old && (isAlias(int(code)) || isNamedSeq(int(code))) {
		return "", pyKeyError(fmt.Sprintf("undefined character name '%s'", display))
	}
	if isNamedSeq(int(code)) {
		idx := int(code) - NamedSequencesStart
		seq := NamedSequences[idx]
		out := make([]rune, 0, seq.Seqlen)
		for i := 0; i < seq.Seqlen; i++ {
			out = append(out, rune(seq.Seq[i]))
		}
		return string(out), nil
	}
	if isAlias(int(code)) {
		idx := int(code) - NameAliasesStart
		code = rune(NameAliases[idx])
	}
	return string(code), nil
}
