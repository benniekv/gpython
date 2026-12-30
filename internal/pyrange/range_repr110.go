// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build go1.10
// +build go1.10

// Range object

package pyrange

import (
	"github.com/go-python/gpython/internal/py"
	"strings"
)

func (r *Range) repr() (py.Object, error) {
	var b strings.Builder
	b.WriteString("range(")
	start, err := py.ReprAsString(r.Start)
	if err != nil {
		return nil, err
	}
	stop, err := py.ReprAsString(r.Stop)
	if err != nil {
		return nil, err
	}
	b.WriteString(start)
	b.WriteString(", ")
	b.WriteString(stop)

	if r.Step != 1 {
		step, err := py.ReprAsString(r.Step)
		if err != nil {
			return nil, err
		}
		b.WriteString(", ")
		b.WriteString(step)
	}
	b.WriteString(")")

	return py.String(b.String()), nil
}
