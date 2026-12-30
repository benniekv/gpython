// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Unit tests for the phase 53 pytypes additions: bytes protocol, the codec
// hooks and fallbacks, object.__class__, tuple subclasses and the Unicode
// error argument model.

package pytypes

import (
	"errors"
	"strings"
	"testing"
)

// hookContext is a Context that fails every compile/import request.
type hookContext struct {
	store *ModuleStore
}

func (f *hookContext) ResolveAndCompile(string, CompileOpts) (CompileOut, error) {
	return CompileOut{}, errors.New("hookContext")
}
func (f *hookContext) ModuleInit(*ModuleImpl) (*Module, error) {
	return nil, errors.New("hookContext")
}
func (f *hookContext) RunCode(*Code, StringDict, StringDict, Tuple) (Object, error) {
	return nil, errors.New("hookContext")
}
func (f *hookContext) GetModule(string) (*Module, error) { return nil, errors.New("hookContext") }
func (f *hookContext) Store() *ModuleStore {
	if f.store == nil {
		f.store = NewModuleStore()
	}
	return f.store
}
func (f *hookContext) Close() error { return nil }
func (f *hookContext) Done() <-chan struct{} {
	ch := make(chan struct{})
	close(ch)
	return ch
}

func TestBytesProtocol(t *testing.T) {
	b := Bytes("abcd")
	if n, err := b.M__len__(); err != nil || n != Object(Int(4)) {
		t.Errorf("M__len__ = %v, %v", n, err)
	}
	if v, err := b.M__getitem__(Int(1)); err != nil || v != Object(Int('b')) {
		t.Errorf("index 1 = %v, %v", v, err)
	}
	if v, err := b.M__getitem__(Int(-1)); err != nil || v != Object(Int('d')) {
		t.Errorf("index -1 = %v, %v", v, err)
	}
	if v, err := b.M__getitem__(&Slice{Start: Int(1), Stop: Int(3), Step: None}); err != nil || string(v.(Bytes)) != "bc" {
		t.Errorf("slice 1:3 = %v, %v", v, err)
	}
	if v, err := b.M__getitem__(&Slice{Start: Int(0), Stop: Int(4), Step: Int(2)}); err != nil || string(v.(Bytes)) != "ac" {
		t.Errorf("slice step = %v, %v", v, err)
	}
	if v, err := b.M__getitem__(&Slice{Start: None, Stop: None, Step: Int(-1)}); err != nil || string(v.(Bytes)) != "dcba" {
		t.Errorf("reverse slice = %v, %v", v, err)
	}
	if _, err := b.M__getitem__(String("x")); err == nil {
		t.Error("string index succeeded")
	}
	if _, err := b.M__getitem__(Int(9)); err == nil {
		t.Error("out of range index succeeded")
	}
	if _, err := b.M__getitem__(&Slice{Start: None, Stop: None, Step: Int(0)}); err == nil {
		t.Error("step 0 succeeded")
	}
	if v, err := GetItem(b, Int(0)); err != nil || v != Object(Int('a')) {
		t.Errorf("GetItem = %v, %v", v, err)
	}
	if v, err := GetItem(b, &Slice{Start: Int(2), Stop: None, Step: None}); err != nil || string(v.(Bytes)) != "cd" {
		t.Errorf("GetItem slice = %v, %v", v, err)
	}
}

