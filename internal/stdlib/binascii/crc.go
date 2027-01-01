// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// CRC-32 and CRC-CCITT (Hqx) checksums.

package binascii

import (
	"hash/crc32"

	"github.com/go-python/gpython/internal/pytypes"
)

// crcHqxTable is the CRC-CCITT (0x1021) lookup table.
var crcHqxTable = func() [256]uint16 {
	var table [256]uint16
	for i := 0; i < 256; i++ {
		crc := uint16(i) << 8
		for j := 0; j < 8; j++ {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
		table[i] = crc
	}
	return table
}()

// crcHqx computes the CRC-CCITT checksum of data starting from crc.
func crcHqx(data []byte, crc uint16) uint16 {
	for _, b := range data {
		crc = crc<<8 ^ crcHqxTable[byte(crc>>8)^b]
	}
	return crc
}

// crc32Method implements binascii.crc32(data, crc=0, /).
func crc32Method(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"crc32() takes no keyword arguments")
	}
	if len(args) < 1 || len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"crc32() takes 1 to 2 positional arguments (%d given)", len(args))
	}
	data, err := bytesArg(args[0], false)
	if err != nil {
		return nil, err
	}
	var crc uint32
	if len(args) == 2 {
		n, err := intArg(args[1])
		if err != nil {
			return nil, err
		}
		crc = uint32(n)
	}
	crc = crc32.Update(crc, crc32.IEEETable, data)
	return pytypes.Int(crc), nil
}

// crcHqxMethod implements binascii.crc_hqx(data, crc, /).
func crcHqxMethod(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"crc_hqx() takes no keyword arguments")
	}
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"crc_hqx() takes exactly 2 positional arguments (%d given)", len(args))
	}
	data, err := bytesArg(args[0], false)
	if err != nil {
		return nil, err
	}
	n, err := intArg(args[1])
	if err != nil {
		return nil, err
	}
	return pytypes.Int(crcHqx(data, uint16(n))), nil
}
