package phone

import (
	"errors"
	"slices"
	"strings"

	pn "github.com/nyaruka/phonenumbers/v2"
)

// ErrUnparseable means libphonenumber could not parse the input using the supplied hints.
var ErrUnparseable = errors.New("phone: cannot parse number")

// ErrInvalidCountry means a dialing origin is not a supported geographic region.
var ErrInvalidCountry = errors.New("phone: unsupported dialing country")

// Number is the Go equivalent of PHP's PhoneNumber. It keeps the original
// input, and is safe to copy and share. The zero value represents absence.
type Number struct {
	raw     string
	hints   []string
	parsed  *pn.PhoneNumber
	region  string
	lenient bool
	present bool
}

// New wraps raw text like PHP's PhoneNumber constructor. Use Parse to get a
// parse error up front, or New to retain the text for display on failure.
func New(raw string, countries ...string) Number {
	n := Number{raw: raw, hints: slices.Clone(countries), present: true}
	n.resolve()
	return n
}

// Parse constructs a Number and reports whether it can be parsed. A parseable
// value may still fail Valid. Country hints are tried in order for national input.
func Parse(raw string, countries ...string) (Number, error) {
	n := New(raw, countries...)
	if n.parsed == nil {
		return Number{}, ErrUnparseable
	}
	return n, nil
}

// WithLeniency is the value-copy equivalent of PHP's lenient method. In lenient
// mode, national region selection and Valid use the possibility test.
func (n Number) WithLeniency(enable bool) Number {
	if n.present && n.lenient != enable {
		n.lenient = enable
		n.resolve()
	}
	return n
}

func (n *Number) resolve() {
	n.parsed, n.region = resolve(n.raw, n.hints, n.lenient)
}

func resolve(raw string, countries []string, lenient bool) (*pn.PhoneNumber, string) {
	if parsed, err := pn.Parse(raw, ""); err == nil {
		return parsed, pn.GetRegionCodeForNumber(parsed)
	}

	for _, hint := range countries {
		region := strings.ToUpper(hint)
		if !supportedRegions[region] {
			continue
		}
		candidate, err := pn.Parse(raw, region)
		if err != nil {
			continue
		}
		if lenient {
			if pn.IsPossibleNumber(candidate) {
				return candidate, region
			}
			continue
		}
		if pn.IsValidNumberForRegion(candidate, region) {
			detected := pn.GetRegionCodeForNumber(candidate)
			if detected == region {
				return candidate, region
			}
			// PHP uses the detected region as the default for its final parse.
			parsed, err := pn.Parse(raw, detected)
			if err != nil {
				return nil, detected
			}
			return parsed, detected
		}
	}
	return nil, ""
}

var supportedRegions = pn.GetSupportedRegions()

// ValidCountry accepts the same supported, case-insensitive region codes as
// PHP's isValidCountry. The non-geographic region "001" is not a geographic hint.
func ValidCountry(country string) bool {
	return supportedRegions[strings.ToUpper(country)]
}

// Country is PHP's getCountry. It returns an empty string when the region
// cannot be determined, or "001" for global services.
func (n Number) Country() string { return n.region }

// InCountry is PHP's isOfCountry. It resolves the original text again with
// the supplied hints, then checks whether the detected region is among them.
func (n Number) InCountry(countries ...string) bool {
	_, region := resolve(n.raw, countries, n.lenient)
	return region != "" && slices.ContainsFunc(countries, func(hint string) bool {
		return strings.EqualFold(region, hint)
	})
}

// Valid is PHP's isValid. Strict mode checks the number in its selected region.
// Lenient mode checks whether its length is possible for the numbering plan.
func (n Number) Valid() bool {
	if n.lenient {
		return n.Possible()
	}
	return n.parsed != nil && pn.IsValidNumberForRegion(n.parsed, n.region)
}

// Possible checks the libphonenumber length rules, as in PHP's lenient isValid.
func (n Number) Possible() bool {
	return n.parsed != nil && pn.IsPossibleNumber(n.parsed)
}

// Raw is PHP's getRawNumber. It returns the original text without normalization.
func (n Number) Raw() string { return n.raw }

// IsZero reports whether n is the zero value and represents absence.
func (n Number) IsZero() bool {
	return !n.present
}

// Equal is PHP's equals. It compares E.164 values, ignoring extensions.
// An unparseable value never matches, including another copy of itself.
func (n Number) Equal(other Number) bool {
	left, err := n.E164()
	if err != nil {
		return false
	}
	right, err := other.E164()
	return err == nil && left == right
}

// NotEqual is PHP's notEquals. It returns the inverse of Equal.
func (n Number) NotEqual(other Number) bool { return !n.Equal(other) }

// String is PHP's __toString. It returns E.164 or the original input on a parse error.
func (n Number) String() string {
	formatted, err := n.E164()
	if err != nil {
		return n.raw
	}
	return formatted
}
