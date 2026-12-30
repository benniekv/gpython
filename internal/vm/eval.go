// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Evaluate opcodes
package vm

/*
FIXME

cpython keeps a zombie frame on each code object to speed up execution
of a code object so a frame doesn't have to be allocated and
deallocated each time which seems like a good idea.  If we want to
work with go routines then it might have to be more sophisticated.

FIXME could make the stack be permanently allocated and just keep a
pointer into it rather than using append etc...

If we are caching the frames need to make sure we clear the stack
objects so they can be GCed
*/

import (
	"fmt"
	"os"
	"runtime/debug"
	"sort"
	"strings"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pyexec"
	"github.com/go-python/gpython/internal/pyformat"
	"github.com/go-python/gpython/internal/pyintrospect"
	"github.com/go-python/gpython/internal/pyrange"
	"github.com/go-python/gpython/internal/pytypes"
)

const (
	nameErrorMsg         = "name '%s' is not defined"
	globalNameErrorMsg   = "global name '%s' is not defined"
	unboundLocalErrorMsg = "local variable '%s' referenced before assignment"
	unboundFreeErrorMsg  = "free variable '%s' referenced before assignment in enclosing scope"
	cannotCatchMsg       = "catching '%s' that does not inherit from BaseException is not allowed"
)

const debugging = false

// Debug print
func debugf(format string, a ...interface{}) {
	fmt.Printf(format, a...)
}

// Stack operations
func (vm *Vm) STACK_LEVEL() int                  { return len(vm.frame.Stack) }
func (vm *Vm) TOP() pytypes.Object               { return vm.frame.Stack[len(vm.frame.Stack)-1] }
func (vm *Vm) SECOND() pytypes.Object            { return vm.frame.Stack[len(vm.frame.Stack)-2] }
func (vm *Vm) THIRD() pytypes.Object             { return vm.frame.Stack[len(vm.frame.Stack)-3] }
func (vm *Vm) FOURTH() pytypes.Object            { return vm.frame.Stack[len(vm.frame.Stack)-4] }
func (vm *Vm) PEEK(n int) pytypes.Object         { return vm.frame.Stack[len(vm.frame.Stack)-n] }
func (vm *Vm) SET_TOP(v pytypes.Object)          { vm.frame.Stack[len(vm.frame.Stack)-1] = v }
func (vm *Vm) SET_SECOND(v pytypes.Object)       { vm.frame.Stack[len(vm.frame.Stack)-2] = v }
func (vm *Vm) SET_THIRD(v pytypes.Object)        { vm.frame.Stack[len(vm.frame.Stack)-3] = v }
func (vm *Vm) SET_FOURTH(v pytypes.Object)       { vm.frame.Stack[len(vm.frame.Stack)-4] = v }
func (vm *Vm) SET_VALUE(n int, v pytypes.Object) { vm.frame.Stack[len(vm.frame.Stack)-(n)] = (v) }
func (vm *Vm) DROP()                             { vm.frame.Stack = vm.frame.Stack[:len(vm.frame.Stack)-1] }
func (vm *Vm) DROPN(n int)                       { vm.frame.Stack = vm.frame.Stack[:len(vm.frame.Stack)-n] }

// Pop from top of vm stack
func (vm *Vm) POP() pytypes.Object {
	// FIXME what if empty?
	out := vm.frame.Stack[len(vm.frame.Stack)-1]
	vm.frame.Stack = vm.frame.Stack[:len(vm.frame.Stack)-1]
	return out
}

// Push to top of vm stack
func (vm *Vm) PUSH(obj pytypes.Object) {
	vm.frame.Stack = append(vm.frame.Stack, obj)
}

// Push items to top of vm stack
func (vm *Vm) EXTEND(items pytypes.Tuple) {
	vm.frame.Stack = append(vm.frame.Stack, items...)
}

// Push items to top of vm stack in reverse order
func (vm *Vm) EXTEND_REVERSED(items pytypes.Tuple) {
	start := len(vm.frame.Stack)
	vm.frame.Stack = append(vm.frame.Stack, items...)
	pytypes.Tuple(vm.frame.Stack[start:]).Reverse()
}

// Adds a traceback to the exc passed in for the current vm state
func (vm *Vm) AddTraceback(exc *pytypes.ExceptionInfo) {
	exc.Traceback = &pytypes.Traceback{
		Next:   exc.Traceback,
		Frame:  vm.frame,
		Lasti:  vm.frame.Lasti,
		Lineno: vm.frame.Code.Addr2Line(vm.frame.Lasti),
	}
}

// Set an exception in the VM
//
// The exception must be a valid exception instance (eg as returned by
// pytypes.MakeException)
//
// It sets vm.curexc.* and sets vm.why to whyException
func (vm *Vm) SetException(exception pytypes.Object) {
	vm.curexc.Value = exception
	vm.curexc.Type = exception.Type()
	vm.curexc.Traceback = nil
	vm.AddTraceback(&vm.curexc)
	vm.why = whyException
}

// Check for an exception (panic)
//
// Should be called with the result of recover
func (vm *Vm) CheckExceptionRecover(r interface{}) {
	// If what was raised was an ExceptionInfo the stuff this into the current vm
	if exc, ok := r.(pytypes.ExceptionInfo); ok {
		vm.curexc = exc
		vm.AddTraceback(&vm.curexc)
		vm.why = whyException
		if debugging {
			debugf("*** Propagating exception: %s\n", exc.Error())
		}
	} else {
		// Coerce whatever was raised into a *Exception
		vm.SetException(pytypes.MakeException(r))
		if debugging {
			debugf("*** Exception raised %v\n", r)
			debug.PrintStack()
		}
	}
}

// Check for an exception (panic)
//
// Must be called as a defer function
func (vm *Vm) CheckException() {
	if r := recover(); r != nil {
		if debugging {
			debugf("*** Panic recovered %v\n", r)
		}
		vm.CheckExceptionRecover(r)
	}
}

// Illegal instruction
func do_ILLEGAL(vm *Vm, arg int32) error {
	return pytypes.ExceptionNewf(pytypes.SystemError, "Illegal opcode")
}

// notImplementedOpcode returns a dispatch handler for a CPython 3.15 opcode
// that phase 17 defines but no implementing phase has filled in yet. Calling
// it raises a SystemError naming the opcode and the phase, so a compiler
// that emits the opcode early fails loudly rather than leaving the stack in
// an unknown state. A phase of 0 means no Part D phase schedules the opcode
// yet.
func notImplementedOpcode(op OpCode, phase int) func(*Vm, int32) error {
	return func(vm *Vm, arg int32) error {
		if phase == 0 {
			return pytypes.ExceptionNewf(pytypes.SystemError,
				"opcode %s is not implemented yet (no implementing phase scheduled)", op.String())
		}
		return pytypes.ExceptionNewf(pytypes.SystemError,
			"opcode %s is not implemented yet (planned for phase %d)", op.String(), phase)
	}
}

// Do nothing code. Used as a placeholder by the bytecode optimizer.
func do_NOP(vm *Vm, arg int32) error {
	return nil
}

// Removes the top-of-stack (TOS) item.
func do_POP_TOP(vm *Vm, arg int32) error {
	vm.DROPN(1)
	return nil
}

// Implement END_FOR: removes the top-of-stack item. This is CPython 3.15.2's
// documented END_FOR semantics (equivalent to POP_TOP, used to clean up at the
// end of loops). In gpython's bytecode FOR_ITER leaves the iterator on the
// stack on exhaustion, so the END_FOR emitted at every loop exit pops that
// iterator.
func do_END_FOR(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "END_FOR stack underflow")
	}
	vm.DROP()
	return nil
}

// Swaps the two top-most stack items.
func do_ROT_TWO(vm *Vm, arg int32) error {
	top := vm.TOP()
	second := vm.SECOND()
	vm.SET_TOP(second)
	vm.SET_SECOND(top)
	return nil
}

// Lifts second and third stack item one position up, moves top down
// to position three.
func do_ROT_THREE(vm *Vm, arg int32) error {
	top := vm.TOP()
	second := vm.SECOND()
	third := vm.THIRD()
	vm.SET_TOP(second)
	vm.SET_SECOND(third)
	vm.SET_THIRD(top)
	return nil
}

// Duplicates the reference on top of the stack.
func do_DUP_TOP(vm *Vm, arg int32) error {
	vm.PUSH(vm.TOP())
	return nil
}

// Duplicates the top two reference on top of the stack.
func do_DUP_TOP_TWO(vm *Vm, arg int32) error {
	top := vm.TOP()
	second := vm.SECOND()
	vm.PUSH(second)
	vm.PUSH(top)
	return nil
}

// Unary Operations take the top of the stack, apply the operation,
// and push the result back on the stack.

// Set the Top and return the error
func (vm *Vm) setTopAndCheckErr(obj pytypes.Object, err error) error {
	if err == nil {
		vm.SET_TOP(obj)
	}
	return err
}

// Implements TOS = +TOS.
func do_UNARY_POSITIVE(vm *Vm, arg int32) error {
	return vm.setTopAndCheckErr(pytypes.Pos(vm.TOP()))
}

// Implements TOS = -TOS.
func do_UNARY_NEGATIVE(vm *Vm, arg int32) error {
	return vm.setTopAndCheckErr(pytypes.Neg(vm.TOP()))
}

// Implements TOS = not TOS.
func do_UNARY_NOT(vm *Vm, arg int32) error {
	return vm.setTopAndCheckErr(pytypes.Not(vm.TOP()))
}

// Implements TOS = ~TOS.
func do_UNARY_INVERT(vm *Vm, arg int32) error {
	return vm.setTopAndCheckErr(pytypes.Invert(vm.TOP()))
}

// Implements TOS = iter(TOS).
func do_GET_ITER(vm *Vm, arg int32) error {
	return vm.setTopAndCheckErr(pytypes.Iter(vm.TOP()))
}

// Binary operations remove the top of the stack (TOS) and the second
// top-most stack item (TOS1) from the stack. They perform the
// operation, and put the result back on the stack.

// Implements TOS = TOS1 ** TOS.
func do_BINARY_POWER(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.Pow(a, b, pytypes.None))
}

// Implements f_locals = TOS, and pops TOS.
//
// CPython 3.4 emits LOAD_FAST __locals__ ; STORE_LOCALS at the start of
// every class body, so a code object compiled by CPython 3.4 needs this
// handler. The frozen 3.4 importlib bootstrap contains such class bodies;
// without it the VM raised SystemError: 'Illegal opcode' on
// `import importlib`. gpython's own compiler never emits STORE_LOCALS.
func do_STORE_LOCALS(vm *Vm, arg int32) error {
	locals, ok := vm.POP().(pytypes.StringDict)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.SystemError, "STORE_LOCALS expects a dict")
	}
	vm.frame.Locals = locals
	return nil
}

// Implements TOS = TOS1 * TOS.
func do_BINARY_MULTIPLY(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.Mul(a, b))
}

// Implements TOS = TOS1 // TOS.
func do_BINARY_FLOOR_DIVIDE(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.FloorDiv(a, b))
}

// Implements TOS = TOS1 / TOS when from __future__ import division is
// in effect.
func do_BINARY_TRUE_DIVIDE(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.TrueDiv(a, b))
}

// Implements TOS = TOS1 % TOS.
func do_BINARY_MODULO(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.Mod(a, b))
}

// Implements TOS = TOS1 + TOS.
func do_BINARY_ADD(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.Add(a, b))
}

// Implements TOS = TOS1 - TOS.
func do_BINARY_SUBTRACT(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.Sub(a, b))
}

// Implements TOS = TOS1[TOS].
func do_BINARY_SUBSCR(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.GetItem(a, b))
}

// Implements TOS = TOS1 << TOS.
func do_BINARY_LSHIFT(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.Lshift(a, b))
}

// Implements TOS = TOS1 >> TOS.
func do_BINARY_RSHIFT(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.Rshift(a, b))
}

// Implements TOS = TOS1 & TOS.
func do_BINARY_AND(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.And(a, b))
}

// Implements TOS = TOS1 ^ TOS.
func do_BINARY_XOR(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.Xor(a, b))
}

// Implements TOS = TOS1 | TOS.
func do_BINARY_OR(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.Or(a, b))
}

// In-place operations are like binary operations, in that they remove
// TOS and TOS1, and push the result back on the stack, but the
// operation is done in-place when TOS1 supports it, and the resulting
// TOS may be (but does not have to be) the original TOS1.

// Implements in-place TOS = TOS1 ** TOS.
func do_INPLACE_POWER(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.IPow(a, b, pytypes.None))
}

// Implements in-place TOS = TOS1 * TOS.
func do_INPLACE_MULTIPLY(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.IMul(a, b))
}

// Implements in-place TOS = TOS1 // TOS.
func do_INPLACE_FLOOR_DIVIDE(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.IFloorDiv(a, b))
}

// Implements in-place TOS = TOS1 / TOS when from __future__ import
// division is in effect.
func do_INPLACE_TRUE_DIVIDE(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.ITrueDiv(a, b))
}

// Implements in-place TOS = TOS1 % TOS.
func do_INPLACE_MODULO(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.Mod(a, b))
}

// Implements in-place TOS = TOS1 + TOS.
func do_INPLACE_ADD(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.IAdd(a, b))
}

// Implements in-place TOS = TOS1 - TOS.
func do_INPLACE_SUBTRACT(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.ISub(a, b))
}

// Implements in-place TOS = TOS1 << TOS.
func do_INPLACE_LSHIFT(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.ILshift(a, b))
}

// Implements in-place TOS = TOS1 >> TOS.
func do_INPLACE_RSHIFT(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.IRshift(a, b))
}

// Implements in-place TOS = TOS1 & TOS.
func do_INPLACE_AND(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.IAnd(a, b))
}

// Implements in-place TOS = TOS1 ^ TOS.
func do_INPLACE_XOR(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.IXor(a, b))
}

// Implements in-place TOS = TOS1 | TOS.
func do_INPLACE_OR(vm *Vm, arg int32) error {
	b := vm.POP()
	a := vm.TOP()
	return vm.setTopAndCheckErr(pytypes.IOr(a, b))
}

// Implements TOS1[TOS] = TOS2.
func do_STORE_SUBSCR(vm *Vm, arg int32) error {
	w := vm.TOP()
	v := vm.SECOND()
	u := vm.THIRD()
	vm.DROPN(3)
	// v[w] = u
	_, err := pytypes.SetItem(v, w, u)
	if err != nil {
		return err
	}
	return nil
}

// Implements del TOS1[TOS].
func do_DELETE_SUBSCR(vm *Vm, arg int32) error {
	sub := vm.TOP()
	container := vm.SECOND()
	vm.DROPN(2)
	/* del v[w] */
	_, err := pytypes.DelItem(container, sub)
	if err != nil {
		return err
	}
	return nil
}

// Miscellaneous opcodes.

// PrintExpr controls where the output of PRINT_EXPR goes which is
// used in the REPL
var PrintExpr = func(out string) {
	_, _ = os.Stdout.WriteString(out + "\n")
}

// Implements the expression statement for the interactive mode. TOS
// is removed from the stack and printed. In non-interactive mode, an
// expression statement is terminated with POP_STACK.
func do_PRINT_EXPR(vm *Vm, arg int32) error {
	// FIXME this should be calling sys.displayhook

	// Print value except if None
	// After printing, also assign to '_'
	// Before, set '_' to None to avoid recursion
	value := vm.POP()
	vm.frame.Globals.Set("_", pytypes.None)
	if value != pytypes.None {
		repr, err := pytypes.Repr(value)
		if err != nil {
			return err
		}
		PrintExpr(fmt.Sprint(repr))
	}
	vm.frame.Globals.Set("_", value)
	return nil
}

// Terminates a loop due to a break statement.
func do_BREAK_LOOP(vm *Vm, arg int32) error {
	vm.why = whyBreak
	return nil
}

// Continues a loop due to a continue statement. target is the address
// to jump to (which should be a FOR_ITER instruction).
func do_CONTINUE_LOOP(vm *Vm, target int32) error {
	vm.retval = pytypes.Int(target)
	vm.why = whyContinue
	return nil
}

// Iterate v argcnt times and store the results on the stack (via decreasing
// sp).  Return 1 for success, 0 if error.
//
// If argcntafter == -1, do a simple unpack. If it is >= 0, do an unpack
// with a variable target.
func unpack_iterable(vm *Vm, v pytypes.Object, argcnt int, argcntafter int, sp int) error {
	it, err := pytypes.Iter(v)
	if err != nil {
		return err
	}
	for i := 0; i < argcnt; i++ {
		w, err := pytypes.Next(it)
		if err != nil {
			/* Iterator done, via error or exhaustion. */
			return pytypes.ExceptionNewf(pytypes.ValueError, "need more than %d value(s) to unpack", i)
		}
		sp--
		vm.frame.Stack[sp] = w
	}

	if argcntafter == -1 {
		/* We better have exhausted the iterator now. */
		_, finished := pytypes.Next(it)
		if finished != nil {
			return nil
		}
		return pytypes.ExceptionNewf(pytypes.ValueError, "too many values to unpack (expected %d)", argcnt)
	}

	l, err := pytypes.SequenceList(it)
	if err != nil {
		return err
	}
	sp--
	vm.frame.Stack[sp] = l

	ll := l.Len()
	if ll < argcntafter {
		return pytypes.ExceptionNewf(pytypes.ValueError, "need more than %d values to unpack", argcnt+ll)
	}

	/* Pop the "after-variable" args off the list. */
	for j := argcntafter; j > 0; j-- {
		sp--
		vm.frame.Stack[sp], err = l.M__getitem__(pytypes.Int(ll - j))
		if err != nil {
			return err
		}
	}
	/* Resize the list. */
	l.Resize(ll - argcntafter)
	return nil
}

