"""Differential probe for the _sre accelerator (phase 54).

The probe exercises the _sre module directly: Pattern, Match, Scanner and
Template, every SRE bytecode family, groups, named groups, backreferences,
lookarounds, repeats, charset/category/at opcodes, flags, bytes patterns and
the module helpers and error surface. The CASES table holds the exact SRE
bytecode produced by CPython 3.15.2's re._parser and re._compiler, so the
match engine is compared against CPython without depending on gpython being
able to import the carried re package yet (Lib/re/__init__.py imports enum and
functools, and Lib/re/_casefix.py uses integer dict keys, which are recorded
phase 54 blockers outside _sre).

Output is byte-identical under CPython 3.15.2, CPython 3.15.3 and bin/gpython.
The golden was generated with:
  /home/bennie/.hermes/cache/scratch/cpyt/py3152/bin/python3.15 internal/stdlib/sre/tests/sre_probe.py > internal/stdlib/sre/tests/sre_probe_golden.txt
"""
import sys
import _sre

# Template stand-in
def parse_template_min(repl, pattern):
    if isinstance(repl, bytes):
        text = ''.join(chr(c) for c in repl)
        isbytes = True
    else:
        text = repl
        isbytes = False
    out = []
    lit = []
    i = 0
    n = len(text)
    while i < n:
        c = text[i]
        if c == '\\' and i + 1 < n:
            d = text[i + 1]
            if d == 'g':
                j = text.find('>', i + 2)
                name = text[i + 3:j]
                if name.isdigit():
                    idx = int(name)
                else:
                    idx = pattern.groupindex[name]
                out.append(''.join(lit)); lit = []
                out.append(idx)
                i = j + 1
                continue
            if d.isdigit():
                out.append(''.join(lit)); lit = []
                out.append(int(d))
                i += 2
                continue
            esc = {'n': '\n', 't': '\t', 'r': '\r', '\\': '\\'}.get(d, d)
            lit.append(esc)
            i += 2
            continue
        lit.append(c)
        i += 1
    out.append(''.join(lit))
    if isbytes:
        return [x.encode('latin1') if isinstance(x, str) else x for x in out]
    return out

def _compile_template(pattern, repl):
    return _sre.template(pattern.pattern, parse_template_min(repl, pattern))

_sre._compile_template = _compile_template
sys.modules['re'] = _sre


def show(label, fn):
    try:
        value = fn()
        print(label, '->', repr(value))
    except Exception as exc:
        print(label, 'ERR', type(exc).__name__, repr(str(exc)))

print('consts', _sre.MAGIC, _sre.CODESIZE, _sre.MAXREPEAT, _sre.MAXGROUPS, _sre.copyright)

