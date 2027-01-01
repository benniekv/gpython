// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Tests for the _json encoder helpers and constructor validation.

package json

import (
	"math"
	"math/big"
	"strings"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

func jsonTestCallable(name string, fn func(args pytypes.Tuple) (pytypes.Object, error)) *pytypes.Method {
	return pytypes.MustNewMethod(name, func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		return fn(args)
	}, 0, "")
}

// testEncoder builds an Encoder with the given helpers.
func testEncoder(t *testing.T, indent pytypes.Object, defaultFn pytypes.Object, sortKeys, skipKeys, allowNan bool, markers pytypes.Object) *Encoder {
	t.Helper()
	encFn := pytypes.MustNewMethod("enc", func(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
		s, ok := args[0].(pytypes.String)
		if !ok {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "enc wants str")
		}
		return pytypes.String(encodeBasestringASCII(string(s))), nil
	}, 0, "")
	if defaultFn == nil {
		defaultFn = pytypes.None
	}
	if markers == nil {
		markers = pytypes.None
	}
	kw := pytypes.Tuple{
		markers, defaultFn, encFn, indent,
		pytypes.String(": "), pytypes.String(", "),
		pytypes.NewBool(sortKeys), pytypes.NewBool(skipKeys), pytypes.NewBool(allowNan),
	}
	obj, err := encoderNew(encoderType, kw, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("encoderNew: %v", err)
	}
	return obj.(*Encoder)
}

// encodeOne calls the encoder and returns its single chunk.
func encodeOne(t *testing.T, e *Encoder, obj pytypes.Object) (string, error) {
	t.Helper()
	res, err := e.M__call__(pytypes.Tuple{obj, pytypes.Int(0)}, pytypes.StringDict{})
	if err != nil {
		return "", err
	}
	return string(res.(pytypes.Tuple)[0].(pytypes.String)), nil
}

// TestEncoderValues checks encoding of every value kind and options.
func TestEncoderValues(t *testing.T) {
	e := testEncoder(t, pytypes.None, nil, false, false, true, nil)
	dict := pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "a", Value: pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1), pytypes.Float(2.5), pytypes.None, pytypes.True, pytypes.False, pytypes.String("x")})},
		pytypes.DictItem{Key: "b", Value: pytypes.Tuple{pytypes.Int(2)}},
	)
	got, err := encodeOne(t, e, dict)
	if err != nil {
		t.Fatalf("encode dict: %v", err)
	}
	want := `{"a": [1, 2.5, null, true, false, "x"], "b": [2]}`
	if got != want {
		t.Errorf("encode dict = %s, want %s", got, want)
	}
	for _, tc := range []struct {
		obj  pytypes.Object
		want string
	}{
		{pytypes.String("é"), `"\u00e9"`},
		{pytypes.Int(3), "3"},
		{(*pytypes.BigInt)(new(big.Int).Lsh(big.NewInt(1), 80)), "1208925819614629174706176"},
		{pytypes.Float(1.0), "1.0"},
		{pytypes.Float(math.Copysign(0, -1)), "-0.0"},
		{pytypes.Float(math.Inf(1)), "Infinity"},
		{pytypes.Float(math.Inf(-1)), "-Infinity"},
		{pytypes.Float(math.NaN()), "NaN"},
		{pytypes.NewListFromItems(nil), "[]"},
		{pytypes.NewStringDict(), "{}"},
	} {
		got, err := encodeOne(t, e, tc.obj)
		if err != nil {
			t.Errorf("encode %v: %v", tc.obj, err)
			continue
		}
		if got != tc.want {
			t.Errorf("encode %v = %s, want %s", tc.obj, got, tc.want)
		}
	}
	// Keys: bool, None, int, bigint, float and skipkeys/bad key.
	keyDict := pytypes.NewStringDict()
	_ = keyDict.SetObject(pytypes.True, pytypes.String("a"))
	_ = keyDict.SetObject(pytypes.None, pytypes.String("b"))
	_ = keyDict.SetObject(pytypes.Int(2), pytypes.String("c"))
	_ = keyDict.SetObject(pytypes.Float(2.5), pytypes.String("d"))
	got, err = encodeOne(t, e, keyDict)
	if err != nil {
		t.Fatalf("encode keys: %v", err)
	}
	if !strings.Contains(got, `"true": "a"`) || !strings.Contains(got, `"null": "b"`) ||
		!strings.Contains(got, `"2": "c"`) || !strings.Contains(got, `"2.5": "d"`) {
		t.Errorf("encode keys = %s", got)
	}
	badDict := pytypes.NewStringDict()
	_ = badDict.SetObject(pytypes.Tuple{}, pytypes.String("a"))
	if _, err := encodeOne(t, e, badDict); err == nil {
		t.Error("encode tuple key accepted")
	}
	skipEnc := testEncoder(t, pytypes.None, nil, false, true, true, nil)
	got, err = encodeOne(t, skipEnc, badDict)
	if err != nil || got != "{}" {
		t.Errorf("skipkeys encode = %s, %v", got, err)
	}
	// Default hook.
	defFn := jsonTestCallable("def", func(args pytypes.Tuple) (pytypes.Object, error) {
		return pytypes.String("D"), nil
	})
	defEnc := testEncoder(t, pytypes.None, defFn, false, false, true, nil)
	got, err = encodeOne(t, defEnc, pytypes.Int(1).Type())
	if err != nil || got != `"D"` {
		t.Errorf("default encode = %s, %v", got, err)
	}
	// None default calls None and raises.
	if _, err := encodeOne(t, e, pytypes.Int(1).Type()); err == nil ||
		!strings.Contains(jsonErrText(t, err), "not callable") {
		t.Errorf("None default error = %v", err)
	}
	// allow_nan false error.
	noNan := testEncoder(t, pytypes.None, nil, false, false, false, nil)
	if _, err := encodeOne(t, noNan, pytypes.Float(math.NaN())); err == nil ||
		jsonErrText(t, err) != "Out of range float values are not JSON compliant: nan" {
		t.Errorf("allow_nan error = %v", err)
	}
	// indent output.
	ind := testEncoder(t, pytypes.String("  "), nil, false, false, true, nil)
	got, err = encodeOne(t, ind, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "a", Value: pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1), pytypes.Int(2)})}))
	if err != nil {
		t.Fatalf("indent encode: %v", err)
	}
	if got != "{\n  \"a\": [\n    1, \n    2\n  ]\n}" {
		t.Errorf("indent encode = %q", got)
	}
	// Circular reference with markers dict.
	markers := pytypes.NewStringDict()
	list := pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1)})
	list.Append(list)
	circEnc := testEncoder(t, pytypes.None, nil, false, false, true, markers)
	if _, err := encodeOne(t, circEnc, list); err == nil ||
		jsonErrText(t, err) != "Circular reference detected" {
		t.Errorf("circular error = %v", err)
	}
	// Repeated non-circular list is allowed.
	rep := pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(1)})
	got, err = encodeOne(t, circEnc, pytypes.NewListFromItems([]pytypes.Object{rep, rep}))
	if err != nil || got != "[[1], [1]]" {
		t.Errorf("repeated list = %s, %v", got, err)
	}
	// sort_keys sorts and rejects mixed key types.
	sorted := testEncoder(t, pytypes.None, nil, true, false, true, nil)
	got, err = encodeOne(t, sorted, pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "b", Value: pytypes.Int(1)},
		pytypes.DictItem{Key: "a", Value: pytypes.Int(2)}))
	if err != nil || got != `{"a": 2, "b": 1}` {
		t.Errorf("sorted = %s, %v", got, err)
	}
	mixed := pytypes.NewStringDict()
	_ = mixed.SetObject(pytypes.Int(2), pytypes.String("a"))
	_ = mixed.SetObject(pytypes.String("1"), pytypes.String("b"))
	if _, err := encodeOne(t, sorted, mixed); err == nil ||
		!strings.Contains(jsonErrText(t, err), "not supported between instances") {
		t.Errorf("mixed sort error = %v", err)
	}
}

