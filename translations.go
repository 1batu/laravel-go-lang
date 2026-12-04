package lang

import (
	"embed"
	"io/fs"
)

//go:generate go run ./internal/gen

//go:embed translations
var translationsFS embed.FS

func embeddedTranslations() (fs.FS, error) {
	return fs.Sub(translationsFS, "translations")
}
