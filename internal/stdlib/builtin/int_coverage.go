package builtin

import "github.com/go-python/gpython/internal/pytypes"

// intCoversType reports whether a value of type t satisfies an int
// isinstance/issubclass test.
//
// SMOKE-FIX: Decimal(2**100) and Decimal(True) raised TypeError "Cannot
// convert ... to Decimal" because isinstance(value, int) was false for
// gpython's separate bigint and bool types. CPython's int covers both, and
// Lib/_pydecimal.py tests isinstance(value, int), so an int test accepts
// BigIntType and BoolType here.
func intCoversType(t *pytypes.Type) bool {
	return t == pytypes.BoolType || t == pytypes.BigIntType
}
