// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Frame objects

package pytypes

// What kind of block this is
type TryBlockType byte

const (
	TryBlockSetupLoop TryBlockType = iota
	TryBlockSetupExcept
	TryBlockSetupFinally
	TryBlockExceptHandler
)

// Store information about try blocks
type TryBlock struct {
	Type    TryBlockType // what kind of block this is
	Handler int32        // where to jump to find handler
	Level   int          // value stack level to pop to
}

// A python Frame object
type Frame struct {
	// Back       *Frame        // previous frame, or nil
	Context         Context    // host module (state) context
	Code            *Code      // code segment
	Builtins        StringDict // builtin symbol table
	Globals         StringDict // global symbol table
	Locals          StringDict // local symbol table
	Stack           []Object   // Valuestack
	LocalVars       Tuple      // Fast access local vars
	CellAndFreeVars Tuple      // Cellvars then Freevars Cell objects in one Tuple

	// Next free slot in f_valuestack.  Frame creation sets to f_valuestack.
	// Frame evaluation usually NULLs it, but a frame that yields sets it
	// to the current stack top.
	// Stacktop *Object
	Yielded bool // set if the function yielded, cleared otherwise
	// Trace   Object // Trace function

	// In a generator, we need to be able to swap between the exception
	// state inside the generator and the exception state of the calling
	// frame (which shouldn't be impacted when the generator "yields"
	// from an except handler).
	// These three fields exist exactly for that, and are unused for
	// non-generator frames. See the save_exc_state and swap_exc_state
	// functions in ceval.c for details of their use.
	// Exc_type      Object
	// Exc_value     *Object
	// Exc_traceback *Object
	// Borrowed reference to a generator, or NULL
	// Gen Object

	// FIXME Tstate *PyThreadState
	Lasti int32 // Last instruction if called
	// Call PyFrame_GetLineNumber() instead of reading this field
	// directly.  As of 2.3 f_lineno is only valid when tracing is
	// active (i.e. when f_trace is set).  At other times we use
	// PyCode_Addr2Line to calculate the line from the current
	// bytecode index.
	// Lineno     int        // Current line number
	// Iblock     int        // index in f_blockstack
	// Executing  byte       // whether the frame is still executing
	Blockstack []TryBlock // for try and loop blocks
	Block      *TryBlock  // pointer to current block or nil
	Localsplus []Object   // LocalVars + CellAndFreeVars

	// Namespace, when non-nil, is the Python mapping object a class body
	// writes into (PEP 3115 __prepare__). Locals remains empty for such a
	// frame; LOAD_NAME/STORE_NAME/DELETE_NAME and locals() go through the
	// mapping's item protocol instead.
	Namespace Object

	// extraLocals holds keys added through FrameLocalsProxy that do not
	// correspond to a fast local, cell or free variable. It is shared by every
	// proxy returned for this frame, matching PEP 667's dedicated per-frame
	// dictionary for extra mapping entries.
	extraLocals []localsProxyEntry

	// SendIter is the awaitable iterator an active SEND instruction is
	// driving when a coroutine or async generator frame is suspended at an
	// await, or nil otherwise. Coroutine.cr_await and AsyncGenerator.ag_await
	// read it, and throw delegates to its throw method.
	SendIter Object
	// SendTarget is the absolute bytecode target of the SEND instruction
	// that suspended the frame. When a delegated throw finishes the await
	// iterator with StopIteration, the frame resumes at SendTarget with the
	// iterator's value on the stack.
	SendTarget int32
	// PendingException is raised when RunFrame starts, before the next
	// instruction runs. Coroutine and async generator throw/close use it to
	// inject an exception at a YIELD_VALUE suspension point.
	PendingException error
}

var FrameType = NewType("frame", "Represents a stack frame")

