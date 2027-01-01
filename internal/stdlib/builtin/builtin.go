// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Built-in functions
package builtin

import (
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/internal/pyexec"
	"github.com/go-python/gpython/internal/pyrange"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pytypes"
)

const builtin_doc = `Built-in functions, exceptions, and other objects.

Noteworthy: None is the 'nil' object; Ellipsis represents '...' in slices.`

// Initialise the module
func init() {
	methods := []*pytypes.Method{
		pytypes.MustNewMethod("__build_class__", builtin___build_class__, 0, build_class_doc),
		pytypes.MustNewMethod("__import__", pytypes.InternalMethodImport, 0, import_doc),
		pytypes.MustNewMethod("abs", builtin_abs, 0, abs_doc),
		pytypes.MustNewMethod("aiter", builtin_aiter, 0, aiter_doc),
		pytypes.MustNewMethod("all", builtin_all, 0, all_doc),
		pytypes.MustNewMethod("anext", builtin_anext, 0, anext_doc),
		pytypes.MustNewMethod("any", builtin_any, 0, any_doc),
		pytypes.MustNewMethod("ascii", builtin_ascii, 0, ascii_doc),
		pytypes.MustNewMethod("bin", builtin_bin, 0, bin_doc),
		pytypes.MustNewMethod("breakpoint", builtin_breakpoint, 0, breakpoint_doc),
		pytypes.MustNewMethod("callable", builtin_callable, 0, callable_doc),
		pytypes.MustNewMethod("chr", builtin_chr, 0, chr_doc),
		pytypes.MustNewMethod("compile", builtin_compile, 0, compile_doc),
		pytypes.MustNewMethod("copyright", builtin_copyright, 0, copyright_doc),
		pytypes.MustNewMethod("credits", builtin_credits, 0, credits_doc),
		pytypes.MustNewMethod("delattr", builtin_delattr, 0, delattr_doc),
		pytypes.MustNewMethod("dir", pytypes.InternalMethodDir, 0, dir_doc),
		pytypes.MustNewMethod("divmod", builtin_divmod, 0, divmod_doc),
		pytypes.MustNewMethod("eval", pytypes.InternalMethodEval, 0, eval_doc),
		pytypes.MustNewMethod("exec", pytypes.InternalMethodExec, 0, exec_doc),
		pytypes.MustNewMethod("exit", builtin_exit, 0, exit_doc),
		// pytypes.MustNewMethod("format", builtin_format, 0, format_doc),
		pytypes.MustNewMethod("getattr", builtin_getattr, 0, getattr_doc),
		pytypes.MustNewMethod("globals", pytypes.InternalMethodGlobals, 0, globals_doc),
		pytypes.MustNewMethod("hasattr", builtin_hasattr, 0, hasattr_doc),
		pytypes.MustNewMethod("hash", builtin_hash, 0, hash_doc),
		pytypes.MustNewMethod("help", builtin_help, 0, help_doc),
		pytypes.MustNewMethod("hex", builtin_hex, 0, hex_doc),
		pytypes.MustNewMethod("id", builtin_id, 0, idDoc),
		pytypes.MustNewMethod("input", builtin_input, 0, input_doc),
		pytypes.MustNewMethod("isinstance", builtin_isinstance, 0, isinstance_doc),
		pytypes.MustNewMethod("issubclass", builtin_issubclass, 0, issubclass_doc),
		pytypes.MustNewMethod("iter", builtin_iter, 0, iter_doc),
		pytypes.MustNewMethod("len", builtin_len, 0, len_doc),
		pytypes.MustNewMethod("license", builtin_license, 0, license_doc),
		pytypes.MustNewMethod("locals", pytypes.InternalMethodLocals, 0, locals_doc),
		pytypes.MustNewMethod("max", builtin_max, 0, max_doc),
		pytypes.MustNewMethod("min", builtin_min, 0, min_doc),
		pytypes.MustNewMethod("next", builtin_next, 0, next_doc),
		pytypes.MustNewMethod("open", builtin_open, 0, open_doc),
		pytypes.MustNewMethod("oct", builtin_oct, 0, oct_doc),
		pytypes.MustNewMethod("ord", builtin_ord, 0, ord_doc),
		pytypes.MustNewMethod("pow", builtin_pow, 0, pow_doc),
		pytypes.MustNewMethod("print", builtin_print, 0, print_doc),
		pytypes.MustNewMethod("quit", builtin_quit, 0, quit_doc),
		pytypes.MustNewMethod("repr", builtin_repr, 0, repr_doc),
		pytypes.MustNewMethod("round", builtin_round, 0, round_doc),
		pytypes.MustNewMethod("setattr", builtin_setattr, 0, setattr_doc),
		pytypes.MustNewMethod("sorted", builtin_sorted, 0, sorted_doc),
		pytypes.MustNewMethod("sum", builtin_sum, 0, sum_doc),
		pytypes.MustNewMethod("super", pytypes.InternalMethodSuper, 0, super_doc),
		pytypes.MustNewMethod("vars", pytypes.InternalMethodVars, 0, vars_doc),
	}
	globals := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "None", Value: pytypes.None}, pytypes.DictItem{Key: "Ellipsis", Value: pytypes.Ellipsis}, pytypes.DictItem{Key: "False", Value: pytypes.False}, pytypes.DictItem{Key: "True", Value: pytypes.True}, pytypes.DictItem{Key: "bool", Value: pytypes.BoolType}, pytypes.DictItem{
		// "memoryview":     python.MemoryViewType,
		Key: "memoryview", Value: pytypes.MemoryViewType}, pytypes.DictItem{
		Key: "bytearray", Value: pytypes.ByteArrayType}, pytypes.DictItem{Key: "bytes", Value: pytypes.BytesType}, pytypes.DictItem{Key: "classmethod", Value: pytypes.ClassMethodType}, pytypes.DictItem{Key: "complex", Value: pytypes.ComplexType}, pytypes.DictItem{Key: "dict", Value: pytypes.StringDictType}, pytypes.DictItem{ // FIXME
		Key: "enumerate", Value: EnumerateType}, pytypes.DictItem{Key: "filter", Value: FilterType}, pytypes.DictItem{Key: "float", Value: pytypes.FloatType}, pytypes.DictItem{Key: "frozenset", Value: pytypes.FrozenSetType}, pytypes.DictItem{
		Key: "property", Value: pytypes.PropertyType}, pytypes.DictItem{
		Key: "int", Value: pytypes.IntType}, pytypes.DictItem{ // FIXME LongType?
		Key: "list", Value: pytypes.ListType}, pytypes.DictItem{Key: "map", Value: MapType}, pytypes.DictItem{Key: "object", Value: pytypes.ObjectType}, pytypes.DictItem{Key: "range", Value: pyrange.RangeType}, pytypes.DictItem{
		Key: "reversed", Value: ReversedType}, pytypes.DictItem{
		Key: "set", Value: pytypes.SetType}, pytypes.DictItem{Key: "slice", Value: pytypes.SliceType}, pytypes.DictItem{Key: "staticmethod", Value: pytypes.StaticMethodType}, pytypes.DictItem{Key: "str", Value: pytypes.StringType}, pytypes.DictItem{
		// "super":          python.SuperType,
		Key: "tuple", Value: pytypes.TupleType}, pytypes.DictItem{Key: "type", Value: pytypes.TypeType}, pytypes.DictItem{Key: "zip", Value: ZipType}, pytypes.DictItem{

		// Exceptions
		Key: "ArithmeticError", Value: pytypes.ArithmeticError}, pytypes.DictItem{Key: "AssertionError", Value: pytypes.AssertionError}, pytypes.DictItem{Key: "AttributeError", Value: pytypes.AttributeError}, pytypes.DictItem{Key: "BaseException", Value: pytypes.BaseException}, pytypes.DictItem{Key: "BaseExceptionGroup", Value: pytypes.BaseExceptionGroup}, pytypes.DictItem{Key: "BlockingIOError", Value: pytypes.BlockingIOError}, pytypes.DictItem{Key: "BrokenPipeError", Value: pytypes.BrokenPipeError}, pytypes.DictItem{Key: "BufferError", Value: pytypes.BufferError}, pytypes.DictItem{Key: "BytesWarning", Value: pytypes.BytesWarning}, pytypes.DictItem{Key: "ChildProcessError", Value: pytypes.ChildProcessError}, pytypes.DictItem{Key: "ConnectionAbortedError", Value: pytypes.ConnectionAbortedError}, pytypes.DictItem{Key: "ConnectionError", Value: pytypes.ConnectionError}, pytypes.DictItem{Key: "ConnectionRefusedError", Value: pytypes.ConnectionRefusedError}, pytypes.DictItem{Key: "ConnectionResetError", Value: pytypes.ConnectionResetError}, pytypes.DictItem{Key: "DeprecationWarning", Value: pytypes.DeprecationWarning}, pytypes.DictItem{Key: "EOFError", Value: pytypes.EOFError}, pytypes.DictItem{Key: "EncodingWarning", Value: pytypes.EncodingWarning}, pytypes.DictItem{Key: "EnvironmentError", Value: pytypes.OSError}, pytypes.DictItem{Key: "Exception", Value: pytypes.ExceptionType}, pytypes.DictItem{Key: "ExceptionGroup", Value: pytypes.ExceptionGroup}, pytypes.DictItem{Key: "FileExistsError", Value: pytypes.FileExistsError}, pytypes.DictItem{Key: "FileNotFoundError", Value: pytypes.FileNotFoundError}, pytypes.DictItem{Key: "FloatingPointError", Value: pytypes.FloatingPointError}, pytypes.DictItem{Key: "FutureWarning", Value: pytypes.FutureWarning}, pytypes.DictItem{Key: "GeneratorExit", Value: pytypes.GeneratorExit}, pytypes.DictItem{Key: "IOError", Value: pytypes.OSError}, pytypes.DictItem{Key: "ImportError", Value: pytypes.ImportError}, pytypes.DictItem{Key: "ImportWarning", Value: pytypes.ImportWarning}, pytypes.DictItem{Key: "IndentationError", Value: pytypes.IndentationError}, pytypes.DictItem{Key: "IndexError", Value: pytypes.IndexError}, pytypes.DictItem{Key: "InterruptedError", Value: pytypes.InterruptedError}, pytypes.DictItem{Key: "IsADirectoryError", Value: pytypes.IsADirectoryError}, pytypes.DictItem{Key: "KeyError", Value: pytypes.KeyError}, pytypes.DictItem{Key: "KeyboardInterrupt", Value: pytypes.KeyboardInterrupt}, pytypes.DictItem{Key: "LookupError", Value: pytypes.LookupError}, pytypes.DictItem{Key: "MemoryError", Value: pytypes.MemoryError}, pytypes.DictItem{Key: "ModuleNotFoundError", Value: pytypes.ModuleNotFoundError}, pytypes.DictItem{Key: "NameError", Value: pytypes.NameError}, pytypes.DictItem{Key: "NotADirectoryError", Value: pytypes.NotADirectoryError}, pytypes.DictItem{Key: "NotImplemented", Value: pytypes.NotImplemented}, pytypes.DictItem{Key: "NotImplementedError", Value: pytypes.NotImplementedError}, pytypes.DictItem{Key: "OSError", Value: pytypes.OSError}, pytypes.DictItem{Key: "OverflowError", Value: pytypes.OverflowError}, pytypes.DictItem{Key: "PendingDeprecationWarning", Value: pytypes.PendingDeprecationWarning}, pytypes.DictItem{Key: "PermissionError", Value: pytypes.PermissionError}, pytypes.DictItem{Key: "ProcessLookupError", Value: pytypes.ProcessLookupError}, pytypes.DictItem{Key: "PythonFinalizationError", Value: pytypes.PythonFinalizationError}, pytypes.DictItem{Key: "RecursionError", Value: pytypes.RecursionError}, pytypes.DictItem{Key: "ReferenceError", Value: pytypes.ReferenceError}, pytypes.DictItem{Key: "ResourceWarning", Value: pytypes.ResourceWarning}, pytypes.DictItem{Key: "RuntimeError", Value: pytypes.RuntimeError}, pytypes.DictItem{Key: "RuntimeWarning", Value: pytypes.RuntimeWarning}, pytypes.DictItem{Key: "StopAsyncIteration", Value: pytypes.StopAsyncIteration}, pytypes.DictItem{Key: "StopIteration", Value: pytypes.StopIteration}, pytypes.DictItem{Key: "SyntaxError", Value: pytypes.SyntaxError}, pytypes.DictItem{Key: "SyntaxWarning", Value: pytypes.SyntaxWarning}, pytypes.DictItem{Key: "SystemError", Value: pytypes.SystemError}, pytypes.DictItem{Key: "SystemExit", Value: pytypes.SystemExit}, pytypes.DictItem{Key: "TabError", Value: pytypes.TabError}, pytypes.DictItem{Key: "TimeoutError", Value: pytypes.TimeoutError}, pytypes.DictItem{Key: "TypeError", Value: pytypes.TypeError}, pytypes.DictItem{Key: "UnboundLocalError", Value: pytypes.UnboundLocalError}, pytypes.DictItem{Key: "UnicodeDecodeError", Value: pytypes.UnicodeDecodeError}, pytypes.DictItem{Key: "UnicodeEncodeError", Value: pytypes.UnicodeEncodeError}, pytypes.DictItem{Key: "UnicodeError", Value: pytypes.UnicodeError}, pytypes.DictItem{Key: "UnicodeTranslateError", Value: pytypes.UnicodeTranslateError}, pytypes.DictItem{Key: "UnicodeWarning", Value: pytypes.UnicodeWarning}, pytypes.DictItem{Key: "UserWarning", Value: pytypes.UserWarning}, pytypes.DictItem{Key: "ValueError", Value: pytypes.ValueError}, pytypes.DictItem{Key: "Warning", Value: pytypes.Warning}, pytypes.DictItem{Key: "ZeroDivisionError", Value: pytypes.ZeroDivisionError})

	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name:  "builtins",
			Doc:   builtin_doc,
			Flags: pytypes.ShareModule,
		},
		Methods: methods,
		Globals: globals,
	})
}