CASES = [('lit', 'abc', 32, [14, 12, 3, 3, 3, 3, 3, 97, 98, 99, 0, 0, 0, 16, 97, 16, 98, 16, 99, 1], 0, {}, (), ['abc', 'xabc', 'ab', '']), ('dot', 'a.c', 32, [14, 8, 1, 3, 3, 1, 1, 97, 0, 16, 97, 2, 16, 99, 1], 0, {}, (), ['abc', 'a\nc', 'ac']), ('dotall', 'a.c', 48, [14, 8, 1, 3, 3, 1, 1, 97, 0, 16, 97, 3, 16, 99, 1], 0, {}, (), ['a\nc']), ('class', '[a-z0-9_]', 32, [14, 14, 4, 1, 1, 9, 0, 67043328, 2147483648, 134217726, 0, 0, 0, 0, 0, 13, 11, 9, 0, 67043328, 2147483648, 134217726, 0, 0, 0, 0, 0, 1], 0, {}, (), ['ab_9', 'AB', '']), ('class_neg', '[^abc]', 32, [14, 9, 4, 1, 1, 21, 22, 97, 99, 0, 13, 6, 21, 22, 97, 99, 0, 1], 0, {}, (), ['abc', 'xyz', '']), ('class_mixed', '[a-cx-z0-9_]', 32, [14, 14, 4, 1, 1, 9, 0, 67043328, 2147483648, 117440526, 0, 0, 0, 0, 0, 13, 11, 9, 0, 67043328, 2147483648, 117440526, 0, 0, 0, 0, 0, 1], 0, {}, (), ['azZ0_!', 'é']), ('charset_bitmap', '[acegikmoqsuwy]', 32, [14, 14, 4, 1, 1, 9, 0, 0, 0, 44739242, 0, 0, 0, 0, 0, 13, 11, 9, 0, 0, 0, 44739242, 0, 0, 0, 0, 0, 1], 0, {}, (), ['aegik', 'acegikmoqsuwy', 'b']), ('cat_digit', '\\d+', 32, [14, 4, 0, 1, 4294967295, 24, 9, 1, 4294967295, 13, 4, 8, 10, 0, 1, 1], 0, {}, (), ['123abc', 'abc', '٠١']), ('cat_word', '\\w+', 32, [14, 4, 0, 1, 4294967295, 24, 9, 1, 4294967295, 13, 4, 8, 14, 0, 1, 1], 0, {}, (), ['ab_1-', 'é_']), ('cat_space', '\\s+', 32, [14, 4, 0, 1, 4294967295, 24, 9, 1, 4294967295, 13, 4, 8, 12, 0, 1, 1], 0, {}, (), [' \t\nx', '\xa0x']), ('cat_not', '[\\W\\d]+', 32, [14, 4, 0, 1, 4294967295, 24, 11, 1, 4294967295, 13, 6, 8, 15, 8, 10, 0, 1, 1], 0, {}, (), ['a1!', '!!']), ('cat_ascii', '\\w+', 256, [14, 4, 0, 1, 4294967295, 24, 9, 1, 4294967295, 13, 4, 8, 4, 0, 1, 1], 0, {}, (), ['éa', 'abc']), ('anchors', '^a$', 32, [14, 4, 0, 1, 1, 6, 0, 16, 97, 6, 5, 1], 0, {}, (), ['a', 'a\n', 'ba']), ('multiline', '^a$', 40, [14, 4, 0, 1, 1, 6, 1, 16, 97, 6, 6, 1], 0, {}, (), ['a\nb\na', '\na\n']), ('wordb', '\\bfoo\\b', 32, [14, 4, 0, 3, 3, 6, 10, 16, 102, 16, 111, 16, 111, 6, 10, 1], 0, {}, (), ['foo bar', 'foobar', 'foo']), ('notb', '\\Bfoo\\B', 32, [14, 4, 0, 3, 3, 6, 11, 16, 102, 16, 111, 16, 111, 6, 11, 1], 0, {}, (), ['foobar', ' foo ', 'xfoo']), ('group', '(a)(b)?', 32, [14, 8, 1, 1, 2, 1, 0, 97, 0, 17, 0, 16, 97, 17, 1, 23, 9, 0, 1, 17, 2, 16, 98, 17, 3, 18, 1], 2, {}, (None, None), ['ab', 'a', '']), ('named', '(?P<x>a)(?P<y>b)?', 32, [14, 8, 1, 1, 2, 1, 0, 97, 0, 17, 0, 16, 97, 17, 1, 23, 9, 0, 1, 17, 2, 16, 98, 17, 3, 18, 1], 2, {'x': 1, 'y': 2}, ('x', 'y'), ['ab', 'a', 'x']), ('backref', '(ab)\\1', 32, [14, 10, 1, 4, 4, 2, 0, 97, 98, 0, 0, 17, 0, 16, 97, 16, 98, 17, 1, 11, 0, 1], 1, {}, (None,), ['abab', 'ab', 'abac']), ('backref_named', '(?P<w>ab)(?P=w)', 32, [14, 10, 1, 4, 4, 2, 0, 97, 98, 0, 0, 17, 0, 16, 97, 16, 98, 17, 1, 11, 0, 1], 1, {'w': 1}, ('w',), ['abab', 'abx']), ('backref_i', '(ab)\\1', 34, [14, 4, 0, 4, 4, 17, 0, 40, 97, 40, 98, 17, 1, 38, 0, 1], 1, {}, (None,), ['abAB', 'abab', 'ab']), ('branch', 'ab|cd|ef', 32, [14, 14, 4, 2, 2, 9, 0, 0, 0, 42, 0, 0, 0, 0, 0, 7, 7, 16, 97, 16, 98, 15, 16, 7, 16, 99, 16, 100, 15, 9, 7, 16, 101, 16, 102, 15, 2, 0, 1], 0, {}, (), ['cd', 'ef', 'ab', 'ac']), ('repeat_plus', 'a+b', 32, [14, 4, 0, 2, 4294967295, 24, 6, 1, 4294967295, 16, 97, 1, 16, 98, 1], 0, {}, (), ['aaab', 'b', 'ba']), ('repeat_min', 'a+?b', 32, [14, 4, 0, 2, 4294967295, 26, 6, 1, 4294967295, 16, 97, 1, 16, 98, 1], 0, {}, (), ['aaab', 'ab']), ('repeat_max', 'a{2,4}b', 32, [14, 4, 0, 3, 5, 24, 6, 2, 4, 16, 97, 1, 16, 98, 1], 0, {}, (), ['aab', 'aaaab', 'ab', 'aaaaab']), ('repeat_lazy_max', 'a{2,4}?b', 32, [14, 4, 0, 3, 5, 26, 6, 2, 4, 16, 97, 1, 16, 98, 1], 0, {}, (), ['aaaab', 'aab']), ('repeat_poss', 'a++b', 32, [14, 4, 0, 2, 4294967295, 29, 6, 1, 4294967295, 16, 97, 1, 16, 98, 1], 0, {}, (), ['aaab', 'aa']), ('repeat_poss_min', 'a{2,4}+b', 32, [14, 4, 0, 3, 5, 29, 6, 2, 4, 16, 97, 1, 16, 98, 1], 0, {}, (), ['aaaab', 'ab']), ('group_repeat', '(ab)+c', 32, [14, 4, 0, 3, 4294967295, 23, 11, 1, 4294967295, 17, 0, 16, 97, 16, 98, 17, 1, 18, 16, 99, 1], 1, {}, (None,), ['ababc', 'abc', 'ababab']), ('group_repeat_min', '(ab)+?c', 32, [14, 4, 0, 3, 4294967295, 23, 11, 1, 4294967295, 17, 0, 16, 97, 16, 98, 17, 1, 19, 16, 99, 1], 1, {}, (None,), ['ababc', 'abx']), ('lookahead', 'a(?=b)', 32, [14, 8, 1, 1, 1, 1, 1, 97, 0, 16, 97, 4, 5, 0, 16, 98, 1, 1], 0, {}, (), ['ab', 'ac', 'a']), ('lookahead_neg', 'a(?!b)', 32, [14, 8, 1, 1, 1, 1, 1, 97, 0, 16, 97, 5, 5, 0, 16, 98, 1, 1], 0, {}, (), ['ac', 'ab', 'a']), ('lookbehind', '(?<=a)b', 32, [14, 4, 0, 1, 1, 4, 5, 1, 16, 97, 1, 16, 98, 1], 0, {}, (), ['ab', 'bb', 'b']), ('lookbehind_neg', '(?<!a)b', 32, [14, 4, 0, 1, 1, 5, 5, 1, 16, 97, 1, 16, 98, 1], 0, {}, (), ['bb', 'ab', 'b']), ('atomic', '(?>a+)a', 32, [14, 4, 0, 2, 4294967295, 27, 9, 24, 6, 1, 4294967295, 16, 97, 1, 1, 16, 97, 1], 0, {}, (), ['aaa', 'aa', 'a']), ('cond', '(a)?(?(1)b|c)', 32, [14, 4, 0, 1, 2, 23, 9, 0, 1, 17, 0, 16, 97, 17, 1, 18, 12, 0, 6, 16, 98, 15, 3, 16, 99, 1], 1, {}, (None,), ['ab', 'ac', 'a', 'bc']), ('cond_else', '(a)?(?(1)b)', 32, [14, 4, 0, 0, 2, 23, 9, 0, 1, 17, 0, 16, 97, 17, 1, 18, 12, 0, 4, 16, 98, 1], 1, {}, (None,), ['ab', 'ac', 'a']), ('ignore_unicode', 'i', 34, [14, 4, 0, 1, 1, 39, 6, 16, 105, 16, 305, 0, 1], 0, {}, (), ['i', 'I', 'İ', 'ı', 'x']), ('ignore_unicode_ss', 'ß', 34, [14, 4, 0, 1, 1, 40, 223, 1], 0, {}, (), ['ß', 'ẞ', 'ss', 'SS']), ('ignore_unicode_dotless', 'İ', 34, [14, 4, 0, 1, 1, 39, 6, 16, 105, 16, 305, 0, 1], 0, {}, (), ['İ', 'i', 'I', 'ı']), ('ignore_sigma', 'σ', 34, [14, 4, 0, 1, 1, 39, 6, 16, 963, 16, 962, 0, 1], 0, {}, (), ['σ', 'Σ', 'ς']), ('ignore_range', '[a-z]+', 34, [14, 4, 0, 1, 4294967295, 24, 97, 1, 4294967295, 39, 92, 10, 3, 33685760, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 33686018, 0, 0, 0, 134217726, 0, 0, 0, 0, 0, 131072, 0, 2147483648, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 1, 1], 0, {}, (), ['ABCz', 'é']), ('ignore_class_ss', '[ß]', 34, [14, 4, 0, 1, 1, 40, 223, 1], 0, {}, (), ['ß', 'ẞ', 's', 'S']), ('uni_word', '\\w+', 32, [14, 4, 0, 1, 4294967295, 24, 9, 1, 4294967295, 13, 4, 8, 14, 0, 1, 1], 0, {}, (), ['é_1', '☃']), ('uni_digit', '\\d+', 32, [14, 4, 0, 1, 4294967295, 24, 9, 1, 4294967295, 13, 4, 8, 10, 0, 1, 1], 0, {}, (), ['٠١', '²', 'a']), ('uni_space', '\\s+', 32, [14, 4, 0, 1, 4294967295, 24, 9, 1, 4294967295, 13, 4, 8, 12, 0, 1, 1], 0, {}, (), ['\u2028\n ', 'a']), ('uni_anchors', '^\\w+$', 40, [14, 4, 0, 1, 4294967295, 6, 1, 24, 9, 1, 4294967295, 13, 4, 8, 14, 0, 1, 6, 6, 1], 0, {}, (), ['é\nb', 'a\n']), ('big_charset', '[Ā-ȀЀ]+', 32, [14, 4, 0, 1, 4294967295, 24, 12, 1, 4294967295, 13, 7, 22, 256, 512, 16, 1024, 0, 1, 1], 0, {}, (), ['ąƀА', 'a']), ('big_charset_i', '[Ā-ȀЀ]+', 34, [14, 4, 0, 1, 4294967295, 24, 113, 1, 4294967295, 39, 108, 10, 5, 50462976, 50529028, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 50529027, 0, 0, 0, 524800, 0, 0, 0, 2147483648, 2863311530, 1437248170, 2863311701, 3567954602, 1310994729, 3998297386, 3042267727, 2854857386, 2, 0, 181927936, 2392841, 265481, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 65536, 0, 0, 0, 0, 0, 0, 1, 1], 0, {}, (), ['ąƀА', 'Ā']), ('bytes_lit', b'ab+c', 0, [14, 8, 1, 3, 4294967295, 1, 1, 97, 0, 16, 97, 24, 6, 1, 4294967295, 16, 98, 1, 16, 99, 1], 0, {}, (), [b'abbb', b'xabb']), ('bytes_class', b'[a-z0-9]+', 0, [14, 4, 0, 1, 4294967295, 24, 13, 1, 4294967295, 13, 8, 22, 97, 122, 22, 48, 57, 0, 1, 1], 0, {}, (), [b'a1z', b'Z']), ('bytes_ignore', b'[a-z]+', 2, [14, 4, 0, 1, 4294967295, 24, 10, 1, 4294967295, 31, 5, 22, 97, 122, 0, 1, 1], 0, {}, (), [b'ABC', b'abc']), ('bytes_locale', b'[a-z]+', 4, [14, 4, 0, 1, 4294967295, 24, 10, 1, 4294967295, 13, 5, 22, 97, 122, 0, 1, 1], 0, {}, (), [b'abc', b'ABC']), ('bytes_locale_i', b'[a-z]+', 6, [14, 4, 0, 1, 4294967295, 24, 10, 1, 4294967295, 35, 5, 22, 97, 122, 0, 1, 1], 0, {}, (), [b'ABC', b'abc']), ('bytes_bigclass', b'[\x80-\xff]+', 0, [14, 4, 0, 1, 4294967295, 24, 10, 1, 4294967295, 13, 5, 22, 128, 255, 0, 1, 1], 0, {}, (), [b'\x80\xff', b'\x7f']), ('group_nested', '((a)(b(c)))?', 32, [14, 4, 0, 0, 3, 23, 25, 0, 1, 17, 0, 17, 2, 16, 97, 17, 3, 17, 4, 16, 98, 17, 6, 16, 99, 17, 7, 17, 5, 17, 1, 18, 1], 4, {}, (None, None, None, None), ['abc', 'ab', 'a', '']), ('empty', '', 32, [14, 4, 0, 0, 0, 1], 0, {}, (), ['', 'abc', 'a']), ('empty_group', '()', 32, [14, 4, 0, 0, 0, 17, 0, 17, 1, 1], 1, {}, (None,), ['', 'a']), ('branch_group', '(a|b(c|d))+', 32, [14, 4, 0, 1, 4294967295, 23, 29, 1, 4294967295, 17, 0, 7, 5, 16, 97, 15, 17, 15, 16, 98, 17, 2, 13, 5, 22, 99, 100, 0, 17, 3, 15, 2, 0, 17, 1, 18, 1], 2, {}, (None, None), ['ab', 'acd', 'ace', '']), ('anchors_end', 'a\\Z', 32, [14, 8, 1, 1, 1, 1, 1, 97, 0, 16, 97, 6, 7, 1], 0, {}, (), ['a', 'a\n', 'ab']), ('named_many', '(?P<first>a)(?P<second>b)(?P<third>c)?', 32, [14, 10, 1, 2, 3, 2, 0, 97, 98, 0, 0, 17, 0, 16, 97, 17, 1, 17, 2, 16, 98, 17, 3, 23, 9, 0, 1, 17, 4, 16, 99, 17, 5, 18, 1], 3, {'first': 1, 'second': 2, 'third': 3}, ('first', 'second', 'third'), ['abc', 'ab', 'a', '']), ('groupref_exists_named', '(?P<x>a)?(?(x)b|c)', 32, [14, 4, 0, 1, 2, 23, 9, 0, 1, 17, 0, 16, 97, 17, 1, 18, 12, 0, 6, 16, 98, 15, 3, 16, 99, 1], 1, {'x': 1}, ('x',), ['ab', 'ac', 'a', 'bc']), ('group_poss', '(ab)++c', 32, [14, 4, 0, 3, 4294967295, 28, 11, 1, 4294967295, 17, 0, 16, 97, 16, 98, 17, 1, 1, 16, 99, 1], 1, {}, (None,), ['ababc', 'abc', 'ababx']), ('group_poss_min', '(ab){1,3}+c', 32, [14, 4, 0, 3, 7, 28, 11, 1, 3, 17, 0, 16, 97, 16, 98, 17, 1, 1, 16, 99, 1], 1, {}, (None,), ['ababc', 'abc', 'abx']), ('repeat_tail_general', 'a+b+', 32, [14, 4, 0, 2, 4294967295, 24, 6, 1, 4294967295, 16, 97, 1, 24, 6, 1, 4294967295, 16, 98, 1, 1], 0, {}, (), ['aaabbb', 'ab', 'b']), ('repeat_uni_ignore', 'a*', 34, [14, 4, 0, 0, 4294967295, 24, 6, 0, 4294967295, 40, 97, 1, 1], 0, {}, (), ['AAA', 'aAa', 'bbb', 'İ']), ('repeat_uni_ignore_not', 'a*', 34, [14, 4, 0, 0, 4294967295, 24, 6, 0, 4294967295, 40, 97, 1, 1], 0, {}, (), ['å', 'Å', 'A']), ('bytes_repeat_ignore', b'a*', 2, [14, 4, 0, 0, 4294967295, 24, 6, 0, 4294967295, 32, 97, 1, 1], 0, {}, (), [b'AAA', b'bbb']), ('bytes_repeat_loc_ignore', b'a*', 6, [14, 4, 0, 0, 4294967295, 24, 6, 0, 4294967295, 36, 97, 1, 1], 0, {}, (), [b'AAA', b'bbb']), ('dot_repeat', '.*x', 32, [14, 4, 0, 1, 4294967295, 24, 5, 0, 4294967295, 2, 1, 16, 120, 1], 0, {}, (), ['abcxdef', 'ab\ncx']), ('dotall_repeat', '.*x', 48, [14, 4, 0, 1, 4294967295, 24, 5, 0, 4294967295, 3, 1, 16, 120, 1], 0, {}, (), ['ab\ncx', 'x']), ('any_repeat', 'a.b*', 32, [14, 8, 1, 2, 4294967295, 1, 1, 97, 0, 16, 97, 2, 24, 6, 0, 4294967295, 16, 98, 1, 1], 0, {}, (), ['aXb', 'a\nb'])]

