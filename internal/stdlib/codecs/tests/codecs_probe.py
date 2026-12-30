"""Differential probe for the _codecs accelerator, codecs and encodings (phase 53).

Exercises the codec registry, the stateless codec primitives, the charmap and
escape codecs, the error handlers, the codecs helper classes and open() text
round trips. Output is byte-identical under CPython 3.15.2, CPython 3.15.3 and
gpython.
"""
import codecs
import _codecs
import tempfile

FAILS = []


def show(label, fn):
    try:
        value = fn()
        print(label, '->', repr(value))
    except Exception as exc:
        print(label, 'ERR', type(exc).__name__, repr(str(exc)))


# ------------------------------------------------------------ _codecs surface
print('dir', sorted(n for n in dir(_codecs) if not n.startswith('__')))

print('lookup_error names', [
    codecs.lookup_error(name).__name__
    for name in ['strict', 'ignore', 'replace', 'backslashreplace',
                 'xmlcharrefreplace', 'namereplace', 'surrogateescape',
                 'surrogatepass']])
show('lookup_error bogus', lambda: codecs.lookup_error('bogus'))
show('lookup_error none', lambda: codecs.lookup_error(None))
show('lookup none', lambda: codecs.lookup(None))
show('lookup unknown', lambda: codecs.lookup('nope'))
show('lookup empty', lambda: codecs.lookup(''))

# Encodings the carried language-independent modules provide.
for name in ['utf-8', 'UTF8', 'ascii', 'US-ASCII', 'latin-1', 'iso-8859-1',
             'iso8859-1', 'utf-16', 'utf-32', 'utf-7', 'cp1250', 'cp1251',
             'cp1252', 'cp1253', 'cp1254', 'cp1256', 'cp1257', 'cp1258',
             'cp037', 'cp273', 'cp500', 'cp874', 'cp1006', 'cp1026',
             'iso8859_1', 'iso8859_2', 'iso8859_5', 'iso8859_7', 'iso8859_15',
             'koi8_r', 'koi8_u', 'mac_roman', 'mac_cyrillic', 'ptcp154',
             'utf_8_sig']:
    show('lookup ' + name, lambda name=name: codecs.lookup(name).name)

show('cp1252 encode', lambda: '€'.encode('cp1252'))
show('cp1252 decode', lambda: b'\xe9\x80'.decode('cp1252'))
show('cp1250 euro', lambda: '€'.encode('cp1250'))
show('cp1251 encode', lambda: 'Привет'.encode('cp1251'))
show('cp1251 decode', lambda: b'\xcf\xf0\xe8\xe2\xe5\xf2'.decode('cp1251'))
show('iso8859_2 encode', lambda: 'č'.encode('iso8859_2'))
show('koi8_r encode', lambda: 'Привет'.encode('koi8_r'))
show('mac_roman encode', lambda: 'é'.encode('mac_roman'))
show('utf_8_sig encode', lambda: 'hé'.encode('utf-8-sig'))
show('utf_8_sig decode', lambda: b'\xef\xbb\xbfh\xc3\xa9'.decode('utf-8-sig'))
show('utf-16 encode', lambda: 'ab'.encode('utf-16'))
show('utf-16 decode', lambda: b'\xff\xfea\x00b\x00'.decode('utf-16'))
show('utf-16-le encode', lambda: 'ab'.encode('utf-16-le'))
show('utf-32 encode', lambda: 'ab'.encode('utf-32'))
show('utf-32 decode', lambda: b'\xff\xfe\x00\x00a\x00\x00\x00'.decode('utf-32'))

