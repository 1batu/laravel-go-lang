package lang

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/web"
)

// Middleware selects the active locale for each incoming HTTP request and
// attaches it to the request context via [WithLocale].
//
// Resolution order:
//  1. The "locale" key in the visitor's session when the route has a session.
//  2. The highest-priority supported locale in the Accept-Language header
//     (matching regional tags such as "tr-TR" as "tr_TR" before falling back to
//     the base language "tr").
//  3. The application's configured default locale.
//
// Middleware runs in the web middleware group after StartSession and does not
// add a Content-Language response header, matching Laravel's default behavior.
type Middleware struct{}

// Handle resolves the request's locale and passes the updated request to next.
func (Middleware) Handle(r *web.Request, next web.Next) *web.Response {
	l := From(r)
	locale := detectLocale(r, l.cfg.Locale, l.translator.Locales())

	return next(r.WithContext(WithLocale(r.Context(), locale)))
}

// Remember stores locale in the visitor's session under the "locale" key so
// subsequent requests handled by [Middleware] use it. It returns an error if
// locale is not among the loaded locales or if the request has no session.
func Remember(r *web.Request, locale string) error {
	l := From(r)
	if !slices.Contains(l.translator.Locales(), locale) {
		return fmt.Errorf("lang: unknown locale %q", locale)
	}
	if !r.HasSession() {
		return errors.New("lang: cannot remember locale without a session")
	}

	r.Session().Put("locale", locale)

	return nil
}

func detectLocale(r *web.Request, fallback string, available []string) string {
	if r.HasSession() {
		if loc, ok := r.Session().Value[string]("locale"); ok && loc != "" {
			return loc
		}
	}

	if matched := matchAcceptLanguage(r.Header.Values("Accept-Language"), available); matched != "" {
		return matched
	}

	return fallback
}

func matchAcceptLanguage(headers []string, available []string) string {
	if len(headers) == 0 || len(available) == 0 {
		return ""
	}

	type candidate struct {
		tag     string
		quality float64
	}
	var candidates []candidate

	for _, header := range headers {
		for part := range strings.SplitSeq(header, ",") {
			tag, params, hasParams := strings.Cut(part, ";")
			tag = strings.TrimSpace(tag)
			if tag == "" || tag == "*" {
				continue
			}

			quality := 1.0
			if hasParams {
				q, ok := parseQuality(params)
				if !ok {
					continue
				}
				quality = q
			}
			if quality <= 0 {
				continue
			}

			candidates = append(candidates, candidate{tag: tag, quality: quality})
		}
	}

	slices.SortStableFunc(candidates, func(a, b candidate) int {
		switch {
		case a.quality > b.quality:
			return -1
		case a.quality < b.quality:
			return 1
		default:
			return 0
		}
	})

	for _, cand := range candidates {
		if loc := matchLocaleTag(cand.tag, available); loc != "" {
			return loc
		}
	}

	return ""
}

func parseQuality(params string) (float64, bool) {
	for param := range strings.SplitSeq(params, ";") {
		key, val, ok := strings.Cut(param, "=")
		if !ok {
			continue
		}
		if strings.EqualFold(strings.TrimSpace(key), "q") {
			q, err := strconv.ParseFloat(strings.TrimSpace(val), 64)
			if err != nil || q < 0 || q > 1 {
				return 0, false
			}
			return q, true
		}
	}

	return 1.0, true
}

// matchLocaleTag tries the full tag (normalizing "-" to "_") and then strips
// trailing subtags one at a time ("tr-TR" -> "tr_TR" -> "tr"), returning the
// canonical loaded locale name.
func matchLocaleTag(tag string, available []string) string {
	normalized := strings.ReplaceAll(tag, "-", "_")
	for candidate := normalized; candidate != ""; {
		for _, loc := range available {
			if strings.EqualFold(loc, candidate) {
				return loc
			}
		}
		idx := strings.LastIndexByte(candidate, '_')
		if idx < 0 {
			break
		}
		candidate = candidate[:idx]
	}

	return ""
}
