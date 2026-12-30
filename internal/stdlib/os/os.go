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

	"github.com/go-python/gpython/internal/pyio"
	"github.com/go-python/gpython/internal/python"
	"github.com/go-python/gpython/internal/pyutil"
)

var (
	osSep     = python.String("/")
	osName    = python.String("posix")
	osPathsep = python.String(":")
	osLinesep = python.String("\n")
	osDefpath = python.String(":/bin:/usr/bin")
	osDevnull = python.String("/dev/null")

	osAltsep python.Object = python.None
)

func initGlobals() {
	switch runtime.GOOS {
	case "android":
		osName = python.String("java")
	case "windows":
		osSep = python.String(`\`)
		osName = python.String("nt")
		osPathsep = python.String(";")
		osLinesep = python.String("\r\n")
		osDefpath = python.String(`C:\bin`)
		osDevnull = python.String("nul")
		osAltsep = python.String("/")
	}
}

func init() {
	initGlobals()

	methods := []*python.Method{
		python.MustNewMethod("_exit", _exit, 0, "Immediate program termination."),
		python.MustNewMethod("close", closefd, 0, closefd_doc),
		python.MustNewMethod("fdopen", fdopen, 0, fdopen_doc),
		python.MustNewMethod("getcwd", getCwd, 0, "Get the current working directory"),
		python.MustNewMethod("getcwdb", getCwdb, 0, "Get the current working directory in a byte slice"),
		python.MustNewMethod("chdir", chdir, 0, "Change the current working directory"),
		python.MustNewMethod("getenv", getenv, 0, "Return the value of the environment variable key if it exists, or default if it doesn’t. key, default and the result are str."),
		python.MustNewMethod("getpid", getpid, 0, "Return the current process id."),
		python.MustNewMethod("listdir", listDir, 0, listDir_doc),
		python.MustNewMethod("makedirs", makedirs, 0, makedirs_doc),
		python.MustNewMethod("mkdir", mkdir, 0, mkdir_doc),
		python.MustNewMethod("putenv", putenv, 0, "Set the environment variable named key to the string value."),
		python.MustNewMethod("remove", remove, 0, remove_doc),
		python.MustNewMethod("removedirs", removedirs, 0, removedirs_doc),
		python.MustNewMethod("rmdir", rmdir, 0, rmdir_doc),
		python.MustNewMethod("system", system, 0, "Run shell commands, prints stdout directly to default"),
		python.MustNewMethod("unsetenv", unsetenv, 0, "Unset (delete) the environment variable named key."),
	}
	globals := python.NewStringDictFromItems(python.DictItem{Key: "error", Value: python.OSError}, python.DictItem{Key: "environ", Value: getEnvVariables()}, python.DictItem{Key: "sep", Value: osSep}, python.DictItem{Key: "name", Value: osName}, python.DictItem{Key: "curdir", Value: python.String(".")}, python.DictItem{Key: "pardir", Value: python.String("..")}, python.DictItem{Key: "extsep", Value: python.String(".")}, python.DictItem{Key: "altsep", Value: osAltsep}, python.DictItem{Key: "pathsep", Value: osPathsep}, python.DictItem{Key: "linesep", Value: osLinesep}, python.DictItem{Key: "defpath", Value: osDefpath}, python.DictItem{Key: "devnull", Value: osDevnull})

	python.RegisterModule(&python.ModuleImpl{
		Info: python.ModuleInfo{
			Name: "os",
			Doc:  "Miscellaneous operating system interfaces",
		},
		Methods: methods,
		Globals: globals,
	})
}

// getEnvVariables returns the dictionary of environment variables.
func getEnvVariables() python.StringDict {
	vs := os.Environ()
	dict := python.NewStringDictSized(len(vs))
	for _, evar := range vs {
		key_value := strings.SplitN(evar, "=", 2) // returns a []string containing [key,value]
		dict.M__setitem__(python.String(key_value[0]), python.String(key_value[1]))
	}

	return dict
}

const closefd_doc = `Close a file descriptor`

func closefd(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		pyfd python.Object
	)
	err := python.ParseTupleAndKeywords(args, kwargs, "i", []string{"fd"}, &pyfd)
	if err != nil {
		return nil, err
	}

	var (
		fd   = uintptr(pyfd.(python.Int))
		name = strconv.Itoa(int(fd))
	)

	f := os.NewFile(fd, name)
	if f == nil {
		return nil, python.ExceptionNewf(python.OSError, "Bad file descriptor")
	}

	err = f.Close()
	if err != nil {
		return nil, err
	}

	return python.None, nil
}

const fdopen_doc = `# Supply os.fdopen()`

func fdopen(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		pyfd        python.Object
		pymode      python.Object = python.String("r")
		pybuffering python.Object = python.Int(-1)
		pyencoding  python.Object = python.None
	)
	err := python.ParseTupleAndKeywords(
		args, kwargs,
		"i|s#is#", []string{"fd", "mode", "buffering", "encoding"},
		&pyfd, &pymode, &pybuffering, &pyencoding,
	)
	if err != nil {
		return nil, err
	}

	// FIXME(sbinet): handle buffering
	// FIXME(sbinet): handle encoding

	var (
		fd   = uintptr(pyfd.(python.Int))
		name = strconv.Itoa(int(fd))
		mode string
	)

	switch v := pymode.(type) {
	case python.String:
		mode = string(v)
	case python.Bytes:
		mode = string(v)
	}

	perm, _, _, err := pyio.FileModeFrom(mode)
	if err != nil {
		return nil, err
	}

	f := os.NewFile(fd, name)
	if f == nil {
		return nil, python.ExceptionNewf(python.OSError, "Bad file descriptor")
	}

	return &pyio.File{File: f, FileMode: perm}, nil
}

// getCwd returns the current working directory.
func getCwd(self python.Object, args python.Tuple) (python.Object, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, python.ExceptionNewf(python.OSError, "Unable to get current working directory.")
	}
	return python.String(dir), nil
}

// getCwdb returns the current working directory as a byte list.
func getCwdb(self python.Object, args python.Tuple) (python.Object, error) {
	dir, err := os.Getwd()
	if err != nil {
		return nil, python.ExceptionNewf(python.OSError, "Unable to get current working directory.")
	}
	return python.Bytes(dir), nil
}

// chdir changes the current working directory to the provided path.
func chdir(self python.Object, args python.Tuple) (python.Object, error) {
	if len(args) == 0 {
		return nil, python.ExceptionNewf(python.TypeError, "Missing required argument 'path' (pos 1)")
	}
	dir, ok := args[0].(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "str expected, not %s", args[0].Type().Name)
	}
	err := os.Chdir(string(dir))
	if err != nil {
		return nil, python.ExceptionNewf(python.NotADirectoryError, "Couldn't change cwd; %s", err.Error())
	}
	return python.None, nil
}

