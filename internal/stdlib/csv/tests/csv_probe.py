# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import _csv, csv
def show(label, fn):
    try: print(label, '=>', repr(fn()))
    except Exception as e: print(label, 'ERR', type(e).__name__, str(e))
class W:
    def __init__(self): self.buf = []
    def write(self, s):
        self.buf.append(s)
        return len(s)
print('names', _csv.reader.__name__, _csv.writer.__name__)
print('Reader Type', type(_csv.Reader).__name__, _csv.Reader.__name__, _csv.Reader.__module__)
print('Writer Type', type(_csv.Writer).__name__, _csv.Writer.__name__, _csv.Writer.__module__)
print('Dialect', type(_csv.Dialect).__name__, _csv.Dialect.__name__, _csv.Dialect.__module__)
print('Error', type(_csv.Error).__name__, _csv.Error.__name__, _csv.Error.__module__, _csv.Error.__mro__)
print('consts', _csv.QUOTE_MINIMAL, _csv.QUOTE_ALL, _csv.QUOTE_NONNUMERIC, _csv.QUOTE_NONE, _csv.QUOTE_STRINGS, _csv.QUOTE_NOTNULL)
show('Reader()', lambda: _csv.Reader([]))
show('Writer()', lambda: _csv.Writer(W()))
d = _csv.Dialect()
print('dialect attrs', [(n, getattr(d,n)) for n in ['delimiter','quotechar','escapechar','doublequote','skipinitialspace','lineterminator','quoting','strict']])
show('dialect set', lambda: setattr(d,'delimiter',';'))
show('register badname', lambda: _csv.register_dialect(3))
show('get unknown', lambda: _csv.get_dialect('nope'))
show('unreg unknown', lambda: _csv.unregister_dialect('nope'))
print('dialects', _csv.list_dialects())
show('field get', lambda: _csv.field_size_limit())
show('field set', lambda: (_csv.field_size_limit(100), _csv.field_size_limit(), _csv.field_size_limit(131072)))
show('field bad', lambda: _csv.field_size_limit('x'))
show('reader0', lambda: _csv.reader())
show('reader badkw', lambda: _csv.reader([], foo=1))
show('reader bad delim', lambda: _csv.reader([], delimiter='ab'))
show('reader bad quote', lambda: _csv.reader([], quotechar=''))
show('reader bad quoting', lambda: _csv.reader([], quoting=9))
show('reader bad quoting2', lambda: _csv.reader([], quoting='x'))
show('reader bad lineterm', lambda: _csv.reader([], lineterminator=1))
show('reader quote None', lambda: [(n,getattr(_csv.reader([], quotechar=None).dialect,n)) for n in ['quotechar']])
show('reader bad dialect name', lambda: _csv.reader([], dialect='nope'))
show('writer0', lambda: _csv.writer())
show('writer badfile', lambda: _csv.writer(3))
show('writer badkw', lambda: _csv.writer(W(), foo=1))
# reader rows
show('rows basic', lambda: list(_csv.reader(['a,b','c,d'])))
show('rows nl', lambda: list(_csv.reader(['a,b\n','c,d\n'])))
show('rows multiline', lambda: list(_csv.reader(['a,"b\n','c",d\n'])))
r = _csv.reader(['a,"b\n','c",d\n','e,f\n'])
print('row1', next(r), r.line_num)
print('row2', next(r), r.line_num)
print('dir reader', sorted(n for n in dir(r) if not n.startswith('__')))
show('unterm', lambda: list(_csv.reader(['a,"b'])))
show('unterm strict', lambda: list(_csv.reader(['a,"b'], strict=True)))
show('garbage quote', lambda: list(_csv.reader(['a,"b"x'], strict=True)))
show('garbage quote ns', lambda: list(_csv.reader(['a,"b"x'], strict=False)))
show('blank', lambda: list(_csv.reader(['','a'])))
show('empty fields', lambda: list(_csv.reader(['1,,2\n','""\n','a,""\n'])))
show('newline embedded', lambda: list(_csv.reader(['a,b\nc,d\n'])))
show('crlf embedded', lambda: list(_csv.reader(['a,b\r\nc,d'])))
show('skipspace', lambda: list(_csv.reader(['a, b'], skipinitialspace=True)))
show('doublequote', lambda: list(_csv.reader(['a,"b""c"'])))
show('escape quoted', lambda: list(_csv.reader(['a,"b\\"c"'], escapechar='\\')))
show('none quote', lambda: list(_csv.reader(['a,b"c'], quoting=_csv.QUOTE_NONE)))
show('none escape', lambda: list(_csv.reader(['a,b\\,c'], quoting=_csv.QUOTE_NONE, escapechar='\\')))
show('nonnumeric', lambda: list(_csv.reader(['1,2.5,abc\n'], quoting=_csv.QUOTE_NONNUMERIC)))
show('nonnumeric2', lambda: list(_csv.reader(['1,"2",\n'], quoting=_csv.QUOTE_NONNUMERIC)))
show('strings reader', lambda: list(_csv.reader(['a,"b"\n'], quoting=_csv.QUOTE_STRINGS)))
show('notnull reader', lambda: list(_csv.reader(['a,"b"\n'], quoting=_csv.QUOTE_NOTNULL)))
old = _csv.field_size_limit(5)
try:
    show('fieldlimit', lambda: list(_csv.reader(['abcdefg'])))
