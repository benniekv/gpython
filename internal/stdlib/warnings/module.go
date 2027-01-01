// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package warnings implements CPython's _warnings accelerator and registers
// the Python module _warnings.
//
// CPython 3.15's Lib/warnings.py imports the pure-Python Lib/_py_warnings.py
// and then replaces warn, warn_explicit, filters, defaultaction, onceregistry
// and the filter lock with the nine names from the C accelerator
// (Modules/_warnings.c). This package supplies those nine names in Python
// source compiled at module execution; Lib/warnings.py itself is the carried
// CPython source and is unchanged.
//
// Recorded deviations from CPython 3.15.2:
//   - FIXME phase 56: the accelerator is Python source rather than C; filter
//     matching and message formatting call the same Lib/warnings.py helpers
//     CPython's pure-Python path uses.
//   - FIXME phase 67: the lock functions are no-op depth counters because
//     gpython runs one goroutine per interpreter Context.
package warnings

import "github.com/go-python/gpython/internal/pytypes"

// warningsAccelerator is the _warnings module.
var warningsAccelerator = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_warnings",
		Doc:  "Warning message accelerator.",
	},
	CodeSrc: warningsAcceleratorSource,
}

// warningsAcceleratorSource defines the nine names Lib/warnings.py imports
// from _warnings. Imports are done inside functions so the module dictionary
// has only those nine names, matching dir(_warnings) on CPython 3.15.
const warningsAcceleratorSource = `filters = []
_defaultaction = "default"
_onceregistry = {}
_warnings_context = __import__("_contextvars").ContextVar("_warnings_context")


def _acquire_lock():
    pass


def _release_lock():
    pass


def _filters_mutated_lock_held():
    import sys
    module = sys.modules.get("warnings")
    if module is not None and hasattr(module, "_filters_version"):
        module._filters_version += 1


def warn_explicit(message, category, filename, lineno, module=None, registry=None,
                  module_globals=None, source=None):
    import sys
    import builtins
    lineno = int(lineno)
    wm = sys.modules.get("warnings")
    if isinstance(message, builtins.Warning):
        text = str(message)
        category = message.__class__
    else:
        text = str(message)
        message = category(message)
    key = (text, category, lineno)
    if registry is None:
        registry = {}
    version = getattr(wm, "_filters_version", 0) if wm is not None else 0
    if registry.get("version", 0) != version:
        registry.clear()
        registry["version"] = version
    if registry.get(key):
        return
    action = None
    items = wm._get_filters() if wm is not None and hasattr(wm, "_get_filters") else filters
    for item in items:
        act, msg, cat, mod, ln = item
        msg_ok = msg is None or msg.match(text) is not None
        mod_ok = mod is None or (module is not None and mod.match(module) is not None)
        if msg_ok and issubclass(category, cat) and (ln == 0 or lineno == ln) and mod_ok:
            action = act
            break
    if action is None:
        action = wm.defaultaction if wm is not None else _defaultaction
    if action == "ignore":
        return
    if action == "error":
        raise message
    if action == "once":
        registry[key] = 1
        oncekey = (text, category)
        once = wm.onceregistry if wm is not None else _onceregistry
        if once.get(oncekey):
            return
        once[oncekey] = 1
    elif action in ("always", "all"):
        pass
    elif action == "module":
        registry[key] = 1
        altkey = (text, category, 0)
        if registry.get(altkey):
            return
        registry[altkey] = 1
    elif action == "default":
        registry[key] = 1
    else:
        raise RuntimeError("Unrecognized action (%r) in warnings.filters:\n %s" % (action, item))
    if wm is not None:
        wm._showwarnmsg(wm.WarningMessage(message, category, filename, lineno,
                                          module=module, source=source))


def warn(message, category=None, stacklevel=1, source=None, *, skip_file_prefixes=()):
    import sys
    import builtins
    if isinstance(message, builtins.Warning):
        category = message.__class__
    if category is None:
        category = builtins.UserWarning
    elif not isinstance(category, type):
        raise TypeError("category must be a Warning subclass, not '%s'" %
                        type(category).__name__)
    elif not issubclass(category, builtins.Warning):
        raise TypeError("category must be a Warning subclass, not class '%s'" %
                        category.__name__)
    if not isinstance(skip_file_prefixes, tuple):
        raise TypeError("warn() argument 'skip_file_prefixes' must be tuple, not %s" %
                        type(skip_file_prefixes).__name__)
    try:
        frame = sys._getframe(stacklevel)
    except Exception:
        globals = sys.__dict__
        filename = "<sys>"
        lineno = 0
    else:
        globals = frame.f_globals
        filename = frame.f_code.co_filename
        lineno = frame.f_lineno
    module = globals["__name__"] if "__name__" in globals else "<string>"
    registry = globals.setdefault("__warningregistry__", {})
    wm = sys.modules.get("warnings")
    if wm is not None:
        wm.warn_explicit(message, category, filename, lineno, module, registry,
                         globals, source=source)


del __builtins__
`

// init registers the module.
func init() {
	pytypes.RegisterModule(warningsAccelerator)
}
