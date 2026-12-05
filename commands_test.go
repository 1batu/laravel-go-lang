package lang_test

import (
	"os"
	"path/filepath"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/laraveltest"

	"github.com/1batu/laravel-go-lang"
)

func TestLangPublishCommand(t *testing.T) {
	base := t.TempDir()
	cfg := laraveltest.Config()
	cfg.App.BasePath = base

	client := laraveltest.New(t, laravel.Options{
		Config:   cfg,
		Packages: []laravel.Package{lang.New(lang.Options{})},
	})

	target := filepath.Join(base, "lang", "tr", "validation.json")

	t.Run("publishes requested locale into lang directory", func(t *testing.T) {
		client.Command("lang:publish tr").
			AssertSuccessful().
			AssertErrorOutputContains("lang/tr/validation.json")

		data, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("expected %s to exist: %v", target, err)
		}
		if len(data) == 0 {
			t.Fatalf("published %s is empty", target)
		}
	})

	t.Run("does not overwrite existing published file on second run", func(t *testing.T) {
		custom := []byte(`{"required": "custom"}`)
		if err := os.WriteFile(target, custom, 0o644); err != nil {
			t.Fatalf("write custom file: %v", err)
		}

		client.Command("lang:publish tr").
			AssertSuccessful().
			AssertErrorOutputContains("already exists")

		got, err := os.ReadFile(target)
		if err != nil {
			t.Fatalf("read %s: %v", target, err)
		}
		if string(got) != string(custom) {
			t.Errorf("existing file was overwritten: got %q, want %q", got, custom)
		}
	})

	t.Run("fails for unknown locale", func(t *testing.T) {
		client.Command("lang:publish xx_unknown").
			AssertFailed()
	})

	t.Run("fails with usage error when no locale is given", func(t *testing.T) {
		client.Command("lang:publish").
			AssertFailed()
	})

	t.Run("help prints the command description", func(t *testing.T) {
		client.Command("help lang:publish").
			AssertSuccessful().
			AssertOutputContains("Publish embedded translation files to the application's lang directory")
	})
}
