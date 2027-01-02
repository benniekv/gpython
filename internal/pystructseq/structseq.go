// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package pystructseq implements CPython's structseq types (the C
// PyStructSequence API) for the Go accelerators. A structseq is a tuple
// subclass with a fixed leading sequence of fields plus named-only fields and
// count/index methods, used for os.stat_result, os.uname_result,
// resource.struct_rusage and the grp/pwd entry types.
package pystructseq

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// Spec describes one structseq type.
type Spec struct {
	// Name is the type name (for example "stat_result").
	Name string
	// Module is the __module__ reported by the type (for example "os").
	Module string
	// Doc is the type docstring.
	Doc string
	// Fields lists every named field in sequence-then-extra order.
	Fields []string
	// SeqLen is the number of leading fields exposed as the tuple sequence.
	SeqLen int
	// NFields overrides the reported n_fields when non-zero (stat_result
	// reports 19 with 16 named fields and 3 unnamed internal fields).
	NFields int
	// NUnnamed is the reported n_unnamed_fields.
	NUnnamed int
	// FieldDocs optionally maps a field name to its docstring.
	FieldDocs map[string]string
}

// typeSpecs maps a constructed type to its spec for instance lookups.
var typeSpecs = map[*pytypes.Type]*Spec{}

// fieldDescriptor is one named field descriptor in the type dictionary.
type fieldDescriptor struct {
	name  string
	index int
	typ   *pytypes.Type
	doc   string
}

// descriptorType is the type of a structseq field descriptor.
var descriptorType = pytypes.NewTypeInModule("member_descriptor", "builtins",
	"member descriptor")

// init readies the shared descriptor type.
func init() {
	if err := descriptorType.Ready(); err != nil {
		panic(err)
	}
}

// Type returns the descriptor's type.
func (f *fieldDescriptor) Type() *pytypes.Type { return descriptorType }

// M__get__ implements the descriptor protocol; access returns the field value.
func (f *fieldDescriptor) M__get__(instance, owner pytypes.Object) (pytypes.Object, error) {
	if instance == nil || instance == pytypes.Object(pytypes.None) {
		return f, nil
	}
	obj, ok := instance.(*Object)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"descriptor '%s' for '%s' objects doesn't apply to a '%s' object",
			f.name, f.typ.DisplayName(), instance.Type().Name)
	}
	return obj.values[f.index], nil
}

// M__repr__ returns CPython's member descriptor repr.
func (f *fieldDescriptor) M__repr__() (pytypes.Object, error) {
	return pytypes.String("<member '" + f.name + "' of '" + f.typ.DisplayName() + "' objects>"), nil
}

// Object is one structseq instance.
type Object struct {
	typ    *pytypes.Type
	values []pytypes.Object
}

// Type returns the structseq type.
func (o *Object) Type() *pytypes.Type { return o.typ }

// spec returns the Spec backing o's type.
func (o *Object) spec() *Spec { return typeSpecs[o.typ] }

// NewType builds and readies a structseq type from spec.
func NewType(spec Spec) *pytypes.Type {
	t := pytypes.NewTypeInModule(spec.Name, spec.Module, spec.Doc)
	typeSpecs[t] = &spec
	t.New = func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return newFromArgs(metatype, &spec, args, kwargs)
	}
	t.Dict.Set("n_fields", pytypes.Int(spec.nFields()))
	t.Dict.Set("n_sequence_fields", pytypes.Int(spec.SeqLen))
	t.Dict.Set("n_unnamed_fields", pytypes.Int(spec.NUnnamed))
	for i, name := range spec.Fields {
		doc := ""
		if spec.FieldDocs != nil {
			doc = spec.FieldDocs[name]
		}
		t.Dict.Set(name, &fieldDescriptor{name: name, index: i, typ: t, doc: doc})
	}
	t.Dict.Set("count", pytypes.MustNewMethod("count", seqCount, 0,
		"Return number of occurrences of value."))
	t.Dict.Set("index", pytypes.MustNewMethod("index", seqIndex, 0,
		"Return first index of value.\n\nRaises ValueError if the value is not present."))
	if err := t.Ready(); err != nil {
		panic(err)
	}
	return t
}

// nFields returns the reported n_fields.
func (s *Spec) nFields() int {
	if s.NFields != 0 {
		return s.NFields
	}
	return len(s.Fields)
}

// newFromArgs constructs a structseq from a sequence argument or keywords.
func newFromArgs(t *pytypes.Type, spec *Spec, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) == 1 && kwargs.Len() == 0 {
		items, err := pytypes.SequenceTuple(args[0])
		if err != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "constructor requires a sequence")
		}
		min := spec.SeqLen
		if len(items) < min {
			if spec.NUnnamed > 0 || len(spec.Fields) != spec.SeqLen {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"%s() takes an at least %d-sequence (%d-sequence given)",
					t.DisplayName(), min, len(items))
			}
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() takes a %d-sequence (%d-sequence given)",
				t.DisplayName(), min, len(items))
		}
		if len(items) > len(spec.Fields) {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() takes an at most %d-sequence (%d-sequence given)",
				t.DisplayName(), len(spec.Fields), len(items))
		}
		vals := make([]pytypes.Object, len(spec.Fields))
		for i := range vals {
			if i < len(items) {
				vals[i] = items[i]
			} else {
				vals[i] = pytypes.None
			}
		}
		return New(t, vals), nil
	}
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes at most 1 argument (%d given)", t.DisplayName(), len(args))
	}
	vals := make([]pytypes.Object, len(spec.Fields))
	for i := range vals {
		vals[i] = pytypes.None
	}
	seen := 0
	for _, item := range kwargs.Items() {
		index := -1
		for i, name := range spec.Fields {
			if name == item.Key {
				index = i
				break
			}
		}
		if index < 0 {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() got an unexpected keyword argument '%s'", t.DisplayName(), item.Key)
		}
		vals[index] = item.Value
		seen++
	}
	if seen != len(spec.Fields) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes exactly %d arguments (%d given)", t.DisplayName(), len(spec.Fields), seen)
	}
	return New(t, vals), nil
}