// init installs the frame introspection properties needed to walk a
// traceback from Python. f_code returns the frame's code object; the traceback
// test of phase 23 reads f_code.co_name to check that an inlined comprehension
// adds no <listcomp> frame. f_locals returns the PEP 667 live namespace for
// module and class scopes and a write-through FrameLocalsProxy for optimized
// scopes.
func init() {
	FrameType.Dict.Set("f_code", &Property{
		Fget: func(self Object) (Object, error) {
			return self.(*Frame).Code, nil
		},
	})
	FrameType.Dict.Set("f_locals", &Property{
		Fget: func(self Object) (Object, error) {
			return self.(*Frame).FLocals(), nil
		},
	})
	FrameType.Dict.Set("f_globals", &Property{
		Fget: func(self Object) (Object, error) {
			return self.(*Frame).Globals, nil
		},
	})
	FrameType.Dict.Set("f_lineno", &Property{
		Fget: func(self Object) (Object, error) {
			f := self.(*Frame)
			return Int(f.Code.Addr2Line(f.Lasti)), nil
		},
	})
	FrameType.Dict.Set("f_lasti", &Property{
		Fget: func(self Object) (Object, error) {
			return Int(self.(*Frame).Lasti), nil
		},
	})
}

// Type of this object
func (o *Frame) Type() *Type {
	return FrameType
}

// Make a new frame for a code object
func NewFrame(ctx Context, globals, locals StringDict, code *Code, closure Tuple) *Frame {
	return NewFrameWithNamespace(ctx, globals, locals, nil, code, closure)
}

// NewFrameWithNamespace makes a frame whose local namespace is the Python
// mapping object namespace when it is non-nil (a class body created with a
// custom __prepare__), otherwise the StringDict locals.
func NewFrameWithNamespace(ctx Context, globals, locals StringDict, namespace Object, code *Code, closure Tuple) *Frame {
	nlocals := int(code.Nlocals)
	ncells := len(code.Cellvars)
	nfrees := len(code.Freevars)
	varsize := nlocals + ncells + nfrees
	// Allocate the stack, locals, cells and frees in a contigious block of memory
	allocation := make([]Object, varsize)
	localVars := allocation[:nlocals]
	//cellVars := allocation[nlocals : nlocals+ncells]
	//freeVars := allocation[nlocals+ncells : varsize]
	cellAndFreeVars := allocation[nlocals:varsize]

	return &Frame{
		Context:         ctx,
		Globals:         globals,
		Locals:          locals,
		Namespace:       namespace,
		Code:            code,
		LocalVars:       localVars,
		CellAndFreeVars: cellAndFreeVars,
		Builtins:        ctx.Store().Builtins.Globals,
		Localsplus:      allocation,
		Stack:           make([]Object, 0, code.Stacksize),
	}
}

// Python globals  are looked up in two scopes
//
// The module global scope
// And finally the builtins
func (f *Frame) LookupGlobal(name string) (obj Object, ok bool) {
	// Lookup in globals
	// fmt.Printf("globals = %v\n", f.Globals)
	if obj, ok = f.Globals.Get(name); ok {
		return
	}

	// Lookup in builtins
	// fmt.Printf("builtins = %v\n", Builtins.Globals)
	if obj, ok = f.Builtins.Get(name); ok {
		return
	}

	return nil, false
}

// Python names are looked up in three scopes
//
// First the local scope
// Next the module global scope
// And finally the builtins
func (f *Frame) Lookup(name string) (obj Object, ok bool) {
	// Lookup in locals
	// fmt.Printf("locals = %v\n", f.Locals)
	if obj, ok = f.Locals.Get(name); ok {
		return
	}

	return f.LookupGlobal(name)
}

// Make a new Block (try/for/while)
func (f *Frame) PushBlock(Type TryBlockType, Handler int32, Level int) {
	f.Blockstack = append(f.Blockstack, TryBlock{
		Type:    Type,
		Handler: Handler,
		Level:   Level,
	})
	f.Block = &f.Blockstack[len(f.Blockstack)-1]
}

