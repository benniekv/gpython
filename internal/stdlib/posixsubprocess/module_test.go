// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package posixsubprocess

import (
	"syscall"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// forkArgs builds the 22 positional fork_exec arguments around args, execList,
// cwd and env.
func forkArgs(argv, execList pytypes.Object, cwd, env pytypes.Object) pytypes.Tuple {
	out := pytypes.Tuple{argv, execList, pytypes.True, pytypes.Tuple{}, cwd, env,
		pytypes.Int(-1), pytypes.Int(-1), pytypes.Int(-1), pytypes.Int(-1),
		pytypes.Int(-1), pytypes.Int(-1), pytypes.None, pytypes.None,
		pytypes.True, pytypes.False, pytypes.Int(-1), pytypes.Int(-1),
		pytypes.None, pytypes.Int(-1), pytypes.Int(0), pytypes.None}
	return out
}

// TestPosixSubprocess covers fork_exec validation, a real child spawn,
// preexec refusal and sequence conversion.
func TestPosixSubprocess(t *testing.T) {
	if pytypes.GetModuleImpl("_posixsubprocess") == nil {
		t.Fatal("_posixsubprocess module not registered")
	}
	if _, err := forkExec(nil, pytypes.Tuple{}, pytypes.StringDict{}); err == nil {
		t.Error("fork_exec() accepted")
	}
	if _, err := forkExec(nil, pytypes.Tuple{pytypes.None}, pytypes.StringDict{}); err == nil {
		t.Error("fork_exec(1 arg) accepted")
	}
	if _, err := intVal("x", pytypes.String("s")); err == nil {
		t.Error("intVal(str) accepted")
	}
	if _, err := strSeq("x", pytypes.Int(1)); err == nil {
		t.Error("strSeq(int) accepted")
	}
	if _, err := strSeq("x", pytypes.Tuple{pytypes.Int(1)}); err == nil {
		t.Error("strSeq(int item) accepted")
	}
	argv := pytypes.Tuple{pytypes.String("/bin/true")}
	empty := pytypes.Tuple{}
	args := forkArgs(argv, empty, pytypes.None, pytypes.Tuple{pytypes.String("PATH=/usr/bin:/bin")})
	got, err := forkExec(nil, args, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("fork_exec(/bin/true): %v", err)
	}
	pid := int(got.(pytypes.Int))
	var status syscall.WaitStatus
	if _, err := syscall.Wait4(pid, &status, 0, nil); err != nil || !status.Exited() || status.ExitStatus() != 0 {
		t.Errorf("child status = %v, %v", status, err)
	}
	// empty argv
	if _, err := forkExec(nil, forkArgs(pytypes.Tuple{}, empty, pytypes.None, pytypes.None), pytypes.StringDict{}); err == nil {
		t.Error("empty argv accepted")
	}
	// bad executable list
	if _, err := forkExec(nil, forkArgs(argv, pytypes.Tuple{pytypes.Int(1)}, pytypes.None, pytypes.None), pytypes.StringDict{}); err == nil {
		t.Error("bad executable_list accepted")
	}
	// bad cwd
	if _, err := forkExec(nil, forkArgs(argv, empty, pytypes.Int(1), pytypes.None), pytypes.StringDict{}); err == nil {
		t.Error("bad cwd accepted")
	}
	// bad env
	if _, err := forkExec(nil, forkArgs(argv, empty, pytypes.None, pytypes.Int(1)), pytypes.StringDict{}); err == nil {
		t.Error("bad env accepted")
	}
	// pass_fds item type and negative pass_fds are accepted as ints; string fails
	bad := forkArgs(argv, empty, pytypes.None, pytypes.None)
	bad[3] = pytypes.Tuple{pytypes.String("x")}
	if _, err := forkExec(nil, bad, pytypes.StringDict{}); err == nil {
		t.Error("str pass_fds accepted")
	}
	// preexec_fn is deferred.
	pre := forkArgs(argv, empty, pytypes.None, pytypes.None)
	pre[21] = pytypes.String("hook")
	if _, err := forkExec(nil, pre, pytypes.StringDict{}); err == nil {
		t.Error("preexec_fn accepted")
	}
	// exec failure surfaces OSError.
	missing := forkArgs(pytypes.Tuple{pytypes.String("/no-such-exe-p63")}, empty, pytypes.None, pytypes.None)
	if _, err := forkExec(nil, missing, pytypes.StringDict{}); err == nil {
		t.Error("missing executable accepted")
	}
}
