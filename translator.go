package lang

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Translator looks up localized strings and pluralized choices loaded from
// JSON translation files, matching Laravel's Illuminate\Translation\Translator.
// Once constructed, Translator is read-only and safe for concurrent use.
type Translator struct {
	fallback string
	json     map[string]map[string]string
	groups   map[string]map[string]string
	locales  []string
}

// NewTranslator builds a [*Translator] with the given fallback locale by
// loading each non-nil [fs.FS] in sources in order. Later sources override
// earlier ones for matching locale and key pairs.
func NewTranslator(fallback string, sources ...fs.FS) (*Translator, error) {
	t := &Translator{
		fallback: fallback,
		json:     map[string]map[string]string{},
		groups:   map[string]map[string]string{},
	}

	for _, src := range sources {
		if err := t.loadFS(src); err != nil {
			return nil, err
		}
	}

	seen := map[string]struct{}{}
	for loc := range t.json {
		seen[loc] = struct{}{}
	}
	for loc := range t.groups {
		seen[loc] = struct{}{}
	}
	t.locales = slices.Sorted(maps.Keys(seen))

	return t, nil
}

// loadFS loads root-level <locale>.json files and <locale>/<group>.json files
// from fsys into t, overwriting any previously loaded values for the same keys.
func (t *Translator) loadFS(fsys fs.FS) error {
	if fsys == nil {
		return nil
	}

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return fmt.Errorf("lang: reading translation directory: %w", err)
	}

	for _, entry := range entries {
		name := entry.Name()
		if !entry.IsDir() {
			if !strings.HasSuffix(name, ".json") {
				continue
			}
			locale := strings.TrimSuffix(name, ".json")
			if locale == "" {
				continue
			}
			if err := t.loadJSONFile(fsys, name, locale); err != nil {
				return err
			}
			continue
		}

		locale := name
		groupEntries, err := fs.ReadDir(fsys, locale)
		if err != nil {
			return fmt.Errorf("lang: reading locale directory %q: %w", locale, err)
		}
		for _, ge := range groupEntries {
			if ge.IsDir() || !strings.HasSuffix(ge.Name(), ".json") {
				continue
			}
			group := strings.TrimSuffix(ge.Name(), ".json")
			if group == "" {
				continue
			}
			filePath := path.Join(locale, ge.Name())
			if err := t.loadGroupFile(fsys, filePath, locale, group); err != nil {
				return err
			}
		}
	}

	return nil
}

func (t *Translator) loadJSONFile(fsys fs.FS, filePath, locale string) error {
	obj, err := readJSONObject(fsys, filePath)
	if err != nil {
		return err
	}

	dest := t.json[locale]
	if dest == nil {
		dest = make(map[string]string, len(obj))
		t.json[locale] = dest
	}

	for key, raw := range obj {
		val, ok := raw.(string)
		if !ok {
			return fmt.Errorf("lang: %s: key %q must be a string, got %T", filePath, key, raw)
		}
		dest[key] = val
	}

	return nil
}

func (t *Translator) loadGroupFile(fsys fs.FS, filePath, locale, group string) error {
	obj, err := readJSONObject(fsys, filePath)
	if err != nil {
		return err
	}

	dest := t.groups[locale]
	if dest == nil {
		dest = map[string]string{}
		t.groups[locale] = dest
	}

	return flattenObject(filePath, group, obj, dest)
}

func readJSONObject(fsys fs.FS, filePath string) (map[string]any, error) {
	data, err := fs.ReadFile(fsys, filePath)
	if err != nil {
		return nil, fmt.Errorf("lang: reading %s: %w", filePath, err)
	}

	var decoded any
	if err := json.Unmarshal(data, &decoded); err != nil {
		return nil, fmt.Errorf("lang: parsing %s: %w", filePath, err)
	}

	obj, ok := decoded.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("lang: %s: root value must be a JSON object, got %T", filePath, decoded)
	}

	return obj, nil
}

func flattenObject(filePath, prefix string, obj map[string]any, dest map[string]string) error {
	for key, raw := range obj {
		fullKey := prefix + "." + key
		switch val := raw.(type) {
		case string:
			dest[fullKey] = val
		case map[string]any:
			if err := flattenObject(filePath, fullKey, val, dest); err != nil {
				return err
			}
		default:
			return fmt.Errorf("lang: %s: key %q must be a string or object, got %T", filePath, fullKey, raw)
		}
	}

	return nil
}

