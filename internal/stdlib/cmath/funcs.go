// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Complex trigonometric, hyperbolic, exponential and logarithmic functions,
// following the C99 Annex G formulas and error conventions.

package cmath

import (
	"math"
)

// cAcos implements cmath.acos.
func cAcos(z complex128) (complex128, cErr) {
	if v, ok := specialValue(&acosSpecialValues, z); ok {
		return v, noErr
	}
	zr, zi := real(z), imag(z)
	var r complex128
	if math.Abs(zr) > cmLargeDouble || math.Abs(zi) > cmLargeDouble {
		rr := math.Atan2(math.Abs(zi), zr)
		ri := -math.Copysign(math.Log(math.Hypot(zr/2, zi/2))+2*math.Ln2, zi)
		r = complex(rr, ri)
	} else {
		s1 := cSqrt(complex(1-zr, -zi))
		s2 := cSqrt(complex(1+zr, zi))
		rr := 2 * math.Atan2(real(s1), real(s2))
		ri := math.Asinh(real(s2)*imag(s1) - imag(s2)*real(s1))
		r = complex(rr, ri)
	}
	return r, noErr
}

// cAcosh implements cmath.acosh.
func cAcosh(z complex128) (complex128, cErr) {
	if v, ok := specialValue(&acoshSpecialValues, z); ok {
		return v, noErr
	}
	zr, zi := real(z), imag(z)
	var r complex128
	if math.Abs(zr) > cmLargeDouble || math.Abs(zi) > cmLargeDouble {
		rr := math.Log(math.Hypot(zr/2, zi/2)) + 2*math.Ln2
		ri := math.Atan2(zi, zr)
		r = complex(rr, ri)
	} else {
		s1 := cSqrt(complex(zr-1, zi))
		s2 := cSqrt(complex(zr+1, zi))
		rr := math.Asinh(real(s1)*real(s2) + imag(s1)*imag(s2))
		ri := 2 * math.Atan2(imag(s1), real(s2))
		r = complex(rr, ri)
	}
	return r, noErr
}

// cAsinh implements cmath.asinh.
func cAsinh(z complex128) (complex128, cErr) {
	if v, ok := specialValue(&asinhSpecialValues, z); ok {
		return v, noErr
	}
	zr, zi := real(z), imag(z)
	var r complex128
	if math.Abs(zr) > cmLargeDouble || math.Abs(zi) > cmLargeDouble {
		var rr float64
		if zi >= 0 {
			rr = math.Copysign(math.Log(math.Hypot(zr/2, zi/2))+2*math.Ln2, zr)
		} else {
			rr = -math.Copysign(math.Log(math.Hypot(zr/2, zi/2))+2*math.Ln2, -zr)
		}
		ri := math.Atan2(zi, math.Abs(zr))
		r = complex(rr, ri)
	} else {
		s1 := cSqrt(complex(1+zi, -zr))
		s2 := cSqrt(complex(1-zi, zr))
		rr := math.Asinh(real(s1)*imag(s2) - real(s2)*imag(s1))
		ri := math.Atan2(zi, real(s1)*real(s2)-imag(s1)*imag(s2))
		r = complex(rr, ri)
	}
	return r, noErr
}

// cAsin implements cmath.asin.
func cAsin(z complex128) (complex128, cErr) {
	s, e := cAsinh(complex(-imag(z), real(z)))
	return complex(imag(s), -real(s)), e
}

// cAtan implements cmath.atan.
func cAtan(z complex128) (complex128, cErr) {
	s, e := cAtanh(complex(-imag(z), real(z)))
	return complex(imag(s), -real(s)), e
}

