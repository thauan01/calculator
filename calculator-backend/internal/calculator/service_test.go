package calculator

import (
	"errors"
	"math"
	"strings"
	"testing"
)

func ptr(v float64) *float64 { return &v }

func TestServiceCalculate(t *testing.T) {
	tests := []struct {
		name    string
		op      Operation
		a, b    *float64
		want    float64
		wantErr error
	}{
		{name: "add", op: OpAdd, a: ptr(0.1), b: ptr(0.2), want: 0.3},
		{name: "subtract", op: OpSubtract, a: ptr(5), b: ptr(8), want: -3},
		{name: "multiply", op: OpMultiply, a: ptr(-2), b: ptr(4), want: -8},
		{name: "divide", op: OpDivide, a: ptr(9), b: ptr(3), want: 3},
		{name: "power", op: OpPower, a: ptr(2), b: ptr(10), want: 1024},
		{name: "percentage", op: OpPercentage, a: ptr(25), b: ptr(80), want: 20},
		{name: "sqrt without b", op: OpSqrt, a: ptr(16), want: 4},
		{name: "sqrt ignores b", op: OpSqrt, a: ptr(16), b: ptr(99), want: 4},
		{name: "sqrt(0)", op: OpSqrt, a: ptr(0), want: 0},
		{name: "unknown operation", op: Operation("modulo"), a: ptr(1), b: ptr(2), wantErr: ErrUnknownOperation},
		{name: "empty operation", op: Operation(""), a: ptr(1), b: ptr(2), wantErr: ErrUnknownOperation},
		{name: "binary missing b", op: OpAdd, a: ptr(1), wantErr: ErrInvalidInput},
		{name: "binary missing a", op: OpAdd, b: ptr(1), wantErr: ErrInvalidInput},
		{name: "binary missing both", op: OpDivide, wantErr: ErrInvalidInput},
		{name: "sqrt missing a", op: OpSqrt, wantErr: ErrInvalidInput},
		{name: "divide by zero", op: OpDivide, a: ptr(1), b: ptr(0), wantErr: ErrDivisionByZero},
		{name: "sqrt(-1)", op: OpSqrt, a: ptr(-1), wantErr: ErrNegativeSqrt},
		{name: "overflow", op: OpMultiply, a: ptr(math.MaxFloat64), b: ptr(2), wantErr: ErrOverflow},
		{name: "NaN operand", op: OpAdd, a: ptr(math.NaN()), b: ptr(1), wantErr: ErrInvalidInput},
		{name: "Inf operand", op: OpSqrt, a: ptr(math.Inf(1)), wantErr: ErrInvalidInput},
	}

	svc := NewService()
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

func TestDefaultOperationsRegistry(t *testing.T) {
	unary := map[Operation]bool{OpSqrt: true}
	all := []Operation{OpAdd, OpSubtract, OpMultiply, OpDivide, OpPower, OpSqrt, OpPercentage}

	ops := defaultOperations()
	if len(ops) != len(all) {
		t.Fatalf("registry has %d operations, want %d", len(ops), len(all))
	}
	for _, op := range all {
		t.Run(string(op), func(t *testing.T) {
			spec, ok := ops[op]
			if !ok {
				t.Fatal("operation not registered")
			}
			if (spec.unary != nil) != unary[op] || (spec.binary != nil) == unary[op] {
				t.Errorf("wrong arity: unary=%t binary=%t", spec.unary != nil, spec.binary != nil)
			}
		})
	}
}

func TestSentinelMessagesAreLowercase(t *testing.T) {
	sentinels := []error{ErrDivisionByZero, ErrNegativeSqrt, ErrInvalidInput, ErrOverflow, ErrUnknownOperation}
	for _, err := range sentinels {
		t.Run(err.Error(), func(t *testing.T) {
			if msg := err.Error(); msg == "" || msg != strings.ToLower(msg) {
				t.Errorf("message %q must be non-empty and lowercase", msg)
			}
		})
	}
}
