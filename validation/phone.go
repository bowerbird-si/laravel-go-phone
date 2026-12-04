// Package phonevalidation integrates phone number validation with Laravel for Go.
package phonevalidation

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/bowerbird-si/laravel-go-phone"
	"go.laravel.com/validation"
)

// DefaultMessage is the English equivalent of PHP's validation.phone message.
// Use Laravel's rule.Message to supply a localized message.
const DefaultMessage = "The :attribute field must be a valid phone number."

// ErrConflictingTypes indicates that a phone rule has both an allowlist and a
// blocklist for number types, which PHP also treats as a configuration error.
var ErrConflictingTypes = errors.New("phone: cannot allow and block number types on the same rule")

// PhoneRule is the Go equivalent of PHP's Phone validation rule. Its builder
// methods return new values. Use Rule or a zero PhoneRule to accept any valid
// international number and look up a sibling country for national input.
type PhoneRule struct {
	countries, defaults []string
	countryField        string
	rootCountryField    bool
	allowed, blocked    []phone.Type
	international       bool
	lenient             bool
}

var _ validation.Rule = PhoneRule{}

// Rule builds the Go equivalent of PHP's Rule::phone().
func Rule() PhoneRule { return PhoneRule{} }

// Country adds explicit hints and allowed regions, like PHP's country.
func (r PhoneRule) Country(countries ...string) PhoneRule {
	r.countries = append(slices.Clone(r.countries), countries...)
	return r
}

// DefaultCountries sets instance-scoped defaults. Like PHP's setDefaultCountry,
// these apply when no explicit country is configured.
func (r PhoneRule) DefaultCountries(countries ...string) PhoneRule {
	r.defaults = slices.Clone(countries)
	return r
}

// CountryField overrides the implicit country lookup with a path relative to
// the form that declares the rule. Use RootCountryField for a request-wide path.
func (r PhoneRule) CountryField(path string) PhoneRule {
	r.countryField = path
	r.rootCountryField = false
	return r
}

// RootCountryField is PHP's root-relative countryField behavior. It reads a
// dot path from the request data. Use CountryField or pass the already-bound
// country explicitly when validating a struct without request data.
func (r PhoneRule) RootCountryField(path string) PhoneRule {
	r.countryField = path
	r.rootCountryField = true
	return r
}

// Type adds allowed types, like PHP's type.
func (r PhoneRule) Type(types ...phone.Type) PhoneRule {
	r.allowed = append(slices.Clone(r.allowed), types...)
	return r
}

// NotType adds blocked types, like PHP's notType.
func (r PhoneRule) NotType(types ...phone.Type) PhoneRule {
	r.blocked = append(slices.Clone(r.blocked), types...)
	return r
}

// Mobile allows mobile numbers, like PHP's mobile.
func (r PhoneRule) Mobile() PhoneRule { return r.Type(phone.Mobile) }

// FixedLine allows fixed-line numbers, like PHP's fixed_line.
func (r PhoneRule) FixedLine() PhoneRule { return r.Type(phone.FixedLine) }

// Lenient enables PHP's possibility-based validation mode.
func (r PhoneRule) Lenient() PhoneRule {
	r.lenient = true
	return r
}

// International permits numbers outside the configured countries, like PHP's
// international. National inputs still use the configured country hints.
func (r PhoneRule) International() PhoneRule {
	r.international = true
	return r
}

// Validate implements PHP's phone rule through the Laravel for Go validator.
// Missing, null and blank values follow the framework's non-implicit rule
// behavior. Compose the rule with required checks when the number is mandatory.
func (r PhoneRule) Validate(_ context.Context, field validation.Field) error {
	if len(r.allowed) > 0 && len(r.blocked) > 0 {
		return ErrConflictingTypes
	}
	raw, ok := asString(field.Value)
	if !ok {
		return field.Fail(DefaultMessage)
	}
	hints := r.countries
	if len(hints) == 0 {
		hints = r.defaults
	}
	hints = slices.DeleteFunc(slices.Clone(hints), func(country string) bool {
		return country == "" || country == "0"
	})
	if value := r.countryValue(field); value != nil {
		country, ok := asString(value)
		if !ok {
			// A malformed country is a field failure (Laravel-Phone #284).
			return field.Fail(DefaultMessage)
		}
		if country != "" && country != "0" {
			hints = append([]string{country}, hints...)
		}
	}
	n := phone.New(raw, hints...).WithLeniency(r.lenient)
	if !r.international && len(hints) > 0 && !n.InCountry(hints...) {
		return field.Fail(DefaultMessage)
	}
	if len(r.allowed) > 0 || len(r.blocked) > 0 {
		types, blocked := r.allowed, len(r.blocked) > 0
		if blocked {
			types = r.blocked
		}
		match, err := n.IsType(types...)
		if err != nil || match == blocked {
			return field.Fail(DefaultMessage)
		}
	}
	if !n.Valid() {
		return field.Fail(DefaultMessage)
	}
	return nil
}

func (r PhoneRule) countryValue(field validation.Field) any {
	if r.countryField == "" {
		return field.Other(field.Name() + "_country").Value
	}
	if r.rootCountryField {
		// Laravel for Go issue #429 tracks a root-relative bound-field accessor.
		return inputAt(field.Input(), r.countryField)
	}
	return field.Other(r.countryField).Value
}

func asString(value any) (string, bool) {
	v := reflect.ValueOf(value)
	if v.Kind() == reflect.String {
		return v.String(), true
	}
	return "", false
}

func inputAt(data map[string]any, path string) any {
	if value, ok := data[path]; ok {
		return value
	}
	var value any = data
	for _, part := range strings.Split(path, ".") {
		switch v := value.(type) {
		case map[string]any:
			value = v[part]
		case []any:
			i, err := strconv.Atoi(part)
			if err != nil || i < 0 || i >= len(v) {
				return nil
			}
			value = v[i]
		default:
			return nil
		}
	}
	return value
}