func TestBytesDecodeFallback(t *testing.T) {
	cases := []struct {
		data    Bytes
		enc     Object
		errs    Object
		want    String
		wantErr string
	}{
		{Bytes("h\xc3\xa9"), nil, nil, "hé", ""},
		{Bytes("h\xc3\xa9"), String("utf-8"), String("strict"), "hé", ""},
		{Bytes("\xe9"), String("latin-1"), nil, "é", ""},
		{Bytes("\xe9"), String("iso-8859-1"), nil, "é", ""},
		{Bytes("a\xff"), String("ascii"), String("replace"), "a\ufffd", ""},
		{Bytes("a\xff"), String("ascii"), String("ignore"), "a", ""},
		{Bytes("a\xff"), nil, nil, "", "invalid start byte"},
		{Bytes("a\xc3"), nil, nil, "", "unexpected end of data"},
		{Bytes("\xe0\x80\x80"), nil, String("ignore"), "", ""},
		{Bytes("\xed\xa0\x80"), nil, String("replace"), "\ufffd\ufffd\ufffd", ""},
		{Bytes("\xf0\x9fA"), nil, String("replace"), "\ufffdA", ""},
		{Bytes("a\xff"), String("bogus"), nil, "", "unknown encoding"},
		{Bytes("ok"), String("ascii"), String("bogus"), "ok", ""},
		{Bytes("\xff"), String("ascii"), String("bogus"), "", "unknown error handler"},
	}
	for _, tc := range cases {
		args := Tuple{}
		if tc.enc != nil {
			args = append(args, tc.enc)
		}
		if tc.errs != nil {
			if tc.enc == nil {
				args = append(args, String("utf-8"))
			}
			args = append(args, tc.errs)
		}
		got, err := Bytes(tc.data).Decode(args, StringDict{})
		if tc.wantErr == "" {
			if err != nil || got != Object(tc.want) {
				t.Errorf("Decode(%q, enc=%v, errs=%v) = %v, %v; want %q", tc.data, tc.enc, tc.errs, got, err, tc.want)
			}
			continue
		}
		if err == nil {
			t.Errorf("Decode(%q, %v, %v) succeeded", tc.data, tc.enc, tc.errs)
			continue
		}
		exc, ok := err.(*Exception)
		if !ok || !strings.Contains(exc.Error(), tc.wantErr) {
			t.Errorf("Decode error = %v, want %q", err, tc.wantErr)
		}
	}
	if _, err := Bytes("x").Decode(Tuple{Int(1)}, StringDict{}); err == nil {
		t.Error("Decode(int encoding) succeeded")
	}
	if _, err := Bytes("x").Decode(Tuple{String("ascii"), Int(1)}, StringDict{}); err == nil {
		t.Error("Decode(int errors) succeeded")
	}
	// kwargs form
	if got, err := Bytes("h\xc3\xa9").Decode(nil, NewStringDictFromItems(
		DictItem{Key: "encoding", Value: String("utf-8")}, DictItem{Key: "errors", Value: String("strict")})); err != nil || got != Object(String("hé")) {
		t.Errorf("Decode kwargs = %v, %v", got, err)
	}
}

func TestStringEncodeFallback(t *testing.T) {
	cases := []struct {
		s       String
		enc     Object
		errs    Object
		want    string
		wantErr string
	}{
		{"hé", nil, nil, "h\xc3\xa9", ""},
		{"aé€", String("ascii"), String("strict"), "", "can't encode characters in position 1-2"},
		{"é", String("ascii"), String("strict"), "", "ordinal not in range(128)"},
		{"aé€", String("ascii"), String("replace"), "a??", ""},
		{"aé€", String("ascii"), String("ignore"), "a", ""},
		{"é€", String("latin-1"), String("replace"), "\xe9?", ""},
		{"é€", String("latin-1"), String("strict"), "", "ordinal not in range(256)"},
		{"x", String("bogus"), nil, "", "unknown encoding"},
		{"x", String("ascii"), String("bogus"), "", "unknown error handler"},
	}
	for _, tc := range cases {
		args := Tuple{}
		if tc.enc != nil {
			args = append(args, tc.enc)
		}
		if tc.errs != nil {
			args = append(args, tc.errs)
		}
		got, err := tc.s.Encode(args, StringDict{})
		if tc.wantErr == "" {
			if err != nil || string(got.(Bytes)) != tc.want {
				t.Errorf("Encode(%q, %v, %v) = %v, %v; want %q", tc.s, tc.enc, tc.errs, got, err, tc.want)
			}
			continue
		}
		if err == nil {
			t.Errorf("Encode(%q, %v, %v) succeeded", tc.s, tc.enc, tc.errs)
			continue
		}
		exc, ok := err.(*Exception)
		if !ok || !strings.Contains(exc.Error(), tc.wantErr) {
			t.Errorf("Encode error = %v, want %q", err, tc.wantErr)
		}
	}
	if _, err := String("x").Encode(Tuple{Int(1)}, StringDict{}); err == nil {
		t.Error("Encode(int encoding) succeeded")
	}
}

