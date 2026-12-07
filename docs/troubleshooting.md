# Troubleshooting

Look up every sentinel error across `phone`, `phonevalidation` and `phonemodel`, inspect SQL/JSON edge cases and fix common validation and parsing problems.

Always match errors with `errors.Is`, as functions may wrap these sentinels with context.

## Sentinel error reference

| Package | Sentinel | When it is returned | Fix |
| --- | --- | --- | --- |
| `phone` | `phone.ErrUnparseable` | `Parse`, formatting, `Type`/`IsType`, `MarshalText`, `phonemodel.NewE164` on malformed text, or `phonemodel.Raw("0").Number(...)` | Supply a country hint for national input, check `IsZero()`, or validate user input first |
| `phone` | `phone.ErrInvalidCountry` | Unsupported geographic dialing origin passed to `FormatForCountry` or `FormatForMobileDialing` | Check `phone.ValidCountry(origin)` before formatting |
| `phone` | `phone.ErrInvalidFormat` | Unsupported format name in `ParseFormat` or invalid `Format` constant in `Format` | Use `phone.E164`, `phone.International`, `phone.National` or `phone.RFC3966` |
| `phone` | `phone.ErrInvalidType` | Unsupported type name in `ParseType` | Use a valid PHP type name (`"mobile"`, `"fixed_line"`, `"voip"`, `"toll_free"`, etc.) |
| `phonevalidation` | `phonevalidation.ErrConflictingTypes` | Validation aborts because a rule configures both an allowlist (`Type`/`Mobile`/`FixedLine`) and a blocklist (`NotType`) | Choose either allowed types or blocked types on a rule, not both |
| `phonemodel` | `phonemodel.ErrInvalidStorageValue` | `E164.Scan` receives a database value other than `nil`, `string` or `[]byte` | Store phone numbers in a text/VARCHAR column |
| `phonemodel` | `phonemodel.ErrUnknownRegion` | `NewE164` / `AsE164` or `Raw.Number` on a parseable number with no detectable region, **or** `E164.Scan` / `E164.UnmarshalJSON` on a stored or JSON string that fails parsing or has no region | Validate numbers before saving; migrate legacy local-only rows to E.164 or scan them into `*phonemodel.Raw` |

Constructing and scanning `E164` return different sentinels on malformed input: `phonemodel.NewE164("not-a-phone", "BE")` returns `phone.ErrUnparseable`, whereas scanning malformed text from SQL (`e164.Scan("not-a-phone")`) or decoding a JSON string that does not parse returns `phonemodel.ErrUnknownRegion` (non-string JSON tokens return a standard `encoding/json` type error).

## Common symptoms and fixes

### Validation rejects an integer JSON payload such as `32470123456`

- **Cause:** `phonevalidation.Rule()` requires string values for both the phone field and any non-null country field. Numeric inputs fail validation so leading zeros are never silently lost.
- **Fix:** Submit phone numbers as JSON strings (`"0470 12 34 56"` or `"+32470123456"`).

### `validation.Validate` returns a non-nil `err` instead of `errs`

- **Cause:** A rule configuration bug, most commonly chaining both `.Mobile()` / `.Type(...)` and `.NotType(...)` on the same `PhoneRule`, aborts validation with `phonevalidation.ErrConflictingTypes`.
- **Fix:** Use either an allowlist or a blocklist on each rule, and always inspect both `errs` and `err` returned by `validation.Validate`.

### `RootCountryField` does not find the country when validating a Go struct directly

- **Cause:** `RootCountryField("account.country")` reads from Laravel's request input data. When validating a bound Go struct without request input, Laravel provides a relative field accessor rather than a separate root struct ([Laravel for Go issue #429](https://github.com/laravel/go-framework/issues/429)).
- **Fix:** Use `CountryField(...)` for sibling fields on the same struct, or pass the already-bound root country into `.Country(root.Country)` explicitly when calling `validation.Validate` outside an HTTP request.

### Long padded input works in PHP Laravel Phone but fails in Go

- **Cause:** The Go parser enforces a **250-byte** input limit rather than 250 Unicode scalar values, so long multibyte-padded strings can be rejected as `phone.ErrUnparseable`.
- **Fix:** Trim excess whitespace before parsing or keep inputs under 250 bytes.

### `phonemodel.Raw("0").Number("BE")` returns an error while `phonemodel.Raw("").Number("BE")` succeeds

- **Cause:** `Raw` preserves both `""` and `"0"` verbatim in SQL and JSON. When converting to a `phone.Number`, `""` is treated as absent (zero `Number`, `nil` error), whereas `"0"` is not a valid phone number and returns `phone.ErrUnparseable`.
- **Fix:** Avoid storing `"0"` as a placeholder in phone columns; use `nil` (`*phonemodel.Raw`) for missing numbers.

### `phone.Parse` succeeds, but `n.Valid()` returns `false`

- **Cause:** `Parse` confirms the string can be parsed into a calling code and national digits, not that it matches the country's numbering plan.
- **Fix:** Check `n.Valid()` (or use `phonevalidation.Rule()`) for strict numbering-plan checks, or `n.WithLeniency(true).Valid()` / `n.Possible()` when only length checks are desired.

### `FormatForMobileDialing` returns an empty string with `nil` error

- **Cause:** The target number cannot be dialed on a mobile device from the specified origin country.
- **Fix:** Treat `""` as undialable from that origin and fall back to `n.International()`.

### A US or Canadian landline passes `.Mobile()` (or a mobile passes `.FixedLine()`)

- **Cause:** North American and several other numbering plans share ranges between fixed lines and mobiles, so libphonenumber classifies those numbers as `phone.FixedLineOrMobile`. Both `IsType(phone.Mobile)` and `IsType(phone.FixedLine)` match `FixedLineOrMobile`, matching PHP Laravel Phone.
- **Fix:** Check `lineType, err := n.Type()` directly if you must distinguish `phone.Mobile` from `phone.FixedLineOrMobile`, or verify reachability with SMS/voice delivery rather than prefix tables alone.

### `json.Unmarshal` succeeds on a truncated international number that later fails `Valid()`

- **Cause:** `Number.UnmarshalJSON` and `UnmarshalText` parse the international number without enforcing strict numbering-plan validity, and leave the receiver unchanged only on parse failure.
- **Fix:** Validate external JSON payloads with `phonevalidation.Rule()` or check `n.Valid()` explicitly after unmarshaling.

## Next steps

- Review rule builders and model field rules in [Validation and models](validation-and-models.md).
- Compare PHP Laravel Phone equivalents in [Migrating from PHP](migrating-from-php.md).
