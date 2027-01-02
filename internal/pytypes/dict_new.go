// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// dict() construction, split from dict.go to keep both files focused.

package pytypes

// DictNew implements dict(): an empty dict with no argument, a copy of a
// mapping (a StringDict or a frozendict), pairs from an iterable, and keyword
// arguments. A frozendict argument is copied through its items, so
// dict(frozendict) works without the string-keyed iterable path seeing keys.
//
// SMOKE-FIX: dict(zip(a, b)) built an empty dict and dropped non-string keys
// because the iterable-of-pairs branch only called Set for str keys, which
// broke re._constants.CH_NEGATE (a dict of integer category pairs) and
// textwrap's import. Pairs now accept any hashable key through SetObject.
func DictNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	if len(args) > 1 {
		return nil, ExceptionNewf(TypeError, "dict expects at most one argument")
	}
	out := NewStringDict()
	if len(args) == 1 {
		// dict(mapping) copies the mapping. This used to run every
		// argument through SequenceList and fail with "TypeError:
		// 'non-tuple sequence'" for a dict argument, although dictDoc
		// documents `dict(mapping)`; found by the phase 1 test
		// internal/pytypes/tests/dict_update.py (`dict(d)`).
		if mapping, ok := dictPayload(args[0]); ok {
			for _, item := range mapping.Items() {
				out.Set(item.Key, item.Value)
			}
		} else if frozen, ok := args[0].(*FrozenDict); ok {
			for _, item := range frozen.Items() {
				out.Set(item.Key, item.Value)
			}
		} else if proxy, ok := args[0].(*MappingProxy); ok {
			// dict(mappingproxy) copies a class __dict__ view; typing's
			// get_type_hints calls dict(vars(cls)).
			for _, item := range proxy.Mapping().ObjectItems() {
				if err := out.SetObject(item.Key, item.Value); err != nil {
					return nil, err
				}
			}
		} else {
			arg := args[0]
			seq, err := SequenceList(arg)
			if err != nil {
				return nil, err
			}
			for index, i := range seq.Items {
				var pair Tuple
				switch z := i.(type) {
				case Tuple:
					pair = z
				default:
					// FIXME phase 59: a string element in the iterable
					// keeps gpython's existing TypeError ("non-tuple
					// sequence") that internal/pytypes/tests/dict.py pins
					// for dict("a"); CPython 3.15 reports ValueError for a
					// one-character string and treats a two-character
					// string as a pair. Only list and other sequence
					// elements use the CPython pair conversion here.
					if _, isString := i.(String); isString {
						return nil, ExceptionNewf(TypeError, "non-tuple sequence")
					}
					var convErr error
					pair, convErr = SequenceTuple(i)
					if convErr != nil {
						return nil, ExceptionNewf(TypeError,
							"cannot convert dictionary update sequence element #%d to a sequence", index)
					}
				}
				if len(pair) != 2 {
					return nil, ExceptionNewf(ValueError,
						"dictionary update sequence element #%d has length %d; 2 is required",
						index, len(pair))
				}
				if err := out.SetObject(pair[0], pair[1]); err != nil {
					return nil, err
				}
			}
		}
	}
	for _, item := range kwargs.Items() {
		out.Set(item.Key, item.Value)
	}
	return out, nil
}
