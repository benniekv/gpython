// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the core LazyResolve hook wiring: the nil-safe behaviour when no
// pipeline is installed and the calls made when a resolver is installed.
package python_test

import (
	"testing"

	"github.com/go-python/gpython/internal/python"
)

// lazyHookTestContext is a minimal Context so the hook wiring tests need no
// stdlib package (which would import python and make a test cycle).
type lazyHookTestContext struct {
	store *python.ModuleStore
	done  chan struct{}
}

// newLazyHookTestContext builds a minimal context with a fresh module store.
func newLazyHookTestContext() *lazyHookTestContext {
	return &lazyHookTestContext{
		store: python.NewModuleStore(),
		done:  make(chan struct{}),
	}
}

// ResolveAndCompile implements python.Context; it compiles nothing.
func (c *lazyHookTestContext) ResolveAndCompile(string, python.CompileOpts) (python.CompileOut, error) {
	return python.CompileOut{}, nil
}

// ModuleInit implements python.Context by creating a bare module.
func (c *lazyHookTestContext) ModuleInit(impl *python.ModuleImpl) (*python.Module, error) {
	return python.NewBareModule(c, impl), nil
}

// RunCode implements python.Context; it runs nothing.
func (c *lazyHookTestContext) RunCode(*python.Code, python.StringDict, python.StringDict, python.Tuple) (python.Object, error) {
	return python.None, nil
}

// GetModule implements python.Context.
func (c *lazyHookTestContext) GetModule(name string) (*python.Module, error) {
	return c.store.GetModule(name)
}

// Store implements python.Context.
func (c *lazyHookTestContext) Store() *python.ModuleStore { return c.store }

// Close implements python.Context.
func (c *lazyHookTestContext) Close() error { return nil }

// Done implements python.Context.
func (c *lazyHookTestContext) Done() <-chan struct{} { return c.done }

// lazyHookTestProxy is an opaque Python object standing in for a lazy proxy.
type lazyHookTestProxy struct{}

// Type reports the generic object type for the proxy stand-in.
func (lazyHookTestProxy) Type() *python.Type { return python.ObjectType }

// lazyHookTestResolver records the hook calls the core makes.
type lazyHookTestResolver struct {
	isProxyValue bool
	reified      int
	reifyCtx     python.Context
	reifyName    string
	reifyNS      python.StringDict
	reifiedTo    python.Object
	tried        int
	tryCtx       python.Context
	tryModule    *python.Module
	tryAttr      string
	tryResult    python.Object
	tryHandled   bool
	tryErr       error
}

// IsLazyProxy reports the configured value only for the test proxy.
func (r *lazyHookTestResolver) IsLazyProxy(o python.Object) bool {
	if _, ok := o.(lazyHookTestProxy); !ok {
		return false
	}
	return r.isProxyValue
}

// ReifyLazyImport records the call, replaces namespace[name] when still the
// proxy, and returns the configured object.
func (r *lazyHookTestResolver) ReifyLazyImport(ctx python.Context, proxy python.Object, name string, namespace python.StringDict) (python.Object, error) {
	r.reified++
	r.reifyCtx = ctx
	r.reifyName = name
	r.reifyNS = namespace
	if current, ok := namespace.Get(name); ok && current == proxy {
		namespace.Set(name, r.reifiedTo)
	}
	return r.reifiedTo, nil
}

// TryLoadLazySubmodule records the call and returns the configured result.
func (r *lazyHookTestResolver) TryLoadLazySubmodule(ctx python.Context, m *python.Module, attr string) (python.Object, bool, error) {
	r.tried++
	r.tryCtx = ctx
	r.tryModule = m
	r.tryAttr = attr
	return r.tryResult, r.tryHandled, r.tryErr
}

// withLazyResolve installs hook for the test and restores the previous
// resolver when the test ends.
func withLazyResolve(t *testing.T, hook python.LazyResolver) {
	t.Helper()
	old := python.LazyResolve
	python.LazyResolve = hook
	t.Cleanup(func() { python.LazyResolve = old })
}

// TestLazyResolveNilSafe checks that GetAttrString returns a dictionary value
// untouched and moduleGetattr falls through to PEP 562 when LazyResolve is
// nil.
func TestLazyResolveNilSafe(t *testing.T) {
	withLazyResolve(t, nil)
	ctx := newLazyHookTestContext()
	m := &python.Module{ModuleImpl: &python.ModuleImpl{}, Globals: python.NewStringDict(), Context: ctx}
	proxy := lazyHookTestProxy{}
	m.Globals.Set("x", proxy)
	got, err := python.GetAttrString(m, "x")
	if err != nil {
		t.Fatalf("GetAttrString(x) failed: %v", err)
	}
	if _, ok := got.(lazyHookTestProxy); !ok {
		t.Fatalf("GetAttrString(x) = %T, want the raw proxy", got)
	}

	called := false
	m.Globals.Set("__getattr__", python.MustNewMethod("__getattr__",
		func(self python.Object, args python.Tuple) (python.Object, error) {
			called = true
			return python.String("fallback"), nil
		}, 0, ""))
	got, err = python.GetAttrString(m, "missing")
	if err != nil {
		t.Fatalf("GetAttrString(missing) failed: %v", err)
	}
	if got != python.Object(python.String("fallback")) || !called {
		t.Errorf("GetAttrString(missing) = %v, called=%v; want fallback from __getattr__", got, called)
	}
}

// TestLazyResolveInstalled checks that the core routes module dictionary
// proxies through ReifyLazyImport and pending attributes through
// TryLoadLazySubmodule when a resolver is installed.
func TestLazyResolveInstalled(t *testing.T) {
	resolver := &lazyHookTestResolver{
		isProxyValue: true,
		reifiedTo:    python.Object(python.String("resolved")),
		tryResult:    python.Object(python.String("loaded")),
		tryHandled:   true,
	}
	withLazyResolve(t, resolver)
	ctx := newLazyHookTestContext()
	m := &python.Module{ModuleImpl: &python.ModuleImpl{}, Globals: python.NewStringDict(), Context: ctx}
	proxy := lazyHookTestProxy{}
	m.Globals.Set("x", proxy)
	got, err := python.GetAttrString(m, "x")
	if err != nil {
		t.Fatalf("GetAttrString(x) failed: %v", err)
	}
	if got != resolver.reifiedTo {
		t.Errorf("GetAttrString(x) = %v, want the reified value", got)
	}
	if resolver.reified != 1 || resolver.reifyCtx != ctx || resolver.reifyName != "x" {
		t.Errorf("ReifyLazyImport calls = %d ctx=%v name=%q", resolver.reified, resolver.reifyCtx, resolver.reifyName)
	}
	if v, ok := m.Globals.Get("x"); !ok || v != resolver.reifiedTo {
		t.Errorf("module globals x = %v, want the reified value", v)
	}

	got, err = python.GetAttrString(m, "pending")
	if err != nil {
		t.Fatalf("GetAttrString(pending) failed: %v", err)
	}
	if got != resolver.tryResult {
		t.Errorf("GetAttrString(pending) = %v, want the loaded value", got)
	}
	if resolver.tried != 1 || resolver.tryCtx != ctx || resolver.tryModule != m || resolver.tryAttr != "pending" {
		t.Errorf("TryLoadLazySubmodule calls = %d ctx=%v module=%v attr=%q",
			resolver.tried, resolver.tryCtx, resolver.tryModule, resolver.tryAttr)
	}
}
