package lang

import (
	"cmp"
	"io/fs"

	"go.laravel.com/config"
)

// Options configures the [Lang] package passed to [New]. Every field is
// optional.
type Options struct {
	// Locale sets the default locale, such as "en" or "tr". When empty, it is
	// read from APP_LOCALE, defaulting to "en" (matching Laravel's app.locale).
	Locale string
	// Fallback sets the fallback locale used when a translation key is missing
	// in the active locale. When empty, it is read from APP_FALLBACK_LOCALE,
	// defaulting to "en" (matching Laravel's app.fallback_locale).
	Fallback string
	// Files supplies the application's translation files, such as
	// os.DirFS("lang") or an embed.FS. Root-level <locale>.json files hold flat
	// JSON translations, and <locale>/<group>.json files hold nested group
	// translations flattened with dots.
	Files fs.FS
}

// Config holds the resolved locale settings for the [Lang] package.
type Config struct {
	// Locale is the default locale used when no locale is attached to the
	// request context.
	Locale string
	// Fallback is the locale consulted when a key is missing in the active
	// locale.
	Fallback string
}

func loadConfig(opts Options, env *config.Env) Config {
	return Config{
		Locale:   cmp.Or(opts.Locale, env.String("APP_LOCALE", "en")),
		Fallback: cmp.Or(opts.Fallback, env.String("APP_FALLBACK_LOCALE", "en")),
	}
}
