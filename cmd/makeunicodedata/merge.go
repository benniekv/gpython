// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

// mergeOldVersion records the changes between the new UCD and an older
// version, mirroring makeunicodedata.py's merge_old_version.
func mergeOldVersion(version string, newUD, old *unicodeData) error {
	if len(old.Exclusions) != len(newUD.Exclusions) {
		return fmt.Errorf("exclusions differ for version %s", version)
	}
	for k := range old.Exclusions {
		if !newUD.Exclusions[k] {
			return fmt.Errorf("exclusions differ for version %s", version)
		}
	}

	const none = 0xFF
	bidirChanges := make([]uint8, 0x110000)
	categoryChanges := make([]uint8, 0x110000)
	decimalChanges := make([]uint8, 0x110000)
	mirroredChanges := make([]uint8, 0x110000)
	eawChanges := make([]uint8, 0x110000)
	for i := range bidirChanges {
		bidirChanges[i], categoryChanges[i], decimalChanges[i], mirroredChanges[i], eawChanges[i] = none, none, none, none, none
	}
	numericChanges := make([]float64, 0x110000)
	var normalization []normalizationChange

	for i := 0; i < 0x110000; i++ {
		newRec := newUD.Table[i]
		oldRec := old.Table[i]
		if newRec == nil {
			if oldRec != nil {
				return fmt.Errorf("character U+%04X unassigned in %s but assigned in %s", i, unidataVersion, version)
			}
			if old.BidiClasses[i] != newUD.BidiClasses[i] {
				idx, err := indexOfString(bidirectionalNames, old.BidiClasses[i])
				if err != nil {
					return err
				}
				bidirChanges[i] = uint8(idx)
			}
			continue
		}
		if oldRec == nil {
			// Category 0 is unassigned.
			categoryChanges[i] = 0
			continue
		}
		if old.BidiClasses[i] != newUD.BidiClasses[i] {
			idx, err := indexOfString(bidirectionalNames, old.BidiClasses[i])
			if err != nil {
				return err
			}
			bidirChanges[i] = uint8(idx)
		}
		if recordEqual(oldRec, newRec) {
			continue
		}
		if oldRec.Name != newRec.Name {
			if i >= pua15[0] && i < pua15[1] {
				if oldRec.Name != "" {
					return fmt.Errorf("PUA name change at U+%04X had old name %q", i, oldRec.Name)
				}
			} else {
				return fmt.Errorf("name change at U+%04X not in PUA", i)
			}
		}
		if oldRec.GeneralCategory != newRec.GeneralCategory {
			idx, err := indexOfString(categoryNames, oldRec.GeneralCategory)
			if err != nil {
				return err
			}
			categoryChanges[i] = uint8(idx)
		}
		if oldRec.BidiClass != newRec.BidiClass {
			// Handled through bidi_classes above.
		}
		if oldRec.DecompositionType != newRec.DecompositionType {
			if strings.Contains(oldRec.DecompositionType, " ") {
				return fmt.Errorf("multi-code-point normalization change at U+%04X", i)
			}
			to, err := parseHexValue(oldRec.DecompositionType)
			if err != nil {
				return fmt.Errorf("bad normalization mapping at U+%04X: %w", i, err)
			}
			normalization = append(normalization, normalizationChange{From: i, To: to})
		}
		if oldRec.DecompositionMapping != newRec.DecompositionMapping {
			if len(oldRec.DecompositionMapping) != 1 || oldRec.DecompositionMapping[0] < '0' || oldRec.DecompositionMapping[0] > '9' {
				return fmt.Errorf("decimal change at U+%04X is not a single digit: %q", i, oldRec.DecompositionMapping)
			}
			decimalChanges[i] = uint8(oldRec.DecompositionMapping[0] - '0')
		}
		if oldRec.NumericValue != newRec.NumericValue {
			if oldRec.NumericValue == "" {
				numericChanges[i] = -1
			} else {
				v, err := parseNumericValue(oldRec.NumericValue)
				if err != nil {
					return fmt.Errorf("bad numeric value at U+%04X: %w", i, err)
				}
				if v == 0 || v == -1 {
					return fmt.Errorf("numeric change at U+%04X is %v", i, v)
				}
				numericChanges[i] = v
			}
		}
		if oldRec.BidiMirrored != newRec.BidiMirrored {
			if oldRec.BidiMirrored == "Y" {
				mirroredChanges[i] = 1
			} else {
				mirroredChanges[i] = 0
			}
		}
		if oldRec.ISOComment != newRec.ISOComment || oldRec.SimpleUppercase != newRec.SimpleUppercase ||
			oldRec.SimpleLowercase != newRec.SimpleLowercase || oldRec.SimpleTitlecase != newRec.SimpleTitlecase {
			// Ignored changes: comments and simple case mappings are not
			// used by the old-version view.
		}
		if oldRec.EastAsianWidth != newRec.EastAsianWidth {
			idx, err := indexOfString(eastAsianWidthNames, oldRec.EastAsianWidth)
			if err != nil {
				return err
			}
			eawChanges[i] = uint8(idx)
		}
		if !mapsEqual(oldRec.BinaryProperties, newRec.BinaryProperties) {
			// Derived property changes are not tracked.
		}
		if oldRec.QuickCheck != newRec.QuickCheck {
			// Normalization quick checks are not performed for older versions.
		}
		if oldRec.InCB != newRec.InCB {
			// Indic_Conjunct_Break did not exist for older versions.
		}
		if oldRec.CanonicalCombining != newRec.CanonicalCombining ||
			oldRec.NumericType != newRec.NumericType ||
			oldRec.Unicode1Name != newRec.Unicode1Name {
			return fmt.Errorf("unsupported change at U+%04X", i)
		}
	}

	table := make([]changeRecord, 0x110000)
	for i := 0; i < 0x110000; i++ {
		table[i] = changeRecord{
			Bidi:           bidirChanges[i],
			Category:       categoryChanges[i],
			Decimal:        decimalChanges[i],
			Mirrored:       mirroredChanges[i],
			EastAsianWidth: eawChanges[i],
			Numeric:        numericChanges[i],
		}
	}
	newUD.Changed = append(newUD.Changed, changedSet{
		Version:     version,
		Table:       table,
		Normalizing: normalization,
	})
	return nil
}