// Implements assignment with a starred target: Unpacks an iterable in
// TOS into individual values, where the total number of values can be
// smaller than the number of items in the iterable: one the new
// values will be a list of all leftover items.
//
// The low byte of counts is the number of values before the list
// value, the high byte of counts the number of values after it. The
// resulting values are put onto the stack right-to-left.
func do_UNPACK_EX(vm *Vm, counts int32) error {
	before := int(counts & 0xFF)
	after := int(counts >> 8)
	totalargs := 1 + before + after
	seq := vm.POP()
	sp := vm.STACK_LEVEL()
	vm.EXTEND(make([]pytypes.Object, totalargs))
	return unpack_iterable(vm, seq, before, after, sp+totalargs)
}

// Calls set.add(TOS1[-i], TOS). Used to implement set comprehensions.
func do_SET_ADD(vm *Vm, i int32) error {
	w := vm.POP()
	v := vm.PEEK(int(i))
	v.(*pytypes.Set).Add(w)
	return nil
}

// Calls list.append(TOS[-i], TOS). Used to implement list
// comprehensions. While the appended value is popped off, the list
// object remains on the stack so that it is available for further
// iterations of the loop.
func do_LIST_APPEND(vm *Vm, i int32) error {
	w := vm.POP()
	v := vm.PEEK(int(i))
	v.(*pytypes.List).Append(w)
	return nil
}

// Calls dict.setitem(TOS1[-i], TOS, TOS1). Used to implement dict comprehensions.
func do_MAP_ADD(vm *Vm, i int32) error {
	key := vm.TOP()
	value := vm.SECOND()
	vm.DROPN(2)
	dictObj := vm.PEEK(int(i))
	dict, err := pytypes.DictCheckExact(dictObj)
	if err != nil {
		return err
	}
	_, err = dict.M__setitem__(key, value)
	return err
}

// Returns with TOS to the caller of the function.
func do_RETURN_VALUE(vm *Vm, arg int32) error {
	vm.retval = vm.POP()
	vm.frame.Yielded = false
	vm.why = whyReturn
	return nil
}

// Pops TOS and delegates to it as a subiterator from a generator.
func do_YIELD_FROM(vm *Vm, arg int32) error {

	var retval pytypes.Object
	var err error
	u := vm.POP()
	x := vm.TOP()
	// send u to x
	if u == pytypes.None {
		retval, err = pytypes.Next(x)
	} else {
		retval, err = pytypes.Send(x, u)

	}
	if err != nil {
		if !pytypes.IsException(pytypes.StopIteration, err) {
			return err
		}
		return nil
	}
	// x remains on stack, retval is value to be yielded
	// FIXME vm.frame.Stacktop = stack_pointer
	//why = whyYield
	// and repeat...
	vm.frame.Lasti--

	vm.retval = retval
	vm.frame.Yielded = true
	vm.why = whyYield
	return nil
}

// Pops TOS and yields it from a generator.
func do_YIELD_VALUE(vm *Vm, arg int32) error {
	vm.retval = vm.POP()
	vm.frame.Yielded = true
	vm.why = whyYield
	return nil
}

// Loads all symbols not starting with '_' directly from the module
// TOS to the local namespace. The module is popped after loading all
// names. This opcode implements from module import *.
//
// gpython keeps the 3.4 IMPORT_STAR opcode (84) because its bytecode is not
// CPython 3.15's: CPython 3.15 has no IMPORT_STAR opcode and emits
// CALL_INTRINSIC_1 with INTRINSIC_IMPORT_STAR followed by POP_TOP instead.
// The behaviour below follows CPython 3.15's import_all_from intrinsic,
// including the __all__/__dict__ rules and the exact TypeError,
// AttributeError and ImportError texts; a module without __all__ falls back
// to its Globals dictionary and copies the names that do not start with '_'.
func do_IMPORT_STAR(vm *Vm, arg int32) error {
	vm.frame.FastToLocals()
	from := vm.POP()
	if err := importAllFrom(vm, from); err != nil {
		return err
	}
	vm.frame.LocalsToFast(false)
	return nil
}

// importAllFrom implements CPython 3.15's import_all_from intrinsic for an
// IMPORT_STAR into the frame locals.
//
// It reads __all__ through the normal attribute lookup (so a PEP 562
// module-level __getattr__ is consulted); without __all__ it reads
// __dict__ (gpython modules use their Globals dictionary because a module
// has no exposed __dict__ attribute yet, a phase 11 deviation), skips names
// starting with '_', and copies each name with GetAttrString. Names are
// enumerated with sequence indexing like CPython's PySequence_GetItem, not
// with Iterate, so a non-sequence __all__ raises the same TypeError.
//
// Deviation from CPython 3.15: gpython's error texts for a non-indexable
// __all__ come from GetItem ("'NoneType' object is not subscriptable")
// rather than CPython's "'NoneType' object does not support indexing".
func importAllFrom(vm *Vm, from pytypes.Object) error {
	var allObj pytypes.Object
	all, err := pytypes.GetAttrString(from, "__all__")
	if err != nil {
		if !pytypes.IsException(pytypes.AttributeError, err) {
			return err
		}
	} else {
		allObj = all
	}
	skipUnderscores := false
	namesObj := allObj
	if allObj == nil {
		var dict pytypes.Object
		if m, ok := from.(*pytypes.Module); ok {
			// A gpython module has no __dict__ attribute yet (phase 11),
			// so its Globals dictionary stands in for CPython's
			// PyObject_GetOptionalAttr(v, "__dict__") result.
			dict = m.Globals
		} else {
			dict, err = pytypes.GetAttrString(from, "__dict__")
			if err != nil {
				if pytypes.IsException(pytypes.AttributeError, err) {
					return pytypes.ExceptionNewf(pytypes.ImportError,
						"%s", "from-import-* object has no __dict__ and no __all__")
				}
				return err
			}
		}
		keys, err := mappingKeys(dict)
		if err != nil {
			return err
		}
		// A Tuple is indexable like CPython's PyMapping_Keys list result.
		namesObj = pytypes.Tuple(keys)
		skipUnderscores = true
	}
	for pos := 0; ; pos++ {
		nameObj, err := pytypes.GetItem(namesObj, pytypes.Int(pos))
		if err != nil {
			if pytypes.IsException(pytypes.IndexError, err) {
				// CPython stops iteration when PySequence_GetItem raises
				// IndexError and clears it.
				break
			}
			return err
		}
		nameStr, ok := nameObj.(pytypes.String)
		if !ok {
			modNameObj, err := pytypes.GetAttrString(from, "__name__")
			if err != nil {
				return err
			}
			modName, ok := modNameObj.(pytypes.String)
			if !ok {
				return pytypes.ExceptionNewf(pytypes.TypeError,
					"module __name__ must be a string, not %s", modNameObj.Type().Name)
			}
			kind, source := "Item", "__all__"
			if skipUnderscores {
				kind, source = "Key", "__dict__"
			}
			return pytypes.ExceptionNewf(pytypes.TypeError,
				"%s in %s.%s must be str, not %s",
				kind, string(modName), source, nameObj.Type().Name)
		}
		if skipUnderscores && strings.HasPrefix(string(nameStr), "_") {
			continue
		}
		value, err := pytypes.GetAttrString(from, string(nameStr))
		if err != nil {
			return err
		}
		vm.frame.Locals.Set(string(nameStr), value)
	}
	return nil
}

// mappingKeys returns the string keys of a mapping for IMPORT_STAR's
// __dict__ fallback: a gpython StringDict yields its insertion-ordered keys,
// and any other mapping is asked for keys() and converted to a sequence.
// This matches CPython 3.15's PyMapping_Keys.
func mappingKeys(mapping pytypes.Object) ([]pytypes.Object, error) {
	if dict, ok := mapping.(pytypes.StringDict); ok {
		keys := dict.Keys()
		out := make([]pytypes.Object, len(keys))
		for i, key := range keys {
			out[i] = pytypes.String(key)
		}
		return out, nil
	}
	keysMethod, err := pytypes.GetAttrString(mapping, "keys")
	if err != nil {
		return nil, err
	}
	res, err := pytypes.Call(keysMethod, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	seq, err := pytypes.SequenceTuple(res)
	if err != nil {
		return nil, err
	}
	return []pytypes.Object(seq), nil
}

// Removes one block from the block stack. Per frame, there is a stack
// of blocks, denoting nested loops, try statements, and such.
func do_POP_BLOCK(vm *Vm, arg int32) error {
	vm.frame.PopBlock()
	return nil
}

// Removes one block from the block stack. The popped block must be an
// exception handler block, as implicitly created when entering an
// except handler. In addition to popping extraneous values from the
// frame stack, the last three popped values are used to restore the
// exception state.
func do_POP_EXCEPT(vm *Vm, arg int32) error {
	frame := vm.frame
	b := vm.frame.Block
	frame.PopBlock()
	if b.Type != pytypes.TryBlockExceptHandler {
		return pytypes.ExceptionNewf(pytypes.SystemError, "popped block is not an except handler")
	} else {
		vm.UnwindExceptHandler(frame, b)
	}
	return nil
}

// Terminates a finally clause. The interpreter recalls whether the
// exception has to be re-raised, or whether the function returns, and
// continues with the outer-next block.
func do_END_FINALLY(vm *Vm, arg int32) error {
	v := vm.POP()
	if debugging {
		debugf("END_FINALLY v=%#v\n", v)
	}
	if v == pytypes.None {
		// None exception
		if debugging {
			debugf(" END_FINALLY: None\n")
		}
	} else if vInt, ok := v.(pytypes.Int); ok {
		vm.why = vmStatus(vInt)
		if debugging {
			debugf(" END_FINALLY: Int %v\n", vm.why)
		}
		switch vm.why {
		case whyYield:
			panic("vm: Unexpected whyYield in END_FINALLY")
		case whyException:
			panic("vm: Unexpected whyException in END_FINALLY")
		case whyReturn, whyContinue:
			vm.retval = vm.POP()
		case whySilenced:
			// An exception was silenced by 'with', we must
			// manually unwind the EXCEPT_HANDLER block which was
			// created when the exception was caught, otherwise
			// the stack will be in an inconsistent state.
			frame := vm.frame
			b := vm.frame.Block
			frame.PopBlock()
			if b.Type != pytypes.TryBlockExceptHandler {
				panic("vm: Expecting EXCEPT_HANDLER in END_FINALLY")
			}
			vm.UnwindExceptHandler(frame, b)
			vm.why = whyNot
		}
	} else if pytypes.ExceptionClassCheck(v) {
		w := vm.POP()
		u := vm.POP()
		if debugging {
			debugf(" END_FINALLY: Exc %v, Type %v, Traceback %v\n", v, w, u)
		}
		// FIXME PyErr_Restore(v, w, u)
		vm.curexc.Type, _ = v.(*pytypes.Type)
		vm.curexc.Value = w
		vm.curexc.Traceback, _ = u.(*pytypes.Traceback)
		vm.why = whyException
	} else {
		return pytypes.ExceptionNewf(pytypes.SystemError, "'finally' pops bad exception %#v", v)
	}
	if debugging {
		debugf("END_FINALLY: vm.why = %v\n", vm.why)
	}
	return nil
}

// do_CHECK_EG_MATCH implements PEP 654's CHECK_EG_MATCH. The stack holds the
// current exception on top of the handler type (exc_value, match_type); the
// opcode pops both, validates the handler type through
// pytypes.ExceptionGroupMatch, sets the VM's active exception to the match when it
// is not None (so a bare raise inside an except* clause reraises the matched
// part, as CPython's PyErr_SetHandledException does), and pushes rest then
// match, leaving match on TOS.
func do_CHECK_EG_MATCH(vm *Vm, arg int32) error {
	if !callStackHas(vm, 2) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "CHECK_EG_MATCH stack underflow")
	}
	matchType := vm.POP()
	exc := vm.POP()
	match, rest, err := pytypes.ExceptionGroupMatch(exc, matchType)
	if err != nil {
		return err
	}
	if match != pytypes.None && match != nil {
		if e, ok := match.(*pytypes.Exception); ok {
			vm.exc.Type = e.Type()
			vm.exc.Value = e
			vm.exc.Traceback = nil
			if tb, ok := e.Traceback.(*pytypes.Traceback); ok {
				vm.exc.Traceback = tb
			}
		}
	}
	vm.PUSH(rest)
	vm.PUSH(match)
	return nil
}

// do_CHECK_EXC_MATCH implements CPython 3.15's CHECK_EXC_MATCH: the stack
// holds an exception (left) below the handler type (right); right is popped
// after CPython 3.15's validation and a bool is pushed above left, so the net
// stack effect is zero. gpython's existing try/except compiler still emits
// COMPARE_OP EXC_MATCH (with the older error text); this opcode is for the
// 3.11+ shape and its tests.
func do_CHECK_EXC_MATCH(vm *Vm, arg int32) error {
	if !callStackHas(vm, 2) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "CHECK_EXC_MATCH stack underflow")
	}
	right := vm.POP()
	left := vm.TOP()
	valid := func(item pytypes.Object) bool { return pytypes.ExceptionClassCheck(item) }
	if tuple, ok := right.(pytypes.Tuple); ok {
		for _, item := range tuple {
			if !valid(item) {
				return pytypes.ExceptionNewf(pytypes.TypeError,
					"catching classes that do not inherit from BaseException is not allowed")
			}
		}
	} else if !valid(right) {
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"catching classes that do not inherit from BaseException is not allowed")
	}
	vm.PUSH(pytypes.NewBool(pytypes.ExceptionGivenMatches(left, right)))
	return nil
}

// do_PUSH_EXC_INFO implements CPython 3.15's PUSH_EXC_INFO: it pops the
// exception on TOS, sets the VM's active exception to it, and pushes the
// previous active exception value then the new exception (exc -> prev_exc,
// new_exc). The compiler does not emit it: gpython's unwinder already saves
// the previous exception state as a three-value triple under the handler's
// (traceback, value, type) triple, and TryStar's prologue adapts to that
// stack instead (recorded as a deviation in IMPLEMENTATION_PLAN.md).
func do_PUSH_EXC_INFO(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "PUSH_EXC_INFO stack underflow")
	}
	exc := vm.POP()
	prev := vm.exc.Value
	if prev == nil {
		prev = pytypes.None
	}
	if e, ok := exc.(*pytypes.Exception); ok {
		vm.exc.Type = e.Type()
		vm.exc.Value = exc
		vm.exc.Traceback = nil
		if tb, ok := e.Traceback.(*pytypes.Traceback); ok {
			vm.exc.Traceback = tb
		}
	}
	vm.PUSH(prev)
	vm.PUSH(exc)
	return nil
}

// do_CLEANUP_THROW implements CPython 3.15's CLEANUP_THROW for generator
// throw cleanup. The stack holds (sub_iter, null_in, last_sent_val, exc_value)
// with exc_value on top. A StopIteration is replaced by (None, null_in,
// exc_value.value); any other exception is reraised. gpython has no NULL
// stack slots and no coroutine throw machinery yet, so the NULL placeholders
// are represented by None and the sub_iter value is discarded; the opcode is
// implemented for the phase 24 opcode surface, not emitted by the compiler.
func do_CLEANUP_THROW(vm *Vm, arg int32) error {
	if !callStackHas(vm, 4) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "CLEANUP_THROW stack underflow")
	}
	excValue := vm.POP()
	_ = vm.POP() // last_sent_val
	nullIn := vm.POP()
	_ = vm.POP() // sub_iter
	if pytypes.ExceptionGivenMatches(excValue, pytypes.StopIteration) {
		value := pytypes.Object(pytypes.None)
		if e, ok := excValue.(*pytypes.Exception); ok {
			if args, ok := e.Args.(pytypes.Tuple); ok && len(args) > 0 {
				value = args[0]
			}
		}
		vm.PUSH(pytypes.None)
		vm.PUSH(nullIn)
		vm.PUSH(value)
		return nil
	}
	return pytypes.MakeException(excValue)
}

