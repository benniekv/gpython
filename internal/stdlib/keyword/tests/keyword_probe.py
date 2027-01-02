# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

import keyword
print('kwlist', keyword.kwlist)
print('softkwlist', keyword.softkwlist)
print('iskeyword', [keyword.iskeyword(w) for w in ('if', 'match', '_', 'class', 'foo', 'False', 'type')])
print('issoftkeyword', [keyword.issoftkeyword(w) for w in ('if', 'match', '_', 'case', 'type', 'foo')])
print('doc', repr(keyword.__doc__))
