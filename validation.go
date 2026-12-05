package lang

import (
	"context"
	"errors"
	"maps"
	"strconv"
	"strings"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

// ValidationMessages supplies localized validation message templates from the
// installed [Lang] package's "validation" translation group. It implements
// Message(ctx context.Context, key string) (string, bool) so it satisfies
// Laravel's application-level validation message provider interface.
type ValidationMessages struct{}

// Messages returns a [ValidationMessages] provider backed by the [Lang]
// package installed on each validation call's context.
func Messages() ValidationMessages {
	return ValidationMessages{}
}

// Message returns the localized validation message template for key (looked up
// as "validation.<key>" in the request's active locale, then the fallback
// locale), or ("", false) when no translation exists.
func (ValidationMessages) Message(ctx context.Context, key string) (string, bool) {
	l := From(ctx)
	line, _, ok := l.translator.lookup(Locale(ctx), "validation."+key)
	if !ok {
		return "", false
	}

	return line, true
}

// Field attaches rules to the struct field pointed to by ptr, wrapping each
// rule so validation failures use localized message templates from the
// installed [Lang] package's "validation" group, like [rule.Field] with
// automatic translation.
//
// Rules with an explicit custom message (for example, via .Message(...)) keep
// their custom message. All framework rule behaviors (Implicit, Bail,
// ResolveField, rule.When groups, and rule.Each) are preserved.
func Field[T any](ptr *T, rules ...validation.Rule) rule.FieldRules {
	wrapped := make([]validation.Rule, 0, len(rules))
	for _, r := range rules {
		if r == nil {
			continue
		}
		wrapped = append(wrapped, wrapRule(r))
	}

	return rule.Field(ptr, wrapped...)
}

func wrapRule(r validation.Rule) validation.Rule {
	if r == nil {
		return nil
	}

	if each, ok := r.(rule.EachRule); ok {
		itemRules, label, invalid := each.EachSpec()
		wrapped := make([]validation.Rule, 0, len(itemRules))
		for _, item := range itemRules {
			if item == nil {
				continue
			}
			wrapped = append(wrapped, wrapRule(item))
		}
		rebuilt := rule.Each(wrapped...)
		if label != "" {
			rebuilt = rebuilt.Label(label)
		}
		if invalid != "" {
			rebuilt = rebuilt.Invalid(invalid)
		}
		return rebuilt
	}

	if group, ok := r.(interface{ UnwrapRules() []validation.Rule }); ok {
		inner := group.UnwrapRules()
		wrapped := make([]validation.Rule, 0, len(inner))
		for _, item := range inner {
			if item == nil {
				continue
			}
			wrapped = append(wrapped, wrapRule(item))
		}
		return translatedGroup{rules: wrapped}
	}

	return translatedRule{inner: r}
}

type translatedGroup struct {
	rules []validation.Rule
}

func (translatedGroup) Validate(context.Context, validation.Field) error {
	panic("lang: conditional rule group must be used inside validation.For")
}

func (g translatedGroup) UnwrapRules() []validation.Rule {
	return g.rules
}

type translatedRule struct {
	inner validation.Rule
}

func (w translatedRule) Validate(ctx context.Context, field validation.Field) error {
	err := w.inner.Validate(ctx, field)
	if err == nil {
		return nil
	}

	if multi, ok := err.(interface{ Unwrap() []error }); ok {
		errs := multi.Unwrap()
		translated := make([]error, len(errs))
		for i, item := range errs {
			translated[i] = translateFailure(ctx, field, item)
		}
		return errors.Join(translated...)
	}

	return translateFailure(ctx, field, err)
}

func (w translatedRule) Implicit() bool {
	if imp, ok := w.inner.(interface{ Implicit() bool }); ok {
		return imp.Implicit()
	}

	return false
}

func (w translatedRule) Bail() bool {
	if b, ok := w.inner.(interface{ Bail() bool }); ok {
		return b.Bail()
	}

	return false
}

func (w translatedRule) ResolveField(resolve func(ptr any) string) validation.Rule {
	if res, ok := w.inner.(interface {
		ResolveField(func(any) string) validation.Rule
	}); ok {
		w.inner = res.ResolveField(resolve)
	}

	return w
}

func translateFailure(ctx context.Context, field validation.Field, err error) error {
	var failure *validation.Failure
	if !errors.As(err, &failure) {
		return err
	}

	copied := *failure
	if copied.Message == "" {
		msgs := Messages()
		if text, ok := msgs.Message(ctx, failure.Rule+"."+kindMessageKey(field.Kind())); ok {
			copied.Message = text
		} else if text, ok := msgs.Message(ctx, failure.Rule); ok {
			copied.Message = text
		}
	}
	if label, ok := attributeName(ctx, field); ok {
		copied.Replace = maps.Clone(failure.Replace)
		if copied.Replace == nil {
			copied.Replace = map[string]string{}
		}
		turkic := isTurkicLocale(Locale(ctx))
		copied.Replace["attribute"], copied.Replace["Attribute"], copied.Replace["ATTRIBUTE"] = label, ucfirst(label, turkic), toUpper(label, turkic)
	}
	if copied.Message == failure.Message && copied.Replace == nil {
		return err
	}

	return &copied
}

// attributeName returns the field's name from "validation.attributes", as
// Laravel does: the exact path first, then the path with list indexes as "*"
// (such as "items.*.name"). A label set with .Label(...) wins, like Laravel's
// custom attributes.
func attributeName(ctx context.Context, field validation.Field) (string, bool) {
	if field.Label() != defaultLabel(field.Path) {
		return "", false
	}
	l := From(ctx)
	if line, _, ok := l.translator.lookup(Locale(ctx), "validation.attributes."+field.Path); ok {
		return line, true
	}
	segments := strings.Split(field.Path, ".")
	for i, segment := range segments {
		if _, err := strconv.ParseUint(segment, 10, 64); err == nil {
			segments[i] = "*"
		}
	}
	if wildcard := strings.Join(segments, "."); wildcard != field.Path {
		if line, _, ok := l.translator.lookup(Locale(ctx), "validation.attributes."+wildcard); ok {
			return line, true
		}
	}

	return "", false
}

// defaultLabel mirrors the framework's label for a field with no .Label(...):
// the path in lowercase words, or the path as it is inside a list.
func defaultLabel(path string) string {
	for segment := range strings.SplitSeq(path, ".") {
		if _, err := strconv.ParseUint(segment, 10, 64); err == nil {
			return path
		}
	}
	var label strings.Builder
	for i, r := range path {
		if i > 0 && 'A' <= r && r <= 'Z' {
			label.WriteByte(' ')
		}
		if r == '_' {
			r = ' '
		}
		label.WriteRune(r)
	}

	return strings.ToLower(label.String())
}

func kindMessageKey(k validation.Kind) string {
	switch k {
	case validation.Number:
		return "numeric"
	case validation.List:
		return "array"
	case validation.Upload:
		return "file"
	default:
		return "string"
	}
}
