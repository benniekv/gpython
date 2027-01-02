// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unicode normalization: NFD/NFKD decomposition, NFC/NFKC composition,
// quick-check and is_normalized, ported from Modules/unicodedata.c.

package unicodedata

// Hangul syllable constants used by decomposition and composition.
const (
	hangulSBase  = 0xAC00
	hangulLBase  = 0x1100
	hangulVBase  = 0x1161
	hangulTBase  = 0x11A7
	hangulLCount = 19
	hangulVCount = 21
	hangulTCount = 28
	hangulNCount = hangulVCount * hangulTCount
	hangulSCount = hangulLCount * hangulNCount
)

// nfdNfkd decomposes input to NFD when k is false or NFKD when k is true and
// canonically orders the combining runs.
func nfdNfkd(old bool, input []rune, k bool) []rune {
	stack := make([]rune, 0, 20)
	output := make([]rune, 0, len(input)+10)
	for _, r := range input {
		stack = append(stack, r)
		for len(stack) > 0 {
			code := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if code >= hangulSBase && code < hangulSBase+hangulSCount {
				sIndex := int(code - hangulSBase)
				l := rune(hangulLBase + sIndex/hangulNCount)
				v := rune(hangulVBase + (sIndex%hangulNCount)/hangulTCount)
				t := rune(hangulTBase + sIndex%hangulTCount)
				output = append(output, l, v)
				if t != hangulTBase {
					output = append(output, t)
				}
				continue
			}
			if old {
				if v := normalization320[uint32(code)]; v != 0 {
					stack = append(stack, rune(v))
					continue
				}
			}
			index, prefix, count := getDecompRecord(old, int(code))
			if count == 0 || (prefix != 0 && !k) {
				output = append(output, code)
				continue
			}
			for count > 0 {
				count--
				stack = append(stack, rune(DecompData[index+count]))
			}
		}
	}
	// Sort every consecutive run of non-starter characters (combining class
	// != 0) stably by combining class, as canonical ordering requires.
	i := 0
	for i < len(output) {
		prev := int(getRecord(int(output[i])).Combining)
		if prev == 0 {
			i++
			continue
		}
		runStart := i
		i++
		needsSort := false
		for i < len(output) {
			cur := int(getRecord(int(output[i])).Combining)
			if cur == 0 {
				break
			}
			if prev > cur {
				needsSort = true
			}
			prev = cur
			i++
		}
		if !needsSort {
			continue
		}
		for j := runStart + 1; j < i; j++ {
			code := output[j]
			combining := int(getRecord(int(code)).Combining)
			k := j
			for k > runStart {
				previous := output[k-1]
				if int(getRecord(int(previous)).Combining) <= combining {
					break
				}
				output[k] = previous
				k--
			}
			if k != j {
				output[k] = code
			}
		}
	}
	return output
}

// nfcNfkc composes the NFD/NFKD form of input to NFC/NFKC, mirroring CPython's
// nfc_nfkc.
func nfcNfkc(old bool, input []rune, k bool) []rune {
	result := nfdNfkd(old, input, k)
	n := len(result)
	output := make([]rune, 0, n)
	skipped := make(map[int]bool)
	for i := 0; i < n; {
		if skipped[i] {
			delete(skipped, i)
			i++
			continue
		}
		code := result[i]
		if code >= hangulLBase && code < hangulLBase+hangulLCount &&
			i+1 < n && result[i+1] >= hangulVBase && result[i+1] < hangulVBase+hangulVCount {
			lIndex := int(code - hangulLBase)
			vIndex := int(result[i+1] - hangulVBase)
			code = hangulSBase + rune((lIndex*hangulVCount+vIndex)*hangulTCount)
			i += 2
			if i < n && result[i] > hangulTBase && result[i] < hangulTBase+hangulTCount {
				code += result[i] - hangulTBase
				i++
			}
			output = append(output, code)
			continue
		}
		f := findNfcIndex(CompFirstRanges, int(code))
		if f == -1 {
			output = append(output, code)
			i++
			continue
		}
		i1 := i + 1
		comb := 0
		output = append(output, result[i])
		outIdx := len(output) - 1
		for i1 < n {
			code1 := result[i1]
			comb1 := int(getRecord(int(code1)).Combining)
			if comb != 0 {
				if comb1 == 0 {
					break
				}
				if comb >= comb1 {
					i1++
					continue
				}
			}
			l := findNfcIndex(CompLastRanges, int(code1))
			notCombinable := false
			if l == -1 {
				notCombinable = true
			} else {
				index := f*CompTotalLast + l
				index1 := int(CompIndex[index>>CompShift])
				composed := rune(CompData[(index1<<CompShift)+(index&((1<<CompShift)-1))])
				if composed == 0 {
					notCombinable = true
				} else {
					output[outIdx] = composed
					skipped[i1] = true
					i1++
					f = findNfcIndex(CompFirstRanges, int(composed))
					if f == -1 {
						break
					}
				}
			}
			if notCombinable {
				if comb1 == 0 {
					break
				}
				comb = comb1
				i1++
			}
		}
		i++
	}
	return output
}

