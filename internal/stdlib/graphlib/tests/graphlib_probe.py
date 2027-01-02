# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

from graphlib import TopologicalSorter, CycleError

def show(label, fn):
    try:
        print(label, '=>', repr(fn()))
    except Exception as e:
        print(label, 'ERR', type(e).__name__, str(e))

ts = TopologicalSorter({'D': {'B', 'C'}, 'C': {'A'}, 'B': {'A'}})
show('static_order', lambda: list(ts.static_order()))
ts2 = TopologicalSorter()
ts2.add('A')
ts2.add('B', 'A')
ts2.add('C', 'B')
show('order2', lambda: list(ts2.static_order()))
ts3 = TopologicalSorter()
ts3.add('A', 'B')
ts3.add('B', 'A')
show('cycle_list', lambda: list(ts3.static_order()))
show('cycle_prepare', lambda: ts3.prepare())
show('cycle_error_msg', lambda: str(CycleError(('a', 'b'), ('a', 'b', 'a'))))
show('cycle_error_args', lambda: CycleError(('a', 'b'), ('a', 'b', 'a')).args)
ts4 = TopologicalSorter({'B': {'A'}, 'C': {'A'}})
ts4.prepare()
show('ready1', lambda: (sorted(ts4.get_ready()), sorted(ts4.get_ready())))
show('active1', lambda: ts4.is_active())
ts4.done('A')
show('ready2', lambda: (sorted(ts4.get_ready()), ts4.is_active()))
ts4.done('B')
show('ready3', lambda: (sorted(ts4.get_ready()), ts4.is_active()))
ts4.done('C')
show('done_final', lambda: ts4.is_active())
show('get_ready_unprepared', lambda: TopologicalSorter().get_ready())
show('done_unprepared', lambda: TopologicalSorter().done('A'))
ts5 = TopologicalSorter({1: {2}, 3: {4}})
show('non_str', lambda: sorted(ts5.static_order()))
