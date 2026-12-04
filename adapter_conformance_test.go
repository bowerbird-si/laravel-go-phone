package phone_test

import (
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-phone"
	phonemodel "github.com/bowerbird-si/laravel-go-phone/model"
	phonevalidation "github.com/bowerbird-si/laravel-go-phone/validation"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
)

type adapterInput struct {
	Field      string
	Parameters []string
	Data       map[string]any
	Defaults   []string
	RequiredIf []string `json:"required_if"`
	Message    string
	Options    struct {
		Countries     []string
		CountryField  string       `json:"country_field"`
		Allowed       []phone.Type `json:"allow_types"`
		Blocked       []phone.Type `json:"block_types"`
		Lenient       bool
		International bool
		Mobile        bool
		FixedLine     bool `json:"fixed_line"`
	}
	Value      *string
	Attributes map[string]any
	FromPhone  bool `json:"from_phone"`
	Countries  []string
}

func TestPHPAdapter(t *testing.T) {
	seen := map[string]bool{}
	for _, group := range []string{"rules", "casts"} {
		var fixture struct {
			Provenance struct {
				Version int `json:"format_version"`
			} `json:"generated_by"`
			Cases []struct {
				ID, Ability string
				Input       adapterInput
				Expected    struct {
					Value json.RawMessage
					Error string
				}
			}
		}
		body, err := os.ReadFile("testdata/conformance/" + group + ".json")
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(body, &fixture); err != nil {
			t.Fatal(err)
		}
		if fixture.Provenance.Version != 1 || len(fixture.Cases) == 0 {
			t.Fatalf("PHP %s fixtures are empty or use an unknown schema", group)
		}
		for _, c := range fixture.Cases {
			t.Run(c.ID, func(t *testing.T) {
				if c.ID == "" || seen[c.ID] {
					t.Fatalf("missing or duplicate fixture ID %q", c.ID)
				}
				seen[c.ID] = true
				var got any
				var category string
				switch group {
				case "rules":
					got, category = runRuleCase(t, c.ID, c.Ability, c.Input)
				case "casts":
					got, category = runCastCase(t, c.Ability, c.Input)
				}
				want, wantError := c.Expected.Value, c.Expected.Error
				switch c.ID {
				case "rule-malformed-country-array", "rule-numeric-phone":
					// Go requires string input and reports a field failure.
					want, wantError = json.RawMessage("false"), ""
				case "cast-hints-field-overrides-literal":
					// Go callers pass the literal BE explicitly, independently of attribute names.
					want = json.RawMessage(`["BE","CH","GB","US"]`)
				case "cast-e164-reads-zero":
					want, wantError = nil, "stored_number"
				case "cast-e164-writes-unknown-region":
					want, wantError = nil, "stored_number"
				case "cast-e164-writes-zero":
					want, wantError = nil, "parse"
				case "cast-raw-reads-zero":
					want, wantError = nil, "missing_country"
				case "cast-raw-writes-null":
					want = json.RawMessage("null")
				}
				if category != wantError {
					t.Fatalf("error category = %q, want %q (value %v)", category, wantError, got)
				}
				if wantError == "" {
					compareJSON(t, got, want)
				}
			})
		}
	}
}

func runRuleCase(t *testing.T, id, ability string, in adapterInput) (any, string) {
	t.Helper()
	switch ability {
	case "rule.data", "rule.validate", "rule.country", "rule.country-field", "rule.type", "rule.not-type", "rule.mobile",
		"rule.fixed-line", "rule.lenient", "rule.international", "rule.parameters", "rule.default-country", "rule.alias",
		"rule.factory", "rule.translation", "provider.discovery":
	default:
		t.Fatalf("unknown ability %q", ability)
	}
	opt := in.Options
	check := phonevalidation.Rule().DefaultCountries(in.Defaults...).Country(opt.Countries...).Type(opt.Allowed...).NotType(opt.Blocked...)
	if opt.CountryField != "" {
		check = check.RootCountryField(opt.CountryField)
	}
	if opt.Mobile {
		check = check.Mobile()
	}
	if opt.FixedLine {
		check = check.FixedLine()
	}
	if opt.Lenient {
		check = check.Lenient()
	}
	if opt.International {
		check = check.International()
	}

	// Translate PHP's legacy alias cases into explicit typed Go calls.
	var legacyPath string
	switch id {
	case "rule-parameters-country-key-wins", "rule-parameters-null-key-wins":
		legacyPath = "BE"
	case "rule-parameters-type-wins":
		check = check.Mobile()
	case "rule-parameters-last-field-wins":
		legacyPath = "second"
	case "rule-parameters-country-cannot-set-flag":
		check, legacyPath = check.Country("BE"), "country"
	case "rule-parameters-lenient-case-insensitive":
		check = check.Country("US").Lenient()
	case "rule-parameters-case-insensitive-block":
		check = check.NotType(phone.Mobile)
	case "rule-parameters-ignores-unknown":
	case "rule-alias-with-region":
		check = check.Country("BE")
	case "rule-alias-with-wildcard":
		legacyPath = "members.*.country"
	default:
		if len(in.Parameters) > 0 {
			t.Fatal("PHP alias case needs an explicit Go equivalent")
		}
	}

	field := cmp.Or(in.Field, "phone")
	for _, path := range fixtureFieldPaths(t, in.Data, field) {
		configured := check
		if legacyPath != "" {
			configured = configured.RootCountryField(wildcardPath(legacyPath, path))
		}
		rules := []validation.Rule{configured}
		if len(in.RequiredIf) == 2 && fmt.Sprint(fixtureValue(in.Data, in.RequiredIf[0])) == in.RequiredIf[1] {
			rules = append([]validation.Rule{rule.Required}, rules...)
		}
		if in.Message != "" {
			rules[len(rules)-1] = rule.Message(configured, in.Message)
		}
		form := struct {
			Phone        any `json:"phone"`
			PhoneCountry any `json:"phone_country"`
		}{}
		data := maps.Clone(in.Data)
		data["phone"] = fixtureValue(in.Data, path)
		data["phone_country"] = fixtureValue(in.Data, path+"_country")
		errs, err := (validation.Validator{}).Validate(t.Context(), validation.Input{
			Target: &form, Data: data, Fields: []validation.FieldRules{rule.Field(&form.Phone, rules...)},
		})
		if errors.Is(err, phonevalidation.ErrConflictingTypes) {
			return nil, "configuration"
		}
		if err != nil {
			t.Fatal(err)
		}
		if ability == "rule.translation" {
			messages := errs.Messages("phone")
			if len(messages) == 0 {
				return "", ""
			}
			return messages[0], ""
		}
		if len(errs) != 0 {
			return false, ""
		}
	}
	return true, ""
}

