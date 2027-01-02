# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.
# Golden output generated from CPython 3.15.3; byte-identical under python3.15 and bin/gpython.

"""Differential probe for phase 63 os, posix, posixpath, errno and _stat.

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import errno
import _stat
import os
import posix
import posixpath
import stat
import sys
import tempfile

def show(label, fn):
    try:
        print(label, "=", repr(fn()))
    except BaseException as e:
        print(label, "!", type(e).__name__, str(e))

print("counts", len(dir(os)), len(dir(posix)), len(dir(posixpath)),
      len(dir(errno)), len(dir(_stat)))
for mod, name in [(os, "os"), (posix, "posix"), (posixpath, "posixpath"),
                  (errno, "errno"), (_stat, "_stat")]:
    print("public", name, sorted(n for n in dir(mod) if not n.startswith("__")))
    print("dunders", name, sorted(n for n in dir(mod) if n.startswith("__")))
print("os_name_consts", os.name, os.sep, os.altsep, os.pathsep, os.linesep,
      os.curdir, os.pardir, os.extsep, os.defpath, os.devnull)
print("os_error", os.error is OSError, posix.error is OSError,
      posix.stat_result is os.stat_result)
print("errno_values", errno.ENOENT, errno.EACCES, errno.EEXIST, errno.EINVAL,
      errno.EWOULDBLOCK == errno.EAGAIN, errno.errorcode[errno.ENOENT])
print("errno_all_int", all(isinstance(getattr(errno, n), int)
                          for n in dir(errno) if n.startswith("E")))
print("_stat", _stat.S_IMODE(0o100644), _stat.S_IFMT(0o100644),
      _stat.S_ISREG(0o100644), _stat.S_ISDIR(0o040755),
      _stat.S_ISLNK(0o120777), _stat.filemode(0o100644),
      _stat.filemode(0o104755), _stat.filemode(0o102755),
      _stat.filemode(0o041777), _stat.filemode(0o120777))
print("posixpath", posixpath.join("a", "b", "c"), posixpath.join("a", "/b"),
      posixpath.join("", "b"), posixpath.join("a", ""),
      posixpath.split("/a/b/c"), posixpath.split("/a/b/"),
      posixpath.split("/"), posixpath.basename("/a/b/c"),
      posixpath.dirname("/a/b/c"), posixpath.splitext("x.tar.gz"),
      posixpath.splitext(".bashrc"), posixpath.normpath("/a/./b/../c/"),
      posixpath.normpath("//a//b"), posixpath.normpath(""),
      posixpath.relpath("/a/b/c", "/a"), posixpath.commonpath(["/a/b", "/a/c"]),
      posixpath.isabs("/x"), posixpath.isabs("x"),
      posixpath.normcase("/A/B"), posixpath.samefile.__name__)
print("path_parts", posixpath.splitroot("/a/b"), posixpath.splitroot("//a/b"),
      posixpath.splitroot("///a/b"), posixpath.splitdrive("/a/b"))
print("expandvars", posixpath.expandvars("$HOME/x") != "$HOME/x",
      posixpath.expandvars("${NOPE_UNIQUE}/x"))

orig_cwd = os.getcwd()
d = tempfile.mkdtemp(prefix="p63-os-")
def norm(s):
    if isinstance(s, bytes):
        return s.replace(d.encode(), b"<tmp>")
    return str(s).replace(d, "<tmp>")
try:
    os.chdir(d)
    print("getcwd_norm", norm(os.getcwd()), norm(os.getcwdb()))
    print("argv_check", sys.argv[0].endswith(".py"))
    with open("a.txt", "w") as f:
        f.write("hello\nworld\n")
    with open("b.txt", "w") as f:
        f.write("other\n")
    print("listdir", sorted(os.listdir(".")), sorted(os.listdir(b".")) if False else sorted(os.listdir(b".")))
    with os.scandir(".") as it:
        entries = sorted((e.name, e.is_file(), e.is_dir(), e.is_symlink(),
                          norm(e.path), os.fspath(e)) for e in it)
    print("scandir", entries)
    st = os.stat("a.txt")
    print("stat_shape", len(st), st.st_size, stat.S_ISREG(st.st_mode),
          st.st_nlink >= 1, isinstance(st.st_atime, int),
          st.st_atime_ns == st.st_atime * 10**9 + st.st_atime_ns % 10**9,
          st[6] == st.st_size, st.st_mode == st[0])
    st2 = os.stat("a.txt", follow_symlinks=True)
    print("stat_eq", st.st_ino == st2.st_ino, st.st_dev == st2.st_dev)
    print("fstat", os.fstat(os.open("a.txt", os.O_RDONLY)).st_size)
    print("statvfs_shape", len(os.statvfs(".")), os.statvfs(".").f_bsize > 0,
          os.statvfs(".").f_namemax > 0)
    print("statkw", os.stat(path="a.txt").st_size)
    show("stat_missing", lambda: os.stat("missing"))
    show("stat_dirfd_bad", lambda: os.stat("a.txt", dir_fd=99999))
    show("stat_badpath", lambda: os.stat(1.5))
    print("access", os.access("a.txt", os.R_OK), os.access("a.txt", os.F_OK),
          os.access("missing", os.F_OK), os.access("a.txt", os.X_OK))
    print("exists", os.path.exists("a.txt"), os.path.exists("missing"),
          os.path.isfile("a.txt"), os.path.isdir("."), os.path.islink("a.txt"))
    os.mkdir("sub")
    print("mkdir", sorted(os.listdir(".")))
    show("mkdir_exists", lambda: os.mkdir("sub"))
    os.makedirs("deep/x/y", exist_ok=True)
    print("makedirs", sorted(os.listdir("deep")), sorted(os.listdir("deep/x")))
    os.rename("b.txt", "c.txt")
    print("rename", os.path.exists("b.txt"), os.path.exists("c.txt"))
    os.replace("c.txt", "b.txt")
    print("replace", sorted(os.listdir(".")))
    os.link("a.txt", "hard.txt")
    print("link", os.path.exists("hard.txt"), os.stat("hard.txt").st_nlink)
    os.symlink("a.txt", "sym.txt")
    print("symlink", os.readlink("sym.txt"), os.path.islink("sym.txt"),
          os.path.isfile("sym.txt"), os.lstat("sym.txt").st_mode != os.stat("sym.txt").st_mode)
    print("readlink_bytes", os.readlink(b"sym.txt"), os.readlink("sym.txt"))
    show("readlink_missing", lambda: os.readlink("nope"))
    os.unlink("hard.txt")
    os.remove("sym.txt")
    print("removed", sorted(os.listdir(".")))
    os.chmod("a.txt", 0o600)
    print("chmod", stat.S_IMODE(os.stat("a.txt").st_mode))
    print("utime", os.utime("a.txt", (1000000000, 1000000000)),
          os.stat("a.txt").st_atime, os.stat("a.txt").st_mtime)
    print("utime_ns", os.utime("a.txt", ns=(2000000000, 3000000000)),
          os.stat("a.txt").st_atime_ns, os.stat("a.txt").st_mtime_ns)
    print("truncate", os.truncate("a.txt", 3), os.stat("a.txt").st_size)
    fd = os.open("a.txt", os.O_RDWR)
    print("fd_io", os.read(fd, 10), os.write(fd, b"XY"), os.lseek(fd, 0, os.SEEK_SET),
          os.read(fd, 10), os.pread(fd, 2, 1), os.pwrite(fd, b"Z", 0), os.lseek(fd, 0, 0),
          os.read(fd, 10))
    os.ftruncate(fd, 4)
    print("ftruncate", os.fstat(fd).st_size, os.isatty(fd))
    os.fsync(fd)
    os.fdatasync(fd)
    print("flags", os.get_inheritable(fd), os.set_inheritable(fd, False),
          os.get_inheritable(fd), os.get_blocking(fd), os.set_blocking(fd, False),
          os.get_blocking(fd))
    os.set_blocking(fd, True)
    os.set_inheritable(fd, True)
    print("fd_reuse", os.get_inheritable(fd), os.get_blocking(fd))
    os.close(fd)
    show("close_bad", lambda: os.close(-1))
    r, w = os.pipe()
    os.write(w, b"abc")
    print("pipe", os.read(r, 3), os.isatty(r))
    os.close(r); os.close(w)
    r, w = os.pipe2(os.O_NONBLOCK)
    print("pipe2", os.get_blocking(r), os.get_blocking(w))
    os.close(r); os.close(w)
    fd = os.open("a.txt", os.O_RDONLY)
    fd2 = os.dup(fd)
    print("dup", os.fstat(fd2).st_size)
    os.close(fd2); os.close(fd)
    print("umask", isinstance(os.umask(0o022), int), os.umask(0o022) == 0o022)
    print("getpid", os.getpid() > 0, os.getppid() > 0, os.getuid() >= 0,
          os.geteuid() >= 0, os.getgid() >= 0, os.getegid() >= 0)
    print("getpgrp", os.getpgrp() > 0, os.getpgid(0) == os.getpgrp())
    u = os.uname()
    print("uname", len(u), u.sysname, bool(u.nodename), bool(u.release),
          bool(u.version), u.machine)
    t = os.times()
    print("times", len(t), t[0] >= 0, t[1] >= 0, t.elapsed > 0)
    print("loadavg", len(os.getloadavg()), all(x >= 0 for x in os.getloadavg()))
    print("cpu_count", os.cpu_count() >= 1)
    print("strerror", os.strerror(errno.ENOENT), os.strerror(9999))
    print("putenv", os.putenv("GPY63", "v1"), os.getenv("GPY63"),
          os.environ.get("GPY63"))
    print("environ_set", os.environ.__setitem__("GPY63", "v2") is None,
          os.getenv("GPY63"), os.environb.get(b"GPY63"))
    print("unsetenv", os.unsetenv("GPY63"), os.getenv("GPY63"))
    print("walk", sorted((norm(root), sorted(dirs), sorted(files))
                         for root, dirs, files in os.walk(".")))
    print("getcwdb", norm(os.getcwdb()))
    print("major_minor", os.major(0x1234), os.minor(0x1234),
          os.makedev(1, 2), os.major(os.makedev(1, 2)), os.minor(os.makedev(1, 2)))
    print("path_normpath", posix._path_normpath("/a/./b/../c/"),
          posix._path_normpath("//a//b/"), posix._path_normpath(""))
    print("path_splitroot", posix._path_splitroot_ex("/a/b"),
          posix._path_splitroot_ex("//a/b"), posix._path_splitroot_ex("a/b"))
    print("fd_bad", end=" ")
    try:
        os.read(99999, 1)
    except OSError as e:
        print(type(e).__name__, e.errno, repr(str(e)))
    print("errno_err", end=" ")
    try:
        os.stat("missing-file")
    except OSError as e:
        print(type(e).__name__, e.errno, e.filename, repr(str(e)))
    print("error_isinstance", isinstance(OSError(errno.ENOENT, "x"),
                                       FileNotFoundError))
    print("spawn_error", end=" ")
    try:
        os.chdir(1)
    except Exception as e:
        print(type(e).__name__)
finally:
    os.chdir(orig_cwd)
    import shutil
    shutil.rmtree(d, ignore_errors=True)
print("DONE")
