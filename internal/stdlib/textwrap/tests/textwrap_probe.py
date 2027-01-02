# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import textwrap

def show(label, fn):
    try:
        print(label, '=>', repr(fn()))
    except Exception as e:
        print(label, 'ERR', type(e).__name__, str(e))

text = "Hello there -- you goof-ball, use the -b option! It is a long sentence that needs wrapping."
for width in (10, 20, 40):
    show('fill/%d' % width, lambda width=width: textwrap.fill(text, width=width))
    show('wrap/%d' % width, lambda width=width: textwrap.wrap(text, width=width))
show('break_long', lambda: textwrap.wrap('Supercalifragilisticexpialidocious', width=8))
show('break_long_off', lambda: textwrap.wrap('Supercalifragilisticexpialidocious', width=8, break_long_words=False))
show('break_hyphens_off', lambda: textwrap.wrap('hello-world-foo', width=8, break_on_hyphens=False))
show('indent', lambda: textwrap.wrap('alpha beta gamma delta', width=10, initial_indent='> ', subsequent_indent='.. '))
show('drop_whitespace_off', lambda: textwrap.wrap('  alpha   beta  ', width=8, drop_whitespace=False))
show('max_lines', lambda: textwrap.wrap(text, width=20, max_lines=2))
show('max_lines_ph', lambda: textwrap.wrap(text, width=20, max_lines=2, placeholder=' ...'))
show('expand_tabs', lambda: textwrap.wrap('a\tb', width=10, expand_tabs=True))
show('expand_tabs_off', lambda: textwrap.wrap('a\tb', width=10, expand_tabs=False, replace_whitespace=False))
show('fix_sentence', lambda: textwrap.wrap('Hello world. This is a test. Another one! Done?', width=30, fix_sentence_endings=True))
show('bad_width', lambda: textwrap.TextWrapper(width=0).wrap('a'))
show('shorten_1', lambda: textwrap.shorten('Hello world, this is a test.', width=20))
show('shorten_2', lambda: textwrap.shorten('Hello world, this is a test.', width=20, placeholder='...'))
show('shorten_short', lambda: textwrap.shorten('Hello', width=20))
show('shorten_empty', lambda: textwrap.shorten('   ', width=20))
show('dedent', lambda: textwrap.dedent('    a\n      b\n\n    c\n'))
show('dedent2', lambda: textwrap.dedent('  a\n b\n'))
show('indent', lambda: textwrap.indent('a\nb\n\nc', '  '))
show('indent_pred', lambda: textwrap.indent('a\nb\n\nc', '  ', lambda line: line.startswith('a')))
show('tw_attrs', lambda: (lambda w: (w.width, w.max_lines, w.expand_tabs, w.replace_whitespace, w.drop_whitespace, w.initial_indent, w.subsequent_indent, w.fix_sentence_endings, w.break_long_words, w.break_on_hyphens))(textwrap.TextWrapper(width=12, initial_indent='> ')))
show('expand_tabs_method', lambda: textwrap.TextWrapper(width=10).expand_tabs('a\tb'))
show('textwrap_all', lambda: sorted(textwrap.__all__))
