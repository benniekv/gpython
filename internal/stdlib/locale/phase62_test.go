// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 62 _locale module and its helpers.

package locale

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// resetLocaleState restores the process locale model and registers cleanup.
func resetLocaleState(t *testing.T) {
	t.Helper()
	state.mu.Lock()
	state.category = [6]string{"C", "C", "C", "C", "C", "C"}
	state.domain = "messages"
	state.domains = map[string]string{}
	state.codesets = map[string]string{}
	state.mu.Unlock()
	t.Cleanup(func() {
		state.mu.Lock()
		state.category = [6]string{"C", "C", "C", "C", "C", "C"}
		state.domain = "messages"
		state.domains = map[string]string{}
		state.codesets = map[string]string{}
		state.mu.Unlock()
	})
}

// TestCodesetAndEnv covers codesetForLocale, resolveEnvLocale and the
// mixed-category query string.
func TestCodesetAndEnv(t *testing.T) {
	for name, want := range map[string]string{
		"C": "ANSI_X3.4-1968", "POSIX": "ANSI_X3.4-1968",
		"en_US.UTF-8": "UTF-8", "en_US.utf-8": "UTF-8",
		"C.UTF8": "UTF-8", "C.utf8": "UTF-8",
	} {
		if got := codesetForLocale(name); got != want {
			t.Errorf("codesetForLocale(%q) = %q, want %q", name, got, want)
		}
	}
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_CTYPE", "")
	t.Setenv("LANG", "")
	t.Setenv("LANGUAGE", "")
	if got := resolveEnvLocale(); got != "C" {
		t.Errorf("empty env locale = %q, want C", got)
	}
	t.Setenv("LANG", "xx_YY.UTF-8")
	if got := resolveEnvLocale(); got != "xx_YY.UTF-8" {
		t.Errorf("LANG locale = %q", got)
	}
	t.Setenv("LC_ALL", "C.UTF-8")
	if got := resolveEnvLocale(); got != "C.UTF-8" {
		t.Errorf("LC_ALL locale = %q", got)
	}
	resetLocaleState(t)
	state.setLocale(0, "C.UTF-8")
	got := state.queryLocale(6)
	if !strings.Contains(got, "LC_CTYPE=C.UTF-8") || !strings.Contains(got, "LC_TIME=C") {
		t.Errorf("mixed LC_ALL query = %q", got)
	}
	if got := state.currentCodeSet(); got != "UTF-8" {
		t.Errorf("currentCodeSet = %q", got)
	}
}

// TestSetlocaleFunction covers setlocale queries, setting, environment
// resolution and error paths.
func TestSetlocaleFunction(t *testing.T) {
	resetLocaleState(t)
	t.Setenv("LC_ALL", "")
	t.Setenv("LC_CTYPE", "")
	t.Setenv("LANG", "C.UTF-8")
	t.Setenv("LANGUAGE", "")
	call := func(args ...pytypes.Object) (pytypes.Object, error) {
		return localeSetlocale(nil, pytypes.Tuple(args), pytypes.StringDict{})
	}
	if _, err := localeSetlocale(nil, pytypes.Tuple{pytypes.Int(0)}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("setlocale kw succeeded")
	}
	if _, err := call(); err == nil {
		t.Error("setlocale() succeeded")
	}
	if _, err := call(pytypes.Int(0), pytypes.String("C"), pytypes.Int(1)); err == nil {
		t.Error("setlocale 3 args succeeded")
	}
	if _, err := call(pytypes.String("C"), pytypes.String("C")); err == nil {
		t.Error("setlocale str category succeeded")
	}
	if _, err := call(pytypes.Int(99), pytypes.String("C")); err == nil {
		t.Error("setlocale bad category succeeded")
	}
	if v, err := call(pytypes.Int(6), pytypes.String("C")); err != nil || v != pytypes.Object(pytypes.String("C")) {
		t.Errorf("setlocale C = %v, %v", v, err)
	}
	if v, err := call(pytypes.Int(6)); err != nil || v != pytypes.Object(pytypes.String("C")) {
		t.Errorf("setlocale query = %v, %v", v, err)
	}
	if v, err := call(pytypes.Int(0), pytypes.String("POSIX")); err != nil || v != pytypes.Object(pytypes.String("C")) {
		t.Errorf("setlocale POSIX = %v, %v", v, err)
	}
	if v, err := call(pytypes.Int(6), pytypes.String("")); err != nil ||
		v != pytypes.Object(pytypes.String("C.UTF-8")) {
		t.Errorf("setlocale env = %v, %v", v, err)
	}
	if v, err := call(pytypes.Int(0), pytypes.None); err != nil || v != pytypes.Object(pytypes.String("C.UTF-8")) {
		t.Errorf("setlocale query category = %v, %v", v, err)
	}
	if _, err := call(pytypes.Int(6), pytypes.Int(1)); err == nil ||
		!strings.Contains(err.Error(), "argument 2 must be str or None, not int") {
		t.Errorf("setlocale int value err = %v", err)
	}
	if _, err := call(pytypes.Int(6), pytypes.String("nonexistent")); err == nil ||
		!strings.Contains(err.Error(), "unsupported locale setting") {
		t.Errorf("setlocale bad value err = %v", err)
	}
	if !pytypes.IsException(localeError, pytypes.ExceptionNewf(localeError, "x")) {
		t.Error("localeError is not an exception class")
	}
}

