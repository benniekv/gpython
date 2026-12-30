// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package builtin

import (
	"bytes"
	"errors"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
)

// phase4BuiltinsModule creates a builtins module instance without a full
// interpreter context so method registration and argument handling can be
// tested directly.
func phase4BuiltinsModule(t *testing.T) *pytypes.Module {
	t.Helper()
	impl := pytypes.GetModuleImpl("builtins")
	if impl == nil {
		t.Fatal("builtins module is not registered")
	}
	store := pytypes.NewModuleStore()
	module, err := importbootstrap.NewModule(store, nil, impl)
	if err != nil {
		t.Fatalf("NewModule(builtins) failed: %v", err)
	}
	return module
}

// phase4Method gets a builtin method by name from a module instance.
func phase4Method(t *testing.T, module *pytypes.Module, name string) *pytypes.Method {
	t.Helper()
	obj, ok := module.Globals.Get(name)
	if !ok {
		t.Fatalf("builtins.%s is not registered", name)
	}
	method, ok := obj.(*pytypes.Method)
	if !ok {
		t.Fatalf("builtins.%s is %T, want *pytypes.Method", name, obj)
	}
	return method
}

// phase4ExcMessage returns the str() of a Python exception returned as a Go
// error.
func phase4ExcMessage(t *testing.T, err error) string {
	t.Helper()
	exc, ok := err.(*pytypes.Exception)
	if !ok {
		t.Fatalf("error is %T (%v), want *pytypes.Exception", err, err)
	}
	str, strErr := pytypes.Str(exc)
	if strErr != nil {
		t.Fatalf("Str(exception) failed: %v", strErr)
	}
	s, ok := str.(pytypes.String)
	if !ok {
		t.Fatalf("str(exception) is %T, want pytypes.String", str)
	}
	return string(s)
}

// TestPhase4BuiltinNamesRegistered checks that the seven phase 4 builtins are
// methods on the builtins module.
func TestPhase4BuiltinNamesRegistered(t *testing.T) {
	module := phase4BuiltinsModule(t)
	for _, name := range []string{"aiter", "anext", "breakpoint", "help", "copyright", "credits", "license"} {
		phase4Method(t, module, name)
	}
}

// TestPhase4MethodDocAttribute checks that a builtin method exposes its own
// doc string and name, which help.__doc__ needs.
func TestPhase4MethodDocAttribute(t *testing.T) {
	module := phase4BuiltinsModule(t)
	helpMethod := phase4Method(t, module, "help")
	docObj, err := pytypes.GetAttrString(helpMethod, "__doc__")
	if err != nil {
		t.Fatalf("help.__doc__ failed: %v", err)
	}
	doc, ok := docObj.(pytypes.String)
	if !ok {
		t.Fatalf("help.__doc__ is %T, want pytypes.String", docObj)
	}
	if !strings.HasPrefix(string(doc), "Define") {
		t.Errorf("help.__doc__ = %q, want a prefix of \"Define\"", doc)
	}
	nameObj, err := pytypes.GetAttrString(helpMethod, "__name__")
	if err != nil {
		t.Fatalf("help.__name__ failed: %v", err)
	}
	if name, ok := nameObj.(pytypes.String); !ok || string(name) != "help" {
		t.Errorf("help.__name__ = %#v, want \"help\"", nameObj)
	}
	lenMethod := phase4Method(t, module, "len")
	lenDoc, err := pytypes.GetAttrString(lenMethod, "__doc__")
	if err != nil {
		t.Fatalf("len.__doc__ failed: %v", err)
	}
	if s, ok := lenDoc.(pytypes.String); !ok || string(s) != len_doc {
		t.Errorf("len.__doc__ = %#v, want len_doc", lenDoc)
	}
}

// phase4PlainObject is an object with no async protocol.
type phase4PlainObject struct{}

func (o *phase4PlainObject) Type() *pytypes.Type { return pytypes.ObjectType }

// phase4AsyncIterable returns a fixed result from __aiter__.
type phase4AsyncIterable struct {
	result pytypes.Object
}

func (o *phase4AsyncIterable) Type() *pytypes.Type { return pytypes.ObjectType }

func (o *phase4AsyncIterable) M__aiter__() (pytypes.Object, error) {
	return o.result, nil
}

// phase4AsyncIterator produces items and raises err when exhausted or failing.
type phase4AsyncIterator struct {
	items []pytypes.Object
	pos   int
	err   error
}

func (o *phase4AsyncIterator) Type() *pytypes.Type { return pytypes.ObjectType }

