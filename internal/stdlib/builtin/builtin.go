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
	"github.com/go-python/gpython/internal/pyexec"
	"github.com/go-python/gpython/internal/pyrange"
	"github.com/go-python/gpython/internal/python"
)

const builtin_doc = `Built-in functions, exceptions, and other objects.

Noteworthy: None is the 'nil' object; Ellipsis represents '...' in slices.`

// Initialise the module
func init() {
	methods := []*python.Method{
		python.MustNewMethod("__build_class__", builtin___build_class__, 0, build_class_doc),
		python.MustNewMethod("__import__", python.InternalMethodImport, 0, import_doc),
		python.MustNewMethod("abs", builtin_abs, 0, abs_doc),
		python.MustNewMethod("aiter", builtin_aiter, 0, aiter_doc),
		python.MustNewMethod("all", builtin_all, 0, all_doc),
		python.MustNewMethod("anext", builtin_anext, 0, anext_doc),
		python.MustNewMethod("any", builtin_any, 0, any_doc),
		python.MustNewMethod("ascii", builtin_ascii, 0, ascii_doc),
		python.MustNewMethod("bin", builtin_bin, 0, bin_doc),
		python.MustNewMethod("breakpoint", builtin_breakpoint, 0, breakpoint_doc),
		// python.MustNewMethod("callable", builtin_callable, 0, callable_doc),
		python.MustNewMethod("chr", builtin_chr, 0, chr_doc),
		python.MustNewMethod("compile", builtin_compile, 0, compile_doc),
		python.MustNewMethod("copyright", builtin_copyright, 0, copyright_doc),
		python.MustNewMethod("credits", builtin_credits, 0, credits_doc),
		python.MustNewMethod("delattr", builtin_delattr, 0, delattr_doc),
		python.MustNewMethod("dir", python.InternalMethodDir, 0, dir_doc),
		python.MustNewMethod("divmod", builtin_divmod, 0, divmod_doc),
		python.MustNewMethod("eval", python.InternalMethodEval, 0, eval_doc),
		python.MustNewMethod("exec", python.InternalMethodExec, 0, exec_doc),
		python.MustNewMethod("exit", builtin_exit, 0, exit_doc),
		// python.MustNewMethod("format", builtin_format, 0, format_doc),
		python.MustNewMethod("getattr", builtin_getattr, 0, getattr_doc),
		python.MustNewMethod("globals", python.InternalMethodGlobals, 0, globals_doc),
		python.MustNewMethod("hasattr", builtin_hasattr, 0, hasattr_doc),
		python.MustNewMethod("hash", builtin_hash, 0, hash_doc),
		python.MustNewMethod("help", builtin_help, 0, help_doc),
		python.MustNewMethod("hex", builtin_hex, 0, hex_doc),
		// python.MustNewMethod("id", builtin_id, 0, id_doc),
		python.MustNewMethod("input", builtin_input, 0, input_doc),
		python.MustNewMethod("isinstance", builtin_isinstance, 0, isinstance_doc),
		python.MustNewMethod("issubclass", builtin_issubclass, 0, issubclass_doc),
		python.MustNewMethod("iter", builtin_iter, 0, iter_doc),
		python.MustNewMethod("len", builtin_len, 0, len_doc),
		python.MustNewMethod("license", builtin_license, 0, license_doc),
		python.MustNewMethod("locals", python.InternalMethodLocals, 0, locals_doc),
		python.MustNewMethod("max", builtin_max, 0, max_doc),
		python.MustNewMethod("min", builtin_min, 0, min_doc),
		python.MustNewMethod("next", builtin_next, 0, next_doc),
		python.MustNewMethod("open", builtin_open, 0, open_doc),
		python.MustNewMethod("oct", builtin_oct, 0, oct_doc),
		python.MustNewMethod("ord", builtin_ord, 0, ord_doc),
		python.MustNewMethod("pow", builtin_pow, 0, pow_doc),
		python.MustNewMethod("print", builtin_print, 0, print_doc),
		python.MustNewMethod("quit", builtin_quit, 0, quit_doc),
		python.MustNewMethod("repr", builtin_repr, 0, repr_doc),
		python.MustNewMethod("round", builtin_round, 0, round_doc),
		python.MustNewMethod("setattr", builtin_setattr, 0, setattr_doc),
		python.MustNewMethod("sorted", builtin_sorted, 0, sorted_doc),
		python.MustNewMethod("sum", builtin_sum, 0, sum_doc),
		python.MustNewMethod("vars", python.InternalMethodVars, 0, vars_doc),
	}
	globals := python.NewStringDictFromItems(python.DictItem{Key: "None", Value: python.None}, python.DictItem{Key: "Ellipsis", Value: python.Ellipsis}, python.DictItem{Key: "False", Value: python.False}, python.DictItem{Key: "True", Value: python.True}, python.DictItem{Key: "bool", Value: python.BoolType}, python.DictItem{
		// "memoryview":     python.MemoryViewType,
		// "bytearray":      python.ByteArrayType,
		Key: "bytes", Value: python.BytesType}, python.DictItem{Key: "classmethod", Value: python.ClassMethodType}, python.DictItem{Key: "complex", Value: python.ComplexType}, python.DictItem{Key: "dict", Value: python.StringDictType}, python.DictItem{ // FIXME
		Key: "enumerate", Value: EnumerateType}, python.DictItem{Key: "filter", Value: FilterType}, python.DictItem{Key: "float", Value: python.FloatType}, python.DictItem{Key: "frozenset", Value: python.FrozenSetType}, python.DictItem{
		Key: "property", Value: python.PropertyType}, python.DictItem{
		Key: "int", Value: python.IntType}, python.DictItem{ // FIXME LongType?
		Key: "list", Value: python.ListType}, python.DictItem{Key: "map", Value: MapType}, python.DictItem{Key: "object", Value: python.ObjectType}, python.DictItem{Key: "range", Value: pyrange.RangeType}, python.DictItem{
		// "reversed":       python.ReversedType,
		Key: "set", Value: python.SetType}, python.DictItem{Key: "slice", Value: python.SliceType}, python.DictItem{Key: "staticmethod", Value: python.StaticMethodType}, python.DictItem{Key: "str", Value: python.StringType}, python.DictItem{
		// "super":          python.SuperType,
		Key: "tuple", Value: python.TupleType}, python.DictItem{Key: "type", Value: python.TypeType}, python.DictItem{Key: "zip", Value: ZipType}, python.DictItem{

		// Exceptions
		Key: "ArithmeticError", Value: python.ArithmeticError}, python.DictItem{Key: "AssertionError", Value: python.AssertionError}, python.DictItem{Key: "AttributeError", Value: python.AttributeError}, python.DictItem{Key: "BaseException", Value: python.BaseException}, python.DictItem{Key: "BaseExceptionGroup", Value: python.BaseExceptionGroup}, python.DictItem{Key: "BlockingIOError", Value: python.BlockingIOError}, python.DictItem{Key: "BrokenPipeError", Value: python.BrokenPipeError}, python.DictItem{Key: "BufferError", Value: python.BufferError}, python.DictItem{Key: "BytesWarning", Value: python.BytesWarning}, python.DictItem{Key: "ChildProcessError", Value: python.ChildProcessError}, python.DictItem{Key: "ConnectionAbortedError", Value: python.ConnectionAbortedError}, python.DictItem{Key: "ConnectionError", Value: python.ConnectionError}, python.DictItem{Key: "ConnectionRefusedError", Value: python.ConnectionRefusedError}, python.DictItem{Key: "ConnectionResetError", Value: python.ConnectionResetError}, python.DictItem{Key: "DeprecationWarning", Value: python.DeprecationWarning}, python.DictItem{Key: "EOFError", Value: python.EOFError}, python.DictItem{Key: "EncodingWarning", Value: python.EncodingWarning}, python.DictItem{Key: "EnvironmentError", Value: python.OSError}, python.DictItem{Key: "Exception", Value: python.ExceptionType}, python.DictItem{Key: "ExceptionGroup", Value: python.ExceptionGroup}, python.DictItem{Key: "FileExistsError", Value: python.FileExistsError}, python.DictItem{Key: "FileNotFoundError", Value: python.FileNotFoundError}, python.DictItem{Key: "FloatingPointError", Value: python.FloatingPointError}, python.DictItem{Key: "FutureWarning", Value: python.FutureWarning}, python.DictItem{Key: "GeneratorExit", Value: python.GeneratorExit}, python.DictItem{Key: "IOError", Value: python.OSError}, python.DictItem{Key: "ImportError", Value: python.ImportError}, python.DictItem{Key: "ImportWarning", Value: python.ImportWarning}, python.DictItem{Key: "IndentationError", Value: python.IndentationError}, python.DictItem{Key: "IndexError", Value: python.IndexError}, python.DictItem{Key: "InterruptedError", Value: python.InterruptedError}, python.DictItem{Key: "IsADirectoryError", Value: python.IsADirectoryError}, python.DictItem{Key: "KeyError", Value: python.KeyError}, python.DictItem{Key: "KeyboardInterrupt", Value: python.KeyboardInterrupt}, python.DictItem{Key: "LookupError", Value: python.LookupError}, python.DictItem{Key: "MemoryError", Value: python.MemoryError}, python.DictItem{Key: "ModuleNotFoundError", Value: python.ModuleNotFoundError}, python.DictItem{Key: "NameError", Value: python.NameError}, python.DictItem{Key: "NotADirectoryError", Value: python.NotADirectoryError}, python.DictItem{Key: "NotImplemented", Value: python.NotImplemented}, python.DictItem{Key: "NotImplementedError", Value: python.NotImplementedError}, python.DictItem{Key: "OSError", Value: python.OSError}, python.DictItem{Key: "OverflowError", Value: python.OverflowError}, python.DictItem{Key: "PendingDeprecationWarning", Value: python.PendingDeprecationWarning}, python.DictItem{Key: "PermissionError", Value: python.PermissionError}, python.DictItem{Key: "ProcessLookupError", Value: python.ProcessLookupError}, python.DictItem{Key: "PythonFinalizationError", Value: python.PythonFinalizationError}, python.DictItem{Key: "RecursionError", Value: python.RecursionError}, python.DictItem{Key: "ReferenceError", Value: python.ReferenceError}, python.DictItem{Key: "ResourceWarning", Value: python.ResourceWarning}, python.DictItem{Key: "RuntimeError", Value: python.RuntimeError}, python.DictItem{Key: "RuntimeWarning", Value: python.RuntimeWarning}, python.DictItem{Key: "StopAsyncIteration", Value: python.StopAsyncIteration}, python.DictItem{Key: "StopIteration", Value: python.StopIteration}, python.DictItem{Key: "SyntaxError", Value: python.SyntaxError}, python.DictItem{Key: "SyntaxWarning", Value: python.SyntaxWarning}, python.DictItem{Key: "SystemError", Value: python.SystemError}, python.DictItem{Key: "SystemExit", Value: python.SystemExit}, python.DictItem{Key: "TabError", Value: python.TabError}, python.DictItem{Key: "TimeoutError", Value: python.TimeoutError}, python.DictItem{Key: "TypeError", Value: python.TypeError}, python.DictItem{Key: "UnboundLocalError", Value: python.UnboundLocalError}, python.DictItem{Key: "UnicodeDecodeError", Value: python.UnicodeDecodeError}, python.DictItem{Key: "UnicodeEncodeError", Value: python.UnicodeEncodeError}, python.DictItem{Key: "UnicodeError", Value: python.UnicodeError}, python.DictItem{Key: "UnicodeTranslateError", Value: python.UnicodeTranslateError}, python.DictItem{Key: "UnicodeWarning", Value: python.UnicodeWarning}, python.DictItem{Key: "UserWarning", Value: python.UserWarning}, python.DictItem{Key: "ValueError", Value: python.ValueError}, python.DictItem{Key: "Warning", Value: python.Warning}, python.DictItem{Key: "ZeroDivisionError", Value: python.ZeroDivisionError})

	python.RegisterModule(&python.ModuleImpl{
		Info: python.ModuleInfo{
			Name:  "builtins",
			Doc:   builtin_doc,
			Flags: python.ShareModule,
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

func builtin_print(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		sepObj python.Object = python.String(" ")
		endObj python.Object = python.String("\n")
		flush  python.Object
	)
	sysModule, err := self.(*python.Module).Context.GetModule("sys")
	if err != nil {
		return nil, err
	}
	stdout, _ := sysModule.Globals.Get("stdout")
	kwlist := []string{"sep", "end", "file", "flush"}
	err = python.ParseTupleAndKeywords(nil, kwargs, "|ssOO:print", kwlist, &sepObj, &endObj, &stdout, &flush)
	if err != nil {
		return nil, err
	}
	sep := sepObj.(python.String)
	end := endObj.(python.String)

	write, err := python.GetAttrString(stdout, "write")
	if err != nil {
		return nil, err
	}

	for i, v := range args {
		v, err := python.Str(v)
		if err != nil {
			return nil, err
		}

		_, err = python.Call(write, python.Tuple{v}, python.StringDict{})
		if err != nil {
			return nil, err
		}

		if i != len(args)-1 {
			_, err = python.Call(write, python.Tuple{sep}, python.StringDict{})
			if err != nil {
				return nil, err
			}
		}
	}

	_, err = python.Call(write, python.Tuple{end}, python.StringDict{})
	if err != nil {
		return nil, err
	}

	if shouldFlush, _ := python.MakeBool(flush); shouldFlush == python.True {
		fflush, err := python.GetAttrString(stdout, "flush")
		if err == nil {
			return python.Call(fflush, nil, python.StringDict{})
		}
	}

	return python.None, nil
}

const repr_doc = `repr(object) -> string

Return the canonical string representation of the object.
For most object types, eval(repr(object)) == object.`

func builtin_repr(self python.Object, obj python.Object) (python.Object, error) {
	return python.Repr(obj)
}

const pow_doc = `pow(x, y[, z]) -> number

With two arguments, equivalent to x**y.  With three arguments,
equivalent to (x**y) % z, but may be more efficient (e.g. for ints).`

func builtin_pow(self python.Object, args python.Tuple) (python.Object, error) {
	var v, w, z python.Object
	z = python.None
	err := python.UnpackTuple(args, python.StringDict{}, "pow", 2, 3, &v, &w, &z)
	if err != nil {
		return nil, err
	}
	return python.Pow(v, w, z)
}

const abs_doc = `"abs(number) -> number

Return the absolute value of the argument.`

func builtin_abs(self, v python.Object) (python.Object, error) {
	return python.Abs(v)
}

const all_doc = `all(iterable) -> bool

Return True if bool(x) is True for all values x in the iterable.
If the iterable is empty, return True.
`

func builtin_all(self, seq python.Object) (python.Object, error) {
	iter, err := python.Iter(seq)
	if err != nil {
		return nil, err
	}
	for {
		item, err := python.Next(iter)
		if err != nil {
			if python.IsException(python.StopIteration, err) {
				break
			}
			return nil, err
		}
		ok, err := python.ObjectIsTrue(item)
		if err != nil {
			return nil, err
		}
		if !ok {
			return python.False, nil
		}
	}
	return python.True, nil
}

const any_doc = `any(iterable) -> bool

Return True if bool(x) is True for any x in the iterable.
If the iterable is empty, Py_RETURN_FALSE."`

func builtin_any(self, seq python.Object) (python.Object, error) {
	iter, err := python.Iter(seq)
	if err != nil {
		return nil, err
	}
	for {
		item, err := python.Next(iter)
		if err != nil {
			if python.IsException(python.StopIteration, err) {
				break
			}
			return nil, err
		}
		ok, err := python.ObjectIsTrue(item)
		if err != nil {
			return nil, err
		}
		if ok {
			return python.True, nil
		}
	}
	return python.False, nil
}

const ascii_doc = `Return an ASCII-only representation of an object.

As repr(), return a string containing a printable representation of an
object, but escape the non-ASCII characters in the string returned by
repr() using \\x, \\u or \\U escapes. This generates a string similar
to that returned by repr() in Python 2.
`

func builtin_ascii(self, o python.Object) (python.Object, error) {
	reprObj, err := python.Repr(o)
	if err != nil {
		return nil, err
	}
	repr := reprObj.(python.String)
	out := python.StringEscape(repr, true)
	return python.String(out), err
}

const bin_doc = `Return the binary representation of an integer.

>>> bin(2796202)
'0b1010101010101010101010'
`

func builtin_bin(self, o python.Object) (python.Object, error) {
	bigint, ok := python.ConvertToBigInt(o)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "'%s' object cannot be interpreted as an integer", o.Type().Name)
	}

	value := (*big.Int)(bigint)
	var out string
	if value.Sign() < 0 {
		value = new(big.Int).Abs(value)
		out = fmt.Sprintf("-0b%b", value)
	} else {
		out = fmt.Sprintf("0b%b", value)
	}
	return python.String(out), nil
}

const round_doc = `round(number[, ndigits]) -> number

Round a number to a given precision in decimal digits (default 0 digits).
This returns an int when called with one argument, otherwise the
same type as the number. ndigits may be negative.`

func builtin_round(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var number, ndigits python.Object
	ndigits = python.Int(0)
	// var kwlist = []string{"number", "ndigits"}
	// FIXME python.ParseTupleAndKeywords(args, kwargs, "O|O:round", kwlist, &number, &ndigits)
	err := python.UnpackTuple(args, python.StringDict{}, "round", 1, 2, &number, &ndigits)
	if err != nil {
		return nil, err
	}

	numberRounder, ok := number.(python.I__round__)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "type %s doesn't define __round__ method", number.Type().Name)
	}

	return numberRounder.M__round__(ndigits)
}

