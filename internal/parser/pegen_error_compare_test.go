// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file compares the SyntaxError the pegen-generated parser produces for
// the phase 91 probe corpus with the golden recorded from CPython 3.15.2.
// The golden and its provenance (oracle path, version, date and command) live
// in testdata/pegen_error_golden.jsonl; it was generated from CPython, never
// from gpython.

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pegenrt"
)

// pegenErrorGolden is one record of the oracle golden file.
type pegenErrorGolden struct {
	ID        string `json:"id"`
	Src       string `json:"src"`
	Type      string `json:"type"`
	Msg       string `json:"msg"`
	Lineno    int    `json:"lineno"`
	Offset    int    `json:"offset"`
	EndLineno int    `json:"end_lineno"`
	EndOffset int    `json:"end_offset"`
}

// classifiedErrorDeviations records probes where gpython cannot reproduce
// CPython's message because a language feature or scanner capability is
// missing.  A mismatch is only accepted when its probe id is listed here.
var classifiedErrorDeviations = map[string]string{
	// The ast package has no TypeAlias/TypeParam* nodes, so the valid
	// type-parameter alternatives fail before the invalid_* rule can run.
	"invalid_type_param_bound":          "ast package has no TypeParam nodes",
	"invalid_type_param_constraints":    "ast package has no TypeParam nodes",
	"invalid_type_param_ps_bound":       "ast package has no TypeParam nodes",
	"invalid_type_param_ps_constraints": "ast package has no TypeParam nodes",
	// The scanner reports a malformed f-string itself, at the scanner
	// position and without CPython's end range, so the message matches
	// but the offsets/end offsets do not; a t-string is still emitted as
	// one STRING token, so the tstring_* invalid rules do not run.
	"invalid_expression_lambda_fstring":          "f-string scanner reports the error without CPython's end range",
	"invalid_expression_lambda_tstring":          "scanner emits a t-string as one STRING token",
	"invalid_fstring_replacement_field_empty":    "f-string scanner reports the error without CPython's end range",
	"invalid_fstring_replacement_field_x":        "f-string scanner reports the error without CPython's end range",
	"invalid_fstring_replacement_field_unclosed": "f-string scanner reports the error at a different position",
	"invalid_fstring_single_rbrace":              "f-string scanner reports the error without CPython's end range",
	"invalid_fstring_missing_conversion":         "f-string scanner reports the error without CPython's end range",
	"invalid_fstring_valid_before_bang":          "f-string scanner reports the error without CPython's end range",
	"invalid_fstring_valid_before_colon":         "f-string scanner reports the error without CPython's end range",
	"invalid_fstring_expect_colon_or_brace":      "f-string scanner reports the error without CPython's end range",
	"invalid_fstring_unterminated":               "f-string scanner reports the error at a different position",
	"invalid_tstring_replacement_field_empty":    "scanner emits a t-string as one STRING token",
	"invalid_tstring_replacement_field_x":        "scanner emits a t-string as one STRING token",
	"invalid_string_tstring_concat0":             "scanner emits a t-string as one STRING token",
	"invalid_string_tstring_concat1":             "scanner emits a t-string as one STRING token",
	// The ast package has no match/pattern nodes, so a literal pattern
	// action errors before the invalid pattern rule can produce its message.
	"invalid_match_stmt2":     "ast package has no match/pattern nodes",
	"invalid_case_block0":     "ast package has no match/pattern nodes",
	"invalid_case_block1":     "ast package has no match/pattern nodes",
	"invalid_as_pattern0":     "ast package has no match/pattern nodes",
	"invalid_as_pattern1":     "ast package has no match/pattern nodes",
	"invalid_class_pattern":   "ast package has no match/pattern nodes",
	"invalid_mapping_pattern": "ast package has no match/pattern nodes",
	// The ast package has no TryStar node, so except* fails in the action.
	"invalid_try_stmt3": "ast package has no TryStar node",
	// The scanner counts a tab as eight columns but does not track the
	// tab/space consistency CPython's tokenizer checks for TabError.
	"scanner_tab_space_mix": "scanner does not detect inconsistent tab/space indentation",
}

