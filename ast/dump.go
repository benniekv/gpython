// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package ast

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
)

func dumpItem(v interface{}) string {
	if v == nil {
		return "None"
	}
	switch x := v.(type) {
	case pytypes.String:
		return fmt.Sprintf("'%s'", string(x))
	case pytypes.Bytes:
		return fmt.Sprintf("b'%s'", string(x))
	case string:
		// Interpolation.Str is a Go string; CPython's ast.dump shows the
		// expression source text as a quoted string.
		return fmt.Sprintf("'%s'", x)
	case Identifier:
		if x == "" {
			return "None"
		}
		return fmt.Sprintf("'%s'", string(x))
	case *Keyword:
		return dump(x, "keyword")
	case *WithItem:
		return dump(x, "withitem")
	case *Arguments:
		if x == nil {
			return "None"
		}
		return dump(x, "arguments")
	case *Arg:
		if x == nil {
			return "None"
		}
		return dump(x, "arg")
	case ModBase:
	case StmtBase:
	case ExprBase:
	case SliceBase:
	case Pos:
	case *Alias:
		return dump(v, "alias")
	case *MatchCase:
		return dump(v, "match_case")
	case Ast:
		return Dump(x)
	case pytypes.I__str__:
		str, err := x.M__str__()
		if err != nil {
			panic(err)
		}
		return string(str.(pytypes.String))
	case Comprehension:
		return dump(v, "comprehension")
	}
	return fmt.Sprintf("%v", v)
}

// Dump ast as a string with name
func dump(ast interface{}, name string) string {
	astValue := reflect.Indirect(reflect.ValueOf(ast))
	astType := astValue.Type()
	args := make([]string, 0)
	for i := 0; i < astType.NumField(); i++ {
		fieldType := astType.Field(i)
		fieldValue := astValue.Field(i)
		fname := strings.ToLower(fieldType.Name)
		switch fname {
		case "stmtbase", "exprbase", "modbase", "slicebase", "patternbase", "typeparambase", "pos":
			continue
		case "exprtype":
			fname = "type"
		case "contextexpr":
			fname = "context_expr"
		case "optionalvars":
			fname = "optional_vars"
		case "kwdefaults":
			fname = "kw_defaults"
		case "formatspec":
			fname = "format_spec"
		case "decoratorlist":
			fname = "decorator_list"
		case "kwdattrs":
			fname = "kwd_attrs"
		case "kwdpatterns":
			fname = "kwd_patterns"
		case "isasync":
			fname = "is_async"
		case "islazy":
			fname = "is_lazy"
		case "defaultvalue":
			fname = "default_value"
		case "typeparams":
			fname = "type_params"
		}
		// Omitting an empty posonlyargs keeps the CPython 3.4 grammar
		// golden data, whose arguments nodes predate PEP 570, byte-for-byte
		// unchanged; CPython 3.15's ast.dump(show_empty=False) also omits it.
		if fname == "posonlyargs" && (fieldValue.Kind() == reflect.Slice && fieldValue.Len() == 0) {
			continue
		}
		// Omit is_async=0 so the CPython 3.4 comprehension golden data stays
		// byte-for-byte unchanged; CPython 3.15's ast.dump includes
		// is_async=0 (documented deviation, like posonlyargs).
		if fname == "is_async" && fieldValue.Kind() == reflect.Int && fieldValue.Int() == 0 {
			continue
		}
		// Omit is_lazy=0 so the CPython 3.4 grammar golden data for plain
		// imports stays byte-for-byte unchanged; CPython 3.15's ast.dump
		// includes is_lazy=0 (documented deviation, like is_async).
		if fname == "is_lazy" && fieldValue.Kind() == reflect.Int && fieldValue.Int() == 0 {
			continue
		}
		// Omit an empty type_params so the CPython 3.4 grammar golden data
		// for functions and classes without PEP 695 type parameters stays
		// byte-for-byte unchanged; CPython 3.15's ast.dump(show_empty=False)
		// also omits it.
		if fname == "type_params" && fieldValue.Kind() == reflect.Slice && fieldValue.Len() == 0 {
			continue
		}
		if fieldValue.Kind() == reflect.Slice && fieldValue.Type().Elem().Kind() != reflect.Uint8 {
			strs := make([]string, fieldValue.Len())
			for i := 0; i < fieldValue.Len(); i++ {
				element := fieldValue.Index(i)
				if element.CanInterface() {
					v := element.Interface()
					strs[i] = dumpItem(v)
				}
			}
			args = append(args, fmt.Sprintf("%s=[%s]", fname, strings.Join(strs, ", ")))
		} else if fieldValue.CanInterface() {
			v := fieldValue.Interface()
			args = append(args, fmt.Sprintf("%s=%s", fname, dumpItem(v)))
		}
	}
	return fmt.Sprintf("%s(%s)", name, strings.Join(args, ", "))
}

// Dump an Ast node as a string
func Dump(ast Ast) string {
	if ast == nil {
		return "<nil>"
	}
	name := ast.Type().Name
	switch name {
	case "ExprStmt":
		name = "Expr"
	}
	return dump(ast, name)
}
