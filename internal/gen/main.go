// Command gen generates embedded validation translation files in translations/
// from go.laravel.com's validation messages and Laravel-Lang's mona repository.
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

	frameworkMsgs, err := parseFrameworkMessages(filepath.Join(modDir, "validation", "messages.go"))
	if err != nil {
		return err
	}
	fmt.Printf("Parsed %d English validation keys from %s\n", len(frameworkMsgs), modDir)

	client := &http.Client{Timeout: 30 * time.Second}
	locales, err := fetchMonaLocales(client)
	if err != nil {
		return err
	}
	fmt.Printf("Found %d locales in Laravel-Lang/mona\n", len(locales))

	if err := os.RemoveAll("translations"); err != nil {
		return fmt.Errorf("clearing translations/: %w", err)
	}

	counts := make(map[string]int, len(locales)+1)

	// Always generate English directly from go.laravel.com's messages.
	if err := writeLocaleFile("en", frameworkMsgs); err != nil {
		return err
	}
	counts["en"] = len(frameworkMsgs)

	for _, locale := range locales {
		if locale == "en" {
			continue
		}
		rawURL := monaRawBase + localePref + locale + localeSuff
		monaMap, err := fetchLocaleJSON(client, rawURL)
		if err != nil {
			return fmt.Errorf("locale %s: %w", locale, err)
		}

		translated := make(map[string]string, len(frameworkMsgs))
		for key, english := range frameworkMsgs {
			if text, ok := monaMap[english]; ok && text != "" {
				translated[key] = text
			}
		}
		if len(translated) == 0 {
			continue
		}

		if err := writeLocaleFile(locale, translated); err != nil {
			return err
		}
		counts[locale] = len(translated)
	}

	written := slices.Sorted(maps.Keys(counts))
	minCount, maxCount := len(frameworkMsgs), 0
	minLocale, maxLocale := "", ""
	for _, loc := range written {
		n := counts[loc]
		fmt.Printf("  %-12s %d keys\n", loc, n)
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
		len(written), minLocale, minCount, maxLocale, maxCount, len(frameworkMsgs))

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

func parseFrameworkMessages(filePath string) (map[string]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filePath, nil, 0)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", filePath, err)
	}

	result := map[string]string{}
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
				if name.Name != "messages" || i >= len(valSpec.Values) {
					continue
				}
				lit, ok := valSpec.Values[i].(*ast.CompositeLit)
				if !ok {
					return nil, fmt.Errorf("%s: messages is not a composite literal", filePath)
				}
				for _, elt := range lit.Elts {
					kv, ok := elt.(*ast.KeyValueExpr)
					if !ok {
						continue
					}
					kLit, okK := kv.Key.(*ast.BasicLit)
					vLit, okV := kv.Value.(*ast.BasicLit)
					if !okK || !okV || kLit.Kind != token.STRING || vLit.Kind != token.STRING {
						return nil, fmt.Errorf("%s: unexpected non-string entry in messages map", filePath)
					}
					k, err := strconv.Unquote(kLit.Value)
					if err != nil {
						return nil, fmt.Errorf("%s: unquoting key %s: %w", filePath, kLit.Value, err)
					}
					v, err := strconv.Unquote(vLit.Value)
					if err != nil {
						return nil, fmt.Errorf("%s: unquoting value for %q: %w", filePath, k, err)
					}
					result[k] = v
				}
			}
		}
	}

	if len(result) == 0 {
		return nil, fmt.Errorf("%s: no validation messages found", filePath)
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

// buildNestedObject converts flat keys into a nested JSON object for dotted
// keys (such as "min.string" -> {"min": {"string": "..."}}). If a dotted key's
// prefix also exists as a flat key, that key is kept flat to avoid collisions.
func buildNestedObject(flat map[string]string) map[string]any {
	root := make(map[string]any, len(flat))

	// Identify prefixes that collide with a flat key.
	colliding := map[string]bool{}
	for k := range flat {
		parts := strings.Split(k, ".")
		for i := 1; i < len(parts); i++ {
			prefix := strings.Join(parts[:i], ".")
			if _, exists := flat[prefix]; exists {
				colliding[prefix] = true
			}
		}
	}

	for _, k := range slices.Sorted(maps.Keys(flat)) {
		v := flat[k]
		parts := strings.Split(k, ".")
		if len(parts) == 1 {
			root[k] = v
			continue
		}

		// If any ancestor prefix collides with a flat key, keep the dotted key flat.
		hasCollision := false
		for i := 1; i < len(parts); i++ {
			if colliding[strings.Join(parts[:i], ".")] {
				hasCollision = true
				break
			}
		}
		if hasCollision {
			root[k] = v
			continue
		}

		curr := root
		for _, seg := range parts[:len(parts)-1] {
			next, ok := curr[seg].(map[string]any)
			if !ok {
				next = map[string]any{}
				curr[seg] = next
			}
			curr = next
		}
		curr[parts[len(parts)-1]] = v
	}

	return root
}

func writeLocaleFile(locale string, flat map[string]string) error {
	dir := filepath.Join("translations", locale)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}

	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(buildNestedObject(flat)); err != nil {
		return fmt.Errorf("encoding %s: %w", locale, err)
	}

	return os.WriteFile(filepath.Join(dir, "validation.json"), buf.Bytes(), 0o644)
}
