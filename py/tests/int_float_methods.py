# Copyright 2026 The go-python Authors.  All rights reserved.
# Use of this source code is governed by a BSD-style
# license that can be found in the LICENSE file.

# Phase 7 int and float members (Gap 3) and the type __name__/__qualname__/
# __doc__ attributes. Every assertion uses CPython 3.15's answer; the file must
# produce identical output under python3.15 and gpython.

def check_error(exc_type, exc_message, fn):
    try:
        fn()
    except exc_type as e:
        assert str(e) == exc_message
        return
    assert False

# --- int.as_integer_ratio

doc = "int.as_integer_ratio"
assert (5).as_integer_ratio() == (5, 1)
assert (-5).as_integer_ratio() == (-5, 1)
assert (0).as_integer_ratio() == (0, 1)
assert (2 ** 70).as_integer_ratio() == (2 ** 70, 1)
r = True.as_integer_ratio()
assert r == (1, 1)
assert type(r[0]).__name__ == "int"
assert type(r[1]).__name__ == "int"

# --- int.bit_count

doc = "int.bit_count"
assert (7).bit_count() == 3
assert (0).bit_count() == 0
assert (-7).bit_count() == 3
assert (255).bit_count() == 8
assert (2 ** 70).bit_count() == 1
assert (-(2 ** 70)).bit_count() == 1
assert True.bit_count() == 1
assert False.bit_count() == 0
assert type(True.bit_count()).__name__ == "int"

# --- int.bit_length

doc = "int.bit_length"
assert (0).bit_length() == 0
assert (1).bit_length() == 1
assert (-1).bit_length() == 1
assert (255).bit_length() == 8
assert (256).bit_length() == 9
assert (-256).bit_length() == 9
assert (2 ** 70).bit_length() == 71
assert (-(2 ** 70)).bit_length() == 71
assert True.bit_length() == 1
assert type(True.bit_length()).__name__ == "int"

# --- int.conjugate

doc = "int.conjugate"
assert (5).conjugate() == 5
assert (-5).conjugate() == -5
assert (0).conjugate() == 0
assert (2 ** 70).conjugate() == 2 ** 70
assert True.conjugate() == 1
assert type(True.conjugate()).__name__ == "int"
check_error(TypeError, "int.conjugate() takes no arguments (1 given)",
            lambda: (5).conjugate(1))
check_error(TypeError, "int.conjugate() takes no keyword arguments",
            lambda: (5).conjugate(x=1))

# --- int.numerator, denominator, real, imag

doc = "int.properties"
assert (5).numerator == 5
assert (5).denominator == 1
assert (5).real == 5
assert (5).imag == 0
assert (-5).numerator == -5
assert (-5).denominator == 1
assert (-5).real == -5
assert (-5).imag == 0
assert (0).numerator == 0
assert (0).denominator == 1
assert (0).real == 0
assert (0).imag == 0
assert (2 ** 70).numerator == 2 ** 70
assert (2 ** 70).denominator == 1
assert (2 ** 70).real == 2 ** 70
assert (2 ** 70).imag == 0
assert True.numerator == 1
assert True.denominator == 1
assert True.real == 1
assert True.imag == 0
assert type(True.real).__name__ == "int"
assert type(True.numerator).__name__ == "int"
check_error(AttributeError, "attribute 'real' of 'int' objects is not writable",
            lambda: setattr(5, "real", 6))
check_error(AttributeError, "attribute 'numerator' of 'int' objects is not writable",
            lambda: setattr(5, "numerator", 6))
check_error(AttributeError, "attribute 'denominator' of 'int' objects is not writable",
            lambda: setattr(5, "denominator", 6))
check_error(AttributeError, "attribute 'imag' of 'int' objects is not writable",
            lambda: setattr(5, "imag", 6))
check_error(AttributeError, "attribute 'real' of 'int' objects is not writable",
            lambda: setattr(True, "real", 6))

# --- int.is_integer

doc = "int.is_integer"
assert (5).is_integer() is True
assert (-5).is_integer() is True
assert (0).is_integer() is True
assert True.is_integer() is True
assert False.is_integer() is True
check_error(TypeError, "int.is_integer() takes no arguments (1 given)",
            lambda: (5).is_integer(1))

# --- int.to_bytes