# --------------------------------------------------------- _codecs direct calls
show('utf_8_encode', lambda: _codecs.utf_8_encode('aé😀'))
show('utf_8_decode', lambda: _codecs.utf_8_decode(b'a\xc3\xa9'))
show('utf_8_decode bad', lambda: _codecs.utf_8_decode(b'\xff'))
show('utf_8_decode partial', lambda: _codecs.utf_8_decode(b'a\xc3', 'strict', False))
show('utf_8_decode partial final', lambda: _codecs.utf_8_decode(b'a\xc3', 'strict', True))
show('utf_8_decode repl', lambda: _codecs.utf_8_decode(b'a\xffb', 'replace'))
show('utf_8_decode overlong', lambda: _codecs.utf_8_decode(b'\xe0\x80\x80'))
show('utf_8_decode surrogate', lambda: _codecs.utf_8_decode(b'\xed\xa0\x80'))
show('utf_8_decode 4byte bad', lambda: _codecs.utf_8_decode(b'\xf0\x9fA'))
show('ascii_encode', lambda: _codecs.ascii_encode('aé€'))
show('ascii_encode replace', lambda: _codecs.ascii_encode('aé€', 'replace'))
show('ascii_encode ignore', lambda: _codecs.ascii_encode('aé€', 'ignore'))
show('ascii_encode backslash', lambda: _codecs.ascii_encode('aé€', 'backslashreplace'))
show('ascii_encode xml', lambda: _codecs.ascii_encode('aé€', 'xmlcharrefreplace'))
show('ascii_encode namereplace', lambda: _codecs.ascii_encode('é€', 'namereplace'))
show('ascii_decode', lambda: _codecs.ascii_decode(b'a\xff\xfe'))
show('ascii_decode replace', lambda: _codecs.ascii_decode(b'a\xff\xfe', 'replace'))
show('ascii_decode backslash', lambda: _codecs.ascii_decode(b'a\xff\xfe', 'backslashreplace'))
show('latin_1_encode', lambda: _codecs.latin_1_encode('a\u00ff€'))
show('latin_1_encode replace', lambda: _codecs.latin_1_encode('é€😀', 'replace'))
show('latin_1_encode backslash', lambda: _codecs.latin_1_encode('é€😀', 'backslashreplace'))
show('latin_1_encode xml', lambda: _codecs.latin_1_encode('é€😀', 'xmlcharrefreplace'))
show('latin_1_encode namereplace', lambda: _codecs.latin_1_encode('€', 'namereplace'))
show('latin_1_decode all', lambda: _codecs.latin_1_decode(bytes(range(256)))[1])

show('utf_16_encode', lambda: _codecs.utf_16_encode('a😀'))
show('utf_16_le_encode', lambda: _codecs.utf_16_le_encode('a😀'))
show('utf_16_be_encode', lambda: _codecs.utf_16_be_encode('a😀'))
show('utf_16_decode', lambda: _codecs.utf_16_decode(b'\xff\xfea\x00b\x00'))
show('utf_16_decode be', lambda: _codecs.utf_16_decode(b'\xfe\xff\x00a\x00b'))
show('utf_16_decode odd', lambda: _codecs.utf_16_decode(b'\xff\xfea\x00b'))
show('utf_16_ex_decode', lambda: _codecs.utf_16_ex_decode(b'\xff\xfea\x00b\x00'))
show('utf_16_ex_decode empty', lambda: _codecs.utf_16_ex_decode(b''))
show('utf_16_ex_decode be order', lambda: _codecs.utf_16_ex_decode(b'\x00a\x00b', 'strict', 1))
show('utf_16_le_decode bom', lambda: _codecs.utf_16_le_decode(b'\xff\xfea\x00'))
show('utf_16_decode trunc', lambda: _codecs.utf_16_decode(b'\xff\xfea\x00b', 'strict', True))
show('utf_16_decode lone high', lambda: _codecs.utf_16_decode(b'\xff\xfe\x00\xd8', 'strict', True))
show('utf_16_decode bad surrogate', lambda: _codecs.utf_16_decode(b'\xff\xfe\x00\xd8\x00\xd8', 'strict', True))
show('utf_16_decode lone low', lambda: _codecs.utf_16_decode(b'\xff\xfe\x00\xdc', 'strict', True))
show('utf_16_decode pair', lambda: _codecs.utf_16_decode(b'\xff\xfe\x00\xd8\x00\xdc'))