const callable_doc = `Return whether the object is callable (i.e., some kind of function).`

// builtin_callable implements callable(object): True for anything that can be
// called, including classes, instances whose class defines __call__, bound
// methods and built-in functions.
func builtin_callable(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "callable() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "callable expected 1 argument, got %d", len(args))
	}
	obj := args[0]
	if _, ok := obj.(pytypes.I__call__); ok {
		return pytypes.True, nil
	}
	if t, ok := obj.(*pytypes.Type); ok {
		if t.ObjectType == pytypes.TypeType {
			return pytypes.True, nil
		}
		if t.ObjectType != nil && t.ObjectType.Lookup("__call__") != nil {
			return pytypes.True, nil
		}
	}
	return pytypes.False, nil
}

const super_doc = `super() -> same as super(__class__, <first argument>)\n\nReturn a proxy object that delegates method calls to a parent or sibling\nclass of type.`

const print_doc = `print(value, ..., sep=' ', end='\\n', file=sys.stdout, flush=False)

Prints the values to a stream, or to sys.stdout by default.
Optional keyword arguments:
file:  a file-like object (stream); defaults to the current sys.stdout.
sep:   string inserted between values, default a space.
end:   string appended after the last value, default a newline.
flush: whether to forcibly flush the stream.`

func builtin_print(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		sepObj pytypes.Object = pytypes.String(" ")
		endObj pytypes.Object = pytypes.String("\n")
		flush  pytypes.Object
	)
	sysModule, err := self.(*pytypes.Module).Context.GetModule("sys")
	if err != nil {
		return nil, err
	}
	stdout, _ := sysModule.Globals.Get("stdout")
	kwlist := []string{"sep", "end", "file", "flush"}
	err = pytypes.ParseTupleAndKeywords(nil, kwargs, "|ssOO:print", kwlist, &sepObj, &endObj, &stdout, &flush)
	if err != nil {
		return nil, err
	}
	sep := sepObj.(pytypes.String)
	end := endObj.(pytypes.String)

	write, err := pytypes.GetAttrString(stdout, "write")
	if err != nil {
		return nil, err
	}

	for i, v := range args {
		v, err := pytypes.Str(v)
		if err != nil {
			return nil, err
		}

		_, err = pytypes.Call(write, pytypes.Tuple{v}, pytypes.StringDict{})
		if err != nil {
			return nil, err
		}

		if i != len(args)-1 {
			_, err = pytypes.Call(write, pytypes.Tuple{sep}, pytypes.StringDict{})
			if err != nil {
				return nil, err
			}
		}
	}

	_, err = pytypes.Call(write, pytypes.Tuple{end}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}

	if shouldFlush, _ := pytypes.MakeBool(flush); shouldFlush == pytypes.True {
		fflush, err := pytypes.GetAttrString(stdout, "flush")
		if err == nil {
			return pytypes.Call(fflush, nil, pytypes.StringDict{})
		}
	}

	return pytypes.None, nil
}

const repr_doc = `repr(object) -> string

Return the canonical string representation of the object.
For most object types, eval(repr(object)) == object.`

func builtin_repr(self pytypes.Object, obj pytypes.Object) (pytypes.Object, error) {
	return pytypes.Repr(obj)
}

