// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Built-in functions
package builtin

import (
	"errors"
	"fmt"
	"io"
	"math/big"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-python/gpython/internal/compile"
	"github.com/go-python/gpython/py"
)

const builtin_doc = `Built-in functions, exceptions, and other objects.

Noteworthy: None is the 'nil' object; Ellipsis represents '...' in slices.`

// Initialise the module
func init() {
	methods := []*py.Method{
		py.MustNewMethod("__build_class__", builtin___build_class__, 0, build_class_doc),
		py.MustNewMethod("__import__", py.InternalMethodImport, 0, import_doc),
		py.MustNewMethod("abs", builtin_abs, 0, abs_doc),
		py.MustNewMethod("aiter", builtin_aiter, 0, aiter_doc),
		py.MustNewMethod("all", builtin_all, 0, all_doc),
		py.MustNewMethod("anext", builtin_anext, 0, anext_doc),
		py.MustNewMethod("any", builtin_any, 0, any_doc),
		py.MustNewMethod("ascii", builtin_ascii, 0, ascii_doc),
		py.MustNewMethod("bin", builtin_bin, 0, bin_doc),
		py.MustNewMethod("breakpoint", builtin_breakpoint, 0, breakpoint_doc),
		// py.MustNewMethod("callable", builtin_callable, 0, callable_doc),
		py.MustNewMethod("chr", builtin_chr, 0, chr_doc),
		py.MustNewMethod("compile", builtin_compile, 0, compile_doc),
		py.MustNewMethod("copyright", builtin_copyright, 0, copyright_doc),
		py.MustNewMethod("credits", builtin_credits, 0, credits_doc),
		py.MustNewMethod("delattr", builtin_delattr, 0, delattr_doc),
		py.MustNewMethod("dir", py.InternalMethodDir, 0, dir_doc),
		py.MustNewMethod("divmod", builtin_divmod, 0, divmod_doc),
		py.MustNewMethod("eval", py.InternalMethodEval, 0, eval_doc),
		py.MustNewMethod("exec", py.InternalMethodExec, 0, exec_doc),
		py.MustNewMethod("exit", builtin_exit, 0, exit_doc),
		// py.MustNewMethod("format", builtin_format, 0, format_doc),
		py.MustNewMethod("getattr", builtin_getattr, 0, getattr_doc),
		py.MustNewMethod("globals", py.InternalMethodGlobals, 0, globals_doc),
		py.MustNewMethod("hasattr", builtin_hasattr, 0, hasattr_doc),
		py.MustNewMethod("hash", builtin_hash, 0, hash_doc),
		py.MustNewMethod("help", builtin_help, 0, help_doc),
		py.MustNewMethod("hex", builtin_hex, 0, hex_doc),
		// py.MustNewMethod("id", builtin_id, 0, id_doc),
		py.MustNewMethod("input", builtin_input, 0, input_doc),
		py.MustNewMethod("isinstance", builtin_isinstance, 0, isinstance_doc),
		py.MustNewMethod("issubclass", builtin_issubclass, 0, issubclass_doc),
		py.MustNewMethod("iter", builtin_iter, 0, iter_doc),
		py.MustNewMethod("len", builtin_len, 0, len_doc),
		py.MustNewMethod("license", builtin_license, 0, license_doc),
		py.MustNewMethod("locals", py.InternalMethodLocals, 0, locals_doc),
		py.MustNewMethod("max", builtin_max, 0, max_doc),
		py.MustNewMethod("min", builtin_min, 0, min_doc),
		py.MustNewMethod("next", builtin_next, 0, next_doc),
		py.MustNewMethod("open", builtin_open, 0, open_doc),
		py.MustNewMethod("oct", builtin_oct, 0, oct_doc),
		py.MustNewMethod("ord", builtin_ord, 0, ord_doc),
		py.MustNewMethod("pow", builtin_pow, 0, pow_doc),
		py.MustNewMethod("print", builtin_print, 0, print_doc),
		py.MustNewMethod("quit", builtin_quit, 0, quit_doc),
		py.MustNewMethod("repr", builtin_repr, 0, repr_doc),
		py.MustNewMethod("round", builtin_round, 0, round_doc),
		py.MustNewMethod("setattr", builtin_setattr, 0, setattr_doc),
		py.MustNewMethod("sorted", builtin_sorted, 0, sorted_doc),
		py.MustNewMethod("sum", builtin_sum, 0, sum_doc),
		py.MustNewMethod("vars", py.InternalMethodVars, 0, vars_doc),
	}
	globals := py.NewStringDictFromItems(py.DictItem{Key: "None", Value: py.None}, py.DictItem{Key: "Ellipsis", Value: py.Ellipsis}, py.DictItem{Key: "False", Value: py.False}, py.DictItem{Key: "True", Value: py.True}, py.DictItem{Key: "bool", Value: py.BoolType}, py.DictItem{
		// "memoryview":     py.MemoryViewType,
		// "bytearray":      py.ByteArrayType,
		Key: "bytes", Value: py.BytesType}, py.DictItem{Key: "classmethod", Value: py.ClassMethodType}, py.DictItem{Key: "complex", Value: py.ComplexType}, py.DictItem{Key: "dict", Value: py.StringDictType}, py.DictItem{ // FIXME
		Key: "enumerate", Value: py.EnumerateType}, py.DictItem{Key: "filter", Value: py.FilterType}, py.DictItem{Key: "float", Value: py.FloatType}, py.DictItem{Key: "frozenset", Value: py.FrozenSetType}, py.DictItem{
		Key: "property", Value: py.PropertyType}, py.DictItem{
		Key: "int", Value: py.IntType}, py.DictItem{ // FIXME LongType?
		Key: "list", Value: py.ListType}, py.DictItem{Key: "map", Value: py.MapType}, py.DictItem{Key: "object", Value: py.ObjectType}, py.DictItem{Key: "range", Value: py.RangeType}, py.DictItem{
		// "reversed":       py.ReversedType,
		Key: "set", Value: py.SetType}, py.DictItem{Key: "slice", Value: py.SliceType}, py.DictItem{Key: "staticmethod", Value: py.StaticMethodType}, py.DictItem{Key: "str", Value: py.StringType}, py.DictItem{
		// "super":          py.SuperType,
		Key: "tuple", Value: py.TupleType}, py.DictItem{Key: "type", Value: py.TypeType}, py.DictItem{Key: "zip", Value: py.ZipType}, py.DictItem{

		// Exceptions
		Key: "ArithmeticError", Value: py.ArithmeticError}, py.DictItem{Key: "AssertionError", Value: py.AssertionError}, py.DictItem{Key: "AttributeError", Value: py.AttributeError}, py.DictItem{Key: "BaseException", Value: py.BaseException}, py.DictItem{Key: "BaseExceptionGroup", Value: py.BaseExceptionGroup}, py.DictItem{Key: "BlockingIOError", Value: py.BlockingIOError}, py.DictItem{Key: "BrokenPipeError", Value: py.BrokenPipeError}, py.DictItem{Key: "BufferError", Value: py.BufferError}, py.DictItem{Key: "BytesWarning", Value: py.BytesWarning}, py.DictItem{Key: "ChildProcessError", Value: py.ChildProcessError}, py.DictItem{Key: "ConnectionAbortedError", Value: py.ConnectionAbortedError}, py.DictItem{Key: "ConnectionError", Value: py.ConnectionError}, py.DictItem{Key: "ConnectionRefusedError", Value: py.ConnectionRefusedError}, py.DictItem{Key: "ConnectionResetError", Value: py.ConnectionResetError}, py.DictItem{Key: "DeprecationWarning", Value: py.DeprecationWarning}, py.DictItem{Key: "EOFError", Value: py.EOFError}, py.DictItem{Key: "EncodingWarning", Value: py.EncodingWarning}, py.DictItem{Key: "EnvironmentError", Value: py.OSError}, py.DictItem{Key: "Exception", Value: py.ExceptionType}, py.DictItem{Key: "ExceptionGroup", Value: py.ExceptionGroup}, py.DictItem{Key: "FileExistsError", Value: py.FileExistsError}, py.DictItem{Key: "FileNotFoundError", Value: py.FileNotFoundError}, py.DictItem{Key: "FloatingPointError", Value: py.FloatingPointError}, py.DictItem{Key: "FutureWarning", Value: py.FutureWarning}, py.DictItem{Key: "GeneratorExit", Value: py.GeneratorExit}, py.DictItem{Key: "IOError", Value: py.OSError}, py.DictItem{Key: "ImportError", Value: py.ImportError}, py.DictItem{Key: "ImportWarning", Value: py.ImportWarning}, py.DictItem{Key: "IndentationError", Value: py.IndentationError}, py.DictItem{Key: "IndexError", Value: py.IndexError}, py.DictItem{Key: "InterruptedError", Value: py.InterruptedError}, py.DictItem{Key: "IsADirectoryError", Value: py.IsADirectoryError}, py.DictItem{Key: "KeyError", Value: py.KeyError}, py.DictItem{Key: "KeyboardInterrupt", Value: py.KeyboardInterrupt}, py.DictItem{Key: "LookupError", Value: py.LookupError}, py.DictItem{Key: "MemoryError", Value: py.MemoryError}, py.DictItem{Key: "ModuleNotFoundError", Value: py.ModuleNotFoundError}, py.DictItem{Key: "NameError", Value: py.NameError}, py.DictItem{Key: "NotADirectoryError", Value: py.NotADirectoryError}, py.DictItem{Key: "NotImplemented", Value: py.NotImplemented}, py.DictItem{Key: "NotImplementedError", Value: py.NotImplementedError}, py.DictItem{Key: "OSError", Value: py.OSError}, py.DictItem{Key: "OverflowError", Value: py.OverflowError}, py.DictItem{Key: "PendingDeprecationWarning", Value: py.PendingDeprecationWarning}, py.DictItem{Key: "PermissionError", Value: py.PermissionError}, py.DictItem{Key: "ProcessLookupError", Value: py.ProcessLookupError}, py.DictItem{Key: "PythonFinalizationError", Value: py.PythonFinalizationError}, py.DictItem{Key: "RecursionError", Value: py.RecursionError}, py.DictItem{Key: "ReferenceError", Value: py.ReferenceError}, py.DictItem{Key: "ResourceWarning", Value: py.ResourceWarning}, py.DictItem{Key: "RuntimeError", Value: py.RuntimeError}, py.DictItem{Key: "RuntimeWarning", Value: py.RuntimeWarning}, py.DictItem{Key: "StopAsyncIteration", Value: py.StopAsyncIteration}, py.DictItem{Key: "StopIteration", Value: py.StopIteration}, py.DictItem{Key: "SyntaxError", Value: py.SyntaxError}, py.DictItem{Key: "SyntaxWarning", Value: py.SyntaxWarning}, py.DictItem{Key: "SystemError", Value: py.SystemError}, py.DictItem{Key: "SystemExit", Value: py.SystemExit}, py.DictItem{Key: "TabError", Value: py.TabError}, py.DictItem{Key: "TimeoutError", Value: py.TimeoutError}, py.DictItem{Key: "TypeError", Value: py.TypeError}, py.DictItem{Key: "UnboundLocalError", Value: py.UnboundLocalError}, py.DictItem{Key: "UnicodeDecodeError", Value: py.UnicodeDecodeError}, py.DictItem{Key: "UnicodeEncodeError", Value: py.UnicodeEncodeError}, py.DictItem{Key: "UnicodeError", Value: py.UnicodeError}, py.DictItem{Key: "UnicodeTranslateError", Value: py.UnicodeTranslateError}, py.DictItem{Key: "UnicodeWarning", Value: py.UnicodeWarning}, py.DictItem{Key: "UserWarning", Value: py.UserWarning}, py.DictItem{Key: "ValueError", Value: py.ValueError}, py.DictItem{Key: "Warning", Value: py.Warning}, py.DictItem{Key: "ZeroDivisionError", Value: py.ZeroDivisionError})

	py.RegisterModule(&py.ModuleImpl{
		Info: py.ModuleInfo{
			Name:  "builtins",
			Doc:   builtin_doc,
			Flags: py.ShareModule,
		},
		Methods: methods,
		Globals: globals,
	})
}

