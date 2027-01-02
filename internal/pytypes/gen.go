// Copyright 2018 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build ignore
// +build ignore

package main

import (
	"log"
	"os"
	"os/exec"
	"text/template"
)

const filename = "arithmetic.go"
const compareFilename = "arithmetic_compare.go"

type Ops []struct {
	Name                string
	Title               string
	Operator            string
	TwoReturnParameters bool
	Unary               bool
	Binary              bool
	Ternary             bool
	NoInplace           bool
	Reversed            string
	Conversion          string
	FailReturn          string
}

type Data struct {
	UnaryOps      Ops
	BinaryOps     Ops
	ComparisonOps Ops
}

var data = Data{
	UnaryOps: Ops{
		{Name: "neg", Title: "Neg", Operator: "-", Unary: true},
		{Name: "pos", Title: "Pos", Operator: "+", Unary: true},
		{Name: "abs", Title: "Abs", Operator: "abs", Unary: true},
		{Name: "invert", Title: "Invert", Operator: "~", Unary: true},
		{Name: "complex", Title: "MakeComplex", Operator: "complex", Unary: true, Conversion: "Complex"},
		{Name: "int", Title: "MakeInt", Operator: "int", Unary: true, Conversion: "Int"},
		{Name: "float", Title: "MakeFloat", Operator: "float", Unary: true, Conversion: "Float"},
	},
	BinaryOps: Ops{
		{Name: "add", Title: "Add", Operator: "+", Binary: true},
		{Name: "sub", Title: "Sub", Operator: "-", Binary: true},
		{Name: "mul", Title: "Mul", Operator: "*", Binary: true},
		{Name: "matmul", Title: "MatMul", Operator: "@", Binary: true},
		{Name: "truediv", Title: "TrueDiv", Operator: "/", Binary: true},
		{Name: "floordiv", Title: "FloorDiv", Operator: "//", Binary: true},
		{Name: "mod", Title: "Mod", Operator: "%%", Binary: true},
		{Name: "divmod", Title: "DivMod", Operator: "divmod", Binary: true, TwoReturnParameters: true, NoInplace: true},
		{Name: "lshift", Title: "Lshift", Operator: "<<", Binary: true},
		{Name: "rshift", Title: "Rshift", Operator: ">>", Binary: true},
		{Name: "and", Title: "And", Operator: "&", Binary: true},
		{Name: "xor", Title: "Xor", Operator: "^", Binary: true},
		{Name: "or", Title: "Or", Operator: "|", Binary: true},
		{Name: "pow", Title: "Pow", Operator: "** or pow()", Ternary: true},
	},
	ComparisonOps: Ops{
		{Name: "gt", Title: "Gt", Operator: ">", Reversed: "lt"},
		{Name: "ge", Title: "Ge", Operator: ">=", Reversed: "le"},
		{Name: "lt", Title: "Lt", Operator: "<", Reversed: "gt"},
		{Name: "le", Title: "Le", Operator: "<=", Reversed: "ge"},
		{Name: "eq", Title: "Eq", Operator: "==", Reversed: "eq", FailReturn: "False"},
		{Name: "ne", Title: "Ne", Operator: "!=", Reversed: "ne", FailReturn: "True"},
	},
}

func main() {
	writeFile(program, filename)
	writeFile(compareProgram, compareFilename)
}

// writeFile executes a template into name, gofmt-formats it, and exits on
// failure. The comparison functions live in their own generated file so that
// each generated output stays smaller.
func writeFile(tmpl, name string) {
	t := template.Must(template.New(name).Parse(tmpl))
	out, err := os.Create(name)
	if err != nil {
		log.Fatalf("Failed to open %q: %v", name, err)
	}
	if err := t.Execute(out, data); err != nil {
		log.Fatal(err)
	}
	err = out.Close()
	if err != nil {
		log.Fatalf("Failed to close %q: %v", name, err)
	}
	err = exec.Command("go", "fmt", name).Run()
	if err != nil {
		log.Fatalf("Failed to gofmt %q: %v", name, err)
	}
}

