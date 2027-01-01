package tests

import (
	"errors"
	"math"
	"strings"
	"testing"

	"calculator-backend/internal/calculator"
)

func ptr(v float64) *float64 { return &v }

func TestServiceCalculate(t *testing.T) {
	tests := []struct {
		name    string
		op      calculator.Operation
		a, b    *float64
		want    float64
		wantErr error
	}{
		{name: "add", op: calculator.OpAdd, a: ptr(0.1), b: ptr(0.2), want: 0.3},
		{name: "subtract", op: calculator.OpSubtract, a: ptr(5), b: ptr(8), want: -3},
		{name: "multiply", op: calculator.OpMultiply, a: ptr(-2), b: ptr(4), want: -8},
		{name: "divide", op: calculator.OpDivide, a: ptr(9), b: ptr(3), want: 3},
		{name: "power", op: calculator.OpPower, a: ptr(2), b: ptr(10), want: 1024},
		{name: "percentage", op: calculator.OpPercentage, a: ptr(25), b: ptr(80), want: 20},
		{name: "sqrt without b", op: calculator.OpSqrt, a: ptr(16), want: 4},
		{name: "sqrt ignores b", op: calculator.OpSqrt, a: ptr(16), b: ptr(99), want: 4},
		{name: "sqrt(0)", op: calculator.OpSqrt, a: ptr(0), want: 0},
		{name: "unknown operation", op: calculator.Operation("modulo"), a: ptr(1), b: ptr(2), wantErr: calculator.ErrUnknownOperation},
		{name: "empty operation", op: calculator.Operation(""), a: ptr(1), b: ptr(2), wantErr: calculator.ErrUnknownOperation},
		{name: "binary missing b", op: calculator.OpAdd, a: ptr(1), wantErr: calculator.ErrInvalidInput},
		{name: "binary missing a", op: calculator.OpAdd, b: ptr(1), wantErr: calculator.ErrInvalidInput},
		{name: "binary missing both", op: calculator.OpDivide, wantErr: calculator.ErrInvalidInput},
		{name: "sqrt missing a", op: calculator.OpSqrt, wantErr: calculator.ErrInvalidInput},
		{name: "divide by zero", op: calculator.OpDivide, a: ptr(1), b: ptr(0), wantErr: calculator.ErrDivisionByZero},
		{name: "sqrt(-1)", op: calculator.OpSqrt, a: ptr(-1), wantErr: calculator.ErrNegativeSqrt},
		{name: "overflow", op: calculator.OpMultiply, a: ptr(math.MaxFloat64), b: ptr(2), wantErr: calculator.ErrOverflow},
		{name: "NaN operand", op: calculator.OpAdd, a: ptr(math.NaN()), b: ptr(1), wantErr: calculator.ErrInvalidInput},
		{name: "Inf operand", op: calculator.OpSqrt, a: ptr(math.Inf(1)), wantErr: calculator.ErrInvalidInput},
	}

	svc := calculator.NewService()
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := svc.Calculate(tt.op, tt.a, tt.b)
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

// TestServiceRegistersEveryOperation checks, through the public API, that each
// operation is known and has the expected arity.
func TestServiceRegistersEveryOperation(t *testing.T) {
	tests := []struct {
		op    calculator.Operation
		unary bool
	}{
		{calculator.OpAdd, false},
		{calculator.OpSubtract, false},
		{calculator.OpMultiply, false},
		{calculator.OpDivide, false},
		{calculator.OpPower, false},
		{calculator.OpPercentage, false},
		{calculator.OpSqrt, true},
	}

	svc := calculator.NewService()
	for _, tt := range tests {
		t.Run(string(tt.op), func(t *testing.T) {
			_, err := svc.Calculate(tt.op, ptr(4), nil)
			if errors.Is(err, calculator.ErrUnknownOperation) {
				t.Fatal("operation not registered")
			}
			if gotUnary := err == nil; gotUnary != tt.unary {
				t.Errorf("without b: unary = %t, want %t (err %v)", gotUnary, tt.unary, err)
			}
		})
	}
}

func TestSentinelMessagesAreLowercase(t *testing.T) {
	sentinels := []error{
		calculator.ErrDivisionByZero, calculator.ErrNegativeSqrt, calculator.ErrInvalidInput,
		calculator.ErrOverflow, calculator.ErrUnknownOperation,
	}
	for _, err := range sentinels {
		t.Run(err.Error(), func(t *testing.T) {
			if msg := err.Error(); msg == "" || msg != strings.ToLower(msg) {
				t.Errorf("message %q must be non-empty and lowercase", msg)
			}
		})
	}
}
