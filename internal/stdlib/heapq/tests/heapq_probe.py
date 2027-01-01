# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""Differential probe for _heapq and heapq (phase 55).

Output is byte-identical under CPython 3.15.3 and bin/gpython.
"""
import _heapq, _bisect
h = []
for x in [5,1,3,9,7]: _heapq.heappush(h, x)
print(h, [_heapq.heappop(h) for _ in range(5)])
print(_heapq.heappushpop([], 4))
h = [5,1,3]
_heapq.heapify(h); print(h, _heapq.heapreplace(h, 0), h)
h = [1,2,3]; _heapq.heapify_max(h); print(h, _heapq.heappop_max(h), h)
print(_bisect.bisect_left([1,2,2,3],2), _bisect.bisect_right([1,2,2,3],2))
a=[1,3]; _bisect.insort_left(a,2); _bisect.insort_right(a,2); print(a)
print(_bisect.bisect_left([1,2,3], 2, key=lambda v:-v), _bisect.bisect_left([1,2,3], -2, key=lambda v:-v))
import heapq, bisect
h=[5,1,3]; heapq.heapify(h); print(heapq.heappop(h))
heapq.heappush(h, 9); print(heapq.nlargest(2, h), heapq.nsmallest(2, h))
b=[1,2,3]; print(bisect.bisect_left(b,2), bisect.bisect_right(b,2))
