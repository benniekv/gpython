// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Exception objects

package pytypes

import (
	"fmt"
	"io"
	"log"
)

// A python Exception object
type Exception struct {
	Base            *Type
	Args            Object
	Traceback       Object
	Context         Object
	Cause           Object
	SuppressContext bool
	Dict            StringDict // anything else that we want to stuff in
}

// A python exception info block
type ExceptionInfo struct {
	Type      *Type
	Value     Object
	Traceback *Traceback
}

// Make Exception info statisfy the error interface

var (
	// Exception heirachy
	BaseException     = ObjectType.NewTypeFlags("BaseException", "Common base class for all exceptions", ExceptionNew, nil, ObjectType.Flags|TPFLAGS_BASE_EXC_SUBCLASS)
	SystemExit        = BaseException.NewType("SystemExit", "Request to exit from the interpreter.", nil, nil)
	KeyboardInterrupt = BaseException.NewType("KeyboardInterrupt", "Program interrupted by user.", nil, nil)
	GeneratorExit     = BaseException.NewType("GeneratorExit", "Request that a generator exit.", nil, nil)
	ExceptionType     = BaseException.NewType("Exception", "Common base class for all non-exit exceptions.", nil, nil)
	StopIteration     = ExceptionType.NewType("StopIteration", "Signal the end from iterator.__next__().", nil, nil)
	// StopAsyncIteration was added in 3.5 and is raised by an async iterator's
	// __anext__ when it is exhausted; CPython 3.15 gives it Exception as its
	// only base.
	StopAsyncIteration = ExceptionType.NewType("StopAsyncIteration", "Signal the end from iterator.__anext__().", nil, nil)
	// BaseExceptionGroup is the PEP 654 exception group. Its only base is
	// BaseException, so it is not itself an Exception; ExceptionGroup adds
	// Exception to its bases below. Constructed through exceptionGroupNew;
	// subgroup, split, derive and the except* helpers live in
	// internal/pytypes/exceptiongroup.go (phase 24).
	// New is installed in init(): referring to exceptionGroupNew here would
	// create an initialization cycle because that function names
	// ExceptionGroup, which in turn refers back to this type for its flags.
	BaseExceptionGroup = BaseException.NewTypeFlags("BaseExceptionGroup", "A base class for exception groups.", nil, nil, BaseException.Flags)
	// ExceptionGroup has two bases in CPython 3.15, BaseExceptionGroup and
	// Exception, so it cannot use NewTypeFlags, which accepts only one base.
	// makeExceptionGroupType builds the two-base type and queues it for Ready.
	ExceptionGroup     = makeExceptionGroupType()
	ArithmeticError    = ExceptionType.NewType("ArithmeticError", "Base class for arithmetic errors.", nil, nil)
	FloatingPointError = ArithmeticError.NewType("FloatingPointError", "Floating point operation failed.", nil, nil)
	OverflowError      = ArithmeticError.NewType("OverflowError", "Result too large to be represented.", nil, nil)
	ZeroDivisionError  = ArithmeticError.NewType("ZeroDivisionError", "Second argument to a division or modulo operation was zero.", nil, nil)
	AssertionError     = ExceptionType.NewType("AssertionError", "Assertion failed.", nil, nil)
	AttributeError     = ExceptionType.NewType("AttributeError", "Attribute not found.", nil, nil)
	BufferError        = ExceptionType.NewType("BufferError", "Buffer error.", nil, nil)
	EOFError           = ExceptionType.NewType("EOFError", "Read beyond end of file.", nil, nil)
	ImportError        = ExceptionType.NewType("ImportError", "Import can't find module, or can't find name in module.", nil, nil)
	// ModuleNotFoundError was added in 3.6 as the ImportError raised when the
	// module itself is missing rather than a name inside it.
	ModuleNotFoundError    = ImportError.NewType("ModuleNotFoundError", "Module not found.", nil, nil)
	LookupError            = ExceptionType.NewType("LookupError", "Base class for lookup errors.", nil, nil)
	IndexError             = LookupError.NewType("IndexError", "Sequence index out of range.", nil, nil)
	KeyError               = LookupError.NewType("KeyError", "Mapping key not found.", nil, nil)
	MemoryError            = ExceptionType.NewType("MemoryError", "Out of memory.", nil, nil)
	NameError              = ExceptionType.NewType("NameError", "Name not found globally.", nil, nil)
	UnboundLocalError      = NameError.NewType("UnboundLocalError", "Local name referenced but not bound to a value.", nil, nil)
	OSError                = ExceptionType.NewType("OSError", "Base class for I/O related errors.", nil, nil)
	BlockingIOError        = OSError.NewType("BlockingIOError", "I/O operation would block.", nil, nil)
	ChildProcessError      = OSError.NewType("ChildProcessError", "Child process error.", nil, nil)
	ConnectionError        = OSError.NewType("ConnectionError", "Connection error.", nil, nil)
	BrokenPipeError        = ConnectionError.NewType("BrokenPipeError", "Broken pipe.", nil, nil)
	ConnectionAbortedError = ConnectionError.NewType("ConnectionAbortedError", "Connection aborted.", nil, nil)
	ConnectionRefusedError = ConnectionError.NewType("ConnectionRefusedError", "Connection refused.", nil, nil)
	ConnectionResetError   = ConnectionError.NewType("ConnectionResetError", "Connection reset.", nil, nil)
	FileExistsError        = OSError.NewType("FileExistsError", "File already exists.", nil, nil)
	FileNotFoundError      = OSError.NewType("FileNotFoundError", "File not found.", nil, nil)
	InterruptedError       = OSError.NewType("InterruptedError", "Interrupted by signal.", nil, nil)
	IsADirectoryError      = OSError.NewType("IsADirectoryError", "Operation doesn't work on directories.", nil, nil)
	NotADirectoryError     = OSError.NewType("NotADirectoryError", "Operation only works on directories.", nil, nil)
	PermissionError        = OSError.NewType("PermissionError", "Not enough permissions.", nil, nil)
	ProcessLookupError     = OSError.NewType("ProcessLookupError", "Process not found.", nil, nil)
	TimeoutError           = OSError.NewType("TimeoutError", "Timeout expired.", nil, nil)
	ReferenceError         = ExceptionType.NewType("ReferenceError", "Weak ref proxy used after referent went away.", nil, nil)
	RuntimeError           = ExceptionType.NewType("RuntimeError", "Unspecified run-time error.", nil, nil)
	NotImplementedError    = RuntimeError.NewType("NotImplementedError", "Method or function hasn't been implemented yet.", nil, nil)
	// RecursionError was split out of RuntimeError in 3.5; CPython 3.15
	// raises it instead of RuntimeError when the recursion limit is exceeded.
	RecursionError = RuntimeError.NewType("RecursionError", "Recursion limit exceeded.", nil, nil)
	// PythonFinalizationError was added in 3.13 for operations attempted while
	// the interpreter is finalizing; CPython 3.15 derives it from RuntimeError.
	PythonFinalizationError = RuntimeError.NewType("PythonFinalizationError", "Operation blocked by shutdown.", nil, nil)
	SyntaxError             = ExceptionType.NewType("SyntaxError", "Invalid syntax.", nil, nil)
	IndentationError        = SyntaxError.NewType("IndentationError", "Improper indentation.", nil, nil)
	TabError                = IndentationError.NewType("TabError", "Improper mixture of spaces and tabs.", nil, nil)
	SystemError             = ExceptionType.NewType("SystemError", "Internal error in the Gpython interpreter.\n\nPlease report this to the Gpython maintainer, along with the traceback,\nthe Gpython version, and the hardware/OS platform and version.", nil, nil)
	TypeError               = ExceptionType.NewType("TypeError", "Inappropriate argument type.", nil, nil)
	ValueError              = ExceptionType.NewType("ValueError", "Inappropriate argument value (of correct type).", nil, nil)
	UnicodeError            = ValueError.NewType("UnicodeError", "Unicode related error.", nil, nil)
	UnicodeDecodeError      = UnicodeError.NewType("UnicodeDecodeError", "Unicode decoding error.", nil, nil)
	UnicodeEncodeError      = UnicodeError.NewType("UnicodeEncodeError", "Unicode encoding error.", nil, nil)
	UnicodeTranslateError   = UnicodeError.NewType("UnicodeTranslateError", "Unicode translation error.", nil, nil)
	Warning                 = ExceptionType.NewType("Warning", "Base class for warning categories.", nil, nil)
	// EncodingWarning is issued by open() when encoding is omitted and UTF-8
	// mode is off, and by sys.flags warnings; CPython 3.15 derives it from
	// Warning.
	EncodingWarning           = Warning.NewType("EncodingWarning", "Base class for warnings about encodings.", nil, nil)
	DeprecationWarning        = Warning.NewType("DeprecationWarning", "Base class for warnings about deprecated features.", nil, nil)
	PendingDeprecationWarning = Warning.NewType("PendingDeprecationWarning", "Base class for warnings about features which will be deprecated\nin the future.", nil, nil)
	RuntimeWarning            = Warning.NewType("RuntimeWarning", "Base class for warnings about dubious runtime behavior.", nil, nil)
	SyntaxWarning             = Warning.NewType("SyntaxWarning", "Base class for warnings about dubious syntax.", nil, nil)
	UserWarning               = Warning.NewType("UserWarning", "Base class for warnings generated by user code.", nil, nil)
	FutureWarning             = Warning.NewType("FutureWarning", "Base class for warnings about constructs that will change semantically\nin the future.", nil, nil)
	ImportWarning             = Warning.NewType("ImportWarning", "Base class for warnings about probable mistakes in module imports", nil, nil)
	UnicodeWarning            = Warning.NewType("UnicodeWarning", "Base class for warnings about Unicode related problems, mostly\nrelated to conversion problems.", nil, nil)
	BytesWarning              = Warning.NewType("BytesWarning", "Base class for warnings about bytes and buffer related problems, mostly\nrelated to conversion from str or comparing to str.", nil, nil)
	ResourceWarning           = Warning.NewType("ResourceWarning", "Base class for warnings about resource usage.", nil, nil)
	// EnvironmentError and IOError are aliases for OSError in CPython 3.15,
	// not subclasses: EnvironmentError is OSError and IOError is OSError.
	// Keeping them as the same *Type preserves that identity for isinstance,
	// except and the builtins module globals.
	EnvironmentError = OSError
	// IOError is an alias for OSError, as in CPython 3.15.
	IOError = OSError
	// Singleton exceptions
	NotImplemented Object
)

