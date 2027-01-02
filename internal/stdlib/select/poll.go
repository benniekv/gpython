// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// The select.poll and select.epoll classes.

package pyselect

import (
	"syscall"
	"unsafe"

	"github.com/go-python/gpython/internal/pytypes"
)

// pollType is select.poll: a container of fd/event registrations.
var pollType = pytypes.NewTypeInModule("poll", "select", "Returns a polling object.")

// epollType is select.epoll: a Linux epoll wrapper.
var epollType = pytypes.NewTypeInModule("epoll", "select", "Returns an epolling object.")

// init registers the poll and epoll constructors and methods.
func init() {
	pollType.New = pollNew
	epollType.New = epollNew
	pollType.Dict.Set("register", pytypes.MustNewMethod("register", pollRegister, 0,
		"register(fd[, eventmask]) -> None"))
	pollType.Dict.Set("unregister", pytypes.MustNewMethod("unregister", pollUnregister, 0,
		"unregister(fd) -> None"))
	pollType.Dict.Set("modify", pytypes.MustNewMethod("modify", pollModify, 0,
		"modify(fd, eventmask) -> None"))
	pollType.Dict.Set("poll", pytypes.MustNewMethod("poll", pollPoll, 0,
		"poll([timeout]) -> list of (fd, event) tuples"))
	epollType.Dict.Set("close", pytypes.MustNewMethod("close", epollClose, 0, "Close the epoll fd."))
	epollType.Dict.Set("closed", &pytypes.Property{
		Fget: func(self pytypes.Object) (pytypes.Object, error) {
			return pytypes.NewBool(self.(*epollObject).closed), nil
		},
	})
	epollType.Dict.Set("fileno", pytypes.MustNewMethod("fileno", epollFileno, 0, "Return the epoll fd."))
	epollType.Dict.Set("fromfd", pytypes.MustNewMethod("fromfd", epollFromfd, 0,
		"fromfd(fd) -> epoll object"))
	epollType.Dict.Set("register", pytypes.MustNewMethod("register", epollRegister, 0,
		"register(fd[, eventmask]) -> None"))
	epollType.Dict.Set("modify", pytypes.MustNewMethod("modify", epollModify, 0,
		"modify(fd, eventmask) -> None"))
	epollType.Dict.Set("unregister", pytypes.MustNewMethod("unregister", epollUnregister, 0,
		"unregister(fd) -> None"))
	epollType.Dict.Set("poll", pytypes.MustNewMethod("poll", epollPoll, 0,
		"poll(maxevents=-1, timeout=-1) -> list of (fd, event) tuples"))
	if err := pollType.Ready(); err != nil {
		panic(err)
	}
	if err := epollType.Ready(); err != nil {
		panic(err)
	}
}

// pollEntry is one poll registration.
type pollEntry struct {
	fd     int
	events int16
}

// pollObject is a select.poll instance.
type pollObject struct {
	entries []pollEntry
}

// Type returns select.poll.
func (p *pollObject) Type() *pytypes.Type { return pollType }

// pollNew constructs select.poll().
func pollNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"poll() takes no arguments (%d given)", len(args))
	}
	return &pollObject{}, nil
}

// pollRegister implements poll.register(fd[, eventmask]).
func pollRegister(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"register() takes 1 or 2 arguments (%d given)", len(args))
	}
	p := self.(*pollObject)
	fd, err := fdOf(args[0])
	if err != nil {
		return nil, err
	}
	if fd < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError,
			"file descriptor cannot be a negative integer (%d)", fd)
	}
	mask := selectConstants["POLLIN"] | selectConstants["POLLPRI"] | selectConstants["POLLOUT"]
	if len(args) == 2 {
		mask, err = pytypes.MakeGoInt(args[1])
		if err != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"'%s' object cannot be interpreted as an integer", args[1].Type().Name)
		}
	}
	for i := range p.entries {
		if p.entries[i].fd == fd {
			p.entries[i].events = int16(mask)
			return pytypes.None, nil
		}
	}
	p.entries = append(p.entries, pollEntry{fd: fd, events: int16(mask)})
	return pytypes.None, nil
}

// findEntry locates a poll entry index, or -1.
func (p *pollObject) findEntry(fd int) int {
	for i := range p.entries {
		if p.entries[i].fd == fd {
			return i
		}
	}
	return -1
}

