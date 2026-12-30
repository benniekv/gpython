"""Differential probe for the _io accelerator and the io module (phase 52).

Exercises BytesIO, StringIO, FileIO over a temporary file, the buffered
classes, TextIOWrapper encoding/errors/newline handling, open() modes and
error texts, closed/readable/writable/seekable, context managers, iteration
and the io.IOBase subclass checks. Output is byte-identical under CPython
3.15.2, CPython 3.15.3 and gpython.

The temporary directory path is normalised to <tmp> so the two interpreters'
different temp naming cannot show up in error texts.
"""
import io
import _io
import os
import tempfile

tmp = tempfile.mkdtemp()
p = tmp + '/f.txt'


def clean(text):
    return text.replace(tmp, '<tmp>')


def show(label, fn):
    try:
        value = fn()
        print(label, 'OK', value)
    except Exception as exc:
        print(label, 'ERR', type(exc).__name__, repr(clean(str(exc))))


# ---------------------------------------------------------------- BytesIO
b = io.BytesIO(b'abcdef')
print('b type', type(b).__name__, type(b).__module__)
print('b attrs?', hasattr(b, 'name'), hasattr(b, 'encoding'), hasattr(b, 'mode'))
print('b read2', b.read(2), b.tell())
print('b readline', io.BytesIO(b'one\ntwo\nthree').readline())
print('b readlines', io.BytesIO(b'one\ntwo\n').readlines())
print('b readlines hint', io.BytesIO(b'one\ntwo\nthree\n').readlines(4))
print('b rwl', io.BytesIO(b'a\nb\n').readline(2), io.BytesIO(b'a\nb\n').readlines(2))
show('b init str', lambda: io.BytesIO('abc'))
show('b write str', lambda: io.BytesIO().write('abc'))
show('b write int', lambda: io.BytesIO().write(3))
show('b seek neg', lambda: io.BytesIO(b'abc').seek(-1))
show('b seek whence bad', lambda: io.BytesIO(b'abc').seek(0, 5))
show('b seek whence2 neg', lambda: io.BytesIO(b'abc').seek(-5, 2))
d = io.BytesIO(b'abc')
d.seek(-1, 2)
print('seek end', d.tell())
d = io.BytesIO(b'abcdef')
d.seek(2)
print('trunc none', d.truncate(), d.getvalue(), d.tell())
d = io.BytesIO(b'abcdef')
print('trunc 2', d.truncate(2), d.getvalue(), d.tell())
d = io.BytesIO(b'abc')
d.seek(5)
print('overwrite', d.write(b'Z'), d.getvalue())
d = io.BytesIO(b'abc')
d.close()
print('closed', d.closed)
show('closed read', lambda: d.read())
show('closed getvalue', lambda: d.getvalue())
show('closed tell', lambda: d.tell())
show('closed seekable', lambda: d.seekable())
print('closed close again', d.close())
d = io.BytesIO(b'abc')
print('iter', [x for x in d])
print('enter is', (lambda x: x.__enter__() is x)(io.BytesIO()))
d = io.BytesIO(b'abc')
print('enter attr', d.__enter__ is not None)

# ---------------------------------------------------------------- StringIO
s = io.StringIO('abc')
print('s type', type(s).__name__, type(s).__module__)
print('s read', s.read(), s.tell())
print('s attrs', hasattr(s, 'name'), hasattr(s, 'encoding'), hasattr(s, 'errors'), hasattr(s, 'newlines'))
print('s vals', s.encoding, s.errors, s.newlines, s.line_buffering)
s = io.StringIO('a\nb\n')
print('s rl', s.readline(), s.tell())
print('s rest', s.read())
print('s newlines', s.newlines)
show('s init bytes', lambda: io.StringIO(b'abc'))
show('s write bytes', lambda: io.StringIO().write(b'abc'))
show('s write int', lambda: io.StringIO().write(3))
show('s newline bad', lambda: io.StringIO(newline='x'))
s = io.StringIO('abc')
s.close()
print('s closed', s.closed)
show('s closed read', lambda: s.read())
show('s closed getvalue', lambda: s.getvalue())
show('s closed flush', lambda: s.flush())
s = io.StringIO('abc')
s.seek(1)
print('s trunc none', s.truncate(), s.getvalue(), s.tell())
s = io.StringIO('abcdef')
print('s trunc 2', s.truncate(2), s.getvalue(), s.tell())
s = io.StringIO('a\r\nb\rc\n')
print('s univ', s.newlines, [line for line in s])
s = io.StringIO('x', newline='\r\n')
s.write('a\nb')
print('s nl write', repr(s.getvalue()))

