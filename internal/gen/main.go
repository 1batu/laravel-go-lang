// Command gen generates embedded translation files in translations/ from
// go.laravel.com's framework messages and Laravel-Lang's mona repository.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const (
	monaTreeURL = "https://api.github.com/repos/Laravel-Lang/mona/git/trees/main?recursive=1"
	monaRawBase = "https://raw.githubusercontent.com/Laravel-Lang/mona/main/"
	localePref  = "src/Library/locales/"
	localeSuff  = "/default.json"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "gen: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	modDir, err := frameworkModuleDir()
	if err != nil {
		return err
	}

	validationPath := filepath.Join(modDir, "internal", "messages", "validation.go")
	messagesPath := filepath.Join(modDir, "internal", "messages", "messages.go")

	validationMsgs, err := parseMessages(validationPath, "Validation")
	if err != nil {
		return err
	}
	textMsgs, err := parseMessages(messagesPath, "Texts")
	if err != nil {
		return err
	}
	pluralMsgs, err := parseMessages(messagesPath, "Plurals")
	if err != nil {
		return err
	}

	seen := make(map[string]struct{}, len(validationMsgs)+len(textMsgs)+len(pluralMsgs))
	var englishTexts []string
	for _, list := range [][]string{validationMsgs, textMsgs, pluralMsgs} {
		for _, text := range list {
			if _, ok := seen[text]; ok {
				continue
			}
			seen[text] = struct{}{}
			englishTexts = append(englishTexts, text)
		}
	}
	slices.Sort(englishTexts)
	fmt.Printf("Parsed %d unique English messages from %s\n", len(englishTexts), modDir)

	client := &http.Client{Timeout: 30 * time.Second}
	locales, err := fetchMonaLocales(client)
	if err != nil {
		return err
	}
	fmt.Printf("Found %d locales in Laravel-Lang/mona\n", len(locales))

	all := make(map[string]map[string]string, len(locales)+1)

	// Map English to itself so APP_LOCALE=en does not fall back to APP_FALLBACK_LOCALE.
	enLines := make(map[string]string, len(englishTexts))
	for _, text := range englishTexts {
		enLines[text] = text
	}
	all["en"] = enLines

	for _, locale := range locales {
		if locale == "en" {
			continue
		}
		rawURL := monaRawBase + localePref + locale + localeSuff
		monaMap, err := fetchLocaleJSON(client, rawURL)
		if err != nil {
			return fmt.Errorf("locale %s: %w", locale, err)
		}

		translated := make(map[string]string, len(englishTexts))
		for _, english := range englishTexts {
			if text, ok := monaMap[english]; ok && text != "" {
				translated[english] = text
			}
		}
		if len(translated) == 0 {
			continue
		}
		all[locale] = translated
	}

	if err := os.RemoveAll("translations"); err != nil {
		return fmt.Errorf("clearing translations/: %w", err)
	}

	written := slices.Sorted(maps.Keys(all))
	minCount, maxCount := len(englishTexts)+1, 0
	minLocale, maxLocale := "", ""
	for _, loc := range written {
		lines := all[loc]
		if err := writeLocaleFile(loc, lines); err != nil {
			return err
		}
		n := len(lines)
		fmt.Printf("  %-12s %d messages\n", loc, n)
		if n < minCount {
			minCount = n
			minLocale = loc
		}
		if n > maxCount {
			maxCount = n
			maxLocale = loc
		}
	}

	fmt.Printf("\nGenerated %d locales (min: %s=%d, max: %s=%d, framework total: %d)\n",
		len(written), minLocale, minCount, maxLocale, maxCount, len(englishTexts))

	return nil
}

func frameworkModuleDir() (string, error) {
	out, err := exec.Command("go", "list", "-m", "-json", "go.laravel.com").Output()
	if err != nil {
		return "", fmt.Errorf("go list -m -json go.laravel.com: %w", err)
	}
	var mod struct {
		Dir string `json:"Dir"`
	}
	if err := json.Unmarshal(out, &mod); err != nil {
		return "", fmt.Errorf("parsing go list output: %w", err)
	}
	if mod.Dir == "" {
		return "", errors.New("go.laravel.com module Dir is empty")
	}

	return mod.Dir, nil
}

