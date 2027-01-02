// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _locale module functions.

package locale

import (
	"os"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// noKeywordError returns CPython's "<name>() takes no keyword arguments".
func noKeywordError(prefix string, kwargs pytypes.StringDict) error {
	if kwargs.Len() != 0 {
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes no keyword arguments", prefix)
	}
	return nil
}

// localeSetlocale implements setlocale(category[, locale]).
func localeSetlocale(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noKeywordError("_locale.setlocale", kwargs); err != nil {
		return nil, err
	}
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"setlocale expected at least 1 argument, got 0")
	}
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"setlocale expected at most 2 arguments, got %d", len(args))
	}
	cat, err := indexArgInt(args[0])
	if err != nil {
		return nil, err
	}
	if cat < 0 || cat > 6 {
		return nil, pytypes.ExceptionNewf(localeError, "unsupported locale setting")
	}
	if len(args) == 1 || args[1] == pytypes.None {
		return pytypes.String(state.queryLocale(cat)), nil
	}
	value, ok := args[1].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"setlocale() argument 2 must be str or None, not %s", args[1].Type().Name)
	}
	name := string(value)
	switch name {
	case "C", "POSIX":
		state.setLocale(cat, "C")
		return pytypes.String("C"), nil
	case "":
		resolved := resolveEnvLocale()
		state.setLocale(cat, resolved)
		return pytypes.String(resolved), nil
	}
	return nil, pytypes.ExceptionNewf(localeError, "unsupported locale setting")
}

// indexArgInt converts a Python integer argument to int with CPython's
// "'<type>' object cannot be interpreted as an integer" error text.
func indexArgInt(obj pytypes.Object) (int, error) {
	switch v := obj.(type) {
	case pytypes.Int:
		return int(v), nil
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"'%s' object cannot be interpreted as an integer", obj.Type().Name)
}

// resolveEnvLocale returns the locale named by the environment variables
// CPython's setlocale(category, "") consults, or "C" when none is set.
func resolveEnvLocale() string {
	for _, name := range []string{"LC_ALL", "LC_CTYPE", "LANG", "LANGUAGE"} {
		if value := os.Getenv(name); value != "" {
			return value
		}
	}
	return "C"
}

// queryLocale returns the current locale string for category.
func (s *localeState) queryLocale(cat int) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cat >= 0 && cat < 6 {
		return s.category[cat]
	}
	first := s.category[0]
	same := true
	for i := 1; i < 6; i++ {
		if s.category[i] != first {
			same = false
			break
		}
	}
	if same {
		return first
	}
	names := []string{"LC_CTYPE", "LC_NUMERIC", "LC_TIME", "LC_COLLATE", "LC_MONETARY", "LC_MESSAGES"}
	parts := make([]string, 6)
	for i := 0; i < 6; i++ {
		parts[i] = names[i] + "=" + s.category[i]
	}
	return strings.Join(parts, ";")
}

// setLocale stores name in the chosen category (LC_ALL updates all six).
func (s *localeState) setLocale(cat int, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if cat == 6 {
		for i := range s.category {
			s.category[i] = name
		}
		return
	}
	s.category[cat] = name
}

// currentCodeSet returns the codeset of the current LC_CTYPE locale.
func (s *localeState) currentCodeSet() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return codesetForLocale(s.category[0])
}

// localeLocaleconv implements localeconv().
func localeLocaleconv(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_locale.localeconv() takes no keyword arguments")
	}
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_locale.localeconv() takes no arguments (%d given)", len(args))
	}
	return pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "int_curr_symbol", Value: pytypes.String("")},
		pytypes.DictItem{Key: "currency_symbol", Value: pytypes.String("")},
		pytypes.DictItem{Key: "mon_decimal_point", Value: pytypes.String("")},
		pytypes.DictItem{Key: "mon_thousands_sep", Value: pytypes.String("")},
		pytypes.DictItem{Key: "mon_grouping", Value: pytypes.NewList()},
		pytypes.DictItem{Key: "positive_sign", Value: pytypes.String("")},
		pytypes.DictItem{Key: "negative_sign", Value: pytypes.String("")},
		pytypes.DictItem{Key: "int_frac_digits", Value: pytypes.Int(127)},
		pytypes.DictItem{Key: "frac_digits", Value: pytypes.Int(127)},
		pytypes.DictItem{Key: "p_cs_precedes", Value: pytypes.Int(127)},
		pytypes.DictItem{Key: "p_sep_by_space", Value: pytypes.Int(127)},
		pytypes.DictItem{Key: "n_cs_precedes", Value: pytypes.Int(127)},
		pytypes.DictItem{Key: "n_sep_by_space", Value: pytypes.Int(127)},
		pytypes.DictItem{Key: "p_sign_posn", Value: pytypes.Int(127)},
		pytypes.DictItem{Key: "n_sign_posn", Value: pytypes.Int(127)},
		pytypes.DictItem{Key: "decimal_point", Value: pytypes.String(".")},
		pytypes.DictItem{Key: "thousands_sep", Value: pytypes.String("")},
		pytypes.DictItem{Key: "grouping", Value: pytypes.NewList()},
	), nil
}

// localeNlLanginfo implements nl_langinfo(key).
func localeNlLanginfo(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noKeywordError("_locale.nl_langinfo", kwargs); err != nil {
		return nil, err
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_locale.nl_langinfo() takes exactly one argument (%d given)", len(args))
	}
	key, err := indexArgInt(args[0])
	if err != nil {
		return nil, err
	}
	if key == 14 { // CODESET
		return pytypes.String(state.currentCodeSet()), nil
	}
	value, ok := nlLanginfoC[key]
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "unsupported langinfo constant")
	}
	return pytypes.String(value), nil
}

