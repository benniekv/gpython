# Pinned UCD files for generate-re-casefix

These two files are the Unicode 17.0.0 (the version CPython 3.15.2 pins)
Unicode Character Database files needed to regenerate `Lib/re/_casefix.py`:

| File | Source URL | sha256 |
|---|---|---|
| `UnicodeData.txt` | `https://www.unicode.org/Public/17.0.0/ucd/UnicodeData.txt` | `2e1efc1dcb59c575eedf5ccae60f95229f706ee6d031835247d843c11d96470c` |
| `SpecialCasing.txt` | `https://www.unicode.org/Public/17.0.0/ucd/SpecialCasing.txt` | `efc25faf19de21b92c1194c111c932e03d2a5eaf18194e33f1156e96de4c9588` |

The files are the unmodified Unicode Character Database files (Unicode
licence v3), fetched on 2026-12-30. They are vendored so `-check` and the
tests never need the network or a Python interpreter.