// pollUnregister implements poll.unregister(fd).
func pollUnregister(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"unregister() takes exactly one argument (%d given)", len(args))
	}
	p := self.(*pollObject)
	fd, err := fdOf(args[0])
	if err != nil {
		return nil, err
	}
	i := p.findEntry(fd)
	if i < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.KeyError, "%d", fd)
	}
	p.entries = append(p.entries[:i], p.entries[i+1:]...)
	return pytypes.None, nil
}

// pollModify implements poll.modify(fd, eventmask).
func pollModify(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"modify() takes exactly 2 arguments (%d given)", len(args))
	}
	p := self.(*pollObject)
	fd, err := fdOf(args[0])
	if err != nil {
		return nil, err
	}
	mask, err := pytypes.MakeGoInt(args[1])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"'%s' object cannot be interpreted as an integer", args[1].Type().Name)
	}
	i := p.findEntry(fd)
	if i < 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"fd %d is not registered", fd)
	}
	p.entries[i].events = int16(mask)
	return pytypes.None, nil
}

// pollPoll implements poll.poll([timeout]).
func pollPoll(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"poll() takes at most 1 argument (%d given)", len(args))
	}
	p := self.(*pollObject)
	timeout := -1
	if len(args) == 1 && args[0] != pytypes.Object(pytypes.None) {
		n, err := pytypes.MakeGoInt(args[0])
		if err != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"'%s' object cannot be interpreted as an integer", args[0].Type().Name)
		}
		timeout = n
	}
	fds := make([]pollFd, len(p.entries))
	for i, e := range p.entries {
		fds[i] = pollFd{Fd: int32(e.fd), Events: e.events}
	}
	n, err := pollWait(fds, timeout)
	if err != nil {
		return nil, syscallError(err)
	}
	out := pytypes.NewListSized(n)
	idx := 0
	for i := 0; i < n; i++ {
		if fds[i].Revents != 0 {
			out.Items[idx] = pytypes.Tuple{
				pytypes.Int(fds[i].Fd),
				pytypes.Int(fds[i].Revents),
			}
			idx++
		}
	}
	if idx < len(out.Items) {
		out.Items = out.Items[:idx]
	}
	return out, nil
}

// pollFd mirrors Linux struct pollfd.
type pollFd struct {
	Fd      int32
	Events  int16
	Revents int16
}

// pollWait wraps the poll(2) syscall over a pollFd slice.
func pollWait(fds []pollFd, timeout int) (int, error) {
	if len(fds) == 0 {
		if timeout > 0 {
			ts := syscall.NsecToTimespec(int64(timeout) * 1e6)
			_ = syscall.Nanosleep(&ts, nil)
		}
		return 0, nil
	}
	ptr := uintptr(unsafe.Pointer(&fds[0]))
	r, _, errno := syscall.Syscall(syscall.SYS_POLL, ptr, uintptr(len(fds)), uintptr(timeout))
	if errno != 0 {
		return 0, errno
	}
	return int(r), nil
}

// epollObject is a select.epoll instance.
type epollObject struct {
	fd     int
	closed bool
}

// Type returns select.epoll.
func (e *epollObject) Type() *pytypes.Type { return epollType }

// epollNew constructs select.epoll([sizehint[, flags]]).
func epollNew(metatype *pytypes.Type, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	flags := 0
	if len(args) >= 2 {
		n, err := pytypes.MakeGoInt(args[1])
		if err != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "epoll() argument 2 must be int")
		}
		flags = n
	} else if len(args) > 2 || kwargs.Len() > 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"epoll() takes at most 2 arguments (%d given)", len(args))
	}
	fd, err := syscall.EpollCreate1(flags)
	if err != nil {
		return nil, syscallError(err)
	}
	return &epollObject{fd: fd}, nil
}

// epollClose implements epoll.close().
func epollClose(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "close() takes no arguments")
	}
	e := self.(*epollObject)
	if e.closed {
		return pytypes.None, nil
	}
	e.closed = true
	if err := syscall.Close(e.fd); err != nil {
		return nil, syscallError(err)
	}
	return pytypes.None, nil
}

// epollClosed implements epoll.closed().
func epollClosed(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "closed() takes no arguments")
	}
	return pytypes.NewBool(self.(*epollObject).closed), nil
}

// epollFileno implements epoll.fileno().
func epollFileno(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 0 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "fileno() takes no arguments")
	}
	e := self.(*epollObject)
	if e.closed {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "I/O operation on closed epoll object")
	}
	return pytypes.Int(e.fd), nil
}

// epollFromfd implements epoll.fromfd(fd).
func epollFromfd(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "fromfd() takes exactly one argument")
	}
	fd, err := pytypes.MakeGoInt(args[0])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "fromfd() argument must be int")
	}
	return &epollObject{fd: fd}, nil
}

