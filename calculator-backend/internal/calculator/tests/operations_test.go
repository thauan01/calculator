package tests

import (
	"errors"
	"math"
	"testing"

	"calculator-backend/internal/calculator"
)

const tolerance = 1e-9

func almostEqual(got, want float64) bool {
	return math.Abs(got-want) <= tolerance
}

type binaryCase struct {
	name    string
	a, b    float64
	want    float64
	wantErr error
}

func runBinary(t *testing.T, fn func(a, b float64) (float64, error), tests []binaryCase) {
	t.Helper()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := fn(tt.a, tt.b)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				if got != 0 {
					t.Errorf("got %v on error, want 0", got)
				}
				return
			}
			if !almostEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAdd(t *testing.T) {
	runBinary(t, calculator.Add, []binaryCase{
		{name: "integers", a: 2, b: 3, want: 5},
		{name: "float tolerance 0.1+0.2", a: 0.1, b: 0.2, want: 0.3},
		{name: "negatives", a: -2, b: -3, want: -5},
		{name: "mixed signs", a: -2, b: 3, want: 1},
		{name: "zero", a: 0, b: 0, want: 0},
		{name: "overflow", a: math.MaxFloat64, b: math.MaxFloat64, wantErr: calculator.ErrOverflow},
		{name: "NaN input", a: math.NaN(), b: 1, wantErr: calculator.ErrInvalidInput},
		{name: "+Inf input", a: 1, b: math.Inf(1), wantErr: calculator.ErrInvalidInput},
		{name: "-Inf input", a: math.Inf(-1), b: 1, wantErr: calculator.ErrInvalidInput},
	})
}

func TestSubtract(t *testing.T) {
	runBinary(t, calculator.Subtract, []binaryCase{
		{name: "integers", a: 5, b: 3, want: 2},
		{name: "negative result", a: 3, b: 5, want: -2},
		{name: "negatives", a: -2, b: -3, want: 1},
		{name: "float tolerance", a: 0.3, b: 0.1, want: 0.2},
		{name: "zero", a: 0, b: 0, want: 0},
		{name: "overflow", a: math.MaxFloat64, b: -math.MaxFloat64, wantErr: calculator.ErrOverflow},
		{name: "NaN input", a: 1, b: math.NaN(), wantErr: calculator.ErrInvalidInput},
	})
}

func TestMultiply(t *testing.T) {
	runBinary(t, calculator.Multiply, []binaryCase{
		{name: "integers", a: 4, b: 3, want: 12},
		{name: "negatives", a: -4, b: -3, want: 12},
		{name: "mixed signs", a: -4, b: 3, want: -12},
		{name: "by zero", a: 5, b: 0, want: 0},
		{name: "MaxFloat64*2 overflows", a: math.MaxFloat64, b: 2, wantErr: calculator.ErrOverflow},
		{name: "-Inf input", a: math.Inf(-1), b: 2, wantErr: calculator.ErrInvalidInput},
	})
}

func TestMultiplyNegativeZeroIsNormalized(t *testing.T) {
	got, err := calculator.Multiply(-5, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Signbit(got) {
		t.Errorf("got negative zero, want positive zero")
	}
}

func TestDivide(t *testing.T) {
	runBinary(t, calculator.Divide, []binaryCase{
		{name: "integers", a: 10, b: 4, want: 2.5},
		{name: "negatives", a: -10, b: -4, want: 2.5},
		{name: "zero numerator", a: 0, b: 5, want: 0},
		{name: "1/0", a: 1, b: 0, wantErr: calculator.ErrDivisionByZero},
		{name: "0/0", a: 0, b: 0, wantErr: calculator.ErrDivisionByZero},
		{name: "divisor negative zero", a: 1, b: math.Copysign(0, -1), wantErr: calculator.ErrDivisionByZero},
		{name: "overflow", a: math.MaxFloat64, b: 0.5, wantErr: calculator.ErrOverflow},
		{name: "NaN input", a: math.NaN(), b: 1, wantErr: calculator.ErrInvalidInput},
		{name: "Inf divisor", a: 1, b: math.Inf(1), wantErr: calculator.ErrInvalidInput},
	})
}

func TestPower(t *testing.T) {
	runBinary(t, calculator.Power, []binaryCase{
		{name: "square", a: 3, b: 2, want: 9},
		{name: "zero exponent", a: 5, b: 0, want: 1},
		{name: "negative exponent", a: 2, b: -2, want: 0.25},
		{name: "negative base integer exponent", a: -2, b: 3, want: -8},
		{name: "fractional exponent", a: 9, b: 0.5, want: 3},
		{name: "0^0", a: 0, b: 0, want: 1},
		{name: "0^-1", a: 0, b: -1, wantErr: calculator.ErrDivisionByZero},
		{name: "(-8)^(1/3)", a: -8, b: 1.0 / 3.0, wantErr: calculator.ErrInvalidInput},
		{name: "overflow", a: 10, b: 400, wantErr: calculator.ErrOverflow},
		{name: "NaN input", a: math.NaN(), b: 2, wantErr: calculator.ErrInvalidInput},
		{name: "Inf exponent", a: 2, b: math.Inf(1), wantErr: calculator.ErrInvalidInput},
	})
}

func TestPercentage(t *testing.T) {
	runBinary(t, calculator.Percentage, []binaryCase{
		{name: "50% of 200", a: 50, b: 200, want: 100},
		{name: "10% of 50", a: 10, b: 50, want: 5},
		{name: "0% of 200", a: 0, b: 200, want: 0},
		{name: "negative percent", a: -10, b: 50, want: -5},
		{name: "over 100%", a: 150, b: 40, want: 60},
		{name: "overflow", a: math.MaxFloat64, b: 2, wantErr: calculator.ErrOverflow},
		{name: "NaN input", a: 10, b: math.NaN(), wantErr: calculator.ErrInvalidInput},
		{name: "Inf input", a: math.Inf(1), b: 10, wantErr: calculator.ErrInvalidInput},
	})
}

func TestSqrt(t *testing.T) {
	tests := []struct {
		name    string
		a       float64
		want    float64
		wantErr error
	}{
		{name: "perfect square", a: 9, want: 3},
		{name: "irrational", a: 2, want: math.Sqrt2},
		{name: "sqrt(0)", a: 0, want: 0},
		{name: "negative zero", a: math.Copysign(0, -1), want: 0},
		{name: "sqrt(-1)", a: -1, wantErr: calculator.ErrNegativeSqrt},
		{name: "NaN input", a: math.NaN(), wantErr: calculator.ErrInvalidInput},
		{name: "+Inf input", a: math.Inf(1), wantErr: calculator.ErrInvalidInput},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := calculator.Sqrt(tt.a)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("error = %v, want %v", err, tt.wantErr)
			}
			if tt.wantErr != nil {
				return
			}
			if !almostEqual(got, tt.want) || math.Signbit(got) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
