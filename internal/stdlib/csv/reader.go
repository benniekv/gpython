// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _csv reader type and its CSV parser.

package csv

import (
	"strconv"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

// readerObj is an instance of _csv.reader.
type readerObj struct {
	iterable pytypes.Object
	dialect  *Dialect
	iter     pytypes.Object
	lineNum  int
}

// Type returns the reader type.
func (r *readerObj) Type() *pytypes.Type { return readerType }

// newReader creates a reader for iterable with dialect.
func newReader(iterable pytypes.Object, dialect *Dialect) *readerObj {
	return &readerObj{iterable: iterable, dialect: dialect}
}

// newlineError returns CPython's embedded-newline CSV error.
func newlineError() error {
	return pytypes.ExceptionNewf(csvError,
		"new-line character seen in unquoted field - do you need to open the file with newline=''?")
}

// Reader parser states.
const (
	stateStartRecord = iota
	stateStartField
	stateInField
	stateInQuoted
	stateEscapeChar
	stateEscapeQuoted
	stateQuoteInQuoted
)

// parser holds the state of one record being parsed.
type parser struct {
	d          *Dialect
	fields     []pytypes.Object
	quoted     []bool
	cur        []rune
	quotedFlag bool
	recordSeen bool
	state      int
}

// finishField saves the current field and resets the field buffer.
func (p *parser) finishField() error {
	if limit := currentFieldSizeLimit(); len(p.cur) > limit {
		return pytypes.ExceptionNewf(csvError, "field larger than field limit (%d)", limit)
	}
	p.fields = append(p.fields, pytypes.String(string(p.cur)))
	p.quoted = append(p.quoted, p.quotedFlag)
	p.cur = p.cur[:0]
	p.quotedFlag = false
	return nil
}

// processRune runs the CSV state machine on one content rune.
func (p *parser) processRune(c rune) error {
	if c == '\r' || c == '\n' {
		if p.state == stateInQuoted || p.state == stateEscapeQuoted {
			p.cur = append(p.cur, c)
			return nil
		}
		return newlineError()
	}
	switch p.state {
	case stateStartRecord:
		p.state = stateStartField
		return p.processRune(c)
	case stateStartField:
		if c == ' ' && p.d.skipinitialspace {
			return nil
		}
		if p.d.hasQuote && c == p.d.quotechar {
			p.quotedFlag = true
			p.recordSeen = true
			p.state = stateInQuoted
			return nil
		}
		if p.d.hasEscape && c == p.d.escapechar {
			p.recordSeen = true
			p.state = stateEscapeChar
			return nil
		}
		if c == p.d.delimiter {
			p.recordSeen = true
			return p.finishField()
		}
		p.recordSeen = true
		p.cur = append(p.cur, c)
		p.state = stateInField
		return nil
	case stateInField:
		if p.d.hasEscape && c == p.d.escapechar {
			p.state = stateEscapeChar
			return nil
		}
		if c == p.d.delimiter {
			if err := p.finishField(); err != nil {
				return err
			}
			p.state = stateStartField
			return nil
		}
		p.cur = append(p.cur, c)
		return nil
	case stateEscapeChar:
		p.cur = append(p.cur, c)
		p.state = stateInField
		return nil
	case stateInQuoted:
		if p.d.hasEscape && c == p.d.escapechar {
			p.state = stateEscapeQuoted
			return nil
		}
		if p.d.hasQuote && c == p.d.quotechar {
			p.state = stateQuoteInQuoted
			return nil
		}
		p.cur = append(p.cur, c)
		return nil
	case stateEscapeQuoted:
		p.cur = append(p.cur, c)
		p.state = stateInQuoted
		return nil
	case stateQuoteInQuoted:
		if p.d.hasQuote && c == p.d.quotechar && p.d.doublequote {
			p.cur = append(p.cur, c)
			p.state = stateInQuoted
			return nil
		}
		if c == p.d.delimiter {
			if err := p.finishField(); err != nil {
				return err
			}
			p.state = stateStartField
			return nil
		}
		if p.d.strict {
			q := rune('"')
			if p.d.hasQuote {
				q = p.d.quotechar
			}
			return pytypes.ExceptionNewf(csvError,
				"'%c' expected after '%c'", p.d.delimiter, q)
		}
		p.cur = append(p.cur, c)
		p.state = stateInField
		return nil
	}
	return nil
}

// csvFloat converts a non-numeric-mode field to float.
func csvFloat(text string) (pytypes.Object, error) {
	f, err := strconv.ParseFloat(strings.TrimSpace(text), 64)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"could not convert string to float: '%s'", text)
	}
	return pytypes.Float(f), nil
}