const print_doc = `print(value, ..., sep=' ', end='\\n', file=sys.stdout, flush=False)

Prints the values to a stream, or to sys.stdout by default.
Optional keyword arguments:
file:  a file-like object (stream); defaults to the current sys.stdout.
sep:   string inserted between values, default a space.
end:   string appended after the last value, default a newline.
flush: whether to forcibly flush the stream.`

func builtin_print(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	var (
		sepObj py.Object = py.String(" ")
		endObj py.Object = py.String("\n")
		flush  py.Object
	)
	sysModule, err := self.(*py.Module).Context.GetModule("sys")
	if err != nil {
		return nil, err
	}
	stdout, _ := sysModule.Globals.Get("stdout")
	kwlist := []string{"sep", "end", "file", "flush"}
	err = py.ParseTupleAndKeywords(nil, kwargs, "|ssOO:print", kwlist, &sepObj, &endObj, &stdout, &flush)
	if err != nil {
		return nil, err
	}
	sep := sepObj.(py.String)
	end := endObj.(py.String)

	write, err := py.GetAttrString(stdout, "write")
	if err != nil {
		return nil, err
	}

	for i, v := range args {
		v, err := py.Str(v)
		if err != nil {
			return nil, err
		}

		_, err = py.Call(write, py.Tuple{v}, py.StringDict{})
		if err != nil {
			return nil, err
		}

		if i != len(args)-1 {
			_, err = py.Call(write, py.Tuple{sep}, py.StringDict{})
			if err != nil {
				return nil, err
			}
		}
	}

	_, err = py.Call(write, py.Tuple{end}, py.StringDict{})
	if err != nil {
		return nil, err
	}

	if shouldFlush, _ := py.MakeBool(flush); shouldFlush == py.True {
		fflush, err := py.GetAttrString(stdout, "flush")
		if err == nil {
			return py.Call(fflush, nil, py.StringDict{})
		}
	}

	return py.None, nil
}

