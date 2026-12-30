// Copyright 2022 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package string provides the implementation of the python's 'string' module.
package string

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

func init() {
	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "string",
			Doc:  module_doc,
		},
		Methods: []*pytypes.Method{
			pytypes.MustNewMethod("capwords", capwords, 0, capwords_doc),
		},
		Globals: pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "__path__", Value: pytypes.NewList()}, pytypes.DictItem{Key: "whitespace", Value: whitespace}, pytypes.DictItem{Key: "ascii_lowercase", Value: ascii_lowercase}, pytypes.DictItem{Key: "ascii_uppercase", Value: ascii_uppercase}, pytypes.DictItem{Key: "ascii_letters", Value: ascii_letters}, pytypes.DictItem{Key: "digits", Value: digits}, pytypes.DictItem{Key: "hexdigits", Value: hexdigits}, pytypes.DictItem{Key: "octdigits", Value: octdigits}, pytypes.DictItem{Key: "punctuation", Value: punctuation}, pytypes.DictItem{Key: "printable", Value: printable}),
	})
}

const module_doc = `A collection of string constants.

Public module variables:

whitespace -- a string containing all ASCII whitespace
ascii_lowercase -- a string containing all ASCII lowercase letters
ascii_uppercase -- a string containing all ASCII uppercase letters
ascii_letters -- a string containing all ASCII letters
digits -- a string containing all ASCII decimal digits
hexdigits -- a string containing all ASCII hexadecimal digits
octdigits -- a string containing all ASCII octal digits
punctuation -- a string containing all ASCII punctuation characters
printable -- a string containing all ASCII characters considered printable
`

var (
	whitespace      = pytypes.String(" \t\n\r\x0b\x0c")
	ascii_lowercase = pytypes.String("abcdefghijklmnopqrstuvwxyz")
	ascii_uppercase = pytypes.String("ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	ascii_letters   = ascii_lowercase + ascii_uppercase
	digits          = pytypes.String("0123456789")
	hexdigits       = pytypes.String("0123456789abcdefABCDEF")
	octdigits       = pytypes.String("01234567")
	punctuation     = pytypes.String("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~")
	printable       = pytypes.String("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~ \t\n\r\x0b\x0c")
)

const capwords_doc = `capwords(s [,sep]) -> string

Split the argument into words using split, capitalize each
word using capitalize, and join the capitalized words using
join.  If the optional second argument sep is absent or None,
runs of whitespace characters are replaced by a single space
and leading and trailing whitespace are removed, otherwise
sep is used to split and join the words.`

func capwords(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pystr pytypes.Object
		pysep pytypes.Object = pytypes.None
	)
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "s|z", []string{"s", "sep"}, &pystr, &pysep)
	if err != nil {
		return nil, err
	}

	pystr = pytypes.String(strings.ToLower(string(pystr.(pytypes.String))))
	pyvs, err := pystr.(pytypes.String).Split(pytypes.Tuple{pysep}, pytypes.StringDict{})
	if err != nil {
		return nil, err
	}

	var (
		lst   = pyvs.(*pytypes.List).Items
		vs    = make([]string, len(lst))
		sep   = ""
		title = func(s string) string {
			if s == "" {
				return s
			}
			return strings.ToUpper(s[:1]) + s[1:]
		}
	)

	switch pysep {
	case pytypes.None:
		for i := range vs {
			v := string(lst[i].(pytypes.String))
			vs[i] = title(strings.Trim(v, string(whitespace)))
		}
		sep = " "
	default:
		sep = string(pysep.(pytypes.String))
		for i := range vs {
			v := string(lst[i].(pytypes.String))
			vs[i] = title(v)
		}
	}

	return pytypes.String(strings.Join(vs, sep)), nil
}
