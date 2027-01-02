// Copyright 2026 The go-python Authors.  All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

// C99 Annex G special-value tables for the cmath functions, in CPython
// 3.15's special_type row/column order.

package cmath

import "math"

// negZero is IEEE negative zero; a Go constant -0.0 loses its sign.
var negZero = math.Copysign(0, -1)

// uPlaceholder is the C module's unreachable placeholder value U.
const uPlaceholder = -9.5426319407711027e33

// acosSpecialValues is the C99 special-value table for acos.
var acosSpecialValues = [7][7][2]float64{
	{{0.75 * math.Pi, math.Inf(1)}, {math.Pi, math.Inf(1)}, {math.Pi, math.Inf(1)}, {math.Pi, math.Inf(-1)}, {math.Pi, math.Inf(-1)}, {0.75 * math.Pi, math.Inf(-1)}, {math.NaN(), math.Inf(1)}},
	{{0.5 * math.Pi, math.Inf(1)}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {0.5 * math.Pi, math.Inf(-1)}, {math.NaN(), math.NaN()}},
	{{0.5 * math.Pi, math.Inf(1)}, {uPlaceholder, uPlaceholder}, {0.5 * math.Pi, 0.0}, {0.5 * math.Pi, negZero}, {uPlaceholder, uPlaceholder}, {0.5 * math.Pi, math.Inf(-1)}, {0.5 * math.Pi, math.NaN()}},
	{{0.5 * math.Pi, math.Inf(1)}, {uPlaceholder, uPlaceholder}, {0.5 * math.Pi, 0.0}, {0.5 * math.Pi, negZero}, {uPlaceholder, uPlaceholder}, {0.5 * math.Pi, math.Inf(-1)}, {0.5 * math.Pi, math.NaN()}},
	{{0.5 * math.Pi, math.Inf(1)}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {0.5 * math.Pi, math.Inf(-1)}, {math.NaN(), math.NaN()}},
	{{0.25 * math.Pi, math.Inf(1)}, {0.0, math.Inf(1)}, {0.0, math.Inf(1)}, {0.0, math.Inf(-1)}, {0.0, math.Inf(-1)}, {0.25 * math.Pi, math.Inf(-1)}, {math.NaN(), math.Inf(1)}},
	{{math.NaN(), math.Inf(1)}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.Inf(-1)}, {math.NaN(), math.NaN()}},
}