// makeExceptionGroupType builds ExceptionGroup, the two-base exception group
// type. Go-defined types made with NewTypeFlags have a single base; CPython
// 3.15 gives ExceptionGroup the bases BaseExceptionGroup and Exception, so
// its MRO contains both. It is queued with TypeDelayReady like the other
// Go-defined types. New is installed in init() to avoid an initialization
// cycle through exceptionGroupNew's reference to ExceptionGroup.
func makeExceptionGroupType() *Type {
	t := &Type{
		ObjectType: TypeType,
		Name:       "ExceptionGroup",
		Doc:        "A base class for exception groups with only Exception subclasses.",
		Init:       ObjectInit,
		Flags:      BaseExceptionGroup.Flags,
		Dict:       NewStringDict(),
		Bases:      Tuple{BaseExceptionGroup, ExceptionType},
		Base:       BaseExceptionGroup,
	}
	TypeDelayReady(t)
	return t
}

func init() {
	// Install the exception group constructors here rather than in the var
	// initializers: exceptionGroupNew names ExceptionGroup, so assigning it
	// during package variable initialization forms an initialization cycle.
	BaseExceptionGroup.New = exceptionGroupNew
	ExceptionGroup.New = exceptionGroupNew
	// __traceback__ exposes the traceback attached when the VM catches the
	// exception. It returns None when no traceback has been attached, as
	// CPython 3.15 does. The VM sets Exception.Traceback when it enters an
	// exception handler; phase 23's comprehension test walks the traceback
	// frames to assert an inlined comprehension adds no frame.
	BaseException.Dict.Set("__traceback__", &Property{
		Fget: func(self Object) (Object, error) {
			e := self.(*Exception)
			if e.Traceback == nil {
				return None, nil
			}
			return e.Traceback, nil
		},
		Fset: func(self, value Object) error {
			if value == None {
				self.(*Exception).Traceback = nil
				return nil
			}
			if _, ok := value.(*Traceback); !ok {
				return ExceptionNewf(TypeError, "__traceback__ must be a traceback or None")
			}
			self.(*Exception).Traceback = value
			return nil
		},
	})
	// StopIteration.value is the first argument the exception was
	// constructed with, or None when it has none. Coroutine and async
	// generator awaitables carry their completion value in it.
	StopIteration.Dict.Set("value", &Property{
		Fget: func(self Object) (Object, error) {
			e := self.(*Exception)
			if args, ok := e.Args.(Tuple); ok && len(args) > 0 {
				return args[0], nil
			}
			return None, nil
		},
	})
	var err error
	NotImplemented, err = ExceptionNew(NotImplementedError, nil, StringDict{})
	if err != nil {
		log.Fatalf("Failed to make NotImplemented")
	}
}

