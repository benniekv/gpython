// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file holds the go generate command to run yacc on the grammar in grammar.y.
// To build y.go:
//      % go generate
//      % go build

// The Go pegen generator produces the production parser from CPython's
// Grammar/python.gram (specs/02-language-upgrade/10-go-pegen-plan.md).  The
// entry is wired here from the start; phase 88 of the plan lands the
// generate backend, phase 90 adds the action layer, and phase 92 measured
// the performance gate.  The gate failed, but the user decision of 2026-12-30
// switched production to the pegen-generated parser; grammar.y and y.go stay
// in the tree as the oracle (ParseGoyacc/ParseStringGoyacc).
//
//go:generate goyacc -v y.output grammar.y
//go:generate go run ../../cmd/pegen generate -pkg parser -o parser_gen.go ../../Grammar/python.gram ../../Grammar/Tokens
package parser
