// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package pwd implements CPython 3.15's pwd accelerator module.
//
// The module reads the user database from /etc/passwd and exposes
// struct_passwd, getpwuid, getpwnam and getpwall, matching Modules/pwdmodule.c.
package pwd

import (
	"os"
	"strconv"
	"strings"

	"github.com/go-python/gpython/internal/pystructseq"
	"github.com/go-python/gpython/internal/pytypes"
)

// passwdType is pwd.struct_passwd with the seven passwd fields.
var passwdType = pystructseq.NewType(pystructseq.Spec{
	Name:   "struct_passwd",
	Module: "pwd",
	Doc:    "pwd.struct_passwd: Results from getpw*() routines.",
	Fields: []string{"pw_name", "pw_passwd", "pw_uid", "pw_gid",
		"pw_gecos", "pw_dir", "pw_shell"},
	SeqLen: 7,
})

// pwdModule is the pwd module implementation.
var pwdModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "pwd",
		Doc:  "Access to the Unix user account and password database.",
	},
	CodeSrc: "del __builtins__\n",
}

// init fills the pwd module and registers it.
func init() {
	pwdModule.Globals = pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "struct_passwd", Value: passwdType},
	)
	pwdModule.Methods = []*pytypes.Method{
		pytypes.MustNewMethod("getpwuid", getpwuid, 0,
			"getpwuid(uid) -> struct_passwd\n\nReturn the password database entry for the given numeric user ID."),
		pytypes.MustNewMethod("getpwnam", getpwnam, 0,
			"getpwnam(name) -> struct_passwd\n\nReturn the password database entry for the given user name."),
		pytypes.MustNewMethod("getpwall", getpwall, 0,
			"getpwall() -> list of struct_passwd\n\nReturn a list of all available password database entries."),
	}
	pytypes.RegisterModule(pwdModule)
}

// passwdEntry is one parsed /etc/passwd record.
type passwdEntry struct {
	name, passwd, uid, gid, gecos, dir, shell string
}

// readPasswd parses /etc/passwd into records.
func readPasswd() ([]passwdEntry, error) {
	data, err := os.ReadFile("/etc/passwd")
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
	}
	var out []passwdEntry
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) < 7 {
			continue
		}
		out = append(out, passwdEntry{
			name: parts[0], passwd: parts[1], uid: parts[2], gid: parts[3],
			gecos: parts[4], dir: parts[5], shell: parts[6],
		})
	}
	return out, nil
}

// makePasswd converts a parsed record to struct_passwd.
func makePasswd(entry passwdEntry) (pytypes.Object, error) {
	uid, err := strconv.Atoi(entry.uid)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"invalid literal for int() with base 10: '%s'", entry.uid)
	}
	gid, err := strconv.Atoi(entry.gid)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"invalid literal for int() with base 10: '%s'", entry.gid)
	}
	return pystructseq.New(passwdType, []pytypes.Object{
		pytypes.String(entry.name),
		pytypes.String(entry.passwd),
		pytypes.Int(uid),
		pytypes.Int(gid),
		pytypes.String(entry.gecos),
		pytypes.String(entry.dir),
		pytypes.String(entry.shell),
	}), nil
}

// getpwuid implements getpwuid(uid).
func getpwuid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getpwuid() takes exactly one argument (%d given)", len(args))
	}
	uid, err := pytypes.MakeGoInt(args[0])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", args[0].Type().Name)
	}
	entries, err := readPasswd()
	if err != nil {
		return nil, err
	}
	want := strconv.Itoa(uid)
	for _, e := range entries {
		if e.uid == want {
			return makePasswd(e)
		}
	}
	return nil, pytypes.ExceptionNewf(pytypes.KeyError,
		"getpwuid(): uid not found: %d", uid)
}

// getpwnam implements getpwnam(name).
func getpwnam(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getpwnam() takes exactly one argument (%d given)", len(args))
	}
	name, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getpwnam() argument must be str, not %s", args[0].Type().Name)
	}
	entries, err := readPasswd()
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.name == string(name) {
			return makePasswd(e)
		}
	}
	return nil, pytypes.ExceptionNewf(pytypes.KeyError,
		"getpwnam(): name not found: '%s'", string(name))
}

// getpwall implements getpwall().
func getpwall(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getpwall() takes no arguments (%d given)", len(args))
	}
	entries, err := readPasswd()
	if err != nil {
		return nil, err
	}
	out := pytypes.NewListWithCapacity(len(entries))
	for _, e := range entries {
		item, err := makePasswd(e)
		if err != nil {
			return nil, err
		}
		out.Append(item)
	}
	return out, nil
}
