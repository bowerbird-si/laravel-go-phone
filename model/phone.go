// Package phonemodel provides raw and E.164 model fields for Laravel for Go.
package phonemodel

import (
	"bytes"
	"database/sql"
	"database/sql/driver"
	"encoding/json"
	"errors"

	"github.com/bowerbird-si/laravel-go-phone"
)

// ErrUnknownRegion means a value cannot be converted to a model phone number
// without a known region.
var ErrUnknownRegion = errors.New("phone: no region for model phone number")

// ErrInvalidStorageValue means a driver returned a value other than text or NULL.
var ErrInvalidStorageValue = errors.New("phone: expected text or NULL from storage")

// E164 is the model field corresponding to PHP's E164PhoneNumberCast. Its
// zero value writes SQL NULL and marshals as JSON null.
type E164 struct {
	number phone.Number
}

var (
	_ sql.Scanner   = (*E164)(nil)
	_ driver.Valuer = E164{}
)

// NewE164 parses text for an E.164 model field. Pass national country hints in
// order. Empty text represents absence.
func NewE164(raw string, countries ...string) (E164, error) {
	if raw == "" {
		return E164{}, nil
	}
	parsed, err := phone.Parse(raw, countries...)
	if err != nil {
		return E164{}, err
	}
	return AsE164(parsed)
}

// AsE164 converts an existing number for model storage. A stored value must
// have a region so that a later read can resolve it.
func AsE164(n phone.Number) (E164, error) {
	if n.IsZero() {
		return E164{}, nil
	}
	canonical, err := n.E164()
	if err != nil {
		return E164{}, err
	}
	// A lenient national hint can be present without an independently
	// detectable region on the E.164 value that will be read back.
	if phone.New(canonical).Country() == "" {
		return E164{}, ErrUnknownRegion
	}
	return E164{number: n}, nil
}

// Number returns the wrapped phone number. Its zero value means SQL NULL.
func (e E164) Number() phone.Number { return e.number }

// IsZero reports whether e represents absence.
func (e E164) IsZero() bool { return e.number.IsZero() }

// Scan reads a stored international phone number or NULL. Legacy empty
// strings are also treated as absent. On error the existing value is retained.
func (e *E164) Scan(value any) error {
	var text string
	switch v := value.(type) {
	case nil:
	case string:
		text = v
	case []byte:
		text = string(v)
	default:
		return ErrInvalidStorageValue
	}
	parsed, err := NewE164(text)
	if errors.Is(err, phone.ErrUnparseable) {
		return ErrUnknownRegion
	}
	if err != nil {
		return err
	}
	*e = parsed
	return nil
}

// Value writes canonical E.164 text or SQL NULL.
func (e E164) Value() (driver.Value, error) {
	if e.IsZero() {
		return nil, nil
	}
	return e.number.E164()
}

// MarshalJSON emits an E.164 string or null, as in PHP's E164PhoneNumberCast.
func (e E164) MarshalJSON() ([]byte, error) { return e.number.MarshalJSON() }

// UnmarshalJSON reads international input or null for a model field.
func (e *E164) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*e = E164{}
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	return e.Scan(text)
}

// Raw is the model field corresponding to PHP's RawPhoneNumberCast. Use *Raw
// to distinguish SQL NULL from empty text. The value is stored exactly as given.
type Raw string

// Number resolves the stored text using sibling country values or configured
// hints supplied by the caller. Use the zero Number for an absent raw value.
func (r Raw) Number(countries ...string) (phone.Number, error) {
	if r == "" {
		return phone.Number{}, nil
	}
	parsed, err := phone.Parse(string(r), countries...)
	if err != nil {
		return phone.Number{}, err
	}
	if parsed.Country() == "" {
		return phone.Number{}, ErrUnknownRegion
	}
	return parsed, nil
}
