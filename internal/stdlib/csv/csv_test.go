// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Table-driven Go tests for the _csv accelerator internals.

package csv

import (
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// ckw builds a keyword dictionary for the csv tests.
func ckw(k string, v pytypes.Object) pytypes.StringDict {
	return pytypes.NewStringDictFromItems(pytypes.DictItem{Key: k, Value: v})
}

// csvErrText returns the text of a pytypes error.
func csvErrText(t *testing.T, err error) string {
	t.Helper()
	if err == nil {
		t.Fatal("expected error, got nil")
	}
	if exc, ok := err.(*pytypes.Exception); ok {
		s, _ := pytypes.StrAsString(exc)
		return s
	}
	return err.Error()
}

// TestDialectValidation checks attribute errors and properties.
func TestDialectValidation(t *testing.T) {
	d := newDialect()
	bad := []struct {
		name string
		val  pytypes.Object
		want string
	}{
		{"delimiter", pytypes.String(""), "must be a unicode character, not a string of length 0"},
		{"delimiter", pytypes.Int(1), "must be a string, not int"},
		{"delimiter", pytypes.None, "must be a string, not NoneType"},
		{"quotechar", pytypes.String(""), "must be a unicode character or None"},
		{"quotechar", pytypes.Int(1), "must be a unicode character or None"},
		{"escapechar", pytypes.String("ab"), "must be a unicode character or None"},
		{"lineterminator", pytypes.Int(1), "must be a string, not int"},
		{"quoting", pytypes.Int(9), "bad \"quoting\" value"},
		{"quoting", pytypes.String("x"), "must be an integer, not str"},
	}
	for _, tc := range bad {
		if err := d.applyAttr(tc.name, tc.val); err == nil || !strings.Contains(csvErrText(t, err), tc.want) {
			t.Errorf("%s=%v error = %v, want substring %q", tc.name, tc.val, err, tc.want)
		}
	}
	if err := d.applyAttr("quotechar", pytypes.None); err != nil || d.hasQuote {
		t.Errorf("quotechar None: %v", err)
	}
	if err := d.applyAttr("escapechar", pytypes.None); err != nil || d.hasEscape {
		t.Errorf("escapechar None: %v", err)
	}
	if err := d.applyAttr("doublequote", pytypes.Int(0)); err != nil || d.doublequote {
		t.Errorf("doublequote false: %v", err)
	}
	if err := d.applyAttr("skipinitialspace", pytypes.True); err != nil || !d.skipinitialspace {
		t.Errorf("skipinitialspace true: %v", err)
	}
	if err := d.applyAttr("strict", pytypes.True); err != nil || !d.strict {
		t.Errorf("strict true: %v", err)
	}
	if err := d.applyAttr("quoting", pytypes.Int(quoteNotNull)); err != nil || d.quoting != quoteNotNull {
		t.Errorf("quoting max: %v", err)
	}
	if err := d.applyAttr("unknown", pytypes.Int(1)); err != nil {
		t.Errorf("applyAttr unknown: %v", err)
	}
	// Properties read the values and reject writes.
	for _, name := range dialectNames {
		v, err := pytypes.GetAttrString(d, name)
		if err != nil || v == nil {
			t.Errorf("GetAttrString(%s): %v", name, err)
		}
	}
	if _, err := pytypes.SetAttrString(d, "delimiter", pytypes.String(";")); err == nil ||
		!strings.Contains(csvErrText(t, err), "not writable") {
		t.Errorf("set delimiter error = %v", err)
	}
	// dialectNew argument validation.
	if _, err := dialectNew(dialectType, pytypes.Tuple{}, pytypes.StringDict{}); err != nil {
		t.Errorf("Dialect(): %v", err)
	}
	if _, err := dialectNew(dialectType, pytypes.Tuple{d}, pytypes.StringDict{}); err != nil {
		t.Errorf("Dialect(d): %v", err)
	}
	if _, err := dialectNew(dialectType, pytypes.Tuple{}, ckw("x", pytypes.Int(1))); err == nil {
		t.Error("Dialect accepted keyword")
	}
	if _, err := dialectNew(dialectType, pytypes.Tuple{d, d}, pytypes.StringDict{}); err == nil {
		t.Error("Dialect accepted two args")
	}
	if _, err := loadDialect(pytypes.Int(3)); err != nil {
		t.Errorf("loadDialect(int): %v", err)
	}
	if _, err := loadDialect(d); err != nil {
		t.Errorf("loadDialect(dialect): %v", err)
	}
	if _, err := loadDialect(nil); err != nil {
		t.Errorf("loadDialect(nil): %v", err)
	}
	// dialectFromCall with a StringDict dialect object exercises the attribute
	// lookup path and a missing attribute falls back to the default.
	obj := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "delimiter", Value: pytypes.String(";")})
	dc, err := dialectFromCall(pytypes.NewStringDict(), obj, map[string]pytypes.Object{"quoting": pytypes.Int(quoteAll)})
	if err != nil {
		t.Fatalf("dialectFromCall(obj): %v", err)
	}
	if dc.delimiter != ';' || dc.quoting != quoteAll {
		t.Errorf("dialectFromCall = %+v", dc)
	}
	reg := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "excel", Value: d})
	if _, err := dialectFromCall(reg, pytypes.String("excel"), nil); err != nil {
		t.Errorf("dialectFromCall by name: %v", err)
	}
	if _, err := dialectFromCall(reg, pytypes.String("nope"), nil); err == nil {
		t.Error("unknown dialect accepted")
	}
	if _, err := dialectFromCall(pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "bad", Value: pytypes.Int(1)}),
		pytypes.String("bad"), nil); err == nil {
		t.Error("non-dialect registry value accepted")
	}
	if _, err := dialectFromCall(pytypes.NewStringDict(), pytypes.String("nope"), nil); err == nil {
		t.Error("unknown dialect in empty registry accepted")
	}
	if _, _, err := charAttr("x", pytypes.Int(1), true); err == nil {
		t.Error("charAttr(int) accepted")
	}
	if _, err := intAttr("x", pytypes.Int(2)); err != nil {
		t.Errorf("intAttr(2): %v", err)
	}
	if _, err := intArgFromBool(pytypes.True); err != nil {
		t.Errorf("intAttr(True): %v", err)
	}
}