// cAtanh implements cmath.atanh.
func cAtanh(z complex128) (complex128, cErr) {
	if v, ok := specialValue(&atanhSpecialValues, z); ok {
		return v, noErr
	}
	zr, zi := real(z), imag(z)
	if zr < 0 {
		r, e := cAtanh(complex(-zr, -zi))
		return complex(-real(r), -imag(r)), e
	}
	ay := math.Abs(zi)
	if zr > cmSqrtLargeDouble || ay > cmSqrtLargeDouble {
		h := math.Hypot(zr/2, zi/2)
		return complex(zr/4/h/h, math.Copysign(math.Pi/2, zi)), noErr
	} else if zr == 1 && ay < cmSqrtDblMin {
		if ay == 0 {
			return complex(math.Inf(1), zi), domainErrC
		}
		rr := -math.Log(math.Sqrt(ay) / math.Sqrt(math.Hypot(ay, 2)))
		ri := math.Copysign(math.Atan2(2, -ay)/2, zi)
		return complex(rr, ri), noErr
	}
	rr := math.Log1p(4*zr/((1-zr)*(1-zr)+ay*ay)) / 4
	ri := -math.Atan2(-2*zi, (1-zr)*(1+zr)-ay*ay) / 2
	return complex(rr, ri), noErr
}

// cCos implements cmath.cos.
func cCos(z complex128) (complex128, cErr) {
	return cCosh(complex(-imag(z), real(z)))
}

// cCosh implements cmath.cosh.
func cCosh(z complex128) (complex128, cErr) {
	zr, zi := real(z), imag(z)
	if !isFiniteD(zr) || !isFiniteD(zi) {
		var r complex128
		if math.IsInf(zr, 0) && isFiniteD(zi) && zi != 0 {
			if zr > 0 {
				r = complex(math.Copysign(math.Inf(1), math.Cos(zi)), math.Copysign(math.Inf(1), math.Sin(zi)))
			} else {
				r = complex(math.Copysign(math.Inf(1), math.Cos(zi)), -math.Copysign(math.Inf(1), math.Sin(zi)))
			}
		} else {
			v := coshSpecialValues[specialType(zr)][specialType(zi)]
			r = complex(v[0], v[1])
		}
		if math.IsInf(zi, 0) && !math.IsNaN(zr) {
			return r, domainErrC
		}
		return r, noErr
	}
	var rr, ri float64
	if math.Abs(zr) > cmLogLargeDouble {
		xMinusOne := zr - math.Copysign(1, zr)
		rr = math.Cos(zi) * math.Cosh(xMinusOne) * math.E
		ri = math.Sin(zi) * math.Sinh(xMinusOne) * math.E
	} else {
		rr = math.Cos(zi) * math.Cosh(zr)
		ri = math.Sin(zi) * math.Sinh(zr)
	}
	if math.IsInf(rr, 0) || math.IsInf(ri, 0) {
		return complex(rr, ri), rangeErrC
	}
	return complex(rr, ri), noErr
}

// cExp implements cmath.exp.
func cExp(z complex128) (complex128, cErr) {
	zr, zi := real(z), imag(z)
	if !isFiniteD(zr) || !isFiniteD(zi) {
		var r complex128
		if math.IsInf(zr, 0) && isFiniteD(zi) && zi != 0 {
			if zr > 0 {
				r = complex(math.Copysign(math.Inf(1), math.Cos(zi)), math.Copysign(math.Inf(1), math.Sin(zi)))
			} else {
				r = complex(math.Copysign(0, math.Cos(zi)), math.Copysign(0, math.Sin(zi)))
			}
		} else {
			v := expSpecialValues[specialType(zr)][specialType(zi)]
			r = complex(v[0], v[1])
		}
		if math.IsInf(zi, 0) && (isFiniteD(zr) || (math.IsInf(zr, 0) && zr > 0)) {
			return r, domainErrC
		}
		return r, noErr
	}
	var l, rr, ri float64
	if zr > cmLogLargeDouble {
		l = math.Exp(zr - 1)
		rr = l * math.Cos(zi) * math.E
		ri = l * math.Sin(zi) * math.E
	} else {
		l = math.Exp(zr)
		rr = l * math.Cos(zi)
		ri = l * math.Sin(zi)
	}
	if math.IsInf(rr, 0) || math.IsInf(ri, 0) {
		return complex(rr, ri), rangeErrC
	}
	return complex(rr, ri), noErr
}