// do_RERAISE implements CPython 3.15's RERAISE. It pops the exception on TOS
// and returns it to the eval loop so the block stack unwinds. oparg counts
// saved exception-table slots below the exception: CPython restores the frame
// instruction pointer from the first one when oparg is 1; gpython has no
// exception table or saved-lasti slot, so oparg > 0 drops one stack slot and
// does not restore an instruction pointer (documented deviation; the compiler
// only emits RERAISE 0).
func do_RERAISE(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "RERAISE stack underflow")
	}
	exc := vm.POP()
	if arg > 0 {
		for i := int32(0); i < arg; i++ {
			if callStackHas(vm, 1) {
				vm.POP()
			}
		}
	}
	if exc == nil || exc == pytypes.None {
		return pytypes.ExceptionNewf(pytypes.SystemError, "RERAISE of None")
	}
	// Return the exception as an error so RunFrame sets whyException and
	// unwinds the surrounding blocks with it.
	return pytypes.MakeException(exc)
}

// do_WITH_EXCEPT_START implements CPython 3.15's WITH_EXCEPT_START: the stack
// holds exit_func, exit_self, lasti, unused, val (val on top). It calls
// exit_func(type(val), val, val.__traceback__), passing exit_self first when
// it is present (non-None), and pushes the result above the five inputs.
// gpython's `with` statement still uses SETUP_WITH/WITH_CLEANUP, so this
// opcode is implemented for the 3.11+ code shape and its tests, not emitted.
//
// Deviation from CPython 3.15: gpython has no NULL stack value, so an absent
// exit_self is None; a bound method already carries its self.
func do_WITH_EXCEPT_START(vm *Vm, arg int32) error {
	if !callStackHas(vm, 5) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "WITH_EXCEPT_START stack underflow")
	}
	val := vm.TOP()
	_ = vm.SECOND() // unused previous exception
	_ = vm.THIRD()  // lasti
	exitSelf := vm.FOURTH()
	exitFunc := vm.PEEK(5)
	e, ok := val.(*pytypes.Exception)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.TypeError, "WITH_EXCEPT_START expects an exception instance")
	}
	tb := pytypes.Object(pytypes.None)
	if t, ok := e.Traceback.(*pytypes.Traceback); ok {
		tb = t
	}
	args := pytypes.Tuple{e.Type(), val, tb}
	if exitSelf != nil && exitSelf != pytypes.None {
		args = pytypes.Tuple{exitSelf, e.Type(), val, tb}
	}
	res, err := pytypes.Call(exitFunc, args, pytypes.StringDict{})
	if err != nil {
		return err
	}
	vm.PUSH(res)
	return nil
}

// do_COPY implements CPython 3.11+'s COPY(n): it pushes a copy of the value
// n positions from the top of the stack (PEEK(n)).
func do_COPY(vm *Vm, arg int32) error {
	if arg < 1 || !callStackHas(vm, int(arg)) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "COPY index %d out of range", arg)
	}
	vm.PUSH(vm.PEEK(int(arg)))
	return nil
}

// do_SWAP implements CPython 3.11+'s SWAP(n): it swaps TOS with the value n
// positions from the top (PEEK(n)). SWAP 1 is a no-op.
func do_SWAP(vm *Vm, arg int32) error {
	if arg < 1 || !callStackHas(vm, int(arg)) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "SWAP index %d out of range", arg)
	}
	if arg == 1 {
		return nil
	}
	top := vm.TOP()
	other := vm.PEEK(int(arg))
	vm.SET_TOP(other)
	vm.SET_VALUE(int(arg), top)
	return nil
}

// do_RESUME implements CPython 3.15's RESUME. gpython has no monitoring,
// tracing or inline-cache warmup state, so RESUME is a no-op; its argument is
// consumed by the instruction decoder because RESUME HAS_ARG in gpython.
func do_RESUME(vm *Vm, arg int32) error {
	return nil
}

// do_PREP_RERAISE_STAR implements the phase 24 replacement for CPython 3.15's
// CALL_INTRINSIC_2 INTRINSIC_PREP_RERAISE_STAR: the stack holds the original
// caught exception below the list of raised/reraised exceptions (list on
// top). It pops both, calls pytypes.PrepReraiseStar and pushes the exception to
// raise or None.
func do_PREP_RERAISE_STAR(vm *Vm, arg int32) error {
	if !callStackHas(vm, 2) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "PREP_RERAISE_STAR stack underflow")
	}
	excs := vm.POP()
	orig := vm.POP()
	result, err := pytypes.PrepReraiseStar(orig, excs)
	if err != nil {
		return err
	}
	vm.PUSH(result)
	return nil
}

// do_POP_JUMP_IF_NONE implements CPython 3.11+'s POP_JUMP_IF_NONE: it pops
// TOS and jumps to the absolute target when it is None.
func do_POP_JUMP_IF_NONE(vm *Vm, target int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "POP_JUMP_IF_NONE stack underflow")
	}
	if vm.POP() == pytypes.None {
		vm.frame.Lasti = target
	}
	return nil
}

// do_POP_JUMP_IF_NOT_NONE implements CPython 3.11+'s POP_JUMP_IF_NOT_NONE: it
// pops TOS and jumps to the absolute target when it is not None.
func do_POP_JUMP_IF_NOT_NONE(vm *Vm, target int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "POP_JUMP_IF_NOT_NONE stack underflow")
	}
	if vm.POP() != pytypes.None {
		vm.frame.Lasti = target
	}
	return nil
}

// Loads the __build_class__ helper function to the stack which
// creates a new class object.
func do_LOAD_BUILD_CLASS(vm *Vm, arg int32) error {
	buildClass, _ := vm.context.Store().Builtins.Globals.Get("__build_class__")
	vm.PUSH(buildClass)
	return nil
}

// This opcode performs several operations before a with block
// starts. First, it loads __exit__( ) from the context manager and
// pushes it onto the stack for later use by WITH_CLEANUP. Then,
// __enter__( ) is called, and a finally block pointing to delta is
// pushed. Finally, the result of calling the enter method is pushed
// onto the stack. The next opcode will either ignore it (POP_TOP), or
// store it in (a) variable(s) (STORE_FAST, STORE_NAME, or
// UNPACK_SEQUENCE).
func do_SETUP_WITH(vm *Vm, delta int32) error {
	mgr := vm.TOP()
	// exit := python.ObjectLookupSpecial(mgr, "__exit__")
	exit, err := pytypes.GetAttrString(mgr, "__exit__")
	if err != nil {
		return err
	}
	vm.SET_TOP(exit)
	// enter := python.ObjectLookupSpecial(mgr, "__enter__")
	enter, err := pytypes.GetAttrString(mgr, "__enter__")
	if err != nil {
		return err
	}
	res, err := pytypes.Call(enter, nil, pytypes.StringDict{}) // FIXME method for this?
	if err != nil {
		return err
	}
	// Setup the finally block before pushing the result of __enter__ on the stack.
	vm.frame.PushBlock(pytypes.TryBlockSetupFinally, vm.frame.Lasti+delta, vm.STACK_LEVEL())
	vm.PUSH(res)
	return nil
}

// Cleans up the stack when a with statement block exits. On top of
// the stack are 1–3 values indicating how/why the finally clause was
// entered:
//
// TOP = None
// (TOP, SECOND) = (WHY_{RETURN,CONTINUE}), retval
// TOP = WHY_*; no retval below it
// (TOP, SECOND, THIRD) = exc_info( )
// Under them is EXIT, the context manager’s __exit__( ) bound method.
//
// In the last case, EXIT(TOP, SECOND, THIRD) is called, otherwise
// EXIT(None, None, None).
//
// EXIT is removed from the stack, leaving the values above it in the
// same order. In addition, if the stack represents an exception, and
// the function call returns a ‘true’ value, this information is
// “zapped”, to prevent END_FINALLY from re-raising the
// exception. (But non-local gotos should still be resumed.)
func do_WITH_CLEANUP(vm *Vm, arg int32) error {
	var exit_func pytypes.Object

	exc := vm.TOP()
	var val pytypes.Object = pytypes.None
	var tb pytypes.Object = pytypes.None
	if exc == pytypes.None {
		vm.DROP()
		exit_func = vm.TOP()
		vm.SET_TOP(exc)
	} else if excInt, ok := exc.(pytypes.Int); ok {
		vm.DROP()
		switch vmStatus(excInt) {
		case whyReturn, whyContinue:
			/* Retval in TOP. */
			exit_func = vm.SECOND()
			vm.SET_SECOND(vm.TOP())
			vm.SET_TOP(exc)
		default:
			exit_func = vm.TOP()
			vm.SET_TOP(exc)
		}
		exc = pytypes.None
	} else {
		val = vm.SECOND()
		tb = vm.THIRD()
		tp2 := vm.FOURTH()
		exc2 := vm.PEEK(5)
		tb2 := vm.PEEK(6)
		exit_func = vm.PEEK(7)
		vm.SET_VALUE(7, tb2)
		vm.SET_VALUE(6, exc2)
		vm.SET_VALUE(5, tp2)
		/* UNWIND_EXCEPT_HANDLER will pop this off. */
		vm.SET_FOURTH(nil)
		/* We just shifted the stack down, so we have
		   to tell the except handler block that the
		   values are lower than it expects. */
		block := vm.frame.Block
		if block.Type != pytypes.TryBlockExceptHandler {
			panic("vm: WITH_CLEANUP expecting TryBlockExceptHandler")
		}
		block.Level--
	}
	/* XXX Not the fastest way to call it... */
	res, err := pytypes.Call(exit_func, []pytypes.Object{exc, val, tb}, pytypes.StringDict{})
	if err != nil {
		return err
	}

	wasErr := false
	if exc != pytypes.None {
		wasErr = res == pytypes.True
	}
	if wasErr {
		/* There was an exception and a True return */
		vm.PUSH(pytypes.Int(whySilenced))
	}
	return nil
}

// All of the following opcodes expect arguments. An argument is two bytes, with the more significant byte last.

// Implements name = TOS. namei is the index of name in the attribute
// co_names of the code object. The compiler tries to use STORE_FAST
// or STORE_GLOBAL if possible.
func do_STORE_NAME(vm *Vm, namei int32) error {
	if debugging {
		debugf("STORE_NAME %v\n", vm.frame.Code.Names[namei])
	}
	vm.frame.Locals.Set(vm.frame.Code.Names[namei], vm.POP())
	return nil
}

// Implements del name, where namei is the index into co_names
// attribute of the code object.
func do_DELETE_NAME(vm *Vm, namei int32) error {
	name := vm.frame.Code.Names[namei]
	if _, ok := vm.frame.Locals.Get(name); !ok {
		return pytypes.ExceptionNewf(pytypes.NameError, nameErrorMsg, name)
	} else {
		vm.frame.Locals.Delete(name)
	}
	return nil
}

// Unpacks TOS into count individual values, which are put onto the
// stack right-to-left.
func do_UNPACK_SEQUENCE(vm *Vm, count int32) error {
	it := vm.POP()
	args := int(count)
	if tuple, ok := it.(pytypes.Tuple); ok && len(tuple) == args {
		vm.EXTEND_REVERSED(tuple)
	} else if list, ok := it.(*pytypes.List); ok && list.Len() == args {
		vm.EXTEND_REVERSED(list.Items)
	} else {
		sp := vm.STACK_LEVEL()
		vm.EXTEND(make([]pytypes.Object, args))
		return unpack_iterable(vm, it, args, -1, sp+args)
	}
	return nil
}

// Implements TOS.name = TOS1, where namei is the index of name in
// co_names.
func do_STORE_ATTR(vm *Vm, namei int32) error {
	w := vm.frame.Code.Names[namei]
	v := vm.TOP()
	u := vm.SECOND()
	vm.DROPN(2)
	_, err := pytypes.SetAttrString(v, w, u) /* v.w = u */
	if err != nil {
		return err
	}
	return nil
}

// Implements del TOS.name, using namei as index into co_names.
func do_DELETE_ATTR(vm *Vm, namei int32) error {
	return pytypes.DeleteAttrString(vm.POP(), vm.frame.Code.Names[namei])
}

// Works as STORE_NAME, but stores the name as a global.
func do_STORE_GLOBAL(vm *Vm, namei int32) error {
	vm.frame.Globals.Set(vm.frame.Code.Names[namei], vm.POP())
	return nil
}

// Works as DELETE_NAME, but deletes a global name.
func do_DELETE_GLOBAL(vm *Vm, namei int32) error {
	name := vm.frame.Code.Names[namei]
	if _, ok := vm.frame.Globals.Get(name); !ok {
		return pytypes.ExceptionNewf(pytypes.NameError, nameErrorMsg, name)
	} else {
		vm.frame.Globals.Delete(name)
	}
	return nil
}

// Pushes co_consts[consti] onto the stack.
func do_LOAD_CONST(vm *Vm, consti int32) error {
	vm.PUSH(vm.frame.Code.Consts[consti])
	// if debugging { debugf("LOAD_CONST %v\n", vm.TOP()) }
	return nil
}

// Pushes the value associated with co_names[namei] onto the stack.
//
// A PEP 810 LazyImport proxy found in the namespace is reified on the name
// load and the resolved value replaces the proxy in that namespace, matching
// CPython 3.15's LOAD_NAME/_PyEval_LoadName.
func do_LOAD_NAME(vm *Vm, namei int32) error {
	name := vm.frame.Code.Names[namei]
	if debugging {
		debugf("LOAD_NAME %v\n", name)
	}
	if obj, ok := vm.frame.Locals.Get(name); ok {
		if lz, isLazy := obj.(*importbootstrap.LazyImport); isLazy {
			var err error
			obj, err = importbootstrap.ReifyLazyImport(vm.frame.Context, lz, name, vm.frame.Locals)
			if err != nil {
				return err
			}
		}
		vm.PUSH(obj)
		return nil
	}
	if obj, ok := vm.frame.Globals.Get(name); ok {
		if lz, isLazy := obj.(*importbootstrap.LazyImport); isLazy {
			var err error
			obj, err = importbootstrap.ReifyLazyImport(vm.frame.Context, lz, name, vm.frame.Globals)
			if err != nil {
				return err
			}
		}
		vm.PUSH(obj)
		return nil
	}
	if obj, ok := vm.frame.Builtins.Get(name); ok {
		if lz, isLazy := obj.(*importbootstrap.LazyImport); isLazy {
			var err error
			obj, err = importbootstrap.ReifyLazyImport(vm.frame.Context, lz, name, vm.frame.Builtins)
			if err != nil {
				return err
			}
		}
		vm.PUSH(obj)
		return nil
	}
	return pytypes.ExceptionNewf(pytypes.NameError, nameErrorMsg, name)
}

// Creates a tuple consuming count items from the stack, and pushes
// the resulting tuple onto the stack.
func do_BUILD_TUPLE(vm *Vm, count int32) error {
	tuple := make(pytypes.Tuple, count)
	copy(tuple, vm.frame.Stack[len(vm.frame.Stack)-int(count):])
	vm.DROPN(int(count))
	vm.PUSH(tuple)
	return nil
}

// Works as BUILD_TUPLE, but creates a set.
func do_BUILD_SET(vm *Vm, count int32) error {
	set := pytypes.NewSetFromItems(vm.frame.Stack[len(vm.frame.Stack)-int(count):])
	vm.DROPN(int(count))
	vm.PUSH(set)
	return nil
}

// Works as BUILD_TUPLE, but creates a list.
func do_BUILD_LIST(vm *Vm, count int32) error {
	list := pytypes.NewListFromItems(vm.frame.Stack[len(vm.frame.Stack)-int(count):])
	vm.DROPN(int(count))
	vm.PUSH(list)
	return nil
}

// Pushes a new dictionary object onto the stack. The dictionary is
// pre-sized to hold count entries.
func do_BUILD_MAP(vm *Vm, count int32) error {
	vm.PUSH(pytypes.NewStringDictSized(int(count)))
	return nil
}

// Replaces TOS with getattr(TOS, co_names[namei]).
func do_LOAD_ATTR(vm *Vm, namei int32) error {
	return vm.setTopAndCheckErr(pytypes.GetAttrString(vm.TOP(), vm.frame.Code.Names[namei]))
}

// Performs a Boolean operation. The operation name can be found in
// cmp_op[opname].
func do_COMPARE_OP(vm *Vm, opname int32) error {
	b := vm.POP()
	a := vm.TOP()
	var r pytypes.Object
	var err error
	switch opname {
	case PyCmp_LT:
		r, err = pytypes.Lt(a, b)
	case PyCmp_LE:
		r, err = pytypes.Le(a, b)
	case PyCmp_EQ:
		r, err = pytypes.Eq(a, b)
	case PyCmp_NE:
		r, err = pytypes.Ne(a, b)
	case PyCmp_GT:
		r, err = pytypes.Gt(a, b)
	case PyCmp_GE:
		r, err = pytypes.Ge(a, b)
	case PyCmp_IN:
		var in bool
		in, err = pytypes.SequenceContains(b, a)
		r = pytypes.NewBool(in)
	case PyCmp_NOT_IN:
		var in bool
		in, err = pytypes.SequenceContains(b, a)
		r = pytypes.NewBool(!in)
	case PyCmp_IS:
		r = pytypes.NewBool(a == b)
	case PyCmp_IS_NOT:
		r = pytypes.NewBool(a != b)
	case PyCmp_EXC_MATCH:
		if bTuple, ok := b.(pytypes.Tuple); ok {
			for _, exc := range bTuple {
				if !pytypes.ExceptionClassCheck(exc) {
					return pytypes.ExceptionNewf(pytypes.TypeError, cannotCatchMsg, exc.Type().Name)
				}
			}
		} else {
			if !pytypes.ExceptionClassCheck(b) {
				return pytypes.ExceptionNewf(pytypes.TypeError, cannotCatchMsg, b.Type().Name)
			}
		}
		r = pytypes.NewBool(pytypes.ExceptionGivenMatches(a, b))
	default:
		panic(fmt.Sprintf("vm: Unknown COMPARE_OP %v", opname))
	}
	if err != nil {
		return err
	}
	vm.SET_TOP(r)
	return nil
}

