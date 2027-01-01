package tests

import (
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"testing"

	"calculator-backend/internal/calculator"
	httpapi "calculator-backend/internal/http"
)

func TestCalculateWithFake(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		fake       fakeCalculator
		wantStatus int
		wantBody   string
		wantOp     calculator.Operation
		wantA      *float64
		wantB      *float64
	}{
		{
			name: "success", body: `{"operation":"add","a":1,"b":2}`,
			fake: fakeCalculator{result: 3}, wantStatus: http.StatusOK, wantBody: `{"result":3}`,
			wantOp: "add", wantA: ptr(1), wantB: ptr(2),
		},
		{
			name: "zero operands are present, not missing", body: `{"operation":"add","a":0,"b":0}`,
			fake: fakeCalculator{result: 0}, wantStatus: http.StatusOK, wantBody: `{"result":0}`,
			wantOp: "add", wantA: ptr(0), wantB: ptr(0),
		},
		{
			name: "unary operation without b", body: `{"operation":"sqrt","a":9}`,
			fake: fakeCalculator{result: 3}, wantStatus: http.StatusOK, wantBody: `{"result":3}`,
			wantOp: "sqrt", wantA: ptr(9),
		},
		{
			name: "unexpected error is a generic 500", body: `{"operation":"add","a":1,"b":2}`,
			fake: fakeCalculator{err: errors.New("boom: database password")}, wantStatus: http.StatusInternalServerError,
			wantBody: `{"error":"internal server error"}`, wantOp: "add", wantA: ptr(1), wantB: ptr(2),
		},
		{
			name: "non-finite result is a generic 500", body: `{"operation":"add","a":1,"b":2}`,
			fake: fakeCalculator{result: math.NaN()}, wantStatus: http.StatusInternalServerError,
			wantBody: `{"error":"internal server error"}`, wantOp: "add", wantA: ptr(1), wantB: ptr(2),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := tt.fake
			rec := serve(httpapi.NewRouter(&fake), post(tt.body))

			assertResponse(t, rec, tt.wantStatus, tt.wantBody)
			if fake.op != tt.wantOp || !equalPtr(fake.a, tt.wantA) || !equalPtr(fake.b, tt.wantB) {
				t.Errorf("calculator got (%q, %v, %v), want (%q, %v, %v)",
					fake.op, deref(fake.a), deref(fake.b), tt.wantOp, deref(tt.wantA), deref(tt.wantB))
			}
		})
	}
}

func TestDomainErrorsMapToBadRequest(t *testing.T) {
	sentinels := []error{
		calculator.ErrDivisionByZero, calculator.ErrNegativeSqrt, calculator.ErrInvalidInput,
		calculator.ErrOverflow, calculator.ErrUnknownOperation,
	}
	for _, sentinel := range sentinels {
		t.Run(sentinel.Error(), func(t *testing.T) {
			fake := &fakeCalculator{err: fmt.Errorf("add: %w", sentinel)}
			rec := serve(httpapi.NewRouter(fake), post(`{"operation":"add","a":1,"b":2}`))

			assertResponse(t, rec, http.StatusBadRequest, fmt.Sprintf(`{"error":%q}`, sentinel.Error()))
		})
	}
}

func TestCalculateRequestValidation(t *testing.T) {
	tests := []struct {
		name       string
		req        request
		options    []httpapi.Option
		wantStatus int
		wantBody   string
	}{
		{"malformed json", post(`{"operation":`), nil, 400, `{"error":"malformed json body"}`},
		{"not json at all", post(`hello`), nil, 400, `{"error":"malformed json body"}`},
		{"empty body", post(``), nil, 400, `{"error":"request body is required"}`},
		{"json array", post(`[1,2]`), nil, 400, `{"error":"request body must be a json object"}`},
		{"unknown field", post(`{"operation":"add","a":1,"b":2,"c":3}`), nil, 400, `{"error":"unknown field in request body"}`},
		{"empty object", post(`{}`), nil, 400, `{"error":"field operation is required"}`},
		{"null body", post(`null`), nil, 400, `{"error":"field operation is required"}`},
		{"only a", post(`{"a":0}`), nil, 400, `{"error":"field operation is required"}`},
		{"missing a", post(`{"operation":"add","b":1}`), nil, 400, `{"error":"field a is required"}`},
		{"null a", post(`{"operation":"add","a":null,"b":1}`), nil, 400, `{"error":"field a is required"}`},
		{"a as string", post(`{"operation":"add","a":"1","b":2}`), nil, 400, `{"error":"invalid value for field a"}`},
		{"b out of float64 range", post(`{"operation":"add","a":1,"b":1e999}`), nil, 400, `{"error":"invalid value for field b"}`},
		{"operation as number", post(`{"operation":1,"a":1}`), nil, 400, `{"error":"invalid value for field operation"}`},
		{"two json documents", post(`{"operation":"add","a":1,"b":2}{"operation":"add"}`), nil, 400, `{"error":"request body must contain a single json object"}`},
		{"trailing garbage", post(`{"operation":"add","a":1,"b":2} x`), nil, 400, `{"error":"request body must contain a single json object"}`},
		{"body above limit", post(`{"operation":"add","a":1,"b":2}`), []httpapi.Option{httpapi.WithMaxBodyBytes(16)}, 413, `{"error":"request body too large"}`},
		{"trailing data above limit", post(`{"operation":"add","a":1,"b":2}` + strings.Repeat(" ", 64)), []httpapi.Option{httpapi.WithMaxBodyBytes(40)}, 413, `{"error":"request body too large"}`},
		{"text/plain", request{http.MethodPost, calcPath, "text/plain", `{"operation":"add","a":1,"b":2}`}, nil, 415, `{"error":"content type must be application/json"}`},
		{"missing content type", request{http.MethodPost, calcPath, "", `{"operation":"add","a":1,"b":2}`}, nil, 415, `{"error":"content type must be application/json"}`},
		{"malformed content type", request{http.MethodPost, calcPath, ";;", `{}`}, nil, 415, `{"error":"content type must be application/json"}`},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &fakeCalculator{}
			rec := serve(httpapi.NewRouter(fake, tt.options...), tt.req)

			assertResponse(t, rec, tt.wantStatus, tt.wantBody)
			if fake.calls != 0 {
				t.Errorf("calculator called %d times for an invalid request", fake.calls)
			}
		})
	}
}

func TestCalculateAcceptsJSONContentTypeWithCharset(t *testing.T) {
	fake := &fakeCalculator{result: 3}
	req := post(`{"operation":"add","a":1,"b":2}`)
	req.contentType = "application/json; charset=utf-8"

	assertResponse(t, serve(httpapi.NewRouter(fake), req), http.StatusOK, `{"result":3}`)
}