for name, pat, flags, code, groups, groupindex, indexgroup, subjects in CASES:
    show(name + ' ctor', lambda: repr(_sre.compile(pat, flags, code, groups, groupindex, indexgroup)))
    p = _sre.compile(pat, flags, code, groups, groupindex, indexgroup)
    show(name + ' pattrs', lambda: (p.pattern, p.flags, p.groups, repr(p), str(p), p.groupindex, type(p.groupindex).__name__))
    show(name + ' pclass', lambda: (type(p).__name__, type(p).__module__, type(p).__qualname__, p == p, p == 'x', hash(p) == hash(p), p.__copy__() is p, p.__deepcopy__({}) is p))
    for si, subj in enumerate(subjects):
        pre = name + ' s%d ' % si
        show(pre + 'match', lambda p=p, subj=subj: (lambda m: None if m is None else (m.span(), m.group(), m.groups(), m.groups('D'), m.groupdict(), m.groupdict('D'), m.lastindex, m.lastgroup, m.regs, m.pos, m.endpos, False if m is None else True, repr(m), m[0], m.__copy__() is m, m.__deepcopy__({}) is m))(p.prefixmatch(subj)))
        show(pre + 'search', lambda p=p, subj=subj: (lambda m: None if m is None else (m.span(), m.group(), m.groups(), m.groupdict(), m.lastindex, m.lastgroup, m.regs, repr(m)))(p.search(subj)))
        show(pre + 'fullmatch', lambda p=p, subj=subj: (lambda m: None if m is None else (m.span(), m.group(), m.groups(), m.groupdict(), m.lastindex, m.lastgroup))(p.fullmatch(subj)))
        show(pre + 'findall', lambda p=p, subj=subj: p.findall(subj))
        show(pre + 'finditer', lambda p=p, subj=subj: [m.span() for m in p.finditer(subj)])
        show(pre + 'split', lambda p=p, subj=subj: p.split(subj))
        show(pre + 'split1', lambda p=p, subj=subj: p.split(subj, 1))
        show(pre + 'splitneg', lambda p=p, subj=subj: p.split(subj, -1))
        show(pre + 'sub', lambda p=p, subj=subj: p.sub('X', subj))
        show(pre + 'subn', lambda p=p, subj=subj: p.subn('X', subj, 2))
        show(pre + 'subneg', lambda p=p, subj=subj: p.sub('X', subj, -1))
        show(pre + 'sublambda', lambda p=p, subj=subj: p.sub(lambda m: m.group(0) + m.group(0), subj))
        show(pre + 'subnone', lambda p=p, subj=subj: p.sub(lambda m: None, subj))
        show(pre + 'pos', lambda p=p, subj=subj: (lambda m: None if m is None else (m.span(), m.pos, m.endpos))(p.search(subj, 1, max(0, len(subj) - 1))))
        show(pre + 'posneg', lambda p=p, subj=subj: (lambda m: None if m is None else (m.span(), m.pos, m.endpos))(p.search(subj, -2, -1)))
        show(pre + 'posbig', lambda p=p, subj=subj: (lambda m: None if m is None else (m.span(), m.pos, m.endpos))(p.search(subj, 99, 0)))
        m = p.search(subj)
        if m is not None:
            show(pre + 'groups_all', lambda m=m: [m.group(i) for i in range(m.re.groups + 1)])
            show(pre + 'spans_all', lambda m=m: [(m.start(i), m.end(i), m.span(i)) for i in range(m.re.groups + 1)])
            for key, val in groupindex.items():
                show(pre + 'gname_' + key, lambda m=m, key=key: (m.group(key), m.start(key), m.end(key), m.span(key), m[key]))
            show(pre + 'badgroup', lambda m=m: m.group(99))
            show(pre + 'badname', lambda m=m: m.group('nope'))
            show(pre + 'badstart', lambda m=m: m.start(99))
            def scan_seq(p=p, subj=subj):
                sc = p.scanner(subj)
                out = [sc.pattern is p]
                for fn in (sc.match, sc.search, sc.prefixmatch, sc.search):
                    r = fn()
                    out.append(None if r is None else (r.span(), r.group()))
                return out
            show(pre + 'scanner', scan_seq)

