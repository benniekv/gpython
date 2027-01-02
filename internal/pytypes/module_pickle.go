// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The module type's pickle refusal: copy.copy(module) and pickle raise
// TypeError "cannot pickle 'module' object", as CPython 3.15's module type
// does.

package pytypes

// moduleReduceError implements module.__reduce_ex__(protocol) and
// module.__reduce__().
func moduleReduceError(self Object, args Tuple) (Object, error) {
	recv, _, err := dunderReceiver("__reduce_ex__", self, args)
	if err != nil {
		return nil, err
	}
	return nil, ExceptionNewf(TypeError, "cannot pickle '%s' object", recv.Type().Name)
}

// init installs the module reduction methods.
func init() {
	ModuleType.Dict.Set("__reduce_ex__", MustNewMethod("__reduce_ex__", moduleReduceError, 0,
		"Helper for pickle."))
	ModuleType.Dict.Set("__reduce__", MustNewMethod("__reduce__", moduleReduceError, 0,
		"Helper for pickle."))
}