// New builds an instance of structseq type t with the given field values.
func New(t *pytypes.Type, values []pytypes.Object) *Object {
	spec := typeSpecs[t]
	vals := make([]pytypes.Object, len(spec.Fields))
	copy(vals, values)
	for i := range vals {
		if vals[i] == nil {
			vals[i] = pytypes.None
		}
	}
	return &Object{typ: t, values: vals}
}

// M__len__ implements len(); the sequence length is the first SeqLen fields.
func (o *Object) M__len__() (pytypes.Object, error) {
	return pytypes.Int(o.spec().SeqLen), nil
}

// M__getitem__ implements indexing and slicing over the sequence fields.
func (o *Object) M__getitem__(key pytypes.Object) (pytypes.Object, error) {
	seq := pytypes.Tuple(o.values[:o.spec().SeqLen])
	return pytypes.GetItem(seq, key)
}

// M__iter__ iterates over the sequence fields.
func (o *Object) M__iter__() (pytypes.Object, error) {
	seq := pytypes.Tuple(o.values[:o.spec().SeqLen])
	return pytypes.NewIterator(seq), nil
}

// M__contains__ tests membership in the sequence fields.
func (o *Object) M__contains__(item pytypes.Object) (pytypes.Object, error) {
	for _, elem := range o.values[:o.spec().SeqLen] {
		eq, err := pytypes.Eq(elem, item)
		if err != nil {
			return nil, err
		}
		if eq == pytypes.True {
			return pytypes.True, nil
		}
	}
	return pytypes.False, nil
}

// M__repr__ renders the structseq repr with its sequence fields.
func (o *Object) M__repr__() (pytypes.Object, error) {
	spec := o.spec()
	var out strings.Builder
	out.WriteString(spec.Module)
	out.WriteByte('.')
	out.WriteString(spec.Name)
	out.WriteByte('(')
	for i := 0; i < spec.SeqLen; i++ {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(spec.Fields[i])
		out.WriteByte('=')
		rep, err := pytypes.ReprAsString(o.values[i])
		if err != nil {
			return nil, err
		}
		out.WriteString(rep)
	}
	out.WriteByte(')')
	return pytypes.String(out.String()), nil
}

// M__getattr__ exposes extra named fields and default None for missing ones
// only when the name is not found in the type dict.
func (o *Object) M__getattr__(name string) (pytypes.Object, error) {
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError,
		"'%s' object has no attribute '%s'", o.typ.Name, name)
}

// seqCount implements structseq.count(value).
func seqCount(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	obj, rest, err := receiver("count", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s.count() takes exactly one argument (%d given)", obj.typ.Name, len(rest))
	}
	count := 0
	for _, elem := range obj.values[:obj.spec().SeqLen] {
		eq, err := pytypes.Eq(elem, rest[0])
		if err != nil {
			return nil, err
		}
		if eq == pytypes.True {
			count++
		}
	}
	return pytypes.Int(count), nil
}

// seqIndex implements structseq.index(value[, start[, stop]]).
func seqIndex(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	obj, rest, err := receiver("index", self, args)
	if err != nil {
		return nil, err
	}
	if len(rest) < 1 || len(rest) > 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s.index() takes 1 to 3 arguments (%d given)", obj.typ.Name, len(rest))
	}
	seq := obj.values[:obj.spec().SeqLen]
	start, stop := 0, len(seq)
	if len(rest) >= 2 {
		n, err := pytypes.MakeGoInt(rest[1])
		if err != nil {
			return nil, err
		}
		start = n
	}
	if len(rest) >= 3 {
		n, err := pytypes.MakeGoInt(rest[2])
		if err != nil {
			return nil, err
		}
		stop = n
	}
	if start < 0 {
		start += len(seq)
		if start < 0 {
			start = 0
		}
	}
	if stop < 0 {
		stop += len(seq)
	}
	if stop > len(seq) {
		stop = len(seq)
	}
	for i := start; i < stop && i < len(seq); i++ {
		eq, err := pytypes.Eq(seq[i], rest[0])
		if err != nil {
			return nil, err
		}
		if eq == pytypes.True {
			return pytypes.Int(i), nil
		}
	}
	return nil, pytypes.ExceptionNewf(pytypes.ValueError,
		"%s.index(x): x not in tuple", obj.typ.Name)
}

// receiver resolves the structseq receiver from a bound or unbound method call.
func receiver(name string, self pytypes.Object, args pytypes.Tuple) (*Object, pytypes.Tuple, error) {
	if obj, ok := self.(*Object); ok {
		return obj, args, nil
	}
	if len(args) == 0 {
		return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unbound method %s.%s() needs an argument", self.Type().Name, name)
	}
	if obj, ok := args[0].(*Object); ok {
		return obj, args[1:], nil
	}
	return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
		"descriptor '%s' for '%s' objects doesn't apply to a '%s' object",
		name, self.Type().Name, args[0].Type().Name)
}
