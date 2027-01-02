// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package pyselect

import (
	"os"
	"testing"

	"github.com/go-python/gpython/internal/pytypes"
)

// TestSelectPollEpoll exercises select.select, poll and epoll.
func TestSelectPollEpoll(t *testing.T) {
	if pytypes.GetModuleImpl("select") == nil {
		t.Fatal("select module not registered")
	}
	if got, err := selectSelect(nil, pytypes.Tuple{
		pytypes.NewListFromItems(nil), pytypes.NewListFromItems(nil),
		pytypes.NewListFromItems(nil), pytypes.Int(0)}, pytypes.StringDict{}); err != nil {
		t.Errorf("select empty: %v", err)
	} else if len(got.(pytypes.Tuple)) != 3 {
		t.Errorf("select empty = %v", got)
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	if _, err := w.Write([]byte("x")); err != nil {
		t.Fatal(err)
	}
	rl := pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(int(r.Fd()))})
	res, err := selectSelect(nil, pytypes.Tuple{rl, pytypes.NewListFromItems(nil),
		pytypes.NewListFromItems(nil), pytypes.Float(0)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("select readable: %v", err)
	}
	if got := res.(pytypes.Tuple)[0].(*pytypes.List); got.Len() != 1 {
		t.Errorf("select readable = %v", got)
	}
	if _, err := selectSelect(nil, pytypes.Tuple{rl,
		pytypes.NewListFromItems(nil), pytypes.NewListFromItems(nil), pytypes.Float(-1)}, pytypes.StringDict{}); err == nil {
		t.Error("select negative timeout accepted")
	}
	if _, err := selectSelect(nil, pytypes.Tuple{
		pytypes.NewListFromItems([]pytypes.Object{pytypes.Int(99999)}),
		pytypes.NewListFromItems(nil), pytypes.NewListFromItems(nil), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("select fd out of range accepted")
	}
	if _, err := fdOf(pytypes.String("x")); err == nil {
		t.Error("fdOf(str) accepted")
	}
	if _, err := timeoutSeconds(pytypes.String("x")); err == nil {
		t.Error("timeoutSeconds(str) accepted")
	}
	// poll
	pObj, err := pollNew(pollType, nil, pytypes.StringDict{})
	if err != nil {
		t.Fatal(err)
	}
	p := pObj.(*pollObject)
	if _, err := pollRegister(p, pytypes.Tuple{pytypes.Int(int(r.Fd())), pytypes.Int(selectConstants["POLLIN"])}, pytypes.StringDict{}); err != nil {
		t.Errorf("poll register: %v", err)
	}
	if _, err := pollRegister(p, pytypes.Tuple{pytypes.Int(-1)}, pytypes.StringDict{}); err == nil {
		t.Error("poll register(-1) accepted")
	}
	if _, err := pollModify(p, pytypes.Tuple{pytypes.Int(int(r.Fd())), pytypes.Int(selectConstants["POLLIN"] | selectConstants["POLLHUP"])}, pytypes.StringDict{}); err != nil {
		t.Errorf("poll modify: %v", err)
	}
	out, err := pollPoll(p, pytypes.Tuple{pytypes.Int(0)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("poll poll: %v", err)
	}
	if got := out.(*pytypes.List); got.Len() != 1 {
		t.Errorf("poll result = %v", got)
	}
	if _, err := pollUnregister(p, pytypes.Tuple{pytypes.Int(int(r.Fd()))}, pytypes.StringDict{}); err != nil {
		t.Errorf("poll unregister: %v", err)
	}
	if _, err := pollUnregister(p, pytypes.Tuple{pytypes.Int(int(r.Fd()))}, pytypes.StringDict{}); err == nil {
		t.Error("poll duplicate unregister accepted")
	}
	// epoll
	eObj, err := epollNew(epollType, nil, pytypes.StringDict{})
	if err != nil {
		t.Fatal(err)
	}
	e := eObj.(*epollObject)
	if e.closed {
		t.Error("epoll starts closed")
	}
	if _, err := epollRegister(e, pytypes.Tuple{pytypes.Int(int(r.Fd())), pytypes.Int(selectConstants["EPOLLIN"])}, pytypes.StringDict{}); err != nil {
		t.Errorf("epoll register: %v", err)
	}
	if _, err := epollRegister(e, pytypes.Tuple{pytypes.Int(int(r.Fd())), pytypes.Int(selectConstants["EPOLLIN"])}, pytypes.StringDict{}); err == nil {
		t.Error("epoll duplicate register accepted")
	}
	if _, err := epollModify(e, pytypes.Tuple{pytypes.Int(int(r.Fd())), pytypes.Int(selectConstants["EPOLLIN"] | selectConstants["EPOLLHUP"])}, pytypes.StringDict{}); err != nil {
		t.Errorf("epoll modify: %v", err)
	}
	if _, err := epollPoll(e, pytypes.Tuple{pytypes.Int(0), pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("epoll maxevents=0 accepted")
	}
	ev, err := epollPoll(e, pytypes.Tuple{pytypes.Int(0), pytypes.Int(4)}, pytypes.StringDict{})
	if err != nil {
		t.Fatalf("epoll poll: %v", err)
	}
	if got := ev.(*pytypes.List); got.Len() != 1 {
		t.Errorf("epoll poll = %v", got)
	}
	if _, err := epollUnregister(e, pytypes.Tuple{pytypes.Int(int(r.Fd()))}, pytypes.StringDict{}); err != nil {
		t.Errorf("epoll unregister: %v", err)
	}
	if _, err := epollUnregister(e, pytypes.Tuple{pytypes.Int(int(r.Fd()))}, pytypes.StringDict{}); err == nil {
		t.Error("epoll duplicate unregister accepted")
	}
	if _, err := epollModify(e, pytypes.Tuple{pytypes.Int(int(r.Fd())), pytypes.Int(1)}, pytypes.StringDict{}); err == nil {
		t.Error("epoll modify unregistered accepted")
	}
	if _, err := epollFileno(e, nil, pytypes.StringDict{}); err != nil {
		t.Errorf("epoll fileno: %v", err)
	}
	if _, err := epollClose(e, nil, pytypes.StringDict{}); err != nil {
		t.Errorf("epoll close: %v", err)
	}
	if got, err := pytypes.GetAttrString(e, "closed"); err != nil || got != pytypes.True {
		t.Errorf("epoll closed = %v", got)
	}
	if _, err := epollFileno(e, nil, pytypes.StringDict{}); err == nil {
		t.Error("fileno after close accepted")
	}
	if _, err := epollRegister(e, pytypes.Tuple{pytypes.Int(0)}, pytypes.StringDict{}); err == nil {
		t.Error("register after close accepted")
	}
}
