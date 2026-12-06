package phonemodel_test

import (
	"encoding/json"
	"testing"

	phonemodel "github.com/bowerbird-si/laravel-go-phone/model"
)

func TestCookbookModelRoundTrip(t *testing.T) {
	canonical, err := phonemodel.NewE164("0470 12 34 56", "BE")
	if err != nil {
		t.Fatalf("NewE164 failed: %v", err)
	}

	sqlVal, err := canonical.Value()
	if err != nil || sqlVal != "+32470123456" {
		t.Fatalf("Value() = %v, %v", sqlVal, err)
	}

	var loaded phonemodel.E164
	if err := loaded.Scan(sqlVal); err != nil {
		t.Fatalf("Scan failed: %v", err)
	}

	raw := phonemodel.Raw("0470 12 34 56")
	resolved, err := raw.Number("BE")
	if err != nil || resolved.String() != "+32470123456" {
		t.Fatalf("Raw.Number = %q, %v", resolved, err)
	}

	record := struct {
		Phone   phonemodel.E164 `json:"phone"`
		Raw     *phonemodel.Raw `json:"raw"`
		Country string          `json:"country"`
	}{Phone: loaded, Raw: &raw, Country: "BE"}

	encoded, err := json.Marshal(record)
	if err != nil {
		t.Fatalf("json.Marshal failed: %v", err)
	}
	want := `{"phone":"+32470123456","raw":"0470 12 34 56","country":"BE"}`
	if string(encoded) != want {
		t.Fatalf("json = %s, want %s", encoded, want)
	}
}