doc = "int.to_bytes"
assert (5).to_bytes() == b"\x05"
assert (5).to_bytes(1) == b"\x05"
assert (5).to_bytes(1, "big") == b"\x05"
assert (5).to_bytes(2, "big") == b"\x00\x05"
assert (5).to_bytes(2, "little") == b"\x05\x00"
assert (5).to_bytes(length=2) == b"\x00\x05"
assert (5).to_bytes(byteorder="little") == b"\x05"
assert (5).to_bytes(length=2, byteorder="little") == b"\x05\x00"
assert (5).to_bytes(2, "big", signed=True) == b"\x00\x05"
assert (-5).to_bytes(2, "big", signed=True) == b"\xff\xfb"
assert (-5).to_bytes(2, "little", signed=True) == b"\xfb\xff"
assert (-5).to_bytes(2, signed=True) == b"\xff\xfb"
assert (0).to_bytes() == b"\x00"
assert (0).to_bytes(0) == b""
assert (0).to_bytes(0, "little") == b""
assert (255).to_bytes(1, "big") == b"\xff"
assert (256).to_bytes(2, "big") == b"\x01\x00"
assert (127).to_bytes(1, "big", signed=True) == b"\x7f"
assert (-128).to_bytes(1, "big", signed=True) == b"\x80"
assert (2 ** 70).to_bytes(10, "big") == b"\x00\x40\x00\x00\x00\x00\x00\x00\x00\x00"
assert (2 ** 70).to_bytes(10, "little") == b"\x00\x00\x00\x00\x00\x00\x00\x00\x40\x00"
assert (-(2 ** 70)).to_bytes(10, "big", signed=True) == b"\xff\xc0\x00\x00\x00\x00\x00\x00\x00\x00"
assert True.to_bytes() == b"\x01"
assert False.to_bytes() == b"\x00"
check_error(OverflowError, "can't convert negative int to unsigned",
            lambda: (-5).to_bytes(3))
check_error(OverflowError, "can't convert negative int to unsigned",
            lambda: (-5).to_bytes(3, "big", signed=False))
check_error(OverflowError, "int too big to convert",
            lambda: (300).to_bytes(1))
check_error(OverflowError, "int too big to convert",
            lambda: (128).to_bytes(1, signed=True))
check_error(OverflowError, "int too big to convert",
            lambda: (-129).to_bytes(1, signed=True))
check_error(OverflowError, "int too big to convert",
            lambda: (1).to_bytes(0))
check_error(ValueError, "byteorder must be either 'little' or 'big'",
            lambda: (5).to_bytes(1, "middle"))
check_error(ValueError, "length cannot be negative",
            lambda: (5).to_bytes(-1))
check_error(TypeError, "to_bytes() argument 'byteorder' must be str, not int",
            lambda: (5).to_bytes(1, 5))
check_error(TypeError, "'str' object cannot be interpreted as an integer",
            lambda: (5).to_bytes("x"))
check_error(TypeError, "to_bytes() takes at most 2 positional arguments (3 given)",
            lambda: (5).to_bytes(1, "big", False))
check_error(TypeError, "to_bytes() got an unexpected keyword argument 'foo'",
            lambda: (5).to_bytes(foo=2))
check_error(TypeError, "argument for to_bytes() given by name ('length') and position (1)",
            lambda: (5).to_bytes(1, length=2))

# --- int.from_bytes

doc = "int.from_bytes"
assert int.from_bytes(b"\x00\x05") == 5
assert int.from_bytes(b"\x00\x05", "big") == 5
assert int.from_bytes(b"\x05\x00", "little") == 5
assert int.from_bytes(b"\x05") == 5
assert int.from_bytes(b"\x05", byteorder="little") == 5
assert int.from_bytes(b"") == 0
assert int.from_bytes(b"", "little") == 0
assert int.from_bytes(b"", "big", signed=True) == 0
assert int.from_bytes(b"\xff\xfb", "big", signed=True) == -5
assert int.from_bytes(b"\xfb\xff", "little", signed=True) == -5
assert int.from_bytes(b"\xff", "big", signed=True) == -1
assert int.from_bytes(b"\xff", "little", signed=True) == -1
assert int.from_bytes(b"\x01", "big", signed=True) == 1
assert int.from_bytes(b"\x80\x00", "big", signed=True) == -32768
assert int.from_bytes(b"\x00\x80", "little", signed=True) == -32768
assert int.from_bytes(b"\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00", "big") == 2 ** 72
assert int.from_bytes(b"\xff\xff\xff\xff\xff\xff\xff\xff\xff\xff", "big", signed=True) == -1
assert int.from_bytes((1, 2), "big") == 258
assert int.from_bytes([1, 2], "big") == 258
assert int.from_bytes([], "big") == 0
assert int.from_bytes(bytes=b"\x05", byteorder="big", signed=False) == 5
assert (5).from_bytes(b"\x05", "big") == 5
check_error(TypeError, "cannot convert 'str' object to bytes",
            lambda: int.from_bytes("x", "big"))
