// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package tokenize implements the _tokenize accelerator module that the
// carried Lib/tokenize.py imports at module scope.
//
// Phase 65 owns the tokenizer. Phase 63 pulls forward only the module
// registration so Lib/linecache.py's `import tokenize` (whose open() path is
// all linecache needs) succeeds; _tokenize.TokenizerIter exists with its
// constructor but token iteration is deferred to phase 65.
//
// Deviation from CPython 3.15:
//   - _tokenize.TokenizerIter.__next__ raises NotImplementedError until
//     phase 65 implements the C tokenizer iterator. FIXME phase 65.
package tokenize

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// tokenizerIterType is _tokenize.TokenizerIter.
var tokenizerIterType = pytypes.NewTypeInModule("TokenizerIter", "_tokenize",
	"Iterator over the tokens of Python source.")

// tokenizerIter is the _tokenize.TokenizerIter instance placeholder.
type tokenizerIter struct {
	source     pytypes.Object
	encoding   pytypes.Object
	extraToken bool
	done       bool
}

// Type returns _tokenize.TokenizerIter.
func (it *tokenizerIter) Type() *pytypes.Type { return tokenizerIterType }

// tokenizerIterNew validates and stores the source argument.
func tokenizerIterNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		source     pytypes.Object
		encoding   pytypes.Object = pytypes.None
		extraToken pytypes.Object = pytypes.False
	)
	if err := pytypes.ParseTupleAndKeywords(args, kwargs,
		"O|Op:TokenizerIter",
		[]string{"source", "encoding", "extra_tokens"},
		&source, &encoding, &extraToken); err != nil {
		return nil, err
	}
	extra := false
	if b, ok := extraToken.(pytypes.Bool); ok {
		extra = bool(b)
	}
	return &tokenizerIter{source: source, encoding: encoding, extraToken: extra}, nil
}

// M__iter__ returns the iterator itself.
func (it *tokenizerIter) M__iter__() (pytypes.Object, error) { return it, nil }

// M__next__ reports that the tokenizer iterator belongs to phase 65.
//
// FIXME phase 65: implement the _tokenize.TokenizerIter token stream using
// the internal parser scanner.
func (it *tokenizerIter) M__next__() (pytypes.Object, error) {
	return nil, pytypes.ExceptionNewf(pytypes.NotImplementedError,
		"_tokenize.TokenizerIter is not implemented until phase 65")
}

// tokenizeModule is the _tokenize module implementation.
var tokenizeModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_tokenize",
		Doc:  "The C tokenizer accelerator for tokenize.",
	},
	CodeSrc: "del __builtins__\n",
}

// init registers the _tokenize module.
func init() {
	tokenizerIterType.New = tokenizerIterNew
	tokenizerIterType.Dict.Set("__next__",
		pytypes.MustNewMethod("__next__", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
			return self.(*tokenizerIter).M__next__()
		}, 0, ""))
	if err := tokenizerIterType.Ready(); err != nil {
		panic(err)
	}
	tokenizeModule.Globals = pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "TokenizerIter", Value: tokenizerIterType},
	)
	pytypes.RegisterModule(tokenizeModule)
}
