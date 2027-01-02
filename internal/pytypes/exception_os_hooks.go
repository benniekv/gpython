// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pytypes

// osErrorNewHook runs the phase 63 OSError subclass selection when installed.
func osErrorNewHook(metatype *Type, args Tuple) *Exception {
	if prepareOSErrorForNew == nil {
		return nil
	}
	if e, ok := prepareOSErrorForNew(metatype, args); ok {
		return e
	}
	return nil
}

// oserrorDefaultAttr reports whether name is one of OSError's attributes that
// reads as None on an exception built without errno arguments.
func oserrorDefaultAttr(e *Exception, name string) bool {
	return e.Base != nil && e.Base.IsSubtype(OSError) &&
		(name == "errno" || name == "strerror" || name == "filename" || name == "filename2")
}
