package lang_test

import (
	"strings"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/lang"
	"go.laravel.com/laraveltest"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	translations "github.com/1batu/laravel-go-lang"
)

// newApp starts a test application with the translations package installed.
func newApp(t testing.TB, opts laravel.Options, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	opts.Packages = append([]laravel.Package{translations.New()}, opts.Packages...)

	return laraveltest.New(t, opts, with...)
}

func TestAppStartsWithPackage(t *testing.T) {
	client := newApp(t, laravel.Options{})
	if client.Context() == nil {
		t.Fatal("expected non-nil application context")
	}
}

func TestWithLocaleTranslatesValidation(t *testing.T) {
	client := newApp(t, laravel.Options{})
	trCtx := lang.WithLocale(client.Context(), "tr")
	enCtx := lang.WithLocale(client.Context(), "en")

	type form struct {
		Email string `json:"email"`
	}
	var f form

	trErrs, err := validation.Validate(trCtx, &f, rule.Field(&f.Email, rule.Required))
	if err != nil {
		t.Fatalf("Validate(tr) failed: %v", err)
	}
	enErrs, err := validation.Validate(enCtx, &f, rule.Field(&f.Email, rule.Required))
	if err != nil {
		t.Fatalf("Validate(en) failed: %v", err)
	}

	msgs := trErrs.Messages("email")
	if len(msgs) != 1 {
		t.Fatalf("email messages = %q, want 1 message", msgs)
	}
	if strings.Contains(msgs[0], "is required") || msgs[0] == enErrs.Messages("email")[0] {
		t.Errorf("email message = %q, want Turkish translation", msgs[0])
	}
	if !strings.Contains(strings.ToLower(msgs[0]), "email") {
		t.Errorf("email message = %q, want field name substituted", msgs[0])
	}
}

func TestAppTranslationsOverrideAndFallbackToPackage(t *testing.T) {
	client := newApp(t, laravel.Options{
		Translations: fstest.MapFS{
			"tr.json": {Data: []byte(`{
				"The :attribute field is required.": "ÖZEL :attribute zorunlu.",
				"The :attribute field must be a valid email address.": ""
			}`)},
		},
	}, laraveltest.Env(map[string]string{
		"APP_LOCALE": "tr",
	}))
	ctx := client.Context()

	type form struct {
		Name  string `json:"name"`
		Email string `json:"email"`
	}
	f := form{Email: "not-an-email"}

	errs, err := validation.Validate(ctx, &f,
		rule.Field(&f.Name, rule.Required),
		rule.Field(&f.Email, rule.Email),
	)
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}

	if msgs := errs.Messages("name"); len(msgs) != 1 || msgs[0] != "ÖZEL name zorunlu." {
		t.Errorf("name = %q, want [\"ÖZEL name zorunlu.\"]", msgs)
	}

	emailMsgs := errs.Messages("email")
	if len(emailMsgs) != 1 {
		t.Fatalf("email = %q, want 1 message", emailMsgs)
	}
	if strings.Contains(emailMsgs[0], "valid email address") {
		t.Errorf("email = %q, want package Turkish translation when app entry is empty", emailMsgs[0])
	}
}

func TestEnglishLocaleIgnoresFallbackLocale(t *testing.T) {
	client := newApp(t, laravel.Options{}, laraveltest.Env(map[string]string{
		"APP_LOCALE":          "en",
		"APP_FALLBACK_LOCALE": "tr",
	}))
	ctx := client.Context()

	type form struct {
		Email string `json:"email"`
	}
	var f form

	errs, err := validation.Validate(ctx, &f, rule.Field(&f.Email, rule.Required))
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}

	if msgs := errs.Messages("email"); len(msgs) != 1 || msgs[0] != "The email field is required." {
		t.Errorf("email = %q, want [\"The email field is required.\"]", msgs)
	}
}

// Verifies Traditional Chinese regional locales keep their own files alongside Turkish.
func TestAppLocaleTranslatesPasswordMessage(t *testing.T) {
	const key = "The provided password is incorrect."

	tests := []struct {
		locale string
		want   string
	}{
		{locale: "zh_TW", want: "密碼錯誤"},
		{locale: "zh_HK", want: "密碼錯誤。"},
		{locale: "tr", want: "Parola geçersiz."},
	}

	for _, tc := range tests {
		t.Run(tc.locale, func(t *testing.T) {
			client := newApp(t, laravel.Options{}, laraveltest.Env(map[string]string{
				"APP_LOCALE": tc.locale,
			}))
			got := lang.Get(client.Context(), key)
			if got != tc.want {
				t.Errorf("lang.Get(%q) for %s = %q, want %q", key, tc.locale, got, tc.want)
			}
		})
	}
}