func (o *phase4AsyncIterator) M__anext__() (pytypes.Object, error) {
	if o.err != nil {
		return nil, o.err
	}
	if o.pos >= len(o.items) {
		return nil, pytypes.ExceptionNewf(pytypes.StopAsyncIteration, "")
	}
	item := o.items[o.pos]
	o.pos++
	return item, nil
}

// TestPhase4Aiter checks aiter's TypeErrors, its __aiter__ call and its
// argument count messages.
func TestPhase4Aiter(t *testing.T) {
	module := phase4BuiltinsModule(t)
	aiter := phase4Method(t, module, "aiter")

	for _, tc := range []struct {
		name string
		obj  pytypes.Object
		want string
	}{
		{"int", pytypes.Int(5), "'int' object is not an async iterable"},
		{"list", pytypes.NewList(), "'list' object is not an async iterable"},
	} {
		_, err := pytypes.Call(aiter, pytypes.Tuple{tc.obj}, pytypes.StringDict{})
		if err == nil {
			t.Errorf("aiter(%s) did not fail", tc.name)
			continue
		}
		if got := phase4ExcMessage(t, err); got != tc.want {
			t.Errorf("aiter(%s) message = %q, want %q", tc.name, got, tc.want)
		}
	}

	result, err := pytypes.Call(aiter, pytypes.Tuple{&phase4AsyncIterable{result: pytypes.String("sentinel")}}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("aiter(async iterable) failed: %v", err)
	}
	if result != pytypes.String("sentinel") {
		t.Errorf("aiter returned %#v, want sentinel", result)
	}

	if _, err := pytypes.Call(aiter, nil, pytypes.StringDict{}); err == nil {
		t.Error("aiter() with no arguments did not fail")
	} else if got := phase4ExcMessage(t, err); got != "aiter() takes exactly one argument (0 given)" {
		t.Errorf("aiter() message = %q", got)
	}
}

// TestPhase4Anext checks anext's TypeErrors, its __anext__ call, the default
// path on StopAsyncIteration and propagation of other errors.
func TestPhase4Anext(t *testing.T) {
	module := phase4BuiltinsModule(t)
	anext := phase4Method(t, module, "anext")

	_, err := pytypes.Call(anext, pytypes.Tuple{&phase4PlainObject{}}, pytypes.StringDict{})
	if err == nil {
		t.Fatal("anext(plain object) did not fail")
	}
	if got := phase4ExcMessage(t, err); got != "'object' object is not an async iterator" {
		t.Errorf("anext(plain object) message = %q", got)
	}

	it := &phase4AsyncIterator{items: []pytypes.Object{pytypes.Int(1)}}
	got, err := pytypes.Call(anext, pytypes.Tuple{it}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("anext(first) failed: %v", err)
	}
	if got != pytypes.Int(1) {
		t.Errorf("anext(first) = %#v, want 1", got)
	}

	_, err = pytypes.Call(anext, pytypes.Tuple{it}, pytypes.StringDict{})
	if err == nil || !pytypes.IsException(pytypes.StopAsyncIteration, err) {
		t.Fatalf("anext(exhausted) error = %v, want StopAsyncIteration", err)
	}

	got, err = pytypes.Call(anext, pytypes.Tuple{it, pytypes.String("default")}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("anext(exhausted, default) failed: %v", err)
	}
	if got != pytypes.String("default") {
		t.Errorf("anext(exhausted, default) = %#v, want default", got)
	}

	boom := pytypes.ExceptionNewf(pytypes.ValueError, "boom")
	bad := &phase4AsyncIterator{err: boom}
	_, err = pytypes.Call(anext, pytypes.Tuple{bad, pytypes.String("default")}, pytypes.StringDict{})
	if err == nil || !pytypes.IsException(pytypes.ValueError, err) {
		t.Errorf("anext(ValueError, default) error = %v, want ValueError", err)
	}

	if _, err := pytypes.Call(anext, nil, pytypes.StringDict{}); err == nil {
		t.Error("anext() with no arguments did not fail")
	} else if got := phase4ExcMessage(t, err); got != "anext expected at least 1 argument, got 0" {
		t.Errorf("anext() message = %q", got)
	}
	if _, err := pytypes.Call(anext, pytypes.Tuple{it, pytypes.None, pytypes.None}, pytypes.StringDict{}); err == nil {
		t.Error("anext() with three arguments did not fail")
	} else if got := phase4ExcMessage(t, err); got != "anext expected at most 2 arguments, got 3" {
		t.Errorf("anext(3 args) message = %q", got)
	}
}