// getenv returns the value of the environment variable key.
// If no such environment variable exists and a default value was provided, that value is returned.
func getenv(self python.Object, args python.Tuple) (python.Object, error) {
	if len(args) < 1 {
		return nil, python.ExceptionNewf(python.TypeError, "missing one required argument: 'name:str'")
	}
	k, ok := args[0].(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "str expected (pos 1), not %s", args[0].Type().Name)
	}
	v, ok := os.LookupEnv(string(k))
	if ok {
		return python.String(v), nil
	}
	if len(args) == 2 {
		return args[1], nil
	}
	return python.None, nil
}

// getpid returns the current process id.
func getpid(self python.Object, args python.Tuple) (python.Object, error) {
	return python.Int(os.Getpid()), nil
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

func listDir(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		path python.Object = python.None
	)
	err := python.ParseTupleAndKeywords(args, kwargs, "|z*:listdir", []string{"path"}, &path)
	if err != nil {
		return nil, err
	}

	if path == python.None {
		cwd, err := os.Getwd()
		if err != nil {
			return nil, python.ExceptionNewf(python.OSError, "cannot get cwd, error %s", err.Error())
		}
		path = python.String(cwd)
	}

	dirName := ""
	returnsBytes := false
	switch v := path.(type) {
	case python.String:
		dirName = string(v)
	case python.Bytes:
		dirName = string(v)
		returnsBytes = true
	default:
		return nil, python.ExceptionNewf(python.TypeError, "str or bytes expected, not %T", path)
	}

	dirEntries, err := os.ReadDir(dirName)
	if err != nil {
		return nil, python.ExceptionNewf(python.OSError, "cannot read directory %s, error %s", dirName, err.Error())
	}
	result := python.NewListSized(len(dirEntries))
	for i, dirEntry := range dirEntries {
		if returnsBytes {
			result.Items[i] = python.Bytes(dirEntry.Name())
		} else {
			result.Items[i] = python.String(dirEntry.Name())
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

func makedirs(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		pypath python.Object
		pymode python.Object = python.Int(0o777)
		pyok   python.Object = python.False
	)
	err := python.ParseTupleAndKeywords(
		args, kwargs,
		"s#|ip:makedirs", []string{"path", "mode", "exist_ok"},
		&pypath, &pymode, &pyok,
	)
	if err != nil {
		return nil, err
	}

	var (
		path = ""
		mode = os.FileMode(pymode.(python.Int))
	)
	switch v := pypath.(type) {
	case python.String:
		path = string(v)
	case python.Bytes:
		path = string(v)
	}

	if pyok.(python.Bool) == python.False {
		// check if leaf exists.
		_, err := os.Stat(path)
		// FIXME(sbinet): handle other errors.
		if err == nil {
			return nil, python.ExceptionNewf(python.FileExistsError, "File exists: '%s'", path)
		}
	}

	err = os.MkdirAll(path, mode)
	if err != nil {
		return nil, err
	}

	return python.None, nil
}

const mkdir_doc = `Create a directory.

If dir_fd is not None, it should be a file descriptor open to a directory,
  and path should be relative; path will then be relative to that directory.
dir_fd may not be implemented on your platform.
  If it is unavailable, using it will raise a NotImplementedError.

The mode argument is ignored on Windows.`

func mkdir(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		pypath  python.Object
		pymode  python.Object = python.Int(511)
		pydirfd python.Object = python.None
	)
	err := python.ParseTupleAndKeywords(
		args, kwargs,
		"s#|ii:mkdir", []string{"path", "mode", "dir_fd"},
		&pypath, &pymode, &pydirfd,
	)
	if err != nil {
		return nil, err
	}

	var (
		path = ""
		mode = os.FileMode(pymode.(python.Int))
	)
	switch v := pypath.(type) {
	case python.String:
		path = string(v)
	case python.Bytes:
		path = string(v)
	}

	if pydirfd != python.None {
		// FIXME(sbinet)
		return nil, python.ExceptionNewf(python.NotImplementedError, "mkdir(dir_fd=XXX) not implemented")
	}

	err = os.Mkdir(path, mode)
	if err != nil {
		return nil, err
	}

	return python.None, nil
}

// putenv sets the value of an environment variable named by the key.
func putenv(self python.Object, args python.Tuple) (python.Object, error) {
	if len(args) != 2 {
		return nil, python.ExceptionNewf(python.TypeError, "missing required arguments: 'key:str' and 'value:str'")
	}
	k, ok := args[0].(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "str expected (pos 1), not %s", args[0].Type().Name)
	}
	v, ok := args[1].(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "str expected (pos 2), not %s", args[1].Type().Name)
	}
	err := os.Setenv(string(k), string(v))
	if err != nil {
		return nil, python.ExceptionNewf(python.OSError, "Unable to set enviroment variable")
	}
	return python.None, nil
}

