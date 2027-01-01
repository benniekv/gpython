// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _csv Dialect type, its validation and the dialect parser.

package csv

import (
	"github.com/go-python/gpython/internal/pytypes"
)

// dialectDoc is CPython 3.15's Dialect.__doc__ first paragraph.
const dialectDoc = "CSV dialect\n\nThe Dialect type records CSV parsing and generation options."

// dialectType is the _csv.Dialect type.
var dialectType = pytypes.NewTypeInModule("Dialect", "_csv", dialectDoc)

// Dialect holds the settings of one CSV dialect.
type Dialect struct {
	delimiter        rune
	hasQuote         bool
	quotechar        rune
	hasEscape        bool
	escapechar       rune
	doublequote      bool
	skipinitialspace bool
	lineterminator   string
	quoting          int
	strict           bool
}

// Type returns the Dialect type.
func (d *Dialect) Type() *pytypes.Type { return dialectType }

// newDialect returns a copy of the default excel dialect.
func newDialect() *Dialect {
	return &Dialect{
		delimiter:        ',',
		hasQuote:         true,
		quotechar:        '"',
		doublequote:      true,
		skipinitialspace: false,
		lineterminator:   "\r\n",
		quoting:          quoteMinimal,
		strict:           false,
	}
}

// copyDialect returns a copy of d.
func copyDialect(d *Dialect) *Dialect {
	c := *d
	return &c
}

// charAttr validates a unicode-character string attribute.
func charAttr(name string, obj pytypes.Object, allowNone bool) (rune, bool, error) {
	if obj == nil || obj == pytypes.None {
		if allowNone {
			return 0, false, nil
		}
		return 0, false, pytypes.ExceptionNewf(pytypes.TypeError,
			"\"%s\" must be a string, not NoneType", name)
	}
	s, ok := obj.(pytypes.String)
	if !ok {
		if allowNone {
			return 0, false, pytypes.ExceptionNewf(pytypes.TypeError,
				"\"%s\" must be a unicode character or None, not %s", name, obj.Type().Name)
		}
		return 0, false, pytypes.ExceptionNewf(pytypes.TypeError,
			"\"%s\" must be a string, not %s", name, obj.Type().Name)
	}
	runes := []rune(string(s))
	if len(runes) != 1 {
		if allowNone {
			return 0, false, pytypes.ExceptionNewf(pytypes.TypeError,
				"\"%s\" must be a unicode character or None, not a string of length %d", name, len(runes))
		}
		return 0, false, pytypes.ExceptionNewf(pytypes.TypeError,
			"\"%s\" must be a unicode character, not a string of length %d", name, len(runes))
	}
	return runes[0], true, nil
}

// intAttr validates an integer dialect attribute.
func intAttr(name string, obj pytypes.Object) (int, error) {
	switch v := obj.(type) {
	case pytypes.Int:
		return int(v), nil
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case *pytypes.BigInt:
		return v.GoInt()
	}
	if _, ok := obj.(pytypes.I__index__); ok {
		return pytypes.IndexInt(obj)
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError,
		"\"%s\" must be an integer, not %s", name, obj.Type().Name)
}

// setDelimiter validates and sets the delimiter attribute.
func (d *Dialect) setDelimiter(obj pytypes.Object) error {
	r, _, err := charAttr("delimiter", obj, false)
	if err != nil {
		return err
	}
	d.delimiter = r
	return nil
}

// setQuotechar validates and sets the quotechar attribute.
func (d *Dialect) setQuotechar(obj pytypes.Object) error {
	r, has, err := charAttr("quotechar", obj, true)
	if err != nil {
		return err
	}
	d.quotechar = r
	d.hasQuote = has
	return nil
}

// setEscapechar validates and sets the escapechar attribute.
func (d *Dialect) setEscapechar(obj pytypes.Object) error {
	r, has, err := charAttr("escapechar", obj, true)
	if err != nil {
		return err
	}
	d.escapechar = r
	d.hasEscape = has
	return nil
}

// setLineterminator validates and sets the lineterminator attribute.
func (d *Dialect) setLineterminator(obj pytypes.Object) error {
	s, ok := obj.(pytypes.String)
	if !ok {
		return pytypes.ExceptionNewf(pytypes.TypeError,
			"\"lineterminator\" must be a string, not %s", obj.Type().Name)
	}
	d.lineterminator = string(s)
	return nil
}

// setQuoting validates and sets the quoting attribute.
func (d *Dialect) setQuoting(obj pytypes.Object) error {
	n, err := intAttr("quoting", obj)
	if err != nil {
		return err
	}
	if n < quoteMinimal || n > quoteNotNull {
		return pytypes.ExceptionNewf(pytypes.TypeError, "bad \"quoting\" value")
	}
	d.quoting = n
	return nil
}

// setBoolAttr validates and sets a boolean dialect attribute.
func setBoolAttr(obj pytypes.Object) (bool, error) {
	res, err := pytypes.MakeBool(obj)
	if err != nil {
		return false, err
	}
	return res == pytypes.Object(pytypes.True), nil
}

// attrByName reads one dialect attribute from an arbitrary object, returning
// def when the object has no such attribute.
func attrByName(obj pytypes.Object, name string, def pytypes.Object) pytypes.Object {
	attr, err := pytypes.GetAttrString(obj, name)
	if err != nil {
		return def
	}
	return attr
}