# ---------------------------------------------------------- direct _sre surface
print('consts', _sre.MAGIC, _sre.CODESIZE, _sre.MAXREPEAT, _sre.MAXGROUPS, _sre.copyright)
show('getcodesize', lambda: _sre.getcodesize())
show('getcodesize extra', lambda: _sre.getcodesize(1))
for cp in [-1, 0, 65, 90, 97, 122, 127, 128, 0x130, 0xdf, 0x1e9e, 0x212a, 0x1fbe, 0x345, 0x10400, 0x10ffff, 0x110000]:
    show('ascii_iscased %d' % cp, lambda cp=cp: _sre.ascii_iscased(cp))
    show('ascii_tolower %d' % cp, lambda cp=cp: _sre.ascii_tolower(cp))
    show('unicode_iscased %d' % cp, lambda cp=cp: _sre.unicode_iscased(cp))
    show('unicode_tolower %d' % cp, lambda cp=cp: _sre.unicode_tolower(cp))
show('ascii_iscased str', lambda: _sre.ascii_iscased('a'))
show('unicode_tolower float', lambda: _sre.unicode_tolower(1.0))
show('ascii_tolower extra', lambda: _sre.ascii_tolower(1, 2))
show('ascii_tolower kw', lambda: _sre.ascii_tolower(character=1))

