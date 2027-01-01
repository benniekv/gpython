// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package abc implements CPython's _abc accelerator and the abc module.
//
// CPython 3.15 keeps the ABC machinery in Modules/_abc.c plus the pure-Python
// Lib/abc.py wrapper. Lib/abc.py is a frozen module in CPython and is not in
// gpython's carried Lib tree (see Lib/MANIFEST.md), so this package provides
// both halves: the _abc builtin with the class registry, abstract-method
// computation and cache token, and the abc module with ABCMeta, ABC,
// abstractmethod, abstractclassmethod, abstractstaticmethod, abstractproperty,
// update_abstractmethods and get_cache_token.
//
// Recorded deviations from CPython 3.15.2:
//   - FIXME phase 74: the registry stores strong references to registered
//     classes instead of weak references, because gpython's weakref module is
//     a minimal shim.
//   - _get_dump returns the actual registry and empty cache sets; CPython
//     returns weakref proxies in the registry set.
//   - FIXME phase 56: abstractclassmethod, abstractstaticmethod and
//     abstractproperty are independent descriptor classes in abc rather than
//     subclasses of the builtin classmethod, staticmethod and property
//     descriptors, because gpython does not yet allow subclassing those
//     builtin types. They expose the same constructor arguments,
//     __get__/__set__/__delete__, getter/setter/deleter methods and
//     __isabstractmethod__ marker.
package abc
