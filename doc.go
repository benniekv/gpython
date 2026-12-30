// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:generate go run ./cmd/genlibembed -o embed.go

// Package gpython exposes the carried CPython v3.15.2 standard library tree
// to Go programs that embed the gpython interpreter.
//
// LibFS is a read-only embed.FS holding the 789 files of Lib/ except the
// CPython test suite (Lib/test) and the carry manifest (Lib/MANIFEST.md); the
// generated pattern list lives in embed.go and is rebuilt by cmd/genlibembed.
// cmd/gpython mounts it at the virtual sys.path entry /lib/python3.15 with
// py.RegisterEmbeddedPath before creating a context, so pure-Python modules
// resolve inside the binary when no on-disk Lib/ tree is found. A host that
// wants the embedded tree can do the same with fs.Sub(LibFS, "Lib").
//
// This root package imports only embed. It must not be imported by py or
// internal/stdlib: every Go program embedding py stays free of the 15.5 MB
// library payload unless it explicitly imports this package.
package gpython
