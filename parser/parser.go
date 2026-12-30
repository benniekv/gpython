// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// This file holds the go generate command to run yacc on the grammar in grammar.y.
// To build y.go:
//      % go generate
//      % go build

// The Go pegen generator produces the replacement parser from CPython's
// Grammar/python.gram (specs/02-language-upgrade/10-go-pegen-plan.md).  The
// entry is wired here from the start; phase 88 of the plan lands the
// generate backend, and phase 92 switches the build to its output.
//
//go:generate goyacc -v y.output grammar.y
//go:generate go run ./pegen/cmd/pegen generate -pkg parser -skip-actions -o parser_gen.go pegen/Grammar/python.gram pegen/Grammar/Tokens
package parser
