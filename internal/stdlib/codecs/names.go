// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unicode name lookup used by the namereplace error handler and the
// unicode_escape codec's \N{...} escapes.
//
// The tables come from internal/stdlib/unicodedata (Unicode 17.0.0, the same
// makeunicodedata data CPython 3.15 uses). The packed DAWG decoder below is
// the same algorithm as cmd/makeunicodedata/dawg.go.

package codecs

import (
	"strings"

	ud "github.com/go-python/gpython/internal/stdlib/unicodedata"
)

// errDawgMissing is returned when a name is not in the packed DAWG.
var errDawgMissing = &dawgError{"key not found in dawg"}

// dawgError is the lookup error type for the packed DAWG decoder.
type dawgError struct{ msg string }

// Error returns the message.
func (e *dawgError) Error() string { return e.msg }

// decodeVarintUnsigned decodes an unsigned LEB128 varint at index.
func decodeVarintUnsigned(b []byte, index int) (uint64, int, error) {
	var res uint64
	var shift uint
	for {
		if index >= len(b) {
			return 0, index, errDawgMissing
		}
		by := b[index]
		res |= uint64(by&0x7f) << shift
		index++
		shift += 7
		if by&0x80 == 0 {
			return res, index, nil
		}
	}
}

// decodeNode decodes a node header.
func decodeNode(packed []byte, node int) (int, bool, int, error) {
	x, next, err := decodeVarintUnsigned(packed, node)
	if err != nil {
		return 0, false, 0, err
	}
	return int(x >> 1), x&1 == 1, next, nil
}

// decodeEdge decodes one edge of a node.
func decodeEdge(packed []byte, edgeindex, prevChildOffset, offset int) (int, bool, int, int, error) {
	x, next, err := decodeVarintUnsigned(packed, offset)
	if err != nil {
		return 0, false, 0, 0, err
	}
	if x == 0 && edgeindex == 0 {
		return 0, false, 0, 0, errDawgMissing
	}
	diff := int(x >> 2)
	len1 := (x >> 1) & 1
	lastEdge := x&1 == 1
	childOffset := prevChildOffset + diff
	size := 1
	if len1 == 0 {
		s, n, err := decodeVarintUnsigned(packed, next)
		if err != nil {
			return 0, false, 0, 0, err
		}
		size = int(s)
		next = n
	}
	return childOffset, lastEdge, size, next, nil
}

// matchEdge reports whether packed[edge] matches s at stringpos.
func matchEdge(packed, s []byte, size, nodeOffset, stringpos int) (bool, error) {
	if size > 1 && stringpos+size > len(s) {
		return false, nil
	}
	for i := 0; i < size; i++ {
		if nodeOffset+i >= len(packed) || stringpos+i >= len(s) {
			if i > 0 {
				return false, errDawgMissing
			}
			return false, nil
		}
		if packed[nodeOffset+i] != s[stringpos+i] {
			if i > 0 {
				return false, errDawgMissing
			}
			return false, nil
		}
	}
	return true, nil
}

// lookupPackedIndex returns the ordinal of s among the packed DAWG's words.
func lookupPackedIndex(packed []byte, s string) (int, error) {
	sb := []byte(s)
	stringpos := 0
	nodeOffset := 0
	skipped := 0
	for stringpos < len(sb) {
		_, final, edgeOffset, err := decodeNode(packed, nodeOffset)
		if err != nil {
			return 0, err
		}
		prevChildOffset := edgeOffset
		edgeindex := 0
		for {
			childOffset, lastEdge, size, labelOffset, err := decodeEdge(packed, edgeindex, prevChildOffset, edgeOffset)
			if err != nil {
				return 0, err
			}
			edgeindex++
			prevChildOffset = childOffset
			ok, err := matchEdge(packed, sb, size, labelOffset, stringpos)
			if err != nil {
				return 0, err
			}
			if ok {
				if final {
					skipped++
				}
				stringpos += size
				nodeOffset = childOffset
				break
			}
			if lastEdge {
				return 0, errDawgMissing
			}
			descendantCount, _, _, err := decodeNode(packed, childOffset)
			if err != nil {
				return 0, err
			}
			skipped += descendantCount
			edgeOffset = labelOffset + size
		}
	}
	_, final, _, err := decodeNode(packed, nodeOffset)
	if err != nil {
		return 0, err
	}
	if final {
		return skipped, nil
	}
	return 0, errDawgMissing
}

