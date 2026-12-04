package lang_test

import (
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/1batu/laravel-go-lang"
)

func TestTranslatorLoadAndErrors(t *testing.T) {
	fsys := fstest.MapFS{
		"tr.json": {Data: []byte(`{"Welcome": "Hoş geldiniz"}`)},
		"tr/validation.json": {Data: []byte(`{
			"required": ":attribute alanı zorunludur.",
			"min": {
				"string": ":attribute en az :min karakter olmalı."
			}
		}`)},
		"en.json": {Data: []byte(`{"Welcome": "Welcome"}`)},
	}

	tr, err := lang.NewTranslator("en", fsys)
	if err != nil {
		t.Fatalf("NewTranslator failed: %v", err)
	}

	if got := tr.Get("tr", "Welcome"); got != "Hoş geldiniz" {
		t.Errorf("Get(tr, Welcome) = %q, want %q", got, "Hoş geldiniz")
	}
	if got := tr.Get("tr", "validation.min.string", "attribute", "parola", "min", 8); got != "parola en az 8 karakter olmalı." {
		t.Errorf("Get(tr, validation.min.string) = %q", got)
	}
	if !tr.Has("tr", "validation.min.string") {
		t.Error("Has(tr, validation.min.string) = false, want true")
	}
	if tr.Has("en", "validation.min.string") {
		t.Error("Has(en, validation.min.string) = true, want false")
	}
	if got := tr.Locales(); !slices.Equal(got, []string{"en", "tr"}) {
		t.Errorf("Locales() = %v, want [en tr]", got)
	}

	t.Run("malformed JSON returns error", func(t *testing.T) {
		_, err := lang.NewTranslator("en", fstest.MapFS{
			"tr.json": {Data: []byte(`{"Welcome": `)},
		})
		if err == nil {
			t.Fatal("expected error for malformed JSON, got nil")
		}
	})

	t.Run("invalid value type in root JSON returns error", func(t *testing.T) {
		_, err := lang.NewTranslator("en", fstest.MapFS{
			"tr.json": {Data: []byte(`{"count": 42}`)},
		})
		if err == nil {
			t.Fatal("expected error for numeric value in root JSON, got nil")
		}
	})

	t.Run("invalid value type in group JSON returns error", func(t *testing.T) {
		_, err := lang.NewTranslator("en", fstest.MapFS{
			"tr/validation.json": {Data: []byte(`{"min": ["a", "b"]}`)},
		})
		if err == nil {
			t.Fatal("expected error for array value in group JSON, got nil")
		}
	})
}

func TestTranslatorGetFallbackAndOverride(t *testing.T) {
	base := fstest.MapFS{
		"en.json": {Data: []byte(`{"Hello": "Hello :name", "OnlyEn": "English only"}`)},
		"tr.json": {Data: []byte(`{"Hello": "Merhaba :name"}`)},
	}
	override := fstest.MapFS{
		"tr.json": {Data: []byte(`{"Hello": "Selam :name"}`)},
	}

	tr, err := lang.NewTranslator("en", base, override)
	if err != nil {
		t.Fatalf("NewTranslator failed: %v", err)
	}

	if got := tr.Get("tr", "Hello", "name", "Batuhan"); got != "Selam Batuhan" {
		t.Errorf("overridden key = %q, want %q", got, "Selam Batuhan")
	}
	if got := tr.Get("tr", "OnlyEn"); got != "English only" {
		t.Errorf("fallback key = %q, want %q", got, "English only")
	}
	if tr.Has("tr", "OnlyEn") {
		t.Error("Has(tr, OnlyEn) = true, want false (Has must not check fallback)")
	}
	if got := tr.Get("tr", "Missing :name", "name", "Batuhan"); got != "Missing Batuhan" {
		t.Errorf("missing key = %q, want %q", got, "Missing Batuhan")
	}
}

func TestTranslatorReplacements(t *testing.T) {
	tr, err := lang.NewTranslator("en", fstest.MapFS{
		"en.json": {Data: []byte(`{
			"case": ":name / :Name / :NAME",
			"prefix": ":name and :names",
			"rescan": ":a and :b"
		}`)},
		"tr.json": {Data: []byte(`{
			"case": ":name / :Name / :NAME"
		}`)},
	})
	if err != nil {
		t.Fatalf("NewTranslator failed: %v", err)
	}

	if got := tr.Get("en", "case", "name", "istanbul"); got != "istanbul / Istanbul / ISTANBUL" {
		t.Errorf("en case = %q, want %q", got, "istanbul / Istanbul / ISTANBUL")
	}
	if got := tr.Get("tr", "case", "name", "istanbul"); got != "istanbul / İstanbul / İSTANBUL" {
		t.Errorf("tr case = %q, want %q", got, "istanbul / İstanbul / İSTANBUL")
	}
	if got := tr.Get("en", "prefix", "name", "one", "names", "many"); got != "one and many" {
		t.Errorf("prefix collision = %q, want %q", got, "one and many")
	}
	if got := tr.Get("en", "rescan", "a", ":b", "b", "WRONG"); got != ":b and WRONG" {
		t.Errorf("rescan = %q, want %q", got, ":b and WRONG")
	}

	t.Run("odd replace count panics", func(t *testing.T) {
		defer func() {
			if recover() == nil {
				t.Fatal("Get with odd replace count did not panic")
			}
		}()
		//lint:ignore SA5012 the test checks that an odd number of replacements panics
		_ = tr.Get("en", "case", "name")
	})
}