// TestEncoderConstructorAndCall checks argument validation and call errors.
func TestEncoderConstructorAndCall(t *testing.T) {
	if _, err := encoderNew(encoderType, pytypes.Tuple{}, pytypes.StringDict{}); err == nil ||
		!strings.Contains(jsonErrText(t, err), "missing required argument 'markers'") {
		t.Errorf("make_encoder() error = %v", err)
	}
	if _, err := encoderNew(encoderType, pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err == nil ||
		!strings.Contains(jsonErrText(t, err), "missing required argument 'default'") {
		t.Errorf("make_encoder(None) error = %v", err)
	}
	if _, err := encoderNew(encoderType, make(pytypes.Tuple, 10), pytypes.StringDict{}); err == nil {
		t.Error("make_encoder accepted 10 args")
	}
	if _, err := encoderNew(encoderType, pytypes.Tuple{pytypes.None, pytypes.None, pytypes.None, pytypes.None, pytypes.None, pytypes.None, pytypes.None, pytypes.None}, pytypes.StringDict{}); err == nil ||
		!strings.Contains(jsonErrText(t, err), "argument 5 must be str, not None") {
		t.Errorf("make_encoder 8 Nones error = %v", err)
	}
	if _, err := encoderNew(encoderType, pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil ||
		!strings.Contains(jsonErrText(t, err), "argument 1 must be dict or None") {
		t.Errorf("make_encoder bad markers error = %v", err)
	}
	e := testEncoder(t, pytypes.None, nil, false, false, true, nil)
	if _, err := e.M__call__(pytypes.Tuple{pytypes.Int(1)}, pytypes.StringDict{}); err == nil ||
		!strings.Contains(jsonErrText(t, err), "missing required argument '_current_indent_level'") {
		t.Errorf("call missing level error = %v", err)
	}
	if _, err := e.M__call__(pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("call missing obj accepted")
	}
	if _, err := e.M__call__(pytypes.Tuple{pytypes.Int(1), pytypes.Int(0), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("call 3 args accepted")
	}
	if _, err := e.M__call__(pytypes.Tuple{pytypes.Int(1)}, jkw("indent", pytypes.Int(0))); err == nil {
		t.Error("call unknown keyword accepted")
	}
	if _, err := e.M__call__(pytypes.Tuple{pytypes.Int(1), pytypes.String("x")}, pytypes.StringDict{}); err == nil {
		t.Error("call non-int level accepted")
	}
	if _, err := e.M__call__(pytypes.Tuple{pytypes.Int(1)}, jkw("_current_indent_level", pytypes.Int(0))); err != nil {
		t.Errorf("call level keyword: %v", err)
	}
}
