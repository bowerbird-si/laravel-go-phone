# Parsing and formatting

Parse national and international phone numbers in Go, classify line types, format for display or dialing, compare numbers and marshal text or JSON.

The root package `github.com/bowerbird-si/laravel-go-phone` (`phone`) has no dependency on Laravel for Go and can be used in any Go service or CLI.

## Construct and resolve a `phone.Number`

Two constructors create a `phone.Number`, plus a one-shot formatter:

- **`phone.New(raw string, countries ...string) Number`:** always returns a `Number`, preserving `raw` even if resolution fails.
- **`phone.Parse(raw string, countries ...string) (Number, error)`:** resolves immediately and returns `phone.ErrUnparseable` if resolution fails. Succeeding does not guarantee `Valid() == true`.
- **`phone.FormatNumber(raw string, format Format, countries ...string) (string, error)`:** parses and formats in a single call.

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-phone"
)

func main() {
	num, err := phone.Parse("0470 12 34 56", "BE", "NL")
	if err != nil {
		return
	}
	fmt.Println(num.Country(), num.Valid()) // BE true

	// International calling codes win ahead of country hints:
	dutch := phone.New("+31 6 12345678", "BE")
	fmt.Println(dutch.Country(), dutch.Valid()) // NL true

	// WithLeniency returns a new copy without mutating the original Number:
	lenient := phone.New("0470 12 34 56", "BE").WithLeniency(true)
	fmt.Println(lenient.Valid(), lenient.Possible()) // true true

	e164, _ := phone.FormatNumber("0470 12 34 56", phone.E164, "BE")
	fmt.Println(e164) // +32470123456
}
```

Resolution rules:

- **Input limit and digits:** the parser enforces a **250-byte** input limit (long multibyte-padded text is rejected with `phone.ErrUnparseable`) and accepts Unicode decimal digits such as Devanagari.
- **International precedence:** a number with a valid international calling code parses on its own ahead of any country hints.
- **Hint order:** national numbers try `countries` in order. Strict mode (the default) picks the first region where the number passes numbering-plan validation; unknown hints are ignored.
- **Lenient mode:** `n.WithLeniency(true)` returns a **new** `Number` copy that re-resolves the raw input using possible-length checks without mutating `n`.
- **Original text:** `n.Raw()` always returns the original string passed to `New` or `Parse`, even when parsing fails.

## Inspect regions, validity and line types

| Method or function | Return value | Behaviour |
| --- | --- | --- |
| `n.Valid()` | `bool` | Strict numbering-plan check (or possible length after `WithLeniency(true)`) |
| `n.Possible()` | `bool` | Possible-length check regardless of leniency mode |
| `n.Country()` | `string` | Resolved ISO region (such as `"BE"`), `"001"` for non-geographic international services (`+800`), or `""` when unresolved |
| `n.InCountry(countries...)` | `bool` | Re-resolves the raw input with the supplied hints and reports whether it belongs to one of them |
| `phone.ValidCountry(code)` | `bool` | Reports whether `code` is a valid geographic region hint or dialing origin (`"001"` returns `false`) |
| `n.Raw()` | `string` | Original raw input string |
| `n.IsZero()` | `bool` | Reports whether `n` is the zero `Number` |
| `n.Type()` | `(Type, error)` | Line type constant (`Mobile`, `FixedLine`, `FixedLineOrMobile`, `TollFree`, `PremiumRate`, `SharedCost`, `VoIP`, `PersonalNumber`, `Pager`, `UAN`, `Voicemail`, `Unknown`) |
| `n.IsType(types...)` | `(bool, error)` | Matches against the supplied `Type` values; `Mobile` and `FixedLine` both match `FixedLineOrMobile` |
| `phone.ParseType(name)` | `(Type, error)` | Case-insensitive parser for PHP type names (`"fixed_line"`, `"voip"`, `"emergency"`, `"short_code"`, `"standard_rate"`, etc.) |
| `phone.ParseFormat(name)` | `(Format, error)` | Case-insensitive parser for `"e164"`, `"international"`, `"national"`, `"rfc3966"` |

```go
num, err := phone.Parse("0470 12 34 56", "BE")
if err != nil {
	return err
}