check_error(TypeError, "cannot convert 'int' object to bytes",
            lambda: int.from_bytes(5, "big"))
check_error(ValueError, "byteorder must be either 'little' or 'big'",
            lambda: int.from_bytes(b"x", "middle"))
check_error(TypeError, "from_bytes() argument 'byteorder' must be str, not int",
            lambda: int.from_bytes(b"x", 5))
check_error(ValueError, "bytes must be in range(0, 256)",
            lambda: int.from_bytes([256], "big"))
check_error(ValueError, "bytes must be in range(0, 256)",
            lambda: int.from_bytes([-1], "big"))
check_error(TypeError, "'str' object cannot be interpreted as an integer",
            lambda: int.from_bytes(["a"], "big"))
check_error(TypeError, "from_bytes() missing required argument 'bytes' (pos 1)",
            lambda: int.from_bytes())
check_error(TypeError, "from_bytes() takes at most 2 positional arguments (3 given)",
            lambda: int.from_bytes(b"x", "big", False))
check_error(TypeError, "from_bytes() got an unexpected keyword argument 'foo'",
            lambda: int.from_bytes(b"x", foo=1))

# --- float.as_integer_ratio

doc = "float.as_integer_ratio"
assert (0.5).as_integer_ratio() == (1, 2)
assert (0.0).as_integer_ratio() == (0, 1)
assert (-0.0).as_integer_ratio() == (0, 1)
assert (3.0).as_integer_ratio() == (3, 1)
assert (-3.0).as_integer_ratio() == (-3, 1)
assert (1.5).as_integer_ratio() == (3, 2)
assert (-0.25).as_integer_ratio() == (-1, 4)
assert (0.1).as_integer_ratio() == (3602879701896397, 36028797018963968)
r = (5e-324).as_integer_ratio()
assert r[0] == 1
assert r[1] == 2 ** 1074
r = (1e300).as_integer_ratio()
assert r[0] == int(1e300)
assert r[1] == 1
check_error(OverflowError, "cannot convert Infinity to integer ratio",
            lambda: float("inf").as_integer_ratio())
check_error(OverflowError, "cannot convert Infinity to integer ratio",
            lambda: float("-inf").as_integer_ratio())
check_error(ValueError, "cannot convert NaN to integer ratio",
            lambda: float("nan").as_integer_ratio())
check_error(TypeError, "float.as_integer_ratio() takes no arguments (1 given)",
            lambda: (1.5).as_integer_ratio(1))

# --- float.conjugate

doc = "float.conjugate"
assert (1.5).conjugate() == 1.5
assert (1.5).conjugate().hex() == "0x1.8000000000000p+0"
assert (0.0).conjugate().hex() == "0x0.0p+0"
assert (-0.0).conjugate().hex() == "-0x0.0p+0"
assert type((1.5).conjugate()).__name__ == "float"
check_error(TypeError, "float.conjugate() takes no arguments (1 given)",
            lambda: (1.5).conjugate(1))

# --- float.real, imag

doc = "float.properties"
x = 1.5
assert x.real == 1.5
assert x.real is x
assert x.imag == 0.0
assert x.imag.hex() == "0x0.0p+0"
assert (-0.0).real.hex() == "-0x0.0p+0"
assert type(x.real).__name__ == "float"
assert type(x.imag).__name__ == "float"
check_error(AttributeError, "attribute 'real' of 'float' objects is not writable",
            lambda: setattr(x, "real", 2.0))
check_error(AttributeError, "attribute 'imag' of 'float' objects is not writable",
            lambda: setattr(x, "imag", 2.0))

# --- float.hex

