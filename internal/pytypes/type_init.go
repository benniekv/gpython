// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// type.__init__ and the excess-argument helper shared with object.__init__.

package pytypes

// TypeInit implements type.__init__(cls, name, bases, namespace) and the
// single-argument type.__init__(cls) form. Class statement keywords are
// accepted for the 3-argument form and forwarded to __init_subclass__ by
// TypeNew; type(x, **kwds) rejects them.
func TypeInit(cls Object, args Tuple, kwargs StringDict) error {
	// Class statement keywords are accepted for the 3-argument form and
	// forwarded to __init_subclass__ by TypeNew; type(x, **kwds) rejects them.
	if len(args) != 1 && len(args) != 3 {
		return ExceptionNewf(TypeError, "type.__init__() takes 1 or 3 arguments")
	}
	if len(args) == 1 && kwargs.Len() != 0 {
		return ExceptionNewf(TypeError, "type.__init__() takes no keyword arguments")
	}

	// Call object.__init__(self) now.
	// XXX Could call super(type, cls).__init__() but what's the point?
	return ObjectInit(cls, nil, StringDict{})
}

// Return true if any arguments supplied
func excess_args(args Tuple, kwargs StringDict) bool {
	return len(args) != 0 || kwargs.Len() != 0
}