// localeStrcoll implements strcoll(a, b) for the C locale.
func localeStrcoll(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noKeywordError("_locale.strcoll", kwargs); err != nil {
		return nil, err
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_locale.strcoll() takes exactly 2 arguments (%d given)", len(args))
	}
	a, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"strcoll() argument 1 must be str, not %s", args[0].Type().Name)
	}
	b, ok := args[1].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"strcoll() argument 2 must be str, not %s", args[1].Type().Name)
	}
	switch {
	case a < b:
		return pytypes.Int(-1), nil
	case a > b:
		return pytypes.Int(1), nil
	}
	return pytypes.Int(0), nil
}

// localeStrxfrm implements strxfrm(s) for the C locale.
func localeStrxfrm(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if err := noKeywordError("_locale.strxfrm", kwargs); err != nil {
		return nil, err
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_locale.strxfrm() takes exactly one argument (%d given)", len(args))
	}
	s, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"strxfrm() argument must be str, not %s", args[0].Type().Name)
	}
	return s, nil
}

// localeGetencoding implements getencoding().
func localeGetencoding(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_locale.getencoding() takes no keyword arguments")
	}
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_locale.getencoding() takes no arguments (%d given)", len(args))
	}
	return pytypes.String(state.currentCodeSet()), nil
}

// localeGettext implements gettext(msg). There is no message catalogue lookup
// in Go's standard library, so the message is returned unchanged.
func localeGettext(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_locale.gettext() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_locale.gettext() takes exactly one argument (%d given)", len(args))
	}
	msg, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"gettext() argument must be str, not %s", args[0].Type().Name)
	}
	return msg, nil
}

// localeDgettext implements dgettext(domain, msg).
func localeDgettext(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"dgettext() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"dgettext expected 2 arguments, got %d", len(args))
	}
	if _, ok := args[0].(pytypes.String); !ok && args[0] != pytypes.None {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"dgettext() argument 1 must be str or None, not %s", args[0].Type().Name)
	}
	msg, ok := args[1].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"dgettext() argument 2 must be str, not %s", args[1].Type().Name)
	}
	return msg, nil
}

// localeDcgettext implements dcgettext(domain, msg, category).
func localeDcgettext(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"dcgettext() takes no keyword arguments")
	}
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"dcgettext expected 3 arguments, got %d", len(args))
	}
	if _, ok := args[0].(pytypes.String); !ok && args[0] != pytypes.None {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"dcgettext() argument 1 must be str or None, not %s", args[0].Type().Name)
	}
	msg, ok := args[1].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"dcgettext() argument 2 must be str, not %s", args[1].Type().Name)
	}
	if _, err := indexArgInt(args[2]); err != nil {
		return nil, err
	}
	return msg, nil
}

// localeTextdomain implements textdomain(domain).
func localeTextdomain(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_locale.textdomain() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"_locale.textdomain() takes exactly one argument (%d given)", len(args))
	}
	if args[0] == pytypes.None {
		state.mu.Lock()
		defer state.mu.Unlock()
		return pytypes.String(state.domain), nil
	}
	domain, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"textdomain() argument must be str or None, not %s", args[0].Type().Name)
	}
	state.mu.Lock()
	state.domain = string(domain)
	state.mu.Unlock()
	return domain, nil
}

// localeBindtextdomain implements bindtextdomain(domain, dir).
func localeBindtextdomain(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"bindtextdomain() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"bindtextdomain expected 2 arguments, got %d", len(args))
	}
	domain, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"bindtextdomain() argument 1 must be str, not %s", args[0].Type().Name)
	}
	if args[1] == pytypes.None {
		state.mu.Lock()
		defer state.mu.Unlock()
		if dir, ok := state.domains[string(domain)]; ok {
			return pytypes.String(dir), nil
		}
		return pytypes.String("/usr/share/locale"), nil
	}
	dir, ok := args[1].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"expected str, bytes or os.PathLike object, not %s", args[1].Type().Name)
	}
	state.mu.Lock()
	state.domains[string(domain)] = string(dir)
	state.mu.Unlock()
	return dir, nil
}

// localeBindTextdomainCodeset implements bind_textdomain_codeset(domain, codeset).
func localeBindTextdomainCodeset(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"bind_textdomain_codeset() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"bind_textdomain_codeset expected 2 arguments, got %d", len(args))
	}
	domain, ok := args[0].(pytypes.String)
	if !ok {
		// SMOKE-FIX: bind_textdomain_codeset(None, None) printed "NoneType"
		// where CPython 3.15.3 prints "None".
		argName := args[0].Type().Name
		if args[0] == pytypes.None {
			argName = "None"
		}
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"bind_textdomain_codeset() argument 1 must be str, not %s", argName)
	}
	if args[1] == pytypes.None {
		state.mu.Lock()
		defer state.mu.Unlock()
		if codeset, ok := state.codesets[string(domain)]; ok {
			return pytypes.String(codeset), nil
		}
		return pytypes.None, nil
	}
	codeset, ok := args[1].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"bind_textdomain_codeset() argument 2 must be str or None, not %s", args[1].Type().Name)
	}
	state.mu.Lock()
	state.codesets[string(domain)] = string(codeset)
	state.mu.Unlock()
	return codeset, nil
}