const pow_doc = `pow(x, y[, z]) -> number

With two arguments, equivalent to x**y.  With three arguments,
equivalent to (x**y) % z, but may be more efficient (e.g. for ints).`

func builtin_pow(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var v, w, z pytypes.Object
	z = pytypes.None
	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "pow", 2, 3, &v, &w, &z)
	if err != nil {
		return nil, err
	}
	return pytypes.Pow(v, w, z)
}

const abs_doc = `"abs(number) -> number

Return the absolute value of the argument.`

func builtin_abs(self, v pytypes.Object) (pytypes.Object, error) {
	return pytypes.Abs(v)
}

const all_doc = `all(iterable) -> bool

Return True if bool(x) is True for all values x in the iterable.
If the iterable is empty, return True.
`

func builtin_all(self, seq pytypes.Object) (pytypes.Object, error) {
	iter, err := pytypes.Iter(seq)
	if err != nil {
		return nil, err
	}
	for {
		item, err := pytypes.Next(iter)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				break
			}
			return nil, err
		}
		ok, err := pytypes.ObjectIsTrue(item)
		if err != nil {
			return nil, err
		}
		if !ok {
			return pytypes.False, nil
		}
	}
	return pytypes.True, nil
}

const any_doc = `any(iterable) -> bool

Return True if bool(x) is True for any x in the iterable.
If the iterable is empty, Py_RETURN_FALSE."`

func builtin_any(self, seq pytypes.Object) (pytypes.Object, error) {
	iter, err := pytypes.Iter(seq)
	if err != nil {
		return nil, err
	}
	for {
		item, err := pytypes.Next(iter)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				break
			}
			return nil, err
		}
		ok, err := pytypes.ObjectIsTrue(item)
		if err != nil {
			return nil, err
		}
		if ok {
			return pytypes.True, nil
		}
	}
	return pytypes.False, nil
}

const ascii_doc = `Return an ASCII-only representation of an object.

As repr(), return a string containing a printable representation of an
object, but escape the non-ASCII characters in the string returned by
repr() using \\x, \\u or \\U escapes. This generates a string similar
to that returned by repr() in Python 2.
`

func builtin_ascii(self, o pytypes.Object) (pytypes.Object, error) {
	reprObj, err := pytypes.Repr(o)
	if err != nil {
		return nil, err
	}
	repr := reprObj.(pytypes.String)
	out := pytypes.StringEscape(repr, true)
	return pytypes.String(out), err
}

const bin_doc = `Return the binary representation of an integer.

>>> bin(2796202)
'0b1010101010101010101010'
`

func builtin_bin(self, o pytypes.Object) (pytypes.Object, error) {
	bigint, ok := pytypes.ConvertToBigInt(o)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", o.Type().Name)
	}

	value := (*big.Int)(bigint)
	var out string
	if value.Sign() < 0 {
		value = new(big.Int).Abs(value)
		out = fmt.Sprintf("-0b%b", value)
	} else {
		out = fmt.Sprintf("0b%b", value)
	}
	return pytypes.String(out), nil
}

const round_doc = `round(number[, ndigits]) -> number

Round a number to a given precision in decimal digits (default 0 digits).
This returns an int when called with one argument, otherwise the
same type as the number. ndigits may be negative.`

func builtin_round(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var number, ndigits pytypes.Object
	ndigits = pytypes.Int(0)
	// var kwlist = []string{"number", "ndigits"}
	// FIXME pytypes.ParseTupleAndKeywords(args, kwargs, "O|O:round", kwlist, &number, &ndigits)
	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "round", 1, 2, &number, &ndigits)
	if err != nil {
		return nil, err
	}

	numberRounder, ok := number.(pytypes.I__round__)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "type %s doesn't define __round__ method", number.Type().Name)
	}

	// round(x) without ndigits returns int for a float, as CPython 3.15
	// does; the Float.M__round__ implementation always returns float.
	// Pulled forward in phase 55 because Lib/_pydatetime.py (reached once
	// the @ operator works) asserts isinstance(round(...), int).
	// FIXME phase 62: float rounding uses math.RoundToEven only for the
	// no-ndigits case; the ndigits path keeps the existing floor-based
	// implementation.
	// SMOKE-FIX: round(0.0) returned a float, so Lib/_pydatetime.py's
	// assert isinstance(microseconds, int) failed when datetime was reached
	// after the @ operator landed (SMOKE-FIX: round float without ndigits).
	if len(args) == 1 && kwargs.Len() == 0 {
		if f, ok := number.(pytypes.Float); ok {
			return pytypes.Int(int64(math.RoundToEven(float64(f)))), nil
		}
	}
	return numberRounder.M__round__(ndigits)
}

const build_class_doc = `__build_class__(func, name, *bases, metaclass=None, **kwds) -> class

Internal helper function used by the class statement.`

func builtin___build_class__(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	// fmt.Printf("__build_class__(self=%#v, args=%#v, kwargs=%#v\n", self, args, kwargs)
	var cell, cls pytypes.Object
	var mkw pytypes.StringDict
	var meta, winner *pytypes.Type
	var metaObj pytypes.Object
	var ns *buildClassNamespace
	var isclass bool
	var err error

	if len(args) < 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "__build_class__: not enough arguments")
	}

	// Better be callable
	fn, ok := args[0].(*pytypes.Function)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "__build__class__: func must be a function")
	}

	name := args[1].(pytypes.String)
	bases := make(pytypes.Tuple, len(args)-2)
	copy(bases, args[2:])
	// PEP 560: a base that is not a type can supply __mro_entries__(bases)
	// to replace itself with the real base classes. PEP 585 GenericAlias and
	// PEP 604 unions use it, so `class C(list[int])` and a generic base such
	// as `class C[T](Base[T])` resolve to list and Base. When every base is
	// already a type the original slice is left untouched.
	originalBases := bases
	bases, err = builtinResolveMroEntries(bases)
	if err != nil {
		return nil, err
	}

	mkw = pytypes.NewStringDict()
	if !kwargs.IsZero() {
		mkw = kwargs.Copy() // Don't modify kwds passed in!
		if v, found := mkw.Get("metaclass"); found {
			mkw.Delete("metaclass")
			metaObj = v
			// metaclass is explicitly given, check if it's indeed a class
			meta, isclass = v.(*pytypes.Type)
		}
	}
	if metaObj == nil {
		// if there are no bases, use type:
		if len(bases) == 0 {
			meta = pytypes.TypeType
		} else {
			// else get the type of the first base
			meta = bases[0].Type()
		}
		metaObj = meta
		isclass = true // meta is really a class
	}

	if isclass {
		// meta is really a class, so check for a more derived
		// metaclass, or possible metaclass conflicts:
		winner, err = meta.CalculateMetaclass(bases)
		if err != nil {
			return nil, err
		}
		if winner != meta {
			meta = winner
			metaObj = winner
		}
	}
	// else: meta is not a class, so we cannot do the metaclass
	// calculation, so we will use the explicitly given object as it is
	ns, err = prepareClassNamespace(metaObj, name, bases, mkw)
	if err != nil {
		return nil, err
	}
	// fmt.Printf("Calling %v with %v and %v\n", fn.Name, fn.Globals, ns)
	// fmt.Printf("Code = %#v\n", fn.Code)
	//
	// The class body is normally a function of no arguments that writes its
	// names into the namespace through the frame's locals (gpython's own
	// compiler). A class body compiled by CPython, such as the bytecode in
	// the frozen 3.4 importlib bootstrap, instead declares one implicit
	// parameter named __locals__ and expects the namespace as that
	// argument. RunCode passes no arguments and would fail with "missing 1
	// required positional argument: '__locals__'", so the CPython shape is
	// called through CallInLocals with the namespace as both the frame
	// locals and the single argument.
	if dict, isDict := ns.asDict(); isDict {
		if fn.Code.Argcount == 1 && len(fn.Code.Varnames) > 0 && fn.Code.Varnames[0] == "__locals__" {
			cell, err = fn.CallInLocals(dict, pytypes.Tuple{pytypes.Object(dict)}, pytypes.StringDict{})
		} else {
			cell, err = fn.Context.RunCode(fn.Code, fn.Globals, dict, fn.Closure)
		}
	} else {
		if fn.Code.Argcount == 1 && len(fn.Code.Varnames) > 0 && fn.Code.Varnames[0] == "__locals__" {
			cell, err = fn.CallInNamespace(ns.obj, pytypes.Tuple{ns.obj}, pytypes.StringDict{})
		} else {
			cell, err = fn.CallInNamespace(ns.obj, pytypes.Tuple{}, pytypes.StringDict{})
		}
	}
	if err != nil {
		return nil, err
	}

	// fmt.Printf("result = %#v err = %s\n", cell, err)
	// fmt.Printf("locales = %#v\n", locals)
	// fmt.Printf("ns = %#v\n", ns)
	if cell != nil {
		// PEP 560: when __mro_entries__ replaced a base, the original tuple
		// is stored as __orig_bases__ so types.get_original_bases can
		// return it.
		if !pytypes.IsIdentical(originalBases, bases) {
			if _, hasOrig, err := ns.get("__orig_bases__"); err != nil {
				return nil, err
			} else if !hasOrig {
				if err := ns.set("__orig_bases__", originalBases); err != nil {
					return nil, err
				}
			}
		}
		// SMOKE-FIX: classes defined in known-module files printed without a
		// module (<class 'cached_property'> in the functools probe).
		// CPython's class body sets __module__ from the defining module's
		// __name__ when the class does not set it itself; gpython's compiler
		// does not emit that binding, so fill it here from the class body's
		// globals.
		if _, hasModule, err := ns.get("__module__"); err != nil {
			return nil, err
		} else if !hasModule {
			if modName, ok := fn.Globals.Get("__name__"); ok {
				if _, isStr := modName.(pytypes.String); isStr {
					if err := ns.set("__module__", modName); err != nil {
						return nil, err
					}
				}
			}
		}
		// fmt.Printf("Calling %v\n", meta)
		cls, err = pytypes.Call(metaObj, pytypes.Tuple{name, bases, ns.obj}, mkw)
		if err != nil {
			return nil, err
		}
		if c, ok := cell.(*pytypes.Cell); ok {
			c.Set(cls)
		}
	}
	// fmt.Printf("Globals = %v, Locals = %v\n", fn.Globals, ns)
	return cls, nil
}