// Get returns the translation for key in locale, falling back to the
// translator's fallback locale and finally to key itself, matching Laravel's
// Translator::get.
//
// Optional replace arguments are passed as alternating key/value pairs (for
// example, "name", "Batuhan"); passing an odd number of arguments panics.
// Each placeholder supports :key, :Key (capitalized), and :KEY (uppercase).
// For Turkish and Azerbaijani locales ("tr", "az", and their regional variants),
// value capitalization for :Key and :KEY uses [unicode.TurkishCase] so "i" in
// replacement values uppercases to "İ" (an intentional improvement over
// Laravel's locale-agnostic uppercasing); placeholder names themselves always
// use standard ASCII/Unicode casing (so "min" matches :Min and :MIN).
func (t *Translator) Get(locale, key string, replace ...any) string {
	pairs := parseReplacements(replace)
	line, resolvedLocale, _ := t.lookup(locale, key)

	return makeReplacements(line, resolvedLocale, pairs)
}

// Choice selects a pluralized segment for key and count in locale, matching
// Laravel's Translator::choice and MessageSelector::choose.
//
// Plural rules follow the locale where the translation line was actually found
// (using the fallback locale's rules when the line came from fallback). The
// :count placeholder is populated automatically unless replace already provides
// a "count" entry. Optional replace arguments are alternating key/value pairs;
// an odd count panics.
func (t *Translator) Choice(locale, key string, count int, replace ...any) string {
	pairs := parseReplacements(replace)
	line, resolvedLocale, _ := t.lookup(locale, key)

	if pairs == nil {
		pairs = map[string]string{"count": strconv.Itoa(count)}
	} else if _, exists := pairs["count"]; !exists {
		pairs["count"] = strconv.Itoa(count)
	}

	chosen := choose(line, count, resolvedLocale)

	return makeReplacements(chosen, resolvedLocale, pairs)
}

// Has reports whether locale defines a translation for key without consulting
// the fallback locale, matching Laravel's Translator::hasForLocale.
func (t *Translator) Has(locale, key string) bool {
	if _, ok := t.json[locale][key]; ok {
		return true
	}
	_, ok := t.groups[locale][key]

	return ok
}

// Locales returns the sorted list of locales loaded into t.
func (t *Translator) Locales() []string {
	return slices.Clone(t.locales)
}

// lookup searches locale's JSON translations then group translations, and if
// missing, repeats the search in t.fallback. When not found, it returns key
// and the effective locale.
func (t *Translator) lookup(locale, key string) (line, foundLocale string, ok bool) {
	if locale != "" {
		if val, exists := t.json[locale][key]; exists {
			return val, locale, true
		}
		if val, exists := t.groups[locale][key]; exists {
			return val, locale, true
		}
	}

	if t.fallback != "" && t.fallback != locale {
		if val, exists := t.json[t.fallback][key]; exists {
			return val, t.fallback, true
		}
		if val, exists := t.groups[t.fallback][key]; exists {
			return val, t.fallback, true
		}
	}

	return key, cmp.Or(locale, t.fallback), false
}

func parseReplacements(replace []any) map[string]string {
	if len(replace)%2 != 0 {
		panic(fmt.Sprintf("lang: replace arguments must be key/value pairs, got odd count %d", len(replace)))
	}
	if len(replace) == 0 {
		return nil
	}

	pairs := make(map[string]string, len(replace)/2)
	for i := 0; i < len(replace); i += 2 {
		pairs[fmt.Sprint(replace[i])] = fmt.Sprint(replace[i+1])
	}

	return pairs
}

func makeReplacements(line, locale string, replace map[string]string) string {
	if len(replace) == 0 {
		return line
	}

	turkic := isTurkicLocale(locale)
	shouldReplace := make(map[string]string, len(replace)*3)
	for k, v := range replace {
		shouldReplace[":"+ucfirst(k, false)] = ucfirst(v, turkic)
		shouldReplace[":"+toUpper(k, false)] = toUpper(v, turkic)
		shouldReplace[":"+k] = v
	}

	keys := slices.SortedFunc(maps.Keys(shouldReplace), func(a, b string) int {
		return cmp.Or(len(b)-len(a), strings.Compare(a, b))
	})

	oldnew := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		oldnew = append(oldnew, k, shouldReplace[k])
	}

	return strings.NewReplacer(oldnew...).Replace(line)
}

func isTurkicLocale(locale string) bool {
	return locale == "tr" || locale == "az" ||
		strings.HasPrefix(locale, "tr_") || strings.HasPrefix(locale, "az_") ||
		strings.HasPrefix(locale, "tr-") || strings.HasPrefix(locale, "az-")
}

func toUpper(s string, turkic bool) string {
	if turkic {
		return strings.ToUpperSpecial(unicode.TurkishCase, s)
	}

	return strings.ToUpper(s)
}

func ucfirst(s string, turkic bool) string {
	if s == "" {
		return ""
	}
	r, size := utf8.DecodeRuneInString(s)
	if turkic {
		return string(unicode.TurkishCase.ToUpper(r)) + s[size:]
	}

	return string(unicode.ToUpper(r)) + s[size:]
}