doc = "float.hex"
assert (1.5).hex() == "0x1.8000000000000p+0"
assert (0.0).hex() == "0x0.0p+0"
assert (-0.0).hex() == "-0x0.0p+0"
assert (1.0).hex() == "0x1.0000000000000p+0"
assert (-1.0).hex() == "-0x1.0000000000000p+0"
assert (0.5).hex() == "0x1.0000000000000p-1"
assert (0.1).hex() == "0x1.999999999999ap-4"
assert (255.0).hex() == "0x1.fe00000000000p+7"
assert (1e300).hex() == "0x1.7e43c8800759cp+996"
assert (5e-324).hex() == "0x0.0000000000001p-1022"
assert (2.2250738585072014e-308).hex() == "0x1.0000000000000p-1022"
assert float("inf").hex() == "inf"
assert float("-inf").hex() == "-inf"
assert float("nan").hex() == "nan"
check_error(TypeError, "float.hex() takes no arguments (1 given)",
            lambda: (1.5).hex(1))
check_error(TypeError, "float.hex() takes no keyword arguments",
            lambda: (1.5).hex(x=1))

# --- float.fromhex

doc = "float.fromhex"
assert float.fromhex("0x1.8p+0") == 1.5
assert float.fromhex("0x1.8p1") == 3.0
assert float.fromhex("0x1p-2") == 0.25
assert float.fromhex("0.5") == 0.3125
assert float.fromhex("1.5") == 1.3125
assert float.fromhex(" 0x1.8p+0 ") == 1.5
assert float.fromhex("-0x1.8p+0") == -1.5
assert float.fromhex("1.8p+1") == 3.0
assert float.fromhex("0x.8p0") == 0.5
assert float.fromhex("0x1.p0") == 1.0
assert float.fromhex("0X1.8P+0") == 1.5
assert float.fromhex("1e5") == 485.0
assert float.fromhex("0b1") == 177.0
assert float.fromhex("-0x1p-1074") == -5e-324
assert float.fromhex("-0x1p-1074").hex() == "-0x0.0000000000001p-1022"
assert float.fromhex("0x1.00000000000008p0") == 1.0
assert float.fromhex("0x1.00000000000018p0") == 1.0000000000000004
assert float.fromhex("0x1.fffffffffffff7p1023") == float.fromhex("0x1.fffffffffffffp1023")
assert float.fromhex("-0x1p-1075").hex() == "-0x0.0p+0"
assert float.fromhex("inf") == float("inf")
assert float.fromhex("-inf") == float("-inf")
assert float.fromhex("infinity") == float("inf")
assert float.fromhex("NaN") != float.fromhex("NaN")
assert float.fromhex("-nan") != float.fromhex("-nan")
assert float.fromhex("0x1p0") == 1.0
assert (1.5).fromhex("0x1p0") == 1.0
check_error(ValueError, "invalid hexadecimal floating-point string",
            lambda: float.fromhex(""))
check_error(ValueError, "invalid hexadecimal floating-point string",
            lambda: float.fromhex("-"))
check_error(ValueError, "invalid hexadecimal floating-point string",
            lambda: float.fromhex("0x"))
check_error(ValueError, "invalid hexadecimal floating-point string",
            lambda: float.fromhex("0x1_0p0"))
check_error(ValueError, "invalid hexadecimal floating-point string",
            lambda: float.fromhex("p0"))
check_error(ValueError, "invalid hexadecimal floating-point string",
            lambda: float.fromhex("0x1p"))
check_error(ValueError, "invalid hexadecimal floating-point string",
            lambda: float.fromhex("0x1p+"))
check_error(ValueError, "invalid hexadecimal floating-point string",
            lambda: float.fromhex("0x1.8p0x"))
check_error(ValueError, "invalid hexadecimal floating-point string",
            lambda: float.fromhex("1 2"))
check_error(OverflowError, "hexadecimal value too large to represent as a float",
            lambda: float.fromhex("0x1p1024"))
check_error(OverflowError, "hexadecimal value too large to represent as a float",
            lambda: float.fromhex("0x1.fffffffffffff8p1023"))
check_error(TypeError, "bad argument type for built-in operation",
            lambda: float.fromhex(5))
check_error(TypeError, "bad argument type for built-in operation",
            lambda: float.fromhex(b"0x1p0"))
check_error(TypeError, "float.fromhex() takes exactly one argument (0 given)",
            lambda: float.fromhex())
check_error(TypeError, "float.fromhex() takes exactly one argument (2 given)",
            lambda: float.fromhex("1", "2"))