// epollRegister implements epoll.register(fd[, eventmask]).
func epollRegister(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) < 1 || len(args) > 2 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "register() takes 1 or 2 arguments")
	}
	e := self.(*epollObject)
	fd, err := fdOf(args[0])
	if err != nil {
		return nil, err
	}
	events := uint32(selectConstants["EPOLLIN"] | selectConstants["EPOLLOUT"] | selectConstants["EPOLLPRI"])
	if len(args) == 2 {
		n, err := pytypes.MakeGoInt(args[1])
		if err != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError, "register() argument 2 must be int")
		}
		events = uint32(n)
	}
	ev := syscall.EpollEvent{Events: events, Fd: int32(fd)}
	if err := syscall.EpollCtl(e.fd, syscall.EPOLL_CTL_ADD, fd, &ev); err != nil {
		return nil, syscallError(err)
	}
	return pytypes.None, nil
}

// epollModify implements epoll.modify(fd, eventmask).
func epollModify(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 2 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "modify() takes exactly 2 arguments")
	}
	e := self.(*epollObject)
	fd, err := fdOf(args[0])
	if err != nil {
		return nil, err
	}
	n, err := pytypes.MakeGoInt(args[1])
	if err != nil {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "modify() argument 2 must be int")
	}
	ev := syscall.EpollEvent{Events: uint32(n), Fd: int32(fd)}
	if err := syscall.EpollCtl(e.fd, syscall.EPOLL_CTL_MOD, fd, &ev); err != nil {
		return nil, syscallError(err)
	}
	return pytypes.None, nil
}

// epollUnregister implements epoll.unregister(fd).
func epollUnregister(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) != 1 || kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "unregister() takes exactly one argument")
	}
	e := self.(*epollObject)
	fd, err := fdOf(args[0])
	if err != nil {
		return nil, err
	}
	var ev syscall.EpollEvent
	if err := syscall.EpollCtl(e.fd, syscall.EPOLL_CTL_DEL, fd, &ev); err != nil {
		return nil, syscallError(err)
	}
	return pytypes.None, nil
}

// epollPoll implements epoll.poll(timeout=None, maxevents=-1).
func epollPoll(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if len(args) > 2 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError,
			"poll() takes at most 2 arguments (%d given)", len(args))
	}
	for _, key := range kwargs.Keys() {
		if key != "timeout" && key != "maxevents" {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"poll() got an unexpected keyword argument '%s'", key)
		}
	}
	e := self.(*epollObject)
	var timeoutObj, maxObj pytypes.Object
	if len(args) >= 1 {
		timeoutObj = args[0]
	} else if v, ok := kwargs.Get("timeout"); ok {
		timeoutObj = v
	}
	if len(args) >= 2 {
		maxObj = args[1]
	} else if v, ok := kwargs.Get("maxevents"); ok {
		maxObj = v
	}
	timeoutMs := -1
	if timeoutObj != nil && timeoutObj != pytypes.Object(pytypes.None) {
		var sec float64
		switch v := timeoutObj.(type) {
		case pytypes.Float:
			sec = float64(v)
		case pytypes.Int:
			sec = float64(v)
		default:
			if n, err := pytypes.MakeGoInt(timeoutObj); err == nil {
				sec = float64(n)
			} else {
				return nil, pytypes.ExceptionNewf(pytypes.TypeError,
					"poll() timeout must be a float or None")
			}
		}
		if sec >= 0 {
			timeoutMs = int(sec * 1000)
		}
	}
	maxevents := 128
	if maxObj != nil && maxObj != pytypes.Object(pytypes.None) {
		n, err := pytypes.MakeGoInt(maxObj)
		if err != nil {
			return nil, pytypes.ExceptionNewf(pytypes.TypeError,
				"poll() maxevents must be int")
		}
		if n <= 0 && n != -1 {
			return nil, pytypes.ExceptionNewf(pytypes.ValueError,
				"maxevents must be greater than 0, got %d", n)
		}
		if n > 0 {
			maxevents = n
		}
	}
	events := make([]syscall.EpollEvent, maxevents)
	n, err := syscall.EpollWait(e.fd, events, timeoutMs)
	if err != nil {
		return nil, syscallError(err)
	}
	out := pytypes.NewListSized(n)
	for i := 0; i < n; i++ {
		out.Items[i] = pytypes.Tuple{
			pytypes.Int(int(events[i].Fd)),
			pytypes.Int(events[i].Events),
		}
	}
	return out, nil
}