// Type of this object
func (e *Exception) Type() *Type {
	return e.Base
}

// Go error interface
func (e *Exception) Error() string {
	// FIXME is this really how exceptions get their message stored?
	// should it be in the dict??
	message := e.Base.Name
	if args, ok := e.Args.(Tuple); ok {
		for i, arg := range args {
			if i == 0 {
				message += ": "
			} else {
				message += ", "
			}
			repr, err := ReprAsString(arg)
			if err == nil {
				message += repr
			} else {
				message += "?"
			}
		}
	}
	// FIXME Print out special stuff for things which look like SyntaxErrors
	if lineno, ok := e.Dict.Get("lineno"); ok && lineno != nil {
		filename, _ := e.Dict.Get("filename")
		offset, _ := e.Dict.Get("offset")
		line, _ := e.Dict.Get("line")
		message = fmt.Sprintf("\n  File \"%v\", line %v, offset %v\n    %s\n\n", filename, lineno, offset, line) + message
	}
	return message
}

// Go error interface
func (e ExceptionInfo) Error() string {
	if e.Value == nil {
		return "ExceptionInfo{<nil>}"
	}
	if exception, ok := e.Value.(*Exception); ok {
		return exception.Error()
	}
	return e.Value.Type().Name
}

// Dump a traceback for exc to w
func (exc *ExceptionInfo) TracebackDump(w io.Writer) {
	if exc == nil {
		fmt.Fprintf(w, "Traceback <nil>\n")
		return
	}
	fmt.Fprintf(w, "Traceback (most recent call last):\n")
	exc.Traceback.TracebackDump(w)
	fmt.Fprintf(w, "%v\n", exc.Value)
}