const build_class_doc = `__build_class__(func, name, *bases, metaclass=None, **kwds) -> class

Internal helper function used by the class statement.`

func builtin___build_class__(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	// fmt.Printf("__build_class__(self=%#v, args=%#v, kwargs=%#v\n", self, args, kwargs)
	var prep, cell, cls python.Object
	var mkw, ns python.StringDict
	var meta, winner *python.Type
	var isclass bool
	var err error

	if len(args) < 2 {
		return nil, python.ExceptionNewf(python.TypeError, "__build_class__: not enough arguments")
	}

	// Better be callable
	fn, ok := args[0].(*python.Function)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "__build__class__: func must be a function")
	}

	name := args[1].(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "__build_class__: name is not a string")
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
			_, isclass = meta.(*python.Type)
		}
	}
	if meta == nil {
		// if there are no bases, use type:
		if len(bases) == 0 {
			meta = python.TypeType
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
		ns = python.NewStringDict()
	} else {
		nsObj, err := python.Call(prep, python.Tuple{name, bases}, mkw)
		if err != nil {
			return nil, err
		}
		ns = nsObj.(python.StringDict)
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
		cell, err = fn.CallInLocals(ns, python.Tuple{python.Object(ns)}, python.StringDict{})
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
		cls, err = python.Call(meta, python.Tuple{name, bases, ns}, mkw)
		if err != nil {
			return nil, err
		}
		if c, ok := cell.(*python.Cell); ok {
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
func builtinResolveMroEntries(bases python.Tuple) (python.Tuple, error) {
	needs := false
	for _, base := range bases {
		if _, ok := base.(*python.Type); !ok {
			needs = true
			break
		}
	}
	if !needs {
		return bases, nil
	}
	resolved := make(python.Tuple, 0, len(bases))
	for _, base := range bases {
		if _, ok := base.(*python.Type); ok {
			resolved = append(resolved, base)
			continue
		}
		attr, err := python.GetAttrString(base, "__mro_entries__")
		if err != nil {
			if python.IsException(python.AttributeError, err) {
				// Leave the base in place so the existing best_base check
				// reports "bases must be types".
				resolved = append(resolved, base)
				continue
			}
			return nil, err
		}
		entriesObj, err := python.Call(attr, python.Tuple{bases}, python.NewStringDict())
		if err != nil {
			return nil, err
		}
		entries, ok := entriesObj.(python.Tuple)
		if !ok {
			return nil, python.ExceptionNewf(python.TypeError, "__mro_entries__ must return a tuple")
		}
		resolved = append(resolved, entries...)
	}
	return resolved, nil
}

const next_doc = `next(iterator[, default])

Return the next item from the iterator. If default is given and the iterator
is exhausted, it is returned instead of raising StopIteration.`

func builtin_next(self python.Object, args python.Tuple) (res python.Object, err error) {
	var it, def python.Object

	err = python.UnpackTuple(args, python.StringDict{}, "next", 1, 2, &it, &def)
	if err != nil {
		return nil, err
	}

	res, err = python.Next(it)
	if err != nil && def != nil && python.IsException(python.StopIteration, err) {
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

func builtin_oct(self, v python.Object) (python.Object, error) {
	var (
		i   int64
		err error
	)
	switch v := v.(type) {
	case *python.BigInt:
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
		return python.String(str), nil
	case python.IGoInt64:
		i, err = v.GoInt64()
	case python.IGoInt:
		var vv int
		vv, err = v.GoInt()
		i = int64(vv)
	default:
		return nil, python.ExceptionNewf(python.TypeError, "'%s' object cannot be interpreted as an integer", v.Type().Name)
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
	return python.String(str), nil
}

const ord_doc = `ord(c) -> integer

Return the integer ordinal of a one-character string.`

func builtin_ord(self, obj python.Object) (python.Object, error) {
	var size int
	switch x := obj.(type) {
	case python.Bytes:
		size = len(x)
		if size == 1 {
			return python.Int(x[0]), nil
		}
	case python.String:
		size = len(x)
		rune, runeSize := utf8.DecodeRuneInString(string(x))
		if size == runeSize && rune != utf8.RuneError {
			return python.Int(rune), nil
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
		return nil, python.ExceptionNewf(python.TypeError, "ord() expected string of length 1, but %s found", obj.Type().Name)
	}

	return nil, python.ExceptionNewf(python.TypeError, "ord() expected a character, but string of length %d found", size)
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
func builtin_getattr(self python.Object, args python.Tuple) (python.Object, error) {
	var v, result, dflt python.Object
	var name python.Object

	err := python.UnpackTuple(args, python.StringDict{}, "getattr", 2, 3, &v, &name, &dflt)
	if err != nil {
		return nil, err
	}

	result, err = python.GetAttr(v, name)
	if err != nil {
		if dflt == nil || !python.IsException(python.AttributeError, err) {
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
func builtin_hasattr(self python.Object, args python.Tuple) (python.Object, error) {
	var v python.Object
	var name python.Object
	err := python.UnpackTuple(args, python.StringDict{}, "hasattr", 2, 2, &v, &name)
	if err != nil {
		return nil, err
	}
	_, err = python.GetAttr(v, name)
	if err != nil && !python.IsException(python.AttributeError, err) {
		return nil, err
	}
	return python.NewBool(err == nil), nil
}

const setattr_doc = `setattr(object, name, value)

Set a named attribute on an object; setattr(x, 'y', v) is equivalent to
"x.y = v".`

func builtin_setattr(self python.Object, args python.Tuple) (python.Object, error) {
	var v python.Object
	var name python.Object
	var value python.Object

	err := python.UnpackTuple(args, python.StringDict{}, "setattr", 3, 3, &v, &name, &value)
	if err != nil {
		return nil, err
	}

	return python.SetAttr(v, name, value)
}

// Reads the source as a string
func source_as_string(cmd python.Object, funcname, what string /*, PyCompilerFlags *cf */) (string, error) {
	// FIXME only understands strings, not bytes etc at the moment
	if str, ok := cmd.(python.String); ok {
		// FIXME cf->cf_flags |= PyCF_IGNORE_COOKIE;
		return string(str), nil
	}
	// } else if (!PyObject_CheckReadBuffer(cmd)) {
	return "", python.ExceptionNewf(python.TypeError, "%s() arg 1 must be a %s object", funcname, what)
	// } else if (PyObject_AsReadBuffer(cmd, (const void **)&str, &size) < 0) {
	// 	return nil;
}

const delattr_doc = `Deletes the named attribute from the given object.

delattr(x, 'y') is equivalent to  "del x.y"
`

func builtin_delattr(self python.Object, args python.Tuple) (python.Object, error) {
	var v python.Object
	var name python.Object

	err := python.UnpackTuple(args, python.StringDict{}, "delattr", 2, 2, &v, &name)
	if err != nil {
		return nil, err
	}

	err = python.DeleteAttr(v, name)
	if err != nil {
		return nil, err
	}
	return python.None, nil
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

func builtin_compile(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	// FIXME lots of unsupported stuff here!
	var filename python.Object
	var startstr python.Object
	// var mode = -1
	var dont_inherit python.Object = python.Int(0)
	var supplied_flags python.Object = python.Int(0)
	var optimizeInt python.Object = python.Int(-1)
	//is_ast := false
	// var cf PyCompilerFlags
	var cmd python.Object
	kwlist := []string{"source", "filename", "mode", "flags", "dont_inherit", "optimize"}
	// start := []int{Py_file_input, Py_eval_input, Py_single_input}
	var result python.Object

	err := python.ParseTupleAndKeywords(args, kwargs, "Oss|iii:compile", kwlist,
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
	// 	return nil, python.ExceptionNewf(python.ValueError, "compile(): unrecognised flags")
	// }
	// XXX Warn if (supplied_flags & PyCF_MASK_OBSOLETE) != 0?

	optimize := int(optimizeInt.(python.Int))
	if optimize < -1 || optimize > 2 {
		return nil, python.ExceptionNewf(python.ValueError, "compile(): invalid optimize value")
	}

	// if dont_inherit.(python.Int) != 0 {
	// PyEval_MergeCompilerFlags(&cf)
	// }

	// switch string(startstr.(python.String)) {
	// case "exec":
	// 	mode = 0
	// case "eval":
	// 	mode = 1
	// case "single":
	// 	mode = 2
	// default:
	// 	return nil, python.ExceptionNewf(python.ValueError, "compile() arg 3 must be 'exec', 'eval' or 'single'")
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
	result, err = compile.Compile(str, string(filename.(python.String)), python.CompileMode(startstr.(python.String)), int(supplied_flags.(python.Int)), dont_inherit.(python.Int) != 0)
	if err != nil {
		return nil, err
	}
	// }

	return result, nil
}

const divmod_doc = `divmod(x, y) -> (quotient, remainder)

Return the tuple ((x-x%y)/y, x%y).  Invariant: div*y + mod == x.`

func builtin_divmod(self python.Object, args python.Tuple) (python.Object, error) {
	var x, y python.Object
	err := python.UnpackTuple(args, python.StringDict{}, "divmod", 2, 2, &x, &y)
	if err != nil {
		return nil, err
	}
	q, r, err := python.DivMod(x, y)
	if err != nil {
		return nil, err
	}
	return python.Tuple{q, r}, nil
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

func builtin_hex(self, v python.Object) (python.Object, error) {
	var (
		i   int64
		err error
	)
	switch v := v.(type) {
	case *python.BigInt:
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
		return python.String(str), nil
	case python.IGoInt64:
		i, err = v.GoInt64()
	case python.IGoInt:
		var vv int
		vv, err = v.GoInt()
		i = int64(vv)
	default:
		return nil, python.ExceptionNewf(python.TypeError, "'%s' object cannot be interpreted as an integer", v.Type().Name)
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
	return python.String(str), nil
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
func isinstance(obj python.Object, classOrTuple python.Object) (python.Bool, error) {
	switch class_tuple := classOrTuple.(type) {
	case python.Tuple:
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
	case *python.GenericAlias:
		return false, python.ExceptionNewf(python.TypeError, "isinstance() argument 2 cannot be a parameterized generic")
	case *python.UnionType:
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
		// `classOrTuple.Type().ObjectType != python.TypeType`, which only
		// rejected a list because a Go type's ObjectType was set to its
		// BASE rather than to its metatype; once NewTypeFlags set the
		// metatype that check stopped rejecting `isinstance(1, [A])`
		// (found by the phase 1 smoke test through builtin.py line 230).
		// Ask the value itself instead.
		class, ok := classOrTuple.(*python.Type)
		if !ok {
			return false, python.ExceptionNewf(python.TypeError, "isinstance() arg 2 must be a type, a tuple of types, or a union")
		}
		if obj.Type().IsSubtype(class) {
			return true, nil
		}
		return false, nil
	}
}

func builtin_isinstance(self python.Object, args python.Tuple) (python.Object, error) {
	var obj python.Object
	var classOrTuple python.Object
	err := python.UnpackTuple(args, python.StringDict{}, "isinstance", 2, 2, &obj, &classOrTuple)
	if err != nil {
		return nil, err
	}

	return isinstance(obj, classOrTuple)
}

// issubclass implements the issubclass() builtin, added with phase 27 so the
// PEP 604 union probes work. It accepts a type, a tuple of classes or a
// types.UnionType and reports CPython 3.15's error texts for non-classes and
// subscripted generics.
func issubclass(sub, classOrTuple python.Object) (python.Bool, error) {
	subType, ok := sub.(*python.Type)
	if !ok {
		return false, python.ExceptionNewf(python.TypeError, "issubclass() arg 1 must be a class")
	}
	switch class := classOrTuple.(type) {
	case *python.Type:
		return python.NewBool(subType.IsSubtype(class)), nil
	case python.Tuple:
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
	case *python.GenericAlias:
		return false, python.ExceptionNewf(python.TypeError, "issubclass() argument 2 cannot be a parameterized generic")
	case *python.UnionType:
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
		return false, python.ExceptionNewf(python.TypeError, "issubclass() arg 2 must be a class, a tuple of classes, or a union")
	}
}

func builtin_issubclass(self python.Object, args python.Tuple) (python.Object, error) {
	var sub python.Object
	var classOrTuple python.Object
	err := python.UnpackTuple(args, python.StringDict{}, "issubclass", 2, 2, &sub, &classOrTuple)
	if err != nil {
		return nil, err
	}
	return issubclass(sub, classOrTuple)
}

// builtin_hash implements hash(object) through python.Hash. gpython's hash values
// are stable in-process and satisfy equal-objects-hash-equal, but are not
// CPython's randomised string hashes; see python.Hash.
func builtin_hash(self python.Object, args python.Tuple) (python.Object, error) {
	var obj python.Object
	err := python.UnpackTuple(args, python.StringDict{}, "hash", 1, 1, &obj)
	if err != nil {
		return nil, err
	}
	return python.Hash(obj)
}

const iter_doc = `iter(iterable) -> iterator
iter(callable, sentinel) -> iterator

Get an iterator from an object.  In the first form, the argument must
supply its own iterator, or be a sequence.
In the second form, the callable is called until it returns the sentinel.
`

func builtin_iter(self python.Object, args python.Tuple) (python.Object, error) {
	nArgs := len(args)
	if nArgs < 1 {
		return nil, python.ExceptionNewf(python.TypeError,
			"iter expected at least 1 arguments, got %d",
			nArgs)
	} else if nArgs > 2 {
		return nil, python.ExceptionNewf(python.TypeError,
			"iter expected at most 2 arguments, got %d",
			nArgs)
	}

	v := args[0]
	if nArgs == 1 {
		return python.Iter(v)
	}
	_, ok := v.(*python.Function)
	sentinel := args[1]
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError,
			"iter(v, w): v must be callable")
	}
	return NewCallIterator(v, sentinel), nil
}

// For code see internal/vm/builtin.go

const len_doc = `len(object) -> integer

Return the number of items of a sequence or mapping.`

func builtin_len(self, v python.Object) (python.Object, error) {
	return python.Len(v)
}

const max_doc = `
max(iterable, *[, default=obj, key=func]) -> value
max(arg1, arg2, *args, *[, key=func]) -> value

With a single iterable argument, return its biggest item. The
default keyword-only argument specifies an object to return if
the provided iterable is empty.
With two or more arguments, return the largest argument.`

func builtin_max(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	return min_max(args, kwargs, "max")
}

const min_doc = `
min(iterable, *[, default=obj, key=func]) -> value
min(arg1, arg2, *args, *[, key=func]) -> value

With a single iterable argument, return its smallest item. The
default keyword-only argument specifies an object to return if
the provided iterable is empty.
With two or more arguments, return the smallest argument.`

func builtin_min(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	return min_max(args, kwargs, "min")
}

func min_max(args python.Tuple, kwargs python.StringDict, name string) (python.Object, error) {
	kwlist := []string{"key", "default"}
	positional := len(args)
	var format string
	var values python.Object
	var cmp func(a python.Object, b python.Object) (python.Object, error)
	if name == "min" {
		format = "|$OO:min"
		cmp = python.Le
	} else if name == "max" {
		format = "|$OO:max"
		cmp = python.Ge
	}
	var defaultValue python.Object
	var keyFunc python.Object
	var maxVal, maxItem python.Object
	var kf *python.Function

	if positional > 1 {
		values = args
	} else {
		err := python.UnpackTuple(args, python.StringDict{}, name, 1, 1, &values)
		if err != nil {
			return nil, err
		}
	}
	err := python.ParseTupleAndKeywords(nil, kwargs, format, kwlist, &keyFunc, &defaultValue)
	if err != nil {
		return nil, err
	}
	if keyFunc == python.None {
		keyFunc = nil
	}
	if keyFunc != nil {
		var ok bool
		kf, ok = keyFunc.(*python.Function)
		if !ok {
			return nil, python.ExceptionNewf(python.TypeError, "'%s' object is not callable", keyFunc.Type())
		}
	}
	if defaultValue != nil {
		maxItem = defaultValue
		if keyFunc != nil {
			maxVal, err = python.Call(kf, python.Tuple{defaultValue}, python.StringDict{})
			if err != nil {
				return nil, err
			}
		} else {
			maxVal = defaultValue
		}
	}
	iter, err := python.Iter(values)
	if err != nil {
		return nil, err
	}

	for {
		item, err := python.Next(iter)
		if err != nil {
			if python.IsException(python.StopIteration, err) {
				break
			}
			return nil, err
		}
		if maxVal == nil {
			if keyFunc != nil {
				maxVal, err = python.Call(kf, python.Tuple{item}, python.StringDict{})
				if err != nil {
					return nil, err
				}
			} else {
				maxVal = item
			}
			maxItem = item
		} else {
			var compareVal python.Object
			if keyFunc != nil {
				compareVal, err = python.Call(kf, python.Tuple{item}, python.StringDict{})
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
			if changed == python.True {
				maxVal = compareVal
				maxItem = item
			}
		}

	}

	if maxItem == nil {
		return nil, python.ExceptionNewf(python.ValueError, "%s() arg is an empty sequence", name)
	}

	return maxItem, nil
}

const chr_doc = `chr(i) -> Unicode character

Return a Unicode string of one character with ordinal i; 0 <= i <= 0x10ffff.`

func builtin_chr(self python.Object, args python.Tuple) (python.Object, error) {
	var xObj python.Object

	err := python.ParseTuple(args, "i:chr", &xObj)
	if err != nil {
		return nil, err
	}

	x := xObj.(python.Int)
	if x < 0 || x >= 0x110000 {
		return nil, python.ExceptionNewf(python.ValueError, "chr() arg not in range(0x110000)")
	}
	buf := make([]byte, 8)
	n := utf8.EncodeRune(buf, rune(x))
	return python.String(buf[:n]), nil
}

const input_doc = `input([prompt]) -> string

Read a string from standard input.  The trailing newline is stripped.
The prompt string, if given, is printed to standard output without a
trailing newline before reading input.
If the user hits EOF (*nix: Ctrl-D, Windows: Ctrl-Z+Return), raise EOFError.`

func builtin_input(self python.Object, args python.Tuple) (python.Object, error) {
	var prompt python.Object = python.None

	err := python.UnpackTuple(args, python.StringDict{}, "input", 0, 1, &prompt)
	if err != nil {
		return nil, err
	}

	// Use InputHook if available (e.g., in REPL mode)
	if python.InputHook != nil {
		promptStr := ""
		if prompt != python.None {
			s, ok := prompt.(python.String)
			if !ok {
				return nil, python.ExceptionNewf(python.TypeError, "input() prompt must be a string")
			}
			promptStr = string(s)
		}
		line, err := python.InputHook(promptStr)
		if err != nil {
			if errors.Is(err, io.EOF) {
				return nil, python.ExceptionNewf(python.EOFError, "EOF when reading a line")
			}
			return nil, err
		}
		return python.String(line), nil
	}

	sysModule, err := self.(*python.Module).Context.GetModule("sys")
	if err != nil {
		return nil, err
	}

	stdin, _ := sysModule.Globals.Get("stdin")
	stdout, _ := sysModule.Globals.Get("stdout")

	if prompt != python.None {
		write, err := python.GetAttrString(stdout, "write")
		if err != nil {
			return nil, err
		}
		_, err = python.Call(write, python.Tuple{prompt}, python.StringDict{})
		if err != nil {
			return nil, err
		}

		flush, err := python.GetAttrString(stdout, "flush")
		if err == nil {
			python.Call(flush, nil, python.StringDict{})
		}
	}

	readline, err := python.GetAttrString(stdin, "readline")
	if err != nil {
		return nil, err
	}
	result, err := python.Call(readline, nil, python.StringDict{})
	if err != nil {
		return nil, err
	}
	line, ok := result.(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "object.readline() should return a str object, got %s", result.Type().Name)
	}
	if line == "" {
		return nil, python.ExceptionNewf(python.EOFError, "EOF when reading a line")
	}
	line = python.String(strings.TrimRight(string(line), "\r\n"))
	return line, nil
}

const exit_doc = `exit([status])

Exit the interpreter by raising SystemExit(status).`

const quit_doc = `quit([status])

Alias for exit().`

func builtin_exit(self python.Object, args python.Tuple) (python.Object, error) {
	return builtinExit("exit", args)
}

func builtin_quit(self python.Object, args python.Tuple) (python.Object, error) {
	return builtinExit("quit", args)
}

func builtinExit(name string, args python.Tuple) (python.Object, error) {
	var exitCode python.Object
	err := python.UnpackTuple(args, python.StringDict{}, name, 0, 1, &exitCode)
	if err != nil {
		return nil, err
	}
	exc, err := python.ExceptionNew(python.SystemExit, args, python.StringDict{})
	if err != nil {
		return nil, err
	}
	return nil, exc.(*python.Exception)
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

func builtin_sum(self python.Object, args python.Tuple) (python.Object, error) {
	var seq python.Object
	var start python.Object
	err := python.UnpackTuple(args, python.StringDict{}, "sum", 1, 2, &seq, &start)
	if err != nil {
		return nil, err
	}
	if start == nil {
		start = python.Int(0)
	} else {
		switch start.(type) {
		case python.Bytes:
			return nil, python.ExceptionNewf(python.TypeError, "sum() can't sum bytes [use b''.join(seq) instead]")
		case python.String:
			return nil, python.ExceptionNewf(python.TypeError, "sum() can't sum strings [use ''.join(seq) instead]")
		}
	}

	iter, err := python.Iter(seq)
	if err != nil {
		return nil, err
	}

	for {
		item, err := python.Next(iter)
		if err != nil {
			if python.IsException(python.StopIteration, err) {
				break
			}
			return nil, err
		}
		start, err = python.Add(start, item)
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

func builtin_sorted(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	const funcName = "sorted"
	var iterable python.Object
	err := python.UnpackTuple(args, python.StringDict{}, funcName, 1, 1, &iterable)
	if err != nil {
		return nil, err
	}
	l, err := python.SequenceList(iterable)
	if err != nil {
		return nil, err
	}
	err = python.SortInPlace(l, kwargs, funcName)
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
func writeBuiltin(self python.Object, text string) error {
	if builtinOut != os.Stdout {
		if _, err := io.WriteString(builtinOut, text); err != nil {
			return python.ExceptionNewf(python.OSError, "failed to write builtin output: %v", err)
		}
		return nil
	}
	if module, ok := self.(*python.Module); ok && module != nil && module.Context != nil {
		sysModule, err := module.Context.GetModule("sys")
		if err == nil {
			if stdout, ok := sysModule.Globals.Get("stdout"); ok {
				write, err := python.GetAttrString(stdout, "write")
				if err != nil {
					return err
				}
				if _, err := python.Call(write, python.Tuple{python.String(text)}, python.StringDict{}); err != nil {
					return err
				}
				return nil
			}
		}
	}
	if _, err := io.WriteString(builtinOut, text); err != nil {
		return python.ExceptionNewf(python.OSError, "failed to write builtin output: %v", err)
	}
	return nil
}

const aiter_doc = `Return an AsyncIterator for an AsyncIterable object.`

// builtin_aiter implements aiter(async_iterable). It looks up __aiter__,
// calls it and validates that the result is an async iterator (has an
// __anext__ method), raising CPython 3.15's TypeErrors otherwise.
func builtin_aiter(self python.Object, args python.Tuple) (python.Object, error) {
	if len(args) != 1 {
		return nil, python.ExceptionNewf(python.TypeError, "aiter() takes exactly one argument (%d given)", len(args))
	}
	obj := args[0]
	iterObj, err := python.GetAttrString(obj, "__aiter__")
	if err != nil {
		if python.IsException(python.AttributeError, err) {
			return nil, python.ExceptionNewf(python.TypeError, "'%s' object is not an async iterable", obj.Type().Name)
		}
		return nil, err
	}
	it, err := python.Call(iterObj, nil, python.StringDict{})
	if err != nil {
		return nil, err
	}
	if _, err := python.GetAttrString(it, "__anext__"); err != nil {
		if python.IsException(python.AttributeError, err) {
			return nil, python.ExceptionNewf(python.TypeError, "%s.__aiter__() must return an async iterator, not %s",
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
func builtin_anext(self python.Object, args python.Tuple) (python.Object, error) {
	if len(args) < 1 {
		return nil, python.ExceptionNewf(python.TypeError, "anext expected at least 1 argument, got %d", len(args))
	}
	if len(args) > 2 {
		return nil, python.ExceptionNewf(python.TypeError, "anext expected at most 2 arguments, got %d", len(args))
	}
	it := args[0]
	anextObj, err := python.GetAttrString(it, "__anext__")
	if err != nil {
		if python.IsException(python.AttributeError, err) {
			return nil, python.ExceptionNewf(python.TypeError, "'%s' object is not an async iterator", it.Type().Name)
		}
		return nil, err
	}
	res, err := python.Call(anextObj, nil, python.StringDict{})
	if err != nil && len(args) == 2 && python.IsException(python.StopAsyncIteration, err) {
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
func builtin_breakpoint(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	const lostHook = "lost sys.breakpointhook"
	module, ok := self.(*python.Module)
	if !ok || module == nil || module.Context == nil {
		return nil, python.ExceptionNewf(python.RuntimeError, lostHook)
	}
	sysModule, err := module.Context.GetModule("sys")
	if err != nil {
		return nil, python.ExceptionNewf(python.RuntimeError, lostHook)
	}
	hook, err := python.GetAttrString(sysModule, "breakpointhook")
	if err != nil {
		if python.IsException(python.AttributeError, err) {
			return nil, python.ExceptionNewf(python.RuntimeError, lostHook)
		}
		return nil, err
	}
	return python.Call(hook, args, kwargs)
}

const help_doc = `Define the builtin 'help'.

This is a wrapper around pydoc.help that provides a helpful message
when 'help' is typed at the Python interactive prompt.

Calling help() at the Python prompt starts an interactive help session.
Calling help(thing) prints help for the python object 'thing'.
`

// helpModuleName returns the __name__ global of a module, or fallback when it
// is missing or not a string.
func helpModuleName(module *python.Module, fallback string) string {
	if module == nil {
		return fallback
	}
	if v, ok := module.Globals.Get("__name__"); ok {
		if s, ok := v.(python.String); ok {
			return string(s)
		}
	}
	return fallback
}

// functionSignature formats a Python function's name and parameters the way
// pydoc displays a simple function definition.
func functionSignature(f *python.Function) string {
	var params []string
	argcount := int(f.Code.Argcount)
	if argcount > len(f.Code.Varnames) {
		argcount = len(f.Code.Varnames)
	}
	params = append(params, f.Code.Varnames[:argcount]...)
	next := argcount
	if f.Code.Flags&python.CO_VARARGS != 0 && next < len(f.Code.Varnames) {
		params = append(params, "*"+f.Code.Varnames[next])
		next++
	}
	if f.Code.Flags&python.CO_VARKEYWORDS != 0 && next < len(f.Code.Varnames) {
		params = append(params, "**"+f.Code.Varnames[next])
	}
	return fmt.Sprintf("%s(%s)", f.Name, strings.Join(params, ", "))
}

// formatFunctionHelp renders help(f) in the same layout pydoc uses for a
// plain Python function: a Help on line, the signature and an indented doc.
func formatFunctionHelp(f *python.Function, module, doc string) string {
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
func objectDocInfo(obj python.Object) (kind, name, module, doc string) {
	switch o := obj.(type) {
	case *python.Method:
		kind = "built-in function"
		name = o.Name
		module = helpModuleName(o.Module, "builtins")
		if o.Doc != "" {
			return kind, name, module, o.Doc
		}
		return kind, name, module, ""
	case *python.Type:
		kind = "class"
		name = o.Name
		module = "builtins"
		if v := o.NativeGetAttrOrNil("__module__"); v != nil {
			if s, ok := v.(python.String); ok {
				module = string(s)
			}
		}
		return kind, name, module, o.Doc
	case *python.Function:
		kind = "function"
		name = o.Name
		module = "__main__"
		if v, ok := o.Globals.Get("__name__"); ok {
			if s, ok := v.(python.String); ok {
				module = string(s)
			}
		}
		if s, ok := o.Doc.(python.String); ok {
			return kind, name, module, string(s)
		}
		return kind, name, module, ""
	case *python.Module:
		kind = "module"
		name = helpModuleName(o, "???")
		if v, ok := o.Globals.Get("__doc__"); ok {
			if s, ok := v.(python.String); ok {
				return kind, name, "", string(s)
			}
		}
		return kind, name, "", ""
	default:
		// Ask for __doc__ as a last resort. A failed lookup or a non-string
		// value means the object has no usable documentation.
		if v, err := python.GetAttrString(obj, "__doc__"); err == nil {
			if s, ok := v.(python.String); ok && s != "" {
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
func builtin_help(self python.Object, args python.Tuple) (python.Object, error) {
	if len(args) > 1 {
		return nil, python.ExceptionNewf(python.TypeError, "help() takes at most 1 argument (%d given)", len(args))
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
		return python.None, nil
	}
	obj := args[0]
	kind, name, module, doc := objectDocInfo(obj)
	if kind == "function" {
		if f, ok := obj.(*python.Function); ok && doc != "" {
			if err := writeBuiltin(self, formatFunctionHelp(f, module, doc)); err != nil {
				return nil, err
			}
			return python.None, nil
		}
	}
	if doc == "" {
		text := fmt.Sprintf("No documentation found for %s.\n", obj.Type().Name)
		if err := writeBuiltin(self, text); err != nil {
			return nil, err
		}
		return python.None, nil
	}
	if err := writeBuiltin(self, formatGenericHelp(kind, name, module, doc)); err != nil {
		return nil, err
	}
	return python.None, nil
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
func builtin_copyright(self python.Object, args python.Tuple) (python.Object, error) {
	if err := writeBuiltin(self, copyright_text); err != nil {
		return nil, err
	}
	return python.None, nil
}

const credits_doc = `interactive prompt objects for printing the license text, a list of
contributors and the copyright notice.`

// credits_text is the credits text CPython 3.15 prints from credits().
const credits_text = `Thanks to CWI, CNRI, BeOpen, Zope Corporation, the Python Software
Foundation, and a cast of thousands for supporting Python
development.  See www.python.org for more information.`

// builtin_credits prints the Python contributors credits and returns None.
func builtin_credits(self python.Object, args python.Tuple) (python.Object, error) {
	if err := writeBuiltin(self, credits_text); err != nil {
		return nil, err
	}
	return python.None, nil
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
func builtin_license(self python.Object, args python.Tuple) (python.Object, error) {
	if err := writeBuiltin(self, license_text); err != nil {
		return nil, err
	}
	return python.None, nil
}
