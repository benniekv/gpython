// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _csv writer type and its CSV formatter.

package csv

import (
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// writerObj is an instance of _csv.writer.
type writerObj struct {
	fileobj pytypes.Object
	writeFn pytypes.Object
	dialect *Dialect
}

// Type returns the writer type.
func (w *writerObj) Type() *pytypes.Type { return writerType }

// newWriter creates a writer for fileobj with dialect.
func newWriter(fileobj, writeFn pytypes.Object, dialect *Dialect) *writerObj {
	return &writerObj{fileobj: fileobj, writeFn: writeFn, dialect: dialect}
}

// dialectProperty returns the writer's dialect.
func writerDialectProperty(self pytypes.Object) (pytypes.Object, error) {
	return self.(*writerObj).dialect, nil
}

// needsEscape reports whether rune c must be escaped in an unquoted field.
func (w *writerObj) needsEscape(c rune) bool {
	if c == w.dialect.delimiter || c == '\r' || c == '\n' {
		return true
	}
	if w.dialect.hasQuote && c == w.dialect.quotechar {
		return true
	}
	for _, r := range w.dialect.lineterminator {
		if c == r {
			return true
		}
	}
	return false
}

// quoteField decides whether field value must be quoted.
func (w *writerObj) quoteField(val pytypes.Object, text string) bool {
	switch w.dialect.quoting {
	case quoteAll:
		return true
	case quoteNone:
		return false
	case quoteNonnumeric:
		switch val.(type) {
		case pytypes.Int, *pytypes.BigInt, pytypes.Float, pytypes.Bool:
			return false
		}
		return true
	case quoteStrings:
		_, ok := val.(pytypes.String)
		return ok
	case quoteNotNull:
		return val != pytypes.Object(pytypes.None)
	}
	// QUOTE_MINIMAL
	if strings.ContainsRune(text, w.dialect.delimiter) {
		return true
	}
	if w.dialect.hasQuote && strings.ContainsRune(text, w.dialect.quotechar) &&
		(w.dialect.doublequote || !w.dialect.hasEscape) {
		return true
	}
	if strings.ContainsAny(text, "\r\n") {
		return true
	}
	for _, r := range w.dialect.lineterminator {
		if strings.ContainsRune(text, r) {
			return true
		}
	}
	return false
}

// formatField renders one field for the output row.
func (w *writerObj) formatField(val pytypes.Object) (string, error) {
	text := ""
	if val != pytypes.Object(pytypes.None) {
		s, err := pytypes.StrAsString(val)
		if err != nil {
			return "", err
		}
		text = s
	}
	if w.quoteField(val, text) {
		if !w.dialect.hasQuote {
			return "", pytypes.ExceptionNewf(csvError, "need to escape, but no quotechar set")
		}
		quote := w.dialect.quotechar
		var b strings.Builder
		b.WriteRune(quote)
		for _, c := range text {
			if c == quote {
				if w.dialect.doublequote {
					b.WriteRune(quote)
					b.WriteRune(quote)
				} else if w.dialect.hasEscape {
					b.WriteRune(w.dialect.escapechar)
					b.WriteRune(c)
				} else {
					return "", pytypes.ExceptionNewf(csvError,
						"need to escape, but no escapechar set")
				}
				continue
			}
			if w.dialect.hasEscape && c == w.dialect.escapechar {
				b.WriteRune(w.dialect.escapechar)
				b.WriteRune(c)
				continue
			}
			b.WriteRune(c)
		}
		b.WriteRune(quote)
		return b.String(), nil
	}
	var b strings.Builder
	for _, c := range text {
		if w.dialect.hasEscape && c == w.dialect.escapechar {
			b.WriteRune(w.dialect.escapechar)
			b.WriteRune(c)
			continue
		}
		if w.needsEscape(c) {
			if !w.dialect.hasEscape {
				return "", pytypes.ExceptionNewf(csvError,
					"need to escape, but no escapechar set")
			}
			b.WriteRune(w.dialect.escapechar)
		}
		b.WriteRune(c)
	}
	return b.String(), nil
}

// writerow formats one row and calls the file's write method, returning that
// method's result.
func (w *writerObj) writerow(rowObj pytypes.Object) (pytypes.Object, error) {
	it, err := pytypes.Iter(rowObj)
	if err != nil {
		return nil, pytypes.ExceptionNewf(csvError,
			"iterable expected, not %s", rowObj.Type().Name)
	}
	var fields []string
	for {
		val, err := pytypes.Next(it)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				break
			}
			return nil, err
		}
		s, err := w.formatField(val)
		if err != nil {
			return nil, err
		}
		fields = append(fields, s)
	}
	var b strings.Builder
	for i, f := range fields {
		if i > 0 {
			b.WriteRune(w.dialect.delimiter)
		}
		b.WriteString(f)
	}
	b.WriteString(w.dialect.lineterminator)
	return pytypes.Call(w.writeFn, pytypes.Tuple{pytypes.String(b.String())},
		pytypes.NewStringDict())
}

// M__iter__ is not a writer method; writer objects are not iterable. The
// writer methods are registered on the type below.

// writerRowMethod implements writer.writerow(row).
func writerRowMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	w := self.(*writerObj)
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"writerow() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"writerow() takes exactly one argument (%d given)", len(args))
	}
	return w.writerow(args[0])
}

// writerRowsMethod implements writer.writerows(rows).
func writerRowsMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	w := self.(*writerObj)
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"writerows() takes no keyword arguments")
	}
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"writerows() takes exactly one argument (%d given)", len(args))
	}
	it, err := pytypes.Iter(args[0])
	if err != nil {
		return nil, err
	}
	for {
		row, err := pytypes.Next(it)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				break
			}
			return nil, err
		}
		if _, err := w.writerow(row); err != nil {
			return nil, err
		}
	}
	return pytypes.None, nil
}

// setupWriterType installs the writer properties and methods.
func setupWriterType() {
	writerType.Dict.Set("dialect", &pytypes.Property{Fget: writerDialectProperty})
	writerType.Dict.Set("writerow", pytypes.MustNewMethod("writerow", writerRowMethod, 0,
		"writerow(iterable) -> write one row."))
	writerType.Dict.Set("writerows", pytypes.MustNewMethod("writerows", writerRowsMethod, 0,
		"writerows(iterable) -> write all rows."))
}
