package phone

import (
	"errors"
	"strings"

	pn "github.com/nyaruka/phonenumbers/v2"
)

// Format is a format from PHP's PhoneNumberFormat enumeration.
type Format string

const (
	// E164 is a plus-prefixed international number without spaces or extension.
	E164 Format = "E164"
	// International is a formatted number with its international calling code.
	International Format = "INTERNATIONAL"
	// National is a formatted number as dialed domestically.
	National Format = "NATIONAL"
	// RFC3966 is a telephone URI, including the extension if present.
	RFC3966 Format = "RFC3966"
)

// ErrInvalidFormat means the format is outside PHP's PhoneNumberFormat enumeration.
var ErrInvalidFormat = errors.New("phone: unsupported format")

var formats = map[Format]pn.PhoneNumberFormat{
	E164: pn.E164, International: pn.INTERNATIONAL, National: pn.NATIONAL, RFC3966: pn.RFC3966,
}

// ParseFormat is PHP's normalizeFormat. It accepts a case-insensitive name.
func ParseFormat(name string) (Format, error) {
	format := Format(strings.ToUpper(name))
	if _, found := formats[format]; !found {
		return "", ErrInvalidFormat
	}
	return format, nil
}

// Format is PHP's PhoneNumber::format. Choose a format constant or use
// ParseFormat to resolve a name such as "national".
func (n Number) Format(format Format) (string, error) {
	if n.parsed == nil {
		return "", ErrUnparseable
	}
	f, ok := formats[format]
	if !ok {
		return "", ErrInvalidFormat
	}
	return pn.Format(n.parsed, f), nil
}

// E164 is PHP's formatE164.
func (n Number) E164() (string, error) { return n.Format(E164) }

// International is PHP's formatInternational.
func (n Number) International() (string, error) { return n.Format(International) }

// National is PHP's formatNational.
func (n Number) National() (string, error) { return n.Format(National) }

// RFC3966 is PHP's formatRFC3966.
func (n Number) RFC3966() (string, error) { return n.Format(RFC3966) }

// FormatForCountry is PHP's formatForCountry. It formats the number as dialed
// from the given geographic region.
func (n Number) FormatForCountry(country string) (string, error) {
	region := strings.ToUpper(country)
	if !supportedRegions[region] {
		return "", ErrInvalidCountry
	}
	if n.parsed == nil {
		return "", ErrUnparseable
	}
	return pn.FormatOutOfCountryCallingNumber(n.parsed, region), nil
}

// FormatForMobileDialing is PHP's formatForMobileDialingInCountry. It may
// return an empty string without error when the number cannot be dialed.
func (n Number) FormatForMobileDialing(country string, withFormatting bool) (string, error) {
	region := strings.ToUpper(country)
	if !supportedRegions[region] {
		return "", ErrInvalidCountry
	}
	if n.parsed == nil {
		return "", ErrUnparseable
	}
	return pn.FormatNumberForMobileDialing(n.parsed, region, withFormatting), nil
}

// FormatNumber formats raw input in one call, like PHP's phone helper with a format.
func FormatNumber(raw string, format Format, countries ...string) (string, error) {
	return New(raw, countries...).Format(format)
}