// Quick-check results as in unicodedata.c.
const (
	quickYes   = 0
	quickMaybe = 1
	quickNo    = 2
)

// isASCII reports whether every rune in input is below 128.
func isASCII(input []rune) bool {
	for _, r := range input {
		if r >= 128 {
			return false
		}
	}
	return true
}

// isNormalizedQuickcheck mirrors is_normalized_quickcheck.
func isNormalizedQuickcheck(old bool, input []rune, nfc, k, yesOnly bool) int {
	if old {
		return quickMaybe
	}
	if isASCII(input) {
		return quickYes
	}
	shift := 0
	if nfc {
		shift += 4
	}
	if k {
		shift += 2
	}
	result := quickYes
	prevCombining := 0
	for _, r := range input {
		rec := getRecord(int(r))
		combining := int(rec.Combining)
		if combining != 0 && prevCombining > combining {
			return quickNo
		}
		prevCombining = combining
		q := int(rec.QuickCheck)
		if yesOnly {
			if q&(3<<shift) != 0 {
				return quickMaybe
			}
		} else {
			switch (q >> shift) & 3 {
			case quickNo:
				return quickNo
			case quickMaybe:
				result = quickMaybe
			}
		}
	}
	return result
}

// runesEqual reports whether two rune slices are equal.
func runesEqual(a, b []rune) bool {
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

// normalizeForm implements normalize(form, input) with the 3.2.0 database
// selected by old.
func normalizeForm(old bool, form string, input []rune) ([]rune, error) {
	if len(input) == 0 {
		return input, nil
	}
	switch form {
	case "NFC":
		if isNormalizedQuickcheck(old, input, true, false, true) == quickYes {
			return input, nil
		}
		return nfcNfkc(old, input, false), nil
	case "NFKC":
		if isNormalizedQuickcheck(old, input, true, true, true) == quickYes {
			return input, nil
		}
		return nfcNfkc(old, input, true), nil
	case "NFD":
		if isNormalizedQuickcheck(old, input, false, false, true) == quickYes {
			return input, nil
		}
		return nfdNfkd(old, input, false), nil
	case "NFKD":
		if isNormalizedQuickcheck(old, input, false, true, true) == quickYes {
			return input, nil
		}
		return nfdNfkd(old, input, true), nil
	}
	return nil, valueError("invalid normalization form")
}

// isNormalizedForm implements is_normalized(form, input).
func isNormalizedForm(old bool, form string, input []rune) (bool, error) {
	if len(input) == 0 {
		return true, nil
	}
	var nfc, k bool
	switch form {
	case "NFC":
		nfc = true
	case "NFKC":
		nfc, k = true, true
	case "NFD":
	case "NFKD":
		k = true
	default:
		return false, valueError("invalid normalization form")
	}
	m := isNormalizedQuickcheck(old, input, nfc, k, false)
	if m == quickMaybe {
		var cmp []rune
		if nfc {
			cmp = nfcNfkc(old, input, k)
		} else {
			cmp = nfdNfkd(old, input, k)
		}
		return runesEqual(input, cmp), nil
	}
	return m == quickYes, nil
}
