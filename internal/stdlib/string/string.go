// Copyright 2022 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package string provides the implementation of the python's 'string' module.
package string

import (
	"strings"

	"github.com/go-python/gpython/internal/python"
)

func init() {
	python.RegisterModule(&python.ModuleImpl{
		Info: python.ModuleInfo{
			Name: "string",
			Doc:  module_doc,
		},
		Methods: []*python.Method{
			python.MustNewMethod("capwords", capwords, 0, capwords_doc),
		},
		Globals: python.NewStringDictFromItems(python.DictItem{Key: "__path__", Value: python.NewList()}, python.DictItem{Key: "whitespace", Value: whitespace}, python.DictItem{Key: "ascii_lowercase", Value: ascii_lowercase}, python.DictItem{Key: "ascii_uppercase", Value: ascii_uppercase}, python.DictItem{Key: "ascii_letters", Value: ascii_letters}, python.DictItem{Key: "digits", Value: digits}, python.DictItem{Key: "hexdigits", Value: hexdigits}, python.DictItem{Key: "octdigits", Value: octdigits}, python.DictItem{Key: "punctuation", Value: punctuation}, python.DictItem{Key: "printable", Value: printable}),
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
	whitespace      = python.String(" \t\n\r\x0b\x0c")
	ascii_lowercase = python.String("abcdefghijklmnopqrstuvwxyz")
	ascii_uppercase = python.String("ABCDEFGHIJKLMNOPQRSTUVWXYZ")
	ascii_letters   = ascii_lowercase + ascii_uppercase
	digits          = python.String("0123456789")
	hexdigits       = python.String("0123456789abcdefABCDEF")
	octdigits       = python.String("01234567")
	punctuation     = python.String("!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~")
	printable       = python.String("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~ \t\n\r\x0b\x0c")
)

const capwords_doc = `capwords(s [,sep]) -> string

Split the argument into words using split, capitalize each
word using capitalize, and join the capitalized words using
join.  If the optional second argument sep is absent or None,
runs of whitespace characters are replaced by a single space
and leading and trailing whitespace are removed, otherwise
sep is used to split and join the words.`

func capwords(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		pystr python.Object
		pysep python.Object = python.None
	)
	err := python.ParseTupleAndKeywords(args, kwargs, "s|z", []string{"s", "sep"}, &pystr, &pysep)
	if err != nil {
		return nil, err
	}

	pystr = python.String(strings.ToLower(string(pystr.(python.String))))
	pyvs, err := pystr.(python.String).Split(python.Tuple{pysep}, python.StringDict{})
	if err != nil {
		return nil, err
	}

	var (
		lst   = pyvs.(*python.List).Items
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
	case python.None:
		for i := range vs {
			v := string(lst[i].(python.String))
			vs[i] = title(strings.Trim(v, string(whitespace)))
		}
		sep = " "
	default:
		sep = string(pysep.(python.String))
		for i := range vs {
			v := string(lst[i].(python.String))
			vs[i] = title(v)
		}
	}

	return python.String(strings.Join(vs, sep)), nil
}
