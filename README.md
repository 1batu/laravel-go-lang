# Laravel for Go Lang

> **Note:** This is a community-maintained package and is not an official Laravel project.

Localization for [Laravel for Go](https://go.laravel.com): JSON and grouped translation files, Laravel-compatible pluralization, automatic locale detection, template helpers, and built-in validation messages in 129 languages (derived from [Laravel-Lang](https://github.com/Laravel-Lang/lang)).

## Requirements

- Go 1.27+
- `go.laravel.com` v0.2

## Installation

Install the package with `go get`:

```bash
go get github.com/1batu/laravel-go-lang
```

Register it in your application's `bootstrap/app.go`:

```go
package bootstrap

import (
	"embed"
	"io/fs"

	laravel "go.laravel.com"

	lang "github.com/1batu/laravel-go-lang"
)

//go:embed lang
var langFS embed.FS

func Options() laravel.Options {
	files, _ := fs.Sub(langFS, "lang")

	return laravel.Options{
		Packages: []laravel.Package{
			lang.New(lang.Options{
				Files: files,
			}),
		},
	}
}
```

All fields on `lang.Options` are optional:

| Field | Default | Description |
| --- | --- | --- |
| `Locale` | `APP_LOCALE` (fallback `"en"`) | Default locale when no session or `Accept-Language` match is found |
| `Fallback` | `APP_FALLBACK_LOCALE` (fallback `"en"`) | Fallback locale when a key is missing in the active locale |
| `Files` | `nil` | Application translation files (`os.DirFS("lang")` or `embed.FS`) |

Configure the default and fallback locales in `.env` using the same variables as Laravel:

```dotenv
APP_LOCALE=tr
APP_FALLBACK_LOCALE=en
```

## Translation files

Store translation files in a `lang/` directory (embedded with `//go:embed` or loaded via `os.DirFS("lang")`):

- **Flat JSON files** (`lang/<locale>.json`): map source phrases directly to translations.
- **Grouped JSON files** (`lang/<locale>/<group>.json`): nest objects to any depth; keys are flattened with dots and prefixed by the group name.

```text
lang/
├── en.json
├── tr.json
└── tr/
    ├── auth.json
    └── validation.json
```

For example, `lang/tr.json`:

```json
{
  "Welcome": "Hoş geldiniz",
  "Hello :name": "Merhaba :name"
}
```

And `lang/tr/auth.json`:

```json
{
  "failed": "Bu kimlik bilgileri kayıtlarımızla eşleşmiyor.",
  "throttle": {
    "message": "Çok fazla giriş denemesi. Lütfen :seconds saniye sonra tekrar deneyin."
  }
}
```

Grouped keys are addressed with dot notation: `"auth.failed"` and `"auth.throttle.message"`.

The package embeds validation translations for 129 locales and loads them first. Any file you provide in `Options.Files` is loaded afterward and overrides matching keys.

## Retrieving translations

Use `lang.Get` with a request or any application `context.Context` (like Laravel's `__()` helper):

```go
func Show(r *web.Request) *web.Response {
	greeting := lang.Get(r, "Welcome")
	personal := lang.Get(r, "Hello :name", "name", "Batuhan")

	return web.Text(greeting + " — " + personal)
}
```

Pass placeholder replacements as alternating key/value pairs. Each placeholder supports three forms:

- `:name` — the value as given
- `:Name` — the value with its first letter capitalized
- `:NAME` — the value in uppercase

For Turkish and Azerbaijani locales (`tr`, `az`, and their regional variants), value capitalization for `:Name` and `:NAME` uses `unicode.TurkishCase` so `"i"` uppercases to `"İ"` (placeholder names themselves always use standard casing, so `"min"` matches `:Min` and `:MIN`).

If a key is missing in the active locale, `lang.Get` checks the fallback locale. If it is still missing, the key itself is returned with any placeholders replaced.

## Pluralization

Use `lang.Choice` (like Laravel's `trans_choice()` helper) to pick a singular or plural form based on a count:

```json
{
  "apples": "There is one apple|There are many apples",
  "items": "{0} No items|{1} One item|[2,*] :count items"
}
```

```go
lang.Choice(r, "apples", 1) // "There is one apple"
lang.Choice(r, "apples", 5) // "There are many apples"
lang.Choice(r, "items", 0)  // "No items"
lang.Choice(r, "items", 4)  // "4 items"
```

- Segments are separated by `|`.
- Inline conditions support exact matches (`{0}`, `{1}`) and inclusive ranges (`[2,5]`, `{2,5}`, `[2,*]`, `[*,0]`).
- `:count` is populated automatically unless you pass a `"count"` replacement yourself.
- Plural rules match Laravel's `MessageSelector` across all supported locales (for example, `tr` always uses the first form when no inline condition matches). When a line comes from the fallback locale, that locale's plural rule is used.

## Determining the locale

Registering the package automatically appends `lang.Middleware{}` to the `web` middleware group (after `StartSession`). For each request, it resolves the locale in this order:

1. The `"locale"` key in the visitor's session (when the route has a session).
2. The `Accept-Language` header, ordered by `q` value. Regional tags are matched from most specific to least specific (for example, `tr-TR` tries `tr_TR` then `tr`) against the loaded locales.
3. The configured default locale (`Options.Locale` / `APP_LOCALE`).

To persist a user's language choice in their session, call `lang.Remember`:

```go
func SetLocale(r *web.Request) *web.Response {
	if err := lang.Remember(r, r.PathValue("locale")); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
```

To override the locale for a single context (such as a queued job or email), use `lang.WithLocale`:

```go
ctx := lang.WithLocale(ctx, user.Locale)
subject := lang.Get(ctx, "Order shipped")
```

Inspect the active locale at any time with `lang.Locale(ctx)`.

## Templates

The package registers `__` and `trans_choice` template functions automatically in every view:

```html
<h1>{{ __ "Welcome" }}</h1>
<p>{{ __ "Hello :name" "name" .User.Name }}</p>
<p>{{ trans_choice "items" .Count }}</p>
```

## Validation messages

The package ships with translated validation messages for 129 languages. Use `lang.Field` in place of `rule.Field` in your form's `Rules` method:

```go
package users

import (
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	lang "github.com/1batu/laravel-go-lang"
)

type StoreUser struct {
	Email string `json:"email"`
	Tags  []string `json:"tags"`
}

func (f *StoreUser) Rules() validation.Rules {
	return validation.For(f,
		lang.Field(&f.Email, rule.Required, rule.Email),
		lang.Field(&f.Tags, rule.Each(rule.Required, rule.Max(50))),
	)
}
```

`lang.Field` preserves all framework rule behaviors (`Implicit`, `Bail`, `ResolveField`, `rule.When`, and `rule.Each`). Any explicit `.Message(...)` chained onto a rule still takes priority over translated defaults.

### Attribute names

Name your fields in the `attributes` key of a locale's `validation.json`, as in Laravel. A list path may use `*`:

```json
{
	"attributes": {
		"email": "e-posta adresi",
		"tags.*": "etiket"
	}
}
```

With this file, a missing email reads "E-posta adresi mutlaka gereklidir." instead of "Email mutlaka gereklidir.". A label set with `.Label(...)` takes priority over the translation.

## Publishing translations

Copy any embedded locale's translation files into your application's `lang/` directory to customize them:

```bash
laravel lang:publish tr
```

You may pass multiple locales at once (`laravel lang:publish tr de fr`), or run via `go run . lang:publish tr`. Existing files are never overwritten.

## Regenerating the built-in translations

Maintainers can regenerate `translations/` from `go.laravel.com`'s validation messages and [Laravel-Lang](https://github.com/Laravel-Lang/mona) (requires network access):

```bash
go generate ./...
```

## Testing

```bash
go test ./...
```

## Credits and License

Built-in validation translations in `translations/` are derived from [Laravel-Lang](https://github.com/Laravel-Lang/lang) (MIT License).

This package is open-sourced software licensed under the MIT License — see [LICENSE.md](LICENSE.md).