// intArgFromBool checks intAttr accepts a bool.
func intArgFromBool(o pytypes.Object) (int, error) { return intAttr("x", o) }

func lineReader(lines []string, d *Dialect) *readerObj {
	items := make(pytypes.Tuple, len(lines))
	for i, s := range lines {
		items[i] = pytypes.String(s)
	}
	return newReader(items, d)
}

// readAll reads every row from r until StopIteration.
func readAll(t *testing.T, r *readerObj) []pytypes.Object {
	t.Helper()
	var rows []pytypes.Object
	for {
		row, err := r.M__next__()
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				return rows
			}
			t.Fatalf("read row: %v", err)
		}
		rows = append(rows, row)
	}
}

// TestReaderParsing checks reader rows, quoting modes and errors.
func TestReaderParsing(t *testing.T) {
	if _, err := lineReader(nil, newDialect()).M__iter__(); err != nil {
		t.Errorf("M__iter__: %v", err)
	}
	rows := readAll(t, lineReader([]string{"a,b", "c,d"}, newDialect()))
	if len(rows) != 2 {
		t.Fatalf("rows = %d, want 2", len(rows))
	}
	if rep, _ := pytypes.ReprAsString(rows[0]); rep != "['a', 'b']" {
		t.Errorf("row0 = %s", rep)
	}
	// Multiline quoted field and line numbers.
	r := lineReader([]string{"a,\"b\n", "c\",d\n", "e,f\n"}, newDialect())
	row, err := r.M__next__()
	if err != nil {
		t.Fatalf("multiline row: %v", err)
	}
	if rep, _ := pytypes.ReprAsString(row); rep != `['a', 'b\nc', 'd']` {
		t.Errorf("multiline row = %s", rep)
	}
	if r.lineNum != 2 {
		t.Errorf("line_num = %d, want 2", r.lineNum)
	}
	if v, _ := readerDialectProperty(r); v != pytypes.Object(r.dialect) {
		t.Error("dialect property mismatch")
	}
	if v, _ := readerLineNumProperty(r); v != pytypes.Object(pytypes.Int(2)) {
		t.Errorf("line_num property = %v", v)
	}
	// Empty lines, quoted empty fields and skipinitialspace.
	rows = readAll(t, lineReader([]string{"", "a", "1,,2\n", "\"\"\n", "a,\"\"\n"}, newDialect()))
	if rep, _ := pytypes.ReprAsString(pytypes.NewListFromItems(rows)); rep != `[[], ['a'], ['1', '', '2'], [''], ['a', '']]` {
		t.Errorf("rows = %s", rep)
	}
	d := newDialect()
	d.skipinitialspace = true
	rows = readAll(t, lineReader([]string{"a, b"}, d))
	if rep, _ := pytypes.ReprAsString(rows[0]); rep != "['a', 'b']" {
		t.Errorf("skipinitialspace = %s", rep)
	}
	// doublequote and escapechar.
	rows = readAll(t, lineReader([]string{`a,"b""c"`}, newDialect()))
	if rep, _ := pytypes.ReprAsString(rows[0]); rep != `['a', 'b"c']` {
		t.Errorf("doublequote = %s", rep)
	}
	d = newDialect()
	d.hasEscape, d.escapechar = true, '\\'
	rows = readAll(t, lineReader([]string{`a,"b\"c"`}, d))
	if rep, _ := pytypes.ReprAsString(rows[0]); rep != `['a', 'b"c']` {
		t.Errorf("escape quoted = %s", rep)
	}
	rows = readAll(t, lineReader([]string{`a,b\,c`}, d))
	if rep, _ := pytypes.ReprAsString(rows[0]); rep != `['a', 'b,c']` {
		t.Errorf("escape unquoted = %s", rep)
	}
	// QUOTE_NONNUMERIC and QUOTE_STRINGS convert unquoted fields to float.
	d = newDialect()
	d.quoting = quoteNonnumeric
	rows = readAll(t, lineReader([]string{"1,2.5,\n"}, d))
	if rep, _ := pytypes.ReprAsString(rows[0]); rep != "[1.0, 2.5, '']" {
		t.Errorf("nonnumeric = %s", rep)
	}
	d.quoting = quoteStrings
	rows = readAll(t, lineReader([]string{"1,\"2\",\n"}, d))
	if rep, _ := pytypes.ReprAsString(rows[0]); rep != "[1.0, '2', '']" {
		t.Errorf("strings reader = %s", rep)
	}
	// Errors.
	badCases := []struct {
		lines []string
		setup func(*Dialect)
		want  string
	}{
		{[]string{`a,"b`}, func(d *Dialect) {}, ""},
		{[]string{`a,"b`}, func(d *Dialect) { d.strict = true }, "unexpected end of data"},
		{[]string{`a,"b"x`}, func(d *Dialect) { d.strict = true }, "',' expected after '\"'"},
		{[]string{"a,b\nc,d\n"}, func(d *Dialect) {}, "new-line character"},
		{[]string{"a,b\r\nc,d"}, func(d *Dialect) {}, "new-line character"},
		{[]string{`a,"b"x`}, func(d *Dialect) {}, ""},
	}
	for _, tc := range badCases {
		d := newDialect()
		tc.setup(d)
		r := lineReader(tc.lines, d)
		row, err := r.M__next__()
		if tc.want == "" {
			if err != nil && tc.lines[0] != `a,"b` {
				t.Errorf("case %v error = %v", tc.lines, err)
			}
			if row == nil && err == nil {
				t.Errorf("case %v returned nil row", tc.lines)
			}
			continue
		}
		if err == nil || !strings.Contains(csvErrText(t, err), tc.want) {
			t.Errorf("case %v error = %v, want %q", tc.lines, err, tc.want)
		}
	}
	// Field size limit.
	old, _ := csvFieldSizeLimitMethod(nil, pytypes.Tuple{}, pytypes.StringDict{})
	csvFieldSizeLimitMethod(nil, pytypes.Tuple{pytypes.Int(5)}, pytypes.StringDict{})
	_, err = lineReader([]string{"abcdefg"}, newDialect()).M__next__()
	if err == nil || !strings.Contains(csvErrText(t, err), "field larger than field limit (5)") {
		t.Errorf("field limit error = %v", err)
	}
	csvFieldSizeLimitMethod(nil, pytypes.Tuple{old}, pytypes.StringDict{})
	// Non-string iterator item and non-iterable input.
	_, err = newReader(pytypes.Tuple{pytypes.Int(1)}, newDialect()).M__next__()
	if err == nil || !strings.Contains(csvErrText(t, err), "iterator should return strings") {
		t.Errorf("non-string row error = %v", err)
	}
	_, err = newReader(pytypes.Int(1), newDialect()).M__next__()
	if err == nil {
		t.Error("non-iterable reader accepted")
	}
	// csvFloat error text.
	if _, err := csvFloat("abc"); err == nil ||
		csvErrText(t, err) != "could not convert string to float: 'abc'" {
		t.Errorf("csvFloat error = %v", err)
	}
	// splitLineTerminator branches.
	for _, s := range []string{"ab\r\n", "ab\n", "ab\r", "ab"} {
		c, term := splitLineTerminator([]rune(s))
		if string(c)+string(term) != s {
			t.Errorf("splitLineTerminator(%q) = %q,%q", s, string(c), string(term))
		}
	}
}

