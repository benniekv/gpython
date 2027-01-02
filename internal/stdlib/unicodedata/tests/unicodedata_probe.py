# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import unicodedata as u

def show(label, fn):
    try:
        print(label, '=>', repr(fn()))
    except Exception as e:
        print(label, 'ERR', type(e).__name__, str(e))

print('version', u.unidata_version)
print('public', sorted(name for name in dir(u) if not name.startswith('__')))
print('ucd3_version', u.ucd_3_2_0.unidata_version)
show('udc_new', lambda: u.UCD())
for c in ['A', 'a', '0', '9', '\u00b2', '\u00bd', '\u4e2d', '\U0001f600', '\u0301', '\u00e9', '\uac00', '\U0001f1e6', ' ', '\x00', '\ud7ff']:
    print('CHAR', repr(c), hex(ord(c)))
    for fn in ['name', 'category', 'bidirectional', 'combining', 'mirrored', 'east_asian_width', 'decomposition', 'decimal', 'digit', 'numeric', 'block', 'grapheme_cluster_break', 'indic_conjunct_break', 'extended_pictographic', 'isxidstart', 'isxidcontinue']:
        try:
            val = getattr(u, fn)(c)
            print(' ', fn, '=', repr(val))
        except Exception as e:
            print(' ', fn, 'ERR', type(e).__name__, str(e))
for fn in ['name', 'decimal', 'digit', 'numeric']:
    for args in [('A',), ('A', 'D'), (65,), ('0', 'D')]:
        show(fn + repr(args), lambda fn=fn, args=args: getattr(u, fn)(*args))
show('name_bad', lambda: u.name(1.0))
show('category_2char', lambda: u.category('ab'))
show('category_empty', lambda: u.category(''))
show('category_int', lambda: u.category(65))
show('category_list', lambda: u.category([]))
show('combining_bad', lambda: u.combining('ab'))
show('block_bad', lambda: u.block(''))
show('lookup_name', lambda: u.lookup('LATIN CAPITAL LETTER A'))
show('lookup_lower', lambda: u.lookup('latin capital letter a'))
show('lookup_alias', lambda: u.lookup('NULL'))
show('lookup_namedseq', lambda: u.lookup('KEYCAP DIGIT ZERO'))
show('lookup_hex', lambda: u.lookup('CJK UNIFIED IDEOGRAPH-4E00'))
show('lookup_hangul', lambda: u.lookup('HANGUL SYLLABLE GA'))
show('lookup_bad', lambda: u.lookup('NOT A NAME'))
show('lookup_long', lambda: u.lookup('A' * 257))
show('lookup_int', lambda: u.lookup(1))
show('lookup_bytes', lambda: u.lookup(b'latin small letter a'))
show('lookup_bytearray', lambda: u.lookup(bytearray(b'a')))
print('ucd3', u.ucd_3_2_0.category('\u20ac'), u.category('\u20ac'))
print('ucd3_dec', u.ucd_3_2_0.decimal('0'), u.decimal('0'))
print('ucd3_name', u.ucd_3_2_0.name('\u20ac'), u.name('\u20ac'))
show('ucd3_normalize', lambda: u.ucd_3_2_0.normalize('NFD', '\u00e9'))
show('ucd3_isnorm', lambda: u.ucd_3_2_0.is_normalized('NFD', '\u00e9'))
for form in ['NFC', 'NFD', 'NFKC', 'NFKD']:
    for s in ['\u00e9', 'e\u0301', '\ufb01', '\uac00', '\u212b', 'A\u030a', '\u1e9b\u0323', '', '\U0001f1e6\U0001f1e7']:
        show('norm ' + form + ' ' + repr(s), lambda form=form, s=s: u.normalize(form, s))
        show('isnorm ' + form + ' ' + repr(s), lambda form=form, s=s: u.is_normalized(form, s))
show('norm_bad_form', lambda: u.normalize('BAD', 'a'))
show('isnorm_bad_form', lambda: u.is_normalized('BAD', 'a'))
show('norm_nonstr', lambda: u.normalize('NFC', 1))
show('norm_empty_bad_form', lambda: u.normalize('BAD', ''))
show('isnorm_empty_bad_form', lambda: u.is_normalized('BAD', ''))
for s in ['', 'a', 'e\u0301', '\U0001f1e6\U0001f1e7\U0001f1e8', '\U0001f468\u200d\U0001f469\u200d\U0001f467', '\u0915\u094d\u0937']:
    print('graphemes', repr(s), [(x.start, x.end, str(x), repr(x)) for x in u.iter_graphemes(s)])
show('graphemes_args', lambda: [(x.start, x.end) for x in u.iter_graphemes('abcde', 1, -1)])
show('graphemes_empty', lambda: list(u.iter_graphemes('')))
show('graphemes_nonstr', lambda: u.iter_graphemes(1))
show('graphemes_kw', lambda: u.iter_graphemes(unistr='a'))
show('xid', lambda: (u.isxidstart('A'), u.isxidstart('1'), u.isxidcontinue('1'), u.isxidstart('ab')))
show('ext_pict_bad', lambda: u.extended_pictographic('ab'))
show('gcb_bad', lambda: u.grapheme_cluster_break('ab'))
seg = next(iter(u.iter_graphemes('abc')))
show('segment_attrs', lambda: (seg.start, seg.end, str(seg), repr(seg)))
show('segment_set', lambda: setattr(seg, 'start', 1))
show('segment_new', lambda: type(seg)())
show('gbi_new', lambda: type(u.iter_graphemes('a'))())