// phase4Context implements just enough of pytypes.Context for breakpoint's
// GetModule("sys") lookup.
type phase4Context struct {
	pytypes.Context
	sys *pytypes.Module
}

func (c *phase4Context) GetModule(name string) (*pytypes.Module, error) {
	if name == "sys" && c.sys != nil {
		return c.sys, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.ModuleNotFoundError, "No module named '%s'", name)
}

// phase4Hook records the arguments breakpoint forwards to the hook.
type phase4Hook struct {
	args   pytypes.Tuple
	kwargs pytypes.StringDict
	result pytypes.Object
	called bool
}

func (h *phase4Hook) Type() *pytypes.Type { return pytypes.ObjectType }

func (h *phase4Hook) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	h.called = true
	h.args = args
	h.kwargs = kwargs
	return h.result, nil
}

// TestPhase4Breakpoint checks that breakpoint looks up sys.breakpointhook at
// call time, forwards positional and keyword arguments and raises
// RuntimeError after the attribute is deleted.
func TestPhase4Breakpoint(t *testing.T) {
	sysModule := &pytypes.Module{Globals: pytypes.NewStringDict()}
	hook := &phase4Hook{result: pytypes.String("hooked")}
	sysModule.Globals.Set("breakpointhook", hook)
	ctx := &phase4Context{sys: sysModule}
	builtinsModule := &pytypes.Module{Globals: pytypes.NewStringDict(), Context: ctx}

	kwargs := pytypes.NewStringDict()
	kwargs.Set("a", pytypes.Int(2))
	result, err := builtin_breakpoint(builtinsModule, pytypes.Tuple{pytypes.Int(1)}, kwargs)
	if err != nil {
		t.Fatalf("breakpoint failed: %v", err)
	}
	if result != pytypes.String("hooked") {
		t.Errorf("breakpoint returned %#v, want hooked", result)
	}
	if !hook.called {
		t.Fatal("breakpointhook was not called")
	}
	if len(hook.args) != 1 || hook.args[0] != pytypes.Int(1) {
		t.Errorf("hook args = %#v, want (1,)", hook.args)
	}
	if v, ok := hook.kwargs.Get("a"); !ok || v != pytypes.Int(2) {
		t.Errorf("hook kwargs a = %#v (ok=%v), want 2", v, ok)
	}

	// Replacing the hook is honoured on the next call: the lookup is not
	// cached in the breakpoint method.
	replacement := &phase4Hook{result: pytypes.String("replaced")}
	sysModule.Globals.Set("breakpointhook", replacement)
	result, err = builtin_breakpoint(builtinsModule, nil, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("breakpoint with replacement hook failed: %v", err)
	}
	if result != pytypes.String("replaced") || !replacement.called {
		t.Errorf("breakpoint did not use the replacement hook: result %#v called %v", result, replacement.called)
	}

	// Deleting the module attribute is how CPython's del sys.breakpointhook
	// behaves; the next breakpoint() raises RuntimeError.
	if err := pytypes.DeleteAttrString(sysModule, "breakpointhook"); err != nil {
		t.Fatalf("DeleteAttrString(breakpointhook) failed: %v", err)
	}
	_, err = builtin_breakpoint(builtinsModule, nil, pytypes.StringDict{})
	if err == nil {
		t.Fatal("breakpoint without sys.breakpointhook did not fail")
	}
	if got := phase4ExcMessage(t, err); got != "lost sys.breakpointhook" {
		t.Errorf("lost hook message = %q, want \"lost sys.breakpointhook\"", got)
	}

	// A builtins module without a context behaves the same way.
	_, err = builtin_breakpoint(&pytypes.Module{Globals: pytypes.NewStringDict()}, nil, pytypes.StringDict{})
	if err == nil || phase4ExcMessage(t, err) != "lost sys.breakpointhook" {
		t.Errorf("breakpoint without context error = %v", err)
	}
}

// phase4NoDoc is an object whose type has no doc string.
type phase4NoDoc struct{}

var phase4NoDocType = pytypes.NewType("NoDoc", "")

func (o *phase4NoDoc) Type() *pytypes.Type { return phase4NoDocType }

// phase4FailingWriter returns an error from every Write call.
type phase4FailingWriter struct{}

func (phase4FailingWriter) Write(p []byte) (int, error) {
	return 0, errors.New("write failed")
}