// buildRecord converts the parsed fields for the dialetc's quoting mode and
// returns the Python list row.
func (p *parser) buildRecord() (pytypes.Object, error) {
	numeric := p.d.quoting == quoteNonnumeric || p.d.quoting == quoteStrings
	items := make([]pytypes.Object, len(p.fields))
	for i, f := range p.fields {
		if numeric && !p.quoted[i] {
			text := string(f.(pytypes.String))
			if text != "" {
				v, err := csvFloat(text)
				if err != nil {
					return nil, err
				}
				items[i] = v
				continue
			}
		}
		items[i] = f
	}
	return pytypes.NewListFromItems(items), nil
}

// splitLineTerminator returns the line content and its trailing newline.
func splitLineTerminator(runes []rune) (content, term []rune) {
	n := len(runes)
	if n >= 2 && runes[n-2] == '\r' && runes[n-1] == '\n' {
		return runes[:n-2], runes[n-2:]
	}
	if n >= 1 && (runes[n-1] == '\n' || runes[n-1] == '\r') {
		return runes[:n-1], runes[n-1:]
	}
	return runes, nil
}

// M__iter__ returns the reader itself.
func (r *readerObj) M__iter__() (pytypes.Object, error) { return r, nil }

// M__next__ parses and returns the next CSV row.
func (r *readerObj) M__next__() (pytypes.Object, error) {
	if r.iter == nil {
		it, err := pytypes.Iter(r.iterable)
		if err != nil {
			return nil, err
		}
		r.iter = it
	}
	p := &parser{d: r.dialect, state: stateStartRecord}
	for {
		lineObj, err := pytypes.Next(r.iter)
		if err != nil {
			if pytypes.IsException(pytypes.StopIteration, err) {
				if p.state == stateInQuoted || p.state == stateEscapeQuoted {
					if p.d.strict {
						return nil, pytypes.ExceptionNewf(csvError, "unexpected end of data")
					}
					if ferr := p.finishField(); ferr != nil {
						return nil, ferr
					}
					return p.buildRecord()
				}
				return nil, pytypes.StopIteration
			}
			return nil, err
		}
		r.lineNum++
		s, ok := lineObj.(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(csvError,
				"iterator should return strings, not %s", lineObj.Type().Name)
		}
		content, term := splitLineTerminator([]rune(string(s)))
		for _, c := range content {
			if err := p.processRune(c); err != nil {
				return nil, err
			}
		}
		if p.state == stateInQuoted || p.state == stateEscapeQuoted {
			p.cur = append(p.cur, term...)
			continue
		}
		// End of line: blank lines produce no fields.
		if p.state == stateStartRecord {
			return pytypes.NewListFromItems(nil), nil
		}
		if p.state == stateStartField && !p.recordSeen && len(p.fields) == 0 && len(p.cur) == 0 {
			return pytypes.NewListFromItems(nil), nil
		}
		if p.state != stateQuoteInQuoted || len(p.cur) > 0 {
			if err := p.finishField(); err != nil {
				return nil, err
			}
		} else {
			if err := p.finishField(); err != nil {
				return nil, err
			}
		}
		return p.buildRecord()
	}
}

// dialectProperty returns the reader's dialect.
func readerDialectProperty(self pytypes.Object) (pytypes.Object, error) {
	return self.(*readerObj).dialect, nil
}

// lineNumProperty returns the reader's current line number.
func readerLineNumProperty(self pytypes.Object) (pytypes.Object, error) {
	return pytypes.Int(self.(*readerObj).lineNum), nil
}

// setupReaderType installs the reader properties.
func setupReaderType() {
	readerType.Dict.Set("dialect", &pytypes.Property{Fget: readerDialectProperty})
	readerType.Dict.Set("line_num", &pytypes.Property{Fget: readerLineNumProperty})
}
