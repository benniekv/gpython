// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package sre implements CPython's _sre accelerator: the SRE bytecode
// virtual machine, the re.Pattern, re.Match and _sre.SRE_Scanner types, the
// internal SRE_Template type and the _sre module surface.
//
// CPython 3.15 parses regular expressions and compiles them to SRE bytecode
// in Python (Lib/re/_parser.py and Lib/re/_compiler.py); the C _sre module
// executes that bytecode. This package is the Go port of the execution half
// (Modules/_sre/sre.c and sre_lib.h), so the carried Lib/re package can use
// it unchanged. Go's regexp package is RE2 and has neither backreferences
// nor lookahead, so the match loop is hand-written.
//
// The module is registered as _sre from the Go package sre because the go
// tool skips directories whose names start with an underscore. Its opcode
// ids, position codes, categories and flags come from the generated
// constants_gen.go and casefix_gen.go (cmd/generate-sre-constants and
// cmd/generate-re-casefix), which mirror Lib/re/_constants.py and
// Lib/re/_casefix.py.
//
// Recorded deviations from CPython 3.15.2:
//   - The search driver skips sre.c's prefix and charset fast paths, so every
//     candidate start position runs through match(); the observable match
//     result, spans and captures are identical.
//   - _sre.compile accepts bytearray and memoryview-like objects through the
//     SreBuffer method instead of the C buffer protocol; memoryview itself is
//     not implemented yet (Gap 4).
//   - Pattern.match is registered as the same Go function as prefixmatch, as
//     CPython 3.15 aliases it, so argument errors name prefixmatch.
//   - The Python-level re package still cannot import: Lib/re/__init__.py
//     imports enum (blocked at `class EnumDict(dict)` because gpython's dict
//     is not subclassable) and functools (blocked by the missing reversed
//     builtin and collections/operator/itertools/_thread/_weakref modules),
//     and Lib/re/_compiler.py imports _casefix whose integer-keyed dict
//     literal hits StringDict's string-only keys. The _sre module, the
//     Pattern/Match/Scanner/Template types and every opcode are complete and
//     tested directly; see IMPLEMENTATION_PLAN.md phase 54.
package sre
