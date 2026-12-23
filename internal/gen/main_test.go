package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestParseMessages(t *testing.T) {
	dir := t.TempDir()

	t.Run("map", func(t *testing.T) {
		src := filepath.Join(dir, "validation.go")
		content := `package messages

var Validation = map[string]string{
	"required":   "The :attribute field is required.",
	"min.string": "The :attribute field must be at least :min characters.",
}
`
		if err := os.WriteFile(src, []byte(content), 0o644); err != nil {
			t.Fatalf("write validation.go: %v", err)
		}

		got, err := parseMessages(src, "Validation")
		if err != nil {
			t.Fatalf("parseMessages failed: %v", err)
		}
		want := []string{
			"The :attribute field is required.",
			"The :attribute field must be at least :min characters.",
		}
		if !slices.Equal(got, want) {
			t.Errorf("parseMessages = %#v, want %#v", got, want)
		}
	})

	t.Run("slice", func(t *testing.T) {
		src := filepath.Join(dir, "messages.go")
		content := `package messages

var Texts = []string{
	"Next",
	"Previous",
}
`
		if err := os.WriteFile(src, []byte(content), 0o644); err != nil {
			t.Fatalf("write messages.go: %v", err)
		}

		got, err := parseMessages(src, "Texts")
		if err != nil {
			t.Fatalf("parseMessages failed: %v", err)
		}
		want := []string{"Next", "Previous"}
		if !slices.Equal(got, want) {
			t.Errorf("parseMessages = %#v, want %#v", got, want)
		}
	})

	t.Run("missing var", func(t *testing.T) {
		src := filepath.Join(dir, "empty.go")
		if err := os.WriteFile(src, []byte("package messages\n"), 0o644); err != nil {
			t.Fatalf("write empty.go: %v", err)
		}
		if _, err := parseMessages(src, "Missing"); err == nil {
			t.Error("expected error when var is missing")
		}
	})

	t.Run("empty var", func(t *testing.T) {
		src := filepath.Join(dir, "empty_slice.go")
		content := `package messages

var Texts = []string{}
`
		if err := os.WriteFile(src, []byte(content), 0o644); err != nil {
			t.Fatalf("write empty_slice.go: %v", err)
		}
		if _, err := parseMessages(src, "Texts"); err == nil {
			t.Error("expected error when var is empty")
		}
	})
}

func TestWriteLocaleFile(t *testing.T) {
	t.Chdir(t.TempDir())

	lines := map[string]string{
		"Zed":   "Zed tr",
		"Alpha": "Alpha <tag> & tr",
	}
	if err := writeLocaleFile("tr", lines); err != nil {
		t.Fatalf("writeLocaleFile failed: %v", err)
	}

	data, err := os.ReadFile(filepath.Join("translations", "tr.json"))
	if err != nil {
		t.Fatalf("read translations/tr.json: %v", err)
	}

	want := "{\n  \"Alpha\": \"Alpha <tag> & tr\",\n  \"Zed\": \"Zed tr\"\n}"
	if got := strings.TrimSpace(string(data)); got != want {
		t.Errorf("translations/tr.json =\n%s\nwant:\n%s", got, want)
	}
}