show('utf_32_encode', lambda: _codecs.utf_32_encode('a😀'))
show('utf_32_le_encode', lambda: _codecs.utf_32_le_encode('a'))
show('utf_32_be_encode', lambda: _codecs.utf_32_be_encode('a'))
show('utf_32_decode', lambda: _codecs.utf_32_decode(b'\xff\xfe\x00\x00a\x00\x00\x00b\x00'))
show('utf_32_ex_decode', lambda: _codecs.utf_32_ex_decode(b'\xff\xfe\x00\x00a\x00\x00\x00'))
show('utf_32_ex_decode be', lambda: _codecs.utf_32_ex_decode(b'\x00\x00\xfe\xff\x00\x00\x00a'))
show('utf_32_decode bad cp', lambda: _codecs.utf_32_decode(b'\xff\xfe\x00\x00\x00\x00\x11\x00'))
show('utf_32_decode surrogate', lambda: _codecs.utf_32_decode(b'\xff\xfe\x00\x00\x00\xd8\x00\x00'))
show('utf_32_decode trunc', lambda: _codecs.utf_32_decode(b'\xfe\xff\x00\x00\x00a', 'strict', True))
show('utf_32_le_decode bom', lambda: _codecs.utf_32_le_decode(b'\xff\xfe\x00\x00a\x00\x00\x00'))

for text in ['abc', '+', 'é', '😀', 'a+b', 'é-', 'é+', 'éa']:
    show('utf_7_encode ' + repr(text), lambda text=text: _codecs.utf_7_encode(text))
for data in [b'+AOgA6Q-', b'+2D3c-', b'+AGE-', b'+AGF-', b'+-', b'abc+',
             b'+AOk--+AOk-']:
    show('utf_7_decode ' + repr(data), lambda data=data: _codecs.utf_7_decode(data))
show('utf_7_decode final', lambda: _codecs.utf_7_decode(b'abc+A', 'strict', True))
show('utf_7_decode empty', lambda: _codecs.utf_7_decode(b''))

# --------------------------------------------------------------- charmap codec
cm = _codecs.charmap_build('\x00abc?')
show('charmap_build type', lambda: type(cm).__name__)
show('charmap_encode default', lambda: _codecs.charmap_encode('abc'))
show('charmap_encode table', lambda: _codecs.charmap_encode('abc', 'strict', cm))
show('charmap_encode miss', lambda: _codecs.charmap_encode('d', 'strict', cm))
show('charmap_encode miss replace', lambda: _codecs.charmap_encode('d', 'replace', cm))
show('charmap_encode ignore', lambda: _codecs.charmap_encode('ad', 'ignore', cm))
show('charmap_encode backslash', lambda: _codecs.charmap_encode('d', 'backslashreplace', cm))
show('charmap_encode xml', lambda: _codecs.charmap_encode('d', 'xmlcharrefreplace', _codecs.charmap_build('\x00a&#100;?')))
show('charmap_decode default', lambda: _codecs.charmap_decode(b'abc'))
show('charmap_decode table', lambda: _codecs.charmap_decode(b'\x00abc', 'strict', '\x00abc'))
show('charmap_decode short table', lambda: _codecs.charmap_decode(b'\x00\xff', 'strict', '\x00a'))
show('charmap_decode short replace', lambda: _codecs.charmap_decode(b'\x00\xff', 'replace', '\x00a'))
show('charmap_decode backslash', lambda: _codecs.charmap_decode(b'\x00\xff', 'backslashreplace', '\x00a'))
show('charmap_decode none', lambda: _codecs.charmap_decode(b'\xff'))
show('charmap_encode none', lambda: _codecs.charmap_encode('é'))
tbl = '\x00\xff\ufffe\xff'
show('charmap_decode undefined', lambda: _codecs.charmap_decode(b'\x00\x01\x02\x03', 'strict', tbl))
show('charmap_decode undefined replace', lambda: _codecs.charmap_decode(b'\x00\x01\x02\x03', 'replace', tbl))
show('charmap_encode nonstr', lambda: _codecs.charmap_encode(b'abc', 'strict', cm))
show('charmap_decode nonbytes', lambda: _codecs.charmap_decode('abc', 'strict', '\x00a'))

