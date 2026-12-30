# Laravel for Go Lang

> **Note:** This is a community-maintained package and is not an official Laravel project.

Ready-made translations of [Laravel for Go](https://go.laravel.com) framework messages in 129 locales, derived from [Laravel-Lang](https://github.com/Laravel-Lang/lang).

## Requirements

- Go 1.27+
- `go.laravel.com` v0.7

## Installation

Install the package with `go get`:

```bash
go get github.com/1batu/laravel-go-lang
```

Register it in your application's `bootstrap/app.go` using the `translations` import alias so it does not collide with `go.laravel.com/lang`:

```go
package bootstrap

import (
	laravel "go.laravel.com"

	translations "github.com/1batu/laravel-go-lang"
)

func Options() laravel.Options {
	return laravel.Options{
		Packages: []laravel.Package{
			translations.New(),
		},
	}
}
```

For configuring locales, choosing a request locale, and translating your own application strings, see the [Laravel for Go localization documentation](https://github.com/laravel/go-framework/blob/0.x/docs/localization.md).

> **Note:** `r.PreferredLocale()` only counts languages that have a file in your application's own `lang/` directory. Run `laravel lang:publish <locale>` for every locale your application supports.

## Overriding a translation

Run `laravel lang:publish tr` to create or update `lang/tr.json` in your application. The command adds missing framework messages with empty string values.

- An empty value (`""`) falls back to the translation provided by this package.
- A non-empty value in your application's `lang/<locale>.json` overrides this package's translation.

## What is translated

This package translates the framework's validation messages, login and authentication errors, password reset messages, and pagination labels.

Six sentences in the framework's password reset and email verification emails, three authentication messages (`The provided two-factor authentication code was invalid.`, `Too many attempts. Please try again in :seconds seconds.`, and `Your login has expired. Please log in again.`), as well as the `today_or_after`, `today_or_before`, `after_today`, and `before_today` validation rule messages, do not exist in Laravel-Lang and stay in English unless you translate them in your application's `lang/` files.

> **Note:** The framework capitalizes the `:Attribute` placeholder without Turkish casing rules, so a label like `"isim"` becomes `"Isim"`. Write the label already capitalized in `lang/tr.json` to avoid this, for example `"name": "İsim"`.

## Upgrading from v0.2

`go.laravel.com` v0.5.0 includes built-in localization (`go.laravel.com/lang`, `__`, `transChoice`, and `lang:publish`). In v0.3.0, this package dropped its own translation engine and now only registers embedded framework translations.

| v0.2 | v0.3 (`go.laravel.com` v0.5) |
| --- | --- |
| `lang.Get`, `lang.WithLocale`, `lang.Locale` | `go.laravel.com/lang` (`lang.Get`, `lang.WithLocale`, `lang.Locale`) |
| `lang.Choice(ctx, key, n)` | `lang.Choice(ctx, n, singular, plural)` from `go.laravel.com/lang` |
| `trans_choice` template function | `transChoice` template function |
| `lang.Field` | `rule.Field` |
| `lang.Middleware` and `lang.Remember` | Your own middleware (see the [localization guide](https://github.com/laravel/go-framework/blob/0.x/docs/localization.md)) |
| `lang.Options.Files` | `laravel.Options.Translations` |
| Grouped files (`lang/tr/auth.json`) and dotted keys | Flat `lang/tr.json` keyed by English text |
| `a\|b` plural strings | `{"one": "...", "other": "..."}` object |
| `validation.json` `"attributes"` | Put the field label as a key in `lang/tr.json` |

## Regenerating the built-in translations

Maintainers can regenerate `translations/` from `go.laravel.com`'s framework messages and [Laravel-Lang](https://github.com/Laravel-Lang/mona) (requires network access):

```bash
go generate ./...
```

## Testing

```bash
go test ./...
```

## Credits and License

Built-in translations in `translations/` are derived from [Laravel-Lang](https://github.com/Laravel-Lang/lang) (MIT License).

This package is open-sourced software licensed under the MIT License. See [LICENSE.md](LICENSE.md).
