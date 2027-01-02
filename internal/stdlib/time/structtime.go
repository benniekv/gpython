// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The time.struct_time type: a nine-item sequence with tm_zone and tm_gmtoff
// attributes, matching CPython 3.15's structseq contract.

package time

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// structTimeType is time.struct_time, a subclass of tuple.
var structTimeType = newStructTimeType()

// newStructTimeType builds the struct_time type with tuple as its base.
func newStructTimeType() *pytypes.Type {
	t := pytypes.TupleType.NewType("struct_time", structTimeDoc, structTimeNew, nil)
	t.Module = "time"
	return t
}

// structTime is a time.struct_time value. items holds the nine sequence
// fields; zone and gmtoff hold the two named-only fields (None when absent).
type structTime struct {
	items  pytypes.Tuple
	zone   pytypes.Object
	gmtoff pytypes.Object
}

// Type returns time.struct_time.
func (s *structTime) Type() *pytypes.Type { return structTimeType }

// structTimeNew implements time.struct_time(sequence[, dict]).
func structTimeNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var seq pytypes.Object
	seqName := "sequence"
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"time.struct_time() takes at most 2 arguments (%d given)", len(args))
	}
	if len(args) >= 1 {
		seq = args[0]
	}
	if len(args) == 2 {
		if _, ok := args[1].(pytypes.StringDict); !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"time.struct_time() takes a dict as second arg, if any")
		}
	}
	if kwargs.Len() > 0 {
		for _, key := range kwargs.Keys() {
			if key != seqName {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"structseq() got an unexpected keyword argument '%s'", key)
			}
		}
		if v, ok := kwargs.Get(seqName); ok {
			seq = v
		}
	}
	if seq == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"structseq() missing required argument 'sequence' (pos 1)")
	}
	items, err := pytypes.SequenceTuple(seq)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "constructor requires a sequence")
	}
	if len(items) < 9 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"time.struct_time() takes an at least 9-sequence (%d-sequence given)", len(items))
	}
	if len(items) > 11 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"time.struct_time() takes an at most 11-sequence (%d-sequence given)", len(items))
	}
	st := &structTime{
		items:  items[:9].Copy(),
		zone:   pytypes.None,
		gmtoff: pytypes.None,
	}
	if len(items) > 9 {
		st.zone = items[9]
	}
	if len(items) > 10 {
		st.gmtoff = items[10]
	}
	return st, nil
}

// field returns the named-only or sequence field at index.
func (s *structTime) field(index int) pytypes.Object {
	switch {
	case index < 9:
		return s.items[index]
	case index == 9:
		return s.zone
	default:
		return s.gmtoff
	}
}

// M__getattr__ exposes the struct_time field attributes.
func (s *structTime) M__getattr__(name string) (pytypes.Object, error) {
	if index, ok := structTimeFieldIndex[name]; ok {
		return s.field(index), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError,
		"'time.struct_time' object has no attribute '%s'", name)
}

// structTimeFieldIndex maps each struct_time field name to its index.
var structTimeFieldIndex = map[string]int{
	"tm_year":   0,
	"tm_mon":    1,
	"tm_mday":   2,
	"tm_hour":   3,
	"tm_min":    4,
	"tm_sec":    5,
	"tm_wday":   6,
	"tm_yday":   7,
	"tm_isdst":  8,
	"tm_zone":   9,
	"tm_gmtoff": 10,
}

// structFieldDocOrder lists the field names in CPython's declaration order.
var structFieldDocOrder = []string{
	"tm_year", "tm_mon", "tm_mday", "tm_hour", "tm_min", "tm_sec",
	"tm_wday", "tm_yday", "tm_isdst", "tm_zone", "tm_gmtoff",
}

// structField is the descriptor object for one struct_time field. It carries
// the field's measured docstring and returns the field value when bound to an
// instance.
type structField struct {
	name  string
	index int
	dict  pytypes.StringDict
}

// newStructField builds the descriptor for the named field.
func newStructField(name string, index int) *structField {
	return &structField{
		name:  name,
		index: index,
		dict: pytypes.NewStringDictFromItems(
			pytypes.DictItem{Key: "__doc__", Value: pytypes.String(structTimeFieldDocs[name])},
			pytypes.DictItem{Key: "__name__", Value: pytypes.String(name)},
		),
	}
}

