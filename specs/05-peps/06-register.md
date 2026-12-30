# 06 - PEP register

Every PEP gpython tracks, in PEP-number order, with the metadata the
official index at `https://peps.python.org/api/peps.json` serves
(retrieved 2026-12-30, 750 entries, sha256
`03bdca75a84dd32300394b664c8de83d445f761fe4b346112b41c60dbeac16a4`).
The title, status, type, version and URL columns are taken verbatim from that
index; the group and disposition columns are this project's classification.

Group keys: **L** language, compiler and VM; **I** import system and
modules; **R** runtime, builtins and stdlib; **B** building and testing
standards; **N** not applicable to gpython (see `07-not-applicable.md`).

Disposition **Adhere** means the PEP changes observable behaviour of
CPython 3.15 and gpython must match it, or record a deviation; **Standard**
means it governs how the code and tests are written; **Not applicable**
names the category that explains why the PEP does not oblige gpython
(the categories and the per-PEP reasoning are in `07-not-applicable.md`).

| PEP | Title | Status | Type | Version | Group | Disposition | URL |
|---:|---|---|---|---|---|---|---|
| 0 | Index of Python Enhancement Proposals (PEPs) | Active | Informational | - | B | Active index | https://peps.python.org/pep-0000/ |
| 1 | PEP Purpose and Guidelines | Active | Process | - | B | Active process | https://peps.python.org/pep-0001/ |
| 8 | Style Guide for Python Code | Active | Process | - | B | Active process | https://peps.python.org/pep-0008/ |
| 257 | Docstring Conventions | Active | Informational | - | B | Active informational | https://peps.python.org/pep-0257/ |
| 263 | Defining Python Source Code Encodings | Final | Standards Track | 2.3 | L | Adhere | https://peps.python.org/pep-0263/ |
| 302 | New Import Hooks | Final | Standards Track | 2.3 | I | Adhere | https://peps.python.org/pep-0302/ |
| 328 | Imports: Multi-Line and Absolute/Relative | Final | Standards Track | 2.4, 2.5, 2.6 | I | Adhere | https://peps.python.org/pep-0328/ |
| 338 | Executing modules as scripts | Final | Standards Track | 2.5 | I | Adhere | https://peps.python.org/pep-0338/ |
| 366 | Main module explicit relative imports | Final | Standards Track | 2.6, 3.0 | I | Adhere | https://peps.python.org/pep-0366/ |
| 378 | Format Specifier for Thousands Separator | Final | Standards Track | 2.7, 3.1 | R | Adhere | https://peps.python.org/pep-0378/ |
| 384 | Defining a Stable ABI | Final | Standards Track | 3.2 | N | Not applicable (C API) | https://peps.python.org/pep-0384/ |
| 387 | Backwards Compatibility Policy | Active | Process | - | B | Standard | https://peps.python.org/pep-0387/ |
| 399 | Pure Python/C Accelerator Module Compatibility Requirements | Final | Informational | 3.3 | B | Standard | https://peps.python.org/pep-0399/ |
| 420 | Implicit Namespace Packages | Final | Standards Track | 3.3 | I | Adhere | https://peps.python.org/pep-0420/ |
| 428 | The pathlib module -- object-oriented filesystem paths | Final | Standards Track | 3.4 | R | Adhere | https://peps.python.org/pep-0428/ |
| 435 | Adding an Enum type to the Python standard library | Final | Standards Track | 3.4 | R | Adhere | https://peps.python.org/pep-0435/ |
| 441 | Improving Python ZIP Application Support | Final | Standards Track | 3.5 | R | Adhere | https://peps.python.org/pep-0441/ |
| 442 | Safe object finalization | Final | Standards Track | 3.4 | R | Adhere | https://peps.python.org/pep-0442/ |
| 448 | Additional Unpacking Generalizations | Final | Standards Track | 3.5 | L | Adhere | https://peps.python.org/pep-0448/ |
| 451 | A ModuleSpec Type for the Import System | Final | Standards Track | 3.4 | I | Adhere | https://peps.python.org/pep-0451/ |
| 461 | Adding % formatting to bytes and bytearray | Final | Standards Track | 3.5 | R | Adhere | https://peps.python.org/pep-0461/ |
| 465 | A dedicated infix operator for matrix multiplication | Final | Standards Track | 3.5 | L | Adhere | https://peps.python.org/pep-0465/ |
| 468 | Preserving the order of **kwargs in a function. | Final | Standards Track | 3.6 | L | Adhere | https://peps.python.org/pep-0468/ |
| 471 | os.scandir() function -- a better and faster directory iterator | Final | Standards Track | 3.5 | R | Adhere | https://peps.python.org/pep-0471/ |
| 479 | Change StopIteration handling inside generators | Final | Standards Track | 3.5 | L | Adhere | https://peps.python.org/pep-0479/ |
| 484 | Type Hints | Final | Standards Track | 3.5 | R | Adhere | https://peps.python.org/pep-0484/ |
| 487 | Simpler customisation of class creation | Final | Standards Track | 3.6 | L | Adhere | https://peps.python.org/pep-0487/ |
| 489 | Multi-phase extension module initialization | Final | Standards Track | 3.5 | I | Adhere | https://peps.python.org/pep-0489/ |
| 492 | Coroutines with async and await syntax | Final | Standards Track | 3.5 | L | Adhere | https://peps.python.org/pep-0492/ |
| 495 | Local Time Disambiguation | Final | Standards Track | 3.6 | R | Adhere | https://peps.python.org/pep-0495/ |
| 498 | Literal String Interpolation | Final | Standards Track | 3.6 | L | Adhere | https://peps.python.org/pep-0498/ |
| 503 | Simple Repository API | Final | Standards Track | - | N | Not applicable (packaging) | https://peps.python.org/pep-0503/ |
| 506 | Adding A Secrets Module To The Standard Library | Final | Standards Track | 3.6 | R | Adhere | https://peps.python.org/pep-0506/ |
| 508 | Dependency specification for Python Software Packages | Final | Standards Track | - | N | Not applicable (packaging) | https://peps.python.org/pep-0508/ |
| 509 | Add a private version to dict | Superseded | Standards Track | 3.6 | N | Superseded | https://peps.python.org/pep-0509/ |
| 515 | Underscores in Numeric Literals | Final | Standards Track | 3.6 | L | Adhere | https://peps.python.org/pep-0515/ |
| 519 | Adding a file system path protocol | Final | Standards Track | 3.6 | R | Adhere | https://peps.python.org/pep-0519/ |
| 520 | Preserving Class Attribute Definition Order | Final | Standards Track | 3.6 | L | Adhere | https://peps.python.org/pep-0520/ |
| 524 | Make os.urandom() blocking on Linux | Final | Standards Track | 3.6 | R | Adhere | https://peps.python.org/pep-0524/ |
| 525 | Asynchronous Generators | Final | Standards Track | 3.6 | L | Adhere | https://peps.python.org/pep-0525/ |
| 526 | Syntax for Variable Annotations | Final | Standards Track | 3.6 | L | Adhere | https://peps.python.org/pep-0526/ |
| 528 | Change Windows console encoding to UTF-8 | Final | Standards Track | 3.6 | N | Not applicable (platform encoding) | https://peps.python.org/pep-0528/ |
| 529 | Change Windows filesystem encoding to UTF-8 | Final | Standards Track | 3.6 | N | Not applicable (platform encoding) | https://peps.python.org/pep-0529/ |
| 530 | Asynchronous Comprehensions | Final | Standards Track | 3.6 | L | Adhere | https://peps.python.org/pep-0530/ |
| 538 | Coercing the legacy C locale to a UTF-8 based locale | Final | Standards Track | 3.7 | N | Not applicable (platform encoding) | https://peps.python.org/pep-0538/ |
| 540 | Add a new UTF-8 Mode | Final | Standards Track | 3.7 | R | Adhere | https://peps.python.org/pep-0540/ |
| 552 | Deterministic pycs | Final | Standards Track | 3.7 | I | Adhere | https://peps.python.org/pep-0552/ |
| 553 | Built-in breakpoint() | Final | Standards Track | 3.7 | R | Adhere | https://peps.python.org/pep-0553/ |
| 557 | Data Classes | Final | Standards Track | 3.7 | R | Adhere | https://peps.python.org/pep-0557/ |
| 560 | Core support for typing module and generic types | Final | Standards Track | 3.7 | R | Adhere | https://peps.python.org/pep-0560/ |
| 562 | Module __getattr__ and __dir__ | Final | Standards Track | 3.7 | I | Adhere | https://peps.python.org/pep-0562/ |
| 563 | Postponed Evaluation of Annotations | Superseded | Standards Track | 3.7 | L | Superseded (by PEP 649/749) | https://peps.python.org/pep-0563/ |
| 564 | Add new time functions with nanosecond resolution | Final | Standards Track | 3.7 | R | Adhere | https://peps.python.org/pep-0564/ |
| 567 | Context Variables | Final | Standards Track | 3.7 | R | Adhere | https://peps.python.org/pep-0567/ |
| 569 | Python 3.8 Release Schedule | Final | Informational | 3.8 | N | Not applicable (release process) | https://peps.python.org/pep-0569/ |
| 570 | Python Positional-Only Parameters | Final | Standards Track | 3.8 | L | Adhere | https://peps.python.org/pep-0570/ |
| 572 | Assignment Expressions | Final | Standards Track | 3.8 | L | Adhere | https://peps.python.org/pep-0572/ |
| 573 | Module State Access from C Extension Methods | Final | Standards Track | 3.9 | N | Not applicable (C API) | https://peps.python.org/pep-0573/ |
| 574 | Pickle protocol 5 with out-of-band data | Final | Standards Track | 3.8 | R | Adhere | https://peps.python.org/pep-0574/ |
| 577 | Augmented Assignment Expressions | Withdrawn | Standards Track | 3.8 | N | Not applicable (not accepted) | https://peps.python.org/pep-0577/ |
| 578 | Python Runtime Audit Hooks | Final | Standards Track | 3.8 | R | Adhere | https://peps.python.org/pep-0578/ |
| 584 | Add Union Operators To dict | Final | Standards Track | 3.9 | R | Adhere | https://peps.python.org/pep-0584/ |
| 585 | Type Hinting Generics In Standard Collections | Final | Standards Track | 3.9 | R | Adhere | https://peps.python.org/pep-0585/ |
| 587 | Python Initialization Configuration | Final | Standards Track | 3.8 | N | Not applicable (C API) | https://peps.python.org/pep-0587/ |
| 590 | Vectorcall: a fast calling protocol for CPython | Final | Standards Track | 3.8 | N | Not applicable (C API) | https://peps.python.org/pep-0590/ |
| 593 | Flexible function and variable annotations | Final | Standards Track | 3.9 | L | Adhere | https://peps.python.org/pep-0593/ |
| 594 | Removing dead batteries from the standard library | Final | Standards Track | 3.11 | R | Adhere | https://peps.python.org/pep-0594/ |
| 597 | Add optional EncodingWarning | Final | Standards Track | 3.10 | R | Adhere | https://peps.python.org/pep-0597/ |
| 602 | Annual Release Cycle for Python | Active | Process | 3.9 | N | Not applicable (release process) | https://peps.python.org/pep-0602/ |
| 604 | Allow writing union types as `X | Y` | Final | Standards Track | 3.10 | R | Adhere | https://peps.python.org/pep-0604/ |
| 612 | Parameter Specification Variables | Final | Standards Track | 3.10 | R | Adhere | https://peps.python.org/pep-0612/ |
| 613 | Explicit Type Aliases | Final | Standards Track | 3.10 | R | Adhere | https://peps.python.org/pep-0613/ |
| 614 | Relaxing Grammar Restrictions On Decorators | Final | Standards Track | 3.9 | L | Adhere | https://peps.python.org/pep-0614/ |
| 615 | Support for the IANA Time Zone Database in the Standard Library | Final | Standards Track | 3.9 | R | Adhere | https://peps.python.org/pep-0615/ |
| 616 | String methods to remove prefixes and suffixes | Final | Standards Track | 3.9 | R | Adhere | https://peps.python.org/pep-0616/ |
| 617 | New PEG parser for CPython | Final | Standards Track | 3.9 | N | Not applicable (parser generator) | https://peps.python.org/pep-0617/ |
| 618 | Add Optional Length-Checking To zip | Final | Standards Track | 3.10 | R | Adhere | https://peps.python.org/pep-0618/ |
| 623 | Remove wstr from Unicode | Final | Standards Track | 3.10 | N | Not applicable (C API) | https://peps.python.org/pep-0623/ |
| 624 | Remove Py_UNICODE encoder APIs | Final | Standards Track | 3.11 | N | Not applicable (C API) | https://peps.python.org/pep-0624/ |
| 626 | Precise line numbers for debugging and other tools. | Final | Standards Track | 3.10 | L | Adhere | https://peps.python.org/pep-0626/ |
| 632 | Deprecate distutils module | Final | Standards Track | 3.10 | R | Adhere | https://peps.python.org/pep-0632/ |
| 634 | Structural Pattern Matching: Specification | Final | Standards Track | 3.10 | L | Adhere | https://peps.python.org/pep-0634/ |
| 635 | Structural Pattern Matching: Motivation and Rationale | Final | Informational | 3.10 | L | Adhere | https://peps.python.org/pep-0635/ |
| 636 | Structural Pattern Matching: Tutorial | Final | Informational | 3.10 | L | Adhere | https://peps.python.org/pep-0636/ |
| 642 | Explicit Pattern Syntax for Structural Pattern Matching | Rejected | Standards Track | 3.10 | N | Not applicable (not accepted) | https://peps.python.org/pep-0642/ |
| 644 | Require OpenSSL 1.1.1 or newer | Final | Standards Track | 3.10 | N | Not applicable (C API) | https://peps.python.org/pep-0644/ |
| 646 | Variadic Generics | Final | Standards Track | 3.11 | R | Adhere | https://peps.python.org/pep-0646/ |
| 647 | User-Defined Type Guards | Final | Standards Track | 3.10 | R | Adhere | https://peps.python.org/pep-0647/ |
| 649 | Deferred Evaluation Of Annotations Using Descriptors | Final | Standards Track | 3.14 | L | Adhere | https://peps.python.org/pep-0649/ |
| 652 | Maintaining the Stable ABI | Final | Standards Track | 3.10 | N | Not applicable (C API) | https://peps.python.org/pep-0652/ |
| 654 | Exception Groups and except* | Final | Standards Track | 3.11 | L | Adhere | https://peps.python.org/pep-0654/ |
| 655 | Marking individual TypedDict items as required or potentially-missing | Final | Standards Track | 3.11 | R | Adhere | https://peps.python.org/pep-0655/ |
| 656 | Platform Tag for Linux Distributions Using Musl | Final | Standards Track | - | N | Not applicable (packaging) | https://peps.python.org/pep-0656/ |
| 657 | Include Fine Grained Error Locations in Tracebacks | Final | Standards Track | 3.11 | L | Adhere | https://peps.python.org/pep-0657/ |
| 659 | Specializing Adaptive Interpreter | Final | Informational | - | N | Not applicable (CPython internals) | https://peps.python.org/pep-0659/ |
| 661 | Sentinel Values | Final | Standards Track | 3.15 | L | Adhere | https://peps.python.org/pep-0661/ |
| 667 | Consistent views of namespaces | Final | Standards Track | 3.13 | L | Adhere | https://peps.python.org/pep-0667/ |
| 669 | Low Impact Monitoring for CPython | Final | Standards Track | 3.12 | N | Not applicable (CPython internals) | https://peps.python.org/pep-0669/ |
| 670 | Convert macros to functions in the Python C API | Final | Standards Track | 3.11 | N | Not applicable (C API) | https://peps.python.org/pep-0670/ |
| 673 | Self Type | Final | Standards Track | 3.11 | R | Adhere | https://peps.python.org/pep-0673/ |
| 675 | Arbitrary Literal String Type | Final | Standards Track | 3.11 | R | Adhere | https://peps.python.org/pep-0675/ |
| 678 | Enriching Exceptions with Notes | Final | Standards Track | 3.11 | L | Adhere | https://peps.python.org/pep-0678/ |
| 680 | tomllib: Support for Parsing TOML in the Standard Library | Final | Standards Track | 3.11 | R | Adhere | https://peps.python.org/pep-0680/ |
| 681 | Data Class Transforms | Final | Standards Track | 3.11 | R | Adhere | https://peps.python.org/pep-0681/ |
| 683 | Immortal Objects, Using a Fixed Refcount | Final | Standards Track | 3.12 | N | Not applicable (CPython internals) | https://peps.python.org/pep-0683/ |
| 684 | A Per-Interpreter GIL | Final | Standards Track | 3.12 | N | Not applicable (CPython internals) | https://peps.python.org/pep-0684/ |
| 686 | Make UTF-8 mode default | Final | Standards Track | 3.15 | L | Adhere | https://peps.python.org/pep-0686/ |
| 688 | Making the buffer protocol accessible in Python | Final | Standards Track | 3.12 | R | Adhere | https://peps.python.org/pep-0688/ |
| 689 | Unstable C API tier | Final | Standards Track | 3.12 | N | Not applicable (C API) | https://peps.python.org/pep-0689/ |
| 692 | Using TypedDict for more precise **kwargs typing | Final | Standards Track | 3.12 | R | Adhere | https://peps.python.org/pep-0692/ |
| 693 | Python 3.12 Release Schedule | Active | Informational | 3.12 | N | Not applicable (release process) | https://peps.python.org/pep-0693/ |
| 695 | Type Parameter Syntax | Final | Standards Track | 3.12 | L | Adhere | https://peps.python.org/pep-0695/ |
| 696 | Type Defaults for Type Parameters | Final | Standards Track | 3.13 | L | Adhere | https://peps.python.org/pep-0696/ |
| 698 | Override Decorator for Static Typing | Final | Standards Track | 3.12 | R | Adhere | https://peps.python.org/pep-0698/ |
| 699 | Remove private dict version field added in PEP 509 | Final | Standards Track | 3.12 | N | Not applicable (C API) | https://peps.python.org/pep-0699/ |
| 701 | Syntactic formalization of f-strings | Final | Standards Track | 3.12 | L | Adhere | https://peps.python.org/pep-0701/ |
| 702 | Marking deprecations using the type system | Final | Standards Track | 3.13 | R | Adhere | https://peps.python.org/pep-0702/ |
| 703 | Making the Global Interpreter Lock Optional in CPython | Final | Standards Track | 3.13 | N | Not applicable (CPython internals) | https://peps.python.org/pep-0703/ |
| 705 | TypedDict: Read-only items | Final | Standards Track | 3.13 | R | Adhere | https://peps.python.org/pep-0705/ |
| 709 | Inlined comprehensions | Final | Standards Track | 3.12 | L | Adhere | https://peps.python.org/pep-0709/ |
| 711 | PyBI: a standard format for distributing Python Binaries | Draft | Standards Track | - | N | Not applicable (packaging) | https://peps.python.org/pep-0711/ |
| 719 | Python 3.13 Release Schedule | Active | Informational | 3.13 | N | Not applicable (release process) | https://peps.python.org/pep-0719/ |
| 723 | Inline script metadata | Final | Standards Track | - | N | Not applicable (packaging) | https://peps.python.org/pep-0723/ |
| 728 | TypedDict with Typed Extra Items | Final | Standards Track | 3.15 | R | Adhere | https://peps.python.org/pep-0728/ |
| 734 | Multiple Interpreters in the Stdlib | Final | Standards Track | 3.14 | R | Adhere | https://peps.python.org/pep-0734/ |
| 741 | Python Configuration C API | Final | Standards Track | 3.14 | N | Not applicable (C API) | https://peps.python.org/pep-0741/ |
| 742 | Narrowing types with TypeIs | Final | Standards Track | 3.13 | R | Adhere | https://peps.python.org/pep-0742/ |
| 743 | Add Py_OMIT_LEGACY_API to the Python C API | Rejected | Standards Track | 3.15 | N | Not applicable (not accepted) | https://peps.python.org/pep-0743/ |
| 744 | JIT Compilation | Draft | Informational | 3.13 | N | Not applicable (CPython internals) | https://peps.python.org/pep-0744/ |
| 745 | Python 3.14 Release Schedule | Active | Informational | 3.14 | N | Not applicable (release process) | https://peps.python.org/pep-0745/ |
| 747 | Annotating Type Forms | Final | Standards Track | 3.15 | R | Adhere | https://peps.python.org/pep-0747/ |
| 749 | Implementing PEP 649 | Final | Standards Track | 3.14 | L | Adhere | https://peps.python.org/pep-0749/ |
| 750 | Template Strings | Final | Standards Track | 3.14 | L | Adhere | https://peps.python.org/pep-0750/ |
| 758 | Allow `except` and `except*` expressions without parentheses | Final | Standards Track | 3.14 | L | Adhere | https://peps.python.org/pep-0758/ |
| 761 | Deprecating PGP signatures for CPython artifacts | Active | Process | 3.14 | N | Not applicable (release process) | https://peps.python.org/pep-0761/ |
| 765 | Disallow return/break/continue that exit a finally block | Final | Standards Track | 3.14 | L | Adhere | https://peps.python.org/pep-0765/ |
| 768 | Safe external debugger interface for CPython | Final | Standards Track | 3.14 | N | Not applicable (C API) | https://peps.python.org/pep-0768/ |
| 776 | Emscripten Support | Active | Informational | 3.14 | N | Not applicable (platform port) | https://peps.python.org/pep-0776/ |
| 779 | Criteria for supported status for free-threaded Python | Final | Standards Track | 3.14 | N | Not applicable (CPython internals) | https://peps.python.org/pep-0779/ |
| 782 | Add PyBytesWriter C API | Final | Standards Track | 3.15 | N | Not applicable (C API) | https://peps.python.org/pep-0782/ |
| 784 | Adding Zstandard to the standard library | Final | Standards Track | 3.14 | R | Adhere | https://peps.python.org/pep-0784/ |
| 788 | Protecting the C API from Interpreter Finalization | Final | Standards Track | 3.15 | N | Not applicable (C API) | https://peps.python.org/pep-0788/ |
| 790 | Python 3.15 Release Schedule | Active | Informational | 3.15 | N | Not applicable (release process) | https://peps.python.org/pep-0790/ |
| 793 | PyModExport: A new entry point for C extension modules | Final | Standards Track | 3.15 | N | Not applicable (C API) | https://peps.python.org/pep-0793/ |
| 798 | Unpacking in Comprehensions | Final | Standards Track | 3.15 | L | Adhere | https://peps.python.org/pep-0798/ |
| 799 | A dedicated `profiling` package for organizing Python profiling tools | Final | Standards Track | 3.15 | R | Adhere | https://peps.python.org/pep-0799/ |
| 800 | Disjoint bases in the type system | Final | Standards Track | 3.15 | L | Adhere | https://peps.python.org/pep-0800/ |
| 803 | "abi3t": Stable ABI for Free-Threaded Builds | Final | Standards Track | 3.15 | N | Not applicable (C API) | https://peps.python.org/pep-0803/ |
| 810 | Explicit lazy imports | Final | Standards Track | 3.15 | I | Adhere | https://peps.python.org/pep-0810/ |
| 814 | Add frozendict built-in type | Final | Standards Track | 3.15 | L | Adhere | https://peps.python.org/pep-0814/ |
| 820 | PySlot: Unified slot system for the C API | Final | Standards Track | 3.15 | N | Not applicable (C API) | https://peps.python.org/pep-0820/ |
| 826 | Python 3.16 Release Schedule | Active | Informational | 3.16 | N | Not applicable (release process) | https://peps.python.org/pep-0826/ |
| 829 | Package Startup Configuration Files | Final | Standards Track | 3.15 | I | Adhere | https://peps.python.org/pep-0829/ |
| 831 | Frame Pointers Everywhere: Enabling System-Level Observability for Python | Final | Standards Track | 3.15 | N | Not applicable (CPython internals) | https://peps.python.org/pep-0831/ |
| 3120 | Using UTF-8 as the default source encoding | Final | Standards Track | 3.0 | L | Adhere | https://peps.python.org/pep-3120/ |
| 3131 | Supporting Non-ASCII Identifiers | Final | Standards Track | 3.0 | L | Adhere | https://peps.python.org/pep-3131/ |

Tracked PEPs: 156 (B 6, I 11, L 42, N 48, R 49).

## Regenerating this table

The table is generated, never hand-edited. The generator holds the
group assignment; the metadata comes from the index:

```sh
curl -sS -o /tmp/peps.json https://peps.python.org/api/peps.json
sha256sum /tmp/peps.json   # compare with the hash above
python3 specs/05-peps/gen_register.py /tmp/peps.json specs/05-peps/06-register.md
```

When the index changes, re-run the generator and review the diff: a
status change (for example a Draft PEP becoming Final, or a new PEP
for the next target version) is a change to this spec set.
