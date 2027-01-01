package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"strings"
)

var (
	errUnsupportedMediaType = &requestError{http.StatusUnsupportedMediaType, "content type must be application/json"}
	errBodyTooLarge         = &requestError{http.StatusRequestEntityTooLarge, "request body too large"}
	errEmptyBody            = &requestError{http.StatusBadRequest, "request body is required"}
	errNotObject            = &requestError{http.StatusBadRequest, "request body must be a json object"}
	errUnknownField         = &requestError{http.StatusBadRequest, "unknown field in request body"}
	errMalformed            = &requestError{http.StatusBadRequest, "malformed json body"}
	errMultipleDocuments    = &requestError{http.StatusBadRequest, "request body must contain a single json object"}
)

// decodeCalculateRequest reads and validates the request body: JSON content
// type, size limit, no unknown fields, exactly one JSON document.
func decodeCalculateRequest(w http.ResponseWriter, r *http.Request, maxBytes int64) (calculateRequest, error) {
	var req calculateRequest
	if !isJSON(r.Header.Get("Content-Type")) {
		return req, errUnsupportedMediaType
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	if err := dec.Decode(&req); err != nil {
		return req, classifyDecodeError(err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return req, classifyTrailingData(err)
	}
	return req, req.validate()
}

func isJSON(contentType string) bool {
	mediaType, _, err := mime.ParseMediaType(contentType)
	return err == nil && mediaType == "application/json"
}

func classifyDecodeError(err error) error {
	var (
		tooLarge *http.MaxBytesError
		typeErr  *json.UnmarshalTypeError
	)
	switch {
	case errors.As(err, &tooLarge):
		return errBodyTooLarge
	case errors.Is(err, io.EOF):
		return errEmptyBody
	case errors.As(err, &typeErr):
		if typeErr.Field == "" {
			return errNotObject
		}
		return &requestError{http.StatusBadRequest, fmt.Sprintf("invalid value for field %s", typeErr.Field)}
	case strings.HasPrefix(err.Error(), "json: unknown field"):
		return errUnknownField
	default:
		return errMalformed
	}
}

func classifyTrailingData(err error) error {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		return errBodyTooLarge
	}
	return errMultipleDocuments
}