// structFieldType is the type of a struct_time field descriptor.
var structFieldType = pytypes.NewTypeInModule("member_descriptor", "builtins",
	"member descriptor")

// Type returns the descriptor's type.
func (f *structField) Type() *pytypes.Type { return structFieldType }

// GetDict returns the descriptor's attribute dictionary.
func (f *structField) GetDict() pytypes.StringDict { return f.dict }

// M__get__ implements the descriptor protocol for class and instance access.
func (f *structField) M__get__(instance, owner pytypes.Object) (pytypes.Object, error) {
	if instance == nil || instance == pytypes.None {
		return f, nil
	}
	st, ok := instance.(*structTime)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"descriptor '%s' for 'time.struct_time' objects doesn't apply to a '%s' object",
			f.name, instance.Type().Name)
	}
	return st.field(f.index), nil
}

// M__repr__ returns CPython's member descriptor repr.
func (f *structField) M__repr__() (pytypes.Object, error) {
	return pytypes.String("<member '" + f.name + "' of 'time.struct_time' objects>"), nil
}

// M__len__ implements len(struct_time), which is the nine-item sequence length.
func (s *structTime) M__len__() (pytypes.Object, error) { return pytypes.Int(9), nil }

// M__getitem__ implements indexing and slicing of the nine-item sequence.
func (s *structTime) M__getitem__(key pytypes.Object) (pytypes.Object, error) {
	return pytypes.GetItem(s.items, key)
}

// M__iter__ iterates the nine-item sequence.
func (s *structTime) M__iter__() (pytypes.Object, error) {
	return pytypes.NewIterator(s.items), nil
}

// M__contains__ tests membership in the nine-item sequence.
func (s *structTime) M__contains__(item pytypes.Object) (pytypes.Object, error) {
	for _, elem := range s.items {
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

// structTimeRepr formats CPython's struct_time repr from the nine fields.
func (s *structTime) structTimeRepr() (string, error) {
	var out strings.Builder
	out.WriteString("time.struct_time(")
	for i, name := range structFieldDocOrder[:9] {
		if i > 0 {
			out.WriteString(", ")
		}
		out.WriteString(name)
		out.WriteByte('=')
		rep, err := pytypes.ReprAsString(s.items[i])
		if err != nil {
			return "", err
		}
		out.WriteString(rep)
	}
	out.WriteByte(')')
	return out.String(), nil
}

// M__repr__ returns the struct_time repr.
func (s *structTime) M__repr__() (pytypes.Object, error) {
	text, err := s.structTimeRepr()
	if err != nil {
		return nil, err
	}
	return pytypes.String(text), nil
}

// M__str__ returns the same text as repr, as CPython does for structseq.
func (s *structTime) M__str__() (pytypes.Object, error) { return s.M__repr__() }

// M__hash__ hashes the nine sequence fields like the equivalent tuple.
func (s *structTime) M__hash__() (pytypes.Object, error) {
	return pytypes.Hash(s.items)
}

// sequenceOther returns the nine-item tuple of other when other is a tuple or
// struct_time, and ok false otherwise.
func (s *structTime) sequenceOther(other pytypes.Object) (pytypes.Tuple, bool) {
	switch o := other.(type) {
	case pytypes.Tuple:
		return o, true
	case *structTime:
		return o.items, true
	}
	return nil, false
}

// M__eq__ compares the nine fields with a tuple or struct_time.
func (s *structTime) M__eq__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := s.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return s.items.M__eq__(b)
}

// M__ne__ compares the nine fields with a tuple or struct_time.
func (s *structTime) M__ne__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := s.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return s.items.M__ne__(b)
}

// M__lt__ orders the nine fields lexicographically against a tuple.
func (s *structTime) M__lt__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := s.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return s.items.M__lt__(b)
}

// M__le__ orders the nine fields lexicographically against a tuple.
func (s *structTime) M__le__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := s.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return s.items.M__le__(b)
}

// M__gt__ orders the nine fields lexicographically against a tuple.
func (s *structTime) M__gt__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := s.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return s.items.M__gt__(b)
}

// M__ge__ orders the nine fields lexicographically against a tuple.
func (s *structTime) M__ge__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := s.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	return s.items.M__ge__(b)
}

