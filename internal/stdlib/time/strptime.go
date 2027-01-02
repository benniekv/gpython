// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// time.strptime, which delegates to the carried CPython Lib/_strptime.py.

package time

import (
	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
)

// defaultStrptimeFormat is CPython's default time.strptime format argument.
const defaultStrptimeFormat = "%a %b %d %H:%M:%S %Y"

// timeStrptimeContext implements time.strptime(string[, format]) with the
// calling Context so it can import the carried _strptime module.
func timeStrptimeContext(ctx pytypes.Context, self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "strptime() takes no keyword arguments")
	}
	if len(args) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"strptime() takes at least 1 argument (0 given)")
	}
	if len(args) > 2 {
		// CPython's time.strptime wrapper forwards extra arguments to
		// _strptime._strptime_time, whose own TypeError names it.
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_strptime_time() takes from 1 to 2 positional arguments but %d were given", len(args))
	}
	for i, arg := range args {
		if _, ok := arg.(pytypes.String); !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"strptime() argument %d must be str, not <class '%s'>", i, arg.Type().Name)
		}
	}
	data := string(args[0].(pytypes.String))
	format := defaultStrptimeFormat
	if len(args) == 2 {
		format = string(args[1].(pytypes.String))
	}
	if err := importbootstrap.Import(ctx, "_strptime"); err != nil {
		return nil, err
	}
	strptimeMod, err := ctx.GetModule("_strptime")
	if err != nil {
		return nil, err
	}
	fn, ok := strptimeMod.Globals.Get("_strptime_time")
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.SystemError, "_strptime._strptime_time is missing")
	}
	return pytypes.Call(fn, pytypes.Tuple{pytypes.String(data), pytypes.String(format)}, pytypes.StringDict{})
}
