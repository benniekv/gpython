// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _lru_cache_wrapper type of Modules/_functoolsmodule.c.
//
// Lib/functools.lru_cache calls _lru_cache_wrapper(user_function, maxsize,
// typed, CacheInfo) and then sets wrapper.cache_parameters and copies the
// function attributes onto it. This implementation caches results in a Go map
// keyed by the canonical representation of the call arguments and keeps an
// insertion/MRU order slice for eviction.
//
// FIXME phase 55: the cache key is built from repr() of the arguments rather
// than Python hash/equality, so two equal objects with different reprs miss
// separately and unhashable arguments do not raise TypeError.

package functools

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// lruEntry is one cached result.
type lruEntry struct {
	key    string
	result pytypes.Object
}

// LRUWrapper is functools._lru_cache_wrapper.
type LRUWrapper struct {
	fn       pytypes.Object
	maxsize  int // -1 means None (unbounded)
	typed    bool
	cacheInf pytypes.Object // CacheInfo factory passed by Lib/functools
	entries  []*lruEntry
	hits     int
	misses   int
	dict     pytypes.StringDict
}

// Type returns functools._lru_cache_wrapper.
func (w *LRUWrapper) Type() *pytypes.Type { return lruWrapperType }

// GetDict returns the instance dictionary so update_wrapper can set
// attributes on the wrapper.
func (w *LRUWrapper) GetDict() pytypes.StringDict { return w.dict }

// lruNew implements _lru_cache_wrapper(user_function, maxsize, typed, CacheInfo).
func lruNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_lru_cache_wrapper() takes no keyword arguments")
	}
	if len(args) != 4 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_lru_cache_wrapper expected 4 arguments, got %d", len(args))
	}
	fn := args[0]
	if !isCallable(fn) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "the first argument must be callable")
	}
	maxsize := -1
	if args[1] != pytypes.None {
		n, err := pytypes.IndexInt(args[1])
		if err != nil {
			return nil, err
		}
		maxsize = n
	}
	typed, err := pytypes.ObjectIsTrue(args[2])
	if err != nil {
		return nil, err
	}
	return &LRUWrapper{
		fn:       fn,
		maxsize:  maxsize,
		typed:    typed,
		cacheInf: args[3],
		dict:     pytypes.NewStringDict(),
	}, nil
}

// cacheKey builds a canonical string key for one call.
func (w *LRUWrapper) cacheKey(args pytypes.Tuple, kwargs pytypes.StringDict) string {
	var b strings.Builder
	for _, a := range args {
		writeKey(&b, a, w.typed)
		b.WriteByte('|')
	}
	b.WriteByte('K')
	for _, item := range kwargs.Items() {
		b.WriteString(item.Key)
		b.WriteByte('=')
		writeKey(&b, item.Value, w.typed)
		b.WriteByte('|')
	}
	return b.String()
}

// writeKey writes the canonical representation of a cache key component.
func writeKey(b *strings.Builder, o pytypes.Object, typed bool) {
	if typed {
		b.WriteString(o.Type().Name)
		b.WriteByte(':')
	}
	if s, err := pytypes.ReprAsString(o); err == nil {
		b.WriteString(s)
		return
	}
	b.WriteString("<unrepresentable>")
}

// M__call__ looks up or computes the cached result.
func (w *LRUWrapper) M__call__(args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if w.maxsize == 0 {
		w.misses++
		return pytypes.Call(w.fn, args, kwargs)
	}
	key := w.cacheKey(args, kwargs)
	for i, e := range w.entries {
		if e.key == key {
			w.hits++
			// Move to the most-recently-used end.
			w.entries = append(append(w.entries[:i], w.entries[i+1:]...), e)
			return e.result, nil
		}
	}
	w.misses++
	result, err := pytypes.Call(w.fn, args, kwargs)
	if err != nil {
		return nil, err
	}
	entry := &lruEntry{key: key, result: result}
	if w.maxsize > 0 && len(w.entries) >= w.maxsize {
		w.entries = w.entries[1:]
	}
	w.entries = append(w.entries, entry)
	return result, nil
}

// M__getattr__ provides cache_info and cache_clear.
func (w *LRUWrapper) M__getattr__(name string) (pytypes.Object, error) {
	switch name {
	case "cache_info":
		return pytypes.MustNewMethod("cache_info", func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
			if len(args) != 0 || kwargs.Len() != 0 {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cache_info() takes no arguments")
			}
			maxsize := pytypes.Object(pytypes.None)
			if w.maxsize >= 0 {
				maxsize = pytypes.Int(w.maxsize)
			}
			return pytypes.Call(w.cacheInf,
				pytypes.Tuple{pytypes.Int(w.hits), pytypes.Int(w.misses), maxsize, pytypes.Int(len(w.entries))},
				pytypes.StringDict{})
		}, 0, "Report cache statistics"), nil
	case "cache_clear":
		return pytypes.MustNewMethod("cache_clear", func(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
			if len(args) != 0 || kwargs.Len() != 0 {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "cache_clear() takes no arguments")
			}
			w.entries = nil
			w.hits = 0
			w.misses = 0
			return pytypes.None, nil
		}, 0, "Clear the cache and cache statistics"), nil
	}
	return nil, pytypes.ExceptionNewf(pytypes.AttributeError, "'functools._lru_cache_wrapper' object has no attribute '%s'", name)
}

// M__repr__ returns the CPython wrapper repr.
func (w *LRUWrapper) M__repr__() (pytypes.Object, error) {
	fn, err := pytypes.ReprAsString(w.fn)
	if err != nil {
		return nil, err
	}
	return pytypes.String("functools._lru_cache_wrapper(" + fn + ")"), nil
}

// setupLRU installs the wrapper constructor and __dict__ property.
func setupLRU() {
	lruWrapperType.New = lruNew
	lruWrapperType.Dict.Set("__dict__", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) { return self.(*LRUWrapper).dict, nil },
	})
}

// Interface checks for LRUWrapper.
var (
	_ pytypes.I__call__    = (*LRUWrapper)(nil)
	_ pytypes.I__getattr__ = (*LRUWrapper)(nil)
	_ pytypes.I__repr__    = (*LRUWrapper)(nil)
	_ pytypes.IGetDict     = (*LRUWrapper)(nil)
)
