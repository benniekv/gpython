# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
# Golden output generated from CPython 3.15.3; byte-identical under python3.15 and bin/gpython.
"""Differential probe for the phase 63 Go accelerators.

Covers errno, _stat, posix, fcntl, grp, pwd, resource, termios, syslog, mmap,
select, _posixsubprocess and pty on Linux. Output is byte-identical under
CPython 3.15.3 and bin/gpython.
"""
import errno
import _stat
import fcntl
import grp
import mmap
import os
import posix
import pty
import pwd
import resource
import select
import select as _select
import shutil
import syslog
import tempfile
import termios
import _posixsubprocess

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except BaseException as e:
        print(label, "!", type(e).__name__, str(e))

for mod, name in [(errno, "errno"), (_stat, "_stat"), (fcntl, "fcntl"),
                  (grp, "grp"), (pwd, "pwd"), (resource, "resource"),
                  (termios, "termios"), (syslog, "syslog"), (mmap, "mmap"),
                  (select, "select"), (_posixsubprocess, "_posixsubprocess")]:
    print("surface", name, len(dir(mod)),
          sorted(n for n in dir(mod) if not n.startswith("__")),
          sorted(n for n in dir(mod) if n.startswith("__")))

print("errno_sample", errno.ENOENT, errno.EACCES, errno.EEXIST, errno.EINVAL,
      errno.EPIPE, errno.ENOTDIR, errno.EISDIR, errno.ENOSYS,
      errno.errorcode[errno.ENOENT], errno.errorcode[errno.EACCES],
      len(errno.errorcode))
print("_stat_consts", _stat.S_IFREG, _stat.S_IFDIR, _stat.S_IFLNK,
      _stat.S_IRUSR, _stat.S_IWUSR, _stat.S_IXUSR, _stat.S_IMODE(0o123456),
      _stat.S_IFMT(0o123456), _stat.filemode(0o040755),
      _stat.filemode(0o100644), _stat.filemode(0o1004755),
      _stat.filemode(0o102755), _stat.filemode(0o041777),
      _stat.filemode(0o120777), _stat.filemode(0o010644),
      _stat.filemode(0o060644), _stat.filemode(0o020644),
      _stat.filemode(0o140644), _stat.filemode(0))
print("grp_shape", [a for a in dir(grp.struct_group) if not a.startswith("__")])
print("grp_self", grp.getgrgid(os.getgid()).gr_gid == os.getgid(),
      grp.getgrgid(os.getgid()).gr_name == grp.getgrnam(
          grp.getgrgid(os.getgid()).gr_name).gr_name,
      isinstance(grp.getgrgid(os.getgid()).gr_mem, list))
show("grp_missing", lambda: grp.getgrnam("no-such-group-p63"))
print("pwd_shape", [a for a in dir(pwd.struct_passwd) if not a.startswith("__")])
print("pwd_self", pwd.getpwuid(os.getuid()).pw_uid == os.getuid(),
      pwd.getpwnam(pwd.getpwuid(os.getuid()).pw_name).pw_name ==
      pwd.getpwuid(os.getuid()).pw_name,
      pwd.getpwuid(os.getuid()).pw_dir == pwd.getpwnam(
          pwd.getpwuid(os.getuid()).pw_name).pw_dir)
show("pwd_missing", lambda: pwd.getpwnam("no-such-user-p63"))
print("resource_consts", resource.RLIMIT_NOFILE, resource.RLIMIT_CPU,
      resource.RUSAGE_SELF, resource.RUSAGE_CHILDREN,
      resource.RLIM_INFINITY > 0)
print("resource_limits", len(resource.getrlimit(resource.RLIMIT_NOFILE)),
      resource.getrlimit(resource.RLIMIT_NOFILE)[1] > 0,
      resource.getpagesize() > 0)
ru = resource.getrusage(resource.RUSAGE_SELF)
print("rusage_shape", len(ru), ru.ru_maxrss > 0, ru.ru_utime >= 0,
      [a for a in dir(resource.struct_rusage) if not a.startswith("__")])
show("resource_bad", lambda: resource.getrlimit(99999))
print("resource_error", resource.error is OSError)
print("termios_consts", termios.TCGETS, termios.TCSETS, termios.NCCS,
      termios.ECHO, termios.ICANON, termios.ISIG, termios.OPOST,
      termios.VMIN, termios.VTIME, termios.B9600,
      termios.tcflow.__name__)
print("termios_dir_count", len(dir(termios)))
print("termios_error", termios.error.__name__, termios.error.__module__,
      issubclass(termios.error, Exception))
print("syslog_masks", syslog.LOG_EMERG, syslog.LOG_ALERT, syslog.LOG_DEBUG,
      syslog.LOG_USER, syslog.LOG_DAEMON, syslog.LOG_PID, syslog.LOG_CONS,
      syslog.LOG_MASK(syslog.LOG_ERR), syslog.LOG_UPTO(syslog.LOG_WARNING),
      syslog.LOG_MASK(0), syslog.LOG_UPTO(0))
old = syslog.setlogmask(syslog.LOG_UPTO(syslog.LOG_ERR))
print("syslog_setlogmask", old, syslog.setlogmask(old), syslog.openlog is not None)
print("syslog_calls", repr(syslog.openlog("gpy63", syslog.LOG_PID, syslog.LOG_USER)),
      repr(syslog.syslog(syslog.LOG_INFO, "probe")), repr(syslog.closelog()))