// M__add__ concatenates the nine fields with a tuple or struct_time,
// returning a plain tuple as CPython does.
func (s *structTime) M__add__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := s.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	out := make(pytypes.Tuple, 0, len(s.items)+len(b))
	out = append(out, s.items...)
	out = append(out, b...)
	return out, nil
}

// M__radd__ concatenates a tuple on the left with the nine fields, returning
// a plain tuple.
func (s *structTime) M__radd__(other pytypes.Object) (pytypes.Object, error) {
	b, ok := s.sequenceOther(other)
	if !ok {
		return pytypes.NotImplemented, nil
	}
	out := make(pytypes.Tuple, 0, len(b)+len(s.items))
	out = append(out, b...)
	out = append(out, s.items...)
	return out, nil
}

// M__mul__ repeats the nine fields into a plain tuple.
func (s *structTime) M__mul__(other pytypes.Object) (pytypes.Object, error) {
	n, err := indexArgInt(other)
	if err != nil {
		return nil, err
	}
	if n <= 0 {
		return pytypes.Tuple{}, nil
	}
	out := make(pytypes.Tuple, 0, len(s.items)*n)
	for i := 0; i < n; i++ {
		out = append(out, s.items...)
	}
	return out, nil
}

// M__rmul__ repeats the nine fields into a plain tuple.
func (s *structTime) M__rmul__(other pytypes.Object) (pytypes.Object, error) {
	return s.M__mul__(other)
}

// structTimeCount implements struct_time.count(value).
func structTimeCount(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 || len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"count() takes exactly one argument (%d given)", len(args))
	}
	st, ok := self.(*structTime)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"descriptor 'count' for 'time.struct_time' objects doesn't apply to a '%s' object",
			self.Type().Name)
	}
	count := 0
	for _, item := range st.items {
		eq, err := pytypes.Eq(item, args[0])
		if err != nil {
			return nil, err
		}
		if eq == pytypes.True {
			count++
		}
	}
	return pytypes.Int(count), nil
}

// structTimeIndex implements struct_time.index(value).
func structTimeIndex(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 || len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"index() takes exactly one argument (%d given)", len(args))
	}
	st, ok := self.(*structTime)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"descriptor 'index' for 'time.struct_time' objects doesn't apply to a '%s' object",
			self.Type().Name)
	}
	for i, item := range st.items {
		eq, err := pytypes.Eq(item, args[0])
		if err != nil {
			return nil, err
		}
		if eq == pytypes.True {
			return pytypes.Int(i), nil
		}
	}
	return nil, pytypes.ExceptionNewf(pytypes.ValueError, "tuple.index(x): x not in tuple")
}

// Interface checks for structTime and structField.
var (
	_ pytypes.Object        = (*structTime)(nil)
	_ pytypes.I__getattr__  = (*structTime)(nil)
	_ pytypes.I__len__      = (*structTime)(nil)
	_ pytypes.I__getitem__  = (*structTime)(nil)
	_ pytypes.I__iter__     = (*structTime)(nil)
	_ pytypes.I__contains__ = (*structTime)(nil)
	_ pytypes.I__repr__     = (*structTime)(nil)
	_ pytypes.I__str__      = (*structTime)(nil)
	_ pytypes.I__hash__     = (*structTime)(nil)
	_ pytypes.I__eq__       = (*structTime)(nil)
	_ pytypes.I__ne__       = (*structTime)(nil)
	_ pytypes.I__lt__       = (*structTime)(nil)
	_ pytypes.I__le__       = (*structTime)(nil)
	_ pytypes.I__gt__       = (*structTime)(nil)
	_ pytypes.I__ge__       = (*structTime)(nil)
	_ pytypes.I__add__      = (*structTime)(nil)
	_ pytypes.I__radd__     = (*structTime)(nil)
	_ pytypes.I__mul__      = (*structTime)(nil)
	_ pytypes.I__rmul__     = (*structTime)(nil)
	_ pytypes.Object        = (*structField)(nil)
	_ pytypes.IGetDict      = (*structField)(nil)
	_ pytypes.I__get__      = (*structField)(nil)
	_ pytypes.I__repr__     = (*structField)(nil)
)