# ---------------------------------------------------------- open modes/types
f = open(p, 'w')
print('open w type', type(f).__name__, f.name == p, f.mode, f.closed,
      f.readable(), f.writable(), f.seekable())
f.write('hi\nthere\n')
print('open tell', f.tell())
f.close()
print('open closed', f.closed)
show('open closed read', lambda: f.read())
show('open closed write', lambda: f.write('x'))
show('open closed flush', lambda: f.flush())
f = open(p, 'rb')
print('open rb type', type(f).__name__, f.name == p, f.mode,
      hasattr(f, 'encoding'), f.readable(), f.writable(), f.seekable())
print('rb read', f.read())
f.close()
f = open(p, 'r+')
print('open r+ type', type(f).__name__, f.mode)
print('r+ read', f.read())
f.write('X')
f.close()
print('file after r+', open(p, 'rb').read())
f = open(p, 'rb', buffering=0)
print('open rb buffering0 type', type(f).__name__, f.name == p, f.mode)
f.close()
show('open wb encoding', lambda: open(p, 'wb', encoding='utf-8'))
show('open w newline bad', lambda: open(p, 'w', newline='bogus'))
show('open rw', lambda: open(p, 'rw'))
show('open empty mode', lambda: open(p, ''))
show('open mode tb', lambda: open(p, 'tb'))
show('open mode rbb', lambda: open(p, 'rbb'))
show('open missing', lambda: open('missing-p52-file.bin', 'rb'))
show('open dir', lambda: open(tmp, 'rb'))
show('open x exists', lambda: open(p, 'x'))
show('open w encoding nope', lambda: open(p, 'w', encoding='nope'))
print('after failed enc trunc', repr(open(p, 'rb').read()))
show('open text buffering 0', lambda: open(p, 'r', buffering=0))
show('open closefd false path', lambda: open(p, 'r', closefd=False))
f = open(p, 'a')
f.write('append\n')
f.close()
print('append content', open(p, 'rb').read())
f = open(p, 'r')
print('newline default lines', [repr(f.readline()) for _ in range(3)], repr(f.newlines))
f.close()
f = open(p, 'r', newline='')
print('newline empty', [repr(f.readline()) for _ in range(3)], repr(f.newlines))
f.close()

# ---------------------------------------------------------------- FileIO
fo = io.FileIO(p, 'r')
print('FileIO', type(fo).__name__, fo.name == p, fo.mode, fo.readable(),
      fo.writable(), fo.seekable(), fo.closed)
print('FileIO read', fo.read(2), fo.tell())
fo.close()
show('FileIO write on r', lambda: io.FileIO(p, 'r').write(b'x'))
show('FileIO read on w', lambda: io.FileIO(tmp + '/w.bin', 'w').read())
show('FileIO str write', lambda: io.FileIO(tmp + '/w.bin', 'w').write('x'))
show('FileIO missing', lambda: io.FileIO('missing-p52-file.bin', 'r'))
show('FileIO bad mode', lambda: io.FileIO(p, 'rw'))
show('FileIO tb', lambda: io.FileIO(p, 'tb'))
print('FileIO modes', io.FileIO(p, 'r+').mode, io.FileIO(p, 'a').mode,
      io.FileIO(p, 'w+').mode)
fo = io.FileIO(p, 'r')
print('FileIO isatty', fo.isatty(), 'fileno', isinstance(fo.fileno(), int))
fo.close()
fo = io.FileIO(p, 'r')
fo.close()
show('fo closed read', lambda: fo.read())
show('fo closed flush', lambda: fo.flush())
show('FileIO closefd false path', lambda: io.FileIO(p, 'r', closefd=False))