// Test for being set
func (exc *ExceptionInfo) IsSet() bool {
	return exc.Type != nil
}

// GetDict returns the exception's attribute dictionary. Exceptions stored
// attributes in Dict but did not implement IGetDict, so once a Python-defined
// exception subclass stopped being represented as a *Type, GetAttrString and
// SetAttrString could no longer read or write attributes such as the `msg`
// set by a subclass __init__ or ExceptionGroup's `message`/`exceptions`.
func (e *Exception) GetDict() StringDict {
	return e.Dict
}

// exceptionNew
func exceptionNew(metatype *Type, args Tuple) *Exception {
	return &Exception{
		Base: metatype,
		Args: args.Copy(),
		Dict: NewStringDict(),
	}
}

// ExceptionNew
func ExceptionNew(metatype *Type, args Tuple, kwargs StringDict) (Object, error) {
	if kwargs.Len() != 0 {
		// FIXME this causes an initialization loop
		// return nil, ExceptionNewf(TypeError, "%s does not take keyword arguments", metatype.Name)
		return nil, fmt.Errorf("TypeError: %s does not take keyword arguments", metatype.Name)
	}
	return exceptionNew(metatype, args), nil
}

// exceptionClassNew constructs an instance of a Python-defined exception
// subclass. TypeNew installs this as New when the best base is a
// BaseException subclass: ObjectNew allocated a *Type, so `raise D('x')` for
// `class D(RuntimeError): pass` hit MakeException's *Type branch and raised
// TypeError("exceptions must derive from BaseException"), and str(D('x')) was
// the default object repr (`<D object at 0x...>`). Returning an *Exception
// with Base set to the heap class makes D('x') an exception instance.
//
// A subclass of BaseExceptionGroup goes through exceptionGroupNew so the
// message and exceptions validation and attributes are inherited.
func exceptionClassNew(t *Type, args Tuple, kwargs StringDict) (Object, error) {
	if t.Base != nil && t.Base.IsSubtype(BaseExceptionGroup) {
		return exceptionGroupNew(t, args, kwargs)
	}
	return &Exception{
		Base: t,
		Args: args.Copy(),
		Dict: NewStringDict(),
	}, nil
}