// acoshSpecialValues is the C99 special-value table for acosh.
var acoshSpecialValues = [7][7][2]float64{
	{{math.Inf(1), -0.75 * math.Pi}, {math.Inf(1), -math.Pi}, {math.Inf(1), -math.Pi}, {math.Inf(1), math.Pi}, {math.Inf(1), math.Pi}, {math.Inf(1), 0.75 * math.Pi}, {math.Inf(1), math.NaN()}},
	{{math.Inf(1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.Inf(1), 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {0.0, -0.5 * math.Pi}, {0.0, 0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {math.Inf(1), 0.5 * math.Pi}, {math.NaN(), 0.5 * math.Pi}},
	{{math.Inf(1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {0.0, -0.5 * math.Pi}, {0.0, 0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {math.Inf(1), 0.5 * math.Pi}, {math.NaN(), 0.5 * math.Pi}},
	{{math.Inf(1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.Inf(1), 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), -0.25 * math.Pi}, {math.Inf(1), negZero}, {math.Inf(1), negZero}, {math.Inf(1), 0.0}, {math.Inf(1), 0.0}, {math.Inf(1), 0.25 * math.Pi}, {math.Inf(1), math.NaN()}},
	{{math.Inf(1), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.Inf(1), math.NaN()}, {math.NaN(), math.NaN()}},
}

// asinhSpecialValues is the C99 special-value table for asinh.
var asinhSpecialValues = [7][7][2]float64{
	{{math.Inf(-1), -0.25 * math.Pi}, {math.Inf(-1), negZero}, {math.Inf(-1), negZero}, {math.Inf(-1), 0.0}, {math.Inf(-1), 0.0}, {math.Inf(-1), 0.25 * math.Pi}, {math.Inf(-1), math.NaN()}},
	{{math.Inf(-1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.Inf(-1), 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{math.Inf(-1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {negZero, negZero}, {negZero, 0.0}, {uPlaceholder, uPlaceholder}, {math.Inf(-1), 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {0.0, negZero}, {0.0, 0.0}, {uPlaceholder, uPlaceholder}, {math.Inf(1), 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.Inf(1), 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), -0.25 * math.Pi}, {math.Inf(1), negZero}, {math.Inf(1), negZero}, {math.Inf(1), 0.0}, {math.Inf(1), 0.0}, {math.Inf(1), 0.25 * math.Pi}, {math.Inf(1), math.NaN()}},
	{{math.Inf(1), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), negZero}, {math.NaN(), 0.0}, {math.NaN(), math.NaN()}, {math.Inf(1), math.NaN()}, {math.NaN(), math.NaN()}},
}

// atanhSpecialValues is the C99 special-value table for atanh.
var atanhSpecialValues = [7][7][2]float64{
	{{negZero, -0.5 * math.Pi}, {negZero, -0.5 * math.Pi}, {negZero, -0.5 * math.Pi}, {negZero, 0.5 * math.Pi}, {negZero, 0.5 * math.Pi}, {negZero, 0.5 * math.Pi}, {negZero, math.NaN()}},
	{{negZero, -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {negZero, 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{negZero, -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {negZero, negZero}, {negZero, 0.0}, {uPlaceholder, uPlaceholder}, {negZero, 0.5 * math.Pi}, {negZero, math.NaN()}},
	{{0.0, -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {0.0, negZero}, {0.0, 0.0}, {uPlaceholder, uPlaceholder}, {0.0, 0.5 * math.Pi}, {0.0, math.NaN()}},
	{{0.0, -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {0.0, 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{0.0, -0.5 * math.Pi}, {0.0, -0.5 * math.Pi}, {0.0, -0.5 * math.Pi}, {0.0, 0.5 * math.Pi}, {0.0, 0.5 * math.Pi}, {0.0, 0.5 * math.Pi}, {0.0, math.NaN()}},
	{{0.0, -0.5 * math.Pi}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {0.0, 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
}

// coshSpecialValues is the C99 special-value table for cosh.
var coshSpecialValues = [7][7][2]float64{
	{{math.Inf(1), math.NaN()}, {uPlaceholder, uPlaceholder}, {math.Inf(1), 0.0}, {math.Inf(1), negZero}, {uPlaceholder, uPlaceholder}, {math.Inf(1), math.NaN()}, {math.Inf(1), math.NaN()}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{math.NaN(), 0.0}, {uPlaceholder, uPlaceholder}, {1., 0.0}, {1., negZero}, {uPlaceholder, uPlaceholder}, {math.NaN(), 0.0}, {math.NaN(), 0.0}},
	{{math.NaN(), 0.0}, {uPlaceholder, uPlaceholder}, {1., negZero}, {1., 0.0}, {uPlaceholder, uPlaceholder}, {math.NaN(), 0.0}, {math.NaN(), 0.0}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), math.NaN()}, {uPlaceholder, uPlaceholder}, {math.Inf(1), negZero}, {math.Inf(1), 0.0}, {uPlaceholder, uPlaceholder}, {math.Inf(1), math.NaN()}, {math.Inf(1), math.NaN()}},
	{{math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), 0.0}, {math.NaN(), 0.0}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
}

// expSpecialValues is the C99 special-value table for exp.
var expSpecialValues = [7][7][2]float64{
	{{0.0, 0.0}, {uPlaceholder, uPlaceholder}, {0.0, negZero}, {0.0, 0.0}, {uPlaceholder, uPlaceholder}, {0.0, 0.0}, {0.0, 0.0}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {1., negZero}, {1., 0.0}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {1., negZero}, {1., 0.0}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), math.NaN()}, {uPlaceholder, uPlaceholder}, {math.Inf(1), negZero}, {math.Inf(1), 0.0}, {uPlaceholder, uPlaceholder}, {math.Inf(1), math.NaN()}, {math.Inf(1), math.NaN()}},
	{{math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), negZero}, {math.NaN(), 0.0}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
}

// logSpecialValues is the C99 special-value table for log.
var logSpecialValues = [7][7][2]float64{
	{{math.Inf(1), -0.75 * math.Pi}, {math.Inf(1), -math.Pi}, {math.Inf(1), -math.Pi}, {math.Inf(1), math.Pi}, {math.Inf(1), math.Pi}, {math.Inf(1), 0.75 * math.Pi}, {math.Inf(1), math.NaN()}},
	{{math.Inf(1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.Inf(1), 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {math.Inf(-1), -math.Pi}, {math.Inf(-1), math.Pi}, {uPlaceholder, uPlaceholder}, {math.Inf(1), 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {math.Inf(-1), negZero}, {math.Inf(-1), 0.0}, {uPlaceholder, uPlaceholder}, {math.Inf(1), 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), -0.5 * math.Pi}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.Inf(1), 0.5 * math.Pi}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), -0.25 * math.Pi}, {math.Inf(1), negZero}, {math.Inf(1), negZero}, {math.Inf(1), 0.0}, {math.Inf(1), 0.0}, {math.Inf(1), 0.25 * math.Pi}, {math.Inf(1), math.NaN()}},
	{{math.Inf(1), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.Inf(1), math.NaN()}, {math.NaN(), math.NaN()}},
}

// rectSpecialValues is the C99 special-value table for rect.
var rectSpecialValues = [7][7][2]float64{
	{{math.Inf(1), math.NaN()}, {uPlaceholder, uPlaceholder}, {math.Inf(-1), 0.0}, {math.Inf(-1), negZero}, {uPlaceholder, uPlaceholder}, {math.Inf(1), math.NaN()}, {math.Inf(1), math.NaN()}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{0.0, 0.0}, {uPlaceholder, uPlaceholder}, {negZero, 0.0}, {negZero, negZero}, {uPlaceholder, uPlaceholder}, {0.0, 0.0}, {0.0, 0.0}},
	{{0.0, 0.0}, {uPlaceholder, uPlaceholder}, {0.0, negZero}, {0.0, 0.0}, {uPlaceholder, uPlaceholder}, {0.0, 0.0}, {0.0, 0.0}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), math.NaN()}, {uPlaceholder, uPlaceholder}, {math.Inf(1), negZero}, {math.Inf(1), 0.0}, {uPlaceholder, uPlaceholder}, {math.Inf(1), math.NaN()}, {math.Inf(1), math.NaN()}},
	{{math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), 0.0}, {math.NaN(), 0.0}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
}

// sinhSpecialValues is the C99 special-value table for sinh.
var sinhSpecialValues = [7][7][2]float64{
	{{math.Inf(1), math.NaN()}, {uPlaceholder, uPlaceholder}, {math.Inf(-1), negZero}, {math.Inf(-1), 0.0}, {uPlaceholder, uPlaceholder}, {math.Inf(1), math.NaN()}, {math.Inf(1), math.NaN()}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{0.0, math.NaN()}, {uPlaceholder, uPlaceholder}, {negZero, negZero}, {negZero, 0.0}, {uPlaceholder, uPlaceholder}, {0.0, math.NaN()}, {0.0, math.NaN()}},
	{{0.0, math.NaN()}, {uPlaceholder, uPlaceholder}, {0.0, negZero}, {0.0, 0.0}, {uPlaceholder, uPlaceholder}, {0.0, math.NaN()}, {0.0, math.NaN()}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), math.NaN()}, {uPlaceholder, uPlaceholder}, {math.Inf(1), negZero}, {math.Inf(1), 0.0}, {uPlaceholder, uPlaceholder}, {math.Inf(1), math.NaN()}, {math.Inf(1), math.NaN()}},
	{{math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), negZero}, {math.NaN(), 0.0}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
}

// sqrtSpecialValues is the C99 special-value table for sqrt.
var sqrtSpecialValues = [7][7][2]float64{
	{{math.Inf(1), math.Inf(-1)}, {0.0, math.Inf(-1)}, {0.0, math.Inf(-1)}, {0.0, math.Inf(1)}, {0.0, math.Inf(1)}, {math.Inf(1), math.Inf(1)}, {math.NaN(), math.Inf(1)}},
	{{math.Inf(1), math.Inf(-1)}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.Inf(1), math.Inf(1)}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), math.Inf(-1)}, {uPlaceholder, uPlaceholder}, {0.0, negZero}, {0.0, 0.0}, {uPlaceholder, uPlaceholder}, {math.Inf(1), math.Inf(1)}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), math.Inf(-1)}, {uPlaceholder, uPlaceholder}, {0.0, negZero}, {0.0, 0.0}, {uPlaceholder, uPlaceholder}, {math.Inf(1), math.Inf(1)}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), math.Inf(-1)}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.Inf(1), math.Inf(1)}, {math.NaN(), math.NaN()}},
	{{math.Inf(1), math.Inf(-1)}, {math.Inf(1), negZero}, {math.Inf(1), negZero}, {math.Inf(1), 0.0}, {math.Inf(1), 0.0}, {math.Inf(1), math.Inf(1)}, {math.Inf(1), math.NaN()}},
	{{math.Inf(1), math.Inf(-1)}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.Inf(1), math.Inf(1)}, {math.NaN(), math.NaN()}},
}

// tanhSpecialValues is the C99 special-value table for tanh.
var tanhSpecialValues = [7][7][2]float64{
	{{-1., 0.0}, {uPlaceholder, uPlaceholder}, {-1., negZero}, {-1., 0.0}, {uPlaceholder, uPlaceholder}, {-1., 0.0}, {-1., 0.0}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{-0.0, math.NaN()}, {uPlaceholder, uPlaceholder}, {negZero, negZero}, {negZero, 0.0}, {uPlaceholder, uPlaceholder}, {-0.0, math.NaN()}, {negZero, math.NaN()}},
	{{0.0, math.NaN()}, {uPlaceholder, uPlaceholder}, {0.0, negZero}, {0.0, 0.0}, {uPlaceholder, uPlaceholder}, {0.0, math.NaN()}, {0.0, math.NaN()}},
	{{math.NaN(), math.NaN()}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {uPlaceholder, uPlaceholder}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
	{{1., 0.0}, {uPlaceholder, uPlaceholder}, {1., negZero}, {1., 0.0}, {uPlaceholder, uPlaceholder}, {1., 0.0}, {1., 0.0}},
	{{math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), negZero}, {math.NaN(), 0.0}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}, {math.NaN(), math.NaN()}},
}
