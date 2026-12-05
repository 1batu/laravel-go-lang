package lang_test

import (
	"context"
	"io"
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

func TestValidationKindKeysWrappersAndImplicit(t *testing.T) {
	client := newApp(t, lang.Options{}, laraveltest.Env(map[string]string{
		"APP_LOCALE": "tr",
	}))
	ctx := client.Context()

	t.Run("min messages follow numeric, array, file, and string kinds", func(t *testing.T) {
		type form struct {
			Count      int        `json:"count"`
			Tags       []string   `json:"tags"`
			Attachment uploadFile `json:"attachment"`
			Note       string     `json:"note"`
		}
		f := form{
			Count:      1,
			Tags:       []string{"one"},
			Attachment: uploadFile{size: 100},
			Note:       "ab",
		}

		errs, err := validation.Validate(ctx, &f,
			lang.Field(&f.Count, rule.Min(5)),
			lang.Field(&f.Tags, rule.Min(3)),
			lang.Field(&f.Attachment, rule.Min(1)),
			lang.Field(&f.Note, rule.Min(5)),
		)
		if err != nil {
			t.Fatalf("Validate failed: %v", err)
		}

		assertMessage := func(field, want string) {
			t.Helper()
			if msgs := errs.Messages(field); len(msgs) != 1 || msgs[0] != want {
				t.Errorf("%s = %q, want [%q]", field, msgs, want)
			}
		}
		assertMessage("count", "Count en az 5 olmalıdır.")
		assertMessage("tags", "Tags en az 3 öge içermelidir.")
		assertMessage("attachment", "Attachment en az 1 kilobayt olmalıdır.")
		assertMessage("note", "Note en az 5 karakter olmalıdır.")
	})

	t.Run("joined password failures are each translated", func(t *testing.T) {
		type form struct {
			Password string `json:"password"`
		}
		f := form{Password: "abc"}
		errs, err := validation.Validate(ctx, &f,
			lang.Field(&f.Password, rule.Password.Min(8).Letters().Numbers()),
		)
		if err != nil {
			t.Fatalf("Validate failed: %v", err)
		}

		msgs := errs.Messages("password")
		if len(msgs) != 2 {
			t.Fatalf("password messages = %q, want 2 translated failures", msgs)
		}
		if !strings.Contains(msgs[0], "en az 8 karakter") || !strings.Contains(msgs[1], "en az bir sayı") {
			t.Errorf("password messages = %q, want Turkish min and number failures", msgs)
		}
	})

	t.Run("conditional group Validate panics outside validation.For", func(t *testing.T) {
		type form struct {
			Name string `json:"name"`
		}
		f := form{}
		_, rules, _, _ := lang.Field(&f.Name, rule.When(true, rule.Required)).FieldSpec()
		if len(rules) != 1 {
			t.Fatalf("wrapped rules = %d, want 1", len(rules))
		}

		defer func() {
			recovered := recover()
			if recovered == nil {
				t.Fatal("expected conditional rule group Validate to panic")
			}
			msg, ok := recovered.(string)
			if !ok || !strings.Contains(msg, "conditional rule group must be used inside validation.For") {
				t.Errorf("panic = %v, want the conditional rule group panic", recovered)
			}
		}()
		_ = rules[0].Validate(ctx, validation.Field{Path: "name"})
	})

	t.Run("rules without Implicit are skipped when the field is blank", func(t *testing.T) {
		type form struct {
			Blank  string `json:"blank"`
			Filled string `json:"filled"`
		}
		f := form{Filled: "dolu"}
		check := rule.Func(func(context.Context, validation.Field) error {
			return &validation.Failure{Rule: "required"}
		})

		errs, err := validation.Validate(ctx, &f,
			lang.Field(&f.Blank, check),
			lang.Field(&f.Filled, check),
		)
		if err != nil {
			t.Fatalf("Validate failed: %v", err)
		}
		if msgs := errs.Messages("blank"); len(msgs) != 0 {
			t.Errorf("blank messages = %q, want none (rule is not implicit)", msgs)
		}
		if msgs := errs.Messages("filled"); len(msgs) != 1 || msgs[0] != "Filled mutlaka gereklidir." {
			t.Errorf("filled = %q, want translated required message", msgs)
		}
	})
}

// uploadFile is a concrete uploaded file so size rules measure it in kilobytes.
type uploadFile struct {
	size int64
}

func (uploadFile) Name() string                 { return "notes.txt" }
func (f uploadFile) Size() int64                { return f.size }
func (uploadFile) ContentType() string          { return "text/plain" }
func (uploadFile) Extension() string            { return "txt" }
func (uploadFile) Open() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("")), nil }

func TestValidationAttributeNames(t *testing.T) {
	client := newApp(t, lang.Options{
		Locale: "tr",
		Files: fstest.MapFS{
			"tr/validation.json": {Data: []byte(`{"attributes": {"email": "e-posta adresi", "first_name": "isim", "tags.*": "etiket"}}`)},
		},
	})
	ctx := client.Context()

	type form struct {
		Email     string   `json:"email"`
		FirstName string   `json:"first_name"`
		Nickname  string   `json:"nickname"`
		Labeled   string   `json:"labeled"`
		Custom    string   `json:"custom"`
		Tags      []string `json:"tags"`
	}
	f := form{Tags: []string{"ok", ""}}
	errs, err := validation.Validate(ctx, &f,
		lang.Field(&f.Email, rule.Required),
		lang.Field(&f.FirstName, rule.Required),
		lang.Field(&f.Nickname, rule.Required),
		lang.Field(&f.Labeled, rule.Required).Label("takma ad"),
		lang.Field(&f.Custom, rule.Required.Message(":Attribute boş olamaz.")),
		lang.Field(&f.Tags, rule.Each(rule.Required)),
	)
	if err != nil {
		t.Fatalf("Validate failed: %v", err)
	}

	for path, want := range map[string]string{
		"email":      "E-posta adresi mutlaka gereklidir.",
		"first_name": "İsim mutlaka gereklidir.",
		"nickname":   "Nickname mutlaka gereklidir.",
		"labeled":    "Takma ad mutlaka gereklidir.",
		"tags.1":     "Etiket mutlaka gereklidir.",
	} {
		if got := errs.Messages(path); len(got) != 1 || got[0] != want {
			t.Errorf("%s = %q, want [%q]", path, got, want)
		}
	}
	if got := errs.Messages("custom"); len(got) != 1 || got[0] != "Custom boş olamaz." {
		t.Errorf("custom = %q, want [\"Custom boş olamaz.\"]", got)
	}
}
