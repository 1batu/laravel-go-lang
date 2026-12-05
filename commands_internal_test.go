package lang

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestCreateFileExclusiveExistingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "validation.json")
	if err := os.WriteFile(path, []byte("keep"), 0o644); err != nil {
		t.Fatalf("write existing file: %v", err)
	}

	err := createFileExclusive(path, []byte("replace"))
	if !errors.Is(err, fs.ErrExist) {
		t.Fatalf("createFileExclusive() error = %v, want fs.ErrExist", err)
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	if string(got) != "keep" {
		t.Errorf("existing file = %q, want %q", got, "keep")
	}
}
