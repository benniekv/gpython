// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _random module: the Random type, its methods and module registration.

package random

import (
	"fmt"
	"math/big"
	"sync"

	"github.com/go-python/gpython/internal/pytypes"
)

// randomDoc is CPython 3.15's _random.Random.__doc__.
const randomDoc = "Random() -> create a random number generator with its own internal state."

// Method docstrings measured from CPython 3.15.3.
const (
	randomMethodDoc      = "random() -> x in the interval [0, 1)."
	seedMethodDoc        = "seed([n]) -> None.\n\nDefaults to use urandom and falls back to a combination\nof the current time and the process identifier."
	getstateMethodDoc    = "getstate() -> tuple containing the current state."
	setstateMethodDoc    = "setstate(state) -> None.  Restores generator state."
	getrandbitsMethodDoc = "getrandbits(k) -> x.  Generates an int with k random bits."
)

// randomType is the _random.Random type.
var randomType = pytypes.NewTypeInModule("Random", "_random", randomDoc)

// Random is a random number generator with its own MT19937 state.
type Random struct {
	st mtState
}

// Type returns the _random.Random type.
func (r *Random) Type() *pytypes.Type { return randomType }

// M__repr__ returns CPython's address-style repr.
func (r *Random) M__repr__() (pytypes.Object, error) {
	return pytypes.String(fmt.Sprintf("<%s object at %p>", randomType.DisplayName(), r)), nil
}

// heapStates holds the generator state of Python subclasses of _random.Random,
// whose instances are heap *pytypes.Type values rather than *Random.
var (
	heapStatesMu sync.Mutex
	heapStates   = map[*pytypes.Type]*mtState{}
)

// stateOf returns the generator state of a direct or heap-subclass instance.
func stateOf(self pytypes.Object) *mtState {
	if r, ok := self.(*Random); ok {
		return &r.st
	}
	if t, ok := self.(*pytypes.Type); ok {
		heapStatesMu.Lock()
		defer heapStatesMu.Unlock()
		st, found := heapStates[t]
		if !found {
			st = &mtState{}
			heapStates[t] = st
		}
		return st
	}
	return nil
}

// randomModule is the _random ModuleImpl.
var randomModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_random",
		Doc:  "Module implements the Mersenne Twister random number generator.",
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "Random", Value: randomType},
	),
}

// init installs the Random type surface and registers the module.
func init() {
	randomType.New = randomNew
	randomType.Init = randomInit
	randomType.Flags |= pytypes.TPFLAGS_BASETYPE
	randomType.Dict.Set("random", pytypes.MustNewMethod("random", randomMethod, 0, randomMethodDoc))
	randomType.Dict.Set("seed", pytypes.MustNewMethod("seed", seedMethod, 0, seedMethodDoc))
	randomType.Dict.Set("getstate", pytypes.MustNewMethod("getstate", getstateMethod, 0, getstateMethodDoc))
	randomType.Dict.Set("setstate", pytypes.MustNewMethod("setstate", setstateMethod, 0, setstateMethodDoc))
	randomType.Dict.Set("getrandbits", pytypes.MustNewMethod("getrandbits", getrandbitsMethod, 0, getrandbitsMethodDoc))
	randomType.Dict.Set("__init__", pytypes.MustNewMethod("__init__", initMethod, 0, ""))
	if err := randomType.Ready(); err != nil {
		panic(err)
	}
	pytypes.RegisterModule(randomModule)
}

// randomNew allocates an unseeded Random instance; Init seeds it.
func randomNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return &Random{}, nil
}

// randomInit implements Random([seed]).
func randomInit(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) error {
	if kwargs.Len() != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError, "Random() takes no keyword arguments")
	}
	if len(args) > 1 {
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"Random expected at most 1 argument, got %d", len(args))
	}
	var arg pytypes.Object = pytypes.None
	if len(args) == 1 {
		arg = args[0]
	}
	return seedWith(stateOf(self), arg)
}

// seedWith seeds st from arg.
func seedWith(st *mtState, arg pytypes.Object) error {
	if st == nil {
		return pytypes.ExceptionNewf(pytypes.TypeError, "Random instance has no state")
	}
	return st.seedArg(arg)
}

// initMethod is the __init__ slot inherited by Python subclasses of Random.
func initMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	// ObjectInit calls the inherited __init__ with the instance as args[0]
	// and a nil *Module as self.
	// SMOKE-FIX: class Sub(_random.Random): pass; Sub(42) raised TypeError
	// "Random expected at most 1 argument, got 2" because a typed-nil *Module
	// as self was not unwrapped; treat it as nil (covered by
	// random_probe.py Sub).
	if m, ok := self.(*pytypes.Module); ok && m == nil {
		self = nil
	}
	if self == nil && len(args) > 0 {
		self = args[0]
		args = args[1:]
	}
	if err := randomInit(self, args, kwargs); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// randomMethod implements Random.random().
func randomMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Random.random() takes no keyword arguments")
	}
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Random.random() takes no arguments (%d given)", len(args))
	}
	st := stateOf(self)
	if st == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Random instance has no state")
	}
	return pytypes.Float(st.randomFloat()), nil
}

// seedMethod implements Random.seed([n]).
func seedMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Random.seed() takes no keyword arguments")
	}
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Random.seed() takes at most 1 argument (%d given)", len(args))
	}
	var arg pytypes.Object = pytypes.None
	if len(args) == 1 {
		arg = args[0]
	}
	if err := seedWith(stateOf(self), arg); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

// getstateMethod implements Random.getstate().
func getstateMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Random.getstate() takes no keyword arguments")
	}
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Random.getstate() takes no arguments (%d given)", len(args))
	}
	st := stateOf(self)
	if st == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Random instance has no state")
	}
	tuple := make(pytypes.Tuple, mtN+1)
	for i := 0; i < mtN; i++ {
		tuple[i] = pytypes.Int(int64(st.state[i]))
	}
	tuple[mtN] = pytypes.Int(int64(st.index))
	return tuple, nil
}

// setstateMethod implements Random.setstate(state).
func setstateMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Random.setstate() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Random.setstate() takes exactly one argument (%d given)", len(args))
	}
	state, ok := args[0].(pytypes.Tuple)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "state vector must be a tuple")
	}
	if len(state) != mtN+1 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "state vector is the wrong size")
	}
	var newState [mtN]uint32
	for i := 0; i < mtN; i++ {
		v, err := asUnsignedLong(state[i])
		if err != nil {
			return nil, err
		}
		newState[i] = uint32(v)
	}
	index, err := asSignedLong(state[mtN])
	if err != nil {
		return nil, err
	}
	if index < 0 || index > mtN {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "invalid state")
	}
	st := stateOf(self)
	if st == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Random instance has no state")
	}
	st.index = int(index)
	st.state = newState
	return pytypes.None, nil
}

// getrandbitsMethod implements Random.getrandbits(k).
func getrandbitsMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Random.getrandbits() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Random.getrandbits() takes exactly one argument (%d given)", len(args))
	}
	k, err := asUnsignedLongLong(args[0])
	if err != nil {
		return nil, err
	}
	st := stateOf(self)
	if st == nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Random instance has no state")
	}
	return st.getrandbits(k), nil
}

// asUnsignedLong converts a Python int to C unsigned long (uint64 here),
// matching PyLong_AsUnsignedLong errors.
func asUnsignedLong(obj pytypes.Object) (uint64, error) {
	switch v := obj.(type) {
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case pytypes.Int:
		if v < 0 {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
				"can't convert negative value to unsigned int")
		}
		return uint64(v), nil
	case *pytypes.BigInt:
		bi := (*big.Int)(v)
		if bi.Sign() < 0 {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
				"can't convert negative value to unsigned int")
		}
		if !bi.IsUint64() {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
				"Python int too large to convert to C unsigned long")
		}
		return bi.Uint64(), nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError, "an integer is required")
}

// asSignedLong converts a Python int to C long (int64 here), matching
// PyLong_AsLong errors.
func asSignedLong(obj pytypes.Object) (int64, error) {
	switch v := obj.(type) {
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case pytypes.Int:
		return int64(v), nil
	case *pytypes.BigInt:
		bi := (*big.Int)(v)
		if !bi.IsInt64() {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
				"Python int too large to convert to C long")
		}
		return bi.Int64(), nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError, "an integer is required")
}

// asUnsignedLongLong converts a Python int for the getrandbits clinic
// parameter, whose negative rejection text is "Cannot convert negative int".
func asUnsignedLongLong(obj pytypes.Object) (uint64, error) {
	switch v := obj.(type) {
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case pytypes.Int:
		if v < 0 {
			return 0, pytypes.ExceptionNewf(pytypes.ValueError, "Cannot convert negative int")
		}
		return uint64(v), nil
	case *pytypes.BigInt:
		bi := (*big.Int)(v)
		if bi.Sign() < 0 {
			return 0, pytypes.ExceptionNewf(pytypes.ValueError, "Cannot convert negative int")
		}
		if !bi.IsUint64() {
			return 0, pytypes.ExceptionNewf(pytypes.OverflowError,
				"Python int too large to convert to C unsigned long long")
		}
		return bi.Uint64(), nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"'%s' object cannot be interpreted as an integer", obj.Type().Name)
}
