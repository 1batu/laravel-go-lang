package lang_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"go.laravel.com/laraveltest"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"github.com/1batu/laravel-go-lang"
)

func TestValidationFieldAndMessages(t *testing.T) {
	client := newApp(t, lang.Options{}, laraveltest.Env(map[string]string{
		"APP_LOCALE": "tr",
	}))
	ctx := client.Context()

	t.Run("Messages returns localized template and false for unknown key", func(t *testing.T) {
		msgs := lang.Messages()
		tmpl, ok := msgs.Message(ctx, "required")
		if !ok || tmpl == "" {
			t.Fatalf("Messages().Message(tr, required) = (%q, %v), want non-empty template", tmpl, ok)
		}
		if strings.Contains(tmpl, "The :attribute field is required.") {
			t.Errorf("expected Turkish template, got English %q", tmpl)
		}

		if got, ok := msgs.Message(ctx, "no_such_rule_key"); ok || got != "" {
			t.Errorf("unknown key = (%q, %v), want (\"\", false)", got, ok)
		}
	})

	t.Run("Required, Min.string, custom Message, When, Each, Same, and Bail", func(t *testing.T) {
		type form struct {
			Name     string   `json:"name"`
			Bio      string   `json:"bio"`
			Custom   string   `json:"custom"`
			Cond     string   `json:"cond"`
			Emails   []string `json:"emails"`
			Password string   `json:"password"`
			Confirm  string   `json:"confirm"`
			Bailed   string   `json:"bailed"`
		}

		f := form{
			Name:     "",
			Bio:      "ab",
			Custom:   "",
			Cond:     "",
			Emails:   []string{"good@example.com", "not-an-email"},
			Password: "secret",
			Confirm:  "other",
			Bailed:   "ab",
		}

		errs, err := validation.Validate(ctx, &f,
			lang.Field(&f.Name, rule.Required),
			lang.Field(&f.Bio, rule.Min(3)),
			lang.Field(&f.Custom, rule.Required.Message("özel")),
			lang.Field(&f.Cond, rule.When(true, rule.Required)),
			lang.Field(&f.Emails, rule.Each(rule.Email)),
			lang.Field(&f.Confirm, rule.Same(&f.Password)),
			lang.Field(&f.Bailed, rule.Bail, rule.Min(5), rule.Email),
		)
		if err != nil {
			t.Fatalf("Validate failed: %v", err)
		}

		assertTranslated := func(field, englishSubstr string) {
			t.Helper()
			msgs := errs.Messages(field)
			if len(msgs) == 0 {
				t.Errorf("%s: expected validation error, got none", field)
				return
			}
			if strings.Contains(msgs[0], englishSubstr) {
				t.Errorf("%s: expected Turkish message, got English %q", field, msgs[0])
			}
		}

		// Implicit preserved: empty Name triggers Required.
		assertTranslated("name", "is required")
		// min.string translated with :min=3.
		assertTranslated("bio", "must be at least")
		if msgs := errs.Messages("bio"); len(msgs) == 0 || !strings.Contains(msgs[0], "3") {
			t.Errorf("bio message = %q, want it to contain 3", msgs)
		}
		// Custom .Message preserved.
		if msgs := errs.Messages("custom"); len(msgs) != 1 || msgs[0] != "özel" {
			t.Errorf("custom = %q, want [\"özel\"]", msgs)
		}
		// rule.When(true, rule.Required) translated.
		assertTranslated("cond", "is required")
		// rule.Each(rule.Email) translated.
		assertTranslated("emails.1", "valid email")
		// rule.Same(&f.Password) resolves sibling without panic and translates.
		assertTranslated("confirm", "must match")
		// rule.Bail stops after first failing rule (Min(5)), so Email does not run.
		if msgs := errs.Messages("bailed"); len(msgs) != 1 {
			t.Errorf("bailed messages = %q, want exactly 1 error due to rule.Bail", msgs)
		}
	})

	t.Run("German locale uses embedded German validation messages", func(t *testing.T) {
		type form struct {
			Email string `json:"email"`
		}
		f := form{}
		deCtx := lang.WithLocale(ctx, "de")
		errs, err := validation.Validate(deCtx, &f, lang.Field(&f.Email, rule.Required))
		if err != nil {
			t.Fatalf("Validate(de) failed: %v", err)
		}
		msgs := errs.Messages("email")
		if len(msgs) != 1 {
			t.Fatalf("de email messages = %q, want 1 message", msgs)
		}
		trErrs, _ := validation.Validate(ctx, &f, lang.Field(&f.Email, rule.Required))
		if strings.Contains(msgs[0], "is required") || msgs[0] == trErrs.Messages("email")[0] {
			t.Errorf("de message = %q, want German translation distinct from English/Turkish", msgs[0])
		}
	})
}

func TestEmbeddedTranslationsAndAppOverride(t *testing.T) {
	client := newApp(t, lang.Options{
		Locale: "tr",
		Files: fstest.MapFS{
			"tr/validation.json": {Data: []byte(`{"required": "ÖZEL :attribute zorunlu."}`)},
		},
	})
	ctx := client.Context()

	locales := lang.From(ctx).Translator().Locales()
	if len(locales) < 129 {
		t.Errorf("loaded %d embedded locales, want at least 129", len(locales))
	}

	type form struct {
		Email string `json:"email"`
	}
	f := form{}
	errs, err := validation.Validate(ctx, &f, lang.Field(&f.Email, rule.Required))
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}
	if msgs := errs.Messages("email"); len(msgs) != 1 || msgs[0] != "ÖZEL email zorunlu." {
		t.Errorf("overridden tr/validation.json = %q, want [\"ÖZEL email zorunlu.\"]", msgs)
	}
}
