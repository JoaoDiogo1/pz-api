// Package api guarda a especificação OpenAPI da pz-api (o "cardápio" das
// rotas), embutida no binário. Fica na pasta api/ da raiz, convenção comum em
// projetos Go para contratos de API.
package api

import _ "embed"

// Especificacao é o conteúdo do openapi.yaml, servido em GET /openapi.yaml.
//
//go:embed openapi.yaml
var Especificacao []byte