// builtinResolveMroEntries implements the PEP 560 __mro_entries__ protocol
// for class bases that are not types. CPython passes the tuple of original
// bases to each non-type base's __mro_entries__ and replaces it with the
// returned tuple; gpython's GenericAlias returns its origin, so a generic
// base such as Base[T] resolves to Base.
func builtinResolveMroEntries(bases pytypes.Tuple) (pytypes.Tuple, error) {
	needs := false
	for _, base := range bases {
		if _, ok := base.(*pytypes.Type); !ok {
			needs = true
			break
		}
	}
	if !needs {
		return bases, nil
	}
	resolved := make(pytypes.Tuple, 0, len(bases))
	for _, base := range bases {
		if _, ok := base.(*pytypes.Type); ok {
			resolved = append(resolved, base)
			continue
		}
		attr, err := pytypes.GetAttrString(base, "__mro_entries__")
		if err != nil {
			if pytypes.IsException(pytypes.AttributeError, err) {
				// Leave the base in place so the existing best_base check
				// reports "bases must be types".
				resolved = append(resolved, base)
				continue
			}
			return nil, err
		}
		entriesObj, err := pytypes.Call(attr, pytypes.Tuple{bases}, pytypes.NewStringDict())
		if err != nil {
			return nil, err
		}
		entries, ok := entriesObj.(pytypes.Tuple)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "__mro_entries__ must return a tuple")
		}
		resolved = append(resolved, entries...)
	}
	return resolved, nil
}

const next_doc = `next(iterator[, default])

Return the next item from the iterator. If default is given and the iterator
is exhausted, it is returned instead of raising StopIteration.`

func builtin_next(self pytypes.Object, args pytypes.Tuple) (res pytypes.Object, err error) {
	var it, def pytypes.Object

	err = pytypes.UnpackTuple(args, pytypes.StringDict{}, "next", 1, 2, &it, &def)
	if err != nil {
		return nil, err
	}

	res, err = pytypes.Next(it)
	if err != nil && def != nil && pytypes.IsException(pytypes.StopIteration, err) {
		// Return defult on StopIteration
		res = def
		err = nil
	}
	return res, err
}

const import_doc = `__import__(name, globals=None, locals=None, fromlist=(), level=0) -> module

Import a module. Because this function is meant for use by the Python
interpreter and not for general use it is better to use
importlib.import_module() to programmatically import a module.

The globals argument is only used to determine the context;
they are not modified.  The locals argument is unused.  The fromlist
should be a list of names to emulate ''from name import ...'', or an
empty list to emulate ''import name''.
When importing a module from a package, note that __import__('A.B', ...)
returns package A when fromlist is empty, but its submodule B when
fromlist is not empty.  Level is used to determine whether to perform 
absolute or relative imports. 0 is absolute while a positive number
is the number of parent directories to search relative to the current module.`

const oct_doc = `oct(number) -> string

Return the octal representation of an integer.

   >>> oct(342391)
   '0o1234567'
`

func builtin_oct(self, v pytypes.Object) (pytypes.Object, error) {
	var (
		i   int64
		err error
	)
	switch v := v.(type) {
	case *pytypes.BigInt:
		vv := (*big.Int)(v)
		neg := false
		if vv.Cmp(big.NewInt(0)) == -1 {
			neg = true
		}
		str := vv.Text(8)
		if neg {
			str = "-0o" + str[1:]
		} else {
			str = "0o" + str
		}
		return pytypes.String(str), nil
	case pytypes.IGoInt64:
		i, err = v.GoInt64()
	case pytypes.IGoInt:
		var vv int
		vv, err = v.GoInt()
		i = int64(vv)
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", v.Type().Name)
	}

	if err != nil {
		return nil, err
	}

	str := strconv.FormatInt(i, 8)
	if i < 0 {
		str = "-0o" + str[1:]
	} else {
		str = "0o" + str
	}
	return pytypes.String(str), nil
}

const ord_doc = `ord(c) -> integer

Return the integer ordinal of a one-character string.`

func builtin_ord(self, obj pytypes.Object) (pytypes.Object, error) {
	var size int
	switch x := obj.(type) {
	case pytypes.Bytes:
		size = len(x)
		if size == 1 {
			return pytypes.Int(x[0]), nil
		}
	case pytypes.String:
		size = len(x)
		rune, runeSize := utf8.DecodeRuneInString(string(x))
		if size == runeSize && rune != utf8.RuneError {
			return pytypes.Int(rune), nil
		}
	//case python.ByteArray:
	// XXX Hopefully this is temporary
	// FIXME implement
	// size = PyByteArray_GET_SIZE(obj)
	// if size == 1 {
	// 	ord = (long)((char) * PyByteArray_AS_STRING(obj))
	// 	return PyLong_FromLong(ord)
	// }
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "ord() expected string of length 1, but %s found", obj.Type().Name)
	}

	return nil, pytypes.ExceptionNewf(pytypes.TypeError, "ord() expected a character, but string of length %d found", size)
}

const dir_doc = `dir([object]) -> list of strings

If called without an argument, return the names in the current scope.
Else, return an alphabetized list of names comprising (some of) the
attributes of the given object, and of attributes reachable from it.
If the object supplies a method named __dir__, it will be used;
otherwise the default dir() logic is used and returns:
  for a module object: the module's attributes.
  for a class object:  its attributes, and recursively the attributes
    of its bases.
  for any other object: its attributes, its class's attributes, and
    recursively the attributes of its class's base classes.`

const getattr_doc = `getattr(object, name[, default]) -> value

Get a named attribute from an object; getattr(x, 'y') is equivalent to x.y.
When a default argument is given, it is returned when the attribute doesn't
exist; without it, an exception is raised in that case.`

// builtin_getattr returns the named attribute, using the default only for an
// AttributeError. CPython 3.15 propagates any other error a __getattr__ hook
// raises, including the TypeError from a non-callable module __getattr__.
func builtin_getattr(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var v, result, dflt pytypes.Object
	var name pytypes.Object

	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "getattr", 2, 3, &v, &name, &dflt)
	if err != nil {
		return nil, err
	}

	result, err = pytypes.GetAttr(v, name)
	if err != nil {
		if dflt == nil || !pytypes.IsException(pytypes.AttributeError, err) {
			return nil, err
		}
		result = dflt
	}
	return result, nil
}

const hasattr_doc = `hasattr(object, name) -> bool

Return whether the object has an attribute with the given name.
(This is done by calling getattr(object, name) and catching AttributeError.)`

// builtin_hasattr reports whether the attribute can be read, propagating
// every error except AttributeError as CPython 3.15 does.
func builtin_hasattr(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var v pytypes.Object
	var name pytypes.Object
	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "hasattr", 2, 2, &v, &name)
	if err != nil {
		return nil, err
	}
	_, err = pytypes.GetAttr(v, name)
	if err != nil && !pytypes.IsException(pytypes.AttributeError, err) {
		return nil, err
	}
	return pytypes.NewBool(err == nil), nil
}

const setattr_doc = `setattr(object, name, value)

Set a named attribute on an object; setattr(x, 'y', v) is equivalent to
"x.y = v".`