# compile error surface
def comp(code, groups=0, gi=None, ig=(), pattern=None, flags=0):
    if gi is None:
        gi = {}
    return _sre.compile(pattern, flags, code, groups, gi, ig)

for code in [[], [0], [1, 1], [17, 1], [16, 97], [4, 0, 0, 1, 1, 0, 1], [13, 2, 0, 1], [14, 1, 0, 0, 0, 1]]:
    show('badcode ' + repr(code), lambda code=code: comp(code))
show('code overflow', lambda: comp([1], pattern='a', flags=0) if False else _sre.compile('a', 0, [0x100000000], 0, {}, ()))
show('code negative', lambda: _sre.compile('a', 0, [-1], 0, {}, ()))
show('code not list', lambda: _sre.compile('a', 0, (1,), 0, {}, ()))
show('code str', lambda: _sre.compile('a', 0, 'x', 0, {}, ()))
show('groups neg', lambda: comp([1], groups=-1))
show('gi not dict', lambda: _sre.compile('a', 0, [1], 0, (), ()))
show('ig not tuple', lambda: _sre.compile('a', 0, [1], 0, {}, {}))
show('pattern int', lambda: comp([1], pattern=1))
show('pattern list', lambda: comp([1], pattern=[]))
show('pattern bytes', lambda: repr(comp([1], pattern=b'x', flags=0)))
show('compile missing', lambda: _sre.compile('a', 0))
show('compile kw', lambda: repr(_sre.compile(pattern='a', flags=0, code=[1], groups=0, groupindex={}, indexgroup=())))
show('compile badkw', lambda: _sre.compile('a', 0, [1], 0, {}, (), foo=1))
show('compile flags str', lambda: _sre.compile('a', 'x', [1], 0, {}, ()))

