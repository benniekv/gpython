package pytypes

import "math/big"

// powMod computes a**b mod m with CPython's modular inverse for a negative
// exponent and the sign of the modulus for a negative modulus.
//
// SMOKE-FIX: Lib/fractions.py hashes with pow(denominator, -1, modulus) and
// raised TypeError "pow() 2nd argument cannot be negative when 3rd argument
// specified"; negative exponents modulo m now use the modular inverse.
func (a *BigInt) powMod(b, m *BigInt) (Object, error) {
	mi := (*big.Int)(m)
	if mi.Sign() == 0 {
		return nil, ExceptionNewf(ValueError, "pow() 3rd argument cannot be 0")
	}
	mod := new(big.Int).Abs(mi)
	exp := (*big.Int)(b)
	base := new(big.Int).Set((*big.Int)(a))
	if exp.Sign() < 0 {
		inv := new(big.Int).ModInverse(base, mod)
		if inv == nil {
			return nil, ExceptionNewf(ValueError, "base is not invertible for the given modulus")
		}
		base = inv
		exp = new(big.Int).Neg(exp)
	}
	result := new(big.Int).Exp(base, exp, mod)
	if mi.Sign() < 0 && result.Sign() != 0 {
		result.Add(result, mi)
	}
	return (*BigInt)(result).MaybeInt(), nil
}