// exceptionClassInit is the Init for a Python-defined exception subclass.
// CPython's BaseException_new records the constructor arguments in .args
// before __init__ runs, so a subclass __init__ that does not call
// super().__init__ still leaves D('x').args == ('x',). ObjectInit cannot do
// this for an *Exception: its __init__ dispatch only runs when self is a
// *Type, which was the same representation bug exceptionClassNew repairs.
func exceptionClassInit(self Object, args Tuple, kwargs StringDict) error {
	e, ok := self.(*Exception)
	if !ok {
		return ObjectInit(self, args, kwargs)
	}
	e.Args = args.Copy()
	t := e.Type()
	init := t.Lookup("__init__")
	if init == nil {
		if kwargs.Len() != 0 {
			return ExceptionNewf(TypeError, "%s() takes no keyword arguments", t.Name)
		}
		return nil
	}
	newArgs := make(Tuple, len(args)+1)
	newArgs[0] = self
	copy(newArgs[1:], args)
	_, err := Call(init, newArgs, kwargs)
	return err
}

// exceptionGroupItems returns the items of a sequence accepted as the second
// argument of BaseExceptionGroup/ExceptionGroup. CPython accepts any sequence
// (a list or tuple are the common cases; strings are sequences too and then
// fail the per-item check) and rejects mappings such as dict with "must be a
// sequence".
func exceptionGroupItems(obj Object) ([]Object, bool) {
	switch seq := obj.(type) {
	case *List:
		return seq.Items, true
	case Tuple:
		return []Object(seq), true
	case String:
		items := make([]Object, 0, len(seq))
		for _, r := range string(seq) {
			items = append(items, String(string(r)))
		}
		return items, true
	default:
		return nil, false
	}
}

