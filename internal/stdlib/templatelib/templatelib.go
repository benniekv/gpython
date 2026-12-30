// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The string.templatelib.convert helper of PEP 750, split from template.go so
// both files stay focused.
package templatelib

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// templatelibConvert implements string.templatelib.convert(obj, /,
// conversion): it converts obj using f-string conversion semantics (None
// leaves it unchanged, 'r' repr, 's' str, 'a' ascii) and raises ValueError for
// any other conversion.
func templatelibConvert(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	obj, conversion, err := templatelibConvertArgs(args, kwargs)
	if err != nil {
		return nil, err
	}
	if isNoneObject(conversion) {
		return obj, nil
	}
	if s, ok := conversion.(pytypes.String); ok {
		switch s {
		case "r":
			return pytypes.Repr(obj)
		case "s":
			return pytypes.Str(obj)
		case "a":
			repr, err := pytypes.Repr(obj)
			if err != nil {
				return nil, err
			}
			text, ok := repr.(pytypes.String)
			if !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "__repr__ returned non-string (type %s)", repr.Type().Name)
			}
			return pytypes.String(pytypes.StringEscape(text, true)), nil
		}
	}
	text, err := pytypes.StrAsString(conversion)
	if err != nil {
		return nil, err
	}
	return nil, pytypes.ExceptionNewf(pytypes.ValueError, "invalid conversion specifier: %s", text)
}

// templatelibConvertArgs binds convert's positional-only obj and the
// conversion parameter with CPython's measured argument errors.
func templatelibConvertArgs(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, pytypes.Object, error) {
	if _, ok := kwargs.Get("obj"); ok {
		return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"convert() got some positional-only arguments passed as keyword arguments: 'obj'")
	}
	for _, item := range kwargs.Items() {
		if item.Key != "conversion" {
			return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError, "convert() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	for _, item := range kwargs.Items() {
		if item.Key == "conversion" && len(args) >= 2 {
			return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError, "convert() got multiple values for argument 'conversion'")
		}
	}
	switch {
	case len(args) > 2:
		return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError, "convert() takes 2 positional arguments but %d were given", len(args))
	case len(args) == 0:
		if _, ok := kwargs.Get("conversion"); ok {
			return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError, "convert() missing 1 required positional argument: 'obj'")
		}
		return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"convert() missing 2 required positional arguments: 'obj' and 'conversion'")
	case len(args) == 1:
		if conv, ok := kwargs.Get("conversion"); ok {
			return args[0], conv, nil
		}
		return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError, "convert() missing 1 required positional argument: 'conversion'")
	}
	return args[0], args[1], nil
}
