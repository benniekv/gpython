// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"testing"
)

// TestFixtureTables checks the generator on the vendored synthetic UCD
// fixture: the measured counts, the decomposition/composition tables, the
// DAWG round-trip, the aliases/sequences/ranges and the 3.2.0 change records.
func TestFixtureTables(t *testing.T) {
	db, ut, nd, err := generateAll("testdata/ucd", false, 0, nil)
	if err != nil {
		t.Fatalf("generateAll failed: %v", err)
	}
	if db.UniqueProperties != 17 || db.DecompEntries != 11 || db.TotalFirst != 2 ||
		db.TotalLast != 1 || db.NFCPairs != 2 {
		t.Errorf("database stats = %+v", db)
	}
	if ut.UniqueTypes != 17 || len(ut.Numeric) != 4 || ut.ExtraCasingSize != 19 {
		t.Errorf("type stats = unique=%d numeric=%d extra=%d", ut.UniqueTypes, len(ut.Numeric), ut.ExtraCasingSize)
	}
	if ut.SpaceCount == 0 || ut.LinebreakCount == 0 {
		t.Errorf("spaces=%d linebreaks=%d, want both non-zero", ut.SpaceCount, ut.LinebreakCount)
	}
	if nd.DawgSizeBytes == 0 || nd.NameCount != 19 || nd.AliasCount != 2 ||
		nd.NamedSeqCount != 1 || nd.DerivedRangeNum != 2 {
		t.Errorf("name stats = %+v", nd)
	}
	if len(nd.DerivedPrefix) != 3 {
		t.Errorf("derived prefixes = %v, want 3", nd.DerivedPrefix)
	}
	if nd.AliasesEnd-nd.AliasesStart != 2 || nd.NamedEnd-nd.NamedStart != 1 {
		t.Errorf("alias/sequence ranges wrong: %d %d", nd.AliasesEnd-nd.AliasesStart, nd.NamedEnd-nd.NamedStart)
	}
	if len(db.Changed) != 1 {
		t.Fatalf("len(Changed) = %d, want 1", len(db.Changed))
	}
	ch := db.Changed[0]
	if ch.VersionTag != "320" {
		t.Errorf("version tag = %q, want 320", ch.VersionTag)
	}
	changeAt := func(cp int) changeRecord {
		mask := (1 << ch.Shift) - 1
		idx := (ch.Index1[cp>>ch.Shift] << ch.Shift) + (cp & mask)
		return ch.Records[ch.Index2[idx]]
	}
	if got := changeAt(0x30).Decimal; got != 1 {
		t.Errorf("decimal change at 0x30 = %d, want 1", got)
	}
	if got := changeAt(0xA9).Mirrored; got != 1 {
		t.Errorf("mirrored change at 0xA9 = %d, want 1", got)
	}
	if got := changeAt(0x61).Category; got == 0xFF {
		t.Errorf("category change at 0x61 not recorded")
	}
	if got := changeAt(0x41).EastAsianWidth; got != 2 {
		t.Errorf("EastAsianWidth change at 0x41 = %d, want 2 (W)", got)
	}
	if got := changeAt(0xBD).Numeric; got != -1 {
		t.Errorf("numeric change at 0xBD = %v, want -1", got)
	}
	if got := changeAt(0x4E00).Numeric; got != -1 {
		t.Errorf("numeric change at 0x4E00 = %v, want -1", got)
	}
	if len(ch.Normalizing) != 1 || ch.Normalizing[0].From != 0xC9 || ch.Normalizing[0].To != 0x45 {
		t.Errorf("normalization changes = %+v", ch.Normalizing)
	}
	// The fixture's 00DF has an unconditional SpecialCasing entry and a
	// different case-fold, so its type record must carry EXTENDED_CASE.
	foundExtended := false
	for _, rec := range ut.Records {
		if rec.Flags&extendedCaseMask != 0 {
			foundExtended = true
		}
	}
	if !foundExtended {
		t.Error("no type record has EXTENDED_CASE set")
	}
}