func builtin_setattr(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var v pytypes.Object
	var name pytypes.Object
	var value pytypes.Object

	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "setattr", 3, 3, &v, &name, &value)
	if err != nil {
		return nil, err
	}

	return pytypes.SetAttr(v, name, value)
}

// Reads the source as a string
func source_as_string(cmd pytypes.Object, funcname, what string /*, PyCompilerFlags *cf */) (string, error) {
	// FIXME only understands strings, not bytes etc at the moment
	if str, ok := cmd.(pytypes.String); ok {
		// FIXME cf->cf_flags |= PyCF_IGNORE_COOKIE;
		return string(str), nil
	}
	// } else if (!PyObject_CheckReadBuffer(cmd)) {
	return "", pytypes.ExceptionNewf(pytypes.TypeError, "%s() arg 1 must be a %s object", funcname, what)
	// } else if (PyObject_AsReadBuffer(cmd, (const void **)&str, &size) < 0) {
	// 	return nil;
}

const delattr_doc = `Deletes the named attribute from the given object.

delattr(x, 'y') is equivalent to  "del x.y"
`

func builtin_delattr(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var v pytypes.Object
	var name pytypes.Object

	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "delattr", 2, 2, &v, &name)
	if err != nil {
		return nil, err
	}

	err = pytypes.DeleteAttr(v, name)
	if err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

const compile_doc = `compile(source, filename, mode[, flags[, dont_inherit]]) -> code object

Compile the source string (a Python module, statement or expression)
into a code object that can be executed by exec() or eval().
The filename will be used for run-time error messages.
The mode must be 'exec' to compile a module, 'single' to compile a
single (interactive) statement, or 'eval' to compile an expression.
The flags argument, if present, controls which future statements influence
the compilation of the code.
The dont_inherit argument, if non-zero, stops the compilation inheriting
the effects of any future statements in effect in the code calling
compile; if absent or zero these statements do influence the compilation,
in addition to any features explicitly specified.`

func builtin_compile(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	// FIXME lots of unsupported stuff here!
	var filename pytypes.Object
	var startstr pytypes.Object
	// var mode = -1
	var dont_inherit pytypes.Object = pytypes.Int(0)
	var supplied_flags pytypes.Object = pytypes.Int(0)
	var optimizeInt pytypes.Object = pytypes.Int(-1)
	//is_ast := false
	// var cf PyCompilerFlags
	var cmd pytypes.Object
	kwlist := []string{"source", "filename", "mode", "flags", "dont_inherit", "optimize"}
	// start := []int{Py_file_input, Py_eval_input, Py_single_input}
	var result pytypes.Object

	err := pytypes.ParseTupleAndKeywords(args, kwargs, "Oss|iii:compile", kwlist,
		&cmd,
		&filename,
		&startstr,
		&supplied_flags,
		&dont_inherit,
		&optimizeInt)
	if err != nil {
		return nil, err
	}

	// cf.cf_flags = supplied_flags | PyCF_SOURCE_IS_UTF8

	// if supplied_flags&^(PyCF_MASK|PyCF_MASK_OBSOLETE|PyCF_DONT_IMPLY_DEDENT|PyCF_ONLY_AST) != 0 {
	// 	return nil, pytypes.ExceptionNewf(pytypes.ValueError, "compile(): unrecognised flags")
	// }
	// XXX Warn if (supplied_flags & PyCF_MASK_OBSOLETE) != 0?

	optimize := int(optimizeInt.(pytypes.Int))
	if optimize < -1 || optimize > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "compile(): invalid optimize value")
	}

	// if dont_inherit.(pytypes.Int) != 0 {
	// PyEval_MergeCompilerFlags(&cf)
	// }

	// switch string(startstr.(pytypes.String)) {
	// case "exec":
	// 	mode = 0
	// case "eval":
	// 	mode = 1
	// case "single":
	// 	mode = 2
	// default:
	// 	return nil, pytypes.ExceptionNewf(pytypes.ValueError, "compile() arg 3 must be 'exec', 'eval' or 'single'")
	// }

	// is_ast = PyAST_Check(cmd)
	// if is_ast {
	// 	if supplied_flags & PyCF_ONLY_AST {
	// 		result = cmd
	// 	} else {

	// 		arena := PyArena_New()
	// 		mod := PyAST_obj2mod(cmd, arena, mode)
	// 		PyAST_Validate(mod)
	// 		result = PyAST_CompileObject(mod, filename, &cf, optimize, arena)
	// 		PyArena_Free(arena)
	// 	}
	// } else {
	str, err := source_as_string(cmd, "compile", "string, bytes or AST" /*, &cf*/)
	if err != nil {
		return nil, err
	}
	// result = python.CompileStringExFlags(str, filename, start[mode], &cf, optimize)
	result, err = compile.Compile(str, string(filename.(pytypes.String)), pytypes.CompileMode(startstr.(pytypes.String)), int(supplied_flags.(pytypes.Int)), dont_inherit.(pytypes.Int) != 0)
	if err != nil {
		return nil, err
	}
	// }

	return result, nil
}

const divmod_doc = `divmod(x, y) -> (quotient, remainder)

Return the tuple ((x-x%y)/y, x%y).  Invariant: div*y + mod == x.`

func builtin_divmod(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var x, y pytypes.Object
	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "divmod", 2, 2, &x, &y)
	if err != nil {
		return nil, err
	}
	q, r, err := pytypes.DivMod(x, y)
	if err != nil {
		return nil, err
	}
	return pytypes.Tuple{q, r}, nil
}

const eval_doc = `"eval(source[, globals[, locals]]) -> value

Evaluate the source in the context of globals and locals.
The source may be a string representing a Python expression
or a code object as returned by compile().
The globals must be a dictionary and locals can be any mapping,
defaulting to the current globals and locals.
If only globals is given, locals defaults to it.`

// For code see internal/vm/builtin.go

const exec_doc = `exec(object[, globals[, locals]])

Read and execute code from an object, which can be a string or a code
object.
The globals and locals are dictionaries, defaulting to the current
globals and locals.  If only globals is given, locals defaults to it.`

const hex_doc = `hex(number) -> string

Return the hexadecimal representation of an integer.

   >>> hex(12648430)
   '0xc0ffee'
`

func builtin_hex(self, v pytypes.Object) (pytypes.Object, error) {
	var (
		i   int64
		err error
	)
	switch v := v.(type) {
	case *pytypes.BigInt:
		// test bigint first to make sure we correctly handle the case
		// where int64 isn't large enough.
		vv := (*big.Int)(v)
		neg := false
		if vv.Cmp(big.NewInt(0)) == -1 {
			neg = true
		}
		str := vv.Text(16)
		if neg {
			str = "-0x" + str[1:]
		} else {
			str = "0x" + str
		}
		return pytypes.String(str), nil
	case pytypes.IGoInt64:
		i, err = v.GoInt64()
	case pytypes.IGoInt:
		var vv int
		vv, err = v.GoInt()
		i = int64(vv)
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object cannot be interpreted as an integer", v.Type().Name)
	}

	if err != nil {
		return nil, err
	}

	str := strconv.FormatInt(i, 16)
	if i < 0 {
		str = "-0x" + str[1:]
	} else {
		str = "0x" + str
	}
	return pytypes.String(str), nil
}

const isinstance_doc = `isinstance(obj, class_or_tuple) -> bool

Return whether an object is an instance of a class or of a subclass thereof.

A tuple, as in isinstance(x, (A, B, ...)), may be given as the target to
check against. This is equivalent to isinstance(x, A) or isinstance(x, B)
or ... etc.
`

const issubclass_doc = `issubclass(C, B) -> bool

Return whether class C is a subclass (i.e., a derived class) of class B.

When using a tuple as the second argument issubclass(X, (A, B, ...)) is
a shortcut for issubclass(X, A) or issubclass(X, B) or ... etc.
`

const hash_doc = `Return the hash value for the given object.

Two objects that compare equal must also have the same hash value, but the
reverse is not necessarily true.
`

