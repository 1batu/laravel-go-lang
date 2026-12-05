package lang_test

import (
	"net/http"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/1batu/laravel-go-lang"
)

func TestMiddlewareAndRemember(t *testing.T) {
	files := fstest.MapFS{
		"en.json": {Data: []byte(`{"Welcome": "Welcome"}`)},
		"tr.json": {Data: []byte(`{"Welcome": "Hoş geldiniz"}`)},
		"de.json": {Data: []byte(`{"Welcome": "Willkommen"}`)},
	}

	var rememberErr error
	var apiRememberErr error

	client := laraveltest.New(t, laravel.Options{
		Packages: []laravel.Package{lang.New(lang.Options{
			Locale: "en",
			Files:  files,
		})},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/welcome", func(r *web.Request) *web.Response {
					return web.Text(lang.Locale(r) + ":" + lang.Get(r, "Welcome"))
				})
				route.Post("/locale/{code}", func(r *web.Request) *web.Response {
					rememberErr = lang.Remember(r, r.PathValue("code"))
					if rememberErr != nil {
						return web.Text(rememberErr.Error()).WithStatus(http.StatusBadRequest)
					}
					return web.NoContent()
				})
			},
			API: func(route *routing.Router, _ *config.Config) {
				route.Post("/locale/{code}", func(r *web.Request) *web.Response {
					apiRememberErr = lang.Remember(r, r.PathValue("code"))
					if apiRememberErr != nil {
						return web.Text(apiRememberErr.Error()).WithStatus(http.StatusBadRequest)
					}
					return web.NoContent()
				})
			},
		},
	})

	t.Run("Accept-Language regional fallback and q ordering", func(t *testing.T) {
		res := client.NewBrowser().
			WithHeader("Accept-Language", "de-DE,de;q=0.9,tr;q=0.8").
			Get("/welcome").
			AssertOK().
			AssertSee("de:Willkommen")
		res.AssertHeaderMissing("Content-Language")

		client.NewBrowser().
			WithHeader("Accept-Language", "tr;q=0.5, de;q=0.9").
			Get("/welcome").
			AssertOK().
			AssertSee("de:Willkommen")

		client.NewBrowser().
			WithHeader("Accept-Language", "tr;q=0.9, de;q=0.5").
			Get("/welcome").
			AssertOK().
			AssertSee("tr:Hoş geldiniz")
	})

	t.Run("broken q values and q=0 are ignored, spaced q is kept", func(t *testing.T) {
		client.NewBrowser().
			WithHeader("Accept-Language", "de;q=bogus, tr;q=0.8").
			Get("/welcome").
			AssertOK().
			AssertSee("tr:Hoş geldiniz")

		client.NewBrowser().
			WithHeader("Accept-Language", "de;q=1.5, tr;q=-0.2, en").
			Get("/welcome").
			AssertOK().
			AssertSee("en:Welcome")

		client.NewBrowser().
			WithHeader("Accept-Language", "de;q=0, tr;q=0.0, en;q=0.2").
			Get("/welcome").
			AssertOK().
			AssertSee("en:Welcome")

		client.NewBrowser().
			WithHeader("Accept-Language", "tr; q=0.4 , de; q = 0.9").
			Get("/welcome").
			AssertOK().
			AssertSee("de:Willkommen")

		client.NewBrowser().
			WithHeader("Accept-Language", "de;charset=utf-8, tr;q=0.4").
			Get("/welcome").
			AssertOK().
			AssertSee("de:Willkommen")
	})

	t.Run("unsupported Accept-Language falls back to default", func(t *testing.T) {
		client.NewBrowser().
			WithHeader("Accept-Language", "xx-YY,zz;q=0.8").
			Get("/welcome").
			AssertOK().
			AssertSee("en:Welcome")
	})

	t.Run("session locale overrides Accept-Language", func(t *testing.T) {
		client.NewBrowser().
			WithSession(map[string]any{"locale": "tr"}).
			WithHeader("Accept-Language", "de").
			Get("/welcome").
			AssertOK().
			AssertSee("tr:Hoş geldiniz")
	})

	t.Run("Remember persists locale in session for subsequent requests", func(t *testing.T) {
		browser := client.NewBrowser()
		browser.Post("/locale/tr", nil).AssertStatus(http.StatusNoContent)
		if rememberErr != nil {
			t.Fatalf("Remember(tr) failed: %v", rememberErr)
		}

		browser.WithHeader("Accept-Language", "de").
			Get("/welcome").
			AssertOK().
			AssertSee("tr:Hoş geldiniz")
	})

	t.Run("Remember rejects unknown locale and stateless routes without session", func(t *testing.T) {
		client.NewBrowser().Post("/locale/xx_unknown", nil).AssertStatus(http.StatusBadRequest)
		if rememberErr == nil {
			t.Fatal("expected error for unknown locale in Remember")
		}

		client.Post("/api/locale/tr", nil).AssertStatus(http.StatusBadRequest)
		if apiRememberErr == nil {
			t.Fatal("expected error for Remember on route without session")
		}
	})
}

func TestViewFuncsRenderTranslations(t *testing.T) {
	files := fstest.MapFS{
		"en.json": {Data: []byte(`{
			"Welcome": "Welcome",
			"Hello :name": "Hello :name",
			"apples": ":count apple|:count apples"
		}`)},
		"tr.json": {Data: []byte(`{
			"Welcome": "Hoş geldiniz",
			"Hello :name": "Merhaba :name",
			"apples": "{0} Elma yok|[1,*] :count elma"
		}`)},
	}
	views := fstest.MapFS{
		"home.html": {Data: []byte(`{{ __ "Welcome" }} | {{ __ "Hello :name" "name" .Name }} | {{ trans_choice "apples" .Count }}`)},
	}

	client := laraveltest.New(t, laravel.Options{
		Views: views,
		Packages: []laravel.Package{lang.New(lang.Options{
			Locale: "en",
			Files:  files,
		})},
		Routes: laravel.Routes{
			Web: func(route *routing.Router, _ *config.Config) {
				route.Get("/home", func(r *web.Request) *web.Response {
					return web.View("home", map[string]any{"Name": "Batuhan", "Count": 3})
				})
			},
		},
	})

	client.NewBrowser().Get("/home").
		AssertOK().
		AssertSee("Welcome | Hello Batuhan | 3 apples")

	client.NewBrowser().
		WithHeader("Accept-Language", "tr").
		Get("/home").
		AssertOK().
		AssertSee("Hoş geldiniz | Merhaba Batuhan | 3 elma")
}