// cSin implements cmath.sin.
func cSin(z complex128) (complex128, cErr) {
	s, e := cSinh(complex(-imag(z), real(z)))
	return complex(imag(s), -real(s)), e
}

// cSinh implements cmath.sinh.
func cSinh(z complex128) (complex128, cErr) {
	zr, zi := real(z), imag(z)
	if !isFiniteD(zr) || !isFiniteD(zi) {
		var r complex128
		if math.IsInf(zr, 0) && isFiniteD(zi) && zi != 0 {
			if zr > 0 {
				r = complex(math.Copysign(math.Inf(1), math.Cos(zi)), math.Copysign(math.Inf(1), math.Sin(zi)))
			} else {
				r = complex(-math.Copysign(math.Inf(1), math.Cos(zi)), math.Copysign(math.Inf(1), math.Sin(zi)))
			}
		} else {
			v := sinhSpecialValues[specialType(zr)][specialType(zi)]
			r = complex(v[0], v[1])
		}
		if math.IsInf(zi, 0) && !math.IsNaN(zr) {
			return r, domainErrC
		}
		return r, noErr
	}
	var rr, ri float64
	if math.Abs(zr) > cmLogLargeDouble {
		xMinusOne := zr - math.Copysign(1, zr)
		rr = math.Cos(zi) * math.Sinh(xMinusOne) * math.E
		ri = math.Sin(zi) * math.Cosh(xMinusOne) * math.E
	} else {
		rr = math.Cos(zi) * math.Sinh(zr)
		ri = math.Sin(zi) * math.Cosh(zr)
	}
	if math.IsInf(rr, 0) || math.IsInf(ri, 0) {
		return complex(rr, ri), rangeErrC
	}
	return complex(rr, ri), noErr
}

// cTan implements cmath.tan.
func cTan(z complex128) (complex128, cErr) {
	s, e := cTanh(complex(-imag(z), real(z)))
	return complex(imag(s), -real(s)), e
}

// cTanh implements cmath.tanh.
func cTanh(z complex128) (complex128, cErr) {
	zr, zi := real(z), imag(z)
	if !isFiniteD(zr) || !isFiniteD(zi) {
		var r complex128
		if math.IsInf(zr, 0) && isFiniteD(zi) && zi != 0 {
			sign := 1.0
			if zr < 0 {
				sign = -1.0
			}
			r = complex(sign, math.Copysign(0, 2*math.Sin(zi)*math.Cos(zi)))
		} else {
			v := tanhSpecialValues[specialType(zr)][specialType(zi)]
			r = complex(v[0], v[1])
		}
		if math.IsInf(zi, 0) && isFiniteD(zr) {
			return r, domainErrC
		}
		return r, noErr
	}
	var rr, ri float64
	if math.Abs(zr) > cmLogLargeDouble {
		rr = math.Copysign(1, zr)
		ri = 4 * math.Sin(zi) * math.Cos(zi) * math.Exp(-2*math.Abs(zr))
	} else {
		tx := math.Tanh(zr)
		ty := math.Tan(zi)
		cx := 1 / math.Cosh(zr)
		txty := tx * ty
		denom := 1 + txty*txty
		rr = tx * (1 + ty*ty) / denom
		ri = ((ty / denom) * cx) * cx
	}
	return complex(rr, ri), noErr
}

// cLog10 implements cmath.log10.
func cLog10(z complex128) (complex128, cErr) {
	r, e := cLog(z)
	return complex(real(r)/math.Ln10, imag(r)/math.Ln10), e
}

// isFiniteD reports whether d is finite.
func isFiniteD(d float64) bool {
	return !math.IsInf(d, 0) && !math.IsNaN(d)
}
