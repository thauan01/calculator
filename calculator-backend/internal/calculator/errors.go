package calculator

import "errors"

// Sentinel errors for expected calculation failures. Callers should match
// them with errors.Is.
var (
	ErrDivisionByZero   = errors.New("division by zero")
	ErrNegativeSqrt     = errors.New("square root of a negative number")
	ErrInvalidInput     = errors.New("invalid input")
	ErrOverflow         = errors.New("result overflows float64")
	ErrUnknownOperation = errors.New("unknown operation")
)
