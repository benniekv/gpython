// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package contextvars implements the minimal _contextvars module the warnings
// package needs, and registers the Python module _contextvars.
//
// CPython's _contextvars is provided by Python/context.c. gpython runs one
// thread per interpreter Context, so the values here are process-global per
// ContextVar; copy_context snapshots them into a Context available in Go.
// Phase 67 owns the full contextvars module and task-local contexts.
package contextvars

// FIXME phase 67: context variables are not isolated per task; set/reset
// change the single value stored on the ContextVar.

import "github.com/go-python/gpython/internal/pytypes"

// ContextVar implements _contextvars.ContextVar.
type contextVar struct {
	name       pytypes.String
	def        pytypes.Object
	hasDefault bool
	value      pytypes.Object
	hasValue   bool
}

// contextVarType is the ContextVar class object.
var contextVarType = pytypes.NewTypeX("ContextVar", "Context variables.", contextVarNew, nil)

// Type returns ContextVar.
func (v *contextVar) Type() *pytypes.Type { return contextVarType }

// contextVarNew implements ContextVar(name, *, default=...).
func contextVarNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var name pytypes.Object
	if err := pytypes.UnpackTuple(args, pytypes.NewStringDict(), "ContextVar", 1, 1, &name); err != nil {
		return nil, err
	}
	for _, item := range kwargs.Items() {
		if item.Key != "default" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"ContextVar() got an unexpected keyword argument '%s'", item.Key)
		}
	}
	s, ok := name.(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "context variable name must be a str")
	}
	v := &contextVar{name: s}
	if def, ok := kwargs.Get("default"); ok {
		v.def = def
		v.hasDefault = true
	}
	return v, nil
}

// token is the Token returned by ContextVar.set.
type token struct {
	v   *contextVar
	old pytypes.Object
	had bool
}

// tokenType is the Token class object.
var tokenType = pytypes.NewType("Token", "Token returned by ContextVar.set.")

// missing is the Token.MISSING sentinel.
var missing = pytypes.None

// Type returns Token.
func (t *token) Type() *pytypes.Type { return tokenType }

// getMethod implements ContextVar.get([default]).
func getMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	v := self.(*contextVar)
	if len(args) > 1 || kwargs.Len() > 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "get() takes at most 1 argument")
	}
	if v.hasValue {
		return v.value, nil
	}
	if len(args) == 1 {
		return args[0], nil
	}
	if v.hasDefault {
		return v.def, nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.LookupError, "<ContextVar name=%q at %p>", string(v.name), v)
}

// setMethod implements ContextVar.set(value).
func setMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	v := self.(*contextVar)
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "set() takes exactly 1 argument")
	}
	t := &token{v: v, old: v.value, had: v.hasValue}
	if !v.hasValue && v.hasDefault {
		t.old = v.def
		t.had = true
	}
	v.value = args[0]
	v.hasValue = true
	return t, nil
}

// resetMethod implements ContextVar.reset(token).
func resetMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	v := self.(*contextVar)
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "reset() takes exactly 1 argument")
	}
	t, ok := args[0].(*token)
	if !ok || t.v != v {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "<Token used for a different ContextVar>")
	}
	v.value = t.old
	v.hasValue = t.had
	return pytypes.None, nil
}

// oldValueMethod implements Token.old_value.
func oldValueMethod(self pytypes.Object) (pytypes.Object, error) {
	t := self.(*token)
	if !t.had {
		return missing, nil
	}
	return t.old, nil
}

// contextType is the Context class object.
var contextType = pytypes.NewType("Context", "A context object holding context variable values.")

// contextObj stores a snapshot of the values of context variables.
type contextObj struct {
	values map[*contextVar]pytypes.Object
}

// Type returns Context.
func (c *contextObj) Type() *pytypes.Type { return contextType }

// copyContextMethod implements _contextvars.copy_context().
func copyContextMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "copy_context() takes no arguments")
	}
	return &contextObj{values: map[*contextVar]pytypes.Object{}}, nil
}

// contextvarsModule is the registered _contextvars module.
var contextvarsModule = &pytypes.ModuleImpl{
	Info:    pytypes.ModuleInfo{Name: "_contextvars"},
	CodeSrc: "del __builtins__\n",
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "Context", Value: contextType},
		pytypes.DictItem{Key: "ContextVar", Value: contextVarType},
		pytypes.DictItem{Key: "Token", Value: tokenType},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("copy_context", copyContextMethod, 0, "Return a copy of the current context."),
	},
}

// init installs the methods and registers the module.
func init() {
	contextVarType.Dict.Set("get", pytypes.MustNewMethod("get", getMethod, 0, "Return the value for the context variable."))
	contextVarType.Dict.Set("set", pytypes.MustNewMethod("set", setMethod, 0, "Set the value and return a Token."))
	contextVarType.Dict.Set("reset", pytypes.MustNewMethod("reset", resetMethod, 0, "Reset the variable to its previous value."))
	tokenType.Dict.Set("MISSING", missing)
	tokenType.Dict.Set("old_value", &pytypes.Property{Fget: oldValueMethod})
	pytypes.RegisterModule(contextvarsModule)
}

var (
	_ pytypes.Object = (*contextVar)(nil)
	_ pytypes.Object = (*token)(nil)
	_ pytypes.Object = (*contextObj)(nil)
)