# --------------------------------------------------------------- escape codecs
show('escape_encode', lambda: _codecs.escape_encode(b"a\\b\n\t\x00'\xc3\xa9"))
show('escape_encode printable', lambda: _codecs.escape_encode(b'abc"\'\\{}[]'))
show('escape_decode', lambda: _codecs.escape_decode(b"a\\b\\n\\t\\x00\\'\\303\\251"))
show('escape_decode oct', lambda: _codecs.escape_decode(b'\\0\\7\\77\\377'))
show('escape_decode newline', lambda: _codecs.escape_decode(b'a\\\nb'))
show('escape_decode short', lambda: _codecs.escape_decode(b'\\x4'))
show('escape_decode str', lambda: _codecs.escape_decode("a\xe9"))
show('unicode_escape_encode', lambda: _codecs.unicode_escape_encode('aé\n\x00😀'))
show('unicode_escape_decode', lambda: _codecs.unicode_escape_decode(b'a\\xe9\\u00e9\\U0001f600\\n'))
show('unicode_escape_decode str', lambda: _codecs.unicode_escape_decode("a\\xe9"))
show('unicode_escape_decode names', lambda: _codecs.unicode_escape_decode(b'\\N{LATIN SMALL LETTER A}\\N{SPACE}\\N{LF}\\N{CJK UNIFIED IDEOGRAPH-4E00}\\N{HANGUL SYLLABLE GA}'))
show('unicode_escape_decode bad name', lambda: _codecs.unicode_escape_decode(b'\\N{BOGUS}'))
show('unicode_escape_decode truncated x', lambda: _codecs.unicode_escape_decode(b'\\x4'))
show('unicode_escape_decode truncated u', lambda: _codecs.unicode_escape_decode(b'\\u00'))
show('unicode_escape_decode illegal', lambda: _codecs.unicode_escape_decode(b'\\U00110000'))
show('raw_unicode_escape_encode', lambda: _codecs.raw_unicode_escape_encode('aé\n\x00😀'))
show('raw_unicode_escape_decode', lambda: _codecs.raw_unicode_escape_decode(b'a\\xe9\\u00e9\\U0001f600\\n'))
show('raw_unicode_escape_decode truncated', lambda: _codecs.raw_unicode_escape_decode(b'\\u00'))
show('readbuffer_encode str', lambda: _codecs.readbuffer_encode('é'))
show('readbuffer_encode bytes', lambda: _codecs.readbuffer_encode(b'ab'))
show('readbuffer_encode int', lambda: _codecs.readbuffer_encode(1))
show('normalize', lambda: [
    _codecs._normalize_encoding(x) for x in
    ['utf-8', 'UTF_8', '  -;#cp1252', 'iso-8859-1', 'latin_1', '',
     'a  b', 'a__b', '_a_', 'a.b..c', 'A-Z09', 'a+b', 'é-ü']])

# ---------------------------------------------------------------- error handlers
calls = []


def myh(err):
    calls.append((type(err).__name__, err.encoding, err.start, err.end, err.reason))
    return ('?', err.end)


codecs.register_error('myh', myh)
show('custom encode', lambda: 'aé€'.encode('ascii', 'myh'))
show('custom encode calls', lambda: calls)
show('custom decode', lambda: b'a\xffb'.decode('ascii', 'myh'))
show('custom decode calls', lambda: (len(calls), calls[-1] if calls else None))
show('lookup custom handler', lambda: codecs.lookup_error('myh').__name__)


def badh(err):
    return 42


codecs.register_error('badh', badh)
show('bad handler', lambda: 'é'.encode('ascii', 'badh'))
show('unregister builtin', lambda: _codecs._unregister_error('strict'))
show('unregister missing', lambda: _codecs._unregister_error('nothere'))
_codecs.register_error('tmp', myh)
show('unregister custom', lambda: _codecs._unregister_error('tmp'))
show('unregister custom again', lambda: _codecs._unregister_error('tmp'))