# template constructor
for tmpl in [[], ['a', 'b'], ['a', 0], [b'', 0, b''], ['a', 0, ''], ['a', 0, 'b', 1, 'c'], ['a', -1, 'b'], ['a', 'x', 'b'], ['a', 0, 3], [1, 0, 2]]:
    show('tmpl ' + repr(tmpl), lambda tmpl=tmpl: _sre.template('pat', tmpl).__class__.__name__)
show('tmpl notlist', lambda: _sre.template('pat', ('a',)))
show('tmpl kw', lambda: _sre.template(pattern='pat', template=['a']))

# match / pattern attributes and errors
p = _sre.compile('(a)(?P<b>b)?', 0, [14,8,1,1,2,1,0,97,0,17,0,16,97,17,1,23,9,0,1,17,2,16,98,17,3,18,1], 2, {'b': 2}, (None, 'b'))
show('pat repr', lambda: (repr(p), str(p), p.pattern, p.flags, p.groups, repr(p.groupindex), type(p.groupindex).__name__))
for attr in ['pattern', 'flags', 'groups', 'groupindex']:
    show('pat set ' + attr, lambda attr=attr: setattr(p, attr, None))
    show('pat del ' + attr, lambda attr=attr: delattr(p, attr))
m = p.match('ab')
show('m repr', lambda: (repr(m), str(m), m.string, m.re, m.re is p, m.pos, m.endpos, m.span(), m.group(), m.groups(), m.groupdict(), m.lastindex, m.lastgroup, m.regs))
for attr in ['string', 're', 'pos', 'endpos']:
    show('m set ' + attr, lambda attr=attr: setattr(m, attr, None))
    show('m del ' + attr, lambda attr=attr: delattr(m, attr))
