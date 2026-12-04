package main

import (
	"fmt"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/crypt"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	lang "github.com/1batu/laravel-go-lang"
)

func main() {
	laravel.Run(laravel.Options{
		Configure: func(cfg *config.Config, _ *config.Env) {
			// workbench only: generate an ephemeral key when no .env is present.
			if cfg.App.Key == "" {
				cfg.App.Key = crypt.GenerateKey(crypt.AES256CBC)
			}
		},
		Packages: []laravel.Package{lang.New(lang.Options{})},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/", func(r *web.Request) *web.Response {
					locale := lang.Locale(r)
					msg := lang.Get(r, "validation.required", "attribute", "email")

					return web.Text(fmt.Sprintf("[%s] %s", locale, msg))
				})
			},
		},
	})
}