// loadPegenErrorGolden reads the golden JSONL file, skipping the provenance
// and field comment lines.
func loadPegenErrorGolden(t *testing.T) []pegenErrorGolden {
	t.Helper()
	f, err := os.Open("testdata/pegen_error_golden.jsonl")
	if err != nil {
		t.Fatalf("open golden: %v", err)
	}
	defer f.Close()
	var records []pegenErrorGolden
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 0, 64*1024), 4*1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		var rec pegenErrorGolden
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			t.Fatalf("golden line %q: %v", line, err)
		}
		records = append(records, rec)
	}
	if err := sc.Err(); err != nil {
		t.Fatalf("read golden: %v", err)
	}
	if len(records) == 0 {
		t.Fatal("golden has no records")
	}
	return records
}

// errorCompareSummary is the result of comparing the generated parser's
// errors with the golden over the probe corpus.
type errorCompareSummary struct {
	probes     int
	matches    int
	classified int
	unexpected int
	firstDiff  string
	diffs      []string
}

// errorSummaryString formats a SyntaxError's compared fields for a mismatch
// report.
func errorSummaryString(typ, msg string, line, off, endLine, endOff int) string {
	return fmt.Sprintf("%s %q %d:%d-%d:%d", typ, msg, line, off, endLine, endOff)
}

// comparePegenErrorOne runs one probe and updates sum.
func comparePegenErrorOne(rec pegenErrorGolden, sum *errorCompareSummary) {
	sum.probes++
	_, _, ok, err := ParsePegAST([]byte(rec.Src))
	if rec.Type == "OK" {
		if err != nil || !ok {
			sum.unexpected++
			if sum.firstDiff == "" {
				sum.firstDiff = fmt.Sprintf("%s: expected OK, got ok=%v err=%v", rec.ID, ok, err)
			}
		} else {
			sum.matches++
		}
		return
	}
	var gotType, gotMsg string
	var gotLine, gotOff, gotEndLine, gotEndOff int
	if err == nil {
		gotType = "OK"
	} else if se, is := err.(*pegenrt.SyntaxError); is {
		gotType = se.Type.String()
		gotMsg = se.Message
		gotLine, gotOff = se.Line, se.Col
		gotEndLine, gotEndOff = se.EndLine, se.EndCol
	} else {
		gotType = "OTHER"
		gotMsg = err.Error()
	}
	if gotType == rec.Type && gotMsg == rec.Msg &&
		gotLine == rec.Lineno && gotOff == rec.Offset &&
		gotEndLine == rec.EndLineno && gotEndOff == rec.EndOffset {
		sum.matches++
		return
	}
	if reason, classified := classifiedErrorDeviations[rec.ID]; classified {
		_ = reason
		sum.classified++
		return
	}
	sum.unexpected++
	want := errorSummaryString(rec.Type, rec.Msg, rec.Lineno, rec.Offset, rec.EndLineno, rec.EndOffset)
	got := errorSummaryString(gotType, gotMsg, gotLine, gotOff, gotEndLine, gotEndOff)
	msg := fmt.Sprintf("%s src=%q\n  want %s\n   got %s", rec.ID, rec.Src, want, got)
	if sum.firstDiff == "" {
		sum.firstDiff = msg
	}
	if len(sum.diffs) < 60 {
		sum.diffs = append(sum.diffs, msg)
	}
}

// TestPegErrorComparator compares the generated parser's SyntaxError type,
// message, line, offset and end position with CPython 3.15.2 for every probe
// in the golden, counting classified deviations separately.
func TestPegErrorComparator(t *testing.T) {
	records := loadPegenErrorGolden(t)
	sum := errorCompareSummary{}
	for _, rec := range records {
		comparePegenErrorOne(rec, &sum)
	}
	t.Logf("pegen error corpus: probes=%d matches=%d classifiedDeviations=%d unexpected=%d firstDiff=%s",
		sum.probes, sum.matches, sum.classified, sum.unexpected, sum.firstDiff)
	for _, d := range sum.diffs {
		t.Logf("DIFF %s", d)
	}
	if sum.unexpected != 0 {
		t.Errorf("%d unexpected error differences; first:\n%s", sum.unexpected, sum.firstDiff)
	}
	if sum.matches+sum.classified+sum.unexpected != sum.probes {
		t.Errorf("matches=%d classified=%d unexpected=%d probes=%d",
			sum.matches, sum.classified, sum.unexpected, sum.probes)
	}
	if sum.classified != len(classifiedErrorDeviations) {
		t.Errorf("classified deviations observed %d, want %d", sum.classified, len(classifiedErrorDeviations))
	}
}