for attr in ['lastindex', 'lastgroup', 'regs']:
    show('m set ' + attr, lambda attr=attr: setattr(m, attr, 0))
    show('m del ' + attr, lambda attr=attr: delattr(m, attr))
show('group multi', lambda: m.group(0, 1, 2))
show('group kw', lambda: m.group(group=0))
show('group none', lambda: m.group(None))
show('group float', lambda: m.group(1.0))
show('group neg', lambda: m.group(-1))
show('group big', lambda: m.group(3))
show('group name', lambda: (m.group('b'), m.start('b'), m.end('b'), m.span('b'), m['b']))
show('groups default', lambda: m.groups('X'))
show('groupdict default', lambda: m.groupdict('X'))
show('start kw', lambda: m.start(group=0))
show('span kw', lambda: m.span(group=0))
show('end extra', lambda: m.end(0, 1))
show('groups kw', lambda: m.groups(default='Z'))
show('groupdict kw', lambda: m.groupdict(default='Z'))
show('expand kw', lambda: m.expand(template='x'))
show('copy', lambda: (m.__copy__() is m, m.__deepcopy__({}) is m))
show('m eq', lambda: (m == m, m == p.match('ab'), m == 1, m != m))
show('m getitem int', lambda: m[0])
show('m getitem slice', lambda: m[0:1])
show('m getitem name', lambda: m['b'])
show('expand noarg', lambda: m.expand())
show('match noargs', lambda: p.match())
show('match str kw', lambda: p.match(string='ab'))
show('match foo kw', lambda: p.match('ab', foo=1))
show('match pos str', lambda: p.match('ab', 'x'))
show('search int', lambda: p.search(1))
show('search None', lambda: p.search(None))
show('search bytearray', lambda: p.search(bytearray(b'ab')))
show('bytespat str', lambda: _sre.compile(None, 0, [1], 0, {}, ()).prefixmatch(b'ab'))
show('strpat bytes', lambda: p.prefixmatch(b'ab'))