// inverseLookupPackedPos reconstructs the word at ordinal pos.
func inverseLookupPackedPos(packed []byte, pos int) (string, error) {
	var result []byte
	nodeOffset := 0
	for {
		_, final, edgeOffset, err := decodeNode(packed, nodeOffset)
		if err != nil {
			return "", err
		}
		if final {
			if pos == 0 {
				return string(result), nil
			}
			pos--
		}
		prevChildOffset := edgeOffset
		edgeindex := 0
		for {
			childOffset, lastEdge, size, labelOffset, err := decodeEdge(packed, edgeindex, prevChildOffset, edgeOffset)
			if err != nil {
				return "", err
			}
			edgeindex++
			prevChildOffset = childOffset
			descendantCount, _, _, err := decodeNode(packed, childOffset)
			if err != nil {
				return "", err
			}
			nextpos := pos - descendantCount
			if nextpos < 0 {
				if labelOffset+size > len(packed) {
					return "", errDawgMissing
				}
				result = append(result, packed[labelOffset:labelOffset+size]...)
				nodeOffset = childOffset
				break
			}
			if !lastEdge {
				pos = nextpos
				edgeOffset = labelOffset + size
			} else {
				return "", errDawgMissing
			}
		}
	}
}

// hangul L, V and T jamo short name tables (Unicode Standard Annex #15 order).
var (
	hangulL = []string{"G", "GG", "N", "D", "DD", "R", "M", "B", "BB", "S", "SS", "", "J", "JJ", "C", "K", "T", "P", "H"}
	hangulV = []string{"A", "AE", "YA", "YAE", "EO", "E", "YEO", "YE", "O", "WA", "WAE", "OE", "YO", "U", "WEO", "WE", "WI", "YU", "EU", "YI", "I"}
	hangulT = []string{"", "G", "GG", "GS", "N", "NJ", "NH", "D", "L", "LG", "LM", "LB", "LS", "LT", "LP", "LH", "M", "B", "BS", "S", "SS", "NG", "J", "C", "K", "T", "P", "H"}
)

// hangulSyllableName builds the algorithm name of a Hangul syllable code point.
func hangulSyllableName(cp int) string {
	s := cp - 0xAC00
	l := s / (21 * 28)
	v := (s % (21 * 28)) / 28
	t := s % 28
	return "HANGUL SYLLABLE " + hangulL[l] + hangulV[v] + hangulT[t]
}

// parseHangulSyllable parses HANGUL SYLLABLE <L><V><T> to its code point.
func parseHangulSyllable(name string) (int, bool) {
	rest := strings.TrimPrefix(name, "HANGUL SYLLABLE ")
	if rest == name {
		return 0, false
	}
	li := -1
	for i, l := range hangulL {
		if l != "" && strings.HasPrefix(rest, l) {
			if li < 0 || len(l) > len(hangulL[li]) {
				li = i
			}
		}
	}
	if li < 0 {
		return 0, false
	}
	rest = rest[len(hangulL[li]):]
	vi := -1
	for i, v := range hangulV {
		if strings.HasPrefix(rest, v) {
			if vi < 0 || len(v) > len(hangulV[vi]) {
				vi = i
			}
		}
	}
	if vi < 0 {
		return 0, false
	}
	rest = rest[len(hangulV[vi]):]
	ti := 0
	for i, t := range hangulT {
		if rest == t {
			ti = i
			break
		}
		ti = -1
	}
	if ti < 0 {
		return 0, false
	}
	return 0xAC00 + (li*21+vi)*28 + ti, true
}

