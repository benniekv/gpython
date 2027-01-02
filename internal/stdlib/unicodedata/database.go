// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Index lookups into the generated Unicode database, type, decomposition,
// composition and 3.2.0 change tables.

package unicodedata

// Character type flag masks from Objects/unicodectype.c, used by the
// generated TypeRecord.Flags field.
const (
	decimalMask     = 0x02
	digitMask       = 0x04
	xidStartMask    = 0x100
	xidContinueMask = 0x200
)

// CompTotalLast is the number of NFC last-character columns. The generator
// does not emit TOTAL_LAST as a constant, so it is derived from the last
// CompLastRanges entry at init.
var CompTotalLast int

// numericByCode maps a code point to its numeric value.
var numericByCode map[uint32]float64

// normalization320 maps a 3.2.0 code point to its old-version decomposition
// target.
var normalization320 map[uint32]uint32

// init derives the composition column count and the numeric and 3.2.0
// normalization lookup maps from the generated tables.
func init() {
	for _, r := range CompLastRanges {
		if total := r.Index + r.Count + 1; total > CompTotalLast {
			CompTotalLast = total
		}
	}
	numericByCode = make(map[uint32]float64, len(NumericValues))
	for _, nv := range NumericValues {
		for _, cp := range nv.Codepoints {
			numericByCode[cp] = nv.Numeric
		}
	}
	normalization320 = make(map[uint32]uint32, len(Normalization320))
	for _, n := range Normalization320 {
		normalization320[n.From] = n.To
	}
}

// getRecord returns the database record for code, mirroring
// _getrecord_ex in unicodedata.c.
func getRecord(code int) DatabaseRecord {
	index := 0
	if code >= 0 && code < 0x110000 {
		index = int(DatabaseIndex1[code>>DatabaseShift])
		index = int(DatabaseIndex2[(index<<DatabaseShift)+(code&((1<<DatabaseShift)-1))])
	}
	return DatabaseRecords[index]
}

// getTypeRecord returns the type record for code.
func getTypeRecord(code int) TypeRecord {
	index := 0
	if code >= 0 && code < 0x110000 {
		index = int(TypeIndex1[code>>TypeIndexShift])
		index = int(TypeIndex2[(index<<TypeIndexShift)+(code&((1<<TypeIndexShift)-1))])
	}
	return TypeRecords[index]
}

// getOldRecord returns the 3.2.0 change record for code.
func getOldRecord(code int) ChangeRecord {
	index := 0
	if code >= 0 && code < 0x110000 {
		index = int(Changes320Index1[code>>Changes320Shift])
		index = int(Changes320Index2[(index<<Changes320Shift)+(code&((1<<Changes320Shift)-1))])
	}
	return ChangeRecords320[index]
}

// getDecompRecord returns the decomposition entry index (pointing at the
// first code point, as CPython's get_decomp_record does after its increment),
// the prefix index and the code point count for code. An old-database
// unassigned code point has no decomposition.
func getDecompRecord(old bool, code int) (index, prefix, count int) {
	if code < 0 || code >= 0x110000 {
		index = 0
	} else if old && getOldRecord(code).Category == 0 {
		index = 0
	} else {
		index = int(DecompIndex1[code>>DecompShift])
		index = int(DecompIndex2[(index<<DecompShift)+(code&((1<<DecompShift)-1))])
	}
	entry := int(DecompData[index])
	count = entry >> 8
	prefix = entry & 255
	index++
	return index, prefix, count
}

// findNfcIndex finds code in the NFC first or last reindex ranges, mirroring
// find_nfc_index.
func findNfcIndex(ranges []CompRange, code int) int {
	for _, r := range ranges {
		if r.Start == 0 {
			break
		}
		if code < r.Start {
			return -1
		}
		if code <= r.Start+r.Count {
			return r.Index + (code - r.Start)
		}
	}
	return -1
}

// numericValueForCode returns the numeric value of code and whether it has
// one.
func numericValueForCode(code int) (float64, bool) {
	v, ok := numericByCode[uint32(code)]
	return v, ok
}
