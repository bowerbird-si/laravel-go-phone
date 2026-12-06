package phone_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-phone"
)

func MaskNumber(n phone.Number) (string, error) {
	e164, err := n.E164()
	if err != nil {
		return "", err
	}
	if len(e164) <= 4 {
		return e164, nil
	}
	return strings.Repeat("*", len(e164)-4) + e164[len(e164)-4:], nil
}

func TestCookbookDialingAndHelper(t *testing.T) {
	support, err := phone.Parse("+32 2 555 01 99")
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	if got, err := support.International(); err != nil || got != "+32 2 555 01 99" {
		t.Fatalf("International() = %q, %v", got, err)
	}
	if got, err := support.FormatForCountry("NL"); err != nil || got != "00 32 2 555 01 99" {
		t.Fatalf("FormatForCountry(NL) = %q, %v", got, err)
	}
	if got, err := support.FormatForCountry("US"); err != nil || got != "011 32 2 555 01 99" {
		t.Fatalf("FormatForCountry(US) = %q, %v", got, err)
	}
	if got, err := support.FormatForMobileDialing("NL", true); err != nil || got != "+32 2 555 01 99" {
		t.Fatalf("FormatForMobileDialing(NL) = %q, %v", got, err)
	}
	if got, err := support.RFC3966(); err != nil || got != "tel:+32-2-555-01-99" {
		t.Fatalf("RFC3966() = %q, %v", got, err)
	}

	mobile, err := phone.Parse("0470 12 34 56", "BE")
	if err != nil {
		t.Fatalf("parse mobile failed: %v", err)
	}
	masked, err := MaskNumber(mobile)
	if err != nil || masked != "********3456" {
		t.Fatalf("MaskNumber() = %q, %v", masked, err)
	}
}

func Example_dialingFromAbroad() {
	support, _ := phone.Parse("+32 2 555 01 99")
	fromNL, _ := support.FormatForCountry("NL")
	fromUS, _ := support.FormatForCountry("US")
	fmt.Println(fromNL)
	fmt.Println(fromUS)
	// Output:
	// 00 32 2 555 01 99
	// 011 32 2 555 01 99
}