// Imports the module co_names[ImportNameIndex(namei)]. TOS and TOS1 are
// popped and provide the fromlist and level arguments of __import__( ). The
// module object is pushed onto the stack. The current namespace is not
// affected: for a proper import statement, a subsequent STORE_FAST
// instruction modifies the namespace.
//
// namei is CPython 3.15's packed IMPORT_NAME argument: bits 2 and up are
// the co_names index and the low two bits are the import mode (see
// internal/vm/opcodes.go). Modes 0 (lazy-capable module-scope import) and 1 (PEP 810
// lazy import) go through importbootstrap.ImportNameLazy, which decides whether the
// import is deferred behind a LazyImport proxy based on the mode (sys.
// set_lazy_imports("all") or __lazy_modules__ can make mode 0 lazy, matching
// CPython 3.15). When it is not deferred, or for modes 2 (forced eager) and
// 3 (reserved, eager), the ordinary __import__ call runs unchanged.
//
// The `lazy` keyword syntax that would make the compiler emit mode 1 is
// phase 32; mode 1 is exercised by Go tests and the sys.set_lazy_imports
// path in Python.
//
// Deviation from CPython 3.15: gpython has no builtins.__lazy_import__
// hook; ImportNameLazy creates the proxy directly instead of looking up that
// builtin.
//
// The frozen CPython 3.4 importlib bootstrap is the only old bytecode
// gpython executes; its sole IMPORT_NAME instruction has argument 0
// (name index 0, mode 0), which decodes identically under the packed shape.
func do_IMPORT_NAME(vm *Vm, namei int32) error {
	nameIndex := ImportNameIndex(namei)
	mode := ImportNameMode(namei)
	name := vm.frame.Code.Names[nameIndex]
	if mode == ImportModeEager || mode == ImportModeLazy {
		// TOS is fromlist and TOS1 is level (see the eager path below).
		fromlistObj := vm.TOP()
		levelObj := vm.SECOND()
		levelInt := 0
		if level, ok := levelObj.(pytypes.Int); ok {
			n, err := level.GoInt()
			if err != nil {
				return err
			}
			levelInt = n
		}
		moduleLevel := !vm.frame.Globals.IsZero() && vm.frame.Globals.Same(vm.frame.Locals)
		res, isLazy, err := importbootstrap.ImportNameLazy(vm.frame.Context, name, vm.frame.Globals,
			vm.frame.Locals, fromlistObj, levelInt, mode == ImportModeLazy, moduleLevel)
		if err != nil {
			return err
		}
		if isLazy {
			// Replace the level operand with the proxy, popping fromlist.
			vm.POP()
			vm.SET_TOP(res)
			return nil
		}
	}
	__import__, ok := vm.frame.Builtins.Get("__import__")
	if !ok {
		return pytypes.ExceptionNewf(pytypes.ImportError, "__import__ not found")
	}
	v := vm.POP()
	u := vm.TOP()
	var locals pytypes.Object = pytypes.None
	if !vm.frame.Locals.IsZero() {
		locals = vm.frame.Locals
	}
	nameObj := pytypes.String(name)
	var args pytypes.Tuple
	if _, ok := u.(pytypes.Int); ok {
		args = pytypes.Tuple{nameObj, vm.frame.Globals, locals, v, u}
	} else {
		args = pytypes.Tuple{nameObj, vm.frame.Globals, locals, v}
	}
	x, err := callInternal(__import__, args, pytypes.StringDict{}, vm.frame)
	if err != nil {
		return err
	}
	vm.SET_TOP(x)
	return nil
}

// Loads the attribute co_names[namei] from the module found in
// TOS. The resulting object is pushed onto the stack, to be
// subsequently stored by a STORE_FAST instruction.
//
// The lookup, the sys.modules fallback for a circular relative import and
// the CPython 3.15 cannot-import-name ImportError are implemented by
// importbootstrap.ImportFrom so the opcode and Go callers share one implementation.
func do_IMPORT_FROM(vm *Vm, namei int32) error {
	name := vm.frame.Code.Names[namei]
	module := vm.TOP()
	// PEP 810: IMPORT_FROM on a LazyImport proxy resolves the real import at
	// this point, performs the attribute lookup, and binds the resolved
	// module over the proxy in the frame's namespaces (the original binding
	// is replaced so a second access does not re-import). importbootstrap.ImportFrom also
	// contains the lazy check for Go callers.
	if lz, ok := module.(*importbootstrap.LazyImport); ok {
		res, resolved, err := importbootstrap.LazyImportFrom(vm.frame.Context, lz, name)
		if err != nil {
			return err
		}
		bindResolvedLazyImport(vm.frame.Globals, lz, resolved)
		if !vm.frame.Locals.IsZero() && !vm.frame.Locals.Same(vm.frame.Globals) {
			bindResolvedLazyImport(vm.frame.Locals, lz, resolved)
		}
		vm.PUSH(res)
		return nil
	}
	res, err := importbootstrap.ImportFrom(vm.frame.Context, module, name)
	if err != nil {
		return err
	}
	vm.PUSH(res)
	return nil
}

// bindResolvedLazyImport replaces every entry of namespace that holds the
// exact proxy lz with the resolved module. CPython's reify replaces only the
// binding under the name being loaded; a from-import usually has no module
// binding in globals, so this is a no-op there and covers the case where the
// proxy was stored under the module's own name.
func bindResolvedLazyImport(namespace pytypes.StringDict, lz *importbootstrap.LazyImport, resolved pytypes.Object) {
	if namespace.IsZero() || resolved == nil {
		return
	}
	for _, key := range namespace.Keys() {
		if value, ok := namespace.Get(key); ok && value == pytypes.Object(lz) {
			namespace.Set(key, resolved)
		}
	}
}

// Increments bytecode counter by delta.
func do_JUMP_FORWARD(vm *Vm, delta int32) error {
	vm.frame.Lasti += delta
	return nil
}

// If TOS is true, sets the bytecode counter to target. TOS is popped.
func do_POP_JUMP_IF_TRUE(vm *Vm, target int32) error {
	b, err := pytypes.MakeBool(vm.POP())
	if err != nil {
		return err
	}
	if b.(pytypes.Bool) {
		vm.frame.Lasti = target
	}
	return nil
}

// If TOS is false, sets the bytecode counter to target. TOS is popped.
func do_POP_JUMP_IF_FALSE(vm *Vm, target int32) error {
	b, err := pytypes.MakeBool(vm.POP())
	if err != nil {
		return err
	}
	if !b.(pytypes.Bool) {
		vm.frame.Lasti = target
	}
	return nil
}

// If TOS is true, sets the bytecode counter to target and leaves TOS
// on the stack. Otherwise (TOS is false), TOS is popped.
func do_JUMP_IF_TRUE_OR_POP(vm *Vm, target int32) error {
	b, err := pytypes.MakeBool(vm.TOP())
	if err != nil {
		return err
	}
	if b.(pytypes.Bool) {
		vm.frame.Lasti = target
	} else {
		vm.DROP()
	}
	return nil
}

// If TOS is false, sets the bytecode counter to target and leaves TOS
// on the stack. Otherwise (TOS is true), TOS is popped.
func do_JUMP_IF_FALSE_OR_POP(vm *Vm, target int32) error {
	b, err := pytypes.MakeBool(vm.TOP())
	if err != nil {
		return err
	}
	if !b.(pytypes.Bool) {
		vm.frame.Lasti = target
	} else {
		vm.DROP()
	}
	return nil
}

// Set bytecode counter to target.
func do_JUMP_ABSOLUTE(vm *Vm, target int32) error {
	vm.frame.Lasti = target
	return nil
}

// TOS is an iterator. Call its next( ) method. If this yields a new
// value, push it on the stack (leaving the iterator below it). If the
// iterator indicates it is exhausted the iterator is left on the stack and
// the bytecode counter is incremented by delta, so the matching END_FOR at
// the loop exit pops it. This is the CPython 3.12+ FOR_ITER/END_FOR pairing
// (3.15 adds POP_ITER after END_FOR for its virtual iterators; gpython's
// single iterator slot makes END_FOR the pop of the iterator itself).
func do_FOR_ITER(vm *Vm, delta int32) error {
	r, finished := pytypes.Next(vm.TOP())
	if finished != nil {
		vm.frame.Lasti += delta
	} else {
		vm.PUSH(r)
	}
	return nil
}

// Loads the global named co_names[namei] onto the stack.
//
// A PEP 810 LazyImport proxy found in globals or builtins is reified on the
// name load and replaces the proxy in that namespace, matching CPython
// 3.15's LOAD_GLOBAL/_PyEval_LoadGlobalStackRef.
func do_LOAD_GLOBAL(vm *Vm, namei int32) error {
	name := vm.frame.Code.Names[namei]
	if debugging {
		debugf("LOAD_GLOBAL %v\n", name)
	}
	if obj, ok := vm.frame.Globals.Get(name); ok {
		if lz, isLazy := obj.(*importbootstrap.LazyImport); isLazy {
			var err error
			obj, err = importbootstrap.ReifyLazyImport(vm.frame.Context, lz, name, vm.frame.Globals)
			if err != nil {
				return err
			}
		}
		vm.PUSH(obj)
		return nil
	}
	if obj, ok := vm.frame.Builtins.Get(name); ok {
		if lz, isLazy := obj.(*importbootstrap.LazyImport); isLazy {
			var err error
			obj, err = importbootstrap.ReifyLazyImport(vm.frame.Context, lz, name, vm.frame.Builtins)
			if err != nil {
				return err
			}
		}
		vm.PUSH(obj)
		return nil
	}
	return pytypes.ExceptionNewf(pytypes.NameError, nameErrorMsg, name)
}

// Pushes a block for a loop onto the block stack. The block spans
// from the current instruction with a size of delta bytes.
func do_SETUP_LOOP(vm *Vm, delta int32) error {
	vm.frame.PushBlock(pytypes.TryBlockSetupLoop, vm.frame.Lasti+delta, vm.STACK_LEVEL())
	return nil
}

// Pushes a try block from a try-except clause onto the block
// stack. delta points to the first except block.
func do_SETUP_EXCEPT(vm *Vm, delta int32) error {
	vm.frame.PushBlock(pytypes.TryBlockSetupExcept, vm.frame.Lasti+delta, vm.STACK_LEVEL())
	return nil
}

// Pushes a try block from a try-except clause onto the block
// stack. delta points to the finally block.
func do_SETUP_FINALLY(vm *Vm, delta int32) error {
	vm.frame.PushBlock(pytypes.TryBlockSetupFinally, vm.frame.Lasti+delta, vm.STACK_LEVEL())
	return nil
}

// Store a key and value pair in a dictionary. Pops the key and value
// while leaving the dictionary on the stack.
func do_STORE_MAP(vm *Vm, arg int32) error {
	key := vm.TOP()
	value := vm.SECOND()
	dictObj := vm.THIRD()
	vm.DROPN(2)
	dict, err := pytypes.DictCheckExact(dictObj)
	if err != nil {
		return err
	}
	_, err = dict.M__setitem__(key, value)
	return err
}

// Implement LOAD_FAST_AND_CLEAR: pushes the value of the local
// co_varnames[var_num] (or a nil placeholder when the local is unbound) and
// clears the slot. This is CPython 3.15.2's handler, where the value pushed
// may be NULL; gpython stores an unbound local as nil in Frame.LocalVars, so
// the nil placeholder is restored unchanged by the following STORE_FAST. The
// compiler uses it for the saved iteration locals of an inlined PEP 709
// comprehension (phase 23).
func do_LOAD_FAST_AND_CLEAR(vm *Vm, var_num int32) error {
	if vm == nil || vm.frame == nil || var_num < 0 || int(var_num) >= len(vm.frame.LocalVars) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "LOAD_FAST_AND_CLEAR: bad local variable index %d", var_num)
	}
	value := vm.frame.LocalVars[var_num]
	vm.frame.LocalVars[var_num] = nil
	vm.PUSH(value)
	return nil
}

// Pushes a reference to the local co_varnames[var_num] onto the stack.
func do_LOAD_FAST(vm *Vm, var_num int32) error {
	value := vm.frame.LocalVars[var_num]
	if value != nil {
		vm.PUSH(value)
	} else {
		varname := vm.frame.Code.Varnames[var_num]
		return pytypes.ExceptionNewf(pytypes.NameError, nameErrorMsg, varname)
		// FIXME ceval.c says this, but it python3.4 returns the above
		// return pytypes.ExceptionNewf(pytypes.UnboundLocalError, unboundLocalErrorMsg, varname)
	}
	return nil
}

// Stores TOS into the local co_varnames[var_num].
func do_STORE_FAST(vm *Vm, var_num int32) error {
	vm.frame.LocalVars[var_num] = vm.POP()
	return nil
}

// Deletes local co_varnames[var_num].
func do_DELETE_FAST(vm *Vm, var_num int32) error {
	if vm.frame.LocalVars[var_num] == nil {
		varname := vm.frame.Code.Varnames[var_num]
		return pytypes.ExceptionNewf(pytypes.NameError, nameErrorMsg, varname)
		// FIXME ceval.c says this return pytypes.ExceptionNewf(pytypes.UnboundLocalError, unboundLocalErrorMsg, varname)
	} else {
		vm.frame.LocalVars[var_num] = nil
	}
	return nil
}

// Name of slot for LOAD_CLOSURE / LOAD_DEREF / etc
//
// Returns name of variable and bool, true for free var, false for
// cell var
func _var_name(vm *Vm, i int32) (string, bool) {
	cellvars := vm.frame.Code.Cellvars
	if int(i) < len(cellvars) {
		return cellvars[i], false
	}
	return vm.frame.Code.Freevars[int(i)-len(cellvars)], true
}

// Pushes a reference to the cell contained in slot i of the cell and
// free variable storage. The name of the variable is co_cellvars[i]
// if i is less than the length of co_cellvars. Otherwise it is
// co_freevars[i - len(co_cellvars)].
func do_LOAD_CLOSURE(vm *Vm, i int32) error {
	vm.PUSH(vm.frame.CellAndFreeVars[i])
	return nil
}

// writes the correct errors for an unbound deref
func unboundDeref(vm *Vm, i int32) error {
	varname, free := _var_name(vm, i)
	if free {
		return pytypes.ExceptionNewf(pytypes.NameError, unboundFreeErrorMsg, varname)
	} else {
		return pytypes.ExceptionNewf(pytypes.UnboundLocalError, unboundLocalErrorMsg, varname)
	}
}

// Loads the cell contained in slot i of the cell and free variable
// storage. Pushes a reference to the object the cell contains on the
// stack.
func do_LOAD_DEREF(vm *Vm, i int32) error {
	res := vm.frame.CellAndFreeVars[i].(*pytypes.Cell).Get()
	if res == nil {
		return unboundDeref(vm, i)
	}
	vm.PUSH(res)
	return nil
}

// Much like LOAD_DEREF but first checks the locals dictionary before
// consulting the cell. This is used for loading free variables in
// class bodies.
func do_LOAD_CLASSDEREF(vm *Vm, i int32) error {
	name, _ := _var_name(vm, i)

	// Lookup in locals
	if obj, ok := vm.frame.Locals.Get(name); ok {
		vm.PUSH(obj)
	}
	// If that failed look at the cell
	res := vm.frame.CellAndFreeVars[i].(*pytypes.Cell).Get()
	if res == nil {
		return unboundDeref(vm, i)
	} else {
		vm.PUSH(res)
	}
	return nil
}

// Stores TOS into the cell contained in slot i of the cell and free
// variable storage.
func do_STORE_DEREF(vm *Vm, i int32) error {
	cell := vm.frame.CellAndFreeVars[i].(*pytypes.Cell)
	cell.Set(vm.POP())
	return nil
}

// Empties the cell contained in slot i of the cell and free variable
// storage. Used by the del statement.
func do_DELETE_DEREF(vm *Vm, i int32) error {
	cell := vm.frame.CellAndFreeVars[i].(*pytypes.Cell)
	if cell.Get() == nil {
		return unboundDeref(vm, i)
	}
	cell.Delete()
	return nil
}

