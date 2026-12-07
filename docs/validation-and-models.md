# Validation and models

Validate Laravel for Go forms with `phonevalidation.Rule()` and store normalized E.164 or original raw phone numbers on SQL/JSON models with `phonemodel`.

Neither package registers global facades, providers or string-rule aliases: attach typed rules directly with `rule.Field` and pass country hints explicitly on models.

## Validate forms with `phonevalidation`

Import `phonevalidation "github.com/bowerbird-si/laravel-go-phone/validation"` and start from `phonevalidation.Rule()` (a zero `phonevalidation.PhoneRule` is also valid):

```go
form := struct {
	Phone   string `json:"phone"`
	Country string `json:"phone_country"`
}{Phone: "0470 12 34 56", Country: "BE"}

errs, err := validation.Validate(ctx, &form,
	rule.Field(
		&form.Phone,
		rule.Required,
		rule.Message(
			phonevalidation.Rule().Country("BE", "NL").Mobile(),
			"Please enter a valid mobile number.",
		),
	),
)
```

`errs` holds normal field validation failures, while a non-nil `err` signals a rule configuration error (such as `phonevalidation.ErrConflictingTypes`).

### Country hints and form paths

- **Implicit sibling field:** a nonempty sibling `phone_country` on the declaring struct supplies the **first** parsing hint and joins the allowed regions (unless `International()` is set). `""` and `"0"` supply no hint; non-string dependent country values produce a normal field validation failure rather than panicking.
- **`CountryField(path)`:** reads another field relative to the struct declaring the rule (for example `"dialing_country"`).
- **`RootCountryField(path)`:** reads from the request input root, supporting dotted paths and numeric array indexes such as `"account.country"` or `"contacts.0.country"`. When validating a struct directly without request data, pass any root country explicitly (`Country(...)`) because Laravel's struct validator provides a relative accessor for bound fields.
- **`Country(codes...)` vs `DefaultCountries(codes...)`:** `Country` sets explicit parsing hints and restricts accepted numbers to those regions. `DefaultCountries` replaces an absent `Country` list completely (including the region allowlist, unless `International()` is set), which is useful on a shared default rule copied per form.
- **`International()`:** allows valid international numbers from any country while keeping the companion field and configured countries as hints for national input.

### Type, leniency and input rules

| Builder method | Effect |
| --- | --- |
| `Mobile()` | Accepts `phone.Mobile` (also matches `phone.FixedLineOrMobile`) |
| `FixedLine()` | Accepts `phone.FixedLine` (also matches `phone.FixedLineOrMobile`) |
| `Type(types...)` | Restricts to the listed `phone.Type` values |
| `NotType(types...)` | Rejects the listed `phone.Type` values |
| `Lenient()` | Switches to possible-length validation while keeping country and type restrictions |

- **String-only input:** submitted phone values and non-null country values **must be strings** (`int64` and other non-strings fail validation).
- **Presence:** Laravel skips missing, blank or `nil` values on non-implicit rules. Compose with `rule.Required` when a phone number is mandatory.
- **Conflicting type lists:** setting both an allowlist (`Type`, `Mobile`, `FixedLine`) and a blocklist (`NotType`) aborts validation with `phonevalidation.ErrConflictingTypes`.
- **Nested forms:** define `Rules() validation.Rules` on the nested item struct so Laravel resolves each element's sibling `phone_country` within that item.

Combine explicit country fields, type exclusions and leniency on a shared rule value—every builder method returns a new immutable `PhoneRule`:

```go
supportRule := phonevalidation.Rule().
	DefaultCountries("BE", "NL").
	CountryField("dialing_country").
	NotType(phone.VoIP, phone.PremiumRate).
	Lenient()

errs, err := validation.Validate(ctx, &ticketForm,
	rule.Field(&ticketForm.Phone, rule.Required, supportRule),
)
```

## Store phone numbers with `phonemodel`

Import `phonemodel "github.com/bowerbird-si/laravel-go-phone/model"`.

```go
type Contact struct {
	ID      int64           `json:"id"`
	Phone   phonemodel.E164 `json:"phone"`
	Raw     *phonemodel.Raw `json:"raw"`
	Country string          `json:"country"`
}
```

Construct `phonemodel.E164` from validated text (`NewE164`) or an existing `phone.Number` (`AsE164`), and resolve a stored `*phonemodel.Raw` back with its sibling country column:

```go
stored, err := phonemodel.NewE164("0470 12 34 56", "BE")
if err != nil {
	return err
}
fromNum, err := phonemodel.AsE164(stored.Number())
if err != nil {
	return err
}

raw := phonemodel.Raw("0470 12 34 56")
contact := Contact{Phone: fromNum, Raw: &raw, Country: "BE"}
if contact.Raw != nil {
	resolved, err := contact.Raw.Number(contact.Country)
	if err != nil {
		return err
	}
	_ = resolved
}
```

### `phonemodel.E164`: canonical storage

Construct with `phonemodel.NewE164(raw, hints...)` or `phonemodel.AsE164(number)`:

- **Region required on write:** E.164 writes require a detectable region from the resulting E.164 string so that scanning the column back always succeeds. `NewE164` returns `phone.ErrUnparseable` if `raw` cannot parse and `phonemodel.ErrUnknownRegion` if it parses but has no detectable region.
- **SQL `Scan` and `Value`:** `Scan` accepts `nil`, `string` or `[]byte`, treats empty text as absent (zero `E164`), and preserves the receiver on error (returning `phonemodel.ErrInvalidStorageValue` for non-text types or `phonemodel.ErrUnknownRegion` for unparseable/regionless stored text). A zero `E164` writes SQL `NULL` and JSON `null`.
- **Access:** call `contact.Phone.Number()` to get the parsed `phone.Number` and `contact.Phone.IsZero()` to check absence.

### `phonemodel.Raw`: preserve original text

`phonemodel.Raw` is a defined `string` type. Use `*phonemodel.Raw` on models when you need to distinguish SQL `NULL` / JSON `null` from an empty string `""`:

- Call `raw.Number(hints...)` after reading the row to resolve the stored text with the row's country column.
- Check `contact.Raw != nil` before calling `contact.Raw.Number(...)`.

### Exact SQL and JSON behavior for empty and `"0"` values

| Value | `phonemodel.E164` SQL & JSON | `*phonemodel.Raw` SQL & JSON | `Raw.Number(hints...)` |
| --- | --- | --- | --- |
| Zero / `nil` | `NULL` / `null` | `NULL` / `null` | (check `nil` before calling) |
| `""` | `NULL` / `null` (absent) | `""` (preserved) | zero `Number`, `nil` error |
| `"0"` | `NewE164` returns `phone.ErrUnparseable`; `Scan` and `UnmarshalJSON` return `phonemodel.ErrUnknownRegion` | `"0"` (preserved) | error (`phone.ErrUnparseable`) |
| `"0470 12 34 56"` (with `"BE"`) | `"+32470123456"` | `"0470 12 34 56"` | parsed `+32470123456`, `nil` |

## Next steps

- Copy complete tested examples from the [Cookbook](cookbook.md).
- Review sentinel error handling in [Troubleshooting](troubleshooting.md).
