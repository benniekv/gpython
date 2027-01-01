// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The binascii module table, the exception types and the call argument
// helpers shared by the binascii functions.

package binascii

import (
	"github.com/go-python/gpython/internal/pytypes"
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

// The binascii exception types. Error is a ValueError subclass; Incomplete is
// an Exception subclass, matching CPython 3.15's binascii.Error and
// binascii.Incomplete.
var (
	binasciiError      = newErrorType(pytypes.ValueError, "Error", "binascii")
	binasciiIncomplete = newErrorType(pytypes.ExceptionType, "Incomplete", "binascii")
)

// The 3.15 alphabet constants, primary-encoded_bytes values.
var (
	base64Alphabet    = []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/")
	urlsafeAlphabet   = []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_")
	base32Alphabet    = []byte("ABCDEFGHIJKLMNOPQRSTUVWXYZ234567")
	base32HexAlphabet = []byte("0123456789ABCDEFGHIJKLMNOPQRSTUV")
	ascii85Alphabet   = []byte("!\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_`abcdefghijklmnopqrstu")
	base85Alphabet    = []byte("0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz!#$%&()*+-;<=>?@^_`{|}~")
	z85Alphabet       = []byte("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ.-:+=^!/*?&<>()[]{}@%$#")
	binhexAlphabet    = []byte("!\"#$%&'()*+,-012345689@ABCDEFGHIJKLMNPQRSTUVXYZ[`abcdefhijklmpqr")
	cryptAlphabet     = []byte("./0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz")
	uuAlphabet        = []byte(" !\"#$%&'()*+,-./0123456789:;<=>?@ABCDEFGHIJKLMNOPQRSTUVWXYZ[\\]^_")
)

// binasciiModule is the binascii ModuleImpl registered at package init.
var binasciiModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "binascii",
		Doc:  "Conversion between binary data and ASCII",
	},
	Globals: pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "Error", Value: binasciiError},
		pytypes.DictItem{Key: "Incomplete", Value: binasciiIncomplete},
		pytypes.DictItem{Key: "ASCII85_ALPHABET", Value: pytypes.Bytes(ascii85Alphabet)},
		pytypes.DictItem{Key: "BASE32_ALPHABET", Value: pytypes.Bytes(base32Alphabet)},
		pytypes.DictItem{Key: "BASE32HEX_ALPHABET", Value: pytypes.Bytes(base32HexAlphabet)},
		pytypes.DictItem{Key: "BASE64_ALPHABET", Value: pytypes.Bytes(base64Alphabet)},
		pytypes.DictItem{Key: "BASE85_ALPHABET", Value: pytypes.Bytes(base85Alphabet)},
		pytypes.DictItem{Key: "BINHEX_ALPHABET", Value: pytypes.Bytes(binhexAlphabet)},
		pytypes.DictItem{Key: "CRYPT_ALPHABET", Value: pytypes.Bytes(cryptAlphabet)},
		pytypes.DictItem{Key: "URLSAFE_BASE64_ALPHABET", Value: pytypes.Bytes(urlsafeAlphabet)},
		pytypes.DictItem{Key: "UU_ALPHABET", Value: pytypes.Bytes(uuAlphabet)},
		pytypes.DictItem{Key: "Z85_ALPHABET", Value: pytypes.Bytes(z85Alphabet)},
	),
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("a2b_ascii85", a2bAscii85Method, 0, "Decode Ascii85 data."),
		pytypes.MustNewMethod("b2a_ascii85", b2aAscii85Method, 0, "Ascii85-encode data."),
		pytypes.MustNewMethod("a2b_base32", a2bBase32Method, 0, "Decode a line of base32 data."),
		pytypes.MustNewMethod("b2a_base32", b2aBase32Method, 0, "Base32-code line of data."),
		pytypes.MustNewMethod("a2b_base64", a2bBase64Method, 0, "Decode a line of base64 data."),
		pytypes.MustNewMethod("b2a_base64", b2aBase64Method, 0, "Base64-code line of data."),
		pytypes.MustNewMethod("a2b_base85", a2bBase85Method, 0, "Decode a line of Base85 data."),
		pytypes.MustNewMethod("b2a_base85", b2aBase85Method, 0, "Base85-code line of data."),
		pytypes.MustNewMethod("a2b_hex", a2bHexMethod, 0, a2bHexDoc),
		pytypes.MustNewMethod("b2a_hex", b2aHexMethod, 0, b2aHexDoc),
		pytypes.MustNewMethod("a2b_qp", a2bQpMethod, 0, a2bQpDoc),
		pytypes.MustNewMethod("b2a_qp", b2aQpMethod, 0, b2aQpDoc),
		pytypes.MustNewMethod("a2b_uu", a2bUuMethod, 0, "Decode a line of uuencoded data."),
		pytypes.MustNewMethod("b2a_uu", b2aUuMethod, 0, "Uuencode line of data."),
		pytypes.MustNewMethod("crc32", crc32Method, 0, "Compute CRC-32 incrementally."),
		pytypes.MustNewMethod("crc_hqx", crcHqxMethod, 0, "Compute CRC-CCITT incrementally."),
		pytypes.MustNewMethod("hexlify", b2aHexMethod, 0, hexlifyDoc),
		pytypes.MustNewMethod("unhexlify", a2bHexMethod, 0, unhexlifyDoc),
	},
}