check_error(TypeError, "float.fromhex() takes no keyword arguments",
            lambda: float.fromhex("0x1p0", foo=1))

# --- float.from_number

doc = "float.from_number"
assert float.from_number(3) == 3.0
assert float.from_number(-3) == -3.0
assert float.from_number(3.5) == 3.5
assert float.from_number(True) == 1.0
assert float.from_number(False) == 0.0
assert float.from_number(2 ** 100) == 1.2676506002282294e+30
assert float.from_number(-(2 ** 100)) == -1.2676506002282294e+30
assert float.from_number(float("nan")) != float.from_number(float("nan"))
assert float.from_number(float("inf")) == float("inf")
assert type(float.from_number(3)).__name__ == "float"
assert (1.0).from_number(3) == 3.0

class WithFloat:
    def __float__(self):
        return 2.5

class WithIndex:
    def __index__(self):
        return 7

class OnlyInt:
    def __int__(self):
        return 9

class BadFloat:
    def __float__(self):
        return 1

class BadIndex:
    def __index__(self):
        return 1.5

assert float.from_number(WithFloat()) == 2.5
assert float.from_number(WithIndex()) == 7.0
check_error(TypeError, "must be real number, not str",
            lambda: float.from_number("1.5"))
check_error(TypeError, "must be real number, not NoneType",
            lambda: float.from_number(None))
check_error(TypeError, "must be real number, not list",
            lambda: float.from_number([]))
check_error(TypeError, "must be real number, not bytes",
            lambda: float.from_number(b"1"))
check_error(TypeError, "must be real number, not OnlyInt",
            lambda: float.from_number(OnlyInt()))
check_error(OverflowError, "int too large to convert to float",
            lambda: float.from_number(10 ** 400))
check_error(TypeError, "BadFloat.__float__() must return a float, not int",
            lambda: float.from_number(BadFloat()))
check_error(TypeError, "BadIndex.__index__() must return an int, not float",
            lambda: float.from_number(BadIndex()))
check_error(TypeError, "float.from_number() takes exactly one argument (0 given)",
            lambda: float.from_number())
check_error(TypeError, "float.from_number() takes exactly one argument (2 given)",
            lambda: float.from_number(1, 2))
check_error(TypeError, "float.from_number() takes no keyword arguments",
            lambda: float.from_number(3, foo=1))

# --- type __name__, __qualname__ and __doc__

doc = "type attributes"
assert int.__name__ == "int"
assert float.__name__ == "float"
assert str.__name__ == "str"
assert bool.__name__ == "bool"
assert object.__name__ == "object"
assert type.__name__ == "type"
assert int.__qualname__ == "int"
assert float.__qualname__ == "float"
assert type(int).__name__ == "type"
assert type(1).__name__ == "int"
assert type("").__name__ == "str"
assert type(1.5).__name__ == "float"
assert type(1.5).__qualname__ == "float"
assert type(int.__doc__).__name__ == "str"
assert len(int.__doc__) > 0
assert type(type.__doc__).__name__ == "str"
assert len(type.__doc__) > 0
try:
    1 / 0
except ZeroDivisionError as e:
    assert type(e).__name__ == "ZeroDivisionError"
    assert type(e).__qualname__ == "ZeroDivisionError"
    assert type(type(e).__doc__).__name__ == "str"
else:
    assert False

class Heap:
    """heap doc"""

assert Heap.__name__ == "Heap"
assert Heap.__qualname__ == "Heap"
assert Heap.__doc__ == "heap doc"
assert type(Heap).__name__ == "type"
Heap.__name__ = "Renamed"
assert Heap.__name__ == "Renamed"
assert Heap.__qualname__ == "Heap"
Heap.__doc__ = "new doc"
assert Heap.__doc__ == "new doc"
check_error(TypeError, "can only assign string to Renamed.__name__, not 'int'",
            lambda: setattr(Heap, "__name__", 5))
check_error(TypeError, "cannot set '__name__' attribute of immutable type 'int'",
            lambda: setattr(int, "__name__", "x"))
check_error(TypeError, "cannot set '__qualname__' attribute of immutable type 'int'",
            lambda: setattr(int, "__qualname__", "x"))
check_error(TypeError, "cannot set '__doc__' attribute of immutable type 'int'",
            lambda: setattr(int, "__doc__", "x"))

doc = "finished"