// isinstance implements the isinstance() builtin. It accepts a type, a tuple
// of types, or a PEP 604 types.UnionType, and raises CPython 3.15's
// parameterized-generic TypeError for a types.GenericAlias. Error texts were
// measured on 3.15.2 and 3.15.3.
func isinstance(obj pytypes.Object, classOrTuple pytypes.Object) (pytypes.Bool, error) {
	switch class_tuple := classOrTuple.(type) {
	case pytypes.Tuple:
		for idx := range class_tuple {
			res, err := isinstance(obj, class_tuple[idx])
			if err != nil {
				return false, err
			}
			if res {
				return res, nil
			}
		}
		return false, nil
	case *pytypes.GenericAlias:
		return false, pytypes.ExceptionNewf(pytypes.TypeError, "isinstance() argument 2 cannot be a parameterized generic")
	case *pytypes.UnionType:
		for _, member := range class_tuple.Args {
			res, err := isinstance(obj, member)
			if err != nil {
				return false, err
			}
			if res {
				return res, nil
			}
		}
		return false, nil
	default:
		// arg 2 must be a type or a tuple of types. This used to read
		// `classOrTuple.Type().ObjectType != pytypes.TypeType`, which only
		// rejected a list because a Go type's ObjectType was set to its
		// BASE rather than to its metatype; once NewTypeFlags set the
		// metatype that check stopped rejecting `isinstance(1, [A])`
		// (found by the phase 1 smoke test through builtin.py line 230).
		// Ask the value itself instead.
		class, ok := classOrTuple.(*pytypes.Type)
		if !ok {
			return false, pytypes.ExceptionNewf(pytypes.TypeError, "isinstance() arg 2 must be a type, a tuple of types, or a union")
		}
		// A metaclass __instancecheck__ (abc.ABCMeta) handles the test.
		if res, found, err := callClassHook(class, "__instancecheck__", obj); found {
			if err != nil {
				return false, err
			}
			return pytypes.NewBool(res), nil
		}
		if obj.Type().IsSubtype(class) {
			return true, nil
		}
		return false, nil
	}
}

func builtin_isinstance(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var obj pytypes.Object
	var classOrTuple pytypes.Object
	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "isinstance", 2, 2, &obj, &classOrTuple)
	if err != nil {
		return nil, err
	}

	return isinstance(obj, classOrTuple)
}

// issubclass implements the issubclass() builtin, added with phase 27 so the
// PEP 604 union probes work. It accepts a type, a tuple of classes or a
// types.UnionType and reports CPython 3.15's error texts for non-classes and
// subscripted generics.
func issubclass(sub, classOrTuple pytypes.Object) (pytypes.Bool, error) {
	subType, ok := sub.(*pytypes.Type)
	if !ok {
		return false, pytypes.ExceptionNewf(pytypes.TypeError, "issubclass() arg 1 must be a class")
	}
	switch class := classOrTuple.(type) {
	case *pytypes.Type:
		if res, found, hookErr := callClassHook(class, "__subclasscheck__", subType); found {
			if hookErr != nil {
				return false, hookErr
			}
			return pytypes.NewBool(res), nil
		}
		return pytypes.NewBool(subType.IsSubtype(class)), nil
	case pytypes.Tuple:
		for _, item := range class {
			res, err := issubclass(sub, item)
			if err != nil {
				return false, err
			}
			if res {
				return true, nil
			}
		}
		return false, nil
	case *pytypes.GenericAlias:
		return false, pytypes.ExceptionNewf(pytypes.TypeError, "issubclass() argument 2 cannot be a parameterized generic")
	case *pytypes.UnionType:
		for _, member := range class.Args {
			res, err := issubclass(sub, member)
			if err != nil {
				return false, err
			}
			if res {
				return true, nil
			}
		}
		return false, nil
	default:
		return false, pytypes.ExceptionNewf(pytypes.TypeError, "issubclass() arg 2 must be a class, a tuple of classes, or a union")
	}
}

func builtin_issubclass(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var sub pytypes.Object
	var classOrTuple pytypes.Object
	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "issubclass", 2, 2, &sub, &classOrTuple)
	if err != nil {
		return nil, err
	}
	return issubclass(sub, classOrTuple)
}

// builtin_hash implements hash(object) through pytypes.Hash. gpython's hash values
// are stable in-process and satisfy equal-objects-hash-equal, but are not
// CPython's randomised string hashes; see pytypes.Hash.
func builtin_hash(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var obj pytypes.Object
	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "hash", 1, 1, &obj)
	if err != nil {
		return nil, err
	}
	return pytypes.Hash(obj)
}

const iter_doc = `iter(iterable) -> iterator
iter(callable, sentinel) -> iterator

Get an iterator from an object.  In the first form, the argument must
supply its own iterator, or be a sequence.
In the second form, the callable is called until it returns the sentinel.
`

func builtin_iter(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	nArgs := len(args)
	if nArgs < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"iter expected at least 1 arguments, got %d",
			nArgs)
	} else if nArgs > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"iter expected at most 2 arguments, got %d",
			nArgs)
	}

	v := args[0]
	if nArgs == 1 {
		return pytypes.Iter(v)
	}
	_, ok := v.(*pytypes.Function)
	sentinel := args[1]
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"iter(v, w): v must be callable")
	}
	return NewCallIterator(v, sentinel), nil
}

// For code see internal/vm/builtin.go

const len_doc = `len(object) -> integer

Return the number of items of a sequence or mapping.`

func builtin_len(self, v pytypes.Object) (pytypes.Object, error) {
	return pytypes.Len(v)
}

const max_doc = `
max(iterable, *[, default=obj, key=func]) -> value
max(arg1, arg2, *args, *[, key=func]) -> value

With a single iterable argument, return its biggest item. The
default keyword-only argument specifies an object to return if
the provided iterable is empty.
With two or more arguments, return the largest argument.`

func builtin_max(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return min_max(args, kwargs, "max")
}

const min_doc = `
min(iterable, *[, default=obj, key=func]) -> value
min(arg1, arg2, *args, *[, key=func]) -> value

With a single iterable argument, return its smallest item. The
default keyword-only argument specifies an object to return if
the provided iterable is empty.
With two or more arguments, return the smallest argument.`

func builtin_min(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	return min_max(args, kwargs, "min")
}

func min_max(args pytypes.Tuple, kwargs pytypes.StringDict, name string) (pytypes.Object, error) {
	kwlist := []string{"key", "default"}
	positional := len(args)
	var format string
	var values pytypes.Object
	var cmp func(a pytypes.Object, b pytypes.Object) (pytypes.Object, error)
	if name == "min" {
		format = "|$OO:min"
		cmp = pytypes.Le
	} else if name == "max" {
		format = "|$OO:max"
		cmp = pytypes.Ge
	}
	// SMOKE-FIX: key was required to be *pytypes.Function, so
	// max(..., key=operator.itemgetter(1)) raised TypeError: "'itemgetter'
	// object is not callable" in heapq.nlargest.
	var defaultValue pytypes.Object
	var keyFunc pytypes.Object
	var maxVal, maxItem pytypes.Object

	if positional > 1 {
		values = args
	} else {
		err := pytypes.UnpackTuple(args, pytypes.StringDict{}, name, 1, 1, &values)
		if err != nil {
			return nil, err
		}
	}
	err := pytypes.ParseTupleAndKeywords(nil, kwargs, format, kwlist, &keyFunc, &defaultValue)
	if err != nil {
		return nil, err
	}
	if keyFunc == pytypes.None {
		keyFunc = nil
	}
	// SMOKE-FIX: max(it, default=s, key=key) called key(s) on the default
	// sentinel and raised TypeError: "'object' object is not subscriptable"
	// from collections.Counter.most_common via heapq.nlargest.
	iter, err := pytypes.Iter(values)
	if err != nil {
		return nil, err
	}

	for {
		item, err := pytypes.Next(iter)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				break
			}
			return nil, err
		}
		if maxVal == nil {
			if keyFunc != nil {
				maxVal, err = pytypes.Call(keyFunc, pytypes.Tuple{item}, pytypes.StringDict{})
				if err != nil {
					return nil, err
				}
			} else {
				maxVal = item
			}
			maxItem = item
		} else {
			var compareVal pytypes.Object
			if keyFunc != nil {
				compareVal, err = pytypes.Call(keyFunc, pytypes.Tuple{item}, pytypes.StringDict{})
				if err != nil {
					return nil, err
				}
			} else {
				compareVal = item
			}
			changed, err := cmp(compareVal, maxVal)
			if err != nil {
				return nil, err
			}
			if changed == pytypes.True {
				maxVal = compareVal
				maxItem = item
			}
		}

	}

	if maxItem == nil {
		if defaultValue != nil {
			return defaultValue, nil
		}
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "%s() arg is an empty sequence", name)
	}

	return maxItem, nil
}

const chr_doc = `chr(i) -> Unicode character

Return a Unicode string of one character with ordinal i; 0 <= i <= 0x10ffff.`

func builtin_chr(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var xObj pytypes.Object

	err := pytypes.ParseTuple(args, "i:chr", &xObj)
	if err != nil {
		return nil, err
	}

	x := xObj.(pytypes.Int)
	if x < 0 || x >= 0x110000 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "chr() arg not in range(0x110000)")
	}
	buf := make([]byte, 8)
	n := utf8.EncodeRune(buf, rune(x))
	return pytypes.String(buf[:n]), nil
}

const input_doc = `input([prompt]) -> string

Read a string from standard input.  The trailing newline is stripped.
The prompt string, if given, is printed to standard output without a
trailing newline before reading input.
If the user hits EOF (*nix: Ctrl-D, Windows: Ctrl-Z+Return), raise EOFError.`