// derivedNameRune returns the algorithm name of a derived-name code point.
func derivedNameRune(cp int) (string, bool) {
	for _, r := range ud.DerivedNameRanges {
		if cp < int(r.First) || cp > int(r.Last) {
			continue
		}
		if r.PrefixID == 0 {
			return hangulSyllableName(cp), true
		}
		if r.PrefixID >= len(ud.DerivedNamePrefixes) {
			return "", false
		}
		return ud.DerivedNamePrefixes[r.PrefixID] + upperHex(cp), true
	}
	return "", false
}

// upperHex renders a code point as uppercase hexadecimal, minimum four digits.
func upperHex(cp int) string {
	const digits = "0123456789ABCDEF"
	if cp == 0 {
		return "0000"
	}
	var buf [8]byte
	n := 0
	for cp > 0 {
		buf[n] = digits[cp&0xF]
		cp >>= 4
		n++
	}
	for n < 4 {
		buf[n] = '0'
		n++
	}
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		out[i] = buf[n-1-i]
	}
	return string(out)
}

// codepointToName returns the Unicode name of cp.
func codepointToName(cp rune) (string, bool) {
	c := int(cp)
	if c < 0 || c > 0x10FFFF {
		return "", false
	}
	if name, ok := derivedNameRune(c); ok {
		return name, true
	}
	if c>>ud.DawgCodepointToPosShift >= len(ud.DawgCodepointToPosIndex1) {
		return "", false
	}
	mask := (1 << ud.DawgCodepointToPosShift) - 1
	idx := (int(ud.DawgCodepointToPosIndex1[c>>ud.DawgCodepointToPosShift]) << ud.DawgCodepointToPosShift) + (c & mask)
	if idx < 0 || idx >= len(ud.DawgCodepointToPosIndex2) {
		return "", false
	}
	pos := int(ud.DawgCodepointToPosIndex2[idx])
	if pos == ud.DawgCodepointToPosNotFound {
		return "", false
	}
	name, err := inverseLookupPackedPos(ud.PackedNameDawg, pos)
	if err != nil {
		return "", false
	}
	if name == "" {
		return "", false
	}
	return name, true
}

// nameToText looks a Unicode name up, returning the character or named
// sequence it denotes.
func nameToText(name string) (string, bool) {
	if idx, err := lookupPackedIndex(ud.PackedNameDawg, name); err == nil {
		if idx < 0 || idx >= len(ud.DawgPosToCodepoint) {
			return "", false
		}
		v := int(ud.DawgPosToCodepoint[idx])
		if v >= ud.NameAliasesStart && v < ud.NameAliasesEnd {
			ai := v - ud.NameAliasesStart
			if ai >= 0 && ai < len(ud.NameAliases) {
				return string(rune(ud.NameAliases[ai])), true
			}
			return "", false
		}
		if v >= ud.NamedSequencesStart && v < ud.NamedSequencesEnd {
			si := v - ud.NamedSequencesStart
			if si < 0 || si >= len(ud.NamedSequences) {
				return "", false
			}
			seq := ud.NamedSequences[si]
			var b strings.Builder
			for i := 0; i < seq.Seqlen && i < len(seq.Seq); i++ {
				b.WriteRune(rune(seq.Seq[i]))
			}
			return b.String(), true
		}
		if v >= 0 && v <= 0x10FFFF {
			return string(rune(v)), true
		}
		return "", false
	}
	if cp, ok := parseHangulSyllable(name); ok {
		return string(rune(cp)), true
	}
	for _, prefix := range ud.DerivedNamePrefixes {
		if !strings.HasPrefix(name, prefix) {
			continue
		}
		hex := name[len(prefix):]
		if hex == "" || len(hex) > 8 {
			continue
		}
		cp := 0
		ok := true
		for i := 0; i < len(hex); i++ {
			c := hex[i]
			switch {
			case c >= '0' && c <= '9':
				cp = cp<<4 | int(c-'0')
			case c >= 'A' && c <= 'F':
				cp = cp<<4 | int(c-'A'+10)
			case c >= 'a' && c <= 'f':
				cp = cp<<4 | int(c-'a'+10)
			default:
				ok = false
			}
			if !ok {
				break
			}
		}
		if !ok {
			continue
		}
		got, found := derivedNameRune(cp)
		if found && got == name {
			return string(rune(cp)), true
		}
	}
	return "", false
}
