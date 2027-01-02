# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import tomllib
from tomllib import TOMLDecodeError

def show(label, fn):
    try:
        print(label, '=>', repr(fn()))
    except Exception as e:
        print(label, 'ERR', type(e).__name__, str(e))

print('all', sorted(tomllib.__all__))
doc = '''
title = "TOML Example"
count = 42
neg = -17
hexv = 0x10
binv = 0b101
octv = 0o17
flt = 3.14
big = 1e6
flag = true
off = false
str1 = 'literal\\n'
str2 = "basic\\t\\u00e9"
multi = """
line1
line2"""
arr = [1, 2, 3]
nested = [[1, 2], ["a", "b"]]
inline = { x = 1, y = "two" }
[table]
a = 1
b = "two"
[table.sub]
c = 3
[[items]]
name = "first"
[[items]]
name = "second"
'''
show('loads', lambda: tomllib.loads(doc))
show('loads_empty', lambda: tomllib.loads(''))
show('loads_comment', lambda: tomllib.loads('# hi\n'))
show('loads_dotted', lambda: tomllib.loads('a.b.c = 1\na.b.d = 2'))
show('loads_quoted_key', lambda: tomllib.loads('"a b" = 1\n\'c d\' = 2'))
show('loads_multiline_arr', lambda: tomllib.loads('a = [\n 1,\n 2,\n]'))
show('loads_dates', lambda: tomllib.loads('d = 1979-05-27\ndt = 1979-05-27T07:32:00Z\nt = 07:32:00\n'))
show('loads_bad', lambda: tomllib.loads('a = '))
show('loads_bad2', lambda: tomllib.loads('a = 1\nb'))
show('loads_bad3', lambda: tomllib.loads('[a]\nx=1\n[a]\ny=2'))
show('parse_float', lambda: tomllib.loads('pi = 3.14159', parse_float=lambda s: ('F', s)))
show('parse_float_bad', lambda: tomllib.loads('pi = 3.14', parse_float=1))
show('toml_decode_error_type', lambda: (TOMLDecodeError.__module__, issubclass(TOMLDecodeError, ValueError)))
show('loads_nonstr', lambda: tomllib.loads(1))
show('loads_bytes', lambda: tomllib.loads(b'a = 1'))
show('load_bytes', lambda: tomllib.load(__import__('io').BytesIO(b'a = 1')))
