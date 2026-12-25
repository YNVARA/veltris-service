package userpermissionadditional

import _ "embed"

//go:embed openapi.json
var openAPISpec []byte

// OpenAPISpec returns the module's OpenAPI 3.1 specification.
func OpenAPISpec() []byte {
	return openAPISpec
}
