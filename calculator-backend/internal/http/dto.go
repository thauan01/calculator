package httpapi

import "net/http"

// calculateRequest uses pointers so that an absent field (nil) can be told
// apart from an explicit zero.
type calculateRequest struct {
	Operation *string  `json:"operation"`
	A         *float64 `json:"a"`
	B         *float64 `json:"b"`
}

type calculateResponse struct {
	Result float64 `json:"result"`
}

type errorResponse struct {
	Error string `json:"error"`
}

type statusResponse struct {
	Status string `json:"status"`
}

// validate checks the fields that every operation requires. Whether b is
// required depends on the operation's arity and is decided by the domain.
func (r calculateRequest) validate() error {
	if r.Operation == nil {
		return &requestError{status: http.StatusBadRequest, message: "field operation is required"}
	}
	if r.A == nil {
		return &requestError{status: http.StatusBadRequest, message: "field a is required"}
	}
	return nil
}