// exceptionGroupNew constructs a BaseExceptionGroup or ExceptionGroup.
// CPython 3.15 validates both arguments in __new__ with these exact messages:
// a non-str message is a TypeError ("BaseExceptionGroup.__new__() argument 1
// must be str, not int"), a non-sequence exceptions argument is a TypeError
// ("second argument (exceptions) must be a sequence"), an empty sequence or an
// item that is not a BaseException instance is a ValueError ("second argument
// (exceptions) must be a non-empty sequence" / "Item 0 of second argument
// (exceptions) is not an exception"), and an ExceptionGroup may not contain a
// plain BaseException ("Cannot nest BaseExceptions in an ExceptionGroup").
// args is stored as (message, exceptions) with the caller's sequence object,
// message and exceptions as attributes; exceptions is the tuple of items.
// The behaviour of subgroup, split, derive and the except* matching helpers
// is implemented in internal/pytypes/exceptiongroup.go (phase 24).
func exceptionGroupNew(t *Type, args Tuple, kwargs StringDict) (Object, error) {
	if len(args) != 2 {
		return nil, ExceptionNewf(TypeError, "BaseExceptionGroup.__new__() takes exactly 2 arguments (%d given)", len(args))
	}
	if kwargs.Len() != 0 {
		return nil, ExceptionNewf(TypeError, "%s() takes no keyword arguments", t.Name)
	}
	message, ok := args[0].(String)
	if !ok {
		return nil, ExceptionNewf(TypeError, "BaseExceptionGroup.__new__() argument 1 must be str, not %s", args[0].Type().Name)
	}
	items, ok := exceptionGroupItems(args[1])
	if !ok {
		return nil, ExceptionNewf(TypeError, "second argument (exceptions) must be a sequence")
	}
	if len(items) == 0 {
		return nil, ExceptionNewf(ValueError, "second argument (exceptions) must be a non-empty sequence")
	}
	exceptions := make(Tuple, len(items))
	allExceptions := true
	for i, item := range items {
		exc, ok := item.(*Exception)
		if !ok {
			return nil, ExceptionNewf(ValueError, "Item %d of second argument (exceptions) is not an exception", i)
		}
		// ExceptionGroup itself may only contain Exception subclasses;
		// BaseExceptionGroup may also hold BaseException instances.
		if t.IsSubtype(ExceptionGroup) && !exc.Type().IsSubtype(ExceptionType) {
			if t == ExceptionGroup {
				return nil, ExceptionNewf(TypeError, "Cannot nest BaseExceptions in an ExceptionGroup")
			}
			return nil, ExceptionNewf(TypeError, "Cannot nest BaseExceptions in '%s'", t.Name)
		}
		if !exc.Type().IsSubtype(ExceptionType) {
			allExceptions = false
		}
		exceptions[i] = exc
	}
	// CPython 3.15's BaseExceptionGroup constructor returns an ExceptionGroup
	// instance when every item is an Exception subclass, so isinstance(g,
	// Exception) is true in that case. A plain BaseExceptionGroup with any
	// BaseException item stays a BaseExceptionGroup.
	resultType := t
	if t == BaseExceptionGroup && allExceptions {
		resultType = ExceptionGroup
	}
	e := exceptionNew(resultType, Tuple{message, args[1]})
	e.Dict.Set("message", message)
	e.Dict.Set("exceptions", exceptions)
	return e, nil
}

// exceptionGroupStr formats an exception group as CPython 3.15 does:
// "message (N sub-exception)" for one item and "message (N sub-exceptions)"
// for any other count.
func exceptionGroupStr(e *Exception) Object {
	message := String("")
	if msg, ok := e.Dict.Get("message"); ok {
		if s, ok := msg.(String); ok {
			message = s
		}
	}
	count := 0
	if exceptions, ok := e.Dict.Get("exceptions"); ok {
		if tuple, ok := exceptions.(Tuple); ok {
			count = len(tuple)
		}
	}
	plural := "s"
	if count == 1 {
		plural = ""
	}
	return String(fmt.Sprintf("%s (%d sub-exception%s)", message, count, plural))
}

// ExceptionNewf - make a new exception with fmt parameters
func ExceptionNewf(metatype *Type, format string, a ...interface{}) *Exception {
	message := fmt.Sprintf(format, a...)
	return &Exception{
		Base: metatype,
		Args: Tuple{String(message)},
		Dict: NewStringDict(),
	}
}

/*
	if py.ExceptionClassCheck(exc) {
		t = exc.(*py.Type)
		value = py.Call(exc, nil, py.StringDict{})
		if value == nil {
			return exitException
		}
		if !py.ExceptionInstanceCheck(value) {
			PyErr_Format(PyExc_TypeError, "calling %s should have returned an instance of BaseException, not %s", t.Name, value.Type().Name)
			return exitException
		}
	} else if t = py.ExceptionInstanceCheck(exc); t != nil {
		value = exc
	} else {
		// Not something you can raise.  You get an exception
		// anyway, just not what you specified :-)
		PyErr_SetString(PyExc_TypeError, "exceptions must derive from BaseException")
		return exitException
	}
*/