// Logic for the raise statement
func (vm *Vm) raise(exc, cause pytypes.Object) error {
	if exc == nil {
		// raise (with no parameters == re-raise)
		if !vm.exc.IsSet() {
			return pytypes.ExceptionNewf(pytypes.RuntimeError, "No active exception to reraise")
		} else {
			// Resignal the exception
			vm.curexc = vm.exc
			// Signal the existing exception again
			vm.why = whyException

		}
	} else {
		// raise <instance>
		// raise <type>
		excException := pytypes.MakeException(exc)
		if debugging {
			debugf("raise: excException = %v\n", excException)
		}
		if cause != nil {
			excException.Cause = pytypes.MakeException(cause)
		}
		return excException
	}
	return nil
}

// Raises an exception. argc indicates the number of parameters to the
// raise statement, ranging from 0 to 3. The handler will find the
// traceback as TOS2, the parameter as TOS1, and the exception as TOS.
func do_RAISE_VARARGS(vm *Vm, argc int32) error {
	var cause, exc pytypes.Object
	switch argc {
	case 2:
		cause = vm.POP()
		fallthrough
	case 1:
		exc = vm.POP()
	case 0:
	default:
		panic("vm: Bad RAISE_VARARGS argc")
	}
	return vm.raise(exc, cause)
}

// Calls a function. The low byte of argc indicates the number of
// positional parameters, the high byte the number of keyword
// parameters. On the stack, the opcode finds the keyword parameters
// first. For each keyword argument, the value is on top of the
// key. Below the keyword parameters, the positional parameters are on
// the stack, with the right-most parameter on top. Below the
// parameters, the function object to call is on the stack. Pops all
// function arguments, and the function itself off the stack, and
// pushes the return value.
func do_CALL_FUNCTION(vm *Vm, argc int32) error {
	return vm.Call(argc, nil, pytypes.StringDict{})
}

// multipleKeywordValuesError formats the TypeError CPython raises when a
// keyword is supplied twice to one call.
//
// Deviation from CPython 3.15: CPython prefixes the message with the
// callable's qualname (for example "__main__.f()"); gpython's
// EvalGetFuncName returns the bare name (or the type name for other
// callables), matching the existing internal/vm/tests/functions.py expectation.
func multipleKeywordValuesError(fn pytypes.Object, key string) error {
	return pytypes.ExceptionNewf(pytypes.TypeError,
		"%s%s got multiple values for keyword argument '%s'",
		EvalGetFuncName(fn), EvalGetFuncDesc(fn), key)
}

// callFunctionAndPush calls fn with args and kwargs and pushes the result on
// the stack, leaving the exception unwinding to the VM loop.
func callFunctionAndPush(vm *Vm, fn pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) error {
	obj, err := callInternal(fn, args, kwargs, vm.frame)
	if err != nil {
		return err
	}
	vm.PUSH(obj)
	return nil
}

// callStackHas reports whether vm has a frame with at least n values on its
// stack. It lets an opcode called by a malformed bytecode or a unit test
// return a Python SystemError instead of panicking on a nil frame.
func callStackHas(vm *Vm, n int) bool {
	return vm != nil && vm.frame != nil && len(vm.frame.Stack) >= n
}

// do_CONVERT_VALUE implements CPython 3.15's f-string conversion opcode. The
// argument selects the conversion: 1 calls str() on TOS, 2 calls repr(), and
// 3 calls repr() and escapes non-ASCII characters like ascii(). The result is
// a str which replaces TOS.
//
// The TypeError texts for a __str__/__repr__ that returns a non-string match
// CPython 3.15 ("<type>.__str__() must return a str, not <type>"). An unknown
// argument is a SystemError like CPython's bad opcode argument check.
func do_CONVERT_VALUE(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "CONVERT_VALUE stack underflow")
	}
	obj := vm.TOP()
	var res pytypes.Object
	var err error
	switch arg {
	case 1:
		res, err = pytypes.Str(obj)
		if err == nil {
			if _, ok := res.(pytypes.String); !ok {
				return pytypes.ExceptionNewf(pytypes.TypeError, "%s.__str__() must return a str, not %s",
					obj.Type().Name, res.Type().Name)
			}
		}
	case 2:
		res, err = pytypes.Repr(obj)
		if err == nil {
			if _, ok := res.(pytypes.String); !ok {
				return pytypes.ExceptionNewf(pytypes.TypeError, "%s.__repr__() must return a str, not %s",
					obj.Type().Name, res.Type().Name)
			}
		}
	case 3:
		res, err = pytypes.Repr(obj)
		if err == nil {
			repr, ok := res.(pytypes.String)
			if !ok {
				return pytypes.ExceptionNewf(pytypes.TypeError, "%s.__repr__() must return a str, not %s",
					obj.Type().Name, res.Type().Name)
			}
			res = pytypes.String(pytypes.StringEscape(repr, true))
		}
	default:
		return pytypes.ExceptionNewf(pytypes.SystemError, "bad CONVERT_VALUE argument %d", arg)
	}
	if err != nil {
		return err
	}
	vm.SET_TOP(res)
	return nil
}

// do_FORMAT_SIMPLE implements CPython 3.15's argless FORMAT_SIMPLE: it replaces
// TOS with format(value, ""), which invokes __format__ for a value that
// defines it and falls back to str() for the builtin types.
func do_FORMAT_SIMPLE(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "FORMAT_SIMPLE stack underflow")
	}
	res, err := pyformat.Format(vm.TOP(), pytypes.String(""))
	if err != nil {
		return err
	}
	vm.SET_TOP(res)
	return nil
}

// do_FORMAT_WITH_SPEC implements CPython 3.15's argless FORMAT_WITH_SPEC: the
// format spec is on TOS and the value below it, and both are replaced by
// format(value, spec). A non-str spec raises the same TypeError as the
// format() builtin.
func do_FORMAT_WITH_SPEC(vm *Vm, arg int32) error {
	if !callStackHas(vm, 2) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "FORMAT_WITH_SPEC stack underflow")
	}
	spec := vm.POP()
	res, err := pyformat.Format(vm.TOP(), spec)
	if err != nil {
		return err
	}
	vm.SET_TOP(res)
	return nil
}

// do_BUILD_STRING implements CPython 3.15's BUILD_STRING: it pops oparg
// values and pushes their concatenation. CPython's bytecode builder feeds it
// only str values; a non-str raises CPython's str.join item TypeError.
func do_BUILD_STRING(vm *Vm, count int32) error {
	if count < 0 || !callStackHas(vm, int(count)) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "BUILD_STRING stack underflow")
	}
	if count == 0 {
		vm.PUSH(pytypes.String(""))
		return nil
	}
	start := len(vm.frame.Stack) - int(count)
	var b strings.Builder
	for i := start; i < len(vm.frame.Stack); i++ {
		s, ok := vm.frame.Stack[i].(pytypes.String)
		if !ok {
			return pytypes.ExceptionNewf(pytypes.TypeError,
				"sequence item %d: expected str instance, %s found",
				i-start, vm.frame.Stack[i].Type().Name)
		}
		b.WriteString(string(s))
	}
	vm.DROPN(int(count))
	vm.PUSH(pytypes.String(b.String()))
	return nil
}

// do_CALL_FUNCTION_EX implements PEP 448's general call opcode. It is
// argless: the stack holds the callable, the positional-argument tuple and
// the keyword-argument mapping (a StringDict built by the compiler with
// DICT_MERGE), in that order. It pops all three and pushes the result.
//
// The positional tuple is accepted as a tuple or a list; the compiler always
// pushes a tuple (LIST_TO_TUPLE converts the list built for * unpacking).
// Since **d was already checked by DICT_MERGE, the mapping is a StringDict;
// a non-dict here is an internal SystemError.
func do_CALL_FUNCTION_EX(vm *Vm, arg int32) error {
	if !callStackHas(vm, 3) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "CALL_FUNCTION_EX stack underflow")
	}
	kwargsObj := vm.POP()
	argsObj := vm.POP()
	fn := vm.POP()
	var args pytypes.Tuple
	switch a := argsObj.(type) {
	case pytypes.Tuple:
		args = a
	case *pytypes.List:
		args = pytypes.Tuple(append([]pytypes.Object(nil), a.Items...))
	default:
		return pytypes.ExceptionNewf(pytypes.SystemError, "CALL_FUNCTION_EX positional arguments must be a tuple")
	}
	var kwargs pytypes.StringDict
	switch k := kwargsObj.(type) {
	case pytypes.StringDict:
		kwargs = k
	case pytypes.NoneType:
		kwargs = pytypes.StringDict{}
	default:
		return pytypes.ExceptionNewf(pytypes.SystemError, "CALL_FUNCTION_EX keyword arguments must be a dict")
	}
	return callFunctionAndPush(vm, fn, args, kwargs)
}

// do_CALL_KW implements CPython 3.15's keyword-call opcode. Its argument is
// the total number of values on the stack (positional followed by keyword).
// TOS is the tuple of keyword names, below it are the keyword values (in
// name order) and below them the positional values, with the callable below
// all the values. It pops all of them and pushes the result.
//
// Deviation from CPython 3.15: CPython's CALL_KW shares CALL's machinery and
// computes the positional count as argc minus the names-tuple length in the
// same way; gpython has no PUSH_NULL slot, so the callable sits immediately
// below the values.
func do_CALL_KW(vm *Vm, argc int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "CALL_KW stack underflow")
	}
	namesObj := vm.POP()
	names, ok := namesObj.(pytypes.Tuple)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.SystemError, "CALL_KW keyword names must be a tuple")
	}
	nkw := len(names)
	npos := int(argc) - nkw
	if npos < 0 {
		return pytypes.ExceptionNewf(pytypes.SystemError, "CALL_KW argument count is smaller than the keyword count")
	}
	total := npos + nkw
	if len(vm.frame.Stack) < total+1 {
		return pytypes.ExceptionNewf(pytypes.SystemError, "CALL_KW stack underflow")
	}
	start := len(vm.frame.Stack) - total - 1
	fn := vm.frame.Stack[start]
	args := pytypes.Tuple(append([]pytypes.Object(nil), vm.frame.Stack[start+1:start+1+npos]...))
	kwargs := pytypes.NewStringDict()
	for i, nameObj := range names {
		name, ok := nameObj.(pytypes.String)
		if !ok {
			return pytypes.ExceptionNewf(pytypes.SystemError, "CALL_KW keyword name is not a string")
		}
		key := string(name)
		if _, found := kwargs.Get(key); found {
			return multipleKeywordValuesError(fn, key)
		}
		kwargs.Set(key, vm.frame.Stack[start+1+npos+i])
	}
	vm.frame.Stack = vm.frame.Stack[:start]
	return callFunctionAndPush(vm, fn, args, kwargs)
}

// do_LIST_EXTEND extends the list at stack position i with the iterable on
// TOS (PEP 448). The iterable is popped and the list remains on the stack.
//
// CPython 3.15's error for a non-iterable value after * is "Value after *
// must be an iterable, not <type>"; an error raised while iterating an
// otherwise valid iterable (for example by a generator) is propagated.
func do_LIST_EXTEND(vm *Vm, i int32) error {
	if i < 1 || !callStackHas(vm, int(i)+1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "LIST_EXTEND stack underflow")
	}
	source := vm.POP()
	target, ok := vm.PEEK(int(i)).(*pytypes.List)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.SystemError, "LIST_EXTEND target is not a list")
	}
	iterator, err := pytypes.Iter(source)
	if err != nil {
		if pytypes.IsException(pytypes.TypeError, err) {
			return pytypes.ExceptionNewf(pytypes.TypeError, "Value after * must be an iterable, not %s", source.Type().Name)
		}
		return err
	}
	for {
		item, err := pytypes.Next(iterator)
		if err == pytypes.StopIteration || pytypes.IsException(pytypes.StopIteration, err) {
			break
		}
		if err != nil {
			return err
		}
		target.Append(item)
	}
	return nil
}

// do_LIST_TO_TUPLE converts the list on TOS into a tuple in place. CPython
// 3.15 folds this into CALL_INTRINSIC_1(INTRINSIC_LIST_TO_TUPLE); gpython
// keeps the standalone opcode (see internal/vm/opcodes.go) and uses it for a PEP 448
// tuple or * app positional argument.
func do_LIST_TO_TUPLE(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "LIST_TO_TUPLE stack underflow")
	}
	list, ok := vm.TOP().(*pytypes.List)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.SystemError, "LIST_TO_TUPLE expects a list")
	}
	tuple := make(pytypes.Tuple, len(list.Items))
	copy(tuple, list.Items)
	vm.SET_TOP(tuple)
	return nil
}

// do_SET_UPDATE adds every item of the iterable on TOS to the set at stack
// position i (PEP 448 set display). The iterable is popped and the set
// remains on the stack. A non-iterable reports CPython 3.15's "'<type>'
// object is not iterable" from pytypes.Iter without the "Value after *" wording
// that LIST_EXTEND uses.
func do_SET_UPDATE(vm *Vm, i int32) error {
	if i < 1 || !callStackHas(vm, int(i)+1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "SET_UPDATE stack underflow")
	}
	source := vm.POP()
	target, ok := vm.PEEK(int(i)).(*pytypes.Set)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.SystemError, "SET_UPDATE target is not a set")
	}
	return pytypes.Iterate(source, func(item pytypes.Object) bool {
		target.Add(item)
		return false
	})
}

// mergeKeywordItem sets one key in target. In call mode (display false) an
// existing key raises TypeError "got multiple values for keyword argument";
// in display mode (DICT_UPDATE) it overwrites the earlier value as CPython
// 3.15 does.
func (vm *Vm) mergeKeywordItem(target pytypes.StringDict, key string, value pytypes.Object, display bool, callable pytypes.Object) error {
	if !display {
		if _, found := target.Get(key); found {
			return multipleKeywordValuesError(callable, key)
		}
	}
	target.Set(key, value)
	return nil
}

// mergeMappingInto merges src into target following CPython 3.15's mapping
// protocol for ** unpacking. A StringDict is copied directly; any other
// object must have a keys() method whose result is iterable, and each value
// is fetched with __getitem__. display selects DICT_UPDATE (dict display,
// overwrite duplicates, "'<type>' object is not a mapping") rather than
// DICT_MERGE (call keywords, duplicate keys raise TypeError, "Value after **
// must be a mapping, not <type>").
//
// Deviation from CPython 3.15: Python dict keys may be any hashable object,
// but gpython's StringDict stores string keys only. In call mode a non-string
// keyword raises "keywords must be strings" as CPython does; in display mode
// CPython would store the non-string key, and gpython raises
// "cannot convert dictionary key of type '<type>' to a string key" (the same
// limitation recorded at dictStringKey in internal/pytypes/dict.go).
func (vm *Vm) mergeMappingInto(target pytypes.StringDict, src pytypes.Object, display bool, callable pytypes.Object) error {
	if other, ok := src.(pytypes.StringDict); ok {
		for _, item := range other.Items() {
			if err := vm.mergeKeywordItem(target, item.Key, item.Value, display, callable); err != nil {
				return err
			}
		}
		return nil
	}
	keysFn, err := pytypes.GetAttrString(src, "keys")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			if display {
				return pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object is not a mapping", src.Type().Name)
			}
			return pytypes.ExceptionNewf(pytypes.TypeError, "Value after ** must be a mapping, not %s", src.Type().Name)
		}
		return err
	}
	keysObj, err := callInternal(keysFn, pytypes.Tuple{}, pytypes.StringDict{}, vm.frame)
	if err != nil {
		return err
	}
	iterator, err := pytypes.Iter(keysObj)
	if err != nil {
		if pytypes.IsException(pytypes.TypeError, err) {
			return pytypes.ExceptionNewf(pytypes.TypeError, "%s.keys() must return an iterable, not %s", src.Type().Name, keysObj.Type().Name)
		}
		return err
	}
	for {
		key, err := pytypes.Next(iterator)
		if err == pytypes.StopIteration || pytypes.IsException(pytypes.StopIteration, err) {
			break
		}
		if err != nil {
			return err
		}
		strKey, ok := key.(pytypes.String)
		if !ok {
			if display {
				return pytypes.ExceptionNewf(pytypes.TypeError, "cannot convert dictionary key of type '%s' to a string key", key.Type().Name)
			}
			return pytypes.ExceptionNewf(pytypes.TypeError, "keywords must be strings")
		}
		value, err := pytypes.GetItem(src, key)
		if err != nil {
			return err
		}
		if err := vm.mergeKeywordItem(target, string(strKey), value, display, callable); err != nil {
			return err
		}
	}
	return nil
}

// do_DICT_UPDATE implements the dict display's ** unpacking (PEP 448): TOS
// is a mapping merged into the dict at stack position i. TOS is popped and
// the target dict remains on the stack; later keys overwrite earlier ones.
func do_DICT_UPDATE(vm *Vm, i int32) error {
	if i < 1 || !callStackHas(vm, int(i)+1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "DICT_UPDATE stack underflow")
	}
	source := vm.POP()
	targetObj := vm.PEEK(int(i))
	target, ok := targetObj.(pytypes.StringDict)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.SystemError, "DICT_UPDATE target is not a dict")
	}
	return vm.mergeMappingInto(target, source, true, nil)
}