var program = `// Automatically generated - DO NOT EDIT
// Regenerate with: go generate

// Arithmetic operations

package pytypes

{{ range .UnaryOps }}
// {{.Title}} the python Object returning an Object
//
// Will raise TypeError if {{.Title}} can't be run on this object
func {{.Title}}(a Object) (Object, error) {
{{ if .Conversion }}
	if _, ok := a.({{.Conversion}}); ok {
		return a, nil
	}
{{end}}
	if A, ok := a.(I__{{.Name}}__); ok {
		res, err := A.M__{{.Name}}__()
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	}

	if res, ok, err := callTypeUnary(a, "__{{.Name}}__"); ok {
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	}

	return nil, ExceptionNewf(TypeError, "unsupported operand type(s) for {{.Operator}}: '%s'", a.Type().Name)
}
{{ end }}

{{ range .BinaryOps }}
// {{.Title}} {{ if .Binary }}two{{ end }}{{ if .Ternary }}three{{ end }} python objects together returning an Object
{{ if .Ternary}}//
// If c != None then it won't attempt to call __r{{.Name}}__
{{ end }}//
// Will raise TypeError if can't be {{.Name}} can't be run on these objects
func {{.Title}}(a, b {{ if .Ternary }}, c{{ end }} Object) (Object {{ if .TwoReturnParameters}}, Object{{ end }}, error) {
	// Try using a to {{.Name}}
	if A, ok := a.(I__{{.Name}}__); ok {
		res {{ if .TwoReturnParameters}}, res2{{ end }}, err := A.M__{{.Name}}__(b {{ if .Ternary }}, c{{ end }})
		if err != nil {
			return nil {{ if .TwoReturnParameters }}, nil{{ end }}, err
		}
		if res != NotImplemented {
			return res {{ if .TwoReturnParameters }}, res2{{ end }}, nil
		}
	}
{{ if and (not .TwoReturnParameters) (not .Ternary) }}
	if res, ok, err := callTypeBinary(a, "__{{.Name}}__", b); ok {
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	}
{{ end }}
{{ if .TwoReturnParameters }}
	if p, q, ok, err := pyClassDivMod(a, b); err != nil {
		return nil, nil, err
	} else if ok {
		return p, q, nil
	}
{{ end }}
{{ if .Ternary }}
	if res, ok, err := pyClassPow(a, b, c); err != nil {
		return nil, err
	} else if ok {
		return res, nil
	}
{{ end }}
	// Now using b to r{{.Name}} if different in type to a
	if {{ if .Ternary }} c == None && {{ end }} a.Type() != b.Type() {
		if B, ok := b.(I__r{{.Name}}__); ok {
			res {{ if .TwoReturnParameters}}, res2 {{ end }}, err := B.M__r{{.Name}}__(a)
			if err != nil {
				return nil {{ if .TwoReturnParameters }}, nil{{ end }}, err
			}
			if res != NotImplemented {
				return res{{ if .TwoReturnParameters}}, res2{{ end }}, nil
			}
		}
{{ if and (not .TwoReturnParameters) (not .Ternary) }}
		if res, ok, err := callTypeBinary(b, "__r{{.Name}}__", a); ok {
			if err != nil {
				return nil, err
			}
			if res != NotImplemented {
				return res, nil
			}
		}
{{ end }}
{{ if .TwoReturnParameters }}
		if p, q, ok, err := pyClassRDivMod(a, b); err != nil {
			return nil, nil, err
		} else if ok {
			return p, q, nil
		}
{{ end }}
{{ if .Ternary }}
		if res, ok, err := pyClassRPow(a, b); err != nil {
			return nil, err
		} else if ok {
			return res, nil
		}
{{ end }}
	}
	return nil{{ if .TwoReturnParameters}}, nil{{ end }}, ExceptionNewf(TypeError, "unsupported operand type(s) for {{.Operator}}: '%s' and '%s'", {{ if eq .Name "or" }}a.Type().DisplayName(), b.Type().DisplayName(){{ else }}a.Type().Name, b.Type().Name{{ end }})
}

{{ if not .NoInplace }}
// Inplace {{.Name}}
func I{{.Title}}(a, b {{ if .Ternary }}, c{{ end }} Object) (Object, error) {
	if A, ok := a.(I__i{{.Name}}__); ok {
		res, err := A.M__i{{.Name}}__(b {{ if .Ternary }}, c{{ end }})
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	}
{{ if and (not .TwoReturnParameters) (not .Ternary) }}
	if res, ok, err := callTypeBinary(a, "__i{{.Name}}__", b); ok {
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	}
{{ end }}
	return {{.Title}}(a, b {{ if .Ternary }}, c{{ end }})
}
{{end}}
{{end}}
`

var compareProgram = `// Automatically generated - DO NOT EDIT
// Regenerate with: go generate

// Comparison operations

package pytypes

{{ range .ComparisonOps }}
// {{.Title}} two python objects returning a boolean result
//
// Will raise TypeError if {{.Title}} can't be run on this object
func {{.Title}}(a Object, b Object) (Object, error) {
	// Try using a to {{.Name}}
	if A, ok := a.(I__{{.Name}}__); ok {
		res, err := A.M__{{.Name}}__(b)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	}
	if res, ok, err := callTypeBinary(a, "__{{.Name}}__", b); ok {
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	}

	// Try using b to {{.Reversed}} with reversed parameters
	if B, ok := b.(I__{{.Reversed}}__); ok {
		res, err := B.M__{{.Reversed}}__(a)
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	}
	if res, ok, err := callTypeBinary(b, "__{{.Reversed}}__", a); ok {
		if err != nil {
			return nil, err
		}
		if res != NotImplemented {
			return res, nil
		}
	}

{{ if .FailReturn }}
{{ if eq .Name "eq" }}
	// SMOKE-FIX: regenerating arithmetic.go lost the hand-added sentinel
	// identity fallback, failing TestSentinelUnion and sentinel.py with
	// TypeError: "unsupported operand type(s) for ==".
	if res, ok := sentinelIdentityCompare(a, b, false); ok {
		return res, nil
	}
{{ end }}
{{ if eq .Name "ne" }}
	// SMOKE-FIX: sentinel inequality fallback restored with Eq above.
	if res, ok := sentinelIdentityCompare(a, b, true); ok {
		return res, nil
	}
{{ end }}
if a.Type() != b.Type() {
	return {{ .FailReturn }}, nil
}
{{ if eq .Name "eq" }}
	return NewBool(objectIdentical(a, b)), nil
{{ end }}
{{ if eq .Name "ne" }}
	return NewBool(!objectIdentical(a, b)), nil
{{ end }}
{{ else }}
	return nil, ExceptionNewf(TypeError, "unsupported operand type(s) for {{.Operator}}: '%s' and '%s'", a.Type().Name, b.Type().Name)
{{ end }}
}
{{ end }}
`
