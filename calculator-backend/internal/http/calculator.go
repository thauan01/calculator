// Package httpapi exposes the calculator domain over HTTP.
package httpapi

import "calculator-backend/internal/calculator"

// Calculator is the only capability the HTTP layer needs from the domain.
// *calculator.Service satisfies it.
type Calculator interface {
	Calculate(op calculator.Operation, a, b *float64) (float64, error)
}
