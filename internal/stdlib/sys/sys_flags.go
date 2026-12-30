// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The sys.flags object for Python 3.15.
//
// CPython exposes sys.flags as a struct sequence whose fields are measured
// from CPython 3.15.2 and 3.15.3; gpython exposes the attributes and a repr
// with the 18 sequence fields in CPython's order. The extra struct-sequence
// attributes (context_aware_warnings, gil, lazy_imports,
// thread_inherit_context, n_fields, n_sequence_fields, n_unnamed_fields) are
// exposed as plain attributes too. Indexing, len() and the count()/index()
// methods of the struct sequence are out of scope for phase 33 (recorded
// deviation in IMPLEMENTATION_PLAN.md).

package sys

import (
	"strings"

	"github.com/go-python/gpython/internal/pycodec"
	"github.com/go-python/gpython/internal/python"
)

// FlagsType is the type of the sys.flags object.
var FlagsType = newFlagsType()

// newFlagsType creates the flags type with its module set to sys so
// type(sys.flags).__module__ matches CPython 3.15.
func newFlagsType() *python.Type {
	t := python.NewType("flags", "Flags provided through command line arguments or environment vars.")
	t.Module = "sys"
	return t
}

// Flags exposes the interpreter flags read through sys.flags.
type Flags struct{}

// Type of this object.
func (f *Flags) Type() *python.Type {
	return FlagsType
}

// flagField pairs a sys.flags attribute name with its value.
type flagField struct {
	name  string
	value python.Object
}

// flagSequenceFields returns the 18 sys.flags sequence fields in CPython
// 3.15.2's order: the 17 fixed fields followed by utf8_mode and the two
// remaining fields, with utf8_mode read from the runtime UTF-8 mode state.
func flagSequenceFields() []flagField {
	return []flagField{
		{"debug", python.Int(0)},
		{"inspect", python.Int(0)},
		{"interactive", python.Int(0)},
		{"optimize", python.Int(0)},
		{"dont_write_bytecode", python.Int(0)},
		{"no_user_site", python.Int(0)},
		{"no_site", python.Int(0)},
		{"ignore_environment", python.Int(0)},
		{"verbose", python.Int(0)},
		{"bytes_warning", python.Int(0)},
		{"quiet", python.Int(0)},
		{"hash_randomization", python.Int(1)},
		{"isolated", python.Int(0)},
		{"dev_mode", python.False},
		{"utf8_mode", utf8ModeInt()},
		{"warn_default_encoding", python.Int(0)},
		{"safe_path", python.False},
		{"int_max_str_digits", python.Int(4300)},
	}
}

// utf8ModeInt returns sys.flags.utf8_mode as 1 when UTF-8 mode is on and 0
// when it is off.
func utf8ModeInt() python.Int {
	if pycodec.UTF8Mode() {
		return 1
	}
	return 0
}

// flagExtraFields returns the fields CPython 3.15 exposes on sys.flags that
// are not part of its 18-item sequence.
func flagExtraFields() []flagField {
	return []flagField{
		{"context_aware_warnings", python.Int(0)},
		{"gil", python.Int(1)},
		{"lazy_imports", python.Int(-1)},
		{"thread_inherit_context", python.Int(0)},
		{"n_fields", python.Int(22)},
		{"n_sequence_fields", python.Int(18)},
		{"n_unnamed_fields", python.Int(0)},
	}
}

// M__getattr__ exposes each measured sys.flags field as an attribute.
func (f *Flags) M__getattr__(name string) (python.Object, error) {
	for _, field := range flagSequenceFields() {
		if field.name == name {
			return field.value, nil
		}
	}
	for _, field := range flagExtraFields() {
		if field.name == name {
			return field.value, nil
		}
	}
	// SMOKE-FIX: flagsprobe.py exposed that gpython reported "'flags' object has
	// no attribute 'nope'" where CPython 3.15.2 reports "'sys.flags' object has
	// no attribute 'nope'"; fixed by naming sys.flags in the AttributeError.
	return nil, python.ExceptionNewf(python.AttributeError, "'sys.flags' object has no attribute '%s'", name)
}

// M__repr__ matches CPython 3.15's struct-sequence repr for the 18 sequence
// fields, for example sys.flags(debug=0, ..., utf8_mode=1, ...).
func (f *Flags) M__repr__() (python.Object, error) {
	var out strings.Builder
	out.WriteString("sys.flags(")
	for i, field := range flagSequenceFields() {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(field.name)
		out.WriteByte('=')
		rep, err := python.ReprAsString(field.value)
		if err != nil {
			return nil, err
		}
		out.WriteString(rep)
	}
	out.WriteByte(')')
	return python.String(out.String()), nil
}

// flagsInstance is the single sys.flags object installed in the sys module.
var flagsInstance = &Flags{}