const repr_doc = `repr(object) -> string

Return the canonical string representation of the object.
For most object types, eval(repr(object)) == object.`

func builtin_repr(self py.Object, obj py.Object) (py.Object, error) {
	return py.Repr(obj)
}

const pow_doc = `pow(x, y[, z]) -> number

With two arguments, equivalent to x**y.  With three arguments,
equivalent to (x**y) % z, but may be more efficient (e.g. for ints).`

func builtin_pow(self py.Object, args py.Tuple) (py.Object, error) {
	var v, w, z py.Object
	z = py.None
	err := py.UnpackTuple(args, py.StringDict{}, "pow", 2, 3, &v, &w, &z)
	if err != nil {
		return nil, err
	}
	return py.Pow(v, w, z)
}

const abs_doc = `"abs(number) -> number

Return the absolute value of the argument.`

func builtin_abs(self, v py.Object) (py.Object, error) {
	return py.Abs(v)
}

const all_doc = `all(iterable) -> bool

Return True if bool(x) is True for all values x in the iterable.
If the iterable is empty, return True.
`

func builtin_all(self, seq py.Object) (py.Object, error) {
	iter, err := py.Iter(seq)
	if err != nil {
		return nil, err
	}
	for {
		item, err := py.Next(iter)
		if err != nil {
			if py.IsException(py.StopIteration, err) {
				break
			}
			return nil, err
		}
		ok, err := py.ObjectIsTrue(item)
		if err != nil {
			return nil, err
		}
		if !ok {
			return py.False, nil
		}
	}
	return py.True, nil
}

const any_doc = `any(iterable) -> bool

Return True if bool(x) is True for any x in the iterable.
If the iterable is empty, Py_RETURN_FALSE."`

func builtin_any(self, seq py.Object) (py.Object, error) {
	iter, err := py.Iter(seq)
	if err != nil {
		return nil, err
	}
	for {
		item, err := py.Next(iter)
		if err != nil {
			if py.IsException(py.StopIteration, err) {
				break
			}
			return nil, err
		}
		ok, err := py.ObjectIsTrue(item)
		if err != nil {
			return nil, err
		}
		if ok {
			return py.True, nil
		}
	}
	return py.False, nil
}

const ascii_doc = `Return an ASCII-only representation of an object.

As repr(), return a string containing a printable representation of an
object, but escape the non-ASCII characters in the string returned by
repr() using \\x, \\u or \\U escapes. This generates a string similar
to that returned by repr() in Python 2.
`

func builtin_ascii(self, o py.Object) (py.Object, error) {
	reprObj, err := py.Repr(o)
	if err != nil {
		return nil, err
	}
	repr := reprObj.(py.String)
	out := py.StringEscape(repr, true)
	return py.String(out), err
}

const bin_doc = `Return the binary representation of an integer.

>>> bin(2796202)
'0b1010101010101010101010'
`

func builtin_bin(self, o py.Object) (py.Object, error) {
	bigint, ok := py.ConvertToBigInt(o)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "'%s' object cannot be interpreted as an integer", o.Type().Name)
	}

	value := (*big.Int)(bigint)
	var out string
	if value.Sign() < 0 {
		value = new(big.Int).Abs(value)
		out = fmt.Sprintf("-0b%b", value)
	} else {
		out = fmt.Sprintf("0b%b", value)
	}
	return py.String(out), nil
}

const round_doc = `round(number[, ndigits]) -> number

Round a number to a given precision in decimal digits (default 0 digits).
This returns an int when called with one argument, otherwise the
same type as the number. ndigits may be negative.`

func builtin_round(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	var number, ndigits py.Object
	ndigits = py.Int(0)
	// var kwlist = []string{"number", "ndigits"}
	// FIXME py.ParseTupleAndKeywords(args, kwargs, "O|O:round", kwlist, &number, &ndigits)
	err := py.UnpackTuple(args, py.StringDict{}, "round", 1, 2, &number, &ndigits)
	if err != nil {
		return nil, err
	}

	numberRounder, ok := number.(py.I__round__)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "type %s doesn't define __round__ method", number.Type().Name)
	}

	return numberRounder.M__round__(ndigits)
}

const build_class_doc = `__build_class__(func, name, *bases, metaclass=None, **kwds) -> class

Internal helper function used by the class statement.`

