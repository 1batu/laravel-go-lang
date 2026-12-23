package lang

import (
	"encoding/json"
	"io/fs"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"
)

var placeholderPattern = regexp.MustCompile(`:[a-zA-Z][a-zA-Z0-9_]*`)

func TestEmbeddedTranslationsData(t *testing.T) {
	sub, err := fs.Sub(translationsFS, "translations")
	if err != nil {
		t.Fatalf("fs.Sub failed: %v", err)
	}

	enData, err := fs.ReadFile(sub, "en.json")
	if err != nil {
		t.Fatalf("read en.json: %v", err)
	}
	var english map[string]string
	if err := json.Unmarshal(enData, &english); err != nil {
		t.Fatalf("unmarshal en.json: %v", err)
	}
	if len(english) == 0 {
		t.Fatal("en.json is empty")
	}

	enPlaceholders := make(map[string]map[string]bool, len(english))
	for _, key := range slices.Sorted(maps.Keys(english)) {
		if english[key] == "" {
			t.Errorf("en.json: key %q has empty value", key)
		}
		set := map[string]bool{}
		for _, match := range placeholderPattern.FindAllString(key, -1) {
			set[strings.ToLower(match)] = true
		}
		enPlaceholders[key] = set
	}

	entries, err := fs.ReadDir(sub, ".")
	if err != nil {
		t.Fatalf("read translations dir: %v", err)
	}

	fileCount := 0
	for _, entry := range entries {
		if entry.IsDir() {
			t.Errorf("unexpected directory in translations/: %s", entry.Name())
			continue
		}
		if !strings.HasSuffix(entry.Name(), ".json") {
			continue
		}
		fileCount++

		data, err := fs.ReadFile(sub, entry.Name())
		if err != nil {
			t.Errorf("read %s: %v", entry.Name(), err)
			continue
		}
		var lines map[string]string
		if err := json.Unmarshal(data, &lines); err != nil {
			t.Errorf("unmarshal %s: %v", entry.Name(), err)
			continue
		}
		if len(lines) == 0 {
			t.Errorf("%s: translation file is empty", entry.Name())
			continue
		}

		for _, key := range slices.Sorted(maps.Keys(lines)) {
			val := lines[key]
			allowed, ok := enPlaceholders[key]
			if !ok {
				t.Errorf("%s: key %q is missing from en.json", entry.Name(), key)
				continue
			}
			if val == "" {
				t.Errorf("%s: key %q has empty value", entry.Name(), key)
				continue
			}
			for _, match := range placeholderPattern.FindAllString(val, -1) {
				if !allowed[strings.ToLower(match)] {
					t.Errorf("%s: key %q has unknown placeholder %q in %q", entry.Name(), key, match, val)
				}
			}
		}
	}

	if fileCount < 2 {
		t.Errorf("found %d translation files, want en.json and locale files", fileCount)
	}
}
