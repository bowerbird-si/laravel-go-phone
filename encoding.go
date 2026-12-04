package phone

import (
	"bytes"
	"encoding/json"
)

// MarshalText encodes the E.164 value, the contents of PHP's serialized number.
func (n Number) MarshalText() ([]byte, error) {
	value, err := n.E164()
	if err != nil {
		return nil, err
	}
	return []byte(value), nil
}

// UnmarshalText reads an international number. On failure it leaves n unchanged.
func (n *Number) UnmarshalText(text []byte) error {
	parsed, err := Parse(string(text))
	if err != nil {
		return err
	}
	*n = parsed
	return nil
}

// MarshalJSON is PHP's jsonSerialize and toJson. It emits an E.164 string
// for a parseable number or null for the zero value.
func (n Number) MarshalJSON() ([]byte, error) {
	if n.IsZero() {
		return []byte("null"), nil
	}
	value, err := n.E164()
	if err != nil {
		return nil, err
	}
	return json.Marshal(value)
}

// UnmarshalJSON reads an international number or null. On failure it leaves n unchanged.
func (n *Number) UnmarshalJSON(data []byte) error {
	if bytes.Equal(bytes.TrimSpace(data), []byte("null")) {
		*n = Number{}
		return nil
	}
	var text string
	if err := json.Unmarshal(data, &text); err != nil {
		return err
	}
	return n.UnmarshalText([]byte(text))
}
