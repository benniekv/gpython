# Synthetic UCD fixture for cmd/makeunicodedata

This directory is a small hand-made Unicode Character Database fixture, not
upstream Unicode data. It has one synthetic `17.0.0` set and one synthetic
`3.2.0` compatibility set, named with the same `-<version>` suffix convention
CPython's `Tools/unicode/makeunicodedata.py` uses in `Tools/unicode/data/`.

It exercises every code path of the generator: letter/combining/numeric
properties, canonical decomposition and NFC composition pairs, fraction and
tag-prefixed decompositions, decimal/digit/numeric values, SpecialCasing and
CaseFolding, NameAliases and NamedSequences (through the Plane 15 PUA range),
blocks, EastAsianWidth, DerivedBidiClass `@missing` lines, DerivedCoreProperties
including InCB, mandatory LineBreak, normalization quick checks, grapheme
breaks, emoji Extended_Pictographic, derived name ranges, and the 3.2.0 change
records (bidi, category, decimal, mirrored, EastAsianWidth, numeric and
normalization changes).

The real Unicode 17.0.0 files are not vendored: fetch them into a cache
directory with `makeunicodedata -data DIR -download` (an explicit manual
network action). Normal and `-check` runs never use the network.