// Unset (delete) the environment variable named key.
func unsetenv(self python.Object, args python.Tuple) (python.Object, error) {
	if len(args) != 1 {
		return nil, python.ExceptionNewf(python.TypeError, "missing one required argument: 'key:str'")
	}
	k, ok := args[0].(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "str expected (pos 1), not %s", args[0].Type().Name)
	}
	err := os.Unsetenv(string(k))
	if err != nil {
		return nil, python.ExceptionNewf(python.OSError, "Unable to unset enviroment variable")
	}
	return python.None, nil
}

// os._exit() immediate program termination; unlike sys.exit(), which raises a SystemExit, this function will termninate the program immediately.
func _exit(self python.Object, args python.Tuple) (python.Object, error) { // can never return
	if len(args) == 0 {
		os.Exit(0)
	}
	arg, ok := args[0].(python.Int)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "expected int (pos 1), not %s", args[0].Type().Name)
	}
	os.Exit(int(arg))
	return nil, nil
}

const remove_doc = `Remove a file (same as unlink()).

If dir_fd is not None, it should be a file descriptor open to a directory,
  and path should be relative; path will then be relative to that directory.
dir_fd may not be implemented on your platform.
  If it is unavailable, using it will raise a NotImplementedError.`

func remove(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		pypath python.Object
		pydir  python.Object = python.None
	)
	err := python.ParseTupleAndKeywords(args, kwargs, "s#|i:remove", []string{"path", "dir_fd"}, &pypath, &pydir)
	if err != nil {
		return nil, err
	}

	if pydir != python.None {
		// FIXME(sbinet) ?
		return nil, python.ExceptionNewf(python.NotImplementedError, "remove(dir_fd=XXX) not implemented")
	}

	var name string
	switch v := pypath.(type) {
	case python.String:
		name = string(v)
	case python.Bytes:
		name = string(v)
	}

	err = os.Remove(name)
	if err != nil {
		return nil, err
	}

	return python.None, nil
}

