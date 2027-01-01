// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Cell object
//
// In the Go implementation this is just a pointer to an Object which
// can be nil

package pytypes

// A python Cell object
type Cell struct {
	obj *Object
}

var CellType = NewType("cell", "cell object")

// Type of this object
func (o *Cell) Type() *Type {
	return CellType
}

// init installs cell_contents: reading an empty cell raises ValueError, and
// the setter replaces the contents, matching CPython 3.15. dataclasses'
// _update_func_cell_for__class__ reads and writes __class__ cells.
func init() {
	CellType.Dict.Set("cell_contents", &Property{
		Fget: func(self Object) (Object, error) {
			c := self.(*Cell)
			value := c.Get()
			if value == nil {
				return nil, ExceptionNewf(ValueError, "Cell is empty")
			}
			return value, nil
		},
		Fset: func(self, value Object) error {
			self.(*Cell).Set(value)
			return nil
		},
	})
}

// Define a new cell
func NewCell(obj Object) *Cell {
	return &Cell{&obj}
}

// Fetch the contents of the Cell or nil if not set
func (c *Cell) Get() Object {
	if c.obj == nil {
		return nil
	}
	return *c.obj
}

// Set the contents of the Cell
func (c *Cell) Set(obj Object) {
	c.obj = &obj
}

// Delete the contents of the Cell
func (c *Cell) Delete() {
	c.obj = nil
}
