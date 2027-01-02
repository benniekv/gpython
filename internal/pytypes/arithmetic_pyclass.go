package pytypes

// divmodPairResult unpacks the 2-tuple returned by a Python __divmod__.
//
// SMOKE-FIX: divmod(Decimal(7), Decimal(3)) raised TypeError "unsupported
// operand type(s) for divmod: 'Decimal' and 'Decimal'" because DivMod never
// called a Python class __divmod__ slot.
func divmodPairResult(res Object) (Object, Object, error) {
	if res == NotImplemented {
		return nil, nil, nil
	}
	t, ok := res.(Tuple)
	if !ok || len(t) != 2 {
		return nil, nil, ExceptionNewf(TypeError, "__divmod__ should return a tuple of two items")
	}
	return t[0], t[1], nil
}

// pyClassDivMod calls a Python class's __divmod__ slot on a. It reports
// handled true with the pair to return when the slot produced a result.
func pyClassDivMod(a, b Object) (Object, Object, bool, error) {
	forward, ok, err := callTypeBinary(a, "__divmod__", b)
	if err != nil || !ok || forward == NotImplemented {
		return nil, nil, false, err
	}
	p, q, err := divmodPairResult(forward)
	if err != nil || p == nil {
		return nil, nil, false, err
	}
	return p, q, true, nil
}

// pyClassRDivMod calls a Python class's __rdivmod__, with b as self and a as
// the other operand.
func pyClassRDivMod(a, b Object) (Object, Object, bool, error) {
	rev, ok, err := callTypeBinary(b, "__rdivmod__", a)
	if err != nil || !ok || rev == NotImplemented {
		return nil, nil, false, err
	}
	p, q, err := divmodPairResult(rev)
	if err != nil {
		return nil, nil, false, err
	}
	return p, q, true, nil
}

// pyClassPow calls a Python class's __pow__ slot on a (c is the optional
// modulus, None when absent). It reports handled true with the result to
// return when the slot produced one.
//
// SMOKE-FIX: Decimal(2) ** Decimal(10) and Fraction ** 2 raised TypeError
// "unsupported operand type(s) for ** or pow()" because Pow never called a
// Python class __pow__ slot.
func pyClassPow(a, b, c Object) (Object, bool, error) {
	res, ok, err := callTypePow(a, b, c)
	if err != nil || !ok || res == NotImplemented {
		return nil, false, err
	}
	return res, true, nil
}

// pyClassRPow calls a Python class's __rpow__ slot with b as self.
func pyClassRPow(a, b Object) (Object, bool, error) {
	res, ok, err := callTypeBinary(b, "__rpow__", a)
	if err != nil || !ok || res == NotImplemented {
		return nil, false, err
	}
	return res, true, nil
}
