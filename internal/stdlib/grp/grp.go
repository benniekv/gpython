// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package grp implements CPython 3.15's grp accelerator module.
//
// The module reads the group database from /etc/group and exposes
// struct_group, getgrgid, getgrnam and getgrall, matching Modules/grpmodule.c.
package grp

import (
	"os"
	"strconv"
	"strings"

	"github.com/go-python/gpython/internal/pystructseq"
	"github.com/go-python/gpython/internal/pytypes"
)

// groupType is grp.struct_group: (gr_name, gr_passwd, gr_gid, gr_mem).
var groupType = pystructseq.NewType(pystructseq.Spec{
	Name:   "struct_group",
	Module: "grp",
	Doc:    "grp.struct_group: Results from getgr*() routines.",
	Fields: []string{"gr_name", "gr_passwd", "gr_gid", "gr_mem"},
	SeqLen: 4,
	FieldDocs: map[string]string{
		"gr_name":   "group name",
		"gr_passwd": "group password (encrypted)",
		"gr_gid":    "group id",
		"gr_mem":    "list of group members",
	},
})

// grpModule is the grp module implementation.
var grpModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "grp",
		Doc:  "Access to the Unix group database.",
		// CPython loads grp from lib-dynload, so dir(grp) includes __file__.
		FileDesc: "<builtin grp>",
	},
	CodeSrc: "del __builtins__\n",
}

// init fills the grp module and registers it.
func init() {
	grpModule.Globals = pytypes.NewStringDictFromItems(
		pytypes.DictItem{Key: "struct_group", Value: groupType},
		pytypes.DictItem{Key: "__file__", Value: pytypes.String("<builtin grp>")},
	)
	grpModule.Methods = []*pytypes.Method{
		pytypes.MustNewMethod("getgrgid", getgrgid, 0,
			"getgrgid(id) -> struct_group\n\nReturn the group database entry for the given numeric group ID."),
		pytypes.MustNewMethod("getgrnam", getgrnam, 0,
			"getgrnam(name) -> struct_group\n\nReturn the group database entry for the given group name."),
		pytypes.MustNewMethod("getgrall", getgrall, 0,
			"getgrall() -> list of struct_group\n\nReturn a list of all available group entries."),
	}
	pytypes.RegisterModule(grpModule)
}

// groupEntry is one parsed /etc/group record.
type groupEntry struct {
	name    string
	passwd  string
	gid     string
	members []string
}

// readGroups parses /etc/group into records.
func readGroups() ([]groupEntry, error) {
	data, err := os.ReadFile("/etc/group")
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
	}
	var out []groupEntry
	for _, line := range strings.Split(string(data), "\n") {
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		parts := strings.Split(line, ":")
		if len(parts) < 4 {
			continue
		}
		var members []string
		if parts[3] != "" {
			members = strings.Split(parts[3], ",")
		}
		out = append(out, groupEntry{
			name: parts[0], passwd: parts[1], gid: parts[2], members: members,
		})
	}
	return out, nil
}

// pyMembers converts members to a Python list of strings.
func pyMembers(members []string) pytypes.Object {
	list := pytypes.NewListSized(len(members))
	for i, m := range members {
		list.Items[i] = pytypes.String(m)
	}
	return list
}

// makeGroup converts a parsed record to struct_group.
func makeGroup(entry groupEntry) (pytypes.Object, error) {
	gid, err := strconv.Atoi(entry.gid)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"invalid literal for int() with base 10: '%s'", entry.gid)
	}
	return pystructseq.New(groupType, []pytypes.Object{
		pytypes.String(entry.name),
		pytypes.String(entry.passwd),
		pytypes.Int(gid),
		pyMembers(entry.members),
	}), nil
}

// getgrgid implements getgrgid(gid).
func getgrgid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getgrgid() takes exactly one argument (%d given)", len(args))
	}
	gid, err := pytypes.MakeGoInt(args[0])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", args[0].Type().Name)
	}
	entries, err := readGroups()
	if err != nil {
		return nil, err
	}
	want := strconv.Itoa(gid)
	for _, e := range entries {
		if e.gid == want {
			return makeGroup(e)
		}
	}
	return nil, pytypes.ExceptionNewf(pytypes.KeyError,
		"getgrgid(): gid not found: %d", gid)
}

// getgrnam implements getgrnam(name).
func getgrnam(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getgrnam() takes exactly one argument (%d given)", len(args))
	}
	name, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getgrnam() argument must be str, not %s", args[0].Type().Name)
	}
	entries, err := readGroups()
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.name == string(name) {
			return makeGroup(e)
		}
	}
	return nil, pytypes.ExceptionNewf(pytypes.KeyError,
		"getgrnam(): name not found: '%s'", string(name))
}

// getgrall implements getgrall().
func getgrall(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"getgrall() takes no arguments (%d given)", len(args))
	}
	entries, err := readGroups()
	if err != nil {
		return nil, err
	}
	out := pytypes.NewListWithCapacity(len(entries))
	for _, e := range entries {
		item, err := makeGroup(e)
		if err != nil {
			return nil, err
		}
		out.Append(item)
	}
	return out, nil
}
