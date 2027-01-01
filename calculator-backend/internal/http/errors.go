package httpapi

import (
	"errors"
	"net/http"

	"calculator-backend/internal/calculator"
)

const internalErrorMessage = "internal server error"

// requestError is an error raised by the HTTP layer itself, carrying the
// status it must be reported with.
type requestError struct {
	status  int
	message string
}

func (e *requestError) Error() string { return e.message }

// errInternal is the generic 500 reported for unexpected failures such as panics.
var errInternal = &requestError{http.StatusInternalServerError, internalErrorMessage}

// domainErrors are the expected calculator failures; they are client errors.
var domainErrors = []error{
	calculator.ErrDivisionByZero,
	calculator.ErrNegativeSqrt,
	calculator.ErrInvalidInput,
	calculator.ErrOverflow,
	calculator.ErrUnknownOperation,
}

// statusFor is the single place that maps an error to an HTTP status and a
// client-safe message. Anything unrecognized becomes a generic 500 so internal
// details never leak.
func statusFor(err error) (int, string) {
	var reqErr *requestError
	if errors.As(err, &reqErr) {
		return reqErr.status, reqErr.message
	}
	for _, domainErr := range domainErrors {
		if errors.Is(err, domainErr) {
			return http.StatusBadRequest, domainErr.Error()
		}
	}
	return http.StatusInternalServerError, internalErrorMessage
}
