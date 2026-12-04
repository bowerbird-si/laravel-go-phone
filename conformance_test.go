package phone_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"reflect"
	"testing"

	"github.com/bowerbird-si/laravel-go-phone"
	pn "github.com/nyaruka/phonenumbers/v2"
	"github.com/nyaruka/phonenumbers/v2/metadata"
)

type fixtureStrings []string

func (s *fixtureStrings) UnmarshalJSON(data []byte) error {
	if bytes.HasPrefix(data, []byte(`"`)) {
		var value string
		if err := json.Unmarshal(data, &value); err != nil {
			return err
		}
		*s = []string{value}
		return nil
	}
	return json.Unmarshal(data, (*[]string)(s))
}

type coreInput struct {
	Number         string
	Countries      fixtureStrings
	Match          fixtureStrings
	Types          fixtureStrings
	Country        string
	Type           string
	Format         string
	Origin         string
	Lenient        bool
	Enable         *bool
	WithFormatting bool `json:"with_formatting"`
	Other          string
	OtherCountries fixtureStrings `json:"other_countries"`
	NumericCheck   bool           `json:"numeric_check"`
}

func TestPHPCore(t *testing.T) {
	var fixture struct {
		Provenance struct {
			Version  int `json:"format_version"`
			Packages map[string]string
		} `json:"generated_by"`
		Cases []struct {
			ID, Ability string
			Input       coreInput
			Expected    struct {
				Value json.RawMessage
				Error string
			}
		}
	}
	body, err := os.ReadFile("testdata/conformance/core.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(body, &fixture); err != nil {
		t.Fatal(err)
	}
	if fixture.Provenance.Version != 1 || len(fixture.Cases) == 0 {
		t.Fatal("PHP core fixture set is empty or uses an unknown schema")
	}
	if version := fixture.Provenance.Packages["giggsey/libphonenumber-for-php-lite"]; "v"+version != metadata.Version {
		t.Fatalf("metadata versions differ: PHP %s, Go %s", version, metadata.Version)
	}
	seen := map[string]bool{}
	for _, c := range fixture.Cases {
		t.Run(c.ID, func(t *testing.T) {
			if c.ID == "" || seen[c.ID] {
				t.Fatalf("missing or duplicate fixture ID %q", c.ID)
			}
			seen[c.ID] = true
			value, err := runCoreCase(t, c.Ability, c.Input)
			if c.Expected.Error != "" {
				var actual string
				switch {
				case errors.Is(err, phone.ErrUnparseable):
					actual = "parse"
				case errors.Is(err, phone.ErrInvalidCountry), errors.Is(err, phone.ErrInvalidFormat), errors.Is(err, phone.ErrInvalidType):
					actual = "invalid_argument"
				}
				if actual != c.Expected.Error {
					t.Fatalf("error = %v, want %s", err, c.Expected.Error)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			expected := c.Expected.Value
			if c.ID == "json-numeric-option" && c.Input.NumericCheck {
				// Go keeps the E.164 plus sign and always emits a JSON string.
				expected = json.RawMessage(`"\"+16502530000\""`)
			}
			compareJSON(t, value, expected)
		})
	}
}

func runCoreCase(t *testing.T, ability string, in coreInput) (any, error) {
	t.Helper()
	n := phone.New(in.Number, in.Countries...).WithLeniency(in.Lenient)
	switch ability {
	case "number.construct":
		return map[string]any{"raw": n.Raw(), "country": countryOrNil(n)}, nil
	case "number.country":
		return countryOrNil(n), nil
	case "number.is-of-country":
		return map[string]any{"matches": n.InCountry(in.Match...), "country_after": countryOrNil(n)}, nil
	case "number.valid-country":
		return phone.ValidCountry(in.Country), nil
	case "number.type":
		return n.Type()
	case "number.is-of-type":
		types := make([]phone.Type, len(in.Types))
		for i, typ := range in.Types {
			types[i] = phone.Type(typ)
		}
		return n.IsType(types...)
	case "number.normalize-type":
		return phone.ParseType(in.Type)
	case "number.format":
		format, err := phone.ParseFormat(in.Format)
		if err != nil {
			return nil, err
		}
		return n.Format(format)
	case "number.normalize-format":
		return phone.ParseFormat(in.Format)
	case "number.format-e164":
		return n.E164()
	case "number.format-international":
		return n.International()
	case "number.format-national":
		return n.National()
	case "number.format-rfc3966":
		return n.RFC3966()
	case "number.format-from-country":
		return n.FormatForCountry(in.Origin)
	case "number.format-mobile-dialing":
		return n.FormatForMobileDialing(in.Origin, in.WithFormatting)
	case "number.valid":
		return n.Valid(), nil
	case "number.lenient":
		return n.WithLeniency(in.Enable == nil || *in.Enable).Valid(), nil
	case "number.equals":
		return n.Equal(phone.New(in.Other, in.OtherCountries...)), nil
	case "number.not-equals":
		return n.NotEqual(phone.New(in.Other, in.OtherCountries...)), nil
	case "number.raw":
		return n.Raw(), nil
	case "number.libphone-object":
		uri, err := n.RFC3966()
		if err != nil {
			return nil, err
		}
		parsed, err := pn.Parse(uri, "")
		if err != nil {
			return nil, err
		}
		return map[string]any{"calling_code": parsed.GetCountryCode(), "national": pn.GetNationalSignificantNumber(parsed), "extension": parsed.GetExtension()}, nil
	case "number.to-json":
		output, err := json.Marshal(n)
		return string(output), err
	case "number.json-serialize":
		output, err := n.MarshalJSON()
		if err != nil {
			return nil, err
		}
		var number string
		err = json.Unmarshal(output, &number)
		return number, err
	case "number.serialize":
		text, err := n.MarshalText()
		return map[string]string{"number": string(text)}, err
	case "number.unserialize":
		text, err := n.MarshalText()
		if err != nil {
			return nil, err
		}
		var roundTrip phone.Number
		if err := roundTrip.UnmarshalText(text); err != nil {
			return nil, err
		}
		return roundTrip.Raw(), nil
	case "number.display":
		return n.String(), nil
	case "helper.phone":
		if in.Format == "" {
			return map[string]any{"raw": n.Raw(), "country": countryOrNil(n)}, nil
		}
		format, err := phone.ParseFormat(in.Format)
		if err != nil {
			return nil, err
		}
		return phone.FormatNumber(in.Number, format, in.Countries...)
	default:
		t.Fatalf("unknown ability %q", ability)
		return nil, nil
	}
}

func countryOrNil(n phone.Number) any {
	if country := n.Country(); country != "" {
		return country
	}
	return nil
}

func compareJSON(t *testing.T, got any, want json.RawMessage) {
	t.Helper()
	encoded, err := json.Marshal(got)
	if err != nil {
		t.Fatal(err)
	}
	var actual, expected any
	if err := json.Unmarshal(encoded, &actual); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(want, &expected); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("got %s, want %s", encoded, want)
	}
}
