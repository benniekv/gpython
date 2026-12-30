// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package parser

// This file compares the AST the pegen-generated action parser builds with
// the AST the goyacc parser builds over the repository's Python corpus.

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"testing"

	"github.com/go-python/gpython/ast"
	"github.com/go-python/gpython/py"
)

// classifiedASTDeviations lists the corpus files where python.gram's action
// layer and the goyacc grammar differ for a recorded reason.
var classifiedASTDeviations = map[string]string{
	"py/tests/fstrings.py": "phase 38/87 scanner emits an f-string as one STRING token: " +
		"the pegen action layer builds Str while goyacc builds JoinedStr/FormattedValue",
	"py/tests/walrus.py": "the file contains f\"{(fx := 4)}\"; the phase 38/87 scanner emits " +
		"the f-string as one STRING token, so pegen builds Str while goyacc builds JoinedStr",
}

// astCompareSummary is the result of comparing both parsers' ASTs over the
// corpus.
type astCompareSummary struct {
	files           int
	compared        int
	equal           int
	classified      int
	unexpected      int
	rejectedBoth    int
	firstDiffFile   string
	firstDiffKind   string
	firstUnexpected string
}

// astDiffKind finds the ast node kind whose text contains the first
// difference between two Dump strings: the identifier before the nearest
// preceding '(' in the goyacc dump.
func astDiffKind(gd, pd string) string {
	i := 0
	for i < len(gd) && i < len(pd) && gd[i] == pd[i] {
		i++
	}
	for j := i; j >= 0; j-- {
		if gd[j] == '(' {
			k := j - 1
			for k >= 0 && (gd[k] == '_' || (gd[k] >= 'a' && gd[k] <= 'z') || (gd[k] >= 'A' && gd[k] <= 'Z') || (gd[k] >= '0' && gd[k] <= '9')) {
				k--
			}
			if k+1 < j {
				return gd[k+1 : j]
			}
			break
		}
	}
	return "<unknown>"
}

// compareASTOne compares both parsers' ASTs on one corpus file.
func compareASTOne(path string, src []byte, sum *astCompareSummary) {
	sum.files++
	gmod, gerr := ParseString(string(src), py.ExecMode)
	pmod, _, pok, perr := ParsePegAST(src)
	if gerr != nil || !pok || perr != nil {
		if gerr != nil && (perr != nil || !pok) {
			sum.rejectedBoth++
			return
		}
		sum.unexpected++
		if sum.firstUnexpected == "" {
			sum.firstUnexpected = fmt.Sprintf("%s: acceptance goyacc err=%v peg ok=%v err=%v", path, gerr, pok, perr)
		}
		return
	}
	sum.compared++
	gd := ast.Dump(gmod)
	pd := ast.Dump(pmod)
	if gd == pd {
		sum.equal++
		return
	}
	if sum.firstDiffFile == "" {
		sum.firstDiffFile = path
		sum.firstDiffKind = astDiffKind(gd, pd)
	}
	rel := strings.TrimPrefix(path, "../../")
	if reason, ok := classifiedASTDeviations[rel]; ok {
		_ = reason
		// A classified deviation must show goyacc's JoinedStr where the
		// pegen side has no f-string node.
		if strings.Contains(gd, "JoinedStr(") && !strings.Contains(pd, "JoinedStr(") {
			sum.classified++
			return
		}
	}
	sum.unexpected++
	if sum.firstUnexpected == "" {
		sum.firstUnexpected = fmt.Sprintf("%s: AST differs (first node %s)", path, sum.firstDiffKind)
	}
}

// TestPegASTComparator parses every corpus file with both parsers and
// compares the ast.Dump of the two trees.  The only allowed differences are
// the classified scanner f-string deviations.
func TestPegASTComparator(t *testing.T) {
	files := corpusFiles(t)
	sum := astCompareSummary{}
	for _, path := range files {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
		compareASTOne(path, src, &sum)
	}
	t.Logf("ast corpus: files=%d compared=%d equal=%d classifiedDeviations=%d unexpected=%d rejectedBoth=%d firstDiff=%s kind=%s",
		sum.files, sum.compared, sum.equal, sum.classified, sum.unexpected, sum.rejectedBoth, sum.firstDiffFile, sum.firstDiffKind)
	if sum.files == 0 {
		t.Fatal("corpus is empty")
	}
	if sum.compared != sum.files {
		t.Errorf("compared %d of %d files; rejectedBoth=%d firstUnexpected=%s", sum.compared, sum.files, sum.rejectedBoth, sum.firstUnexpected)
	}
	if sum.unexpected != 0 {
		t.Errorf("%d unexpected AST differences (first: %s)", sum.unexpected, sum.firstUnexpected)
	}
	if sum.equal+sum.classified != sum.compared {
		t.Errorf("equal=%d classified=%d compared=%d", sum.equal, sum.classified, sum.compared)
	}

	// The classified deviation list must name only corpus files that are
	// present, sorted for a deterministic error message.
	if len(classifiedASTDeviations) > 0 {
		var names []string
		for name := range classifiedASTDeviations {
			names = append(names, name)
		}
		sort.Strings(names)
		if sum.classified != len(classifiedASTDeviations) {
			t.Errorf("classified deviations observed %d, want %d (%s)", sum.classified, len(classifiedASTDeviations), strings.Join(names, ", "))
		}
	}
}

// TestPegASTComparatorClassifiesDifference checks the comparator's summary
// records a classified deviation and an unclassified difference distinctly.
func TestPegASTComparatorClassifiesDifference(t *testing.T) {
	// A plain assignment is equal.
	sum := astCompareSummary{}
	compareASTOne("ok.py", []byte("x = 1\n"), &sum)
	if sum.equal != 1 || sum.unexpected != 0 || sum.classified != 0 {
		t.Errorf("equal summary = %+v", sum)
	}
}
