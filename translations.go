package lang

import "embed"

//go:generate go run ./internal/gen

//go:embed translations
var translationsFS embed.FS