const removedirs_doc = `removedirs(name)

Super-rmdir; remove a leaf directory and all empty intermediate
ones.  Works like rmdir except that, if the leaf directory is
successfully removed, directories corresponding to rightmost path
segments will be pruned away until either the whole path is
consumed or an error occurs.  Errors during this latter phase are
ignored -- they generally mean that a directory was not empty.`

func removedirs(self python.Object, args python.Tuple) (python.Object, error) {
	var pypath python.Object
	err := python.ParseTuple(args, "s#:rmdir", &pypath)
	if err != nil {
		return nil, err
	}

	var name string
	switch v := pypath.(type) {
	case python.String:
		name = string(v)
	case python.Bytes:
		name = string(v)
	}

	err = os.RemoveAll(name)
	if err != nil {
		return nil, err
	}

	return python.None, nil
}

const rmdir_doc = `Remove a directory.

If dir_fd is not None, it should be a file descriptor open to a directory,
  and path should be relative; path will then be relative to that directory.
dir_fd may not be implemented on your platform.
  If it is unavailable, using it will raise a NotImplementedError.`

func rmdir(self python.Object, args python.Tuple, kwargs python.StringDict) (python.Object, error) {
	var (
		pypath python.Object
		pydir  python.Object = python.None
	)
	err := python.ParseTupleAndKeywords(args, kwargs, "s#|i:rmdir", []string{"path", "dir_fd"}, &pypath, &pydir)
	if err != nil {
		return nil, err
	}

	if pydir != python.None {
		// FIXME(sbinet) ?
		return nil, python.ExceptionNewf(python.NotImplementedError, "rmdir(dir_fd=XXX) not implemented")
	}

	var name string
	switch v := pypath.(type) {
	case python.String:
		name = string(v)
	case python.Bytes:
		name = string(v)
	}

	err = os.Remove(name)
	if err != nil {
		return nil, err
	}

	return python.None, nil
}

// os.system(command string) this function runs a shell command and directs the output to standard output.
func system(self python.Object, args python.Tuple) (python.Object, error) {
	if len(args) != 1 {
		return nil, python.ExceptionNewf(python.TypeError, "missing one required argument: 'command:str'")
	}
	arg, ok := args[0].(python.String)
	if !ok {
		return nil, python.ExceptionNewf(python.TypeError, "str expected (pos 1), not %s", args[0].Type().Name)
	}

	var command *exec.Cmd
	if runtime.GOOS != "windows" {
		command = exec.Command("/bin/sh", "-c", string(arg))
	} else {
		command = exec.Command("cmd.exe", string(arg))
	}
	outb, err := command.CombinedOutput() // - commbinedoutput to get both stderr and stdout -
	if err != nil {
		return nil, python.ExceptionNewf(python.OSError, "%s", err.Error())
	}
	ok = pyutil.Println(self, string(outb))
	if !ok {
		return python.Int(1), nil
	}

	return python.Int(0), nil
}