// captureWriter builds a writer whose write method captures lines.
func captureWriter(t *testing.T, d *Dialect) (*writerObj, *[]string) {
	t.Helper()
	var lines []string
	writeFn := pytypes.MustNewMethod("write", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		s, _ := pytypes.StrAsString(args[0])
		lines = append(lines, s)
		return pytypes.Int(len(s)), nil
	}, 0, "")
	return newWriter(pytypes.None, writeFn, d), &lines
}

// TestWriter checks quoting, escaping and row writing.
func TestWriter(t *testing.T) {
	cases := []struct {
		name  string
		setup func(*Dialect)
		row   []pytypes.Object
		want  string
	}{
		{"minimal", func(d *Dialect) {}, []pytypes.Object{pytypes.String("a"), pytypes.String("b,c"), pytypes.String(`x"y`)}, "a,\"b,c\",\"x\"\"y\"\r\n"},
		{"all", func(d *Dialect) { d.quoting = quoteAll }, []pytypes.Object{pytypes.String("a"), pytypes.Int(1)}, "\"a\",\"1\"\r\n"},
		{"nonnumeric", func(d *Dialect) { d.quoting = quoteNonnumeric }, []pytypes.Object{pytypes.String("a"), pytypes.Int(1), pytypes.None, pytypes.True}, "\"a\",1,\"\",True\r\n"},
		{"strings", func(d *Dialect) { d.quoting = quoteStrings }, []pytypes.Object{pytypes.String("a"), pytypes.Int(1), pytypes.None}, "\"a\",1,\r\n"},
		{"notnull", func(d *Dialect) { d.quoting = quoteNotNull }, []pytypes.Object{pytypes.String("a"), pytypes.Int(1), pytypes.None}, "\"a\",\"1\",\r\n"},
		{"none_esc", func(d *Dialect) {
			d.quoting = quoteNone
			d.hasEscape, d.escapechar = true, '\\'
		}, []pytypes.Object{pytypes.String("a,b"), pytypes.String(`c"d`), pytypes.String("x\ny")}, "a\\,b,c\\\"d,x\\\ny\r\n"},
		{"no_double", func(d *Dialect) {
			d.doublequote = false
			d.hasEscape, d.escapechar = true, '\\'
		}, []pytypes.Object{pytypes.String("a,b"), pytypes.String(`c"d`), pytypes.String(`e\f`)}, "\"a,b\",c\\\"d,e\\\\f\r\n"},
		{"lineterm", func(d *Dialect) { d.lineterminator = "\n" }, []pytypes.Object{pytypes.String("a"), pytypes.String("b\nc")}, "a,\"b\nc\"\n"},
	}
	for _, tc := range cases {
		d := newDialect()
		tc.setup(d)
		w, lines := captureWriter(t, d)
		got, err := w.writerow(pytypes.NewListFromItems(tc.row))
		if err != nil {
			t.Errorf("%s: %v", tc.name, err)
			continue
		}
		if len(*lines) != 1 || (*lines)[0] != tc.want {
			t.Errorf("%s: wrote %q, want %q", tc.name, *lines, tc.want)
		}
		if got != pytypes.Object(pytypes.Int(len(tc.want))) {
			t.Errorf("%s: writerow return = %v", tc.name, got)
		}
	}
	// Errors and writerows.
	w, _ := captureWriter(t, newDialect())
	if _, err := w.writerow(pytypes.Int(3)); err == nil ||
		csvErrText(t, err) != "iterable expected, not int" {
		t.Errorf("writerow nonseq error = %v", err)
	}
	d := newDialect()
	d.quoting = quoteNone
	w, _ = captureWriter(t, d)
	if _, err := w.writerow(pytypes.NewListFromItems([]pytypes.Object{pytypes.String("a,b")})); err == nil ||
		csvErrText(t, err) != "need to escape, but no escapechar set" {
		t.Errorf("QUOTE_NONE no escape error = %v", err)
	}
	d = newDialect()
	d.hasQuote = false
	w, _ = captureWriter(t, d)
	if _, err := w.writerow(pytypes.NewListFromItems([]pytypes.Object{pytypes.String("a,b")})); err == nil ||
		!strings.Contains(csvErrText(t, err), "no quotechar") {
		t.Errorf("no quotechar error = %v", err)
	}
	w, lines := captureWriter(t, newDialect())
	if _, err := writerRowsMethod(w, pytypes.Tuple{pytypes.NewListFromItems([]pytypes.Object{
		pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1), pytypes.Int(2)}),
		pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(3)}),
	})}, pytypes.StringDict{}); err != nil {
		t.Fatalf("writerows: %v", err)
	}
	if len(*lines) != 2 || (*lines)[0] != "1,2\r\n" {
		t.Errorf("writerows lines = %v", *lines)
	}
	if _, err := writerRowsMethod(w, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("writerows nonseq accepted")
	}
	if _, err := writerRowMethod(w, pytypes.Tuple{pytypes.NewListFromItems(nil)}, ckw("x", pytypes.Int(1))); err == nil {
		t.Error("writerow accepted keyword")
	}
	if _, err := writerRowMethod(w, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("writerow accepted no args")
	}
	if _, err := writerRowsMethod(w, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("writerows accepted no args")
	}
	if _, err := writerRowsMethod(w, pytypes.Tuple{pytypes.NewListFromItems(nil)}, ckw("x", pytypes.Int(1))); err == nil {
		t.Error("writerows accepted keyword")
	}
	if v, _ := writerDialectProperty(w); v != pytypes.Object(w.dialect) {
		t.Error("writer dialect property mismatch")
	}
	// quoteField minimal with escapechar but no doublequote leaves quotechars
	// unquoted so they are escaped.
	d = newDialect()
	d.doublequote = false
	d.hasEscape, d.escapechar = true, '\\'
	w, _ = captureWriter(t, d)
	if w.quoteField(pytypes.String(`c"d`), `c"d`) {
		t.Error("quoteField quoted a quotechar with escapechar and doublequote false")
	}
	if !w.quoteField(pytypes.String("a,b"), "a,b") {
		t.Error("quoteField failed to quote a delimiter")
	}
	if !w.quoteField(pytypes.String("a\r"), "a\r") {
		t.Error("quoteField failed to quote a newline")
	}
}