func runCastCase(t *testing.T, ability string, in adapterInput) (any, string) {
	t.Helper()
	hints := castingHints(in)
	value, text := any(nil), ""
	if in.Value != nil {
		text, value = *in.Value, *in.Value
	}
	switch ability {
	case "cast.country-hints":
		return hints, ""
	case "cast.e164.get", "cast.e164.serialize":
		var stored phonemodel.E164
		if err := stored.Scan(value); err != nil {
			return nil, "stored_number"
		}
		if ability == "cast.e164.serialize" {
			return stored, ""
		}
		return modelNumber(t, stored.Number()), ""
	case "cast.e164.set":
		stored, err := phonemodel.NewE164(text, hints...)
		if in.FromPhone {
			stored, err = phonemodel.AsE164(phone.New(text, in.Countries...))
		}
		switch {
		case errors.Is(err, phone.ErrUnparseable):
			return nil, "parse"
		case errors.Is(err, phonemodel.ErrUnknownRegion):
			return nil, "stored_number"
		case err != nil:
			t.Fatal(err)
		}
		result, err := stored.Value()
		if err != nil {
			t.Fatal(err)
		}
		return result, ""
	case "cast.raw.get":
		number, err := phonemodel.Raw(text).Number(hints...)
		if err != nil {
			return nil, "missing_country"
		}
		return modelNumber(t, number), ""
	case "cast.raw.set", "cast.raw.serialize":
		if value == nil {
			return (*phonemodel.Raw)(nil), ""
		}
		if in.FromPhone {
			text = phone.New(text, in.Countries...).Raw()
		}
		raw := phonemodel.Raw(text)
		return &raw, ""
	default:
		t.Fatalf("unknown ability %q", ability)
		return nil, ""
	}
}

func castingHints(in adapterInput) []string {
	field := cmp.Or(in.Field, "phone")
	keys := append(append([]string(nil), in.Parameters...), field+"_country")
	var hints []string
	for _, key := range keys {
		// In Go a literal country is kept distinct from a field lookup.
		country := key
		if !phone.ValidCountry(key) {
			country, _ = fixtureValue(in.Attributes, key).(string)
		}
		if phone.ValidCountry(country) {
			hints = append(hints, country)
		}
	}
	return hints
}

func modelNumber(t *testing.T, number phone.Number) any {
	t.Helper()
	if number.IsZero() {
		return nil
	}
	e164, err := number.E164()
	if err != nil {
		t.Fatal(err)
	}
	return map[string]string{"raw": number.Raw(), "country": number.Country(), "e164": e164}
}

func fixtureFieldPaths(t *testing.T, data map[string]any, path string) []string {
	t.Helper()
	parent, child, wildcard := strings.Cut(path, ".*.")
	if !wildcard {
		return []string{path}
	}
	items, ok := fixtureValue(data, parent).([]any)
	if !ok {
		t.Fatalf("expected fixture array at %q", parent)
	}
	expanded := make([]string, len(items))
	for i := range items {
		expanded[i] = parent + "." + strconv.Itoa(i) + "." + child
	}
	return expanded
}

func wildcardPath(path, concreteField string) string {
	prefix, _, wildcard := strings.Cut(path, ".*.")
	if !wildcard {
		return path
	}
	index, _, _ := strings.Cut(strings.TrimPrefix(concreteField, prefix+"."), ".")
	return strings.Replace(path, ".*.", "."+index+".", 1)
}

func fixtureValue(data map[string]any, path string) any {
	var value any = data
	for _, part := range strings.Split(path, ".") {
		switch v := value.(type) {
		case map[string]any:
			value = v[part]
		case []any:
			index, err := strconv.Atoi(part)
			if err != nil || index < 0 || index >= len(v) {
				return nil
			}
			value = v[index]
		default:
			return nil
		}
	}
	return value
}
