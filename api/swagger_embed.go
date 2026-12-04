package api

import _ "embed"

// SwaggerYAML es la copia literal del contrato congelado.
//
//go:embed swagger.yaml
var SwaggerYAML []byte