// Pop the current block off
func (f *Frame) PopBlock() {
	f.Blockstack = f.Blockstack[:len(f.Blockstack)-1]
	if len(f.Blockstack) > 0 {
		f.Block = &f.Blockstack[len(f.Blockstack)-1]
	} else {
		f.Block = nil
	}
}

/*
Convert between "fast" version of locals and dictionary version.

	map and values are input arguments.  map is a tuple of strings.
	values is an array of PyObject*.  At index i, map[i] is the name of
	the variable with value values[i].  The function copies the first
	nmap variable from map/values into dict.  If values[i] is NULL,
	the variable is deleted from dict.

	If deref is true, then the values being copied are cell variables
	and the value is extracted from the cell variable before being put
	in dict. Names marked in the hidden set (Code.HiddenVarnames, the
	compiler temporaries of inlined comprehensions) are skipped so locals()
	never exposes them.
*/
func map_to_dict(mapping []string, nmap int, dict StringDict, values []Object, deref bool, hidden map[string]bool) {
	for j := nmap - 1; j >= 0; j-- {
		key := mapping[j]
		if hidden[key] {
			continue
		}
		value := values[j]
		if deref && value != nil {
			cell, ok := value.(*Cell)
			if !ok {
				panic("map_to_dict: expecting Cell")
			}
			value = cell.Get()
		}
		if value == nil {
			dict.Delete(key)
		} else {
			dict.Set(key, value)
		}
	}
}

/*
Copy values from the "locals" dict into the fast locals.

	dict is an input argument containing string keys representing
	variables names and arbitrary PyObject* as values.

	mapping and values are input arguments.  mapping is a tuple of strings.
	values is an array of PyObject*.  At index i, mapping[i] is the name of
	the variable with value values[i].  The function copies the first
	nmap variable from mapping/values into dict.  If values[i] is nil,
	the variable is deleted from dict.

	If deref is true, then the values being copied are cell variables
	and the value is extracted from the cell variable before being put
	in dict.  If clear is true, then variables in mapping but not in dict
	are set to nil in mapping; if clear is false, variables missing in
	dict are ignored.

	Exceptions raised while modifying the dict are silently ignored,
	because there is no good way to report them. Names marked in the hidden
	set (Code.HiddenVarnames) are skipped and never written to the fast
	locals.
*/
func dict_to_map(mapping []string, nmap int, dict StringDict, values []Object, deref bool, clear bool, hidden map[string]bool) {
	for j := nmap - 1; j >= 0; j-- {
		key := mapping[j]
		if hidden[key] {
			continue
		}
		value, _ := dict.Get(key)
		/* We only care about nils if clear is true. */
		if value == nil {
			if !clear {
				continue
			}
		}
		if deref {
			cell, ok := values[j].(*Cell)
			if !ok {
				panic("dict_to_map: expecting Cell")
			}
			if cell.Get() != value {
				cell.Set(value)
			}
		} else if values[j] != value {
			values[j] = value
		}
	}
}

// IsOptimized reports whether the frame runs optimized code with fast
// locals, following CPython's CO_OPTIMIZED flag. Module and class bodies are
// not optimized; functions, lambdas and comprehensions are.
func (f *Frame) IsOptimized() bool {
	return f.Code != nil && f.Code.Flags&CO_OPTIMIZED != 0
}

// FLocals returns the PEP 667 frame.f_locals value. Module and class scopes
// get a direct reference to the namespace dictionary they execute in;
// optimized scopes get a new write-through FrameLocalsProxy on every access.
func (f *Frame) FLocals() Object {
	if !f.IsOptimized() {
		if f.Namespace != nil {
			return f.Namespace
		}
		if f.Locals.IsZero() {
			f.Locals = NewStringDict()
		}
		return f.Locals
	}
	return NewFrameLocalsProxy(f)
}

