package voice

import _ "embed"

//go:embed openapi.yaml
var openAPISpec []byte

func OpenAPISpec() []byte { return openAPISpec }
