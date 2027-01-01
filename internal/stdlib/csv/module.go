// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The _csv module table, constants, dialect registry and module functions.

package csv

import (
	"sync"

	"github.com/go-python/gpython/internal/pytypes"
)

// The csv quoting modes, matching CPython 3.15's _csv constants.
const (
	quoteMinimal    = 0
	quoteAll        = 1
	quoteNonnumeric = 2
	quoteNone       = 3
	quoteStrings    = 4
	quoteNotNull    = 5
)

// newErrorType creates a module exception type with CPython's __name__ and
// __module__.
func newErrorType(base *pytypes.Type, name, module string) *pytypes.Type {
	t := base.NewTypeFlags(name, "", nil, nil, 0)
	t.Base = base
	t.Module = module
	if err := t.Ready(); err != nil {
		panic(err)
	}
	return t
}

// csvError is _csv.Error, a subclass of Exception.
var csvError = newErrorType(pytypes.ExceptionType, "Error", "_csv")

// readerType and writerType are the non-instantiable _csv.reader and
// _csv.writer types.
var (
	readerType = pytypes.NewTypeInModule("reader", "_csv",
		"CSV reader\n\nReader objects are responsible for reading and parsing\n'rows' from the CSV file.")
	writerType = pytypes.NewTypeInModule("writer", "_csv",
		"CSV writer\n\nWriter objects are responsible for generating tabular data\nin CSV format from sequence input.")
)

// fieldSizeLimit is the process-wide _csv.field_size_limit value.
var (
	fieldLimitMu   sync.Mutex
	fieldSizeLimit = 131072
)

// csvModule is the _csv ModuleImpl registered at package init.
var csvModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_csv",
		Doc:  "CSV parsing and writing.",
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "Dialect", Value: dialectType},
		pytypes.DictItem{Key: "Error", Value: csvError},
		pytypes.DictItem{Key: "Reader", Value: readerType},
		pytypes.DictItem{Key: "Writer", Value: writerType},
		pytypes.DictItem{Key: "QUOTE_MINIMAL", Value: pytypes.Int(quoteMinimal)},
		pytypes.DictItem{Key: "QUOTE_ALL", Value: pytypes.Int(quoteAll)},
		pytypes.DictItem{Key: "QUOTE_NONNUMERIC", Value: pytypes.Int(quoteNonnumeric)},
		pytypes.DictItem{Key: "QUOTE_NONE", Value: pytypes.Int(quoteNone)},
		pytypes.DictItem{Key: "QUOTE_STRINGS", Value: pytypes.Int(quoteStrings)},
		pytypes.DictItem{Key: "QUOTE_NOTNULL", Value: pytypes.Int(quoteNotNull)},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("reader", csvReaderMethod, 0,
			"Return a reader object that will process lines from the given iterable."),
		pytypes.MustNewMethod("writer", csvWriterMethod, 0,
			"Return a writer object that will write user data on the given file object."),
		pytypes.MustNewMethod("register_dialect", csvRegisterDialectMethod, 0,
			"Create a mapping from a string name to a CVS dialect."),
		pytypes.MustNewMethod("unregister_dialect", csvUnregisterDialectMethod, 0,
			"Create a mapping from a string name to a CVS dialect."),
		pytypes.MustNewMethod("get_dialect", csvGetDialectMethod, 0,
			"Return the dialect instance associated with name."),
		pytypes.MustNewMethod("list_dialects", csvListDialectsMethod, 0,
			"Return a list of all known dialect names."),
		pytypes.MustNewMethod("field_size_limit", csvFieldSizeLimitMethod, 0,
			"Sets an upper limit on parsed fields."),
	},
	// _dialects is created per module instance by the module body so two
	// contexts do not share one registry.
	CodeSrc: "_dialects = {}\n",
}

// init sets up the types and registers the _csv module.
func init() {
	readerType.New = nonCreatableType("_csv.reader")
	writerType.New = nonCreatableType("_csv.writer")
	setupDialectType()
	setupReaderType()
	setupWriterType()
	for _, t := range []*pytypes.Type{dialectType, readerType, writerType, csvError} {
		if err := t.Ready(); err != nil {
			panic(err)
		}
	}
	pytypes.RegisterModule(csvModule)
}

// nonCreatableType returns a constructor that raises CPython 3.15's
// "cannot create '_csv.reader' instances" TypeError.
func nonCreatableType(name string) pytypes.NewFunc {
	return func(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"cannot create '%s' instances", name)
	}
}

// registryOf returns the module instance's _dialects dict.
func registryOf(self pytypes.Object) (pytypes.StringDict, error) {
	if m, ok := self.(*pytypes.Module); ok {
		if v, ok := m.Globals.Get("_dialects"); ok {
			if d, ok := v.(pytypes.StringDict); ok {
				return d, nil
			}
		}
		d := pytypes.NewStringDict()
		m.Globals.Set("_dialects", d)
		return d, nil
	}
	return pytypes.NewStringDict(), nil
}

// dialectNameArg extracts a dialect name string argument.
func dialectNameArg(obj pytypes.Object) (string, error) {
	s, ok := obj.(pytypes.String)
	if !ok {
		return "", pytypes.ExceptionNewf(pytypes.TypeError, "dialect name must be a string")
	}
	return string(s), nil
}

