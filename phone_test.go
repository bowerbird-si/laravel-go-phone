package phone_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-phone"
)

func TestCountryResolution(t *testing.T) {
	tests := []struct {
		name, input, region, canonical string
		hints                          []string
		lenient, valid, possible       bool
	}{
		{name: "international wins", input: "+32470123456", region: "BE", canonical: "+32470123456", hints: []string{"US"}, valid: true, possible: true},
		{name: "prefixed international", input: "US+3212345678", region: "BE", canonical: "+3212345678", valid: true, possible: true},
		{name: "unknown NANPA region", input: "+12005550123", canonical: "+12005550123", hints: []string{"US"}, possible: true},
		{name: "non-geographic", input: "+80012345678", region: "001", canonical: "+80012345678", valid: true, possible: true},
		{name: "strict skips possible region", input: "012345678", region: "BE", canonical: "+3212345678", hints: []string{"NL", "be"}, valid: true, possible: true},
		{name: "lenient uses possible region", input: "012345678", region: "NL", canonical: "+3112345678", hints: []string{"NL", "be"}, lenient: true, valid: true, possible: true},
		{name: "lenient IDD", input: "003212345678", region: "NL", canonical: "+3212345678", hints: []string{"NL"}, lenient: true, valid: true, possible: true},
		{name: "Arabic digits", input: "٠٤٧٠١٢٣٤٥٦", region: "BE", canonical: "+32470123456", hints: []string{"invalid", "be"}, valid: true, possible: true},
		{name: "missing hint", input: "0470123456"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			n := phone.New(tt.input, tt.hints...).WithLeniency(tt.lenient)
			got, err := n.E164()
			if got != tt.canonical || (err != nil) != (tt.canonical == "") {
				t.Fatalf("E164() = %q, %v", got, err)
			}
			if n.Country() != tt.region || n.Valid() != tt.valid || n.Possible() != tt.possible {
				t.Fatalf("country = %q, valid = %t, possible = %t", n.Country(), n.Valid(), n.Possible())
			}
		})
	}
}

func TestCountryMembershipDoesNotChangeNumber(t *testing.T) {
	hints := []string{"NL", "BE"}
	n := phone.New("012345678", hints...)
	hints[0] = "US"
	lenient := n.WithLeniency(true)
	if n.Country() != "BE" || lenient.Country() != "NL" || !lenient.InCountry("be") {
		t.Fatalf("strict country = %q, lenient country = %q, lenient matches BE = %t", n.Country(), lenient.Country(), lenient.InCountry("be"))
	}
	national := phone.New("0612345678", "NL")
	if !national.InCountry("FR") || national.Country() != "NL" {
		t.Fatal("national membership did not resolve under the requested region")
	}
	if !phone.New("+80012345678").InCountry("001") || phone.ValidCountry("001") {
		t.Fatal("non-geographic membership and geographic hints must be distinct")
	}
	if !phone.ValidCountry("ac") || phone.ValidCountry("AQ") {
		t.Fatal("country support must follow libphonenumber metadata")
	}
}

func TestFormattingAndEquality(t *testing.T) {
	n := phone.New("tel:+32-12-34-56-78;ext=42")
	for _, tt := range []struct {
		format phone.Format
		want   string
	}{
		{phone.E164, "+3212345678"},
		{phone.National, "012 34 56 78 ext. 42"},
		{phone.International, "+32 12 34 56 78 ext. 42"},
		{phone.RFC3966, "tel:+32-12-34-56-78;ext=42"},
	} {
		f, err := phone.ParseFormat(strings.ToLower(string(tt.format)))
		if err != nil {
			t.Fatal(err)
		}
		got, err := n.Format(f)
		if got != tt.want || err != nil {
			t.Errorf("%s = %q, %v", f, got, err)
		}
	}
	if _, err := n.Format("unsupported"); !errors.Is(err, phone.ErrInvalidFormat) {
		t.Fatalf("invalid format error = %v", err)
	}
	if !n.Equal(phone.New("012 34 56 78 ext 43", "BE")) || !n.NotEqual(phone.New("45678")) {
		t.Fatal("comparison did not follow E.164 equality")
	}
	origin, err := phone.New("+3212345678").FormatForCountry("us")
	if origin != "011 32 12 34 56 78" || err != nil {
		t.Fatalf("out-of-country format = %q, %v", origin, err)
	}
	mobile, err := n.FormatForMobileDialing("be", false)
	if mobile != "012345678" || err != nil {
		t.Fatalf("mobile dialing format = %q, %v", mobile, err)
	}
	if _, err := n.FormatForCountry("not a region"); !errors.Is(err, phone.ErrInvalidCountry) {
		t.Fatalf("invalid region error = %v", err)
	}
}

