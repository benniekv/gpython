// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Core hooks the import pipeline installs at init.
package importbootstrap

import "github.com/go-python/gpython/internal/pytypes"

// lazyResolver adapts the pipeline's PEP 810 lazy import helpers to the
// pytypes.LazyResolver hook the core calls from GetAttrString and
// moduleGetattr.
type lazyResolver struct{}

// IsLazyProxy reports whether o is a PEP 810 LazyImport proxy.
func (lazyResolver) IsLazyProxy(o pytypes.Object) bool {
	_, ok := o.(*LazyImport)
	return ok
}

// ReifyLazyImport resolves proxy and replaces it in namespace under name when
// namespace still holds that exact proxy. The proxy's own Context wins when it
// is set, matching the core's pre-hook behaviour; otherwise the module
// context the core passes is used.
func (lazyResolver) ReifyLazyImport(ctx pytypes.Context, proxy pytypes.Object, name string, namespace pytypes.StringDict) (pytypes.Object, error) {
	lz, ok := proxy.(*LazyImport)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "%s", "expected a lazy_import object")
	}
	if lz.Context != nil {
		ctx = lz.Context
	}
	return ReifyLazyImport(ctx, lz, name, namespace)
}

// TryLoadLazySubmodule loads a pending lazy submodule of m named attr when the
// pipeline has one declared for m's module name.
func (lazyResolver) TryLoadLazySubmodule(ctx pytypes.Context, m *pytypes.Module, attr string) (pytypes.Object, bool, error) {
	if ctx == nil || ctx.Store() == nil {
		return nil, false, nil
	}
	return tryLoadLazySubmodule(ctx.Store(), ctx, m, attr)
}

// init installs the lazy import resolver hook the core uses.
func init() {
	pytypes.LazyResolve = lazyResolver{}
}
