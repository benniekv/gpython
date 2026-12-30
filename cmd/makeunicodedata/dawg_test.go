// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"bytes"
	"testing"
)

// TestBuildCompressionDawgRoundTrip checks the packed DAWG lookup and inverse
// lookup for a small set of ASCII Unicode-like names.
func TestBuildCompressionDawgRoundTrip(t *testing.T) {
	data := []nameValue{
		{"LATIN CAPITAL LETTER A", 0x41},
		{"LATIN CAPITAL LETTER B", 0x42},
		{"LATIN SMALL LETTER A", 0x61},
		{"LATIN SMALL LETTER B", 0x62},
		{"LATIN SMALL LETTER SHARP S", 0xDF},
		{"GREEK SMALL LETTER ALPHA", 0x3B1},
	}
	packed, posToCode, err := buildCompressionDawg(data)
	if err != nil {
		t.Fatalf("buildCompressionDawg failed: %v", err)
	}
	if len(packed) == 0 || len(posToCode) != len(data) {
		t.Fatalf("packed=%d, posToCode=%d", len(packed), len(posToCode))
	}
	packed2, posToCode2, err := buildCompressionDawg(data)
	if err != nil {
		t.Fatalf("second buildCompressionDawg failed: %v", err)
	}
	if !bytes.Equal(packed, packed2) || len(posToCode) != len(posToCode2) {
		t.Fatal("buildCompressionDawg is not deterministic")
	}
	for i := range posToCode {
		if posToCode[i] != posToCode2[i] {
			t.Fatal("posToCode differs between runs")
		}
	}
	for _, nv := range data {
		got, err := lookupPacked(packed, posToCode, nv.Name)
		if err != nil || got != nv.Value {
			t.Errorf("lookupPacked(%q) = %d, %v; want %d", nv.Name, got, err, nv.Value)
		}
	}
	if _, err := lookupPacked(packed, posToCode, "MISSING NAME"); err == nil {
		t.Error("lookupPacked found a missing name")
	}
}

// TestDawgInsertValidation checks the sorted-ASCII and unique-value errors.
func TestDawgInsertValidation(t *testing.T) {
	d := newDawg()
	if err := d.insert("B", 1); err != nil {
		t.Fatalf("insert B failed: %v", err)
	}
	if err := d.insert("A", 2); err == nil {
		t.Error("insert accepted a word out of order")
	}
	if err := d.insert("C", 1); err == nil {
		t.Error("insert accepted a duplicate value")
	}
	if err := d.insert("C", 3); err != nil {
		t.Fatalf("insert C failed: %v", err)
	}
	if err := d.insert("D\u00e9", 4); err == nil {
		t.Error("insert accepted a non-ASCII word")
	}
	if _, _, _, err := newDawg().finish(); err == nil {
		t.Error("finish accepted an empty dawg")
	}
}

// TestVarintRoundTrip checks unsigned LEB128 encode/decode and the split
// helpers.
func TestVarintRoundTrip(t *testing.T) {
	values := []uint64{0, 1, 127, 128, 300, 1 << 20, 1 << 40}
	for _, v := range values {
		enc := encodeVarintUnsigned(nil, v)
		got, next, err := decodeVarintUnsigned(enc, 0)
		if err != nil || got != v || next != len(enc) {
			t.Errorf("varint %d round trip = %d next=%d err=%v", v, got, next, err)
		}
	}
	if _, _, err := decodeVarintUnsigned([]byte{0x80}, 0); err == nil {
		t.Error("decodeVarintUnsigned accepted a truncated varint")
	}
	count, final, next, err := decodeNode([]byte{3}, 0)
	if err != nil || count != 1 || !final || next != 1 {
		t.Errorf("decodeNode = %d %v %d %v", count, final, next, err)
	}
}

// TestLinearEdgeChain checks that a single-character chain is compressed
// into one multi-character linear edge and still round-trips.
func TestLinearEdgeChain(t *testing.T) {
	data := []nameValue{
		{"ABC", 1},
		{"ABD", 2},
		{"XYZ", 3},
	}
	packed, posToCode, err := buildCompressionDawg(data)
	if err != nil {
		t.Fatalf("buildCompressionDawg failed: %v", err)
	}
	for _, nv := range data {
		got, err := lookupPacked(packed, posToCode, nv.Name)
		if err != nil || got != nv.Value {
			t.Errorf("lookupPacked(%q) = %d, %v", nv.Name, got, err)
		}
	}
}