lineType, err := num.Type()        // phone.Mobile
isMobile, err := num.IsType(phone.Mobile) // true
parsedType, err := phone.ParseType("fixed_line") // phone.FixedLine
fmt.Println(lineType, isMobile, parsedType)
```

In numbering plans where fixed and mobile ranges overlap (such as the US and Canada), `Type()` returns `phone.FixedLineOrMobile`. Both `IsType(phone.Mobile)` and `IsType(phone.FixedLine)` match `FixedLineOrMobile`. Short-service names (`Emergency`, `ShortCode`, `StandardRate`) parse via `ParseType` for rule configuration parity, though `Type()` never returns them on full numbers.

## Format numbers for storage, display and dialing

| Method | Example (`"0470 12 34 56"`, `"BE"`) | Typical use |
| --- | --- | --- |
| `n.E164()` | `"+32470123456"` | Canonical storage keys, deduplication and APIs |
| `n.International()` | `"+32 470 12 34 56"` | Display to users in any country |
| `n.National()` | `"0470 12 34 56"` | Domestic display |
| `n.RFC3966()` | `"tel:+32-470-12-34-56"` | HTML `<a href="...">` click-to-call URIs (retains extensions) |
| `n.Format(format)` | Dispatches to one of `E164`, `International`, `National`, `RFC3966` | Dynamic formatting with a `Format` value |
| `n.FormatForCountry(origin)` | `"00 32 470 12 34 56"` (from `"NL"`) | Out-of-country dialing from `origin` |
| `n.FormatForMobileDialing(origin, withFormatting)` | `"+32 470 12 34 56"` or `""` | Mobile-ready dial string from `origin`; returns `"", nil` when undialable |

```go
num, _ := phone.Parse("0470 12 34 56", "BE")

fmt.Println(num.E164())                           // +32470123456 <nil>
fmt.Println(num.International())                  // +32 470 12 34 56 <nil>
fmt.Println(num.National())                       // 0470 12 34 56 <nil>
fmt.Println(num.RFC3966())                        // tel:+32-470-12-34-56 <nil>
fmt.Println(num.FormatForCountry("NL"))           // 00 32 470 12 34 56 <nil>
fmt.Println(num.FormatForMobileDialing("NL", true)) // +32 470 12 34 56 <nil>
```

`FormatForCountry` and `FormatForMobileDialing` return `phone.ErrInvalidCountry` for an unsupported geographic origin (including `"001"`). If you need the underlying libphonenumber struct with any extension preserved, re-parse `n.RFC3966()`.

## Equality, `String`, text and JSON marshaling

```go
a, _ := phone.Parse("0470 12 34 56", "BE")
b, _ := phone.Parse("+32 470 12 34 56 ext. 42")
fmt.Println(a.Equal(b)) // true (compares E.164, ignores extensions)

raw, _ := json.Marshal(a)
fmt.Println(string(raw)) // "+32470123456"

var decoded phone.Number
if err := json.Unmarshal(raw, &decoded); err != nil {
	return err
}
fmt.Println(decoded.Valid(), decoded.String()) // true +32470123456
```

- **Equality (`n.Equal(other)` / `n.NotEqual(other)`):** compares canonical E.164 values and ignores extensions. Returns `false` if either operand cannot parse, even for identical unparseable strings.
- **`n.String()`:** returns canonical E.164 when parseable, falling back to `n.Raw()` when unparseable.
- **`MarshalText` / `UnmarshalText`:** marshals canonical E.164 text and returns `phone.ErrUnparseable` on a zero or unparseable `Number`. Unmarshaling parses without country hints and leaves the receiver unchanged on error.
- **`MarshalJSON` / `UnmarshalJSON`:** marshals canonical E.164 as a JSON string (always quoted) and marshals the zero `Number` as JSON `null`. Unmarshaling JSON `null` resets the receiver to zero; any JSON string parses without country hints and leaves the receiver unchanged on error. Always check `decoded.Valid()` (or validate with `phonevalidation.Rule()`) when accepting external JSON.

## Next steps

- Wire form validation and SQL/JSON model columns in [Validation and models](validation-and-models.md).
- Browse tested Go examples in the [Cookbook](cookbook.md).
- Look up sentinel errors and edge cases in [Troubleshooting](troubleshooting.md).
