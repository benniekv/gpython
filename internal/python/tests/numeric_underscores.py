# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

"""PEP 515 numeric underscore tests."""

doc = "accepted"

assert 1_000 == 1000
assert 1_0 == 10
assert 1_000_000 == 1000000
assert 0_0 == 0
assert 00_0 == 0
assert isinstance(1_000, int)

assert 1_000.5 == 1000.5
assert 1_0e1_0 == 100000000000.0
assert 1_000. == 1000.0
assert 1_0.5_5 == 10.55
assert 1_0_0.5_5 == 100.55
assert .1_5 == 0.15
assert 1_0e-1_0 == 1e-09
assert isinstance(1_000.5, float)

assert 1_0j == 10j
assert 1_0.5_5j == 10.55j
assert 1_0e1_0j == 100000000000j
assert 1_0J == 10j
assert 1.5_5j == 1.55j
assert .1_0j == 0.1j

assert 1_000_000_000_000_000_000_000 == 10 ** 21
assert 1_0_000_000_000_000_000_000_000 == 10 ** 22
assert 1_000_000_000_000_000_000_000 + 1 == 10 ** 21 + 1

assert 0x_FF == 255
assert 0xFF_FF == 65535
assert 0x_f_f == 255
assert 0X_1 == 1
assert 0x1_2 == 18
assert 0o_7 == 7
assert 0o7_7 == 63
assert 0o_7_7 == 63
assert 0o1_2 == 10
assert 0b_1010 == 10
assert 0b1_010 == 10
assert 0b_1_0 == 2

doc = "identifiers"

_1 = 5
a_1 = 6
_ = 7
__ = 8
assert _1 + a_1 == 11
assert _ + __ == 15

doc = "rejected"


def check_syntax_error(src, message):
    try:
        compile(src, "<test>", "eval")
    except SyntaxError as exc:
        assert exc.args[0] == message, src
    else:
        assert False, src


check_syntax_error("1_", "invalid decimal literal")
check_syntax_error("1__0", "invalid decimal literal")
check_syntax_error("1_.5", "invalid decimal literal")
check_syntax_error("1._5", "invalid decimal literal")
check_syntax_error("1_e5", "invalid decimal literal")
check_syntax_error("1e_5", "invalid decimal literal")
check_syntax_error("1e+_5", "invalid decimal literal")
check_syntax_error("1_0_", "invalid decimal literal")
check_syntax_error("1_0.5_", "invalid decimal literal")
check_syntax_error("1_0._5", "invalid decimal literal")
check_syntax_error(".5_", "invalid decimal literal")
check_syntax_error("1_j", "invalid decimal literal")
check_syntax_error("1.5_j", "invalid decimal literal")
check_syntax_error("1._5j", "invalid decimal literal")
check_syntax_error("1_0j_", "invalid imaginary literal")
check_syntax_error("1_0j0", "invalid imaginary literal")
check_syntax_error("1_000abc", "invalid decimal literal")
check_syntax_error("0x_", "invalid hexadecimal literal")
check_syntax_error("0x1_", "invalid hexadecimal literal")
check_syntax_error("0x__1", "invalid hexadecimal literal")
check_syntax_error("0x1__2", "invalid hexadecimal literal")
check_syntax_error("0x_1_", "invalid hexadecimal literal")
check_syntax_error("0o_", "invalid octal literal")
check_syntax_error("0o7_", "invalid octal literal")
check_syntax_error("0o__7", "invalid octal literal")
check_syntax_error("0o_8", "invalid digit '8' in octal literal")
check_syntax_error("0o1_8", "invalid digit '8' in octal literal")
check_syntax_error("0b_", "invalid binary literal")
check_syntax_error("0b1_", "invalid binary literal")
check_syntax_error("0b__1", "invalid binary literal")
check_syntax_error("0b_2", "invalid digit '2' in binary literal")
check_syntax_error("0b1_2", "invalid digit '2' in binary literal")
check_syntax_error(
    "0_1",
    "leading zeros in decimal integer literals are not permitted; "
    "use an 0o prefix for octal integers")

doc = "finished"
