# Cookbook

Tested Go recipes for multi-country form validation, nested contacts, international hotlines, dialing abroad, SQL/JSON models and helpers.

Runnable versions of these recipes are verified by `go test ./...` in `cookbook_test.go`, `validation/cookbook_test.go` and `model/cookbook_test.go`.

## Multi-country signup form with localized mobile validation

Validate a mobile phone field against an allowlist of European countries, read the sibling `phone_country` field automatically and attach a custom message with `rule.Message`.

```go
form := struct {
	Phone   string `json:"phone"`
	Country string `json:"phone_country"`
}{Phone: "06 12 34 56 78", Country: "FR"}

mobileRule := rule.Message(
	phonevalidation.Rule().Country("BE", "NL", "FR").Mobile(),
	"Enter a valid mobile number.",
)

errs, err := validation.Validate(context.Background(), &form,
	rule.Field(&form.Phone, rule.Required, mobileRule),
)
```

Submitting `"06 12 34 56 78"` with `"FR"` succeeds with zero errors, while a Belgian landline `"02 555 01 23"` with `"BE"` fails with `"Enter a valid mobile number."`.

## International hotline with default national hints

Build a shared default rule for domestic callers in Belgium and the Netherlands while accepting valid international numbers from any country with `.International()`.

```go
hotline := phonevalidation.Rule().
	DefaultCountries("BE", "NL").
	International()

form := struct {
	Phone string `json:"phone"`
}{Phone: "+44 20 7946 0958"}

errs, err := validation.Validate(context.Background(), &form,
	rule.Field(&form.Phone, rule.Required, hotline),
)
```

Local numbers such as `"0470 12 34 56"` parse against `"BE"`, and `"+44 20 7946 0958"` passes because `International()` lifts the region restriction on numbers with an explicit calling code.

## Validate a slice of nested contacts

Implement `Rules() validation.Rules` on the nested struct so each contact's `phone` reads its own sibling `phone_country`.

```go
type ContactInput struct {
	Phone   string `json:"phone"`
	Country string `json:"phone_country"`
}

func (c *ContactInput) Rules() validation.Rules {
	return validation.For(c, rule.Field(&c.Phone, rule.Required, phonevalidation.Rule()))
}

payload := struct {
	Contacts []ContactInput `json:"contacts"`
}{
	Contacts: []ContactInput{
		{Phone: "0470 12 34 56", Country: "BE"},
		{Phone: "06 12 34 56 78", Country: "FR"},
	},
}

errs, err := (validation.Validator{}).Validate(
	context.Background(),
	validation.Input{Target: &payload},
)
```

If an element fails, Laravel keys its failure under `contacts.<index>.phone` (for example `contacts.1.phone`).

## Store and reload `E164` and `*Raw` model fields (SQL and JSON)

Convert validated input to `phonemodel.E164` for canonical storage, keep `*phonemodel.Raw` for original formatting, round-trip through `Value()` / `Scan()` and serialize to JSON.

```go
canonical, err := phonemodel.NewE164("0470 12 34 56", "BE")
if err != nil {
	return err
}

sqlVal, err := canonical.Value() // "+32470123456"
var loaded phonemodel.E164
if err := loaded.Scan(sqlVal); err != nil {
	return err
}

raw := phonemodel.Raw("0470 12 34 56")
resolved, err := raw.Number("BE") // +32470123456

record := struct {
	Phone   phonemodel.E164 `json:"phone"`
	Raw     *phonemodel.Raw `json:"raw"`
	Country string          `json:"country"`
}{Phone: loaded, Raw: &raw, Country: "BE"}

encoded, err := json.Marshal(record)
// {"phone":"+32470123456","raw":"0470 12 34 56","country":"BE"}
```

When a field is optional and omitted, leave `E164` at its zero value and `*Raw` as `nil` so both write SQL `NULL` and JSON `null`.

## Format a number for international and mobile dialing

Format a Belgian number for callers dialing from the Netherlands or the United States, and produce an RFC 3966 click-to-call link.

```go
support, err := phone.Parse("+32 2 555 01 99")
if err != nil {
	return err
}

intl, _ := support.International()                      // "+32 2 555 01 99"
fromNL, _ := support.FormatForCountry("NL")             // "00 32 2 555 01 99"
fromUS, _ := support.FormatForCountry("US")             // "011 32 2 555 01 99"
mobileNL, _ := support.FormatForMobileDialing("NL", true) // "+32 2 555 01 99"
uri, _ := support.RFC3966()                             // "tel:+32-2-555-01-99"
```

`FormatForMobileDialing` returns `"", nil` when a number cannot be dialed on mobile from the given origin country; check `mobileNL == ""` before rendering a `tel:` link.

## Standalone parsing, equality and JSON round-trip

Use the root `phone` package without Laravel for Go to parse numbers, compare them ignoring extensions and round-trip JSON payloads while explicitly checking validity:

```go
type DirectoryEntry struct {
	Name  string       `json:"name"`
	Phone phone.Number `json:"phone"`
}

primary, err := phone.Parse("0470 12 34 56", "BE")
if err != nil {
	return err
}
withExt, err := phone.Parse("+32 470 12 34 56 ext. 42")
if err != nil {
	return err
}
fmt.Println(primary.Equal(withExt)) // true

payload, err := json.Marshal(DirectoryEntry{Name: "Support", Phone: primary})
if err != nil {
	return err
}
// {"name":"Support","phone":"+32470123456"}

var decoded DirectoryEntry
if err := json.Unmarshal(payload, &decoded); err != nil {
	return err
}
fmt.Println(decoded.Phone.Valid(), decoded.Phone.String()) // true +32470123456
```

`UnmarshalJSON` parses without country hints and confirms the string is parseable, not that it matches a strict numbering plan. Call `decoded.Phone.Valid()` when accepting untrusted JSON outside a `phonevalidation.Rule()`.

## Replace PHP `PhoneNumber::macro` with ordinary Go helpers

Go method sets are fixed at compile time, so express reusable formatting helpers (such as masking a number for support screens or stripping `+` for WhatsApp links) as plain functions taking `phone.Number`:

```go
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

func WhatsAppDigits(n phone.Number) (string, error) {
	e164, err := n.E164()
	if err != nil {
		return "", err
	}
	return strings.TrimPrefix(e164, "+"), nil
}
```

## Next steps

- Check every parsing, formatting and marshaling detail in [Parsing and formatting](parsing-and-formatting.md).
- Look up sentinel errors and common pitfalls in [Troubleshooting](troubleshooting.md).
