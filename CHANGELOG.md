# Changelog

All notable changes to this package are documented in this file.

## v0.3.1 - 2026-12-30

### Changed

- Upgrade `go.laravel.com` to `v0.7.0` and regenerate embedded translations from Laravel-Lang.

## v0.3.0 - 2026-12-23

### Changed

- Upgrade `go.laravel.com` to `v0.5.0`.
- Switch embedded translations to flat `translations/<locale>.json` files keyed by English framework messages (including validation, authentication, password reset, and pagination strings).

### Removed

- Remove the standalone translation engine (`Options`, `Config`, `Translator`, `From`, `Get`, `Choice`, `WithLocale`, `Locale`, `Middleware`, `Remember`, `Field`, `Messages`, `ValidationMessages`, template functions, and `lang:publish` command) in favor of `go.laravel.com` v0.5.0 built-in localization. `New()` now takes no arguments and returns `Lang`.

### Fixed

- Fix application startup failure when using `v0.2.2` with `go.laravel.com` `v0.5.0`.

## v0.2.2 - 2026-12-18

### Changed

- Upgrade `go.laravel.com` to `v0.4.0`.

## v0.2.1 - 2026-12-16

### Changed

- Upgrade `go.laravel.com` to `v0.3.0`.

## v0.2.0 - 2026-12-06

### Added

- Translated attribute names in validation messages from the `attributes` key of `validation.json`, with `*` for list items. A `.Label(...)` still takes priority.

## v0.1.0 - 2026-12-04

### Added

- JSON (`lang/<locale>.json`) and nested grouped (`lang/<locale>/<group>.json`) translation loading with multi-source overrides.
- `Translator` core with `Get`, `Choice`, `Has`, `Locales`, placeholder replacements (`:key`, `:Key`, `:KEY`) with `unicode.TurkishCase` for Turkish and Azerbaijani values, and full Laravel `MessageSelector` pluralization rules.
- Context API: `WithLocale`, `Locale`, `Get`, and `Choice`.
- `Middleware` for automatic locale detection (session → `Accept-Language` → default) and `Remember` to persist a locale in the session.
- View template functions `{{ __ }}` and `{{ trans_choice }}`.
- Validation message translation via `lang.Field` (preserving `Implicit`, `Bail`, `ResolveField`, `UnwrapRules`, and `EachRule`) and `lang.Messages()`.
- Embedded validation translations for 129 languages derived from Laravel-Lang, with `go generate ./...` generator and `lang:publish` console command.