// TestRenderFilesParse checks that the three rendered files parse as Go and
// are deterministic for the fixture.
func TestRenderFilesParse(t *testing.T) {
	db, ut, nd, err := generateAll("testdata/ucd", false, 0, nil)
	if err != nil {
		t.Fatalf("generateAll failed: %v", err)
	}
	files := []struct {
		name string
		src  []byte
	}{
		{"unicodedata_gen.go", mustRender(t, func() ([]byte, error) { return renderDatabaseGo(db, "unicodedata") })},
		{"unicodetype_gen.go", mustRender(t, func() ([]byte, error) { return renderTypeGo(ut, "unicodedata") })},
		{"unicodename_gen.go", mustRender(t, func() ([]byte, error) { return renderNameGo(nd, "unicodedata") })},
	}
	for _, f := range files {
		if _, err := parser.ParseFile(token.NewFileSet(), f.name, f.src, parser.AllErrors); err != nil {
			t.Errorf("%s does not parse: %v", f.name, err)
		}
	}
	second := mustRender(t, func() ([]byte, error) { return renderDatabaseGo(db, "unicodedata") })
	if string(files[0].src) != string(second) {
		t.Error("renderDatabaseGo is not deterministic")
	}
}

// mustRender returns the rendered bytes or fails the test.
func mustRender(t *testing.T, fn func() ([]byte, error)) []byte {
	t.Helper()
	src, err := fn()
	if err != nil {
		t.Fatalf("render failed: %v", err)
	}
	return src
}

// TestPinnedDataIfPresent runs the generator over the real pinned Unicode
// 17.0.0 data when GPYTHON_UCD_DATA points at a prepared UCD directory, and
// checks the measured CPython table counts and the committed tables.
func TestPinnedDataIfPresent(t *testing.T) {
	dir := os.Getenv("GPYTHON_UCD_DATA")
	if dir == "" {
		t.Skip("GPYTHON_UCD_DATA not set; pinned Unicode data not present")
	}
	db, ut, nd, err := generateAll(dir, false, 0, nil)
	if err != nil {
		t.Fatalf("generateAll(%q) failed: %v", dir, err)
	}
	if db.UniqueProperties != 395 || db.DecompEntries != 12272 || db.TotalFirst != 391 ||
		db.TotalLast != 72 || db.NFCPairs != 961 {
		t.Errorf("database stats = %+v", db)
	}
	if ut.UniqueTypes != 511 || ut.ExtraCasingSize != 1236 || len(ut.Numeric) != 151 {
		t.Errorf("type stats = unique=%d extra=%d numeric=%d", ut.UniqueTypes, ut.ExtraCasingSize, len(ut.Numeric))
	}
	if nd.DawgSizeBytes != 168706 || nd.NameCount != 35536 || nd.AliasCount != 481 ||
		nd.NamedSeqCount != 461 || nd.DerivedRangeNum != 21 {
		t.Errorf("name stats = %+v", nd)
	}
	root := filepath.Join("..", "..")
	committed := filepath.Join(root, "internal", "stdlib", "unicodedata")
	checks := []struct {
		file string
		src  []byte
	}{
		{"unicodedata_gen.go", mustRender(t, func() ([]byte, error) { return renderDatabaseGo(db, "unicodedata") })},
		{"unicodetype_gen.go", mustRender(t, func() ([]byte, error) { return renderTypeGo(ut, "unicodedata") })},
		{"unicodename_gen.go", mustRender(t, func() ([]byte, error) { return renderNameGo(nd, "unicodedata") })},
	}
	for _, c := range checks {
		want, err := os.ReadFile(filepath.Join(committed, c.file))
		if err != nil {
			t.Fatalf("ReadFile %s failed: %v", c.file, err)
		}
		if string(want) != string(c.src) {
			t.Errorf("committed %s differs from pinned-data generation", c.file)
		}
	}
}

// TestUCDURL checks the download URL builder matches CPython's irregular
// 3.2-Update layout and the normal 17.0.0 UCD layout.
func TestUCDURL(t *testing.T) {
	cases := []struct{ tpl, version, want string }{
		{tplUnicodeData, "17.0.0", "https://www.unicode.org/Public/17.0.0/ucd/UnicodeData.txt"},
		{tplDerivedBidiClass, "17.0.0", "https://www.unicode.org/Public/17.0.0/ucd/extracted/DerivedBidiClass.txt"},
		{tplUnicodeData, "3.2.0", "https://www.unicode.org/Public/3.2-Update/UnicodeData-3.2.0.txt"},
	}
	for _, c := range cases {
		if got := ucdURL(c.tpl, c.version); got != c.want {
			t.Errorf("ucdURL(%q, %q) = %q, want %q", c.tpl, c.version, got, c.want)
		}
	}
}
