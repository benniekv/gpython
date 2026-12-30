import sys
import colorsys
from mypkg import greet
from mypkg import helper

print("frozen:", getattr(sys, "frozen", False))
print("file:", __file__)
print("name:", __name__)
print("path:", sys.path)
print("greet:", greet("world"))
print("helper:", helper.VALUE)
print("colorsys file:", colorsys.__file__)
print("colorsys hsv:", colorsys.rgb_to_hsv(1.0, 0.0, 0.0))
