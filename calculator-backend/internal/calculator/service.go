package calculator

import "fmt"

// Service resolves operations by name and validates operand arity. It has no
// knowledge of the transport layer.
type Service struct {
	operations map[Operation]operation
}

// NewService returns a Service with all supported operations registered.
func NewService() *Service {
	return &Service{operations: defaultOperations()}
}

// Calculate runs op. Operand a is always required; b is required only by
// binary operations and is ignored by unary ones such as sqrt.
func (s *Service) Calculate(op Operation, a, b *float64) (float64, error) {
	spec, ok := s.operations[op]
	if !ok {
		return 0, ErrUnknownOperation
	}
	if a == nil {
		return 0, fmt.Errorf("%s: operand a is required: %w", op, ErrInvalidInput)
	}

	var (
		result float64
		err    error
	)
	switch {
	case spec.unary != nil:
		result, err = spec.unary(*a)
	case b == nil:
		return 0, fmt.Errorf("%s: operand b is required: %w", op, ErrInvalidInput)
	default:
		result, err = spec.binary(*a, *b)
	}
	if err != nil {
		return 0, fmt.Errorf("%s: %w", op, err)
	}
	return result, nil
}