func TestTranslatorChoice(t *testing.T) {
	tr, err := lang.NewTranslator("en", fstest.MapFS{
		"en.json": {Data: []byte(`{
			"apples": "apple|apples",
			"fallback_apples": ":count apple|:count apples",
			"range": "[*,5] Few (:count)|[6,*] Many (:count)"
		}`)},
		"tr.json": {Data: []byte(`{
			"items": "{0} Hiç|{1} Bir|[2,*] :count tane",
			"elma": "elma|elmalar"
		}`)},
		"fr.json": {Data: []byte(`{
			"pomme": "pomme|pommes"
		}`)},
		"ru.json": {Data: []byte(`{
			"apple": ":count яблоко|:count яблока|:count яблок"
		}`)},
	})
	if err != nil {
		t.Fatalf("NewTranslator failed: %v", err)
	}

	cases := []struct {
		locale string
		key    string
		count  int
		want   string
	}{
		{"tr", "items", 0, "Hiç"},
		{"tr", "items", 1, "Bir"},
		{"tr", "items", 2, "2 tane"},
		{"tr", "items", 10, "10 tane"},

		{"en", "range", -3, "Few (-3)"},
		{"en", "range", 0, "Few (0)"},
		{"en", "range", 5, "Few (5)"},
		{"en", "range", 6, "Many (6)"},

		{"en", "apples", 1, "apple"},
		{"en", "apples", 2, "apples"},
		{"en", "apples", 0, "apples"},

		{"tr", "elma", 1, "elma"},
		{"tr", "elma", 5, "elma"},

		{"fr", "pomme", 0, "pomme"},
		{"fr", "pomme", 1, "pomme"},
		{"fr", "pomme", 2, "pommes"},

		{"ru", "apple", 1, "1 яблоко"},
		{"ru", "apple", 2, "2 яблока"},
		{"ru", "apple", 5, "5 яблок"},
		{"ru", "apple", 11, "11 яблок"},
		{"ru", "apple", 21, "21 яблоко"},
		{"ru", "apple", 22, "22 яблока"},

		// Line comes from "en" fallback, so English plural rules apply even when requested in "tr".
		{"tr", "fallback_apples", 1, "1 apple"},
		{"tr", "fallback_apples", 5, "5 apples"},
	}

	for _, tc := range cases {
		if got := tr.Choice(tc.locale, tc.key, tc.count); got != tc.want {
			t.Errorf("Choice(%q, %q, %d) = %q, want %q", tc.locale, tc.key, tc.count, got, tc.want)
		}
	}
}

func TestContextAPIAndEnvLocale(t *testing.T) {
	files := fstest.MapFS{
		"en.json": {Data: []byte(`{"Hello": "Hello :name", "Apples": ":count apple|:count apples"}`)},
		"tr.json": {Data: []byte(`{"Hello": "Merhaba :name", "Apples": "{0} Elma yok|[1,*] :count elma"}`)},
	}

	client := newApp(t, lang.Options{Files: files}, laraveltest.Env(map[string]string{
		"APP_LOCALE": "tr",
	}))
	ctx := client.Context()

	if got := lang.Locale(ctx); got != "tr" {
		t.Errorf("Locale(ctx) = %q, want %q", got, "tr")
	}
	if got := lang.Get(ctx, "Hello", "name", "Batuhan"); got != "Merhaba Batuhan" {
		t.Errorf("Get(ctx) = %q, want %q", got, "Merhaba Batuhan")
	}
	if got := lang.Choice(ctx, "Apples", 3); got != "3 elma" {
		t.Errorf("Choice(ctx) = %q, want %q", got, "3 elma")
	}

	enCtx := lang.WithLocale(ctx, "en")
	if got := lang.Locale(enCtx); got != "en" {
		t.Errorf("Locale(enCtx) = %q, want %q", got, "en")
	}
	if got := lang.Get(enCtx, "Hello", "name", "Batuhan"); got != "Hello Batuhan" {
		t.Errorf("Get(enCtx) = %q, want %q", got, "Hello Batuhan")
	}
	if got := lang.Choice(enCtx, "Apples", 3); got != "3 apples" {
		t.Errorf("Choice(enCtx) = %q, want %q", got, "3 apples")
	}
}

func TestRegisterFailsOnMalformedTranslationFile(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Packages: []laravel.Package{
			lang.New(lang.Options{
				Files: fstest.MapFS{
					"tr.json": {Data: []byte(`{invalid json}`)},
				},
			}),
		},
	})
	if err == nil {
		t.Fatal("laravel.New succeeded with malformed translation file, want error")
	}
	if !strings.Contains(err.Error(), "tr.json") {
		t.Errorf("error = %q, want it to mention tr.json", err.Error())
	}
}