// init registers the binascii module.
func init() {
	for _, t := range []*pytypes.Type{binasciiError, binasciiIncomplete} {
		if err := t.Ready(); err != nil {
			panic(err)
		}
	}
	pytypes.RegisterModule(binasciiModule)
}

// parseArgs matches positional-only arguments and a fixed set of keyword
// arguments. posMax is the number of positional-only parameters; kwNames and
// kwDefaults describe the keyword-only parameters in order.
func parseArgs(fn string, args pytypes.Tuple, kwargs pytypes.StringDict, posMax int,
	kwNames []string, kwDefaults []pytypes.Object) ([]pytypes.Object, []pytypes.Object, error) {
	if len(args) > posMax {
		return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"%s() takes at most %d positional arguments (%d given)", fn, posMax, len(args))
	}
	kw := make([]pytypes.Object, len(kwDefaults))
	copy(kw, kwDefaults)
	for _, item := range kwargs.Items() {
		idx := -1
		for i, name := range kwNames {
			if name == item.Key {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"%s() got an unexpected keyword argument '%s'", fn, item.Key)
		}
		kw[idx] = item.Value
	}
	return []pytypes.Object(args), kw, nil
}

// boolArg converts a Python object to bool with MakeBool.
func boolArg(obj pytypes.Object) (bool, error) {
	res, err := pytypes.MakeBool(obj)
	if err != nil {
		return false, err
	}
	return res == pytypes.Object(pytypes.True), nil
}

// intArg converts an integer-like Python object to a Go int.
func intArg(obj pytypes.Object) (int, error) {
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
		"'%s' object cannot be interpreted as an integer", obj.Type().Name)
}

// wrapArg validates a wrapcol value, matching CPython's
// ValueError("Cannot convert negative int").
func wrapArg(obj pytypes.Object) (int, error) {
	n, err := intArg(obj)
	if err != nil {
		return 0, err
	}
	if n < 0 {
		return 0, pytypes.ExceptionNewf(pytypes.ValueError, "Cannot convert negative int")
	}
	return n, nil
}

// bytesArg extracts bytes from a bytes-like object. When acceptStr is true an
// ASCII str is also accepted, as CPython's decode functions do.
func bytesArg(obj pytypes.Object, acceptStr bool) ([]byte, error) {
	switch v := obj.(type) {
	case pytypes.Bytes:
		return []byte(v), nil
	case *pytypes.ByteArray:
		return append([]byte(nil), v.SreBuffer()...), nil
	case *pytypes.MemoryView:
		b, err := v.M__bytes__()
		if err != nil {
			return nil, err
		}
		return []byte(b.(pytypes.Bytes)), nil
	case pytypes.String:
		if acceptStr {
			for _, r := range string(v) {
				if r > 127 {
					return nil, pytypes.ExceptionNewf(pytypes.ValueError,
						"string argument should contain only ASCII characters")
				}
			}
			return []byte(string(v)), nil
		}
	}
	return nil, pytypes.ExceptionNewf(pytypes.TypeError,
		"a bytes-like object is required, not '%s'", obj.Type().Name)
}

// alphabetArg validates an alphabet bytes argument of the required length.
func alphabetArg(obj pytypes.Object, size int) ([]byte, error) {
	data, err := bytesArg(obj, false)
	if err != nil {
		return nil, err
	}
	if len(data) != size {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"alphabet must have length %d", size)
	}
	return data, nil
}

// ignoreSet builds the lookup table of characters ignored in decode input.
func ignoreSet(obj pytypes.Object) ([256]bool, error) {
	var set [256]bool
	if obj == nil {
		return set, nil
	}
	data, err := bytesArg(obj, false)
	if err != nil {
		return set, err
	}
	for _, c := range data {
		set[c] = true
	}
	return set, nil
}

// wrapLines inserts newlines into encoded every wrapchars characters,
// counting the prefix length already written on the first line. It does not
// add a trailing newline.
func wrapLines(encoded []byte, wrapcol int, prefixLen int) []byte {
	if wrapcol <= 0 {
		return encoded
	}
	var out []byte
	lineLen := prefixLen
	for _, c := range encoded {
		if lineLen >= wrapcol {
			out = append(out, '\n')
			lineLen = 0
		}
		out = append(out, c)
		lineLen++
	}
	return out
}

// wrapChunks inserts newlines between fixed-size encoded hunks so each line
// holds at least one hunk and at most wrapcol characters.
func wrapChunks(encoded []byte, hunk, wrapcol int) []byte {
	if wrapcol <= 0 {
		return encoded
	}
	perLine := wrapcol / hunk
	if perLine < 1 {
		perLine = 1
	}
	lineChars := perLine * hunk
	var out []byte
	lineLen := 0
	for i, c := range encoded {
		if i > 0 && lineLen >= lineChars {
			out = append(out, '\n')
			lineLen = 0
		}
		out = append(out, c)
		lineLen++
	}
	return out
}
