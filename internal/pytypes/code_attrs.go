// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Code object attributes for warnings and traceback.
//
// Phase 36/65 own the full code object property surface. The properties added
// here are the ones Lib/warnings.py and Lib/contextlib.py read from
// frame.f_code while running the phase 56 probes: co_filename, co_freevars,
// co_cellvars, co_argcount, co_posonlyargcount, co_kwonlyargcount, co_nlocals,
// co_stacksize, co_flags, co_firstlineno, co_code, co_consts, co_names,
// co_varnames and co_lnotab.

package pytypes

// codeTuple converts a name slice to a Python tuple of interned strings.
func codeNameTuple(names []string) Tuple {
	out := make(Tuple, len(names))
	for i, name := range names {
		out[i] = String(name).Intern()
	}
	return out
}

// init registers the code object attributes.
func init() {
	stringProp := func(name string, get func(*Code) string) {
		CodeType.Dict.Set(name, &Property{
			Fget: func(self Object) (Object, error) {
				return String(get(self.(*Code))), nil
			},
		})
	}
	intProp := func(name string, get func(*Code) int32) {
		CodeType.Dict.Set(name, &Property{
			Fget: func(self Object) (Object, error) {
				return Int(get(self.(*Code))), nil
			},
		})
	}
	stringProp("co_filename", func(c *Code) string { return c.Filename })
	stringProp("co_lnotab", func(c *Code) string { return c.Lnotab })
	stringProp("co_code", func(c *Code) string { return c.Code })
	intProp("co_argcount", func(c *Code) int32 { return c.Argcount })
	intProp("co_posonlyargcount", func(c *Code) int32 { return c.Posonlyargcount })
	intProp("co_kwonlyargcount", func(c *Code) int32 { return c.Kwonlyargcount })
	intProp("co_nlocals", func(c *Code) int32 { return c.Nlocals })
	intProp("co_stacksize", func(c *Code) int32 { return c.Stacksize })
	intProp("co_flags", func(c *Code) int32 { return c.Flags })
	intProp("co_firstlineno", func(c *Code) int32 { return c.Firstlineno })
	CodeType.Dict.Set("co_freevars", &Property{
		Fget: func(self Object) (Object, error) {
			return codeNameTuple(self.(*Code).Freevars), nil
		},
	})
	CodeType.Dict.Set("co_cellvars", &Property{
		Fget: func(self Object) (Object, error) {
			return codeNameTuple(self.(*Code).Cellvars), nil
		},
	})
	CodeType.Dict.Set("co_names", &Property{
		Fget: func(self Object) (Object, error) {
			return codeNameTuple(self.(*Code).Names), nil
		},
	})
	CodeType.Dict.Set("co_varnames", &Property{
		Fget: func(self Object) (Object, error) {
			return codeNameTuple(self.(*Code).Varnames), nil
		},
	})
	CodeType.Dict.Set("co_consts", &Property{
		Fget: func(self Object) (Object, error) {
			return self.(*Code).Consts, nil
		},
	})
}
