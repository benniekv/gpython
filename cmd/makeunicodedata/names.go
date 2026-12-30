// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"io"
	"strings"
)

// namedSequenceOut is one emitted named sequence with the fixed 4-slot array.
type namedSequenceOut struct {
	Seqlen int
	Seq    [4]int
}

// nameData is the computed Modules/unicodename_db.h equivalent.
type nameData struct {
	PackedDawg     []byte
	PosToCodepoint []int
	InverseIndex1  []int
	InverseIndex2  []int
	InverseShift   int
	NotFound       int
	AliasesStart   int
	AliasesEnd     int
	NameAliases    []int
	NamedStart     int
	NamedEnd       int
	NamedSequences []namedSequenceOut
	DerivedRanges  []derivedRange
	DerivedPrefix  []string
	// Stats.
	NameCount       int
	DawgSizeBytes   int
	PosCount        int
	AliasCount      int
	NamedSeqCount   int
	DerivedRangeNum int
}

// makeUnicodename builds the name DAWG and the related alias/sequence tables,
// mirroring makeunicodedata.py's makeunicodename.
func makeUnicodename(ud *unicodeData, trace int, traceOut io.Writer) (*nameData, error) {
	nd := &nameData{}
	var data []nameValue
	maxLen := 0
	for _, char := range ud.Chars {
		rec := ud.Table[char]
		if rec == nil {
			continue
		}
		name := strings.TrimSpace(rec.Name)
		if name != "" && name[0] != '<' {
			if len(name) > maxLen {
				maxLen = len(name)
			}
			data = append(data, nameValue{Name: name, Value: char})
		}
	}
	if maxLen >= nameMaxLen {
		return nil, fmt.Errorf("name length %d exceeds NAME_MAXLEN %d", maxLen, nameMaxLen)
	}
	packed, posToCodepoint, err := buildCompressionDawg(data)
	if err != nil {
		return nil, err
	}
	notfound := len(posToCodepoint)
	inverseList := make([]int, 0x110000)
	for i := range inverseList {
		inverseList[i] = notfound
	}
	for pos, codepoint := range posToCodepoint {
		if codepoint < 0 || codepoint >= len(inverseList) {
			return nil, fmt.Errorf("DAWG value %d out of range", codepoint)
		}
		inverseList[codepoint] = pos
	}
	index1, index2, shift, err := splitbins(inverseList, trace, traceOut)
	if err != nil {
		return nil, err
	}
	var aliases []int
	for _, a := range ud.Aliases {
		aliases = append(aliases, a.Char)
	}
	var seqs []namedSequenceOut
	for _, seq := range ud.NamedSeq {
		if len(seq.Seq) < 2 || len(seq.Seq) > 4 {
			return nil, fmt.Errorf("named sequence %q has length %d", seq.Name, len(seq.Seq))
		}
		var out namedSequenceOut
		out.Seqlen = len(seq.Seq)
		copy(out.Seq[:], seq.Seq)
		for _, cp := range seq.Seq {
			if cp > 0xFFFF {
				return nil, fmt.Errorf("named sequence %q has code point above 0xFFFF", seq.Name)
			}
		}
		seqs = append(seqs, out)
	}
	nd.PackedDawg = packed
	nd.PosToCodepoint = posToCodepoint
	nd.InverseIndex1, nd.InverseIndex2, nd.InverseShift = index1, index2, shift
	nd.NotFound = notfound
	nd.AliasesStart = nameAliasesStart
	nd.AliasesEnd = nameAliasesStart + len(aliases)
	nd.NameAliases = aliases
	nd.NamedStart = namedSequencesStart
	nd.NamedEnd = namedSequencesStart + len(seqs)
	nd.NamedSequences = seqs
	nd.DerivedRanges = ud.DerivedRanges
	nd.DerivedPrefix = ud.DerivedPre
	nd.NameCount = len(data)
	nd.DawgSizeBytes = len(packed)
	nd.PosCount = len(posToCodepoint)
	nd.AliasCount = len(aliases)
	nd.NamedSeqCount = len(seqs)
	nd.DerivedRangeNum = len(ud.DerivedRanges)
	return nd, nil
}