# ---------------------------------------------------------------- Buffered
raw = io.FileIO(p, 'rb')
br = io.BufferedReader(raw, 4)
print('BufferedReader type', type(br).__name__, br.readable(), br.writable(),
      br.seekable(), br.tell(), br.peek(2), br.tell())
print('br read', br.read(3), br.tell())
print('br read all', br.read())
print('br read eof', br.read(1), br.read(), br.tell())
br.seek(0)
print('br seek', br.tell(), br.read(2))
br.close()
print('br closed', br.closed, raw.closed)
raw = io.FileIO(tmp + '/out.bin', 'wb')
bw = io.BufferedWriter(raw, 4)
print('BufferedWriter', type(bw).__name__, bw.readable(), bw.writable(),
      bw.seekable(), bw.tell())
print('bw write', bw.write(b'ab'), bw.tell())
print('bw write2', bw.write(b'cde'), bw.tell())
bw.flush()
print('bw flushed raw', raw.tell())
bw.close()
print('bw closed', bw.closed, raw.closed)
print('out', open(tmp + '/out.bin', 'rb').read())
raw = io.FileIO(tmp + '/rw.bin', 'w+b')
brt = io.BufferedRandom(raw, 4)
print('BufferedRandom', type(brt).__name__, brt.readable(), brt.writable(),
      brt.seekable(), brt.tell())
brt.write(b'hello')
print('brt tell', brt.tell())
brt.seek(0)
print('brt read', brt.read())
brt.close()
r1 = io.BytesIO(b'abc')
w1 = io.BytesIO()
pair = io.BufferedRWPair(r1, w1, 4)
print('BufferedRWPair', type(pair).__name__, pair.readable(), pair.writable(),
      pair.seekable(), pair.read(2), pair.write(b'xy'))
pair.flush()
print('pair out', w1.getvalue())
pair.close()
print('pair closed', pair.closed, r1.closed, w1.closed)
buf = io.BytesIO(b'abc')
br2 = io.BufferedReader(buf)
print('br name?', hasattr(br2, 'name'), 'mode?', hasattr(br2, 'mode'),
      'raw is buf', br2.raw is buf)
br2.close()
show('br closed read', lambda: br2.read())
bw2 = io.BufferedWriter(io.BytesIO())
show('bw read', lambda: bw2.read())
bw2.close()
show('bw closed write', lambda: bw2.write(b'x'))

# ---------------------------------------------------------------- TextIOWrapper
raw = io.BytesIO('caf\u00e9\n\u20ac\n'.encode('utf-8'))
tw = io.TextIOWrapper(raw, encoding='utf-8')
print('TIW', type(tw).__name__, tw.encoding, tw.errors, tw.newlines,
      tw.line_buffering, tw.write_through, tw.readable(), tw.writable(),
      tw.seekable())