func TestCodecHooksAndMethods(t *testing.T) {
	if codecArgTypeName(None) != "None" || codecArgTypeName(Int(1)) != "int" {
		t.Error("codecArgTypeName wrong")
	}
	if _, _, err := parseCodecArgs("encode", Tuple{None}, StringDict{}); err == nil || !strings.Contains(err.Error(), "not None") {
		t.Errorf("parseCodecArgs(None) = %v", err)
	}
	if _, _, err := parseCodecArgs("decode", Tuple{String("utf-8"), Bytes("x")}, StringDict{}); err == nil || !strings.Contains(err.Error(), "not bytes") {
		t.Errorf("parseCodecArgs(errors bytes) = %v", err)
	}
	enc, errs, err := parseCodecArgs("encode", nil, NewStringDictFromItems(
		DictItem{Key: "encoding", Value: String("ascii")}, DictItem{Key: "errors", Value: String("ignore")}))
	if err != nil || enc != "ascii" || errs != "ignore" {
		t.Errorf("parseCodecArgs kwargs = %q, %q, %v", enc, errs, err)
	}
	if got, err := StringEncodeWithContext(nil, "é", Tuple{String("ascii")}, StringDict{}); err == nil || got != nil {
		t.Errorf("StringEncodeWithContext(nil) = %v, %v", got, err)
	}
	if got, err := BytesDecodeWithContext(nil, Bytes("\xff"), Tuple{String("ascii")}, StringDict{}); err == nil || got != nil {
		t.Errorf("BytesDecodeWithContext(nil) = %v, %v", got, err)
	}
	// Install temporary hooks and check routing and bound/unbound dispatch.
	oldEnc, oldDec := CodecEncodeHook, CodecDecodeHook
	defer func() { CodecEncodeHook, CodecDecodeHook = oldEnc, oldDec }()
	called := ""
	CodecEncodeHook = func(ctx Context, s String, encoding, errors string) (Object, error) {
		called = "enc:" + string(s) + ":" + encoding + ":" + errors
		return Bytes("!"), nil
	}
	CodecDecodeHook = func(ctx Context, b Bytes, encoding, errors string) (Object, error) {
		called = "dec:" + string(b) + ":" + encoding + ":" + errors
		return String("?"), nil
	}
	ctx := &hookContext{}
	if got, err := StringEncodeWithContext(ctx, "a", Tuple{String("x"), String("y")}, StringDict{}); err != nil || string(got.(Bytes)) != "!" {
		t.Errorf("StringEncodeWithContext hook = %v, %v", got, err)
	}
	if called != "enc:a:x:y" {
		t.Errorf("encode hook called = %q", called)
	}
	if got, err := BytesDecodeWithContext(ctx, Bytes("b"), Tuple{String("x"), String("y")}, StringDict{}); err != nil || got != Object(String("?")) {
		t.Errorf("BytesDecodeWithContext hook = %v, %v", got, err)
	}
	if called != "dec:b:x:y" {
		t.Errorf("decode hook called = %q", called)
	}
	if got, err := codecEncodeMethod(ctx, String("s"), Tuple{String("e"), String("r")}, StringDict{}); err != nil || string(got.(Bytes)) != "!" || called != "enc:s:e:r" {
		t.Errorf("codecEncodeMethod bound = %v, %v, %q", got, err, called)
	}
	if got, err := codecEncodeMethod(ctx, Int(1), Tuple{String("u"), String("e"), String("r")}, StringDict{}); err != nil || string(got.(Bytes)) != "!" || called != "enc:u:e:r" {
		t.Errorf("codecEncodeMethod unbound = %v, %v, %q", got, err, called)
	}
	if _, err := codecEncodeMethod(ctx, Int(1), Tuple{}, StringDict{}); err == nil || !strings.Contains(err.Error(), "descriptor 'encode'") {
		t.Errorf("codecEncodeMethod wrong self = %v", err)
	}
	if _, err := codecEncodeMethod(ctx, Int(1), Tuple{Int(2)}, StringDict{}); err == nil {
		t.Error("codecEncodeMethod unbound non-str succeeded")
	}
	if got, err := codecDecodeMethod(ctx, Bytes("d"), Tuple{String("e"), String("r")}, StringDict{}); err != nil || got != Object(String("?")) || called != "dec:d:e:r" {
		t.Errorf("codecDecodeMethod bound = %v, %v, %q", got, err, called)
	}
	if got, err := codecDecodeMethod(ctx, Int(1), Tuple{Bytes("u"), String("e"), String("r")}, StringDict{}); err != nil || got != Object(String("?")) || called != "dec:u:e:r" {
		t.Errorf("codecDecodeMethod unbound = %v, %v, %q", got, err, called)
	}
	if _, err := codecDecodeMethod(ctx, Int(1), Tuple{}, StringDict{}); err == nil || !strings.Contains(err.Error(), "descriptor 'decode'") {
		t.Errorf("codecDecodeMethod wrong self = %v", err)
	}
	if _, err := codecDecodeMethod(ctx, Int(1), Tuple{Int(2)}, StringDict{}); err == nil {
		t.Error("codecDecodeMethod unbound non-bytes succeeded")
	}
}