// recordEqual compares every compared field of two records (the Python
// dataclass equality).
func recordEqual(a, b *ucdRecord) bool {
	return a.Name == b.Name &&
		a.GeneralCategory == b.GeneralCategory &&
		a.CanonicalCombining == b.CanonicalCombining &&
		a.BidiClass == b.BidiClass &&
		a.DecompositionType == b.DecompositionType &&
		a.DecompositionMapping == b.DecompositionMapping &&
		a.NumericType == b.NumericType &&
		a.NumericValue == b.NumericValue &&
		a.BidiMirrored == b.BidiMirrored &&
		a.Unicode1Name == b.Unicode1Name &&
		a.ISOComment == b.ISOComment &&
		a.SimpleUppercase == b.SimpleUppercase &&
		a.SimpleLowercase == b.SimpleLowercase &&
		a.SimpleTitlecase == b.SimpleTitlecase &&
		a.EastAsianWidth == b.EastAsianWidth &&
		mapsEqual(a.BinaryProperties, b.BinaryProperties) &&
		a.QuickCheck == b.QuickCheck &&
		a.InCB == b.InCB
}

// mapsEqual reports whether two are equal.
func mapsEqual(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for k, v := range a {
		if b[k] != v {
			return false
		}
	}
	return true
}

// indexOfString returns the index of value in values.
func indexOfString(values []string, value string) (int, error) {
	for i, v := range values {
		if v == value {
			return i, nil
		}
	}
	return -1, fmt.Errorf("unknown value %q", value)
}

// parseNumericValue parses a UCD numeric value ("1/2", "3", "-1/2").
func parseNumericValue(s string) (float64, error) {
	if i := strings.IndexByte(s, '/'); i >= 0 {
		num, err := strconv.ParseFloat(s[:i], 64)
		if err != nil {
			return 0, err
		}
		den, err := strconv.ParseFloat(s[i+1:], 64)
		if err != nil {
			return 0, err
		}
		return num / den, nil
	}
	v, err := strconv.ParseFloat(s, 64)
	if math.IsNaN(v) {
		return 0, fmt.Errorf("not a number")
	}
	return v, err
}
