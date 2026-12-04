package lang_test

import (
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/1batu/laravel-go-lang"
)

// newApp builds a fresh test application with the lang package installed.
func newApp(t testing.TB, opts lang.Options, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	return laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{lang.New(opts)},
	}, with...)
}