// Coerce an object into an exception instance one way or another
func MakeException(r interface{}) *Exception {
	switch x := r.(type) {
	case *Exception:
		return x
	case *Type:
		if x.Flags&TPFLAGS_BASE_EXC_SUBCLASS != 0 {
			return exceptionNew(x, nil)
		} else {
			return ExceptionNewf(TypeError, "exceptions must derive from BaseException")
		}
	case error:
		return exceptionNew(SystemError, Tuple{String(x.Error())})
	case string:
		return exceptionNew(SystemError, Tuple{String(x)})
	default:
		return exceptionNew(SystemError, Tuple{String(fmt.Sprintf("Unknown error %#v", r))})
	}
}

// First calls MakeException then adds the extra details in to make it a SyntaxError
func MakeSyntaxError(r interface{}, filename string, lineno int, offset int, line string) *Exception {
	// FIXME add more stuff to make it a SyntaxError!
	// see Python/errors.c PyErr_SyntaxLocationObject
	e := MakeException(r)
	e.Dict.Set("filename", String(filename))
	e.Dict.Set("lineno", Int(lineno))
	e.Dict.Set("offset", Int(offset))
	e.Dict.Set("line", String(line))
	return e
}

/*
#define PyType_HasFeature(t,f)  (((t)->tp_flags & (f)) != 0)

#define PyType_FastSubclass(t,f)  PyType_HasFeature(t,f)

#define PyType_Check(op) \
    PyType_FastSubclass(Py_TYPE(op), Py_TPFLAGS_TYPE_SUBCLASS)

#define PyType_CheckExact(op) (Py_TYPE(op) == &PyType_Type)

#define PyExceptionClass_Check(x)                                       \
    (PyType_Check((x)) &&                                               \
     PyType_FastSubclass((PyTypeObject*)(x), Py_TPFLAGS_BASE_EXC_SUBCLASS))

#define PyExceptionInstance_Check(x)                    \
    PyType_FastSubclass((x)->ob_type, Py_TPFLAGS_BASE_EXC_SUBCLASS)

#define PyExceptionClass_Name(x) \
     ((char *)(((PyTypeObject*)(x))->tp_name))

#define PyExceptionInstance_Class(x) ((PyObject*)((x)->ob_type))
*/

// Checks that the object passed in is a class and is an exception
func ExceptionClassCheck(err Object) bool {
	if t, ok := err.(*Type); ok {
		// FIXME not telling instances and classes apart
		// properly! This could be an instance of something
		// here
		return t.Flags&TPFLAGS_BASE_EXC_SUBCLASS != 0
	}
	return false
}

// Check to see if err matches exc
//
// exc can be a tuple
//
// Used in except statements
func ExceptionGivenMatches(err, exc Object) bool {
	if err == nil || exc == nil {
		// maybe caused by "import exceptions" that failed early on
		return false
	}

	// Test the tuple case recursively
	if excTuple, ok := exc.(Tuple); ok {
		for i := range excTuple {
			if ExceptionGivenMatches(err, excTuple[i]) {
				return true
			}
		}
		return false
	}

	// err might be an instance, so check its class.
	if exception, ok := err.(*Exception); ok {
		err = exception.Type()
	}

	if ExceptionClassCheck(err) && ExceptionClassCheck(exc) {
		res := false
		// PyObject *exception, *value, *tb;
		// PyErr_Fetch(&exception, &value, &tb);

		// PyObject_IsSubclass() can recurse and therefore is
		// not safe (see test_bad_getattr in test.pickletester).
		res = err.(*Type).IsSubtype(exc.(*Type))
		// This function must not fail, so print the error here
		// if (res == -1) {
		// 	PyErr_WriteUnraisable(err);
		// 	res = false
		// }
		// PyErr_Restore(exception, value, tb);
		return res
	}

	return err == exc
}

