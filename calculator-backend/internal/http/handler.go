package httpapi

import (
	"net/http"

	"calculator-backend/internal/calculator"
)

type handler struct {
	calc         Calculator
	maxBodyBytes int64
}

func (h *handler) calculate(w http.ResponseWriter, r *http.Request) {
	req, err := decodeCalculateRequest(w, r, h.maxBodyBytes)
	if err != nil {
		writeError(w, err)
		return
	}

	result, err := h.calc.Calculate(calculator.Operation(*req.Operation), req.A, req.B)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, calculateResponse{Result: result})
}

func healthz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, statusResponse{Status: "healthy"})
}

func readyz(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, statusResponse{Status: "ready"})
}

func notFound(w http.ResponseWriter, _ *http.Request) {
	writeError(w, &requestError{http.StatusNotFound, "not found"})
}

// allowMethod rejects any other method with a JSON 405 and an Allow header.
func allowMethod(method string, next http.HandlerFunc) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != method {
			w.Header().Set("Allow", method)
			writeError(w, &requestError{http.StatusMethodNotAllowed, "method not allowed"})
			return
		}
		next(w, r)
	})
}
