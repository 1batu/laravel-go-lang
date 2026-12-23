// Package lang provides ready-made translations of Laravel for Go framework
// messages derived from Laravel-Lang.
package lang

import (
	"io/fs"

	laravel "go.laravel.com"
)

// Lang registers the embedded framework translations on a Laravel for Go app.
type Lang struct{}

// New returns a Lang package ready to pass to laravel.Options.Packages.
func New() Lang {
	return Lang{}
}

// Register attaches the embedded translation files to app.
func (Lang) Register(app *laravel.Registrar) error {
	files, err := fs.Sub(translationsFS, "translations")
	if err != nil {
		return err
	}
	app.Translations(files)

	return nil
}