// splitDialectCall parses the shared (firstarg, dialect, fmtparams) shape of
// reader and writer calls.
func splitDialectCall(fn string, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, pytypes.Object, map[string]pytypes.Object, error) {
	if len(args) == 0 {
		return nil, nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s expected at least 1 argument, got 0", fn)
	}
	if len(args) > 2 {
		return nil, nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s expected at most 2 arguments, got %d", fn, len(args))
	}
	first := args[0]
	var dialectObj pytypes.Object
	if len(args) == 2 {
		dialectObj = args[1]
	}
	fmt := map[string]pytypes.Object{}
	for _, item := range kwargs.Items() {
		if item.Key == "dialect" {
			if dialectObj != nil {
				return nil, nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"%s got multiple values for argument 'dialect'", fn)
			}
			dialectObj = item.Value
			continue
		}
		if !fmtparamNames[item.Key] {
			return nil, nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"this function got an unexpected keyword argument '%s'", item.Key)
		}
		fmt[item.Key] = item.Value
	}
	return first, dialectObj, fmt, nil
}

// csvReaderMethod implements _csv.reader(iterable, dialect='excel', **fmtparams).
func csvReaderMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	iterable, dialectObj, fmt, err := splitDialectCall("reader", args, kwargs)
	if err != nil {
		return nil, err
	}
	reg, err := registryOf(self)
	if err != nil {
		return nil, err
	}
	dialect, err := dialectFromCall(reg, dialectObj, fmt)
	if err != nil {
		return nil, err
	}
	return newReader(iterable, dialect), nil
}

// csvWriterMethod implements _csv.writer(fileobj, dialect='excel', **fmtparams).
func csvWriterMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	fileobj, dialectObj, fmt, err := splitDialectCall("writer", args, kwargs)
	if err != nil {
		return nil, err
	}
	writeFn, gerr := pytypes.GetAttrString(fileobj, "write")
	if gerr != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"argument 1 must have a \"write\" method")
	}
	reg, err := registryOf(self)
	if err != nil {
		return nil, err
	}
	dialect, err := dialectFromCall(reg, dialectObj, fmt)
	if err != nil {
		return nil, err
	}
	return newWriter(fileobj, writeFn, dialect), nil
}

// csvRegisterDialectMethod implements _csv.register_dialect(name, dialect?, **fmtparams).
func csvRegisterDialectMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"register_dialect expected at least 1 argument, got %d", len(args))
	}
	name, err := dialectNameArg(args[0])
	if err != nil {
		return nil, err
	}
	var dialectObj pytypes.Object
	if len(args) == 2 {
		dialectObj = args[1]
	}
	fmt := map[string]pytypes.Object{}
	for _, item := range kwargs.Items() {
		if item.Key == "dialect" {
			if dialectObj != nil {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"register_dialect got multiple values for argument 'dialect'")
			}
			dialectObj = item.Value
			continue
		}
		if !fmtparamNames[item.Key] {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"this function got an unexpected keyword argument '%s'", item.Key)
		}
		fmt[item.Key] = item.Value
	}
	reg, err := registryOf(self)
	if err != nil {
		return nil, err
	}
	dialect, err := dialectFromCall(reg, dialectObj, fmt)
	if err != nil {
		return nil, err
	}
	reg.Set(name, dialect)
	return pytypes.None, nil
}

// csvUnregisterDialectMethod implements _csv.unregister_dialect(name).
func csvUnregisterDialectMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unregister_dialect expected 1 argument, got %d", len(args))
	}
	name, err := dialectNameArg(args[0])
	if err != nil {
		return nil, err
	}
	reg, err := registryOf(self)
	if err != nil {
		return nil, err
	}
	if !reg.Delete(name) {
		return nil, pytypes.ExceptionNewf(csvError, "unknown dialect")
	}
	return pytypes.None, nil
}

// csvGetDialectMethod implements _csv.get_dialect(name).
func csvGetDialectMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"get_dialect expected 1 argument, got %d", len(args))
	}
	name, err := dialectNameArg(args[0])
	if err != nil {
		return nil, err
	}
	reg, err := registryOf(self)
	if err != nil {
		return nil, err
	}
	v, found := reg.Get(name)
	if !found {
		return nil, pytypes.ExceptionNewf(csvError, "unknown dialect")
	}
	d, ok := v.(*Dialect)
	if !ok {
		return nil, pytypes.ExceptionNewf(csvError, "unknown dialect")
	}
	return copyDialect(d), nil
}

// csvListDialectsMethod implements _csv.list_dialects().
func csvListDialectsMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"list_dialects expected no arguments, got %d", len(args))
	}
	reg, err := registryOf(self)
	if err != nil {
		return nil, err
	}
	items := []pytypes.Object{}
	for _, pair := range reg.ObjectItems() {
		items = append(items, pair.Key)
	}
	return pytypes.NewListFromItems(items), nil
}

// csvFieldSizeLimitMethod implements _csv.field_size_limit([limit]).
func csvFieldSizeLimitMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"field_size_limit() takes no keyword arguments")
	}
	if len(args) > 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"field_size_limit() takes at most 1 argument (%d given)", len(args))
	}
	fieldLimitMu.Lock()
	old := fieldSizeLimit
	if len(args) == 1 {
		var n int
		switch v := args[0].(type) {
		case pytypes.Int:
			n = int(v)
		case pytypes.Bool:
			if v {
				n = 1
			}
		case *pytypes.BigInt:
			var err error
			n, err = v.GoInt()
			if err != nil {
				fieldLimitMu.Unlock()
				return nil, pytypes.ExceptionNewf(pytypes.TypeError, "limit must be an integer")
			}
		default:
			fieldLimitMu.Unlock()
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "limit must be an integer")
		}
		fieldSizeLimit = n
	}
	fieldLimitMu.Unlock()
	return pytypes.Int(old), nil
}

// currentFieldSizeLimit returns the current field limit.
func currentFieldSizeLimit() int {
	fieldLimitMu.Lock()
	defer fieldLimitMu.Unlock()
	return fieldSizeLimit
}
