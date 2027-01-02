# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import string.templatelib as tl
from string.templatelib import Template, Interpolation

def show(label, fn):
    try:
        print(label, '=>', repr(fn()))
    except Exception as e:
        print(label, 'ERR', type(e).__name__, str(e))

print('public', sorted(name for name in dir(tl) if not name.startswith('__')))
name = 'Bob'
t = t"Hello {name!r:>8}!"
print('template', repr(t))
print('strings', t.strings)
print('interps', t.interpolations)
print('values', t.values)
it = Interpolation('x', 'name', 's', '')
print('interp', repr(it), it.value, it.expression, it.conversion, it.format_spec)
show('convert_none', lambda: tl.convert(5, None))
show('convert_r', lambda: tl.convert('x', 'r'))
show('convert_s', lambda: tl.convert(5, 's'))
show('convert_a', lambda: tl.convert('é', 'a'))
show('convert_bad', lambda: tl.convert(5, 'z'))
show('concat', lambda: repr(Template('a') + Template('b')))
show('iter', lambda: [repr(x) for x in Template('a', Interpolation(1, 'v', None, ''), 'b')])
show('unpickle', lambda: repr(tl._template_unpickle(('a', 'b'), (Interpolation(1, 'v', None, ''),))))
show('unpickle_bad', lambda: tl._template_unpickle(1))
show('module_doc', lambda: tl.__doc__)
show('template_doc', lambda: Template.__doc__)
show('interp_doc', lambda: Interpolation.__doc__)