// do_DICT_MERGE implements the call keyword's ** unpacking (PEP 448): TOS is
// a mapping merged into the keyword dict at stack position i, and a key
// already present raises TypeError "got multiple values for keyword
// argument". The stack layout is [callable, positional-args-tuple, target,
// source], so the callable used in that error is at PEEK(i+3) before the
// source is popped. TOS is popped and the target dict remains on the stack.
func do_DICT_MERGE(vm *Vm, i int32) error {
	if i < 1 || !callStackHas(vm, int(i)+3) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "DICT_MERGE stack underflow")
	}
	callable := vm.PEEK(int(i) + 3)
	source := vm.POP()
	targetObj := vm.PEEK(int(i))
	target, ok := targetObj.(pytypes.StringDict)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.SystemError, "DICT_MERGE target is not a dict")
	}
	return vm.mergeMappingInto(target, source, false, callable)
}

// Implementation for MAKE_FUNCTION and MAKE_CLOSURE
func _make_function(vm *Vm, argc int32, opcode OpCode) {
	posdefaults := argc & 0xff
	kwdefaults := (argc >> 8) & 0xff
	num_annotations := (argc >> 16) & 0x7fff
	qualname := vm.POP()
	code := vm.POP()
	function := pytypes.NewFunction(vm.context, code.(*pytypes.Code), vm.frame.Globals, string(qualname.(pytypes.String)))

	if opcode == MAKE_CLOSURE {
		function.Closure = vm.POP().(pytypes.Tuple)
	}

	if num_annotations > 0 {
		names := vm.POP().(pytypes.Tuple) // names of args with annotations
		anns := pytypes.NewStringDict()
		name_ix := int32(len(names))
		if num_annotations != name_ix+1 {
			panic("vm: num_annotations wrong - corrupt bytecode?")
		}
		// The compiler pushes annotation values in source order (positional-
		// only, positional-or-keyword, *args, keyword-only, **kwargs, then
		// return) with the name tuple on top, so popping walks the names
		// backwards. Collect the pairs first and insert them in the names
		// tuple's order: CPython 3.15's function __annotations__ dict is in
		// parameter order, and gpython's StringDict preserves insertion
		// order. Inserting while popping would reverse every function's
		// annotations (found by the phase 21 probe: def f(a: int, b: str) ->
		// bool had keys ['return', 'b', 'a'] instead of ['a', 'b', 'return']).
		pairs := make([]pytypes.DictItem, name_ix)
		for name_ix > 0 {
			name_ix--
			name := names[name_ix]
			value := vm.POP()
			pairs[name_ix] = pytypes.DictItem{Key: string(name.(pytypes.String)), Value: value}
		}
		for _, pair := range pairs {
			anns.Set(pair.Key, pair.Value)
		}
		function.Annotations = anns
	}

	if kwdefaults > 0 {
		defs := pytypes.NewStringDict()
		for kwdefaults--; kwdefaults >= 0; kwdefaults-- {
			v := vm.POP()   // default value
			key := vm.POP() // kw only arg name
			defs.Set(string(key.(pytypes.String)), v)
		}
		function.KwDefaults = defs
	}

	if posdefaults > 0 {
		defs := make(pytypes.Tuple, posdefaults)
		for posdefaults--; posdefaults >= 0; posdefaults-- {
			defs[posdefaults] = vm.POP()
		}
		function.Defaults = defs
	}

	vm.PUSH(function)
}

// Pushes a new function object on the stack. TOS is the code
// associated with the function. The function object is defined to
// have argc default parameters, which are found below TOS.
//
// FIXME these docs are slightly wrong.
func do_MAKE_FUNCTION(vm *Vm, argc int32) error {
	_make_function(vm, argc, MAKE_FUNCTION)
	return nil
}

// Creates a new function object, sets its func_closure slot, and
// pushes it on the stack. TOS is the code associated with the
// function, TOS1 the tuple containing cells for the closure’s free
// variables. The function also has argc default parameters, which are
// found below the cells.
func do_MAKE_CLOSURE(vm *Vm, argc int32) error {
	_make_function(vm, argc, MAKE_CLOSURE)
	return nil
}

// Pushes a slice object on the stack. argc must be 2 or 3. If it is
// 2, slice(TOS1, TOS) is pushed; if it is 3, slice(TOS2, TOS1, TOS)
// is pushed. See the slice( ) built-in function for more information.
func do_BUILD_SLICE(vm *Vm, argc int32) error {
	var step pytypes.Object
	switch argc {
	case 2:
		step = pytypes.None
	case 3:
		step = vm.POP()
	default:
		panic("vm: Bad value for argc in BUILD_SLICE")
	}
	stop := vm.POP()
	start := vm.TOP()
	x := pytypes.NewSlice(start, stop, step)
	vm.SET_TOP(x)
	return nil
}

// Prefixes any opcode which has an argument too big to fit into the
// default two bytes. ext holds two additional bytes which, taken
// together with the subsequent opcode’s argument, comprise a
// four-byte argument, ext being the two most-significant bytes.
func do_EXTENDED_ARG(vm *Vm, ext int32) error {
	vm.ext = ext
	vm.extended = true
	return nil
}

// Calls a function. argc is interpreted as in CALL_FUNCTION. The top
// element on the stack contains the variable argument list, followed
// by keyword and positional arguments.
func do_CALL_FUNCTION_VAR(vm *Vm, argc int32) error {
	args := vm.POP()
	return vm.Call(argc, args, pytypes.StringDict{})
}

// Calls a function. argc is interpreted as in CALL_FUNCTION. The top
// element on the stack contains the keyword arguments dictionary,
// followed by explicit keyword and positional arguments.
func do_CALL_FUNCTION_KW(vm *Vm, argc int32) error {
	kwargs := vm.POP()
	return vm.Call(argc, nil, kwargs)
}

// Calls a function. argc is interpreted as in CALL_FUNCTION. The top
// element on the stack contains the keyword arguments dictionary,
// followed by the variable-arguments tuple, followed by explicit
// keyword and positional arguments.
func do_CALL_FUNCTION_VAR_KW(vm *Vm, argc int32) error {
	kwargs := vm.POP()
	args := vm.POP()
	return vm.Call(argc, args, kwargs)
}

// EvalGetFuncName returns the name of the function object passed in
func EvalGetFuncName(fn pytypes.Object) string {
	switch x := fn.(type) {
	case *pytypes.Method:
		return x.Name
	case *pytypes.Function:
		return x.Name
	default:
		return fn.Type().Name
	}
}

// EvalGetFuncDesc returns a description of the arguments for the
// function object
func EvalGetFuncDesc(fn pytypes.Object) string {
	switch fn.(type) {
	case *pytypes.Method:
		return "()"
	case *pytypes.Function:
		return "()"
	default:
		return " object"
	}
}

// As pytypes.Call but takes an interpreter Frame object
//
// Used to implement some interpreter magic like locals(), globals() etc
func callInternal(fn pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict, f *pytypes.Frame) (pytypes.Object, error) {
	if method, ok := fn.(*pytypes.Method); ok {
		switch x := method.Internal(); x {
		case pytypes.InternalMethodNone:
		case pytypes.InternalMethodGlobals:
			return f.Globals, nil
		case pytypes.InternalMethodLocals:
			// PEP 667: optimized scopes get an independent snapshot; module
			// and class scopes get their live namespace dictionary.
			return f.BuiltinLocals(), nil
		case pytypes.InternalMethodImport:
			return importbootstrap.BuiltinImport(f.Context, nil, args, kwargs, f.Globals)
		case pytypes.InternalMethodEval:
			return builtinEval(f.Context, args, kwargs, f.BuiltinLocals(), f.Globals, f.Builtins)
		case pytypes.InternalMethodExec:
			return builtinExec(f.Context, args, kwargs, f.BuiltinLocals(), f.Globals, f.Builtins)
		case pytypes.InternalMethodVars:
			if kwargs.Len() > 0 {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "vars() takes no keyword arguments")
			}
			switch len(args) {
			case 0:
				return f.BuiltinLocals(), nil
			case 1:
				attr, err := pytypes.GetAttrString(args[0], "__dict__")
				if err != nil {
					return nil, err
				}
				return attr, nil
			default:
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "vars() takes at most 1 argument (%d given)", len(args))
			}
		case pytypes.InternalMethodDir:
			if kwargs.Len() > 0 {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "dir() takes no keyword arguments")
			}
			switch len(args) {
			case 0:
				names := f.BuiltinLocals().Keys()
				sort.Strings(names)
				return pytypes.NewListFromStrings(names), nil
			case 1:
				return pyintrospect.Dir(args[0])
			default:
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "dir expected at most 1 argument, got %d", len(args))
			}
		default:
			return nil, pytypes.ExceptionNewf(pytypes.SystemError, "Internal method %v not found", x)
		}
	}
	return pytypes.CallWithGlobals(fn, args, kwargs, f.Globals)
}

// Implements a function call - see CALL_FUNCTION for a description of
// how the arguments are arranged.
//
// # Optionally pass in args and kwargs
//
// The result is put on the stack
func (vm *Vm) Call(argc int32, starArgs pytypes.Object, starKwargs pytypes.Object) error {
	// if debugging { debugf("Stack: %v\n", vm.frame.Stack) }
	// if debugging { debugf("Locals: %v\n", vm.frame.Locals) }
	// if debugging { debugf("Globals: %v\n", vm.frame.Globals) }

	// Get the arguments off the stack
	nargs := int(argc & 0xFF)
	nkwargs := int((argc >> 8) & 0xFF)
	p, q := len(vm.frame.Stack)-2*nkwargs, len(vm.frame.Stack)
	kwargsTuple := vm.frame.Stack[p:q]
	p, q = p-nargs, p
	args := pytypes.Tuple(vm.frame.Stack[p:q])
	p, q = p-1, p
	fn := vm.frame.Stack[p]
	// Drop everything off the stack
	vm.frame.Stack = vm.frame.Stack[:p]

	const multipleValues = "%s%s got multiple values for keyword argument '%s'"

	// if debugging { debugf("Call %T %v with args = %v, kwargsTuple = %v\n", fnObj, fnObj, args, kwargsTuple) }
	var kwargs pytypes.StringDict
	if len(kwargsTuple) > 0 {
		// Convert kwargsTuple into dictionary
		if len(kwargsTuple)%2 != 0 {
			panic("vm: Odd length kwargsTuple")
		}
		kwargs = pytypes.NewStringDict()
		for i := 0; i < len(kwargsTuple); i += 2 {
			kPy, ok := kwargsTuple[i].(pytypes.String)
			if !ok {
				return pytypes.ExceptionNewf(pytypes.TypeError, "keywords must be strings")
			}
			k := string(kPy)
			v := kwargsTuple[i+1]
			if _, ok := kwargs.Get(k); ok {
				return pytypes.ExceptionNewf(pytypes.TypeError, multipleValues, EvalGetFuncName(fn), EvalGetFuncDesc(fn), k)
			}
			kwargs.Set(k, v)
		}
	}

	// Update with starKwargs if any
	if starKwargs != nil {
		if kwargs.IsZero() {
			kwargs = pytypes.NewStringDict()
		}
		// FIXME should be some sort of dictionary iterator...
		starKwargsDict, ok := starKwargs.(pytypes.StringDict)
		if !ok {
			return pytypes.ExceptionNewf(pytypes.SystemError, "FIXME can't use %T as **kwargs", starKwargs)
		}
		for _, kwItem := range starKwargsDict.Items() {
			k, v := kwItem.Key, kwItem.Value
			if _, ok := kwargs.Get(k); ok {
				return pytypes.ExceptionNewf(pytypes.TypeError, multipleValues, EvalGetFuncName(fn), EvalGetFuncDesc(fn), k)
			}
			kwargs.Set(k, v)
		}
	}

	// Update with starArgs if any
	if starArgs != nil {
		// Copy the args off the stack if there are any
		args = append([]pytypes.Object(nil), args...)
		err := pytypes.Iterate(starArgs, func(item pytypes.Object) bool {
			args = append(args, item)
			return false
		})
		if err != nil {
			return err
		}
	}

	// log.Printf("%s(args=%#v, kwargs=%#v)", EvalGetFuncName(fn), args, kwargs)
	// Call the function pushing the return on the stack
	obj, err := callInternal(fn, args, kwargs, vm.frame)
	if err != nil {
		return err
	}
	vm.PUSH(obj)
	return nil
}

// Unwinds the stack for a block
func (vm *Vm) UnwindBlock(frame *pytypes.Frame, block *pytypes.TryBlock) {
	if vm.STACK_LEVEL() > block.Level {
		frame.Stack = frame.Stack[:block.Level]
	}
}

// Unwinds the stack in the presence of an exception
func (vm *Vm) UnwindExceptHandler(frame *pytypes.Frame, block *pytypes.TryBlock) {
	if debugging {
		debugf("** UnwindExceptHandler stack depth %v\n", vm.STACK_LEVEL())
	}
	if vm.STACK_LEVEL() < block.Level+3 {
		panic("vm: Couldn't find traceback on stack")
	} else {
		frame.Stack = frame.Stack[:block.Level+3]
	}
	if debugging {
		debugf("** UnwindExceptHandler stack depth now %v\n", vm.STACK_LEVEL())
	}
	vm.exc.Type, _ = vm.POP().(*pytypes.Type)
	vm.exc.Value = vm.POP()
	vm.exc.Traceback, _ = vm.POP().(*pytypes.Traceback)
	if debugging {
		debugf("** UnwindExceptHandler exc = (type: %v, value: %v, traceback: %v)\n", vm.exc.Type, vm.exc.Value, vm.exc.Traceback)
	}
}

// unwindBlocks unwinds the frame's block stack for the pending why status.
// It is shared by the main loop and the start-of-frame PendingException path.
func (vm *Vm) unwindBlocks(frame *pytypes.Frame) {
	for vm.why != whyNot && frame.Block != nil {
		// Peek at the current block.
		b := frame.Block
		if debugging {
			debugf("*** Unwinding %#v vm %#v\n", b, vm)
		}

		if b.Type == pytypes.TryBlockSetupLoop && vm.why == whyContinue {
			vm.why = whyNot
			dest := vm.retval.(pytypes.Int)
			frame.Lasti = int32(dest)
			return
		}

		// Now we have to pop the block.
		frame.PopBlock()

		if b.Type == pytypes.TryBlockExceptHandler {
			if debugging {
				debugf("*** EXCEPT_HANDLER\n")
			}
			vm.UnwindExceptHandler(frame, b)
			continue
		}
		vm.UnwindBlock(frame, b)
		if b.Type == pytypes.TryBlockSetupLoop && vm.why == whyBreak {
			if debugging {
				debugf("*** Loop\n")
			}
			vm.why = whyNot
			frame.Lasti = b.Handler
			return
		}
		if vm.why == whyException && (b.Type == pytypes.TryBlockSetupExcept || b.Type == pytypes.TryBlockSetupFinally) {
			if debugging {
				debugf("*** Exception\n")
			}
			handler := b.Handler
			// This invalidates b
			frame.PushBlock(pytypes.TryBlockExceptHandler, -1, vm.STACK_LEVEL())
			vm.PUSH(vm.exc.Traceback)
			vm.PUSH(vm.exc.Value)
			if vm.exc.Type == nil {
				vm.PUSH(pytypes.None)
			} else {
				vm.PUSH(vm.exc.Type) // can be nil
			}
			// FIXME PyErr_Fetch(&exc, &val, &tb)
			exc := vm.curexc.Type
			val := vm.curexc.Value
			tb := vm.curexc.Traceback
			vm.curexc.Type = nil
			vm.curexc.Value = nil
			vm.curexc.Traceback = nil
			// Make the raw exception data
			// available to the handler,
			// so a program can emulate the
			// Python main loop.
			// FIXME PyErr_NormalizeException(exc, &val, &tb)
			// FIXME PyException_SetTraceback(val, tb)
			vm.exc.Type = exc
			vm.exc.Value = val
			vm.exc.Traceback = tb
			// Attach the traceback to the exception value so Python code can
			// walk __traceback__ (CPython's PyException_SetTraceback FIXME
			// above). The phase 23 comprehension test uses it to assert that
			// an inlined comprehension contributes no frame.
			if excVal, ok := val.(*pytypes.Exception); ok {
				if tb == nil {
					excVal.Traceback = pytypes.None
				} else {
					excVal.Traceback = tb
				}
			}
			vm.PUSH(tb)
			vm.PUSH(val)
			if exc == nil {
				vm.PUSH(pytypes.None)
			} else {
				vm.PUSH(exc)
			}
			vm.why = whyNot
			frame.Lasti = handler
			return
		}
		if b.Type == pytypes.TryBlockSetupFinally {
			if vm.why == whyReturn || vm.why == whyContinue {
				vm.PUSH(vm.retval)
			}
			vm.PUSH(pytypes.Int(vm.why))
			vm.why = whyNot
			frame.Lasti = b.Handler
			return
		}
	}
}

