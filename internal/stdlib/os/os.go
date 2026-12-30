// Copyright 2022 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package os implements the Python os module.
package os

import (
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"

	"github.com/go-python/gpython/internal/pytypes"
	"github.com/go-python/gpython/internal/pyutil"
	stdio "github.com/go-python/gpython/internal/stdlib/stdio"
)

var (
	osSep     = pytypes.String("/")
	osName    = pytypes.String("posix")
	osPathsep = pytypes.String(":")
	osLinesep = pytypes.String("\n")
	osDefpath = pytypes.String(":/bin:/usr/bin")
	osDevnull = pytypes.String("/dev/null")

	osAltsep pytypes.Object = pytypes.None
)

func initGlobals() {
	switch runtime.GOOS {
	case "android":
		osName = pytypes.String("java")
	case "windows":
		osSep = pytypes.String(`\`)
		osName = pytypes.String("nt")
		osPathsep = pytypes.String(";")
		osLinesep = pytypes.String("\r\n")
		osDefpath = pytypes.String(`C:\bin`)
		osDevnull = pytypes.String("nul")
		osAltsep = pytypes.String("/")
	}
}

func init() {
	initGlobals()

	methods := []*pytypes.Method{
		pytypes.MustNewMethod("_exit", _exit, 0, "Immediate program termination."),
		pytypes.MustNewMethod("close", closefd, 0, closefd_doc),
		pytypes.MustNewMethod("fdopen", fdopen, 0, fdopen_doc),
		pytypes.MustNewMethod("getcwd", getCwd, 0, "Get the current working directory"),
		pytypes.MustNewMethod("getcwdb", getCwdb, 0, "Get the current working directory in a byte slice"),
		pytypes.MustNewMethod("chdir", chdir, 0, "Change the current working directory"),
		pytypes.MustNewMethod("getenv", getenv, 0, "Return the value of the environment variable key if it exists, or default if it doesn’t. key, default and the result are str."),
		pytypes.MustNewMethod("getpid", getpid, 0, "Return the current process id."),
		pytypes.MustNewMethod("listdir", listDir, 0, listDir_doc),
		pytypes.MustNewMethod("makedirs", makedirs, 0, makedirs_doc),
		pytypes.MustNewMethod("mkdir", mkdir, 0, mkdir_doc),
		pytypes.MustNewMethod("putenv", putenv, 0, "Set the environment variable named key to the string value."),
		pytypes.MustNewMethod("remove", remove, 0, remove_doc),
		pytypes.MustNewMethod("removedirs", removedirs, 0, removedirs_doc),
		pytypes.MustNewMethod("rmdir", rmdir, 0, rmdir_doc),
		pytypes.MustNewMethod("system", system, 0, "Run shell commands, prints stdout directly to default"),
		pytypes.MustNewMethod("unsetenv", unsetenv, 0, "Unset (delete) the environment variable named key."),
	}
	globals := pytypes.NewStringDictFromItems(pytypes.DictItem{Key: "error", Value: pytypes.OSError}, pytypes.DictItem{Key: "environ", Value: getEnvVariables()}, pytypes.DictItem{Key: "sep", Value: osSep}, pytypes.DictItem{Key: "name", Value: osName}, pytypes.DictItem{Key: "curdir", Value: pytypes.String(".")}, pytypes.DictItem{Key: "pardir", Value: pytypes.String("..")}, pytypes.DictItem{Key: "extsep", Value: pytypes.String(".")}, pytypes.DictItem{Key: "altsep", Value: osAltsep}, pytypes.DictItem{Key: "pathsep", Value: osPathsep}, pytypes.DictItem{Key: "linesep", Value: osLinesep}, pytypes.DictItem{Key: "defpath", Value: osDefpath}, pytypes.DictItem{Key: "devnull", Value: osDevnull})

	pytypes.RegisterModule(&pytypes.ModuleImpl{
		Info: pytypes.ModuleInfo{
			Name: "os",
			Doc:  "Miscellaneous operating system interfaces",
		},
		Methods: methods,
		Globals: globals,
	})
}

// getEnvVariables returns the dictionary of environment variables.
func getEnvVariables() pytypes.StringDict {
	vs := os.Environ()
	dict := pytypes.NewStringDictSized(len(vs))
	for _, evar := range vs {
		key_value := strings.SplitN(evar, "=", 2) // returns a []string containing [key,value]
		dict.M__setitem__(pytypes.String(key_value[0]), pytypes.String(key_value[1]))
	}

	return dict
}

const closefd_doc = `Close a file descriptor`

func closefd(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pyfd pytypes.Object
	)
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "i", []string{"fd"}, &pyfd)
	if err != nil {
		return nil, err
	}

	var (
		fd   = uintptr(pyfd.(pytypes.Int))
		name = strconv.Itoa(int(fd))
	)

	f := os.NewFile(fd, name)
	if f == nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "Bad file descriptor")
	}

	err = f.Close()
	if err != nil {
		return nil, err
	}

	return pytypes.None, nil
}

const fdopen_doc = `fdopen(fd, mode="r", buffering=-1, encoding=None) -> file object

Open a file descriptor through the _io stream stack.`

func fdopen(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pyfd        pytypes.Object
		pymode      pytypes.Object = pytypes.String("r")
		pybuffering pytypes.Object = pytypes.Int(-1)
		pyencoding  pytypes.Object = pytypes.None
	)
	err := pytypes.ParseTupleAndKeywords(
		args, kwargs,
		"i|s#is#", []string{"fd", "mode", "buffering", "encoding"},
		&pyfd, &pymode, &pybuffering, &pyencoding,
	)
	if err != nil {
		return nil, err
	}

	var (
		fd   = uintptr(pyfd.(pytypes.Int))
		name = strconv.Itoa(int(fd))
		mode string
	)
	switch v := pymode.(type) {
	case pytypes.String:
		mode = string(v)
	case pytypes.Bytes:
		mode = string(v)
	}
	buffering, err := pytypes.MakeGoInt(pybuffering)
	if err != nil {
		return nil, err
	}
	f := os.NewFile(fd, name)
	if f == nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "Bad file descriptor")
	}
	obj, err := stdio.OpenFD(f, pyfd, mode, buffering, pyencoding)
	if err != nil {
		// The fd was wrapped by os.NewFile above and is not owned by any
		// returned stream when OpenFD fails; closing it releases it.
		_ = f.Close()
		return nil, err
	}
	return obj, nil
}

// getCwd returns the current working directory.
func getCwd(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "Unable to get current working directory.")
	}
	return pytypes.String(dir), nil
}

// getCwdb returns the current working directory as a byte list.
func getCwdb(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "Unable to get current working directory.")
	}
	return pytypes.Bytes(dir), nil
}

// chdir changes the current working directory to the provided path.
func chdir(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) == 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "Missing required argument 'path' (pos 1)")
	}
	dir, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "str expected, not %s", args[0].Type().Name)
	}
	err := os.Chdir(string(dir))
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.NotADirectoryError, "Couldn't change cwd; %s", err.Error())
	}
	return pytypes.None, nil
}

// getenv returns the value of the environment variable key.
// If no such environment variable exists and a default value was provided, that value is returned.
func getenv(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) < 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "missing one required argument: 'name:str'")
	}
	k, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "str expected (pos 1), not %s", args[0].Type().Name)
	}
	v, ok := os.LookupEnv(string(k))
	if ok {
		return pytypes.String(v), nil
	}
	if len(args) == 2 {
		return args[1], nil
	}
	return pytypes.None, nil
}

// getpid returns the current process id.
func getpid(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	return pytypes.Int(os.Getpid()), nil
}

const listDir_doc = `
Return a list containing the names of the files in the directory.

path can be specified as either str, bytes.  If path is bytes, the filenames
  returned will also be bytes; in all other circumstances
  the filenames returned will be str.
If path is None, uses the path='.'.

The list is in arbitrary order.  It does not include the special
entries '.' and '..' even if they are present in the directory.
`

func listDir(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		path pytypes.Object = pytypes.None
	)
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "|z*:listdir", []string{"path"}, &path)
	if err != nil {
		return nil, err
	}

	if path == pytypes.None {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, pytypes.ExceptionNewf(pytypes.OSError, "cannot get cwd, error %s", err.Error())
		}
		path = pytypes.String(cwd)
	}

	dirName := ""
	returnsBytes := false
	switch v := path.(type) {
	case pytypes.String:
		dirName = string(v)
	case pytypes.Bytes:
		dirName = string(v)
		returnsBytes = true
	default:
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "str or bytes expected, not %T", path)
	}

	dirEntries, err := os.ReadDir(dirName)
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "cannot read directory %s, error %s", dirName, err.Error())
	}
	result := pytypes.NewListSized(len(dirEntries))
	for i, dirEntry := range dirEntries {
		if returnsBytes {
			result.Items[i] = pytypes.Bytes(dirEntry.Name())
		} else {
			result.Items[i] = pytypes.String(dirEntry.Name())
		}
	}
	return result, nil
}

const makedirs_doc = `makedirs(name [, mode=0o777][, exist_ok=False])

Super-mkdir; create a leaf directory and all intermediate ones.  Works like
mkdir, except that any intermediate path segment (not just the rightmost)
will be created if it does not exist. If the target directory already
exists, raise an OSError if exist_ok is False. Otherwise no exception is
raised.  This is recursive.`

func makedirs(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pypath pytypes.Object
		pymode pytypes.Object = pytypes.Int(0o777)
		pyok   pytypes.Object = pytypes.False
	)
	err := pytypes.ParseTupleAndKeywords(
		args, kwargs,
		"s#|ip:makedirs", []string{"path", "mode", "exist_ok"},
		&pypath, &pymode, &pyok,
	)
	if err != nil {
		return nil, err
	}

	var (
		path = ""
		mode = os.FileMode(pymode.(pytypes.Int))
	)
	switch v := pypath.(type) {
	case pytypes.String:
		path = string(v)
	case pytypes.Bytes:
		path = string(v)
	}

	if pyok.(pytypes.Bool) == pytypes.False {
		// check if leaf exists.
		_, err := os.Stat(path)
		// FIXME(sbinet): handle other errors.
		if err == nil {
			return nil, pytypes.ExceptionNewf(pytypes.FileExistsError, "File exists: '%s'", path)
		}
	}

	err = os.MkdirAll(path, mode)
	if err != nil {
		return nil, err
	}

	return pytypes.None, nil
}

const mkdir_doc = `Create a directory.

If dir_fd is not None, it should be a file descriptor open to a directory,
  and path should be relative; path will then be relative to that directory.
dir_fd may not be implemented on your platform.
  If it is unavailable, using it will raise a NotImplementedError.

The mode argument is ignored on Windows.`

func mkdir(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pypath  pytypes.Object
		pymode  pytypes.Object = pytypes.Int(511)
		pydirfd pytypes.Object = pytypes.None
	)
	err := pytypes.ParseTupleAndKeywords(
		args, kwargs,
		"s#|ii:mkdir", []string{"path", "mode", "dir_fd"},
		&pypath, &pymode, &pydirfd,
	)
	if err != nil {
		return nil, err
	}

	var (
		path = ""
		mode = os.FileMode(pymode.(pytypes.Int))
	)
	switch v := pypath.(type) {
	case pytypes.String:
		path = string(v)
	case pytypes.Bytes:
		path = string(v)
	}

	if pydirfd != pytypes.None {
		// FIXME(sbinet)
		return nil, pytypes.ExceptionNewf(pytypes.NotImplementedError, "mkdir(dir_fd=XXX) not implemented")
	}

	err = os.Mkdir(path, mode)
	if err != nil {
		return nil, err
	}

	return pytypes.None, nil
}

// putenv sets the value of an environment variable named by the key.
func putenv(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "missing required arguments: 'key:str' and 'value:str'")
	}
	k, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "str expected (pos 1), not %s", args[0].Type().Name)
	}
	v, ok := args[1].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "str expected (pos 2), not %s", args[1].Type().Name)
	}
	err := os.Setenv(string(k), string(v))
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "Unable to set enviroment variable")
	}
	return pytypes.None, nil
}

// Unset (delete) the environment variable named key.
func unsetenv(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "missing one required argument: 'key:str'")
	}
	k, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "str expected (pos 1), not %s", args[0].Type().Name)
	}
	err := os.Unsetenv(string(k))
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "Unable to unset enviroment variable")
	}
	return pytypes.None, nil
}

// os._exit() immediate program termination; unlike sys.exit(), which raises a SystemExit, this function will termninate the program immediately.
func _exit(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) { // can never return
	if len(args) == 0 {
		os.Exit(0)
	}
	arg, ok := args[0].(pytypes.Int)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "expected int (pos 1), not %s", args[0].Type().Name)
	}
	os.Exit(int(arg))
	return nil, nil
}

const remove_doc = `Remove a file (same as unlink()).

If dir_fd is not None, it should be a file descriptor open to a directory,
  and path should be relative; path will then be relative to that directory.
dir_fd may not be implemented on your platform.
  If it is unavailable, using it will raise a NotImplementedError.`

func remove(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pypath pytypes.Object
		pydir  pytypes.Object = pytypes.None
	)
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "s#|i:remove", []string{"path", "dir_fd"}, &pypath, &pydir)
	if err != nil {
		return nil, err
	}

	if pydir != pytypes.None {
		// FIXME(sbinet) ?
		return nil, pytypes.ExceptionNewf(pytypes.NotImplementedError, "remove(dir_fd=XXX) not implemented")
	}

	var name string
	switch v := pypath.(type) {
	case pytypes.String:
		name = string(v)
	case pytypes.Bytes:
		name = string(v)
	}

	err = os.Remove(name)
	if err != nil {
		return nil, err
	}

	return pytypes.None, nil
}

const removedirs_doc = `removedirs(name)

Super-rmdir; remove a leaf directory and all empty intermediate
ones.  Works like rmdir except that, if the leaf directory is
successfully removed, directories corresponding to rightmost path
segments will be pruned away until either the whole path is
consumed or an error occurs.  Errors during this latter phase are
ignored -- they generally mean that a directory was not empty.`

func removedirs(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	var pypath pytypes.Object
	err := pytypes.ParseTuple(args, "s#:rmdir", &pypath)
	if err != nil {
		return nil, err
	}

	var name string
	switch v := pypath.(type) {
	case pytypes.String:
		name = string(v)
	case pytypes.Bytes:
		name = string(v)
	}

	err = os.RemoveAll(name)
	if err != nil {
		return nil, err
	}

	return pytypes.None, nil
}

const rmdir_doc = `Remove a directory.

If dir_fd is not None, it should be a file descriptor open to a directory,
  and path should be relative; path will then be relative to that directory.
dir_fd may not be implemented on your platform.
  If it is unavailable, using it will raise a NotImplementedError.`

func rmdir(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	var (
		pypath pytypes.Object
		pydir  pytypes.Object = pytypes.None
	)
	err := pytypes.ParseTupleAndKeywords(args, kwargs, "s#|i:rmdir", []string{"path", "dir_fd"}, &pypath, &pydir)
	if err != nil {
		return nil, err
	}

	if pydir != pytypes.None {
		// FIXME(sbinet) ?
		return nil, pytypes.ExceptionNewf(pytypes.NotImplementedError, "rmdir(dir_fd=XXX) not implemented")
	}

	var name string
	switch v := pypath.(type) {
	case pytypes.String:
		name = string(v)
	case pytypes.Bytes:
		name = string(v)
	}

	err = os.Remove(name)
	if err != nil {
		return nil, err
	}

	return pytypes.None, nil
}

// os.system(command string) this function runs a shell command and directs the output to standard output.
func system(self pytypes.Object, args pytypes.Tuple) (pytypes.Object, error) {
	if len(args) != 1 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "missing one required argument: 'command:str'")
	}
	arg, ok := args[0].(pytypes.String)
	if !ok {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "str expected (pos 1), not %s", args[0].Type().Name)
	}

	var command *exec.Cmd
	if runtime.GOOS != "windows" {
		command = exec.Command("/bin/sh", "-c", string(arg))
	} else {
		command = exec.Command("cmd.exe", string(arg))
	}
	outb, err := command.CombinedOutput() // - commbinedoutput to get both stderr and stdout -
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.OSError, "%s", err.Error())
	}
	ok = pyutil.Println(self, string(outb))
	if !ok {
		return pytypes.Int(1), nil
	}

	return pytypes.Int(0), nil
}
