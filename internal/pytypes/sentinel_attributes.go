// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// sentinel instance attributes, methods and special-method helpers.

package pytypes

// sentinelBound builds a bound builtin method object for a sentinel method.
// The Go function ignores the receiver passed by the method dispatcher and
// closes over the sentinel instance instead.
func sentinelBound(name, doc string, fn func(args Tuple, kwargs StringDict) (Object, error)) Object {
	return MustNewMethod(name, func(_ Object, args Tuple, kwargs StringDict) (Object, error) {
		return fn(args, kwargs)
	}, 0, doc)
}

// sentinelWantNoArgs converts the arguments of a zero-argument method with
// CPython 3.15's "<prefix>() takes no arguments (N given)" error.
func sentinelWantNoArgs(prefix string, args Tuple, kwargs StringDict) error {
	if kwargs.Len() != 0 {
		return ExceptionNewf(TypeError, "%s() takes no keyword arguments", prefix)
	}
	if len(args) != 0 {
		return ExceptionNewf(TypeError, "%s() takes no arguments (%d given)", prefix, len(args))
	}
	return nil
}

// sentinelWantOneArg converts the arguments of a one-argument method with
// CPython 3.15's "<prefix>() takes exactly one argument (N given)" error.
func sentinelWantOneArg(prefix string, args Tuple, kwargs StringDict) error {
	if kwargs.Len() != 0 {
		return ExceptionNewf(TypeError, "%s() takes no keyword arguments", prefix)
	}
	if len(args) != 1 {
		return ExceptionNewf(TypeError, "%s() takes exactly one argument (%d given)", prefix, len(args))
	}
	return nil
}

// sentinelWantSlotArg converts the argument of a slot-wrapper method (such as
// __eq__ or __or__) with CPython 3.15's "expected N argument(s), got M" text.
func sentinelWantSlotArg(args Tuple, want int, kwargs StringDict) error {
	if kwargs.Len() != 0 {
		return ExceptionNewf(TypeError, "takes no keyword arguments")
	}
	if len(args) != want {
		word := "arguments"
		if want == 1 {
			word = "argument"
		}
		return ExceptionNewf(TypeError, "expected %d %s, got %d", want, word, len(args))
	}
	return nil
}

// sentinelAttrName converts a __getattribute__/__setattr__/__delattr__ name
// argument to a Go string, raising CPython 3.15's TypeError otherwise.
func sentinelAttrName(obj Object) (string, error) {
	s, ok := obj.(String)
	if !ok {
		return "", ExceptionNewf(TypeError, "attribute name must be string, not '%s'", obj.Type().Name)
	}
	return string(s), nil
}