// Run the virtual machine on a Frame object
//
// FIXME figure out how we are going to signal exceptions!
//
// Returns an Object and an error.  The error will be a pytypes.ExceptionInfo
//
// This is the equivalent of PyEval_EvalFrame
func RunFrame(frame *pytypes.Frame) (res pytypes.Object, err error) {
	var vm = Vm{
		frame:   frame,
		context: frame.Context,
	}

	// FIXME need to do this to save the old exeption when we
	// yield from a generator.  Should save it in the Frame though
	// (see slots in the frame)

	// FIXME make a test for this!

	// FIXME
	// if (co->co_flags & CO_GENERATOR) {
	//     if (!throwflag && f->f_exc_type != NULL && f->f_exc_type != Py_None) {
	//         /* We were in an except handler when we left,
	//            restore the exception state which was put aside
	//            (see YIELD_VALUE). */
	//         swap_exc_state(tstate, f);
	//     }
	//     else
	//         save_exc_state(tstate, f);
	// }

	if frame.PendingException != nil {
		pending := frame.PendingException
		frame.PendingException = nil
		switch p := pending.(type) {
		case *pytypes.Exception:
			vm.curexc.Type = p.Type()
			vm.curexc.Value = p
			vm.curexc.Traceback = nil
			vm.AddTraceback(&vm.curexc)
			vm.why = whyException
		case pytypes.ExceptionInfo:
			vm.curexc = p
			vm.AddTraceback(&vm.curexc)
			vm.why = whyException
		default:
			vm.SetException(pytypes.MakeException(pending))
		}
		vm.unwindBlocks(frame)
	}

	var opcode OpCode
	var arg int32
	opcodes := frame.Code.Code
	for {
		if vm.why == whyNot {
			if int(frame.Lasti) >= len(opcodes) {
				return nil, pytypes.ExceptionNewf(pytypes.SystemError, "vm: instruction out of range - code most likely finished already")
			}
			if debugging {
				debugf("* %4d:", frame.Lasti)
			}
			opcode = OpCode(opcodes[frame.Lasti])
			frame.Lasti++
			if opcode.HAS_ARG() {
				arg = int32(opcodes[frame.Lasti])
				frame.Lasti++
				arg += int32(opcodes[frame.Lasti]) << 8
				frame.Lasti++
				if vm.extended {
					arg += vm.ext << 16
				}
				if debugging {
					debugf(" %v(%d)\n", opcode, arg)
				}
			} else {
				if debugging {
					debugf(" %v\n", opcode)
				}
			}
			vm.extended = false
			err = jumpTable[opcode](&vm, arg)
			if err != nil {
				// FIXME shouldn't be doing this - just use err?
				if errExcInfo, ok := err.(pytypes.ExceptionInfo); ok {
					vm.curexc = errExcInfo
					vm.AddTraceback(&vm.curexc)
					vm.why = whyException
				} else {
					vm.SetException(pytypes.MakeException(err))
				}
			}
			if debugging {
				debugf("* Stack = %#v\n", frame.Stack)
				// if len(frame.Stack) > 0 {
				// 	if t, ok := vm.TOP().(*pytypes.Type); ok {
				// 		if debugging { debugf(" * TOP = %#v\n", t) }
				// 	}
				// }
			}
			if vm.why == whyYield {
				goto fast_yield
			}
		}

		// Something exceptional has happened - unwind the block stack
		// and find out what
		if vm.why != whyNot {
			vm.unwindBlocks(frame)
		}
		if vm.why == whyNot {
			continue
		}
		break
	}
	if debugging {
		debugf("EXIT with %v\n", vm.why)
	}
	if vm.why != whyReturn {
		vm.retval = nil
	}
	if vm.retval == nil && !vm.curexc.IsSet() {
		panic("vm: no result or exception")
	}
	if vm.retval != nil && vm.curexc.IsSet() {
		panic("vm: result and exception")
	}

fast_yield:
	// FIXME
	// if (co->co_flags & CO_GENERATOR) {
	//     /* The purpose of this block is to put aside the generator's exception
	//        state and restore that of the calling frame. If the current
	//        exception state is from the caller, we clear the exception values
	//        on the generator frame, so they are not swapped back in latter. The
	//        origin of the current exception state is determined by checking for
	//        except handler blocks, which we must be in iff a new exception
	//        state came into existence in this frame. (An uncaught exception
	//        would have why == WHY_EXCEPTION, and we wouldn't be here). */
	//     int i;
	//     for (i = 0; i < f->f_iblock; i++)
	//         if (f->f_blockstack[i].b_type == EXCEPT_HANDLER)
	//             break;
	//     if (i == f->f_iblock)
	//         /* We did not create this exception. */
	//         restore_and_clear_exc_state(tstate, f);
	//     else
	//         swap_exc_state(tstate, f);
	// }

	if vm.curexc.IsSet() {
		return vm.retval, vm.curexc
	}
	return vm.retval, nil
}

// Chooses trueString if flag is true, falseString otherwise
func chooseString(flag bool, trueString, falseString string) string {
	if flag {
		return trueString
	}
	return falseString
}

// Returns a plural suffix "s" or ""
func pluralSuffix(plural bool) string {
	if plural {
		return "s"
	}
	return ""
}

// isPosonlyParam reports whether name is one of the positional-only
// parameters of co, that is, one of the first Posonlyargcount entries of
// Varnames. It backs the PEP 570 error when such a name is passed as a
// keyword without a **kwargs parameter to absorb it.
func isPosonlyParam(co *pytypes.Code, name string) bool {
	for i := int32(0); i < co.Posonlyargcount && int(i) < len(co.Varnames); i++ {
		if co.Varnames[i] == name {
			return true
		}
	}
	return false
}

// Format and error for missing arguments
func formatMissing(kind string, co *pytypes.Code, names []string) error {
	var name_str string
	/* Deal with the joys of natural language. */
	switch len(names) {
	case 0:
		panic("vm: format_missing: no names")
	case 1:
		name_str = "'" + names[0] + "'"
	case 2:
		name_str = fmt.Sprintf("'%s' and '%s'", names[len(names)-2], names[len(names)-1])
	default:
		tail := fmt.Sprintf(", '%s', and '%s'", names[len(names)-2], names[len(names)-1])
		// Stitch everything up into a nice comma-separated list.
		name_str = "'" + strings.Join(names[:len(names)-2], "', '") + "'" + tail
	}
	return pytypes.ExceptionNewf(pytypes.TypeError,
		"%s() missing %d required %s argument%s: %s",
		co.Name,
		len(names),
		kind,
		pluralSuffix(len(names) != 1),
		name_str)
}

// Format an error for missing arguments
func missingArguments(co *pytypes.Code, missing, defcount int, fastlocals []pytypes.Object) error {
	positional := defcount != -1
	kind := chooseString(positional, "positional", "keyword-only")
	var missing_names []string

	/* Compute the names of the arguments that are missing. */
	var start, end int
	if positional {
		start = 0
		end = int(co.Argcount) - defcount
	} else {
		start = int(co.Argcount)
		end = start + int(co.Kwonlyargcount)
	}
	for i := start; i < end; i++ {
		if fastlocals[i] == nil {
			name := co.Varnames[i]
			missing_names = append(missing_names, name)
		}
	}
	return formatMissing(kind, co, missing_names)
}

// Format an error for too many positional arguments
func tooManyPositional(co *pytypes.Code, given, defcount int, fastlocals []pytypes.Object) error {
	kwonly_given := 0

	//assert((co.Flags & CO_VARARGS) == 0)
	/* Count missing keyword-only args. */
	for i := co.Argcount; i < co.Argcount+co.Kwonlyargcount; i++ {
		if fastlocals[i] != nil {
			kwonly_given++
		}
	}
	var plural bool
	var sig string
	var kwonly_sig string
	if defcount != 0 {
		atleast := int(co.Argcount) - defcount
		plural = true
		sig = fmt.Sprintf("from %d to %d", atleast, co.Argcount)
	} else {
		plural = co.Argcount != 1
		sig = fmt.Sprintf("%d", co.Argcount)
	}
	if kwonly_given != 0 {
		kwonly_sig = fmt.Sprintf(" positional argument%s (and %d keyword-only argument%s)", pluralSuffix(given != 1), kwonly_given, pluralSuffix(kwonly_given != 1))
	}
	return pytypes.ExceptionNewf(pytypes.TypeError,
		"%s() takes %s positional argument%s but %d%s %s given",
		co.Name,
		sig,
		pluralSuffix(plural),
		given,
		kwonly_sig,
		chooseString(given == 1 && kwonly_given == 0, "was", "were"))
}

// EvalCode runs a new virtual machine on a Code object.
//
// # Any parameters are expected to have been decoded into locals
//
// Returns an Object and an error.  The error will be a pytypes.ExceptionInfo
//
// This is the equivalent of PyEval_EvalCode with closure support
func EvalCode(ctx pytypes.Context, co *pytypes.Code, globals, locals pytypes.StringDict, args []pytypes.Object, kws pytypes.StringDict, defs []pytypes.Object, kwdefs pytypes.StringDict, closure pytypes.Tuple) (retval pytypes.Object, err error) {
	total_args := int(co.Argcount + co.Kwonlyargcount)
	n := len(args)
	var kwdict pytypes.StringDict

	if globals.IsZero() {
		return nil, pytypes.ExceptionNewf(pytypes.SystemError, "PyEval_EvalCodeEx: nil globals")
	}

	//assert(tstate != nil)
	//assert(globals != nil)
	// f = PyFrame_New(tstate, co, globals, locals)
	f := pytypes.NewFrame(ctx, globals, locals, co, closure) // FIXME extra closure parameter?

	fastlocals := f.Localsplus
	freevars := f.CellAndFreeVars

	/* Parse arguments. */
	if co.Flags&pytypes.CO_VARKEYWORDS != 0 {
		kwdict = pytypes.NewStringDict()
		i := total_args
		if co.Flags&pytypes.CO_VARARGS != 0 {
			i++
		}
		fastlocals[i] = kwdict
	}
	if len(args) > int(co.Argcount) {
		n = int(co.Argcount)
	}
	for i := 0; i < n; i++ {
		fastlocals[i] = args[i]
	}
	if co.Flags&pytypes.CO_VARARGS != 0 {
		u := make(pytypes.Tuple, len(args)-n)
		fastlocals[total_args] = u
		for i := n; i < len(args); i++ {
			u[i-n] = args[i]
		}
	}
	var posonlyPassed map[string]bool
	var unexpectedKeyword string
	hasUnexpectedKeyword := false
	for _, kwItem := range kws.Items() {
		keyword, value := kwItem.Key, kwItem.Value
		// Positional-only parameters (PEP 570) can never be bound by
		// keyword. Start the search after them. A keyword that names one is
		// captured by **kwargs when the function has a var-keyword
		// parameter, and otherwise reported with CPython 3.15's
		// "got some positional-only arguments passed as keyword arguments"
		// error listing every such name in one quoted, comma-separated
		// string in parameter order. CPython reports that error ahead of an
		// unexpected keyword argument, so the unexpected name is remembered
		// rather than returned immediately (measured with python3.15 3.15.3:
		// q(z=1, a=2) for def q(a, /) reports 'a', and p(b=2, a=1) reports
		// 'a, b' not 'b, a').
		j := int(co.Posonlyargcount)
		for ; j < total_args; j++ {
			if co.Varnames[j] == keyword {
				goto kw_found
			}
		}
		if !kwdict.IsZero() {
			kwdict.Set(keyword, value)
			continue
		}
		if isPosonlyParam(co, keyword) {
			if posonlyPassed == nil {
				posonlyPassed = make(map[string]bool)
			}
			posonlyPassed[keyword] = true
			continue
		}
		if !hasUnexpectedKeyword {
			unexpectedKeyword = keyword
			hasUnexpectedKeyword = true
		}
		continue
	kw_found:
		if fastlocals[j] != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s() got multiple values for argument '%s'", co.Name, keyword)
		}
		fastlocals[j] = value
	}
	if len(posonlyPassed) != 0 {
		var names []string
		for i := int32(0); i < co.Posonlyargcount && int(i) < len(co.Varnames); i++ {
			if posonlyPassed[co.Varnames[i]] {
				names = append(names, co.Varnames[i])
			}
		}
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() got some positional-only arguments passed as keyword arguments: '%s'",
			co.Name, strings.Join(names, ", "))
	}
	if hasUnexpectedKeyword {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s() got an unexpected keyword argument '%s'", co.Name, unexpectedKeyword)
	}
	if len(args) > int(co.Argcount) && co.Flags&pytypes.CO_VARARGS == 0 {
		return nil, tooManyPositional(co, len(args), len(defs), fastlocals)
	}
	if len(args) < int(co.Argcount) {
		m := int(co.Argcount) - len(defs)
		missing := 0
		for i := len(args); i < m; i++ {
			if fastlocals[i] == nil {
				missing++
			}
		}
		if missing != 0 {
			return nil, missingArguments(co, missing, len(defs), fastlocals)
		}
		i := 0
		if n > m {
			i = n - m
		}
		for ; i < len(defs); i++ {
			if fastlocals[m+i] == nil {
				fastlocals[m+i] = defs[i]
			}
		}
	}
	if co.Kwonlyargcount > 0 {
		missing := 0
		for i := int(co.Argcount); i < total_args; i++ {
			if fastlocals[i] != nil {
				continue
			}
			name := co.Varnames[i]
			if !kwdefs.IsZero() {
				if def, ok := kwdefs.Get(name); ok {
					fastlocals[i] = def
					continue
				}
			}
			missing++
		}
		if missing != 0 {
			return nil, missingArguments(co, missing, -1, fastlocals)
		}
	}

	/* Allocate and initialize storage for cell vars, and copy free
	   vars into frame. */
	for i := 0; i < len(co.Cellvars); i++ {
		/* Possibly account for the cell variable being an argument. */
		var c *pytypes.Cell
		if co.Cell2arg != nil && co.Cell2arg[i] != pytypes.CO_CELL_NOT_AN_ARG {
			c = pytypes.NewCell(fastlocals[co.Cell2arg[i]])
			/* Clear the local copy. */
			fastlocals[co.Cell2arg[i]] = nil
		} else {
			c = pytypes.NewCell(nil)
		}
		fastlocals[int(co.Nlocals)+i] = c
		//freevars[i] = c
	}
	for i := 0; i < len(co.Freevars); i++ {
		freevars[len(co.Cellvars)+i] = closure[i]
	}

	if co.Flags&pytypes.CO_ASYNC_GENERATOR != 0 {
		/* Create a new async generator that owns the ready to run frame
		 * and return that as the value (PEP 525). */
		return pyexec.NewAsyncGenerator(f), nil
	}
	if co.Flags&pytypes.CO_COROUTINE != 0 {
		/* Create a new coroutine that owns the ready to run frame and
		 * return that as the value (PEP 492). */
		return pyexec.NewCoroutine(f), nil
	}
	if co.Flags&pytypes.CO_GENERATOR != 0 {
		/* Create a new generator that owns the ready to run frame
		 * and return that as the value. */
		return pyexec.NewGenerator(f), nil
	}

	return RunFrame(f)
}

// isIteratorObject reports whether obj supports the iterator protocol, the
// check GET_AWAITABLE performs on the result of __await__().
func isIteratorObject(obj pytypes.Object) bool {
	if _, ok := obj.(pytypes.I__next__); ok {
		return true
	}
	return obj.Type().GetAttrOrNil("__next__") != nil
}

// do_GET_AWAITABLE implements GET_AWAITABLE: it replaces TOS with the
// iterator to drive for an await. A native coroutine is returned unchanged
// (CPython's cr_await reports the coroutine itself); any other object goes
// through its __await__ method, whose result must be an iterator. The argument
// selects the error wording CPython 3.15 uses for ordinary await (0) and the
// __aenter__/__aexit__ awaits of async with (1/2).
func do_GET_AWAITABLE(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "GET_AWAITABLE stack underflow")
	}
	obj := vm.TOP()
	if coro, ok := obj.(*pyexec.Coroutine); ok {
		vm.SET_TOP(coro)
		return nil
	}
	awaitMethod, err := pytypes.GetAttrString(obj, "__await__")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			switch arg {
			case 1:
				return pytypes.ExceptionNewf(pytypes.TypeError,
					"'async with' received an object from __aenter__ that does not implement __await__: %s",
					obj.Type().Name)
			case 2:
				return pytypes.ExceptionNewf(pytypes.TypeError,
					"'async with' received an object from __aexit__ that does not implement __await__: %s",
					obj.Type().Name)
			default:
				return pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object can't be awaited", obj.Type().Name)
			}
		}
		return err
	}
	it, err := pytypes.Call(awaitMethod, nil, pytypes.StringDict{})
	if err != nil {
		return err
	}
	if !isIteratorObject(it) {
		return pytypes.ExceptionNewf(pytypes.TypeError, "%s.__await__() must return an iterator, not %s",
			obj.Type().Name, it.Type().Name)
	}
	vm.SET_TOP(it)
	return nil
}

// hasAnExt reports whether obj has an __anext__ attribute.
func hasAnExt(obj pytypes.Object) bool {
	if _, ok := obj.(interface {
		M__anext__() (pytypes.Object, error)
	}); ok {
		return true
	}
	_, err := pytypes.GetAttrString(obj, "__anext__")
	return err == nil
}

