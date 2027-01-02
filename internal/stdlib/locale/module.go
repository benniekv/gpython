// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package locale implements CPython 3.15's _locale accelerator module.
//
// The module exposes CPython 3.15.3's measured 82-name dir() surface on Linux
// (the 64 <locale.h>/<langinfo.h> constants, the locale.Error exception and
// the twelve functions). The process locale is modelled in Go rather than
// through cgo: the C/POSIX locale is fully implemented (localeconv, the C
// langinfo table, strcoll/strxfrm and getencoding), and the process default
// from LANG/LC_ALL/LC_CTYPE can be selected with setlocale(category, "").
//
// Deviations from CPython 3.15.3:
//   - Only the C/POSIX locale data and the codeset of the environment locale
//     are supported; setting another locale raises locale.Error exactly as
//     CPython's pure-Python fallback does. FIXME phase 62: a glibc locale
//     database is not carried and no later phase owns one.
//   - gettext/dgettext/dcgettext return the message unchanged (there is no
//     message catalogue lookup in Go's standard library). FIXME phase 62.
//   - The constant values are Linux/glibc x86_64 numbers measured from
//     CPython 3.15.3; another libc has different macros. FIXME phase 62.
//
// The carried Lib/locale.py loads unchanged on this accelerator via
// `from _locale import *`.
package locale

import (
	"sync"

	"github.com/go-python/gpython/internal/pytypes"
)

// localeError is the locale.Error exception class. CPython's _locale creates
// it as a subclass of Exception whose __module__ is "locale".
var localeError = pytypes.ExceptionType.NewType("Error", "", nil, nil)

// localeModule is the _locale module implementation.
var localeModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_locale",
		Doc:  "Support for POSIX locales.",
	},
	CodeSrc: "del __builtins__\n",
}

// localeState is the process-wide locale state CPython keeps in libc.
type localeState struct {
	mu       sync.Mutex
	category [6]string // LC_CTYPE..LC_MESSAGES
	domain   string    // textdomain
	domains  map[string]string
	codesets map[string]string
}

// state is the single process locale state.
var state = &localeState{
	category: [6]string{"C", "C", "C", "C", "C", "C"},
	domain:   "messages",
	domains:  map[string]string{},
	codesets: map[string]string{},
}

// init builds the module globals, installs localeError and registers _locale.
func init() {
	initLanginfo()
	localeError.Module = "locale"
	if err := localeError.Ready(); err != nil {
		panic(err)
	}
	items := make([]pytypes.DictItem, 0, len(localeConstants)+1)
	for name, value := range localeConstants {
		items = append(items, pytypes.DictItem{Key: name, Value: pytypes.Int(value)})
	}
	items = append(items, pytypes.DictItem{Key: "Error", Value: localeError})
	localeModule.Globals = pytypes.NewStringDictFromItems(items...)
	localeModule.Methods = []*pytypes.Method{
		pytypes.MustNewMethod("setlocale", localeSetlocale, 0,
			"Activates/queries locale processing."),
		pytypes.MustNewMethod("localeconv", localeLocaleconv, 0,
			"Returns numeric and monetary locale-specific parameters."),
		pytypes.MustNewMethod("nl_langinfo", localeNlLanginfo, 0,
			"Return the value for the locale information associated with key."),
		pytypes.MustNewMethod("strcoll", localeStrcoll, 0,
			"Compares two strings according to the locale."),
		pytypes.MustNewMethod("strxfrm", localeStrxfrm, 0,
			"Return a string that can be used as a key for locale-aware comparisons."),
		pytypes.MustNewMethod("getencoding", localeGetencoding, 0,
			"Get the current locale encoding."),
		pytypes.MustNewMethod("gettext", localeGettext, 0,
			"gettext(msg) -> string\n\nReturn translation of msg."),
		pytypes.MustNewMethod("dgettext", localeDgettext, 0,
			"dgettext(domain, msg) -> string\n\nReturn translation of msg in domain."),
		pytypes.MustNewMethod("dcgettext", localeDcgettext, 0,
			"Return translation of msg in domain and category."),
		pytypes.MustNewMethod("textdomain", localeTextdomain, 0,
			"Set the C library's textdmain to domain, returning the new domain."),
		pytypes.MustNewMethod("bindtextdomain", localeBindtextdomain, 0,
			"Bind the C library's domain to dir."),
		pytypes.MustNewMethod("bind_textdomain_codeset", localeBindTextdomainCodeset, 0,
			"Bind the C library's domain to codeset."),
	}
	pytypes.RegisterModule(localeModule)
}

// codesetForLocale returns the nl_langinfo(CODESET) value for a locale name.
func codesetForLocale(name string) string {
	for _, suffix := range []string{".UTF-8", ".utf-8", ".UTF8", ".utf8"} {
		if len(name) >= len(suffix) && name[len(name)-len(suffix):] == suffix {
			return "UTF-8"
		}
	}
	return "ANSI_X3.4-1968"
}

// checkArgs enforces CPython's measured "takes no keyword arguments" and
// argument count messages.
func checkArgs(name string, kind string, args pytypes.Tuple, kwargs pytypes.StringDict, want int) error {
	if kwargs.Len() != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes no keyword arguments", kind)
	}
	if kind == "" {
		if len(args) != want {
			return pytypes.ExceptionNewf(pytypes.TypeError,
				"%s expected %d arguments, got %d", name, want, len(args))
		}
		return nil
	}
	if want >= 0 && len(args) != want {
		word := "exactly one argument"
		if want != 1 {
			word = "exactly 1 argument"
		}
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes %s (%d given)", kind, word, len(args))
	}
	return nil
}