func builtin_input(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var prompt pytypes.Object = pytypes.None

	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "input", 0, 1, &prompt)
	if err != nil {
		return nil, err
	}

	// Use InputHook if available (e.g., in REPL mode)
	if python.InputHook != nil {
		promptStr := ""
		if prompt != pytypes.None {
			s, ok := prompt.(pytypes.String)
			if !ok {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "input() prompt must be a string")
			}
			promptStr = string(s)
		}
		line, err := python.InputHook(promptStr)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, pytypes.ExceptionNewf(pytypes.EOFError, "EOF when reading a line")
			}
			return nil, err
		}
		return pytypes.String(line), nil
	}

	sysModule, err := self.(*pytypes.Module).Context.GetModule("sys")
	if err != nil {
		return nil, err
	}

	stdin, _ := sysModule.Globals.Get("stdin")
	stdout, _ := sysModule.Globals.Get("stdout")

	if prompt != pytypes.None {
		write, err := pytypes.GetAttrString(stdout, "write")
		if err != nil {
			return nil, err
		}
		_, err = pytypes.Call(write, pytypes.Tuple{prompt}, pytypes.StringDict{})
		if err != nil {
			return nil, err
		}

		flush, err := pytypes.GetAttrString(stdout, "flush")
		if err == nil {
			pytypes.Call(flush, nil, pytypes.StringDict{})
		}
	}

	readline, err := pytypes.GetAttrString(stdin, "readline")
	if err != nil {
		return nil, err
	}
	result, err := pytypes.Call(readline, nil, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	line, ok := result.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "object.readline() should return a str object, got %s", result.Type().Name)
	}
	if line == "" {
		return nil, pytypes.ExceptionNewf(pytypes.EOFError, "EOF when reading a line")
	}
	line = pytypes.String(strings.TrimRight(string(line), "\r\n"))
	return line, nil
}

const exit_doc = `exit([status])

Exit the interpreter by raising SystemExit(status).`

const quit_doc = `quit([status])

Alias for exit().`

func builtin_exit(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return builtinExit("exit", args)
}

func builtin_quit(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return builtinExit("quit", args)
}

func builtinExit(name string, args pytypes.Tuple) (pytypes.Object, error) {
	var exitCode pytypes.Object
	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, name, 0, 1, &exitCode)
	if err != nil {
		return nil, err
	}
	exc, err := pytypes.ExceptionNew(pytypes.SystemExit, args, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	return nil, exc.(*pytypes.Exception)
}

const locals_doc = `locals() -> dictionary

Update and return a dictionary containing the current scope's local variables.`

const globals_doc = `globals() -> dictionary

Return the dictionary containing the current scope's global variables.`

const vars_doc = `vars([object]) -> dictionary

Without an argument, equivalent to locals().
With an argument, equivalent to object.__dict__.`

const sum_doc = `sum($module, iterable, start=0, /)
--
Return the sum of a \'start\' value (default: 0) plus an iterable of numbers

When the iterable is empty, return the start value.
This function is intended specifically for use with numeric values and may
reject non-numeric types.
`

func builtin_sum(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var seq pytypes.Object
	var start pytypes.Object
	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, "sum", 1, 2, &seq, &start)
	if err != nil {
		return nil, err
	}
	if start == nil {
		start = pytypes.Int(0)
	} else {
		switch start.(type) {
		case pytypes.Bytes:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sum() can't sum bytes [use b''.join(seq) instead]")
		case pytypes.String:
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "sum() can't sum strings [use ''.join(seq) instead]")
		}
	}

	iter, err := pytypes.Iter(seq)
	if err != nil {
		return nil, err
	}

	for {
		item, err := pytypes.Next(iter)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				break
			}
			return nil, err
		}
		start, err = pytypes.Add(start, item)
		if err != nil {
			return nil, err
		}
	}
	return start, nil
}

const sorted_doc = `sorted(iterable, key=None, reverse=False)

Return a new list containing all items from the iterable in ascending order.

A custom key function can be supplied to customize the sort order, and the
reverse flag can be set to request the result in descending order.`

func builtin_sorted(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	const funcName = "sorted"
	var iterable pytypes.Object
	err := pytypes.UnpackTuple(args, pytypes.StringDict{}, funcName, 1, 1, &iterable)
	if err != nil {
		return nil, err
	}
	l, err := pytypes.SequenceList(iterable)
	if err != nil {
		return nil, err
	}
	err = pytypes.SortInPlace(l, kwargs, funcName)
	if err != nil {
		return nil, err
	}
	return l, nil
}

// builtinOut is the destination for the text printed by help, copyright,
// credits and license. A Go test replaces it with a buffer to capture that
// text; while it is still os.Stdout the text is written through the
// interpreter's sys.stdout so Python code can redirect it the way CPython's
// pydoc does.
var builtinOut io.Writer = os.Stdout

// writeBuiltin sends text to the output used by help, copyright, credits and
// license. The package-level builtinOut seam takes precedence when a caller
// replaced it; otherwise the module context's sys.stdout is used, falling back
// to builtinOut when no context or sys.stdout is available.
func writeBuiltin(self pytypes.Object, text string) error {
	if builtinOut != os.Stdout {
		if _, err := io.WriteString(builtinOut, text); err != nil {
			return pytypes.ExceptionNewf(pytypes.OSError, "failed to write builtin output: %v", err)
		}
		return nil
	}
	if module, ok := self.(*pytypes.Module); ok && module != nil && module.Context != nil {
		sysModule, err := module.Context.GetModule("sys")
		if err == nil {
			if stdout, ok := sysModule.Globals.Get("stdout"); ok {
				write, err := pytypes.GetAttrString(stdout, "write")
				if err != nil {
					return err
				}
				if _, err := pytypes.Call(write, pytypes.Tuple{pytypes.String(text)}, pytypes.StringDict{}); err != nil {
					return err
				}
				return nil
			}
		}
	}
	if _, err := io.WriteString(builtinOut, text); err != nil {
		return pytypes.ExceptionNewf(pytypes.OSError, "failed to write builtin output: %v", err)
	}
	return nil
}

const aiter_doc = `Return an AsyncIterator for an AsyncIterable object.`

// builtin_aiter implements aiter(async_iterable). It looks up __aiter__,
// calls it and validates that the result is an async iterator (has an
// __anext__ method), raising CPython 3.15's TypeErrors otherwise.
func builtin_aiter(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "aiter() takes exactly one argument (%d given)", len(args))
	}
	obj := args[0]
	iterObj, err := pytypes.GetAttrString(obj, "__aiter__")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object is not an async iterable", obj.Type().Name)
		}
		return nil, err
	}
	it, err := pytypes.Call(iterObj, nil, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}
	if _, err := pytypes.GetAttrString(it, "__anext__"); err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s.__aiter__() must return an async iterator, not %s",
				obj.Type().Name, it.Type().Name)
		}
		return nil, err
	}
	return it, nil
}

const anext_doc = `Return the next item from the async iterator.

If default is given and the async iterator is exhausted,
it is returned instead of raising StopAsyncIteration.`

// builtin_anext implements anext(async_iterator[, default]). It calls
// __anext__() and returns its awaitable. When a default is given the awaitable
// is wrapped so an asynchronous StopAsyncIteration completes with the default
// (a synchronous StopAsyncIteration from the call is handled here too).
func builtin_anext(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "anext expected at least 1 argument, got %d", len(args))
	}
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "anext expected at most 2 arguments, got %d", len(args))
	}
	it := args[0]
	anextObj, err := pytypes.GetAttrString(it, "__anext__")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "'%s' object is not an async iterator", it.Type().Name)
		}
		return nil, err
	}
	res, err := pytypes.Call(anextObj, nil, pytypes.StringDict{})
	if err != nil && len(args) == 2 && pytypes.IsException(pytypes.StopAsyncIteration, err) {
		return args[1], nil
	}
	if err != nil {
		return nil, err
	}
	if len(args) == 2 {
		return pyexec.NewAsyncNextWithDefault(res, args[1]), nil
	}
	return res, nil
}

const breakpoint_doc = `Call sys.breakpointhook(*args, **kws).  sys.breakpointhook() must accept
whatever arguments are passed.

By default, this drops you into the pdb debugger. gpython has no pdb, so its
default hook raises RuntimeError unless PYTHONBREAKPOINT is '0'.`

