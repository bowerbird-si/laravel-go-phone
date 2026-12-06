# Parsing and formatting

Parse national and international phone numbers in Go, classify line types, format for display or dialing, compare numbers and marshal text or JSON.

The root package `github.com/bowerbird-si/laravel-go-phone` (`phone`) has no dependency on Laravel for Go and can be used in any Go service or CLI.

## Construct and resolve a `phone.Number`

Two constructors create a `phone.Number`:

- **`phone.New(raw string, countries ...string) Number`:** always returns a `Number`, preserving `raw` even if resolution fails.
- **`phone.Parse(raw string, countries ...string) (Number, error)`:** resolves immediately and returns `phone.ErrUnparseable` if resolution fails. Succeeding does not guarantee `Valid() == true`.

Resolution rules:

- **Input limit and digits:** the parser enforces a **250-byte** input limit (long multibyte-padded text is rejected) and accepts additional Unicode decimal digits such as Devanagari.
- **International precedence:** a number with a valid international calling code parses on its own ahead of any country hints.
- **Hint order:** national numbers try `countries` in order. Strict mode (the default) picks the first region where the number passes numbering-plan validation.
- **Lenient mode:** `n.WithLeniency(true)` returns a **new** `Number` copy that re-resolves the raw input using possible-length checks without mutating `n`.
- **One-shot formatting:** `phone.FormatNumber(raw, format, countries...)` parses and formats in one call.

## Inspect regions, validity and types

| Method or function | Return value | Behaviour |
| --- | --- | --- |
| `n.Valid()` | `bool` | Strict numbering-plan check (or possible length after `WithLeniency(true)`) |
| `n.Possible()` | `bool` | Possible-length check regardless of leniency mode |
| `n.Country()` | `string` | Resolved ISO region (such as `"BE"`), `"001"` for non-geographic international services (`+800`), or `""` when unresolved |
| `n.InCountry(countries...)` | `bool` | Re-resolves the raw input with the supplied hints and reports whether it belongs to one of them |
| `phone.ValidCountry(code)` | `bool` | Reports whether `code` is a valid geographic region hint or dialing origin |
| `n.Raw()` | `string` | Original raw input string |
| `n.IsZero()` | `bool` | Reports whether `n` is the zero `Number` |
| `n.Type()` | `(Type, error)` | Line type constant (`Mobile`, `FixedLine`, `FixedLineOrMobile`, `TollFree`, `PremiumRate`, `SharedCost`, `VoIP`, `PersonalNumber`, `Pager`, `UAN`, `Voicemail`, `Unknown`) |
| `n.IsType(types...)` | `(bool, error)` | Matches against the supplied `Type` values; `Mobile` and `FixedLine` both match `FixedLineOrMobile` |
| `phone.ParseType(name)` | `(Type, error)` | Case-insensitive parser for PHP type names (`"fixed_line"`, `"voip"`, `"emergency"`, `"short_code"`, `"standard_rate"`, etc.) |
| `phone.ParseFormat(name)` | `(Format, error)` | Case-insensitive parser for `"e164"`, `"international"`, `"national"`, `"rfc3966"` |

Short-service type names (`Emergency`, `ShortCode`, `StandardRate`) parse via `ParseType` for rule configuration parity, though `n.Type()` never returns them on full numbers.

## Format numbers for storage, display and dialing

| Method | Example (`"0470 12 34 56"`, `"BE"`) | Typical use |
| --- | --- | --- |
| `n.E164()` | `"+32470123456"` | Canonical storage keys and APIs |
| `n.International()` | `"+32 470 12 34 56"` | International display |
| `n.National()` | `"0470 12 34 56"` | Domestic display |
| `n.RFC3966()` | `"tel:+32-470-12-34-56"` | Click-to-call URIs (retains extensions; reparse with libphonenumber if you need the underlying object) |
| `n.Format(format)` | Dispatches to one of `E164`, `International`, `National`, `RFC3966` | Dynamic formatting with a `Format` value |
| `n.FormatForCountry(origin)` | `"00 32 470 12 34 56"` (from `"NL"`) | Out-of-country dialing from `origin` |
| `n.FormatForMobileDialing(origin, withFormatting)` | `"+32 470 12 34 56"` or `""` | Mobile-ready dial string from `origin`; returns `"", nil` when undialable |

`FormatForCountry` and `FormatForMobileDialing` return `phone.ErrInvalidCountry` for an unsupported geographic origin.

## Equality, `String`, text and JSON marshaling

- **Equality (`n.Equal(other)` / `n.NotEqual(other)`):** compares canonical E.164 values and ignores extensions. Returns `false` if either operand cannot parse.
- **`n.String()`:** returns canonical E.164 when parseable, falling back to `n.Raw()` when unparseable.
- **`MarshalText` / `UnmarshalText`:** marshals canonical E.164 text and returns an error (`phone.ErrUnparseable`) on a zero or unparseable `Number`. Unmarshaling parses without country hints and leaves the receiver unchanged on error.
- **`MarshalJSON` / `UnmarshalJSON`:** marshals canonical E.164 as a JSON string (always quoted) and marshals the zero `Number` as JSON `null`. Unmarshaling JSON `null` resets the receiver to zero; any JSON string parses without country hints and leaves the receiver unchanged on error.

## Next steps

- Wire form validation and SQL/JSON model columns in [Validation and models](validation-and-models.md).
- Browse tested Go examples in the [Cookbook](cookbook.md).
