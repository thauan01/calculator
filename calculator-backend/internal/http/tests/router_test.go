package tests

import (
	"net/http"
	"testing"

	"calculator-backend/internal/calculator"
	httpapi "calculator-backend/internal/http"
)

func TestRoutingErrorsAreJSON(t *testing.T) {
	tests := []struct {
		name       string
		req        request
		wantStatus int
		wantBody   string
		wantAllow  string
	}{
		{"GET on calculate", request{method: http.MethodGet, path: calcPath}, 405, `{"error":"method not allowed"}`, "POST"},
		{"PUT on calculate", request{method: http.MethodPut, path: calcPath}, 405, `{"error":"method not allowed"}`, "POST"},
		{"POST on healthz", request{method: http.MethodPost, path: "/healthz"}, 405, `{"error":"method not allowed"}`, "GET"},
		{"POST on readyz", request{method: http.MethodPost, path: "/readyz"}, 405, `{"error":"method not allowed"}`, "GET"},
		{"unknown path", request{method: http.MethodGet, path: "/nope"}, 404, `{"error":"not found"}`, ""},
		{"root", request{method: http.MethodGet, path: "/"}, 404, `{"error":"not found"}`, ""},
		{"trailing slash", request{method: http.MethodPost, path: calcPath + "/"}, 404, `{"error":"not found"}`, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := serve(httpapi.NewRouter(&fakeCalculator{}), tt.req)

			assertResponse(t, rec, tt.wantStatus, tt.wantBody)
			if got := rec.Header().Get("Allow"); got != tt.wantAllow {
				t.Errorf("Allow = %q, want %q", got, tt.wantAllow)
			}
		})
	}
}

func TestHealthEndpoints(t *testing.T) {
	tests := []struct {
		path     string
		wantBody string
	}{
		{"/healthz", `{"status":"healthy"}`},
		{"/readyz", `{"status":"ready"}`},
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			rec := serve(httpapi.NewRouter(&fakeCalculator{}), request{method: http.MethodGet, path: tt.path})

			assertResponse(t, rec, http.StatusOK, tt.wantBody)
		})
	}
}

func TestChainAppliesFirstMiddlewareOutermost(t *testing.T) {
	var order []string
	tag := func(name string) httpapi.Middleware {
		return func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				order = append(order, name)
				next.ServeHTTP(w, r)
			})
		}
	}
	final := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { order = append(order, "handler") })

	httpapi.Chain(final, tag("first"), tag("second")).ServeHTTP(nil, nil)

	want := []string{"first", "second", "handler"}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("order = %v, want %v", order, want)
		}
	}
}

func TestWithMiddlewareWrapsEveryRoute(t *testing.T) {
	mark := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("X-Wrapped", "yes")
			next.ServeHTTP(w, r)
		})
	}
	router := httpapi.NewRouter(&fakeCalculator{}, httpapi.WithMiddleware(mark))

	for _, path := range []string{"/healthz", "/missing", calcPath} {
		rec := serve(router, request{method: http.MethodGet, path: path})
		if rec.Header().Get("X-Wrapped") != "yes" {
			t.Errorf("%s: middleware was not applied", path)
		}
	}
}

// TestRealServiceIntegration exercises the router with the real domain Service.
func TestRealServiceIntegration(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantBody   string
	}{
		{"add", `{"operation":"add","a":1,"b":2}`, 200, `{"result":3}`},
		{"float precision is not hidden", `{"operation":"add","a":0.1,"b":0.2}`, 200, `{"result":0.30000000000000004}`},
		{"sqrt of zero is accepted", `{"operation":"sqrt","a":0}`, 200, `{"result":0}`},
		{"sqrt ignores b", `{"operation":"sqrt","a":16,"b":1}`, 200, `{"result":4}`},
		{"percentage", `{"operation":"percentage","a":50,"b":200}`, 200, `{"result":100}`},
		{"division by zero", `{"operation":"divide","a":1,"b":0}`, 400, `{"error":"division by zero"}`},
		{"negative sqrt", `{"operation":"sqrt","a":-1}`, 400, `{"error":"square root of a negative number"}`},
		{"unknown operation", `{"operation":"modulo","a":1,"b":2}`, 400, `{"error":"unknown operation"}`},
		{"missing b on binary", `{"operation":"add","a":1}`, 400, `{"error":"invalid input"}`},
		{"overflow", `{"operation":"multiply","a":1e308,"b":10}`, 400, `{"error":"result overflows float64"}`},
		{"zero to negative power", `{"operation":"power","a":0,"b":-1}`, 400, `{"error":"division by zero"}`},
		{"fractional root of negative", `{"operation":"power","a":-8,"b":0.3333333333333333}`, 400, `{"error":"invalid input"}`},
	}

	router := httpapi.NewRouter(calculator.NewService())
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assertResponse(t, serve(router, post(tt.body)), tt.wantStatus, tt.wantBody)
		})
	}
}