// TestPhase4PrintingBuiltins captures the output of help, copyright, credits
// and license through the builtinOut seam and checks their return values.
func TestPhase4PrintingBuiltins(t *testing.T) {
	oldOut := builtinOut
	defer func() { builtinOut = oldOut }()

	module := phase4BuiltinsModule(t)
	helpMethod := phase4Method(t, module, "help")

	var buf bytes.Buffer
	builtinOut = &buf

	res, err := builtin_help(nil, nil)
	if err != nil {
		t.Fatalf("help() failed: %v", err)
	}
	if res != pytypes.None {
		t.Errorf("help() returned %#v, want None", res)
	}
	if out := buf.String(); !strings.Contains(out, "help utility") || !strings.Contains(out, "gpython") {
		t.Errorf("help() output = %q, want the welcome banner", out)
	}

	buf.Reset()
	res, err = builtin_help(nil, pytypes.Tuple{helpMethod})
	if err != nil {
		t.Fatalf("help(help) failed: %v", err)
	}
	if res != pytypes.None {
		t.Errorf("help(help) returned %#v, want None", res)
	}
	if out := buf.String(); !strings.Contains(out, "Help on built-in function help in module builtins") ||
		!strings.Contains(out, "Define the builtin 'help'") {
		t.Errorf("help(help) output = %q", out)
	}

	buf.Reset()
	res, err = builtin_help(nil, pytypes.Tuple{pytypes.StringType})
	if err != nil {
		t.Fatalf("help(str) failed: %v", err)
	}
	if res != pytypes.None {
		t.Errorf("help(str) returned %#v, want None", res)
	}
	if out := buf.String(); !strings.Contains(out, "Help on class str in module builtins") ||
		!strings.Contains(out, pytypes.StringType.Doc) {
		t.Errorf("help(str) output = %q", out)
	}

	// A plain Python function uses pydoc's simple function layout.
	code := &pytypes.Code{Name: "f", Consts: pytypes.Tuple{pytypes.String("doc of f")}}
	globals := pytypes.NewStringDict()
	globals.Set("__name__", pytypes.String("__main__"))
	fn := pytypes.NewFunction(nil, code, globals, "")
	buf.Reset()
	res, err = builtin_help(nil, pytypes.Tuple{fn})
	if err != nil {
		t.Fatalf("help(f) failed: %v", err)
	}
	if res != pytypes.None {
		t.Errorf("help(f) returned %#v, want None", res)
	}
	if out, want := buf.String(), "Help on function f in module __main__:\n\nf()\n    doc of f\n\n"; out != want {
		t.Errorf("help(f) output = %q, want %q", out, want)
	}

	// An object with no documentation gets a clear message.
	buf.Reset()
	res, err = builtin_help(nil, pytypes.Tuple{&phase4NoDoc{}})
	if err != nil {
		t.Fatalf("help(no doc) failed: %v", err)
	}
	if res != pytypes.None {
		t.Errorf("help(no doc) returned %#v, want None", res)
	}
	if out := buf.String(); !strings.Contains(out, "No documentation found for NoDoc.") {
		t.Errorf("help(no doc) output = %q", out)
	}

	if _, err := builtin_help(nil, pytypes.Tuple{pytypes.None, pytypes.None}); err == nil {
		t.Error("help(1, 2) did not fail")
	}

	for _, tc := range []struct {
		name string
		fn   func(pytypes.Object, pytypes.Tuple) (pytypes.Object, error)
		want string
	}{
		{"copyright", builtin_copyright, copyright_text},
		{"credits", builtin_credits, credits_text},
		{"license", builtin_license, license_text},
	} {
		buf.Reset()
		res, err := tc.fn(nil, nil)
		if err != nil {
			t.Errorf("%s() failed: %v", tc.name, err)
			continue
		}
		if res != pytypes.None {
			t.Errorf("%s() returned %#v, want None", tc.name, res)
		}
		if out := buf.String(); out != tc.want {
			t.Errorf("%s() output = %q, want %q", tc.name, out, tc.want)
		}
		if !strings.Contains(tc.want, "Python Software") {
			t.Errorf("%s text does not mention the Python Software Foundation", tc.name)
		}
	}

	// A failing writer is reported as an OSError.
	builtinOut = phase4FailingWriter{}
	if _, err := builtin_copyright(nil, nil); err == nil {
		t.Error("copyright() with a failing writer did not fail")
	} else if !pytypes.IsException(pytypes.OSError, err) {
		t.Errorf("copyright() write error is %v, want OSError", err)
	}
}