print('TIW read2', repr(tw.read(2)), repr(tw.tell()))
print('TIW rl', repr(tw.readline()), repr(tw.newlines))
print('TIW rest', repr(tw.read()), repr(tw.newlines))
tw.close()
print('TIW closed', tw.closed, raw.closed)
show('TIW closed write', lambda: tw.write('x'))
buf = io.BytesIO()
tw = io.TextIOWrapper(buf, encoding='ascii', newline='\r\n')
tw.write('a\nb\n')
tw.flush()
print('TIW nl out', buf.getvalue(), tw.tell())
d = tw.detach()
print('detach', d is buf)
show('detached closed', lambda: tw.closed)
show('detached read', lambda: tw.read())
show('TIW bad enc', lambda: io.TextIOWrapper(io.BytesIO(), encoding='nope'))
show('TIW bad newline', lambda: io.TextIOWrapper(io.BytesIO(), newline='bogus'))
show('TIW write bytes', lambda: io.TextIOWrapper(io.BytesIO()).write(b'x'))
show('TIW write int', lambda: io.TextIOWrapper(io.BytesIO()).write(3))
tw2 = io.TextIOWrapper(io.BytesIO(b'caf\xe9'), encoding='utf-8')
show('TIW strict decode', lambda: tw2.read())
tw3 = io.TextIOWrapper(io.BytesIO(b'caf\xe9'), encoding='utf-8', errors='replace')
print('TIW replace', repr(tw3.read()))
buf = io.BytesIO()
tw4 = io.TextIOWrapper(buf, encoding='ascii', errors='replace')
print('TIW enc replace', tw4.write('caf\u00e9'), end=' ')
tw4.flush()
print(buf.getvalue())
tw4.close()
buf = io.BytesIO(b'a\r\nb\rc\nd')
tw = io.TextIOWrapper(buf, encoding='utf-8')
print('univ lines', [repr(tw.readline()) for _ in range(4)], repr(tw.newlines))
tw.close()
buf = io.BytesIO(b'a\r\nb\rc\nd')
tw = io.TextIOWrapper(buf, encoding='utf-8', newline='')
print('univ empty', [repr(tw.readline()) for _ in range(4)], repr(tw.newlines))
tw.close()
buf = io.BytesIO(b'a\r\nb\rc\nd')
tw = io.TextIOWrapper(buf, encoding='utf-8', newline='\n')
print('univ lf', [repr(tw.readline()) for _ in range(4)], repr(tw.newlines))
tw.close()
buf = io.BytesIO(b'a\r\nb\rc\nd')
tw = io.TextIOWrapper(buf, encoding='utf-8', newline='\r')
print('univ cr', [repr(tw.readline()) for _ in range(4)], repr(tw.newlines))
tw.close()
buf = io.BytesIO(b'a\r\nb\rc\nd')
tw = io.TextIOWrapper(buf, encoding='utf-8', newline='\r\n')
print('univ crlf', [repr(tw.readline()) for _ in range(4)], repr(tw.newlines))
tw.close()
buf = io.BytesIO(b'a\r\nb\rc\nd')
tw = io.TextIOWrapper(buf, encoding='utf-8')
print('univ readall', repr(tw.read()), repr(tw.newlines))
tw.close()
buf = io.BytesIO(b'a\r\nb\r\nc')
tw = io.TextIOWrapper(buf, encoding='utf-8')
print('read sizes', repr(tw.read(2)), repr(tw.read(1)), repr(tw.read(3)), repr(tw.read()))
tw.close()
buf = io.BytesIO(b'a\nb\nc')
tw = io.TextIOWrapper(buf, encoding='utf-8')
print('iter text', [repr(x) for x in tw])
tw.close()
with io.BytesIO(b'x') as cm:
    print('enter', cm is not None, cm.read())
print('after with closed', cm.closed)

# ---------------------------------------------------------------- io checks
print('sub checks', issubclass(io.BytesIO, io.BufferedIOBase),
      isinstance(io.BytesIO(), io.BufferedIOBase),
      isinstance(io.BytesIO(), io.IOBase),
      issubclass(io.StringIO, io.TextIOBase),
      issubclass(io.FileIO, io.RawIOBase),
      issubclass(io.IOBase, _io._IOBase))
print('type names', io.IOBase.__name__, io.RawIOBase.__name__,
      io.BufferedIOBase.__name__, io.TextIOBase.__name__, io.BytesIO.__module__)
print('exception', io.UnsupportedOperation.__name__,
      issubclass(io.UnsupportedOperation, OSError),
      issubclass(io.UnsupportedOperation, ValueError))
u = io.UnsupportedOperation('msg')
print('unsupported str', str(u))
print('text_encoding', io.text_encoding(None), io.text_encoding('utf-8'),
      io.text_encoding(1))
print('open_code', type(io.open_code(p)).__name__)
print('SEEK', io.SEEK_SET, io.SEEK_CUR, io.SEEK_END, io.DEFAULT_BUFFER_SIZE)
print('all', io.__all__)

import abc
class ProbeABC(metaclass=abc.ABCMeta):
    pass
class ProbeImpl:
    pass
ProbeABC.register(ProbeImpl)
print('abc register', issubclass(ProbeImpl, ProbeABC), isinstance(ProbeImpl(), ProbeABC))

for name in os.listdir(tmp):
    os.remove(tmp + '/' + name)
os.rmdir(tmp)
