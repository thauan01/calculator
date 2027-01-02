// Package docs embeds the OpenAPI specification so the binary can serve it.
package docs

import _ "embed"

// OpenAPI is the content of openapi.yaml.
//
//go:embed openapi.yaml
var OpenAPI []byte