finally:
    _csv.field_size_limit(old)
# dialects from csv module
print('csv dialects', _csv.list_dialects())
ex = _csv.get_dialect('excel')
print('excel', [(n,getattr(ex,n)) for n in ['delimiter','quotechar','escapechar','doublequote','skipinitialspace','lineterminator','quoting','strict']], type(ex).__name__, type(ex).__module__)
print('dir dialect inst', sorted(n for n in dir(ex) if not n.startswith('__')))
print('dir dialect type', sorted(n for n in dir(_csv.Dialect) if not n.startswith('__')))
class E:
    delimiter=';'; quotechar="'"; escapechar=None; doublequote=False; skipinitialspace=True; lineterminator='\n'; quoting=1
_csv.register_dialect('mine', E)
print('mine', _csv.list_dialects(), [(n,getattr(_csv.get_dialect('mine'),n)) for n in ['delimiter','quotechar','doublequote','skipinitialspace','lineterminator','quoting']])
_csv.unregister_dialect('mine')
print('after unreg', _csv.list_dialects())
# writer
show('write row', lambda: (lambda o: (lambda w: (w.writerow(['a','b,c','x"y']), o.buf))( _csv.writer(o)))(W()))
show('write row ret', lambda: _csv.writer(W()).writerow(['abc']))
show('write rows', lambda: (lambda o: (lambda w: (w.writerows([[1,2],[True,None]]), o.buf))(_csv.writer(o)))(W()))
show('write nonseq', lambda: _csv.writer(W()).writerow(3))
show('write rows nonseq', lambda: _csv.writer(W()).writerows(3))
for kw, row in [
    ({'quoting':_csv.QUOTE_ALL}, ['a','b']),
    ({'quoting':_csv.QUOTE_NONNUMERIC}, ['a',1,2.5,None,True]),
    ({'quoting':_csv.QUOTE_STRINGS}, ['a',1,None,2.5,True]),
    ({'quoting':_csv.QUOTE_NOTNULL}, ['a',1,None,2.5,True]),
    ({'lineterminator':'\n'}, ['a','b']),
    ({'delimiter':';'}, ['a;b','c']),
    ({'doublequote':False,'escapechar':'\\'}, ['a,b','c"d','e\\f']),
    ({'quoting':_csv.QUOTE_ALL,'escapechar':'\\'}, ['e\\f','c"d']),
    ({'quoting':_csv.QUOTE_NONE,'escapechar':'\\'}, ['a,b','c"d','e\\f','x\ny']),
]:
    o = W(); wr = _csv.writer(o, **kw); wr.writerow(row)
    print('write', kw, [x for x in o.buf])
show('write none noesc', lambda: (lambda o: _csv.writer(o, quoting=_csv.QUOTE_NONE).writerow(['a,b']))(W()))
o=W(); wr=_csv.writer(o)
print('writer dir', sorted(n for n in dir(wr) if not n.startswith('__')))
# csv module wrappers
print('csv all', len(csv.__all__), sorted(csv.__all__))
print('dictreader', list(csv.DictReader(['a,b\n','1,2\n'])))
print('dictwriter', (lambda o: (csv.DictWriter(o, ['a','b']).writeheader(), csv.DictWriter(o, ['a','b']).writerow({'a':1,'b':2}), o.buf))(W()))
print('sniffer', csv.Sniffer().sniff('a;b\n1;2\n').delimiter)
print('hasheader', csv.Sniffer().has_header('a,b\n1,2\n3,4\n'))
