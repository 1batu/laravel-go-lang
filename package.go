// Package lang provides localization for Laravel for Go applications: JSON and
// grouped translation files, Laravel-compatible pluralization, context-based
// locale propagation, template helpers, and translated validation messages.
//
// Install the package in laravel.Options.Packages with [New], then translate
// strings from any request or application context with [Get] and [Choice]
// (like Laravel's __() and trans_choice() helpers).
package lang

import (
	"context"
	"html/template"

	laravel "go.laravel.com"
)

// Lang is the localization package installed in laravel.Options.Packages.
type Lang struct {
	opts       Options
	cfg        Config
	translator *Translator
}

// New returns a [Lang] package configured with options.
func New(options Options) *Lang {
	return &Lang{opts: options}
}

// From returns the [Lang] package installed on ctx's application.
func From(ctx context.Context) *Lang {
	return laravel.ServicesOf[*Lang](ctx)
}

// Translator returns the package's loaded [*Translator].
func (l *Lang) Translator() *Translator {
	return l.translator
}

// Register loads the locale configuration, embedded translations, and
// application translation files, then registers the locale middleware, view
// functions, and console commands on app. Any error reading or parsing
// translation files aborts application startup.
func (l *Lang) Register(app *laravel.Registrar) error {
	l.cfg = loadConfig(l.opts, app.Env())

	embedded, err := embeddedTranslations()
	if err != nil {
		return err
	}

	translator, err := NewTranslator(l.cfg.Fallback, embedded, l.opts.Files)
	if err != nil {
		return err
	}
	l.translator = translator

	app.Services(l)

	app.Middleware(func(m *laravel.Middleware) {
		m.Web.Append(Middleware{})
	})

	app.ViewFuncs(func(ctx context.Context) template.FuncMap {
		return template.FuncMap{
			"__": func(key string, replace ...any) string {
				return Get(ctx, key, replace...)
			},
			"trans_choice": func(key string, count int, replace ...any) string {
				return Choice(ctx, key, count, replace...)
			},
		}
	})

	l.registerCommands(app)

	return nil
}