// BuiltinLocalsObject returns the mapping locals() and vars() expose. For a
// class frame with a custom __prepare__ namespace it is that mapping object;
// otherwise it has the same StringDict result as BuiltinLocals.
func (f *Frame) BuiltinLocalsObject() Object {
	if f.Namespace != nil {
		return f.Namespace
	}
	return f.BuiltinLocals()
}

// BuiltinLocals returns the mapping locals() and vars() expose. In optimized
// scopes it is a fresh independent snapshot of fast locals, cells, free
// variables and proxy extra keys, so assigning to it never changes the frame;
// in module and class scopes it is the live namespace dictionary, matching
// PEP 667.
func (f *Frame) BuiltinLocals() StringDict {
	if f.IsOptimized() {
		return f.LocalsSnapshot()
	}
	if f.Locals.IsZero() {
		f.Locals = NewStringDict()
	}
	return f.Locals
}

// LocalsSnapshot builds a fresh StringDict snapshot of the frame's local
// variables in CPython's insertion order: varnames, then cell variables, then
// free variables for optimized code, then the frame's proxy extra keys. Unbound
// slots and HiddenVarnames compiler temporaries are omitted. Keys that are not
// strings (only possible in proxy extra storage) cannot be represented by
// gpython's string-keyed dict and are omitted.
func (f *Frame) LocalsSnapshot() StringDict {
	dict := NewStringDict()
	for _, entry := range f.localEntries() {
		if key, ok := entry.key.(String); ok {
			dict.Set(string(key), entry.value)
		}
	}
	return dict
}

// FastToLocals merges the fast locals into the frame's Locals dictionary.
// The PEP 667 locals() builtin no longer uses it (it builds an independent
// snapshot with BuiltinLocals); it remains for internal callers such as
// IMPORT_STAR.
func (f *Frame) FastToLocals() {
	locals := f.Locals
	if locals.data == nil {
		locals = NewStringDict()
		f.Locals = locals
	}
	co := f.Code
	mapping := co.Varnames
	fast := f.Localsplus
	j := len(mapping)
	if j > int(co.Nlocals) {
		j = int(co.Nlocals)
	}
	if co.Nlocals != 0 {
		map_to_dict(mapping, j, locals, fast, false, co.HiddenVarnames)
	}
	ncells := len(co.Cellvars)
	nfreevars := len(co.Freevars)
	if ncells != 0 || nfreevars != 0 {
		map_to_dict(co.Cellvars, ncells, locals, fast[co.Nlocals:], true, co.HiddenVarnames)

		/* If the namespace is unoptimized, then one of the
		   following cases applies:
		   1. It does not contain free variables, because it
		      uses import * or is a top-level namespace.
		   2. It is a class namespace.
		   We don't want to accidentally copy free variables
		   into the locals dict used by the class.
		*/
		if co.Flags&CO_OPTIMIZED != 0 {
			map_to_dict(co.Freevars, nfreevars, locals, fast[int(co.Nlocals)+ncells:], true, co.HiddenVarnames)
		}
	}
}

// Merge frame Locals into fast locals
func (f *Frame) LocalsToFast(clear bool) {
	locals := f.Locals
	co := f.Code
	mapping := co.Varnames
	if locals.data == nil {
		return
	}
	fast := f.Localsplus
	j := len(mapping)
	if j > int(co.Nlocals) {
		j = int(co.Nlocals)
	}
	if co.Nlocals != 0 {
		dict_to_map(co.Varnames, j, locals, fast, false, clear, co.HiddenVarnames)
	}
	ncells := len(co.Cellvars)
	nfreevars := len(co.Freevars)
	if ncells != 0 || nfreevars != 0 {
		dict_to_map(co.Cellvars, ncells, locals, fast[co.Nlocals:], true, clear, co.HiddenVarnames)
		/* Same test as in FastToLocals() above. */
		if co.Flags&CO_OPTIMIZED != 0 {
			dict_to_map(co.Freevars, nfreevars, locals, fast[int(co.Nlocals)+ncells:], true, clear, co.HiddenVarnames)
		}
	}
}
