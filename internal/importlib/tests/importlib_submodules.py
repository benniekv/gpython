"""Differential probe for the carried importlib submodules (phase 51).

Prints importlib.util.find_spec results for the importlib package and the
submodules gpython carries, normalised so that the CPython installation
prefix and gpython's virtual /lib/python3.15 prefix compare equal: an origin
or search location is printed relative to the importlib directory, never as
an absolute path. It also prints the importlib and importlib.util API surface
the submodules build on.

The public APIs of importlib.resources and importlib.metadata are not
called: importing either package stops under gpython at a stdlib prerequisite
it does not have yet (collections -> _collections_abc iter(b'')), so the
import works on CPython and raises TypeError under gpython. Their specs still
resolve through find_spec, which is what this script checks.
"""
import importlib
import importlib.util
import sys


def relative_to_importlib(path):
    marker = '/importlib'
    index = path.find(marker)
    if index == -1:
        return path
    return path[index + 1:]


def describe(name):
    spec = importlib.util.find_spec(name)
    if spec is None:
        return name, None
    locations = spec.submodule_search_locations
    if locations is None:
        locs = None
    else:
        locs = [relative_to_importlib(loc) for loc in locations]
    loader = type(spec.loader).__name__ if spec.loader is not None else None
    return (spec.name, relative_to_importlib(spec.origin), loader, locs, spec.parent)


for name in [
    'importlib',
    'importlib._abc',
    'importlib.abc',
    'importlib.readers',
    'importlib.simple',
    'importlib.resources',
    'importlib.metadata',
]:
    print('spec', describe(name))

for name in ['sys', 'builtins', '_imp']:
    print('builtin', describe(name))

print('file', relative_to_importlib(importlib.__file__))
print('all', importlib.__all__)
print('resolve', importlib.util.resolve_name('.abc', 'importlib'))
print('magic', importlib.util.MAGIC_NUMBER)
print('cache', importlib.util.cache_from_source('/tmp/pkg/x.py'))
print('source', importlib.util.source_from_cache('/tmp/pkg/__pycache__/x.cpython-315.pyc'))
print('loaded', 'importlib.resources' in sys.modules, 'importlib.metadata' in sys.modules)
print('missing', importlib.util.find_spec('importlib.missing'))
