# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import string, _string

def show(label, fn):
    try:
        print(label, '=>', repr(fn()))
    except Exception as e:
        print(label, 'ERR', type(e).__name__, str(e))

print('all', sorted(string.__all__))
for name in ('whitespace', 'ascii_lowercase', 'ascii_uppercase', 'ascii_letters', 'digits', 'hexdigits', 'octdigits', 'punctuation', 'printable'):
    print(name, repr(getattr(string, name)))
show('capwords', lambda: string.capwords('abc def ghi'))
show('capwords_sep', lambda: string.capwords('a-b-c', '-'))
show('capwords_empty', lambda: string.capwords(''))
f = string.Formatter()
show('format_basic', lambda: f.format('{} {}', 'a', 'b'))
show('format_index', lambda: f.format('{1} {0}', 'a', 'b'))
show('format_named', lambda: f.format('{x}={y}', x=1, y=2))
show('format_attr', lambda: f.format('{0.real}', 3))
show('format_conv', lambda: f.format('{0!r} {0!s}', 'hi'))
show('format_spec', lambda: f.format('{0:>8} {0:^7} {0:*^9}', 'hi'))
show('format_nested', lambda: f.format('{0:{1}}', 'hi', '>6'))
show('vformat', lambda: f.vformat('{0} {k}', ('x',), {'k': 'y'}))
show('parse', lambda: list(f.parse('a{b!r:>10}c')))
show('get_field', lambda: f.get_field('0[1].x', (['zero', type('X', (), {'x': 7})()],), {}))
show('convert_field', lambda: f.convert_field('hi', 'r'))
show('bad_conv', lambda: f.convert_field('hi', 'z'))
show('format_bad', lambda: f.format('{'))
show('format_bad2', lambda: f.format('}'))
show('format_missing', lambda: f.format('{missing}'))
show('format_pos_mix', lambda: f.format('{} {0}', 'a'))
t = string.Template('hello $name, $$ and ${thing}!')
show('template_sub', lambda: t.substitute(name='Bob', thing='X'))
show('template_sub_mapping', lambda: t.substitute({'name': 'Bob', 'thing': 'X'}))
show('template_missing', lambda: t.substitute(name='Bob'))
show('template_safe', lambda: t.safe_substitute(name='Bob'))
show('template_valid', lambda: (t.is_valid(), string.Template('$').is_valid(), string.Template('$1').is_valid()))
show('template_ids', lambda: string.Template('$x ${y} $x $z').get_identifiers())
show('template_attrs', lambda: (string.Template.delimiter, string.Template.idpattern, string.Template.braceidpattern, string.Template.flags))
class T(string.Template):
    delimiter = '%'
show('template_subclass', lambda: T('a%x').substitute(x='b'))
show('string_parser', lambda: list(_string.formatter_parser('a{b!r:>10}c')))
show('string_split', lambda: (lambda p: (p[0], list(p[1])))(_string.formatter_field_name_split('foo.bar[2].x')))
show('string_split_idx', lambda: (lambda p: (p[0], list(p[1])))(_string.formatter_field_name_split('0[1]')))
show('string_parser_bad', lambda: next(_string.formatter_parser('{')))
show('string_parser_bad2', lambda: next(_string.formatter_parser('}')))
show('string_parser_bad3', lambda: next(_string.formatter_parser('{a')))
show('string_split_bad', lambda: list(_string.formatter_field_name_split('foo[1]bar')[1]))
show('string_split_bad2', lambda: list(_string.formatter_field_name_split('foo.')[1]))
