package lang

import "context"

type localeKey struct{}

// WithLocale returns a derived context carrying locale as the active locale
// for [Locale], [Get], and [Choice], matching Laravel's App::setLocale within
// a single request or operation.
func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeKey{}, locale)
}

// Locale returns the active locale stored on ctx via [WithLocale], or the
// application's configured default locale when none is set, matching Laravel's
// App::getLocale.
func Locale(ctx context.Context) string {
	if locale, ok := ctx.Value(localeKey{}).(string); ok && locale != "" {
		return locale
	}

	return From(ctx).cfg.Locale
}

// Get translates key using the active locale on ctx, applying optional
// key/value placeholder pairs, like Laravel's __() helper. Because
// [*go.laravel.com/web.Request] implements [context.Context], handlers may pass
// r directly as ctx.
func Get(ctx context.Context, key string, replace ...any) string {
	return From(ctx).translator.Get(Locale(ctx), key, replace...)
}

// Choice selects and translates a pluralized line for key and count using the
// active locale on ctx, applying optional key/value placeholder pairs, like
// Laravel's trans_choice() helper. Because [*go.laravel.com/web.Request]
// implements [context.Context], handlers may pass r directly as ctx.
func Choice(ctx context.Context, key string, count int, replace ...any) string {
	return From(ctx).translator.Choice(Locale(ctx), key, count, replace...)
}