// builtin_breakpoint implements breakpoint(*args, **kws). It looks up
// sys.breakpointhook at call time (never cached) and calls it with the
// arguments, returning whatever the hook returns. A missing hook raises
// RuntimeError("lost sys.breakpointhook") like CPython 3.15.
func builtin_breakpoint(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	const lostHook = "lost sys.breakpointhook"
	module, ok := self.(*pytypes.Module)
	if !ok || module == nil || module.Context == nil {
		return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, lostHook)
	}
	sysModule, err := module.Context.GetModule("sys")
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, lostHook)
	}
	hook, err := pytypes.GetAttrString(sysModule, "breakpointhook")
	if err != nil {
		if pytypes.IsException(pytypes.AttributeError, err) {
			return nil, pytypes.ExceptionNewf(pytypes.RuntimeError, lostHook)
		}
		return nil, err
	}
	return pytypes.Call(hook, args, kwargs)
}

const help_doc = `Define the builtin 'help'.

This is a wrapper around pydoc.help that provides a helpful message
when 'help' is typed at the Python interactive prompt.

Calling help() at the Python prompt starts an interactive help session.
Calling help(thing) prints help for the python object 'thing'.
`

// helpModuleName returns the __name__ global of a module, or fallback when it
// is missing or not a string.
func helpModuleName(module *pytypes.Module, fallback string) string {
	if module == nil {
		return fallback
	}
	if v, ok := module.Globals.Get("__name__"); ok {
		if s, ok := v.(pytypes.String); ok {
			return string(s)
		}
	}
	return fallback
}

// functionSignature formats a Python function's name and parameters the way
// pydoc displays a simple function definition.
func functionSignature(f *pytypes.Function) string {
	var params []string
	argcount := int(f.Code.Argcount)
	if argcount > len(f.Code.Varnames) {
		argcount = len(f.Code.Varnames)
	}
	params = append(params, f.Code.Varnames[:argcount]...)
	next := argcount
	if f.Code.Flags&pytypes.CO_VARARGS != 0 && next < len(f.Code.Varnames) {
		params = append(params, "*"+f.Code.Varnames[next])
		next++
	}
	if f.Code.Flags&pytypes.CO_VARKEYWORDS != 0 && next < len(f.Code.Varnames) {
		params = append(params, "**"+f.Code.Varnames[next])
	}
	return fmt.Sprintf("%s(%s)", f.Name, strings.Join(params, ", "))
}

// formatFunctionHelp renders help(f) in the same layout pydoc uses for a
// plain Python function: a Help on line, the signature and an indented doc.
func formatFunctionHelp(f *pytypes.Function, module, doc string) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Help on function %s in module %s:\n\n%s\n", f.Name, module, functionSignature(f))
	if doc != "" {
		for _, line := range strings.Split(strings.TrimRight(doc, "\n"), "\n") {
			if line == "" {
				b.WriteByte('\n')
			} else {
				fmt.Fprintf(&b, "    %s\n", line)
			}
		}
	}
	b.WriteByte('\n')
	return b.String()
}

// formatGenericHelp renders help(obj) for objects whose documentation gpython
// keeps outside a pydoc-visible class or function structure.
func formatGenericHelp(kind, name, module, doc string) string {
	var b strings.Builder
	switch {
	case module != "":
		fmt.Fprintf(&b, "Help on %s %s in module %s:\n\n", kind, name, module)
	case name != "":
		fmt.Fprintf(&b, "Help on %s %s:\n\n", kind, name)
	default:
		fmt.Fprintf(&b, "Help on %s:\n\n", kind)
	}
	if doc != "" {
		b.WriteString(doc)
		if !strings.HasSuffix(doc, "\n") {
			b.WriteByte('\n')
		}
		b.WriteByte('\n')
	}
	return b.String()
}

// objectDocInfo extracts the kind, name, module and doc string of obj from
// the Go fields where gpython stores them. Most objects do not expose a
// correct __doc__ attribute, so help reads the fields directly.
func objectDocInfo(obj pytypes.Object) (kind, name, module, doc string) {
	switch o := obj.(type) {
	case *pytypes.Method:
		kind = "built-in function"
		name = o.Name
		module = helpModuleName(o.Module, "builtins")
		if o.Doc != "" {
			return kind, name, module, o.Doc
		}
		return kind, name, module, ""
	case *pytypes.Type:
		kind = "class"
		name = o.Name
		module = "builtins"
		if v := o.NativeGetAttrOrNil("__module__"); v != nil {
			if s, ok := v.(pytypes.String); ok {
				module = string(s)
			}
		}
		return kind, name, module, o.Doc
	case *pytypes.Function:
		kind = "function"
		name = o.Name
		module = "__main__"
		if v, ok := o.Globals.Get("__name__"); ok {
			if s, ok := v.(pytypes.String); ok {
				module = string(s)
			}
		}
		if s, ok := o.Doc.(pytypes.String); ok {
			return kind, name, module, string(s)
		}
		return kind, name, module, ""
	case *pytypes.Module:
		kind = "module"
		name = helpModuleName(o, "???")
		if v, ok := o.Globals.Get("__doc__"); ok {
			if s, ok := v.(pytypes.String); ok {
				return kind, name, "", string(s)
			}
		}
		return kind, name, "", ""
	default:
		// Ask for __doc__ as a last resort. A failed lookup or a non-string
		// value means the object has no usable documentation.
		if v, err := pytypes.GetAttrString(obj, "__doc__"); err == nil {
			if s, ok := v.(pytypes.String); ok && s != "" {
				return "object", "", "", string(s)
			}
		}
		return "object", "", "", ""
	}
}

// builtin_help implements help([object]).
//
// Deviations from CPython 3.15: with no argument CPython starts pydoc's
// interactive "help>" prompt reading from stdin; gpython prints the welcome
// banner and returns None without reading stdin. With an object, gpython
// prints the stored doc string (with pydoc's layout for a plain Python
// function) rather than pydoc's full class, module and method introspection.
func builtin_help(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "help() takes at most 1 argument (%d given)", len(args))
	}
	if len(args) == 0 {
		const banner = `Welcome to Python 3.15's help utility!

If this is your first time using Python, you should definitely check out
the tutorial at https://docs.python.org/3.15/tutorial/.

This is gpython: the interactive 'help>' prompt is not available. Call
help(object) for help on an object.
`
		if err := writeBuiltin(self, banner); err != nil {
			return nil, err
		}
		return pytypes.None, nil
	}
	obj := args[0]
	kind, name, module, doc := objectDocInfo(obj)
	if kind == "function" {
		if f, ok := obj.(*pytypes.Function); ok && doc != "" {
			if err := writeBuiltin(self, formatFunctionHelp(f, module, doc)); err != nil {
				return nil, err
			}
			return pytypes.None, nil
		}
	}
	if doc == "" {
		text := fmt.Sprintf("No documentation found for %s.\n", obj.Type().Name)
		if err := writeBuiltin(self, text); err != nil {
			return nil, err
		}
		return pytypes.None, nil
	}
	if err := writeBuiltin(self, formatGenericHelp(kind, name, module, doc)); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

const copyright_doc = `interactive prompt objects for printing the license text, a list of
contributors and the copyright notice.`

// copyright_text is the copyright notice CPython 3.15 prints from
// copyright(), so the differential tests can compare the output.
const copyright_text = `Copyright (c) 2001 Python Software Foundation.
All Rights Reserved.

Copyright (c) 2000 BeOpen.com.
All Rights Reserved.

Copyright (c) 1995-2001 Corporation for National Research Initiatives.
All Rights Reserved.

Copyright (c) 1991-1995 Stichting Mathematisch Centrum, Amsterdam.
All Rights Reserved.`

// builtin_copyright prints the Python Software Foundation copyright notice
// and returns None.
func builtin_copyright(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if err := writeBuiltin(self, copyright_text); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

const credits_doc = `interactive prompt objects for printing the license text, a list of
contributors and the copyright notice.`

// credits_text is the credits text CPython 3.15 prints from credits().
const credits_text = `Thanks to CWI, CNRI, BeOpen, Zope Corporation, the Python Software
Foundation, and a cast of thousands for supporting Python
development.  See www.python.org for more information.`

// builtin_credits prints the Python contributors credits and returns None.
func builtin_credits(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if err := writeBuiltin(self, credits_text); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}

const license_doc = `interactive prompt objects for printing the license text, a list of
contributors and the copyright notice.`

// license_text is a short accurate notice for gpython. CPython 3.15 prints
// the full PSF licence history here; gpython prints this summary instead.
const license_text = `Python is distributed under the Python Software Foundation License Version 2
and other licenses. gpython is distributed under the BSD-style license in
the LICENSE file. See https://www.python.org/psf/license/ for the Python
license.
`

// builtin_license prints the licence summary and returns None.
//
// Deviation from CPython 3.15: CPython prints the complete PSF licence
// history; gpython prints a short summary naming the Python Software
// Foundation license.
func builtin_license(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if err := writeBuiltin(self, license_text); err != nil {
		return nil, err
	}
	return pytypes.None, nil
}
