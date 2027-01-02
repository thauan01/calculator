package httpapi

import "net/http"

const (
	openAPIPath = "/openapi.yaml"
	docsPath    = "/docs"

	// The UI assets come from a CDN, so /docs needs internet access in the
	// browser; the spec itself is always served by the API.
	swaggerUIPage = `<!doctype html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>Calculator API</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css">
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>SwaggerUIBundle({url: "` + openAPIPath + `", dom_id: "#swagger-ui"});</script>
</body>
</html>
`
)

// WithDocs serves the OpenAPI specification at /openapi.yaml and a Swagger UI
// page at /docs. An empty spec disables both routes.
func WithDocs(spec []byte) Option {
	return func(c *config) { c.openAPISpec = spec }
}

func registerDocs(mux *http.ServeMux, spec []byte) {
	if len(spec) == 0 {
		return
	}
	mux.Handle(openAPIPath, allowMethod(http.MethodGet, serveContent("application/yaml", spec)))
	mux.Handle(docsPath, allowMethod(http.MethodGet, serveContent("text/html; charset=utf-8", []byte(swaggerUIPage))))
}

func serveContent(contentType string, body []byte) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", contentType)
		_, _ = w.Write(body)
	}
}