// do_GET_AITER implements GET_AITER: it replaces TOS with
// iterable.__aiter__(), rejecting a missing __aiter__ or a result without
// __anext__ with CPython 3.15's `async for` TypeErrors.
func do_GET_AITER(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "GET_AITER stack underflow")
	}
	obj := vm.TOP()
	aiterMethod, err := pytypes.GetAttrString(obj, "__aiter__")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return pytypes.ExceptionNewf(pytypes.TypeError,
				"'async for' requires an object with __aiter__ method, got %s", obj.Type().Name)
		}
		return err
	}
	it, err := pytypes.Call(aiterMethod, nil, pytypes.StringDict{})
	if err != nil {
		return err
	}
	if !hasAnExt(it) {
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"'async for' received an object from __aiter__ that does not implement __anext__: %s",
			it.Type().Name)
	}
	vm.SET_TOP(it)
	return nil
}

// do_GET_ANEXT implements GET_ANEXT: it peeks the async iterator on TOS and
// pushes the awaitable returned by calling its __anext__() method.
func do_GET_ANEXT(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "GET_ANEXT stack underflow")
	}
	it := vm.TOP()
	anextMethod, err := pytypes.GetAttrString(it, "__anext__")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return pytypes.ExceptionNewf(pytypes.TypeError,
				"'async for' received an object from __aiter__ that does not implement __anext__: %s",
				it.Type().Name)
		}
		return err
	}
	aw, err := pytypes.Call(anextMethod, nil, pytypes.StringDict{})
	if err != nil {
		return err
	}
	vm.PUSH(aw)
	return nil
}

// do_END_ASYNC_FOR implements END_ASYNC_FOR: it is entered with the exception
// handler's stack state after an exception in an async for loop. If the
// exception is StopAsyncIteration, it consumes the handler state, pops the
// async iterator left by GET_AITER and continues after the loop; any other
// exception is re-raised so the loop does not swallow it.
func do_END_ASYNC_FOR(vm *Vm, arg int32) error {
	if !callStackHas(vm, 6) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "END_ASYNC_FOR stack underflow")
	}
	excType := vm.TOP()
	if !pytypes.IsException(pytypes.StopAsyncIteration, excType) {
		if vm.exc.Value != nil {
			if ex, ok := vm.exc.Value.(*pytypes.Exception); ok {
				return ex
			}
		}
		if excType != nil && excType != pytypes.None {
			return pytypes.MakeException(excType)
		}
		return pytypes.ExceptionNewf(pytypes.SystemError, "END_ASYNC_FOR: non-StopAsyncIteration exception")
	}
	vm.DROPN(3)
	block := vm.frame.Block
	if block == nil || block.Type != pytypes.TryBlockExceptHandler {
		return pytypes.ExceptionNewf(pytypes.SystemError, "END_ASYNC_FOR: expected exception handler block")
	}
	vm.frame.PopBlock()
	vm.UnwindExceptHandler(vm.frame, block)
	// Pop the async iterator that sat below the exception handler's
	// three-value exception state.
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "END_ASYNC_FOR: missing async iterator")
	}
	vm.DROP()
	return nil
}

// do_BEFORE_ASYNC_WITH implements BEFORE_ASYNC_WITH: it resolves __aexit__
// and __aenter__ from the context manager on TOS (reporting the missed method
// with CPython's async context manager TypeError), calls __aenter__ and
// replaces the manager with [__aexit__, __aenter__() awaitable].
func do_BEFORE_ASYNC_WITH(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "BEFORE_ASYNC_WITH stack underflow")
	}
	mgr := vm.TOP()
	exitMethod, err := pytypes.GetAttrString(mgr, "__aexit__")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return pytypes.ExceptionNewf(pytypes.TypeError,
				"'%s' object does not support the asynchronous context manager protocol (missed __aexit__ method)",
				mgr.Type().Name)
		}
		return err
	}
	enterMethod, err := pytypes.GetAttrString(mgr, "__aenter__")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return pytypes.ExceptionNewf(pytypes.TypeError,
				"'%s' object does not support the asynchronous context manager protocol (missed __aenter__ method)",
				mgr.Type().Name)
		}
		return err
	}
	aw, err := pytypes.Call(enterMethod, nil, pytypes.StringDict{})
	if err != nil {
		return err
	}
	vm.SET_TOP(exitMethod)
	vm.PUSH(aw)
	return nil
}

// do_SETUP_ASYNC_WITH implements SETUP_ASYNC_WITH: it pushes a finally block
// like SETUP_FINALLY, used by async with to run its awaiting cleanup.
func do_SETUP_ASYNC_WITH(vm *Vm, delta int32) error {
	vm.frame.PushBlock(pytypes.TryBlockSetupFinally, vm.frame.Lasti+delta, vm.STACK_LEVEL())
	return nil
}

// do_SEND implements SEND: the stack holds the awaitable iterator below the
// value to send. On a yielded value the iterator stays and the yielded value
// replaces the send value so the next YIELD_VALUE pauses the frame; on
// StopIteration the iterator stays and the StopIteration value is pushed and
// the frame jumps to the absolute target of END_SEND. Frame.SendIter records
// the active iterator for cr_await/ag_await and throw delegation.
func do_SEND(vm *Vm, target int32) error {
	if !callStackHas(vm, 2) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "SEND stack underflow")
	}
	sendVal := vm.POP()
	iterator := vm.TOP()
	res, err := pyexec.SendAwait(iterator, sendVal)
	if err != nil {
		if val, isStop := pyexec.StopIterationValue(err); isStop {
			vm.PUSH(val)
			vm.frame.SendIter = nil
			vm.frame.SendTarget = target
			vm.frame.Lasti = target
			return nil
		}
		vm.frame.SendIter = nil
		return err
	}
	vm.PUSH(res)
	vm.frame.SendIter = iterator
	vm.frame.SendTarget = target
	return nil
}

// do_END_SEND implements END_SEND: it removes the awaitable iterator below
// the await result left by SEND on StopIteration.
func do_END_SEND(vm *Vm, arg int32) error {
	if !callStackHas(vm, 2) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "END_SEND stack underflow")
	}
	result := vm.POP()
	vm.DROP()
	vm.PUSH(result)
	vm.frame.SendIter = nil
	return nil
}

// do_ASYNC_GEN_WRAP implements ASYNC_GEN_WRAP: it marks TOS as a value
// yielded by the async generator's own yield statement.
func do_ASYNC_GEN_WRAP(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "ASYNC_GEN_WRAP stack underflow")
	}
	vm.SET_TOP(pyexec.WrapAsyncGenYield(vm.TOP()))
	return nil
}

// do_ASYNC_WITH_CLEANUP implements ASYNC_WITH_CLEANUP. It performs the same
// stack analysis as WITH_CLEANUP to find __aexit__ and the exception/return
// triple, calls __aexit__, and leaves a flag (1 during exception handling, 0
// otherwise) and the returned awaitable on the stack for the compiler's
// await loop and ASYNC_WITH_CLEANUP_FINISH.
func do_ASYNC_WITH_CLEANUP(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "ASYNC_WITH_CLEANUP stack underflow")
	}
	var exitFunc pytypes.Object
	excArg := vm.TOP()
	var val pytypes.Object = pytypes.None
	var tb pytypes.Object = pytypes.None
	wasErr := false
	if excArg == pytypes.None {
		vm.DROP()
		exitFunc = vm.TOP()
		vm.SET_TOP(excArg)
	} else if excInt, ok := excArg.(pytypes.Int); ok {
		vm.DROP()
		switch vmStatus(excInt) {
		case whyReturn, whyContinue:
			exitFunc = vm.SECOND()
			vm.SET_SECOND(vm.TOP())
			vm.SET_TOP(excArg)
		default:
			exitFunc = vm.TOP()
			vm.SET_TOP(excArg)
		}
		excArg = pytypes.None
	} else {
		val = vm.SECOND()
		tb = vm.THIRD()
		tp2 := vm.FOURTH()
		exc2 := vm.PEEK(5)
		tb2 := vm.PEEK(6)
		exitFunc = vm.PEEK(7)
		vm.SET_VALUE(7, tb2)
		vm.SET_VALUE(6, exc2)
		vm.SET_VALUE(5, tp2)
		vm.SET_FOURTH(nil)
		block := vm.frame.Block
		if block == nil || block.Type != pytypes.TryBlockExceptHandler {
			return pytypes.ExceptionNewf(pytypes.SystemError, "ASYNC_WITH_CLEANUP expecting TryBlockExceptHandler")
		}
		block.Level--
		wasErr = true
	}
	aw, err := pytypes.Call(exitFunc, []pytypes.Object{excArg, val, tb}, pytypes.StringDict{})
	if err != nil {
		return err
	}
	flag := pytypes.Int(0)
	if wasErr {
		flag = pytypes.Int(1)
	}
	vm.PUSH(flag)
	vm.PUSH(aw)
	return nil
}

// do_ASYNC_WITH_CLEANUP_FINISH implements ASYNC_WITH_CLEANUP_FINISH: it pops
// the awaited __aexit__ result and the exception flag pushed by
// ASYNC_WITH_CLEANUP, pushing whySilenced when an exception was handled and
// __aexit__ returned true.
func do_ASYNC_WITH_CLEANUP_FINISH(vm *Vm, arg int32) error {
	if !callStackHas(vm, 2) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "ASYNC_WITH_CLEANUP_FINISH stack underflow")
	}
	result := vm.POP()
	flagObj := vm.POP()
	flag, _ := flagObj.(pytypes.Int)
	if flag != 0 {
		truth, err := pytypes.ObjectIsTrue(result)
		if err != nil {
			return err
		}
		if truth {
			vm.PUSH(pytypes.Int(whySilenced))
		}
	}
	return nil
}

// Write the py global to avoid circular import
func init() {
	pytypes.VmEvalCode = EvalCode
	pytypes.VmRunFrame = RunFrame
}

// do_MATCH_MAPPING implements CPython 3.15's MATCH_MAPPING: it peeks TOS and
// pushes True when the subject is a mapping, leaving the subject below. A
// mapping is a dict or an instance of a dict subclass, matching CPython
// 3.15's Py_TPFLAGS_MAPPING/dict check on the types gpython has (the
// collections.abc.Mapping virtual subclass flag does not exist in gpython).
func do_MATCH_MAPPING(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "MATCH_MAPPING stack underflow")
	}
	vm.PUSH(pytypes.NewBool(matchMappingObject(vm.TOP())))
	return nil
}

// do_MATCH_SEQUENCE implements CPython 3.15's MATCH_SEQUENCE: it peeks TOS
// and pushes True when the subject is a sequence other than str and bytes
// (CPython also excludes bytearray, which gpython does not have). gpython's
// types have no Py_TPFLAGS_SEQUENCE flag, so the check covers list, tuple,
// range and list/tuple subclasses.
func do_MATCH_SEQUENCE(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "MATCH_SEQUENCE stack underflow")
	}
	vm.PUSH(pytypes.NewBool(matchSequenceObject(vm.TOP())))
	return nil
}

// do_GET_LEN implements CPython 3.15's GET_LEN: it peeks TOS and pushes
// len(TOS), leaving TOS below. Errors from __len__ propagate.
func do_GET_LEN(vm *Vm, arg int32) error {
	if !callStackHas(vm, 1) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "GET_LEN stack underflow")
	}
	length, err := pytypes.Len(vm.TOP())
	if err != nil {
		return err
	}
	vm.PUSH(length)
	return nil
}

// do_MATCH_KEYS implements CPython 3.15's MATCH_KEYS: the stack holds the
// subject mapping below the keys tuple. It leaves both operands in place and
// pushes a tuple of the values looked up for each key, or None when any key
// is missing. A KeyError from the lookup means "no match"; any other error
// propagates.
func do_MATCH_KEYS(vm *Vm, arg int32) error {
	if !callStackHas(vm, 2) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "MATCH_KEYS stack underflow")
	}
	keysObj := vm.TOP()
	subject := vm.SECOND()
	keys, ok := keysObj.(pytypes.Tuple)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.SystemError, "MATCH_KEYS keys must be a tuple")
	}
	values := make(pytypes.Tuple, 0, len(keys))
	for _, key := range keys {
		value, err := pytypes.GetItem(subject, key)
		if err != nil {
			if pytypes.IsException(pytypes.KeyError, err) {
				vm.PUSH(pytypes.None)
				return nil
			}
			return err
		}
		values = append(values, value)
	}
	vm.PUSH(values)
	return nil
}

// do_MATCH_CLASS implements CPython 3.15's MATCH_CLASS. The stack holds the
// subject, the class object and the tuple of keyword attribute names (top).
// The argument is the number of positional patterns. It pops all three and
// pushes None when the pattern does not match, or a tuple of the matched
// attribute values: the positional attributes named by the class's
// __match_args__ first, then the keyword attribute names in source order.
// A missing attribute fails the match; other errors propagate. CPython's
// error texts for a non-class, a bad or missing __match_args__ and too many
// positional patterns are reproduced exactly.
func do_MATCH_CLASS(vm *Vm, arg int32) error {
	if !callStackHas(vm, 3) {
		return pytypes.ExceptionNewf(pytypes.SystemError, "MATCH_CLASS stack underflow")
	}
	kwdAttrsObj := vm.POP()
	clsObj := vm.POP()
	subject := vm.POP()

	kwdAttrs, ok := kwdAttrsObj.(pytypes.Tuple)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.SystemError, "MATCH_CLASS keyword names must be a tuple")
	}
	cls, ok := clsObj.(*pytypes.Type)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.TypeError, "class pattern must refer to a class")
	}
	if !subject.Type().IsSubtype(cls) {
		vm.PUSH(pytypes.None)
		return nil
	}

	var positional []string
	if arg > 0 {
		// Read __match_args__ through the class's own dictionary and MRO
		// (CPython's type_getattro lookup). pytypes.GetAttrString on the class
		// object would check the class's instance-level __getattribute__
		// method, which describes its instances, not the class object.
		matchArgsObj := cls.GetAttrOrNil("__match_args__")
		if matchArgsObj == nil {
			return matchClassAcceptsError(cls.Name, 0, int(arg))
		}
		matchArgs, ok := matchArgsObj.(pytypes.Tuple)
		if !ok {
			return pytypes.ExceptionNewf(pytypes.TypeError, "%s.__match_args__ must be a tuple (got %s)",
				cls.Name, matchArgsObj.Type().Name)
		}
		if int(arg) > len(matchArgs) {
			return matchClassAcceptsError(cls.Name, len(matchArgs), int(arg))
		}
		positional = make([]string, int(arg))
		for i := 0; i < int(arg); i++ {
			name, ok := matchArgs[i].(pytypes.String)
			if !ok {
				return pytypes.ExceptionNewf(pytypes.TypeError,
					"__match_args__ elements must be strings (got %s)", matchArgs[i].Type().Name)
			}
			positional[i] = string(name)
		}
	}

	names := make([]string, 0, len(positional)+len(kwdAttrs))
	names = append(names, positional...)
	for _, attr := range kwdAttrs {
		name, ok := attr.(pytypes.String)
		if !ok {
			return pytypes.ExceptionNewf(pytypes.SystemError, "MATCH_CLASS keyword name is not a string")
		}
		names = append(names, string(name))
	}

	values := make(pytypes.Tuple, 0, len(names))
	for _, name := range names {
		value, err := pytypes.GetAttrString(subject, name)
		if err != nil {
			if pytypes.IsException(pytypes.AttributeError, err) {
				vm.PUSH(pytypes.None)
				return nil
			}
			return err
		}
		values = append(values, value)
	}
	vm.PUSH(values)
	return nil
}

// matchClassAcceptsError is CPython 3.15's error for a class pattern whose
// positional sub-pattern count exceeds the class's __match_args__ length:
// "<cls>() accepts N positional sub-pattern(s) (M given)".
func matchClassAcceptsError(clsName string, accepted, given int) error {
	plural := "sub-patterns"
	if accepted == 1 {
		plural = "sub-pattern"
	}
	return pytypes.ExceptionNewf(pytypes.TypeError, "%s() accepts %d positional %s (%d given)",
		clsName, accepted, plural, given)
}

// matchMappingObject reports whether obj is a dict or a dict subclass, the
// mapping test MATCH_MAPPING needs.
func matchMappingObject(obj pytypes.Object) bool {
	if _, ok := obj.(pytypes.StringDict); ok {
		return true
	}
	return obj.Type().Flags&pytypes.TPFLAGS_DICT_SUBCLASS != 0
}

// matchSequenceObject reports whether obj is a sequence match target: a
// list, tuple, range or a list/tuple subclass, and never str or bytes.
func matchSequenceObject(obj pytypes.Object) bool {
	switch obj.(type) {
	case pytypes.String, pytypes.Bytes:
		return false
	case pytypes.Tuple, *pytypes.List, *pyrange.Range:
		return true
	}
	return obj.Type().Flags&(pytypes.TPFLAGS_LIST_SUBCLASS|pytypes.TPFLAGS_TUPLE_SUBCLASS) != 0
}