// TestLocaleconvAndLanginfo covers localeconv, nl_langinfo and getencoding.
func TestLocaleconvAndLanginfo(t *testing.T) {
	resetLocaleState(t)
	if _, err := localeLocaleconv(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("localeconv arg succeeded")
	}
	if _, err := localeLocaleconv(nil, pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("localeconv kw succeeded")
	}
	obj, err := localeLocaleconv(nil, pytypes.Tuple{}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("localeconv: %v", err)
	}
	dict := obj.(pytypes.StringDict)
	if v, ok := dict.Get("decimal_point"); !ok || v != pytypes.Object(pytypes.String(".")) {
		t.Errorf("decimal_point = %v, %v", v, ok)
	}
	if v, ok := dict.Get("int_frac_digits"); !ok || v != pytypes.Object(pytypes.Int(127)) {
		t.Errorf("int_frac_digits = %v, %v", v, ok)
	}
	if _, err := localeNlLanginfo(nil, pytypes.Tuple{pytypes.Int(14)}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("nl_langinfo kw succeeded")
	}
	if _, err := localeNlLanginfo(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("nl_langinfo no args succeeded")
	}
	if _, err := localeNlLanginfo(nil, pytypes.Tuple{pytypes.Int(1), pytypes.Int(2)}, pytypes.StringDict{}); err == nil {
		t.Error("nl_langinfo two args succeeded")
	}
	if _, err := localeNlLanginfo(nil, pytypes.Tuple{pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("nl_langinfo str succeeded")
	}
	if v, err := localeNlLanginfo(nil, pytypes.Tuple{pytypes.Int(14)}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("ANSI_X3.4-1968")) {
		t.Errorf("CODESET = %v, %v", v, err)
	}
	if v, err := localeNlLanginfo(nil, pytypes.Tuple{pytypes.Int(131072)}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("Sun")) {
		t.Errorf("ABDAY_1 = %v, %v", v, err)
	}
	if _, err := localeNlLanginfo(nil, pytypes.Tuple{pytypes.Int(999999)}, pytypes.StringDict{}); err == nil {
		t.Error("nl_langinfo unknown succeeded")
	}
	if _, err := localeGetencoding(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("getencoding arg succeeded")
	}
	if _, err := localeGetencoding(nil, pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("getencoding kw succeeded")
	}
	if v, err := localeGetencoding(nil, pytypes.Tuple{}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("ANSI_X3.4-1968")) {
		t.Errorf("getencoding = %v, %v", v, err)
	}
	state.setLocale(0, "C.UTF-8")
	if v, err := localeGetencoding(nil, pytypes.Tuple{}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("UTF-8")) {
		t.Errorf("getencoding UTF-8 = %v, %v", v, err)
	}
}

// TestStrCollAndTransform covers strcoll and strxfrm.
func TestStrCollAndTransform(t *testing.T) {
	if _, err := localeStrcoll(nil, pytypes.Tuple{pytypes.String("a")}, pytypes.StringDict{}); err == nil {
		t.Error("strcoll one arg succeeded")
	}
	if _, err := localeStrcoll(nil, pytypes.Tuple{pytypes.String("a"), pytypes.String("b")}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("strcoll kw succeeded")
	}
	if _, err := localeStrcoll(nil, pytypes.Tuple{pytypes.Int(1), pytypes.String("b")}, pytypes.StringDict{}); err == nil {
		t.Error("strcoll int arg succeeded")
	}
	if _, err := localeStrcoll(nil, pytypes.Tuple{pytypes.String("a"), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("strcoll int arg 2 succeeded")
	}
	if v, err := localeStrcoll(nil, pytypes.Tuple{pytypes.String("a"), pytypes.String("b")}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.Int(-1)) {
		t.Errorf("strcoll a b = %v, %v", v, err)
	}
	if v, err := localeStrcoll(nil, pytypes.Tuple{pytypes.String("b"), pytypes.String("a")}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.Int(1)) {
		t.Errorf("strcoll b a = %v, %v", v, err)
	}
	if v, err := localeStrcoll(nil, pytypes.Tuple{pytypes.String("a"), pytypes.String("a")}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.Int(0)) {
		t.Errorf("strcoll a a = %v, %v", v, err)
	}
	if _, err := localeStrxfrm(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("strxfrm no args succeeded")
	}
	if _, err := localeStrxfrm(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("strxfrm int succeeded")
	}
	if _, err := localeStrxfrm(nil, pytypes.Tuple{pytypes.String("a")}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("strxfrm kw succeeded")
	}
	if v, err := localeStrxfrm(nil, pytypes.Tuple{pytypes.String("abc")}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("abc")) {
		t.Errorf("strxfrm = %v, %v", v, err)
	}
}

// TestGettextFunctions covers the gettext family and its domain state.
func TestGettextFunctions(t *testing.T) {
	resetLocaleState(t)
	if _, err := localeGettext(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("gettext int succeeded")
	}
	if _, err := localeGettext(nil, pytypes.Tuple{}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("gettext kw succeeded")
	}
	if v, err := localeGettext(nil, pytypes.Tuple{pytypes.String("hello")}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("hello")) {
		t.Errorf("gettext = %v, %v", v, err)
	}
	if _, err := localeDgettext(nil, pytypes.Tuple{pytypes.String("d")}, pytypes.StringDict{}); err == nil {
		t.Error("dgettext one arg succeeded")
	}
	if _, err := localeDgettext(nil, pytypes.Tuple{pytypes.Int(1), pytypes.String("m")}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("dgettext kw succeeded")
	}
	if _, err := localeDgettext(nil, pytypes.Tuple{pytypes.Int(1), pytypes.String("m")}, pytypes.StringDict{}); err == nil {
		t.Error("dgettext int domain succeeded")
	}
	if _, err := localeDgettext(nil, pytypes.Tuple{pytypes.String("d"), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("dgettext int msg succeeded")
	}
	if v, err := localeDgettext(nil, pytypes.Tuple{pytypes.None, pytypes.String("m")}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("m")) {
		t.Errorf("dgettext None domain = %v, %v", v, err)
	}
	if _, err := localeDcgettext(nil, pytypes.Tuple{pytypes.String("d"), pytypes.String("m")}, pytypes.StringDict{}); err == nil {
		t.Error("dcgettext two args succeeded")
	}
	if _, err := localeDcgettext(nil, pytypes.Tuple{pytypes.Int(1), pytypes.String("m"), pytypes.Int(5)}, pytypes.StringDict{}); err == nil {
		t.Error("dcgettext int domain succeeded")
	}
	if _, err := localeDcgettext(nil, pytypes.Tuple{pytypes.String("d"), pytypes.Int(1), pytypes.Int(5)}, pytypes.StringDict{}); err == nil {
		t.Error("dcgettext int msg succeeded")
	}
	if _, err := localeDcgettext(nil, pytypes.Tuple{pytypes.String("d"), pytypes.String("m"), pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("dcgettext str category succeeded")
	}
	if _, err := localeDcgettext(nil, pytypes.Tuple{pytypes.String("d"), pytypes.String("m"), pytypes.Int(5)}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("dcgettext kw succeeded")
	}
	if v, err := localeDcgettext(nil, pytypes.Tuple{pytypes.None, pytypes.String("m"), pytypes.Int(5)}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("m")) {
		t.Errorf("dcgettext = %v, %v", v, err)
	}
	if _, err := localeTextdomain(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("textdomain no args succeeded")
	}
	if _, err := localeTextdomain(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("textdomain kw succeeded")
	}
	if _, err := localeTextdomain(nil, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("textdomain int succeeded")
	}
	if v, err := localeTextdomain(nil, pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("messages")) {
		t.Errorf("textdomain query = %v, %v", v, err)
	}
	if v, err := localeTextdomain(nil, pytypes.Tuple{pytypes.String("dom")}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("dom")) {
		t.Errorf("textdomain set = %v, %v", v, err)
	}
	if _, err := localeBindtextdomain(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("bindtextdomain no args succeeded")
	}
	if _, err := localeBindtextdomain(nil, pytypes.Tuple{pytypes.Int(1), pytypes.String("/x")}, pytypes.StringDict{}); err == nil {
		t.Error("bindtextdomain int domain succeeded")
	}
	if _, err := localeBindtextdomain(nil, pytypes.Tuple{pytypes.String("d")}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("bindtextdomain kw succeeded")
	}
	if _, err := localeBindtextdomain(nil, pytypes.Tuple{pytypes.String("d"), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("bindtextdomain int dir succeeded")
	}
	if v, err := localeBindtextdomain(nil, pytypes.Tuple{pytypes.String("d"), pytypes.String("/tmp")}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("/tmp")) {
		t.Errorf("bindtextdomain set = %v, %v", v, err)
	}
	if v, err := localeBindtextdomain(nil, pytypes.Tuple{pytypes.String("d"), pytypes.None}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("/tmp")) {
		t.Errorf("bindtextdomain query = %v, %v", v, err)
	}
	if v, err := localeBindtextdomain(nil, pytypes.Tuple{pytypes.String("other"), pytypes.None}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("/usr/share/locale")) {
		t.Errorf("bindtextdomain default = %v, %v", v, err)
	}
	if _, err := localeBindTextdomainCodeset(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("bind_textdomain_codeset no args succeeded")
	}
	if _, err := localeBindTextdomainCodeset(nil, pytypes.Tuple{pytypes.Int(1), pytypes.None}, pytypes.StringDict{}); err == nil {
		t.Error("bind_textdomain_codeset int domain succeeded")
	}
	if _, err := localeBindTextdomainCodeset(nil, pytypes.Tuple{pytypes.String("d"), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("bind_textdomain_codeset int codeset succeeded")
	}
	if _, err := localeBindTextdomainCodeset(nil, pytypes.Tuple{pytypes.String("d"), pytypes.String("x")}, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "x", Value: pytypes.Int(1)})); err == nil {
		t.Error("bind_textdomain_codeset kw succeeded")
	}
	if v, err := localeBindTextdomainCodeset(nil, pytypes.Tuple{pytypes.String("d"), pytypes.String("utf-8")}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("utf-8")) {
		t.Errorf("bind_textdomain_codeset set = %v, %v", v, err)
	}
	if v, err := localeBindTextdomainCodeset(nil, pytypes.Tuple{pytypes.String("d"), pytypes.None}, pytypes.StringDict{}); err != nil ||
		v != pytypes.Object(pytypes.String("utf-8")) {
		t.Errorf("bind_textdomain_codeset query = %v, %v", v, err)
	}
	if v, err := localeBindTextdomainCodeset(nil, pytypes.Tuple{pytypes.String("zzz"), pytypes.None}, pytypes.StringDict{}); err != nil ||
		v != pytypes.None {
		t.Errorf("bind_textdomain_codeset unset = %v, %v", v, err)
	}
	if pytypes.GetModuleImpl("_locale") != localeModule || localeModule.Info.Name != "_locale" {
		t.Error("_locale module registration wrong")
	}
	if code, err := indexArgInt(pytypes.Bool(true)); err != nil || code != 1 {
		t.Errorf("indexArgInt(True) = %d, %v", code, err)
	}
	if _, err := indexArgInt(pytypes.String("x")); err == nil {
		t.Error("indexArgInt(str) succeeded")
	}
}
