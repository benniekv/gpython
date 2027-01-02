// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// Package statistics implements the _statistics accelerator module, which
// supplies CPython 3.15's normal-distribution inverse CDF to the carried
// Lib/statistics.py. The algorithm is AS241 (Wichura 1988), the same rational
// approximation the pure-Python fallback in Lib/statistics.py uses.

package statistics

import (
	"math"

	"github.com/go-python/gpython/internal/pytypes"
)

// normalDistInvCdf implements _statistics._normal_dist_inv_cdf(p, mu, sigma).
func normalDistInvCdf(self pytypes.Object, args pytypes.Tuple, kwargs pytypes.StringDict) (pytypes.Object, error) {
	if kwargs.Len() != 0 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_statistics._normal_dist_inv_cdf() takes no keyword arguments")
	}
	if len(args) != 3 {
		return nil, pytypes.ExceptionNewf(pytypes.TypeError, "_normal_dist_inv_cdf expected 3 arguments, got %d", len(args))
	}
	p, err := realNumber(args[0])
	if err != nil {
		return nil, err
	}
	mu, err := realNumber(args[1])
	if err != nil {
		return nil, err
	}
	sigma, err := realNumber(args[2])
	if err != nil {
		return nil, err
	}
	if !(p > 0 && p < 1) {
		return nil, pytypes.ExceptionNewf(pytypes.ValueError, "inv_cdf undefined for these parameters")
	}
	return pytypes.Float(normalInvCDF(p, mu, sigma)), nil
}

// realNumber converts obj to a float64 with CPython 3.15's math conversion
// error text.
func realNumber(obj pytypes.Object) (float64, error) {
	switch v := obj.(type) {
	case pytypes.Float:
		return float64(v), nil
	case pytypes.Int:
		return float64(v), nil
	case pytypes.Bool:
		if v {
			return 1, nil
		}
		return 0, nil
	case *pytypes.BigInt:
		f, err := v.Float()
		if err != nil {
			return 0, err
		}
		return float64(f), nil
	}
	if f, ok := obj.(pytypes.I__float__); ok {
		res, err := f.M__float__()
		if err != nil {
			return 0, err
		}
		if fv, ok := res.(pytypes.Float); ok {
			return float64(fv), nil
		}
	}
	if res, ok, err := pytypes.TypeCall0(obj, "__float__"); ok {
		if err != nil {
			return 0, err
		}
		if fv, ok := res.(pytypes.Float); ok {
			return float64(fv), nil
		}
	}
	if res, ok, err := pytypes.TypeCall0(obj, "__index__"); ok {
		if err != nil {
			return 0, err
		}
		if iv, ok := res.(pytypes.Int); ok {
			return float64(iv), nil
		}
	}
	return 0, pytypes.ExceptionNewf(pytypes.TypeError, "must be real number, not %s", obj.Type().Name)
}

// normalInvCDF is Algorithm AS241, returning the p-th quantile of the normal
// distribution with mean mu and standard deviation sigma.
func normalInvCDF(p, mu, sigma float64) float64 {
	q := p - 0.5
	if math.Abs(q) <= 0.425 {
		r := 0.180625 - q*q
		num := (((((((2.5090809287301226727e+3*r+
			3.3430575583588128105e+4)*r+
			6.7265770927008700853e+4)*r+
			4.5921953931549871457e+4)*r+
			1.3731693765509461125e+4)*r+
			1.9715909503065514427e+3)*r+
			1.3314166789178437745e+2)*r +
			3.3871328727963666080e+0) * q
		den := (((((((5.2264952788528545610e+3*r+
			2.8729085735721942674e+4)*r+
			3.9307895800092710610e+4)*r+
			2.1213794301586595867e+4)*r+
			5.3941960214247511077e+3)*r+
			6.8718700749205790830e+2)*r+
			4.2313330701600911252e+1)*r +
			1.0)
		x := num / den
		return mu + (x * sigma)
	}
	r := p
	if q > 0.0 {
		r = 1.0 - p
	}
	r = math.Sqrt(-math.Log(r))
	var num, den float64
	if r <= 5.0 {
		r -= 1.6
		num = (((((((7.74545014278341407640e-4*r+
			2.27238449892691845833e-2)*r+
			2.41780725177450611770e-1)*r+
			1.27045825245236838258e+0)*r+
			3.64784832476320460504e+0)*r+
			5.76949722146069140550e+0)*r+
			4.63033784615654529590e+0)*r +
			1.42343711074968357734e+0)
		den = (((((((1.05075007164441684324e-9*r+
			5.47593808499534494600e-4)*r+
			1.51986665636164571966e-2)*r+
			1.48103976427480074590e-1)*r+
			6.89767334985100004550e-1)*r+
			1.67638483018380384940e+0)*r+
			2.05319162663775882187e+0)*r +
			1.0)
	} else {
		r -= 5.0
		num = (((((((2.01033439929228813265e-7*r+
			2.71155556874348757815e-5)*r+
			1.24266094738807843860e-3)*r+
			2.65321895265761230930e-2)*r+
			2.96560571828504891230e-1)*r+
			1.78482653991729133580e+0)*r+
			5.46378491116411436990e+0)*r +
			6.65790464350110377720e+0)
		den = (((((((2.04426310338993978564e-15*r+
			1.42151175831644588870e-7)*r+
			1.84631831751005468180e-5)*r+
			7.86869131145613259100e-4)*r+
			1.48753612908506148525e-2)*r+
			1.36929880922735805310e-1)*r+
			5.99832206555887937690e-1)*r +
			1.0)
	}
	x := num / den
	if q < 0.0 {
		x = -x
	}
	return mu + (x * sigma)
}

// statisticsModule is the _statistics ModuleImpl.
var statisticsModule = &pytypes.ModuleImpl{
	Info: pytypes.ModuleInfo{
		Name: "_statistics",
		Doc:  "Accelerators for the statistics module.\n",
	},
	Methods: []*pytypes.Method{
		pytypes.MustNewMethod("_normal_dist_inv_cdf", normalDistInvCdf, 0, ""),
	},
}

// init registers the _statistics module.
func init() {
	pytypes.RegisterModule(statisticsModule)
}