func TestClassAttribute(t *testing.T) {
	propObj, ok := ObjectType.Dict.Get("__class__")
	if !ok {
		t.Fatal("object.__class__ missing")
	}
	prop := propObj.(*Property)
	if got, err := prop.Fget(Int(1)); err != nil || got != Object(IntType) {
		t.Errorf("Fget(Int) = %v, %v", got, err)
	}
	if _, err := prop.Fget(nil); err != nil {
		t.Errorf("Fget(nil) = %v", err)
	}
	if err := prop.Fset(Int(1), StringType); err == nil || !strings.Contains(err.Error(), "only supported for mutable types") {
		t.Errorf("Fset = %v", err)
	}
	if err := prop.Fdel(Int(1)); err == nil || !strings.Contains(err.Error(), "can't delete") {
		t.Errorf("Fdel = %v", err)
	}
	if got, err := GetAttrString(Int(1), "__class__"); err != nil || got != Object(IntType) {
		t.Errorf("GetAttrString __class__ = %v, %v", got, err)
	}
}

func TestTupleSubclassSupport(t *testing.T) {
	if _, err := objectNewMethod(nil, nil, StringDict{}); err == nil {
		t.Error("objectNewMethod missing cls succeeded")
	}
	if _, err := objectNewMethod(nil, Tuple{Int(1)}, StringDict{}); err == nil {
		t.Error("objectNewMethod non-type succeeded")
	}
	if _, err := objectNewMethod(nil, Tuple{ObjectType, Int(1)}, StringDict{}); err == nil {
		t.Error("objectNewMethod object params succeeded")
	}
	if o, err := objectNewMethod(nil, Tuple{ObjectType}, StringDict{}); err != nil || o == nil {
		t.Errorf("objectNewMethod object = %v, %v", o, err)
	}
	if _, err := tupleNewMethod(nil, nil, StringDict{}); err == nil {
		t.Error("tupleNewMethod missing cls succeeded")
	}
	if _, err := tupleNewMethod(nil, Tuple{Int(1)}, StringDict{}); err == nil {
		t.Error("tupleNewMethod non-type succeeded")
	}
	if got, err := tupleNewMethod(nil, Tuple{TupleType, Tuple{Int(1)}}, StringDict{}); err != nil || got == nil {
		t.Errorf("tupleNewMethod plain = %v, %v", got, err)
	}
	if got, err := tupleNewMethod(nil, Tuple{TupleType}, StringDict{}); err != nil || len(got.(Tuple)) != 0 {
		t.Errorf("tupleNewMethod empty = %v, %v", got, err)
	}
	if _, err := tupleNewImpl(TupleType, nil, NewStringDictFromItems(DictItem{Key: "x", Value: Int(1)})); err == nil {
		t.Error("tupleNewImpl kwargs succeeded")
	}
	if _, err := tupleNewImpl(TupleType, Tuple{Tuple{}, Tuple{}}, StringDict{}); err == nil {
		t.Error("tupleNewImpl too many args succeeded")
	}
	if _, err := tupleNewImpl(IntType, nil, StringDict{}); err == nil {
		t.Error("tupleNewImpl non-subtype succeeded")
	}
	if _, err := tupleNewImpl(TupleType, Tuple{Int(1)}, StringDict{}); err == nil {
		t.Error("tupleNewImpl non-iterable succeeded")
	}

	inst := TupleType.Alloc()
	inst.TupleVal = Tuple{Int(1), String("x")}
	if items, ok := tupleInstanceItems(inst); !ok || len(items) != 2 {
		t.Errorf("tupleInstanceItems(inst) = %v, %v", items, ok)
	}
	if _, ok := tupleInstanceItems(Int(1)); ok {
		t.Error("tupleInstanceItems(int) true")
	}
	if o, err := tupleDunderLen(inst, nil); err != nil || o != Object(Int(2)) {
		t.Errorf("tupleDunderLen = %v, %v", o, err)
	}
	if o, err := tupleDunderLen(Tuple{Int(1)}, nil); err != nil || o != Object(Int(1)) {
		t.Errorf("tupleDunderLen tuple = %v, %v", o, err)
	}
	if _, err := tupleDunderLen(TupleType, nil); err == nil {
		t.Error("tupleDunderLen(class) succeeded")
	}
	if _, err := tupleDunderLen(Int(1), nil); err == nil {
		t.Error("tupleDunderLen(int) succeeded")
	}
	if _, err := tupleDunderLen(Tuple{Int(1)}, Tuple{Int(1)}); err == nil {
		t.Error("tupleDunderLen extra args succeeded")
	}
	if o, err := tupleDunderGetitem(inst, Tuple{Int(1)}); err != nil || o != Object(String("x")) {
		t.Errorf("tupleDunderGetitem = %v, %v", o, err)
	}
	if o, err := tupleDunderGetitem(Int(1), Tuple{Tuple{Int(9)}, Int(0)}); err != nil || o != Object(Int(9)) {
		t.Errorf("tupleDunderGetitem unbound = %v, %v", o, err)
	}
	if _, err := tupleDunderGetitem(inst, nil); err == nil {
		t.Error("tupleDunderGetitem no key succeeded")
	}
	if _, err := tupleDunderGetitem(Int(1), nil); err == nil {
		t.Error("tupleDunderGetitem unbound missing succeeded")
	}
	if _, err := tupleDunderGetitem(Int(1), Tuple{Int(2)}); err == nil {
		t.Error("tupleDunderGetitem wrong receiver succeeded")
	}
	if it, err := tupleDunderIter(inst, nil); err != nil || it == nil {
		t.Errorf("tupleDunderIter = %v, %v", it, err)
	}
	if _, err := tupleDunderIter(inst, Tuple{Int(1)}); err == nil {
		t.Error("tupleDunderIter extra args succeeded")
	}
	if o, err := tupleDunderRepr(inst, nil); err != nil || o != Object(String("(1, 'x')")) {
		t.Errorf("tupleDunderRepr = %v, %v", o, err)
	}
	if o, err := tupleDunderRepr(TupleType, nil); err != nil || !strings.HasPrefix(string(o.(String)), "<class '") {
		t.Errorf("tupleDunderRepr(class) = %v, %v", o, err)
	}
	if _, err := tupleDunderRepr(inst, Tuple{Int(1)}); err == nil {
		t.Error("tupleDunderRepr extra args succeeded")
	}
	if _, err := tupleDunderIter(TupleType, nil); err == nil {
		t.Error("tupleDunderIter(class) succeeded")
	}
	if _, ok := tupleClassReceiver(Int(1), nil); ok {
		t.Error("tupleClassReceiver(int) true")
	}
	if t2, ok := tupleClassReceiver(Int(1), Tuple{TupleType}); !ok || t2 != TupleType {
		t.Errorf("tupleClassReceiver(unbound class) = %v, %v", t2, ok)
	}
	if got, err := callDunderNew(&StaticMethod{Callable: MustNewMethod("f", func(self Object, args Tuple, kwargs StringDict) (Object, error) { return args[0], nil }, 0, "")}, TupleType, Tuple{}, StringDict{}); err != nil || got != Object(TupleType) {
		t.Errorf("callDunderNew StaticMethod = %v, %v", got, err)
	}
	if got, err := callDunderNew(&ClassMethod{Callable: MustNewMethod("f", func(self Object, args Tuple, kwargs StringDict) (Object, error) { return args[0], nil }, 0, "")}, TupleType, Tuple{}, StringDict{}); err != nil || got != Object(TupleType) {
		t.Errorf("callDunderNew ClassMethod = %v, %v", got, err)
	}
}

