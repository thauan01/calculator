package calculator

import "math"

// Operation identifies a calculator operation by name.
type Operation string

// Supported operations.
const (
	OpAdd        Operation = "add"
	OpSubtract   Operation = "subtract"
	OpMultiply   Operation = "multiply"
	OpDivide     Operation = "divide"
	OpPower      Operation = "power"
	OpSqrt       Operation = "sqrt"
	OpPercentage Operation = "percentage"
)

// operation is a registry entry; exactly one of unary or binary is set.
type operation struct {
	unary  func(a float64) (float64, error)
	binary func(a, b float64) (float64, error)
}

// defaultOperations returns the registry used by NewService. Supporting a new
// operation only requires a new entry here.
func defaultOperations() map[Operation]operation {
	return map[Operation]operation{
		OpAdd:        {binary: Add},
		OpSubtract:   {binary: Subtract},
		OpMultiply:   {binary: Multiply},
		OpDivide:     {binary: Divide},
		OpPower:      {binary: Power},
		OpPercentage: {binary: Percentage},
		OpSqrt:       {unary: Sqrt},
	}
}

// Add returns a + b.
func Add(a, b float64) (float64, error) {
	return apply(a, b, func(x, y float64) float64 { return x + y })
}

// Subtract returns a - b.
func Subtract(a, b float64) (float64, error) {
	return apply(a, b, func(x, y float64) float64 { return x - y })
}

// Multiply returns a * b.
func Multiply(a, b float64) (float64, error) {
	return apply(a, b, func(x, y float64) float64 { return x * y })
}

// Divide returns a / b. A zero divisor (including -0) yields ErrDivisionByZero.
func Divide(a, b float64) (float64, error) {
	if err := requireFinite(a, b); err != nil {
		return 0, err
	}
	if b == 0 {
		return 0, ErrDivisionByZero
	}
	return checkResult(a / b)
}

// Power returns a raised to the power b. 0 raised to a negative exponent
// yields ErrDivisionByZero; a negative base with a fractional exponent has no
// real result and yields ErrInvalidInput.
func Power(a, b float64) (float64, error) {
	if err := requireFinite(a, b); err != nil {
		return 0, err
	}
	if a == 0 && b < 0 {
		return 0, ErrDivisionByZero
	}
	if a < 0 && b != math.Trunc(b) {
		return 0, ErrInvalidInput
	}
	return checkResult(math.Pow(a, b))
}

// Percentage returns a percent of b, that is a*b/100 (Percentage(50, 200) = 100).
func Percentage(a, b float64) (float64, error) {
	return apply(a, b, func(x, y float64) float64 { return x * y / 100 })
}

// Sqrt returns the square root of a. Negative input yields ErrNegativeSqrt.
func Sqrt(a float64) (float64, error) {
	if err := requireFinite(a); err != nil {
		return 0, err
	}
	if a < 0 {
		return 0, ErrNegativeSqrt
	}
	return checkResult(math.Sqrt(a))
}

// apply validates both operands, runs fn and validates its result.
func apply(a, b float64, fn func(x, y float64) float64) (float64, error) {
	if err := requireFinite(a, b); err != nil {
		return 0, err
	}
	return checkResult(fn(a, b))
}

// requireFinite rejects NaN and ±Inf operands.
func requireFinite(values ...float64) error {
	for _, v := range values {
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return ErrInvalidInput
		}
	}
	return nil
}

// checkResult rejects NaN and ±Inf results and normalizes -0 to +0.
func checkResult(v float64) (float64, error) {
	switch {
	case math.IsNaN(v):
		return 0, ErrInvalidInput
	case math.IsInf(v, 0):
		return 0, ErrOverflow
	}
	return v + 0, nil
}
