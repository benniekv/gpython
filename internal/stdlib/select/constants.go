// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// select constants.

package pyselect

// selectConstants holds the select constants constants measured from CPython 3.15.3 on Linux.
var selectConstants = map[string]int{
	"EPOLLERR":       8,
	"EPOLLET":        2147483648,
	"EPOLLEXCLUSIVE": 268435456,
	"EPOLLHUP":       16,
	"EPOLLIN":        1,
	"EPOLLMSG":       1024,
	"EPOLLONESHOT":   1073741824,
	"EPOLLOUT":       4,
	"EPOLLPRI":       2,
	"EPOLLRDBAND":    128,
	"EPOLLRDHUP":     8192,
	"EPOLLRDNORM":    64,
	"EPOLLWAKEUP":    536870912,
	"EPOLLWRBAND":    512,
	"EPOLLWRNORM":    256,
	"EPOLL_CLOEXEC":  524288,
	"PIPE_BUF":       4096,
	"POLLERR":        8,
	"POLLHUP":        16,
	"POLLIN":         1,
	"POLLMSG":        1024,
	"POLLNVAL":       32,
	"POLLOUT":        4,
	"POLLPRI":        2,
	"POLLRDBAND":     128,
	"POLLRDHUP":      8192,
	"POLLRDNORM":     64,
	"POLLWRBAND":     512,
	"POLLWRNORM":     256,
}