func TestNumberTypes(t *testing.T) {
	n := phone.New("+12125550123")
	typ, err := n.Type()
	if typ != phone.FixedLineOrMobile || err != nil {
		t.Fatalf("type = %q, %v", typ, err)
	}
	for _, candidate := range []phone.Type{phone.FixedLine, phone.Mobile, phone.FixedLineOrMobile} {
		match, err := n.IsType(candidate)
		if !match || err != nil {
			t.Errorf("match %s = %t, %v", candidate, match, err)
		}
	}
	if _, err := n.IsType(phone.Mobile, "bad"); !errors.Is(err, phone.ErrInvalidType) {
		t.Fatalf("invalid type error = %v", err)
	}
	for _, want := range []phone.Type{phone.Emergency, phone.ShortCode, phone.StandardRate, phone.Voicemail} {
		got, err := phone.ParseType(strings.ToLower(string(want)))
		if got != want || err != nil {
			t.Errorf("ParseType(%s) = %q, %v", want, got, err)
		}
	}
}

func TestSerializationAndDisplay(t *testing.T) {
	n := phone.New("012 34 56 78", "BE")
	encoded, err := json.Marshal(n)
	if string(encoded) != `"+3212345678"` || err != nil {
		t.Fatalf("JSON = %q, %v", encoded, err)
	}
	text, err := n.MarshalText()
	if string(text) != "+3212345678" || err != nil {
		t.Fatalf("text = %q, %v", text, err)
	}
	var decoded phone.Number
	if err := json.Unmarshal(encoded, &decoded); err != nil || !decoded.Equal(n) {
		t.Fatalf("decoded = %v, %v", decoded, err)
	}
	if err := json.Unmarshal([]byte(`"012345678"`), &decoded); !errors.Is(err, phone.ErrUnparseable) || !decoded.Equal(n) {
		t.Fatalf("invalid decode changed the number: %v, %v", decoded, err)
	}
	if err := json.Unmarshal([]byte("null"), &decoded); err != nil || !decoded.IsZero() {
		t.Fatalf("null decode = %v, %v", decoded, err)
	}
	invalid := phone.New("45678", "BE")
	if invalid.Raw() != "45678" || invalid.String() != "45678" || invalid.Valid() {
		t.Fatal("unparseable number lost its original text")
	}
	if _, err := json.Marshal(invalid); !errors.Is(err, phone.ErrUnparseable) {
		t.Fatalf("unparseable JSON error = %v", err)
	}
	if _, err := json.Marshal(phone.New("")); !errors.Is(err, phone.ErrUnparseable) {
		t.Fatalf("empty explicit number JSON error = %v", err)
	}
}

func TestNotEqualIsFalseForEquivalentNumbers(t *testing.T) {
	n := phone.New("+32470123456")
	if n.NotEqual(phone.New("0470 12 34 56", "BE")) {
		t.Fatal("NotEqual reported distinct numbers for identical E.164 values")
	}
}

func TestParserDifferencesFromPHP(t *testing.T) {
	// PHP 6.1.0 rejects Devanagari digits. The Go backend accepts them.
	n, err := phone.Parse("+३२४७०१२३४५६")
	if err != nil || n.Country() != "BE" || !n.Valid() || n.String() != "+32470123456" {
		t.Fatalf("normalized Devanagari input = %v, %v", n, err)
	}

	// PHP accepts this 102-character input. The Go backend checks the byte
	// length before trimming, so the 270 bytes of padding exceed its limit.
	input := "+32470123456" + strings.Repeat("　", 90)
	n = phone.New(input)
	if n.Country() != "" || n.Valid() || n.Raw() != input {
		t.Fatal("overlong input should remain raw without a resolved region")
	}
	if _, err := n.E164(); !errors.Is(err, phone.ErrUnparseable) {
		t.Fatalf("overlong input error = %v", err)
	}
}
