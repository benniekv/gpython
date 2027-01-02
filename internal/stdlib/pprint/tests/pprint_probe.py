# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import io
import pprint

def show(label, fn):
    try:
        print(label, '=>', repr(fn()))
    except Exception as e:
        print(label, 'ERR', type(e).__name__, str(e))

print('all', sorted(pprint.__all__))
data = {'b': [1, 2, {'c': 'x' * 20}], 'a': (1, 2, 3), 'd': [4, 5]}
show('pformat', lambda: pprint.pformat(data))
show('pformat_w20', lambda: pprint.pformat(data, width=20))
show('pformat_indent', lambda: pprint.pformat(data, indent=4))
show('pformat_depth', lambda: pprint.pformat(data, depth=2))
show('pformat_compact', lambda: pprint.pformat([{'a': 1, 'b': 2}, {'c': 3, 'd': 4}], width=40, compact=True))
show('pformat_sort', lambda: pprint.pformat({'z': 1, 'a': 2}, sort_dicts=False))
show('saferepr_long', lambda: pprint.saferepr('x' * 100))
show('saferepr_list', lambda: pprint.saferepr(list(range(100))))
a = []
a.append(a)
r = pprint.saferepr(a)
print('saferepr_recursive_prefix', r.startswith('[<Recursion on list with id='), r.endswith('>]'))
show('isrecursive', lambda: pprint.isrecursive(a))
show('isrecursive2', lambda: pprint.isrecursive([1, 2]))
show('isreadable', lambda: pprint.isreadable({'a': [1, 2]}))
show('isreadable_long', lambda: pprint.isreadable('x' * 100))
buf = io.StringIO()
pprint.pprint({'x': [1, 2, 3]}, stream=buf)
show('pprint_stream', lambda: buf.getvalue())
show('pformat_class', lambda: pprint.PrettyPrinter(width=20, indent=2, depth=3, compact=True).pformat(data))
show('pformat_dict_order', lambda: pprint.pformat({'b': 1, 'a': 2}, sort_dicts=True))
show('pformat_nested', lambda: pprint.pformat([[[[1, 2, 3, 4, 5]]]], width=10))
show('pformat_bytes', lambda: pprint.pformat(b'abcdef' * 10, width=20))
show('pformat_float', lambda: pprint.pformat(1.0 / 3))
show('pformat_str', lambda: pprint.pformat('hello world' * 10, width=20))
show('pformat_expand', lambda: pprint.pformat({'a': [1, 2]}, width=10, expand=True))
