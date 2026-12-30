// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Platform constants exposed by the sys module (byteorder, maxunicode,
// platform) that carried Python modules such as Lib/codecs.py read at import.

package sys

import (
	"encoding/binary"
	"runtime"
)

// nativeByteOrder is sys.byteorder for the host architecture.
var nativeByteOrder = func() string {
	if binary.NativeEndian.Uint16([]byte{1, 0}) == 1 {
		return "little"
	}
	return "big"
}()

// platformName returns CPython's sys.platform spelling for GOOS.
func platformName() string {
	switch runtime.GOOS {
	case "windows":
		return "win32"
	case "android":
		return "android"
	case "ios":
		return "ios"
	}
	return runtime.GOOS
}