print("mmap_consts", mmap.PAGESIZE, mmap.ALLOCATIONGRANULARITY,
      mmap.ACCESS_READ, mmap.ACCESS_WRITE, mmap.ACCESS_COPY, mmap.ACCESS_DEFAULT,
      mmap.MAP_SHARED, mmap.MAP_PRIVATE, mmap.MAP_ANONYMOUS,
      mmap.PROT_READ, mmap.PROT_WRITE, mmap.error is OSError)
a = mmap.mmap(-1, 16, access=mmap.ACCESS_WRITE)
print("mmap_anon", len(a), a.size(), a.tell(), a.read_byte() == 0)
a.seek(0); a.write(b"hello"); a.write_byte(ord("!"))
print("mmap_rw", a[:5], a.find(b"llo"), a.rfind(b"l"), a.move(0, 2, 3), a[:6])
a.seek(0); print("mmap_read", a.read(2), a.read_byte(), a.readline())
a.seek(0); a[0:3] = b"ABC"; print("mmap_item", a[:3], a[1])
show("mmap_oob", lambda: a.seek(-1, 0))
show("mmap_resize_shared", lambda: a.resize(32))
a.close(); print("mmap_closed", a.closed)
show("mmap_closed_read", lambda: a.read(1))
fd, path = tempfile.mkstemp()
os.write(fd, b"0123456789")
os.close(fd)
f = open(path, "r+b")
m = mmap.mmap(f.fileno(), 0)
print("mmap_file", len(m), m[0:4], m.find(b"89"), m.flush())
m.close(); f.close(); os.unlink(path)
show("mmap_empty", lambda: mmap.mmap(-1, 0))
show("mmap_badfd", lambda: mmap.mmap(99999, 4))

print("select_consts", select.POLLIN, select.POLLOUT, select.POLLERR,
      select.POLLHUP, select.POLLNVAL, select.EPOLLIN, select.EPOLLOUT,
      select.EPOLLERR, select.EPOLL_CLOEXEC, select.PIPE_BUF,
      select.error is OSError)
print("select_empty", select.select([], [], [], 0))
r, w = os.pipe()
os.write(w, b"x")
rr, ww, xx = select.select([r], [], [], 0)
print("select_pipe", rr == [r], ww, xx,
      select.select([], [w], [], 0)[1] == [w],
      select.select([r], [], [], 0.01)[0] == [r])
pol = select.poll()
print("poll_reg", pol.register(r, select.POLLIN),
      [(fd == r, mask) for fd, mask in pol.poll(0)],
      pol.modify(r, select.POLLIN | select.POLLHUP),
      [(fd == r, mask) for fd, mask in pol.poll(0)])
print("poll_unreg", pol.unregister(r), end=" ")
try:
    pol.unregister(r)
except Exception as e:
    print(type(e).__name__)
ep = select.epoll()
ep.register(r, select.EPOLLIN)
print("epoll", ep.closed, ep.fileno() >= 3,
      [(fd == r, bool(mask & select.EPOLLIN)) for fd, mask in ep.poll(0)])
ep.modify(r, select.EPOLLIN | select.EPOLLHUP)
print("epoll_mod", [(fd == r, bool(mask & select.EPOLLIN)) for fd, mask in ep.poll(0, 5)],
      ep.unregister(r))
ep.close()
print("epoll_closed", ep.closed)
show("epoll_closed_fd", lambda: ep.fileno())
os.close(r); os.close(w)

d = tempfile.mkdtemp(prefix="p63-acc-")
try:
    p = os.path.join(d, "f")
    open(p, "w").write("data")
    fd = os.open(p, os.O_RDONLY)
    print("fcntl_flags", fcntl.fcntl(fd, fcntl.F_GETFL) == os.O_RDONLY,
          fcntl.fcntl(fd, fcntl.F_GETFD))
    print("fcntl_setfd", repr(fcntl.fcntl(fd, fcntl.F_SETFD, fcntl.FD_CLOEXEC)),
          fcntl.fcntl(fd, fcntl.F_GETFD) == fcntl.FD_CLOEXEC)
    print("flock", repr(fcntl.flock(fd, fcntl.LOCK_EX | fcntl.LOCK_NB)),
          repr(fcntl.flock(fd, fcntl.LOCK_UN)))
    print("lockf", repr(fcntl.lockf(fd, fcntl.LOCK_UN)))
    show("lockf_bad", lambda: fcntl.lockf(fd, fcntl.LOCK_NB))
    show("fcntl_bad", lambda: fcntl.fcntl(99999, fcntl.F_GETFD))
    os.close(fd)
    # pty and termios
    master, slave = pty.openpty()
    attrs = termios.tcgetattr(slave)
    print("pty_attr", len(attrs), len(attrs[6]), isinstance(attrs[0], int),
          isinstance(attrs[4], int), isinstance(attrs[6][0], bytes))
    print("pty_winsize", repr(termios.tcsetwinsize(slave, (30, 100))),
          termios.tcgetwinsize(slave))
    print("pty_io", os.write(master, b"hi\n"), os.read(slave, 3))
    print("pty_calls", repr(termios.tcflush(slave, termios.TCIOFLUSH)),
          repr(termios.tcdrain(slave)))
    show("pty_pgrp", lambda: os.tcgetpgrp(slave))
    print("pty_sendbreak", repr(termios.tcsendbreak(slave, 0)))
    print("pty_tty", os.isatty(slave), os.ttyname(slave).startswith("/dev/pts/"))
    print("pty_pts", os.ptsname(master).startswith("/dev/pts/"),
          repr(os.grantpt(master)), repr(os.unlockpt(master)))
    os.close(master); os.close(slave)
    print("subprocess_surface", sorted(n for n in dir(_posixsubprocess)
                                       if not n.startswith("__")))
finally:
    shutil.rmtree(d, ignore_errors=True)
print("DONE")
