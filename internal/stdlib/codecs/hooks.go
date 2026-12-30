// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Registry hooks for str.encode and bytes.decode and the Go-native text
// encode/decode helpers shared with the _io accelerator.

package codecs

import "github.com/go-python/gpython/internal/pytypes"

// installCodecHooks wires the codec registry into pytypes' str.encode and
// bytes.decode methods.
func installCodecHooks() {
	pytypes.CodecEncodeHook = encodeWithRegistry
	pytypes.CodecDecodeHook = decodeWithRegistry
}

// encodeWithRegistry implements str.encode through the registry, applying
// CPython's _is_text_encoding check.
func encodeWithRegistry(ctx pytypes.Context, s pytypes.String, encoding, errors string) (pytypes.Object, error) {
	return runCodec(ctx, "encode", s, encoding, errors, true)
}

// decodeWithRegistry implements bytes.decode through the registry, applying
// CPython's _is_text_encoding check.
func decodeWithRegistry(ctx pytypes.Context, b pytypes.Bytes, encoding, errors string) (pytypes.Object, error) {
	return runCodec(ctx, "decode", b, encoding, errors, true)
}

// resolveNativeEncoding maps a codec name to one of the codecs the Go layer
// implements directly (utf-8, ascii, latin-1), accepting the CPython alias
// names for them.
func resolveNativeEncoding(encodingName string) (string, error) {
	norm := normalizeEncoding(transformEncodingName(encodingName))
	switch norm {
	case "utf_8", "utf8", "utf", "u8", "csutf8", "cp65001", "utf8_ucs2", "utf8_ucs4":
		return "utf-8", nil
	case "ascii", "646", "ansi_x3.4_1968", "ansi_x3_4_1968", "ansi_x3.4_1986",
		"cp367", "csascii", "ibm367", "iso646_us", "iso_646.irv_1991",
		"iso_ir_6", "us", "us_ascii":
		return "ascii", nil
	case "latin_1", "latin", "latin1", "l1", "iso8859", "iso8859_1", "iso_8859_1",
		"iso_8859_1_1987", "8859", "cp819", "ibm819", "csisolatin1", "iso_ir_100":
		return "latin-1", nil
	}
	return "", pytypes.ExceptionNewf(pytypes.LookupError, "unknown encoding: %s", encodingName)
}

// EncodeText encodes s for a text-mode file using the Go-native codecs.
// internal/stdlib/stdio calls it for the _io text layer, which has no
// interpreter Context to reach the Python codec registry.
func EncodeText(s pytypes.String, encodingName, errorsName string) ([]byte, error) {
	canon, err := resolveNativeEncoding(encodingName)
	if err != nil {
		return nil, err
	}
	switch canon {
	case "utf-8":
		return utf8Encode(nil, s, errorsName)
	case "ascii":
		return asciiEncode(nil, s, errorsName)
	default:
		return latin1Encode(nil, s, errorsName)
	}
}

// DecodeText decodes b for a text-mode file using the Go-native codecs.
func DecodeText(b []byte, encodingName, errorsName string) (pytypes.String, error) {
	canon, err := resolveNativeEncoding(encodingName)
	if err != nil {
		return "", err
	}
	switch canon {
	case "utf-8":
		out, _, err := utf8DecodeData(nil, b, errorsName, true)
		if err != nil {
			return "", err
		}
		return pytypes.String(out), nil
	case "ascii":
		out, err := asciiDecode(nil, b, errorsName)
		if err != nil {
			return "", err
		}
		return pytypes.String(out), nil
	default:
		return pytypes.String(latin1Decode(b)), nil
	}
}
