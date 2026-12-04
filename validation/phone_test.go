package phonevalidation_test

import (
	"errors"
	"testing"

	"github.com/bowerbird-si/laravel-go-phone"
	phonevalidation "github.com/bowerbird-si/laravel-go-phone/validation"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

func TestPhoneRule(t *testing.T) {
	defaults := phonevalidation.Rule().DefaultCountries("BE")
	tests := []struct {
		name      string
		phone     any
		country   any
		rule      phonevalidation.PhoneRule
		wantError bool
	}{
		{name: "default region", phone: "0470123456", rule: defaults},
		{name: "explicit overrides default", phone: "0470123456", rule: defaults.Country("GB"), wantError: true},
		{name: "country field comes first", phone: "06 12 34 56 78", country: "fr", rule: defaults.Country("DE").Mobile()},
		{name: "configured hint resolves fixed line", phone: "06 12 34 56 78", rule: defaults.Country("DE").Mobile(), wantError: true},
		{name: "empty explicit hint", phone: "+32470123456", rule: defaults.Country("")},
		{name: "zero sibling hint", phone: "+32470123456", country: "0", rule: phonevalidation.Rule()},
		{name: "zero hint cannot restore defaults", phone: "0470123456", rule: defaults.Country("0"), wantError: true},
		{name: "unsupported type is a field failure", phone: "+32470123456", rule: defaults.Type("nonsense"), wantError: true},
		{name: "international allowlist", phone: "+442079460958", rule: defaults, wantError: true},
		{name: "international bypass", phone: "+442079460958", rule: defaults.International()},
		{name: "international mode uses national hint", phone: "0470123456", rule: defaults.International()},
		{name: "only mobile", phone: "+3212345678", rule: defaults.Mobile(), wantError: true},
		{name: "fixed line", phone: "+3212345678", rule: defaults.FixedLine()},
		{name: "block type", phone: "+32470123456", rule: defaults.NotType(phone.Mobile), wantError: true},
		{name: "type uncertainty", phone: "+16502530000", rule: phonevalidation.Rule().Mobile()},
		{name: "lenient", phone: "1234567890", rule: phonevalidation.Rule().Country("US").Lenient()},
		{name: "strict", phone: "1234567890", rule: phonevalidation.Rule().Country("US"), wantError: true},
		{name: "malformed country", phone: "+32470123456", country: []string{"BE"}, rule: defaults, wantError: true},
		{name: "country never becomes an option", phone: "0470123456", country: "mobile", rule: defaults.FixedLine(), wantError: true},
		{name: "numeric input", phone: int64(32470123456), rule: defaults, wantError: true},
		{name: "null is skipped", rule: defaults},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			form := struct {
				Phone   any `json:"phone"`
				Country any `json:"phone_country"`
			}{tt.phone, tt.country}
			errs, err := validation.Validate(t.Context(), &form, rule.Field(&form.Phone, tt.rule))
			if err != nil || (len(errs.Messages("phone")) != 0) != tt.wantError {
				t.Fatalf("validation errors = %v, error = %v", errs, err)
			}
		})
	}
}

func TestRuleTypeConfigurationError(t *testing.T) {
	form := struct{ Phone string }{"+32470123456"}
	config := phonevalidation.Rule().Mobile().NotType(phone.FixedLine)
	_, err := validation.Validate(t.Context(), &form, rule.Field(&form.Phone, config))
	if !errors.Is(err, phonevalidation.ErrConflictingTypes) {
		t.Fatalf("wrong error: %v", err)
	}
}

type contact struct {
	Phone   string `json:"phone"`
	Country any    `json:"phone_country"`
}

func (c *contact) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Phone, phonevalidation.Rule()))
}

func TestNestedCountryField(t *testing.T) {
	form := struct {
		Contacts []contact `json:"contacts"`
	}{[]contact{{Phone: "0470123456", Country: "BE"}, {Phone: "0470123456", Country: "US"}}}
	errs, err := (validation.Validator{}).Validate(t.Context(), validation.Input{Target: &form})
	if err != nil || len(errs.Messages("contacts.0.phone")) != 0 || len(errs.Messages("contacts.1.phone")) != 1 {
		t.Fatalf("nested validation errors = %v, error = %v", errs, err)
	}
}

type rootContact struct {
	Phone   string `json:"phone"`
	Country string `json:"phone_country"`
}

func (c *rootContact) Rules() validation.Rules {
	check := phonevalidation.Rule().RootCountryField("account.country")
	return validation.For(c, rule.Field(&c.Phone, rule.Message(check, "Invalid contact phone.")))
}

func TestExplicitRootCountryOverridesSibling(t *testing.T) {
	form := struct {
		Contact rootContact `json:"contact"`
	}{rootContact{Phone: "0470123456", Country: "US"}}
	data := map[string]any{
		"contact": map[string]any{"phone": "0470123456", "phone_country": "US"},
		"account": map[string]any{"country": "BE"},
	}
	validator := validation.Validator{}
	errs, err := validator.Validate(t.Context(), validation.Input{Target: &form, Data: data})
	if err != nil || len(errs) != 0 {
		t.Fatalf("root country did not override sibling: %v, %v", errs, err)
	}
	data["account"] = map[string]any{"country": "US"}
	errs, err = validator.Validate(t.Context(), validation.Input{Target: &form, Data: data})
	messages := errs.Messages("contact.phone")
	if err != nil || len(messages) != 1 || messages[0] != "Invalid contact phone." {
		t.Fatalf("expected localized field failure, got %v, %v", errs, err)
	}
}
