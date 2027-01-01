"""Differential probe for phase 56 warnings and _warnings against CPython 3.15.3.

Covers filters, simplefilter, resetwarnings, warn_explicit actions (error,
ignore, once, always, default), catch_warnings(record=True), formatwarning,
showwarning override, warning categories and argument errors. Golden generated
from python3.15 (CPython 3.15.3).
"""

import warnings

def show(label, fn):
    try:
        v = fn()
        print(label, repr(v))
    except Exception as e:
        print(label, type(e).__name__, str(e))

print("warn builtins", callable(warnings.warn), callable(warnings.warn_explicit))
print("default action", warnings.defaultaction)
print("onceregistry type", type(warnings.onceregistry).__name__)
print("filters type", type(warnings.filters).__name__)

warnings.resetwarnings()
show("simplefilter ignore", lambda: warnings.simplefilter("ignore", UserWarning))
show("filters len", lambda: len(warnings.filters))
show("reset", lambda: warnings.resetwarnings())
show("filters after reset", lambda: len(warnings.filters))

# explicit warn with error action
warnings.simplefilter("error", UserWarning)
show("warn error", lambda: warnings.warn_explicit("boom", UserWarning, "f.py", 10))
warnings.resetwarnings()

# ignore action records registry
reg = {}
warnings.simplefilter("ignore", UserWarning)
show("ignore returns", lambda: warnings.warn_explicit("quiet", UserWarning, "f.py", 11, registry=reg))
show("registry keys", lambda: sorted(reg.keys()))

# once action
warnings.resetwarnings()
warnings.simplefilter("once", UserWarning)
rec = []
with warnings.catch_warnings(record=True) as rec:
    warnings.simplefilter("once", UserWarning)
    warnings.warn("once-msg", UserWarning, stacklevel=1)
    warnings.warn("once-msg", UserWarning, stacklevel=1)
print("once count", len(rec), [type(m.message).__name__ for m in rec], [str(m.message) for m in rec] if rec else [])
print("once attrs", (rec[0].category.__name__, rec[0].lineno > 0, rec[0].filename.endswith("warnings_probe.py")) if rec else None)

# always records every time
with warnings.catch_warnings(record=True) as rec2:
    warnings.simplefilter("always", UserWarning)
    warnings.warn("always-msg", UserWarning)
    warnings.warn("always-msg", UserWarning)
print("always count", len(rec2), [str(m.message) for m in rec2])

# default records first occurrence
with warnings.catch_warnings(record=True) as rec3:
    warnings.simplefilter("default", UserWarning)
    warnings.warn("default-msg", UserWarning)
    warnings.warn("default-msg", UserWarning)
print("default count", len(rec3), [str(m.message) for m in rec3])

# formatwarning explicit
w = UserWarning("fmt")
show("formatwarning", lambda: warnings.formatwarning(w, UserWarning, "m.py", 9, line=""))
show("formatwarning line", lambda: warnings.formatwarning(w, UserWarning, "m.py", 9, line="    x = 1\n"))

# showwarning override
shown = []
with warnings.catch_warnings(record=False):
    warnings.simplefilter("always", UserWarning)
    old = warnings.showwarning
    warnings.showwarning = lambda message, category, filename, lineno, file=None, line=None: shown.append((str(message), category.__name__, filename.endswith("warnings_probe.py"), lineno > 0, line))
    warnings.warn("shown-msg", UserWarning)
    warnings.showwarning = old
print("shown", shown)

# categories and message warning instance
warnings.resetwarnings()
warnings.simplefilter("error", DeprecationWarning)
show("warn instance", lambda: warnings.warn(DeprecationWarning("dep")))
show("warn bad category", lambda: warnings.warn("x", 42))
show("warn bad subclass", lambda: warnings.warn("x", int))
show("skip type", lambda: warnings.warn("x", skip_file_prefixes=[]))
