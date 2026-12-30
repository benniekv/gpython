// Copyright 2022 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package main

import (
	"fmt"
	"runtime"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/pyutil"
)

// These gpython pytypes.Object type delcarations are the bridge between gpython and embedded Go types.
var (
	PyVacationStopType = pytypes.NewType("Stop", "")
	PyVacationType     = pytypes.NewType("Vacation", "")
)

// init is where you register your embedded module and attach methods to your embedded class types.
func init() {

	// For each of your embedded python types, attach instance methods.
	// When an instance method is invoked, the "self" pytypes.Object is the instance.
	PyVacationStopType.Dict.Set("Set", pytypes.MustNewMethod("Set", VacationStop_Set, 0, ""))
	PyVacationStopType.Dict.Set("Get", pytypes.MustNewMethod("Get", VacationStop_Get, 0, ""))
	PyVacationType.Dict.Set("add_stops", pytypes.MustNewMethod("Vacation.add_stops", Vacation_add_stops, 0, ""))
	PyVacationType.Dict.Set("num_stops", pytypes.MustNewMethod("Vacation.num_stops", Vacation_num_stops, 0, ""))
	PyVacationType.Dict.Set("get_stop", pytypes.MustNewMethod("Vacation.get_stop", Vacation_get_stop, 0, ""))

	// Bind methods attached at the module (global) level.
	// When these are invoked, the first pytypes.Object param (typically "self") is the bound *Module instance.
	methods := []*pytypes.Method{
		pytypes.MustNewMethod("VacationStop_new", VacationStop_new, 0, ""),
		pytypes.MustNewMethod("Vacation_new", Vacation_new, 0, ""),
	}

	// Register a ModuleImpl instance used by the gpython runtime to instantiate new pytypes.Module when first imported.
	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "mylib_go",
			Doc:  "Example embedded python module",
		},
		Methods: methods,
		Globals: pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "PY_VERSION", Value: pytypes.String("Python 3.4 (github.com/go-python/gpython)")}, pytypes.DictItem{Key: "GO_VERSION", Value: pytypes.String(fmt.Sprintf("%s on %s %s", runtime.Version(), runtime.GOOS, runtime.GOARCH))}, pytypes.DictItem{Key: "MYLIB_VERS", Value: pytypes.String("Vacation 1.0 by Fletch F. Fletcher")}),

		OnContextClosed: func(instance *pytypes.Module) {
			pyutil.Println(instance, "<<< host pytypes.Context of pytypes.Module instance closing >>>\n+++")
		},
	})
}

// VacationStop is an example Go struct to embed.
type VacationStop struct {
	Desc      pytypes.String
	NumNights pytypes.Int
}

// Type comprises the pytypes.Object interface, allowing a Go struct to be cast as a pytypes.Object.
// Instance methods of an type are then attached to this type object
func (stop *VacationStop) Type() *pytypes.Type {
	return PyVacationStopType
}

func (stop *VacationStop) M__str__() (pytypes.Object, error) {
	line := fmt.Sprintf(" %-16v  |  %2v nights", stop.Desc, stop.NumNights)
	return pytypes.String(line), nil
}

func (stop *VacationStop) M__repr__() (pytypes.Object, error) {
	return stop.M__str__()
}

func VacationStop_new(module pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	stop := &VacationStop{}
	VacationStop_Set(stop, args)
	return stop, nil
}

// VacationStop_Set is an embedded instance method of VacationStop
func VacationStop_Set(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	stop := self.(*VacationStop)

	// Check out other convenience functions in internal/pyutil/util.go
	// Also available is pytypes.ParseTuple(args, "si", ...)
	err := pyutil.LoadTuple(args, []interface{}{&stop.Desc, &stop.NumNights})
	if err != nil {
		return nil, err
	}

	/* Alternative util func is ParseTuple():
	var desc, nights pytypes.Object
	err := pytypes.ParseTuple(args, "si", &desc, &nights)
	if err != nil {
		return nil, err
	}
	stop.Desc = desc.(pytypes.String)
	stop.NumNights = desc.(pytypes.Int)
	*/

	return pytypes.None, nil
}

// VacationStop_Get is an embedded instance method of VacationStop
func VacationStop_Get(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	stop := self.(*VacationStop)

	return pytypes.Tuple{
		stop.Desc,
		stop.NumNights,
	}, nil
}

type Vacation struct {
	Stops  []*VacationStop
	MadeBy string
}

func (v *Vacation) Type() *pytypes.Type {
	return PyVacationType
}

func Vacation_new(module pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	v := &Vacation{}

	// For Module-bound methods, we have easy access to the parent Module
	pyutil.LoadAttr(module, "MYLIB_VERS", &v.MadeBy)

	ret := pytypes.Tuple{
		v,
		pytypes.String(v.MadeBy),
	}
	return ret, nil
}

func Vacation_num_stops(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	v := self.(*Vacation)
	return pytypes.Int(len(v.Stops)), nil
}

func Vacation_get_stop(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	v := self.(*Vacation)

	// Check out other convenience functions in internal/pyutil/util.go
	// If you would like to be a contributor for gpython, improving these or adding more is a great place to start!
	stopNum, err := pyutil.GetInt(args[0])
	if err != nil {
		return nil, err
	}

	if stopNum < 1 || int(stopNum) > len(v.Stops) {
		return nil, pytypes.ExceptionNewf(pytypes.IndexError, "invalid stop index")
	}

	return pytypes.Object(v.Stops[stopNum-1]), nil
}

func Vacation_add_stops(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	v := self.(*Vacation)
	srcStops, ok := args[0].(pytypes.Tuple)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "expected Tuple, got %T", args[0])
	}

	for _, arg := range srcStops {
		stop, ok := arg.(*VacationStop)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "expected Stop, got %T", arg)
		}

		v.Stops = append(v.Stops, stop)
	}

	return pytypes.None, nil
}