p2 = _sre.compile('(?P<x>a)(b)?', 0, [14,8,1,1,2,1,0,97,0,17,0,16,97,17,1,23,9,0,1,17,2,16,98,17,3,18,1], 2, {'x': 1}, ('x', None))
show('sub tmpl name', lambda: p2.sub(r'[\g<x>]', 'ab'))
show('subn tmpl group0', lambda: p2.subn(r'<\g<0>>', 'abx'))
show('sub tmpl backref', lambda: p2.sub(r'\2-\1', 'ab'))
show('sub tmpl escape', lambda: p2.sub(r'\g<x>\n', 'ab'))
show('expand tmpl', lambda: p2.match('ab').expand(r'(\g<x>,\g<2>)'))
show('expand badgroup', lambda: p2.match('ab').expand(r'\g<9>'))
show('expand badname', lambda: p2.match('ab').expand(r'\g<nope>'))
show('sub callable', lambda: p2.sub(lambda mm: mm.group(1) * 2 if mm.group(1) else 'Z', 'aba'))
show('sub callable none', lambda: p2.subn(lambda mm: None, 'abab'))
show('sub callable bad', lambda: p2.sub(lambda mm: 1, 'ab'))
show('split callable?', lambda: p2.split('abab', 0))
bp = _sre.compile(b'(a)(b)?', 0, [14,8,1,1,2,1,0,97,0,17,0,16,97,17,1,23,9,0,1,17,2,16,98,17,3,18,1], 2, {}, ())
show('b sub bytes tmpl', lambda: bp.sub(rb'[\g<0>]', b'ab'))
show('b expand bytes tmpl', lambda: bp.match(b'ab').expand(b'(\1,\2)'))
