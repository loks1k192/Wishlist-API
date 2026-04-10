// Package apidocs embeds the OpenAPI specification as a byte slice.
package apidocs

import _ "embed"

//go:embed openapi.yaml
var openapi []byte

// OpenAPI returns the raw bytes of the OpenAPI YAML spec.
func OpenAPI() []byte { return openapi }