func builtin___build_class__(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	// fmt.Printf("__build_class__(self=%#v, args=%#v, kwargs=%#v\n", self, args, kwargs)
	var prep, cell, cls py.Object
	var mkw, ns py.StringDict
	var meta, winner *py.Type
	var isclass bool
	var err error

	if len(args) < 2 {
		return nil, py.ExceptionNewf(py.TypeError, "__build_class__: not enough arguments")
	}

	// Better be callable
	fn, ok := args[0].(*py.Function)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "__build__class__: func must be a function")
	}

	name := args[1].(py.String)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "__build_class__: name is not a string")
	}
	bases := args[2:]
	// PEP 560: a base that is not a type can supply __mro_entries__(bases)
	// to replace itself with the real base classes. PEP 585 GenericAlias and
	// PEP 604 unions use it, so `class C(list[int])` and a generic base such
	// as `class C[T](Base[T])` resolve to list and Base. When every base is
	// already a type the original slice is left untouched.
	bases, err = builtinResolveMroEntries(bases)
	if err != nil {
		return nil, err
	}

	if !kwargs.IsZero() {
		mkw = kwargs.Copy()             // Don't modify kwds passed in!
		meta, _ := mkw.Get("metaclass") // _PyDict_GetItemId(mkw, &PyId_metaclass)
		if meta != nil {
			mkw.Delete("metaclass")
			// metaclass is explicitly given, check if it's indeed a class
			_, isclass = meta.(*py.Type)
		}
	}
	if meta == nil {
		// if there are no bases, use type:
		if len(bases) == 0 {
			meta = py.TypeType
		} else {
			// else get the type of the first base
			meta = bases[0].Type()
		}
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
		}
	}
	// else: meta is not a class, so we cannot do the metaclass
	// calculation, so we will use the explicitly given object as it is
	prep, _ = meta.Type().Dict.Get("___prepare__") // FIXME should be using _PyObject_GetAttr
	if prep == nil {
		ns = py.NewStringDict()
	} else {
		nsObj, err := py.Call(prep, py.Tuple{name, bases}, mkw)
		if err != nil {
			return nil, err
		}
		ns = nsObj.(py.StringDict)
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
	if fn.Code.Argcount == 1 && len(fn.Code.Varnames) > 0 && fn.Code.Varnames[0] == "__locals__" {
		cell, err = fn.CallInLocals(ns, py.Tuple{py.Object(ns)}, py.StringDict{})
	} else {
		cell, err = fn.Context.RunCode(fn.Code, fn.Globals, ns, fn.Closure)
	}
	if err != nil {
		return nil, err
	}

	// fmt.Printf("result = %#v err = %s\n", cell, err)
	// fmt.Printf("locals = %#v\n", locals)
	// fmt.Printf("ns = %#v\n", ns)
	if cell != nil {
		// fmt.Printf("Calling %v\n", meta)
		cls, err = py.Call(meta, py.Tuple{name, bases, ns}, mkw)
		if err != nil {
			return nil, err
		}
		if c, ok := cell.(*py.Cell); ok {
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
func builtinResolveMroEntries(bases py.Tuple) (py.Tuple, error) {
	needs := false
	for _, base := range bases {
		if _, ok := base.(*py.Type); !ok {
			needs = true
			break
		}
	}
	if !needs {
		return bases, nil
	}
	resolved := make(py.Tuple, 0, len(bases))
	for _, base := range bases {
		if _, ok := base.(*py.Type); ok {
			resolved = append(resolved, base)
			continue
		}
		attr, err := py.GetAttrString(base, "__mro_entries__")
		if err != nil {
			if py.IsException(py.AttributeError, err) {
				// Leave the base in place so the existing best_base check
				// reports "bases must be types".
				resolved = append(resolved, base)
				continue
			}
			return nil, err
		}
		entriesObj, err := py.Call(attr, py.Tuple{bases}, py.NewStringDict())
		if err != nil {
			return nil, err
		}
		entries, ok := entriesObj.(py.Tuple)
		if !ok {
			return nil, py.ExceptionNewf(py.TypeError, "__mro_entries__ must return a tuple")
		}
		resolved = append(resolved, entries...)
	}
	return resolved, nil
}

const next_doc = `next(iterator[, default])

Return the next item from the iterator. If default is given and the iterator
is exhausted, it is returned instead of raising StopIteration.`

func builtin_next(self py.Object, args py.Tuple) (res py.Object, err error) {
	var it, def py.Object

	err = py.UnpackTuple(args, py.StringDict{}, "next", 1, 2, &it, &def)
	if err != nil {
		return nil, err
	}

	res, err = py.Next(it)
	if err != nil && def != nil && py.IsException(py.StopIteration, err) {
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

const open_doc = `open(name[, mode[, buffering]]) -> file object

Open a file using the file() type, returns a file object.  This is the
preferred way to open a file.  See file.__doc__ for further information.`

func builtin_open(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	kwlist := []string{
		"file",
		"mode",
		"buffering",
		"encoding",
		"errors",
		"newline",
		"closefd",
		"opener",
	}

	var (
		filename  py.Object
		mode      py.Object = py.String("r")
		buffering py.Object = py.Int(-1)
		encoding  py.Object = py.None
		errors    py.Object = py.None
		newline   py.Object = py.None
		closefd   py.Object = py.Bool(true)
		opener    py.Object = py.None
	)

	err := py.ParseTupleAndKeywords(args, kwargs, "s|sizzzpO:open", kwlist,
		&filename,
		&mode,
		&buffering,
		&encoding,
		&errors,
		&newline,
		&closefd,
		&opener)
	if err != nil {
		return nil, err
	}

	if encoding != py.None && encoding.(py.String) != py.String("utf-8") {
		return nil, py.ExceptionNewf(py.NotImplementedError, "encoding not implemented yet")
	}

	if errors != py.None {
		return nil, py.ExceptionNewf(py.NotImplementedError, "errors not implemented yet")
	}

	if newline != py.None {
		return nil, py.ExceptionNewf(py.NotImplementedError, "newline not implemented yet")
	}

	if opener != py.None {
		return nil, py.ExceptionNewf(py.NotImplementedError, "opener not implemented yet")
	}

	return py.OpenFile(string(filename.(py.String)),
		string(mode.(py.String)),
		int(buffering.(py.Int)))
}

const oct_doc = `oct(number) -> string

Return the octal representation of an integer.

   >>> oct(342391)
   '0o1234567'
`

func builtin_oct(self, v py.Object) (py.Object, error) {
	var (
		i   int64
		err error
	)
	switch v := v.(type) {
	case *py.BigInt:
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
		return py.String(str), nil
	case py.IGoInt64:
		i, err = v.GoInt64()
	case py.IGoInt:
		var vv int
		vv, err = v.GoInt()
		i = int64(vv)
	default:
		return nil, py.ExceptionNewf(py.TypeError, "'%s' object cannot be interpreted as an integer", v.Type().Name)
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
	return py.String(str), nil
}

const ord_doc = `ord(c) -> integer

Return the integer ordinal of a one-character string.`

func builtin_ord(self, obj py.Object) (py.Object, error) {
	var size int
	switch x := obj.(type) {
	case py.Bytes:
		size = len(x)
		if size == 1 {
			return py.Int(x[0]), nil
		}
	case py.String:
		size = len(x)
		rune, runeSize := utf8.DecodeRuneInString(string(x))
		if size == runeSize && rune != utf8.RuneError {
			return py.Int(rune), nil
		}
	//case py.ByteArray:
	// XXX Hopefully this is temporary
	// FIXME implement
	// size = PyByteArray_GET_SIZE(obj)
	// if size == 1 {
	// 	ord = (long)((char) * PyByteArray_AS_STRING(obj))
	// 	return PyLong_FromLong(ord)
	// }
	default:
		return nil, py.ExceptionNewf(py.TypeError, "ord() expected string of length 1, but %s found", obj.Type().Name)
	}

	return nil, py.ExceptionNewf(py.TypeError, "ord() expected a character, but string of length %d found", size)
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
func builtin_getattr(self py.Object, args py.Tuple) (py.Object, error) {
	var v, result, dflt py.Object
	var name py.Object

	err := py.UnpackTuple(args, py.StringDict{}, "getattr", 2, 3, &v, &name, &dflt)
	if err != nil {
		return nil, err
	}

	result, err = py.GetAttr(v, name)
	if err != nil {
		if dflt == nil || !py.IsException(py.AttributeError, err) {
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
func builtin_hasattr(self py.Object, args py.Tuple) (py.Object, error) {
	var v py.Object
	var name py.Object
	err := py.UnpackTuple(args, py.StringDict{}, "hasattr", 2, 2, &v, &name)
	if err != nil {
		return nil, err
	}
	_, err = py.GetAttr(v, name)
	if err != nil && !py.IsException(py.AttributeError, err) {
		return nil, err
	}
	return py.NewBool(err == nil), nil
}

const setattr_doc = `setattr(object, name, value)

Set a named attribute on an object; setattr(x, 'y', v) is equivalent to
"x.y = v".`

func builtin_setattr(self py.Object, args py.Tuple) (py.Object, error) {
	var v py.Object
	var name py.Object
	var value py.Object

	err := py.UnpackTuple(args, py.StringDict{}, "setattr", 3, 3, &v, &name, &value)
	if err != nil {
		return nil, err
	}

	return py.SetAttr(v, name, value)
}

// Reads the source as a string
func source_as_string(cmd py.Object, funcname, what string /*, PyCompilerFlags *cf */) (string, error) {
	// FIXME only understands strings, not bytes etc at the moment
	if str, ok := cmd.(py.String); ok {
		// FIXME cf->cf_flags |= PyCF_IGNORE_COOKIE;
		return string(str), nil
	}
	// } else if (!PyObject_CheckReadBuffer(cmd)) {
	return "", py.ExceptionNewf(py.TypeError, "%s() arg 1 must be a %s object", funcname, what)
	// } else if (PyObject_AsReadBuffer(cmd, (const void **)&str, &size) < 0) {
	// 	return nil;
}

const delattr_doc = `Deletes the named attribute from the given object.

delattr(x, 'y') is equivalent to  "del x.y"
`

func builtin_delattr(self py.Object, args py.Tuple) (py.Object, error) {
	var v py.Object
	var name py.Object

	err := py.UnpackTuple(args, py.StringDict{}, "delattr", 2, 2, &v, &name)
	if err != nil {
		return nil, err
	}

	err = py.DeleteAttr(v, name)
	if err != nil {
		return nil, err
	}
	return py.None, nil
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

func builtin_compile(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	// FIXME lots of unsupported stuff here!
	var filename py.Object
	var startstr py.Object
	// var mode = -1
	var dont_inherit py.Object = py.Int(0)
	var supplied_flags py.Object = py.Int(0)
	var optimizeInt py.Object = py.Int(-1)
	//is_ast := false
	// var cf PyCompilerFlags
	var cmd py.Object
	kwlist := []string{"source", "filename", "mode", "flags", "dont_inherit", "optimize"}
	// start := []int{Py_file_input, Py_eval_input, Py_single_input}
	var result py.Object

	err := py.ParseTupleAndKeywords(args, kwargs, "Oss|iii:compile", kwlist,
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
	// 	return nil, py.ExceptionNewf(py.ValueError, "compile(): unrecognised flags")
	// }
	// XXX Warn if (supplied_flags & PyCF_MASK_OBSOLETE) != 0?

	optimize := int(optimizeInt.(py.Int))
	if optimize < -1 || optimize > 2 {
		return nil, py.ExceptionNewf(py.ValueError, "compile(): invalid optimize value")
	}

	// if dont_inherit.(py.Int) != 0 {
	// PyEval_MergeCompilerFlags(&cf)
	// }

	// switch string(startstr.(py.String)) {
	// case "exec":
	// 	mode = 0
	// case "eval":
	// 	mode = 1
	// case "single":
	// 	mode = 2
	// default:
	// 	return nil, py.ExceptionNewf(py.ValueError, "compile() arg 3 must be 'exec', 'eval' or 'single'")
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
	// result = py.CompileStringExFlags(str, filename, start[mode], &cf, optimize)
	result, err = compile.Compile(str, string(filename.(py.String)), py.CompileMode(startstr.(py.String)), int(supplied_flags.(py.Int)), dont_inherit.(py.Int) != 0)
	if err != nil {
		return nil, err
	}
	// }

	return result, nil
}

const divmod_doc = `divmod(x, y) -> (quotient, remainder)

Return the tuple ((x-x%y)/y, x%y).  Invariant: div*y + mod == x.`

func builtin_divmod(self py.Object, args py.Tuple) (py.Object, error) {
	var x, y py.Object
	err := py.UnpackTuple(args, py.StringDict{}, "divmod", 2, 2, &x, &y)
	if err != nil {
		return nil, err
	}
	q, r, err := py.DivMod(x, y)
	if err != nil {
		return nil, err
	}
	return py.Tuple{q, r}, nil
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

func builtin_hex(self, v py.Object) (py.Object, error) {
	var (
		i   int64
		err error
	)
	switch v := v.(type) {
	case *py.BigInt:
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
		return py.String(str), nil
	case py.IGoInt64:
		i, err = v.GoInt64()
	case py.IGoInt:
		var vv int
		vv, err = v.GoInt()
		i = int64(vv)
	default:
		return nil, py.ExceptionNewf(py.TypeError, "'%s' object cannot be interpreted as an integer", v.Type().Name)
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
	return py.String(str), nil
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
func isinstance(obj py.Object, classOrTuple py.Object) (py.Bool, error) {
	switch class_tuple := classOrTuple.(type) {
	case py.Tuple:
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
	case *py.GenericAlias:
		return false, py.ExceptionNewf(py.TypeError, "isinstance() argument 2 cannot be a parameterized generic")
	case *py.UnionType:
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
		// `classOrTuple.Type().ObjectType != py.TypeType`, which only
		// rejected a list because a Go type's ObjectType was set to its
		// BASE rather than to its metatype; once NewTypeFlags set the
		// metatype that check stopped rejecting `isinstance(1, [A])`
		// (found by the phase 1 smoke test through builtin.py line 230).
		// Ask the value itself instead.
		class, ok := classOrTuple.(*py.Type)
		if !ok {
			return false, py.ExceptionNewf(py.TypeError, "isinstance() arg 2 must be a type, a tuple of types, or a union")
		}
		if obj.Type().IsSubtype(class) {
			return true, nil
		}
		return false, nil
	}
}

func builtin_isinstance(self py.Object, args py.Tuple) (py.Object, error) {
	var obj py.Object
	var classOrTuple py.Object
	err := py.UnpackTuple(args, py.StringDict{}, "isinstance", 2, 2, &obj, &classOrTuple)
	if err != nil {
		return nil, err
	}

	return isinstance(obj, classOrTuple)
}

// issubclass implements the issubclass() builtin, added with phase 27 so the
// PEP 604 union probes work. It accepts a type, a tuple of classes or a
// types.UnionType and reports CPython 3.15's error texts for non-classes and
// subscripted generics.
func issubclass(sub, classOrTuple py.Object) (py.Bool, error) {
	subType, ok := sub.(*py.Type)
	if !ok {
		return false, py.ExceptionNewf(py.TypeError, "issubclass() arg 1 must be a class")
	}
	switch class := classOrTuple.(type) {
	case *py.Type:
		return py.NewBool(subType.IsSubtype(class)), nil
	case py.Tuple:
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
	case *py.GenericAlias:
		return false, py.ExceptionNewf(py.TypeError, "issubclass() argument 2 cannot be a parameterized generic")
	case *py.UnionType:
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
		return false, py.ExceptionNewf(py.TypeError, "issubclass() arg 2 must be a class, a tuple of classes, or a union")
	}
}

func builtin_issubclass(self py.Object, args py.Tuple) (py.Object, error) {
	var sub py.Object
	var classOrTuple py.Object
	err := py.UnpackTuple(args, py.StringDict{}, "issubclass", 2, 2, &sub, &classOrTuple)
	if err != nil {
		return nil, err
	}
	return issubclass(sub, classOrTuple)
}

// builtin_hash implements hash(object) through py.Hash. gpython's hash values
// are stable in-process and satisfy equal-objects-hash-equal, but are not
// CPython's randomised string hashes; see py.Hash.
func builtin_hash(self py.Object, args py.Tuple) (py.Object, error) {
	var obj py.Object
	err := py.UnpackTuple(args, py.StringDict{}, "hash", 1, 1, &obj)
	if err != nil {
		return nil, err
	}
	return py.Hash(obj)
}

const iter_doc = `iter(iterable) -> iterator
iter(callable, sentinel) -> iterator

Get an iterator from an object.  In the first form, the argument must
supply its own iterator, or be a sequence.
In the second form, the callable is called until it returns the sentinel.
`

func builtin_iter(self py.Object, args py.Tuple) (py.Object, error) {
	nArgs := len(args)
	if nArgs < 1 {
		return nil, py.ExceptionNewf(py.TypeError,
			"iter expected at least 1 arguments, got %d",
			nArgs)
	} else if nArgs > 2 {
		return nil, py.ExceptionNewf(py.TypeError,
			"iter expected at most 2 arguments, got %d",
			nArgs)
	}

	v := args[0]
	if nArgs == 1 {
		return py.Iter(v)
	}
	_, ok := v.(*py.Function)
	sentinel := args[1]
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError,
			"iter(v, w): v must be callable")
	}
	return py.NewCallIterator(v, sentinel), nil
}

// For code see internal/vm/builtin.go

const len_doc = `len(object) -> integer

Return the number of items of a sequence or mapping.`

func builtin_len(self, v py.Object) (py.Object, error) {
	return py.Len(v)
}

const max_doc = `
max(iterable, *[, default=obj, key=func]) -> value
max(arg1, arg2, *args, *[, key=func]) -> value

With a single iterable argument, return its biggest item. The
default keyword-only argument specifies an object to return if
the provided iterable is empty.
With two or more arguments, return the largest argument.`

func builtin_max(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	return min_max(args, kwargs, "max")
}

const min_doc = `
min(iterable, *[, default=obj, key=func]) -> value
min(arg1, arg2, *args, *[, key=func]) -> value

With a single iterable argument, return its smallest item. The
default keyword-only argument specifies an object to return if
the provided iterable is empty.
With two or more arguments, return the smallest argument.`

func builtin_min(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	return min_max(args, kwargs, "min")
}

func min_max(args py.Tuple, kwargs py.StringDict, name string) (py.Object, error) {
	kwlist := []string{"key", "default"}
	positional := len(args)
	var format string
	var values py.Object
	var cmp func(a py.Object, b py.Object) (py.Object, error)
	if name == "min" {
		format = "|$OO:min"
		cmp = py.Le
	} else if name == "max" {
		format = "|$OO:max"
		cmp = py.Ge
	}
	var defaultValue py.Object
	var keyFunc py.Object
	var maxVal, maxItem py.Object
	var kf *py.Function

	if positional > 1 {
		values = args
	} else {
		err := py.UnpackTuple(args, py.StringDict{}, name, 1, 1, &values)
		if err != nil {
			return nil, err
		}
	}
	err := py.ParseTupleAndKeywords(nil, kwargs, format, kwlist, &keyFunc, &defaultValue)
	if err != nil {
		return nil, err
	}
	if keyFunc == py.None {
		keyFunc = nil
	}
	if keyFunc != nil {
		var ok bool
		kf, ok = keyFunc.(*py.Function)
		if !ok {
			return nil, py.ExceptionNewf(py.TypeError, "'%s' object is not callable", keyFunc.Type())
		}
	}
	if defaultValue != nil {
		maxItem = defaultValue
		if keyFunc != nil {
			maxVal, err = py.Call(kf, py.Tuple{defaultValue}, py.StringDict{})
			if err != nil {
				return nil, err
			}
		} else {
			maxVal = defaultValue
		}
	}
	iter, err := py.Iter(values)
	if err != nil {
		return nil, err
	}

	for {
		item, err := py.Next(iter)
		if err != nil {
			if py.IsException(py.StopIteration, err) {
				break
			}
			return nil, err
		}
		if maxVal == nil {
			if keyFunc != nil {
				maxVal, err = py.Call(kf, py.Tuple{item}, py.StringDict{})
				if err != nil {
					return nil, err
				}
			} else {
				maxVal = item
			}
			maxItem = item
		} else {
			var compareVal py.Object
			if keyFunc != nil {
				compareVal, err = py.Call(kf, py.Tuple{item}, py.StringDict{})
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
			if changed == py.True {
				maxVal = compareVal
				maxItem = item
			}
		}

	}

	if maxItem == nil {
		return nil, py.ExceptionNewf(py.ValueError, "%s() arg is an empty sequence", name)
	}

	return maxItem, nil
}

const chr_doc = `chr(i) -> Unicode character

Return a Unicode string of one character with ordinal i; 0 <= i <= 0x10ffff.`

func builtin_chr(self py.Object, args py.Tuple) (py.Object, error) {
	var xObj py.Object

	err := py.ParseTuple(args, "i:chr", &xObj)
	if err != nil {
		return nil, err
	}

	x := xObj.(py.Int)
	if x < 0 || x >= 0x110000 {
		return nil, py.ExceptionNewf(py.ValueError, "chr() arg not in range(0x110000)")
	}
	buf := make([]byte, 8)
	n := utf8.EncodeRune(buf, rune(x))
	return py.String(buf[:n]), nil
}

const input_doc = `input([prompt]) -> string

Read a string from standard input.  The trailing newline is stripped.
The prompt string, if given, is printed to standard output without a
trailing newline before reading input.
If the user hits EOF (*nix: Ctrl-D, Windows: Ctrl-Z+Return), raise EOFError.`

func builtin_input(self py.Object, args py.Tuple) (py.Object, error) {
	var prompt py.Object = py.None

	err := py.UnpackTuple(args, py.StringDict{}, "input", 0, 1, &prompt)
	if err != nil {
		return nil, err
	}

	// Use InputHook if available (e.g., in REPL mode)
	if py.InputHook != nil {
		promptStr := ""
		if prompt != py.None {
			s, ok := prompt.(py.String)
			if !ok {
				return nil, py.ExceptionNewf(py.TypeError, "input() prompt must be a string")
			}
			promptStr = string(s)
		}
		line, err := py.InputHook(promptStr)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, py.ExceptionNewf(py.EOFError, "EOF when reading a line")
			}
			return nil, err
		}
		return py.String(line), nil
	}

	sysModule, err := self.(*py.Module).Context.GetModule("sys")
	if err != nil {
		return nil, err
	}

	stdin, _ := sysModule.Globals.Get("stdin")
	stdout, _ := sysModule.Globals.Get("stdout")

	if prompt != py.None {
		write, err := py.GetAttrString(stdout, "write")
		if err != nil {
			return nil, err
		}
		_, err = py.Call(write, py.Tuple{prompt}, py.StringDict{})
		if err != nil {
			return nil, err
		}

		flush, err := py.GetAttrString(stdout, "flush")
		if err == nil {
			py.Call(flush, nil, py.StringDict{})
		}
	}

	readline, err := py.GetAttrString(stdin, "readline")
	if err != nil {
		return nil, err
	}
	result, err := py.Call(readline, nil, py.StringDict{})
	if err != nil {
		return nil, err
	}
	line, ok := result.(py.String)
	if !ok {
		return nil, py.ExceptionNewf(py.TypeError, "object.readline() should return a str object, got %s", result.Type().Name)
	}
	if line == "" {
		return nil, py.ExceptionNewf(py.EOFError, "EOF when reading a line")
	}
	line = py.String(strings.TrimRight(string(line), "\r\n"))
	return line, nil
}

const exit_doc = `exit([status])

Exit the interpreter by raising SystemExit(status).`

const quit_doc = `quit([status])

Alias for exit().`

func builtin_exit(self py.Object, args py.Tuple) (py.Object, error) {
	return builtinExit("exit", args)
}

func builtin_quit(self py.Object, args py.Tuple) (py.Object, error) {
	return builtinExit("quit", args)
}

func builtinExit(name string, args py.Tuple) (py.Object, error) {
	var exitCode py.Object
	err := py.UnpackTuple(args, py.StringDict{}, name, 0, 1, &exitCode)
	if err != nil {
		return nil, err
	}
	exc, err := py.ExceptionNew(py.SystemExit, args, py.StringDict{})
	if err != nil {
		return nil, err
	}
	return nil, exc.(*py.Exception)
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

func builtin_sum(self py.Object, args py.Tuple) (py.Object, error) {
	var seq py.Object
	var start py.Object
	err := py.UnpackTuple(args, py.StringDict{}, "sum", 1, 2, &seq, &start)
	if err != nil {
		return nil, err
	}
	if start == nil {
		start = py.Int(0)
	} else {
		switch start.(type) {
		case py.Bytes:
			return nil, py.ExceptionNewf(py.TypeError, "sum() can't sum bytes [use b''.join(seq) instead]")
		case py.String:
			return nil, py.ExceptionNewf(py.TypeError, "sum() can't sum strings [use ''.join(seq) instead]")
		}
	}

	iter, err := py.Iter(seq)
	if err != nil {
		return nil, err
	}

	for {
		item, err := py.Next(iter)
		if err != nil {
			if py.IsException(py.StopIteration, err) {
				break
			}
			return nil, err
		}
		start, err = py.Add(start, item)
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

func builtin_sorted(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	const funcName = "sorted"
	var iterable py.Object
	err := py.UnpackTuple(args, py.StringDict{}, funcName, 1, 1, &iterable)
	if err != nil {
		return nil, err
	}
	l, err := py.SequenceList(iterable)
	if err != nil {
		return nil, err
	}
	err = py.SortInPlace(l, kwargs, funcName)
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
func writeBuiltin(self py.Object, text string) error {
	if builtinOut != os.Stdout {
		if _, err := io.WriteString(builtinOut, text); err != nil {
			return py.ExceptionNewf(py.OSError, "failed to write builtin output: %v", err)
		}
		return nil
	}
	if module, ok := self.(*py.Module); ok && module != nil && module.Context != nil {
		sysModule, err := module.Context.GetModule("sys")
		if err == nil {
			if stdout, ok := sysModule.Globals.Get("stdout"); ok {
				write, err := py.GetAttrString(stdout, "write")
				if err != nil {
					return err
				}
				if _, err := py.Call(write, py.Tuple{py.String(text)}, py.StringDict{}); err != nil {
					return err
				}
				return nil
			}
		}
	}
	if _, err := io.WriteString(builtinOut, text); err != nil {
		return py.ExceptionNewf(py.OSError, "failed to write builtin output: %v", err)
	}
	return nil
}

const aiter_doc = `Return an AsyncIterator for an AsyncIterable object.`

// builtin_aiter implements aiter(async_iterable). It looks up __aiter__,
// calls it and validates that the result is an async iterator (has an
// __anext__ method), raising CPython 3.15's TypeErrors otherwise.
func builtin_aiter(self py.Object, args py.Tuple) (py.Object, error) {
	if len(args) != 1 {
		return nil, py.ExceptionNewf(py.TypeError, "aiter() takes exactly one argument (%d given)", len(args))
	}
	obj := args[0]
	iterObj, err := py.GetAttrString(obj, "__aiter__")
	if err != nil {
		if py.IsException(py.AttributeError, err) {
			return nil, py.ExceptionNewf(py.TypeError, "'%s' object is not an async iterable", obj.Type().Name)
		}
		return nil, err
	}
	it, err := py.Call(iterObj, nil, py.StringDict{})
	if err != nil {
		return nil, err
	}
	if _, err := py.GetAttrString(it, "__anext__"); err != nil {
		if py.IsException(py.AttributeError, err) {
			return nil, py.ExceptionNewf(py.TypeError, "%s.__aiter__() must return an async iterator, not %s",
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
func builtin_anext(self py.Object, args py.Tuple) (py.Object, error) {
	if len(args) < 1 {
		return nil, py.ExceptionNewf(py.TypeError, "anext expected at least 1 argument, got %d", len(args))
	}
	if len(args) > 2 {
		return nil, py.ExceptionNewf(py.TypeError, "anext expected at most 2 arguments, got %d", len(args))
	}
	it := args[0]
	anextObj, err := py.GetAttrString(it, "__anext__")
	if err != nil {
		if py.IsException(py.AttributeError, err) {
			return nil, py.ExceptionNewf(py.TypeError, "'%s' object is not an async iterator", it.Type().Name)
		}
		return nil, err
	}
	res, err := py.Call(anextObj, nil, py.StringDict{})
	if err != nil && len(args) == 2 && py.IsException(py.StopAsyncIteration, err) {
		return args[1], nil
	}
	if err != nil {
		return nil, err
	}
	if len(args) == 2 {
		return py.NewAsyncNextWithDefault(res, args[1]), nil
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
func builtin_breakpoint(self py.Object, args py.Tuple, kwargs py.StringDict) (py.Object, error) {
	const lostHook = "lost sys.breakpointhook"
	module, ok := self.(*py.Module)
	if !ok || module == nil || module.Context == nil {
		return nil, py.ExceptionNewf(py.RuntimeError, lostHook)
	}
	sysModule, err := module.Context.GetModule("sys")
	if err != nil {
		return nil, py.ExceptionNewf(py.RuntimeError, lostHook)
	}
	hook, err := py.GetAttrString(sysModule, "breakpointhook")
	if err != nil {
		if py.IsException(py.AttributeError, err) {
			return nil, py.ExceptionNewf(py.RuntimeError, lostHook)
		}
		return nil, err
	}
	return py.Call(hook, args, kwargs)
}

const help_doc = `Define the builtin 'help'.

This is a wrapper around pydoc.help that provides a helpful message
when 'help' is typed at the Python interactive prompt.

Calling help() at the Python prompt starts an interactive help session.
Calling help(thing) prints help for the python object 'thing'.
`

// helpModuleName returns the __name__ global of a module, or fallback when it
// is missing or not a string.
func helpModuleName(module *py.Module, fallback string) string {
	if module == nil {
		return fallback
	}
	if v, ok := module.Globals.Get("__name__"); ok {
		if s, ok := v.(py.String); ok {
			return string(s)
		}
	}
	return fallback
}

// functionSignature formats a Python function's name and parameters the way
// pydoc displays a simple function definition.
func functionSignature(f *py.Function) string {
	var params []string
	argcount := int(f.Code.Argcount)
	if argcount > len(f.Code.Varnames) {
		argcount = len(f.Code.Varnames)
	}
	params = append(params, f.Code.Varnames[:argcount]...)
	next := argcount
	if f.Code.Flags&py.CO_VARARGS != 0 && next < len(f.Code.Varnames) {
		params = append(params, "*"+f.Code.Varnames[next])
		next++
	}
	if f.Code.Flags&py.CO_VARKEYWORDS != 0 && next < len(f.Code.Varnames) {
		params = append(params, "**"+f.Code.Varnames[next])
	}
	return fmt.Sprintf("%s(%s)", f.Name, strings.Join(params, ", "))
}

// formatFunctionHelp renders help(f) in the same layout pydoc uses for a
// plain Python function: a Help on line, the signature and an indented doc.
func formatFunctionHelp(f *py.Function, module, doc string) string {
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
func objectDocInfo(obj py.Object) (kind, name, module, doc string) {
	switch o := obj.(type) {
	case *py.Method:
		kind = "built-in function"
		name = o.Name
		module = helpModuleName(o.Module, "builtins")
		if o.Doc != "" {
			return kind, name, module, o.Doc
		}
		return kind, name, module, ""
	case *py.Type:
		kind = "class"
		name = o.Name
		module = "builtins"
		if v := o.NativeGetAttrOrNil("__module__"); v != nil {
			if s, ok := v.(py.String); ok {
				module = string(s)
			}
		}
		return kind, name, module, o.Doc
	case *py.Function:
		kind = "function"
		name = o.Name
		module = "__main__"
		if v, ok := o.Globals.Get("__name__"); ok {
			if s, ok := v.(py.String); ok {
				module = string(s)
			}
		}
		if s, ok := o.Doc.(py.String); ok {
			return kind, name, module, string(s)
		}
		return kind, name, module, ""
	case *py.Module:
		kind = "module"
		name = helpModuleName(o, "???")
		if v, ok := o.Globals.Get("__doc__"); ok {
			if s, ok := v.(py.String); ok {
				return kind, name, "", string(s)
			}
		}
		return kind, name, "", ""
	default:
		// Ask for __doc__ as a last resort. A failed lookup or a non-string
		// value means the object has no usable documentation.
		if v, err := py.GetAttrString(obj, "__doc__"); err == nil {
			if s, ok := v.(py.String); ok && s != "" {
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
func builtin_help(self py.Object, args py.Tuple) (py.Object, error) {
	if len(args) > 1 {
		return nil, py.ExceptionNewf(py.TypeError, "help() takes at most 1 argument (%d given)", len(args))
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
		return py.None, nil
	}
	obj := args[0]
	kind, name, module, doc := objectDocInfo(obj)
	if kind == "function" {
		if f, ok := obj.(*py.Function); ok && doc != "" {
			if err := writeBuiltin(self, formatFunctionHelp(f, module, doc)); err != nil {
				return nil, err
			}
			return py.None, nil
		}
	}
	if doc == "" {
		text := fmt.Sprintf("No documentation found for %s.\n", obj.Type().Name)
		if err := writeBuiltin(self, text); err != nil {
			return nil, err
		}
		return py.None, nil
	}
	if err := writeBuiltin(self, formatGenericHelp(kind, name, module, doc)); err != nil {
		return nil, err
	}
	return py.None, nil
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
func builtin_copyright(self py.Object, args py.Tuple) (py.Object, error) {
	if err := writeBuiltin(self, copyright_text); err != nil {
		return nil, err
	}
	return py.None, nil
}

const credits_doc = `interactive prompt objects for printing the license text, a list of
contributors and the copyright notice.`

// credits_text is the credits text CPython 3.15 prints from credits().
const credits_text = `Thanks to CWI, CNRI, BeOpen, Zope Corporation, the Python Software
Foundation, and a cast of thousands for supporting Python
development.  See www.python.org for more information.`

// builtin_credits prints the Python contributors credits and returns None.
func builtin_credits(self py.Object, args py.Tuple) (py.Object, error) {
	if err := writeBuiltin(self, credits_text); err != nil {
		return nil, err
	}
	return py.None, nil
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
func builtin_license(self py.Object, args py.Tuple) (py.Object, error) {
	if err := writeBuiltin(self, license_text); err != nil {
		return nil, err
	}
	return py.None, nil
}
