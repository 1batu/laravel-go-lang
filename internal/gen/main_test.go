package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParseFrameworkMessages(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "messages.go")
	content := `package validation

var messages = map[string]string{
	"required":   "The :attribute field is required.",
	"min.string": "The :attribute field must be at least :min characters.",
}
`
	if err := os.WriteFile(src, []byte(content), 0o644); err != nil {
		t.Fatalf("write temp messages.go: %v", err)
	}

	got, err := parseFrameworkMessages(src)
	if err != nil {
		t.Fatalf("parseFrameworkMessages failed: %v", err)
	}
	if len(got) != 2 || got["required"] != "The :attribute field is required." || got["min.string"] != "The :attribute field must be at least :min characters." {
		t.Errorf("parseFrameworkMessages = %#v", got)
	}

	empty := filepath.Join(dir, "empty.go")
	if err := os.WriteFile(empty, []byte("package validation\n"), 0o644); err != nil {
		t.Fatalf("write empty.go: %v", err)
	}
	if _, err := parseFrameworkMessages(empty); err == nil {
		t.Error("expected error when messages map is missing")
	}
}

func TestBuildNestedObject(t *testing.T) {
	flat := map[string]string{
		"required":       "req",
		"min.string":     "min-str",
		"min.numeric":    "min-num",
		"between":        "bet-flat",
		"between.string": "bet-str",
	}

	got := buildNestedObject(flat)

	if got["required"] != "req" {
		t.Errorf("required = %#v, want \"req\"", got["required"])
	}
	minObj, ok := got["min"].(map[string]any)
	if !ok || minObj["string"] != "min-str" || minObj["numeric"] != "min-num" {
		t.Errorf("min = %#v, want nested map with string and numeric", got["min"])
	}
	// Colliding prefix ("between" + "between.string") must remain flat to avoid collision.
	if got["between"] != "bet-flat" || got["between.string"] != "bet-str" {
		t.Errorf("colliding between keys = (%#v, %#v), want flat keys preserved", got["between"], got["between.string"])
	}
}
