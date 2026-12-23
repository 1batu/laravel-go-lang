package main

import (
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/lang"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	translations "github.com/1batu/laravel-go-lang"
)

func main() {
	laravel.Run(laravel.Options{
		Configure: func(cfg *config.Config, _ *config.Env) {
			// Generate an ephemeral key when no .env is present.
			if cfg.App.Key == "" {
				cfg.App.Key = crypt.GenerateKey(crypt.AES256CBC)
			}
		},
		Packages: []laravel.Package{translations.New()},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/", func(r *web.Request) *web.Response {
					ctx := lang.WithLocale(r, r.URL.Query().Get("locale"))
					msg := lang.Get(ctx, "The :attribute field is required.", "attribute", "email")

					return web.Text(fmt.Sprintf("[%s] %s", lang.Locale(ctx), msg))
				})
			},
		},
	})
}
