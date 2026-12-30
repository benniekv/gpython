# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Differential test for phase 29 (PEP 701 f-string formalisation).
# The golden file internal/pytypes/tests/fstrings_pep701_golden.txt is generated from
# CPython 3.15.2 and verified byte-identical under CPython 3.15.3 and
# bin/gpython.  Every value and every SyntaxError text/position is produced by
# CPython 3.15.2's own parser and re-printed here without depending on
# gpython's set/dict iteration order.


def show(label, fn):
    try:
        print(label, "=>", repr(fn()))
    except Exception as e:
        print(label, "!!", type(e).__name__, "|", str(e))


doc = "pep701 f-string formalisation"

d = {"k": "v"}
x = "hi"
y = 3
w = 5
p = 2
a = [1, 2, 3]

# --- same-quote nested strings and f-strings ---
show("same_quote_subscript", lambda: f"{d["k"]}")
show("same_quote_single_inner", lambda: f"{'a'}")
show("other_quote_inner", lambda: f'{"a"}')
show("nested_fstring_other", lambda: f"{f'{x}'}")
show("nested_fstring_same", lambda: f"{f"{x}"}")
show("nested_fstring_same_deep", lambda: f"{f"{f"{f"{f"{1+1}"}"}"}"}")
show("nested_fstring_same_7", lambda: f"{f"{f"{f"{f"{f"{f"{1}"}"}"}"}"}"}")

# --- backslashes, comments and multiline expressions ---
show("backslash_newline_escape", lambda: f"{'\n'!r}")
show("backslash_tab_escape", lambda: f"{'\t'!r}")
show("backslash_backslash", lambda: f"{'\\'!r}")
show("raw_with_expr", lambda: rf"\n{x}")
show("comment_in_expr", lambda: f"""{x  # a comment
}""")
show("comment_before_op", lambda: f"""{y # comment
+ 1}""")
show("multiline_expr", lambda: f"""{x +
 '!'}""")
show("backslash_continuation", lambda: f""" {1 + \
2} """)
show("escaped_braces", lambda: f"{{{{}}}}")
show("escaped_quotes", lambda: f"\"{x}\"")

# --- conversions and debug '=' ---
show("conv_r", lambda: f"{x!r}")
show("conv_s", lambda: f"{y!s}")
show("conv_a", lambda: f"{'é'!a}")
show("debug_plain", lambda: f"{x=}")
show("debug_spaces", lambda: f"{x = }")
show("debug_leading_space", lambda: f"{ x = }")
show("debug_r", lambda: f"{x=!r}")
show("debug_s", lambda: f"{x = !s}")
show("debug_spec", lambda: f"{x=:>10}")
show("debug_spec_spaces", lambda: f"{x = :>10}")
show("debug_expr", lambda: f"{x + '!' = }")
show("debug_compare", lambda: f"{x == 'hi'=}")
show("debug_comment", lambda: f"""{x # c
=}""")

# --- format specs ---
show("spec_nested", lambda: f"{y:{w}.{p}f}")
show("spec_nested_multi", lambda: f"{x:{w}.{p}f}")
show("spec_conv", lambda: f"{x!r:>10}")
show("spec_double_nested", lambda: f"{y:{w:{p}f}}")
show("spec_empty", lambda: f"{x:}")
show("spec_nested_field_conv", lambda: f"{y:{w!s}}")
show("spec_debug_nested", lambda: f"{x=:{w}}")

# --- arbitrary expressions ---
show("expr_lambda_paren", lambda: f"{(lambda v: v * 2)(3)}")
show("expr_walrus", lambda: f"{(x := 7)}")
show("expr_dict", lambda: f"{ {'a': 1}['a'] }")
show("expr_slice", lambda: f"{a[1:2]}")
show("expr_slice_step", lambda: f"{a[::2]}")
show("expr_starred_list", lambda: f"{[1, *a]}")
show("expr_starred_tuple", lambda: f"{*a,}")
show("expr_dict_unpack", lambda: f"{ {**d, 'x': 2}['x'] }")
show("expr_ifexp", lambda: f"{x if y else 'no'}")
show("expr_listcomp", lambda: f"{[v * 2 for v in a]}")
show("expr_setcomp", lambda: f"{sorted({v % 2 for v in a})}")
show("expr_dictcomp", lambda: f"{ {str(v): v for v in a} }")
show("expr_tuple_no_parens", lambda: f"{x, y}")


def yield_fstring():
    yield f"{(yield 'inner')!r}"


gy = yield_fstring()
show("expr_yield_inner", lambda: next(gy))
show("expr_yield_outer", lambda: gy.send("sent"))

# --- error texts and positions ---
ERRORS = [
    'f"abc',
    'f"""abc',
    'f"x}"',
    'f"{}"',
    'f"{x"',
    'f"{x!}"',
    'f"{x! r}"',
    'f"{!r}"',
    'f"{:}"',
    'f"{x!r!s}"',
    'f"{x!z}"',
    'f"{x!rs}"',
    'f"{lambda x: x}"',
    'f"{1 +}"',
    'f"{-=}"',
    'f"{x:{w}"',
    'f"{x:{{}}"',
    'f"{x:{w:{p:{q}}}}"',
    'f"{x\'}"',
    'f"{x\\}"',
    'f"{x]}"',
    'f"{x)}"',
    'f"{(x}"',
    'f"{[}"',
    'f"{x # comment}"',
]


def syntax_report(src):
    try:
        compile(src, "<fstring>", "eval")
    except SyntaxError as e:
        return (e.args[0], e.lineno, e.offset, e.end_lineno, e.end_offset)
    return ("OK",)


for index, src in enumerate(ERRORS):
    show("error_%02d_%s" % (index, src), lambda src=src: syntax_report(src))

doc = "finished"
