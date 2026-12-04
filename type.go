package phone

import (
	"errors"
	"slices"
	"strings"

	pn "github.com/nyaruka/phonenumbers/v2"
)

// Type is a type name from PHP's PhoneNumberType enumeration.
type Type string

const (
	// FixedLine identifies fixed-line numbers.
	FixedLine Type = "FIXED_LINE"
	// Mobile identifies mobile numbers.
	Mobile Type = "MOBILE"
	// FixedLineOrMobile covers ranges where the two types cannot be distinguished.
	FixedLineOrMobile Type = "FIXED_LINE_OR_MOBILE"
	// TollFree identifies freephone numbers.
	TollFree Type = "TOLL_FREE"
	// PremiumRate identifies premium-rate numbers.
	PremiumRate Type = "PREMIUM_RATE"
	// SharedCost identifies shared-cost numbers.
	SharedCost Type = "SHARED_COST"
	// VoIP identifies voice-over-IP numbers.
	VoIP Type = "VOIP"
	// PersonalNumber identifies personal numbers that can route calls.
	PersonalNumber Type = "PERSONAL_NUMBER"
	// Pager identifies pager numbers.
	Pager Type = "PAGER"
	// UAN identifies universal access numbers.
	UAN Type = "UAN"
	// Voicemail identifies voice-mail access numbers.
	Voicemail Type = "VOICEMAIL"
	// Unknown identifies numbers that match no known type.
	Unknown Type = "UNKNOWN"
	// Emergency is a PHP type name for short emergency codes.
	Emergency Type = "EMERGENCY"
	// ShortCode is a PHP type name for short numbers.
	ShortCode Type = "SHORT_CODE"
	// StandardRate is a PHP type name for short numbers charged at standard rate.
	StandardRate Type = "STANDARD_RATE"
)

// ErrInvalidType means the type is outside PHP's PhoneNumberType enumeration.
var ErrInvalidType = errors.New("phone: unsupported number type")

var numberTypes = [...]Type{
	pn.FIXED_LINE: FixedLine, pn.MOBILE: Mobile, pn.FIXED_LINE_OR_MOBILE: FixedLineOrMobile,
	pn.TOLL_FREE: TollFree, pn.PREMIUM_RATE: PremiumRate, pn.SHARED_COST: SharedCost,
	pn.VOIP: VoIP, pn.PERSONAL_NUMBER: PersonalNumber, pn.PAGER: Pager, pn.UAN: UAN,
	pn.VOICEMAIL: Voicemail, pn.UNKNOWN: Unknown,
}

// ParseType is PHP's normalizeType. It accepts a case-insensitive name.
func ParseType(name string) (Type, error) {
	t := Type(strings.ToUpper(name))
	if slices.Contains(numberTypes[:], t) || t == Emergency || t == ShortCode || t == StandardRate {
		return t, nil
	}
	return "", ErrInvalidType
}

// Type is PHP's getType. For a parseable value outside a known range, it
// returns Unknown without an error.
func (n Number) Type() (Type, error) {
	if n.parsed == nil {
		return "", ErrUnparseable
	}
	return numberTypes[pn.GetNumberType(n.parsed)], nil
}

// IsType is PHP's isOfType. FixedLine and Mobile also match FixedLineOrMobile.
func (n Number) IsType(types ...Type) (bool, error) {
	t, parseErr := n.Type()
	match := false
	for _, typ := range types {
		normalized, err := ParseType(string(typ))
		if err != nil {
			return false, err
		}
		match = match || t == normalized || t == FixedLineOrMobile && (normalized == FixedLine || normalized == Mobile)
	}
	return match, parseErr
}