// IsException matches the result of recover to an exception
//
// # For use to catch a single python exception from go code
//
// It can be an instance or the class itself
func IsException(exception *Type, r interface{}) bool {
	var t *Type
	switch ex := r.(type) {
	case ExceptionInfo:
		t = ex.Type
	case *Exception:
		t = ex.Type()
	case *Type:
		t = ex
	default:
		return false
	}
	// Exact instance or subclass match
	if t == exception {
		return true
	}
	// Can't be a subclass of exception
	if t.Flags&TPFLAGS_BASE_EXC_SUBCLASS == 0 {
		return false
	}
	// Now the full match
	return t.IsSubtype(exception)
}

// M__getattr__ supplies BaseException's .args attribute, any attribute
// stored in the exception's instance dictionary (import errors carry .name
// and .path there) and the default None for ImportError.name/path even when
// unset, matching CPython 3.15. It reports AttributeError for every other
// missing name. It used to return e.Args for any name, so
// `ValueError().exceptions` silently returned the args tuple instead of
// raising AttributeError as CPython 3.15 does.
func (e *Exception) M__getattr__(name string) (Object, error) {
	if name == "args" {
		return e.Args, nil
	}
	if value, ok := e.Dict.Get(name); ok {
		return value, nil
	}
	// CPython's ImportError initialises name, path and name_from to None,
	// so reading them on a plain ImportError() succeeds.
	if e.Base != nil && e.Base.IsSubtype(ImportError) &&
		(name == "name" || name == "path" || name == "name_from") {
		return None, nil
	}
	return nil, ExceptionNewf(AttributeError, "'%s' object has no attribute '%s'", e.Base.Name, name)
}

// M__str__ renders an exception like CPython 3.15. Three faults were fixed
// here: str(ValueError()) panicked by indexing Args[0] of an empty tuple
// (CPython returns ""); str(KeyError('k')) returned "k" (CPython reprs the
// single key as "'k'"); and multi-argument exceptions returned only the first
// argument instead of the Python tuple repr "('a', 'b')". ExceptionGroup has
// its own "message (N sub-exception[s])" format.
func (e *Exception) M__str__() (Object, error) {
	if e.Base.IsSubtype(ExceptionGroup) {
		return exceptionGroupStr(e), nil
	}
	args, ok := e.Args.(Tuple)
	if !ok {
		return Str(e.Args)
	}
	switch len(args) {
	case 0:
		return String(""), nil
	case 1:
		if e.Base.IsSubtype(KeyError) {
			repr, err := ReprAsString(args[0])
			if err != nil {
				return nil, err
			}
			return String(repr), nil
		}
		s, err := StrAsString(args[0])
		if err != nil {
			return nil, err
		}
		return String(s), nil
	default:
		s, err := StrAsString(args)
		if err != nil {
			return nil, err
		}
		return String(s), nil
	}
}

func (e *Exception) M__repr__() (Object, error) {
	if e.Base.IsSubtype(BaseExceptionGroup) {
		return exceptionGroupRepr(e)
	}
	typ := e.Base.Name
	args := e.Args.(Tuple)
	switch len(args) {
	case 0:
		return String(fmt.Sprintf("%s()", typ)), nil
	case 1:
		// A one-argument exception reprs its argument without tuple
		// commas: ValueError(1), not ValueError(1,). This became visible
		// when the phase 24 smoke test fixed Tuple.repr to add the trailing
		// comma for one-element tuples; the old exception repr relied on
		// that missing comma. CPython's BaseException repr special-cases
		// len(args) == 1 the same way.
		arg, err := ReprAsString(args[0])
		if err != nil {
			return nil, err
		}
		return String(fmt.Sprintf("%s(%s)", typ, arg)), nil
	}
	msg, err := args.M__repr__()
	if err != nil {
		return nil, err
	}
	return String(fmt.Sprintf("%s%s", typ, string(msg.(String)))), nil
}

// Check Interfaces
var (
	_ error = (*ExceptionInfo)(nil)

	_ error     = (*Exception)(nil)
	_ IGetDict  = (*Exception)(nil)
	_ I__str__  = (*Exception)(nil)
	_ I__repr__ = (*Exception)(nil)
)
