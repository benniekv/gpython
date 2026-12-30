// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build go1.10
// +build go1.10

// Range object

package pyrange

import (
	"github.com/go-python/gpython/internal/pytypes"
	"strings"
)

func (r *Range) repr() (pytypes.Object, error) {
	var b strings.Builder
	b.WriteString("range(")
	start, err := pytypes.ReprAsString(r.Start)
	if err != nil {
		return nil, err
	}
	stop, err := pytypes.ReprAsString(r.Stop)
	if err != nil {
		return nil, err
	}
	b.WriteString(start)
	b.WriteString(", ")
	b.WriteString(stop)

	if r.Step != 1 {
		step, err := pytypes.ReprAsString(r.Step)
		if err != nil {
			return nil, err
		}
		b.WriteString(", ")
		b.WriteString(step)
	}
	b.WriteString(")")

	return pytypes.String(b.String()), nil
}