// applyAttr sets one dialect attribute from its Python value.
func (d *Dialect) applyAttr(name string, obj pytypes.Object) error {
	switch name {
	case "delimiter":
		return d.setDelimiter(obj)
	case "quotechar":
		return d.setQuotechar(obj)
	case "escapechar":
		return d.setEscapechar(obj)
	case "lineterminator":
		return d.setLineterminator(obj)
	case "quoting":
		return d.setQuoting(obj)
	case "doublequote":
		v, err := setBoolAttr(obj)
		if err != nil {
			return err
		}
		d.doublequote = v
	case "skipinitialspace":
		v, err := setBoolAttr(obj)
		if err != nil {
			return err
		}
		d.skipinitialspace = v
	case "strict":
		v, err := setBoolAttr(obj)
		if err != nil {
			return err
		}
		d.strict = v
	}
	return nil
}

// dialectNames are the eight dialect attribute names.
var dialectNames = []string{
	"delimiter", "quotechar", "escapechar", "doublequote",
	"skipinitialspace", "lineterminator", "quoting", "strict",
}

// loadDialect reads a dialect object or class into a new Dialect.
func loadDialect(obj pytypes.Object) (*Dialect, error) {
	if obj == nil || obj == pytypes.None {
		return newDialect(), nil
	}
	if d, ok := obj.(*Dialect); ok {
		return copyDialect(d), nil
	}
	out := newDialect()
	for _, name := range dialectNames {
		var def pytypes.Object
		switch name {
		case "delimiter":
			def = pytypes.String(",")
		case "quotechar":
			def = pytypes.String("\"")
		case "escapechar":
			def = pytypes.None
		case "lineterminator":
			def = pytypes.String("\r\n")
		case "quoting":
			def = pytypes.Int(quoteMinimal)
		default:
			def = pytypes.False
		}
		val := attrByName(obj, name, def)
		if err := out.applyAttr(name, val); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// fmtparamNames is the set of per-call dialect overrides.
var fmtparamNames = map[string]bool{
	"delimiter": true, "quotechar": true, "escapechar": true,
	"doublequote": true, "skipinitialspace": true, "lineterminator": true,
	"quoting": true, "strict": true,
}

// dialectFromCall builds the dialect for a reader/writer call from its
// dialect argument and fmtparams keyword overrides.
func dialectFromCall(registry pytypes.StringDict, dialectObj pytypes.Object, fmt map[string]pytypes.Object) (*Dialect, error) {
	var base *Dialect
	if dialectObj == nil {
		base = newDialect()
	} else if s, ok := dialectObj.(pytypes.String); ok {
		name := string(s)
		v, found := registry.Get(name)
		if !found {
			return nil, pytypes.ExceptionNewf(csvError, "unknown dialect")
		}
		existing, ok := v.(*Dialect)
		if !ok {
			return nil, pytypes.ExceptionNewf(csvError, "unknown dialect")
		}
		base = copyDialect(existing)
	} else {
		loaded, err := loadDialect(dialectObj)
		if err != nil {
			return nil, err
		}
		base = loaded
	}
	for name, val := range fmt {
		if err := base.applyAttr(name, val); err != nil {
			return nil, err
		}
	}
	return base, nil
}

// dialectNew implements _csv.Dialect([dialect]).
func dialectNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Dialect() takes no keyword arguments")
	}
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"Dialect() takes at most 1 argument (%d given)", len(args))
	}
	if len(args) == 0 {
		return newDialect(), nil
	}
	return loadDialect(args[0])
}

// dialectProperty returns a read-only Dialect attribute property.
func dialectProperty(name string, get func(*Dialect) pytypes.Object) *pytypes.Property {
	return &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return get(self.(*Dialect)), nil
		},
		Fset: func(self, value pytypes.Object) error {
			return pytypes.ExceptionNewf(pytypes.AttributeError,
				"attribute '%s' of '_csv.Dialect' objects is not writable", name)
		},
	}
}

// setupDialectType installs the Dialect properties.
func setupDialectType() {
	dialectType.New = dialectNew
	props := []struct {
		name string
		get  func(*Dialect) pytypes.Object
	}{
		{"delimiter", func(d *Dialect) pytypes.Object { return pytypes.String(string(d.delimiter)) }},
		{"quotechar", func(d *Dialect) pytypes.Object {
			if !d.hasQuote {
				return pytypes.None
			}
			return pytypes.String(string(d.quotechar))
		}},
		{"escapechar", func(d *Dialect) pytypes.Object {
			if !d.hasEscape {
				return pytypes.None
			}
			return pytypes.String(string(d.escapechar))
		}},
		{"doublequote", func(d *Dialect) pytypes.Object { return pytypes.NewBool(d.doublequote) }},
		{"skipinitialspace", func(d *Dialect) pytypes.Object { return pytypes.NewBool(d.skipinitialspace) }},
		{"lineterminator", func(d *Dialect) pytypes.Object { return pytypes.String(d.lineterminator) }},
		{"quoting", func(d *Dialect) pytypes.Object { return pytypes.Int(d.quoting) }},
		{"strict", func(d *Dialect) pytypes.Object { return pytypes.NewBool(d.strict) }},
	}
	for _, p := range props {
		dialectType.Dict.Set(p.name, dialectProperty(p.name, p.get))
	}
}