# A registered search function returning a CodecInfo.
def search(name):
    if name == 'myenc':
        def enc(s, errors='strict'):
            return ('[' + s + ']', len(s))

        def dec(b, errors='strict'):
            return (b, len(b))

        return codecs.CodecInfo(name='myenc', encode=enc, decode=dec)
    return None


codecs.register(search)
show('custom search lookup', lambda: codecs.lookup('myenc').name)
show('custom search encode', lambda: codecs.encode('hi', 'myenc'))
show('custom search text encode', lambda: 'hi'.encode('myenc'))
show('custom search decode', lambda: codecs.decode('[hi]', 'myenc'))
show('unregister search', lambda: codecs.unregister(search))
show('lookup after unregister', lambda: codecs.lookup('myenc').name)

# --------------------------------------------------------------- codecs module
show('codecs.encode cp1252', lambda: codecs.encode('€', 'cp1252'))
show('codecs.decode latin1', lambda: codecs.decode(b'\xe9', 'latin-1'))
show('codecs.encode ascii', lambda: codecs.encode('x', 'ascii'))
show('codecs.decode latin1 err', lambda: codecs.decode(b'\xff', 'ascii'))
show('str.encode none', lambda: 'x'.encode(None))
show('bytes.decode none', lambda: b'x'.decode(None))
show('encode error', lambda: 'é€'.encode('ascii'))
show('encode replace', lambda: 'é€'.encode('ascii', 'replace'))
show('encode ignore', lambda: 'é€'.encode('ascii', 'ignore'))
show('encode backslash', lambda: 'é€'.encode('ascii', 'backslashreplace'))
show('encode xml', lambda: 'é€'.encode('ascii', 'xmlcharrefreplace'))
show('encode namereplace', lambda: 'é€'.encode('ascii', 'namereplace'))
show('latin1 error', lambda: '€'.encode('latin-1'))
show('decode error', lambda: b'\xff\xfe'.decode('ascii'))
show('decode utf8 error', lambda: b'\xff\xfe'.decode('utf-8'))
show('decode replace', lambda: b'a\xffb'.decode('utf-8', 'replace'))
show('decode ignore', lambda: b'a\xffb'.decode('utf-8', 'ignore'))
show('decode backslash', lambda: b'a\xffb'.decode('ascii', 'backslashreplace'))
show('bad errors clean', lambda: 'x'.encode('ascii', 'bogus'))
show('bad errors bad', lambda: 'é'.encode('ascii', 'bogus'))
show('bad decode errors', lambda: b'\xff'.decode('ascii', 'bogus'))
show('getencoder', lambda: codecs.getencoder('utf-8')('é'))
show('getdecoder', lambda: codecs.getdecoder('utf-8')(b'\xc3\xa9'))
show('iterencode', lambda: b''.join(codecs.iterencode(['a', 'é', 'b'], 'utf-8')))
show('iterdecode', lambda: ''.join(codecs.iterdecode([b'a\xc3', b'\xa9b'], 'utf-8')))

# StreamReaderWriter over BytesIO.
import io

buf = io.BytesIO()
srw = codecs.StreamReaderWriter(buf, codecs.lookup('utf-8').streamreader,
                                codecs.lookup('utf-8').streamwriter)
show('srw write', lambda: srw.write('hé'))
show('srw bytes', lambda: buf.getvalue())
rd = codecs.StreamReaderWriter(io.BytesIO(b'h\xc3\xa9'),
                               codecs.lookup('utf-8').streamreader,
                               codecs.lookup('utf-8').streamwriter)
show('srw read', lambda: rd.read())

# -------------------------------------------------------------------- open()
tmp = tempfile.mkdtemp()
path = tmp + '/f.txt'


def open_write():
    with open(path, 'w', encoding='utf-8') as f:
        return f.write('hé\n')


def open_read():
    with open(path, encoding='utf-8') as f:
        return f.read()


show('open utf8 write', open_write)
show('open utf8 read', open_read)


def open_latin1():
    with open(path, 'w', encoding='latin-1') as f:
        n = f.write('é')
    with open(path, encoding='latin-1') as f:
        return (n, f.read())


show('open latin1', open_latin1)
