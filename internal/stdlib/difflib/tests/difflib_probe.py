# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import difflib

def show(label, fn):
    try:
        print(label, '=>', repr(fn()))
    except Exception as e:
        print(label, 'ERR', type(e).__name__, str(e))

print('all', sorted(difflib.__all__))
show('ratio', lambda: difflib.SequenceMatcher(None, 'abcd', 'abce').ratio())
show('ratio_auto', lambda: difflib.SequenceMatcher(a='abcd', b='abce').ratio())
show('opcodes', lambda: difflib.SequenceMatcher(None, 'qabxcd', 'abycdf').get_opcodes())
show('matching', lambda: difflib.SequenceMatcher(None, 'qabxcd', 'abycdf').get_matching_blocks())
show('blocks1', lambda: difflib.SequenceMatcher(None, 'abcd', 'abce').get_matching_blocks())
show('find_longest', lambda: difflib.SequenceMatcher(None, 'a' * 30, 'a' * 20 + 'b' * 10 + 'a' * 10).find_longest_match(0, 30, 0, 40))
show('seq2', lambda: list(difflib.SequenceMatcher(None, ['a', 'b', 'c'], ['a', 'x', 'c']).get_grouped_opcodes(1)))
show('ndiff', lambda: list(difflib.ndiff(['one\n', 'two\n', 'three\n'], ['one\n', 'three\n', 'four\n'])))
show('unified', lambda: list(difflib.unified_diff(['a\n', 'b\n', 'c\n'], ['a\n', 'x\n', 'c\n'], fromfile='old', tofile='new', lineterm='\n')))
show('unified2', lambda: list(difflib.unified_diff('ab\ncd\n', 'ab\nde\n', 'f1', 'f2')))
show('context', lambda: list(difflib.context_diff(['a\n', 'b\n', 'c\n'], ['a\n', 'x\n', 'c\n'], 'old', 'new')))
show('ndiff_lines', lambda: '\n'.join(difflib.ndiff('one\ntwo\nthree\n'.splitlines(True), 'ore\ntree\nemu\n'.splitlines(True))).replace('\n', '|'))
show('get_close_matches', lambda: difflib.get_close_matches('appel', ['ape', 'apple', 'peach', 'puppy']))
show('get_close_n', lambda: difflib.get_close_matches('python', ['python3', 'java', 'perl', 'python', 'ruby'], n=2, cutoff=0.3))
show('ndiff_n', lambda: list(difflib.ndiff('a\nb\nc\n'.splitlines(True), 'a\nx\nc\ny\n'.splitlines(True))))
show('restore', lambda: list(difflib.restore(['- a\n', '+ b\n', '   c\n'], 1)))
show('restore2', lambda: list(difflib.restore(['- a\n', '+ b\n', '   c\n'], 2)))
show('junk', lambda: difflib.SequenceMatcher(lambda x: x in ' \t', 'a b c', 'a b d').ratio())
show('isjunk_char', lambda: (difflib.IS_CHARACTER_JUNK(' '), difflib.IS_CHARACTER_JUNK('a')))
show('isjunk_line', lambda: (difflib.IS_LINE_JUNK('  '), difflib.IS_LINE_JUNK('#x')))
d = difflib.Differ()
show('differ_compare', lambda: list(d.compare(['a\n', 'b\n'], ['a\n', 'c\n'])))
show('sequencematcher_repr', lambda: type(difflib.SequenceMatcher(None, 'a', 'b')).__name__)
sm = difflib.SequenceMatcher(None, 'abcd', 'abce')
show('matcher_attrs', lambda: (sm.a, sm.b, sm.autojunk, sm.ratio()))
show('match_lt', lambda: (difflib.Match(1, 0, 2) < difflib.Match(4, 3, 2), difflib.Match(1, 2, 3) == (1, 2, 3)))
