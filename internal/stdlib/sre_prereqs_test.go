// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Integration tests for the phase 54 prerequisites pulled forward with _sre:
// types.MappingProxyType, types.DynamicClassAttribute, the bytearray builtin
// and the id builtin, reached through a real interpreter context.

package stdlib_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/importbootstrap"
	"github.com/go-python/gpython/internal/pytypes"
	_ "github.com/go-python/gpython/internal/stdlib"
)

// TestSrePrerequisites checks types.MappingProxyType, types.DynamicClassAttribute,
// bytearray and id in a fresh context.
func TestSrePrerequisites(t *testing.T) {
	ctx := newLibProbeContext(t, sreProbeLibRoot(t))

	importOne := func(name string) pytypes.Object {
		t.Helper()
		obj, err := importbootstrap.ImportModuleLevelObject(ctx, name, pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
		if err != nil {
			t.Fatalf("import %s failed: %v", name, err)
		}
		return obj
	}

	typesMod := importOne("types")
	mpObj, err := pytypes.GetAttrString(typesMod, "MappingProxyType")
	if err != nil {
		t.Fatalf("types.MappingProxyType missing: %v", err)
	}
	if mpObj.Type() != pytypes.TypeType {
		t.Errorf("types.MappingProxyType type = %s, want a type", mpObj.Type().Name)
	}
	dca, err := pytypes.GetAttrString(typesMod, "DynamicClassAttribute")
	if err != nil {
		t.Fatalf("types.DynamicClassAttribute missing: %v", err)
	}
	if dca.Type() != pytypes.TypeType {
		t.Errorf("types.DynamicClassAttribute type = %s, want a class", dca.Type().Name)
	}
	proxy, err := pytypes.Call(mpObj, pytypes.Tuple{pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "a", Value: pytypes.Int(1)})}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("MappingProxyType({a: 1}) failed: %v", err)
	}
	if got := pytypes.DebugRepr(proxy); got != "mappingproxy({'a': 1})" {
		t.Errorf("mappingproxy repr = %q", got)
	}
	val, err := pytypes.GetItem(proxy, pytypes.String("a"))
	if err != nil || val != pytypes.Int(1) {
		t.Errorf("mappingproxy['a'] = %v, %v", val, err)
	}

	builtinsMod := importOne("builtins")
	baFn, err := pytypes.GetAttrString(builtinsMod, "bytearray")
	if err != nil {
		t.Fatalf("builtins.bytearray missing: %v", err)
	}
	ba, err := pytypes.Call(baFn, pytypes.Tuple{pytypes.Int(3)}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("bytearray(3) failed: %v", err)
	}
	if got := pytypes.DebugRepr(ba); got != "bytearray(b'\\x00\\x00\\x00')" {
		t.Errorf("bytearray(3) repr = %q", got)
	}
	idFn, err := pytypes.GetAttrString(builtinsMod, "id")
	if err != nil {
		t.Fatalf("builtins.id missing: %v", err)
	}
	id1, err := pytypes.Call(idFn, pytypes.Tuple{ba}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("id(bytearray) failed: %v", err)
	}
	id2, err := pytypes.Call(idFn, pytypes.Tuple{ba}, pytypes.NewStringDict())
	if err != nil || id1 != id2 {
		t.Errorf("id is not stable: %v, %v, %v", id1, id2, err)
	}
	if _, ok := id1.(pytypes.Int); !ok {
		t.Errorf("id returned %s, want int", id1.Type().Name)
	}
}

// TestSreModuleGoProvided imports _sre through the builtin importer.
func TestSreModuleGoProvided(t *testing.T) {
	ctx := newLibProbeContext(t, sreProbeLibRoot(t))
	obj, err := importbootstrap.ImportModuleLevelObject(ctx, "_sre", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
	if err != nil {
		t.Fatalf("import _sre failed: %v", err)
	}
	magic, err := pytypes.GetAttrString(obj, "MAGIC")
	if err != nil || magic != pytypes.Int(20230612) {
		t.Errorf("_sre.MAGIC = %v, %v", magic, err)
	}
	for _, name := range []string{"compile", "template", "getcodesize",
		"ascii_iscased", "unicode_iscased", "ascii_tolower", "unicode_tolower",
		"CODESIZE", "MAXREPEAT", "MAXGROUPS", "copyright"} {
		if _, err := pytypes.GetAttrString(obj, name); err != nil {
			t.Errorf("_sre.%s missing: %v", name, err)
		}
	}
	code, err := pytypes.GetAttrString(obj, "compile")
	if err != nil {
		t.Fatal(err)
	}
	codeList := &pytypes.List{Items: []pytypes.Object{pytypes.Int(1)}}
	pat, err := pytypes.Call(code, pytypes.Tuple{
		pytypes.String("x"), pytypes.Int(0), codeList, pytypes.Int(0),
		pytypes.NewStringDict(), pytypes.Tuple{},
	}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("_sre.compile failed: %v", err)
	}
	m, err := pytypes.GetAttrString(pat, "search")
	if err != nil {
		t.Fatal(err)
	}
	res, err := pytypes.Call(m, pytypes.Tuple{pytypes.String("x")}, pytypes.NewStringDict())
	if err != nil {
		t.Fatalf("Pattern.search failed: %v", err)
	}
	if res == pytypes.None {
		t.Fatal("Pattern.search returned None")
	}
	span, err := pytypes.GetAttrString(res, "span")
	if err != nil {
		t.Fatal(err)
	}
	got, err := pytypes.Call(span, pytypes.Tuple{}, pytypes.NewStringDict())
	if err != nil || pytypes.DebugRepr(got) != "(0, 0)" {
		t.Errorf("match.span() = %v, %v; want (0, 0)", got, err)
	}
}

// sreProbeLibRoot resolves the carried Lib directory from the test package.
func sreProbeLibRoot(t *testing.T) string {
	t.Helper()
	root, err := filepath.Abs(filepath.Join("..", "..", "Lib"))
	if err != nil {
		t.Fatalf("Abs(Lib) failed: %v", err)
	}
	if _, err := os.Stat(root); err != nil {
		t.Fatalf("carried Lib tree %s is missing: %v", root, err)
	}
	return root
}

// TestSreImportBlocker pins the measured reason `import re` still fails:
// after phase 56 made enum and the generalized dict keys work, Lib/re/_compiler.py
// reaches `b'1' * 255` and gpython's bytes type has no replication operator.
// Update when bytes multiplication lands.
func TestSreImportBlocker(t *testing.T) {
	ctx := newLibProbeContext(t, sreProbeLibRoot(t))
	_, err := importbootstrap.ImportModuleLevelObject(ctx, "re", pytypes.NewStringDict(), pytypes.NewStringDict(), nil, 0)
	if err == nil {
		t.Fatal("import re succeeded, update the phase 54 blocker note")
	}
	text := libProbeExceptionText(t, err)
	if !strings.Contains(text, "unsupported operand type(s) for *: 'bytes' and 'int'") {
		t.Errorf("import re error = %q, want the bytes replication blocker", text)
	}
}