func TestUnicodeErrorArgumentModel(t *testing.T) {
	e := NewUnicodeEncodeError("ascii", "aé€", 1, 3, "bad")
	if got := e.Error(); !strings.Contains(got, "can't encode characters in position 1-2: bad") {
		t.Errorf("multi encode Error = %q", got)
	}
	single := NewUnicodeEncodeError("ascii", "aé", 1, 2, "bad")
	if got := single.Error(); !strings.Contains(got, `can't encode character '\xe9' in position 1`) {
		t.Errorf("single encode Error = %q", got)
	}
	if got, err := GetAttrString(e, "start"); err != nil || got != Object(Int(1)) {
		t.Errorf("start attr = %v, %v", got, err)
	}
	if _, err := SetAttrString(e, "start", Int(0)); err != nil {
		t.Errorf("SetAttr start: %v", err)
	}
	if _, err := GetAttrString(&Exception{Base: UnicodeEncodeError, Args: Tuple{String("ascii")}}, "start"); err == nil {
		t.Error("missing args start succeeded")
	}
	d := NewUnicodeDecodeError("ascii", Bytes("a\xff"), 1, 2, "bad")
	if got := d.Error(); !strings.Contains(got, "can't decode byte 0xff in position 1: bad") {
		t.Errorf("single decode Error = %q", got)
	}
	d2 := NewUnicodeDecodeError("ascii", Bytes("\xff\xfe"), 0, 2, "bad")
	if got := d2.Error(); !strings.Contains(got, "can't decode bytes in position 0-1: bad") {
		t.Errorf("multi decode Error = %q", got)
	}
	tr := exceptionNew(UnicodeTranslateError, Tuple{String("aé"), Int(1), Int(2), String("bad")})
	if got := tr.Error(); !strings.Contains(got, "can't translate character '\\xe9' in position 1: bad") {
		t.Errorf("translate Error = %q", got)
	}
	tr2 := exceptionNew(UnicodeTranslateError, Tuple{String("aé"), Int(0), Int(2), String("bad")})
	if got := tr2.Error(); !strings.Contains(got, "can't translate characters in position 0-1: bad") {
		t.Errorf("translate multi Error = %q", got)
	}
	if _, ok := unicodeErrorText(&Exception{Base: ValueError}); ok {
		t.Error("unicodeErrorText(ValueError) ok")
	}
	if _, ok := unicodeErrorText(&Exception{Base: UnicodeEncodeError, Args: Tuple{String("x")}}); ok {
		t.Error("unicodeErrorText(bad args) ok")
	}
	if _, ok := unicodeErrorText(&Exception{Base: UnicodeDecodeError, Args: Tuple{String("x")}}); ok {
		t.Error("unicodeErrorText(bad decode args) ok")
	}
	if _, ok := unicodeErrorText(&Exception{Base: UnicodeTranslateError, Args: Tuple{String("x")}}); ok {
		t.Error("unicodeErrorText(bad translate args) ok")
	}
	if idx, ok := unicodeErrorIndex(Int(3)); !ok || idx != 3 {
		t.Errorf("unicodeErrorIndex(int) = %d, %v", idx, ok)
	}
	if _, ok := unicodeErrorIndex(String("x")); ok {
		t.Error("unicodeErrorIndex(str) ok")
	}
	if idx, ok := unicodeErrorIndex(Int(-1)); !ok || idx != -1 {
		t.Errorf("unicodeErrorIndex(-1) = %d, %v", idx, ok)
	}
	// A non-tuple args list is rejected by the argument model.
	if _, ok := unicodeErrorText(&Exception{Base: UnicodeEncodeError, Args: String("x")}); ok {
		t.Error("unicodeErrorText(non-tuple) ok")
	}
}