// M__getattribute__ serves every attribute of a sentinel instance. The
// attributes live on the Go struct rather than in SentinelType.Dict so that
// sentinel.__name__ and sentinel.__module__ still resolve through TypeType's
// properties, the same reason GenericAlias and the type parameter objects use
// M__getattribute__.
func (s *Sentinel) M__getattribute__(name string) (Object, error) {
	switch name {
	case "__name__":
		return s.name, nil
	case "__module__":
		if s.module == nil {
			return nil, ExceptionNewf(AttributeError, "'sentinel' object has no attribute '__module__'")
		}
		return s.module, nil
	case "__doc__":
		return String(sentinelDoc), nil
	case "__class__":
		return SentinelType, nil
	case "__repr__", "__str__":
		return sentinelBound(name, "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantSlotArg(args, 0, kwargs); err != nil {
				return nil, err
			}
			return s.reprValue()
		}), nil
	case "__hash__":
		return sentinelBound("__hash__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantSlotArg(args, 0, kwargs); err != nil {
				return nil, err
			}
			return s.M__hash__()
		}), nil
	case "__eq__":
		return sentinelBound("__eq__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantSlotArg(args, 1, kwargs); err != nil {
				return nil, err
			}
			return s.M__eq__(args[0])
		}), nil
	case "__ne__":
		return sentinelBound("__ne__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantSlotArg(args, 1, kwargs); err != nil {
				return nil, err
			}
			return s.M__ne__(args[0])
		}), nil
	case "__lt__", "__le__", "__gt__", "__ge__":
		return sentinelBound(name, "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantSlotArg(args, 1, kwargs); err != nil {
				return nil, err
			}
			return NotImplemented, nil
		}), nil
	case "__or__":
		return sentinelBound("__or__", "Return self|value.", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantSlotArg(args, 1, kwargs); err != nil {
				return nil, err
			}
			return s.M__or__(args[0])
		}), nil
	case "__ror__":
		return sentinelBound("__ror__", "Return value|self.", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantSlotArg(args, 1, kwargs); err != nil {
				return nil, err
			}
			return s.M__ror__(args[0])
		}), nil
	case "__format__":
		return sentinelBound("__format__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantOneArg("object.__format__", args, kwargs); err != nil {
				return nil, err
			}
			return s.M__format__(args[0])
		}), nil
	case "__sizeof__":
		return sentinelBound("__sizeof__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantNoArgs("object.__sizeof__", args, kwargs); err != nil {
				return nil, err
			}
			return Int(40), nil
		}), nil
	case "__getstate__":
		return sentinelBound("__getstate__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantNoArgs("object.__getstate__", args, kwargs); err != nil {
				return nil, err
			}
			return None, nil
		}), nil
	case "__copy__":
		return sentinelBound("__copy__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantNoArgs("sentinel.__copy__", args, kwargs); err != nil {
				return nil, err
			}
			return s, nil
		}), nil
	case "__deepcopy__":
		return sentinelBound("__deepcopy__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantOneArg("sentinel.__deepcopy__", args, kwargs); err != nil {
				return nil, err
			}
			return s, nil
		}), nil
	case "__reduce__":
		return sentinelBound("__reduce__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantNoArgs("sentinel.__reduce__", args, kwargs); err != nil {
				return nil, err
			}
			return s.name, nil
		}), nil
	case "__reduce_ex__":
		return sentinelBound("__reduce_ex__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantOneArg("object.__reduce_ex__", args, kwargs); err != nil {
				return nil, err
			}
			return s.name, nil
		}), nil
	case "__init__":
		return sentinelBound("__init__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			return None, nil
		}), nil
	case "__getattribute__":
		return sentinelBound("__getattribute__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantSlotArg(args, 1, kwargs); err != nil {
				return nil, err
			}
			attr, err := sentinelAttrName(args[0])
			if err != nil {
				return nil, err
			}
			return s.M__getattribute__(attr)
		}), nil
	case "__setattr__":
		return sentinelBound("__setattr__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if kwargs.Len() != 0 {
				return nil, ExceptionNewf(TypeError, "__setattr__() takes no keyword arguments")
			}
			if len(args) != 2 {
				return nil, ExceptionNewf(TypeError, "__setattr__ expected 2 arguments, got %d", len(args))
			}
			attr, err := sentinelAttrName(args[0])
			if err != nil {
				return nil, err
			}
			return s.M__setattr__(attr, args[1])
		}), nil
	case "__delattr__":
		return sentinelBound("__delattr__", "", func(args Tuple, kwargs StringDict) (Object, error) {
			if err := sentinelWantSlotArg(args, 1, kwargs); err != nil {
				return nil, err
			}
			attr, err := sentinelAttrName(args[0])
			if err != nil {
				return nil, err
			}
			return s.M__delattr__(attr)
		}), nil
	}
	return nil, ExceptionNewf(AttributeError, "'sentinel' object has no attribute '%s'", name)
}

// M__setattr__ implements assignment on a sentinel instance: __module__ is
// writable, __name__ is a readonly attribute, __doc__ is read-only, __class__
// cannot be assigned, and no new attribute can be created because a sentinel
// has no instance dictionary.
func (s *Sentinel) M__setattr__(name string, value Object) (Object, error) {
	switch name {
	case "__module__":
		s.module = value
		return None, nil
	case "__name__":
		return nil, ExceptionNewf(AttributeError, "readonly attribute")
	case "__doc__":
		return nil, ExceptionNewf(AttributeError, "'sentinel' object attribute '__doc__' is read-only")
	case "__class__":
		return nil, ExceptionNewf(TypeError, "__class__ assignment only supported for mutable types or ModuleType subclasses")
	}
	return nil, ExceptionNewf(AttributeError, "'sentinel' object has no attribute '%s' and no __dict__ for setting new attributes", name)
}

// M__delattr__ implements deletion on a sentinel instance: __module__ can be
// deleted once, __name__ and __doc__ are read-only, __class__ cannot be
// deleted, and deleting any other attribute reports the missing attribute and
// absent instance dictionary.
func (s *Sentinel) M__delattr__(name string) (Object, error) {
	switch name {
	case "__module__":
		if s.module == nil {
			return nil, ExceptionNewf(AttributeError, "__module__")
		}
		s.module = nil
		return None, nil
	case "__name__":
		return nil, ExceptionNewf(AttributeError, "readonly attribute")
	case "__doc__":
		return nil, ExceptionNewf(AttributeError, "'sentinel' object attribute '__doc__' is read-only")
	case "__class__":
		return nil, ExceptionNewf(TypeError, "can't delete __class__ attribute")
	}
	return nil, ExceptionNewf(AttributeError, "'sentinel' object has no attribute '%s' and no __dict__ for setting new attributes", name)
}

// M__format__ implements the empty-spec formatting of a sentinel: the repr
// text for an empty spec, and CPython 3.15's "unsupported format string passed
// to sentinel.__format__" TypeError for any non-empty spec.
func (s *Sentinel) M__format__(formatSpec Object) (Object, error) {
	spec, ok := formatSpec.(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "__format__() argument must be str, not %s", formatSpec.Type().Name)
	}
	if spec != "" {
		return nil, ExceptionNewf(TypeError, "unsupported format string passed to sentinel.__format__")
	}
	return s.reprValue()
}