func parseMessages(filePath, varName string) ([]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filePath, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", filePath, err)
	}

	found := false
	var result []string
	for _, decl := range file.Decls {
		genDecl, ok := decl.(*ast.GenDecl)
		if !ok || genDecl.Tok != token.VAR {
			continue
		}
		for _, spec := range genDecl.Specs {
			valSpec, ok := spec.(*ast.ValueSpec)
			if !ok {
				continue
			}
			for i, name := range valSpec.Names {
				if name.Name != varName || i >= len(valSpec.Values) {
					continue
				}
				found = true
				lit, ok := valSpec.Values[i].(*ast.CompositeLit)
				if !ok {
					return nil, fmt.Errorf("%s: %s is not a composite literal", filePath, varName)
				}
				for _, elt := range lit.Elts {
					var strLit *ast.BasicLit
					switch e := elt.(type) {
					case *ast.KeyValueExpr:
						vLit, ok := e.Value.(*ast.BasicLit)
						if !ok || vLit.Kind != token.STRING {
							return nil, fmt.Errorf("%s: unexpected non-string map value in %s", filePath, varName)
						}
						strLit = vLit
					case *ast.BasicLit:
						if e.Kind != token.STRING {
							return nil, fmt.Errorf("%s: unexpected non-string element in %s", filePath, varName)
						}
						strLit = e
					default:
						return nil, fmt.Errorf("%s: unexpected element in %s", filePath, varName)
					}
					v, err := strconv.Unquote(strLit.Value)
					if err != nil {
						return nil, fmt.Errorf("%s: unquoting %s: %w", filePath, strLit.Value, err)
					}
					result = append(result, v)
				}
			}
		}
	}

	if !found {
		return nil, fmt.Errorf("%s: var %s not found", filePath, varName)
	}
	if len(result) == 0 {
		return nil, fmt.Errorf("%s: var %s is empty", filePath, varName)
	}

	return result, nil
}

func fetchMonaLocales(client *http.Client) ([]string, error) {
	req, err := http.NewRequest(http.MethodGet, monaTreeURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "laravel-go-lang-gen")

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetching mona tree: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("fetching mona tree: HTTP %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var tree struct {
		Tree []struct {
			Path string `json:"path"`
			Type string `json:"type"`
		} `json:"tree"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&tree); err != nil {
		return nil, fmt.Errorf("decoding mona tree: %w", err)
	}

	var locales []string
	for _, entry := range tree.Tree {
		if entry.Type != "blob" {
			continue
		}
		if !strings.HasPrefix(entry.Path, localePref) || !strings.HasSuffix(entry.Path, localeSuff) {
			continue
		}
		locale := strings.TrimSuffix(strings.TrimPrefix(entry.Path, localePref), localeSuff)
		if locale == "" || strings.Contains(locale, "/") {
			continue
		}
		locales = append(locales, locale)
	}

	slices.Sort(locales)
	if len(locales) == 0 {
		return nil, errors.New("no locales found in mona tree")
	}

	return locales, nil
}

func fetchLocaleJSON(client *http.Client, url string) (map[string]string, error) {
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "laravel-go-lang-gen")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
	}

	var raw map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&raw); err != nil {
		return nil, fmt.Errorf("decoding %s: %w", url, err)
	}

	out := make(map[string]string, len(raw))
	for k, v := range raw {
		if s, ok := v.(string); ok {
			out[k] = s
		}
	}

	return out, nil
}

func writeLocaleFile(locale string, lines map[string]string) error {
	if err := os.MkdirAll("translations", 0o755); err != nil {
		return err
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(lines); err != nil {
		return fmt.Errorf("encoding %s: %w", locale, err)
	}

	return os.WriteFile(filepath.Join("translations", locale+".json"), buf.Bytes(), 0o644)
}
